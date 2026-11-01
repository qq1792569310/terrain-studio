package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r39SortCase struct {
	ID                                                      string
	SourceBase64                                            []byte
	SourceBytes                                             int
	World                                                   [16]float32
	Eye                                                     [3]float32
	Time                                                    mdx.ClassicTime
	GamePointBits, LegacyPointBits, GameCenterBits          [3]uint32
	GamePointClasses, LegacyPointClasses, GameCenterClasses [3]string
	GameDistanceBits, LegacyDistanceBits                    uint32
	GameDistanceClass, LegacyDistanceClass                  string
	LegacyHasCenter                                         bool
}

type R39GEOSBinding struct {
	TextureID    uint32
	Texture      string
	SamplerFlags uint32
}
type R39GEOSSource struct {
	ID                                                             string
	SourceBase64                                                   []byte
	SourceBytes                                                    int
	AssetByte                                                      byte
	MaterialDomain                                                 mdx.ClassicMaterialDomain
	ScalarDomain                                                   mdx.ClassicScalarDomain
	NodeDomain                                                     mdx.ClassicNodeDomain
	LegacySourceKeyHex, RuntimeSourceKeyHex                        string
	ExpectedFullKeyHex, ExpectedSharedKeyHex, ExpectedSourceKeyHex string
	Bindings                                                       []R39GEOSBinding
}
type R39GEOSTexture struct {
	ID            string
	Width, Height int
	SamplerFlags  uint32
	RGBABase64    []byte
}
type R39GEOSObject struct {
	Slot   uint32
	Source string
	World  [16]float32
	Time   mdx.ClassicTime
}
type R39GEOSControl struct {
	ID                     string
	ControlPixel           [2]int
	PatchRadius, Tolerance int
	RGBA                   [4]byte
	PatchPixels            []struct {
		X, Y int
		RGBA [4]byte
	}
}
type R39GEOSOracle struct {
	SchemaVersion int
	Frozen        bool
	Sources       []R39GEOSSource
	Objects       []R39GEOSObject
	Textures      []R39GEOSTexture
	View          struct {
		View, Projection       [16]float32
		Eye, Target, Direction [3]float32
		Clear                  [4]float32
	}
	Controls []R39GEOSControl
	Expected struct {
		SceneCount, ImageCopyCount, Width, Height, ControlPixels                  int
		Queue20, Queue24                                                          int
		GroundRuns, ModelRuns, PRE2Runs, RibbonRuns, TotalRuns, ModelStorageBytes int
		Prefix, Sorted                                                            []string
	}
}

func r39OraclePath(t testing.TB, variable, leaf string) string {
	t.Helper()
	want, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r39-game-geos-sort-key-20261029", "a", leaf))
	if err != nil {
		t.Fatal(err)
	}
	path := os.Getenv(variable)
	if path == "" {
		path = want
	}
	if !filepath.IsAbs(path) || !r39SameFilePath(path, want) {
		t.Fatal("R39只消费本轮A独立事前oracle", path)
	}
	return path
}

func r39SameFilePath(a, b string) bool { return filepath.Clean(a) == filepath.Clean(b) }

func r39ReadCases(t testing.TB) []r39SortCase {
	t.Helper()
	body, err := os.ReadFile(r39OraclePath(t, "TERRAIN_V3_R39_CPU_ORACLE_PATH", "cpu-expected-r0.json"))
	if err != nil {
		t.Fatal(err)
	}
	var oracle struct {
		SchemaVersion int
		Frozen        bool
		Cases         []r39SortCase
	}
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Cases) != 6 {
		t.Fatal("R39独立CPU目录不符", err)
	}
	seen := map[string]bool{}
	for _, c := range oracle.Cases {
		if c.ID == "" || seen[c.ID] || c.SourceBytes != len(c.SourceBase64) {
			t.Fatal("R39独立CPU源身份/长度不符", c.ID)
		}
		seen[c.ID] = true
	}
	return oracle.Cases
}

func r39ReadGPUOracle(t testing.TB) R39GEOSOracle {
	t.Helper()
	body, err := os.ReadFile(r39OraclePath(t, "TERRAIN_V3_R39_GPU_ORACLE_PATH", "gpu-expected-r0.json"))
	if err != nil {
		t.Fatal(err)
	}
	var o R39GEOSOracle
	if err = json.Unmarshal(body, &o); err != nil || o.SchemaVersion != 1 || !o.Frozen || len(o.Sources) != 5 || len(o.Objects) != 5 {
		t.Fatal("R39独立GPU输入目录不符", err)
	}
	return o
}

func r39Hex(t testing.TB, value string) (out [32]byte) {
	t.Helper()
	b, err := hex.DecodeString(value)
	if err != nil || len(b) != len(out) {
		t.Fatal("R39独立语义键不是32B", err, value)
	}
	copy(out[:], b)
	return
}

func r39TextureKey(t testing.TB, id string, textures []R39GEOSTexture) (AssetKey, R39GEOSTexture) {
	t.Helper()
	for i, texture := range textures {
		if texture.ID == id {
			return AssetKey{byte(100 + i)}, texture
		}
	}
	t.Fatal("R39实际TextureID未接入独立纹理目录", id)
	return AssetKey{}, R39GEOSTexture{}
}

// 只按独立内存协议验旧M2金值并推当前M3；不调用被测key函数，不改冻结oracle。
func r39MaterialProtocol(source R39GEOSSource, options mdx.ClassicCompileOptions) (historical, current, shared [32]byte, historicalSource, currentSource [32]byte) {
	return r39MaterialProtocolNode(source, options, 7)
}

// node为节点协议标记版本：R39—R40冻结时为v2，R46起v3，R49 v4，R51 v5，734b522 v6，f465fcb起至今为v7。
func r39MaterialProtocolNode(source R39GEOSSource, options mdx.ClassicCompileOptions, node int) (historical, current, shared [32]byte, historicalSource, currentSource [32]byte) {
	raw := sha256.Sum256(source.SourceBase64)
	var input [39]byte
	copy(input[:32], raw[:])
	binary.LittleEndian.PutUint32(input[32:36], 1)
	input[36], input[37], input[38] = byte(options.Format), byte(options.Target), 1
	shared = sha256.Sum256(input[:38])
	historical, current = shared, shared
	historicalSource = [32]byte{source.AssetByte, 1}
	if source.LegacySourceKeyHex != "" {
		decoded, _ := hex.DecodeString(source.LegacySourceKeyHex)
		copy(historicalSource[:], decoded)
	}
	currentSource = historicalSource
	wrap := func(tag string, key [32]byte) [32]byte {
		return sha256.Sum256(append(append([]byte(tag), 0, 1), key[:]...))
	}
	if source.MaterialDomain == mdx.ClassicMaterialGameD3D9 {
		material1 := sha256.Sum256(input[:])
		historical = wrap("classic-game-material-definition-v2", material1)
		current = wrap("classic-game-material-definition-v3", historical)
		historicalSource = wrap("game-geos-material-source-v2", historicalSource)
		currentSource = wrap("game-geos-material-source-v3", currentSource)
	}
	if source.ScalarDomain == mdx.ClassicScalarGame {
		historical = wrap("classic-game-scalar-definition-v1", historical)
		current = wrap("classic-game-scalar-definition-v1", current)
		historicalSource = wrap("game-geos-scalar-source-v1", historicalSource)
		currentSource = wrap("game-geos-scalar-source-v1", currentSource)
	}
	if source.NodeDomain == mdx.ClassicNodeGameArithmetic {
		historical = wrap("classic-game-node-arithmetic-definition-v2", historical)
		current = wrap(fmt.Sprintf("classic-game-node-arithmetic-definition-v%d", node), current)
		historicalSource = wrap("game-model-node-arithmetic-source-v2", historicalSource)
		currentSource = wrap(fmt.Sprintf("game-model-node-arithmetic-source-v%d", node), currentSource)
	}
	return
}

// 仅测试桥：每个TextureID接真实RGBA和原Gx采样身份，旧helper保原。
func R39TestTextureAssets(t testing.TB, textures []R39GEOSTexture) []TextureAsset {
	t.Helper()
	var out []TextureAsset
	seen := map[string]bool{}
	for i, texture := range textures {
		if texture.ID == "" || seen[texture.ID] || texture.Width != 1 || texture.Height != 1 || len(texture.RGBABase64) != 4 || i >= 100 {
			t.Fatal("R39独立单mip纹理目录不符", texture.ID)
		}
		seen[texture.ID] = true
		out = append(out, TextureAsset{Key: AssetKey{byte(100 + i)}, ModelSampler: true, Sampling: SamplingExistingModel, NativeSamplerFlags: texture.SamplerFlags, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: append([]byte(nil), texture.RGBABase64...)}}})
	}
	return out
}

// 真实公开入口决定三域；不把只改NodeDomain的Game定义当Legacy。
func R39TestCompileAsset(t testing.TB, source R39GEOSSource, textures []R39GEOSTexture) ModelAsset {
	t.Helper()
	if source.SourceBytes != len(source.SourceBase64) || len(source.SourceBase64) < 16 || string(source.SourceBase64[:8]) != "MDLXVERS" || source.AssetByte == 0 {
		t.Fatal("R39合法MDX输入目录不符", source.ID)
	}
	options := mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}
	var d *mdx.ClassicDefinition
	var err error
	switch [3]uint8{uint8(source.MaterialDomain), uint8(source.ScalarDomain), uint8(source.NodeDomain)} {
	case [3]uint8{1, 1, 1}:
		d, err = mdx.CompileClassicGameNodeArithmetic(source.SourceBase64, options)
	case [3]uint8{0, 0, 0}:
		d, err = mdx.CompileClassic(source.SourceBase64, options)
	case [3]uint8{1, 0, 0}:
		d, err = mdx.CompileClassic(source.SourceBase64, options, mdx.ClassicMaterialGameD3D9)
	default:
		t.Fatal("R39未冻结的测试编译策略", source.ID)
	}
	if err != nil {
		t.Fatal("R39合法源未达真实公开编译", source.ID, err)
	}
	info := d.Info()
	if info.MaterialDomain != source.MaterialDomain || info.ScalarDomain != source.ScalarDomain || info.NodeDomain != source.NodeDomain || info.CompilerABI != 1 || info.Format != options.Format || info.Target != options.Target || info.SourceVersion != 800 {
		t.Fatal("R39真实Info执行域不符", info)
	}
	a := ModelAsset{Key: AssetKey{source.AssetByte}, SourceKey: LogicalSourceKey{source.AssetByte, 1}, RuntimeSourceKey: LogicalSourceKey{source.AssetByte, 2}, NodeDomain: info.NodeDomain, Definition: d}
	if source.LegacySourceKeyHex != "" {
		a.SourceKey = LogicalSourceKey(r39Hex(t, source.LegacySourceKeyHex))
	}
	if source.RuntimeSourceKeyHex != "" {
		a.RuntimeSourceKey = LogicalSourceKey(r39Hex(t, source.RuntimeSourceKeyHex))
	}
	if info.MaterialDomain == mdx.ClassicMaterialGameD3D9 {
		a.SourceKey = GameClassicMaterialSourceKey(a.SourceKey)
	}
	if info.ScalarDomain == mdx.ClassicScalarGame {
		a.SourceKey = GameClassicScalarSourceKey(a.SourceKey)
	}
	if info.NodeDomain == mdx.ClassicNodeGameArithmetic {
		a.NodePose = d.NodePoseDefinition()
		a.SourceKey = GameClassicNodeSourceKey(a.SourceKey)
	}
	historical, current, shared, historicalSource, currentSource := r39MaterialProtocol(source, options)
	if source.ExpectedFullKeyHex != "" && historical != r39Hex(t, source.ExpectedFullKeyHex) {
		t.Fatal("R39冻结M2完整定义key不等独立历史协议", source.ID)
	}
	if source.ExpectedSharedKeyHex != "" && shared != r39Hex(t, source.ExpectedSharedKeyHex) {
		t.Fatal("R39冻结SharedKey不等独立协议期望", source.ID)
	}
	if source.ExpectedSourceKeyHex != "" && historicalSource != r39Hex(t, source.ExpectedSourceKeyHex) {
		t.Fatal("R39冻结M2逻辑source不等独立历史协议", source.ID)
	}
	if info.Key != mdx.ClassicDefinitionKey(current) || info.SharedKey != mdx.ClassicDefinitionKey(shared) || a.SourceKey != LogicalSourceKey(currentSource) {
		t.Fatal("R39同raw未按M2内层独立推得当前M3完整身份", source.ID, info)
	}
	requirements := d.TextureRequirements()
	if len(requirements) != len(source.Bindings) {
		t.Fatal("R39逐TextureID目录不完整", source.ID, len(requirements), len(source.Bindings))
	}
	seen := map[uint32]bool{}
	for _, req := range requirements {
		found := false
		for _, binding := range source.Bindings {
			if binding.TextureID != req.TextureID {
				continue
			}
			if found || seen[req.TextureID] || binding.SamplerFlags != 2|((req.Source.Flags&3)<<2) {
				t.Fatal("R39原TEXS采样身份被改写", source.ID, req.TextureID)
			}
			key, texture := r39TextureKey(t, binding.Texture, textures)
			if texture.SamplerFlags != binding.SamplerFlags {
				t.Fatal("R39实际纹理采样身份不符", source.ID, req.TextureID)
			}
			a.Textures = append(a.Textures, ModelTextureBinding{TextureID: req.TextureID, Texture: key, SourceKey: LogicalSourceKey(key), NativeSamplerFlags: binding.SamplerFlags})
			found = true
		}
		if !found {
			t.Fatal("R39缺实际TextureID绑定", source.ID, req.TextureID)
		}
		seen[req.TextureID] = true
	}
	return a
}

// 按当前renderer的真实事件、世界矩阵和相机准备普通或派生节点结果。
func r39PrepareNodePose(r *Renderer, in ModelFrameInput, a ModelAsset, key mdx.RibbonModelKey, ordinary bool, tm mdx.ClassicTime, world [16]float32) (*mdx.NodePoseResult, error) {
	if a.NodePose == nil {
		return nil, fmt.Errorf("R39同源节点定义缺失")
	}
	state, err := a.NodePose.NewState()
	if err != nil {
		return nil, err
	}
	stamp := mdx.RibbonFrameStamp{DocID: in.DocID, Revision: r.scene.revision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: in.SimulationRevision, SampleSerial: in.SampleSerial, PosePublishSerial: in.PosePublishSerial, CameraRevision: r.view.Revision}
	_, pose, err := a.NodePose.Prepare(state, mdx.NodePosePrepareInput{Stamp: stamp, Key: key, Ordinary: ordinary, NodeDomain: a.NodeDomain, Time: tm, InstanceWorld: war3World(world), Camera: r.view.NativeCamera})
	return pose, err
}

// 只为当前真实普通Game对象生成姿态；Ribbon继续消费原共同publication。
func r39OrdinaryNodePoses(r *Renderer, in ModelFrameInput) (r37NodePoseResults, error) {
	poses := r37NodePoseResults{}
	for _, id := range r.scene.order {
		object := r.scene.objects[id]
		if object == nil {
			return nil, fmt.Errorf("R39普通对象身份缺失：%v", id)
		}
		if object.object.ShadowOnly {
			continue
		}
		source := r.scene.modelSources[sourceID(object.object)]
		if source == nil {
			return nil, fmt.Errorf("R39普通对象来源缺失：%v", id)
		}
		a := source.asset
		if a.Definition == nil || a.Ribbon != nil || a.NodeDomain != mdx.ClassicNodeGameArithmetic {
			continue
		}
		if in.Times == nil {
			return nil, fmt.Errorf("R39普通节点缺少冻结Time：%v", id)
		}
		tm, err := in.Times.ResolveClassicTime(id, a.Key)
		if err != nil {
			return nil, fmt.Errorf("R39普通节点Time：%w", err)
		}
		key := mdx.RibbonModelKey{DocID: in.DocID, ModelInstanceID: uint64(id.Slot) + 1, Generation: uint64(id.Generation)}
		pose, err := r39PrepareNodePose(r, in, a, key, true, tm, object.object.World)
		if err != nil {
			return nil, fmt.Errorf("R39普通节点姿态：%w", err)
		}
		poses[id] = r37NodePoseBinding{asset: a.Key, source: a.SourceKey, result: pose}
	}
	return poses, nil
}

type r39NodePoseFailure struct{ err error }

func (f r39NodePoseFailure) ResolveNodePoseResult(ObjectID, AssetKey, LogicalSourceKey) (*mdx.NodePoseResult, error) {
	return nil, f.err
}

// Time覆盖两域，标量和节点表使用真实结果；本桥不推进模型时钟或FX。
func R39TestFrozenInput(t testing.TB, r *Renderer, assets map[ObjectID]ModelAsset, times map[ObjectID]mdx.ClassicTime, global uint32, rt *R16TestRuntime) ModelFrameInput {
	t.Helper()
	in := ModelFrameInput{DocID: r.scene.docID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, GlobalElapsedMS: global}
	if rt != nil {
		in = rt.Input(t, r)
		in.GlobalElapsedMS = global
	} else {
		in.PosePublishSerial = in.SampleSerial
	}
	allTimes, gameResults := r34ScalarInputs{}, r34ScalarInputs{}
	for id, a := range assets {
		if a.Definition == nil {
			continue
		}
		tm, ok := times[id]
		var pub *mdx.ModelPublication
		if a.Ribbon != nil {
			if rt == nil {
				t.Fatal("R39真实Ribbon缺owner runtime")
			}
			pub = rt.Publications[rt.Objects[id]]
			if pub == nil {
				t.Fatal("R39真实Ribbon缺同owner publication", id)
			}
			if pub.Info().PreviewGlobalElapsedMS != global {
				t.Fatal("R39共同owner的preview global与冻结头不同", id, pub.Info().PreviewGlobalElapsedMS, global)
			}
			tm, ok = pub.ClassicInput(255).Time, true
		}
		// publication的visual GLBS在自身正文中；不把preview global回填ClassicInput.Time。
		if !ok || a.Ribbon == nil && tm.GlobalElapsedMS != global {
			t.Fatal("R39冻结Time缺项或global不同域", id, tm, global)
		}
		allTimes[id] = r34ScalarBinding{asset: a.Key, source: a.SourceKey, time: tm}
		if a.Definition.Info().ScalarDomain == mdx.ClassicScalarGame {
			_, result := r34ScalarPrepare(t, a.Definition, nil, tm, 255, false, pub)
			info := result.Info()
			if info.DefinitionKey != a.Definition.Info().Key || info.Domain != mdx.ClassicScalarGame || info.Time != tm || info.Opacity != 255 || info.HasPublication != (pub != nil) {
				t.Fatal("R39真实标量结果来源或时基不符", id, info)
			}
			gameResults[id] = r34ScalarBindingFor(a, result)
		}
	}
	in.Times, in.ScalarResults = allTimes, gameResults
	poses, err := r39OrdinaryNodePoses(r, in)
	if err != nil {
		t.Fatal("R39普通节点姿态准备失败", err)
	}
	in.NodePoses = poses
	return in
}

// 重封当前事件并以当前世界矩阵和相机生成真实普通pose；ScalarResult保持不可变。
func R39TestNextInput(r *Renderer, in ModelFrameInput) ModelFrameInput {
	in.DocID, in.SimulationRevision, in.SampleSerial = r.scene.docID, r.modelState.SimulationRevision, r.lastSampleSerial+1
	if in.ModelPublications == nil {
		in.PosePublishSerial = in.SampleSerial
	}
	poses, err := r39OrdinaryNodePoses(r, in)
	if err != nil {
		in.NodePoses = r39NodePoseFailure{err}
	} else {
		in.NodePoses = poses
	}
	return in
}

type R39GEOSRecordFact struct {
	Object         ObjectID
	Asset          AssetKey
	Source         LogicalSourceKey
	FullKey        mdx.ClassicDefinitionKey
	Geo            uint32
	Words          [6]uint32
	CenterBits     [3]uint32
	MaterialDomain mdx.ClassicMaterialDomain
}
type R39GEOSRunFact struct {
	Object                    ObjectID
	Geo, Layer, TextureID     uint32
	Texture                   AssetKey
	Geometry, Bindings, Image rendering.SceneResourceRef
	Packed                    uint32
	Descriptor                [6]uint32
}
type R39GEOSPacketFact struct {
	Identity          FrameIdentity
	ModelSampleHash   AssetKey
	Stats             ModelFrameStats
	Prefix, Sorted    []R39GEOSRecordFact
	Runs              []R39GEOSRunFact
	TotalRuns         int
	ModelStorageBytes uint64
}

// 只在CaptureSceneFrame的同token冻结时读当前正文；把完整identity和实际上传一起留给回执核对。
func R39TestInspectPacket(r *Renderer, p rendering.SceneFramePacket) (R39GEOSPacketFact, error) {
	var out R39GEOSPacketFact
	f := r.modelFrame
	if f == nil || p.Identity.Scene != r.sceneID || len(p.Passes) != 1 {
		return out, ErrConflict
	}
	r.mu.Lock()
	progress := r.progress[p.Identity.Token]
	if progress != nil {
		out.Identity, out.ModelSampleHash = progress.identity, progress.receipt.ModelSampleHash
	}
	r.mu.Unlock()
	if progress == nil || !sameIdentity(out.Identity, p.Identity) || out.Identity.SampleSerial != f.sample || out.ModelSampleHash != f.hash {
		return out, ErrConflict
	}
	out.Stats, out.TotalRuns = f.stats, len(p.Passes[0].Runs)
	records := map[*sampledGeoset]R39GEOSRecordFact{}
	for _, q := range f.q24 {
		if q.geo == nil {
			return out, ErrConflict
		}
		g := q.geo
		fact := R39GEOSRecordFact{Object: g.object.object.ID, Asset: g.source.asset.Key, Source: g.source.asset.SourceKey, FullKey: g.source.asset.Definition.Info().Key, Geo: uint32(g.index), Words: q.words, MaterialDomain: g.source.asset.Definition.Info().MaterialDomain}
		for i, v := range g.source.gpu.data.Geosets[g.index].SortCenter {
			fact.CenterBits[i] = math.Float32bits(v)
		}
		records[g] = fact
		out.Sorted = append(out.Sorted, fact)
	}
	for _, g := range f.geos {
		if fact, ok := records[g]; ok {
			out.Prefix = append(out.Prefix, fact)
		}
	}
	storage := map[rendering.SceneResourceRef]bool{}
	observer, ok := r.resources.(*r29BindingObserver)
	if !ok {
		return out, ErrConflict
	}
	for _, run := range p.Passes[0].Runs {
		if run.PushBytes != 96 {
			continue
		}
		var found *sampledGeoset
		for _, g := range f.geos {
			if g.source.gpu.geosets[g.index].geometry == run.Geometry {
				if found != nil {
					return out, ErrConflict
				}
				found = g
			}
		}
		// 地表/SHD也用96B push；按实际geometry识别GEOS，其余由完整run总数核。
		if found == nil {
			continue
		}
		if len(found.layers) != 1 || uint64(run.PushOffset)+96 > uint64(len(p.Passes[0].Push)) {
			return out, ErrConflict
		}
		g, layer := found, found.layers[0].draw
		fact := R39GEOSRunFact{Object: g.object.object.ID, Geo: uint32(g.index), Layer: layer.source.ID, Texture: layer.texture[0], Geometry: run.Geometry, Bindings: run.Bindings, Packed: binary.LittleEndian.Uint32(p.Passes[0].Push[run.PushOffset+16:]), Descriptor: layer.descriptor}
		textureIDs := 0
		for id, binding := range g.source.textures {
			if binding.Texture == fact.Texture && r.scene.modelTokens.textures[binding.SourceKey] == layer.descriptor[3] {
				fact.TextureID = id
				textureIDs++
			}
		}
		if textureIDs != 1 {
			return out, ErrConflict
		}
		desc, ok := observer.bindings[run.Bindings]
		if !ok {
			return out, ErrConflict
		}
		images := 0
		for _, image := range desc.Images {
			if image.Binding == 1 {
				images++
				fact.Image = image.Image
			}
		}
		if images != 1 || fact.Image != r.scene.textures[fact.Texture] {
			return out, ErrConflict
		}
		known := false
		for _, page := range r.modelPages {
			for key, ref := range page.bindings {
				if ref != run.Bindings {
					continue
				}
				known = true
				storage[key.data.Resource] = true
				at := uint64(binary.LittleEndian.Uint32(p.Passes[0].Push[run.PushOffset:])) * 4
				matched := false
				for _, upload := range p.Uploads {
					if upload.Target.Resource != key.data.Resource {
						continue
					}
					if upload.Revision != f.sample || at+uint64(len(g.groups))*48 > uint64(len(upload.Source)) {
						return out, ErrConflict
					}
					for i, group := range g.groups {
						for j, value := range group {
							if binary.LittleEndian.Uint32(upload.Source[at+uint64(i)*48+uint64(j)*4:]) != math.Float32bits(value) {
								return out, ErrConflict
							}
						}
					}
					matched = true
				}
				if !matched {
					return out, ErrConflict
				}
			}
		}
		if !known || run.InstanceCount != 1 || run.IndexCount == 0 {
			return out, ErrConflict
		}
		out.Runs = append(out.Runs, fact)
	}
	for _, upload := range p.Uploads {
		if storage[upload.Target.Resource] {
			out.ModelStorageBytes += uint64(len(upload.Source))
		}
	}
	return out, nil
}

func r39Class(word uint32) string {
	if word&0x7f800000 != 0x7f800000 {
		return "finite"
	}
	if word&0x7fffff != 0 {
		return "nan"
	}
	if word>>31 != 0 {
		return "negative_inf"
	}
	return "positive_inf"
}
func r39CheckWord(t testing.TB, id string, got, want uint32, class string) {
	t.Helper()
	if class == "" || r39Class(got) != class || class != "nan" && got != want {
		t.Fatalf("R39 %s bits=%08x/%s want=%08x/%s", id, got, r39Class(got), want, class)
	}
}
func r39CaseSource(c r39SortCase, domain [3]uint8) R39GEOSSource {
	return R39GEOSSource{ID: c.ID, SourceBase64: c.SourceBase64, SourceBytes: c.SourceBytes, AssetByte: 210, MaterialDomain: mdx.ClassicMaterialDomain(domain[0]), ScalarDomain: mdx.ClassicScalarDomain(domain[1]), NodeDomain: mdx.ClassicNodeDomain(domain[2]), Bindings: []R39GEOSBinding{{TextureID: 0, Texture: "cpu", SamplerFlags: 2}}}
}
func r39CPUTextures() []R39GEOSTexture {
	return []R39GEOSTexture{{ID: "cpu", Width: 1, Height: 1, SamplerFlags: 2, RGBABase64: []byte{255, 0, 0, 255}}}
}
func r39Scene(t testing.TB, a ModelAsset, textures []R39GEOSTexture) InitialScene {
	t.Helper()
	s := r30Scene(a)
	s.Textures = append(s.Textures[:1:1], R39TestTextureAssets(t, textures)...)
	return s
}
func r39CasePrepare(t testing.TB, c r39SortCase, domain [3]uint8) (*Renderer, InitialScene, ModelAsset, ModelFrameInput) {
	t.Helper()
	textures := r39CPUTextures()
	a := R39TestCompileAsset(t, r39CaseSource(c, domain), textures)
	s := r39Scene(t, a, textures)
	s.Objects[0].World = c.World
	r, _ := r13Open(t, s)
	view := r.view
	view.Revision++
	view.NativeCamera.Eye = c.Eye
	view.NativeCamera.Target = [3]float32{c.Eye[0], c.Eye[1], c.Eye[2] - 1}
	if err := r.SetView(view); err != nil {
		t.Fatal(err)
	}
	R29TestObserveUVBindings(r)
	in := R39TestFrozenInput(t, r, map[ObjectID]ModelAsset{{1, 1}: a}, map[ObjectID]mdx.ClassicTime{{1, 1}: c.Time}, c.Time.GlobalElapsedMS, nil)
	return r, s, a, in
}

// 六个直接子沿真实compile/Prepare/packet，不在expected侧调用被测核或CRT。
func TestR39GameGEOSSortKeyConsumersAndIdentity(t *testing.T) {
	cases := r39ReadCases(t)
	t.Run("finite_native_stores_and_legacy", func(t *testing.T) {
		for _, c := range cases {
			if !c.LegacyHasCenter {
				continue
			}
			for _, domain := range [][3]uint8{{1, 1, 1}, {0, 0, 0}, {1, 0, 0}} {
				r, _, a, in := r39CasePrepare(t, c, domain)
				if err := r.PrepareModelFrame(in); err != nil {
					t.Fatal("合法源未达真实producer", c.ID, domain, err)
				}
				if len(r.modelFrame.q20) != 0 || len(r.modelFrame.q24) != 1 {
					t.Fatal("普通GEOS未达24B", c.ID)
				}
				q := r.modelFrame.q24[0]
				bits, class := c.LegacyDistanceBits, c.LegacyDistanceClass
				if domain[0] == 1 {
					bits, class = c.GameDistanceBits, c.GameDistanceClass
					p, d := gameGEOSSortKey(war3World(c.World), a.Definition.ExportGeometry().Geosets[0].SortCenter, c.Eye)
					for i, value := range p {
						r39CheckWord(t, c.ID+"/point", math.Float32bits(value), c.GamePointBits[i], c.GamePointClasses[i])
					}
					r39CheckWord(t, c.ID+"/distance-store", math.Float32bits(d), bits, class)
				}
				r39CheckWord(t, c.ID+"/queue", q.words[2], bits, class)
				packet := r13Freeze(t, r)
				fact, err := R39TestInspectPacket(r, packet)
				if err != nil || len(fact.Runs) != 1 || fact.ModelStorageBytes != 192 {
					t.Fatal("排序值未到实际层draw/冻结页", c.ID, err, fact)
				}
				r30FinishFrame(r, packet)
			}
		}
	})
	t.Run("trusted_center_ieee_and_queue_words", func(t *testing.T) {
		for _, c := range cases {
			if c.LegacyHasCenter {
				continue
			}
			r, _, a, in := r39CasePrepare(t, c, [3]uint8{1, 1, 1})
			geo := a.Definition.ExportGeometry().Geosets[0]
			if !geo.HasSortCenter {
				t.Fatal("有限raw派生中心被丢弃", c.ID)
			}
			for i, value := range geo.SortCenter {
				r39CheckWord(t, c.ID+"/center", math.Float32bits(value), c.GameCenterBits[i], c.GameCenterClasses[i])
			}
			if err := r.PrepareModelFrame(in); err != nil {
				t.Fatal("可信内部IEEE未到消费", c.ID, err)
			}
			q := r.modelFrame.q24[0]
			r39CheckWord(t, c.ID, q.words[2], c.GameDistanceBits, c.GameDistanceClass)
			if q.words[0] != 0 || q.words[3] != q.geo.object.geoTokens[0] || q.words[4] != 0 || q.words[5] != 0 || len(q.bytes()) != 24 {
				t.Fatal("内部IEEE改写原24B/kind/token", q.words)
			}
			p := r13Freeze(t, r)
			if fact, err := R39TestInspectPacket(r, p); err != nil || len(fact.Runs) != 1 || fact.Sorted[0].Words != q.words {
				t.Fatal("内部IEEE未原位跨冻结包", err, fact)
			}
			r30FinishFrame(r, p)
			legacy, _, old, oldInput := r39CasePrepare(t, c, [3]uint8{0, 0, 0})
			if old.Definition.ExportGeometry().Geosets[0].HasSortCenter {
				t.Fatal("Legacy有限结果资格改变", c.ID)
			}
			if err := legacy.PrepareModelFrame(oldInput); !errors.Is(err, ErrInvalidInput) {
				t.Fatal("Legacy原透明中心门未保持", c.ID, err)
			}
		}
	})
	t.Run("ordinary_derived_and_prefix_order", func(t *testing.T) {
		for _, c := range cases {
			r, s, a, in := r39CasePrepare(t, c, [3]uint8{1, 1, 1})
			if err := r.PrepareModelFrame(in); err != nil {
				t.Fatal(err)
			}
			words := r.modelFrame.q24[0].words
			r30FinishFrame(r, r13Freeze(t, r))
			s.Objects = nil
			derived, _ := r13Open(t, s)
			R29TestObserveUVBindings(derived)
			view := r.view
			if err := derived.SetView(view); err != nil {
				t.Fatal(err)
			}
			binding := in.ScalarResults.(r34ScalarInputs)[ObjectID{1, 1}]
			d := DerivedModelFrame{ModelInstanceID: 101, Generation: 1, Asset: a.Key, SourceKey: a.SourceKey, World: c.World, Appearance: classicFixtureAppearance(), Time: c.Time, DrawOrdinal: 7, ScalarResult: binding.result}
			din := ModelFrameInput{DocID: s.DocID, SimulationRevision: derived.modelState.SimulationRevision, SampleSerial: derived.lastSampleSerial + 1, PosePublishSerial: derived.lastSampleSerial + 1, GlobalElapsedMS: c.Time.GlobalElapsedMS}
			poseKey := mdx.RibbonModelKey{DocID: din.DocID, ModelInstanceID: d.ModelInstanceID, Generation: d.Generation}
			pose, err := r39PrepareNodePose(derived, din, a, poseKey, false, d.Time, d.World)
			if err != nil {
				t.Fatal("R39派生节点姿态准备失败", c.ID, err)
			}
			d.NodePose = pose
			din.DerivedModels = []DerivedModelFrame{d}
			if err := derived.PrepareModelFrame(din); err != nil {
				t.Fatal("真正派生目录/ScalarResult未达同producer", c.ID, err)
			}
			if len(derived.modelFrame.q24) != 1 {
				t.Fatal("派生漏普通24B", c.ID)
			}
			got := derived.modelFrame.q24[0].words
			if got[0] != words[0] || got[1] != words[1] || got[2] != words[2] || got[3] == 0 || got[4] != 0 || got[5] != 0 {
				t.Fatal("普通/派生键bits或原kind不同", c.ID, got, words)
			}
			r30FinishFrame(derived, r13Freeze(t, derived))
		}
		o := r39ReadGPUOracle(t)
		s, assets, times := r39OracleScene(t, o)
		r, _ := r13Open(t, s)
		R29TestObserveUVBindings(r)
		view := r.view
		view.Revision++
		view.NativeCamera.Eye = o.View.Eye
		view.NativeCamera.Target = o.View.Target
		view.NativeCamera.Direction = o.View.Direction
		if err := r.SetView(view); err != nil {
			t.Fatal(err)
		}
		if err := r.PrepareModelFrame(R39TestFrozenInput(t, r, assets, times, 900, nil)); err != nil {
			t.Fatal(err)
		}
		p := r13Freeze(t, r)
		fact, err := R39TestInspectPacket(r, p)
		if err != nil {
			t.Fatal(err)
		}
		r39CheckOraclePacket(t, o, fact)
		r30FinishFrame(r, p)
	})
	t.Run("snapshot_camera_world_and_old_packets", func(t *testing.T) {
		c := cases[0]
		r, _, _, in := r39CasePrepare(t, c, [3]uint8{1, 1, 1})
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal(err)
		}
		body := r.modelSnapshots.entries[ObjectID{1, 1}]
		old := r13Freeze(t, r)
		oldWords := r.modelFrame.q24[0].words
		var uploads [][]byte
		for _, upload := range old.Uploads {
			uploads = append(uploads, append([]byte(nil), upload.Source...))
		}
		view := r.view
		view.Revision++
		view.NativeCamera.Eye[0] = 17
		if err := r.SetView(view); err != nil {
			t.Fatal(err)
		}
		if err := r.PrepareModelFrame(R39TestNextInput(r, in)); err != nil {
			t.Fatal(err)
		}
		if r.modelSnapshots.entries[ObjectID{1, 1}] != body || r.Status().Models.ReusedSnapshots != 1 || r.modelFrame.q24[0].words[2] == oldWords[2] {
			t.Fatal("Eye重用body时未重建distance", r.Status().Models)
		}
		before := r.modelFrame
		bad := R39TestNextInput(r, in)
		bad.ScalarResults = r34ScalarInputs{}
		if err := r.PrepareModelFrame(bad); err == nil || r.modelFrame != before || r.modelSnapshots.entries[ObjectID{1, 1}] != body {
			t.Fatal("失败候选覆盖旧正文", err)
		}
		next := r13Freeze(t, r)
		for i, upload := range old.Uploads {
			if !bytes.Equal(upload.Source, uploads[i]) {
				t.Fatal("Eye或失败候选改写旧flight上传", i)
			}
		}
		r30FinishFrame(r, next)
		latest := *r.Status().LastPresented
		r30FinishFrame(r, old)
		if *r.Status().LastPresented != latest {
			t.Fatal("旧flight回调倒退新票据")
		}
		object := r.scene.objects[ObjectID{1, 1}].object
		moved := object
		moved.World[12] += 1
		if err := r.Apply(ChangeSet{DocID: r.scene.docID, BaseRevision: r.scene.revision, Revision: r.scene.revision + 1, Updated: []ObjectUpdate{{Before: object, After: moved, ChangeMask: ObjectChangePosition}}}); err != nil {
			t.Fatal(err)
		}
		if err := r.PrepareModelFrame(R39TestNextInput(r, in)); err != nil {
			t.Fatal(err)
		}
		if r.modelSnapshots.entries[ObjectID{1, 1}] == body || r.Status().Models.SamplerCalls != 1 {
			t.Fatal("真实World改变未触snapshot miss")
		}
		r30FinishFrame(r, r13Freeze(t, r))
	})
	t.Run("material_v2_source_pairs_and_warm_recovery", func(t *testing.T) {
		c := cases[0]
		r, s, a, in := r39CasePrepare(t, c, [3]uint8{1, 1, 1})
		base := LogicalSourceKey{210, 1}
		material := sha256.Sum256(append([]byte("game-geos-material-source-v3\x00\x01"), base[:]...))
		oldMaterial := sha256.Sum256(append([]byte("game-geos-material-source-v2\x00\x01"), base[:]...))
		if GameClassicMaterialSourceKey(base) != LogicalSourceKey(material) || material == oldMaterial {
			t.Fatal("M3 source标签未按协议改变")
		}
		legacy := R39TestCompileAsset(t, r39CaseSource(c, [3]uint8{0, 0, 0}), r39CPUTextures())
		legacy.Key = AssetKey{211}
		if !pairedClassicSourceKeys(a, legacy) || !pairedClassicSourceKeys(legacy, a) || a.Definition.Info().Key == legacy.Definition.Info().Key || a.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey {
			t.Fatal("具名配对/Legacy/SharedKey边改变")
		}
		old := a
		old.SourceKey = GameClassicNodeSourceKey(GameClassicScalarSourceKey(LogicalSourceKey(oldMaterial)))
		if pairedClassicSourceKeys(old, legacy) || modelCatalogHash([]ModelAsset{old}) == modelCatalogHash([]ModelAsset{a}) {
			t.Fatal("旧M2 source被当M3暖目录")
		}
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal(err)
		}
		words := r.modelFrame.q24[0].words
		r30FinishFrame(r, r13Freeze(t, r))
		warm := r29Recover(t, r, s)
		// r29Recover经r4Open重建默认相机；距离逐Prepare依Eye，比较完整字前恢复同一真实view。
		if err := warm.SetView(r.view); err != nil {
			t.Fatal(err)
		}
		if err := warm.PrepareModelFrame(R39TestNextInput(warm, in)); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(warm.scene.modelTokens, r.scene.modelTokens) {
			t.Fatal("M3暖恢复丢原token目录")
		}
		if warm.scene.modelCatalog != r.scene.modelCatalog {
			t.Fatal("M3暖恢复改变完整来源目录")
		}
		if warm.modelFrame.q24[0].words != words {
			t.Fatal("M3暖恢复同view未保完整排序字", warm.modelFrame.q24[0].words, words)
		}
		r30FinishFrame(warm, r13Freeze(t, warm))
	})
	t.Run("native_runs_and_fx_physical_slots", func(t *testing.T) {
		r, rt, a := r37MixedFixture(t)
		emitters := a.PRE2.PRE2Emitters()
		if len(emitters) != 1 || !emitters[0].Head || emitters[0].Tail || emitters[0].NativeFlags&12 != 4 {
			t.Fatal("R37原Head夹具的头尾资格改变", emitters)
		}
		pub := rt.Publications[101]
		if pub == nil || rt.Objects[ObjectID{1, 1}] != 101 {
			t.Fatal("真实FX fixture目录不是101")
		}
		in := R39TestFrozenInput(t, r, map[ObjectID]ModelAsset{{1, 1}: a}, nil, pub.Info().PreviewGlobalElapsedMS, rt)
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("真实publication/Scalar/FX未达consumer", err)
		}
		p := r13Freeze(t, r)
		fact, err := R37TestInspectNodePacket(r, p)
		// r13EmitterMDL只声明Head；8粒子各4顶点/6索引，不能套用Head+Tail的双quad期望。
		if err != nil || fact.PRE2Stats.LiveParticles != 8 || fact.PRE2Stats.Vertices != 32 || fact.PRE2Stats.Indices != 48 || fact.RibbonStats.Vertices != 20 || fact.RibbonStats.WordIndices != 6 || len(fact.Ribbon) != 1 {
			t.Fatal("排序模块缩了物理FX完整slot", err, fact)
		}
		for i, index := range fact.Ribbon[0].Indices {
			word, err := in.Ribbon.Index(0, uint32(i))
			if err != nil || index != uint32(word) {
				t.Fatal("真实原WORD片段改变", i, err)
			}
		}
		r30FinishFrame(r, p)
		pure := R37TestCompileAsset(t, r30Wire(t, r37NodeSource(true, true), 800), 235, false, true, true)
		ps, pure := r38RotationScene(pure)
		legacy := pure
		legacy.NodeDomain, legacy.SourceKey = mdx.ClassicNodeLegacy, LogicalSourceKey{235, 1}
		ps.Models, ps.Objects = []ModelAsset{pure, legacy}, nil
		physical, _ := r13Open(t, ps)
		left, right := physical.scene.modelSources[modelSourceID{pure.Key, pure.SourceKey}], physical.scene.modelSources[modelSourceID{legacy.Key, legacy.SourceKey}]
		if left == nil || right == nil || left.gpu != right.gpu || pure.PRE2.Info().Key != legacy.PRE2.Info().Key || pure.Ribbon.Info().Key != legacy.Ribbon.Info().Key {
			t.Fatal("纯FX原物理槽被排序域拆分")
		}
	})
}

func r39OracleScene(t testing.TB, o R39GEOSOracle) (InitialScene, map[ObjectID]ModelAsset, map[ObjectID]mdx.ClassicTime) {
	t.Helper()
	s := testScene(9)
	s.Models, s.Objects = nil, nil
	s.Textures = append(s.Textures[:1:1], R39TestTextureAssets(t, o.Textures)...)
	bySource := map[string]ModelAsset{}
	for _, source := range o.Sources {
		if _, ok := bySource[source.ID]; ok {
			t.Fatal("R39重复源ID", source.ID)
		}
		a := R39TestCompileAsset(t, source, o.Textures)
		bySource[source.ID] = a
		s.Models = append(s.Models, a)
	}
	assets, times := map[ObjectID]ModelAsset{}, map[ObjectID]mdx.ClassicTime{}
	for _, object := range o.Objects {
		a, ok := bySource[object.Source]
		if !ok {
			t.Fatal("R39对象源未驻留", object.Source)
		}
		id := ObjectID{object.Slot, 1}
		if _, ok := assets[id]; ok {
			t.Fatal("R39重复对象身份", id)
		}
		assets[id], times[id] = a, object.Time
		s.Objects = append(s.Objects, Object{ID: id, Asset: a.Key, ModelSourceKey: a.SourceKey, World: object.World, Appearance: classicFixtureAppearance()})
	}
	return s, assets, times
}

// 期望序完全来自A的完整9项手推，不在本函数中调用producer或CRT生成gold。
func r39CheckOraclePacket(t testing.TB, o R39GEOSOracle, fact R39GEOSPacketFact) {
	t.Helper()
	name := func(record R39GEOSRecordFact) string {
		for _, source := range o.Sources {
			if source.AssetByte == record.Asset[0] {
				return fmt.Sprintf("%s:%d", source.ID, record.Geo)
			}
		}
		t.Fatal("R39实际queue引用未知源", record.Asset)
		return ""
	}
	var prefix, sorted, runs []string
	for _, record := range fact.Prefix {
		prefix = append(prefix, name(record))
	}
	for _, record := range fact.Sorted {
		if record.Words[0] != 0 || record.Words[3] == 0 || record.Words[4] != 0 || record.Words[5] != 0 {
			t.Fatal("R39实际24B字段变形", record)
		}
		sorted = append(sorted, name(record))
	}
	for _, run := range fact.Runs {
		found := false
		for _, record := range fact.Sorted {
			if record.Object == run.Object && record.Geo == run.Geo {
				runs = append(runs, name(record))
				found = true
				break
			}
		}
		if !found {
			t.Fatal("R39真实draw缺对应24B", run)
		}
	}
	if !reflect.DeepEqual(prefix, o.Expected.Prefix) || !reflect.DeepEqual(sorted, o.Expected.Sorted) || !reflect.DeepEqual(runs, o.Expected.Sorted) || fact.Stats.Queue20Accepted != 0 || fact.Stats.Queue24Accepted != 9 || fact.ModelStorageBytes != 1728 || len(fact.Runs) != 9 || fact.TotalRuns != 13 {
		t.Fatal("R39完整prefix/CRT/真实run/冻结storage不等独立期望", prefix, sorted, runs, fact)
	}
}

func R39TestCheckOraclePacket(t testing.TB, o R39GEOSOracle, fact R39GEOSPacketFact) {
	r39CheckOraclePacket(t, o, fact)
}

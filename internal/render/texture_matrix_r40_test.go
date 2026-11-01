package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r40TXANLayerMetadata struct {
	LayerID, SourceLayer                    uint32
	TextureID, TextureAnimationID           int32
	CoordID, Shading, FilterMode, AlphaBits uint32
	Visibility                              uint8
}

type r40TXANCase struct {
	ID                                                             string
	SourceBase64                                                   []byte
	SourceBytes                                                    int
	Time                                                           mdx.ClassicTime
	GameMatrixBits, LegacyMatrixBits                               [12]uint32
	GameMatrixClasses, LegacyMatrixClasses                         [12]string
	LegacySampleOK, LegacyPrepareOK, DefaultUV, HasRibbon, HasPRE2 bool
	TextureAnimationID                                             int32
	LayerID                                                        uint32
	RawUV                                                          [2]float32
	MaterialID, SourceLayer, RibbonMaterialID                      uint32
	MaterialLayers                                                 []r40TXANLayerMetadata
	RibbonLayerCount                                               int
}

type R40TXANSource struct {
	R39GEOSSource
	MatrixBits         [12]uint32
	MatrixClasses      [12]string
	LayerID            uint32
	TextureAnimationID int32
	DefaultUV          bool
	UVBits             [2]uint32
	UVClasses          [2]string
}

type R40TXANOracle struct {
	SchemaVersion int
	Frozen        bool
	Sources       []R40TXANSource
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
		DistanceWords                                                             []uint32
	}
}

func r40OraclePath(t testing.TB, variable, leaf string) string {
	t.Helper()
	want, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r40-game-txan-20261029", "a", leaf))
	if err != nil {
		t.Fatal(err)
	}
	path := os.Getenv(variable)
	if path == "" {
		path = want
	}
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), want) {
		t.Fatal("R40只消费A固定独立oracle", path)
	}
	return path
}

func r40ReadCases(t testing.TB) []r40TXANCase {
	t.Helper()
	body, err := os.ReadFile(r40OraclePath(t, "TERRAIN_V3_R40_CPU_ORACLE_PATH", "cpu-expected-r1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var oracle struct {
		SchemaVersion int
		Frozen        bool
		Cases         []r40TXANCase
		ConsumerCases []r40TXANCase
	}
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Cases) != 20 || len(oracle.ConsumerCases) != 21 {
		t.Fatal("R40独立consumer目录不符", err)
	}
	seen := map[string]bool{}
	publicationCases := 0
	for _, c := range oracle.ConsumerCases {
		if c.ID == "" || seen[c.ID] || c.SourceBytes != len(c.SourceBase64) {
			t.Fatal("R40独立consumer源身份不符", c.ID)
		}
		seen[c.ID] = true
		if c.HasRibbon {
			publicationCases++
		}
	}
	if publicationCases != 1 {
		t.Fatal("R40真实publication夹具数不符")
	}
	return oracle.ConsumerCases
}

func R40TestReadGPUOracle(t testing.TB) R40TXANOracle {
	t.Helper()
	body, err := os.ReadFile(r40OraclePath(t, "TERRAIN_V3_R40_GPU_ORACLE_PATH", "gpu-expected-r0.json"))
	if err != nil {
		t.Fatal(err)
	}
	var o R40TXANOracle
	if err = json.Unmarshal(body, &o); err != nil || o.SchemaVersion != 1 || !o.Frozen || len(o.Sources) != 9 || len(o.Objects) != 9 || len(o.Controls) != 6 {
		t.Fatal("R40独立GPU目录不符", err)
	}
	return o
}

// 新测试只扩2x2纹理输入，仍使用真实ModelSampler/原flags目录；旧1x1助手保持。
func R40TestTextureAssets(t testing.TB, textures []R39GEOSTexture) []TextureAsset {
	t.Helper()
	var out []TextureAsset
	seen := map[string]bool{}
	for i, texture := range textures {
		if texture.ID == "" || seen[texture.ID] || texture.Width <= 0 || texture.Height <= 0 || texture.Width > 2 || texture.Height > 2 || len(texture.RGBABase64) != texture.Width*texture.Height*4 || i >= 100 {
			t.Fatal("R40独立纹理目录不符", texture.ID)
		}
		seen[texture.ID] = true
		out = append(out, TextureAsset{Key: AssetKey{byte(100 + i)}, ModelSampler: true, Sampling: SamplingExistingModel, NativeSamplerFlags: texture.SamplerFlags, Levels: []rendering.TextureMipRGBA{{Width: uint32(texture.Width), Height: uint32(texture.Height), Pixels: append([]byte(nil), texture.RGBABase64...)}}})
	}
	return out
}

// 复用三真实公开入口与逐TextureID强门；R39桥先验其历史协议，新oracle再核当前M3。
func R40TestCompileAsset(t testing.TB, source R40TXANSource, textures []R39GEOSTexture) ModelAsset {
	t.Helper()
	input := source.R39GEOSSource
	input.ExpectedFullKeyHex, input.ExpectedSharedKeyHex, input.ExpectedSourceKeyHex = "", "", ""
	a := R39TestCompileAsset(t, input, textures)
	info := a.Definition.Info()
	// A冻结的完整key与逻辑source是0.17.19时节点协议标记v2下的当前M3；R46（d160b60）起标记逐轮升到v7，
	// 实际Info与SourceKey已由R39TestCompileAsset按当前标记独立推得。此处用同一独立协议的v2版核冻结hex，
	// 不改oracle、不取被测值；SharedKey不含节点标记，仍按原式核实际值。
	_, frozen, _, _, frozenSource := r39MaterialProtocolNode(input, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}, 2)
	if source.ExpectedFullKeyHex != "" && frozen != r39Hex(t, source.ExpectedFullKeyHex) || source.ExpectedSharedKeyHex != "" && info.SharedKey != mdx.ClassicDefinitionKey(r39Hex(t, source.ExpectedSharedKeyHex)) || source.ExpectedSourceKeyHex != "" && frozenSource != r39Hex(t, source.ExpectedSourceKeyHex) {
		t.Fatal("R40当前M3不等A独立完整身份", source.ID)
	}
	geometry := a.Definition.ExportGeometry()
	if len(geometry.Geosets) != 1 || int(geometry.Geosets[0].MaterialID) >= len(geometry.Materials) {
		t.Fatal("R40真实单GEOS材质目录不符", source.ID)
	}
	material := geometry.Materials[geometry.Geosets[0].MaterialID]
	if len(material.Layers) != 1 || material.Layers[0].ID != source.LayerID || material.Layers[0].TextureAnimationID != source.TextureAnimationID || defaultClassicUV(a, material.Layers[0]) != source.DefaultUV {
		t.Fatal("R40真实LayerID/TAID/default不等冻结目录", source.ID, material)
	}
	return a
}

type R40TXANUVRunFact struct {
	Object       ObjectID
	Layer        uint32
	GeoToken     uint32
	Geometry, UV rendering.SceneResourceRef
	UVBytes      uint64
	Offsets      [2]uint32
	VertexCount  uint32
	Default      bool
	StageBits    [2][12]uint32
	StageClasses [2][12]string
}

type R40TXANPacketFact struct {
	GEOS                          R39GEOSPacketFact
	UV                            []R40TXANUVRunFact
	SourceUVBytes, DefaultUVBytes uint64
	DefaultBuffers                int
}

// 事实只投影同一Capture的实际冻结上传；JSON不装裸NaN，也不从这些bits生成数学expected。
func R40TestInspectPacket(r *Renderer, p rendering.SceneFramePacket) (R40TXANPacketFact, error) {
	var out R40TXANPacketFact
	var err error
	out.GEOS, err = R39TestInspectPacket(r, p)
	if err != nil {
		return out, err
	}
	uv, err := R29TestInspectUVPacket(r, p)
	if err != nil {
		return out, err
	}
	out.SourceUVBytes, out.DefaultUVBytes, out.DefaultBuffers = uv.SourceUVBytes, uv.DefaultUVBytes, uv.DefaultBuffers
	for _, run := range uv.Runs {
		fact := R40TXANUVRunFact{Object: run.Object, Layer: run.Layer, Geometry: run.Geometry, UV: run.UV, UVBytes: run.UVBytes, Offsets: run.Offsets, VertexCount: run.VertexCount, Default: run.Default}
		object := r.scene.objects[run.Object]
		if object == nil || len(object.geoTokens) != 1 || object.geoTokens[0] == 0 {
			return out, ErrConflict
		}
		// 令牌来自冷实例目录，不从queue的word3反填；普通单GEOS夹具的归属在此独立连接。
		fact.GeoToken = object.geoTokens[0]
		for stage, matrix := range run.Matrices {
			for i, value := range matrix {
				fact.StageBits[stage][i] = math.Float32bits(value)
				fact.StageClasses[stage][i] = r39Class(fact.StageBits[stage][i])
			}
		}
		out.UV = append(out.UV, fact)
	}
	if len(out.UV) != len(out.GEOS.Runs) {
		return out, ErrConflict
	}
	return out, nil
}

func r40CheckMatrix(t testing.TB, label string, got, want [12]uint32, classes [12]string) {
	t.Helper()
	for i := range got {
		r39CheckWord(t, fmt.Sprintf("R40 %s[%d]", label, i), got[i], want[i], classes[i])
	}
}

func r40IdentityBits() [12]uint32 { return [12]uint32{0: 0x3f800000, 4: 0x3f800000, 8: 0x3f800000} }
func r40FiniteMatrix(classes [12]string) bool {
	for _, class := range classes {
		if class != "finite" {
			return false
		}
	}
	return true
}

func r40CaseSource(t testing.TB, c r40TXANCase, domain [3]uint8) (R40TXANSource, []R39GEOSTexture) {
	t.Helper()
	options := mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}
	qualified, err := mdx.CompileClassic(c.SourceBase64, options, mdx.ClassicMaterialGameD3D9)
	if err != nil {
		t.Fatal("R40独立raw未到真实材质准入", c.ID, err)
	}
	source := R40TXANSource{R39GEOSSource: R39GEOSSource{ID: c.ID, SourceBase64: c.SourceBase64, SourceBytes: c.SourceBytes, AssetByte: 210, MaterialDomain: mdx.ClassicMaterialDomain(domain[0]), ScalarDomain: mdx.ClassicScalarDomain(domain[1]), NodeDomain: mdx.ClassicNodeDomain(domain[2])}, LayerID: c.LayerID, TextureAnimationID: c.TextureAnimationID, DefaultUV: c.DefaultUV, MatrixBits: c.GameMatrixBits, MatrixClasses: c.GameMatrixClasses}
	if domain[0] == 0 {
		source.MatrixBits, source.MatrixClasses = c.LegacyMatrixBits, c.LegacyMatrixClasses
	}
	var textures []R39GEOSTexture
	for _, req := range qualified.TextureRequirements() {
		id := fmt.Sprintf("cpu-%d", req.TextureID)
		flags := uint32(2) | (req.Source.Flags&3)<<2
		source.Bindings = append(source.Bindings, R39GEOSBinding{TextureID: req.TextureID, Texture: id, SamplerFlags: flags})
		textures = append(textures, R39GEOSTexture{ID: id, Width: 2, Height: 2, SamplerFlags: flags, RGBABase64: []byte{16, 32, 64, 255, 144, 32, 64, 255, 16, 160, 64, 255, 144, 160, 64, 255}})
	}
	return source, textures
}

func r40PrepareCase(t testing.TB, c r40TXANCase, domain [3]uint8) (*Renderer, InitialScene, ModelAsset, ModelFrameInput) {
	t.Helper()
	source, textures := r40CaseSource(t, c, domain)
	a := R40TestCompileAsset(t, source, textures)
	s := r30Scene(a)
	s.Textures = append(s.Textures[:1:1], R40TestTextureAssets(t, textures)...)
	r, _ := r13Open(t, s)
	R29TestObserveUVBindings(r)
	in := R39TestFrozenInput(t, r, map[ObjectID]ModelAsset{{1, 1}: a}, map[ObjectID]mdx.ClassicTime{{1, 1}: c.Time}, c.Time.GlobalElapsedMS, nil)
	return r, s, a, in
}

func r40CheckCasePacket(t testing.TB, r *Renderer, c r40TXANCase, domain [3]uint8) rendering.SceneFramePacket {
	t.Helper()
	p := r13Freeze(t, r)
	fact, err := R40TestInspectPacket(r, p)
	if err != nil || len(fact.UV) != 1 {
		t.Fatal("R40真实两48B未达冻结packet", c.ID, err)
	}
	want, classes := c.GameMatrixBits, c.GameMatrixClasses
	if domain[0] == 0 {
		want, classes = c.LegacyMatrixBits, c.LegacyMatrixClasses
	}
	run := fact.UV[0]
	r40CheckMatrix(t, c.ID, run.StageBits[0], want, classes)
	if run.StageBits[1] != r40IdentityBits() || run.Layer != c.LayerID || run.Default != c.DefaultUV || len(fact.GEOS.Runs) != 1 || fact.GEOS.Runs[0].Descriptor[1] != 1 || fact.GEOS.Runs[0].Descriptor[2] != 0 {
		t.Fatal("R40实际stage1/LayerID/default/采样stage合同不符", c.ID, fact)
	}
	if len(r.modelFrame.geos) != 1 || len(r.modelFrame.geos[0].layers) != 1 {
		t.Fatal("R40独立raw未到单GEOS/单消费层")
	}
	if r37MatrixBits(r.modelFrame.geos[0].layers[0].draw.matrix[0]) != run.StageBits[0] {
		t.Fatal("R40 snapshot到page没有逐bits复制", c.ID)
	}
	return p
}

func r40GPUCase(o R40TXANOracle, index int) r40TXANCase {
	source, object := o.Sources[index], o.Objects[index]
	return r40TXANCase{ID: source.ID, SourceBase64: source.SourceBase64, SourceBytes: source.SourceBytes, Time: object.Time, GameMatrixBits: source.MatrixBits, GameMatrixClasses: source.MatrixClasses, LayerID: source.LayerID, TextureAnimationID: source.TextureAnimationID, DefaultUV: source.DefaultUV}
}

func r40PublicationConsumers(t *testing.T, cases []r40TXANCase) {
	t.Helper()
	var c r40TXANCase
	for _, candidate := range cases {
		if candidate.HasRibbon {
			c = candidate
			break
		}
	}
	layers := []r40TXANLayerMetadata{
		{LayerID: 2, SourceLayer: 0, TextureID: 2, TextureAnimationID: 0, CoordID: 0, Shading: 1, FilterMode: 0, AlphaBits: 0x3f800000, Visibility: 255},
		{LayerID: 3, SourceLayer: 1, TextureID: 1, TextureAnimationID: -1, CoordID: 0, Shading: 1, FilterMode: 2, AlphaBits: 0, Visibility: 0},
	}
	if c.ID != "publication_layer2" || c.LayerID != 2 || c.MaterialID != 1 || c.SourceLayer != 0 || c.HasPRE2 || c.RibbonMaterialID != 0 || c.RibbonLayerCount != 2 || c.TextureAnimationID != 0 || c.DefaultUV || !reflect.DeepEqual(c.MaterialLayers, layers) {
		t.Fatal("R40新版独立RIBB-only/mat1层2,3声明不符", c.ID, c.MaterialLayers)
	}
	// 此双层源只在真实publication专子消费；20数学case和九个GPU源仍保原单层强门。
	for _, domain := range [][3]uint8{{1, 1, 1}, {1, 0, 0}, {0, 0, 0}} {
		source, textures := r40CaseSource(t, c, domain)
		a := R39TestCompileAsset(t, source.R39GEOSSource, textures)
		geometry := a.Definition.ExportGeometry()
		if len(geometry.Geosets) != 1 || geometry.Geosets[0].MaterialID != c.MaterialID || len(geometry.Materials) != 2 || geometry.Materials[0].ID != c.RibbonMaterialID || len(geometry.Materials[0].Layers) != c.RibbonLayerCount || geometry.Materials[1].ID != c.MaterialID || len(geometry.Materials[1].Layers) != 2 {
			t.Fatal("R40原双材质/四层/GEOS与RIBB分域不符", domain)
		}
		for i, expected := range layers {
			layer := geometry.Materials[1].Layers[i]
			if layer.ID != expected.LayerID || layer.MaterialID != c.MaterialID || layer.SourceLayer != expected.SourceLayer || layer.TextureID != expected.TextureID || layer.TextureAnimationID != expected.TextureAnimationID || layer.CoordID != expected.CoordID || layer.Shading != expected.Shading || layer.FilterMode != expected.FilterMode || math.Float32bits(layer.StaticAlpha) != expected.AlphaBits || defaultClassicUV(a, layer) {
				t.Fatal("R40真实mat1双层字段不等独立wire", domain, layer)
			}
		}
		options := mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}
		quote, err := mdx.QuoteRibbonCompile(c.SourceBase64, options, 1<<26)
		if err != nil {
			t.Fatal(err)
		}
		a.Ribbon, err = mdx.CompileRibbonGame(c.SourceBase64, options, mdx.RibbonCompileBudget{MaxWorkspaceBytes: quote.WorkspacePeakUpper, MaxRetainedBytes: quote.RetainedUpper, MaxWorkSteps: quote.WorkStepsUpper})
		if err != nil {
			t.Fatal("R40实际RIBB源未到共同publication", err)
		}
		requirements := a.Ribbon.TextureRequirements()
		if len(requirements) != c.RibbonLayerCount || a.PRE2 != nil {
			t.Fatal("R40真实RIBB原两层或PRE2缺省不符")
		}
		seen := map[uint32]bool{}
		for _, req := range requirements {
			if req.SourceOrdinal != 0 || req.SourceLayer > 1 || seen[req.SourceLayer] || req.TextureID != int32(req.SourceLayer) {
				t.Fatal("R40 RIBB误绑新GEOS材质或重复源层", req)
			}
			seen[req.SourceLayer] = true
			found := false
			for _, binding := range a.Textures {
				if binding.TextureID != uint32(req.TextureID) {
					continue
				}
				if binding.NativeSamplerFlags != 2|(req.RawSamplerFlags&3)<<2 {
					t.Fatal("R40共同源RIBB sampler资格不符")
				}
				a.RibbonTextures = append(a.RibbonTextures, RibbonTextureBinding{req.SourceOrdinal, req.SourceLayer, req.ReplaceableID, binding})
				found = true
			}
			if !found {
				t.Fatal("R40真实RIBB逐TextureID目录缺项", req.TextureID)
			}
		}
		want, classes := c.GameMatrixBits, c.GameMatrixClasses
		if domain[0] == 0 {
			want, classes = c.LegacyMatrixBits, c.LegacyMatrixClasses
		}
		for _, derived := range []bool{false, true} {
			s := r30Scene(a)
			s.Textures = append(s.Textures[:1:1], R40TestTextureAssets(t, textures)...)
			if derived {
				s.Objects = nil
			}
			r, _ := r13Open(t, s)
			R29TestObserveUVBindings(r)
			rt := R16TestNewRuntime(t, s.DocID, []ModelAsset{a}, []uint64{101})
			R37TestPublish(t, rt, r, 101, identity(), uint32(c.Time.FrameMS), 3000, 900)
			var in ModelFrameInput
			if !derived {
				in = R39TestFrozenInput(t, r, map[ObjectID]ModelAsset{{1, 1}: a}, nil, 900, rt)
			} else {
				in = rt.Input(t, r)
				pub := rt.Publications[101]
				tm := pub.ClassicInput(255).Time
				var scalar *mdx.ClassicScalarResult
				if domain[1] == 1 {
					_, scalar = r34ScalarPrepare(t, a.Definition, nil, tm, 255, false, pub)
				}
				in.GlobalElapsedMS = 900
				in.DerivedModels = []DerivedModelFrame{{ModelInstanceID: 101, Generation: 1, Asset: a.Key, SourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance(), Time: tm, DrawOrdinal: 7, Publication: pub, ScalarResult: scalar}}
				in.RibbonDrawModels = []RibbonModelIdentity{{101, 1}}
			}
			pub := rt.Publications[101]
			actual := pub.ClassicInput(255)
			if actual.Time.FrameMS != c.Time.FrameMS || actual.Time.GlobalElapsedMS != 0 || pub.Info().PreviewGlobalElapsedMS != 900 || pub.Info().NodeDomain != a.NodeDomain || rt.PRE2 != nil {
				t.Fatal("R40视觉Time/preview clock/实际节点域或RIBB-only来源不符", domain, actual.Time, pub.Info())
			}
			if domain[1] == 1 {
				_, actual.Scalar = r34ScalarPrepare(t, a.Definition, nil, actual.Time, 255, false, pub)
			}
			sample, err := a.Definition.NewSampler().Sample(actual)
			if err != nil || len(sample.Layers) != 4 || len(sample.TextureMatrices) != 1 {
				t.Fatal("R40真实四层publication未达Sampler", domain, err)
			}
			for _, expected := range layers {
				layer := sample.Layers[expected.LayerID]
				if layer.LayerID != expected.LayerID || layer.TextureID != expected.TextureID || layer.TextureAnimationID != expected.TextureAnimationID || layer.Visibility != expected.Visibility || math.Float32bits(layer.RawAlpha) != expected.AlphaBits {
					t.Fatal("R40 Layer2可见/Layer3隐藏样本不符", domain, layer)
				}
			}
			r40CheckMatrix(t, "共同publication", r37MatrixBits(sample.TextureMatrices[0].Matrix), want, classes)
			if err := r.PrepareModelFrame(in); err != nil {
				t.Fatal("R40普通/真正派生同publication未达consumer", domain, derived, err)
			}
			if derived && (len(r.scene.order) != 0 || len(r.scene.derived) != 1) {
				t.Fatal("R40派生混入DOO目录或失去稳定101")
			}
			if len(r.modelFrame.geos) != 1 || len(r.modelFrame.geos[0].layers) != 2 {
				t.Fatal("R40 pub快照未保真实两层")
			}
			for i, expected := range layers {
				layer := r.modelFrame.geos[0].layers[i]
				if layer.draw.source.ID != expected.LayerID || layer.visibility != expected.Visibility {
					t.Fatal("R40 pub快照可见/隐藏层资格不符", domain, i)
				}
			}
			// 旧R39单层q24旁录不放宽；真实pub双层仅投影本packet实际唯一可见UV run。
			p := r13Freeze(t, r)
			uv, err := R29TestInspectUVPacket(r, p)
			var frozenIdentity FrameIdentity
			var frozenSampleHash AssetKey
			r.mu.Lock()
			progress := r.progress[p.Identity.Token]
			if progress != nil {
				frozenIdentity, frozenSampleHash = progress.identity, progress.receipt.ModelSampleHash
			}
			r.mu.Unlock()
			frame := r.modelFrame
			if err != nil || len(uv.Runs) != 1 || uv.Runs[0].Layer != c.LayerID || frame == nil || progress == nil || p.Identity.Scene != r.sceneID || !sameIdentity(frozenIdentity, p.Identity) || frozenIdentity.SampleSerial != frame.sample || frozenSampleHash != frame.hash {
				t.Fatal("R40共同pub冻结UV/Layer2/完整样本身份不符", domain, derived, err)
			}
			run := uv.Runs[0]
			r40CheckMatrix(t, "共同pub上传", r37MatrixBits(run.Matrices[0]), want, classes)
			if r37MatrixBits(run.Matrices[1]) != r40IdentityBits() || run.Default || run.VertexCount != 3 || run.UVBytes != 24 || run.Offsets != ([2]uint32{}) || r37MatrixBits(frame.geos[0].layers[0].draw.matrix[0]) != r37MatrixBits(run.Matrices[0]) {
				t.Fatal("R40共同pub上传/default/stage1或快照bits不符", domain)
			}
			matched := 0
			for _, draw := range p.Passes[0].Runs {
				if draw.Geometry != run.Geometry {
					continue
				}
				if draw.PushBytes != 96 || uint64(draw.PushOffset)+96 > uint64(len(p.Passes[0].Push)) {
					t.Fatal("R40共同pub实际push范围不符")
				}
				push := p.Passes[0].Push[draw.PushOffset : draw.PushOffset+96]
				if binary.LittleEndian.Uint32(push[24:]) != 1 || binary.LittleEndian.Uint32(push[28:]) != 0 {
					t.Fatal("R40共同pub实际stage启用字不符")
				}
				matched++
			}
			if matched != 1 {
				t.Fatal("R40 Layer3隐藏后未达唯一GEOS draw", domain, matched)
			}
			r30FinishFrame(r, p)
		}
	}
}

// 完整9条队列和每run实际48B均与事前oracle核对；特殊UV不推定GPU计算分类或颜色。
func R40TestCheckOraclePacket(t testing.TB, o R40TXANOracle, fact R40TXANPacketFact) {
	t.Helper()
	e, g := o.Expected, fact.GEOS
	if g.Stats.Queue20Collected != 0 || g.Stats.Queue20Accepted != 0 || g.Stats.Queue24Collected != 9 || g.Stats.Queue24Accepted != 9 || g.Stats.Queue20Truncated != 0 || g.Stats.Queue24Truncated != 0 || g.TotalRuns != e.TotalRuns || g.ModelStorageBytes != uint64(e.ModelStorageBytes) || len(g.Runs) != 9 || len(fact.UV) != 9 || len(e.DistanceWords) != 9 || fact.SourceUVBytes != 216 || fact.DefaultUVBytes != 24 || fact.DefaultBuffers != 1 {
		t.Fatal("R40实际完整queue/run/storage/UV容量不符", fact)
	}
	name := func(record R39GEOSRecordFact) (string, R40TXANSource, int) {
		for i, source := range o.Sources {
			if source.AssetByte == record.Asset[0] {
				return fmt.Sprintf("%s:%d", source.ID, record.Geo), source, i
			}
		}
		t.Fatal("R40实际queue引用未知源", record.Asset)
		return "", R40TXANSource{}, 0
	}
	tokens := map[ObjectID]uint32{}
	for _, uv := range fact.UV {
		if uv.GeoToken == 0 || tokens[uv.Object] != 0 {
			t.Fatal("R40冷目录令牌缺项或对象重复", uv)
		}
		tokens[uv.Object] = uv.GeoToken
	}
	checkRecord := func(record R39GEOSRecordFact) string {
		n, source, index := name(record)
		var owner ObjectID
		found := false
		for _, object := range o.Objects {
			if object.Source == source.ID {
				if found {
					t.Fatal("R40冻结来源被多个对象占用")
				}
				owner, found = ObjectID{object.Slot, 1}, true
			}
		}
		// 主extent全0、World I、EyeX=-2^-12；Game与Legacy原式都精确为距离平方2^-24。
		// 冻结hex是节点标记v2时的M3（R40TestCompileAsset已核）；队列记录带当前标记，按同一独立协议的当前版核。
		_, fullKey, _, _, sourceKey := r39MaterialProtocol(source.R39GEOSSource, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
		if !found || record.Object != owner || record.Asset != (AssetKey{source.AssetByte}) || record.Geo != 0 || record.CenterBits != ([3]uint32{}) || e.DistanceWords[index] != 0x33800000 || record.Words != ([6]uint32{0, uint32(index), e.DistanceWords[index], tokens[owner], 0, 0}) || tokens[owner] == 0 || record.MaterialDomain != source.MaterialDomain || record.FullKey != mdx.ClassicDefinitionKey(fullKey) || record.Source != LogicalSourceKey(sourceKey) {
			t.Fatal("R40完整24B/冷目录/对象/作者中心/当前M3归属不符", record)
		}
		return n
	}
	var prefix, sorted, runs []string
	for _, record := range g.Prefix {
		prefix = append(prefix, checkRecord(record))
	}
	for _, record := range g.Sorted {
		sorted = append(sorted, checkRecord(record))
	}
	for i, run := range g.Runs {
		var source R40TXANSource
		for _, object := range o.Objects {
			if object.Slot == run.Object.Slot {
				for _, candidate := range o.Sources {
					if candidate.ID == object.Source {
						source = candidate
					}
				}
			}
		}
		uv := fact.UV[i]
		if source.ID == "" || run.Geo != 0 || run.Layer != source.LayerID || uv.Layer != source.LayerID || uv.Object != run.Object || uv.Geometry != run.Geometry || uv.Default != source.DefaultUV || uv.VertexCount != 3 || uv.UVBytes != 24 || uv.Offsets != ([2]uint32{}) || run.Packed != 0xffffffff || run.Descriptor[1] != 1 || run.Descriptor[2] != 0 || run.Descriptor[5] != 2 || !run.Image.Valid() || uv.StageBits[1] != r40IdentityBits() {
			t.Fatal("R40真实draw/Layer1/两stage/UV/packed不符", run, uv)
		}
		r40CheckMatrix(t, source.ID, uv.StageBits[0], source.MatrixBits, source.MatrixClasses)
		bound := false
		for _, binding := range source.Bindings {
			if binding.TextureID != run.TextureID {
				continue
			}
			key, texture := r39TextureKey(t, binding.Texture, o.Textures)
			if run.Texture == key && texture.SamplerFlags == binding.SamplerFlags && binding.SamplerFlags == 2 && texture.ID == "grid" && texture.Width == 2 && texture.Height == 2 {
				bound = true
			}
		}
		if !bound {
			t.Fatal("R40实际TextureID/image未绑定独立2x2 grid", source.ID, run)
		}
		runs = append(runs, fmt.Sprintf("%s:%d", source.ID, run.Geo))
	}
	if !reflect.DeepEqual(prefix, e.Prefix) || !reflect.DeepEqual(sorted, e.Sorted) || !reflect.DeepEqual(runs, e.Sorted) {
		t.Fatal("R40完整9条prefix/sorted/实际draw序不等独立期望", prefix, sorted, runs)
	}
}

// 数学期望始终来自A独立oracle；额外跨层相等只证明同一实际正文的复制与生命周期。
func TestR40GameTXANConsumersAndIdentity(t *testing.T) {
	cases := r40ReadCases(t)
	t.Run("finite_matrix_and_texture_upload", func(t *testing.T) {
		count := 0
		for _, c := range cases {
			if c.HasRibbon || !r40FiniteMatrix(c.GameMatrixClasses) || c.DefaultUV {
				continue
			}
			for _, domain := range [][3]uint8{{1, 1, 1}, {1, 0, 0}, {0, 0, 0}} {
				if domain[0] == 0 && !c.LegacyPrepareOK {
					continue
				}
				r, _, _, in := r40PrepareCase(t, c, domain)
				if err := r.PrepareModelFrame(in); err != nil {
					t.Fatal("R40独立有限源未达实际Prepare", c.ID, domain, err)
				}
				r30FinishFrame(r, r40CheckCasePacket(t, r, c, domain))
				count++
			}
		}
		if count < 3 {
			t.Fatal("R40独立有限consumer目录不完整")
		}
	})
	t.Run("trusted_ieee_and_large_finite_uv", func(t *testing.T) {
		special, rejected := 0, 0
		for _, c := range cases {
			if c.HasRibbon || c.DefaultUV || r40FiniteMatrix(c.GameMatrixClasses) && c.LegacyPrepareOK {
				continue
			}
			for _, domain := range [][3]uint8{{1, 1, 1}, {1, 0, 0}} {
				r, _, _, in := r40PrepareCase(t, c, domain)
				if err := r.PrepareModelFrame(in); err != nil {
					t.Fatal("R40合法finite源的内部IEEE/大UV被拒", c.ID, domain, err)
				}
				r30FinishFrame(r, r40CheckCasePacket(t, r, c, domain))
			}
			special++
			source, textures := r40CaseSource(t, c, [3]uint8{0, 0, 0})
			a := R40TestCompileAsset(t, source, textures)
			_, err := a.Definition.NewSampler().Sample(mdx.ClassicSampleInput{Time: c.Time, InstanceWorld: identity(), Camera: testView().NativeCamera, Opacity: 255})
			if (err == nil) != c.LegacySampleOK {
				t.Fatal("R40 Legacy原Sample有限门改变", c.ID, err)
			}
			if c.LegacySampleOK {
				legacy, _, _, legacyIn := r40PrepareCase(t, c, [3]uint8{0, 0, 0})
				err = legacy.PrepareModelFrame(legacyIn)
				if (err == nil) != c.LegacyPrepareOK {
					t.Fatal("R40 Legacy原UV幅度门改变", c.ID, err)
				}
				if err == nil {
					r30FinishFrame(legacy, r40CheckCasePacket(t, legacy, c, [3]uint8{0, 0, 0}))
				}
			}
			if !c.LegacyPrepareOK {
				rejected++
			}
		}
		if special < 3 || rejected < 1 {
			t.Fatal("R40三类内部IEEE/大finite消费者缺项", special, rejected)
		}
	})
	t.Run("ordinary_derived_and_publication_proof", func(t *testing.T) {
		r40PublicationConsumers(t, cases)
	})
	t.Run("default_uv_entry_and_stage_one_reset", func(t *testing.T) {
		o := R40TestReadGPUOracle(t)
		c := r40GPUCase(o, 4)
		r, _, _, in := r40PrepareCase(t, c, [3]uint8{1, 1, 1})
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("R40 default自身无效TAID被错误解引用", err)
		}
		r30FinishFrame(r, r40CheckCasePacket(t, r, c, [3]uint8{1, 1, 1}))
		writer := strings.Replace(R29TestDefaultUVSource(5), "Translation 1 { DontInterp, 0:{0.75,0,0}, }", "Rotation 2 { Linear, 0:{0,0,1,1},1000:{0,0,1,1}, }", 1)
		entry, _, s := r29Open(t, writer)
		r29Prepare(t, entry, s.Models, 500)
		if len(entry.modelFrame.q20) != 0 || len(entry.modelFrame.q24) != 1 || entry.modelFrame.q24[0].words[0] != 0 {
			t.Fatal("R40新KTAR继承未达单个24B kind0 whole entry")
		}
		p := r13Freeze(t, entry)
		uv, err := R29TestInspectUVPacket(entry, p)
		if err != nil || len(uv.Runs) != 2 || uv.Runs[0].Default || !uv.Runs[1].Default {
			t.Fatal("R40新TXAN未达同entry写入/继承", err, uv)
		}
		for _, run := range uv.Runs {
			r40CheckMatrix(t, "新KTAR entry继承", r37MatrixBits(run.Matrices[0]), o.Sources[2].MatrixBits, o.Sources[2].MatrixClasses)
			if r37MatrixBits(run.Matrices[1]) != r40IdentityBits() {
				t.Fatal("R40默认继承启用了stage1")
			}
		}
		r30FinishFrame(entry, p)
	})
	t.Run("proof_snapshot_warm_and_old_flight", func(t *testing.T) {
		o := R40TestReadGPUOracle(t)
		c := r40GPUCase(o, 0)
		r, s, a, in := r40PrepareCase(t, c, [3]uint8{1, 1, 1})
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal(err)
		}
		first := r.modelSnapshots.entries[ObjectID{1, 1}]
		old := r40CheckCasePacket(t, r, c, [3]uint8{1, 1, 1})
		var uploads [][]byte
		for _, u := range old.Uploads {
			uploads = append(uploads, append([]byte(nil), u.Source...))
		}
		if err := r.PrepareModelFrame(R39TestNextInput(r, in)); err != nil || r.modelSnapshots.entries[ObjectID{1, 1}] != first || r.Status().Models.ReusedSnapshots != 1 {
			t.Fatal("R40相同TXAN proof未借成功snapshot", err)
		}
		r30FinishFrame(r, r13Freeze(t, r))
		nextTime := c.Time
		nextTime.FrameMS++
		nextInput := R39TestFrozenInput(t, r, map[ObjectID]ModelAsset{{1, 1}: a}, map[ObjectID]mdx.ClassicTime{{1, 1}: nextTime}, nextTime.GlobalElapsedMS, nil)
		if err := r.PrepareModelFrame(nextInput); err != nil {
			t.Fatal(err)
		}
		second := r.modelSnapshots.entries[ObjectID{1, 1}]
		if second == first || first.proof.Equivalent(second.proof) || r37MatrixBits(second.geos[0].layers[0].draw.matrix[0]) == r37MatrixBits(first.geos[0].layers[0].draw.matrix[0]) {
			t.Fatal("R40实际TXAN ratio改变仍误借旧正文")
		}
		before := r.modelFrame
		bad := R39TestNextInput(r, nextInput)
		bad.ScalarResults = r34ScalarInputs{}
		if err := r.PrepareModelFrame(bad); err == nil || r.modelFrame != before || r.modelSnapshots.entries[ObjectID{1, 1}] != second {
			t.Fatal("R40坏来源候选改写旧Ready/快照", err)
		}
		r30FinishFrame(r, r13Freeze(t, r))
		latest := *r.Status().LastPresented
		for i, u := range old.Uploads {
			if !bytes.Equal(u.Source, uploads[i]) {
				t.Fatal("R40新TXAN/失败候选改写旧flight", i)
			}
		}
		r30FinishFrame(r, old)
		if *r.Status().LastPresented != latest {
			t.Fatal("R40旧flight回调倒退新呈现")
		}
		warm := r29Recover(t, r, s)
		if err := warm.SetView(r.view); err != nil {
			t.Fatal(err)
		}
		if err := warm.PrepareModelFrame(R39TestNextInput(warm, in)); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(warm.scene.modelTokens, r.scene.modelTokens) || warm.scene.modelCatalog != r.scene.modelCatalog {
			t.Fatal("R40暖恢复丢M3源目录/token")
		}
		r30FinishFrame(warm, r40CheckCasePacket(t, warm, c, [3]uint8{1, 1, 1}))
	})
	t.Run("material_v3_source_and_legacy_identity", func(t *testing.T) {
		o := R40TestReadGPUOracle(t)
		source := o.Sources[0]
		game := R40TestCompileAsset(t, source, o.Textures)
		legacySource := source
		legacySource.MaterialDomain, legacySource.ScalarDomain, legacySource.NodeDomain = 0, 0, 0
		legacySource.ExpectedFullKeyHex, legacySource.ExpectedSharedKeyHex, legacySource.ExpectedSourceKeyHex = "", "", ""
		legacy := R40TestCompileAsset(t, legacySource, o.Textures)
		legacy.Key = AssetKey{211}
		if !pairedClassicSourceKeys(game, legacy) || !pairedClassicSourceKeys(legacy, game) || game.Definition.Info().Key == legacy.Definition.Info().Key || game.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey || game.RuntimeSourceKey != legacy.RuntimeSourceKey {
			t.Fatal("R40 M3/Legacy/Shared/Runtime/具名边改变")
		}
		base := [32]byte(r39Hex(t, source.LegacySourceKeyHex))
		oldMaterial := sha256.Sum256(append([]byte("game-geos-material-source-v2\x00\x01"), base[:]...))
		old := game
		old.SourceKey = GameClassicNodeSourceKey(GameClassicScalarSourceKey(LogicalSourceKey(oldMaterial)))
		if pairedClassicSourceKeys(old, legacy) || modelCatalogHash([]ModelAsset{old}) == modelCatalogHash([]ModelAsset{game}) {
			t.Fatal("R40历史M2被当当前M3或目录同体")
		}
		materialSource := source
		materialSource.ScalarDomain, materialSource.NodeDomain = 0, 0
		materialSource.ExpectedFullKeyHex, materialSource.ExpectedSharedKeyHex, materialSource.ExpectedSourceKeyHex = "", "", ""
		material := R40TestCompileAsset(t, materialSource, o.Textures)
		if material.Definition.Info().MaterialDomain != mdx.ClassicMaterialGameD3D9 || material.Definition.Info().NodeDomain != mdx.ClassicNodeLegacy || material.Definition.Info().ScalarDomain != mdx.ClassicScalarLegacy || material.Definition.Info().SharedKey != game.Definition.Info().SharedKey {
			t.Fatal("R40真100入口被Node/Scalar域偷换")
		}
	})
}

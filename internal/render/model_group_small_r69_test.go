package render

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type R69GroupControl struct {
	Case          string
	RGBA, OldRGBA [4]byte
	Pixels        [][2]int
}

type R69GroupOracle struct {
	SchemaVersion                                       int
	Policy, Version, Source, OverflowSource             string
	Time, NextTime                                      mdx.ClassicTime
	World                                               [16]float32
	NodeWorlds, NextNodeWorlds                          [4][12]string
	OverflowNodeWorlds                                  [2][12]string
	GroupM, NextGroupM, GroupI, OldGroupM, SingleNormal [12]string
	OverflowGroupM, OverflowOldGroupM                   [12]string
	OverflowNormalLinearClasses                         [9]string
	Vertices                                            [2][3][3]float32
	Joints                                              [2][3]int32
	RegisteredIndices                                   [3]uint32
	ModelStorageBytes                                   uint64
	Width, Height                                       int
	View, Projection                                    [16]float32
	Eye, Target, Direction                              [3]float32
	Clear                                               [4]float32
	NewScreenTriangles, OldScreenTriangles              [2][3][2]float64
	Tolerance                                           [4]byte
	Controls                                            []R69GroupControl
	SceneCount, ImageCopyCount, CheckedPixels           int
	NativePixelGold                                     bool
}

// 唯一来源与预期均在首个测试函数之前独立冻结。
func R69TestReadOracle(t testing.TB) (R69GroupOracle, string) {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R69_EXPECTED_PATH")
	expected, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r69-native-render-bridge-20261030", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), expected) {
		t.Fatal("R69缺根冻结的唯一新预期路径", path, err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("R69独立预期不可读", err)
	}
	var o R69GroupOracle
	if err = json.Unmarshal(body, &o); err != nil {
		t.Fatal("R69独立预期解析失败", err)
	}
	if o.SchemaVersion != 1 || o.Policy != "r69-game-small-group-independent-r0" || o.Version != "0.17.43" || o.Source == "" || o.OverflowSource == "" ||
		o.Time != (mdx.ClassicTime{Sequence: 0, FrameMS: 0, GlobalElapsedMS: 0}) ||
		o.NextTime != (mdx.ClassicTime{Sequence: 0, FrameMS: 500, GlobalElapsedMS: 0}) || o.World != identity() ||
		o.Width != 512 || o.Height != 512 || o.SceneCount != 1 || o.ImageCopyCount != 1 || o.CheckedPixels != 6 || o.NativePixelGold || o.ModelStorageBytes != 432 {
		t.Fatal("R69独立来源、时基或规模不符", o.Policy, o.Version, o.Time, o.NextTime)
	}
	if o.View != ([16]float32{0: -1, 6: 1, 9: -1, 14: -1000, 15: 1}) || o.Projection != ([16]float32{0: 1, 5: -1, 10: -1.0 / 2000, 15: 1}) ||
		o.Eye != ([3]float32{0, 0, 1000}) || o.Target != ([3]float32{}) || o.Direction != ([3]float32{0, 0, -1}) ||
		o.Clear != ([4]float32{.1, .1, .1, 1}) || o.Tolerance != ([4]byte{1, 1, 1, 0}) {
		t.Fatal("R69独立相机或容差不符")
	}
	names := [6]string{"rigid_new_red", "palette_new_red", "rigid_new_green", "palette_new_green", "common_red", "ground_green"}
	points := [6][2]int{{420, 80}, {420, 336}, {280, 80}, {280, 336}, {350, 80}, {80, 400}}
	red, green := [4]byte{220, 20, 30, 255}, [4]byte{20, 180, 30, 255}
	colors := [6][4]byte{red, red, green, green, red, green}
	oldColors := [6][4]byte{green, green, red, red, red, green}
	if len(o.Controls) != len(names) {
		t.Fatal("R69独立控点数不符")
	}
	for i, control := range o.Controls {
		if control.Case != names[i] || control.RGBA != colors[i] || control.OldRGBA != oldColors[i] || len(control.Pixels) != 1 || control.Pixels[0] != points[i] {
			t.Fatal("R69独立控点或旧对照不符", control)
		}
	}
	native, previous, next := r62Words(t, o.GroupM), r62Words(t, o.OldGroupM), r62Words(t, o.NextGroupM)
	overflow, oldOverflow := r62Words(t, o.OverflowGroupM), r62Words(t, o.OverflowOldGroupM)
	if native[9] != 0 || previous[9] != 0x3eaaaaaa || next[9] != 0x3f2aaaaa || overflow[0] != 0x7f800000 || oldOverflow[0] != 0x7f000000 {
		t.Fatal("R69独立新旧组或时点差异不符")
	}
	return o, path
}

// 同一公开文本直接编译；极端缩放源另建普通实例，不伪造组或节点。
func R69TestCompileAsset(t testing.TB, o R69GroupOracle, overflow bool) ModelAsset {
	t.Helper()
	body, key, boneCount, geoCount := o.Source, byte(69), 4, 2
	if overflow {
		body, key, boneCount, geoCount = o.OverflowSource, 70, 2, 1
	}
	d, err := mdx.CompileClassicGameNodeArithmetic([]byte(body), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("R69公开MDL未到正式Game定义", err)
	}
	info, geometry := d.Info(), d.ExportGeometry()
	expectedSlots := []uint32{0, 1, 2, 3}
	if overflow {
		expectedSlots = []uint32{0, 1}
	}
	if !info.HasAnimationHandle || info.BoneCount != uint32(boneCount) || info.GeosetCount != uint32(geoCount) ||
		info.MaterialDomain != mdx.ClassicMaterialGameD3D9 || info.ScalarDomain != mdx.ClassicScalarGame || info.NodeDomain != mdx.ClassicNodeGameArithmetic ||
		!reflect.DeepEqual(geometry.BoneSlotToVisualNode, expectedSlots) || len(geometry.Geosets) != geoCount {
		t.Fatal("R69公开定义没有预期骨骼和GEOS", info, geometry.BoneSlotToVisualNode)
	}
	for i, geo := range geometry.Geosets {
		groups, members, joints, skin := []uint32{3}, []uint32{0, 1, 2}, []byte{0, 0, 0}, mdx.ClassicRigidWorld
		if overflow {
			groups, members = []uint32{2}, []uint32{0, 1}
		}
		if i == 1 {
			groups, members, joints, skin = []uint32{3, 1}, []uint32{0, 1, 2, 3}, []byte{0, 0, 1}, mdx.ClassicVertexGroups
		}
		if geo.SkinMode != skin || !reflect.DeepEqual(geo.MTGC, groups) || !reflect.DeepEqual(geo.MATS, members) ||
			!reflect.DeepEqual(geo.GNDX, joints) || len(geo.Vertices) != 9 || len(geo.Normals) != 9 || len(geo.Draws) != 1 || !reflect.DeepEqual(geo.Draws[0].Indices, []uint16{0, 1, 2}) {
			t.Fatal("R69实际皮肤、源WORD或矩阵组不同", i, geo)
		}
		for v := 0; v < 3; v++ {
			for axis := 0; axis < 3; axis++ {
				if math.Float32bits(geo.Normals[3*v+axis]) != math.Float32bits(([3]float32{0, 0, 1})[axis]) {
					t.Fatal("R69定义normal与源不同", i, v, axis)
				}
				if math.Float32bits(geo.Vertices[3*v+axis]) != math.Float32bits(o.Vertices[i][v][axis]) {
					t.Fatal("R69定义顶点与独立源不同", i, v, axis)
				}
			}
		}
	}
	a := ModelAsset{Key: AssetKey{key}, SourceKey: GameClassicNodeSourceKey(GameClassicScalarSourceKey(GameClassicMaterialSourceKey(LogicalSourceKey{key, 1}))), RuntimeSourceKey: LogicalSourceKey{key, 2}, NodeDomain: mdx.ClassicNodeGameArithmetic, Definition: d, NodePose: d.NodePoseDefinition()}
	if a.NodePose == nil || a.NodePose.Info().SampleNodeCount != uint32(boneCount) || a.NodePose.Info().Type3Count != uint32(boneCount) {
		t.Fatal("R69共同节点定义的采样骨骼数不同", boneCount)
	}
	for _, req := range d.TextureRequirements() {
		a.Textures = append(a.Textures, ModelTextureBinding{TextureID: req.TextureID, Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2 | (req.Source.Flags&3)<<2})
	}
	if len(a.Textures) != 1 || a.Textures[0].TextureID != 0 || a.Textures[0].NativeSamplerFlags != 2 {
		t.Fatal("R69纹理资格不同", a.Textures)
	}
	return a
}

func R69TestView(o R69GroupOracle, revision uint64) ViewState {
	return ViewState{Revision: revision, Width: uint32(o.Width), Height: uint32(o.Height), View: o.View, Projection: o.Projection, Clear: o.Clear, NativeCamera: mdx.ClassicCamera{Present: true, Eye: o.Eye, Target: o.Target, Direction: o.Direction}}
}

// 姿态身份和矩阵均读取真实同实例发布；不以组结果反推节点。
func R69TestCheckPose(t testing.TB, in ModelFrameInput, id ObjectID, a ModelAsset, o R69GroupOracle, viewRevision uint64, next, overflow bool) {
	t.Helper()
	if in.NodePoses == nil {
		t.Fatal("R69缺普通节点姿态")
	}
	pose, err := in.NodePoses.ResolveNodePoseResult(id, a.Key, a.SourceKey)
	if err != nil || pose == nil {
		t.Fatal("R69姿态来源不符", err)
	}
	tm := o.Time
	if next {
		tm = o.NextTime
	}
	info := pose.Info()
	camera := mdx.ClassicCamera{Present: true, Eye: o.Eye, Target: o.Target, Direction: o.Direction}
	if !info.Published || !info.Ordinary || info.NodeDomain != mdx.ClassicNodeGameArithmetic ||
		info.Key != (mdx.RibbonModelKey{DocID: in.DocID, ModelInstanceID: uint64(id.Slot) + 1, Generation: uint64(id.Generation)}) ||
		info.DocID != in.DocID || info.SampleSerial != in.SampleSerial || info.PosePublishSerial != in.PosePublishSerial ||
		info.CameraRevision != viewRevision || info.Time != tm || info.InstanceWorld != o.World || info.Camera != camera || info.DefinitionKey != a.NodePose.Info().Key {
		t.Fatal("R69普通姿态未绑定实例、时基和相机", info)
	}
	count := 4
	if overflow {
		count = 2
	}
	for i := 0; i < count; i++ {
		words := o.NodeWorlds[i]
		if next {
			words = o.NextNodeWorlds[i]
		}
		if overflow {
			words = o.OverflowNodeWorlds[i]
		}
		world, e := pose.NodeWorld(uint32(i))
		if e != nil || r37MatrixBits(world) != r62Words(t, words) {
			t.Fatal("R69真实节点矩阵不等独立字", i, world, e)
		}
		if overflow {
			for _, v := range world {
				if math.IsInf(float64(v), 0) || math.IsNaN(float64(v)) {
					t.Fatal("R69溢出前节点应有限", i, world)
				}
			}
		}
	}
}

// 找真实GEOS对应run和模型页；每个组字与事前表独立比较。
func r69CheckGroupRun(t testing.TB, r *Renderer, p rendering.SceneFramePacket, g *sampledGeoset, skin mdx.ClassicSkinMode, groups [][12]uint32) {
	t.Helper()
	var run *rendering.SceneDrawRun
	for i := range p.Passes[0].Runs {
		candidate := &p.Passes[0].Runs[i]
		if candidate.Geometry == g.source.gpu.geosets[g.index].geometry {
			if run != nil {
				t.Fatal("R69同GEOS出现多条模型run")
			}
			run = candidate
		}
	}
	if run == nil || run.IndexCount != 3 || run.InstanceCount != 1 || run.PushBytes != 96 || uint64(run.PushOffset)+96 > uint64(len(p.Passes[0].Push)) {
		t.Fatal("R69实际GEOS缺完整三角run", run)
	}
	push := p.Passes[0].Push[run.PushOffset : run.PushOffset+96]
	if binary.LittleEndian.Uint32(push[32:]) != uint32(skin) || binary.LittleEndian.Uint32(push[36:]) != uint32(len(groups)) {
		t.Fatal("R69实际run的skin或组数不同")
	}
	var data rendering.SceneResourceRef
	bindings := 0
	for _, page := range r.modelPages {
		for key, ref := range page.bindings {
			if ref == run.Bindings {
				bindings++
				data = key.data.Resource
			}
		}
	}
	if bindings != 1 || !data.Valid() {
		t.Fatal("R69模型页绑定不唯一", bindings)
	}
	at := uint64(binary.LittleEndian.Uint32(push[:4])) * 4
	uploads := 0
	for _, upload := range p.Uploads {
		if upload.Target.Resource != data {
			continue
		}
		uploads++
		if at+uint64(len(groups))*48 > uint64(len(upload.Source)) {
			t.Fatal("R69组超出实际页上传")
		}
		if skin != mdx.ClassicVertexGroups {
			normalAt := uint64(binary.LittleEndian.Uint32(push[4:])) * 4
			if normalAt+48 > uint64(len(upload.Source)) {
				t.Fatal("R69 normal超出实际页上传")
			}
			for word, value := range g.normal {
				atWord := normalAt + uint64(word)*4
				if got := binary.LittleEndian.Uint32(upload.Source[atWord : atWord+4]); got != math.Float32bits(value) {
					t.Fatal("R69单组normal未按实际值上传", word, got)
				}
			}
		}
		for group, matrix := range groups {
			for word, want := range matrix {
				start := at + uint64(group)*48 + uint64(word)*4
				if got := binary.LittleEndian.Uint32(upload.Source[start : start+4]); got != want {
					t.Fatalf("R69模型页组%d字%d为%08x，独立期望%08x", group, word, got, want)
				}
			}
		}
	}
	if uploads != 1 {
		t.Fatal("R69实际组页上传不唯一", uploads)
	}
}

// 同token独立核M/I、normal、来源、真实run和上传。
func R69TestCheckPacket(t testing.TB, r *Renderer, p rendering.SceneFramePacket, id ObjectID, a ModelAsset, o R69GroupOracle, next bool) R37NodePacketFact {
	t.Helper()
	fact, err := R37TestInspectNodePacket(r, p)
	if err != nil || len(fact.Geosets) != 2 || len(r.modelFrame.geos) != 2 || fact.ModelStorageBytes != o.ModelStorageBytes ||
		fact.Stats.SampledInstances != 1 || fact.Stats.NormalFallbackMatrices != 0 || fact.Stats.Queue20Collected != 2 ||
		fact.Stats.Queue20Accepted != 2 || fact.Stats.Queue20Truncated != 0 || fact.Stats.Queue24Collected != 0 || fact.Stats.Queue24Accepted != 0 {
		t.Fatal("R69快照、队列或模型页规模不同", err, fact)
	}
	versions, err := R30TestVersionFacts(r, p)
	if err != nil || len(versions) != 1 || versions[0].Object != id || versions[0].Asset != a.Key || versions[0].Source != a.SourceKey ||
		versions[0].Runtime != a.RuntimeSourceKey || versions[0].Info.Key != a.Definition.Info().Key {
		t.Fatal("R69真实packet来源身份不同", err, versions)
	}
	wantM, wantI, wantNormal := r62Words(t, o.GroupM), r62Words(t, o.GroupI), r62Words(t, o.SingleNormal)
	if next {
		wantM = r62Words(t, o.NextGroupM)
	}
	for i, g := range r.modelFrame.geos {
		skin, groups := mdx.ClassicRigidWorld, [][12]uint32{wantM}
		if i == 1 {
			skin, groups = mdx.ClassicVertexGroups, append(groups, wantI)
		}
		observed := fact.Geosets[i]
		if g.object.object.ID != id || g.index != i || !g.state.Visible || observed.Object != id || observed.NodeDomain != mdx.ClassicNodeGameArithmetic ||
			observed.Skin != skin || !observed.BoundsValid || observed.BoundsConservative || !observed.UploadedGroups || !reflect.DeepEqual(observed.Groups, groups) {
			t.Fatal("R69真实GEOS组或上传不等独立值", i, observed)
		}
		if i == 0 && (len(observed.Normal) != 1 || observed.Normal[0] != wantNormal) {
			t.Fatal("R69单组逆转置normal不同", observed.Normal)
		}
		r69CheckGroupRun(t, r, p, g, skin, groups)
	}
	uv, err := R29TestInspectUVPacket(r, p)
	if err != nil || uv.SourceUVBytes != 48 || uv.DefaultUVBytes != 0 || uv.DefaultBuffers != 0 || len(uv.Runs) != 2 {
		t.Fatal("R69纹理坐标及模型run未闭", err, uv)
	}
	for _, run := range uv.Runs {
		if run.Object != id || run.VertexCount != 3 || run.UVBytes != 24 || run.Default || run.Packed != 0xffffffff {
			t.Fatal("R69模型run材质或UV不同", run)
		}
	}
	return fact
}

func r69CheckOverflowPacket(t testing.TB, r *Renderer, p rendering.SceneFramePacket, id ObjectID, o R69GroupOracle) {
	t.Helper()
	fact, err := R37TestInspectNodePacket(r, p)
	if err != nil || len(fact.Geosets) != 1 || len(r.modelFrame.geos) != 1 || fact.ModelStorageBytes != 192 || fact.Stats.NormalFallbackMatrices != 0 {
		t.Fatal("R69 N2内部IEEE没有到冻结页", err, fact)
	}
	g, f := r.modelFrame.geos[0], fact.Geosets[0]
	want := r62Words(t, o.OverflowGroupM)
	if f.Object != id || f.NodeDomain != mdx.ClassicNodeGameArithmetic || f.Skin != mdx.ClassicRigidWorld ||
		!f.BoundsValid || !f.BoundsConservative || !f.UploadedGroups || !reflect.DeepEqual(f.Groups, [][12]uint32{want}) || len(f.Normal) != 1 {
		t.Fatal("R69 N2内部无穷、保守bounds或上传不同", f)
	}
	for i, class := range o.OverflowNormalLinearClasses {
		value := math.Float32frombits(f.Normal[0][i])
		switch class {
		case "+0":
			if math.Float32bits(value) != 0 {
				t.Fatal("R69 N2 normal零分类不同", i, f.Normal)
			}
		case "NaN":
			if !math.IsNaN(float64(value)) {
				t.Fatal("R69 N2 normal NaN分类不同", i, f.Normal)
			}
		default:
			t.Fatal("R69 N2独立normal分类无效", class)
		}
	}
	r69CheckGroupRun(t, r, p, g, mdx.ClassicRigidWorld, [][12]uint32{want})
}

func TestR69GameSmallGroupConsumers(t *testing.T) {
	o, _ := R69TestReadOracle(t)
	a := R69TestCompileAsset(t, o, false)
	scene := r30Scene(a)
	scene.Objects[0].World = o.World
	r, resources := r13Open(t, scene)
	R29TestObserveUVBindings(r)
	view := R69TestView(o, r.view.Revision+1)
	if err := r.SetView(view); err != nil {
		t.Fatal("R69独立相机未接纳", err)
	}
	id := ObjectID{1, 1}
	assets := map[ObjectID]ModelAsset{id: a}
	times := map[ObjectID]mdx.ClassicTime{id: o.Time}
	in := R37TestFrozenInput(t, r, assets, times, nil)
	R69TestCheckPose(t, in, id, a, o, view.Revision, false, false)
	if err := r.PrepareModelFrame(in); err != nil {
		t.Fatal("R69帧0未进入真实采样", err)
	}
	model := r.scene.models[a.Key]
	if model == nil || len(model.geosets) != 2 {
		t.Fatal("R69缺两个实际登记GEOS")
	}
	for i, geo := range model.geosets {
		geometry, ok := resources.geometry[geo.geometry]
		if !ok || len(geometry.vertices) != 3 || !reflect.DeepEqual(geometry.indices, o.RegisteredIndices[:]) {
			t.Fatal("R69真实登记索引或顶点数不同", i, geometry)
		}
		for j, vertex := range geometry.vertices {
			for axis, want := range o.Vertices[i][j] {
				if math.Float32bits(vertex.Normal[axis]) != math.Float32bits(([3]float32{0, 0, 1})[axis]) {
					t.Fatal("R69登记normal不同", i, j, axis)
				}
				if math.Float32bits(vertex.Position[axis]) != math.Float32bits(want) {
					t.Fatal("R69登记顶点不同", i, j, axis)
				}
			}
			if vertex.JointIds[0] != o.Joints[i][j] {
				t.Fatal("R69登记joint不同", i, j, vertex.JointIds)
			}
		}
	}
	old := r13Freeze(t, r)
	R69TestCheckPacket(t, r, old, id, a, o, false)
	var oldUploads [][]byte
	for _, upload := range old.Uploads {
		oldUploads = append(oldUploads, append([]byte(nil), upload.Source...))
	}
	oldPush := append([]byte(nil), old.Passes[0].Push...)
	before, cached := r.modelFrame, r.modelSnapshots.entries[id]
	bad := R37TestFrozenInput(t, r, assets, times, nil)
	bad.ScalarResults = r34ScalarInputs{}
	if err := r.PrepareModelFrame(bad); err == nil || r.modelFrame != before || r.modelSnapshots.entries[id] != cached {
		t.Fatal("R69失败候选覆盖了已提交快照", err)
	}
	times[id] = o.NextTime
	nextInput := R37TestFrozenInput(t, r, assets, times, nil)
	R69TestCheckPose(t, nextInput, id, a, o, view.Revision, true, false)
	if err := r.PrepareModelFrame(nextInput); err != nil {
		t.Fatal("R69帧500未进入真实采样", err)
	}
	next := r13Freeze(t, r)
	R69TestCheckPacket(t, r, next, id, a, o, true)
	if !bytes.Equal(old.Passes[0].Push, oldPush) {
		t.Fatal("R69新样本改写旧flight push")
	}
	for i, upload := range old.Uploads {
		if !bytes.Equal(upload.Source, oldUploads[i]) {
			t.Fatal("R69新样本改写旧flight页", i)
		}
	}
	r30FinishFrame(r, next)
	r30FinishFrame(r, old)

	fresh := R69TestCompileAsset(t, o, false)
	scene.Models = []ModelAsset{fresh}
	warm := r29Recover(t, r, scene)
	warmView := R69TestView(o, warm.view.Revision+1)
	if err := warm.SetView(warmView); err != nil {
		t.Fatal("R69暖恢复相机未接纳", err)
	}
	if !reflect.DeepEqual(warm.scene.modelTokens, r.scene.modelTokens) || warm.scene.modelCatalog != r.scene.modelCatalog {
		t.Fatal("R69暖恢复改变同源token或catalog")
	}
	warmInput := R37TestFrozenInput(t, warm, map[ObjectID]ModelAsset{id: fresh}, map[ObjectID]mdx.ClassicTime{id: o.Time}, nil)
	R69TestCheckPose(t, warmInput, id, fresh, o, warmView.Revision, false, false)
	if err := warm.PrepareModelFrame(warmInput); err != nil {
		t.Fatal("R69同域暖恢复采样失败", err)
	}
	wp := r13Freeze(t, warm)
	R69TestCheckPacket(t, warm, wp, id, fresh, o, false)
	r30FinishFrame(warm, wp)

	extreme := R69TestCompileAsset(t, o, true)
	extremeScene := r30Scene(extreme)
	extremeScene.Objects[0].World = o.World
	er, _ := r13Open(t, extremeScene)
	R29TestObserveUVBindings(er)
	extremeView := R69TestView(o, er.view.Revision+1)
	if err := er.SetView(extremeView); err != nil {
		t.Fatal("R69 N2相机未接纳", err)
	}
	ein := R37TestFrozenInput(t, er, map[ObjectID]ModelAsset{id: extreme}, map[ObjectID]mdx.ClassicTime{id: o.Time}, nil)
	R69TestCheckPose(t, ein, id, extreme, o, extremeView.Revision, false, true)
	if err := er.PrepareModelFrame(ein); err != nil {
		t.Fatal("R69有限源的内部无穷被拒绝", err)
	}
	ep := r13Freeze(t, er)
	r69CheckOverflowPacket(t, er, ep, id, o)
	r30FinishFrame(er, ep)
}

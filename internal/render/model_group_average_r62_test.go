package render

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type R62GroupControl struct {
	Case   string
	RGBA   [4]byte
	Pixels [][2]int
}

type R62GroupOracle struct {
	SchemaVersion                             int
	Policy, Version, Source                   string
	Time                                      mdx.ClassicTime
	World                                     [16]float32
	NodeWorlds                                [5][12]string
	GroupM, GroupI, OldGroupM                 [12]string
	Width, Height                             int
	View, Projection                          [16]float32
	Eye, Target, Direction                    [3]float32
	Clear                                     [4]float32
	NewScreenTriangles, OldScreenTriangles    [2][3][2]int
	Tolerance                                 [4]byte
	Controls                                  []R62GroupControl
	SceneCount, ImageCopyCount, CheckedPixels int
	NativePixelGold                           bool
}

// 唯一输入和期望先由独立表冻结；不从采样、packet或截图补写任何字。
func R62TestReadOracle(t testing.TB) (R62GroupOracle, string) {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R62_EXPECTED_PATH")
	expected, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r62-native-group-average-20261030", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), expected) {
		t.Fatal("R62缺根冻结的唯一独立预期路径", err, path)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("R62独立预期不可读", err)
	}
	var o R62GroupOracle
	if err = json.Unmarshal(body, &o); err != nil {
		t.Fatal("R62独立预期解析失败", err)
	}
	if o.SchemaVersion != 1 || o.Policy != "r62-game-group-average-independent-r0" || o.Version != "0.17.36" || o.Source == "" || o.Time != (mdx.ClassicTime{Sequence: 0, FrameMS: 0, GlobalElapsedMS: 0}) || o.World != identity() || o.Width != 512 || o.Height != 512 || o.SceneCount != 1 || o.ImageCopyCount != 1 || o.CheckedPixels != 20 || o.NativePixelGold {
		t.Fatal("R62独立源、时基或规模不符", o.Policy, o.Version, o.Time)
	}
	if o.View != ([16]float32{0: -1, 6: 1, 9: -1, 14: -1000, 15: 1}) || o.Projection != ([16]float32{0: 1, 5: -1, 10: -1.0 / 2000, 15: 1}) || o.Eye != ([3]float32{0, 0, 1000}) || o.Target != ([3]float32{}) || o.Direction != ([3]float32{0, 0, -1}) || o.Clear != ([4]float32{.1, .1, .1, 1}) || o.Tolerance != ([4]byte{1, 1, 1, 0}) {
		t.Fatal("R62独立相机或分通道容差不符")
	}
	if o.NewScreenTriangles != ([2][3][2]int{{{288, 64}, {160, 64}, {288, 192}}, {{288, 320}, {160, 320}, {288, 448}}}) || o.OldScreenTriangles != ([2][3][2]int{{{256, 64}, {128, 64}, {256, 192}}, {{256, 320}, {128, 320}, {288, 448}}}) || len(o.Controls) != 4 {
		t.Fatal("R62独立几何或控点目录不符")
	}
	for i, control := range o.Controls {
		name := []string{"rigid_difference", "groups_difference", "common_red", "ground_green"}[i]
		color := [4]byte{220, 20, 30, 255}
		if i == 3 {
			color = [4]byte{20, 180, 30, 255}
		}
		count := 1
		if i < 2 {
			count = 9
		}
		if control.Case != name || control.RGBA != color || len(control.Pixels) != count {
			t.Fatal("R62独立控点类别、颜色或数量不符", control)
		}
		for j, point := range control.Pixels {
			want := [2]int{224, 80}
			if i < 2 {
				top := 79
				if i == 1 {
					top = 335
				}
				want = [2]int{271 + j%3, top + j/3}
			} else if i == 3 {
				want = [2]int{80, 400}
			}
			if point != want {
				t.Fatal("R62独立像素坐标不符", control.Case, point, want)
			}
		}
	}
	return o, path
}

func r62Words(t testing.TB, source [12]string) (out [12]uint32) {
	t.Helper()
	for i, value := range source {
		word, err := strconv.ParseUint(value, 16, 32)
		if err != nil || len(value) != 8 {
			t.Fatal("R62独立矩阵字无效", i, value, err)
		}
		out[i] = uint32(word)
	}
	return
}

// 直接消费公开文本定义，沿R37保真实Game逻辑源、纹理和共同节点身份。
func R62TestCompileAsset(t testing.TB, o R62GroupOracle) ModelAsset {
	t.Helper()
	d, err := mdx.CompileClassicGameNodeArithmetic([]byte(o.Source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("R62公开MDL未到Game正式定义", err)
	}
	info, geo := d.Info(), d.ExportGeometry()
	if !info.HasAnimationHandle || info.BoneCount != 5 || info.GeosetCount != 2 || info.MaterialDomain != mdx.ClassicMaterialGameD3D9 || info.ScalarDomain != mdx.ClassicScalarGame || info.NodeDomain != mdx.ClassicNodeGameArithmetic || !reflect.DeepEqual(geo.BoneSlotToVisualNode, []uint32{0, 1, 2, 3, 4}) || len(geo.Geosets) != 2 {
		t.Fatal("R62公开定义没有五个实际BONE和两个GEOS", info, geo.BoneSlotToVisualNode)
	}
	if geo.Geosets[0].SkinMode != mdx.ClassicRigidWorld || !reflect.DeepEqual(geo.Geosets[0].MTGC, []uint32{5}) || !reflect.DeepEqual(geo.Geosets[0].MATS, []uint32{0, 1, 2, 3, 4}) || !reflect.DeepEqual(geo.Geosets[0].GNDX, []byte{0, 0, 0}) || geo.Geosets[1].SkinMode != mdx.ClassicVertexGroups || !reflect.DeepEqual(geo.Geosets[1].MTGC, []uint32{5, 1}) || !reflect.DeepEqual(geo.Geosets[1].MATS, []uint32{0, 1, 2, 3, 4, 4}) || !reflect.DeepEqual(geo.Geosets[1].GNDX, []byte{0, 0, 1}) {
		t.Fatal("R62公开定义未形成两种真实皮肤及原矩阵组")
	}
	a := ModelAsset{Key: AssetKey{62}, SourceKey: GameClassicNodeSourceKey(GameClassicScalarSourceKey(GameClassicMaterialSourceKey(LogicalSourceKey{62, 1}))), RuntimeSourceKey: LogicalSourceKey{62, 2}, NodeDomain: mdx.ClassicNodeGameArithmetic, Definition: d, NodePose: d.NodePoseDefinition()}
	if a.NodePose == nil || a.NodePose.Info().SampleNodeCount != 5 || a.NodePose.Info().Type3Count != 5 {
		t.Fatal("R62共同节点定义没有五个实际采样BONE")
	}
	for _, req := range d.TextureRequirements() {
		a.Textures = append(a.Textures, ModelTextureBinding{TextureID: req.TextureID, Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2 | (req.Source.Flags&3)<<2})
	}
	if len(a.Textures) != 1 || a.Textures[0].TextureID != 0 || a.Textures[0].NativeSamplerFlags != 2 {
		t.Fatal("R62实际源纹理资格不同", a.Textures)
	}
	return a
}

func R62TestView(o R62GroupOracle, revision uint64) ViewState {
	return ViewState{Revision: revision, Width: uint32(o.Width), Height: uint32(o.Height), View: o.View, Projection: o.Projection, Clear: o.Clear, NativeCamera: mdx.ClassicCamera{Present: true, Eye: o.Eye, Target: o.Target, Direction: o.Direction}}
}

// 分别核定义采样数和本次普通pose的五个公开节点正文。
func R62TestCheckPose(t testing.TB, in ModelFrameInput, id ObjectID, a ModelAsset, o R62GroupOracle, viewRevision uint64) {
	t.Helper()
	if in.NodePoses == nil || a.NodePose.Info().SampleNodeCount != 5 {
		t.Fatal("R62缺同实例普通节点姿态")
	}
	pose, err := in.NodePoses.ResolveNodePoseResult(id, a.Key, a.SourceKey)
	if err != nil || pose == nil {
		t.Fatal("R62姿态来源不符", err)
	}
	info := pose.Info()
	wantCamera := mdx.ClassicCamera{Present: true, Eye: o.Eye, Target: o.Target, Direction: o.Direction}
	if !info.Published || !info.Ordinary || info.NodeDomain != mdx.ClassicNodeGameArithmetic || info.Key != (mdx.RibbonModelKey{DocID: in.DocID, ModelInstanceID: uint64(id.Slot) + 1, Generation: uint64(id.Generation)}) || info.DocID != in.DocID || info.SampleSerial != in.SampleSerial || info.PosePublishSerial != in.PosePublishSerial || info.CameraRevision != viewRevision || info.Time != o.Time || info.InstanceWorld != o.World || info.Camera != wantCamera || info.DefinitionKey != a.NodePose.Info().Key {
		t.Fatal("R62普通pose没有绑定同一实例、时基和相机", info)
	}
	for i := range o.NodeWorlds {
		world, e := pose.NodeWorld(uint32(i))
		if e != nil || r37MatrixBits(world) != r62Words(t, o.NodeWorlds[i]) {
			t.Fatal("R62实际访问的BONE矩阵不等独立字", i, world, e)
		}
	}
}

// 检查同token真实run、组选择push和绑定页正文，不以快照自身充当独立期望。
func R62TestCheckPacket(t testing.TB, r *Renderer, p rendering.SceneFramePacket, id ObjectID, a ModelAsset, o R62GroupOracle) R37NodePacketFact {
	t.Helper()
	fact, err := R37TestInspectNodePacket(r, p)
	if err != nil || len(fact.Geosets) != 2 || len(r.modelFrame.geos) != 2 || fact.ModelStorageBytes != 432 || fact.Stats.SampledInstances != 1 || fact.Stats.NormalFallbackMatrices != 0 || fact.Stats.Queue20Collected != 2 || fact.Stats.Queue20Accepted != 2 || fact.Stats.Queue20Truncated != 0 || fact.Stats.Queue24Collected != 0 || fact.Stats.Queue24Accepted != 0 {
		t.Fatal("R62实际快照、队列或冻结页规模不符", err, fact)
	}
	versions, err := R30TestVersionFacts(r, p)
	if err != nil || len(versions) != 1 || versions[0].Object != id || versions[0].Asset != a.Key || versions[0].Source != a.SourceKey || versions[0].Runtime != a.RuntimeSourceKey || versions[0].Info.Key != a.Definition.Info().Key {
		t.Fatal("R62真实packet来源身份不符", err, versions)
	}
	wantM, wantI := r62Words(t, o.GroupM), r62Words(t, o.GroupI)
	for i, g := range r.modelFrame.geos {
		wantSkin := mdx.ClassicRigidWorld
		wantGroups := [][12]uint32{wantM}
		if i == 1 {
			wantSkin = mdx.ClassicVertexGroups
			wantGroups = append(wantGroups, wantI)
		}
		observed := fact.Geosets[i]
		if g.object.object.ID != id || g.index != i || !g.state.Visible || observed.Object != id || observed.NodeDomain != mdx.ClassicNodeGameArithmetic || observed.Skin != wantSkin || !observed.BoundsValid || observed.BoundsConservative || !observed.UploadedGroups || !reflect.DeepEqual(observed.Groups, wantGroups) {
			t.Fatal("R62真实GEOS组或上传不等独立值", i, observed)
		}
		if i == 0 && (len(observed.Normal) != 1 || observed.Normal[0] != wantI) {
			t.Fatal("R62单组单位线性块的normal不符", observed.Normal)
		}
		var run *rendering.SceneDrawRun
		for j := range p.Passes[0].Runs {
			candidate := &p.Passes[0].Runs[j]
			if candidate.Geometry == g.source.gpu.geosets[g.index].geometry {
				if run != nil {
					t.Fatal("R62同GEOS出现多条模型run", i)
				}
				run = candidate
			}
		}
		if run == nil || run.IndexCount != 3 || run.InstanceCount != 1 || run.PushBytes != 96 || uint64(run.PushOffset)+96 > uint64(len(p.Passes[0].Push)) {
			t.Fatal("R62实际GEOS缺完整三角run", i, run)
		}
		push := p.Passes[0].Push[run.PushOffset : run.PushOffset+96]
		if binary.LittleEndian.Uint32(push[32:]) != uint32(wantSkin) || binary.LittleEndian.Uint32(push[36:]) != uint32(len(wantGroups)) {
			t.Fatal("R62实际run的skin和组数不符", i)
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
			t.Fatal("R62真实run的模型页绑定不唯一", i, bindings)
		}
		at := uint64(binary.LittleEndian.Uint32(push[:4])) * 4
		uploads := 0
		for _, upload := range p.Uploads {
			if upload.Target.Resource != data {
				continue
			}
			uploads++
			if at+uint64(len(wantGroups))*48 > uint64(len(upload.Source)) {
				t.Fatal("R62组超出实际页上传", i)
			}
			for group, matrix := range wantGroups {
				for word, want := range matrix {
					start := at + uint64(group)*48 + uint64(word)*4
					if got := binary.LittleEndian.Uint32(upload.Source[start : start+4]); got != want {
						t.Fatalf("R62实际页组%d字%d为%08x，独立期望%08x", group, word, got, want)
					}
				}
			}
		}
		if uploads != 1 {
			t.Fatal("R62组页上传不唯一", i, uploads)
		}
	}
	uv, err := R29TestInspectUVPacket(r, p)
	if err != nil || uv.SourceUVBytes != 48 || uv.DefaultUVBytes != 0 || uv.DefaultBuffers != 0 || len(uv.Runs) != 2 {
		t.Fatal("R62真实纹理坐标和模型run未闭", err, uv)
	}
	for _, run := range uv.Runs {
		if run.Object != id || run.VertexCount != 3 || run.UVBytes != 24 || run.Default || run.Packed != 0xffffffff {
			t.Fatal("R62实际模型run材质或UV不符", run)
		}
	}
	return fact
}

func TestR62GameGroupAverageConsumers(t *testing.T) {
	o, _ := R62TestReadOracle(t)
	a := R62TestCompileAsset(t, o)
	scene := r30Scene(a)
	scene.Objects[0].World = o.World
	r, resources := r13Open(t, scene)
	R29TestObserveUVBindings(r)
	view := R62TestView(o, r.view.Revision+1)
	if err := r.SetView(view); err != nil {
		t.Fatal("R62独立相机未被renderer接纳", err)
	}
	id := ObjectID{1, 1}
	input := R37TestFrozenInput(t, r, map[ObjectID]ModelAsset{id: a}, map[ObjectID]mdx.ClassicTime{id: o.Time}, nil)
	R62TestCheckPose(t, input, id, a, o, view.Revision)
	if err := r.PrepareModelFrame(input); err != nil {
		t.Fatal("R62普通实例未进入实际采样", err)
	}
	wantVertices := [2][3][3]float32{
		{{-1887436.875, -.75, 128}, {-1887436.375, -.75, 128}, {-1887436.875, -.25, 128}},
		{{-1887436.875, .25, 128}, {-1887436.375, .25, 128}, {-.125, .75, 128}},
	}
	wantJoints := [2][3]int32{{0, 0, 0}, {0, 0, 1}}
	model := r.scene.models[a.Key]
	if model == nil || len(model.geosets) != 2 {
		t.Fatal("R62实际资源没有两个GEOS")
	}
	for i, geo := range model.geosets {
		geometry, ok := resources.geometry[geo.geometry]
		if !ok || len(geometry.vertices) != 3 || !reflect.DeepEqual(geometry.indices, []uint32{0, 2, 1}) {
			t.Fatal("R62实际登记的三角索引或顶点数不符", i, geometry)
		}
		for j, vertex := range geometry.vertices {
			for axis, want := range wantVertices[i][j] {
				if math.Float32bits(vertex.Position[axis]) != math.Float32bits(want) {
					t.Fatal("R62实际登记顶点不等独立源", i, j, axis, vertex.Position)
				}
			}
			if vertex.JointIds[0] != wantJoints[i][j] {
				t.Fatal("R62实际登记GNDX不符", i, j, vertex.JointIds)
			}
		}
	}
	p := r13Freeze(t, r)
	R62TestCheckPacket(t, r, p, id, a, o)
	r30FinishFrame(r, p)
}

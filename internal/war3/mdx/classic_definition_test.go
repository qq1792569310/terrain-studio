package mdx

import (
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"testing"
	"unsafe"
)

func r3Track(dimension int, frames []int32, values [][4]float32) *Track {
	t := &Track{Dimensions: dimension, GlobalSequence: -1, Interpolation: 1}
	for i, f := range frames {
		t.Keys = append(t.Keys, TrackKey{Frame: f, Value: values[i]})
	}
	return t
}

func r3ClassicModel() *Model {
	t := r3Track(3, []int32{0, 100, 200, 300}, [][4]float32{{0}, {10}, {20}, {30}})
	nodes := []Node{{Kind: "BONE", ObjectID: 0, FileObjectID: 71, ParentID: -1, Translation: t}, {Kind: "BONE", ObjectID: 1, FileObjectID: 99, ParentID: 0}}
	return &Model{Version: 800, SourceVersion: 800, Nodes: nodes, SourceNodes: append([]Node(nil), nodes...), Pivots: make([][3]float32, 2), Sequences: []Sequence{{Name: "Stand", Start: 0, End: 100}, {Name: "Death", Start: 200, End: 300, Flags: 1, NonLooping: true}}, Textures: []Texture{{Path: "a.blp"}, {Path: "b.blp"}, {Path: "c.blp"}},
		Materials: []Material{{PriorityPlane: -3, Layers: []Layer{{TextureID: 0, TextureAnimationID: -1, Alpha: 1}, {TextureID: 1, TextureAnimationID: -1, Alpha: 0}}}},
		Geosets:   []Geoset{{ID: 5, VertexCount: 3, MaterialID: 0, Vertices: []float32{0, 0, 0, 1, 0, 0, 0, 1, 0}, Normals: []float32{0, 0, 1, 0, 0, 1, 0, 0, 1}, UVSets: [][]float32{{0, 0, 1, 0, 0, 1}}, Indices: []uint16{0, 1, 2}, VertexGroups: []byte{0, 1, 1}, MatrixGroups: [][]uint32{{0}, {0, 1}}}}}
}

func r3Compile(t testing.TB, m *Model) *ClassicDefinition {
	t.Helper()
	d, e := compileClassicModel(m, [32]byte{1}, 32, ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8})
	if e != nil {
		t.Fatal(e)
	}
	return d
}
func r3Input(frame int32) ClassicSampleInput {
	return ClassicSampleInput{Time: ClassicTime{Sequence: 0, FrameMS: frame}, InstanceWorld: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}, Opacity: 255}
}

func TestR3ClassicDefinitionColdOwnershipAndAllLayers(t *testing.T) {
	m := r3ClassicModel()
	m.Materials[0].Layers[0].TextureTrack = &Track{Dimensions: 1, Integer: true, GlobalSequence: -1, Keys: []TrackKey{{Frame: 0, TextureID: 0}, {Frame: 100, TextureID: 1}, {Frame: 200, TextureID: 2}}}
	m.GeosetAnimations = []GeosetAnimation{{GeosetID: 5, Alpha: 0}}
	second := m.Geosets[0]
	second.ID, second.VertexCount = 27, 4
	second.Vertices = []float32{0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 1}
	second.Normals = []float32{0, 0, 1, 0, 0, 1, 0, 0, 1, 0, 0, 1}
	second.UVSets = [][]float32{{0, 0, 1, 0, 0, 1, 1, 1}}
	second.VertexGroups = []byte{0, 1, 1, 1}
	second.Indices = []uint16{0, 1, 2, 1, 2, 3}
	m.Geosets = append(m.Geosets, second)
	plan, err := BuildGeosetPrimitives(3, []PrimitiveGroup{
		{Type: 0, Indices: []uint16{0, 2}},
		{Type: 5, Indices: []uint16{0, 1, 2, 0}},
		{Type: 6, Indices: []uint16{0, 1, 2, 0}},
		{Type: 1, Indices: []uint16{0, 1, 2}},
	})
	if err != nil {
		t.Fatal("多绘制夹具构造失败", err)
	}
	m.Geosets[0].PrimitivePlan = plan
	d := r3Compile(t, m)
	info := d.Info()
	if info.DefaultSequence != 0 || info.GeosetCount != 2 || info.LayerCount != 2 || info.CompilerABI == 0 || info.RetainedBytes == 0 {
		t.Fatal(info)
	}
	if len(d.TextureRequirements()) != 3 {
		t.Fatal("没有冷保未来KMTF贴图")
	}
	borrow := d.BorrowGeometry()
	if len(borrow.Geosets) != 2 || len(borrow.Materials) != 1 || len(borrow.Materials[0].Layers) != 2 ||
		borrow.Geosets[0].ID != 5 || borrow.Geosets[1].ID != 27 || len(borrow.Geosets[0].Draws) != 4 ||
		!reflect.DeepEqual(borrow.Geosets[0].Vertices, []float32{0, 0, 0, 1, 0, 0, 0, 1, 0}) ||
		!reflect.DeepEqual(borrow.Geosets[0].UVSets, [][]float32{{0, 0, 1, 0, 0, 1}}) ||
		!reflect.DeepEqual(borrow.Geosets[0].Draws[0].Indices, []uint16{0, 2}) ||
		!reflect.DeepEqual(borrow.Geosets[1].Vertices, []float32{0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 1}) ||
		borrow.Materials[0].Layers[0].StaticAlpha != 1 {
		t.Fatal("借用几何的冻结内容不符")
	}
	// 地址比较来自同一冷编译定义的私有冻结正文；只读取，不写借用内容。
	if &borrow.Geosets[0] != &d.geometry.Geosets[0] ||
		&borrow.Geosets[0].Vertices[0] != &d.geometry.Geosets[0].Vertices[0] ||
		&borrow.Geosets[0].UVSets[0][0] != &d.geometry.Geosets[0].UVSets[0][0] ||
		&borrow.Geosets[0].Draws[0].Indices[0] != &d.geometry.Geosets[0].Draws[0].Indices[0] ||
		&borrow.Materials[0].Layers[0] != &d.geometry.Materials[0].Layers[0] {
		t.Fatal("借用几何未共享冻结正文")
	}
	export := d.ExportGeometry()
	if len(export.Geosets) != 2 || export.Geosets[0].ID != 5 || export.Geosets[1].ID != 27 || len(export.Geosets[0].Draws) != 4 ||
		len(export.Geosets[0].Draws[0].Indices) != 2 || len(export.Geosets[0].Draws[1].Indices) != 6 || len(export.Geosets[0].Draws[2].Indices) != 6 || len(export.Geosets[0].Draws[3].Indices) != 3 {
		t.Fatal("多GEOS和多绘制夹具不符", export.Geosets)
	}
	if vertices, indices := d.GeosetGeometryCounts(0); vertices != 3 || indices != 17 {
		t.Fatal("第一项冻结GEOS计数不符", vertices, indices)
	}
	if vertices, indices := d.GeosetGeometryCounts(1); vertices != 4 || indices != 6 {
		t.Fatal("第二项冻结GEOS计数不符", vertices, indices)
	}
	game, err := CompileGameModelNativeKRTX8(r3BinaryMesh(), ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8}, RibbonCompileBudget{MaxWorkspaceBytes: 1 << 26, MaxRetainedBytes: 1 << 26, MaxWorkSteps: 1 << 26})
	if err != nil || game.Classic == nil || game.Classic.Info().GeosetCount != 1 {
		t.Fatal("Game二进制夹具未建立经典几何", err)
	}
	export.Geosets[0].Vertices[0] = 999
	export.Geosets[0].Vertices = append(export.Geosets[0].Vertices, 0, 0, 0)
	export.Geosets[0].Draws[0].Indices[0] = 1
	export.Geosets[0].Draws[0].Indices = append(export.Geosets[0].Draws[0].Indices, 1)
	export.Geosets[1].Vertices = nil
	export.Geosets[1].Draws[0].Indices = nil
	export.Geosets[0].UVSets[0][0] = 999
	export.Materials[0].Layers[0].StaticAlpha = 0
	req := d.TextureRequirements()
	req[0].ReferencedBy[0] = 999
	seq := d.Sequences()
	seq[0].Name = "changed"
	m.Geosets[0].Vertices[0] = 333
	m.Geosets[0].Vertices = append(m.Geosets[0].Vertices, 0, 0, 0)
	m.Geosets[0].UVSets[0][0] = 333
	m.Geosets[0].PrimitivePlan.Draws[0].Indices[0] = 2
	m.Geosets[0].PrimitivePlan.Draws[0].Indices = append(m.Geosets[0].PrimitivePlan.Draws[0].Indices, 1)
	m.Geosets[1].Vertices = nil
	m.Geosets[1].Indices = nil
	m.Materials[0].Layers[0].Alpha = 0
	m.Nodes[0].Translation.Keys[0].Value[0] = 555
	m.Textures[0].Path = "changed"
	if d.ExportGeometry().Geosets[0].Vertices[0] != 0 || d.TextureRequirements()[0].ReferencedBy[0] == 999 || d.Sequences()[0].Name != "Stand" {
		t.Fatal("冷出口写回定义")
	}
	if borrow.Geosets[0].Vertices[0] != 0 || borrow.Geosets[0].UVSets[0][0] != 0 ||
		borrow.Geosets[0].Draws[0].Indices[0] != 0 || borrow.Materials[0].Layers[0].StaticAlpha != 1 {
		t.Fatal("输入或导出副本改写了借用正文")
	}
	var borrowedAgain ClassicGeometry
	borrowAllocs := testing.AllocsPerRun(3, func() { borrowedAgain = d.BorrowGeometry() })
	if borrowAllocs != 0 || len(borrowedAgain.Geosets) != 2 || &borrowedAgain.Geosets[0] != &borrow.Geosets[0] {
		t.Fatal("借用几何产生分配或未保共享正文", borrowAllocs)
	}
	var vertices0, indices0, vertices1, indices1, gameVertices, gameIndices uint64
	allocs := testing.AllocsPerRun(3, func() {
		vertices0, indices0 = d.GeosetGeometryCounts(0)
		vertices1, indices1 = d.GeosetGeometryCounts(1)
		gameVertices, gameIndices = game.Classic.GeosetGeometryCounts(0)
	})
	if allocs != 0 || vertices0 != 3 || indices0 != 17 || vertices1 != 4 || indices1 != 6 || gameVertices != 3 || gameIndices != 3 || d.Info() != info {
		t.Fatal("冻结计数被改写或产生分配", vertices0, indices0, vertices1, indices1, gameVertices, gameIndices, allocs)
	}
	sample, e := d.NewSampler().Sample(r3Input(0))
	if e != nil {
		t.Fatal(e)
	}
	if sample.Groups[0][9] != 0 || sample.Geosets[0].Visible || len(sample.Layers) != 2 {
		t.Fatal("源被改写或隐藏正文丢失", sample)
	}
}

func TestR3ClassicDefinitionThreeIdentityAndBoneSlots(t *testing.T) {
	m := r3ClassicModel()
	m.Nodes = []Node{{Kind: "HELP", ObjectID: 0, FileObjectID: 999, ParentID: -1}, {Kind: "BONE", ObjectID: 1, FileObjectID: 7, ParentID: -1, Translation: r3Track(3, []int32{0}, [][4]float32{{10}})}, {Kind: "BONE", ObjectID: 2, FileObjectID: 7, ParentID: -1, Translation: r3Track(3, []int32{0}, [][4]float32{{20}})}}
	m.SourceNodes = append([]Node(nil), m.Nodes...)
	m.Pivots = make([][3]float32, 3)
	m.Geosets[0].MatrixGroups = [][]uint32{{1}}
	m.Geosets[0].VertexGroups = []byte{255}
	d := r3Compile(t, m)
	g := d.ExportGeometry()
	if !reflect.DeepEqual(g.BoneSlotToVisualNode, []uint32{1, 2}) || g.Identities[2].FileObjectID != 7 || g.Identities[2].BoneSlot != 1 {
		t.Fatal(g.Identities, g.BoneSlotToVisualNode)
	}
	s, e := d.NewSampler().Sample(r3Input(0))
	if e != nil || s.Groups[0][9] != 20 || s.Geosets[0].SkinMode != ClassicRigidWorld {
		t.Fatal("MATS被误当文件/视觉ObjectID", s, e)
	}
}

func TestR3ClassicDefinitionRejectsBadBindingsAndClassifiesUnsupported(t *testing.T) {
	for _, tc := range []struct {
		name        string
		mutate      func(*Model)
		unsupported bool
	}{
		{"empty", func(m *Model) { m.Geosets[0].MatrixGroups[0] = nil }, false},
		{"mats", func(m *Model) { m.Geosets[0].MatrixGroups[0][0] = 2 }, false},
		{"gndx", func(m *Model) { m.Geosets[0].VertexGroups[0] = 255 }, false},
		{"short-gndx", func(m *Model) { m.Geosets[0].VertexGroups = nil }, false},
		{"cycle", func(m *Model) { m.Nodes[0].ParentID = 1 }, false},
		{"pivot", func(m *Model) { m.Pivots = nil }, false},
		{"special-no-bone", func(m *Model) {
			for i := range m.Nodes {
				m.Nodes[i].Kind = "HELP"
				m.SourceNodes[i].Kind = "HELP"
			}
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := r3ClassicModel()
			tc.mutate(m)
			_, e := compileClassicModel(m, [32]byte{}, 0, ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8})
			if e == nil || errors.Is(e, ErrClassicUnsupported) != tc.unsupported {
				t.Fatal(e)
			}
		})
	}
}

func TestR3ClassicDefinitionGNDX255AndAllGroups(t *testing.T) {
	m := r3ClassicModel()
	m.Geosets[0].MatrixGroups = make([][]uint32, 256)
	for i := range m.Geosets[0].MatrixGroups {
		m.Geosets[0].MatrixGroups[i] = []uint32{0}
	}
	m.Geosets[0].MatrixGroups[255] = []uint32{1}
	m.Geosets[0].VertexGroups = []byte{255, 0, 255}
	d := r3Compile(t, m)
	s, e := d.NewSampler().Sample(r3Input(50))
	if e != nil || len(s.Groups) != 256 || !d.ExportGeometry().Geosets[0].GroupBindBounds[255].Valid {
		t.Fatal(s, e)
	}
	m.Geosets[0].MatrixGroups[200] = []uint32{999}
	if _, e = compileClassicModel(m, [32]byte{}, 0, ClassicCompileOptions{}); e == nil {
		t.Fatal("未被顶点引用但原核会计算的坏组被隐藏")
	}
}

func TestR3ClassicDefinitionDefaultSequenceAndNoTree(t *testing.T) {
	m := r3ClassicModel()
	m.Sequences = []Sequence{{Name: "Stand Hit", Start: 0, End: 100}, {Name: " sTaNd ", Start: 200, End: 300, Flags: 1}}
	d := r3Compile(t, m)
	if d.Info().DefaultSequence != 1 || d.Sequences()[1].Flags != 1 {
		t.Fatal(d.Sequences())
	}
	m.Sequences = nil
	m.Nodes[0].Translation = nil
	m.Geosets[0].MatrixGroups = [][]uint32{{}}
	d = r3Compile(t, m)
	if d.Info().HasAnimationHandle || d.Info().DefaultSequence != -1 {
		t.Fatal(d.Info())
	}
	in := r3Input(0)
	in.Time.Sequence = -1
	in.InstanceWorld[12] = 123
	s, e := d.NewSampler().Sample(in)
	if e != nil || s.Groups[0][9] != 123 || s.Geosets[0].SkinMode != ClassicNoAnimationTree {
		t.Fatal(s, e)
	}
}

// 二进制夹具只写原格式字段，不调用产品编码器产生预期。
func r3BinaryMesh() []byte {
	u32 := func(v uint32) []byte { b := make([]byte, 4); binary.LittleEndian.PutUint32(b, v); return b }
	floats := func(values ...float32) []byte {
		b := []byte{}
		for _, v := range values {
			b = append(b, u32(math.Float32bits(v))...)
		}
		return b
	}
	chunk := func(tag string, body []byte) []byte {
		b := append([]byte(tag), u32(uint32(len(body)))...)
		return append(b, body...)
	}
	section := func(tag string, count uint32, body []byte) []byte {
		b := append([]byte(tag), u32(count)...)
		return append(b, body...)
	}
	tex := make([]byte, 268)
	copy(tex[4:], "a.blp")
	layer := []byte{}
	for _, v := range []uint32{28, 0, 0, 0, math.MaxUint32, 0, math.Float32bits(1)} {
		layer = append(layer, u32(v)...)
	}
	mat := append(make([]byte, 12), section("LAYS", 1, layer)...)
	binary.LittleEndian.PutUint32(mat, uint32(len(mat)))
	g := make([]byte, 4)
	g = append(g, section("VRTX", 3, floats(0, 0, 0, 1, 0, 0, 0, 1, 0))...)
	g = append(g, section("NRMS", 3, floats(0, 0, 1, 0, 0, 1, 0, 0, 1))...)
	g = append(g, section("PTYP", 1, u32(4))...)
	g = append(g, section("PCNT", 1, u32(3))...)
	g = append(g, section("PVTX", 3, []byte{0, 0, 1, 0, 2, 0})...)
	g = append(g, section("GNDX", 3, []byte{255, 255, 255})...)
	g = append(g, section("MTGC", 1, u32(1))...)
	g = append(g, section("MATS", 1, u32(0))...)
	g = append(g, make([]byte, 44)...)
	g = append(g, section("UVAS", 1, section("UVBS", 3, floats(0, 0, 1, 0, 0, 1)))...)
	binary.LittleEndian.PutUint32(g, uint32(len(g)))
	data := append([]byte("MDLX"), chunk("VERS", u32(800))...)
	data = append(data, chunk("TEXS", tex)...)
	data = append(data, chunk("MTLS", mat)...)
	return append(data, chunk("GEOS", g)...)
}

func TestR3ClassicDefinitionBinarySourceOwnership(t *testing.T) {
	data := r3BinaryMesh()
	d, e := CompileClassic(data, ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8})
	if e != nil {
		t.Fatal(e)
	}
	key := d.Info().Key
	for i := range data {
		data[i] = 0
	}
	if d.ExportGeometry().Geosets[0].Vertices[3] != 1 || d.Info().Key != key {
		t.Fatal("保留了调用者源切片")
	}
	if _, e = CompileClassic(r3BinaryMesh(), ClassicCompileOptions{Format: ClassicBinaryMDX}); e == nil {
		t.Fatal("接受未知目标域")
	}
}

func TestR3ClassicDefinitionMDLAndLegacyReadAPI(t *testing.T) {
	source := []byte(`Version { FormatVersion 800, }
Textures 1 { Bitmap { Image "a.blp", } }
Materials 1 { Material { Layer { FilterMode None, static TextureID 0, static Alpha 1, } } }
Geoset {
 Vertices 3 { {0,0,0}, {1,0,0}, {0,1,0}, }
 Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, }
 VertexGroup { 0, 0, 0, }
 Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices { 0 }, }
 MaterialID 0,
}
`)
	d, e := CompileClassic(source, ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
	if e != nil {
		t.Fatal(e)
	}
	if d.Info().Format != ClassicTextMDL || d.Info().SourceVersion != 800 || len(d.ExportGeometry().Geosets) != 1 {
		t.Fatal(d.Info())
	}
	in := r3Input(0)
	in.Time.Sequence = -1
	if _, e = d.NewSampler().Sample(in); e != nil {
		t.Fatal(e)
	}
	// C的DNC/旧只读入口继续存在；Classic不接管或回写其Model/Track。
	m, e := ParseMDLSource(source)
	if e != nil {
		t.Fatal(e)
	}
	layer := m.SampleLayer(m.Materials[0].Layers[0], PreviewPose{})
	if layer.TextureID != 0 || layer.Alpha != 1 {
		t.Fatal(layer)
	}
}

// SamplerBytes须等于NewSampler真实分配；Sample只写既有slice，不再增长。
func TestBigmapClassicSamplerBytesMatchAllocation(t *testing.T) {
	m := r3ClassicModel()
	m.Nodes = []Node{{Kind: "HELP", ObjectID: 0, FileObjectID: 999, ParentID: -1}, {Kind: "BONE", ObjectID: 1, FileObjectID: 7, ParentID: -1, Translation: r3Track(3, []int32{0}, [][4]float32{{10}})}, {Kind: "BONE", ObjectID: 2, FileObjectID: 7, ParentID: -1, Translation: r3Track(3, []int32{0}, [][4]float32{{20}})}}
	m.SourceNodes = append([]Node(nil), m.Nodes...)
	m.Pivots = make([][3]float32, 3)
	m.Geosets[0].MatrixGroups = [][]uint32{{1}}
	m.Geosets[0].VertexGroups = []byte{255}
	d := r3Compile(t, m)
	s := d.NewSampler()
	if _, e := s.Sample(r3Input(0)); e != nil {
		t.Fatal(e)
	}
	real := uint64(unsafe.Sizeof(*s)) + uint64(cap(s.stacks)+cap(s.worlds))*uint64(unsafe.Sizeof(nativeNodeMatrix{})) + uint64(cap(s.bones)+cap(s.groups))*uint64(unsafe.Sizeof(ClassicMatrix48{})) + uint64(cap(s.geos))*uint64(unsafe.Sizeof(ClassicGeosetSample{})) + uint64(cap(s.layers))*uint64(unsafe.Sizeof(ClassicLayerSample{})) + uint64(cap(s.textures))*uint64(unsafe.Sizeof(ClassicTextureMatrixSample{}))
	if len(s.stacks) == 0 || len(s.bones) == 0 || len(s.groups) == 0 || d.SamplerBytes() != real {
		t.Fatal("实例scratch字节与真实分配不符", d.SamplerBytes(), real)
	}
}

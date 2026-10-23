package mdx

import (
	"math"
	"reflect"
	"sync"
	"testing"
)

func TestR3ClassicSampleHiddenThenVisibleAndOpacity(t *testing.T) {
	m := r3ClassicModel()
	alpha := r3Track(1, []int32{0, 100, 200, 300}, [][4]float32{{0}, {1}, {1}, {0}})
	alpha.Interpolation = 0
	m.GeosetAnimations = []GeosetAnimation{{GeosetID: 5, Alpha: 0, Flags: 2, Color: [3]float32{.25, .5, 1}, AlphaTrack: alpha}}
	d := r3Compile(t, m)
	sampler := d.NewSampler()
	first, e := sampler.Sample(r3Input(0))
	if e != nil || first.Geosets[0].Visible {
		t.Fatal(first, e)
	}
	visible, e := sampler.Sample(r3Input(100))
	if e != nil || !visible.Geosets[0].Visible || visible.Geosets[0].RawAlpha != 1 || len(visible.Layers) != 2 || visible.Layers[1].Visibility != 0 {
		t.Fatal(visible, e)
	}
	packed := visible.Geosets[0].PackedBGRA
	if packed != 0xffff7f3f {
		t.Fatalf("冷BGR量化got=%08x", packed)
	}
	in := r3Input(100)
	in.Opacity = 128
	faded, e := sampler.Sample(in)
	if e != nil || byte(faded.Geosets[0].PackedBGRA>>24) != 128 {
		t.Fatal(faded, e)
	}
	in.Opacity = 0
	hidden, e := sampler.Sample(in)
	if e != nil || hidden.Geosets[0].Visible || hidden.Geosets[0].RawAlpha != 1 {
		t.Fatal("opacity污染原GEOA alpha", hidden, e)
	}
}

func TestR3ClassicSamplePrivateInstancesAndBorrowFailure(t *testing.T) {
	d := r3Compile(t, r3ClassicModel())
	a, b := d.NewSampler(), d.NewSampler()
	in := r3Input(50)
	in.InstanceWorld[12] = 100
	x, e := a.Sample(in)
	if e != nil {
		t.Fatal(e)
	}
	frozen := append([]ClassicMatrix48(nil), x.Groups...)
	in.InstanceWorld[12] = 200
	y, e := b.Sample(in)
	if e != nil || y.Groups[0][9] != 205 || x.Groups[0][9] != 105 {
		t.Fatal(x, y, e)
	}
	in.Time.FrameMS = 25
	if _, e = a.Sample(in); e != nil {
		t.Fatal(e)
	}
	if frozen[0][9] != 105 {
		t.Fatal("自有冻结帧被后来scratch改写")
	}
	in.InstanceWorld[0] = float32(math.NaN())
	failed, e := a.Sample(in)
	if e == nil || failed.Definition != (ClassicDefinitionKey{}) || len(failed.Groups) > 0 || a.valid {
		t.Fatal("错误暴露半帧", failed, e)
	}
	a.Reset()
	if a.valid {
		t.Fatal("Reset未清成功资格")
	}
	if _, e = a.Sample(r3Input(0)); e != nil {
		t.Fatal("错误后不能重新采样", e)
	}
	bad := r3Input(101)
	if _, e = a.Sample(bad); e == nil {
		t.Fatal("未核实际动作区间")
	}
}

func TestR3ClassicSampleCameraDependencyAndIsolation(t *testing.T) {
	m := r3ClassicModel()
	m.Nodes[0].Flags = 8
	m.SourceNodes[0].Flags = 8
	d := r3Compile(t, m)
	if !d.Info().CameraDependent {
		t.Fatal("漏祖先相机依赖")
	}
	sampler := d.NewSampler()
	if _, e := sampler.Sample(r3Input(0)); e == nil {
		t.Fatal("缺相机未拒绝")
	}
	in := r3Input(0)
	in.Camera = ClassicCamera{Present: true, Eye: [3]float32{10, 0, 0}, Direction: [3]float32{1, 0, 0}}
	one, e := sampler.Sample(in)
	if e != nil {
		t.Fatal(e)
	}
	first := append([]ClassicMatrix48(nil), one.Groups...)
	in.Camera.Direction = [3]float32{0, 1, 0}
	two, e := sampler.Sample(in)
	if e != nil || reflect.DeepEqual(first, two.Groups) {
		t.Fatal("多view重用旧相机palette", e)
	}
	in.Camera.Direction = [3]float32{}
	if _, e = sampler.Sample(in); e == nil {
		t.Fatal("退化相机未拒绝")
	}
	// 无关HELP不在主网格依赖闭包，不因它的billboard迫使该几何需要camera。
	m = r3ClassicModel()
	m.Nodes = append(m.Nodes, Node{Kind: "HELP", ObjectID: 2, FileObjectID: 9, ParentID: -1, Flags: 8})
	m.SourceNodes = append([]Node(nil), m.Nodes...)
	m.Pivots = append(m.Pivots, [3]float32{})
	d = r3Compile(t, m)
	if d.Info().CameraDependent {
		t.Fatal("把无关HELP误当骨骼consumer")
	}
	if _, e = d.NewSampler().Sample(r3Input(50)); e != nil {
		t.Fatal(e)
	}
}

func TestR3ClassicSampleConcurrentDefinitionAndGlobals(t *testing.T) {
	m := r3ClassicModel()
	m.GlobalSequences = []uint32{20}
	m.Nodes[0].Translation = r3Track(3, []int32{50, 60}, [][4]float32{{0}, {10}})
	m.Nodes[0].Translation.GlobalSequence = 0
	d := r3Compile(t, m)
	baseline := d.ExportGeometry()
	info := d.Info()
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			s := d.NewSampler()
			for i := 0; i < 20; i++ {
				in := r3Input(0)
				in.InstanceWorld[12] = float32(id * 100)
				in.Time.GlobalElapsedMS = 25
				out, e := s.Sample(in)
				if e != nil {
					errs <- e
					return
				}
				if out.Groups[0][9] != float32(id*100+5) {
					t.Errorf("实例%d被别的scratch污染：%v", id, out.Groups[0])
				}
			}
		}(worker)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
	if !reflect.DeepEqual(baseline, d.ExportGeometry()) || info != d.Info() {
		t.Fatal("并行采样懒写定义")
	}
	if m.Nodes[0].Translation.nativeBound {
		t.Fatal("定义借源轨道懒编译")
	}
}

func TestR3ClassicDefinitionGroupBoundsAndSourceNormalSafety(t *testing.T) {
	d := r3Compile(t, r3ClassicModel())
	geo := d.ExportGeometry().Geosets[0]
	if !geo.GroupBindBounds[0].Valid || !geo.GroupBindBounds[1].Valid || geo.GroupBindBounds[1].Max != [3]float32{1, 1, 0} {
		t.Fatal(geo.GroupBindBounds)
	}
	raw := r3BinaryMesh()
	for i := 0; i+12 < len(raw); i++ {
		if string(raw[i:i+4]) == "NRMS" {
			raw[i+8], raw[i+9], raw[i+10], raw[i+11] = 0, 0, 0xc0, 0x7f
			break
		}
	}
	if _, e := CompileClassic(raw, ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8}); e == nil {
		t.Fatal("把NaN源法线的旧预览修复冒作native正常定义")
	}
}

func TestR3ClassicSamplePivotDontInheritAndCameraAnchor(t *testing.T) {
	t.Run("pivot", func(t *testing.T) {
		m := r3ClassicModel()
		m.Nodes[0].Translation = nil
		m.Nodes[0].Rotation = r3Track(4, []int32{0}, [][4]float32{{0, 0, 1, 0}})
		m.Pivots[0] = [3]float32{1, 0, 0}
		m.Geosets[0].MatrixGroups = [][]uint32{{0}}
		d := r3Compile(t, m)
		in := r3Input(0)
		in.InstanceWorld[12] = 100
		out, e := d.NewSampler().Sample(in)
		if e != nil {
			t.Fatal(e)
		}
		// 根平移100，绕局部x=1的pivot作180度Z旋转：x'=-x+102。
		if out.Groups[0] != (ClassicMatrix48{-1, 0, 0, 0, -1, 0, 0, 0, 1, 102, 0, 0}) {
			t.Fatal(out.Groups[0])
		}
	})
	t.Run("dont-inherit", func(t *testing.T) {
		m := r3ClassicModel()
		m.Nodes[0].Translation = r3Track(3, []int32{0}, [][4]float32{{10}})
		m.Nodes[0].Scaling = r3Track(3, []int32{0}, [][4]float32{{2, 3, 4}})
		m.Nodes[1].Flags = 3
		m.Geosets[0].MatrixGroups = [][]uint32{{1}}
		d := r3Compile(t, m)
		in := r3Input(0)
		in.InstanceWorld[12] = 100
		out, e := d.NewSampler().Sample(in)
		if e != nil {
			t.Fatal(e)
		}
		// 子节点只恢复实例的平移/列长，不能继承父骨的10平移或2/3/4缩放。
		if out.Groups[0] != (ClassicMatrix48{0: 1, 4: 1, 8: 1, 9: 100}) {
			t.Fatal(out.Groups[0])
		}
	})
	t.Run("camera-anchor", func(t *testing.T) {
		m := r3ClassicModel()
		m.Nodes[0].Flags = 0x80
		m.Nodes[0].Translation = r3Track(3, []int32{0}, [][4]float32{{0}})
		m.Pivots[0] = [3]float32{0, 0, 10}
		m.Geosets[0].MatrixGroups = [][]uint32{{0}}
		d := r3Compile(t, m)
		s := d.NewSampler()
		in := r3Input(0)
		in.Camera = ClassicCamera{Present: true, Eye: [3]float32{100, 0, 0}}
		one, e := s.Sample(in)
		if e != nil {
			t.Fatal(e)
		}
		frozen := one.Groups[0]
		if frozen[9] != 10 || frozen[10] != 0 || frozen[11] != -10 {
			t.Fatal(frozen)
		}
		in.Camera.Eye = [3]float32{0, 100, 0}
		two, e := s.Sample(in)
		if e != nil || two.Groups[0][9] != 0 || two.Groups[0][10] != 10 || two.Groups[0][11] != -10 {
			t.Fatal(two, e)
		}
		if frozen[9] != 10 {
			t.Fatal("独立冻结的相机帧被改写")
		}
	})
}

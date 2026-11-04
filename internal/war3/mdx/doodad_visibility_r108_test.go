package mdx

import (
	"encoding/binary"
	"math"
	"testing"
)

func r108CubeView(radius float32) DoodadCullView {
	return DoodadCullView{
		Rect: [4]float32{-radius, -radius, radius, radius},
		Planes: [6][4]float32{
			{1, 0, 0, -radius}, {-1, 0, 0, -radius},
			{0, 1, 0, -radius}, {0, -1, 0, -radius},
			{0, 0, 1, -radius}, {0, 0, -1, -radius},
		},
	}
}

func TestR108DoodadDeclaredVisibilityNativeMath(t *testing.T) {
	// E1–E5 来自施工前冻结的独立手算；不从盒构造或被测可见结果回填 expected。
	for _, test := range []struct {
		name          string
		extent        ModelExtent
		origin, scale [3]float32
		want          DoodadCullBox
		radius        float32
	}{
		{"E1正常短Y修正", ModelExtent{Minimum: [3]float32{-2, -1, -1}, Maximum: [3]float32{2, 1, 1}}, [3]float32{10, 20, 30}, [3]float32{1, 2, 3}, DoodadCullBox{[3]float32{8, 16, 27}, [3]float32{12, 24, 33}}, 40},
		{"E2合成反号宽视图", ModelExtent{Minimum: [3]float32{2, -1, -1}, Maximum: [3]float32{-2, 1, 1}}, [3]float32{}, [3]float32{1, 1, 1}, DoodadCullBox{[3]float32{2, -1, -1}, [3]float32{-2, 1, 1}}, 3},
		{"E3负缩放", ModelExtent{Minimum: [3]float32{-2, -1, -1}, Maximum: [3]float32{2, 1, 1}}, [3]float32{}, [3]float32{-1, 2, -3}, DoodadCullBox{[3]float32{2, -4, 3}, [3]float32{-2, 4, -3}}, 10},
		{"E4非均匀短X修正", ModelExtent{Minimum: [3]float32{-1, -3, -2}, Maximum: [3]float32{1, 3, 2}}, [3]float32{1, 2, 3}, [3]float32{2, 5, 7}, DoodadCullBox{[3]float32{-5, -13, -11}, [3]float32{7, 17, 17}}, 20},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := DoodadDeclaredCullBox(test.extent, test.origin, test.scale)
			if got != test.want {
				t.Fatal("声明盒未保冻结两槽或缩放修正", got, test.want)
			}
			if !DoodadVisibleInView(got, r108CubeView(test.radius)) {
				t.Fatal("冻结宽视图应接纳该盒", got)
			}
			if test.name == "E2合成反号宽视图" {
				for _, radius := range []float32{2, 1} {
					view := r108CubeView(test.radius)
					view.Rect = [4]float32{-radius, -radius, radius, radius}
					if DoodadVisibleInView(got, view) {
						t.Fatal("反号轴接触或窄视图必须由严格二维门拒绝", radius)
					}
				}
			}
			if test.name == "E3负缩放" && DoodadVisibleInView(got, r108CubeView(1)) {
				t.Fatal("负缩放形成的反号轴不应通过窄二维视图")
			}
		})
	}
	t.Run("E5零点一边界", func(t *testing.T) {
		for _, test := range []struct{ x, want uint32 }{
			{0x3dcccccd, 0x3dcccccd}, {0x3dccccce, 0x40000000},
		} {
			extent := ModelExtent{Maximum: [3]float32{math.Float32frombits(test.x), 2, 1}}
			got := DoodadDeclaredCullBox(extent, [3]float32{}, [3]float32{1, 1, 1})
			if math.Float32bits(got.Corner2[0]) != test.want || got.Corner2[1] != 2 || got.Corner2[2] != 1 {
				t.Fatal("0.1 严格阈值或独立 f32 除乘落点不符", test.x, got)
			}
		}
	})
	t.Run("原形无序比较与符号零", func(t *testing.T) {
		extent := ModelExtent{Minimum: [3]float32{2, 0, 0}, Maximum: [3]float32{math.Float32frombits(0x7fc00001), 1, 1}}
		if got := DoodadDeclaredCullBox(extent, [3]float32{}, [3]float32{1, 1, 1}); !math.IsNaN(float64(got.Corner1[0])) {
			t.Fatal("原无序比较分支被有限域等价式改写", got)
		}
		negativeZero := math.Float32frombits(0x80000000)
		box := DoodadCullBox{[3]float32{1, 1, 1}, [3]float32{-1, -1, -1}}
		view := r108CubeView(2)
		for i := range view.Planes {
			view.Planes[i] = [4]float32{negativeZero, negativeZero, negativeZero, negativeZero}
		}
		if !DoodadVisibleInView(box, view) {
			t.Fatal("法线负零应选第一槽，距离负零应被原符号位门接纳")
		}
		view.Planes[0][3] = 0
		if DoodadVisibleInView(box, view) {
			t.Fatal("距离正零必须被原符号位门拒绝")
		}
	})
	t.Run("通用正序声明二维与六面独立拒绝", func(t *testing.T) {
		view := r108CubeView(512)
		view.Rect = [4]float32{-768, -768, 768, 768}
		// 这些声明盒均为正序；GEOS可另在原点，不借实际几何晚裁剪充声明门证明。
		for _, test := range []struct {
			minX, maxX    float32
			comparisons   [4]bool
			rightDistance float32
		}{
			{1024, 1026, [4]bool{false, true, true, true}, 512},
			{600, 602, [4]bool{true, true, true, true}, 88},
		} {
			extent := ModelExtent{Minimum: [3]float32{test.minX, -1, -1}, Maximum: [3]float32{test.maxX, 1, 1}}
			box := DoodadDeclaredCullBox(extent, [3]float32{}, [3]float32{1, 1, 1})
			comparisons := [4]bool{view.Rect[2] > box.Corner1[0], view.Rect[3] > box.Corner1[1], box.Corner2[0] > view.Rect[0], box.Corner2[1] > view.Rect[1]}
			if comparisons != test.comparisons || box.Corner1[0]-512 != test.rightDistance || DoodadVisibleInView(box, view) {
				t.Fatal("正序离屏或六面独立拒绝偏离冻结值", box, comparisons, test)
			}
		}
	})
	t.Run("真D041正序Far30000保留", func(t *testing.T) {
		// 交付原字先Radius再Min/Max；相机沿独立VP冻结，不把合成反号例冒充真D041。
		extent := ModelExtent{Radius: 1280, Minimum: [3]float32{-1280, -1280, -1280}, Maximum: [3]float32{1280, 1280, 1280}}
		box := DoodadDeclaredCullBox(extent, [3]float32{5049.65185546875, -9978.955078125, 118}, [3]float32{14, 52, 61.69240188598633})
		want := DoodadCullBox{[3]float32{-12870.34765625, -76538.953125, -78848.2734375}, [3]float32{22969.65234375, 56581.046875, 79084.2734375}}
		if box != want {
			t.Fatal("真D041有效原轴缩放或正序两槽不符", box, want)
		}
		view := DoodadCullView{
			Rect: [4]float32{-9650.099609375, -16847.5, 31650.099609375, 7606.150390625},
			Planes: [6][4]float32{
				{-1.4711613655090332, -0.4226182699203491, 0.9063078165054321, 2279.369140625},
				{1.4711613655090332, -0.4226182699203491, 0.9063078165054321, -30086.181640625},
				{0, 1.7654024362564087, 1.9265986680984497, 14642.890625},
				{0, -2.6106390953063965, -0.11398303508758545, -42449.703125},
				{0, -0.4228437840938568, 0.9067913889884949, -13894.81640625},
				{0, 0.00022551417350769043, -0.00048357248306274414, -8.58984375},
			},
		}
		comparisons := [4]bool{view.Rect[2] > box.Corner1[0], view.Rect[3] > box.Corner1[1], box.Corner2[0] > view.Rect[0], box.Corner2[1] > view.Rect[1]}
		if comparisons != [4]bool{true, true, true, true} || !DoodadVisibleInView(box, view) {
			t.Fatal("真D041应通过当前声明门；黑面是否消失不属于本门断言", comparisons)
		}
	})
}

func r108ExtentSource(t testing.TB, source []byte, extent *ModelExtent) []byte {
	t.Helper()
	var chunks []r30VersionChunk
	for i, chunk := range r30VersionChunks(t, source) {
		if chunk.tag != "MODL" {
			chunks = append(chunks, chunk)
		}
		if i == 0 && extent != nil {
			// MODL 的 372B 及 340/344/356 偏移沿既有 reader 和已交 8227B0 的 Radius→Min→Max 读序。
			body := make([]byte, 372)
			binary.LittleEndian.PutUint32(body[340:], math.Float32bits(extent.Radius))
			for axis := 0; axis < 3; axis++ {
				binary.LittleEndian.PutUint32(body[344+axis*4:], math.Float32bits(extent.Minimum[axis]))
				binary.LittleEndian.PutUint32(body[356+axis*4:], math.Float32bits(extent.Maximum[axis]))
			}
			chunks = append(chunks, r30VersionChunk{tag: "MODL", body: body})
		}
	}
	return r30VersionJoin(chunks...)
}

func r108CheckExtent(t testing.TB, got ModelExtent, present bool, want *ModelExtent) {
	t.Helper()
	if present != (want != nil) {
		t.Fatal("声明盒存在资格不符", present, want)
	}
	expected := ModelExtent{}
	if want != nil {
		expected = *want
	}
	for i, pair := range [][2]float32{
		{got.Radius, expected.Radius},
		{got.Minimum[0], expected.Minimum[0]}, {got.Minimum[1], expected.Minimum[1]}, {got.Minimum[2], expected.Minimum[2]},
		{got.Maximum[0], expected.Maximum[0]}, {got.Maximum[1], expected.Maximum[1]}, {got.Maximum[2], expected.Maximum[2]},
	} {
		if math.Float32bits(pair[0]) != math.Float32bits(pair[1]) {
			t.Fatal("声明盒原字未按值保留", i, math.Float32bits(pair[0]), math.Float32bits(pair[1]))
		}
	}
}

func TestR108GameModelRootExtentMetadata(t *testing.T) {
	var empty *NodePoseDefinition
	extent, present := empty.RootExtent()
	r108CheckExtent(t, extent, present, nil)
	d041 := ModelExtent{Radius: 1280, Minimum: [3]float32{-1280, -1280, -1280}, Maximum: [3]float32{1280, 1280, 1280}}
	inverted := ModelExtent{Radius: 1280, Minimum: [3]float32{1280, -1280, -1280}, Maximum: [3]float32{-1280, 1280, 1280}}
	ieee := ModelExtent{Radius: math.Float32frombits(0x80000000), Minimum: [3]float32{math.Float32frombits(0x7fc00042), -2, -3}, Maximum: [3]float32{-4, 5, 6}}
	pureP2 := r30VersionBinary(t, r13PRE2Source(1, "", "", nil))
	pureRibbon := r30VersionBinary(t, r16Source("", 0))
	for _, test := range []struct {
		name, mode            string
		source                []byte
		extent                *ModelExtent
		classic, pre2, ribbon bool
	}{
		{"Game混合正序", "game", r30VersionBinary(t, r30VersionMixedText(true)), &d041, true, true, true},
		{"Game纯P2正序", "game", pureP2, &d041, false, true, false},
		{"Game纯RIBB正序", "game", pureRibbon, &d041, false, false, true},
		{"Legacy纯P2正序", "pre2", pureP2, &d041, false, true, false},
		{"Legacy纯RIBB正序", "ribbon", pureRibbon, &d041, false, false, true},
		{"Game合成反号", "game", pureP2, &inverted, false, true, false},
		{"Game缺MODL", "game", pureP2, nil, false, true, false},
		{"Legacy缺MODL", "pre2", pureP2, nil, false, true, false},
		{"Game原IEEE字", "game", pureP2, &ieee, false, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := r108ExtentSource(t, test.source, test.extent)
			options := ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8}
			var nodePose *NodePoseDefinition
			switch test.mode {
			case "game":
				quote, err := QuoteGameNativeKRTX8Compile(source, options, 1<<30)
				if err != nil {
					t.Fatal("合法元数据夹具未过聚合报价", err)
				}
				compiled, err := CompileGameModelNativeKRTX8(source, options, RibbonCompileBudget{MaxWorkspaceBytes: quote.WorkspacePeakUpper, MaxRetainedBytes: quote.RetainedUpper, MaxWorkSteps: quote.WorkStepsUpper})
				if err != nil {
					t.Fatal("合法元数据夹具未到共同根断言", err)
				}
				if (compiled.Classic != nil) != test.classic || (compiled.PRE2 != nil) != test.pre2 || (compiled.Ribbon != nil) != test.ribbon || compiled.NodePose == nil {
					t.Fatal("聚合夹具未生成预定消费者", test.name)
				}
				r108CheckExtent(t, compiled.RootExtent, compiled.HasRootExtent, test.extent)
				nodePose = compiled.NodePose
				for _, consumerRoot := range []*NodePoseDefinition{compiled.Classic.NodePoseDefinition(), compiled.PRE2.NodePoseDefinition(), compiled.Ribbon.NodePoseDefinition()} {
					if consumerRoot != nil && consumerRoot != nodePose {
						t.Fatal("聚合消费者未共享现有共同根")
					}
				}
				compiled.RootExtent.Minimum[0] = 999
			case "pre2":
				compiled, err := CompilePRE2(source, options)
				if err != nil || compiled == nil || compiled.Info().EmitterCount != 1 {
					t.Fatal("合法 Legacy PRE2 未到已有共同根", err)
				}
				nodePose = compiled.NodePoseDefinition()
			case "ribbon":
				quote, err := QuoteRibbonCompile(source, options, 1<<30)
				if err != nil {
					t.Fatal("合法 Legacy RIBB 未过已有报价", err)
				}
				compiled, err := CompileRibbon(source, options, RibbonCompileBudget{MaxWorkspaceBytes: quote.WorkspacePeakUpper, MaxRetainedBytes: quote.RetainedUpper, MaxWorkSteps: quote.WorkStepsUpper})
				if err != nil || compiled == nil || compiled.Info().EmitterCount != 1 {
					t.Fatal("合法 Legacy RIBB 未到已有共同根", err)
				}
				nodePose = compiled.NodePoseDefinition()
			}
			if nodePose == nil {
				t.Fatal("现有消费者没有共同根，不能冒充已知缺声明盒")
			}
			got, has := nodePose.RootExtent()
			r108CheckExtent(t, got, has, test.extent)
			got.Minimum[0], got.Maximum[0], got.Radius = 999, 999, 999
			for i := range source {
				source[i] = 0
			}
			got, has = nodePose.RootExtent()
			r108CheckExtent(t, got, has, test.extent)
		})
	}
}

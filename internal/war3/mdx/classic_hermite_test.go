package mdx

import "testing"

func TestClassicHermiteValueAndTangents(t *testing.T) {
	check := func(mode uint32, a, b *TrackKey, ratio, want float32) {
		t.Helper()
		track := classicTrack{interpolation: mode, dimensions: 3}
		if got := track.nodeVectorPair(a, b, ratio, 2, false, [3]float32{}); got != ([3]float32{want, want, want}) {
			t.Errorf("向量 mode=%d t=%g 得到 %v，预期各轴 %g", mode, ratio, got, want)
		}
		if got := classicGameScalarValue(mode, a, b, ratio, false); got != want {
			t.Errorf("标量 mode=%d t=%g 得到 %g，预期 %g", mode, ratio, got, want)
		}
	}

	constant := TrackKey{Value: [4]float32{1, 1, 1}}
	for _, ratio := range []float32{0, .125, .25, .5, .75, .875, 1} {
		check(2, &constant, &constant, ratio, 1)
	}
	left := TrackKey{Value: [4]float32{1, 1, 1}, InTan: [4]float32{32, 32, 32}, OutTan: [4]float32{2, 2, 2}}
	right := TrackKey{Value: [4]float32{3, 3, 3}, InTan: [4]float32{4, 4, 4}, OutTan: [4]float32{64, 64, 64}}
	check(2, &left, &right, 0, 1)
	// Hermite 中点为两端值平均加左切线的 1/8、减右切线的 1/8。
	check(2, &left, &right, .5, 1.75)
	check(2, &left, &right, 1, 3)
	check(3, &left, &right, .5, 2.75)
}

func TestClassicHermiteGlobalScaleNodePose(t *testing.T) {
	// 模拟基地模型的 KGSC 全局循环，横向恒为 1，仅高度变化。
	track := `Scaling 3 { Hermite, GlobalSeqId 0,
		0:{1,1,1}, InTan {0,0,0}, OutTan {0,0,0},
		500:{1,1,1.2}, InTan {0,0,0}, OutTan {0,0,0},
		1000:{1,1,1}, InTan {0,0,0}, OutTan {0,0,0},
	}`
	source := append(r37Source(track, 1000, false), []byte(`GlobalSequences 1 { Duration 1000, }`)...)
	raw := r31AppearanceInput(t, source, ClassicBinaryMDX)
	definition, err := CompileClassicGameNodeArithmetic(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	pose := definition.NodePoseDefinition()
	state, err := pose.NewState()
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range []struct {
		elapsed uint32
		z       float32
	}{{0, 1}, {250, 1.1}, {500, 1.2}, {750, 1.1}, {1000, 1}, {1250, 1.1}} {
		input := r46Input(150, false, uint64(i+1))
		input.Time.GlobalElapsedMS = c.elapsed
		_, result, err := pose.Prepare(state, input)
		if err != nil {
			t.Fatal(err)
		}
		world, err := result.NodeWorld(0)
		want := ClassicMatrix48{0: 1, 4: 1, 8: c.z}
		if err != nil || world != want {
			t.Fatalf("全局时间 %d 的矩阵为 %v，预期 %v，错误 %v", c.elapsed, world, want, err)
		}
	}
}

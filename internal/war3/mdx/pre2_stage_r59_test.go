package mdx

import (
	"errors"
	"math"
	"testing"
)

// 两份21字输入及全部预期在R59实施前冻结，不调用产品或旧参考生成。
func r59StageInputs() (PRE2Stage, PRE2Stage) {
	s := PRE2Stage{Words: [21]uint32{
		0x000000e0, 0x000000a0, 0x00000050, 0xffffffc0,
		0x00000000, 0x00000004, 0x00000004, 0xfffffffc,
		0xc3480000, 0x3f800000, 0x00000000, 0x3f800000,
		0x10203040, 0xf0c08000, 0x00000000, 0x00000003,
		0x00000003, 0x00000000, 0x43480000, 0x00000000, 0x3f800000,
	}}
	u := PRE2Stage{Words: [21]uint32{
		0x00000000, 0x00000000, 0x00000000, 0x00000000,
		0x00000000, 0x00000002, 0x00000000, 0x00000002,
		0xc3480000, 0x3f800000, 0x00000000, 0x3f800000,
		0xffffffff, 0xffffffff, 0x00000000, 0x00000001,
		0x00000000, 0x00000001, 0x43480000, 0x00000000, 0x43480000,
	}}
	return s, u
}

type r59StageCase struct {
	name       string
	stage      PRE2Stage
	ageBits    uint32
	want       [4]uint32
	scaleClass string
}

func r59CheckStageSample(t testing.TB, tc r59StageCase) {
	t.Helper()
	got, err := SamplePRE2Stage(tc.stage, math.Float32frombits(tc.ageBits))
	if err != nil {
		t.Fatal("R59完整采样被错误拒绝", tc.name, err)
	}
	if got.PackedARGB != tc.want[0] || got.HeadCell != tc.want[1] || got.TailCell != tc.want[2] {
		t.Fatalf("R59颜色／两cell不同：%s，实际%08x/%d/%d，期望%08x/%d/%d", tc.name, got.PackedARGB, got.HeadCell, got.TailCell, tc.want[0], tc.want[1], tc.want[2])
	}
	switch tc.scaleClass {
	case "NaN":
		if !math.IsNaN(float64(got.Scale)) {
			t.Fatal("R59内部无效运算未保NaN类别", tc.name, got.Scale)
		}
	case "+Inf":
		if !math.IsInf(float64(got.Scale), 1) {
			t.Fatal("R59内部正溢出未保类别", tc.name, got.Scale)
		}
	case "-Inf":
		if !math.IsInf(float64(got.Scale), -1) {
			t.Fatal("R59内部负溢出未保类别", tc.name, got.Scale)
		}
	default:
		if math.Float32bits(got.Scale) != tc.want[3] {
			t.Fatalf("R59半径位型不同：%s，实际%08x，期望%08x", tc.name, math.Float32bits(got.Scale), tc.want[3])
		}
	}
}

func TestR59PRE2StageNativeSampling(t *testing.T) {
	t.Run("finite_ratio_color_scale", func(t *testing.T) {
		s, _ := r59StageInputs()
		cancellation := s
		for i := 0; i < 4; i++ {
			cancellation.Words[i] = 0
		}
		cancellation.Words[8] = 0x3f800000
		cancellation.Words[12], cancellation.Words[13] = 0x10203040, 0x10203040
		cancellation.Words[18], cancellation.Words[19] = 0, 0x3f800000
		cases := []struct {
			r59StageCase
			ratioBits uint32
		}{
			{r59StageCase{"ratio有限消去", cancellation, 0xbba57eb5, [4]uint32{0x10203040, 0, 4, 0x00000000}, ""}, 0x00000000},
			{r59StageCase{"四通道中点", s, 0x3f000000, [4]uint32{0x80705820, 2, 2, 0x42c80000}, ""}, 0x3f000000},
			{r59StageCase{"半径末端消去", s, 0x3f800000, [4]uint32{0xeebf7f00, 3, 0, 0x3f800000}, ""}, 0x3f7eb852},
		}
		for _, tc := range cases {
			if got := p2stageRatio(tc.stage, math.Float32frombits(tc.ageBits)); math.Float32bits(got) != tc.ratioBits {
				t.Fatalf("R59逐f32比例不同：%s，实际%08x，期望%08x", tc.name, math.Float32bits(got), tc.ratioBits)
			}
			r59CheckStageSample(t, tc.r59StageCase)
		}
	})
	t.Run("atlas_repeat_branches", func(t *testing.T) {
		s, u := r59StageInputs()
		zero, triple := s, s
		zero.Words[20], triple.Words[20] = 0, 0x40400000
		for _, tc := range []r59StageCase{
			{"零重复保原逆向cell", zero, 0x3f000000, [4]uint32{0x80705820, 0, 4, 0x42c80000}, ""},
			{"三重复余数", triple, 0x3f000000, [4]uint32{0x80705820, 2, 2, 0x42c80000}, ""},
			{"二百重复乘积先落f32", u, 0x00000000, [4]uint32{0xffffffff, 0, 0, 0x43470000}, ""},
		} {
			r59CheckStageSample(t, tc)
		}
	})
	t.Run("internal_ieee_and_external_age", func(t *testing.T) {
		s, u := r59StageInputs()
		zeroDuration := s
		zeroDuration.Words[9], zeroDuration.Words[11] = 0x7f800000, 0
		deltaInf := s
		deltaInf.Words[8], deltaInf.Words[18], deltaInf.Words[19] = 0x7f800000, 0xff7fffff, 0x7f7fffff
		scaleOverflow := u
		scaleOverflow.Words[8], scaleOverflow.Words[18], scaleOverflow.Words[19], scaleOverflow.Words[20] = 0x7f7fffff, 0xff7fffff, 0, 0x3f800000
		repeatOverflow := u
		repeatOverflow.Words[8], repeatOverflow.Words[18], repeatOverflow.Words[19], repeatOverflow.Words[20] = 0, 0x40000000, 0x40000000, 0x7f7fffff
		// 仅NaN浮点本身不锁payload；本固定invalid类别的颜色／cell仍核实际byte提取。
		for _, tc := range []r59StageCase{
			{"零段无效运算", zeroDuration, 0x00000000, [4]uint32{0, 0, 0, 0}, "NaN"},
			{"内部无穷比例", zeroDuration, 0x3e800000, [4]uint32{0, 0, 0, 0xff800000}, "-Inf"},
			{"有限端点派生无穷差", deltaInf, 0x3f000000, [4]uint32{0x80705820, 2, 2, 0x7f800000}, "+Inf"},
			{"有限半径中间溢出", scaleOverflow, 0x40000000, [4]uint32{0xffffffff, 3, 3, 0x7f800000}, "+Inf"},
			{"有限重复中间溢出", repeatOverflow, 0x40000000, [4]uint32{0xffffffff, 0, 0, 0x40000000}, ""},
		} {
			r59CheckStageSample(t, tc)
		}
		for _, ageBits := range []uint32{0x7f800000, 0xff800000, 0x7fc00000} {
			if _, err := SamplePRE2Stage(s, math.Float32frombits(ageBits)); !errors.Is(err, ErrPRE2Input) {
				t.Fatalf("R59非有限外部年龄未拒绝：%08x，错误%v", ageBits, err)
			}
		}
	})
}

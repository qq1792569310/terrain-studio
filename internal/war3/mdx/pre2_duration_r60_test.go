package mdx

import (
	"strings"
	"testing"
	"unsafe"
)

type r60DurationCase struct {
	name   string
	middle string
	want   [2][21]uint32
}

func r60DurationSource(middle string) []byte {
	source := string(r13PRE2Source(1, "", "", nil))
	replacer := strings.NewReplacer(
		"LifeSpan 2", "LifeSpan 1",
		"Time 0.5", "Time "+middle,
		"Alpha {255,128,0}", "Alpha {255,255,255}",
		"ParticleScaling {1,2,0}", "ParticleScaling {4,4,4}",
		"LifeSpanUVAnim {0,3,2}", "LifeSpanUVAnim {0,1,200}",
		"DecayUVAnim {2,1,1}", "DecayUVAnim {0,1,200}",
		"TailUVAnim {3,0,9}", "TailUVAnim {0,1,200}",
		"TailDecayUVAnim {1,2,9}", "TailDecayUVAnim {0,1,200}",
	)
	return []byte(replacer.Replace(source))
}

func r60CheckDurationDefinition(t testing.TB, tc r60DurationCase) {
	t.Helper()
	d, err := CompilePRE2(r60DurationSource(tc.middle), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("R60正常源构造被拒绝", tc.name, err)
	}
	if d.Info().CompilerABI != 1 {
		t.Fatal("R60时长修复改变既有ABI", tc.name, d.Info().CompilerABI)
	}
	emitters := d.PRE2Emitters()
	if len(emitters) != 1 {
		t.Fatal("R60正常源发射器数量不同", tc.name, len(emitters))
	}
	for i, want := range tc.want {
		if got := emitters[0].Stages[i].Words; got != want {
			t.Fatalf("R60完整21字构造不同：%s，段%d，实际%08x，期望%08x", tc.name, i, got, want)
		}
	}
}

// 四份正常源与两段21字预期在实施前独立冻结，不调用产品或旧参考生成。
func TestR60PRE2StageDuration(t *testing.T) {
	if size := unsafe.Sizeof(PRE2Stage{}); size != 84 {
		t.Fatal("R60时长修复改变原84B阶段尺寸", size)
	}
	t.Run("finite_duration_rounding", func(t *testing.T) {
		r60CheckDurationDefinition(t, r60DurationCase{
			name:   "普通有限duration先落f32",
			middle: "0.00000004470348358154296875",
			want: [2][21]uint32{
				{
					0x00000000, 0x00000000, 0x00000000, 0x00000000,
					0x00000000, 0x00000002, 0x00000000, 0x00000002,
					0x00000000, 0x4baaaaab, 0x00000000, 0x33400000,
					0xffffffff, 0xffffffff, 0x00000000, 0x00000001,
					0x00000000, 0x00000001, 0x40800000, 0x40800000, 0x43480000,
				},
				{
					0x00000000, 0x00000000, 0x00000000, 0x00000000,
					0x00000000, 0x00000002, 0x00000000, 0x00000002,
					0x00000000, 0x3f800001, 0x33400000, 0x3f800000,
					0xffffffff, 0xffffffff, 0x00000000, 0x00000001,
					0x00000000, 0x00000001, 0x40800000, 0x40800000, 0x43480000,
				},
			},
		})
	})
	t.Run("signed_zero_duration", func(t *testing.T) {
		for _, tc := range []r60DurationCase{
			{
				name:   "正零duration保正无穷",
				middle: "0",
				want: [2][21]uint32{
					{
						0x00000000, 0x00000000, 0x00000000, 0x00000000,
						0x00000000, 0x00000002, 0x00000000, 0x00000002,
						0x00000000, 0x7f800000, 0x00000000, 0x00000000,
						0xffffffff, 0xffffffff, 0x00000000, 0x00000001,
						0x00000000, 0x00000001, 0x40800000, 0x40800000, 0x43480000,
					},
					{
						0x00000000, 0x00000000, 0x00000000, 0x00000000,
						0x00000000, 0x00000002, 0x00000000, 0x00000002,
						0x00000000, 0x3f800000, 0x00000000, 0x3f800000,
						0xffffffff, 0xffffffff, 0x00000000, 0x00000001,
						0x00000000, 0x00000001, 0x40800000, 0x40800000, 0x43480000,
					},
				},
			},
			{
				name:   "负零duration保负无穷",
				middle: "-0",
				want: [2][21]uint32{
					{
						0x00000000, 0x00000000, 0x00000000, 0x00000000,
						0x00000000, 0x00000002, 0x00000000, 0x00000002,
						0x00000000, 0xff800000, 0x00000000, 0x80000000,
						0xffffffff, 0xffffffff, 0x00000000, 0x00000001,
						0x00000000, 0x00000001, 0x40800000, 0x40800000, 0x43480000,
					},
					{
						0x00000000, 0x00000000, 0x00000000, 0x00000000,
						0x00000000, 0x00000002, 0x00000000, 0x00000002,
						0x00000000, 0x3f800000, 0x80000000, 0x3f800000,
						0xffffffff, 0xffffffff, 0x00000000, 0x00000001,
						0x00000000, 0x00000001, 0x40800000, 0x40800000, 0x43480000,
					},
				},
			},
		} {
			r60CheckDurationDefinition(t, tc)
		}
	})
	t.Run("subnormal_duration_ieee", func(t *testing.T) {
		r60CheckDurationDefinition(t, r60DurationCase{
			name:   "最小正subnormal段保内部正无穷",
			middle: "1.401298464324817e-45",
			want: [2][21]uint32{
				{
					0x00000000, 0x00000000, 0x00000000, 0x00000000,
					0x00000000, 0x00000002, 0x00000000, 0x00000002,
					0x00000000, 0x7f800000, 0x00000000, 0x00000001,
					0xffffffff, 0xffffffff, 0x00000000, 0x00000001,
					0x00000000, 0x00000001, 0x40800000, 0x40800000, 0x43480000,
				},
				{
					0x00000000, 0x00000000, 0x00000000, 0x00000000,
					0x00000000, 0x00000002, 0x00000000, 0x00000002,
					0x00000000, 0x3f800000, 0x00000001, 0x3f800000,
					0xffffffff, 0xffffffff, 0x00000000, 0x00000001,
					0x00000000, 0x00000001, 0x40800000, 0x40800000, 0x43480000,
				},
			},
		})
	})
}

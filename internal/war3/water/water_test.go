package water

import (
	"errors"
	"math"
	"math/big"
	"math/bits"
	"sync"
	"testing"
)

func phaseBits(s PhaseState) [8]uint32 {
	return [8]uint32{math.Float32bits(s.Offset[0]), math.Float32bits(s.Offset[1]), math.Float32bits(s.Offset[2]), uint32(s.Direction[0]), uint32(s.Direction[1]), uint32(s.Direction[2]), math.Float32bits(s.TextureTime), uint32(s.TextureIndex)}
}
func phaseRules() PhaseRules {
	return PhaseRules{Cells: 1, Max: [3]float32{128, 128, 1}, Rate: [3]float32{128, 128, 1}, Reverse: [2]bool{true, true}, TextureCount: 64, TextureRate: 1}
}
func depthRules() DepthRules {
	return DepthRules{MinDepth: 2, MaxDepth: 99, DeepLevel: 40, SMin: [4]uint8{201, 3, 17, 29}, SMax: [4]uint8{10, 219, 240, 7}, DMin: [4]uint8{11, 22, 33, 44}, DMax: [4]uint8{231, 6, 110, 250}}
}

func TestR5WaterMillisecondsRNE(t *testing.T) {
	check := func(delta uint32) {
		t.Helper()
		want := refStore(refMul(refInteger(int64(delta)), refFloat(math.Float32frombits(0x3a83126f))))
		if got := SecondsFromMilliseconds(delta); math.Float32bits(got) != math.Float32bits(want) {
			t.Fatalf("delta=%d got=%08x want=%08x", delta, math.Float32bits(got), math.Float32bits(want))
		}
	}
	for _, delta := range []uint32{0, 1, 16, 17, 1000, 65535, 16777215, 16777216, 16777217, 1 << 31, math.MaxUint32} {
		check(delta)
	}
	if math.Float32bits(SecondsFromMilliseconds(1)) != 0x3a83126f {
		t.Fatal("原毫秒常量位型丢失")
	}
	// 解精确模方程构造f32半途点±1；不从产品输出挑选期望。
	differences := 0
	for length := 54; length <= 56; length++ {
		modulus := new(big.Int).Lsh(big.NewInt(1), uint(length-24))
		inverse := new(big.Int).ModInverse(big.NewInt(8589935), modulus)
		for _, offset := range []int64{-1, 1} {
			half := new(big.Int).Rsh(new(big.Int).Set(modulus), 1)
			half.Add(half, big.NewInt(offset))
			base := new(big.Int).Mod(new(big.Int).Mul(half, inverse), modulus).Uint64()
			for delta := base; delta <= math.MaxUint32; delta += modulus.Uint64() {
				if bits.Len64(delta*8589935) != length {
					continue
				}
				check(uint32(delta))
				want := refStore(refMul(refInteger(int64(delta)), refFloat(math.Float32frombits(0x3a83126f))))
				doubleRounded := float32(float64(delta) * float64(math.Float32frombits(0x3a83126f)))
				if math.Float32bits(want) != math.Float32bits(doubleRounded) {
					differences++
				}
			}
		}
	}
	if differences == 0 {
		t.Fatal("没有覆盖毫秒先经float64的双舍入反例")
	}
}

func TestR5WaterPhaseConstructorAndReference(t *testing.T) {
	r := PhaseRules{Cells: 2, Min: [3]float32{256, -512, -2}, Max: [3]float32{512, 256, 2}, Rate: [3]float32{-128, 64, 0.5}, TextureCount: 7, TextureOffset: 2, TextureRate: 3}
	original := r
	d, err := CompilePhase(r)
	if err != nil {
		t.Fatal(err)
	}
	if d.min != [3]float32{1, -2, -2} || d.max != [3]float32{2, 1, 2} || d.rate != [3]float32{-0.5, 0.25, 0.5} {
		t.Fatal("XY归一或未归一Z不符")
	}
	initial := d.InitialState()
	if initial != (PhaseState{Direction: [3]int32{1, 1, 1}}) {
		t.Fatal("构造偷作夹边或offset")
	}
	r.Min = [3]float32{99, 99, 99}
	r.TextureRate = 99
	got, err := d.Advance(initial, 0)
	want, ok := refPhase(original, PhaseState{Direction: [3]int32{1, 1, 1}}, 0)
	if err != nil || !ok || phaseBits(got) != phaseBits(want) || got.TextureIndex != 2 || got.Offset[0] != 1 {
		t.Fatalf("首次update不符 got=%+v want=%+v err=%v", got, want, err)
	}
	tiny := phaseRules()
	tiny.Rate[0] = -math.SmallestNonzeroFloat32
	underflow, err := CompilePhase(tiny)
	if err != nil || math.Float32bits(underflow.rate[0]) != 0x80000000 {
		t.Fatal("XY归一丢失次正规数下溢的负零", err)
	}
}

func TestR5WaterPhaseStrictEdgesAndOneWrap(t *testing.T) {
	r := phaseRules()
	d, err := CompilePhase(r)
	if err != nil {
		t.Fatal(err)
	}
	one, err := d.Advance(d.InitialState(), 1)
	if err != nil || one.Offset != [3]float32{1, 1, 1} || one.Direction != [3]int32{1, 1, 1} {
		t.Fatal("等于端点不应翻向", one, err)
	}
	clamped, err := d.Advance(one, 0.25)
	if err != nil || clamped.Offset != [3]float32{1, 1, 1} || clamped.Direction != [3]int32{-1, -1, -1} {
		t.Fatal("严格越界应夹边丢弃超程", clamped, err)
	}
	back, err := d.Advance(clamped, 0.25)
	if err != nil || back.Offset != [3]float32{0.75, 0.75, 0.75} {
		t.Fatal("折返下一步错误", back, err)
	}
	r.Reverse = [2]bool{}
	d, err = CompilePhase(r)
	if err != nil {
		t.Fatal(err)
	}
	state := d.InitialState()
	state.Offset = [3]float32{2.25, -1.25, 0}
	wrapped, err := d.Advance(state, 0)
	if err != nil || wrapped.Offset[0] != 1.25 || wrapped.Offset[1] != -0.25 || wrapped.Direction != state.Direction {
		t.Fatal("UV必须只加减一次1，dt0也可能改变", wrapped, err)
	}
	if state.Offset != [3]float32{2.25, -1.25, 0} {
		t.Fatal("改写了输入状态")
	}
}

func TestR5WaterPhaseFSTAndUnroundedTime(t *testing.T) {
	r := phaseRules()
	r.Rate = [3]float32{0x1p-53, 0x1p-53, 0x1p-60}
	d, err := CompilePhase(r)
	if err != nil {
		t.Fatal(err)
	}
	p := PhaseState{Offset: [3]float32{1, 1, 1}, Direction: [3]int32{1, 1, 1}, TextureTime: 1 << 24}
	got, err := d.Advance(p, 1)
	if err != nil {
		t.Fatal(err)
	}
	// 1+2^-60在RNE64仍大于1，普通float64已丢增量；U落f32读1，V/Z翻向。
	if got.Direction != [3]int32{1, -1, -1} || got.Offset != [3]float32{1, 1, 1} {
		t.Fatal("U/V/Z存储比较域被合并", got)
	}
	// 2^24+1的f32存储是2^24，但本次64帧周期应消费寄存器余相1。
	if got.TextureTime != 1<<24 || got.TextureIndex != 1 {
		t.Fatal("用已存time替代本次x87 T", got)
	}
	want, ok := refPhase(r, p, 1)
	if !ok || phaseBits(got) != phaseBits(want) {
		t.Fatal("独立原顺序参考不一致")
	}
}

func TestR5WaterPhaseContinuousAndFailures(t *testing.T) {
	r := PhaseRules{Cells: 3, Min: [3]float32{-4, -8, -1}, Max: [3]float32{36, 20, 1}, Rate: [3]float32{-6, 5, -0.75}, Reverse: [2]bool{true, false}, TextureCount: 17, TextureOffset: 3, TextureRate: 13.3}
	d, err := CompilePhase(r)
	if err != nil {
		t.Fatal(err)
	}
	actual := d.InitialState()
	expected := PhaseState{Direction: [3]int32{1, 1, 1}}
	for step := 0; step < 48; step++ {
		delta := []float32{0, 0.016, 0.125, 0.5, 1.25, 0.03125}[step%6]
		actual, err = d.Advance(actual, delta)
		var ok bool
		expected, ok = refPhase(r, expected, delta)
		if err != nil || !ok || phaseBits(actual) != phaseBits(expected) {
			t.Fatalf("step=%d got=%+v want=%+v err=%v", step, actual, expected, err)
		}
	}
	badRules := []PhaseRules{r, r, r, r, r}
	badRules[0].Cells = 0
	badRules[1].TextureCount = 0
	badRules[2].TextureRate = 0
	badRules[3].Min[0] = math.Float32frombits(0x7fc00001)
	badRules[4].Max[2] = -2
	for i, rules := range badRules {
		if _, err := CompilePhase(rules); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("坏规则%d未拒绝", i)
		}
	}
	for _, modify := range []func(*PhaseState){func(p *PhaseState) { p.Direction[0] = 0 }, func(p *PhaseState) { p.TextureIndex = 17 }, func(p *PhaseState) { p.TextureTime = -1 }, func(p *PhaseState) { p.Offset[2] = float32(math.Inf(1)) }} {
		p := actual
		modify(&p)
		before := phaseBits(p)
		out, err := d.Advance(p, 0)
		if !errors.Is(err, ErrInvalidInput) || out != (PhaseState{}) || phaseBits(p) != before {
			t.Fatal("坏状态未原子失败")
		}
	}
	for _, offset := range []int32{-1, math.MaxInt32} {
		rules := phaseRules()
		rules.TextureOffset = offset
		d, err := CompilePhase(rules)
		if err != nil {
			t.Fatal(err)
		}
		p := d.InitialState()
		before := p
		delta := float32(0)
		if offset > 0 {
			delta = 1
		}
		out, err := d.Advance(p, delta)
		if !errors.Is(err, ErrInvalidInput) || out != (PhaseState{}) || p != before {
			t.Fatal("负索引或偏移溢出被修成成功", out, err)
		}
	}
	for _, delta := range []float32{-1, float32(math.Inf(1)), math.Float32frombits(0x7fc00000)} {
		if _, err := d.Advance(d.InitialState(), delta); !errors.Is(err, ErrInvalidInput) {
			t.Fatal("坏delta未拒绝")
		}
	}
}

func TestR5WaterDepthArbitrarySplitAndLookup(t *testing.T) {
	r := depthRules()
	d, err := CompileDepth(r)
	if err != nil {
		t.Fatal(err)
	}
	want, split := refDepth(r)
	if split != 99 || d.LUT() != want || d.LUT()[split] != r.DMin {
		t.Fatal("任意split/后段覆盖/逐通道插值不符")
	}
	for _, depth := range []float32{-30, 2, math.Float32frombits(math.Float32bits(2) + 1), 3, 39.9, 40, 98, 99, 200} {
		got, err := d.Color(depth)
		if err != nil || got != want[refDepthIndex(r, depth)] {
			t.Fatalf("depth=%g got=%v err=%v", depth, got, err)
		}
	}
	copy := d.LUT()
	copy[30] = [4]uint8{}
	if d.LUT() != want {
		t.Fatal("LUT返回了共享可写正文")
	}
}

func TestR5WaterDepthOrderingAndCopies(t *testing.T) {
	r := depthRules()
	r.MinDepth = 0
	r.MaxDepth = 7
	r.DeepLevel = 3
	d, err := CompileDepth(r)
	if err != nil {
		t.Fatal(err)
	}
	table, _ := refDepth(r)
	differences := 0
	for boundary := 1; boundary < 255; boundary++ {
		depth := float32(float64(boundary) * 7 / 255)
		index := refDepthIndex(r, depth)
		// 仅作为已知不同Game顺序反例：先乘255落f32，再除7落f32。
		game := int(float32(float32(depth*255) / 7))
		if game != index {
			differences++
		}
		got, err := d.Color(depth)
		if err != nil || got != table[index] {
			t.Fatalf("KKWE深度边界%d不符", boundary)
		}
	}
	if differences == 0 {
		t.Fatal("未覆盖Game中间f32与KKWE的真实顺序区别")
	}
}

func TestR5WaterDepthInvalidAndSharedDefinitions(t *testing.T) {
	r := depthRules()
	cases := []DepthRules{r, r, r, r, r}
	cases[0].MaxDepth = r.MinDepth
	cases[1].DeepLevel = r.MinDepth
	cases[2].DeepLevel = r.MaxDepth
	cases[3].DeepLevel = float32(math.Inf(1))
	cases[4].MinDepth = math.Float32frombits(0x7fc00000)
	for i, rules := range cases {
		if _, err := CompileDepth(rules); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("坏深度配置%d未拒绝", i)
		}
	}
	d, err := CompileDepth(r)
	if err != nil {
		t.Fatal(err)
	}
	p, err := CompilePhase(phaseRules())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Color(float32(math.NaN())); !errors.Is(err, ErrInvalidInput) {
		t.Fatal("坏深度查询未拒绝")
	}
	var wg sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 12; i++ {
				if value, err := d.Color(40); err != nil || value != r.DMin {
					t.Error("共享LUT变化")
				}
				if got, err := p.Advance(p.InitialState(), 1); err != nil || got.TextureIndex != 1 {
					t.Error("共享相位定义被写")
				}
			}
		}()
	}
	wg.Wait()
}

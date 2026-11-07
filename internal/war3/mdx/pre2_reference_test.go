package mdx

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"strings"
	"testing"
)

func r13PRE2Source(count int, flags, extra string, parents []int) []byte {
	var b strings.Builder
	b.WriteString(`Version { FormatVersion 800, } Sequences 1 { Anim "Stand" { Interval {0,2000}, } } GlobalSequences 1 { Duration 1000, } Textures 1 { Bitmap { Image "native.blp", WrapWidth, WrapHeight, } }`)
	for i := 0; i < count; i++ {
		fmt.Fprintf(&b, `ParticleEmitter2 "Emitter%d" { ObjectId %d, `, i, i)
		if len(parents) > i && parents[i] >= 0 {
			fmt.Fprintf(&b, "Parent %d,", parents[i])
		}
		fmt.Fprintf(&b, `%s static Speed 2, static Variation 0.25, static Latitude 30, static Gravity 1, LifeSpan 2, static EmissionRate 8, static Width 4, static Length 6, Blend, Rows 2, Columns 2, Both, TailLength 0.5, Time 0.5, SegmentColor { Color {1,1,1}, Color {1,1,1}, Color {1,1,1}, } Alpha {255,128,0}, ParticleScaling {1,2,0}, LifeSpanUVAnim {0,3,2}, DecayUVAnim {2,1,1}, TailUVAnim {3,0,9}, TailDecayUVAnim {1,2,9}, TextureID 0, PriorityPlane -2, ReplaceableId %d, %s }`, flags, i+1, extra)
	}
	fmt.Fprintf(&b, "PivotPoints %d {", count)
	for i := 0; i < count; i++ {
		b.WriteString("{0,0,0},")
	}
	b.WriteString("}")
	return []byte(b.String())
}
func r13PRE2Definition(t testing.TB, count int, flags, extra string, parents []int) *PRE2Definition {
	t.Helper()
	d, err := CompilePRE2(r13PRE2Source(count, flags, extra, parents), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	return d
}
func TestR13PRE2DefinitionPureFXAndNativeStageWords(t *testing.T) {
	source := r13PRE2Source(2, "Unshaded, Unfogged, SortPrimsFarZ, ModelSpace, XYQuad,", "", nil)
	d, err := CompilePRE2(source, ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = CompileClassic(source, ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8}); !errors.Is(err, ErrNoGeometry) {
		t.Fatal("纯效果改变主网格ErrNoGeometry合同", err)
	}
	i := d.Info()
	if i.EmitterCount != 2 || !i.Dependencies.PRE2 || i.CompiledSequenceCount != 1 || i.CompiledGlobalSequenceCount != 1 || i.DefaultSequence != 0 {
		t.Fatal(i)
	}
	e := d.PRE2Emitters()
	want := [21]uint32{0xffffff81, 0, 0, 0, 0, 4, 4, 0xfffffffc, 0x3f800000, 0x3f800000, 0, 0x3f800000, 0xffffffff, 0x80ffffff, 0, 3, 3, 0, 0x3f800000, 0x40000000, 0x40000000}
	if e[0].Stages[0].Words != want || e[0].NativeFlags != 0x61e || e[0].Material != (PRE2Material{11, 2}) || e[0].ReplaceableID != 1 {
		t.Fatal("同原54B/GX/flags字段不符", e[0], want)
	}
	textures := d.PRE2TextureRequirements()
	if len(textures) != 2 || textures[0].ReplaceableID != 1 || textures[1].ReplaceableID != 2 || textures[0].Source.ReplaceableID != 0 || textures[0].RawSamplerFlags != 3 {
		t.Fatal("ownID误合并或覆盖原TEXS", textures)
	}
	e[0].Stages[0].Words[0] = 123
	textures[0].ReferencedBy[0] = 333
	seq := d.Sequences()
	seq[0].Name = "changed"
	globals := d.GlobalSequences()
	globals[0] = 99
	source[0] = '!'
	if d.PRE2Emitters()[0].Stages[0].Words != want || d.PRE2TextureRequirements()[0].ReferencedBy[0] != 0 || d.Sequences()[0].Name != "Stand" || d.GlobalSequences()[0] != 1000 {
		t.Fatal("定义出口或源切片写回正文")
	}
	compiled, err := CompileMDL(r13PRE2Source(1, "", "", nil))
	if err != nil {
		t.Fatal(err)
	}
	binaryDefinition, err := CompilePRE2(compiled.Binary, ClassicCompileOptions{Format: ClassicBinaryMDX, Target: ClassicKKWEEditorD3D8})
	if err != nil || binaryDefinition.Info().EmitterCount != 1 {
		t.Fatal("MDX/MDL共核未贯通", err)
	}
}

// 仅对本测试固定的有限普通量级输入，每条算术先在256位计算，再独立舍入24位。
// 此参考不模拟IEEE指数边界；R59新预期另用事前字面值，不从这里生成。
func r13RQ(v *big.Float) *big.Float {
	return new(big.Float).SetPrec(24).SetMode(big.ToNearestEven).Set(v)
}
func r13RN(v float64) *big.Float       { return new(big.Float).SetPrec(256).SetFloat64(v) }
func r13RA(a, b *big.Float) *big.Float { return r13RQ(new(big.Float).SetPrec(256).Add(a, b)) }
func r13RM(a, b *big.Float) *big.Float { return r13RQ(new(big.Float).SetPrec(256).Mul(a, b)) }
func r13RF(a *big.Float) float32       { v, _ := a.Float32(); return v }
func r13ReferenceStage(stage PRE2Stage, age float32) PRE2StageSample {
	w := stage.Words
	f := func(i int) *big.Float { return r13RN(float64(math.Float32frombits(w[i]))) }
	delta := r13RA(r13RN(float64(age)), new(big.Float).Neg(f(10)))
	ratio := r13RF(r13RA(r13RM(r13RM(delta, f(9)), r13RN(float64(math.Float32frombits(0x3f7d70a4)))), r13RN(float64(math.Float32frombits(0x3ba3d70a)))))
	quant := func(base, step int32, at *big.Float) uint32 {
		baseValue, stepValue := r13RQ(r13RN(float64(base))), r13RQ(r13RN(float64(step)))
		v := r13RF(r13RA(r13RA(r13RM(stepValue, at), baseValue), r13RN(512)))
		return math.Float32bits(v) >> 14 & 255
	}
	out := PRE2StageSample{}
	for c := 0; c < 4; c++ {
		shift := uint(24 - c*8)
		out.PackedARGB |= quant(int32(uint8(w[12]>>shift)), int32(w[c]), r13RN(float64(ratio))) << shift
	}
	out.Scale = r13RF(r13RA(r13RM(r13RN(float64(ratio)), f(8)), f(18)))
	uv := r13RN(float64(ratio))
	if math.Float32frombits(w[20]) != 1 {
		uv = r13RM(uv, f(20))
		whole, _ := uv.Int(nil)
		uv = r13RA(uv, new(big.Float).Neg(new(big.Float).SetPrec(256).SetInt(whole)))
	}
	out.HeadCell = quant(int32(w[4]), int32(w[5]), uv)
	out.TailCell = quant(int32(w[6]), int32(w[7]), uv)
	return out
}
func TestR13PRE2StageIndependentReferenceAndZeroSegments(t *testing.T) {
	d := r13PRE2Definition(t, 1, "", "", nil)
	for _, stage := range d.PRE2Emitters()[0].Stages {
		for _, age := range []float32{0, .000001, .25, .5, .75, 1, 1.000001, 1.5, 2} {
			got, err := SamplePRE2Stage(stage, age)
			want := r13ReferenceStage(stage, age)
			if err != nil || got != want {
				t.Fatal("原335B stage独立参考不符", age, got, want, err)
			}
		}
	}
	for _, middle := range []string{"0", "1"} {
		source := strings.ReplaceAll(string(r13PRE2Source(1, "", "", nil)), "Time 0.5", "Time "+middle)
		z, err := CompilePRE2([]byte(source), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal("合法零时长段被拒", err)
		}
		index := 0
		age := float32(0)
		if middle == "1" {
			index = 1
			age = 2
		}
		got, err := SamplePRE2Stage(z.PRE2Emitters()[0].Stages[index], age)
		if err != nil || !math.IsNaN(float64(got.Scale)) {
			t.Fatal("原masked零段未保IEEE结果", got, err)
		}
	}
	if _, err := SamplePRE2Stage(PRE2Stage{}, float32(math.NaN())); !errors.Is(err, ErrPRE2Input) {
		t.Fatal("非有限外部年龄未拒", err)
	}
}

// 表为同SHA原75D068的独立十六进制快照；参考用字节移位与显式循环旋转。
const r13RandomHex = "8e142799fdaac708d5e63e1ff6bb55da75a04a6ae8bd97ffde9bbc9f818aa1466e0be363767a6c5d88d369cac347b92583aba23fa6417cbae5ac95017ecf09c1d96270718ddb05022487ef54c6d43730d01bcb7bb8e4d8ec49ceaddc13a994c48f39ae0d1852dd0e78faf58558d2af6da4b2533b51a550befc2df411489816f186df3d665e442e2f36076b178b294cb6e2895fe7cda721e14dc965edfeee9c23337db7049e9a2a40b3105bf382771c92204e1e572272068c672c73fb59c20abf795cf90c281a126874341942b1c084f838f0159d60f23a6fb490eb911d7f35615a320356a3c52b93800f4b43f7a8e03c96d16426"

type r13ReferenceRandom struct {
	value uint32
	index [4]int
	table []byte
}

func r13ReferenceRandomNew(seed uint32) r13ReferenceRandom {
	table, _ := hex.DecodeString(r13RandomHex)
	return r13ReferenceRandom{value: seed, index: [4]int{int(seed%47) * 4, int(seed%53) * 4, int(seed%59) * 4, int(seed%61) * 4}, table: table}
}
func (r *r13ReferenceRandom) next() uint32 {
	word := uint32(0)
	for i := 0; i < 4; i++ {
		r.index[i] -= [4]int{4, 12, 24, 28}[i]
		if r.index[i] < 0 {
			r.index[i] += [4]int{188, 212, 236, 244}[i]
		}
		v := binary.LittleEndian.Uint32(r.table[r.index[i]:])
		for n := 0; n < [4]int{1, 2, 3, 0}[i]; n++ {
			v = v<<1 | v>>31
		}
		word ^= v
	}
	r.value += word
	return r.value
}
func TestR13PRE2LocalRandomTableAndAllSixDraws(t *testing.T) {
	for _, seed := range []uint32{0, 1, 0x00294823, 0x18be6784, 0xffffffff} {
		got := newPRE2Random(seed)
		want := r13ReferenceRandomNew(seed)
		for n := 0; n < 128; n++ {
			if got.next() != want.next() {
				t.Fatal("原局部表流不符", seed, n)
			}
		}
	}
	e := &pre2Emitter{pre2EmitterState: &pre2EmitterState{random: newPRE2Random(0x18be6784), parameters: pre2Parameters{speed: 2, variation: .25, latitude: 0, life: 2}, world: classicIdentity48()}, flags: 0x200}
	before := e.random
	reference := r13ReferenceRandomNew(before.value)
	words := [6]uint32{}
	for i := range words {
		words[i] = reference.next()
	}
	particle, err := e.spawn(.25)
	if err != nil {
		t.Fatal(err)
	}
	indices := uint32(reference.index[0])<<24 | uint32(reference.index[1])<<16 | uint32(reference.index[2])<<8 | uint32(reference.index[3])
	if e.random.value != reference.value || e.random.indices != indices {
		t.Fatal("每次spawn未恰好消费六词")
	}
	age := float32(float64(math.Float32frombits(words[0]&0x7fffff|0x3f800000)-1) * .25)
	u := float64(math.Float32frombits(words[5]&0x7fffff | 0x3f800000))
	signed := u - 2
	if int32(words[5]) < 0 {
		signed = 2 - u
	}
	speed := float32((1 + signed*.25) * 2)
	if particle.Age != age || particle.Position != ([3]float32{}) || particle.Velocity != ([3]float32{0, 0, speed}) || reflect.DeepEqual(e.random, before) {
		t.Fatal("原年龄/速度扩展出口不符", particle, age, speed)
	}
}

func TestR13PRE2SourceColorLineHeadTailAndZeroLife(t *testing.T) {
	p := ParticleEmitter2{LifeSpan: 2, TimeMiddle: .5, Rows: 2, Columns: 2, SegmentColors: [3][3]float32{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}, SegmentAlphas: [3]byte{255, 128, 0}, SegmentScaling: [3]float32{1, 1, 1}, HeadIntervals: [2][3]uint32{{0, 3, 1}, {0, 3, 1}}, TailIntervals: [2][3]uint32{{0, 3, 1}, {0, 3, 1}}}
	stages, err := compilePRE2Stages(p)
	if err != nil || stages[0].Words[12] != 0xffff0000 || stages[0].Words[13] != 0x8000ff00 || stages[0].Words[1] != 0xffffff01 || stages[0].Words[2] != 255 || stages[1].Words[13] != 255 {
		t.Fatal("原RGB与ARGB通道/byte封装错位", stages, err)
	}
	for _, line := range []bool{false, true} {
		for _, kind := range []string{"Head,", "Tail,", "Both,"} {
			flags := ""
			if line {
				flags = "LineEmitter,"
			}
			source := strings.Replace(string(r13PRE2Source(1, flags, "", nil)), "Both,", kind, 1)
			d, err := CompilePRE2([]byte(source), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
			if err != nil {
				t.Fatal(err)
			}
			s := r13System(t)
			key := PRE2ModelKey{"doc", 1, 1}
			r13Construct(t, s, d, key)
			e := s.getEmitter(s.getModel(key).emitters[0])
			if line && e.parameters.longitude != 0 || !line && math.Float32bits(e.parameters.longitude) != 0x40c90fdb {
				t.Fatal("LineEmitter仍沿整周发射", e.parameters)
			}
			definition := d.PRE2Emitters()[0]
			if definition.Head != (kind != "Tail,") || definition.Tail != (kind != "Head,") {
				t.Fatal("原三种头尾模式丢分支", kind, definition)
			}
		}
	}
	source := strings.Replace(string(r13PRE2Source(1, "", "", nil)), "LifeSpan 2", "LifeSpan 0", 1)
	d, err := CompilePRE2([]byte(source), ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("合法零寿命源被拒", err)
	}
	s := r13System(t)
	key := PRE2ModelKey{"doc", 1, 1}
	r13Construct(t, s, d, key)
	if err = s.PublishParams(key, r13Publish(1, .5)); err != nil || s.Cost().LiveParticles != 0 {
		t.Fatal("零寿命原零池未保持为空", err)
	}
}

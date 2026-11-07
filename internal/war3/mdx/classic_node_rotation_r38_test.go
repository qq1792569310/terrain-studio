package mdx

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

// 独立MDX字面来自事前CPU/GPU oracle，不通过被测旋转核生成。
const r38BadWire = "TURMWFZFUlMEAAAAIAMAAFNFUVOEAAAAU3RhbmQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA0AcAAAAAAAAAAAAAAAAAAAAAAAAAAIBDAACAwwAAgMMAAIDDAACAQwAAgEMAAIBDR0xCUwgAAAC8AgAA6AMAAFRFWFMYAgAAAAAAAFIxNlxjeWFuLnRnYQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAQAAAAAAAABSMTZcb3JhbmdlLnRnYQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAIAAABNVExTTAAAAEwAAAAAAAAAAAAAAExBWVMCAAAAHAAAAAIAAAABAAAAAAAAAP////8AAAAAAACAPxwAAAACAAAAAQAAAAEAAAD/////AAAAAAAAAABCT05FCAEAAJgAAAByMzgtcm9vdAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAD/////AAAAAEtHUlQCAAAAAQAAAP////8AAAAA//9/f///f38AAAAAAAAAAOgDAAD//39///9//wAAAAAAAAAA//////////9gAAAAcjM4LW92ZXJmbG93AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAABAAAAAAAAAAAAAAD//////////0dFT1P5AAAA+QAAAFZSVFgDAAAAAAAAAAAAAAAAAAAAAADAQgAAAAAAAAAAAAAAAAAAgEIAAEBCTlJNUwMAAAAAAAAAAAAAAAAAgD8AAAAAAAAAAAAAgD8AAAAAAAAAAAAAgD9QVFlQAQAAAAQAAABQQ05UAQAAAAMAAABQVlRYAwAAAAAAAQACAEdORFgDAAAAAAAATVRHQwEAAAABAAAATUFUUwEAAAABAAAAAAAAAAAAAAAAAAAAAACAQwAAgMMAAIDDAACAwwAAgEMAAIBDAACAQwAAAABVVkFTAQAAAFVWQlMDAAAAAAAAAAAAAAAAAIA/AAAAAAAAAAAAAIA/UFJFMg8BAAAPAQAAYAAAAHIzOC1wYXJ0aWNsZQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAgAAAAEAAAAAgAQAAAAAQAAAgD4AAPBBAACAPwAAAEAAAIBBAADAQAAAgEAAAAAAAQAAAAEAAAACAAAAAAAAPwAAAD8AAIA/AACAPwAAgD8AAIA/AACAPwAAgD8AAIA/AACAPwAAgD////8AAIA/AACAPwAAgD8AAAAAAAAAAAEAAAAAAAAAAAAAAAEAAAAAAAAAAAAAAAEAAAAAAAAAAAAAAAEAAAAAAAAAAAAAAAAAAAAAAAAAUklCQpgAAACYAAAAYAAAAHIzOC1yaWJib24AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAwAAAAEAAAAAAAAAAACAPwAAgD8AAIA/AACAPwAAgD8AAIA/AAAAQAAAAAAEAAAAAQAAAAEAAAAAAAAAAAAAAFBJVlQwAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAR0VPQRwAAAAcAAAAAAAAPwAAAAAAAIA/AACAPwAAgD8AAAAA"

func r38Raw(t testing.TB, bad bool) []byte {
	t.Helper()
	raw, e := base64.StdEncoding.Strict().DecodeString(r38BadWire)
	if e != nil || len(raw) != 1860 {
		t.Fatal("独立KGRT binary字面", e)
	}
	if !bad {
		o := bytes.Index(raw, []byte("KGRT"))
		if o < 0 || binary.LittleEndian.Uint32(raw[o+4:]) != 2 {
			t.Fatal("真实两键KGRT缺失")
		}
		for _, p := range []int{o + 20, o + 40} {
			for i, v := range []float32{0, 0, 1, 1} {
				binary.LittleEndian.PutUint32(raw[p+i*4:], math.Float32bits(v))
			}
		}
	}
	return raw
}

func r38Source(track string, end int32) []byte { return r37Source(track, end, false) }
func r38Definition(t testing.TB, source []byte, format ClassicFormat) *ClassicDefinition {
	t.Helper()
	d, e := CompileClassicGameNodeArithmetic(source, ClassicCompileOptions{format, ClassicKKWEEditorD3D8})
	if e != nil {
		t.Fatal("合法源未达完整Game旋转定义", e)
	}
	return d
}
func r38Track(t testing.TB, source string, end int32) (*ClassicDefinition, *classicTrack) {
	t.Helper()
	d := r38Definition(t, r38Source(source, end), ClassicTextMDL)
	tr := d.nodes[d.order[0]].trs.rotation
	if tr == nil || tr.compiledCount == 0 {
		t.Fatal("实际KGRT没有编译")
	}
	return d, tr
}
func r38Bits(q [4]float32) (b [4]uint32) {
	for i, v := range q {
		b[i] = math.Float32bits(v)
	}
	return
}
func r38Q(t testing.TB, d *ClassicDefinition, tr *classicTrack, frame int32) [4]float32 {
	t.Helper()
	return tr.nodeRotation(ClassicTime{Sequence: 0, FrameMS: frame}, d.sequences, d.globals, ClassicNodeGameArithmetic)
}
func r38GroupBits(m ClassicMatrix48) (b [12]uint32) {
	for i, v := range m {
		b[i] = math.Float32bits(v)
	}
	return
}
func r38NaNGroup(t testing.TB, m ClassicMatrix48) {
	t.Helper()
	for i, v := range m {
		if !math.IsNaN(float64(v)) {
			t.Fatalf("真实KGRT group[%d]不是NaN：%08x", i, math.Float32bits(v))
		}
	}
}

func TestR38GameNodeRotationArithmeticAndClosure(t *testing.T) {
	const equalZ = `Rotation 2 { Linear, 0:{0,0,1,1}, 1000:{0,0,1,1}, }`
	identity := [4]uint32{0, 0, 0, 0x3f800000}
	normalized := [4]uint32{0, 0, 0x3f3504f3, 0x3f3504f3}
	wantMatrix := [12]uint32{0x331302ae, 0x3f7fffff, 0, 0xbf7fffff, 0x33800000, 0, 0, 0, 0x3f800000, 0, 0, 0}
	t.Run("api_domain_identity_and_finite_source", func(t *testing.T) {
		source := r38Source(equalZ, 2000)
		for _, format := range []ClassicFormat{ClassicTextMDL, ClassicBinaryMDX} {
			raw := r31AppearanceInput(t, source, format)
			saved := bytes.Clone(raw)
			options := ClassicCompileOptions{format, ClassicKKWEEditorD3D8}
			d := r38Definition(t, raw, format)
			old, e := CompileClassicGameScalar(raw, options)
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.New()
			h.Write([]byte("classic-game-node-arithmetic-definition-v7"))
			h.Write([]byte{0, 1})
			h.Write(old.info.Key[:])
			var expected ClassicDefinitionKey
			copy(expected[:], h.Sum(nil))
			if d.info.Key != expected || d.info.Key == old.info.Key || d.info.SharedKey != old.info.SharedKey || d.info.SourceSHA != old.info.SourceSHA || d.info.NodeDomain != 1 || old.info.NodeDomain != 0 || d.info.CompilerABI != old.info.CompilerABI || !bytes.Equal(raw, saved) {
				t.Fatal("显式策略/原身份/源正文改变")
			}
			legacy, e := CompileClassic(raw, options)
			if e != nil || legacy.info.Key != classicKey(legacy.info.SourceSHA, options) {
				t.Fatal("零域原键改变", e)
			}
		}
		bad := r38Raw(t, true)
		o := bytes.Index(bad, []byte("KGRT"))
		binary.LittleEndian.PutUint32(bad[o+20:], 0x7fc00000)
		if _, e := CompileClassicGameNodeArithmetic(bad, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}); e == nil {
			t.Fatal("原非finite源资格被内部IEEE放宽")
		}
	})
	t.Run("nil_empty_single_and_mode0", func(t *testing.T) {
		d, _ := r38Track(t, equalZ, 2000)
		var none *classicTrack
		if r38Bits(none.nodeRotation(ClassicTime{Sequence: 0}, d.sequences, d.globals, ClassicNodeGameArithmetic)) != identity {
			t.Fatal("nil不保identity")
		}
		for _, track := range []string{`Rotation 1 { Linear, 0:{0,0,1,1}, }`, `Rotation 2 { DontInterp, 0:{0,0,1,1},1000:{1,0,0,1}, }`} {
			d, tr := r38Track(t, track, 2000)
			if r38Bits(r38Q(t, d, tr, 500)) != [4]uint32{0, 0, 0x3f800000, 0x3f800000} {
				t.Fatal("单键/mode0被归一")
			}
		}
		d, tr := r38Track(t, `Rotation 2 { Linear, 1500:{0,0,1,1},1800:{0,0,1,1}, }`, 1000)
		if r38Bits(r38Q(t, d, tr, 500)) != identity {
			t.Fatal("真实空window不保identity")
		}
	})
	t.Run("local_ratio_zero_den_and_wrap", func(t *testing.T) {
		d, tr := r38Track(t, `Rotation 2 { Linear, 0:{1,0,0,1},33554435:{0,1,0,1}, }`, 33554435)
		for i, frame := range []int32{16777217, 16777218} {
			_, _, r, c, step := tr.nodePair(ClassicTime{Sequence: 0, FrameMS: frame}, d.sequences, d.globals)
			if c != 2 || step || math.Float32bits(r) != []uint32{0x3efffffe, 0x3f000000}[i] {
				t.Fatal("逐f32比例", frame, r, c, step)
			}
		}
		for _, mode := range []string{"Linear", "Hermite", "Bezier"} {
			tan := ""
			if mode != "Linear" {
				tan = "InTan {0,0,0,0},OutTan {0,0,0,0},"
			}
			text := fmt.Sprintf("Rotation 2 { %s, 0:{0,0,1,1},%s 0:{1,2,3,4},%s }", mode, tan, tan)
			d, tr := r38Track(t, text, 1000)
			a, _, _, count, step := tr.nodePair(ClassicTime{Sequence: 0}, d.sequences, d.globals)
			if count != 2 || !step || r38Bits(r38Q(t, d, tr, 0)) != r38Bits(a.Value) {
				t.Fatal("den0未强制copyA", mode)
			}
		}
	})
	t.Run("global_seq_span_and_minus_one", func(t *testing.T) {
		s := string(r38Source(`Rotation 2 { Linear,GlobalSeqId 0,0:{1,0,0,1},700:{0,1,0,1}, }`, 700)) + `GlobalSequences 1 { Duration 1000, }`
		d := r38Definition(t, []byte(s), ClassicTextMDL)
		tr := d.nodes[d.order[0]].trs.rotation
		time := ClassicTime{Sequence: 0, GlobalElapsedMS: 900}
		a, b, _, count, step := tr.nodePair(time, d.sequences, d.globals)
		if a == nil || b == nil || count != 2 || !step || r38Bits(tr.nodeRotation(time, d.sequences, d.globals, 1)) != r38Bits(a.Value) {
			t.Fatal("GLBS负den没有只补当前SEQ700成0")
		}
		time.Sequence = -1
		_, _, r, _, step := tr.nodePair(time, d.sequences, d.globals)
		if step || math.Float32bits(r) != 0x3f2aaaab {
			t.Fatal("-1没有保P1000兼容", r, step)
		}
	})
	t.Run("signed_threshold_and_nlerp", func(t *testing.T) {
		d, tr := r38Track(t, equalZ, 2000)
		if r38Bits(r38Q(t, d, tr, 500)) != normalized {
			t.Fatal("dot2 nlerp未归一")
		}
		old := tr.rotation(ClassicTime{Sequence: 0, FrameMS: 500}, d.sequences, d.globals, [4]float32{0, 0, 0, 1})
		if r38Bits(old) != [4]uint32{0, 0, 0x3f800000, 0x3f800000} {
			t.Fatal("Legacy非unit行为改变")
		}
		for i, word := range []uint32{0x3f666665, 0x3f666666, 0x3f666667} {
			text := `Rotation 2 { Linear,0:{0,0,0,1},1000:{0,0,0,` + r31AppearanceNumber(word) + `}, }`
			d, tr := r38Track(t, text, 2000)
			if math.Float32bits(tr.keys[1].Value[3]) != word {
				t.Fatal("阈值相邻f32没有经合法原track保位")
			}
			q := r38Q(t, d, tr, 500)
			// 非unit下侧走SLERP约sqrt(.95)，阈值与上侧走归一化；独立实数字面。
			want := []float64{.9746794, 1, 1}[i]
			if math.IsNaN(float64(q[3])) || math.Abs(float64(q[3])-want) > 1e-6 {
				t.Fatal("实际signed阈值分支/相邻float不同", word, q)
			}
		}
		for _, sign := range []string{"", "-"} {
			d, tr := r38Track(t, `Rotation 2 { Linear,0:{0,0,0,1},1000:{0,0,0,`+sign+`0.9}, }`, 2000)
			q := r38Q(t, d, tr, 500)
			if sign == "" && q[3] != 1 {
				t.Fatal("正阈值未进入nlerp")
			}
			if sign != "" && q[3] == 1 {
				t.Fatal("先abs再阈值，丢signed分支")
			}
		}
	})
	t.Run("negative_dot_abs_radicand_and_epsilon", func(t *testing.T) {
		d, tr := r38Track(t, `Rotation 2 { Linear,0:{1,0,0,1},1000:{-1,0,0,-1}, }`, 2000)
		q := r38Q(t, d, tr, 500)
		// 独立f32/atan2算得3ece8799；跨CRT只给窄容差，不冒全域末位。
		for _, i := range []int{0, 3} {
			if math.Abs(float64(q[i])-float64(math.Float32frombits(0x3ece8799))) > 0.000001 {
				t.Fatal("dot<-1没有sqrt(abs)路径", q)
			}
		}
		d, tr = r38Track(t, `Rotation 2 { Linear,0:{-0,0,0,1},1000:{0,0,0,-1}, }`, 2000)
		a, _, _, _, _ := tr.nodePair(ClassicTime{Sequence: 0, FrameMS: 500}, d.sequences, d.globals)
		if r38Bits(r38Q(t, d, tr, 500)) != r38Bits(a.Value) {
			t.Fatal("小S未copyA原位模式")
		}
	})
	t.Run("slerp_stores_and_generated_ieee", func(t *testing.T) {
		raw := r38Raw(t, true)
		d := r38Definition(t, raw, ClassicBinaryMDX)
		tr := d.nodes[d.order[0]].trs.rotation
		for _, v := range r38Q(t, d, tr, 350) {
			if !math.IsNaN(float64(v)) {
				t.Fatal("finite keys没有走unordered slerp")
			}
		}
		r38NaNGroup(t, r37Sample(t, d, ClassicTime{Sequence: 0, FrameMS: 350}, nil).Groups[0])
		text := `Rotation 2 { Linear,0:{3.4028234663852886e38,0,0,0},1000:{3.4028234663852886e38,0,0,0}, }`
		d, tr = r38Track(t, text, 2000)
		if r38Bits(r38Q(t, d, tr, 500)) != [4]uint32{} {
			t.Fatal("nlerp length Inf没有按inv0传播")
		}
	})
	t.Run("squad_tangent_order_and_weight", func(t *testing.T) {
		track := `Rotation 2 { Hermite,0:{1,0,0,1},InTan {0,0,0,1},OutTan {1,.25,0,1},1000:{0,1,0,1},InTan {.25,1,0,1},OutTan {0,0,0,1}, }`
		for _, format := range []ClassicFormat{ClassicTextMDL, ClassicBinaryMDX} {
			raw := r31AppearanceInput(t, r38Source(track, 2000), format)
			d := r38Definition(t, raw, format)
			tr := d.nodes[d.order[0]].trs.rotation
			if tr.keys[0].OutTan != [4]float32{1, .25, 0, 1} || tr.keys[1].InTan != [4]float32{.25, 1, 0, 1} {
				t.Fatal("raw切线装槽不同")
			}
			if r38Bits(r38Q(t, d, tr, 250)) != [4]uint32{0x3f17c88d, 0x3e798341, 0, 0x3f447c6c} {
				t.Fatal("三次nlerp的独立字面不同")
			}
		}
	})
	t.Run("mode3_identity_and_txan_isolation", func(t *testing.T) {
		d, tr := r38Track(t, `Rotation 2 { Bezier,0:{0,0,1,1},InTan {0,0,0,1},OutTan {0,0,0,1},1000:{1,0,0,1},InTan {0,0,0,1},OutTan {0,0,0,1}, }`, 2000)
		if r38Bits(r38Q(t, d, tr, 500)) != identity {
			t.Fatal("mode3没有caller identity")
		}
		s := strings.Replace(string(r38Source(equalZ, 2000)), "static TextureID 0,", "static TextureID 0, TVertexAnimId 0,", 1) + `TextureAnims 1 { TVertexAnim { ` + equalZ + ` } }`
		d = r38Definition(t, []byte(s), ClassicTextMDL)
		sample := r37Sample(t, d, ClassicTime{Sequence: 0, FrameMS: 500}, nil)
		// 材质域独立选择TXAN；先核真正Legacy旧矩阵，再核100和111同一新旋转。
		legacy, e := CompileClassic([]byte(s), ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
		if e != nil {
			t.Fatal(e)
		}
		oldSample, e := legacy.NewSampler().Sample(r3Input(500))
		oldMatrix := ClassicMatrix48{-1, 2, 0, -2, -1, 0, 0, 0, 1, 2, 0, 0}
		if e != nil || len(oldSample.TextureMatrices) != 1 || oldSample.TextureMatrices[0].Matrix != oldMatrix {
			t.Fatal("Legacy TXAN改变", e)
		}
		material, e := CompileClassic([]byte(s), ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}, ClassicMaterialGameD3D9)
		if e != nil {
			t.Fatal(e)
		}
		materialSample, e := material.NewSampler().Sample(r3Input(500))
		if e != nil || len(sample.TextureMatrices) != 1 || len(materialSample.TextureMatrices) != 1 || !classicSampleFloatBits(sample.TextureMatrices[0].Matrix[:], materialSample.TextureMatrices[0].Matrix[:]) || sample.TextureMatrices[0].Matrix == oldMatrix || r38GroupBits(sample.Groups[0]) != wantMatrix || !classicSampleFloatBits(materialSample.Groups[0][:], oldSample.Groups[0][:]) {
			t.Fatal("TXAN未按材质域选择或节点原值改变", e)
		}
	})
	t.Run("sample_key_and_publication_proof", func(t *testing.T) {
		track := `Rotation 2 { Linear,0:{1,0,0,1},33554435:{0,1,0,1}, }`
		source := r38Source(track, 33554435)
		d := r38Definition(t, source, ClassicTextMDL)
		tr := d.nodes[d.order[0]].trs.rotation
		frames := []int32{16777217, 16777218}
		wants := [][4]uint32{{0x3ed105ed, 0x3ed105e9, 0, 0x3f5105eb}, {0x3ed105eb, 0x3ed105eb, 0, 0x3f5105eb}}
		for i, f := range frames {
			if r38Bits(r38Q(t, d, tr, f)) != wants[i] {
				t.Fatal("独立ratio姿态位不同", f)
			}
		}
		a, b := ClassicTime{Sequence: 0, FrameMS: frames[0]}, ClassicTime{Sequence: 0, FrameMS: frames[1]}
		if r37Key(t, d, a).Equivalent(r37Key(t, d, b)) {
			t.Fatal("node ratio被旧key误合")
		}
		old, e := CompileClassicGameScalar(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
		if e != nil || !r37Key(t, old, a).Equivalent(r37Key(t, old, b)) {
			t.Fatal("旧ratio兼容改变", e)
		}
		full := r38Raw(t, false)
		fd := r38Definition(t, full, ClassicBinaryMDX)
		_, pub, _ := r37MixedPose(t, full)
		in := pub.ClassicInput(255)
		st, e := fd.NewScalarState()
		if e != nil {
			t.Fatal(e)
		}
		_, in.Scalar, e = fd.PrepareScalar(st, ClassicScalarPrepareInput{Time: in.Time, Opacity: 255, Publication: pub})
		if e != nil {
			t.Fatal(e)
		}
		key, e := fd.PrepareSampleKey(in)
		if e != nil || !key.Equivalent(key) || key.input.Publication != nil || key.input.Scalar != nil || !key.hasPublication {
			t.Fatal("共同proof/借用资格", e)
		}
	})
	t.Run("classic_pre2_and_shared_pose", func(t *testing.T) {
		raw := r38Raw(t, false)
		d := r38Definition(t, raw, ClassicBinaryMDX)
		normal := r37Sample(t, d, ClassicTime{Sequence: 0, FrameMS: 350}, nil)
		if r38GroupBits(normal.Groups[0]) != wantMatrix {
			t.Fatal("实际GEOS矩阵不是归一姿态", normal.Groups[0])
		}
		pd, e := CompilePRE2Game(raw, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8})
		if e != nil {
			t.Fatal(e)
		}
		in := r13Publish(1, 0)
		in.NodeDomain = 1
		in.Time.FrameMS = 350
		nodes, e := pd.sampleNodes(in)
		if e != nil {
			t.Fatal(e)
		}
		state, pub, ps := r37MixedPose(t, raw)
		shared := r37Sample(t, d, ClassicTime{}, pub)
		matrix, e := pub.NodeWorld(0)
		if e != nil || r38GroupBits(matrix) != wantMatrix || !reflect.DeepEqual(normal.Groups, shared.Groups) || nodes.stack(0)[0] != matrix[0] || nodes.stack(0)[1] != matrix[1] || pub.Info().NodeDomain != 1 || len(state.rings) == 0 || len(ps.models) == 0 {
			t.Fatal("实际三链不是同一次旋转", e)
		}
		// sampleNodes/pub为节点90度；真实PRE2后级另乘原Rz(pi/2)，Emitter约180度。
		wantEmitter := [9]float32{-1, 0, 0, 0, -1, 0, 0, 0, 1}
		for _, model := range ps.models {
			emitter := ps.getEmitter(model.emitters[0])
			for i, want := range wantEmitter {
				if math.IsNaN(float64(emitter.world[i])) || math.Abs(float64(emitter.world[i]-want)) > 1e-6 {
					t.Fatal("实际PRE2轴修正空间不是独立180度目标", emitter.world)
				}
			}
		}
	})
	t.Run("ieee_fx_transactions_and_recovery", func(t *testing.T) {
		raw := r38Raw(t, true)
		d := r38Definition(t, raw, ClassicBinaryMDX)
		state, pub, ps := r37MixedPose(t, raw)
		r38NaNGroup(t, r37Sample(t, d, ClassicTime{}, pub).Groups[0])
		for _, m := range ps.models {
			em := ps.getEmitter(m.emitters[0])
			if len(em.live) != 8 {
				t.Fatal("真实KGRT PRE2无八次出生", len(em.live))
			}
			for _, i := range em.live {
				if !math.IsNaN(float64(em.particles[i].Position[0])) {
					t.Fatal("真实spawn未消费坏旋转")
				}
			}
		}
		ring := state.rings[0]
		if ring.head == ring.tail || len(ring.vertices) != 20 || !math.IsNaN(float64(ring.vertices[ring.tail*2].Position[0])) {
			t.Fatal("真实RIBB未消费坏旋转")
		}
		before := state.digest
		c := r16Candidate(t, state, 3, 1)
		calls := 0
		pose := r16Pose(0)
		pose.NodeDomain = 0
		if e := c.Publish(pose, ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { calls++; return 0, nil }}); e == nil || calls != 0 || state.digest != before {
			t.Fatal("失败在tick/旧根之后")
		}
		c.Abort()
		next := r16Candidate(t, state, 3, 0)
		warm, p, e := next.Freeze()
		if e != nil || warm.nodeDomain != 1 || p.Info().VisualKey != pub.Info().VisualKey {
			t.Fatal("重封重算/丢策略", e)
		}
		clone, e := warm.CloneNative(RibbonModelKey{"copy", 2, 1}, 0, r16Budget())
		if e != nil || clone.nodeDomain != 1 || !clone.nodeDomainBound {
			t.Fatal("clone丢真实域", e)
		}
		input := r3Input(350)
		st, e := d.NewScalarState()
		if e != nil {
			t.Fatal(e)
		}
		_, input.Scalar, e = d.PrepareScalar(st, ClassicScalarPrepareInput{Time: input.Time, Opacity: 255})
		if e != nil {
			t.Fatal(e)
		}
		input.InstanceWorld[0] = float32(math.Inf(1))
		if _, e = d.NewSampler().Sample(input); e == nil || !strings.Contains(e.Error(), "有限") {
			t.Fatal("外部WORLD被内生资格放宽或未达目标", e)
		}
		q := [4]float32{float32(math.NaN()), 0, 0, 1}
		_, _, e = NativeNodeTransform([16]float64{0: 1, 5: 1, 10: 1, 15: 1}, [3]float32{}, [3]float32{}, [3]float32{}, [3]float32{1, 1, 1}, q, 0, NativeNodeContext{})
		if e == nil {
			t.Fatal("公开外部quaternion被内生资格放宽")
		}
	})
}

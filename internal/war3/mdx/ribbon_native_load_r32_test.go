package mdx

import (
	"encoding/binary"
	"errors"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

func r32NativeSource(chunks ...r30VersionChunk) []byte { return r30VersionJoin(chunks...) }
func r32NativeVersion() r30VersionChunk                { return r30VersionChunk{"VERS", ts32(800)} }
func r32NativeQuote(source []byte) (RibbonCompileQuote, error) {
	return QuoteGameShoreCompile(source, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}, 1<<30)
}
func r32NativeError(t testing.TB, source []byte, text string) error {
	t.Helper()
	_, err := r32NativeQuote(source)
	if err == nil || !errors.Is(err, ErrNativeBinaryRejected) || !errors.Is(err, ErrRibbonInput) || !strings.Contains(err.Error(), text) {
		t.Fatalf("有证原生硬拒未保分类／原因：%v，期望%s", err, text)
	}
	if errors.Is(err, ErrRibbonBudget) || errors.Is(err, ErrRibbonUnsupported) || errors.Unwrap(err) == nil || err.Error() != errors.Unwrap(err).Error() {
		t.Fatal("原生标记改变预算／未支持域或原Error正文", err)
	}
	return err
}
func r32NotNative(t testing.TB, err error) {
	t.Helper()
	if errors.Is(err, ErrNativeBinaryRejected) {
		t.Fatal("未闭输入被冒为原生拒绝", err)
	}
}

// 原生地址／边界见R32计划；预期来自既有work15固定段表，不复用被测分类helper。
func TestR32GameBinaryLoadRejectionClassification(t *testing.T) {
	options := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
	t.Run("binary_magic", func(t *testing.T) {
		for _, source := range [][]byte{[]byte("nope"), []byte("Version { FormatVersion 800, }")} {
			err := r32NativeError(t, source, "MDX头无效")
			_, old := QuoteRibbonCompile(source, options, 1<<30)
			r32NotNative(t, old)
			if old == nil || old.Error() != err.Error() {
				t.Fatal("旧魔数原因被改变", old, err)
			}
		}
		for _, source := range [][]byte{nil, []byte("M"), []byte("MDL")} {
			_, err := r32NativeQuote(source)
			if err == nil {
				t.Fatal("短源意外通过当前报价")
			}
			r32NotNative(t, err)
		}
	})
	t.Run("binary_container_span_and_tail", func(t *testing.T) {
		tail := append(r32NativeSource(r32NativeVersion()), 1)
		r32NativeError(t, tail, "chunk头截断")
		span := append(r32NativeSource(r32NativeVersion()), []byte("R32X")...)
		span = append(span, ts32(2)...)
		span = append(span, 0)
		r32NativeError(t, span, "chunk跨度越界")
		valid := r32NativeSource(r32NativeVersion(), r30VersionChunk{"R32X", []byte{1, 2, 3}})
		q, err := r32NativeQuote(valid)
		if err != nil || !q.GameVersionAdmissible {
			t.Fatal("合法未知chunk未保跳过", q, err)
		}
		// 前置未知轨道真实先失败；不越过它探测后面的坏SNDS。
		light := r30VersionLight(0, 44, append([]byte("????"), ts32(0, 0, 0)...))
		first := r32NativeSource(r32NativeVersion(), r30VersionChunk{"LITE", light}, r30VersionChunk{"SNDS", []byte{0}})
		_, err = r32NativeQuote(first)
		if err == nil || !strings.Contains(err.Error(), "预扫未知轨道") {
			t.Fatal("首个未闭错误被后段替换", err)
		}
		r32NotNative(t, err)
	})
	t.Run("nonzero_fixed_sections", func(t *testing.T) {
		for _, tc := range []struct {
			tag       string
			bad, good int
			reason    string
		}{
			{"VERS", 1, 4, "VERS长度不是4"}, {"MODL", 371, 372, "MODL"},
			{"SEQS", 131, 132, "预扫SEQS跨度"}, {"GLBS", 3, 4, "GLBS"},
			{"TEXS", 267, 268, "TEXS"}, {"SNDS", 271, 272, "SNDS"}, {"PIVT", 11, 12, "PIVT"},
		} {
			bad := r32NativeSource(r32NativeVersion(), r30VersionChunk{tc.tag, make([]byte, tc.bad)})
			marked := r32NativeError(t, bad, tc.reason)
			good := r32NativeSource(r32NativeVersion(), r30VersionChunk{tc.tag, make([]byte, tc.good)})
			if _, err := r32NativeQuote(good); err != nil {
				t.Fatalf("合法固定段%s被拒：%v", tc.tag, err)
			}
			_, old := QuoteRibbonCompile(bad, options, 1<<30)
			r32NotNative(t, old)
			if tc.tag == "VERS" || tc.tag == "SEQS" {
				if old == nil || old.Error() != marked.Error() {
					t.Fatal("既有guard Error正文变化", tc.tag, old, marked)
				}
			} else if old != nil {
				t.Fatal("新增guard侵入旧Quote", tc.tag, old)
			}
		}
	})
	t.Run("empty_and_zero_section_boundaries", func(t *testing.T) {
		if unsafe.Sizeof(RibbonCompileQuote{}) != 128 {
			t.Fatal("Quote布局意外变化", unsafe.Sizeof(RibbonCompileQuote{}))
		}
		q, err := r32NativeQuote([]byte("MDLX"))
		if err != nil || q.GameVersionAdmissible {
			t.Fatal("4B容器被冒为原拒或完整Game资格", q, err)
		}
		for _, tag := range []string{"VERS", "MODL", "SEQS", "GLBS", "TEXS", "SNDS", "PIVT"} {
			source := r32NativeSource(r32NativeVersion(), r30VersionChunk{tag, nil})
			got, ge := r32NativeQuote(source)
			old, oe := QuoteRibbonCompile(source, options, 1<<30)
			r32NotNative(t, ge)
			if (ge == nil) != (oe == nil) || !reflect.DeepEqual(got, old) || ge != nil && ge.Error() != oe.Error() {
				t.Fatal("零段改变旧支持域", tag, ge, oe)
			}
		}
		// guard已触发时q仍可为false，false不是标记的否决条件。
		q, err = r32NativeQuote(r32NativeSource(r30VersionChunk{"VERS", []byte{1}}))
		if q.GameVersionAdmissible || !errors.Is(err, ErrNativeBinaryRejected) {
			t.Fatal("未形成的摘要否决真实guard", q, err)
		}
	})
	t.Run("game_version_and_consumer_rejections", func(t *testing.T) {
		mesh := r30VersionBinary(t, r30VersionMeshText())
		chunks := r30VersionChunks(t, mesh)
		var noVersion []r30VersionChunk
		for _, c := range chunks {
			if c.tag != "VERS" {
				noVersion = append(noVersion, c)
			}
		}
		// 非零Hermite夹具同时满足读取时fixed28和首前Quote既有fixed44跨度。
		before := append([]r30VersionChunk{{"LITE", r30VersionLight(0, 28, r30VersionPrefirstTrack())}}, chunks...)
		for _, source := range [][]byte{r32NativeSource(noVersion...), r32NativeSource(before...)} {
			if _, err := Parse(source); err != nil {
				t.Fatal("顺序资格夹具先被共享结构解析拒绝", err)
			}
			q, err := r32NativeQuote(source)
			if err != nil || q.GameVersionAdmissible {
				t.Fatal("仅顺序／声明未知被改成结构拒绝", q, err)
			}
			_, err = CompileClassicGame(source, options, ClassicMaterialGameD3D9)
			if err == nil || !strings.Contains(err.Error(), "VERS") {
				t.Fatal("未知源准入通过Game编译")
			}
			r32NotNative(t, err)
		}
		source := r32NativeSource(r32NativeVersion())
		q, err := r32NativeQuote(source)
		if err != nil || !q.GameVersionAdmissible {
			t.Fatal("已声明空消费者报价失败", q, err)
		}
		_, err = CompileClassicGame(source, options)
		if !errors.Is(err, ErrNoGeometry) {
			t.Fatal("无主网格原失败改变", err)
		}
		r32NotNative(t, err)
		_, err = CompileRibbonGame(mesh, options, r30VersionBudget(r30VersionQuote(t, mesh, ClassicBinaryMDX)))
		if err == nil {
			t.Fatal("无RIBB源意外构成Ribbon")
		}
		r32NotNative(t, err)
	})
	t.Run("budget_and_target_precedence", func(t *testing.T) {
		source := []byte("nope")
		for _, tc := range []struct {
			o    ClassicCompileOptions
			work uint64
			want error
		}{
			{options, 0, ErrRibbonBudget}, {options, 31, ErrRibbonBudget},
			{ClassicCompileOptions{ClassicBinaryMDX, ClassicTarget(255)}, 1 << 30, ErrRibbonInput},
			{ClassicCompileOptions{ClassicFormat(255), ClassicKKWEEditorD3D8}, 1 << 30, ErrRibbonInput},
		} {
			_, err := QuoteGameShoreCompile(source, tc.o, tc.work)
			if !errors.Is(err, tc.want) {
				t.Fatal("原目标／预算优先被坏魔数抢占", err, tc.want)
			}
			r32NotNative(t, err)
		}
		_, err := QuoteGameShoreCompile(nil, options, 0)
		if !errors.Is(err, ErrRibbonInput) {
			t.Fatal("零源原有前置顺序改变", err)
		}
		r32NotNative(t, err)
		valid := r30VersionBinary(t, r30VersionMeshText())
		q, err := r32NativeQuote(valid)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = QuoteGameShoreCompile(valid, options, q.WorkStepsUpper-1); !errors.Is(err, ErrRibbonBudget) {
			t.Fatal("真实后置预算门丢失", err)
		}
		r32NotNative(t, err)
	})
	t.Run("text_quote_legacy_boundary", func(t *testing.T) {
		source := r30VersionMeshText()
		text := ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}
		q, err := QuoteRibbonCompile(source, text, 1<<30)
		if err != nil || !q.GameVersionAdmissible {
			t.Fatal("旧文本Quote被破坏", q, err)
		}
		_, err = QuoteGameShoreCompile(source, text, 1<<30)
		if err == nil || !errors.Is(err, ErrRibbonInput) {
			t.Fatal("专用入口接受Text格式", err)
		}
		r32NotNative(t, err)
		r32NativeError(t, source, "MDX头无效")
		d, err := CompileClassic(source, text)
		if err != nil {
			t.Fatal("旧文本编译被新报价入口改变", err)
		}
		r30VersionSample(t, d)
	})
	t.Run("valid_geos_pre2_ribbon_and_legacy_errors", func(t *testing.T) {
		for _, tc := range []struct {
			name               string
			text               []byte
			mesh, pre2, ribbon bool
		}{
			{"GEOS", r30VersionMeshText(), true, false, false},
			{"PRE2", r13PRE2Source(1, "", "", nil), false, true, false},
			{"RIBB", r16Source("", 0), false, false, true},
			{"mixed", r30VersionMixedText(true), true, true, true},
		} {
			source := r30VersionBinary(t, tc.text)
			q, err := r32NativeQuote(source)
			old, oe := QuoteRibbonCompile(source, options, 1<<30)
			if err != nil || oe != nil || !reflect.DeepEqual(q, old) {
				t.Fatal("合法源两Quote不一致", tc.name, err, oe)
			}
			if tc.mesh {
				d, e := CompileClassicGame(source, options, ClassicMaterialGameD3D9)
				if e != nil {
					t.Fatal(tc.name, e)
				}
				r30VersionSample(t, d)
			}
			if tc.pre2 {
				d, e := CompilePRE2Game(source, options)
				if e != nil || d.Info().EmitterCount != 1 {
					t.Fatal("合法PRE2未到typed", tc.name, e)
				}
			}
			if tc.ribbon {
				d, e := CompileRibbonGame(source, options, r30VersionBudget(q))
				if e != nil || d.Info().EmitterCount != 1 {
					t.Fatal("合法Ribbon未到typed", tc.name, e)
				}
			}
		}
		mesh := r30VersionBinary(t, r30VersionMeshText())
		newer := r30VersionSet(t, mesh, 9999)
		if _, err := r32NativeQuote(newer); err != nil {
			t.Fatal("经典非800源被误拒", err)
		}
		d, err := CompileClassicGame(newer, options, ClassicMaterialGameD3D9)
		if err != nil {
			t.Fatal(err)
		}
		r30VersionSample(t, d)
		if _, err = CompileClassic(newer, options); err == nil {
			t.Fatal("新入口放宽Legacy版本门")
		}
		r32NotNative(t, err)
		bad := r27SNDSAppend(mesh, make([]byte, 271))
		if _, err = QuoteRibbonCompile(bad, options, 1<<30); err != nil {
			t.Fatal("旧坏SNDS不再先报价成功", err)
		}
		if _, err = CompileClassicGame(bad, options); err == nil || !strings.Contains(err.Error(), "SNDS") {
			t.Fatal("共享parser坏SNDS原错误丢失", err)
		}
		r32NotNative(t, err)
		r32NativeError(t, bad, "SNDS")
		if binary.LittleEndian.Uint32(newer[12:16]) != 9999 {
			t.Fatal("夹具声明被产品回填")
		}
	})
}

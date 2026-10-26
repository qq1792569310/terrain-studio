package mdx

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
)

func r16Node(id int, parent int) string {
	p := ""
	if parent >= 0 {
		p = fmt.Sprintf("Parent %d,", parent)
	}
	return fmt.Sprintf(`RibbonEmitter "r%d" { ObjectId %d, %s static HeightAbove 1, static HeightBelow 1, static Alpha 1, static Color {1,1,1}, LifeSpan 2, TextureSlot 0, EmissionRate 4, Rows 1, Columns 1, MaterialID 0, Gravity 0, }`, id, id, p)
}
func r16Source(nodes string, count int) []byte {
	if nodes == "" {
		nodes = r16Node(0, -1)
		count = 1
	}
	s := `Version { FormatVersion 800, } Sequences 1 { Anim "Stand" { Interval {0,1000}, } } GlobalSequences 2 { Duration 1000, Duration 700, } Textures 1 { Bitmap { Image "ribbon.blp", WrapWidth, } } Materials 1 { Material { Layer { FilterMode Blend, static TextureID 0, static Alpha 0.25, } } }` + nodes + fmt.Sprintf(" PivotPoints %d {", count)
	for i := 0; i < count; i++ {
		s += "{0,0,0},"
	}
	return []byte(s + "}")
}
func r16Compile(t testing.TB, source []byte) *RibbonDefinition {
	t.Helper()
	q, err := QuoteRibbonCompile(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}, 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	d, err := CompileRibbon(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
	if err != nil {
		t.Fatal(err)
	}
	return d
}
func r16Budget() RibbonBudget {
	return RibbonBudget{MaxModels: 1024, MaxEmitters: 4096, MaxPointCapacity: 1 << 22, MaxWorkSteps: 1 << 30, MaxRuntimeBytes: 128 << 20, MaxSnapshotBytes: 64 << 20}
}
func r16New(t testing.TB, d *RibbonDefinition) *RibbonModelState {
	t.Helper()
	s, err := NewRibbonModel(d, RibbonModelCreateInput{Key: RibbonModelKey{"r16", 1, 1}, Budget: r16Budget()})
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func r16Stamp(sample uint64) RibbonFrameStamp {
	return RibbonFrameStamp{DocID: "r16", Revision: 1, TerrainOrder: 2, SimulationRevision: sample, SampleSerial: sample, PosePublishSerial: sample, CameraRevision: 1}
}
func r16Candidate(t testing.TB, s *RibbonModelState, sample uint64, poses uint32) *RibbonModelCandidate {
	t.Helper()
	q, err := s.QuoteUpdate(poses)
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.BeginUpdate(r16Stamp(sample), q, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	return c
}
func r16Pose(x float32) ModelPoseInput {
	return ModelPoseInput{InstanceWorld: [16]float32{0: 1, 5: 1, 10: 1, 15: 1, 12: x}}
}
func r16Publish(t testing.TB, s *RibbonModelState, sample uint64, tick uint32, x float32) *RibbonModelState {
	t.Helper()
	c := r16Candidate(t, s, sample, 1)
	if err := c.AdvanceAnimation(ModelAnimationInput{AnimationCurrentMS: &tick}); err != nil {
		t.Fatal(err)
	}
	if err := c.Publish(r16Pose(x), ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }}); err != nil {
		t.Fatal(err)
	}
	next, _, err := c.Freeze()
	if err != nil {
		t.Fatal(err)
	}
	return next
}

func TestR16RibbonDefinitionPureMixedAllLayersAndSourceOwnership(t *testing.T) {
	source := r16Source("", 0)
	source = []byte(strings.Replace(string(source), "static Alpha 0.25, }", "static Alpha 0.25, } Layer { FilterMode Additive, Unshaded, static TextureID 0, }", 1))
	d := r16Compile(t, source)
	before := d.Info()
	source[0] = '!'
	if before.SourceSHA == sha256.Sum256(source) || before.EmitterCount != 1 || before.LayerCount != 2 || !before.FullControllerMode {
		t.Fatal(before)
	}
	layers, err := d.MaterialLayers(0)
	if err != nil || len(layers) != 2 || layers[0].Layer.StaticAlpha != .25 || layers[1].SourceLayer != 1 {
		t.Fatal(layers, err)
	}
	layers[0].Layer.TextureID = 99
	again, _ := d.MaterialLayers(0)
	if again[0].Layer.TextureID != 0 {
		t.Fatal("层出口借可写正文")
	}
	m, err := ParseMDLSource(r16Source("", 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(m.RibbonEmitters) != 1 || m.RibbonEmitters[0].MaterialID != 0 {
		t.Fatal("纯RIBB源丢失")
	}
	colored := []byte(strings.Replace(string(r16Source("", 0)), "static Color {1,1,1}", "static Color {0.25,0.5,0.75}", 1))
	cd := r16Compile(t, colored)
	if cd.emitters[0].public.Color != ([3]float32{.25, .5, .75}) || newRibbonRing(cd.emitters[0].public).argb != 0xff4080bf {
		t.Fatal("MDL static兼容转换／native安装通道错误", cd.emitters[0].public)
	}
	wire, err := CompileMDL(colored)
	if err != nil {
		t.Fatal(err)
	}
	staticBody := r16RibbonWireBody(t, wire.Binary)
	staticOffset := 4 + int(binary.LittleEndian.Uint32(staticBody[4:])) + 12
	for i, want := range [3]float32{.75, .5, .25} {
		if binary.LittleEndian.Uint32(staticBody[staticOffset+i*4:]) != math.Float32bits(want) {
			t.Fatal("现MDL static兼容encoder未输出已登记wire次序", i)
		}
	}
	qbin, err := QuoteRibbonCompile(wire.Binary, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}, 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	bd, err := CompileRibbon(wire.Binary, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}, RibbonCompileBudget{qbin.WorkspacePeakUpper, qbin.RetainedUpper, qbin.WorkStepsUpper})
	if err != nil || bd.emitters[0].public.Color != ([3]float32{.25, .5, .75}) {
		t.Fatal("MDX static wire BGR转换不同", err)
	}
	animated := []byte(strings.Replace(string(r16Source("", 0)), "static Color {1,1,1}", "Color 1 { DontInterp, 0: {0.125,0.25,0.75}, }", 1))
	ad := r16Compile(t, animated)
	runtime := r16Publish(t, r16New(t, ad), 1, 0, 0)
	if runtime.rings[0].argb != 0xffbf4020 || ad.emitters[0].tracks[4].keys[0].Value != ([4]float32{.125, .25, .75, 0}) {
		t.Fatal("KRCO通道双翻／破坏wire向量", runtime.rings[0].argb)
	}
	r16ColorTrackContracts(t)
	opts := ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}
	q, err := QuoteRibbonCompile(r16Source("", 0), opts, 1<<30)
	if err != nil || q.EmitterUpper != 1 || q.CapacityUpper < 10 {
		t.Fatal(q, err)
	}
	no := []byte(`Version { FormatVersion 800, }`)
	empty, err := QuoteRibbonCompile(no, opts, 1<<20)
	if err != nil || empty.EmitterUpper != 0 || empty.CapacityUpper != 0 {
		t.Fatal("无RIBB报价伪造emitter", empty, err)
	}
}

// 独立读取chunk跨度，只检查encoder的wire事实；不借产品parser或sampler生成期望值。
func r16RibbonWireBody(t testing.TB, source []byte) []byte {
	t.Helper()
	for pos := 4; pos+8 <= len(source); {
		n := int(binary.LittleEndian.Uint32(source[pos+4:]))
		if n > len(source)-pos-8 {
			t.Fatal("合同MDX chunk截断")
		}
		if string(source[pos:pos+4]) == "RIBB" {
			return source[pos+8 : pos+8+n]
		}
		pos += 8 + n
	}
	t.Fatal("合同MDX没有RIBB")
	return nil
}

func r16ColorTrackContracts(t *testing.T) {
	t.Helper()
	// 手算t=1/2的原始wire结果，随后z→R/x→B。RGB均不同，alpha固定0x80。
	// Hermite权重为1/2,1/8,-1/8,1/2；Bezier为1/8,3/8,3/8,1/8。
	for _, tc := range []struct {
		mode string
		code uint32
		argb uint32
	}{
		{"DontInterp", 0, 0x80bf4020},
		{"Linear", 1, 0x80807050},
		{"Hermite", 2, 0x8081724a},
		{"Bezier", 3, 0x803e2e32},
	} {
		t.Run("KRCO-"+tc.mode, func(t *testing.T) {
			leftTan, rightTan := "", ""
			if tc.code >= 2 {
				leftTan = "InTan {0.875,0.9375,1}, OutTan {0.0625,0.125,0.1875},"
				rightTan = "InTan {0.25,0.0625,0.125}, OutTan {0.8125,0.875,0.9375},"
			}
			color := fmt.Sprintf("Color 2 { %s, 0: {0.125,0.25,0.75}, %s 1000: {0.5,0.625,0.25}, %s }", tc.mode, leftTan, rightTan)
			source := []byte(strings.Replace(strings.Replace(string(r16Source("", 0)), "static Color {1,1,1}", color, 1), "static Alpha 1", "static Alpha 0.5", 1))
			d := r16Compile(t, source)
			track := d.emitters[0].tracks[4]
			if track.interpolation != tc.code || len(track.keys) != 2 || track.keys[0].Value != ([4]float32{.125, .25, .75}) || track.keys[1].Value != ([4]float32{.5, .625, .25}) {
				t.Fatal("KRCO键在私有消费前被重排", track)
			}
			if tc.code >= 2 && (track.keys[0].InTan != ([4]float32{.875, .9375, 1}) || track.keys[0].OutTan != ([4]float32{.0625, .125, .1875}) || track.keys[1].InTan != ([4]float32{.25, .0625, .125}) || track.keys[1].OutTan != ([4]float32{.8125, .875, .9375})) {
				t.Fatal("KRCO tangent的wire次序或左右端改变")
			}
			encoded, err := CompileMDL(source)
			if err != nil {
				t.Fatal(err)
			}
			body := r16RibbonWireBody(t, encoded.Binary)
			krco := bytes.Index(body, []byte("KRCO"))
			if krco < 0 || len(body)-krco < 32 {
				t.Fatal("合同KRCO截断")
			}
			for i, want := range [3]float32{.125, .25, .75} {
				if binary.LittleEndian.Uint32(body[krco+20+i*4:]) != math.Float32bits(want) {
					t.Fatal("现MDL KRCO兼容encoder误作static Color翻转", i)
				}
			}
			options := ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}
			q, err := QuoteRibbonCompile(encoded.Binary, options, 1<<30)
			if err != nil {
				t.Fatal(err)
			}
			binaryDef, err := CompileRibbon(encoded.Binary, options, RibbonCompileBudget{q.WorkspacePeakUpper, q.RetainedUpper, q.WorkStepsUpper})
			if err != nil {
				t.Fatal(err)
			}
			for _, compiled := range []*RibbonDefinition{d, binaryDef} {
				state := r16Publish(t, r16New(t, compiled), 1, 500, 0)
				if state.rings[0].argb != tc.argb {
					t.Fatalf("KRCO完整键/tangent/setter链：got=%08x want=%08x", state.rings[0].argb, tc.argb)
				}
			}
		})
	}
}
func TestR16RibbonDefinitionRejectsBadReferencesAndDependencies(t *testing.T) {
	source := r16Source("", 0)
	opts := ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8}
	q, _ := QuoteRibbonCompile(source, opts, 1<<30)
	if _, err := CompileRibbon(source, opts, RibbonCompileBudget{q.WorkspacePeakUpper - 1, q.RetainedUpper, q.WorkStepsUpper}); !errors.Is(err, ErrRibbonBudget) {
		t.Fatal("编译峰值差一未拒", err)
	}
	for _, bad := range []string{strings.Replace(string(source), "Rows 1", "Rows 0", 1), strings.Replace(string(source), "MaterialID 0", "MaterialID 7", 1), strings.Replace(string(source), "ObjectId 0", "ObjectId 9", 1)} {
		if _, err := CompileRibbon([]byte(bad), opts, RibbonCompileBudget{1 << 25, 1 << 25, 1 << 30}); err == nil {
			t.Fatal("坏源被接纳")
		}
	}
	bad := []byte{'M', 'D', 'L', 'X', 'R', 'I', 'B', 'B', 8, 0, 0, 0, 255, 255, 255, 127, 96, 0, 0, 0}
	if _, err := QuoteRibbonCompile(bad, ClassicCompileOptions{ClassicBinaryMDX, ClassicKKWEEditorD3D8}, 1<<20); err == nil {
		t.Fatal("坏内层count在parser前未拒")
	}
}

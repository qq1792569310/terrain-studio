package render

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"kaijuengine.com/rendering/gpu_enums"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 文本MDL的FilterMode关键字只有0..4；把编译后MDX首个PRE2的FilterMode字直接改成原文件可写的>4值。
func r81bPRE2BinaryFilterMode(t testing.TB, mdl string, filter uint32) []byte {
	t.Helper()
	compiled, err := mdx.CompileMDL([]byte(mdl))
	if err != nil {
		t.Fatal(err)
	}
	body := bytes.Clone(compiled.Binary)
	at := bytes.Index(body, []byte("PRE2"))
	if at < 0 {
		t.Fatal("夹具缺PRE2块")
	}
	record := at + 8
	properties := record + 4 + int(binary.LittleEndian.Uint32(body[record+4:]))
	binary.LittleEndian.PutUint32(body[properties+32:], filter)
	return body
}

// R81b：FilterMode>4按原清零材质画成不透明（Gx模式0：不混合、不做alpha测试、写深度）；同包另一发射器
// 寿命为负被停用，不发射也不出draw，不影响前者。
func TestR81bPRE2OpaqueZeroMaterialDrawsAndDisabledEmitterSkipped(t *testing.T) {
	bad := strings.Replace(r13EmitterMDL(1, "Unshaded, ModelSpace,", "Blend", 48, 0), "LifeSpan 10", "LifeSpan -1", 1)
	source := `Version {FormatVersion 800,} Textures 1 {Bitmap {Image "r13.blp",}}` + r13EmitterMDL(0, "Unshaded, ModelSpace,", "Blend", 48, 0) + bad + `PivotPoints 2 {{0,0,0},{0,0,0},}`
	d, err := mdx.CompilePRE2(r81bPRE2BinaryFilterMode(t, source, 5), mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	emitters := d.PRE2Emitters()
	if emitters[0].Material != (mdx.PRE2Material{DisableFlags: 1}) || len(d.DisabledEmitters()) != 1 || d.DisabledEmitters()[0].SourceOrdinal != 1 {
		t.Fatal("夹具前提：0号零材质、1号停用", emitters[0].Material, d.DisabledEmitters())
	}
	s := testScene(9)
	a := r13Asset(t, false)
	a.PRE2 = d
	a.PRE2Textures = append(a.PRE2Textures, PRE2TextureBinding{SourceOrdinal: 1, Binding: a.PRE2Textures[0].Binding})
	s.Models = []ModelAsset{a}
	s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()}}
	rt := R13TestRuntimeFor(t, s.DocID, []ModelAsset{a}, []uint64{101})
	rt.Publish(t, 101, identity(), .25, 0)
	r, f := r13Open(t, s)
	r13Prepare(t, r, rt)
	p := r13Freeze(t, r)
	var opaque, skipped bool
	for _, draw := range r.modelFrame.pre2.draws {
		switch draw.emitter.SourceOrdinal {
		case 0:
			opaque = draw.descriptor[5] == 0 && draw.descriptor[0] == 1 && len(draw.indices) != 0
		case 1:
			skipped = len(draw.emitter.Live) == 0 && len(draw.indices) == 0
		}
	}
	if !opaque || !skipped {
		t.Fatal("零材质未按Gx模式0出draw，或停用发射器仍有粒子/几何", opaque, skipped)
	}
	key := nativePipelineKey{flags: 31 &^ 1, blend: 0, topology: mdx.PrimitiveTriangles}
	pipeline, ok := r.target.pre2Pipelines[key]
	if !ok || len(r.target.pre2Pipelines) != 1 {
		t.Fatal("不透明PRE2管线未登记或停用发射器另建管线", key, len(r.target.pre2Pipelines))
	}
	settings := f.pipelines[len(f.pipelines)-1].Pipeline
	if settings.ColorBlendAttachments[0].BlendEnable || !settings.DepthStencil.DepthWriteEnable || settings.DepthStencil.DepthCompareOp != gpu_enums.CompareOpLessOrEqual {
		t.Fatal("Gx模式0未按不透明管线", settings.ColorBlendAttachments[0], settings.DepthStencil)
	}
	runs := 0
	for _, run := range p.Passes[0].Runs {
		if run.Pipeline != pipeline {
			continue
		}
		runs++
		push := p.Passes[0].Push[run.PushOffset : run.PushOffset+run.PushBytes]
		if binary.LittleEndian.Uint32(push[64:]) != 0 || binary.LittleEndian.Uint32(push[68:]) != key.flags {
			t.Fatal("不透明PRE2仍做alpha测试或flags未冻结", binary.LittleEndian.Uint32(push[64:]))
		}
	}
	if runs != 1 {
		t.Fatal("不透明PRE2实际Run数不符", runs)
	}
	completeTestFrame(r, p)
	presentTestFrame(r, p)
	p.Lease.Release()
}

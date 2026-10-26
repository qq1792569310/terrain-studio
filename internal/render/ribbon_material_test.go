package render

import (
	"encoding/binary"
	"testing"

	"kaijuengine.com/rendering/gpu_enums"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR16RibbonGXMaterialStateAndSourceReplacement(t *testing.T) {
	for filter := uint32(0); filter <= 6; filter++ {
		for flags := uint32(0); flags < 256; flags++ {
			l := mdx.ClassicLayer{FilterMode: filter, Shading: flags}
			d := layerDescriptor(l, 123, 255)
			settings, e := ribbonPipelineSettings(nativePipelineKey{31 &^ d[0], d[5], mdx.PrimitiveTriangles})
			if e != nil {
				t.Fatal(e)
			}
			if settings.InputAssembly.Topology != gpu_enums.PrimitiveTopologyTriangleStrip || settings.InputAssembly.PrimitiveRestart || settings.Rasterization.FrontFace != gpu_enums.FrontFaceCounterClockwise || settings.DepthStencil.DepthWriteEnable != ((31&^d[0])&8 != 0) {
				t.Fatal("实际strip/GX状态未消费", filter, flags, settings)
			}
		}
	}
	s, rt := r16Fixture(t, false, false)
	r, f := r13Open(t, s)
	if e := r.PrepareModelFrame(rt.Input(t, r)); e != nil {
		t.Fatal(e)
	}
	packet := r13Freeze(t, r)
	mf := r.modelFrame.ribbon.models[derivedModelKey{101, 1}]
	d := mf.draws[0]
	page := packet.Lease.(*modelPageLease).page
	g := page.ribbonGeometry[d.hash]
	runs := 0
	for _, run := range packet.Passes[0].Runs {
		if run.Geometry != g.ref {
			continue
		}
		runs++
		if run.IndexCount != 10 || run.PushBytes != 32 {
			t.Fatal("非原完整strip")
		}
		push := packet.Passes[0].Push[run.PushOffset:]
		if binary.LittleEndian.Uint32(push) != 0x80ff8040 || binary.LittleEndian.Uint32(push[4:]) != 4 || binary.LittleEndian.Uint32(push[12:]) != 1 {
			t.Fatal("实际packed/alphaRef/Unshaded槽", push[:16])
		}
	}
	if runs != 2 || len(f.pipelines) == 0 {
		t.Fatal("只绘第一层或未建pipeline", runs)
	}
	bad := s.Models[0]
	bad.RibbonTextures = append([]RibbonTextureBinding(nil), bad.RibbonTextures...)
	bad.RibbonTextures[0].ReplaceableID = 1
	if _, e := ownClassicSource(bad, r.scene.models[bad.Key], r.scene.textures); e == nil {
		t.Fatal("用替换ID冒原TEXS来源")
	}
	bad = s.Models[0]
	bad.RibbonTextures = append(bad.RibbonTextures, bad.RibbonTextures[0])
	if _, e := ownClassicSource(bad, r.scene.models[bad.Key], r.scene.textures); e == nil {
		t.Fatal("重复层目录")
	}
	completeTestFrame(r, packet)
	presentTestFrame(r, packet)
	packet.Lease.Release()
}

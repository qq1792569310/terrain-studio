package render

import (
	"encoding/binary"
	"testing"

	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/water"
)

func TestR5WaterColorDepthAndMaterial(t *testing.T) {
	a := [4]byte{101, 157, 209, 233}
	global := [4]byte{253, 128, 99, 200}
	d := r5Scene(5, true).Water.Definitions[0]
	d.GlobalRGBA = global
	for i := range d.DepthRGBA {
		d.DepthRGBA[i] = a
	}
	depth, e := water.CompileDepth(waterDepthRules(d))
	if e != nil {
		t.Fatal(e)
	}
	for _, z := range []float32{-100, 0, 1, 49, 50, 100, 200} {
		got, e := waterVertexColor(waterType{d, depth}, z)
		if e != nil || got != r5ReferenceColor(a, global) {
			t.Fatal("原深度LUT×全局水色整数乘除/alpha独立失败", z, got, e)
		}
	}
	// R89g：ObjectLUT已从水面路径去掉，Object行由TestR89gWaterVertexColorIgnoresObjectLUT另核。
	s := r5Scene(5, true)
	r, _ := r4Open(t, s)
	defer r.Close()
	for mode := uint32(0); mode <= 5; mode++ {
		settings := waterPipelineSettings(mode)
		b := settings.ColorBlendAttachments[0]
		if settings.DepthStencil.DepthWriteEnable || settings.DepthStencil.DepthCompareOp != gpu_enums.CompareOpLessOrEqual || settings.Rasterization.CullMode != gpu_enums.CullModeBackBit || b.BlendEnable != (mode >= 2) || b.SrcColorBlendFactor != b.SrcAlphaBlendFactor || b.DstColorBlendFactor != b.DstAlphaBlendFactor {
			t.Fatal("水完整depth/blend/cull状态不符", mode, settings)
		}
		if mode == 2 && (b.SrcAlphaBlendFactor != gpu_enums.BlendFactorSrcAlpha || b.DstAlphaBlendFactor != gpu_enums.BlendFactorOneMinusSrcAlpha) {
			t.Fatal("mode2 alpha未按a*a合成")
		}
	}
	for _, flags := range []uint32{14, 1} {
		samp, e := textureSampler(TextureAsset{Sampling: SamplingNativeWater, NativeSamplerFlags: flags, Levels: s.Textures[len(s.Textures)-1].Levels})
		if e != nil || samp.MinFilter != gpu_types.FilterLinear || samp.MagFilter != gpu_types.FilterLinear || samp.MipmapLinear || samp.RepeatU != (flags == 14) || samp.RepeatV != (flags == 14) {
			t.Fatal("水槽实际14/1采样不符", flags, samp, e)
		}
	}
	r5Prepare(t, r, s, s.Water.Phase)
	packet := r5Packet(t, r)
	defer packet.Lease.Release()
	seen := false
	for _, run := range packet.Passes[0].Runs {
		if run.PushBytes == 32 {
			seen = true
			p := packet.Passes[0].Push[run.PushOffset:]
			if binary.LittleEndian.Uint32(p[16:]) != 4 || binary.LittleEndian.Uint32(p[20:]) != 1 || binary.LittleEndian.Uint32(p[24:]) != 2 {
				t.Fatal("实际水push未编码原ref/lit/mode", p[:32])
			}
		}
	}
	if !seen {
		t.Fatal("水未进入实际冻结run")
	}
}

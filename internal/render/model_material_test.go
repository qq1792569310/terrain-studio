package render

import (
	"math"
	"testing"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR3RendererMaterialPackedAndNativeState(t *testing.T) {
	for filter := uint32(0); filter <= 7; filter++ {
		for shading := uint32(0); shading < 256; shading++ {
			for _, opacity := range []byte{0, 1, 128, 254, 255} {
				layer := mdx.ClassicLayer{FilterMode: filter, Shading: shading}
				got := layerDescriptor(layer, 0x123401, opacity).bytes()
				want := referenceDescriptor(filter, shading, 0x123401, opacity)
				if got != want {
					t.Fatalf("filter=%d shading=%x opacity=%d got=%x want=%x", filter, shading, opacity, got, want)
				}
			}
		}
	}
	for _, geo := range []uint32{0xffffffff, 0x002140ff, 0x7f811dc8} {
		for _, rgb := range [][3]byte{{255, 255, 255}, {17, 128, 254}, {0, 0, 0}} {
			for _, lut := range [][3]byte{{255, 255, 255}, {255, 1, 173}} {
				for _, alpha := range []byte{0, 1, 4, 191, 192, 255} {
					a := ModelAppearance{DefinitionRGB: rgb, Opacity: 37}
					got := packedMaterial(geo, instancePacked(a, lut), alpha)
					if want := referenceNativePacked(geo, rgb, lut, alpha); got != want {
						t.Fatalf("packed got=%08x want=%08x", got, want)
					}
				}
			}
		}
	}
	// GEOA alpha已包含opacity37；不能在渲染材质再乘37一次。
	if got := packedMaterial(0x25ffffff, instancePacked(ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 37}, [3]byte{255, 255, 255}), 255); got>>24 != 37 {
		t.Fatal("opacity被重复应用", got)
	}
}
func TestR3RendererMaterialSamplerAndPipeline(t *testing.T) {
	for flags := uint32(0); flags < 32; flags++ {
		levels := []rendering.TextureMipRGBA{{Width: 2, Height: 2, Pixels: make([]byte, 16)}, {Width: 1, Height: 1, Pixels: make([]byte, 4)}}
		got, o, e := modelTextureOptions(TextureAsset{ModelSampler: true, NativeSamplerFlags: flags, Levels: levels})
		if e != nil {
			t.Fatal(e)
		}
		mode := flags & 3
		count := 2
		if mode <= 1 || flags&16 != 0 {
			count = 1
		}
		if len(got) != count || o.RepeatU != (flags&4 != 0) || o.RepeatV != (flags&8 != 0) || o.MipmapLinear != (mode == 3) || (o.MinFilter == gpu_types.FilterNearest) != (mode == 0) {
			t.Fatal("Gx sampler映射", flags, o)
		}
	}
	for flags := uint32(0); flags < 32; flags++ {
		for b := uint32(0); b <= 5; b++ {
			s := nativePipelineSettings(nativePipelineKey{flags: flags, blend: b, topology: mdx.PrimitiveTriangles})
			a := s.ColorBlendAttachments[0]
			if s.Rasterization.FrontFace != gpu_enums.FrontFaceClockwise || s.DepthStencil.DepthWriteEnable != (flags&8 != 0) || a.BlendEnable != (b != 0) || (s.Rasterization.CullMode == gpu_enums.CullModeBackBit) != (flags&16 != 0) {
				t.Fatal("原cull/depth/blend状态未实际消费", flags, b)
			}
			wantDepth := gpu_enums.CompareOpAlways
			if flags&4 != 0 {
				wantDepth = gpu_enums.CompareOpLessOrEqual
			}
			if s.DepthStencil.DepthCompareOp != wantDepth {
				t.Fatal("原zAlways", flags)
			}
			if b == 4 && (a.SrcColorBlendFactor != gpu_enums.BlendFactorDstColor || a.DstColorBlendFactor != gpu_enums.BlendFactorZero) {
				t.Fatal("Modulate实际因子")
			}
			if b == 5 && a.DstColorBlendFactor != gpu_enums.BlendFactorSrcColor {
				t.Fatal("Modulate2x实际因子")
			}
		}
	}
}
func TestR3RendererMaterialTextureMatrixResetAndNormalHints(t *testing.T) {
	state := nativeTextureState{}
	m := mdx.ClassicMatrix48{0: 2, 4: 3, 8: 1, 9: .25, 10: -.5}
	sample := mdx.ClassicSample{TextureMatrices: []mdx.ClassicTextureMatrixSample{{TextureAnimationID: 7, Matrix: m}}}
	for _, id := range []int32{7, -1, -1, 7, -1} {
		got, e := state.resolve(0, id, sample)
		if e != nil {
			t.Fatal(e)
		}
		want := m
		if id < 0 {
			want = matrixIdentity48()
		}
		if got != want {
			t.Fatal("write/reset继承trace错误", id, got, want)
		}
	}
	if _, e := state.resolve(0, 8, sample); e == nil {
		t.Fatal("坏TXAN被identity掩盖")
	}
	for _, c := range []struct {
		s    [3]float32
		want bool
	}{{[3]float32{1, 1, 1}, false}, {[3]float32{1 + math.Float32frombits(0x35800000), 1, 1}, true}, {[3]float32{-1, 1, 1}, true}, {[3]float32{0, 1, 1}, true}} {
		if normalizedHint(c.s) != c.want {
			t.Fatal("RS143有效scale边界", c)
		}
	}
}

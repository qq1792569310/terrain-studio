package render

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR3RendererMaterialAlphaReferenceEncoding(t *testing.T) {
	// 原4C5070整数表和opacity提升规则作独立期望，不调用生产descriptor/阈值helper造期望。
	cases := []struct {
		filter, ref, blend uint32
		opacity            byte
	}{
		{0, 256, 0, 255}, {1, 192, 1, 255}, {2, 4, 2, 255},
		{3, 4, 3, 255}, {4, 4, 3, 255}, {5, 4, 4, 255}, {6, 4, 5, 255},
		{0, 4, 2, 3}, {0, 4, 2, 4}, {0, 4, 2, 191},
		{1, 4, 2, 3}, {1, 4, 2, 4}, {1, 4, 2, 191},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("filter%d-opacity%d", tc.filter, tc.opacity), func(t *testing.T) {
			input := testScene(9)
			asset := classicFixtureAsset(AssetKey{3}, AssetKey{2}, 48, 1, tc.filter, false)
			// 透明源显式声明原排序中心，不以缺extent的容错夹具绕过真实准备链。
			source := strings.Replace(classicFixtureSource(48, 1, tc.filter, false, false), "MaterialID 0,", "MaterialID 0, MinimumExtent {-48,-48,128}, MaximumExtent {48,48,128},", 1)
			asset.Definition = classicDefinition(source)
			input.Models = []ModelAsset{asset}
			input.Objects[0].Appearance.Opacity = tc.opacity
			f := newFakeResources()
			r := newRenderer(f, 44)
			r.camera = f.ref()
			t.Cleanup(func() {
				if err := r.Close(); err != nil {
					t.Error(err)
				}
			})
			if err := r.SetView(testView()); err != nil {
				t.Fatal(err)
			}
			if err := r.Open(input); err != nil {
				t.Fatal(err)
			}
			packet := testFrame(t, r)
			defer packet.Lease.Release()
			geometry := r.scene.models[asset.Key].geosets[0].geometry
			modelRuns := 0
			for _, pass := range packet.Passes {
				for _, run := range pass.Runs {
					if run.Geometry != geometry {
						continue
					}
					modelRuns++
					start := uint64(run.PushOffset)
					end := start + uint64(run.PushBytes)
					if run.PushBytes != 96 || end > uint64(len(pass.Push)) {
						t.Fatal("实际模型push范围错误", run, len(pass.Push))
					}
					push := pass.Push[int(start):int(end)]
					packed := binary.LittleEndian.Uint32(push[16:])
					ref := binary.LittleEndian.Uint32(push[20:])
					blend := binary.LittleEndian.Uint32(push[68:])
					wantPacked := uint32(0xffffff) | uint32(tc.opacity)<<24
					if ref != tc.ref || blend != tc.blend || packed != wantPacked {
						t.Fatalf("真实采样/冻结push不同：ref=%d want=%d blend=%d want=%d packed=%08x want=%08x", ref, tc.ref, blend, tc.blend, packed, wantPacked)
					}
				}
			}
			if modelRuns != 1 {
				t.Fatal("没有唯一实际模型run，不能以空执行证明整数ref", modelRuns)
			}
		})
	}
}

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

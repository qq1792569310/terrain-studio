package render

import (
	"crypto/sha256"
	"math"
	"testing"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
)

func TestR7BlightSamplingBiasMaterialAndProfileIsolation(t *testing.T) {
	ordinary := r7Texture(0x0000000e, [4]byte{255, 0, 0, 128})
	null := r7Texture(0x80ff0001, [4]byte{255, 0, 0, 128})
	for _, asset := range []TextureAsset{ordinary, null} {
		opts, err := textureSampler(asset)
		if err != nil {
			t.Fatal(err)
		}
		wantWrap := asset.NativeSamplerFlags == 14
		if opts.MinFilter != gpu_types.FilterLinear || opts.MagFilter != gpu_types.FilterLinear || opts.MipmapLinear || opts.RepeatU != wantWrap || opts.RepeatV != wantWrap {
			t.Fatal("原0E/NULL完整分型丢失", opts, asset.NativeSamplerFlags)
		}
		if wantWrap && len(asset.Levels) != 4 || !wantWrap && (len(asset.Levels) != 1 || asset.Levels[0].Width != 8 || asset.Levels[0].Height != 8 || asset.Levels[0].Pixels[3] != 128) {
			t.Fatal("完整mip或alpha128 stock不真实")
		}
	}
	for _, kind := range []string{"missing mip", "tail", "null alpha", "null flags", "model domain", "shape"} {
		bad := ordinary
		bad.Levels = append([]rendering.TextureMipRGBA(nil), ordinary.Levels...)
		switch kind {
		case "missing mip":
			bad.Levels = bad.Levels[:len(bad.Levels)-1]
		case "tail":
			bad.Levels[1].Width = 7
		case "null alpha":
			bad = null
			bad.Levels = append([]rendering.TextureMipRGBA(nil), null.Levels...)
			bad.Levels[0].Pixels = append([]byte(nil), bad.Levels[0].Pixels...)
			bad.Levels[0].Pixels[3] = 255
		case "null flags":
			bad.NativeSamplerFlags = 0xffff0001
		case "model domain":
			bad.ModelSampler = true
		case "shape":
			bad.Levels[0].Pixels = bad.Levels[0].Pixels[:3]
		}
		if _, err := textureSampler(bad); err == nil {
			t.Fatal("坏采样分型未拒绝", kind)
		}
	}
	profile := DefaultBlightProfile(DefaultGroundProfile())
	spv, err := shader("blight.frag")
	if err != nil {
		t.Fatal(err)
	}
	if profile.FragmentShaderSHA != AssetKey(sha256.Sum256(spv)) || profile.LODBiasBits != 0xbf004189 || math.Float32bits(math.Float32frombits(profile.LODBiasBits)) != 0xbf004189 || profile.Implementation != BlightFragmentImplicitBiasV1 {
		t.Fatal("未绑定实际受控SPV/bias word", profile)
	}
	binding := BlightTextureBinding{Texture: AssetKey{1}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 14}
	base, err := BlightResourceKey(binding, BlightOrdinary, false, profile)
	if err != nil {
		t.Fatal(err)
	}
	other := binding
	other.SourceKey[0]++
	different, err := BlightResourceKey(other, BlightOrdinary, false, profile)
	if err != nil || different == base {
		t.Fatal("同像素异source误复用", err)
	}
	different, err = BlightResourceKey(binding, BlightOrdinary, true, profile)
	if err != nil || different == base {
		t.Fatal("独立Extended未入身份", err)
	}
	other = binding
	other.NativeSamplerFlags = 0x80ff0001
	different, err = BlightResourceKey(other, BlightNativeNullFallback, false, profile)
	if err != nil || different == base {
		t.Fatal("真实NULL分型未入身份", err)
	}
	for _, mutate := range []func(*BlightProfile){func(p *BlightProfile) { p.LODBiasBits = 0 }, func(p *BlightProfile) { p.FragmentShaderSHA[0] ^= 1 }, func(p *BlightProfile) { p.Implementation = 0 }, func(p *BlightProfile) { p.Ground.UVQualityCache = 2 }} {
		p := profile
		mutate(&p)
		if _, err := BlightResourceKey(binding, BlightOrdinary, false, p); err == nil {
			t.Fatal("错误profile被当同一资源")
		}
	}
	pipeline := blightPipelineSettings()
	blend := pipeline.ColorBlendAttachments[0]
	if pipeline.Rasterization.FrontFace != gpu_enums.FrontFaceClockwise || pipeline.Rasterization.CullMode != gpu_enums.CullModeBackBit || pipeline.DepthStencil.DepthCompareOp != gpu_enums.CompareOpLessOrEqual || !pipeline.DepthStencil.DepthWriteEnable || !pipeline.DepthStencil.DepthTestEnable || !blend.BlendEnable || blend.SrcColorBlendFactor != gpu_enums.BlendFactorSrcAlpha || blend.SrcAlphaBlendFactor != gpu_enums.BlendFactorSrcAlpha || blend.DstColorBlendFactor != gpu_enums.BlendFactorOneMinusSrcAlpha || blend.DstAlphaBlendFactor != gpu_enums.BlendFactorOneMinusSrcAlpha {
		t.Fatal("原blend2/LEQUAL/写深度/CW/BackCull不同", pipeline)
	}
	s := r7Scene(t, 9)
	r, _ := r6Open(t, s)
	frame := r6Packet(t, r)
	defer frame.Lease.Release()
	found := false
	for _, run := range frame.Passes[0].Runs {
		if run.Pipeline == r.target.blightPipeline {
			found = true
			if run.PushBytes != 96 {
				t.Fatal("未复用terrain vertex push")
			}
			p := frame.Passes[0].Push[run.PushOffset:]
			if math.Float32frombits(uint32(p[84])|uint32(p[85])<<8|uint32(p[86])<<16|uint32(p[87])<<24) != float32(4.0/255) {
				t.Fatal("GEQUAL4阈值未实际下传")
			}
		}
	}
	if !found {
		t.Fatal("没有实际荒芜材质消费")
	}
	// 此主只核CPU声明、实际输入与SPV身份；真实LOD/alpha/depth另归唯一GPU主。
}

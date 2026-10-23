package render

import (
	"bytes"
	"crypto/sha256"
	"fmt"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/blight"
)

const blightLODBiasBits uint32 = 0xbf004189

// 实际embed缺失时保留零身份，随资源校验明确失败；不以旧shader或路径代替字节。
func DefaultBlightProfile(ground GroundProfile) BlightProfile {
	p := BlightProfile{Ground: ground, LODBiasBits: blightLODBiasBits, Implementation: BlightFragmentImplicitBiasV1}
	if b, err := shader("blight.frag"); err == nil {
		p.FragmentShaderSHA = AssetKey(sha256.Sum256(b))
	}
	return p
}

func validateBlightProfile(p BlightProfile) error {
	if err := validateGroundProfile(p.Ground); err != nil {
		return err
	}
	if p.FragmentShaderSHA == (AssetKey{}) || p != DefaultBlightProfile(p.Ground) {
		return fmt.Errorf("%w：荒芜bias/实施位置/实际shader身份", ErrConflict)
	}
	return nil
}

func BlightResourceKey(binding BlightTextureBinding, outcome BlightTextureOutcome, extended bool, profile BlightProfile) (blight.Key, error) {
	if err := validateBlightProfile(profile); err != nil {
		return blight.Key{}, err
	}
	if binding.Texture == (AssetKey{}) || binding.SourceKey == (LogicalSourceKey{}) ||
		(outcome != BlightOrdinary && outcome != BlightNativeNullFallback) ||
		outcome == BlightOrdinary && binding.NativeSamplerFlags != 0x0000000e ||
		outcome == BlightNativeNullFallback && binding.NativeSamplerFlags != 0x80ff0001 {
		return blight.Key{}, fmt.Errorf("%w：荒芜真实源/结果/完整flags", ErrInvalidInput)
	}
	var b bytes.Buffer
	b.WriteString("v3/blight-resource/v1\x00")
	b.Write(binding.Texture[:])
	b.Write(binding.SourceKey[:])
	waterWord(&b, binding.NativeSamplerFlags)
	waterWord(&b, uint32(outcome))
	if extended {
		waterWord(&b, 1)
	} else {
		waterWord(&b, 0)
	}
	waterWord(&b, uint32(profile.Ground.Target))
	waterWord(&b, uint32(profile.Ground.TextureQuality))
	waterWord(&b, profile.Ground.LegacyMaxDimension)
	waterWord(&b, uint32(profile.Ground.UVQualityCache))
	waterWord(&b, profile.LODBiasBits)
	waterWord(&b, uint32(profile.Implementation))
	b.Write(profile.FragmentShaderSHA[:])
	return blight.Key(sha256.Sum256(b.Bytes())), nil
}

func blightSampler(t TextureAsset) (rendering.TextureSamplerOptions, error) {
	o := rendering.TextureSamplerOptions{MinFilter: gpu_types.FilterLinear, MagFilter: gpu_types.FilterLinear}
	if t.ModelSampler || len(t.Levels) == 0 || t.NativeSamplerFlags != 0x0000000e && t.NativeSamplerFlags != 0x80ff0001 {
		return o, fmt.Errorf("%w：荒芜独立采样域/完整flags", ErrInvalidInput)
	}
	o.RepeatU, o.RepeatV = t.NativeSamplerFlags&4 != 0, t.NativeSamplerFlags&8 != 0
	for i, level := range t.Levels {
		pixels := uint64(level.Width) * uint64(level.Height)
		if level.Width == 0 || level.Height == 0 || pixels > ^uint64(0)/4 || pixels*4 != uint64(len(level.Pixels)) {
			return o, fmt.Errorf("%w：荒芜mip%d真实像素尺寸", ErrInvalidInput, i)
		}
		if i > 0 && (t.Levels[i-1].Width == 1 && t.Levels[i-1].Height == 1 || level.Width != max(1, t.Levels[i-1].Width/2) || level.Height != max(1, t.Levels[i-1].Height/2)) {
			return o, fmt.Errorf("%w：荒芜完整mip链不连续", ErrInvalidInput)
		}
	}
	if t.NativeSamplerFlags == 0x80ff0001 {
		if err := validateCliffStock(t, [4]byte{255, 0, 0, 128}); err != nil {
			return o, err
		}
	} else if last := t.Levels[len(t.Levels)-1]; last.Width != 1 || last.Height != 1 {
		return o, fmt.Errorf("%w：普通荒芜必须保完整实际mip链", ErrInvalidInput)
	}
	return o, nil
}

func blightPipelineSettings() rendering.ShaderPipelineDataCompiled {
	// 普通地表绕序/BackCull、LEQUAL和写深度；固定blend2保RGB与alpha同因子。
	return pipelineSettings(pipelineKey{terrain: true, blend: BlendAlpha})
}

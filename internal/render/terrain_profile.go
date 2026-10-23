package render

import (
	"fmt"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
)

func validateGroundProfile(p GroundProfile) error {
	if p.Target != GroundKKWEEditorD3D8 || p.TextureQuality > 2 || p.LegacyMaxDimension == 0 || p.LegacyMaxDimension > 512 || p.LegacyMaxDimension&(p.LegacyMaxDimension-1) != 0 || p.UVQualityCache > 1 {
		return fmt.Errorf("%w：普通地表兼容配置不受支持", ErrUnsupported)
	}
	return nil
}

func textureSampler(t TextureAsset) (rendering.TextureSamplerOptions, error) {
	o := rendering.TextureSamplerOptions{MinFilter: gpu_types.FilterLinear, MagFilter: gpu_types.FilterLinear, MipmapLinear: true, RepeatU: t.RepeatU, RepeatV: t.RepeatV}
	switch t.Sampling {
	case SamplingExistingModel:
	case SamplingNativeBlight:
		return blightSampler(t)
	case SamplingNativeCliff:
		if t.ModelSampler || len(t.Levels) == 0 {
			return o, fmt.Errorf("%w：崖坡必须使用独立原生静态采样域", ErrInvalidInput)
		}
		mode := t.NativeSamplerFlags & 3
		o.RepeatU, o.RepeatV = t.NativeSamplerFlags&4 != 0, t.NativeSamplerFlags&8 != 0
		o.MipmapLinear = mode == 3
		if mode == 0 {
			o.MinFilter, o.MagFilter = gpu_types.FilterNearest, gpu_types.FilterNearest
		}
		for i, level := range t.Levels {
			pixels := uint64(level.Width) * uint64(level.Height)
			if level.Width == 0 || level.Height == 0 || pixels > ^uint64(0)/4 || pixels*4 != uint64(len(level.Pixels)) {
				return o, fmt.Errorf("%w：崖坡mip%d真实像素尺寸", ErrInvalidInput, i)
			}
			if i > 0 && (level.Width != max(1, t.Levels[i-1].Width/2) || level.Height != max(1, t.Levels[i-1].Height/2)) {
				return o, fmt.Errorf("%w：崖坡完整mip链不连续", ErrInvalidInput)
			}
		}
	case SamplingNativeWater:
		if t.ModelSampler || (t.NativeSamplerFlags != 14 && t.NativeSamplerFlags != 1) || len(t.Levels) == 0 {
			return o, fmt.Errorf("%w：普通水实际槽采样合同", ErrInvalidInput)
		}
		o.RepeatU, o.RepeatV = t.NativeSamplerFlags&4 != 0, t.NativeSamplerFlags&8 != 0
		o.MipmapLinear = false
		for i, level := range t.Levels {
			pixels := uint64(level.Width) * uint64(level.Height)
			if level.Width == 0 || level.Height == 0 || pixels > ^uint64(0)/4 || pixels*4 != uint64(len(level.Pixels)) {
				return o, fmt.Errorf("%w：水mip%d尺寸与真实像素不符", ErrInvalidInput, i)
			}
			if i > 0 && (level.Width != max(1, t.Levels[i-1].Width/2) || level.Height != max(1, t.Levels[i-1].Height/2)) {
				return o, fmt.Errorf("%w：水完整mip链级序不符", ErrInvalidInput)
			}
		}
	case SamplingNativeGroundSingleLevel, SamplingNativeShade:
		if len(t.Levels) != 1 || t.RepeatU || t.RepeatV {
			return o, fmt.Errorf("%w：原生地表/shade只能提供一个已选原级和Clamp寻址", ErrInvalidInput)
		}
		// 单实传级使FW的MinLod/MaxLod均为0，不生成mip或进入可选采样表。
		o.MipmapLinear = false
	default:
		return o, fmt.Errorf("%w：未知纹理采样合同", ErrUnsupported)
	}
	return o, nil
}

// 原variation按18周期选格；16回左半cell15，17回左半cell0，其余选右半16格。
func nativeGroundCell(columns, variation int) int {
	if columns == 4 {
		if variation&1 != 0 {
			return 15
		}
		return 0
	}
	variation %= 18
	if variation < 16 {
		return (variation/4)*8 + 4 + variation%4
	}
	if variation == 16 {
		return 27
	}
	return 0
}

func nativeGroundUV(cell, columns, corner, quality int) [2]float32 {
	s := float32(uint32(64) >> uint32(quality))
	u := (1 + float32(corners[corner][0])*(s-2)) / s
	v := (1 + float32(1-corners[corner][1])*(s-2)) / s
	return [2]float32{(u + float32(cell%columns)) / float32(columns), (v + float32(cell/columns)) / 4}
}

package render

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/bits"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type nativeDescriptor [6]uint32

func (d nativeDescriptor) bytes() (out [24]byte) {
	for i, n := range d {
		binary.LittleEndian.PutUint32(out[4*i:], n)
	}
	return
}
func nativeBlend(filter uint32) uint32 {
	table := [7]uint32{0, 1, 2, 3, 3, 4, 5}
	if filter < uint32(len(table)) {
		return table[filter]
	}
	return 0
}
func layerDescriptor(layer mdx.ClassicLayer, texture uint32, opacity uint8) nativeDescriptor {
	blend := nativeBlend(layer.FilterMode)
	disable := uint32(0)
	if layer.Shading&0x10 != 0 {
		disable |= 16
	}
	if layer.Shading&0x20 != 0 {
		disable |= 2
	}
	if layer.Shading&0x40 != 0 {
		disable |= 4
	}
	if layer.Shading&0x80 != 0 {
		disable |= 8
	}
	if layer.FilterMode == 2 {
		disable |= 8
	}
	if layer.FilterMode >= 3 && layer.FilterMode <= 6 {
		disable |= 10
	}
	if opacity > 0 && opacity < 255 && blend < 2 {
		blend = 2
	}
	return nativeDescriptor{disable, 1, 0, texture, 0, blend}
}
func normalizedHint(scale [3]float32) bool {
	for _, s := range scale {
		if math.Abs(float64(s)-1) >= float64(math.Float32frombits(0x35800000)) {
			return true
		}
	}
	return false
}
func instancePacked(a ModelAppearance, lut [3]byte) uint32 {
	var rgb [3]uint32
	for i := range rgb {
		rgb[i] = uint32(a.DefinitionRGB[i]) * uint32(lut[i]) / 255
	}
	return rgb[2] | rgb[1]<<8 | rgb[0]<<16 | uint32(a.Opacity)<<24
}
func packedMaterial(geoa, instance uint32, layer uint8) uint32 {
	out := geoa & 0xff000000
	for shift := uint(0); shift < 24; shift += 8 {
		out |= (((geoa>>shift&255)*(instance>>shift&255) + 255) >> 8) << shift
	}
	return out&0xffffff | (((out>>24)*uint32(layer))/255)<<24
}

type classicLayerDraw struct {
	source     mdx.ClassicLayer
	descriptor nativeDescriptor
	packed     uint32
	texture    [2]AssetKey
	matrix     [2]mdx.ClassicMatrix48
	coord      [2]uint32
}

func matrixIdentity48() mdx.ClassicMatrix48 { return mdx.ClassicMatrix48{0: 1, 4: 1, 8: 1} }

func gameClassicMaterial(a ModelAsset) bool {
	return a.Definition != nil && a.Definition.Info().MaterialDomain == mdx.ClassicMaterialGameD3D9
}

func defaultClassicUV(a ModelAsset, layer mdx.ClassicLayer) bool {
	return gameClassicMaterial(a) && (layer.Shading&2 != 0 || layer.CoordID == math.MaxUint32)
}

// 每stage显式模拟原write/reset缓存，再将有效值冻结，不依赖GPU上个packet的状态。
type nativeTextureState struct {
	matrix   [2]mdx.ClassicMatrix48
	identity [2]bool
}

func (s *nativeTextureState) resolve(stage int, id int32, sample mdx.ClassicSample) (mdx.ClassicMatrix48, error) {
	if stage < 0 || stage > 1 {
		return mdx.ClassicMatrix48{}, ErrInvalidInput
	}
	if id < 0 {
		if !s.identity[stage] {
			s.matrix[stage] = matrixIdentity48()
			s.identity[stage] = true
		}
		return s.matrix[stage], nil
	}
	for _, m := range sample.TextureMatrices {
		if m.TextureAnimationID == uint32(id) {
			s.matrix[stage] = m.Matrix
			s.identity[stage] = false
			return m.Matrix, nil
		}
	}
	return mdx.ClassicMatrix48{}, fmt.Errorf("%w：TXAN %d没有本次样本", ErrInvalidInput, id)
}

func nativeLayerDraw(source *modelSourceGPU, layer mdx.ClassicLayer, sampled mdx.ClassicLayerSample, geoa uint32, object Object, lut [3]byte, tokens modelTokens, textureState *nativeTextureState, sample mdx.ClassicSample) (classicLayerDraw, error) {
	b, ok := source.textures[uint32(sampled.TextureID)]
	if !ok || sampled.TextureID < 0 {
		return classicLayerDraw{}, fmt.Errorf("%w：采样贴图未冷登记", ErrInvalidInput)
	}
	token, ok := tokens.textures[b.SourceKey]
	if !ok {
		return classicLayerDraw{}, fmt.Errorf("%w：贴图未依逻辑来源登记", ErrInvalidInput)
	}
	d := classicLayerDraw{source: layer, descriptor: layerDescriptor(layer, token, object.Appearance.Opacity), packed: packedMaterial(geoa, instancePacked(object.Appearance, lut), sampled.Visibility), texture: [2]AssetKey{b.Texture, b.Texture}, coord: [2]uint32{layer.CoordID, 0}}
	if gameClassicMaterial(source.asset) {
		// 快照只冻结候选；真实entry里的有效层才写stage，默认输入不解引用自身TXAN。
		d.matrix = [2]mdx.ClassicMatrix48{matrixIdentity48(), matrixIdentity48()}
		if defaultClassicUV(source.asset, layer) {
			d.coord[0] = math.MaxUint32
			return d, nil
		}
		var candidate nativeTextureState
		var err error
		d.matrix[0], err = candidate.resolve(0, sampled.TextureAnimationID, sample)
		return d, err
	}
	var err error
	d.matrix[0], err = textureState.resolve(0, sampled.TextureAnimationID, sample)
	if err != nil {
		return d, err
	}
	d.matrix[1], err = textureState.resolve(1, -1, sample)
	return d, err
}

func modelTextureOptions(t TextureAsset) ([]rendering.TextureMipRGBA, rendering.TextureSamplerOptions, error) {
	if !t.ModelSampler || t.NativeSamplerFlags > 63 || len(t.Levels) == 0 {
		return nil, rendering.TextureSamplerOptions{}, ErrInvalidInput
	}
	mode := t.NativeSamplerFlags & 3
	filter := gpu_types.FilterLinear
	if mode == 0 {
		filter = gpu_types.FilterNearest
	}
	o := rendering.TextureSamplerOptions{MinFilter: filter, MagFilter: filter, MipmapLinear: mode == 3, RepeatU: t.NativeSamplerFlags&4 != 0, RepeatV: t.NativeSamplerFlags&8 != 0}
	levels := t.Levels
	if mode <= 1 || t.NativeSamplerFlags&16 != 0 {
		levels = levels[:1]
	}
	return levels, o, nil
}

// 与 FW 冷登记校验相同，只检查实际选中的级；已验证的 BLP1 源仅检查描述符。
func validateModelTextureLevels(levels []rendering.TextureMipRGBA, options rendering.TextureSamplerOptions, encoded bool) error {
	if len(levels) == 0 {
		return errors.New("texture mip chain: no supplied levels")
	}
	for _, filter := range [2]gpu_types.Filter{options.MinFilter, options.MagFilter} {
		if filter != gpu_types.FilterNearest && filter != gpu_types.FilterLinear {
			return errors.New("texture mip chain: filter must be nearest or linear")
		}
	}
	w, h := levels[0].Width, levels[0].Height
	if w == 0 || h == 0 || w > uint32(1<<31-1) || h > uint32(1<<31-1) {
		return errors.New("texture mip chain: invalid base dimensions")
	}
	if len(levels) > bits.Len32(max(w, h)) {
		return errors.New("texture mip chain: too many levels for base dimensions")
	}
	maxBytes := uint64(^uintptr(0) >> 1)
	var total uint64
	for i, level := range levels {
		if level.Width != w || level.Height != h {
			return fmt.Errorf("texture mip chain: level %d dimensions are %dx%d, expected %dx%d", i, level.Width, level.Height, w, h)
		}
		n := uint64(w) * uint64(h) * 4
		if n > maxBytes || (!encoded && n != uint64(len(level.Pixels))) || total > maxBytes-n {
			return fmt.Errorf("texture mip chain: level %d RGBA byte length is invalid", i)
		}
		total += n
		w, h = max(w/2, 1), max(h/2, 1)
	}
	return nil
}

// 原始 BLP1 已在导入时完整验证；按采样设置只解码本次登记会使用的级。
func decodeModelBLP1Levels(asset TextureAsset, levels []rendering.TextureMipRGBA) ([]rendering.TextureMipRGBA, error) {
	if asset.modelBLP1 == nil {
		return levels, nil
	}
	decoded := make([]rendering.TextureMipRGBA, len(levels))
	for i, level := range levels {
		image, err := blp.DecodeNativeMip(asset.modelBLP1.encoded, int(asset.modelBLP1.sourceMip)+i)
		if err != nil {
			return nil, fmt.Errorf("模型 BLP1 第 %d 级解码：%w", i, err)
		}
		decoded[i] = level
		decoded[i].Pixels = image.Pix
	}
	return decoded, nil
}

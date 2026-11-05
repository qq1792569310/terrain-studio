package sceneimport

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"path"
	"strings"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/texture"
	"unsafe"
)

func (i *importer) texture(name string, flags uint32) (render.AssetKey, error) {
	name = strings.ReplaceAll(strings.TrimSpace(name), `\`, "/")
	cacheKey := fmt.Sprintf("%s/%d", strings.ToLower(name), flags)
	if key, ok := i.textureCache[cacheKey]; ok {
		return key, nil
	}
	candidates := []string{name}
	if path.Ext(name) == "" {
		candidates = []string{name + ".tga", name + ".blp"}
	}
	var data []byte
	var err error
	actual := ""
	for _, candidate := range candidates {
		data, err = i.read(candidate)
		if err == nil {
			actual = candidate
			break
		}
		if !errors.Is(err, ErrMissing) {
			return render.AssetKey{}, err
		}
	}
	if actual == "" {
		return render.AssetKey{}, err
	}
	levels, err := textureLevels(actual, data)
	if err != nil {
		return render.AssetKey{}, fmt.Errorf("贴图%s：%w", actual, err)
	}
	key := textureIdentity(levels, flags)
	i.textures[key] = render.TextureAsset{Key: key, RepeatU: flags&1 != 0, RepeatV: flags&2 != 0, Levels: levels}
	i.textureCache[cacheKey] = key
	return key, nil
}

// textureContentError标明源纹理正文、头或级表本身不可解；预算、上下文与来源错误不包此类型。
type textureContentError struct{ error }

func (e textureContentError) Unwrap() error { return e.error }

// 只预判经济资格；异常仍交原逐级路径按原信用与正文顺序处理。
func economicModelJPEG(name string, data []byte) bool {
	if !strings.EqualFold(path.Ext(name), ".blp") {
		return false
	}
	info, err := blp.Probe(data)
	if err != nil || info.Version != 1 || info.Kind != blp.KindJPEG {
		return false
	}
	w, h := info.Width, info.Height
	var rgbaBytes uint64
	for level := 0; level < info.MipCount; level++ {
		rgbaBytes += uint64(w) * uint64(h) * 4
		if w == 1 && h == 1 {
			break
		}
		w, h = max(1, w/2), max(1, h/2)
	}
	return uint64(len(data)) < rgbaBytes
}

// 原BLP的连续有效mip逐层保留；缺失尾部合法，空洞/半声明/坏正文仍拒绝。
// 原7BEA60按头宽高折半到1×1计逻辑级数，之后的表项从不读取，这里同样不解码不校验。
func textureLevels(name string, data []byte, stages ...*modelPreparationStage) ([]rendering.TextureMipRGBA, error) {
	return textureLevelsWithJPEGValidation(name, data, false, stages...)
}

// 验证模式只由classicTexture的经济JPEG资格启用，其它入口仍完整物化像素。
func textureLevelsWithJPEGValidation(name string, data []byte, validateJPEG bool, stages ...*modelPreparationStage) ([]rendering.TextureMipRGBA, error) {
	if len(stages) > 1 {
		return nil, errors.New("纹理解码只能有一个候选信用")
	}
	var stage *modelPreparationStage
	if len(stages) == 1 {
		stage = stages[0]
	}
	var memo *rebuildMemo
	if stage != nil && stage.bank != nil {
		memo = stage.bank.memo
	}
	var sum [32]byte
	summed := false
	decode := func(level int, native bool) (rendering.TextureMipRGBA, uint64, error) {
		if validateJPEG {
			run := func() (int, int, error) {
				w, h, err := memo.validateJPEGMip(data, level, &sum, &summed)
				if err != nil {
					return 0, 0, textureContentError{err}
				}
				return w, h, nil
			}
			var w, h int
			var err error
			if stage == nil {
				w, h, err = run()
			} else {
				w, h, err = stage.validateJPEGLevel(name, data, level, run)
			}
			if err != nil {
				return rendering.TextureMipRGBA{}, 0, err
			}
			return rendering.TextureMipRGBA{Width: uint32(w), Height: uint32(h)}, uint64(w) * uint64(h) * 4, nil
		}
		run := func() (*blp.Image, error) {
			var image *blp.Image
			var err error
			if native {
				image, err = blp.DecodeNativeMip(data, level)
			} else {
				image, err = texture.Decode(name, data)
			}
			if err != nil {
				return nil, textureContentError{err}
			}
			return image, nil
		}
		quoteLevel := level
		if !native {
			quoteLevel = -1
		}
		var image *blp.Image
		var err error
		if stage == nil {
			image, err = run()
		} else {
			image, err = stage.textureLevel(name, data, quoteLevel, run)
		}
		if err != nil {
			return rendering.TextureMipRGBA{}, 0, err
		}
		return rendering.TextureMipRGBA{Width: uint32(image.Width), Height: uint32(image.Height), Pixels: image.Pix}, uint64(len(image.Pix)), nil
	}
	if stage != nil {
		if err := stage.add(16*uint64(unsafe.Sizeof(rendering.TextureMipRGBA{})) + 256); err != nil {
			return nil, err
		}
	}
	// 明确BLP1的原生首级已包含普通解码，无需重复解码。
	nativeFirst := len(data) >= 4 && string(data[:4]) == "BLP1" && strings.EqualFold(path.Ext(name), ".blp")
	first, firstBytes, err := decode(0, nativeFirst)
	if err != nil {
		return nil, err
	}
	if !nativeFirst && len(data) >= 4 && string(data[:4]) == "BLP1" {
		previous := first
		first, firstBytes, err = decode(0, true)
		if err != nil {
			return nil, err
		}
		if stage != nil {
			stage.release(uint64(cap(previous.Pixels)))
		}
	}
	levels := []rendering.TextureMipRGBA{first}
	if !strings.EqualFold(path.Ext(name), ".blp") && path.Ext(name) != "" {
		return levels, nil
	}
	if len(data) < 156 || string(data[:4]) != "BLP1" {
		return nil, textureContentError{errors.New("普通纹理仅支持BLP1原mip")}
	}
	missing := false
	total := firstBytes
	width, height := int(first.Width), int(first.Height)
	// 真实地图常在1×1之后另写重复/垃圾表项（buildings2.blp、Gargoyle.blp），原生不读；
	// 级数到1×1为止，缺席的级仍照常折半，保持与原逻辑级号一致。
	for level := 1; level < 16 && (width > 1 || height > 1); level++ {
		width, height = max(1, width/2), max(1, height/2)
		offset, size := binary.LittleEndian.Uint32(data[28+level*4:]), binary.LittleEndian.Uint32(data[92+level*4:])
		if offset == 0 && size == 0 {
			missing = true
			continue
		}
		if missing || offset == 0 || size == 0 {
			return nil, textureContentError{fmt.Errorf("BLP mip %d缺失后再现或偏移长度不成对", level)}
		}
		want := uint64(width) * uint64(height) * 4
		if total+want > 128<<20 {
			return nil, errors.New("普通纹理mip总正文超过128MiB")
		}
		image, logicalBytes, err := decode(level, true)
		if err != nil {
			return nil, err
		}
		if image.Width != uint32(width) || image.Height != uint32(height) || logicalBytes != want {
			return nil, textureContentError{fmt.Errorf("BLP mip %d尺寸或正文不符", level)}
		}
		levels = append(levels, image)
		total += want
	}
	return levels, nil
}

func textureIdentity(levels []rendering.TextureMipRGBA, flags uint32) render.AssetKey {
	h := sha256.New()
	binary.Write(h, binary.LittleEndian, flags&3)
	binary.Write(h, binary.LittleEndian, uint32(len(levels)))
	for _, level := range levels {
		binary.Write(h, binary.LittleEndian, level.Width)
		binary.Write(h, binary.LittleEndian, level.Height)
		h.Write(level.Pixels)
	}
	var key render.AssetKey
	copy(key[:], h.Sum(nil))
	return key
}

func modelBasename(name string) string {
	ext := path.Ext(name)
	if strings.EqualFold(ext, ".mdx") || strings.EqualFold(ext, ".mdl") {
		return name[:len(name)-len(ext)]
	}
	return name
}

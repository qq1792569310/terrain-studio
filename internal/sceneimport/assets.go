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

// 原BLP的连续有效mip逐层保留；缺失尾部合法，空洞/半声明/坏正文仍拒绝。
func textureLevels(name string, data []byte, stages ...*modelPreparationStage) ([]rendering.TextureMipRGBA, error) {
	if len(stages) > 1 {
		return nil, errors.New("纹理解码只能有一个候选信用")
	}
	var stage *modelPreparationStage
	if len(stages) == 1 {
		stage = stages[0]
	}
	decode := func(level int, native bool) (*blp.Image, error) {
		run := func() (*blp.Image, error) {
			if native {
				return blp.DecodeNativeMip(data, level)
			}
			return texture.Decode(name, data)
		}
		if stage == nil {
			return run()
		}
		quoteLevel := level
		if !native {
			quoteLevel = -1
		}
		return stage.textureLevel(name, data, quoteLevel, run)
	}
	if stage != nil {
		if err := stage.add(16*uint64(unsafe.Sizeof(rendering.TextureMipRGBA{})) + 256); err != nil {
			return nil, err
		}
	}
	first, err := decode(0, false)
	if err != nil {
		return nil, err
	}
	if len(data) >= 4 && string(data[:4]) == "BLP1" {
		previous := first
		first, err = decode(0, true)
		if err != nil {
			return nil, err
		}
		if stage != nil {
			stage.release(uint64(cap(previous.Pix)))
		}
	}
	levels := []rendering.TextureMipRGBA{{Width: uint32(first.Width), Height: uint32(first.Height), Pixels: first.Pix}}
	if !strings.EqualFold(path.Ext(name), ".blp") && path.Ext(name) != "" {
		return levels, nil
	}
	if len(data) < 156 || string(data[:4]) != "BLP1" {
		return nil, errors.New("普通纹理仅支持BLP1原mip")
	}
	missing := false
	total := uint64(len(first.Pix))
	width, height := first.Width, first.Height
	for level := 1; level < 16; level++ {
		offset, size := binary.LittleEndian.Uint32(data[28+level*4:]), binary.LittleEndian.Uint32(data[92+level*4:])
		if offset == 0 && size == 0 {
			missing = true
			continue
		}
		if missing || offset == 0 || size == 0 {
			return nil, fmt.Errorf("BLP mip %d缺失后再现或偏移长度不成对", level)
		}
		terminalTail := width == 1 && height == 1
		width, height = max(1, width/2), max(1, height/2)
		want := uint64(width) * uint64(height) * 4
		if total+want > 128<<20 {
			return nil, errors.New("普通纹理mip总正文超过128MiB")
		}
		image, err := decode(level, true)
		if err != nil {
			return nil, err
		}
		if image.Width != width || image.Height != height || uint64(len(image.Pix)) != want {
			return nil, fmt.Errorf("BLP mip %d尺寸或正文不符", level)
		}
		// BLP固定表可以重复声明1×1；真实地图覆盖也存在独立正文副本。
		// 仍完整解码校验这些尾项，但GPU级数止于首个1×1，不能上传冗余级
		// 或用尾项覆盖有效终级。渲染身份只包含实际可采样的层。
		if terminalTail {
			if stage != nil {
				stage.release(uint64(cap(image.Pix)))
			}
			continue
		}
		levels = append(levels, rendering.TextureMipRGBA{Width: uint32(width), Height: uint32(height), Pixels: image.Pix})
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

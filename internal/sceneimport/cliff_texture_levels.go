package sceneimport

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"path"
	"strings"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/texture"
)

type CliffMipSource struct {
	Level                    uint32
	Kind, Path, SourceSHA256 string
	Width, Height            uint32
}

// caller在任何解码前预留完整级目录；像素由逐级真实尺寸单独预留，坏尾级仍检查。
func cliffLevelDirectoryBytes(name string, raw []byte, ground bool) (uint64, error) {
	count := uint64(1)
	if strings.EqualFold(path.Ext(name), ".blp") {
		count = 16
	} else if !ground {
		w, h, e := waterTGAHeader(name, raw)
		if e != nil {
			return 0, e
		}
		for w > 1 || h > 1 {
			count++
			w, h = max(uint64(1), w/2), max(uint64(1), h/2)
		}
	}
	stride, e := cliffAdd(160, uint64(len(name))+64)
	if e != nil {
		return 0, e
	}
	return cliffArrayBytes(count, stride)
}
func (b *cliffBudget) rgba(stage, name string, level uint32, w, h uint64) (uint64, error) {
	n, e := waterRGBABytes(w, h)
	if e != nil {
		return 0, e
	}
	return n, b.reserve(stage, fmt.Sprintf("%s mip%d", name, level), n)
}
func (i *importer) cliffDecodeTGA(name string, raw []byte, level uint32, stage string, b *cliffBudget, wantW, wantH uint64) (*blp.Image, error) {
	w, h, e := waterTGAHeader(name, raw)
	if e != nil {
		return nil, e
	}
	if wantW != 0 && (w != wantW || h != wantH) {
		return nil, fmt.Errorf("外挂%s尺寸%d×%d，应%d×%d", name, w, h, wantW, wantH)
	}
	n, e := b.rgba(stage, name, level, w, h)
	if e != nil {
		return nil, e
	}
	input := raw
	if raw[16] == 24 && raw[17]&15 == 8 {
		if e = b.reserve("tga-derived-input", name, uint64(len(raw))); e != nil {
			return nil, e
		}
		input = bytes.Clone(raw)
		input[17] &= 0xf0
		defer b.refund(uint64(len(raw)))
	}
	b.step(stage)
	image, e := texture.Decode(name, input)
	if e != nil {
		return nil, e
	}
	if uint64(image.Width) != w || uint64(image.Height) != h || uint64(len(image.Pix)) != n {
		return nil, errors.New("TGA实际正文与声明不符")
	}
	return image, nil
}
func (i *importer) cliffTextureLevels(name string, raw []byte, b *cliffBudget, ground bool) ([]rendering.TextureMipRGBA, []CliffMipSource, error) {
	if strings.EqualFold(path.Ext(name), ".blp") {
		return i.cliffBLPMips(name, raw, b, false)
	}
	first, e := i.cliffDecodeTGA(name, raw, 0, "base-decode", b, 0, 0)
	if e != nil {
		return nil, nil, e
	}
	levels := []rendering.TextureMipRGBA{{Width: uint32(first.Width), Height: uint32(first.Height), Pixels: first.Pix}}
	sources := []CliffMipSource{{Level: 0, Kind: "original", Path: name, SourceSHA256: i.source(name).SHA256, Width: uint32(first.Width), Height: uint32(first.Height)}}
	if ground {
		return levels, sources, nil
	}
	last, lastPath, lastSHA, external := first, name, i.source(name).SHA256, true
	for level, w, h := uint32(1), max(1, first.Width/2), max(1, first.Height/2); levels[len(levels)-1].Width > 1 || levels[len(levels)-1].Height > 1; level, w, h = level+1, max(1, w/2), max(1, h/2) {
		if i.ctx != nil {
			if e = i.ctx.Err(); e != nil {
				return nil, nil, e
			}
		}
		var image *blp.Image
		s := CliffMipSource{Level: level, Kind: "V2-generated", Path: lastPath, SourceSHA256: lastSHA, Width: uint32(w), Height: uint32(h)}
		if external {
			candidate := fmt.Sprintf("%s_mip%d.tga", name[:len(name)-4], level)
			data, inputHeld, err := i.cliffTextureBudgetRead(candidate, b)
			if errors.Is(err, ErrMissing) {
				external = false
			} else if err != nil {
				return nil, nil, cliffFailure("external-read", candidate, "", waterFailedReadSource(candidate, err), nil, err)
			} else {
				image, e = i.cliffDecodeTGA(candidate, data, level, "external-decode", b, uint64(w), uint64(h))
				b.refund(inputHeld)
				if e != nil {
					return nil, nil, cliffFailure("external-decode", candidate, candidate, i.source(candidate), nil, e)
				}
				last, lastPath, lastSHA = image, candidate, i.source(candidate).SHA256
				s.Kind, s.Path, s.SourceSHA256 = "external", lastPath, lastSHA
			}
		}
		if image == nil {
			if _, e = b.rgba("generated-mip", lastPath, level, uint64(w), uint64(h)); e != nil {
				return nil, nil, e
			}
			b.step("generated-mip")
			image, e = waterGeneratedTGAMip(last, w, h)
			if e != nil {
				return nil, nil, e
			}
		}
		levels = append(levels, rendering.TextureMipRGBA{Width: uint32(w), Height: uint32(h), Pixels: image.Pix})
		sources = append(sources, s)
	}
	return levels, sources, nil
}

// replay只用于同正文此前已完整解码成功的地表：预算报价、预留与退款照原序执行，只省解码，各级不带像素。
func (i *importer) cliffBLPMips(name string, raw []byte, b *cliffBudget, replay bool) ([]rendering.TextureMipRGBA, []CliffMipSource, error) {
	if e := waterTextureProbe(name, raw); e != nil {
		return nil, nil, e
	}
	w, h := binary.LittleEndian.Uint32(raw[12:]), binary.LittleEndian.Uint32(raw[16:])
	start := 0
	for w > 512 || h > 512 {
		w, h = max(uint32(1), w/2), max(uint32(1), h/2)
		start++
	}
	if start >= 16 || (start != 0 && binary.LittleEndian.Uint32(raw[24:]) == 0) {
		return nil, nil, errors.New("BLP没有设备所需原级")
	}
	var levels []rendering.TextureMipRGBA
	var sources []CliffMipSource
	missing := false
	for sourceLevel := start; sourceLevel < 16; sourceLevel++ {
		if i.ctx != nil {
			if e := i.ctx.Err(); e != nil {
				return nil, nil, e
			}
		}
		off, size := binary.LittleEndian.Uint32(raw[28+sourceLevel*4:]), binary.LittleEndian.Uint32(raw[92+sourceLevel*4:])
		if sourceLevel > start && off == 0 && size == 0 {
			missing = true
			continue
		}
		if missing || off == 0 || size == 0 {
			return nil, nil, fmt.Errorf("BLP原mip%d空洞/半声明", sourceLevel)
		}
		terminal := sourceLevel > start && w == 1 && h == 1
		if sourceLevel > start {
			w, h = max(uint32(1), w/2), max(uint32(1), h/2)
		}
		n, e := b.rgba("blp-decode", name, uint32(sourceLevel), uint64(w), uint64(h))
		if e != nil {
			return nil, nil, e
		}
		b.step("blp-decode")
		image := &blp.Image{}
		if !replay {
			image, e = blp.DecodeNativeMip(raw, sourceLevel)
			if e != nil {
				return nil, nil, e
			}
			if uint32(image.Width) != w || uint32(image.Height) != h || uint64(len(image.Pix)) != n {
				return nil, nil, fmt.Errorf("BLP原mip%d实际正文不符", sourceLevel)
			}
		}
		if terminal {
			b.refund(n)
			continue
		}
		levels = append(levels, rendering.TextureMipRGBA{Width: w, Height: h, Pixels: image.Pix})
		sources = append(sources, CliffMipSource{Level: uint32(sourceLevel), Kind: "original", Path: name, SourceSHA256: i.source(name).SHA256, Width: w, Height: h})
		if binary.LittleEndian.Uint32(raw[24:]) == 0 {
			break
		}
	}
	return levels, sources, nil
}

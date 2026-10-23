package sceneimport

import (
	"encoding/binary"
	"errors"
	"fmt"
	"path"
	"strings"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blp"
)

type blightConstructor struct {
	name                          string
	first                         *blp.Image
	level                         uint32
	originalWidth, originalHeight uint32
}

type blightLevelError struct {
	stage  string
	source ResourceSource
	cause  error
}

func (e *blightLevelError) Error() string {
	return fmt.Sprintf("荒芜%s %s 来源%s SHA=%s：%v", e.stage, e.source.Path, e.source.Source, e.source.SHA256, e.cause)
}
func (e *blightLevelError) Unwrap() error { return e.cause }

// 初始容器和实际首待用基级eager构造成功即锁源；不重复解码该级。
func (i *importer) blightInitial(name string, raw []byte, b *cliffBudget, p render.GroundProfile) (blightConstructor, error) {
	c := blightConstructor{name: name}
	if p.Target != render.GroundKKWEEditorD3D8 || p.TextureQuality > 2 || p.LegacyMaxDimension == 0 {
		return c, fmt.Errorf("%w：荒芜质量输入", errBlightSourceIdentity)
	}
	if e := waterTextureProbe(name, raw); e != nil {
		return c, e
	}
	directory, e := cliffLevelDirectoryBytes(name, raw, false)
	if e != nil {
		return c, e
	}
	if e = b.reserve("blight-mip-directory", name, directory); e != nil {
		return c, e
	}
	if strings.EqualFold(path.Ext(name), ".tga") {
		if p.TextureQuality != 2 {
			return c, fmt.Errorf("%w：TGA只开放已闭质量2", errBlightSourceIdentity)
		}
		c.originalWidth, c.originalHeight = uint32(binary.LittleEndian.Uint16(raw[12:])), uint32(binary.LittleEndian.Uint16(raw[14:]))
		c.first, e = i.cliffDecodeTGA(name, raw, 0, "blight-initial-decode", b, 0, 0)
		return c, e
	}
	c.originalWidth, c.originalHeight = binary.LittleEndian.Uint32(raw[12:]), binary.LittleEndian.Uint32(raw[16:])
	w, h := c.originalWidth, c.originalHeight
	for w > p.LegacyMaxDimension || h > p.LegacyMaxDimension {
		c.level++
		w, h = max(uint32(1), w/2), max(uint32(1), h/2)
	}
	if p.TextureQuality == 0 && c.level+1 < 16 && binary.LittleEndian.Uint32(raw[28+(c.level+1)*4:]) != 0 {
		c.level++
		w, h = max(uint32(1), w/2), max(uint32(1), h/2)
	}
	if c.level >= 16 || c.level > 0 && binary.LittleEndian.Uint32(raw[24:]) == 0 {
		return c, errors.New("BLP缺少设备所需原级")
	}
	if _, e = waterRGBABytes(uint64(w), uint64(h)); e != nil {
		return c, fmt.Errorf("%w：声明算术：%w", errBlightSourceIdentity, e)
	}
	n, e := b.rgba("blight-initial-decode", name, c.level, uint64(w), uint64(h))
	if e != nil {
		return c, e
	}
	b.step("blight-initial-decode")
	c.first, e = blp.DecodeNativeMip(raw, int(c.level))
	if e == nil && (uint32(c.first.Width) != w || uint32(c.first.Height) != h || uint64(len(c.first.Pix)) != n) {
		e = errors.New("BLP初始级实际正文与声明不符")
	}
	return c, e
}

func (i *importer) blightCompleteLevels(c blightConstructor, raw []byte, b *cliffBudget) ([]rendering.TextureMipRGBA, []CliffMipSource, error) {
	levels := []rendering.TextureMipRGBA{{Width: uint32(c.first.Width), Height: uint32(c.first.Height), Pixels: c.first.Pix}}
	sources := []CliffMipSource{{Level: c.level, Kind: "original", Path: c.name, SourceSHA256: i.source(c.name).SHA256, Width: uint32(c.first.Width), Height: uint32(c.first.Height)}}
	if strings.EqualFold(path.Ext(c.name), ".blp") {
		if binary.LittleEndian.Uint32(raw[24:]) == 0 {
			if c.first.Width != 1 || c.first.Height != 1 {
				return nil, nil, errors.New("锁源BLP没有完整到1×1的原mip链")
			}
			return levels, sources, nil
		}
		w, h := uint32(c.first.Width), uint32(c.first.Height)
		missing := false
		for level := c.level + 1; level < 16; level++ {
			if i.ctx != nil {
				if e := i.ctx.Err(); e != nil {
					return nil, nil, e
				}
			}
			off, size := binary.LittleEndian.Uint32(raw[28+level*4:]), binary.LittleEndian.Uint32(raw[92+level*4:])
			if off == 0 && size == 0 {
				missing = true
				continue
			}
			if missing || off == 0 || size == 0 {
				return nil, nil, fmt.Errorf("BLP锁源后原mip%d空洞/半声明", level)
			}
			terminal := w == 1 && h == 1
			w, h = max(uint32(1), w/2), max(uint32(1), h/2)
			n, e := b.rgba("blight-selected-blp", c.name, level, uint64(w), uint64(h))
			if e != nil {
				return nil, nil, e
			}
			b.step("blight-selected-blp")
			image, e := blp.DecodeNativeMip(raw, int(level))
			if e != nil {
				return nil, nil, e
			}
			if uint32(image.Width) != w || uint32(image.Height) != h || uint64(len(image.Pix)) != n {
				return nil, nil, fmt.Errorf("BLP锁源后mip%d正文不符", level)
			}
			if terminal {
				b.refund(n)
				continue
			}
			levels = append(levels, rendering.TextureMipRGBA{Width: w, Height: h, Pixels: image.Pix})
			sources = append(sources, CliffMipSource{Level: level, Kind: "original", Path: c.name, SourceSHA256: i.source(c.name).SHA256, Width: w, Height: h})
		}
		if levels[len(levels)-1].Width != 1 || levels[len(levels)-1].Height != 1 {
			return nil, nil, errors.New("锁源BLP原mip链未到1×1")
		}
		return levels, sources, nil
	}
	last, lastPath, lastSHA, external := c.first, c.name, i.source(c.name).SHA256, true
	for level, w, h := uint32(1), max(1, c.first.Width/2), max(1, c.first.Height/2); levels[len(levels)-1].Width > 1 || levels[len(levels)-1].Height > 1; level, w, h = level+1, max(1, w/2), max(1, h/2) {
		if i.ctx != nil {
			if e := i.ctx.Err(); e != nil {
				return nil, nil, e
			}
		}
		var image *blp.Image
		s := CliffMipSource{Level: level, Kind: "V2-generated", Path: lastPath, SourceSHA256: lastSHA, Width: uint32(w), Height: uint32(h)}
		if external {
			candidate := fmt.Sprintf("%s_mip%d.tga", c.name[:len(c.name)-4], level)
			data, source, e := i.blightRead(candidate)
			if errors.Is(e, ErrMissing) {
				external = false
			} else if e != nil {
				return nil, nil, &blightLevelError{"external-read", source, e}
			} else {
				image, e = i.cliffDecodeTGA(candidate, data, level, "blight-selected-external", b, uint64(w), uint64(h))
				if e != nil {
					return nil, nil, &blightLevelError{"external-decode", source, e}
				}
				last, lastPath, lastSHA = image, candidate, i.source(candidate).SHA256
				s.Kind, s.Path, s.SourceSHA256 = "external", lastPath, lastSHA
			}
		}
		if image == nil {
			if _, e := b.rgba("blight-generated-mip", lastPath, level, uint64(w), uint64(h)); e != nil {
				return nil, nil, e
			}
			b.step("blight-generated-mip")
			var e error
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

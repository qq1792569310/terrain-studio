package sceneimport

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"path"
	"strings"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/texture"
)

// V2 model_texture_source.go的明确导入补充：24bpp误标alpha8只改派生输入。
func waterTGAInput(raw []byte) []byte {
	if len(raw) >= 18 && raw[16] == 24 && raw[17]&15 == 8 {
		copy := bytes.Clone(raw)
		copy[17] &= 0xf0
		return copy
	}
	return raw
}
func (i *importer) waterTextureLevels(name string, raw []byte) ([]rendering.TextureMipRGBA, []WaterMipSource, error) {
	return i.waterTextureLevelsBudget(name, raw, &waterDecodeBudget{remaining: waterColdBudget})
}

func (i *importer) waterMipFailure(name, stage string, err error) error {
	resource := i.source(name)
	if resource.Path == "" {
		resource.Path = name
	}
	var capacity *WaterBudgetError
	if errors.As(err, &capacity) {
		stage = "budget-preflight"
	}
	return waterColdFailure(stage, resource, nil, err)
}

func waterTGAHeader(name string, raw []byte) (uint64, uint64, error) {
	if err := waterTextureProbe(name, raw); err != nil {
		return 0, 0, err
	}
	return uint64(binary.LittleEndian.Uint16(raw[12:])), uint64(binary.LittleEndian.Uint16(raw[14:])), nil
}

// 只预留实际待解码级；坏外挂仍返回失败，不因预算或可生成而换来源。
func (i *importer) waterDecodeTGA(name string, raw []byte, level uint32, stage string, budget *waterDecodeBudget, wantWidth, wantHeight uint64) (*blp.Image, error) {
	width, height, err := waterTGAHeader(name, raw)
	if err != nil {
		return nil, i.waterMipFailure(name, stage, err)
	}
	if wantWidth != 0 && (width != wantWidth || height != wantHeight) {
		return nil, i.waterMipFailure(name, stage, fmt.Errorf("水外挂mip%s尺寸%d×%d，应为%d×%d", name, width, height, wantWidth, wantHeight))
	}
	bytes, err := budget.reserveRGBA(stage, name, level, width, height)
	if err != nil {
		return nil, i.waterMipFailure(name, stage, err)
	}
	image, err := texture.Decode(name, waterTGAInput(raw))
	if err != nil {
		return nil, i.waterMipFailure(name, stage, err)
	}
	if uint64(image.Width) != width || uint64(image.Height) != height || uint64(len(image.Pix)) != bytes {
		return nil, i.waterMipFailure(name, stage, errors.New("水TGA实际正文与预留尺寸不符"))
	}
	return image, nil
}

func (i *importer) waterGeneratedLevel(source *blp.Image, name string, level uint32, width, height int, budget *waterDecodeBudget) (*blp.Image, error) {
	if _, err := budget.reserveRGBA("generated-mip", name, level, uint64(width), uint64(height)); err != nil {
		return nil, i.waterMipFailure(name, "generated-mip", err)
	}
	image, err := waterGeneratedTGAMip(source, width, height)
	if err != nil {
		return nil, i.waterMipFailure(name, "generated-mip", err)
	}
	return image, nil
}

func (i *importer) waterTextureLevelsBudget(name string, raw []byte, budget *waterDecodeBudget) ([]rendering.TextureMipRGBA, []WaterMipSource, error) {
	if strings.EqualFold(path.Ext(name), ".blp") {
		return i.waterBLPMips(name, raw, budget)
	}
	first, err := i.waterDecodeTGA(name, raw, 0, "base-decode", budget, 0, 0)
	if err != nil {
		return nil, nil, err
	}
	levels := []rendering.TextureMipRGBA{{Width: uint32(first.Width), Height: uint32(first.Height), Pixels: first.Pix}}
	sources := []WaterMipSource{{Level: 0, Kind: "original", Path: name, SourceSHA256: i.source(name).SHA256, Width: uint32(first.Width), Height: uint32(first.Height)}}
	last := first
	external := true
	lastPath, lastSHA := name, i.source(name).SHA256
	for level, width, height := uint32(1), max(1, first.Width/2), max(1, first.Height/2); levels[len(levels)-1].Width > 1 || levels[len(levels)-1].Height > 1; level, width, height = level+1, max(1, width/2), max(1, height/2) {
		if err = i.ctx.Err(); err != nil {
			return nil, nil, err
		}
		var current *blp.Image
		source := WaterMipSource{Level: level, Kind: "V2-generated", Path: lastPath, SourceSHA256: lastSHA, Width: uint32(width), Height: uint32(height)}
		if external {
			sidecar := fmt.Sprintf("%s_mip%d.tga", name[:len(name)-4], level)
			data, e := i.read(sidecar)
			if errors.Is(e, ErrMissing) {
				external = false
			} else if e != nil {
				return nil, nil, waterColdFailure("external-read", waterFailedReadSource(sidecar, e), nil, e)
			} else {
				current, e = i.waterDecodeTGA(sidecar, data, level, "external-decode", budget, uint64(width), uint64(height))
				if e != nil {
					return nil, nil, e
				}
				last = current
				lastPath, lastSHA = sidecar, i.source(sidecar).SHA256
				source.Kind = "external"
				source.Path = sidecar
				source.SourceSHA256 = lastSHA
			}
		}
		if current == nil {
			current, err = i.waterGeneratedLevel(last, lastPath, level, width, height, budget)
			if err != nil {
				return nil, nil, err
			}
		}
		levels = append(levels, rendering.TextureMipRGBA{Width: uint32(width), Height: uint32(height), Pixels: current.Pix})
		sources = append(sources, source)
	}
	return levels, sources, nil
}
func (i *importer) waterBLPMips(name string, raw []byte, budget *waterDecodeBudget) ([]rendering.TextureMipRGBA, []WaterMipSource, error) {
	if len(raw) < 156 || string(raw[:4]) != "BLP1" {
		return nil, nil, errors.New("水BLP1头无效")
	}
	width, height := binary.LittleEndian.Uint32(raw[12:]), binary.LittleEndian.Uint32(raw[16:])
	start := 0
	for width > 512 || height > 512 {
		width, height = max(uint32(1), width/2), max(uint32(1), height/2)
		start++
	}
	if start >= 16 {
		return nil, nil, errors.New("水BLP固定16槽没有设备要求的源级")
	}
	if binary.LittleEndian.Uint32(raw[24:]) == 0 && start != 0 {
		return nil, nil, errors.New("水BLP无mip却需要设备折叠")
	}
	view := bytes.Clone(raw)
	binary.LittleEndian.PutUint32(view[12:], width)
	binary.LittleEndian.PutUint32(view[16:], height)
	for n := 0; n < 16; n++ {
		var offset, size uint32
		if n+start < 16 && (binary.LittleEndian.Uint32(raw[24:]) != 0 || n == 0) {
			offset = binary.LittleEndian.Uint32(raw[28+(n+start)*4:])
			size = binary.LittleEndian.Uint32(raw[92+(n+start)*4:])
		}
		binary.LittleEndian.PutUint32(view[28+n*4:], offset)
		binary.LittleEndian.PutUint32(view[92+n*4:], size)
	}
	var levels []rendering.TextureMipRGBA
	var sources []WaterMipSource
	missing := false
	for level := 0; level < 16; level++ {
		if err := i.ctx.Err(); err != nil {
			return nil, nil, err
		}
		offset, size := binary.LittleEndian.Uint32(view[28+level*4:]), binary.LittleEndian.Uint32(view[92+level*4:])
		if level != 0 && offset == 0 && size == 0 {
			missing = true
			continue
		}
		if missing || offset == 0 || size == 0 {
			return nil, nil, i.waterMipFailure(name, "blp-decode", fmt.Errorf("BLP mip%d缺失后再现或偏移长度不成对", start+level))
		}
		terminalTail := level != 0 && width == 1 && height == 1
		if level != 0 {
			width, height = max(uint32(1), width/2), max(uint32(1), height/2)
		}
		bytes, err := budget.reserveRGBA("blp-decode", name, uint32(start+level), uint64(width), uint64(height))
		if err != nil {
			return nil, nil, i.waterMipFailure(name, "blp-decode", err)
		}
		image, err := blp.DecodeNativeMip(view, level)
		if err != nil {
			return nil, nil, i.waterMipFailure(name, "blp-decode", err)
		}
		if uint32(image.Width) != width || uint32(image.Height) != height || uint64(len(image.Pix)) != bytes {
			return nil, nil, i.waterMipFailure(name, "blp-decode", fmt.Errorf("BLP mip%d实际尺寸或正文与预留不符", start+level))
		}
		// 原表的重复1×1仍校验，GPU不保留冗余级，退回该次临时预留。
		if terminalTail {
			budget.remaining += bytes
			continue
		}
		levels = append(levels, rendering.TextureMipRGBA{Width: width, Height: height, Pixels: image.Pix})
		sources = append(sources, WaterMipSource{Level: uint32(start + level), Kind: "original", Path: name, SourceSHA256: i.source(name).SHA256, Width: width, Height: height})
	}
	return levels, sources, nil
}

// 独立复制V2 weather_texture.go的明确整数规则作为TGA缺级补充；
// alpha加权、零alpha时RGB均值及NPOT行步长保持，不冒新原机像素oracle。
func waterGeneratedTGAMip(source *blp.Image, width, height int) (*blp.Image, error) {
	if source == nil || width < 1 || height < 1 || width > source.Width || height > source.Height || len(source.Pix) != source.Width*source.Height*4 {
		return nil, errors.New("水TGA源级或目标大小无效")
	}
	rx, ry := source.Width/width, source.Height/height
	rowStride := width*rx + source.Width*(ry-1)
	out := &blp.Image{Width: width, Height: height, Pix: make([]byte, width*height*4)}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var alpha uint32
			var weighted, plain [3]int32
			base := y*rowStride + x*rx
			for by := 0; by < ry; by++ {
				for bx := 0; bx < rx; bx++ {
					pixel := source.Pix[(base+by*source.Width+bx)*4:]
					a := uint32(pixel[3])
					alpha += a
					for c := 0; c < 3; c++ {
						weighted[c] += int32(a * uint32(pixel[c]))
						plain[c] += int32(pixel[c])
					}
				}
			}
			pixel := out.Pix[(y*width+x)*4:]
			count := int32(rx * ry)
			for c := 0; c < 3; c++ {
				if alpha != 0 {
					if weighted[c] == math.MinInt32 && int32(alpha) == -1 {
						return nil, errors.New("水TGA原整数除法溢出")
					}
					pixel[c] = uint8(weighted[c] / int32(alpha))
				} else {
					pixel[c] = uint8(plain[c] / count)
				}
			}
			pixel[3] = uint8(alpha / uint32(count))
		}
	}
	return out, nil
}

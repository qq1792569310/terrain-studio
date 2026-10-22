// Package dds decodes ordinary 2D DDS texture mip 0 into straight RGBA.
// Container support does not imply CASC archives, HD models, or normal mapping.
package dds

import (
	"encoding/binary"
	"fmt"
	"math/bits"
)

type Image struct {
	Width, Height int
	Pix           []byte
	Format        string
	SRGB          bool // Tagged source bytes; no color-space conversion is performed.
}

func Decode(data []byte) (*Image, error) {
	if len(data) < 128 || string(data[:4]) != "DDS " {
		return nil, fmt.Errorf("dds: 缺少完整 DDS 头部")
	}
	u32 := func(off int) uint32 { return binary.LittleEndian.Uint32(data[off:]) }
	if u32(4) != 124 || u32(76) != 32 {
		return nil, fmt.Errorf("dds: 头部或像素格式结构长度非法")
	}
	w, h := int(u32(16)), int(u32(12))
	if err := ValidateSize(w, h); err != nil {
		return nil, fmt.Errorf("dds: %w", err)
	}
	if u32(112)&0x20fe00 != 0 || u32(24) > 1 {
		return nil, fmt.Errorf("dds: 不支持 cubemap 或 volume 贴图")
	}
	if u32(28) > 32 {
		return nil, fmt.Errorf("dds: mip 数量 %d 非法", u32(28))
	}
	offset := 128
	format := BlockFormat(0)
	name := "RGB"
	bitCount := u32(88)
	masks := [4]uint32{u32(92), u32(96), u32(100), 0}
	pf := u32(80)
	if pf&1 != 0 {
		masks[3] = u32(104)
	}
	opaque, srgb, premultiplied := false, false, false
	if pf&4 != 0 {
		name = string(data[84:88])
		switch name {
		case "DXT1":
			format = BC1
		case "DXT3":
			format = BC2
		case "DXT5":
			format = BC3
		case "DXT2":
			format, premultiplied = BC2, true
		case "DXT4":
			format, premultiplied = BC3, true
		case "DX10":
			if len(data) < 148 {
				return nil, fmt.Errorf("dds: DX10 扩展头不完整")
			}
			if u32(132) != 3 || u32(136)&4 != 0 || u32(140) != 1 {
				return nil, fmt.Errorf("dds: DX10 仅支持单张二维贴图，不支持数组/立方体/体积")
			}
			alphaMode := u32(144) & 7
			if alphaMode > 3 {
				return nil, fmt.Errorf("dds: DX10 alpha 模式 %d 不支持", alphaMode)
			}
			opaque, premultiplied = alphaMode == 3, alphaMode == 2
			dxgi := u32(128)
			name = fmt.Sprintf("DXGI_%d", dxgi)
			offset = 148
			switch dxgi {
			case 71, 72:
				format = BC1
				srgb = dxgi == 72
			case 74, 75:
				format = BC2
				srgb = dxgi == 75
			case 77, 78:
				format = BC3
				srgb = dxgi == 78
			case 28, 29:
				bitCount = 32
				masks = [4]uint32{0xff, 0xff00, 0xff0000, 0xff000000}
				srgb = dxgi == 29
			case 87, 91:
				bitCount = 32
				masks = [4]uint32{0xff0000, 0xff00, 0xff, 0xff000000}
				srgb = dxgi == 91
			case 88, 93:
				bitCount = 32
				masks = [4]uint32{0xff0000, 0xff00, 0xff, 0}
				opaque = true
				srgb = dxgi == 93
			default:
				return nil, fmt.Errorf("dds: 不支持 DXGI 格式 %d", dxgi)
			}
		default:
			return nil, fmt.Errorf("dds: 不支持 FourCC %q", name)
		}
	} else if pf&0x40 == 0 {
		return nil, fmt.Errorf("dds: 不支持像素格式 flags=0x%x", pf)
	}
	if srgb && premultiplied {
		return nil, fmt.Errorf("dds: 暂不支持 sRGB 与预乘 alpha 组合（需要显式线性色彩还原）")
	}
	var pix []byte
	var err error
	if format != 0 {
		pix, err = DecodeBlocks(data[offset:], w, h, format, opaque)
	} else {
		pix, err = decodeRGB(data[offset:], w, h, bitCount, masks, u32(8), u32(20), opaque)
	}
	if err != nil {
		return nil, fmt.Errorf("dds: %w", err)
	}
	if premultiplied && !opaque {
		unpremultiply(pix)
	}
	return &Image{Width: w, Height: h, Pix: pix, Format: name, SRGB: srgb}, nil
}

func decodeRGB(data []byte, w, h int, bitCount uint32, masks [4]uint32, flags, pitch uint32, opaque bool) ([]byte, error) {
	if bitCount != 16 && bitCount != 24 && bitCount != 32 {
		return nil, fmt.Errorf("RGB 位深 %d 不支持", bitCount)
	}
	var used uint32
	for i, mask := range masks {
		if mask == 0 {
			if i < 3 {
				return nil, fmt.Errorf("RGB 通道掩码缺失")
			}
			continue
		}
		shift := bits.TrailingZeros32(mask)
		value := mask >> uint(shift)
		if mask&used != 0 || uint64(mask) > ((uint64(1)<<bitCount)-1) || value&(value+1) != 0 {
			return nil, fmt.Errorf("RGB 通道掩码重叠、不连续或超出位深")
		}
		used |= mask
	}
	bytesPerPixel := int(bitCount / 8)
	rowBytes := uint64(w) * uint64(bytesPerPixel)
	stride := rowBytes
	if flags&8 != 0 {
		stride = uint64(pitch)
		if stride < rowBytes {
			return nil, fmt.Errorf("RGB pitch %d 小于所需 %d", pitch, rowBytes)
		}
	}
	if stride*uint64(h) > uint64(len(data)) {
		return nil, fmt.Errorf("RGB 像素数据不足（需要 %d，实际 %d）", stride*uint64(h), len(data))
	}
	out := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			o := uint64(y)*stride + uint64(x*bytesPerPixel)
			var value uint32
			for b := 0; b < bytesPerPixel; b++ {
				value |= uint32(data[o+uint64(b)]) << uint(8*b)
			}
			d := (y*w + x) * 4
			for c, mask := range masks {
				if mask == 0 {
					out[d+c] = 255
					continue
				}
				shift := uint(bits.TrailingZeros32(mask))
				maxValue := uint64(mask >> shift)
				out[d+c] = byte((uint64((value&mask)>>shift)*255 + maxValue/2) / maxValue)
			}
			if opaque {
				out[d+3] = 255
			}
		}
	}
	return out, nil
}

func unpremultiply(pix []byte) {
	for i := 0; i < len(pix); i += 4 {
		a := int(pix[i+3])
		for c := 0; c < 3; c++ {
			if a == 0 {
				pix[i+c] = 0
			} else {
				pix[i+c] = byte(min(255, (int(pix[i+c])*255+a/2)/a))
			}
		}
	}
}

package blp

import (
	"encoding/binary"
	"fmt"

	"terrainstudiokaijuv3/internal/war3/dds"
)

const blp2HeaderSize = 148 + 256*4

func probeBLP2(data []byte) (Info, error) {
	if len(data) < 148 {
		return Info{}, fmt.Errorf("blp2: 头部不足 148 字节")
	}
	if binary.LittleEndian.Uint32(data[4:]) != 1 {
		return Info{}, fmt.Errorf("blp2: 仅支持 type=1（调色板/BC/直接颜色），不支持 JPEG 变体")
	}
	info := Info{Version: 2, Width: int(binary.LittleEndian.Uint32(data[12:])), Height: int(binary.LittleEndian.Uint32(data[16:])), AlphaBits: uint32(data[9]), HasMips: data[11] != 0}
	if err := dds.ValidateSize(info.Width, info.Height); err != nil {
		return Info{}, fmt.Errorf("blp2: %w", err)
	}
	if !alphaSupported(info.AlphaBits) {
		return Info{}, fmt.Errorf("blp2: alpha 位深 %d 不支持", info.AlphaBits)
	}
	switch data[8] {
	case 1:
		info.Kind = KindPaletted
	case 2:
		switch {
		case data[10] == 0 && (info.AlphaBits == 0 || info.AlphaBits == 1):
			info.Kind = KindBC1
		case data[10] == 1 && (info.AlphaBits == 4 || info.AlphaBits == 8):
			info.Kind = KindBC2
		case data[10] == 7 && info.AlphaBits == 8:
			info.Kind = KindBC3
		default:
			return Info{}, fmt.Errorf("blp2: BC alpha 位深/编码组合 %d/%d 不支持", info.AlphaBits, data[10])
		}
	case 3:
		info.Kind = KindRGBA
	default:
		return Info{}, fmt.Errorf("blp2: encoding=%d 不支持", data[8])
	}
	for i := 0; i < 16; i++ {
		if binary.LittleEndian.Uint32(data[20+i*4:]) == 0 || binary.LittleEndian.Uint32(data[84+i*4:]) == 0 {
			break
		}
		info.MipCount++
	}
	return info, nil
}

func decodeBLP2(data []byte, info Info) (*Image, error) {
	return decodeBLP2Mip(data, info, 0)
}

func decodeBLP2Mip(data []byte, info Info, level int) (*Image, error) {
	if len(data) < blp2HeaderSize {
		return nil, fmt.Errorf("blp2: 固定头部及调色板不完整（需要 %d 字节）", blp2HeaderSize)
	}
	offset, size := uint64(binary.LittleEndian.Uint32(data[20+4*level:])), uint64(binary.LittleEndian.Uint32(data[84+4*level:]))
	if offset < blp2HeaderSize || size == 0 || offset+size > uint64(len(data)) {
		return nil, fmt.Errorf("blp2: mip%d 偏移/长度越界或与头部重叠（%d/%d）", level, offset, size)
	}
	src := data[offset : offset+size]
	out := &Image{Width: info.Width, Height: info.Height, Kind: info.Kind, AlphaBits: info.AlphaBits}
	pixels := info.Width * info.Height
	switch info.Kind {
	case KindPaletted:
		alphaLen := (uint64(pixels)*uint64(info.AlphaBits) + 7) / 8
		if uint64(pixels)+alphaLen > size {
			return nil, fmt.Errorf("blp2: mip%d 索引/alpha 数据不足", level)
		}
		palette := data[148:blp2HeaderSize]
		alpha := src[pixels:]
		out.Pix = make([]byte, pixels*4)
		for i := 0; i < pixels; i++ {
			p := int(src[i]) * 4
			o := i * 4
			out.Pix[o], out.Pix[o+1], out.Pix[o+2] = palette[p+2], palette[p+1], palette[p]
			a := byte(255)
			// BLP2 的低位优先 alpha 与经典 BLP1 路径不同。
			switch info.AlphaBits {
			case 1:
				a = ((alpha[i/8] >> uint(i%8)) & 1) * 255
			case 4:
				a = ((alpha[i/2] >> uint((i%2)*4)) & 15) * 17
			case 8:
				a = alpha[i]
			}
			out.Pix[o+3] = a
		}
	case KindRGBA:
		if uint64(pixels)*4 > size {
			return nil, fmt.Errorf("blp2: mip%d BGRA 数据不足", level)
		}
		out.Pix = make([]byte, pixels*4)
		for o := 0; o < len(out.Pix); o += 4 {
			out.Pix[o], out.Pix[o+1], out.Pix[o+2], out.Pix[o+3] = src[o+2], src[o+1], src[o], src[o+3]
		}
	default:
		format := dds.BC1
		if info.Kind == KindBC2 {
			format = dds.BC2
		} else if info.Kind == KindBC3 {
			format = dds.BC3
		}
		var err error
		out.Pix, err = dds.DecodeBlocks(src, info.Width, info.Height, format, info.Kind == KindBC1 && info.AlphaBits == 0)
		if err != nil {
			return nil, fmt.Errorf("blp2: %w", err)
		}
	}
	return out, nil
}

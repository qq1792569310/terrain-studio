package dds

import (
	"encoding/binary"
	"fmt"
)

// BlockFormat names the block formats shared by DDS and BLP2.
type BlockFormat uint8

const (
	BC1 BlockFormat = iota + 1
	BC2
	BC3
)

// MaxPixels bounds an expanded RGBA image to 64 MiB. The image dimensions and
// required compressed bytes are checked before allocating the output.
const MaxPixels = 1 << 24

func ValidateSize(width, height int) error {
	if width <= 0 || height <= 0 || uint64(width)*uint64(height) > MaxPixels {
		return fmt.Errorf("texture: 非法或过大尺寸 %dx%d（最多 %d 像素）", width, height, MaxPixels)
	}
	return nil
}

// DecodeBlocks decodes a top-level BC1/BC2/BC3 image to straight RGBA bytes.
// Partial blocks at non-multiple-of-four edges are consumed and cropped.
// opaque ignores alpha metadata while preserving the block's RGB interpretation.
func DecodeBlocks(data []byte, width, height int, format BlockFormat, opaque bool) ([]byte, error) {
	if err := ValidateSize(width, height); err != nil {
		return nil, err
	}
	blockBytes := 8
	if format == BC2 || format == BC3 {
		blockBytes = 16
	} else if format != BC1 {
		return nil, fmt.Errorf("texture: 不支持的块压缩格式 %d", format)
	}
	bw, bh := (width+3)/4, (height+3)/4
	need := uint64(bw) * uint64(bh) * uint64(blockBytes)
	if need > uint64(len(data)) {
		return nil, fmt.Errorf("texture: 块数据不足（需要 %d，实际 %d 字节）", need, len(data))
	}
	out := make([]byte, width*height*4)
	for by := 0; by < bh; by++ {
		for bx := 0; bx < bw; bx++ {
			block := data[(by*bw+bx)*blockBytes:][:blockBytes]
			colorBlock := block
			var alphas [16]byte
			if format == BC2 {
				colorBlock = block[8:]
				for i := range alphas {
					alphas[i] = (block[i/2] >> uint((i%2)*4) & 15) * 17
				}
			} else if format == BC3 {
				colorBlock = block[8:]
				table := [8]byte{block[0], block[1]}
				a, b := int(block[0]), int(block[1])
				if a > b {
					for i := 2; i < 8; i++ {
						table[i] = byte(((8-i)*a + (i-1)*b) / 7)
					}
				} else {
					for i := 2; i < 6; i++ {
						table[i] = byte(((6-i)*a + (i-1)*b) / 5)
					}
					table[6], table[7] = 0, 255
				}
				var codes uint64
				for i := 0; i < 6; i++ {
					codes |= uint64(block[i+2]) << uint(8*i)
				}
				for i := range alphas {
					alphas[i] = table[(codes>>uint(3*i))&7]
				}
			}
			a, b := binary.LittleEndian.Uint16(colorBlock), binary.LittleEndian.Uint16(colorBlock[2:])
			colors := [4][4]byte{rgb565(a), rgb565(b)}
			if format != BC1 || a > b {
				for c := 0; c < 3; c++ {
					colors[2][c] = byte((2*int(colors[0][c]) + int(colors[1][c])) / 3)
					colors[3][c] = byte((int(colors[0][c]) + 2*int(colors[1][c])) / 3)
				}
				colors[2][3], colors[3][3] = 255, 255
			} else {
				for c := 0; c < 3; c++ {
					colors[2][c] = byte((int(colors[0][c]) + int(colors[1][c])) / 2)
				}
				colors[2][3] = 255
			}
			codes := binary.LittleEndian.Uint32(colorBlock[4:])
			for py := 0; py < 4; py++ {
				for px := 0; px < 4; px++ {
					x, y := bx*4+px, by*4+py
					if x >= width || y >= height {
						continue
					}
					i := py*4 + px
					c := colors[(codes>>uint(i*2))&3]
					if format != BC1 {
						c[3] = alphas[i]
					}
					if opaque {
						c[3] = 255
					}
					copy(out[(y*width+x)*4:], c[:])
				}
			}
		}
	}
	return out, nil
}

func rgb565(value uint16) [4]byte {
	r, g, b := byte(value>>11), byte(value>>5&63), byte(value&31)
	return [4]byte{r<<3 | r>>2, g<<2 | g>>4, b<<3 | b>>2, 255}
}

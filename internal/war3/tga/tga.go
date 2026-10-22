// Package tga 解码 Warcraft III 1.27 引擎接受的 TGA 子集。
//
// 依据 docs/textures.md §5（对 1.27 引擎派发器 sub_6F054F60 与位深校验 sub_6F055A20 的复核）：
//
//   - imageType 1/2（索引/真彩，未压缩）与 9/10（同两者 + RLE）可读；0、3、11（灰度）、4–8、≥12 拒绝；
//   - 位深规则：pixelDepth - (descriptor & 0x0F) == 24 才通过，
//     即 24bpp+α0 与 32bpp+α8 合法，32bpp+α0 与 16bpp 一律拒绝；
//   - colorMapType 只允许 0/1；色表条目按 3 字节/条读（32 位色表的 alpha 被丢弃）；
//   - descriptor bit5（top-origin）决定是否垂直翻转，bit4（right-origin）被忽略；
//   - TGA 2.0 页脚/扩展区不解码，多余数据无害。
//
// 输出与 blp.Image 相同的 RGBA 行主序（第 0 行为图像顶行）。
package tga

import (
	"encoding/binary"
	"fmt"
)

// Image 是一张解码后的 TGA 图像（RGBA，行 0 = 顶行，与 BLP 解码器一致）。
type Image struct {
	Width   int
	Height  int
	Pix     []byte
	Alpha   bool // descriptor 是否声明了 alpha 位
	RLE     bool // 是否走了 RLE 解码
	Indexed bool // 是否走调色板
}

const headerSize = 18

// Decode 解码 TGA 字节。
func Decode(data []byte) (*Image, error) {
	if len(data) < headerSize {
		return nil, fmt.Errorf("tga: 文件只有 %d 字节，不足 18 字节头部", len(data))
	}
	idLength := int(data[0])
	colorMapType := int(data[1])
	imageType := int(data[2])
	cmFirst := int(binary.LittleEndian.Uint16(data[3:]))
	cmLength := int(binary.LittleEndian.Uint16(data[5:]))
	cmEntrySize := int(data[7])
	width := int(binary.LittleEndian.Uint16(data[12:]))
	height := int(binary.LittleEndian.Uint16(data[14:]))
	pixelDepth := int(data[16])
	descriptor := int(data[17])
	alphaBits := descriptor & 0x0F

	if colorMapType > 1 {
		return nil, fmt.Errorf("tga: colorMapType %d 非法（只允许 0/1）", colorMapType)
	}
	switch imageType {
	case 1, 9:
		if colorMapType != 1 {
			return nil, fmt.Errorf("tga: imageType %d 需要调色板（colorMapType=1）", imageType)
		}
	case 2, 10:
		// 真彩：走位深校验
	default:
		return nil, fmt.Errorf("tga: imageType %d 不受支持（1/2/9/10 可读，灰度与保留值拒绝）", imageType)
	}
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("tga: 非法尺寸 %dx%d", width, height)
	}
	// 位深规则：pixelDepth - alphaBits == 24。
	if imageType == 2 || imageType == 10 {
		if pixelDepth == 16 {
			return nil, fmt.Errorf("tga: 16bpp 不受支持")
		}
		if pixelDepth-alphaBits != 24 {
			return nil, fmt.Errorf("tga: 位深 %d 与 alpha 位 %d 不满足 pixelDepth-alpha==24（32bpp 必须声明 alpha 位）", pixelDepth, alphaBits)
		}
		if pixelDepth != 24 && pixelDepth != 32 {
			return nil, fmt.Errorf("tga: 非整字节真彩位深 %d 不受支持", pixelDepth)
		}
	} else if pixelDepth != 8 {
		return nil, fmt.Errorf("tga: 索引位深 %d 不受支持（只支持 8）", pixelDepth)
	}

	// 跳过图像 ID 与色表。
	offset := headerSize + idLength
	if offset > len(data) {
		return nil, fmt.Errorf("tga: 图像 ID 数据不足（需要 %d 字节）", idLength)
	}
	var palette []byte
	if colorMapType == 1 {
		count := 0
		if cmLength > 0 {
			count = cmLength
		}
		_ = cmFirst
		need := count * 3 // 引擎只按 3 字节/条读
		if offset+need > len(data) {
			return nil, fmt.Errorf("tga: 色表数据不足（需要 %d 字节）", need)
		}
		palette = data[offset : offset+need]
		offset += need
		_ = cmEntrySize
	}

	bytesPerPixel := 0
	if imageType == 1 || imageType == 9 {
		bytesPerPixel = 1 // 索引
	} else {
		bytesPerPixel = pixelDepth / 8
	}
	const maxPixels = 1 << 26
	if int64(width)*int64(height) > maxPixels {
		return nil, fmt.Errorf("tga: 尺寸 %dx%d 过大", width, height)
	}

	// 解出原始像素（每像素 bytesPerPixel 字节）。
	var raw []byte
	if imageType == 2 || imageType == 1 {
		need := width * height * bytesPerPixel
		if offset+need > len(data) {
			return nil, fmt.Errorf("tga: 像素数据不足（需要 %d 字节，实际 %d）", need, len(data)-offset)
		}
		raw = data[offset : offset+need]
	} else {
		decoded, err := decodeRLE(data[offset:], width*height, bytesPerPixel)
		if err != nil {
			return nil, err
		}
		raw = decoded
	}

	// 组装 RGBA（行 0 = 顶行）。
	out := &Image{Width: width, Height: height, Pix: make([]byte, width*height*4), Alpha: alphaBits > 0, RLE: imageType == 9 || imageType == 10, Indexed: imageType == 1 || imageType == 9}
	topOrigin := descriptor&0x20 != 0
	for y := 0; y < height; y++ {
		srcRow := y
		if !topOrigin {
			// 引擎：bit5 为 0 表示左下原点 → 垂直翻转。
			srcRow = height - 1 - y
		}
		for x := 0; x < width; x++ {
			o := (srcRow*width + x) * bytesPerPixel
			var r, g, b, a byte = 0, 0, 0, 255
			if out.Indexed {
				idx := int(raw[o])
				pi := idx * 3
				if pi+2 >= len(palette) {
					return nil, fmt.Errorf("tga: 调色板索引 %d 越界", idx)
				}
				b, g, r = palette[pi], palette[pi+1], palette[pi+2]
			} else if bytesPerPixel == 4 {
				b, g, r, a = raw[o], raw[o+1], raw[o+2], raw[o+3]
				if !out.Alpha {
					a = 255
				}
			} else {
				b, g, r = raw[o], raw[o+1], raw[o+2]
			}
			d := (y*width + x) * 4
			out.Pix[d], out.Pix[d+1], out.Pix[d+2], out.Pix[d+3] = r, g, b, a
		}
	}
	return out, nil
}

// decodeRLE 解 RLE 包（引擎 sub_6F055410 的等价实现）。
func decodeRLE(data []byte, pixelCount, bytesPerPixel int) ([]byte, error) {
	// Even a repeat packet produces at most 128 pixels and needs a header plus
	// one complete pixel. Reject tiny truncated files before reserving a large image.
	if (pixelCount+127)/128 > len(data)/(bytesPerPixel+1) {
		return nil, fmt.Errorf("tga: RLE 数据不足以覆盖 %d 像素", pixelCount)
	}
	out := make([]byte, 0, pixelCount*bytesPerPixel)
	i := 0
	for len(out) < pixelCount*bytesPerPixel {
		if i >= len(data) {
			return nil, fmt.Errorf("tga: RLE 数据提前结束")
		}
		packet := data[i]
		i++
		count := int(packet&0x7F) + 1
		if packet&0x80 != 0 {
			// 重复包
			if i+bytesPerPixel > len(data) {
				return nil, fmt.Errorf("tga: RLE 重复包数据不足")
			}
			px := data[i : i+bytesPerPixel]
			i += bytesPerPixel
			for n := 0; n < count; n++ {
				out = append(out, px...)
			}
		} else {
			need := count * bytesPerPixel
			if i+need > len(data) {
				return nil, fmt.Errorf("tga: RLE 原始包数据不足")
			}
			out = append(out, data[i:i+need]...)
			i += need
		}
		if len(out) > pixelCount*bytesPerPixel {
			return nil, fmt.Errorf("tga: RLE 解出的像素数超出 w*h")
		}
	}
	return out, nil
}

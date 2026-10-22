package jpegscan

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
)

// decodeStandard reuses Go's progressive/sequential multi-scan decoder while
// preserving the raw channels required by BLP. image.CMYK.At/RGBA must never be
// used: they would mix the fourth component (War3 alpha) into the color channels.
func (d *decoder) decodeStandard() (*Image, error) {
	data := d.data
	if len(d.comps) == 4 {
		var err error
		data, err = rawCMYKData(data)
		if err != nil {
			return nil, err
		}
	}
	decoded, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("jpegscan: 多扫描 JPEG 解码失败: %w", err)
	}
	if decoded.Bounds().Dx() != d.width || decoded.Bounds().Dy() != d.height {
		return nil, fmt.Errorf("jpegscan: JPEG 帧尺寸不一致")
	}
	out := &Image{Width: d.width, Height: d.height, AdobeTransform: d.adobe}
	for _, c := range d.comps {
		out.Components = append(out.Components, Plane{ID: c.id, H: c.h, V: c.v, Samples: make([]byte, d.width*d.height)})
	}
	for y := 0; y < d.height; y++ {
		for x := 0; x < d.width; x++ {
			i := y*d.width + x
			switch src := decoded.(type) {
			case *image.CMYK:
				p := src.PixOffset(x, y)
				for c := 0; c < 4; c++ {
					// Go image/jpeg.applyBlack (APP14 transform=0) only
					// interleaves and inverts each channel. Undo that inversion.
					out.Components[c].Samples[i] = 255 - src.Pix[p+c]
				}
			case *image.YCbCr:
				p, q := src.YOffset(x, y), src.COffset(x, y)
				out.Components[0].Samples[i] = src.Y[p]
				out.Components[1].Samples[i] = src.Cb[q]
				out.Components[2].Samples[i] = src.Cr[q]
			case *image.Gray:
				out.Components[0].Samples[i] = src.Pix[src.PixOffset(x, y)]
			case *image.RGBA:
				p := src.PixOffset(x, y)
				for c := 0; c < 3; c++ {
					out.Components[c].Samples[i] = src.Pix[p+c]
				}
				out.AdobeTransform = 0 // RGB component IDs can also request raw RGB.
			default:
				return nil, fmt.Errorf("jpegscan: 非预期的 JPEG 像素类型 %T", decoded)
			}
		}
	}
	return out, nil
}

// rawCMYKData adds APP14 transform=0 when absent and normalizes every existing
// Adobe marker, including markers between scans. It never mutates the caller's
// data and never modifies entropy bytes (FF00 stuffing and RSTn are skipped).
func rawCMYKData(data []byte) ([]byte, error) {
	app14 := []byte{0xff, 0xee, 0, 14, 'A', 'd', 'o', 'b', 'e', 0, 100, 0, 0, 0, 0, 0}
	out := make([]byte, 0, len(data)+len(app14))
	out = append(out, data[:2]...)
	out = append(out, app14...)
	out = append(out, data[2:]...)
	for p := 2; p < len(out); {
		if out[p] != 0xff {
			p++
			continue
		}
		for p < len(out) && out[p] == 0xff {
			p++
		}
		if p == len(out) {
			return nil, fmt.Errorf("jpegscan: 标记流提前结束")
		}
		marker := out[p]
		p++
		if marker == 0xd9 {
			break
		}
		if marker == 0 || marker == 1 || marker >= 0xd0 && marker <= 0xd8 {
			continue
		}
		if p+2 > len(out) {
			return nil, fmt.Errorf("jpegscan: 段长度字段越界")
		}
		n := int(out[p])<<8 | int(out[p+1])
		if n < 2 || n > len(out)-p {
			return nil, fmt.Errorf("jpegscan: 段长度 %d 非法", n)
		}
		if marker == 0xee && n >= 14 && string(out[p+2:p+7]) == "Adobe" {
			out[p+13] = 0
		}
		p += n
	}
	return out, nil
}

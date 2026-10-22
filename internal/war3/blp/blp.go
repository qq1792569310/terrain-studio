// Package blp 解码 BLP1 以及导入素材中的 BLP2 贴图。
//
// 依据：docs/textures.md §2（本仓库上游 war3-model 项目对 19200 个 BLP1 的实测）
// 与 formats/mdx-mdl-blp.md。语料中 94% 的 BLP1 是 JPEG 内容（共享头 + 各级扫描数据），
// 6% 是调色板内容；本包两类都解码，并遵循 1.27 引擎的实际读取行为：
//
//   - BLP1 与 BLP2 按魔数分别读取，BLP0 不支持；
//   - content == 1 → 调色板，其它值 → JPEG；
//   - alphaBits 只实现 0/1/4/8，其余值（3/5/6/7/9/10/11）与引擎一致跳过 alpha 段，
//     按不透明处理；
//   - 每级 mip 的 size 字段包含 alpha 段。
//
// BLP2 是查看器的独立导入格式扩展，不属于上述经典客户端兼容承诺。
package blp

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"

	"terrainstudiokaijuv3/internal/jpegscan"
)

// 头部布局（docs/textures.md §2.1）。
const (
	headerSize    = 156
	paletteOffset = 156
	paletteBytes  = 256 * 4
	mipCount      = 16
	offsetTable   = 28  // mipmapOffset[16]
	sizeTable     = 92  // mipmapSize[16]
	jpegHeaderLen = 156 // content == 0 时 jpegHeaderSize 的字偏移
)

// Kind 描述 BLP 的像素存储方式。
type Kind int

const (
	// KindPaletted 表示 256 色调色板索引 + 可选 alpha 段。
	KindPaletted Kind = iota
	// KindJPEG 表示共享 JPEG 头 + 扫描数据。
	KindJPEG
	KindBC1
	KindBC2
	KindBC3
	KindRGBA
)

func (k Kind) String() string {
	switch k {
	case KindPaletted:
		return "调色板"
	case KindJPEG:
		return "JPEG"
	case KindBC1:
		return "BC1"
	case KindBC2:
		return "BC2"
	case KindBC3:
		return "BC3"
	case KindRGBA:
		return "直接颜色"
	}
	return fmt.Sprintf("未知(%d)", int(k))
}

// Image 是一张解码后的 BLP 图像。
// Pix 为行主序 RGBA，第 0 行是图像顶行——与文件存储顺序一致，
// 引擎上传贴图时不做 Y 翻转（docs/textures.md §2.1b）。
type Image struct {
	Width     int
	Height    int
	Kind      Kind
	AlphaBits uint32
	Pix       []byte
}

// NRGBA 返回非预乘的标准库图像（共享同一缓冲）。
func (im *Image) NRGBA() *image.NRGBA {
	return &image.NRGBA{Pix: im.Pix, Stride: im.Width * 4, Rect: image.Rect(0, 0, im.Width, im.Height)}
}

// RGBA 返回预乘 alpha 的标准库图像。BLP 的 Pix 为非预乘数据，不能
// 直接包装成 image.RGBA，否则 PNG 编码等操作会把半透明像素的颜色放大。
func (im *Image) RGBA() *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, im.Width, im.Height))
	draw.Draw(out, out.Bounds(), im.NRGBA(), image.Point{}, draw.Src)
	return out
}

// Info 是不解码像素也能得到的头部信息。
type Info struct {
	Version   int
	Kind      Kind
	Width     int
	Height    int
	AlphaBits uint32
	HasMips   bool
	MipCount  int
}

// Probe 只读取头部，不校验像素数据。
func Probe(data []byte) (Info, error) {
	if len(data) >= 4 && string(data[:4]) == "BLP2" {
		return probeBLP2(data)
	}
	if len(data) < headerSize {
		return Info{}, fmt.Errorf("blp: 文件只有 %d 字节，不足 %d 字节头部", len(data), headerSize)
	}
	if string(data[:4]) != "BLP1" {
		return Info{}, fmt.Errorf("blp: 不支持的魔数 %q（支持 BLP1/BLP2）", string(data[:4]))
	}
	content := binary.LittleEndian.Uint32(data[4:])
	info := Info{
		Version:   1,
		Kind:      KindJPEG,
		AlphaBits: binary.LittleEndian.Uint32(data[8:]),
		Width:     int(binary.LittleEndian.Uint32(data[12:])),
		Height:    int(binary.LittleEndian.Uint32(data[16:])),
		HasMips:   binary.LittleEndian.Uint32(data[24:]) != 0,
	}
	if content == 1 {
		info.Kind = KindPaletted
	}
	for i := 0; i < mipCount; i++ {
		size := binary.LittleEndian.Uint32(data[sizeTable+4*i:])
		offset := binary.LittleEndian.Uint32(data[offsetTable+4*i:])
		if size == 0 || offset == 0 {
			break
		}
		info.MipCount++
	}
	if info.Width <= 0 || info.Height <= 0 {
		return Info{}, fmt.Errorf("blp: 非法尺寸 %dx%d", info.Width, info.Height)
	}
	if uint64(info.Width)*uint64(info.Height) > 1<<24 {
		return Info{}, fmt.Errorf("blp: 尺寸 %dx%d 过大（最多 16777216 像素）", info.Width, info.Height)
	}
	// 与引擎一致：单边超过 512 时从对应 mip 级开始解码。这里只报告，不改变解码目标。
	return info, nil
}

// Decode 解码 BLP 的 0 级图像。
func Decode(data []byte) (*Image, error) {
	info, err := Probe(data)
	if err != nil {
		return nil, err
	}
	if info.Version == 2 {
		return decodeBLP2(data, info)
	}
	switch info.Kind {
	case KindPaletted:
		return decodePaletted(data, info)
	default:
		return decodeJPEG(data, info)
	}
}

func mip0(data []byte) (offset, size uint32, err error) {
	offset = binary.LittleEndian.Uint32(data[offsetTable:])
	size = binary.LittleEndian.Uint32(data[sizeTable:])
	if size == 0 {
		return 0, 0, fmt.Errorf("blp: 0 级 mip 长度为 0")
	}
	if uint64(offset)+uint64(size) > uint64(len(data)) {
		return 0, 0, fmt.Errorf("blp: 0 级 mip 越过文件末尾（偏移 %d，长度 %d，文件 %d 字节）", offset, size, len(data))
	}
	return offset, size, nil
}

func decodePaletted(data []byte, info Info) (*Image, error) {
	return decodePalettedMip(data, info, 0)
}

func decodePalettedMip(data []byte, info Info, level int) (*Image, error) {
	if len(data) < paletteOffset+paletteBytes {
		return nil, fmt.Errorf("blp: 调色板数据不完整（%d 字节）", len(data))
	}
	offset, size, err := selectedMip(data, level)
	if err != nil {
		return nil, err
	}
	if offset < paletteOffset {
		return nil, fmt.Errorf("blp: %d 级 mip 与头部重叠", level)
	}
	w, h := info.Width, info.Height
	indices := uint64(w) * uint64(h)
	if indices > uint64(len(data)) {
		return nil, fmt.Errorf("blp: 像素数 %d 超出文件大小", indices)
	}
	pixOffset := uint64(offset)
	if indices > uint64(size) {
		return nil, fmt.Errorf("blp: %d 级索引数据不足（需要 %d 字节，mip 长 %d）", level, indices, size)
	}
	alpha := alphaSupported(info.AlphaBits)
	alphaLen := uint64(0)
	if alpha && info.AlphaBits > 0 {
		alphaLen = (indices*uint64(info.AlphaBits) + 7) / 8
	}
	if indices+alphaLen > uint64(size) {
		return nil, fmt.Errorf("blp: %d 级 alpha 数据不足（需要 %d 字节，mip 长 %d）", level, alphaLen, size)
	}
	paletteEnd := offset
	if level > 0 {
		// 高级 mip 也使用原始调色板，不能把更早 mip 的索引字节当成颜色。
		for i := 0; i < mipCount; i++ {
			other := binary.LittleEndian.Uint32(data[offsetTable+4*i:])
			length := binary.LittleEndian.Uint32(data[sizeTable+4*i:])
			if other != 0 && length != 0 && other < paletteEnd {
				paletteEnd = other
			}
		}
		if paletteEnd < paletteOffset {
			return nil, fmt.Errorf("blp: %d 级调色板边界与头部重叠", level)
		}
	}
	if paletteEnd < paletteOffset+paletteBytes {
		// 原生 BLP1 允许精简调色板，但被引用的颜色必须完整且不与 mip 重叠。
		available := (paletteEnd - paletteOffset) / 4
		for _, idx := range data[pixOffset : pixOffset+indices] {
			if uint32(idx) >= available {
				return nil, fmt.Errorf("blp: %d 级索引 %d 引用的调色板项不完整或与 mip 重叠", level, idx)
			}
		}
	}

	out := &Image{Width: w, Height: h, Kind: KindPaletted, AlphaBits: info.AlphaBits, Pix: make([]byte, indices*4)}
	palette := data[paletteOffset : paletteOffset+paletteBytes]
	alphaBase := pixOffset + indices
	for i := uint64(0); i < indices; i++ {
		idx := data[pixOffset+i]
		b := palette[int(idx)*4 : int(idx)*4+4]
		a := byte(255)
		if alphaLen > 0 && alphaBase+alphaLen <= uint64(len(data)) {
			a = alphaAt(data[alphaBase:alphaBase+alphaLen], i, info.AlphaBits)
		}
		o := i * 4
		out.Pix[o] = b[2] // 调色板为 BGRA
		out.Pix[o+1] = b[1]
		out.Pix[o+2] = b[0]
		out.Pix[o+3] = a
	}
	return out, nil
}

// alphaSupported 报告该位宽是否按引擎语义解码 alpha。
// 引擎只实现 0/1/4/8；其余值跳过 alpha 段（按不透明处理），此处保持一致。
func alphaSupported(alphaBits uint32) bool {
	switch alphaBits {
	case 0, 1, 4, 8:
		return true
	default:
		return false
	}
}

// alphaAt 取像素 i 的 alpha 值。
//   - 1 位：位图，1 → 255；
//   - 4 位：半字节，值 v → v*17；
//   - 8 位：每像素一字节。
func alphaAt(alpha []byte, i uint64, alphaBits uint32) byte {
	switch alphaBits {
	case 1:
		byteIndex := i / 8
		if byteIndex >= uint64(len(alpha)) {
			return 255
		}
		bit := 7 - (i % 8)
		if alpha[byteIndex]&(1<<bit) != 0 {
			return 255
		}
		return 0
	case 4:
		byteIndex := i / 2
		if byteIndex >= uint64(len(alpha)) {
			return 255
		}
		if i%2 == 0 {
			return alpha[byteIndex] >> 4 * 17
		}
		return (alpha[byteIndex] & 0x0F) * 17
	case 8:
		if i >= uint64(len(alpha)) {
			return 255
		}
		return alpha[i]
	}
	return 255
}

func decodeJPEG(data []byte, info Info) (*Image, error) {
	return decodeJPEGMip(data, info, 0)
}

func decodeJPEGMip(data []byte, info Info, level int) (*Image, error) {
	header, scan, err := jpegPartsMip(data, level)
	if err != nil {
		return nil, err
	}

	// 共享头 + 本级扫描数据构成完整 JPEG；少数文件把完整图像放在 0 级，
	// 因此先试拼接，再退回单独解码扫描数据。
	raw, err := jpegscan.Decode(append(append([]byte(nil), header...), scan...))
	if err != nil {
		if alt, altErr := jpegscan.Decode(scan); altErr == nil {
			raw = alt
		} else {
			return nil, fmt.Errorf("blp: JPEG 解码失败（共享头 %d 字节，%d 级数据 %d 字节）: %w", len(header), level, len(scan), err)
		}
	}
	if level > 0 && len(raw.Components) != 1 && len(raw.Components) != 3 && len(raw.Components) != 4 {
		return nil, fmt.Errorf("%w: %d 分量 JPEG", ErrUnsupported, len(raw.Components))
	}
	image, err := jpegToRGBA(raw, info)
	if err != nil || level == 0 {
		return image, err
	}
	return cropNativeJPEGMip(image, info.Width, info.Height)
}

// 原7BEED0按头部选级尺寸传入IJL的DIB宽高。实际较大JPEG逐行裁取左上区域，
// 不缩放、不取紧凑字节前缀；本机两真实源级与原IJL输出最多相差1个通道值。
// 小于目标的JPEG不能提供完整像素，本查看器明确拒绝，避免复制未初始化填充。
func cropNativeJPEGMip(image *Image, width, height int) (*Image, error) {
	if width <= 0 || height <= 0 || image.Width < width || image.Height < height {
		return nil, fmt.Errorf("blp: JPEG 尺寸 %dx%d 无法覆盖头部选级尺寸 %dx%d", image.Width, image.Height, width, height)
	}
	if image.Width == width && image.Height == height {
		return image, nil
	}
	result := &Image{Width: width, Height: height, Kind: image.Kind, AlphaBits: image.AlphaBits, Pix: make([]byte, width*height*4)}
	for row := 0; row < height; row++ {
		copy(result.Pix[row*width*4:(row+1)*width*4], image.Pix[row*image.Width*4:row*image.Width*4+width*4])
	}
	return result, nil
}

func jpegParts(data []byte) (header, scan []byte, err error) {
	return jpegPartsMip(data, 0)
}

func jpegPartsMip(data []byte, level int) (header, scan []byte, err error) {
	if len(data) < jpegHeaderLen+4 {
		return nil, nil, fmt.Errorf("blp: JPEG 头长度字段缺失")
	}
	headerLen := uint64(binary.LittleEndian.Uint32(data[jpegHeaderLen:]))
	headerEnd := uint64(jpegHeaderLen+4) + headerLen
	if headerEnd > uint64(len(data)) {
		return nil, nil, fmt.Errorf("blp: JPEG 共享头长度非法（%d）", headerLen)
	}
	offset, size, err := selectedMip(data, level)
	if err != nil {
		return nil, nil, err
	}
	if uint64(offset) < headerEnd {
		return nil, nil, fmt.Errorf("blp: %d 级 mip 与 JPEG 共享头重叠", level)
	}
	return data[jpegHeaderLen+4 : headerEnd], data[uint64(offset) : uint64(offset)+uint64(size)], nil
}

// jpegToRGBA 把 JPEG 分量平面转成 RGBA。
//
// War3 的 4 分量 BLP JPEG 不是标准 CMYK：实测（HumanUITile01.blp 与同名 TGA 逐像素
// 完全一致）分量顺序是 B、G、R、A，且不做反相。3 分量文件按标准 YCbCr 处理，
// 1 分量按灰度。
func jpegToRGBA(raw *jpegscan.Image, info Info) (*Image, error) {
	w, h := raw.Width, raw.Height
	if w <= 0 || h <= 0 || len(raw.Components) == 0 {
		return nil, fmt.Errorf("blp: JPEG 解出空图像")
	}
	out := &Image{Width: w, Height: h, Kind: KindJPEG, AlphaBits: info.AlphaBits, Pix: make([]byte, w*h*4)}
	n := w * h
	switch len(raw.Components) {
	case 4:
		b, g, r, a := raw.Components[0].Samples, raw.Components[1].Samples, raw.Components[2].Samples, raw.Components[3].Samples
		for i := 0; i < n; i++ {
			out.Pix[i*4] = r[i]
			out.Pix[i*4+1] = g[i]
			out.Pix[i*4+2] = b[i]
			out.Pix[i*4+3] = a[i]
		}
	case 3:
		y, cb, cr := raw.Components[0].Samples, raw.Components[1].Samples, raw.Components[2].Samples
		if raw.AdobeTransform == 0 {
			// 显式声明不做变换：分量已经是 RGB。
			for i := 0; i < n; i++ {
				out.Pix[i*4] = y[i]
				out.Pix[i*4+1] = cb[i]
				out.Pix[i*4+2] = cr[i]
				out.Pix[i*4+3] = 255
			}
			break
		}
		for i := 0; i < n; i++ {
			yy := float64(y[i])
			cbv := float64(cb[i]) - 128
			crv := float64(cr[i]) - 128
			out.Pix[i*4] = clamp8(yy + 1.402*crv)
			out.Pix[i*4+1] = clamp8(yy - 0.344136*cbv - 0.714136*crv)
			out.Pix[i*4+2] = clamp8(yy + 1.772*cbv)
			out.Pix[i*4+3] = 255
		}
	case 1:
		g := raw.Components[0].Samples
		for i := 0; i < n; i++ {
			out.Pix[i*4] = g[i]
			out.Pix[i*4+1] = g[i]
			out.Pix[i*4+2] = g[i]
			out.Pix[i*4+3] = 255
		}
	default:
		return nil, fmt.Errorf("blp: 不支持 %d 分量 JPEG", len(raw.Components))
	}
	return out, nil
}

func clamp8(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v + 0.5)
}

// BitsInUse 报告非零像素的比例，供自检与统计使用。
func (im *Image) BitsInUse() float64 {
	if len(im.Pix) == 0 {
		return 0
	}
	var nonzero, total uint64
	for i := 0; i < len(im.Pix); i += 4 {
		total++
		if im.Pix[i] != 0 || im.Pix[i+1] != 0 || im.Pix[i+2] != 0 || im.Pix[i+3] != 0 {
			nonzero++
		}
	}
	if total == 0 {
		return 0
	}
	return float64(nonzero) / float64(total)
}

// AvgAlpha 返回平均 alpha，供统计使用。
func (im *Image) AvgAlpha() float64 {
	if len(im.Pix) == 0 {
		return 0
	}
	var sum uint64
	n := 0
	for i := 3; i < len(im.Pix); i += 4 {
		sum += uint64(im.Pix[i])
		n++
	}
	if n == 0 {
		return 0
	}
	return float64(sum) / float64(n)
}

// EncodePaletted 生成一张最简 BLP1 调色板文件，供测试与工具使用。
// pix 为行主序 RGBA，调色板按像素值线性收集（最多 256 色）。
func EncodePaletted(w, h int, pix []byte, alphaBits uint32) ([]byte, error) {
	if w <= 0 || h <= 0 || len(pix) != w*h*4 {
		return nil, fmt.Errorf("blp: 编码输入尺寸不匹配")
	}
	if alphaBits != 0 && alphaBits != 8 {
		return nil, fmt.Errorf("blp: 编码器只支持 alphaBits 0/8")
	}
	type rgb struct{ r, g, b uint8 }
	index := make(map[rgb]byte)
	var palette []rgb
	indices := make([]byte, w*h)
	for i := 0; i < w*h; i++ {
		c := rgb{pix[i*4], pix[i*4+1], pix[i*4+2]}
		idx, ok := index[c]
		if !ok {
			if len(palette) >= 256 {
				return nil, fmt.Errorf("blp: 颜色数超过 256，无法用调色板编码")
			}
			idx = byte(len(palette))
			index[c] = idx
			palette = append(palette, c)
		}
		indices[i] = idx
	}
	alpha := make([]byte, 0, w*h)
	if alphaBits == 8 {
		alpha = make([]byte, w*h)
		for i := 0; i < w*h; i++ {
			alpha[i] = pix[i*4+3]
		}
	}

	out := make([]byte, 0, paletteOffset+paletteBytes+len(indices)+len(alpha))
	header := make([]byte, headerSize)
	copy(header, "BLP1")
	binary.LittleEndian.PutUint32(header[4:], 1) // content = 调色板
	binary.LittleEndian.PutUint32(header[8:], alphaBits)
	binary.LittleEndian.PutUint32(header[12:], uint32(w))
	binary.LittleEndian.PutUint32(header[16:], uint32(h))
	binary.LittleEndian.PutUint32(header[20:], 5) // pictureType
	out = append(out, header...)
	pal := make([]byte, paletteBytes)
	for i, c := range palette {
		pal[i*4] = c.b
		pal[i*4+1] = c.g
		pal[i*4+2] = c.r
		pal[i*4+3] = 0
	}
	out = append(out, pal...)
	offset := uint32(len(out))
	binary.LittleEndian.PutUint32(out[offsetTable:], offset)
	binary.LittleEndian.PutUint32(out[sizeTable:], uint32(len(indices)+len(alpha)))
	out = append(out, indices...)
	out = append(out, alpha...)
	return out, nil
}

// JPEGPayload 返回 BLP1-JPEG 的完整 0 级 JPEG 字节（共享头 + 0 级数据）与尺寸。
// 可用于导出原始 JPEG；四分量 JPEG 必须保留 BLP 的原始通道语义。
// 第二个返回值为 false 表示这不是 JPEG 内容的 BLP1。
func JPEGPayload(data []byte) (width, height int, payload []byte, ok bool) {
	info, err := Probe(data)
	if err != nil || info.Kind != KindJPEG {
		return 0, 0, nil, false
	}
	header, scan, err := jpegParts(data)
	if err != nil {
		return 0, 0, nil, false
	}
	out := make([]byte, 0, len(header)+len(scan))
	out = append(out, header...)
	out = append(out, scan...)
	return info.Width, info.Height, out, true
}

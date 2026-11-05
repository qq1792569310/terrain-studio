// Package jpegscan 解码 JPEG，输出各分量的原始样本平面。
//
// 之所以不用 image/jpeg：Warcraft III 的 BLP1 JPEG 贴图是 4 分量 JPEG 且多数没有
// Adobe APP14 元数据（实测 TerrainArt 全部如此），标准库会以
// "4-component JPEG doesn't have Adobe APP14 metadata" 拒绝解码；
// 而这类文件第 4 分量的语义（alpha）也不在标准 JPEG 色彩模型内。
// 本包只做熵解码 + 反量化 + IDCT + 上采样，把分量原样交给调用方解释，
// 由 blp 包按 War3 约定组合成 RGBA。
//
// 支持：SOF0/SOF1/SOF2（8 位精度）、顺序与渐进多扫描、DHT/DQT/DRI/APPn/COM、
// 重启间隔、字节填充（FF00）；不支持算术编码。
package jpegscan

import (
	"errors"
	"fmt"
	"math"
)

// ErrUnsupported 表示文件使用了本解码器不支持的 JPEG 特性。
var ErrUnsupported = errors.New("jpegscan: 不支持的 JPEG 特性")

// Frame 是按原解码规则验证后的帧元信息，不含样本平面。
type Frame struct {
	Width, Height, Components int
}

// Image 是解码结果：各分量原始样本平面。
type Image struct {
	Width      int
	Height     int
	Components []Plane
	// AdobeTransform 为 APP14 中的变换码；无 APP14 时为 -1。
	AdobeTransform int
}

// Plane 是一个分量的样本平面，已放大到图像尺寸。
// Samples 为行主序，第 0 行是图像顶行。
type Plane struct {
	ID      byte
	H, V    int // 采样因子
	Samples []byte
}

type huffmanTable struct {
	minCode  [17]int32
	maxCode  [18]int32
	valPtr   [17]int32
	values   []byte
	assigned bool
	prefix   [256]uint16
}

type quantTable struct {
	values   [64]int32
	assigned bool
}

type component struct {
	id      byte
	h, v    int
	tq      int
	blocksX int
	blocksY int
	buf     []byte
}

type scanComponent struct {
	comp   *component
	td, ta int
	dcPred int32
}

type decoder struct {
	data []byte
	pos  int

	width, height int
	comps         []component
	maxH, maxV    int
	restartInt    int
	adobe         int
	progressive   bool
	validateOnly  bool

	qt   [4]quantTable
	htDC [4]huffmanTable
	htAC [4]huffmanTable

	scan []scanComponent
}

// Decode 解码 JPEG，返回各分量平面。
func Decode(data []byte) (*Image, error) {
	d := &decoder{data: data, adobe: -1}
	if err := d.parse(); err != nil {
		return nil, err
	}
	if d.progressive || len(d.scan) != len(d.comps) {
		return d.decodeStandard()
	}
	if err := d.decodeScan(); err != nil {
		return nil, err
	}
	return d.assemble()
}

// Validate 保留原解析与熵错误，顺序全分量扫描只跳过像素重建。
// 渐进或分量子扫描沿原标准解码完整回退，不把元信息冒充已解码图像。
func Validate(data []byte) (Frame, error) {
	d := &decoder{data: data, adobe: -1, validateOnly: true}
	if err := d.parse(); err != nil {
		return Frame{}, err
	}
	if d.progressive || len(d.scan) != len(d.comps) {
		image, err := d.decodeStandard()
		if err != nil {
			return Frame{}, err
		}
		return Frame{Width: image.Width, Height: image.Height, Components: len(image.Components)}, nil
	}
	if err := d.decodeScan(); err != nil {
		return Frame{}, err
	}
	return Frame{Width: d.width, Height: d.height, Components: len(d.comps)}, nil
}

func (d *decoder) parse() error {
	if len(d.data) < 2 || d.data[0] != 0xFF || d.data[1] != 0xD8 {
		return fmt.Errorf("jpegscan: 缺少 SOI 标记")
	}
	d.pos = 2
	sawSOF := false
	for {
		marker, err := d.nextMarker()
		if err != nil {
			return err
		}
		switch {
		case marker == 0xD9:
			return fmt.Errorf("jpegscan: 未读到扫描数据就遇到 EOI")
		case marker == 0xC0 || marker == 0xC1 || marker == 0xC2:
			if sawSOF {
				return fmt.Errorf("jpegscan: 重复 SOF")
			}
			d.progressive = marker == 0xC2
			if err := d.parseSOF(); err != nil {
				return err
			}
			sawSOF = true
		case marker >= 0xC3 && marker <= 0xCF && marker != 0xC4 && marker != 0xC8 && marker != 0xCC:
			return fmt.Errorf("%w: SOF 标记 FF%02X", ErrUnsupported, marker)
		case marker == 0xC4:
			if err := d.parseDHT(); err != nil {
				return err
			}
		case marker == 0xDB:
			if err := d.parseDQT(); err != nil {
				return err
			}
		case marker == 0xDD:
			if err := d.parseDRI(); err != nil {
				return err
			}
		case marker == 0xEE:
			if err := d.parseAPP14(); err != nil {
				return err
			}
		case marker == 0xDA:
			if !sawSOF {
				return fmt.Errorf("jpegscan: SOS 出现在 SOF 之前")
			}
			return d.parseSOS()
		case marker == 0x01 || (marker >= 0xD0 && marker <= 0xD8):
			// 无长度字段
		default:
			if err := d.skipSegment(); err != nil {
				return err
			}
		}
	}
}

func (d *decoder) nextMarker() (byte, error) {
	for d.pos < len(d.data) && d.data[d.pos] != 0xFF {
		d.pos++
	}
	for d.pos < len(d.data) && d.data[d.pos] == 0xFF {
		d.pos++
	}
	if d.pos >= len(d.data) {
		return 0, fmt.Errorf("jpegscan: 标记流提前结束")
	}
	m := d.data[d.pos]
	d.pos++
	return m, nil
}

func (d *decoder) segment() ([]byte, error) {
	if d.pos+2 > len(d.data) {
		return nil, fmt.Errorf("jpegscan: 段长度字段越界")
	}
	n := int(d.data[d.pos])<<8 | int(d.data[d.pos+1])
	if n < 2 || d.pos+n > len(d.data) {
		return nil, fmt.Errorf("jpegscan: 段长度 %d 非法", n)
	}
	body := d.data[d.pos+2 : d.pos+n]
	d.pos += n
	return body, nil
}

func (d *decoder) skipSegment() error {
	_, err := d.segment()
	return err
}

func (d *decoder) parseAPP14() error {
	body, err := d.segment()
	if err != nil {
		return err
	}
	if len(body) >= 12 && string(body[:5]) == "Adobe" {
		d.adobe = int(body[11])
	}
	return nil
}

func (d *decoder) parseDQT() error {
	body, err := d.segment()
	if err != nil {
		return err
	}
	for i := 0; i < len(body); {
		pq := body[i] >> 4
		tq := body[i] & 0x0F
		i++
		if tq > 3 {
			return fmt.Errorf("jpegscan: 量化表号 %d 非法", tq)
		}
		switch pq {
		case 0:
			if i+64 > len(body) {
				return fmt.Errorf("jpegscan: DQT 数据不足")
			}
			// DQT 按之字形序存储，这里转成自然序，反量化直接用自然下标。
			for k := 0; k < 64; k++ {
				d.qt[tq].values[zigzag[k]] = int32(body[i+k])
			}
			i += 64
		case 1:
			if i+128 > len(body) {
				return fmt.Errorf("jpegscan: DQT 数据不足")
			}
			for k := 0; k < 64; k++ {
				d.qt[tq].values[zigzag[k]] = int32(body[i+2*k])<<8 | int32(body[i+2*k+1])
			}
			i += 128
		default:
			return fmt.Errorf("%w: DQT 精度 %d", ErrUnsupported, pq)
		}
		d.qt[tq].assigned = true
	}
	return nil
}

func (d *decoder) parseDHT() error {
	body, err := d.segment()
	if err != nil {
		return err
	}
	for i := 0; i < len(body); {
		if i+17 > len(body) {
			return fmt.Errorf("jpegscan: DHT 数据不足")
		}
		tc := body[i] >> 4
		th := body[i] & 0x0F
		i++
		if th > 3 || tc > 1 {
			return fmt.Errorf("jpegscan: 哈夫曼表号非法（class=%d id=%d）", tc, th)
		}
		var counts [17]int
		total := 0
		for k := 1; k <= 16; k++ {
			counts[k] = int(body[i+k-1])
			total += counts[k]
		}
		i += 16
		if i+total > len(body) {
			return fmt.Errorf("jpegscan: DHT 符号表不足")
		}
		values := make([]byte, total)
		copy(values, body[i:i+total])
		i += total
		table := &d.htAC[th]
		if tc == 0 {
			table = &d.htDC[th]
		}
		*table = buildHuffman(counts, values)
	}
	return nil
}

func buildHuffman(counts [17]int, values []byte) huffmanTable {
	t := huffmanTable{values: values, assigned: true}
	code := int32(0)
	k := int32(0)
	for length := 1; length <= 16; length++ {
		if counts[length] > 0 {
			t.valPtr[length] = k
			t.minCode[length] = code
			code += int32(counts[length])
			k += int32(counts[length])
			t.maxCode[length] = code - 1
		} else {
			t.maxCode[length] = -1
		}
		code <<= 1
	}
	t.maxCode[17] = 0x7FFFFFFF
	// Cache only complete codes. Invalid tables retain the original error path.
	for prefix := range t.prefix {
		for length := 1; length <= 8; length++ {
			code := int32(prefix >> uint(8-length))
			if t.maxCode[length] < 0 || code > t.maxCode[length] {
				continue
			}
			idx := t.valPtr[length] + code - t.minCode[length]
			if idx >= 0 && int(idx) < len(t.values) {
				t.prefix[prefix] = uint16(length)<<8 | uint16(t.values[idx])
			}
			break
		}
	}
	return t
}

func (d *decoder) parseDRI() error {
	body, err := d.segment()
	if err != nil {
		return err
	}
	if len(body) < 2 {
		return fmt.Errorf("jpegscan: DRI 数据不足")
	}
	d.restartInt = int(body[0])<<8 | int(body[1])
	return nil
}

func (d *decoder) parseSOF() error {
	body, err := d.segment()
	if err != nil {
		return err
	}
	if len(body) < 6 {
		return fmt.Errorf("jpegscan: SOF 数据不足")
	}
	if body[0] != 8 {
		return fmt.Errorf("%w: 采样精度 %d 位", ErrUnsupported, body[0])
	}
	d.height = int(body[1])<<8 | int(body[2])
	d.width = int(body[3])<<8 | int(body[4])
	ncomp := int(body[5])
	if d.width <= 0 || d.height <= 0 {
		return fmt.Errorf("jpegscan: 非法尺寸 %dx%d", d.width, d.height)
	}
	// 渐进解码需要保留系数平面；在读取熵数据之前限制分配。
	if uint64(d.width)*uint64(d.height) > 1<<24 {
		return fmt.Errorf("jpegscan: 尺寸 %dx%d 过大（最多 16777216 像素）", d.width, d.height)
	}
	if ncomp == 0 || ncomp > 4 {
		return fmt.Errorf("%w: 分量数 %d", ErrUnsupported, ncomp)
	}
	if len(body) < 6+3*ncomp {
		return fmt.Errorf("jpegscan: SOF 分量表不足")
	}
	d.comps = make([]component, ncomp)
	d.maxH, d.maxV = 1, 1
	for i := 0; i < ncomp; i++ {
		id := body[6+3*i]
		for j := 0; j < i; j++ {
			if d.comps[j].id == id {
				return fmt.Errorf("jpegscan: 重复分量 ID %d", id)
			}
		}
		hv := body[7+3*i]
		h := int(hv >> 4)
		v := int(hv & 0x0F)
		tq := int(body[8+3*i])
		if h < 1 || v < 1 || h > 4 || v > 4 {
			return fmt.Errorf("jpegscan: 分量 %d 采样因子 %dx%d 非法", i, h, v)
		}
		if tq > 3 {
			return fmt.Errorf("jpegscan: 分量 %d 量化表号 %d 非法", i, tq)
		}
		d.comps[i] = component{id: id, h: h, v: v, tq: tq}
		if h > d.maxH {
			d.maxH = h
		}
		if v > d.maxV {
			d.maxV = v
		}
	}
	for i := range d.comps {
		c := &d.comps[i]
		c.blocksX = (d.width*c.h + d.maxH*8 - 1) / (d.maxH * 8)
		c.blocksY = (d.height*c.v + d.maxV*8 - 1) / (d.maxV * 8)
		if c.blocksX <= 0 || c.blocksY <= 0 {
			return fmt.Errorf("jpegscan: 分量 %d 块尺寸非法", i)
		}
	}
	return nil
}

// parseSOS 读取扫描头；读取完毕后 d.pos 正好是熵编码数据的起点。
func (d *decoder) parseSOS() error {
	body, err := d.segment()
	if err != nil {
		return err
	}
	if len(body) < 4 {
		return fmt.Errorf("jpegscan: SOS 数据不足")
	}
	ns := int(body[0])
	if ns < 1 || ns > len(d.comps) {
		return fmt.Errorf("jpegscan: 扫描分量数 %d 非法", ns)
	}
	if len(body) < 1+2*ns+3 {
		return fmt.Errorf("jpegscan: SOS 扫描分量表不足")
	}
	d.scan = make([]scanComponent, ns)
	if !d.progressive && (body[1+2*ns] != 0 || body[2+2*ns] != 63 || body[3+2*ns] != 0) {
		return fmt.Errorf("jpegscan: 顺序扫描参数非法")
	}
	for i := 0; i < ns; i++ {
		cs := body[1+2*i]
		for j := 0; j < i; j++ {
			if d.scan[j].comp.id == cs {
				return fmt.Errorf("jpegscan: 重复扫描分量 %d", cs)
			}
		}
		// baseline 顺序编码：字节高 4 位是直流表号，低 4 位是交流表号。
		td := int(body[2+2*i] >> 4)
		ta := int(body[2+2*i] & 0x0F)
		if td > 3 || ta > 3 {
			return fmt.Errorf("jpegscan: 哈夫曼表号非法（dc=%d ac=%d）", td, ta)
		}
		found := false
		for j := range d.comps {
			if d.comps[j].id == cs {
				d.scan[i] = scanComponent{comp: &d.comps[j], td: td, ta: ta}
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("jpegscan: SOS 引用了不存在的分量 %d", cs)
		}
	}
	return nil
}

// ---- 熵解码 ----

type bitReader struct {
	data   []byte
	pos    int
	bits   uint32
	n      int
	atMark bool
}

func (br *bitReader) refill() {
	// 只取当前字节，避免跨 MCU 预读后在 restart 时丢掉完整熵字节。
	if br.n == 0 {
		if br.pos >= len(br.data) {
			br.atMark = true
			return
		}
		b := br.data[br.pos]
		if b == 0xFF {
			if br.pos+1 >= len(br.data) {
				br.atMark = true
				return
			}
			next := br.data[br.pos+1]
			if next != 0x00 {
				br.atMark = true // 真正的标记，熵数据到此结束
				return
			}
			br.pos += 2
		} else {
			br.pos++
		}
		br.bits = br.bits<<8 | uint32(b)
		br.n += 8
	}
}

func (br *bitReader) bit() (uint32, bool) {
	if br.n == 0 {
		br.refill()
		if br.n == 0 {
			return 0, false
		}
	}
	br.n--
	return br.bits >> uint(br.n) & 1, true
}

func (br *bitReader) get(n int) (uint32, bool) {
	if n <= 0 {
		return 0, true
	}
	if n <= br.n {
		br.n -= n
		return br.bits >> uint(br.n) & (1<<uint(n) - 1), true
	}
	var v uint32
	for n > 0 {
		if br.n == 0 {
			br.refill()
			if br.n == 0 {
				return 0, false
			}
		}
		count := min(n, br.n)
		br.n -= count
		v = v<<uint(count) | br.bits>>uint(br.n)&(1<<uint(count)-1)
		n -= count
	}
	return v, true
}

// align 丢弃当前字节的剩余位，并把位置推进到标记之前。
func (br *bitReader) align() {
	br.n = 0
	br.bits = 0
}

func decodeHuffman(br *bitReader, t *huffmanTable) (int, error) {
	if !t.assigned {
		return 0, fmt.Errorf("jpegscan: 使用了未定义的哈夫曼表")
	}
	if br.n == 0 {
		br.refill()
	}
	// Look at one more entropy byte without consuming it or crossing a marker.
	if br.n > 0 && br.n <= 8 {
		prefix := br.bits << uint(8-br.n) & 255
		available := br.n
		if br.n < 8 && br.pos < len(br.data) {
			b := br.data[br.pos]
			if b != 0xff || br.pos+1 < len(br.data) && br.data[br.pos+1] == 0 {
				prefix |= uint32(b) >> uint(br.n)
				available = 8
			}
		}
		entry := t.prefix[prefix]
		if length := int(entry >> 8); length > 0 && length <= available {
			if length <= br.n {
				br.n -= length
			} else {
				length -= br.n
				br.n = 0
				br.refill()
				br.n -= length
			}
			return int(entry & 255), nil
		}
	}
	code := int32(0)
	for length := 1; length <= 16; length++ {
		b, ok := br.bit()
		if !ok {
			return 0, fmt.Errorf("jpegscan: 熵数据提前结束")
		}
		code = code<<1 | int32(b)
		if t.maxCode[length] >= 0 && code <= t.maxCode[length] {
			idx := t.valPtr[length] + code - t.minCode[length]
			if idx < 0 || int(idx) >= len(t.values) {
				return 0, fmt.Errorf("jpegscan: 哈夫曼符号越界")
			}
			return int(t.values[idx]), nil
		}
	}
	return 0, fmt.Errorf("jpegscan: 非法哈夫曼码")
}

func extend(v int32, n int) int32 {
	if n == 0 {
		return 0
	}
	if v < 1<<uint(n-1) {
		return v - (1 << uint(n)) + 1
	}
	return v
}

// zigzag 是自然序下标 → 之字形序下标的映射（JPEG 标准图 B.6 的逆查表）。
var zigzag = [64]int{
	0, 1, 8, 16, 9, 2, 3, 10,
	17, 24, 32, 25, 18, 11, 4, 5,
	12, 19, 26, 33, 40, 48, 41, 34,
	27, 20, 13, 6, 7, 14, 21, 28,
	35, 42, 49, 56, 57, 50, 43, 36,
	29, 22, 15, 23, 30, 37, 44, 51,
	58, 59, 52, 45, 38, 31, 39, 46,
	53, 60, 61, 54, 47, 55, 62, 63,
}

func (d *decoder) decodeScan() error {
	if len(d.scan) == 0 {
		return fmt.Errorf("jpegscan: 没有扫描数据")
	}
	for i := range d.comps {
		c := &d.comps[i]
		if !d.qt[c.tq].assigned {
			return fmt.Errorf("jpegscan: 使用了未定义的量化表 %d", c.tq)
		}
		if !d.validateOnly {
			c.buf = make([]byte, c.blocksX*c.blocksY*64)
		}
	}
	br := &bitReader{data: d.data, pos: d.pos}
	interleaved := len(d.scan) > 1
	var mcusX, mcusY int
	if interleaved {
		mcusX = (d.width + 8*d.maxH - 1) / (8 * d.maxH)
		mcusY = (d.height + 8*d.maxV - 1) / (8 * d.maxV)
	} else {
		c := d.scan[0].comp
		mcusX = c.blocksX
		mcusY = c.blocksY
	}
	restart := d.restartInt
	if restart <= 0 {
		restart = 0
	}
	mcuCount := 0
	for my := 0; my < mcusY; my++ {
		for mx := 0; mx < mcusX; mx++ {
			if restart > 0 && mcuCount > 0 && mcuCount%restart == 0 {
				if err := d.consumeRestart(br); err != nil {
					return err
				}
			}
			if interleaved {
				for si := range d.scan {
					sc := &d.scan[si]
					for by := 0; by < sc.comp.v; by++ {
						for bx := 0; bx < sc.comp.h; bx++ {
							row := my*sc.comp.v + by
							col := mx*sc.comp.h + bx
							if err := d.decodeBlock(br, sc, row, col); err != nil {
								return err
							}
						}
					}
				}
			} else {
				sc := &d.scan[0]
				if my < sc.comp.blocksY && mx < sc.comp.blocksX {
					if err := d.decodeBlock(br, sc, my, mx); err != nil {
						return err
					}
				}
			}
			mcuCount++
		}
	}
	return nil
}

func (d *decoder) consumeRestart(br *bitReader) error {
	br.align()
	if br.pos+1 >= len(br.data) {
		return fmt.Errorf("jpegscan: 缺少重启标记")
	}
	if br.data[br.pos] != 0xFF || br.data[br.pos+1] < 0xD0 || br.data[br.pos+1] > 0xD7 {
		return fmt.Errorf("jpegscan: 重启位置不是 RSTn 标记（%02X %02X）", br.data[br.pos], br.data[br.pos+1])
	}
	br.pos += 2
	for i := range d.scan {
		d.scan[i].dcPred = 0
	}
	return nil
}

// decodeCoefficients始终消费同一DC／AC熵序列；nil输出仅省去无消费者的系数物化。
func (d *decoder) decodeCoefficients(br *bitReader, sc *scanComponent, block *[64]int32) (uint64, error) {
	c := sc.comp
	var ac uint64

	// 直流系数（差分编码）。
	s, err := decodeHuffman(br, &d.htDC[sc.td])
	if err != nil {
		return 0, err
	}
	var diff int32
	if s > 0 {
		if s > 16 {
			return 0, fmt.Errorf("jpegscan: 直流位宽 %d 非法", s)
		}
		v, ok := br.get(s)
		if !ok {
			return 0, fmt.Errorf("jpegscan: 直流数据提前结束")
		}
		diff = extend(int32(v), s)
	}
	sc.dcPred += diff
	if block != nil {
		block[0] = sc.dcPred * d.qt[c.tq].values[0]
	}

	// 交流系数（之字形 + 游程）。
	for k := 1; k < 64; {
		rs, err := decodeHuffman(br, &d.htAC[sc.ta])
		if err != nil {
			return 0, err
		}
		run := rs >> 4
		size := rs & 0x0F
		if size == 0 {
			if run == 15 {
				k += 16
				continue
			}
			break // EOB
		}
		k += run
		if k > 63 {
			return 0, fmt.Errorf("jpegscan: 交流游程越界")
		}
		v, ok := br.get(size)
		if !ok {
			return 0, fmt.Errorf("jpegscan: 交流数据提前结束")
		}
		if block != nil {
			natural := zigzag[k]
			block[natural] = extend(int32(v), size) * d.qt[c.tq].values[natural]
			if block[natural] != 0 {
				ac |= uint64(1) << uint(natural)
			}
		}
		k++
	}

	return ac, nil
}

func (d *decoder) decodeBlock(br *bitReader, sc *scanComponent, blockRow, blockCol int) error {
	c := sc.comp
	// 验证和越界填充块仍完整读熵、更新DC预测器；不为它们清零或写64项系数。
	if d.validateOnly || blockRow >= c.blocksY || blockCol >= c.blocksX {
		_, err := d.decodeCoefficients(br, sc, nil)
		return err
	}
	var block [64]int32
	ac, err := d.decodeCoefficients(br, sc, &block)
	if err != nil {
		return err
	}
	idct(&block, ac)
	// 块缓冲按“块对齐的整幅平面”存放，每行跨度是 blocksX*8，
	// 这样 planeSamples 只需裁剪行尾与末尾多余行。
	stride := c.blocksX * 8
	base := blockRow*8*stride + blockCol*8
	for j := 0; j < 8; j++ {
		row := c.buf[base+j*stride : base+j*stride+8]
		for i := 0; i < 8; i++ {
			v := block[j*8+i] + 128
			if v < 0 {
				v = 0
			} else if v > 255 {
				v = 255
			}
			row[i] = byte(v)
		}
	}
	return nil
}

// ---- 反余弦变换 ----

// idctCos[u][x] = C(u) * cos((2x+1) * u * π / 16) / 2，其中 C(0)=1/√2。
var idctCos [8][8]float64
var idctWeights [8][8]float64

func init() {
	const sqrt2 = 1.41421356237309504880
	for u := 0; u < 8; u++ {
		cu := 1.0
		if u == 0 {
			cu = 1 / sqrt2
		}
		for x := 0; x < 8; x++ {
			idctCos[u][x] = cu * math.Cos((2*float64(x)+1)*float64(u)*math.Pi/16) / 2
			idctWeights[x][u] = idctCos[u][x]
		}
	}
}

// idct 做二维 8x8 反离散余弦变换；ac 只标记反量化后非零的自然序交流系数。
func idct(block *[64]int32, ac uint64) {
	if ac == 0 {
		value := int32(math.Round(idctWeights[0][0] * (idctWeights[0][0] * float64(block[0]))))
		for i := range block {
			block[i] = value
		}
		return
	}
	// 转置中间平面，让第二趟也顺序访问；乘加顺序与原变换一致。
	var tmp [8][8]float64
	// 行变换。
	for y := 0; y < 8; y++ {
		if ac&(uint64(0xfe)<<uint(y*8)) == 0 {
			// 零交流行的八个输出相同，保留原首项乘法，不重排其余行的乘加。
			value := idctWeights[0][0] * float64(block[y*8])
			for x := 0; x < 8; x++ {
				tmp[x][y] = value
			}
			continue
		}
		var row [8]float64
		for u := range row {
			row[u] = float64(block[y*8+u])
		}
		outputs := idctDot8(&row)
		for x := 0; x < 8; x++ {
			tmp[x][y] = outputs[x]
		}
	}
	// 列变换。
	if ac>>8 == 0 {
		// 仅第零频率行非零时，每列只需舍入一次，再广播到原八行。
		for x := 0; x < 8; x++ {
			value := int32(math.Round(idctWeights[0][0] * tmp[x][0]))
			for y := 0; y < 8; y++ {
				block[y*8+x] = value
			}
		}
		return
	}
	for x := 0; x < 8; x++ {
		outputs := idctDot8(&tmp[x])
		for y := 0; y < 8; y++ {
			block[y*8+x] = int32(math.Round(outputs[y]))
		}
	}
}

// 固定展开原u顺序，八条独立累加链复用每个输入。
func idctDot8(values *[8]float64) [8]float64 {
	var s0, s1, s2, s3, s4, s5, s6, s7 float64
	value := values[0]
	s0 += idctWeights[0][0] * value
	s1 += idctWeights[1][0] * value
	s2 += idctWeights[2][0] * value
	s3 += idctWeights[3][0] * value
	s4 += idctWeights[4][0] * value
	s5 += idctWeights[5][0] * value
	s6 += idctWeights[6][0] * value
	s7 += idctWeights[7][0] * value
	value = values[1]
	s0 += idctWeights[0][1] * value
	s1 += idctWeights[1][1] * value
	s2 += idctWeights[2][1] * value
	s3 += idctWeights[3][1] * value
	s4 += idctWeights[4][1] * value
	s5 += idctWeights[5][1] * value
	s6 += idctWeights[6][1] * value
	s7 += idctWeights[7][1] * value
	value = values[2]
	s0 += idctWeights[0][2] * value
	s1 += idctWeights[1][2] * value
	s2 += idctWeights[2][2] * value
	s3 += idctWeights[3][2] * value
	s4 += idctWeights[4][2] * value
	s5 += idctWeights[5][2] * value
	s6 += idctWeights[6][2] * value
	s7 += idctWeights[7][2] * value
	value = values[3]
	s0 += idctWeights[0][3] * value
	s1 += idctWeights[1][3] * value
	s2 += idctWeights[2][3] * value
	s3 += idctWeights[3][3] * value
	s4 += idctWeights[4][3] * value
	s5 += idctWeights[5][3] * value
	s6 += idctWeights[6][3] * value
	s7 += idctWeights[7][3] * value
	value = values[4]
	s0 += idctWeights[0][4] * value
	s1 += idctWeights[1][4] * value
	s2 += idctWeights[2][4] * value
	s3 += idctWeights[3][4] * value
	s4 += idctWeights[4][4] * value
	s5 += idctWeights[5][4] * value
	s6 += idctWeights[6][4] * value
	s7 += idctWeights[7][4] * value
	value = values[5]
	s0 += idctWeights[0][5] * value
	s1 += idctWeights[1][5] * value
	s2 += idctWeights[2][5] * value
	s3 += idctWeights[3][5] * value
	s4 += idctWeights[4][5] * value
	s5 += idctWeights[5][5] * value
	s6 += idctWeights[6][5] * value
	s7 += idctWeights[7][5] * value
	value = values[6]
	s0 += idctWeights[0][6] * value
	s1 += idctWeights[1][6] * value
	s2 += idctWeights[2][6] * value
	s3 += idctWeights[3][6] * value
	s4 += idctWeights[4][6] * value
	s5 += idctWeights[5][6] * value
	s6 += idctWeights[6][6] * value
	s7 += idctWeights[7][6] * value
	value = values[7]
	s0 += idctWeights[0][7] * value
	s1 += idctWeights[1][7] * value
	s2 += idctWeights[2][7] * value
	s3 += idctWeights[3][7] * value
	s4 += idctWeights[4][7] * value
	s5 += idctWeights[5][7] * value
	s6 += idctWeights[6][7] * value
	s7 += idctWeights[7][7] * value
	return [8]float64{s0, s1, s2, s3, s4, s5, s6, s7}
}

func (d *decoder) assemble() (*Image, error) {
	img := &Image{Width: d.width, Height: d.height, AdobeTransform: d.adobe}
	for i := range d.comps {
		c := &d.comps[i]
		img.Components = append(img.Components, Plane{
			ID:      c.id,
			H:       c.h,
			V:       c.v,
			Samples: d.planeSamples(c),
		})
	}
	return img, nil
}

// planeSamples 把块缓冲整理成组件分辨率下的行主序平面，再放大到图像尺寸。
func (d *decoder) planeSamples(c *component) []byte {
	cw := (d.width*c.h + d.maxH - 1) / d.maxH
	ch := (d.height*c.v + d.maxV - 1) / d.maxV
	stride := c.blocksX * 8
	// 先裁掉每行块对齐的多余像素与末尾多余行。
	var plane []byte
	if cw == stride && ch == c.blocksY*8 {
		plane = c.buf
	} else {
		plane = make([]byte, cw*ch)
		for y := 0; y < ch; y++ {
			copy(plane[y*cw:(y+1)*cw], c.buf[y*stride:y*stride+cw])
		}
	}
	if c.h == d.maxH && c.v == d.maxV {
		return plane
	}
	out := make([]byte, d.width*d.height)
	for y := 0; y < d.height; y++ {
		sy := y * c.v / d.maxV
		if sy >= ch {
			sy = ch - 1
		}
		row := plane[sy*cw : sy*cw+cw]
		for x := 0; x < d.width; x++ {
			sx := x * c.h / d.maxH
			if sx >= cw {
				sx = cw - 1
			}
			out[y*d.width+x] = row[sx]
		}
	}
	return out
}

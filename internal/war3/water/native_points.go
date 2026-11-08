package water

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"unsafe"
)

var ErrNativePointUnknown = errors.New("原生运行点所需字段未证")

type NativePointUnknownError struct {
	Slot                uint32
	Required, KnownMask [7]uint32
}

func (e *NativePointUnknownError) Error() string {
	return fmt.Sprintf("%v：slot=%d required=%08x known=%08x", ErrNativePointUnknown, e.Slot, e.Required, e.KnownMask)
}
func (e *NativePointUnknownError) Unwrap() error { return ErrNativePointUnknown }

type NativePointRecord struct {
	Slot             uint32
	Words, KnownMask [7]uint32
	LastDiskIndex    uint32
	HasDiskSource    bool
}
type NativePointViewInfo struct {
	Key, SourceSHA, InitializationKey [32]byte
	Width, Height, PointCount         uint32
	OwnedBytes                        uint64
}
type NativePointLimits struct{ MaxWorkSteps uint64 }
type NativePointColdInput struct {
	SourceSHA                  [32]byte
	Width, Height, GroundCount uint32
	CenterX, CenterY           float32
	DiskPoints                 [][7]byte
	Limits                     NativePointLimits
}
type nativePointPage struct {
	records            [256]NativePointRecord
	key                [32]byte
	authorKey          [32]byte
	coverageGeneration uint64
	coverageOverride   [4]uint64
}
type NativePointView struct {
	specialGeneration            uint64
	authorKey                    [32]byte
	info                         NativePointViewInfo
	pages                        []*nativePointPage
	specialCoverage              *nativeSpecialCoverage
	specialKnown, specialCovered uint32
}
type NativePointWrite struct {
	SourceSlot, TargetSlot uint32
	Before, After          NativePointRecord
	DirtyMask              uint16
}
type NativePointPatch struct {
	Next                    *NativePointView
	Writes                  []NativePointWrite
	OwnedBytes, ExportBytes uint64
}

func nativePointBytes(pages uint64) uint64 {
	return uint64(unsafe.Sizeof(NativePointView{})) + pages*(8+uint64(unsafe.Sizeof(nativePointPage{})))
}

// 保留实际访问工作量上限，内存大小不参与准入。
func validNativeLimits(l NativePointLimits) bool {
	return l.MaxWorkSteps > 0
}

// 冷v11先OR真index再按低18位写槽；其余槽的作者字段保持未知。
func CompileNativePoints(in NativePointColdInput) (*NativePointView, error) {
	n := uint64(in.Width) * uint64(in.Height)
	if in.Width == 0 || in.Height == 0 || n > math.MaxUint32 || n != uint64(len(in.DiskPoints)) || !finite(in.CenterX) || !finite(in.CenterY) || in.SourceSHA == ([32]byte{}) || !validNativeLimits(in.Limits) {
		return nil, invalid("原生点冷输入、来源或预算无效")
	}
	pages := (n + 255) / 256
	if n > in.Limits.MaxWorkSteps {
		return nil, fmt.Errorf("%w：原生点冷构造工作量超限", ErrUnsupported)
	}
	v := &NativePointView{info: NativePointViewInfo{SourceSHA: in.SourceSHA, Width: in.Width, Height: in.Height, PointCount: uint32(n)}, pages: make([]*nativePointPage, int(pages))}
	for i := range v.pages {
		v.pages[i] = new(nativePointPage)
		for j := range v.pages[i].records {
			r := &v.pages[i].records[j]
			r.Slot = uint32(i*256 + j)
			// 此根保原reader未构建态的normal0；以后实际571F70事件另封新根。
			r.KnownMask[4], r.KnownMask[5], r.KnownMask[6] = math.MaxUint32, math.MaxUint32, math.MaxUint32
		}
	}
	for i, p := range in.DiskPoints {
		packed, e := nativePackedPoint(uint32(i)%in.Width, uint32(i)/in.Width, in.CenterX, in.CenterY)
		if e != nil {
			return nil, e
		}
		r := NativePointRecord{Slot: uint32(i) & 0x3ffff, LastDiskIndex: uint32(i), HasDiskSource: true, KnownMask: [7]uint32{math.MaxUint32, math.MaxUint32, math.MaxUint32 &^ 0xf0, 0xffff, math.MaxUint32, math.MaxUint32, math.MaxUint32}}
		r.Words[0] = packed | uint32(binary.LittleEndian.Uint16(p[:2])&0x3fff)
		r.Words[1] = uint32(binary.LittleEndian.Uint16(p[2:4]))<<18 | uint32(i)
		g := p[4] & 15
		if uint32(g) >= in.GroundCount {
			g = 0
		}
		r.Words[2] = uint32(0xe0|g) | uint32(p[5])<<8 | uint32(p[6])<<16
		r.Words[3] = nativeFlags(p)
		v.pages[r.Slot>>8].records[byte(r.Slot)] = r
	}
	v.specialKnown = uint32(min(n, uint64(1<<18)))
	var b [20]byte
	binary.LittleEndian.PutUint32(b[:], in.Width)
	binary.LittleEndian.PutUint32(b[4:], in.Height)
	binary.LittleEndian.PutUint32(b[8:], math.Float32bits(in.CenterX))
	binary.LittleEndian.PutUint32(b[12:], math.Float32bits(in.CenterY))
	binary.LittleEndian.PutUint32(b[16:], in.GroundCount)
	v.info.InitializationKey = sha256.Sum256(append(append([]byte("R14/5B07C0/v11/1"), in.SourceSHA[:]...), b[:]...))
	for _, p := range v.pages {
		sealNativePage(p)
	}
	v.seal()
	return v, nil
}
func nativePackedPoint(x, y uint32, cx, cy float32) (uint32, error) {
	var a [2]uint32
	for i, q := range [2]uint32{x, y} {
		origin := [2]float32{cx, cy}[i]
		t, e := nativeTruncate(nativeMul(nativeAdd(nativeAdd(nativeMul(nativeInt(int64(q)), nativeInt(128)), native32(origin)), nativeInt(32768)), native32(1.0/128)))
		if e != nil {
			return 0, e
		}
		a[i] = uint32(t)
	}
	return (a[1] | a[0]<<9) << 14, nil
}
func nativeFlags(p [7]byte) uint32 {
	var f uint32
	if p[4]&0x10 != 0 {
		f |= 2
	}
	if p[4]&0x20 != 0 {
		f |= 4
	}
	if p[4]&0x40 != 0 {
		f |= 0x10
	}
	if p[4]&0x80 != 0 {
		f |= 0x40
	}
	if p[3]&0x40 != 0 {
		f |= 0x80
	}
	return f
}
func sealNativePage(p *nativePointPage) {
	h := sha256.New()
	var b [68]byte
	for _, r := range p.records {
		at := 0
		for _, a := range [2][7]uint32{r.Words, r.KnownMask} {
			for _, w := range a {
				binary.LittleEndian.PutUint32(b[at:], w)
				at += 4
			}
		}
		binary.LittleEndian.PutUint32(b[56:], r.Slot)
		binary.LittleEndian.PutUint32(b[60:], r.LastDiskIndex)
		b[64] = 0
		if r.HasDiskSource {
			b[64] = 1
		}
		h.Write(b[:65])
	}
	copy(p.key[:], h.Sum(nil))
	ah := sha256.New()
	for _, r := range p.records {
		for i, m := range [4]uint32{0x3fff, 0xfffc0000, 0x00ffff0f, 0xd6} {
			var b [8]byte
			known := r.KnownMask[i] & m
			binary.LittleEndian.PutUint32(b[:], r.Words[i]&known)
			binary.LittleEndian.PutUint32(b[4:], known)
			ah.Write(b[:])
		}
	}
	copy(p.authorKey[:], ah.Sum(nil))
}
func (v *NativePointView) seal() {
	h := sha256.New()
	h.Write([]byte("R14/NativePoints/1"))
	h.Write(v.info.InitializationKey[:])
	ah := sha256.New()
	ah.Write([]byte("R14/NativeAuthor/1"))
	ah.Write(v.info.InitializationKey[:])
	for _, p := range v.pages {
		h.Write(p.key[:])
		ah.Write(p.authorKey[:])
		if v.specialCoverage != nil {
			var mask [32]byte
			if p.coverageGeneration == v.specialGeneration {
				for i, w := range p.coverageOverride {
					binary.LittleEndian.PutUint64(mask[i*8:], w)
				}
			}
			h.Write(mask[:])
		}
	}
	if v.specialCoverage != nil {
		h.Write(v.specialCoverage.key[:])
	}
	copy(v.info.Key[:], h.Sum(nil))
	copy(v.authorKey[:], ah.Sum(nil))
	v.info.OwnedBytes = nativePointBytes(uint64(len(v.pages))) + nativeSpecialCoverageBytes(v.specialCoverage)
}
func (v *NativePointView) Info() NativePointViewInfo {
	if v == nil {
		return NativePointViewInfo{}
	}
	return v.info
}
func (v *NativePointView) Record(slot uint32) (NativePointRecord, error) {
	if v == nil || slot >= v.info.PointCount {
		return NativePointRecord{}, invalid("原生物理点越界")
	}
	p := v.pages[slot>>8]
	r := p.records[byte(slot)]
	if c := v.specialCoverage; c != nil && (p.coverageGeneration != v.specialGeneration || p.coverageOverride[byte(slot)>>6]&(uint64(1)<<(slot&63)) == 0) {
		r.Words[3] &^= 0x08
		if c.covered(slot) {
			r.Words[3] |= 0x08
		}
		r.KnownMask[3] |= 0x08
	}
	return r, nil
}
func (v *NativePointView) Require(slot uint32, mask [7]uint32) (NativePointRecord, error) {
	r, e := v.Record(slot)
	if e != nil {
		return r, e
	}
	for i, m := range mask {
		if r.KnownMask[i]&m != m {
			return NativePointRecord{}, &NativePointUnknownError{slot, mask, r.KnownMask}
		}
	}
	return r, nil
}
func (v *NativePointView) WriterID(slot uint32) (uint32, error) {
	r, e := v.Require(slot, [7]uint32{0, 0x3ffff})
	if e != nil {
		return 0, e
	}
	return r.Words[1] & 0x3ffff, nil
}
func (v *NativePointView) PackedXY(slot uint32) ([2]float32, error) {
	r, e := v.Require(slot, [7]uint32{0xffffc000})
	if e != nil {
		return [2]float32{}, e
	}
	p := r.Words[0]
	return [2]float32{math.Float32frombits(0x47800000|(p>>9&0x7fc000)) - 98304, math.Float32frombits(0x47800000|(p&0x7fc000)) - 98304}, nil
}

// ProjectAuthor仅证明调用方实际使用的原7B位；未请求位保持占位，禁止当完整Before/保存使用。
func (v *NativePointView) ProjectAuthor(slot uint32, mask [7]byte) ([7]byte, error) {
	if v == nil || slot >= v.info.PointCount {
		return [7]byte{}, invalid("原生物理点越界")
	}
	page := v.pages[slot>>8]
	p, unknown := projectNativeAuthor(&page.records[byte(slot)], mask)
	if unknown != nil {
		// 运行覆盖位不参与作者投影，未知错误仍须带上 Record 所见的已知位。
		if v.specialCoverage != nil && (page.coverageGeneration != v.specialGeneration || page.coverageOverride[byte(slot)>>6]&(uint64(1)<<(slot&63)) == 0) {
			unknown.KnownMask[3] |= 0x08
		}
		return p, unknown
	}
	return p, nil
}
func ProjectNativeAuthor(r NativePointRecord, mask [7]byte) ([7]byte, error) {
	p, unknown := projectNativeAuthor(&r, mask)
	if unknown != nil {
		return p, unknown
	}
	return p, nil
}

// projectNativeAuthor只借读本次投影所需的记录字段，不保留或改写记录。
func projectNativeAuthor(r *NativePointRecord, mask [7]byte) ([7]byte, *NativePointUnknownError) {
	flags := uint32(mask[4])
	need := [7]uint32{
		uint32(mask[0]) | uint32(mask[1]&0x3f)<<8,
		(uint32(mask[2]) | uint32(mask[3]&0x3f)<<8) << 18,
		uint32(mask[4]&15) | uint32(mask[5])<<8 | uint32(mask[6])<<16,
		(flags&0x30)>>3 | (flags&0x40)>>2 | (flags&0x80)>>1 | uint32(mask[3]&0x40)<<1,
	}
	for i, m := range need[:4] {
		if m != 0 && r.KnownMask[i]&m != m {
			return [7]byte{}, &NativePointUnknownError{r.Slot, need, r.KnownMask}
		}
	}
	var p [7]byte
	if m := need[0]; m != 0 {
		height := r.Words[0] & m
		p[0], p[1] = byte(height), byte(height>>8)
	}
	if m := need[1]; m != 0 {
		height := (r.Words[1] & m) >> 18
		p[2], p[3] = byte(height), byte(height>>8)
	}
	if m := need[2]; m != 0 {
		material := r.Words[2] & m
		p[4], p[5], p[6] = byte(material), byte(material>>8), byte(material>>16)
	}
	if m := need[3]; m != 0 {
		flags := byte(r.Words[3] & m)
		p[3] |= (flags & 0x80) >> 1
		p[4] |= (flags&0x06)<<3 | (flags&0x10)<<2 | (flags&0x40)<<1
	}
	return p, nil
}
func nativeAuthor(r *NativePointRecord) (p [7]byte) {
	binary.LittleEndian.PutUint16(p[:2], uint16(r.Words[0]&0x3fff))
	binary.LittleEndian.PutUint16(p[2:4], uint16(r.Words[1]>>18))
	if r.Words[3]&0x80 != 0 {
		p[3] |= 0x40
	}
	p[4] = byte(r.Words[2] & 15)
	for _, q := range [4][2]uint32{{2, 0x10}, {4, 0x20}, {0x10, 0x40}, {0x40, 0x80}} {
		if r.Words[3]&q[0] != 0 {
			p[4] |= byte(q[1])
		}
	}
	p[5], p[6] = byte(r.Words[2]>>8), byte(r.Words[2]>>16)
	return
}
func (v *NativePointView) AuthorPoint(slot uint32) ([7]byte, error) {
	return v.ProjectAuthor(slot, [7]byte{255, 255, 255, 255, 255, 255, 255})
}
func (v *NativePointView) HasWaterFlag() (bool, error) {
	var unknown error
	for i := uint32(0); v != nil && i < v.info.PointCount; i++ {
		r, e := v.Require(i, [7]uint32{0, 0, 0, 0x10})
		if e != nil {
			if !errors.Is(e, ErrNativePointUnknown) {
				return false, e
			}
			if unknown == nil {
				unknown = e
			}
			continue
		}
		if r.Words[3]&0x10 != 0 {
			return true, nil
		}
	}
	if v == nil {
		return false, invalid("原生点视图为空")
	}
	return false, unknown
}

// EncodeAuthor保原ID、packed、normal与未知padding，只替换七字节确切对应的位。
func (v *NativePointView) EncodeAuthor(slot uint32, p [7]byte) (NativePointRecord, error) {
	r, e := v.Record(slot)
	if e != nil {
		return r, e
	}
	return EncodeNativeAuthor(r, p), nil
}
func EncodeNativeAuthor(r NativePointRecord, p [7]byte) NativePointRecord {
	r.Words[0] = r.Words[0]&^0x3fff | uint32(binary.LittleEndian.Uint16(p[:2])&0x3fff)
	r.KnownMask[0] |= 0x3fff
	r.Words[1] = r.Words[1]&0x3ffff | uint32(binary.LittleEndian.Uint16(p[2:4])&0x3fff)<<18
	r.KnownMask[1] |= 0xfffc0000
	r.Words[2] = r.Words[2]&0xff0000f0 | uint32(p[4]&15) | uint32(p[5])<<8 | uint32(p[6])<<16
	r.KnownMask[2] |= 0x00ffff0f
	r.Words[3] = r.Words[3]&^0xd6 | nativeFlags(p)
	r.KnownMask[3] |= 0xd6
	return r
}

package water

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"unsafe"
)

// NativeSpecialRange只描述5F2DF0真正置位的cell；不含模型裁剪或作者7B。
type NativeSpecialRange struct{ X0, Y0, X1, Y1 int32 }
type NativeSpecialCoverageInfo struct {
	NativeKey, CoverageKey                        [32]byte
	PointCount, KnownFlagSlots, KnownCoveredSlots uint32
}
type nativeSpecialCoverage struct {
	bits  []uint64
	key   [32]byte
	count uint32
}

func (c *nativeSpecialCoverage) covered(slot uint32) bool {
	return c != nil && c.bits[slot>>6]&(uint64(1)<<(slot&63)) != 0
}
func nativeSpecialCoverageBytes(c *nativeSpecialCoverage) uint64 {
	if c == nil {
		return 0
	}
	return uint64(unsafe.Sizeof(*c)) + uint64(cap(c.bits))*8
}
func (v *NativePointView) SpecialCoverageInfo() NativeSpecialCoverageInfo {
	if v == nil {
		return NativeSpecialCoverageInfo{}
	}
	i := NativeSpecialCoverageInfo{NativeKey: v.info.Key, PointCount: v.info.PointCount, KnownFlagSlots: v.specialKnown, KnownCoveredSlots: v.specialCovered}
	if v.specialCoverage != nil {
		i.CoverageKey = v.specialCoverage.key
	}
	return i
}

// WithSpecialCoverage只在真实5F2DF0调用时使用：全clear建立mask08已知0，再按原范围set。
func (v *NativePointView) WithSpecialCoverage(ranges []NativeSpecialRange, limits NativePointLimits) (*NativePointView, error) {
	if v == nil || !validNativeLimits(limits) {
		return nil, invalid("special覆盖缺真实Native或预算")
	}
	if v.specialGeneration == ^uint64(0) {
		return nil, invalid("special覆盖代次耗尽")
	}
	words := (uint64(v.info.PointCount) + 63) / 64
	bytes := uint64(unsafe.Sizeof(NativePointView{})) + uint64(len(v.pages))*8 + uint64(unsafe.Sizeof(nativeSpecialCoverage{})) + words*8
	if v.info.OwnedBytes > limits.MaxOwnedBytes || bytes > limits.MaxOwnedBytes-v.info.OwnedBytes {
		return nil, fmt.Errorf("%w：special覆盖旧新峰值超限", ErrUnsupported)
	}
	work := uint64(v.info.PointCount)
	for _, r := range ranges {
		if r.X0 < 0 || r.Y0 < 0 || r.X1 < r.X0 || r.Y1 < r.Y0 || uint32(r.X1) >= v.info.Width-1 || uint32(r.Y1) >= v.info.Height-1 {
			return nil, invalid("special覆盖范围无效")
		}
		area := uint64(int64(r.X1)-int64(r.X0)+1) * uint64(int64(r.Y1)-int64(r.Y0)+1)
		if area > limits.MaxWorkSteps || work > limits.MaxWorkSteps-area {
			return nil, fmt.Errorf("%w：special真实clear/set工作超限", ErrUnsupported)
		}
		work += area
	}
	if work > limits.MaxWorkSteps {
		return nil, fmt.Errorf("%w：special全clear工作超限", ErrUnsupported)
	}
	c := &nativeSpecialCoverage{bits: make([]uint64, words)}
	for _, r := range ranges {
		for x := r.X0; x <= r.X1; x++ {
			for y := r.Y0; y <= r.Y1; y++ {
				slot := uint32(y)*v.info.Width + uint32(x)
				bit := uint64(1) << (slot & 63)
				if c.bits[slot>>6]&bit == 0 {
					c.bits[slot>>6] |= bit
					c.count++
				}
			}
		}
	}
	h := sha256.New()
	h.Write([]byte("R15/5F2DF0/mask08/1"))
	var b [8]byte
	for _, word := range c.bits {
		binary.LittleEndian.PutUint64(b[:], word)
		h.Write(b[:])
	}
	copy(c.key[:], h.Sum(nil))
	n := *v
	n.specialGeneration++
	n.pages = append([]*nativePointPage(nil), v.pages...)
	n.specialCoverage = c
	n.specialKnown = v.info.PointCount
	n.specialCovered = c.count
	n.seal()
	return &n, nil
}

package water

import (
	"fmt"
	"math"
	"unsafe"
)

// NativeSemanticEqual对应6085E0的真实短路次序；display/stamp/padding不在比较域。
func NativeSemanticEqual(a, b NativePointRecord) (bool, error) {
	need := func(word int, mask uint32) error {
		for _, r := range []NativePointRecord{a, b} {
			if r.KnownMask[word]&mask != mask {
				var required [7]uint32
				required[word] = mask
				return &NativePointUnknownError{r.Slot, required, r.KnownMask}
			}
		}
		return nil
	}
	for _, part := range [][2]uint32{{1, 0x3ffff}, {2, 15}, {2, 0x1f00}, {3, 0xffff}, {0, 0xff800000}, {0, 0x007fc000}, {0, 0x3fff}} {
		word, mask := int(part[0]), part[1]
		if e := need(word, mask); e != nil {
			return false, e
		}
		if (a.Words[word]^b.Words[word])&mask != 0 {
			return false, nil
		}
	}
	// packed坐标与rawGround均为有限且一一对应的量化值，原解码浮点相等等价于word0相等。
	for word := 4; word <= 6; word++ {
		if e := need(word, 0xffffffff); e != nil {
			return false, e
		}
		if math.Float32frombits(a.Words[word]) != math.Float32frombits(b.Words[word]) {
			return false, nil
		}
	}
	for _, part := range [][2]uint32{{2, 0x000f0000}, {2, 0x00f00000}, {2, 0x0000e000}, {1, 0xfffc0000}} {
		word, mask := int(part[0]), part[1]
		if e := need(word, mask); e != nil {
			return false, e
		}
		if (a.Words[word]^b.Words[word])&mask != 0 {
			return false, nil
		}
	}
	return true, nil
}

type NativePointNormal struct {
	Slot   uint32
	Normal [3]float32
}

// WithNormals仅承接实际571F70/571CE0已执行的物理槽写；不在作者或预解析阶段抢生产。
func (v *NativePointView) WithNormals(values []NativePointNormal, limits NativePointLimits) (*NativePointView, error) {
	if v == nil || uint64(len(values)) > limits.MaxWorkSteps {
		return nil, invalid("normal生产输入或工作量无效")
	}
	workspace := uint64(len(values)) * uint64(unsafe.Sizeof(NativePointWrite{}))
	if v.info.OwnedBytes > limits.MaxOwnedBytes || workspace > limits.MaxOwnedBytes-v.info.OwnedBytes {
		return nil, fmt.Errorf("%w：normal写目录超预算", ErrUnsupported)
	}
	writes := make([]NativePointWrite, 0, len(values))
	for _, n := range values {
		r, e := v.Record(n.Slot)
		if e != nil {
			return nil, e
		}
		after := r
		for i, z := range n.Normal {
			if !finite(z) {
				return nil, fmt.Errorf("%w：normal实际生产非有限", ErrUnsupported)
			}
			after.Words[i+4] = math.Float32bits(z)
			after.KnownMask[i+4] = 0xffffffff
		}
		if r != after {
			writes = append(writes, NativePointWrite{SourceSlot: n.Slot, TargetSlot: n.Slot, Before: r, After: after})
		}
	}
	limits.MaxOwnedBytes -= workspace
	p, e := v.Apply(writes, limits)
	return p.Next, e
}

func (v *NativePointView) AuthorKey() [32]byte {
	if v == nil {
		return [32]byte{}
	}
	return v.authorKey
}

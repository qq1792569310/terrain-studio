package render

import (
	"bytes"
	"encoding/binary"
	"math"
)

func referenceCompare20(a, b modelRecord20) int {
	aw, bw := a.bytes(), b.bytes()
	u := func(x [20]byte, at int) uint32 { return binary.LittleEndian.Uint32(x[at:]) }
	af, bf := u(aw, 4)&3, u(bw, 4)&3
	if (af == 3) != (bf == 3) {
		if af == 3 {
			return -1
		}
		return 1
	}
	if af&2 != 0 || bf&2 != 0 {
		if af&2 == 0 {
			return 1
		}
		if bf&2 == 0 {
			return -1
		}
		if a.sourceGeo != b.sourceGeo {
			if a.sourceGeo < b.sourceGeo {
				return -1
			}
			return 1
		}
		if u(aw, 12) != u(bw, 12) {
			if u(aw, 12) < u(bw, 12) {
				return -1
			}
			return 1
		}
	} else {
		if a.descriptor[3] != b.descriptor[3] {
			if a.descriptor[3] < b.descriptor[3] {
				return -1
			}
			return 1
		}
		ad, bd := a.descriptor.bytes(), b.descriptor.bytes()
		if c := bytes.Compare(ad[:], bd[:]); c != 0 {
			if c < 0 {
				return -1
			}
			return 1
		}
		if a.sourceGeo <= b.sourceGeo {
			return -1
		}
		return 1
	}
	if a.descriptor[3] != b.descriptor[3] {
		if a.descriptor[3] < b.descriptor[3] {
			return -1
		}
		return 1
	}
	ad, bd := a.descriptor.bytes(), b.descriptor.bytes()
	if bytes.Compare(ad[:], bd[:]) <= 0 {
		return -1
	}
	return 1
}
func referenceCompare24(a, b modelRecord24) int {
	ab, bb := a.bytes(), b.bytes()
	priorityA, priorityB := int32(binary.LittleEndian.Uint32(ab[4:])), int32(binary.LittleEndian.Uint32(bb[4:]))
	if priorityA < priorityB {
		return -1
	}
	if priorityA > priorityB {
		return 1
	}
	if math.Float32frombits(binary.LittleEndian.Uint32(ab[8:])) >= math.Float32frombits(binary.LittleEndian.Uint32(bb[8:])) {
		return -1
	}
	return 1
}

// 冻结参考来自同SHA KKWE的471900/46E010/4CE890；独立按byte正文实现，
// 不调用当前descriptor、packed、queue或normal helper生成期望。
func referenceNativePacked(geoa uint32, definition, lut [3]byte, layer byte) uint32 {
	b := [4]byte{byte(geoa), byte(geoa >> 8), byte(geoa >> 16), byte(geoa >> 24)}
	for c := 0; c < 3; c++ {
		instance := int(definition[2-c]) * int(lut[2-c]) / 255
		b[c] = byte((int(b[c])*instance + 255) >> 8)
	}
	b[3] = byte(int(b[3]) * int(layer) / 255)
	return binary.LittleEndian.Uint32(b[:])
}
func referenceDescriptor(filter, shading, texture uint32, opacity byte) [24]byte {
	blend := uint32(0)
	switch filter {
	case 1:
		blend = 1
	case 2:
		blend = 2
	case 3, 4:
		blend = 3
	case 5:
		blend = 4
	case 6:
		blend = 5
	}
	mask := uint32(0)
	for _, pair := range [][2]uint32{{16, 16}, {32, 2}, {64, 4}, {128, 8}} {
		if shading&pair[0] != 0 {
			mask |= pair[1]
		}
	}
	if filter == 2 {
		mask |= 8
	}
	if filter >= 3 && filter <= 6 {
		mask |= 10
	}
	if opacity != 0 && opacity != 255 && blend < 2 {
		blend = 2
	}
	var out [24]byte
	for i, w := range []uint32{mask, 1, 0, texture, 0, blend} {
		binary.LittleEndian.PutUint32(out[4*i:], w)
	}
	return out
}
func referenceNormalInverse(m [12]float32) ([9]float32, bool) {
	// 通过三个列向量的叉积构造逆转置，独立于生产展开的九cofactor排列。
	x, y, z := [3]float64{float64(m[0]), float64(m[1]), float64(m[2])}, [3]float64{float64(m[3]), float64(m[4]), float64(m[5])}, [3]float64{float64(m[6]), float64(m[7]), float64(m[8])}
	cross := func(a, b [3]float64) [3]float64 {
		return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
	}
	columns := [3][3]float64{cross(y, z), cross(z, x), cross(x, y)}
	det := x[0]*columns[0][0] + x[1]*columns[0][1] + x[2]*columns[0][2]
	var out [9]float32
	if det == 0 {
		return out, true
	}
	for c, v := range columns {
		for r, n := range v {
			out[3*c+r] = float32(n / det)
			if math.IsInf(float64(out[3*c+r]), 0) {
				return [9]float32{}, true
			}
		}
	}
	return out, false
}

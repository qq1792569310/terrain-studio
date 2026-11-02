package render

import (
	"reflect"
	"testing"
)

func TestR86apNativeDescriptorOrdering(t *testing.T) {
	// 独立R3参考仍按原24B的LE编码比较；覆盖高位、字节进位、前缀与相等-1。
	values := []uint32{0, 1, 0xff, 0x100, 0x80000000, 0xffffffff}
	for word := 0; word < 6; word++ {
		for _, av := range values {
			for _, bv := range values {
				for flags := uint32(0); flags < 4; flags++ {
					a := modelRecord20{words: [5]uint32{11, flags, 7, 2, 23}, sourceGeo: 9, descriptor: nativeDescriptor{0x100, 1, 0, 88, 0x80000000, 1}}
					b := a
					a.descriptor[word], b.descriptor[word] = av, bv
					if got, want := compare20(a, b), referenceCompare20(a, b); got != want {
						t.Fatalf("word=%d flags=%d a=%x b=%x，比较=%d，原字节参考=%d", word, flags, av, bv, got, want)
					}
				}
			}
		}
	}
	// 同CRT实际走排序闭包；整记录而非仅token相同，证明描述字节和附带字段仍随原次序。
	q := make([]modelRecord20, 257)
	indices := make([]int, len(q))
	for i := range q {
		q[i] = modelRecord20{words: [5]uint32{uint32(i), uint32(i % 4), uint32(i % 3), uint32(i % 5), uint32(i + 700)}, sourceGeo: uint32(i % 7), descriptor: nativeDescriptor{values[i%len(values)], 1, uint32(i % 2), uint32(i % 3), values[(i+2)%len(values)], 1}, layer: i}
		indices[i] = i
	}
	referenceCRT(indices, func(a, b int) int { return referenceCompare20(q[a], q[b]) })
	got := sorted20(q)
	for i, at := range indices {
		if !reflect.DeepEqual(got[i], q[at]) {
			t.Fatalf("完整排序记录%d不等于独立CRT参考%d", i, at)
		}
	}
}

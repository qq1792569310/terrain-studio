package mdx

import (
	"encoding/binary"
	"math"
	"testing"
)

// 独立内存解释器来自466970/4BA760冻结asm，以原48B字节装载和保存，未调用生产平均核。
func r3GroupReference(body []byte, ids []uint32) []byte {
	out := make([]byte, 48)
	load := func(slot uint32, c int) float64 {
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(body[int(slot)*48+c*4:])))
	}
	store := func(c int, v float64) { binary.LittleEndian.PutUint32(out[c*4:], math.Float32bits(float32(v))) }
	for c := 0; c < 12; c++ {
		register := load(ids[0], c)
		switch len(ids) {
		case 1:
			copy(out[c*4:c*4+4], body[int(ids[0])*48+c*4:])
			continue
		case 2:
			register = load(ids[1], c) + register
			register *= .5
		case 3:
			register += load(ids[2], c)
			register += load(ids[1], c)
			register *= float64(math.Float32frombits(0x3eaaaaaa))
		default:
			for k := 1; k < len(ids); k++ {
				store(c, register+load(ids[k], c))
				register = float64(math.Float32frombits(binary.LittleEndian.Uint32(out[c*4:])))
			}
			inverse := 1 / float64(float32(len(ids)))
			if c != 11 {
				inverse = float64(float32(inverse))
			}
			register *= inverse
		}
		store(c, register)
	}
	return out
}

func TestR3ClassicGroupNativeBranches(t *testing.T) {
	bones := make([]ClassicMatrix48, 7)
	raw := make([]byte, 7*48)
	values := []float32{1.0000001, 1e10, -1e10, math.SmallestNonzeroFloat32, 123.12345, -7.25, .33333334}
	for b := range bones {
		for c := range bones[b] {
			bones[b][c] = values[(b+c)%len(values)]
			binary.LittleEndian.PutUint32(raw[b*48+c*4:], math.Float32bits(bones[b][c]))
		}
	}
	for _, ids := range [][]uint32{{0}, {1, 0}, {0, 1, 2}, {0, 1, 2, 3}, {0, 1, 2, 3, 4, 5, 6}, {0, 0, 1, 2}} {
		t.Run(string(rune('0'+len(ids))), func(t *testing.T) {
			out, e := classicGroup(bones, ids)
			if e != nil {
				t.Fatal(e)
			}
			want := r3GroupReference(raw, ids)
			for c, v := range out {
				if math.Float32bits(v) != binary.LittleEndian.Uint32(want[c*4:]) {
					t.Fatalf("成员%v分量%d got=%08x want=%08x", ids, c, math.Float32bits(v), binary.LittleEndian.Uint32(want[c*4:]))
				}
			}
		})
	}
	if _, e := classicGroup(bones, nil); e == nil {
		t.Fatal("空组未拒绝")
	}
	if _, e := classicGroup(bones, []uint32{7}); e == nil {
		t.Fatal("越界成员未拒绝")
	}
}

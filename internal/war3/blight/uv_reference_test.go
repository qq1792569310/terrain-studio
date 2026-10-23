package blight

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"strconv"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 图案期望为手写查表；不调用生产packedUV建立期望。
func r7ReferencePacked(mask, variation uint8, extended bool) uint32 {
	normal := [16]uint32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 0}
	wide := [16]uint32{0x100, 0x101, 0x102, 0x103, 0x104, 0x105, 0x106, 0x107, 0x108, 0x109, 0x10a, 0x10b, 0x10c, 0x10d, 0x10e, 0x300}
	if mask == 15 {
		normal[15] = [32]uint32{0, 15, 0, 15, 0, 15, 0, 15, 0, 15, 0, 15, 0, 15, 0, 15, 0, 15, 0, 15, 0, 15, 0, 15, 0, 15, 0, 15, 0, 15, 0, 15}[variation]
		wide[15] = [32]uint32{0x300, 0x301, 0x302, 0x303, 0x304, 0x305, 0x306, 0x307, 0x308, 0x309, 0x30a, 0x30b, 0x30c, 0x30d, 0x30e, 0x30f, 0x10f, 0x100, 0x300, 0x301, 0x302, 0x303, 0x304, 0x305, 0x306, 0x307, 0x308, 0x309, 0x30a, 0x30b, 0x30c, 0x30d}[variation]
	}
	if extended {
		return wide[mask]
	}
	return normal[mask]
}

// 参考端以独立有理数图格边界构造四角，再一次落float32；
// 不是生产函数的中间值回读。固定输入分母均为二次幂，RNE/64下精确。
func r7ReferenceUV(p uint32, quality uint8) [4]cliff.Vec2 {
	fraction := func(a, b int64) *big.Rat { return new(big.Rat).SetFrac64(a, b) }
	add := func(a, b *big.Rat) *big.Rat { return new(big.Rat).Add(a, b) }
	sub := func(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }
	den := int64(4)
	if p&0x100 != 0 {
		den = 8
	}
	size := int64(64)
	if quality == 1 {
		size = 32
	}
	u0 := fraction(int64(p&3), den)
	if p&0x200 != 0 {
		u0 = add(u0, fraction(1, 2))
	}
	v0 := fraction(int64((p>>2)&63), 4)
	left, right := add(u0, fraction(1, den*size)), sub(add(u0, fraction(1, den)), fraction(1, den*size))
	top, bottom := add(v0, fraction(1, 4*size)), sub(add(v0, fraction(1, 4)), fraction(1, 4*size))
	var out [4]cliff.Vec2
	for i, pair := range [4][2]*big.Rat{{left, bottom}, {right, bottom}, {left, top}, {right, top}} {
		for a, r := range pair {
			f, _ := new(big.Float).SetPrec(64).SetMode(big.ToNearestEven).SetRat(r).Float32()
			out[i][a] = f
		}
	}
	return out
}
func TestR7BlightMaskVariationUVReference(t *testing.T) {
	for _, extended := range []bool{false, true} {
		for _, quality := range []uint8{0, 1} {
			for mask := uint8(0); mask < 16; mask++ {
				for variation := uint8(0); variation < 32; variation++ {
					name := fmt.Sprintf("mode%t/q%d/m%d/v%d", extended, quality, mask, variation)
					t.Run(name, func(t *testing.T) {
						p := r7ReferencePacked(mask, variation, extended)
						if got := packedUV(mask, variation, extended); got != p {
							t.Fatalf("图案 got=%x want=%x", got, p)
						}
						got, want := quadUV(p, quality), r7ReferenceUV(p, quality)
						for i := range got {
							for a := range got[i] {
								if math.Float32bits(got[i][a]) != math.Float32bits(want[i][a]) {
									t.Fatalf("角%d轴%d got=%08x want=%08x", i, a, math.Float32bits(got[i][a]), math.Float32bits(want[i][a]))
								}
							}
						}
					})
				}
			}
		}
	}
	var fixed struct {
		Source  string `json:"source"`
		Vectors []struct {
			Mask, Variation, Quality uint8
			Extended                 bool
			Packed                   uint32
			BLBits                   [2]string
		} `json:"vectors"`
	}
	data, e := os.ReadFile("testdata/kkwe-blight-reference-r0.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(data, &fixed); e != nil || fixed.Source == "" || len(fixed.Vectors) < 8 {
		t.Fatal("手写固定位证书缺失", e)
	}
	for _, v := range fixed.Vectors {
		p := packedUV(v.Mask, v.Variation, v.Extended)
		if p != v.Packed {
			t.Fatal("手写packed证书", v, p)
		}
		uv := quadUV(p, v.Quality)
		for a, text := range v.BLBits {
			bits, e := strconv.ParseUint(text, 16, 32)
			if e != nil || math.Float32bits(uv[0][a]) != uint32(bits) {
				t.Fatal("手写BL位证书", v, uv[0], e)
			}
		}
	}
}

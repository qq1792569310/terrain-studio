package mdx

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestR69GameSmallGroupNativeBranches(t *testing.T) {
	matrixFromBits := func(words [12]uint32) (out ClassicMatrix48) {
		for i, word := range words {
			out[i] = math.Float32frombits(word)
		}
		return out
	}
	checkBits := func(t *testing.T, label string, got ClassicMatrix48, want [12]uint32) {
		t.Helper()
		for i, value := range got {
			if bits := math.Float32bits(value); bits != want[i] {
				t.Fatalf("%s分量%d got=%08x want=%08x", label, i, bits, want[i])
			}
		}
	}
	t.Run("all_twelve_words_native_n2_n3", func(t *testing.T) {
		a := matrixFromBits([12]uint32{0x7f000000, 0xff000000, 0x3f800000, 0xc0000000, 0x40800000, 0xc1000000, 0x41800000, 0xc2000000, 0x42800000, 0x43000000, 0xc3800000, 0x44000000})
		// 有限输入的首两字先加成正负Inf，其余十字独立定位各通道和末字。
		n2Want := [12]uint32{0x7f800000, 0xff800000, 0x3f800000, 0xc0000000, 0x40800000, 0xc1000000, 0x41800000, 0xc2000000, 0x42800000, 0x43000000, 0xc3800000, 0x44000000}
		n2, err := classicGroupForNodeDomain([]ClassicMatrix48{a, a}, []uint32{0, 1}, ClassicNodeGameArithmetic)
		if err != nil {
			t.Fatal(err)
		}
		checkBits(t, "Game N2全12字", n2, n2Want)
		bones := []ClassicMatrix48{
			matrixFromBits([12]uint32{0x4b800000, 0xcb800000, 0x3f800000, 0x40000000, 0xc0400000, 0x40800000, 0x40a00000, 0xc0c00000, 0x40e00000, 0x41000000, 0xc1100000, 0x41200000}),
			matrixFromBits([12]uint32{0x3f800000, 0xbf800000, 0x3f800000, 0x40000000, 0xc0400000, 0x40800000, 0x40a00000, 0xc0c00000, 0x40e00000, 0x41000000, 0xc1100000, 0x41200000}),
			matrixFromBits([12]uint32{0xcb800000, 0x4b800000, 0x3f800000, 0x40000000, 0xc0400000, 0x40800000, 0x40a00000, 0xc0c00000, 0x40e00000, 0x41000000, 0xc1100000, 0x41200000}),
		}
		// 事前按B+A、再C、末乘3eaaaaaa冻结，首两字不能沿Legacy重排。
		n3Want := [12]uint32{0x00000000, 0x00000000, 0x3f7fffff, 0x3fffffff, 0xc03fffff, 0x407fffff, 0x409fffff, 0xc0bfffff, 0x40dfffff, 0x40ffffff, 0xc10fffff, 0x411fffff}
		n3, err := classicGroupForNodeDomain(bones, []uint32{0, 1, 2}, ClassicNodeGameArithmetic)
		if err != nil {
			t.Fatal(err)
		}
		checkBits(t, "Game N3全12字", n3, n3Want)
	})
	t.Run("member_order_duplicates_and_frozen_factors", func(t *testing.T) {
		bones := []ClassicMatrix48{{9: 16777216}, {9: 1}, {9: -16777216}}
		for _, tc := range []struct {
			name    string
			members []uint32
			want    [12]uint32
		}{
			{"三成员原序", []uint32{0, 1, 2}, [12]uint32{9: 0x00000000}},
			{"三成员另一顺序", []uint32{0, 2, 1}, [12]uint32{9: 0x3eaaaaaa}},
			{"三成员重复槽", []uint32{0, 0, 2}, [12]uint32{9: 0x4aaaaaaa}},
			{"三成员冻结因子", []uint32{1, 1, 1}, [12]uint32{9: 0x3f7fffff}},
			{"两成员重复槽", []uint32{1, 1}, [12]uint32{9: 0x3f800000}},
		} {
			got, err := classicGroupForNodeDomain(bones, tc.members, ClassicNodeGameArithmetic)
			if err != nil {
				t.Fatal(tc.name, err)
			}
			checkBits(t, tc.name, got, tc.want)
		}
	})
	t.Run("internal_ieee_and_signed_zero", func(t *testing.T) {
		huge := math.Float32frombits(0x7f000000)
		for _, members := range [][]uint32{{0, 1}, {0, 1, 2}} {
			positive := []ClassicMatrix48{{0: huge}, {0: huge}, {}}
			negative := []ClassicMatrix48{{0: -huge}, {0: -huge}, {}}
			pos, err := classicGroupForNodeDomain(positive, members, ClassicNodeGameArithmetic)
			if err != nil {
				t.Fatal(members, err)
			}
			checkBits(t, "有限源正溢出", pos, [12]uint32{0: 0x7f800000})
			neg, err := classicGroupForNodeDomain(negative, members, ClassicNodeGameArithmetic)
			if err != nil {
				t.Fatal(members, err)
			}
			checkBits(t, "有限源负溢出", neg, [12]uint32{0: 0xff800000})
			mixed, err := classicGroupForNodeDomain([]ClassicMatrix48{pos, neg, {}}, members, ClassicNodeGameArithmetic)
			if err != nil || !math.IsNaN(float64(mixed[0])) {
				t.Fatal("内部异号Inf未保NaN分类", members, mixed, err)
			}
			// 只断NaN类别，不冻结未经原机实测的payload或符号。
			for i := 1; i < len(mixed); i++ {
				if math.Float32bits(mixed[i]) != 0 {
					t.Fatal("内部IEEE污染其它分量", members, i, mixed)
				}
			}
		}
		negativeZeroWords := [12]uint32{0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000}
		negativeZero := matrixFromBits(negativeZeroWords)
		zeroBones := []ClassicMatrix48{negativeZero, negativeZero, {}}
		for _, tc := range []struct {
			members []uint32
			want    [12]uint32
		}{
			{[]uint32{0, 1}, negativeZeroWords},
			{[]uint32{0, 1, 0}, negativeZeroWords},
			{[]uint32{0, 2}, [12]uint32{}},
			{[]uint32{0, 1, 2}, [12]uint32{}},
		} {
			got, err := classicGroupForNodeDomain(zeroBones, tc.members, ClassicNodeGameArithmetic)
			if err != nil {
				t.Fatal(tc.members, err)
			}
			checkBits(t, "小组有符号零", got, tc.want)
		}
	})
	t.Run("legacy_singletons_and_existing_errors", func(t *testing.T) {
		huge := math.Float32frombits(0x7f000000)
		bones := []ClassicMatrix48{{0: huge, 9: 16777216}, {0: huge, 9: 1}, {9: -16777216}}
		raw := make([]byte, len(bones)*48)
		for b, matrix := range bones {
			for i, value := range matrix {
				binary.LittleEndian.PutUint32(raw[b*48+i*4:], math.Float32bits(value))
			}
		}
		for _, members := range [][]uint32{{0}, {0, 1}, {0, 1, 2}, {0, 0, 2}} {
			got, err := classicGroupForNodeDomain(bones, members, ClassicNodeLegacy)
			if err != nil {
				t.Fatal(members, err)
			}
			// 原466970参考器只保护Legacy，不为Game N2/N3生成预期。
			reference := r3GroupReference(raw, members)
			var want [12]uint32
			for i := range want {
				want[i] = binary.LittleEndian.Uint32(reference[i*4:])
			}
			checkBits(t, "Legacy原小组算序", got, want)
		}
		singletonWords := [12]uint32{0x80000000, 0x3f800001, 0x501502f9, 0xd01502f9, 0x42f63f35, 0xc0e80000, 0x3eaaaaab, 0x00000000, 0x3f800000, 0x40000000, 0x40400000, 0x40800000}
		for _, domain := range []ClassicNodeDomain{ClassicNodeLegacy, ClassicNodeGameArithmetic} {
			got, err := classicGroupForNodeDomain([]ClassicMatrix48{matrixFromBits(singletonWords)}, []uint32{0}, domain)
			if err != nil {
				t.Fatal(domain, err)
			}
			checkBits(t, "N1原字复制", got, singletonWords)
			if _, err := classicGroupForNodeDomain(bones, nil, domain); err == nil || err.Error() != "原矩阵核不接受零成员组" {
				t.Fatal("零成员组原错误资格改变", domain, err)
			}
			if _, err := classicGroupForNodeDomain(bones, []uint32{0, 1, 2, 3}, domain); err == nil || err.Error() != "矩阵成员3 Bone槽3越界" {
				t.Fatal("组成员越界的原错误资格改变", domain, err)
			}
		}
		generated, err := classicGroupForNodeDomain([]ClassicMatrix48{{0: huge}, {0: huge}}, []uint32{0, 1}, ClassicNodeGameArithmetic)
		if err != nil || !math.IsInf(float64(generated[0]), 1) {
			t.Fatal("未生成待核Legacy结果门的内部Inf", generated, err)
		}
		for _, members := range [][]uint32{{0, 1}, {0, 1, 2}} {
			if _, err := classicGroupForNodeDomain([]ClassicMatrix48{generated, {}, {}}, members, ClassicNodeLegacy); err == nil || err.Error() != "原矩阵组输出超出有限f32" {
				t.Fatal("Legacy原finite结果门改变", members, err)
			}
		}
	})
}

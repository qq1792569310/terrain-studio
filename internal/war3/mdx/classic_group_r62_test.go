package mdx

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestR62GameGroupAverageFullBranch(t *testing.T) {
	checkBits := func(t *testing.T, label string, got ClassicMatrix48, want [12]uint32) {
		t.Helper()
		for i, value := range got {
			if bits := math.Float32bits(value); bits != want[i] {
				t.Fatalf("%s分量%d got=%08x want=%08x", label, i, bits, want[i])
			}
		}
	}
	t.Run("all_twelve_words_and_real_division", func(t *testing.T) {
		bones := []ClassicMatrix48{{9, -18, 36, -72, 144, -288, 576, -1152, 2304, 9437184, -9216, 18432}, {}, {}, {}, {}}
		members := []uint32{0, 1, 2, 3, 4}
		// 各项是±9乘2的整数幂再真除5的独立RNE字面值；末word也不借got生成预期。
		want := [12]uint32{0x3fe66666, 0xc0666666, 0x40e66666, 0xc1666666, 0x41e66666, 0xc2666666, 0x42e66666, 0xc3666666, 0x43e66666, 0x49e66666, 0xc4e66666, 0x45666666}
		got, err := classicGroupForNodeDomain(bones, members, ClassicNodeGameArithmetic)
		if err != nil {
			t.Fatal(err)
		}
		checkBits(t, "Game全12分量真除", got, want)
		legacy, err := classicGroup(bones, members)
		if err != nil {
			t.Fatal(err)
		}
		// Legacy前11项乘已存f32倒数，末项原double倒数，不能随Game分支改写。
		legacyWant := [12]uint32{0x3fe66667, 0xc0666667, 0x40e66667, 0xc1666667, 0x41e66667, 0xc2666667, 0x42e66667, 0xc3666667, 0x43e66667, 0x49e66667, 0xc4e66667, 0x45666666}
		checkBits(t, "Legacy倒数策略", legacy, legacyWant)
	})
	t.Run("member_order_duplicates_and_ge4_counts", func(t *testing.T) {
		cases := []struct {
			name    string
			bones   []ClassicMatrix48
			members []uint32
			want    [12]uint32
		}{
			{"四成员原序", []ClassicMatrix48{{9: 16777216}, {9: 1}, {9: -16777216}}, []uint32{0, 1, 2, 1}, [12]uint32{9: 0x3e800000}},
			{"四成员另一顺序", []ClassicMatrix48{{9: 16777216}, {9: 1}, {9: -16777216}}, []uint32{0, 2, 1, 1}, [12]uint32{9: 0x3f000000}},
			{"五成员重复槽", []ClassicMatrix48{{9: 9437184}, {}}, []uint32{0, 1, 0, 1, 1}, [12]uint32{9: 0x4a666666}},
			{"七成员", []ClassicMatrix48{{9: 7}, {}}, []uint32{0, 1, 1, 1, 1, 1, 1}, [12]uint32{9: 0x3f800000}},
			{"九成员", []ClassicMatrix48{{9: 9}, {}}, []uint32{0, 1, 1, 1, 1, 1, 1, 1, 1}, [12]uint32{9: 0x3f800000}},
		}
		for _, tc := range cases {
			got, err := classicGroupForNodeDomain(tc.bones, tc.members, ClassicNodeGameArithmetic)
			if err != nil {
				t.Fatal(tc.name, err)
			}
			checkBits(t, tc.name, got, tc.want)
		}
	})
	t.Run("internal_ieee_and_signed_zero", func(t *testing.T) {
		positive := []ClassicMatrix48{{0: math.MaxFloat32}, {0: math.MaxFloat32}, {}, {}}
		negative := []ClassicMatrix48{{0: -math.MaxFloat32}, {0: -math.MaxFloat32}, {}, {}}
		members := []uint32{0, 1, 2, 3}
		pos, err := classicGroupForNodeDomain(positive, members, ClassicNodeGameArithmetic)
		if err != nil || !math.IsInf(float64(pos[0]), 1) {
			t.Fatal("有限源逐次相加未保+Inf", pos, err)
		}
		neg, err := classicGroupForNodeDomain(negative, members, ClassicNodeGameArithmetic)
		if err != nil || !math.IsInf(float64(neg[0]), -1) {
			t.Fatal("有限源逐次相加未保-Inf", neg, err)
		}
		mixed, err := classicGroupForNodeDomain([]ClassicMatrix48{pos, neg, {}, {}}, members, ClassicNodeGameArithmetic)
		if err != nil || !math.IsNaN(float64(mixed[0])) {
			t.Fatal("内部异号Inf未按原和产生NaN分类", mixed, err)
		}
		for i := 1; i < len(mixed); i++ {
			if math.Float32bits(mixed[i]) != 0 {
				t.Fatal("内部IEEE污染其它分量", i, mixed)
			}
		}
		if _, err = classicGroup(positive, members); err == nil {
			t.Fatal("Legacy原finite结果门被扩大")
		}
		zeroBones := make([]ClassicMatrix48, 5)
		for b := range zeroBones {
			for i := range zeroBones[b] {
				zeroBones[b][i] = math.Float32frombits(0x80000000)
			}
		}
		zero, err := classicGroupForNodeDomain(zeroBones, []uint32{0, 1, 2, 3, 4}, ClassicNodeGameArithmetic)
		if err != nil {
			t.Fatal(err)
		}
		checkBits(t, "负零首项及真除", zero, [12]uint32{0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000})
	})
	t.Run("small_groups_domain_split_and_existing_errors", func(t *testing.T) {
		bones := []ClassicMatrix48{
			{math.Float32frombits(0x80000000), 1.0000001, 1e10, -1e10, 123.12345, -7.25, .33333334, 0, 1, 2, 3, 4},
			{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
			{-1, -2, -3, -4, -5, -6, -7, -8, -9, -10, -11, -12},
		}
		raw := make([]byte, len(bones)*48)
		for b, matrix := range bones {
			for i, value := range matrix {
				binary.LittleEndian.PutUint32(raw[b*48+i*4:], math.Float32bits(value))
			}
		}
		for _, members := range [][]uint32{{0}, {1, 0}, {0, 1, 2}} {
			// 已封466970解释器只供Legacy与Game N1；Game N2/N3另用原指令的独立字面。
			reference := r3GroupReference(raw, members)
			var want [12]uint32
			for i := range want {
				want[i] = binary.LittleEndian.Uint32(reference[i*4:])
			}
			legacy, err := classicGroupForNodeDomain(bones, members, ClassicNodeLegacy)
			if err != nil {
				t.Fatal(members, err)
			}
			checkBits(t, "Legacy原小组分支", legacy, want)
			if len(members) == 1 {
				got, err := classicGroupForNodeDomain(bones, members, ClassicNodeGameArithmetic)
				if err != nil {
					t.Fatal(members, err)
				}
				checkBits(t, "Game未改N1复制", got, want)
			}
		}
		for _, tc := range []struct {
			members []uint32
			want    [12]uint32
		}{
			{[]uint32{1, 0}, [12]uint32{0x3f000000, 0x3fc00000, 0x4f9502f9, 0xcf9502f9, 0x42801f9a, 0xbf200000, 0x406aaaab, 0x40800000, 0x40a00000, 0x40c00000, 0x40e00000, 0x41000000}},
			{[]uint32{0, 1, 2}, [12]uint32{0x00000000, 0x3eaaaaaa, 0x4f46aea1, 0xcf46aea1, 0x42242a22, 0xc01aaaaa, 0x3de38e3f, 0x00000000, 0x3eaaaaaa, 0x3f2aaaaa, 0x3f7fffff, 0x3faaaaaa}},
		} {
			got, err := classicGroupForNodeDomain(bones, tc.members, ClassicNodeGameArithmetic)
			if err != nil {
				t.Fatal(tc.members, err)
			}
			checkBits(t, "Game小组原生算序", got, tc.want)
		}
		for _, domain := range []ClassicNodeDomain{ClassicNodeLegacy, ClassicNodeGameArithmetic} {
			if _, err := classicGroupForNodeDomain(bones, nil, domain); err == nil || err.Error() != "原矩阵核不接受零成员组" {
				t.Fatal("零成员组原错误资格改变", domain, err)
			}
			if _, err := classicGroupForNodeDomain(bones, []uint32{0, 1, 2, 3}, domain); err == nil || err.Error() != "矩阵成员3 Bone槽3越界" {
				t.Fatal("组成员越界的原错误资格改变", domain, err)
			}
		}
	})
}

package doo

import (
	"bytes"
	"encoding/hex"
	"errors"
	"math"
	"testing"
)

func TestR15SpecialProjectionEncodingAndBounds(t *testing.T) {
	records := []SpecialDoodad{{TypeID: [4]byte{'Y', 'C', 'x', '1'}, Variation: 0xfedcba98, X: -1, Y: 17}, {TypeID: [4]byte{'L', 'W', 'w', '0'}, Variation: 17, X: 4, Y: 4}}
	want, err := hex.DecodeString("00000000020000005943783198badcfeffffffff110000004c577730110000000400000004000000")
	if err != nil {
		t.Fatal(err)
	}
	var visits []uint32
	reader := func(i uint32) (SpecialDoodad, error) { visits = append(visits, i); return records[i], nil }
	measured, err := MeasureSpecialProjection(2, reader, 40)
	if err != nil || measured.Count != 2 || measured.Bytes != 40 || hex.EncodeToString(measured.SHA256[:]) != "641df0d1f99ad04e30b9aca2bdf035711796a27426444a6a507f308b497de3d7" || len(visits) != 2 || visits[0] != 0 || visits[1] != 1 {
		t.Fatal("原序投影或第二uint被改写", measured, visits, err)
	}
	got, err := EncodeSpecialProjection(2, reader, 40)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal("实际编码与独立literal不符", got, err)
	}
	legacy, err := BuildSpecial(records)
	if err != nil || !bytes.Equal(legacy, want) {
		t.Fatal("旧显式writer语义改变", legacy, err)
	}
	got[8] = 0
	if records[0].TypeID[0] != 'Y' {
		t.Fatal("编码结果借用了作者输入")
	}
	for _, count := range []uint32{2, math.MaxInt32 + 1} {
		calls := 0
		read := func(uint32) (SpecialDoodad, error) { calls++; return records[0], nil }
		if _, err := MeasureSpecialProjection(count, read, 39); err == nil || calls != 0 {
			t.Fatal("Measure未在读取前拒信用/数量", count, calls, err)
		}
		if out, err := EncodeSpecialProjection(count, read, 39); err == nil || out != nil || calls != 0 {
			t.Fatal("Encode未在分配/读取前拒信用/数量", count, calls, err)
		}
	}
	empty, err := MeasureSpecialProjection(0, nil, 8)
	if err != nil || empty.Bytes != 8 || hex.EncodeToString(empty.SHA256[:]) != "af5570f5a1810b7af78caf4bc70a660f0df51e42baf91d4de5b2328de0e83dfc" {
		t.Fatal("空canonical尾不等同原absent尾", empty, err)
	}
	if out, err := EncodeSpecialProjection(0, nil, 8); err != nil || !bytes.Equal(out, make([]byte, 8)) {
		t.Fatal(out, err)
	}
	if _, err := EncodeSpecialProjection(1, nil, 24); err == nil {
		t.Fatal("非空缺reader未拒绝")
	}
	fault := errors.New("原序第二条读取失败")
	calls := 0
	bad := func(i uint32) (SpecialDoodad, error) {
		calls++
		if i == 1 {
			return SpecialDoodad{}, fault
		}
		return records[0], nil
	}
	if out, err := EncodeSpecialProjection(2, bad, 40); out != nil || !errors.Is(err, fault) || calls != 2 {
		t.Fatal("失败返回半尾或丢首错", out, calls, err)
	}
}

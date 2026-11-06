package doo

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

// DotA 系地图实测的 7/11：ROC 条目布局（无掉落字段），尾部为空 special。
func TestParseBuildROC711(t *testing.T) {
	raw := []byte("W3do")
	for _, v := range []uint32{7, 11, 2} {
		raw = binary.LittleEndian.AppendUint32(raw, v)
	}
	for i, id := range []string{"LTlt", "ATtr"} {
		raw = append(raw, id...)
		raw = binary.LittleEndian.AppendUint32(raw, uint32(i))
		for _, v := range []float32{float32(100 * i), -200, 0, 1.5, 1, 1, 1} {
			raw = binary.LittleEndian.AppendUint32(raw, math.Float32bits(v))
		}
		raw = append(raw, 2, 100)
		raw = binary.LittleEndian.AppendUint32(raw, uint32(40+i))
	}
	raw = append(raw, make([]byte, 8)...)
	f, err := Parse(raw)
	if err != nil || f.Version != 7 || f.SubVersion != 11 || len(f.Entries) != 2 || len(f.Special) != 8 {
		t.Fatal("7/11 未按 ROC 布局解析", err, f)
	}
	if e := f.Entries[1]; e.TypeIDString() != "ATtr" || e.X != 100 || e.ItemTable != -1 || e.ItemSets != nil || e.UniqueID != 41 || len(e.OriginalBytes()) != 42 {
		t.Fatal("7/11 条目字段错误", e)
	}
	out, err := f.Build()
	if err != nil || !bytes.Equal(out, raw) {
		t.Fatal("7/11 未编辑写回不逐字节一致", err)
	}
	f.Entries[1].X = 300
	out, err = f.Build()
	if err != nil || len(out) != len(raw) || !bytes.Equal(out[:16+42], raw[:16+42]) || !bytes.Equal(out[len(out)-8:], raw[len(raw)-8:]) {
		t.Fatal("7/11 编辑后头、未改条目或尾未保原", err)
	}
	binary.LittleEndian.PutUint32(raw[8:], 10)
	if _, err = Parse(raw); err == nil {
		t.Fatal("7/10 未拒绝")
	}
	f.SubVersion = 10
	if _, err = f.Build(); err == nil {
		t.Fatal("7/10 写出未拒绝")
	}
}

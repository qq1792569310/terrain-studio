package units

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"testing"
)

func TestUnitTableBuildPreservation(t *testing.T) {
	for _, name := range []string{"testdata/classic-8-11.doo", "testdata/classic-7-9.doo"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		table, err := ParseTable(data)
		if err != nil {
			t.Fatal(name, err)
		}
		built, err := table.Build()
		if err != nil || !bytes.Equal(built, data) {
			t.Fatalf("%s 未改往返不逐字节：%v", name, err)
		}
		// 记录1：只改X与Owner，其余字节（含变长块、MP、随机模式）不得变化。
		start := headerSize + len(table.Records[0].Raw)
		table.Records[1].X, table.Records[1].Owner = 4096.5, 3
		changed, err := table.Build()
		if err != nil || len(changed) != len(data) {
			t.Fatal(name, err)
		}
		for n := range data {
			inX, inOwner := n >= start+8 && n < start+12, n >= start+37 && n < start+41
			if changed[n] != data[n] && !inX && !inOwner {
				t.Fatalf("%s 偏移%d在目标字段外改变", name, n)
			}
		}
		if math.Float32frombits(binary.LittleEndian.Uint32(changed[start+8:])) != 4096.5 || int32(binary.LittleEndian.Uint32(changed[start+37:])) != 3 {
			t.Fatal(name, "目标定长字段未写入")
		}
		// 模板复制：变长块逐字节来自同类型记录；新实例HP/MP/自定义色/传送门为-1。
		template := table.Records[3]
		p := Placement{TypeID: template.TypeID, X: 1, Y: 2, Z: 3, Rotation: .5, Scale: [3]float32{1, 1, 1}, Flags: 2, Owner: 4, CreationNumber: 43}
		added := NewRecord(table.SubVersion, &template, p)
		fresh := NewRecord(table.SubVersion, nil, Placement{TypeID: [4]byte{'h', 'p', 'e', 'a'}, Scale: [3]float32{1, 1, 1}, Flags: 2, Owner: 1, CreationNumber: 44})
		table.Records = append(table.Records, added, fresh)
		out, err := table.Build()
		if err != nil {
			t.Fatal(err)
		}
		again, err := ParseTable(out)
		if err != nil || len(again.Records) != 6 {
			t.Fatalf("%s 新记录写出不能读回：%v", name, err)
		}
		fixed := 55
		if table.SubVersion == 9 {
			fixed = 51
		}
		got, want := again.Records[4].Raw, template.Raw
		if !bytes.Equal(got[fixed:len(got)-12], want[fixed:len(want)-12]) || again.Records[4].RandomMode != template.RandomMode {
			t.Fatal(name, "模板变长块未逐字节复制")
		}
		if r := again.Records[4].Placement; r.Owner != 4 || r.X != 1 || r.HitPoints != -1 || r.CustomColor != -1 || r.CreationNumber != 43 || int32(binary.LittleEndian.Uint32(got[47:])) != -1 || int32(binary.LittleEndian.Uint32(got[len(got)-8:])) != -1 {
			t.Fatalf("%s 模板新记录定长字段：%+v", name, r)
		}
		if r := again.Records[5]; len(r.Raw) != map[int]int{55: 107, 51: 91}[fixed] || r.RandomMode != -1 || r.HitPoints != -1 || r.CreationNumber != 44 || r.TypeID != [4]byte{'h', 'p', 'e', 'a'} {
			t.Fatalf("%s 空默认新记录：%d %+v", name, len(r.Raw), r.Placement)
		}
	}
}

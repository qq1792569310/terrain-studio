package editdoc

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/units"
)

func TestUnitAuthorHistoryAndSave(t *testing.T) {
	raw, err := os.ReadFile("../war3/units/testdata/classic-8-11.doo")
	if err != nil {
		t.Fatal(err)
	}
	original, err := units.ParseTable(raw)
	if err != nil {
		t.Fatal(err)
	}
	d, reader := staticTestDoc(t, map[string][]byte{units.FileName: raw}, nil)
	page, err := d.ReadUnits(d.id, d.revision, 0, 256)
	if err != nil || page.Total != 4 || len(page.Items) != 4 || page.Items[2].TypeID != [4]byte{'b', 'D', 'N', 'R'} {
		t.Fatal("合法单位夹具未到作者目录", err, page)
	}
	items := page.Items
	for _, bad := range []UnitEdit{
		{Add: []UnitSpec{{TypeID: [4]byte{'s', 'l', 'o', 'c'}}}},
		{Add: []UnitSpec{{TypeID: [4]byte{'h', 'f', 'o', 'o'}, Owner: 16}}},
		{Update: []UnitUpdate{{Handle: items[0].Handle}}, Remove: []Handle{items[0].Handle}},
	} {
		if _, err := d.ApplyUnits(command(d, fmt.Sprint("拒绝", bad)), bad); !errors.Is(err, ErrInvalidEdit) {
			t.Fatal("无效单位编辑未在作者前拒绝", bad, err)
		}
	}
	position, facing, owner := [2]float32{256, 128}, float32(1.5), int32(7)
	change, err := d.ApplyUnits(command(d, "单位编辑"), UnitEdit{
		Add:    []UnitSpec{{TypeID: [4]byte{'h', 'f', 'o', 'o'}, Owner: 2, Position: [2]float32{-300, 300}, Facing: 2}, {TypeID: [4]byte{'h', 'p', 'e', 'a'}, Owner: 3, Position: [2]float32{64, 64}}},
		Update: []UnitUpdate{{Handle: items[0].Handle, Position: &position, Facing: &facing}, {Handle: items[3].Handle, Owner: &owner}},
		Remove: []Handle{items[1].Handle},
	})
	if err != nil || change.Noop || change.MetadataChanges != MetadataUnits || len(change.Units) != 5 || len(change.Points)+len(change.Added)+len(change.Removed)+len(change.Updated)+len(change.Pathing) != 0 {
		t.Fatal("单位事务未独立提交", err, change)
	}
	if c := change.Units[0]; c.Handle != items[1].Handle || !c.BeforePresent || c.AfterPresent {
		t.Fatal("删除变化顺序或存在性错误", c)
	}
	if c := change.Units[1]; c.After.X != 256 || c.After.Y != 128 || c.After.Rotation != 1.5 || c.After.Z != d.unitGroundZ(256, 128, -1) || c.After.HitPoints != 75 {
		t.Fatal("移动未写位置、朝向、派生Z或改动了其它实例字段", c)
	}
	table, err := d.ReadUnitTable(d.id, d.revision)
	if err != nil || len(table.Units) != 5 || table.Slots != 6 || table.Units[2].Owner != 7 || table.Units[3].CreationNumber != 43 || table.Units[4].CreationNumber != 44 || table.Units[4].HitPoints != -1 || table.Units[3].Variation != 3 {
		t.Fatal("新增编号、模板字段或玩家修改错误", err, table)
	}
	added := table.Units[3].Handle
	if undo, err := d.Undo(command(d, "撤销单位")); err != nil || len(undo.Units) != 5 || undo.Units[0].Handle != table.Units[4].Handle || undo.Units[0].AfterPresent {
		t.Fatal("撤销变化未逆序", err, undo.Units)
	}
	back, _ := d.ReadUnitTable(d.id, d.revision)
	if len(back.Units) != 4 || back.Units[1].Handle != items[1].Handle || back.Units[0].Placement != original.Records[0].Placement || back.Units[3].Owner != 0 {
		t.Fatal("撤销未回到原身份、顺序与字段", back)
	}
	if _, err = d.Redo(command(d, "重做单位")); err != nil {
		t.Fatal(err)
	}
	again, _ := d.ReadUnitTable(d.id, d.revision)
	if len(again.Units) != 5 || again.Units[3].Handle != added || again.Units[0].X != 256 {
		t.Fatal("重做未恢复稳定句柄", again)
	}
	output := staticTestBase(t, d)
	var writes map[string][]byte
	d.saver = func(_, _ string, input map[string][]byte, checks mpq.SaveChecks, _ mpq.Logf) error {
		writes = input
		*checks.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("单位副本")))
		return nil
	}
	receipt, err := d.SaveAs(output)
	if err != nil || d.State().Dirty || !slices.Equal(receipt.WrittenMembers, []string{units.FileName}) {
		t.Fatal("单位写集或保存检查点错误", err, receipt)
	}
	saved, err := units.ParseTable(writes[units.FileName])
	if err != nil || len(saved.Records) != 5 || saved.Version != 8 || saved.SubVersion != 11 {
		t.Fatal("保存单位表不能读回", err)
	}
	// 未改记录逐字节保全；移动记录只动XYZ与朝向；新增记录复制模板变长块。
	if !bytes.Equal(saved.Records[1].Raw, original.Records[2].Raw) {
		t.Fatal("未改记录不逐字节")
	}
	moved, old := saved.Records[0].Raw, original.Records[0].Raw
	for n := range old {
		if moved[n] != old[n] && (n < 8 || n >= 24) {
			t.Fatal("移动记录在XYZ与朝向外改动偏移", n)
		}
	}
	if math.Float32frombits(uint32(moved[8])|uint32(moved[9])<<8|uint32(moved[10])<<16|uint32(moved[11])<<24) != 256 {
		t.Fatal("移动X未写入")
	}
	tmpl := original.Records[0].Raw
	if got := saved.Records[3].Raw; !bytes.Equal(got[55:len(got)-12], tmpl[55:len(tmpl)-12]) {
		t.Fatal("新增记录未复制同类型变长块")
	}
	cold := fixtureDocument(t, 17, 17, 0, OpenOptions{})
	cold.reader = &r2OriginalReader{members: writes}
	cold.loadStaticMembers()
	coldTable, err := cold.ReadUnitTable(cold.id, cold.revision)
	if err != nil || len(coldTable.Units) != 5 || coldTable.Units[3].TypeID != [4]byte{'h', 'f', 'o', 'o'} || coldTable.Units[4].TypeID != [4]byte{'h', 'p', 'e', 'a'} {
		t.Fatal("保存后冷读失真", err, coldTable)
	}
	// 净撤销回原状态：Dirty相对保存点为真，但不写units，期望原字节。
	if _, err = d.Undo(command(d, "净撤销")); err != nil || !d.State().Dirty {
		t.Fatal("撤销未离开保存点", err)
	}
	d.saver = func(_, _ string, input map[string][]byte, checks mpq.SaveChecks, _ mpq.Logf) error {
		if _, written := input[units.FileName]; written || !bytes.Equal(checks.Members[units.FileName], raw) {
			return errors.New("净撤销仍写单位表或未核原字节")
		}
		*checks.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte("净撤销副本")))
		return nil
	}
	if receipt, err = d.SaveAs(output + ".2"); err != nil || len(receipt.WrittenMembers) != 0 {
		t.Fatal("净撤销保存写集错误", err, receipt)
	}
	if reader.reads[units.FileName] != 1 {
		t.Fatal("热编辑重读单位成员", reader.reads[units.FileName])
	}
}

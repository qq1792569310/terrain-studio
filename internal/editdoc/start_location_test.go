package editdoc

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/w3i"
)

// 序号1为WE字面量写法；序号0用非字面量，代表脚本里找不到对应调用。
const startScript = "function config takes nothing returns nothing\r\n" +
	"    call DefineStartLocation( 0, GetRectCenterX(gg_rct_A), 0.0 )\r\n" +
	"    call DefineStartLocation( 1, 1024.0, 1400.0 )\r\nendfunction\r\n"

func startArchive(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "start.w3x")
	a, err := mpq.Create(path, 64)
	if err != nil {
		t.Fatal(err)
	}
	terrain, doodads := fixtureMembers(t, 33, 33, 2)
	sloc := func(owner int32, x, y float32) units.Record {
		return units.NewRecord(11, nil, units.Placement{TypeID: [4]byte{'s', 'l', 'o', 'c'}, X: x, Y: y, Scale: [3]float32{1, 1, 1}, Owner: owner})
	}
	slocs, err := (&units.Table{Version: 8, SubVersion: 11, Records: []units.Record{sloc(0, 0, 0), sloc(1, 1024, 1400)}}).Build()
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string][]byte{"war3map.w3e": terrain, doo.FileName: doodads, "war3map.w3i": resizeW3I([2]float32{0, 0}, [2]float32{1024, 1400}), "war3map.j": []byte(startScript), units.FileName: slocs} {
		if err := a.Upsert(name, value); err != nil {
			a.Close()
			t.Fatal(err)
		}
	}
	if err := errors.Join(a.Flush(), a.Close()); err != nil {
		t.Fatal(err)
	}
	return path
}

func startHandles(t *testing.T, d *Document) [2]Handle {
	t.Helper()
	table, err := d.ReadUnitTable(d.id, d.revision)
	if err != nil || len(table.Units) != 2 {
		t.Fatal("起始位置夹具未到单位目录", err)
	}
	return [2]Handle{table.Units[0].Handle, table.Units[1].Handle}
}

func startPositions(t *testing.T, d *Document) [2][2]float32 {
	t.Helper()
	table, _ := d.ReadUnitTable(d.id, d.revision)
	return [2][2]float32{{table.Units[0].X, table.Units[0].Y}, {table.Units[1].X, table.Units[1].Y}}
}

// sloc只改Position：同事务给W3I与脚本回执，Undo／Redo三处同回放；保存与冷开读回一致；重排沿用移动后的起点。
func TestStartLocationMoveRewritesW3IAndScript(t *testing.T) {
	dir := testDirectory(t)
	opts := testOptions(OpenOptions{WorkDir: filepath.Join(dir, "work")})
	d, err := Open(startArchive(t, dir), opts)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	h := startHandles(t, d)
	out, facing, owner := [2]float32{-1000, 0}, float32(1), int32(3)
	for n, bad := range []UnitEdit{
		{Update: []UnitUpdate{{Handle: h[0], Position: &out}}},
		{Update: []UnitUpdate{{Handle: h[0], Facing: &facing}}},
		{Update: []UnitUpdate{{Handle: h[0], Owner: &owner}}},
		{Remove: []Handle{h[0]}},
		{Add: []UnitSpec{{TypeID: [4]byte{'s', 'l', 'o', 'c'}}}},
	} {
		if _, err := d.ApplyUnits(command(d, fmt.Sprint("拒绝", n)), bad); !errors.Is(err, ErrInvalidEdit) {
			t.Fatalf("无效起始位置编辑未拒绝：%+v %v", bad, err)
		}
	}
	moved := [2]float32{2048, -1024}
	change, err := d.ApplyUnits(command(d, "移起点2"), UnitEdit{Update: []UnitUpdate{{Handle: h[1], Position: &moved}}})
	if err != nil || len(change.Units) != 1 {
		t.Fatal(err, change)
	}
	if s := change.Units[0].StartLocation; s == nil || s.Player != 1 || s.Index != 1 || s.Before != [2]float32{1024, 1400} || s.After != moved || !slices.Equal(s.Scripts, []string{"war3map.j"}) || s.Note != "" {
		t.Fatalf("起点回执错误：%+v", s)
	}
	first := [2]float32{500, 500}
	change, err = d.ApplyUnits(command(d, "移起点1"), UnitEdit{Update: []UnitUpdate{{Handle: h[0], Position: &first}}})
	if s := change.Units[0].StartLocation; err != nil || s == nil || s.Index != 0 || len(s.Scripts) != 0 || s.Note != "war3map.j的config里找不到DefineStartLocation(0, …)调用，只改Units.doo与W3I" {
		t.Fatalf("找不到脚本调用的回执错误：%+v %v", s, err)
	}
	undo, err := d.Undo(command(d, "撤销起点1"))
	if s := undo.Units[0].StartLocation; err != nil || s == nil || s.Before != first || s.After != [2]float32{0, 0} || startPositions(t, d)[0] != [2]float32{0, 0} {
		t.Fatalf("撤销未交换起点回执：%+v %v", s, err)
	}
	if _, err = d.Redo(command(d, "重做起点1")); err != nil || startPositions(t, d) != [2][2]float32{first, moved} {
		t.Fatal("重做未恢复起点", err)
	}
	output := filepath.Join(dir, "start-moved.w3x")
	saved, err := d.SaveAs(output)
	if err != nil || !slices.Equal(saved.WrittenMembers, []string{"war3map.j", "war3map.w3i", units.FileName}) {
		t.Fatalf("起点写集错误：%+v %v", saved, err)
	}
	reopened, err := Open(output, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	script, _ := reopened.ReadOriginalMember("war3map.j")
	if want := strings.Replace(startScript, "( 1, 1024.0, 1400.0 )", "( 1, 2048.0, -1024.0 )", 1); string(script) != want {
		t.Fatalf("脚本起点读回错误：\n%s", script)
	}
	info, _ := reopened.ReadOriginalMember("war3map.w3i")
	if starts, err := w3i.StartLocations(info); err != nil || !slices.Equal(starts, []w3i.Start{{Player: 0, X: 500, Y: 500}, {Player: 1, X: 2048, Y: -1024}}) || startPositions(t, reopened) != [2][2]float32{first, moved} {
		t.Fatalf("冷开W3I与sloc不一致：%v %v", starts, err)
	}
	// 净撤销回原位置：三处都不写。
	for _, id := range []string{"净撤销1", "净撤销2"} {
		if _, err = d.Undo(command(d, id)); err != nil {
			t.Fatal(err)
		}
	}
	if saved, err = d.SaveAs(filepath.Join(dir, "start-back.w3x")); err != nil || len(saved.WrittenMembers) != 0 {
		t.Fatalf("净撤销写集应为空：%+v %v", saved, err)
	}
	// 未保存的起点移动后整图重排：新文档的W3I、sloc沿用移动后的起点。
	if _, err = d.ApplyUnits(command(d, "移起点再重排"), UnitEdit{Update: []UnitUpdate{{Handle: h[0], Position: &first}}}); err != nil {
		t.Fatal(err)
	}
	next, receipt, err := d.Resize(command(d, "重排"), MapResize{Playable: &MapEdges{2, 2, 2, 4}}, opts, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	info, _ = next.ReadOriginalMember("war3map.w3i")
	if starts, err := w3i.StartLocations(info); err != nil || starts[0] != (w3i.Start{Player: 0, X: 500, Y: 500}) || startPositions(t, next)[0] != first || !slices.Contains(receipt.RewrittenMembers, "war3map.w3i") {
		t.Fatalf("重排未沿用移动后的起点：%v %v %+v", starts, err, receipt)
	}
}

package editdoc

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"path/filepath"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/doo"
)

// 沿R10完整冷绑定（真实层级/坡道规则与调度表面），但原DOO带给定条目。
func groundFollowFixture(t *testing.T, entries []doo.Entry) *Document {
	t.Helper()
	const w, h = 17, 17
	terrain, rules, path := r8Input(w, h, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.CenterX, terrain.CenterY = -1024, -1024
	terrain.CliffIDs = [][4]byte{{'C', 'L', 'd', 'i'}}
	for i := 0; i < w*h; i++ {
		copy(terrain.Points[i*7:], []byte{0, 0x20, 0, 0, 0, 11, 0xf2})
	}
	path.Placements = []PlacementPathingRule{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, Kind: "doodad"}}
	rules.MaxSlope = 50
	path.Bounds = [4][2]float32{{-1024, -1024}, {1024, -1024}, {-1024, 1024}, {1024, 1024}}
	special, err := doo.BuildSpecial(nil)
	if err != nil {
		t.Fatal(err)
	}
	body, err := (&doo.File{Version: 8, SubVersion: 11, Entries: entries, Special: special}).Build()
	if err != nil {
		t.Fatal(err)
	}
	d, err := newFromMembers(terrain.Build(), body, true, OpenOptions{DocumentID: "R95独立作者", Random: r8Process(t, 1), BrushRules: rules, TerrainPolicy: func(TerrainIntent) error { return nil }, PlacementPolicy: func(PlacementIntent) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": r2WPM(64, 64, bytes.Repeat([]byte{0x40}, 64*64))}}
	path.DocID, path.Revision = d.id, d.revision
	r2Bind(t, d, path)
	r10BindDoc(t, d, 3)
	return d
}

// 期望地面高按W3E点格式独立换算（低14位与层，无坡道），不调用产品插值。
func groundFollowExpected(d *Document, x, y int) float32 {
	p := d.pointValue(y*int(d.terrain.Width) + x)
	return float32(int(binary.LittleEndian.Uint16(p[:2])&0x3fff)-8192+int(p[6]&15)*512-1024) / 4
}

// 同格两棵树：flags 2跟随新地面，flags 6（固定Z）不动；一次Undo/Redo与地形同步；保存只改前者Z四字节。
func TestR95GroundFollowStrokeHistoryAndSave(t *testing.T) {
	entries := []doo.Entry{
		{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, X: 0, Y: 0, Z: 7, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1, UniqueID: 10},
		{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, X: 64, Y: 64, Z: 300, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 11},
	}
	d := groundFollowFixture(t, entries)
	a, b := Handle{0, 1}, Handle{1, 1}
	z := func(handle Handle) float32 { p, _ := d.Placement(handle); return p.Position[2] }
	before, _ := d.InitialScene()

	beginOK(t, d, "raise", BrushRaise, 2)
	stamp := stampOK(t, d, "raise", 1, 8, 8)
	ground := groundFollowExpected(d, 8, 8)
	if ground == 0 || len(stamp.Change.Updated) != 1 || stamp.Change.Updated[0].Before.Position[2] != 7 || stamp.Change.Updated[0].After.Position[2] != ground || len(stamp.Change.PlacementEvents) != 1 || stamp.Change.PlacementEvents[0] != (PlacementEvent{PlacementEventUpdate, a}) {
		t.Fatalf("Stamp未把flags2条目Z设为新地面：ground=%v change=%+v", ground, stamp.Change.Updated)
	}
	if z(a) != ground || z(b) != 300 {
		t.Fatal("固定Z条目被改或跟随未写入作者", z(a), z(b))
	}
	endOK(t, d, "raise", 1, false)
	if len(d.history) != 1 {
		t.Fatal("Z跟随没有并入地形同一历史项")
	}
	undo, err := d.Undo(command(d, "undo"))
	if err != nil {
		t.Fatal(err)
	}
	after, _ := d.InitialScene()
	if z(a) != 7 || z(b) != 300 || !bytes.Equal(before.Terrain.Points, after.Terrain.Points) || len(undo.Updated) != 1 || len(undo.PlacementEvents) != 1 || undo.Updated[0].After.Position[2] != 7 {
		t.Fatal("一次Undo未同时恢复地形与Z", z(a), undo.Updated)
	}
	redo, err := d.Redo(command(d, "redo"))
	if err != nil {
		t.Fatal(err)
	}
	if z(a) != ground || z(b) != 300 || len(redo.Updated) != 1 || len(redo.PlacementEvents) != 1 {
		t.Fatal("Redo未同时重做地形与Z", z(a), redo.Updated)
	}

	dir := r2SavePaths(t, d)
	var written map[string][]byte
	d.saver = func(_, target string, writes map[string][]byte, checks mpq.SaveChecks, _ mpq.Logf) error {
		written = writes
		*checks.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(target)))
		return nil
	}
	receipt, err := d.SaveAs(filepath.Join(dir, "saved.w3x"))
	if err != nil {
		t.Fatal(err)
	}
	saved, original := written[doo.FileName], d.rawDoodads
	if saved == nil || len(saved) != len(original) {
		t.Fatal("DOO未写出或长度改变", receipt.WrittenMembers)
	}
	// 首条记录Z位于文件头16B之后的第16B。
	for n := range saved {
		if saved[n] != original[n] && (n < 32 || n >= 36) {
			t.Fatalf("DOO第%d字节在首条Z之外改变", n)
		}
	}
	if math.Float32frombits(binary.LittleEndian.Uint32(saved[32:])) != ground {
		t.Fatal("保存的Z不是新地面高")
	}

	// 原始高度编辑同样在同一事务内跟随，Undo同步恢复。
	change := applyOK(t, d, "raw-height", Edit{Height: []HeightEdit{{[4]int{8, 8, 8, 8}, 128}}})
	raw := groundFollowExpected(d, 8, 8)
	if raw == ground || len(change.Updated) != 1 || change.Updated[0].After.Position[2] != raw || len(change.PlacementEvents) != 1 || z(a) != raw || z(b) != 300 {
		t.Fatal("raw Height未跟随", raw, change.Updated)
	}
	if _, err = d.Undo(command(d, "undo-raw")); err != nil || z(a) != ground {
		t.Fatal("raw Height的Undo未恢复Z", err, z(a))
	}
}

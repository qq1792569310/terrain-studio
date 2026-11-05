package editdoc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

func fixtureMembers(t testing.TB, width, height, count int) ([]byte, []byte) {
	t.Helper()
	terrain := w3e.Terrain{Version: 11, MainTileset: 'L', GroundIDs: [][4]byte{{'L', 'd', 'r', 't'}}, CliffIDs: [][4]byte{{'C', 'l', 'f', 'f'}},
		Width: int32(width), Height: int32(height), CenterX: -1024, CenterY: -2048, Points: make([]byte, width*height*7)}
	for index := 0; index < width*height; index++ {
		p := terrain.Points[index*7:]
		binary.LittleEndian.PutUint16(p, 0xc000|w3e.ZeroHeight)
		binary.LittleEndian.PutUint16(p[2:], w3e.ZeroHeight)
		p[4], p[5], p[6] = 0x80, byte(index%16), 0x02
	}
	// R2需要解释完整特殊表才能重生成WPM；不明尾的拒绝另由R2合同覆盖。
	file := doo.File{Version: 8, SubVersion: 11, Special: make([]byte, 8)}
	for index := 0; index < count; index++ {
		entry := doo.Entry{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, X: float32(index*513 - 1024), Y: float32(index%3*512 - 512),
			ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1, UniqueID: int32(index%3) - 1}
		if index == 0 {
			entry.Z = math.Float32frombits(0x80000000)
		}
		if index == 1 {
			entry.ItemTable = 17
			entry.ItemSets = []doo.ItemSet{{Items: []doo.Item{{TypeID: [4]byte{'I', '0', '0', '1'}, Chance: 55}}}}
		}
		file.Entries = append(file.Entries, entry)
	}
	doodads, err := file.Build()
	if err != nil {
		t.Fatal(err)
	}
	return terrain.Build(), doodads
}

func fixtureDocument(t testing.TB, width, height, count int, opts OpenOptions) *Document {
	t.Helper()
	if opts.DocumentID == "" {
		opts.DocumentID = "fixture"
	}
	terrain, doodads := fixtureMembers(t, width, height, count)
	d, err := newFromMembers(terrain, doodads, true, testOptions(opts))
	if err != nil {
		t.Fatal(err)
	}
	prepareFixturePathing(t, d)
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	return d
}

// 纯CPU夹具明确提供全允许政策；缺失政策的失败关闭由R1专门合同检查。
func testOptions(opts OpenOptions) OpenOptions {
	// 固定seed只属于受信CPU夹具；生产Open没有隐式随机来源。
	if opts.Random == nil {
		var err error
		opts.Random, err = kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
		if err != nil {
			panic(err)
		}
	}
	if opts.TerrainPolicy == nil {
		opts.TerrainPolicy = func(TerrainIntent) error { return nil }
	}
	if opts.PlacementPolicy == nil {
		opts.PlacementPolicy = func(PlacementIntent) error { return nil }
	}
	return opts
}

// 只窥看候选下一raw后Abort，不暴露或改写产品进程状态。
func r8PeekRandom(t testing.TB, process *kkwerand.Process) uint32 {
	t.Helper()
	tx, err := process.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	v, err := tx.Next15()
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func r8RawAfterState(state uint32) uint32 {
	return uint32((uint64(state)*214013+2531011)%(uint64(1)<<32)/65536) % 32768
}

func command(d *Document, id string) Meta {
	return Meta{CommandID: id, ExpectedRevision: d.State().Revision}
}

func simplePlacement(x, y float32) PlacementSpec {
	return PlacementSpec{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, Position: [3]float32{x, y, 0}, Scale: [3]float32{1, 1, 1}, Flags: 2, Life: 255}
}

func applyOK(t testing.TB, d *Document, id string, edit Edit) ChangeSet {
	t.Helper()
	prepareFixturePathing(t, d)
	result, err := d.Apply(command(d, id), edit)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// 原R1纯CPU夹具显式冷准备一个无footprint的已知域，不依赖真实资源或MPQ。
// 这只建立旧合同的先决条件；R2原算法对照与Bind失败合同不以此生成预期值。
func prepareFixturePathing(t testing.TB, d *Document) {
	t.Helper()
	if d.pathing != nil {
		return
	}
	if d.brushRules == nil {
		d.brushRules = &BrushRules{ID: "fixture-rules", MinHeight: -128, MaxHeight: 1536, MaxSlope: 85, SmoothNormal: [2]float32{0.8, 0.2}, SmoothReverse: [2]float32{1, 0.05}}
	}
	x0, y0 := d.terrain.CenterX, d.terrain.CenterY
	x1, y1 := x0+float32(d.terrain.Width-1)*128, y0+float32(d.terrain.Height-1)*128
	rules := PathingRules{DocID: d.id, Revision: d.revision, ID: "fixture-pathing", Bounds: [4][2]float32{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}}, Ground: []GroundPathingRule{{ID: [4]byte{'L', 'd', 'r', 't'}, Buildable: 1, Walkable: 1, Flyable: 1}}, Placements: []PlacementPathingRule{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, Kind: "doodad"}}}
	p, err := d.buildPathingState(rules)
	if err != nil {
		t.Fatal(err)
	}
	p.saved = append([]byte(nil), p.serialize()[16:]...)
	p.base, p.original = p.saved, p.saved
	d.pathing = p
	d.publishState()
}

func TestResidentEnvelopeAndOwnedViews(t *testing.T) {
	rawTerrain, rawDoodads := fixtureMembers(t, 6, 5, 2)
	rawTerrain = append(rawTerrain, 0x5a, 0x83, 0x11)
	d, err := newFromMembers(rawTerrain, rawDoodads, true, testOptions(OpenOptions{DocumentID: "isolation"}))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	wantTerrain, wantDoodads := bytes.Clone(rawTerrain), bytes.Clone(rawDoodads)
	rawTerrain[0], rawDoodads[0] = 0, 0
	seed, err := d.InitialScene()
	if err != nil || seed.DocID != "isolation" || seed.Revision != 1 || len(seed.Terrain.Points) != 6*5*7 || len(seed.Placements) != 2 {
		t.Fatalf("冷数据异常：%+v %v", seed, err)
	}
	seed.Terrain.Points[0] = 0
	seed.Terrain.GroundIDs[0][0] = 0
	seed.Placements[0].Position[0] = 999
	got, _ := d.ReadOriginalMember("WAR3MAP/W3E")
	if got != nil {
		t.Fatal("无关名称不能冒充地形成员")
	}
	got, err = d.ReadOriginalMember("WAR3MAP.W3E")
	if err != nil || !bytes.Equal(got, wantTerrain) {
		t.Fatalf("原始地形被改写：%v", err)
	}
	got[0] = 0
	data, err := d.serialize()
	if err != nil || len(data.writes) != 0 || !bytes.Equal(data.expected["war3map.w3e"], wantTerrain) || !bytes.Equal(data.expected[doo.FileName], wantDoodads) {
		t.Fatalf("未改文档不应重写成员：%v", err)
	}
}

func TestResidentMixedTransactionRollbackAndNoop(t *testing.T) {
	d := fixtureDocument(t, 9, 9, 1, OpenOptions{})
	before := d.State()
	creation, stable := d.nextCreation, d.nextStableID
	_, err := d.Apply(command(d, "atomic"), Edit{Add: []PlacementSpec{simplePlacement(10, 20)}, Remove: []Handle{{0, 1}}, Height: []HeightEdit{{[4]int{0, 0, 0, 0}, 10000}}})
	if !errors.Is(err, ErrInvalidEdit) || d.State() != before || d.nextCreation != creation || d.nextStableID != stable {
		t.Fatalf("失败事务部分提交：%v %+v", err, d.State())
	}
	result := applyOK(t, d, "atomic", Edit{Add: []PlacementSpec{simplePlacement(10, 20)}, Remove: []Handle{{0, 1}}, Height: []HeightEdit{{[4]int{0, 0, 0, 0}, 512}}})
	if result.Revision != 2 || len(result.Added) != 1 || len(result.Removed) != 1 || len(result.Points) != 1 || !d.State().Dirty {
		t.Fatalf("混合事务没有一次发布：%+v", result)
	}
	if _, err := d.Undo(command(d, "undo")); err != nil {
		t.Fatal(err)
	}
	state := d.State()
	noop := applyOK(t, d, "noop", Edit{Height: []HeightEdit{{[4]int{0, 0, 0, 0}, 1}, {[4]int{0, 0, 0, 0}, -1}}})
	if !noop.Noop || noop.Revision != state.Revision || d.State() != state || !d.State().CanRedo {
		t.Fatal("净空操作改变版本或清除重做")
	}
	_, err = d.Apply(Meta{CommandID: "cas", ExpectedRevision: 1}, Edit{Add: []PlacementSpec{simplePlacement(2, 3)}})
	if !errors.Is(err, ErrRevisionConflict) || d.State() != state {
		t.Fatal("CAS失败改变状态")
	}
}

func TestResidentHistoryStableHandlesAndSpatialBuckets(t *testing.T) {
	d := fixtureDocument(t, 9, 9, 3, OpenOptions{})
	first := applyOK(t, d, "add", Edit{Add: []PlacementSpec{simplePlacement(-512, -512), simplePlacement(512, 512)}})
	handles := []Handle{first.Added[0].Handle, first.Added[1].Handle}
	ids := []int32{d.slots[handles[0].Slot].entry.UniqueID, d.slots[handles[1].Slot].entry.UniqueID}
	rows := d.QueryPlacements([4]float32{-512, -512, -512, -512})
	if len(rows) != 1 || rows[0].Handle != handles[0] {
		t.Fatalf("负边界空间桶异常：%+v", rows)
	}
	removed := applyOK(t, d, "middle-remove", Edit{Remove: []Handle{{1, 1}, handles[0]}})
	if len(removed.Removed) != 2 {
		t.Fatal("中间对象不能原子移除")
	}
	undo, err := d.Undo(command(d, "restore"))
	if err != nil || !reflect.DeepEqual(undo.Added, removed.Removed) {
		t.Fatalf("恢复身份不一致：%+v %v", undo, err)
	}
	if _, err := d.Undo(command(d, "undo-add")); err != nil {
		t.Fatal(err)
	}
	if d.State().Dirty || d.State().PlacementCount != 3 {
		t.Fatal("Undo回源状态未清dirty")
	}
	redo, err := d.Redo(command(d, "redo-add"))
	if err != nil || !reflect.DeepEqual(redo.Added, first.Added) {
		t.Fatalf("Redo未恢复相同句柄：%v", err)
	}
	for index, handle := range handles {
		if d.slots[handle.Slot].entry.UniqueID != ids[index] {
			t.Fatal("Redo改变DOO编号")
		}
	}
	creation := d.nextCreation
	if _, err := d.Undo(command(d, "branch-base")); err != nil {
		t.Fatal(err)
	}
	applyOK(t, d, "branch", Edit{Height: []HeightEdit{{[4]int{1, 1, 1, 1}, 1}}})
	if d.State().CanRedo || d.nextCreation != creation {
		t.Fatal("新分支未清redo或回退编号")
	}
	next := applyOK(t, d, "reuse", Edit{Add: []PlacementSpec{simplePlacement(0, 0)}})
	if next.Added[0].Handle.Generation <= 1 {
		t.Fatal("释放历史后的空槽没有更换代次")
	}
	if _, ok := d.Placement(handles[0]); ok {
		t.Fatal("旧代句柄重新有效")
	}
}

func TestResidentCommandRetryWindowAndFingerprint(t *testing.T) {
	d := fixtureDocument(t, 3, 3, 0, OpenOptions{})
	meta := command(d, "retry")
	edit := Edit{Add: []PlacementSpec{simplePlacement(1, 2)}}
	first, err := d.Apply(meta, edit)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := d.Apply(meta, edit)
	if err != nil || !replay.Replayed || replay.Revision != first.Revision || len(replay.Added) != 0 || d.State().PlacementCount != 1 {
		t.Fatalf("重试重复编辑或重发delta：%+v %v", replay, err)
	}
	edit.Add[0].Angle = 1
	if _, err := d.Apply(meta, edit); !errors.Is(err, ErrCommandConflict) {
		t.Fatalf("冲突命令未拒绝：%v", err)
	}
	for index := 0; index < commandMemoLimit; index++ {
		applyOK(t, d, fmt.Sprintf("noop-%d", index), Edit{})
	}
	if len(d.memos) != commandMemoLimit || len(d.memoOrder) != commandMemoLimit {
		t.Fatal("重试目录失去容量上限")
	}
	edit.Add[0].Angle = 0
	if _, err := d.Apply(meta, edit); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("过窗旧CAS不应重新执行：%v", err)
	}
}

func TestResidentHeightRangeAndDirtyHalo(t *testing.T) {
	d := fixtureDocument(t, 66, 34, 0, OpenOptions{})
	seed, _ := d.InitialScene()
	change := applyOK(t, d, "boundary", Edit{Height: []HeightEdit{{[4]int{31, 16, 33, 16}, 512}}})
	if len(change.Points) != 3 {
		t.Fatal("笔刷点数错误")
	}
	chunks := map[[2]int]bool{}
	for _, chunk := range change.DirtyChunks {
		chunks[[2]int{chunk.X, chunk.Y}] = true
	}
	for _, chunk := range [][2]int{{7, 3}, {8, 3}, {7, 4}, {8, 4}} {
		if !chunks[chunk] {
			t.Fatalf("共享边界或法线halo漏块：%v", change.DirtyChunks)
		}
	}
	current, _ := d.InitialScene()
	for index := 0; index < 66*34; index++ {
		before, after := seed.Terrain.Points[index*7:index*7+7], current.Terrain.Points[index*7:index*7+7]
		want := uint16(8192)
		if index/66 == 16 && index%66 >= 31 && index%66 <= 33 {
			want += 512
		}
		if w3e.GroundHeight(after) != want || w3e.Height(after)&0xc000 != w3e.Height(before)&0xc000 || !bytes.Equal(before[2:], after[2:]) {
			t.Fatalf("点%d非高度字段被修改", index)
		}
	}
	state := d.State()
	for _, edit := range []HeightEdit{{[4]int{0, 0, 0, 0}, -8193}, {[4]int{0, 0, 0, 0}, 8192}, {[4]int{-1, 0, 0, 0}, 1}} {
		if _, err := d.Apply(command(d, "invalid"), Edit{Height: []HeightEdit{edit}}); !errors.Is(err, ErrInvalidEdit) || d.State() != state {
			t.Fatalf("越界输入部分提交：%v", err)
		}
	}
	if _, err := d.Undo(command(d, "undo")); err != nil {
		t.Fatal(err)
	}
	restored, _ := d.InitialScene()
	if !bytes.Equal(restored.Terrain.Points, seed.Terrain.Points) {
		t.Fatal("Undo没有恢复全部原始点字节")
	}
}

func TestResidentBudgetsAndCreationOverflow(t *testing.T) {
	d := fixtureDocument(t, 4, 4, 1, OpenOptions{HistoryBytes: 128})
	before := d.State()
	if _, err := d.Apply(command(d, "too-large"), Edit{Add: []PlacementSpec{simplePlacement(0, 0)}}); !errors.Is(err, ErrHistoryBudget) || d.State() != before {
		t.Fatalf("历史容量未原子拒绝：%v", err)
	}
	d.historyLimit = 1024
	d.nextCreation = math.MaxInt32
	first := applyOK(t, d, "last-id", Edit{Add: []PlacementSpec{simplePlacement(0, 0)}})
	if d.slots[first.Added[0].Handle.Slot].entry.UniqueID != math.MaxInt32 {
		t.Fatal("最后一个合法编号错误")
	}
	before = d.State()
	if _, err := d.Apply(command(d, "overflow"), Edit{Add: []PlacementSpec{simplePlacement(1, 0)}}); !errors.Is(err, ErrInvalidEdit) || d.State() != before {
		t.Fatalf("编号溢出修改文档：%v", err)
	}
	if _, err := d.Apply(command(d, "duplicate-delete"), Edit{Remove: []Handle{{0, 1}, {0, 1}}}); !errors.Is(err, ErrInvalidEdit) {
		t.Fatalf("重复移除未拒绝：%v", err)
	}
	bad := simplePlacement(0, 0)
	bad.Position[2] = float32(math.NaN())
	d.nextCreation = 10
	if _, err := d.Apply(command(d, "bad-position"), Edit{Add: []PlacementSpec{bad}}); !errors.Is(err, ErrInvalidEdit) {
		t.Fatalf("非有限输入未拒绝：%v", err)
	}
}

func TestResidentRepeatedBranchKeepsDirectoriesBounded(t *testing.T) {
	d := fixtureDocument(t, 3, 3, 1, OpenOptions{})
	for index := 0; index < 1200; index++ {
		applyOK(t, d, fmt.Sprintf("add-%d", index), Edit{Add: []PlacementSpec{simplePlacement(float32(index), 0)}})
		if _, err := d.Undo(command(d, fmt.Sprintf("undo-%d", index))); err != nil {
			t.Fatal(err)
		}
	}
	if len(d.slots) > 3 || len(d.free) > 1 || len(d.history) != 1 || len(d.memos) != commandMemoLimit || d.State().Dirty {
		t.Fatalf("旧分支目录持续增长：slots=%d free=%d history=%d memo=%d", len(d.slots), len(d.free), len(d.history), len(d.memos))
	}
}

func TestResidentSerializePreservesUntouchedRecordsAndNetUndo(t *testing.T) {
	d := fixtureDocument(t, 4, 4, 3, OpenOptions{})
	originalTerrain, originalDoodads := bytes.Clone(d.rawTerrain), bytes.Clone(d.rawDoodads)
	original, _ := doo.Parse(originalDoodads)
	change := applyOK(t, d, "mixed", Edit{Add: []PlacementSpec{simplePlacement(7, 8)}, Remove: []Handle{{1, 1}}, Height: []HeightEdit{{[4]int{2, 2, 2, 2}, 512}}})
	data, err := d.serialize()
	// ef07aec起raw正向高度不再物化WPM，夹具对象也无footprint；写集只含W3E与DOO。
	if err != nil || len(data.writes) != 2 || data.writes["war3map.wpm"] != nil {
		t.Fatalf("保存写集异常：%v", err)
	}
	file, err := doo.Parse(data.writes[doo.FileName])
	if err != nil || len(file.Entries) != 3 || !bytes.Equal(file.Special, original.Special) {
		t.Fatalf("保存DOO尾或数量错误：%v", err)
	}
	if !bytes.Equal(file.Entries[0].OriginalBytes(), original.Entries[0].OriginalBytes()) || !bytes.Equal(file.Entries[1].OriginalBytes(), original.Entries[2].OriginalBytes()) {
		t.Fatal("未编辑DOO记录字节被规范化")
	}
	change.Added[0].Position[0] = 999
	change.Points[0].After[0] = 0
	if d.slots[3].entry.X != 7 || w3e.GroundHeight(d.point(2*4+2)) != 8704 {
		t.Fatal("调用方改delta污染作者正文")
	}
	if _, err := d.Undo(command(d, "undo")); err != nil {
		t.Fatal(err)
	}
	data, err = d.serialize()
	if err != nil || len(data.writes) != 1 || data.writes["war3map.wpm"] == nil || !bytes.Equal(data.expected[doo.FileName], originalDoodads) || !bytes.Equal(data.expected["war3map.w3e"], originalTerrain) {
		t.Fatalf("净Undo仍写成员：%v", err)
	}
}

func TestResidentMissingDoodadsAndClosedContract(t *testing.T) {
	terrain, _ := fixtureMembers(t, 3, 3, 0)
	d, err := newFromMembers(terrain, nil, false, testOptions(OpenOptions{DocumentID: "missing"}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.ReadOriginalMember(doo.FileName); !errors.Is(err, ErrMemberNotFound) {
		t.Fatalf("缺DOO未明确报告：%v", err)
	}
	applyOK(t, d, "new", Edit{Add: []PlacementSpec{simplePlacement(1, 2)}})
	data, err := d.serialize()
	if err != nil {
		t.Fatal(err)
	}
	file, err := doo.Parse(data.writes[doo.FileName])
	if err != nil || file.Version != 8 || file.SubVersion != 11 {
		t.Fatalf("新DOO无效：%v", err)
	}
	if _, err := doo.ParseSpecial(file.Special); err != nil {
		t.Fatalf("空特殊尾无效：%v", err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil || !d.State().Closed {
		t.Fatalf("关闭不幂等：%v", err)
	}
	if _, err := d.Apply(Meta{CommandID: "closed", ExpectedRevision: 1}, Edit{}); !errors.Is(err, ErrClosed) {
		t.Fatal("关闭后仍能写")
	}
	if _, err := d.InitialScene(); !errors.Is(err, ErrClosed) {
		t.Fatal("关闭后仍能冷交接")
	}
	if _, ok := d.Placement(Handle{0, 1}); ok || d.QueryPlacements([4]float32{-1, -1, 1, 1}) != nil {
		t.Fatal("关闭后查询仍返回对象")
	}
}

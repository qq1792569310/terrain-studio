package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

func r15AppSpecialFixture(t *testing.T) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	return r9AppPrepared(t, 4, false, func(f, g map[string][]byte) {
		g[`ui\worldeditdata.txt`] = []byte("[DoodadCategories]\nC=真实全局登记\n")
		var table bytes.Buffer
		table.WriteString("ID;PWXL;N;E\nC;X1;Y1;K\"ID\"\nC;X2;K\"file\"\nC;X3;K\"numVar\"\nC;X4;K\"pathTex\"\nC;X5;K\"category\"\n")
		for n := 0; n < 4; n++ {
			cat := "C"
			if n == 3 {
				cat = "B"
			}
			fmt.Fprintf(&table, "C;X1;Y%d;K\"S%03d\"\nC;X2;K\"model%d\"\nC;X3;K1\nC;X4;K\"path.blp\"\nC;X5;K%q\n", n+2, n, n, cat)
		}
		f[`doodads\doodads.slk`] = table.Bytes()
		f[`terrainart\clifftypes.slk`] = []byte("ID;PWXL;N;E\nC;X1;Y1;K\"ID\"\nC;X2;K\"cliffModelDir\"\nC;X3;K\"rampModelDir\"\nC;X4;K\"groundTile\"\nC;X5;K\"upperTile\"\nC;X6;K\"texDir\"\nC;X7;K\"texFile\"\nC;X1;Y2;K\"CLIF\"\nC;X2;K\"Cliffs\"\nC;X3;K\"CliffTrans\"\nC;X4;K\"Ldrt\"\nC;X5;K\"Ldrt\"\nC;X6;K\"replacement\"\nC;X7;K\"cliff\"\n")
		tail := make([]byte, 8+4*16)
		binary.LittleEndian.PutUint32(tail[4:], 4)
		for n, xy := range [][2]uint32{{8, 8}, {8, 8}, {16, 16}, {2, 11}} {
			at := 8 + n*16
			copy(tail[at:], fmt.Sprintf("S%03d", n))
			binary.LittleEndian.PutUint32(tail[at+4:], uint32(n+1))
			binary.LittleEndian.PutUint32(tail[at+8:], xy[0])
			binary.LittleEndian.PutUint32(tail[at+12:], xy[1])
		}
		binary.LittleEndian.PutUint32(tail[12:], 0xfedcba98)
		d, _ := doo.Parse(f["war3map.doo"])
		d.Special = tail
		f["war3map.doo"], _ = d.Build()
		terrain, _ := w3e.Parse(f["war3map.w3e"])
		terrain.Points[(3*17+3)*7+4] |= 0x10
		f["war3map.w3e"] = terrain.Build()
	})
}

func r15SpecialQuery(d *editdoc.Document) editdoc.SpecialQuery {
	s := d.State()
	return editdoc.SpecialQuery{DocID: s.DocID, ExpectedRevision: s.Revision, ExpectedTerrainOrder: s.TerrainOrder, Limit: 256}
}

// 只接纳A/B同体候选并发布C镜像；此CPU辅助不冒实际GPU执行/呈现。
func r15AcceptSpecialCPU(t *testing.T, p *sceneimport.Prepared, s *terrainSurface, d editdoc.ChangeSet) {
	t.Helper()
	converted, err := bridgeDelta(d, p, p.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := planTerrainDelta(s, p, converted)
	if err != nil {
		t.Fatal(err)
	}
	publishWaterMirror(p, nil, d.Terrain)
	publishTerrainMirror(p, plan, d.Terrain.AfterSurface())
	p.Scene.Blight.State = d.Terrain.AfterBlight()
	p.Blight.State = p.Scene.Blight.State
	updatePreparedMirror(p, d)
	p.Scene.Revision = d.Revision
}

func TestR15ControllerOrderedSpecialAndCanonicalHistory(t *testing.T) {
	p, d := r15AppSpecialFixture(t)
	if !p.RampReady() || p.SpecialUniverse == nil {
		t.Fatal("真实Prepare没有完整特殊固定池", p.Cliffs.TopologyPreparation)
	}
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := d.ReadSpecial(r15SpecialQuery(d))
	if err != nil || initial.Total != 3 || initial.Info.Persistence.Canonical || initial.Rows[1].NativeFirstAtOrigin || initial.Rows[2].TypeID != ([4]byte{'S', '0', '0', '3'}) {
		t.Fatal(initial, err)
	}
	nonfirst := editdoc.SpecialEdit{Steps: []editdoc.SpecialStep{{Remove: &editdoc.SpecialRemove{Handle: initial.Rows[1].Handle}}}}
	before := d.State()
	if _, err = d.ApplySpecial(editdoc.Meta{CommandID: "not-first", ExpectedRevision: before.Revision}, nonfirst); !errors.Is(err, editdoc.ErrSpecialNotFirstAtOrigin) || d.State() != before {
		t.Fatal("公有非首origin未原子拒", err)
	}
	original := editdoc.SpecialEdit{Steps: []editdoc.SpecialStep{{Place: &editdoc.SpecialPlace{TypeID: [4]byte{'S', '0', '0', '0'}, World: [2]float32{-512, -512}}}}}
	cmd := Command{Action: "special.edit", Special: &original}
	if err = cloneSpecialCommand(&cmd); err != nil {
		t.Fatal(err)
	}
	original.Steps[0].Place.World[0] = 99999
	if cmd.Special.Steps[0].Place.World[0] != -512 {
		t.Fatal("队列正文借用外部")
	}
	meta := editdoc.Meta{CommandID: "place", ExpectedRevision: before.Revision}
	change, err := d.ApplySpecial(meta, *cmd.Special)
	if err != nil || change.Noop || change.Terrain == nil || change.Terrain.StageCount() != 0 || change.Terrain.SpecialTransition() == nil {
		t.Fatal(change, err)
	}
	if !specialRampAllowed(change.Terrain, editdoc.TerrainPointChange{X: 3, Y: 3, Before: [7]byte{0, 32, 0, 0, 0x10, 0, 0xf2}, After: [7]byte{0, 32, 0, 0, 0, 0, 2}}) {
		t.Fatal("原即时clear未授窄证明")
	}
	r15AcceptSpecialCPU(t, p, surface, change)
	view, _ := d.ReadSpecial(r15SpecialQuery(d))
	if !view.Info.Persistence.Canonical || !d.State().Dirty || view.Total != 4 {
		t.Fatal(view, d.State())
	}
	replay, err := d.ApplySpecial(meta, *cmd.Special)
	if err != nil || !replay.Replayed || replay.Terrain != nil {
		t.Fatal("memo再次执行", err)
	}
	undo, err := d.Undo(editdoc.Meta{CommandID: "undo-place", ExpectedRevision: d.State().Revision})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = bridgeDelta(undo, p, p.Scene.Revision); err != nil {
		t.Fatal("真实28B历史ramp恢复被拒", err)
	}
	r15AcceptSpecialCPU(t, p, surface, undo)
	view, _ = d.ReadSpecial(r15SpecialQuery(d))
	if !view.Info.Persistence.Canonical || view.Total != 3 || !d.State().Dirty {
		t.Fatal("Undo退回raw或复活inactive", view, d.State())
	}
	points, err := d.ReadTerrain(d.State().Revision, [4]int{3, 3, 3, 3})
	if err != nil || points.Points[0][4]&0x10 == 0 {
		t.Fatal("28B原ramp未恢复", err)
	}
	redo, err := d.Redo(editdoc.Meta{CommandID: "redo-place", ExpectedRevision: d.State().Revision})
	if err != nil {
		t.Fatal(err)
	}
	r15AcceptSpecialCPU(t, p, surface, redo)
	view, _ = d.ReadSpecial(r15SpecialQuery(d))
	h := view.Rows[len(view.Rows)-1].Handle
	state := d.State()
	_, err = d.ApplySpecial(editdoc.Meta{CommandID: "reset-bad", ExpectedRevision: state.Revision}, editdoc.SpecialEdit{Steps: []editdoc.SpecialStep{{Reset: &editdoc.SpecialReset{Handle: h, TargetTypeID: [4]byte{'S', '0', '0', '1'}, World: [2]float32{999999, 999999}}}}})
	if !errors.Is(err, editdoc.ErrSpecialResetTargetRejected) || d.State() != state {
		t.Fatal("Reset只删旧体或半翻latch", err)
	}
	reset, err := d.ApplySpecial(editdoc.Meta{CommandID: "reset", ExpectedRevision: state.Revision}, editdoc.SpecialEdit{Steps: []editdoc.SpecialStep{{Reset: &editdoc.SpecialReset{Handle: h, TargetTypeID: [4]byte{'S', '0', '0', '1'}, World: [2]float32{-256, -512}}}}})
	if err != nil {
		t.Fatal(err)
	}
	r15AcceptSpecialCPU(t, p, surface, reset)
	view, _ = d.ReadSpecial(r15SpecialQuery(d))
	last := view.Rows[len(view.Rows)-1]
	if last.Handle != h || last.TypeID != ([4]byte{'S', '0', '0', '1'}) || last.Origin != ([2]int32{5, 3}) {
		t.Fatal("原子位移/显式TypeID没有保逻辑Handle", last)
	}
	fake := editdoc.TerrainPointChange{X: 3, Y: 3, Before: [7]byte{0, 32, 0, 0, 0, 0, 0xf2}, After: [7]byte{0, 32, 0, 0, 0x90, 0, 0xf2}}
	if _, err = terrainChangeKindsFromPlan([]editdoc.TerrainPointChange{fake}, redo.Terrain, false, false); err == nil {
		t.Fatal("历史证明放开shadow/伪slot")
	}
}

func TestR15ControllerSpecialLayerWaterBuildAndWarmRecovery(t *testing.T) {
	p, d := r15AppSpecialFixture(t)
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	// 该构造器只签发真实Order0冷CP；热状态必须沿后继Plan而非重新冒冷构造。
	cp, err := render.NewCliffRecoveryState(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	change, err := d.ApplySpecial(editdoc.Meta{CommandID: "place-then-build", ExpectedRevision: 1}, editdoc.SpecialEdit{Steps: []editdoc.SpecialStep{{Place: &editdoc.SpecialPlace{TypeID: [4]byte{'S', '0', '0', '0'}, World: [2]float32{-512, -512}}}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(change.Terrain.SchedulePatch().Actions) != 0 {
		t.Fatal("作者提前执行整块Build")
	}
	marked := false
	for _, c := range change.Terrain.AfterSurface().ScheduleChunks() {
		marked = marked || c.Dirty&0x8000 != 0
	}
	if !marked {
		t.Fatal("没有真实WORD8000标记")
	}
	r15AcceptSpecialCPU(t, p, surface, change)
	request := r11Request(p.Cliffs.State, 7, 1)
	snapshot, err := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if err != nil {
		t.Fatal(err)
	}
	in, err := scheduleWorkerInput(snapshot, request)
	if err != nil {
		t.Fatal(err)
	}
	maintenance, err := d.PlanMaintenance(editdoc.Meta{CommandID: "build", ExpectedRevision: d.State().Revision}, in)
	if err != nil {
		t.Fatal(err)
	}
	built := false
	for _, a := range maintenance.Terrain.SchedulePatch().Actions {
		built = built || a.Kind == cliff.ScheduleBuild
	}
	if !built {
		t.Fatal("后继维护没按原8000走Build")
	}
	r15AcceptSpecialCPU(t, p, surface, maintenance)
	beforeRows, err := d.ReadSpecial(r15SpecialQuery(d))
	if err != nil {
		t.Fatal(err)
	}
	r10Begin(t, d, p, "layer-auto", editdoc.CliffRaiseOne)
	auto := r10Stamp(t, d, "layer-auto", 1)
	r10End(t, d, "layer-auto", 1)
	afterRows, err := d.ReadSpecial(r15SpecialQuery(d))
	if err != nil || auto.Terrain.SpecialTransition() == nil || afterRows.Total >= beforeRows.Total {
		t.Fatal("真实层变化没有自动原序清退", beforeRows.Total, afterRows.Total, err)
	}
	r15AcceptSpecialCPU(t, p, surface, auto)
	fresh, err := sceneimport.PrepareRecovery(context.Background(), d, p)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.SpecialUniverse != p.SpecialUniverse || fresh.Cliffs.State.SpecialRuntime() != p.Cliffs.State.SpecialRuntime() || fresh.Scene.NativePoints.Info().Key != p.Scene.NativePoints.Info().Key || cp.Info().StateKey == render.AssetKey(fresh.Cliffs.State.Info().Key) {
		t.Fatal("暖根或旧CP被最新状态倒写")
	}
	// 非空普通岸浪/PRE2共用同一进程队列；不把该CPU路径冒实际客户端GPU图像。
	effects := r13EffectPrepared(t, "fx-scope", true, false)
	clock := r13EffectClock(t, effects)
	owner, err := NewProcessRuntime(r8AppProcess(t))
	if err != nil {
		t.Fatal(err)
	}
	session, err := owner.installEffects(context.Background(), effects, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	frame, _, err := owner.publishEffects(context.Background(), session, clock, r13EffectView(t), time.Unix(100, 0))
	if err != nil {
		t.Fatal(err)
	}
	if session == nil || frame.PRE2 == nil || frame.PRE2.EmitterCount() == 0 || !reflect.DeepEqual(effects.Scene.Models[0].PRE2, effects.Shore.Families[0].Slots[0].Asset.PRE2) {
		t.Fatal("普通水岸浪未共用真实PRE2源")
	}
}

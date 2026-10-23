package app

import (
	"encoding/binary"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func TestControllerGUIStampBindsActualSerialState(t *testing.T) {
	state := editdoc.State{DocID: "doc", Revision: 7, ActiveStrokeID: "stroke", StrokeSequence: 1}
	stamp := editdoc.BrushStamp{StrokeID: "stroke", Sequence: 2}
	gui := Command{Action: "brush.stamp", DocID: "doc", ExpectedRevision: 3, BrushStamp: &stamp, gui: true, cameraRevision: 9}
	for _, revision := range []uint64{7, 8, 8, 9} {
		state.Revision = revision
		bound, err := bindWorkerCommand(gui, state, 9)
		if err != nil || bound.ExpectedRevision != revision {
			t.Fatal("GUI事件提前固定了作者代")
		}
	}
	external := gui
	external.gui = false
	bound, err := bindWorkerCommand(external, state, 9)
	if err != nil || bound.ExpectedRevision != 3 {
		t.Fatal("外部CAS被自动授权覆盖")
	}
	if _, err = bindWorkerCommand(gui, state, 10); err == nil {
		t.Fatal("旧相机输入未拒绝")
	}
	state.DocID = "new-doc"
	if _, err = bindWorkerCommand(gui, state, 9); err == nil {
		t.Fatal("切图后的同版本输入被转投")
	}
	state.DocID = "doc"
	state.StrokeSequence = 4
	end := editdoc.BrushEnd{StrokeID: "stroke", LastSequence: 90, Cancelled: true}
	gui.Action = "brush.end"
	gui.BrushStamp = nil
	gui.BrushEnd = &end
	bound, err = bindWorkerCommand(gui, state, 10)
	if err != nil || bound.BrushEnd.LastSequence != 4 || !bound.BrushEnd.Cancelled || end.LastSequence != 90 {
		t.Fatal("End没有使用实际成功序号，或改了原请求")
	}
}
func TestControllerBrushPayloadOwnershipAndOpenOrdering(t *testing.T) {
	payload := editdoc.BrushStamp{StrokeID: "stroke", Sequence: 1, World: [2]float64{3, 7}}
	cmd := Command{Action: "brush.stamp", BrushStamp: &payload}
	if err := cloneBrushCommand(&cmd); err != nil {
		t.Fatal(err)
	}
	payload.World[0] = 90
	if cmd.BrushStamp.World[0] != 3 {
		t.Fatal("队列借用了调用方正文")
	}
	cmd.BrushEnd = &editdoc.BrushEnd{}
	if cloneBrushCommand(&cmd) == nil {
		t.Fatal("混合笔刷正文被接纳")
	}
	delta := editdoc.ChangeSet{DocID: "old", BaseRevision: 3, Revision: 4}
	if !eventStillCurrent(event{generation: 1, delta: &delta}, 2, "old") {
		t.Fatal("新Open后台期间丢掉现有文档已提交修改")
	}
	if eventStillCurrent(event{generation: 1, delta: &delta}, 2, "new") {
		t.Fatal("旧delta进入新文档")
	}
	if eventStillCurrent(event{generation: 1}, 2, "old") {
		t.Fatal("过期冷候选仍被安装")
	}
}
func TestControllerTerrainAndObjectBridgeIsComplete(t *testing.T) {
	p := &sceneimport.Prepared{Scene: render.InitialScene{DocID: "doc"}, Terrain: editdoc.TerrainSeed{Width: 3, Height: 3}, GroundBytes: make([]byte, 63), Placements: map[editdoc.Handle]editdoc.Placement{}}
	before := [7]byte{0, 0xa0, 3, 4, 0, 6, 2}
	after := before
	after[0] = 4
	copy(p.GroundBytes[4*7:], before[:])
	id := [4]byte{'T', 'E', 'S', 'T'}
	profile := sceneimport.Profile{TypeID: id, Ready: true, Editable: true, DefinitionScale: 1}
	p.Profiles = []sceneimport.Profile{profile}
	old := editdoc.Placement{Handle: editdoc.Handle{Slot: 7, Generation: 2}, TypeID: id, Life: 255, Scale: [3]float32{1, 1, 1}}
	p.Placements[old.Handle] = old
	updated := old
	updated.Position = [3]float32{4, 8, 12}
	updated.Angle = .5
	updated.RuntimeAngle = .5
	updated.Scale = [3]float32{2, 3, 4}
	delta := editdoc.ChangeSet{DocID: "doc", BaseRevision: 2, Revision: 3, Points: []editdoc.TerrainPointChange{{X: 1, Y: 1, Before: before, After: after}}, DirtyChunks: []editdoc.DirtyChunk{{X: 0, Y: 0, Mask: editdoc.DirtyGeometry | editdoc.DirtyBounds}}, Updated: []editdoc.PlacementChange{{Before: old, After: updated}}}
	out, err := bridgeDelta(delta, p, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Terrain) != 1 || out.Terrain[0].After != after || out.Terrain[0].Index != 4 || out.Dirty[0].Mask&render.DirtyNormals == 0 || out.Dirty[0].Mask&render.DirtyShadeReceiver == 0 {
		t.Fatal("点或派生域丢失")
	}
	if len(out.Updated) != 1 || out.Updated[0].Before.ID != out.Updated[0].After.ID || out.Updated[0].After.World[12] != 4 || out.Updated[0].After.World[13] != 12 || p.Placements[old.Handle] != old {
		t.Fatal("同身份变换或源镜像隔离错误")
	}
	delta.Points[0].After[1] ^= 0x80
	if _, err = bridgeDelta(delta, p, 2); err == nil {
		t.Fatal("未支持作者位混入高度delta")
	}
}
func TestControllerPresentationNeedsFreshCompleteIdentity(t *testing.T) {
	now := time.Now().UTC()
	g := frameGoal{Scene: 8, AfterToken: 13, Camera: 3, Environment: 5, Simulation: 1, AfterSample: 3}
	j := Job{DocID: "doc", Revision: 7}
	r := render.Receipt{Identity: render.FrameIdentity{DocID: "doc", Scene: 8, Token: 14, Revision: 7, View: 1, ViewEpoch: 2, CameraRevision: 3, EnvironmentRevision: 5, SimulationRevision: 1, SampleSerial: 4}, Submission: 6, DeviceEpoch: 2, FlightCount: 3, Width: 800, Height: 600, CompletedUTC: now, PresentedUTC: now}
	if !goalMatches(g, j, &r, 800, 600) {
		t.Fatal("匹配的双门票据被拒绝")
	}
	for _, change := range []func(*render.Receipt){func(v *render.Receipt) { v.Identity.Scene++ }, func(v *render.Receipt) { v.Identity.EnvironmentRevision++ }, func(v *render.Receipt) { v.Identity.CameraRevision++ }, func(v *render.Receipt) { v.Identity.Token = 13 }, func(v *render.Receipt) { v.PresentedUTC = time.Time{} }, func(v *render.Receipt) { v.Width = 799 }} {
		bad := r
		change(&bad)
		if goalMatches(g, j, &bad, 800, 600) {
			t.Fatal("旧图/单门/旧视口被标新状态")
		}
	}
	newView := r
	newView.Identity.CameraRevision++
	if !goalSuperseded(g, j, &newView) {
		t.Fatal("新相机呈现后旧状态永久卡在作者已提交")
	}
	newView.PresentedUTC = time.Time{}
	if goalSuperseded(g, j, &newView) {
		t.Fatal("单completion就把等待状态当已被呈现取代")
	}
	c := &Controller{width: 800, height: 600, lifecycle: HostActive, jobs: map[string]Job{"pending": {Status: "author_committed"}}}
	if err := c.HostState(HostSuspended, 0, 0); err != nil {
		t.Fatal(err)
	}
	if c.width != 800 || c.height != 600 || c.jobs["pending"].Status != "author_committed" {
		t.Fatal("最小化丢失作者等待或合法视口")
	}
	if err := c.HostState(HostActive, 900, 700); err != nil || !c.cameraPending {
		t.Fatal("恢复未要求新视口")
	}
}
func TestControllerPickingUsesActualTrianglesAndRawHeight(t *testing.T) {
	p := &sceneimport.Prepared{Terrain: editdoc.TerrainSeed{Width: 3, Height: 3}, GroundBytes: make([]byte, 63)}
	for n := 0; n < 9; n++ {
		binary.LittleEndian.PutUint16(p.GroundBytes[n*7:], 8192)
		p.GroundBytes[n*7+6] = 7
	}
	// 非ramp只消费raw ground，不能按cliffLayer再抬高640世界单位。
	hit, ok := pickGround(p, [3]float64{64, 64, 100}, [3]float64{0, 0, -1}, 200)
	if !ok || hit != [3]float64{64, 64, 0} {
		t.Fatalf("真实地表拾取不符：%v/%v", hit, ok)
	}
	binary.LittleEndian.PutUint16(p.GroundBytes[1*7:], 8192+512)
	hit, ok = pickGround(p, [3]float64{64, 32, 200}, [3]float64{0, 0, -1}, 300)
	if !ok || hit[2] != 64 {
		t.Fatalf("斜三角不是平面或分段近似：%v", hit)
	}
	if _, ok = pickGround(p, [3]float64{-1, 64, 100}, [3]float64{0, 0, -1}, 200); ok {
		t.Fatal("图外射线伪命中")
	}
	if _, ok = pickGround(p, [3]float64{64, 64, 200}, [3]float64{0, 0, 1}, 200); ok {
		t.Fatal("背离地表的竖直射线以无穷距离伪命中")
	}
}

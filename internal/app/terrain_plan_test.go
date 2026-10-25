package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 无GPU的受信CPU夹具：真实A文档/完整目录；count0是已核完整首孔，不是假资源缺省。
func r10AppFixture(t *testing.T) (*sceneimport.Prepared, *editdoc.Document) {
	return r10AppFixtureKind(t, false)
}
func r10AppFixtureKind(t *testing.T, maintenance bool, ramp ...bool) (*sceneimport.Prepared, *editdoc.Document) {
	return r10AppFixtureSized(t, maintenance, 17, ramp...)
}

// 只有本批规模子例选33/65；原13个共享调用者仍走原17点与原字面正文。
func r10AppFixtureSized(t *testing.T, maintenance bool, width int, ramp ...bool) (*sceneimport.Prepared, *editdoc.Document) {
	return r10AppFixtureSizedNative(t, maintenance, width, false, ramp...)
}

// Native模式在选择/Surface/荒芜前构造唯一冷根；旧入口保持明确dense来源。
func r10AppFixtureSizedNative(t *testing.T, maintenance bool, width int, nativeRuntime bool, ramp ...bool) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	logicalCold := len(ramp) > 0 && ramp[0]
	if width != 17 && (width != 33 && width != 65 || !logicalCold || maintenance) {
		t.Fatal("规模fixture只允许明示33/65点真逻辑冷平地")
	}
	var p *sceneimport.Prepared
	if logicalCold {
		p = r11UnbuiltFixture(width)
	} else {
		p = r6AppPrepared(t, 17, 17, [2]float32{-1024, -1024})
	}
	p.Terrain.CliffIDs = [][4]byte{{'C', 'L', 'I', 'F'}}
	for n := range p.Scene.Terrain.Points {
		p.Scene.Terrain.Points[n][5] = 11
		p.Scene.Terrain.Points[n][6] = 0xf2
	}
	if len(ramp) > 1 && ramp[1] {
		id := p.Terrain.GroundIDs[0]
		p.Terrain.GroundIDs = make([][4]byte, 16)
		for j := range p.Terrain.GroundIDs {
			p.Terrain.GroundIDs[j] = id
		}
	}
	if len(ramp) > 0 && ramp[0] {
		for n := range p.Scene.Terrain.Points {
			p.Scene.Terrain.Points[n][5] = 0
			p.Scene.Terrain.Points[n][6] = 2
			if width == 17 && n%width >= 5 {
				p.Scene.Terrain.Points[n][6] = 3
			}
		}
	}
	if maintenance {
		p.Terrain.CliffIDs = make([][4]byte, 17)
		for n := range p.Terrain.CliffIDs {
			p.Terrain.CliffIDs[n] = [4]byte{'C', '0', '0', '0'}
		}
		p.Terrain.CliffIDs[16] = [4]byte{'C', 'L', 'd', 'i'}
		// A独立V05的9×9 B5字面量平移至同原序内域；不读生产结果反造。
		variation := []byte{11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 75, 75, 43, 43, 43, 11, 11, 11, 11, 75, 43, 11, 75, 43, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 43, 43, 75, 75, 11, 11, 11, 11, 11, 75, 75, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11, 11}
		for n := range p.Scene.Terrain.Points {
			p.Scene.Terrain.Points[n][6] = 2
		}
		for n, v := range variation {
			p.Scene.Terrain.Points[(n/9)*width+n%9][5] = v
		}
	}
	for n, v := range p.Scene.Terrain.Points {
		copy(p.GroundBytes[n*7:], v[:])
	}
	p.Terrain.Points = bytes.Clone(p.GroundBytes)
	p.Rules.MinHeight = -2048
	p.Rules.MaxSlope = 85
	// 冷规则逐项对应完整原表；重复ID仍占原位置，不按可显示范围截断。
	p.Rules.Blight = &editdoc.BlightBrushRules{DCT: editdoc.BuildBlightDCT(0, 0, 0, 0, 0), Ground: make([]editdoc.BlightGroundRule, len(p.Terrain.GroundIDs))}
	for n, id := range p.Terrain.GroundIDs {
		p.Rules.Blight.Ground[n] = editdoc.BlightGroundRule{ID: id, Present: true, Priority: 1}
	}
	for n := range p.Rules.TextureWeights {
		p.Rules.TextureWeights[n] = 1
	}
	origin := p.Terrain.CenterX
	body := (&w3e.Terrain{Version: 11, MainTileset: 'L', Custom: 1, Width: int32(width), Height: int32(width), CenterX: origin, CenterY: origin, GroundIDs: p.Terrain.GroundIDs, CliffIDs: p.Terrain.CliffIDs, Points: bytes.Clone(p.GroundBytes)}).Build()
	if nativeRuntime {
		native, err := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: sha256.Sum256(body), Width: uint32(width), Height: uint32(width), GroundCount: uint32(len(p.Terrain.GroundIDs)), CenterX: origin, CenterY: origin, DiskPoints: p.Scene.Terrain.Points, Limits: water.NativePointLimits{MaxOwnedBytes: 64 << 20, MaxWorkSteps: 4096}})
		if err != nil {
			t.Fatal(err)
		}
		p.Scene.NativePoints = native
	}
	height, e := special.CompileHeight(special.HeightInput{Value: 1234, SourceKey: special.Key{13}})
	if e != nil {
		t.Fatal(e)
	}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: "doc", SourceSHA: sha256.Sum256(body), Revision: 1}, Ground: height.Ground(), View: water.GroundView{Width: uint32(width), Height: uint32(width), Points: p.Scene.Terrain.Points, Native: p.Scene.NativePoints, Deformation: water.GroundDeformationInactive}}
	limits := cliff.Limits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}
	layout, e := cliff.CompileLayout(cliff.GridInput{Width: uint32(width), Height: uint32(width), AuthorOrigin: cliff.Vec2{origin, origin}})
	if e != nil {
		t.Fatal(e)
	}
	in := cliff.SelectionInput{Layout: layout, Snapshot: snapshot, GroundIDs: []cliff.FourCC{cliff.FourCC(p.Terrain.GroundIDs[0])}, Profile: cliff.KKWEEditorPreviewProfile(), Limits: limits}
	in.GroundIDs = nil
	for _, id := range p.Terrain.GroundIDs {
		in.GroundIDs = append(in.GroundIDs, cliff.FourCC(id))
	}
	for _, id := range p.Terrain.CliffIDs {
		in.CliffIDs = append(in.CliffIDs, cliff.FourCC(id))
	}
	planSelection, compileCold := cliff.PlanSelection, cliff.CompileCold
	if logicalCold {
		planSelection, compileCold = cliff.PlanLogicalSelection, cliff.CompileLogicalCold
	}
	selectionPlan, e := planSelection(in)
	if e != nil {
		t.Fatal(e)
	}
	var initialRows []cliff.CliffTypeRow
	for _, req := range selectionPlan.RequiredCliffTypes() {
		initialRows = append(initialRows, cliff.CliffTypeRow{PaletteIndex: req.PaletteIndex, ID: req.ID, ModelStem: `Cliffs\Cliffs`, RampStem: `CliffTrans\CliffTrans`, GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: in.GroundIDs[0]}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: in.GroundIDs[0]}})
	}
	selected, e := cliff.BeginSelection(selectionPlan, initialRows)
	for e == nil && selected.Selection == nil {
		answers := make([]cliff.ModelPresence, len(selected.Probes))
		for j, probe := range selected.Probes {
			answers[j] = cliff.ModelPresence{ProbeID: probe.ID, Path: probe.Path}
		}
		selected, e = cliff.AdvanceSelection(selected.Cursor, answers)
	}
	if e != nil || selected.Selection == nil {
		t.Fatal(e)
	}
	state, e := compileCold(cliff.ColdInput{Layout: in.Layout, Snapshot: snapshot, Selection: selected.Selection, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	cp, e := cliff.PlanTopologyCatalog(cliff.TopologyCatalogInput{Initial: in, InitialSelection: selected.Selection, Height: height, SourceKey: cliff.Key{14}})
	if e != nil {
		t.Fatal(e)
	}
	rows := []cliff.CliffTypeRow{{PaletteIndex: 0, ID: in.CliffIDs[0], ModelStem: `Cliffs\Cliffs`, RampStem: `CliffTrans\CliffTrans`, GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: in.GroundIDs[0]}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: in.GroundIDs[0]}}}
	step, e := cliff.BeginTopologyCatalog(cp, rows)
	for e == nil && step.Selection == nil {
		probe := step.Probes[0]
		step, e = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: probe.ID, Path: probe.Path})
	}
	if e != nil {
		t.Fatal(e)
	}
	catalog, e := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{GroundIDs: step.Selection.RequiredGroundIDs(), SourceKey: cliff.Key{14}, OwnedBytes: p.Cliffs.CatalogBytes})
	if e != nil {
		t.Fatal(e)
	}
	layers, e := special.CompileLayerState(special.LayerInput{Width: uint32(width), Height: uint32(width), Point: func(id uint32) ([7]byte, error) {
		if p.Scene.NativePoints != nil {
			return p.Scene.NativePoints.ProjectAuthor(id, [7]byte{0, 0, 0, 0, 0, 0, 15})
		}
		return p.Scene.Terrain.Points[id], nil
	}, Limits: special.LayerLimits{MaxOwnedBytes: 512 << 20, MaxValidationPoints: 16777216}})
	if e != nil {
		t.Fatal(e)
	}
	state, e = cliff.BindTopology(state, cliff.TopologyBindInput{Catalog: catalog, Layers: layers, Snapshot: snapshot, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	if logicalCold {
		state, e = cliff.ColdSchedule(state, limits)
		if e != nil {
			t.Fatal(e)
		}
	}
	p.Cliffs.State, p.Cliffs.Ground = state, height.Ground()
	p.Scene.Cliffs.State, p.Scene.Cliffs.Ground = state, height.Ground()
	pool := []render.TopologyGroundBinding{{Ground: p.Scene.Ground[0], ObjectKey: cliff.TextureObjectKey{2}, SourceKey: render.LogicalSourceKey{3}}}
	p.Cliffs.Topology = &sceneimport.PreparedTopology{Catalog: catalog, GroundPool: pool, Height: height, SourceKey: cliff.Key{14}}
	p.Scene.Cliffs.TopologyGroundPool = pool
	if logicalCold {
		r11LogicalBlight(t, p)
	} else {
		r7RecoveryBlight(t, p)
	}
	doo := make([]byte, 24)
	copy(doo, "W3do")
	doo[4], doo[8] = 8, 11
	wpmSide := uint32((width - 1) * 4)
	wpm := make([]byte, 16+int(wpmSide)*int(wpmSide))
	copy(wpm, "MP3W")
	binary.LittleEndian.PutUint32(wpm[8:], wpmSide)
	binary.LittleEndian.PutUint32(wpm[12:], wpmSide)
	for n := 16; n < len(wpm); n++ {
		wpm[n] = 0x40
	}
	path := filepath.Join(t.TempDir(), "r10.w3x")
	a, e := mpq.Create(path, 4096)
	if e != nil {
		t.Fatal(e)
	}
	for name, data := range map[string][]byte{"war3map.w3e": body, "war3map.doo": doo, "war3map.wpm": wpm} {
		if e = a.Upsert(name, data); e != nil {
			_ = a.Close()
			t.Fatal(e)
		}
	}
	if e = a.Close(); e != nil {
		t.Fatal(e)
	}
	doc, e := editdoc.Open(path, editdoc.OpenOptions{DocumentID: "doc", WorkDir: t.TempDir(), BrushRules: &p.Rules, Random: r8AppProcess(t), TerrainPolicy: func(editdoc.TerrainIntent) error { return nil }})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = doc.Close() })
	edge := origin + float32(width-1)*128
	pr := editdoc.PathingRules{ID: "r10-pathing", DocID: "doc", Revision: 1, Bounds: [4][2]float32{{origin, origin}, {edge, origin}, {origin, edge}, {edge, edge}}, Ground: []editdoc.GroundPathingRule{{ID: p.Terrain.GroundIDs[0], Buildable: 1, Walkable: 1, Flyable: 1}}, Water: editdoc.WaterPathingRule{Present: true, DeepLevelPathing: 64}}
	if e = doc.BindPathingRules(pr); e != nil {
		t.Fatal(e)
	}
	p.PathingRules = pr
	if len(ramp) > 0 && ramp[0] {
		r11InstallFixtureMaterials(t, p)
	}
	if e = bindPreparedTerrain(doc, p); e != nil {
		t.Fatal(e)
	}
	return p, doc
}

func r10Begin(t *testing.T, d *editdoc.Document, p *sceneimport.Prepared, id string, op editdoc.CliffOperation) {
	t.Helper()
	_, e := d.BeginBrush(editdoc.Meta{CommandID: id + "-begin", ExpectedRevision: d.State().Revision}, editdoc.BrushBegin{StrokeID: id, RulesID: p.Rules.ID, Tool: editdoc.BrushCliff, Shape: editdoc.BrushSquare, Size: 1, Cliff: &editdoc.CliffBrush{CliffID: p.Terrain.CliffIDs[0], Operation: op}})
	if e != nil {
		t.Fatal(e)
	}
}
func r10Stamp(t *testing.T, d *editdoc.Document, id string, seq uint64) editdoc.ChangeSet {
	t.Helper()
	r, e := d.StampBrush(editdoc.Meta{CommandID: id + "-stamp", ExpectedRevision: d.State().Revision}, editdoc.BrushStamp{StrokeID: id, Sequence: seq, World: [2]float64{32, 32}})
	if e != nil {
		t.Fatal(e)
	}
	return r.Change
}
func r10End(t *testing.T, d *editdoc.Document, id string, seq uint64) {
	t.Helper()
	_, e := d.EndBrush(editdoc.Meta{CommandID: id + "-end", ExpectedRevision: d.State().Revision}, editdoc.BrushEnd{StrokeID: id, LastSequence: seq})
	if e != nil {
		t.Fatal(e)
	}
}

// 只模拟B接受后的C发布，不冒GPU；实际Apply与fence由B唯一GPU/根HTTP证明。
func r10PublishAccepted(t *testing.T, p *sceneimport.Prepared, s *terrainSurface, d editdoc.ChangeSet) {
	t.Helper()
	converted, e := bridgeDelta(d, p, p.Cliffs.State.Info().GroundStamp.Revision)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := planTerrainDelta(s, p, converted)
	if e != nil {
		t.Fatal(e)
	}
	publishTerrainMirror(p, plan, d.Terrain.AfterSurface())
	p.Scene.Blight.State = d.Terrain.AfterBlight()
	p.Blight.State = d.Terrain.AfterBlight()
	updatePreparedMirror(p, d)
	p.Scene.Revision = d.Revision
}

func TestR10ControllerTopologySevenByteBridgeAndPlanOwnership(t *testing.T) {
	p, doc := r10AppFixture(t)
	r10Begin(t, doc, p, "raise", editdoc.CliffRaiseOne)
	d := r10Stamp(t, doc, "raise", 1)
	converted, e := bridgeDelta(d, p, 1)
	if e != nil || converted.TerrainPlan != d.Terrain || len(converted.Terrain) != 9 {
		t.Fatal("桥未保同体与完整九点", e)
	}
	if converted.TerrainChanges&render.TerrainChangeTopology == 0 {
		t.Fatal("实际B6未分类Topology")
	}
	for _, point := range d.Points {
		if point.X < 7 || point.X > 9 || point.Y < 7 || point.Y > 9 || point.Before[0] != point.After[0] || point.Before[1] != point.After[1] || point.Before[2] != point.After[2] || point.Before[3] != point.After[3] || point.Before[4] != point.After[4] {
			t.Fatal("独立保留位/范围错误", point)
		}
	}
	public := cloneDelta(d)
	if public.Terrain != nil || len(public.Points) != len(d.Points) {
		t.Fatal("公开clone钉Plan或截尾")
	}
	public.Points[0].After[0] ^= 1
	if d.Points[0].After[0] != 0 {
		t.Fatal("公开点共享")
	}
	binding, e := render.BindTerrainPlan(d.Terrain, 0, 17)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = render.AttachTerrainPlan(converted, binding); e != nil {
		t.Fatal("同体公开指针被误拒", e)
	}
	bad := d
	bad.Terrain = nil
	if _, e = bridgeDelta(bad, p, 1); e == nil {
		t.Fatal("真实enabled缺Plan被接纳")
	}
	bad = d
	bad.Points = append([]editdoc.TerrainPointChange(nil), d.Points...)
	bad.Points[0].After[1] ^= 0x80
	if _, e = bridgeDelta(bad, p, 1); e == nil {
		t.Fatal("非法位靠Plan绕门")
	}
}

func TestR10ControllerTopologyRuntimeNoopJobsNeedFreshFrames(t *testing.T) {
	p, doc := r10AppFixture(t)
	r10Begin(t, doc, p, "repeat", editdoc.CliffRaiseOne)
	first := r10Stamp(t, doc, "repeat", 1)
	r, e := doc.StampBrush(editdoc.Meta{CommandID: "repeat-2", ExpectedRevision: doc.State().Revision}, editdoc.BrushStamp{StrokeID: "repeat", Sequence: 2, World: [2]float64{32, 32}})
	if e != nil || !r.Change.Noop || terrainNeedsRender(r.Change) {
		t.Fatal("重复同world不是RNG-only Noop", e, r.Change)
	}
	if first.Terrain.Info().RandomDraws != 9 || r.Change.Terrain != nil && r.Change.Terrain.Info().RandomDraws != 0 {
		t.Fatal("首锚/0draw错误")
	}
	if !terrainNeedsRender(first) {
		t.Fatal("实际作者事件未排呈现")
	}
	maintenance, mdoc := r10MaintenanceBase(t)
	net := r10Maintenance(t, maintenance, mdoc)
	if !net.Noop || net.Revision != 3 || net.Terrain == nil || !net.Terrain.Info().NativeMaintenance || net.Terrain.Info().RandomDraws != 81 || !terrainNeedsRender(net) {
		t.Fatal("真实净零原工作被当普通Noop", terrainRuntimeSummary(net.Terrain))
	}
	// 两个真实门分别存在：hash挡异态，Token/SampleSerial挡同态旧完成。
	now := time.Now().UTC()
	g := frameGoal{Scene: 1, AfterToken: 7, AfterSample: 9, Camera: 2, Environment: 3, Simulation: 4, Order: 11, ExpectedDerived: render.AssetKey{12}}
	job := Job{DocID: "doc", Revision: 2}
	receipt := render.Receipt{Submission: 1, DeviceEpoch: 1, FlightCount: 3, FlightSlot: 0, Width: 80, Height: 60, CompletedUTC: now, PresentedUTC: now, TerrainDerivedHash: g.ExpectedDerived}
	receipt.Identity.DocID, receipt.Identity.Revision, receipt.Identity.Scene = "doc", 2, 1
	receipt.Identity.View, receipt.Identity.ViewEpoch = 1, 1
	receipt.Identity.Token = 8
	receipt.Identity.SampleSerial = 10
	receipt.Identity.CameraRevision, receipt.Identity.EnvironmentRevision, receipt.Identity.SimulationRevision = 2, 3, 4
	if !goalMatches(g, job, &receipt, 80, 60) {
		t.Fatal("真实新帧门未满足")
	}
	if !goalOrderSuperseded(g, 12) || goalOrderSuperseded(g, 11) {
		t.Fatal("same-rev/same-key未按实际后继前缀分层")
	}
	receipt.TerrainDerivedHash[0]++
	if goalMatches(g, job, &receipt, 80, 60) {
		t.Fatal("异态旧帧过门")
	}
	receipt.TerrainDerivedHash = g.ExpectedDerived
	receipt.Identity.Token = 7
	if goalMatches(g, job, &receipt, 80, 60) {
		t.Fatal("旧token过门")
	}
}

func TestR10ControllerTopologyBackpressureBeforeRandomAndCandidate(t *testing.T) {
	t.Run("完整prefix字节背压及最后使用释放唤醒", func(t *testing.T) {
		p, d := r11Fixture(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		order := p.Cliffs.State.ScheduleInfo().Order
		owner := &Controller{ctx: ctx, doc: d, prepared: p, generation: 1, jobs: map[string]Job{}, renderWake: make(chan struct{}), terrainQueuedOrder: order, terrainAcceptedOrder: order}
		owner.mu.Lock()
		err := owner.refreshTerrainDocumentLocked()
		base, budgetErr := owner.terrainInstanceBytesLocked(0, 0)
		owner.mu.Unlock()
		if err != nil || budgetErr != nil || base >= cliff.InstanceBudgetBytes-(1<<20) || owner.terrainBudget.documentOwned == 0 {
			t.Fatal("真实D/基底没有纳账", err, budgetErr, base)
		}
		credit, err := owner.acquireTerrainWorkspace(cliff.InstanceBudgetBytes - base - (1 << 20))
		if err != nil {
			t.Fatal(err)
		}
		defer credit.release()
		before := d.State()
		result := make(chan error, 1)
		go func() { result <- owner.reserveRenderSlot(ctx, "doc", 1) }()
		select {
		case err := <-result:
			t.Fatal("仍活workspace被当已释放", err)
		case <-time.After(20 * time.Millisecond):
		}
		if d.State() != before || owner.renderReserved != 0 || owner.terrainQueuedOrder != order {
			t.Fatal("字节等待前已提交作者/Order")
		}
		credit.release()
		select {
		case err := <-result:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("真实最后使用结束未唤醒字节等待")
		}
		owner.releaseRenderReservation()
		if d.State() != before || owner.renderReserved != 0 {
			t.Fatal("预留/释放偷偷改作者或重复退款")
		}
		if _, err := owner.acquireTerrainWorkspace(^uint64(0)); !errors.Is(err, editdoc.ErrHistoryBudget) {
			t.Fatal("溢出工作区未在分配前拒绝", err)
		}
	})
	p, doc := r10AppFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := &Controller{ctx: ctx, doc: doc, prepared: p, generation: 1, renderWake: make(chan struct{}), jobs: map[string]Job{}, renderTail: make([]renderTailEntry, maxRenderTail)}
	before := doc.State()
	blocked, cancelBlocked := context.WithCancel(ctx)
	cancelBlocked()
	if e := c.reserveRenderSlot(blocked, "doc", 1); !errors.Is(e, context.Canceled) {
		t.Fatal("满尾未前置背压", e)
	}
	if doc.State() != before || c.renderReserved != 0 {
		t.Fatal("背压触发作者/预留副作用")
	}
	c.renderTail = nil
	if e := c.reserveRenderSlot(ctx, "doc", 1); e != nil {
		t.Fatal(e)
	}
	if c.renderReserved != 1 {
		t.Fatal("没有真实槽预留")
	}
	c.releaseRenderReservation()
	c.loading = true
	c.queue = make(chan work, 64)
	if _, e := c.Submit(Command{Action: "brush.begin", ID: "blocked", DocID: "doc", ExpectedRevision: 1, BrushBegin: &editdoc.BrushBegin{StrokeID: "x"}}); !errors.Is(e, editdoc.ErrBusy) {
		t.Fatal("loading准入门失效", e)
	}
	// 在本包受信夹具内安装CPU文档，实际运行生产worker；不需要产品测试seam或GPU。
	workerCtx, stop := context.WithCancel(context.Background())
	owner := &Controller{ctx: workerCtx, doc: doc, prepared: p, generation: 1, queue: make(chan work, 64), events: make(chan event, 64), done: make(chan struct{}), jobs: map[string]Job{}, goals: map[string]frameGoal{}, renderWake: make(chan struct{}), renderTail: make([]renderTailEntry, maxRenderTail)}
	go owner.worker()
	t.Cleanup(func() { stop(); <-owner.done })
	await := func(id string, finished bool) Job {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			j, _ := owner.Job(id)
			if j.Status == "failed" {
				t.Fatal(j.Error)
			}
			if finished && j.Status != "queued" && j.Status != "running" || !finished && j.Status == "running" {
				return j
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal("真实Controller队列没有到达预声明阶段")
		return Job{}
	}
	begin, e := owner.Submit(Command{ID: "real-begin", DocID: "doc", ExpectedRevision: 1, Action: "brush.begin", BrushBegin: &editdoc.BrushBegin{StrokeID: "real", RulesID: p.Rules.ID, Tool: editdoc.BrushCliff, Size: 1, Shape: editdoc.BrushSquare, Cliff: &editdoc.CliffBrush{CliffID: p.Terrain.CliffIDs[0], Operation: editdoc.CliffRaiseOne}}})
	if e != nil {
		t.Fatal(e)
	}
	await(begin.ID, true)
	stamp, e := owner.Submit(Command{ID: "real-stamp", DocID: "doc", ExpectedRevision: 1, Action: "brush.stamp", BrushStamp: &editdoc.BrushStamp{StrokeID: "real", Sequence: 1, World: [2]float64{32, 32}}})
	if e != nil {
		t.Fatal(e)
	}
	await(stamp.ID, false)
	if doc.State().Revision != 1 || doc.State().StrokeSequence != 0 {
		t.Fatal("满尾之前已执行作者/RNG候选")
	}
	owner.mu.Lock()
	owner.renderTail = nil
	owner.wakeRenderLocked()
	owner.mu.Unlock()
	j := await(stamp.ID, true)
	if j.Status != "author_committed" || j.TerrainRuntime == nil || j.TerrainRuntime.RandomDraws != 9 || j.Receipt != nil || j.Delta == nil || j.Delta.Terrain != nil {
		t.Fatal("实际队列未保作者/运行/公开边界", j)
	}
	select {
	case accepted := <-owner.events:
		owner.mu.RLock()
		valid := len(owner.renderTail) == 1 && owner.renderTail[0].delta == accepted.delta && owner.renderTail[0].binding != nil && owner.renderTail[0].afterOrder == j.order
		owner.mu.RUnlock()
		if !valid {
			t.Fatal("完整私有Plan/capsule未实际入尾")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("实际作者没有送owner事件")
	}
}

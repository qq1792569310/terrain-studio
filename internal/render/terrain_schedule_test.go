package render

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"testing"

	"kaijuengine.com/engine"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func R11TestView(t *testing.T, revision uint64, width, height uint32, local bool) ViewState {
	t.Helper()
	v := ViewState{Revision: revision, Width: width, Height: height, Clear: [4]float32{20.0 / 255, 40.0 / 255, 80.0 / 255, 1}}
	if local {
		v.View = [16]float32{0: 1, 6: 1, 9: 1, 12: -1664, 13: -1664, 14: -2048, 15: 1}
		v.Projection = [16]float32{0: 1.0 / 512, 5: -1.0 / 512, 10: -1.0 / 4096, 15: 1}
		v.NativeCamera = mdx.ClassicCamera{Present: true, Eye: [3]float32{1664, 1664, 2048}, Target: [3]float32{1664, 1664, 0}, Direction: [3]float32{0, 0, -1}}
		return v
	}
	var ref struct {
		ViewBits, ProjectionBits []string
		Input                    struct{ Eye, Target [3]float32 }
	}
	if e := json.Unmarshal([]byte(r11CameraLiteral), &ref); e != nil {
		t.Fatal(e)
	}
	if len(ref.ViewBits) != 16 || len(ref.ProjectionBits) != 16 {
		t.Fatal("冻结实际相机数组不完整")
	}
	for i := 0; i < 16; i++ {
		for j, s := range []string{ref.ViewBits[i], ref.ProjectionBits[i]} {
			n, e := strconv.ParseUint(s, 16, 32)
			if e != nil {
				t.Fatal(e)
			}
			if j == 0 {
				v.View[i] = math.Float32frombits(uint32(n))
			} else {
				v.Projection[i] = math.Float32frombits(uint32(n))
			}
		}
	}
	d := [3]float32{ref.Input.Target[0] - ref.Input.Eye[0], ref.Input.Target[1] - ref.Input.Eye[1], ref.Input.Target[2] - ref.Input.Eye[2]}
	length := float32(math.Sqrt(float64(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])))
	for i := range d {
		d[i] /= length
	}
	v.NativeCamera = mdx.ClassicCamera{Present: true, Eye: ref.Input.Eye, Target: ref.Input.Target, Direction: d}
	return v
}

func r11Open(t *testing.T, s InitialScene) (*Renderer, *fakeResources) {
	t.Helper()
	f := newFakeResources()
	r := newRenderer(f, 1101)
	r.camera = f.ref()
	if e := r.SetView(R11TestView(t, 1, 1280, 780, false)); e != nil {
		t.Fatal(e)
	}
	if e := r.Open(s); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r, f
}

func R11TestBridge(t *testing.T, c editdoc.ChangeSet) ChangeSet {
	t.Helper()
	if c.Terrain == nil {
		t.Fatal("缺R11同体Plan")
	}
	i := c.Terrain.Info()
	return R10TestBridge(t, c, i.BeforeOrder, i.AfterOrder)
}

func R11TestPlanMaintenance(t *testing.T, d *editdoc.Document, r *Renderer, request *cliff.ScheduleRequest) editdoc.ChangeSet {
	t.Helper()
	var req cliff.ScheduleRequest
	var e error
	if request == nil {
		req, e = r.FreezeTerrainSchedule()
		if e != nil {
			t.Fatal(e)
		}
	} else {
		req = *request
	}
	st := d.State()
	rt, e := d.TerrainRuntime(st.DocID, st.Revision)
	if e != nil {
		t.Fatal(e)
	}
	before := rt.Surface.ScheduleInfo()
	input := cliff.ScheduleInput{DocID: st.DocID, AuthorRevision: st.Revision, BeforeOrder: before.Order, AfterOrder: before.Order + 1, CycleSerial: req.CycleSerial, Tick: before.Tick, BeforeSurfaceKey: rt.Surface.Info().Key, BeforeScheduleKey: before.Key, CurrentPaletteKey: rt.Surface.PaletteKey(), LayoutKey: rt.Surface.Layout().Info().Key, Camera: req.Camera, Policy: req.Policy}
	c, e := d.PlanMaintenance(editdoc.Meta{CommandID: fmt.Sprintf("R11维护-%d", input.AfterOrder), ExpectedRevision: st.Revision, TerrainOrder: input.AfterOrder}, input)
	if e != nil {
		t.Fatal(e)
	}
	return c
}

func R11TestMaintain(t *testing.T, d *editdoc.Document, r *Renderer) ChangeSet {
	t.Helper()
	c := R11TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
	if e := r.Apply(c); e != nil {
		t.Fatal(e)
	}
	return c
}

func R11TestRamp(t *testing.T, d *editdoc.Document, name string, kind editdoc.RampMaterialKind, native, clear bool) editdoc.ChangeSet {
	return R11TestRampAt(t, d, name, kind, native, clear, [2]float64{544, 544})
}
func R11TestRampAt(t *testing.T, d *editdoc.Document, name string, kind editdoc.RampMaterialKind, native, clear bool, world [2]float64) editdoc.ChangeSet {
	t.Helper()
	state := d.State()
	rt, e := d.TerrainRuntime(state.DocID, state.Revision)
	if e != nil {
		t.Fatal(e)
	}
	b := editdoc.BrushBegin{StrokeID: name, Tool: editdoc.BrushRamp, RulesID: state.DocID + "规则", Ramp: &editdoc.RampBrush{Entry: editdoc.RampComposite, Material: &editdoc.RampMaterial{Kind: kind}}}
	if native {
		b.Ramp = &editdoc.RampBrush{Entry: editdoc.RampNative}
	} else if kind == editdoc.RampGround {
		id := [4]byte{'L', 'd', 'r', 'o'}
		variation := int32(7)
		b.Ramp.Material.GroundID = &id
		b.Ramp.Material.Variation = &variation
		b.MaterialGrant, e = rt.Materials.Grant(state.DocID, rt.Surface.PaletteKey(), id)
		if e != nil {
			t.Fatal(e)
		}
	}
	if _, e = d.BeginBrush(r9CPUMeta(d, name+"开始"), b); e != nil {
		t.Fatal(e)
	}
	meta := r9CPUMeta(d, name+"落笔")
	meta.TerrainOrder = rt.Surface.ScheduleInfo().Order + 1
	receipt, e := d.StampBrush(meta, editdoc.BrushStamp{StrokeID: name, Sequence: 1, World: world, Shift: clear})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.EndBrush(r9CPUMeta(d, name+"结束"), editdoc.BrushEnd{StrokeID: name, LastSequence: 1}); e != nil {
		t.Fatal(e)
	}
	return receipt.Change
}

func r11AuthorBytes(t *testing.T, d *editdoc.Document) []byte {
	t.Helper()
	v, e := d.ReadTerrain(d.State().Revision, [4]int{0, 0, 16, 16})
	if e != nil {
		t.Fatal(e)
	}
	out := make([]byte, 0, len(v.Points)*7)
	for _, p := range v.Points {
		out = append(out, p[:]...)
	}
	return out
}

func TestR11TerrainSchedulePhysicalResidencyAndDirtyLifecycle(t *testing.T) {
	d, s, _ := R11TestFixture(t, 1, nil)
	r, f := r11Open(t, s)
	q := r.TerrainState().ScheduleInfo()
	if q.Tick != 0 || q.ResidentCount != 0 || q.PhysicalCount != 16 || !r.Status().TerrainScope.ScopePending || f.geometryCalls != 0 {
		t.Fatal("冷预装被误当已驻留/已执行", q, f.geometryCalls)
	}
	for _, c := range r.TerrainState().ScheduleChunks() {
		if c.Flags != 0 || c.Dirty != 0x8000 || c.CachePresent {
			t.Fatal("冷物理位不符", c)
		}
	}
	if p, e := r.CaptureSceneFrame(engine.RenderFrame{Width: 1280, Height: 780}); e != nil || len(p) != 0 || r.token != 0 {
		t.Fatal("首维护前不可产空scene完成包", e)
	}
	R11TestMaintain(t, d, r)
	q = r.TerrainState().ScheduleInfo()
	if q.Tick != 1 || q.ResidentCount != 16 || q.PendingCount != 0 || !r.TerrainScopeReady() || f.geometryCalls == 0 {
		t.Fatal("实际首维护/物理驻留/缓存", q)
	}
	for _, c := range r.TerrainState().ScheduleChunks() {
		if c.Flags&3 != 3 || c.Dirty != 0 || !c.CachePresent || c.BuiltPaletteKey == (cliff.Key{}) {
			t.Fatal("物理构建完成位", c)
		}
	}
	before := r.scene.terrain.state
	v := R11TestView(t, 2, 1280, 780, true)
	if e := r.SetView(v); e != nil {
		t.Fatal(e)
	}
	R11TestMaintain(t, d, r)
	after := r.TerrainState().ScheduleInfo()
	if after.Tick != 2 || after.ResidentCount == 16 || after.ResidentCount == 0 || before == r.scene.terrain.state {
		t.Fatal("离屏时序被all-resident替代", after)
	}
	if before.ScheduleInfo().Tick != 1 {
		t.Fatal("旧调度根被可写穿透")
	}
	// 原无符号差严格>200才销毁，离屏立即退出GPU cache仍须保CPU旧体到该边界。
	for r.TerrainState().ScheduleInfo().Tick < 201 {
		R11TestMaintain(t, d, r)
	}
	c := r.TerrainState().ScheduleChunks()[0]
	if c.Flags&2 == 0 || c.CachePresent {
		t.Fatal("离屏CPU体在tick差200之前丢失", c)
	}
	R11TestMaintain(t, d, r)
	c = r.TerrainState().ScheduleChunks()[0]
	if c.Flags&2 != 0 || c.CachePresent || r.scene.cliffs.chunks[0] != nil {
		t.Fatal("严格>200后未真正销毁离屏体", c)
	}
	for _, g := range r.scene.water.chunks[0].geometry {
		if len(g.vertices) != 0 || len(g.indices) != 0 || g.ref.Valid() {
			t.Fatal("CPU destroy仍保留旧water执行体/Ref")
		}
	}
}

func TestR11TerrainScheduleCameraBindingAndTickIdentity(t *testing.T) {
	d, s, _ := R11TestFixture(t, 1, nil)
	r, _ := r11Open(t, s)
	a, e := r.FreezeTerrainSchedule()
	if e != nil {
		t.Fatal(e)
	}
	b, e := r.FreezeTerrainSchedule()
	if e != nil || b.CycleSerial != a.CycleSerial+1 || a.Camera != b.Camera {
		t.Fatal("未投递机会消耗逻辑tick/order", e)
	}
	if q := r.TerrainState().ScheduleInfo(); q.Tick != 0 || q.Order != 0 {
		t.Fatal("冻结请求提前分配作者序")
	}
	c := R11TestPlanMaintenance(t, d, r, &b)
	if e = r.Apply(R11TestBridge(t, c)); e != nil {
		t.Fatal(e)
	}
	p := r6Packet(t, r)
	defer p.Lease.Release()
	id := R10TestFrozenReceipt(t, r, p.Identity).Identity
	if id.Order != c.Terrain.Info().AfterOrder || id.ScopeKey != r.Status().TerrainScope.AcceptedScopeKey || id.CoverageKey == (AssetKey{}) {
		t.Fatal("真实帧缺因果执行身份", id)
	}
	before := r.TerrainState().ScheduleInfo()
	bad := r.view
	bad.Revision++
	bad.Projection = [16]float32{}
	if e = r.SetView(bad); e == nil || r.TerrainState().ScheduleInfo() != before {
		t.Fatal("坏相机推进执行体")
	}
	if got, _ := scheduleCamera(r.view, r.target.epoch); got.SourceKey != b.Camera.SourceKey || got.CornerSelection != b.Camera.CornerSelection {
		t.Fatal("scope不是同次真实相机")
	}
}

func TestR11TerrainScheduleOldNeighborSeamAndPending(t *testing.T) {
	d, s, _ := R11TestFixture(t, 1, nil)
	r, f := r11Open(t, s)
	R11TestMaintain(t, d, r)
	if e := r.SetView(R11TestView(t, 2, 1280, 780, true)); e != nil {
		t.Fatal(e)
	}
	R11TestMaintain(t, d, r)
	old := r.scene.cliffs.chunks[0]
	beforeCalls := f.geometryCalls
	c := R11TestRamp(t, d, "离屏坡道", editdoc.RampKeep, false, false)
	if e := r.Apply(R11TestBridge(t, c)); e != nil {
		t.Fatal(e)
	}
	if f.geometryCalls != beforeCalls || r.scene.cliffs.chunks[0] != old {
		t.Fatal("作者阶段提前重建离屏旧邻")
	}
	R11TestMaintain(t, d, r)
	q := r.TerrainState().ScheduleInfo()
	if q.PendingCount == 0 || q.VisibleExecutedThroughOrder < q.RequiredAuthorOrder || !r.TerrainScopeReady() {
		t.Fatal("离屏脏应保留，同时驻留维护可以真实完成", q)
	}
	if r.scene.cliffs.chunks[0] != old {
		t.Fatal("未执行旧邻的seam/Ref被eager替换")
	}
	if e := r.SetView(R11TestView(t, 3, 1280, 780, false)); e != nil {
		t.Fatal(e)
	}
	R11TestMaintain(t, d, r)
	if r.TerrainState().ScheduleInfo().PendingCount != 0 || r.scene.cliffs.chunks[0] == old {
		t.Fatal("重入没有按真实旧邻序构建")
	}
	r11CheckUploadedMain(t, r, f, true)
}

func TestR11TerrainScheduleScopeRaceAndReplay(t *testing.T) {
	d, s, _ := R11TestFixture(t, 1, nil)
	r, _ := r11Open(t, s)
	R11TestMaintain(t, d, r)
	oldPacket := r6Packet(t, r)
	oldReceipt := R10TestFrozenReceipt(t, r, oldPacket.Identity)
	request, e := r.FreezeTerrainSchedule()
	if e != nil {
		t.Fatal(e)
	}
	committed := R11TestPlanMaintenance(t, d, r, &request)
	if e = r.SetView(R11TestView(t, 2, 1024, 768, true)); e != nil {
		t.Fatal(e)
	}
	delta := R11TestBridge(t, committed)
	if e = r.Apply(delta); e != nil {
		t.Fatal("合法旧scope已提交前缀不可永久拒绝", e)
	}
	if !r.Status().TerrainScope.ScopePending || r.TerrainScopeReady() {
		t.Fatal("旧scope被冒当前新scope完成")
	}
	serial := r.lastSampleSerial
	if e = r.PrepareModelFrame(ModelFrameInput{}); !errors.Is(e, ErrTerrainScopePending) || r.lastSampleSerial != serial || r.Status().LastError != nil {
		t.Fatal("等待应为零packet正常背压", e)
	}
	if p, e := r.CaptureSceneFrame(engine.RenderFrame{Width: 1024, Height: 768}); e != nil || len(p) != 0 {
		t.Fatal("pending仍分配packet", e)
	}
	if now := R10TestFrozenReceipt(t, r, oldPacket.Identity); now.Identity != oldReceipt.Identity {
		t.Fatal("旧flight身份被新scope改写")
	}
	oldPacket.Lease.Release()
	R11TestMaintain(t, d, r)
	if !r.TerrainScopeReady() {
		t.Fatal("随后scope2未完成")
	}
	c := R11TestRamp(t, d, "同scope作者", editdoc.RampKeep, false, false)
	author := c.Terrain.Info()
	if e = r.Apply(R11TestBridge(t, c)); e != nil {
		t.Fatal(e)
	}
	if r.TerrainScopeReady() {
		t.Fatal("同scope作者提前借旧几何新rev帧")
	}
	m := R11TestMaintain(t, d, r)
	packet := r6Packet(t, r)
	defer packet.Lease.Release()
	id := R10TestFrozenReceipt(t, r, packet.Identity).Identity
	if id.Order != m.TerrainPlan.Info().AfterOrder || id.Order <= author.AfterOrder || id.RequiredAuthorOrder != author.AfterOrder || id.VisibleExecutedThroughOrder < author.AfterOrder || id.AuthorKey != AssetKey(author.AfterAuthorKey) {
		t.Fatal("作者必须由自己的因果维护帧覆盖", id)
	}
	if id.ScheduleKey == AssetKey(author.AfterSchedule.Key) {
		t.Fatal("维护缺独立真实执行身份")
	}
}

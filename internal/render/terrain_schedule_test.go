package render

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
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
	t.Run("33点64物理块与clean真实维护不累计保留", r11ScheduleScaleBudgetContract)
	t.Run("已built块无Touched重入仍先报价真实cache构造", r11ScheduleCacheOnlyQuoteContract)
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

func r11ScheduleCacheOnlyQuoteContract(t *testing.T) {
	d, s, _ := R11TestFixture(t, 1, nil)
	r, f := r11Open(t, s)
	R11TestMaintain(t, d, r)
	if e := r.SetView(R11TestView(t, 2, 1280, 780, true)); e != nil {
		t.Fatal(e)
	}
	leave := R11TestMaintain(t, d, r)
	retireWork := leave.TerrainPlan.BudgetRenderWork()
	if retireWork.RetireReferenceCount == 0 || retireWork.WaterChunks == 0 {
		t.Fatal("离开cache漏退休目录/水头工作区", retireWork)
	}
	if e := r.SetView(R11TestView(t, 3, 1280, 780, false)); e != nil {
		t.Fatal(e)
	}
	enter := R11TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
	sp := enter.TerrainPlan.SchedulePatch()
	if len(sp.Rebuilt) != 0 || len(sp.CacheCreated) == 0 || len(sp.Surface.Touched) != 0 {
		t.Fatal("夹具未形成纯cache重入", sp.Rebuilt, sp.CacheCreated, sp.Surface.Touched)
	}
	work := enter.TerrainPlan.BudgetRenderWork()
	if work.GroundChunks != uint64(len(sp.CacheCreated)) || work.SurfaceExportBytes == 0 || work.WaterChunks == 0 {
		t.Fatal("没有Touched时漏真实cache集合", work)
	}
	calls := f.geometryCalls
	quote, e := r.QuoteTerrainApply(enter)
	if e != nil || quote.PeakBytes == 0 || f.geometryCalls != calls {
		t.Fatal("cache重入不是先报价再构造", e)
	}
	if e = r.Apply(enter); e != nil {
		t.Fatal(e)
	}
	if f.geometryCalls <= calls || r.scene.cliffs.chunks[0] == nil {
		t.Fatal("cache重入没有真实重建ground/cliff/water Ref")
	}
	clean := R11TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
	if w := clean.TerrainPlan.BudgetRenderWork(); w.GroundChunks != 0 || w.WaterChunks != 0 || w.SurfaceExportBytes != 0 || w.BlightExportBytes != 0 || w.RetireReferenceCount != 0 {
		t.Fatal("clean计入未执行的正文构造", w)
	}
	if e = r.Apply(clean); e != nil {
		t.Fatal(e)
	}
}

func TestR11TerrainScheduleCameraBindingAndTickIdentity(t *testing.T) {
	t.Run("冷暖报价先于构造且身份随真实边界", r11TerrainQuoteContract)
	t.Run("已接纳相机及失败原子性", r11AcceptedScheduleCameraContract)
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
	current, e := r.FreezeTerrainSchedule()
	if e != nil || current.Camera != b.Camera || current.Policy != schedulePolicy(r.scene.terrainMaterials.summary.BootstrapKey) {
		t.Fatal("维护后冻结未使用当前政策与已接纳相机", e)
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

func r11AcceptedScheduleCameraContract(t *testing.T) {
	_, scene, _ := R11TestFixture(t, 1, nil)
	f := newFakeResources()
	r := newRenderer(f, 1102)
	r.camera = f.ref()
	t.Cleanup(func() { _ = r.Close() })
	view := R11TestView(t, 1, 1280, 780, false)
	if _, e := r.FreezeTerrainSchedule(); !errors.Is(e, ErrNotOpen) {
		t.Fatal("未打开场景仍可冻结", e)
	}
	if e := r.SetView(view); e != nil {
		t.Fatal(e)
	}
	if r.terrainCamera != (cliff.ScheduleCamera{}) || r.terrainDesired != (cliff.Key{}) {
		t.Fatal("无场景时不应提前发布调度相机")
	}

	// 重复纹理在相机已计算之后触发Open失败，不能发布候选相机。
	failed := scene
	failed.Textures = append(append([]TextureAsset(nil), scene.Textures...), scene.Textures[0])
	if e := r.Open(failed); !errors.Is(e, ErrInvalidInput) || r.scene != nil || r.terrainCamera != (cliff.ScheduleCamera{}) || r.terrainDesired != (cliff.Key{}) || r.terrainCycle != 0 {
		t.Fatal("失败的Open发布了候选状态", e)
	}
	if e := r.Open(scene); e != nil {
		t.Fatal(e)
	}
	check := func(wantView ViewState, epoch uint64) cliff.ScheduleRequest {
		t.Helper()
		wantCamera, e := scheduleCamera(wantView, epoch)
		if e != nil {
			t.Fatal(e)
		}
		wantPolicy := schedulePolicy(r.scene.terrainMaterials.summary.BootstrapKey)
		wantScope, e := cliff.ScheduleScopeKey(wantCamera, wantPolicy)
		if e != nil {
			t.Fatal(e)
		}
		oldCycle := r.terrainCycle
		got, e := r.FreezeTerrainSchedule()
		if e != nil || got.CycleSerial != oldCycle+1 || got.Camera != wantCamera || got.Policy != wantPolicy || r.terrainCamera != wantCamera || r.terrainDesired != wantScope || r.Status().TerrainScope.DesiredScopeKey != AssetKey(wantScope) {
			t.Fatal("冻结结果与已接纳的相机、范围或政策不符", e)
		}
		return got
	}
	first := check(view, 1)
	originalCamera := first.Camera
	if first.Camera.View != view.View || first.Camera.Projection != view.Projection || first.Camera.Eye != view.NativeCamera.Eye || first.Camera.Target != view.NativeCamera.Target || first.Camera.Direction != view.NativeCamera.Direction {
		t.Fatal("Open首值没有保留完整输入")
	}
	again := check(view, 1)
	if again.CycleSerial != first.CycleSerial+1 || again.Camera != first.Camera {
		t.Fatal("重复冻结未保留相机并分配新机会")
	}
	if e := r.SetView(view); e != nil {
		t.Fatal(e)
	}
	if same := check(view, 1); same.Camera != first.Camera {
		t.Fatal("相同View改变了已接纳相机")
	}

	oldView, oldTarget := r.view, r.target
	oldCamera, oldDesired, oldCycle := r.terrainCamera, r.terrainDesired, r.terrainCycle
	invalid := view
	invalid.Revision++
	invalid.Width = 0
	if e := r.SetView(invalid); !errors.Is(e, ErrInvalidInput) || r.view != oldView || r.target != oldTarget || r.terrainCamera != oldCamera || r.terrainDesired != oldDesired || r.terrainCycle != oldCycle {
		t.Fatal("无效尺寸改变了已接纳状态", e)
	}
	bad := view
	bad.Revision++
	bad.Projection = [16]float32{}
	if e := r.SetView(bad); e == nil || r.view != oldView || r.target != oldTarget || r.terrainCamera != oldCamera || r.terrainDesired != oldDesired || r.terrainCycle != oldCycle {
		t.Fatal("不可逆矩阵改变了已接纳状态", e)
	}
	sameRevision := view
	sameRevision.NativeCamera.Eye[0]++
	if e := r.SetView(sameRevision); !errors.Is(e, ErrConflict) || r.view != oldView || r.target != oldTarget || r.terrainCamera != oldCamera || r.terrainDesired != oldDesired || r.terrainCycle != oldCycle {
		t.Fatal("同版本不同View改变了已接纳状态", e)
	}

	matrixView := view
	matrixView.Revision++
	matrixView.View[12] += 10
	matrixView.Projection[0] *= .9
	if e := r.SetView(matrixView); e != nil {
		t.Fatal(e)
	}
	matrixRequest := check(matrixView, 1)
	if matrixRequest.Camera.SourceKey == first.Camera.SourceKey || first.Camera != oldCamera {
		t.Fatal("矩阵变化未生成新相机或改写旧请求")
	}
	nativeView := matrixView
	nativeView.Revision++
	nativeView.NativeCamera = R11TestView(t, nativeView.Revision, nativeView.Width, nativeView.Height, true).NativeCamera
	if e := r.SetView(nativeView); e != nil {
		t.Fatal(e)
	}
	nativeRequest := check(nativeView, 1)
	if nativeRequest.Camera.Eye != nativeView.NativeCamera.Eye || nativeRequest.Camera.Target != nativeView.NativeCamera.Target || nativeRequest.Camera.Direction != nativeView.NativeCamera.Direction || nativeRequest.Camera.SourceKey == matrixRequest.Camera.SourceKey {
		t.Fatal("原相机输入没有进入新请求")
	}

	resized := nativeView
	resized.Revision++
	resized.Width, resized.Height = 1024, 768
	if e := r.SetView(resized); e != nil {
		t.Fatal(e)
	}
	resizeRequest := check(resized, 2)
	if resizeRequest.Camera.Width != resized.Width || resizeRequest.Camera.Height != resized.Height || resizeRequest.Camera.ViewEpoch != 2 {
		t.Fatal("调整尺寸未更新相机及目标epoch")
	}
	cleared := resized
	cleared.Revision++
	cleared.Clear[0] = .3
	if e := r.SetView(cleared); e != nil {
		t.Fatal(e)
	}
	clearRequest := check(cleared, 3)
	if clearRequest.Camera.ViewEpoch != 3 {
		t.Fatal("清屏颜色变化未更新目标epoch")
	}

	oldView, oldTarget = r.view, r.target
	oldCamera, oldDesired, oldCycle = r.terrainCamera, r.terrainDesired, r.terrainCycle
	failedView := cleared
	failedView.Revision++
	failedView.Clear[0] = .4
	failedView.View[12]++
	f.failPipeline = len(f.pipelines) + 2
	if e := r.SetView(failedView); e == nil || r.view != oldView || r.target != oldTarget || r.terrainCamera != oldCamera || r.terrainDesired != oldDesired || r.terrainCycle != oldCycle {
		t.Fatal("管线构造失败改变了已接纳状态", e)
	}
	f.failPipeline = 0
	if retry := check(cleared, 3); retry.Camera != clearRequest.Camera {
		t.Fatal("管线失败后旧相机不可继续冻结")
	}
	if e := r.SetView(failedView); e != nil {
		t.Fatal("重试成功的View未接纳", e)
	}
	check(failedView, 4)
	if first.Camera != originalCamera || again.Camera != originalCamera {
		t.Fatal("后继View改写了先前请求")
	}
	r.terrainCycle = math.MaxUint64
	oldCamera, oldDesired = r.terrainCamera, r.terrainDesired
	if _, e := r.FreezeTerrainSchedule(); !errors.Is(e, ErrConflict) || r.terrainCycle != math.MaxUint64 || r.terrainCamera != oldCamera || r.terrainDesired != oldDesired {
		t.Fatal("机会序号溢出改变了已接纳状态", e)
	}
	if e := r.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e := r.FreezeTerrainSchedule(); !errors.Is(e, ErrClosed) {
		t.Fatal("关闭后仍可冻结", e)
	}

	withoutTerrain, _ := testRenderer(t, 5)
	t.Cleanup(func() { _ = withoutTerrain.Close() })
	if _, e := withoutTerrain.FreezeTerrainSchedule(); !errors.Is(e, ErrUnsupported) || withoutTerrain.terrainCycle != 0 {
		t.Fatal("无调度域仍可冻结", e)
	}
}

func r11ScheduleScaleBudgetContract(t *testing.T) {
	d, s, _ := r11SizedFixture(t, 1, nil, 33)
	r, f := r11Open(t, s)
	req, e := r.FreezeTerrainSchedule()
	if e != nil {
		t.Fatal(e)
	}
	if req.Camera.Rect[0] > 0 || req.Camera.Rect[1] > 0 || req.Camera.Rect[2] < 4096 || req.Camera.Rect[3] < 4096 {
		t.Fatal("冻结相机粗门未覆盖64物理块", req.Camera.Rect)
	}
	first := R11TestBridge(t, R11TestPlanMaintenance(t, d, r, &req))
	if e = CheckTerrainPlanBudget(first.TerrainPlan); e != nil {
		t.Fatal("64块实际首维护必要下界", e)
	}
	if e = r.Apply(first); e != nil {
		t.Fatal("64块首维护不能按每active固定页拒绝", e)
	}
	if q := r.scene.terrain.state.ScheduleInfo(); q.PhysicalCount != 64 || q.Tick != 1 {
		t.Fatal("规模合同没有走完整单次tick", q)
	}
	old := r.scene.terrain.state
	geos := f.geometryCalls
	var upper uint64
	for n := 0; n < 12; n++ {
		c := R11TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
		q, e := r.QuoteTerrainApply(c)
		if e != nil {
			t.Fatal(e)
		}
		if n == 0 {
			upper = q.PeakBytes
		} else if q.PeakBytes > upper+4096 {
			t.Fatal("clean峰值随历史累计流量增长", upper, q.PeakBytes)
		}
		if c.TerrainPlan.BudgetExportCosts().SurfaceOwnedBytes != 0 || c.TerrainPlan.BudgetExportCosts().BlightOwnedBytes != 0 {
			t.Fatal("clean报价虚造全图导出")
		}
		if e = r.Apply(c); e != nil {
			t.Fatal("暖clean仍有真实维护而不累计旧版本", e)
		}
	}
	if f.geometryCalls != geos || r.scene.terrain.state.ScheduleInfo().Tick != 13 || old.ScheduleInfo().Tick != 1 {
		t.Fatal("clean改几何/跳tick/写穿旧CP根")
	}
	for _, c := range r.scene.terrain.state.ScheduleChunks() {
		if c.LastUse != 12 {
			t.Fatal("粗门内每个物理块仍须写旧tick", c)
		}
	}
}

func r11TerrainQuoteContract(t *testing.T) {
	d, s, _ := R11TestFixture(t, 1, nil)
	cold, e := QuoteColdTerrainRecovery(s)
	if e != nil {
		t.Fatal(e)
	}
	if cold.TerrainOwnedBytes != 0 || cold.Identity.Scene != 0 || cold.Identity.Order != 0 || cold.Identity.SampleSerial != 0 || cold.RecoveryRetainedBytes == 0 || cold.RecoveryPeakBytes <= cold.RecoveryRetainedBytes {
		t.Fatal("真冷报价漏CP或临时候选", cold)
	}
	beforeClock := s
	beforeClock.ModelState = ModelState{}
	preclock, e := QuoteColdTerrainRecovery(beforeClock)
	if e != nil || preclock.Identity.SimulationRevision != 0 || preclock.RecoveryPeakBytes != cold.RecoveryPeakBytes {
		t.Fatal("首次clock构造前无法按真实零时基预扣", e)
	}
	// 同一私根实际建三个CP；引用/作者不变，冷模型与影子不可由water空推成免费。
	mo, e := NewModelRecoveryState(s)
	if e != nil {
		t.Fatal(e)
	}
	sh, e := NewFixedShadowState(s)
	if e != nil {
		t.Fatal(e)
	}
	cp, e := NewCliffRecoveryState(s)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = TerrainCheckpointOrder(&sh, mo, cp); e != nil {
		t.Fatal(e)
	}
	bad := s
	bad.ModelRecovery = mo
	if _, e = QuoteColdTerrainRecovery(bad); !errors.Is(e, ErrConflict) {
		t.Fatal("已有CP不可冒首冷", e)
	}
	r, f := r11Open(t, s)
	before := r.scene.terrain.state
	calls := f.geometryCalls
	a, e := r.QuoteTerrainRecovery()
	if e != nil {
		t.Fatal(e)
	}
	b, e := r.QuoteTerrainRecovery()
	if e != nil || a != b || r.scene.terrain.state != before || f.geometryCalls != calls {
		t.Fatal("只读报价改变状态或登记Ref", e)
	}
	if a.Identity.DocID != s.DocID || a.Identity.Scene != r.sceneID || a.TerrainOwnedBytes == 0 || a.RecoveryPeakBytes < a.RecoveryRetainedBytes {
		t.Fatal("暖报价没有绑定实际owner", a)
	}
	c := R11TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
	q, e := r.QuoteTerrainApply(c)
	if e != nil {
		t.Fatal(e)
	}
	if q.Identity != a.Identity || q.AfterOrder != c.TerrainPlan.Info().AfterOrder || q.PeakBytes < q.RetainedBytes || f.geometryCalls != calls {
		t.Fatal("Apply报价未封合法历史前缀", q)
	}
	workspace, e := TerrainPlanWorkspaceBytes(c.TerrainPlan, uint32(len(s.Water.Definitions)))
	if e != nil || workspace != q.PeakBytes {
		t.Fatal("恢复完整tail与真实Apply没有共用同一计划工作区", workspace, q.PeakBytes, e)
	}
	if _, e = TerrainPlanWorkspaceBytes(c.TerrainPlan, math.MaxUint32); !errors.Is(e, ErrUnsupported) || f.geometryCalls != calls {
		t.Fatal("异常目录上界未在任何转换/Ref登记前拒绝", e)
	}
	foreign := c
	foreign.BaseRevision++
	if _, e = r.QuoteTerrainApply(foreign); !errors.Is(e, ErrConflict) || r.scene.terrain.state != before || f.geometryCalls != calls {
		t.Fatal("漂移报价未在第一候选分配前拒绝", e)
	}
	if e = r.Apply(c); e != nil {
		t.Fatal(e)
	}
	after, e := r.QuoteTerrainRecovery()
	if e != nil {
		t.Fatal(e)
	}
	if after.Identity == a.Identity || after.Identity.Order != q.AfterOrder {
		t.Fatal("已接纳维护复用了旧报价身份")
	}
	packet := r6Packet(t, r)
	packet.Lease.Release()
	prepared, e := r.QuoteTerrainRecovery()
	if e != nil || prepared.Identity.SampleSerial <= after.Identity.SampleSerial {
		t.Fatal("Prepare后报价仍沿旧采样边界", e)
	}
	if _, e = QuoteColdTerrainRecovery(sFromAcceptedForQuote(s, r)); e == nil {
		t.Fatal("暖来源不能走冷报价")
	}
	var overflow terrainByteBudget
	overflow.add(math.MaxUint64, 2)
	if !errors.Is(overflow.check("乘法"), ErrInvalidInput) {
		t.Fatal("乘法溢出被绕过")
	}
	overflow = terrainByteBudget{}
	overflow.add(math.MaxUint64, 1)
	overflow.add(1, 1)
	if !errors.Is(overflow.check("加法"), ErrInvalidInput) {
		t.Fatal("加法溢出被绕过")
	}
}

func sFromAcceptedForQuote(s InitialScene, r *Renderer) InitialScene {
	cl := *s.Cliffs
	cl.State = r.scene.terrain.state
	s.Cliffs = &cl
	bs := *s.Blight
	bs.State = r.scene.blight.source.State
	s.Blight = &bs
	s.Revision = r.scene.revision
	return s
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

// 只读实际执行键作跨消费者核对；独立层0数值另由作者核合同约束。
func r18ExecutedWPMKeys(t *testing.T, state *cliff.State) []cliff.Key {
	t.Helper()
	chunks := state.ScheduleChunks()
	keys := make([]cliff.Key, len(chunks))
	for _, c := range chunks {
		if uint64(c.ID) >= uint64(len(keys)) {
			t.Fatal("实际WPM执行目录越界", c.ID)
		}
		keys[c.ID] = c.ExecutedWPMKey
	}
	return keys
}

func r18HeightWPM(t *testing.T, d *editdoc.Document) ([]byte, []cliff.Key) {
	t.Helper()
	s := d.State()
	v, err := d.ReadPathing(s.Revision, [4]int{0, 0, (s.TerrainWidth-1)*4 - 1, (s.TerrainHeight-1)*4 - 1})
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := d.TerrainRuntime(s.DocID, s.Revision)
	if err != nil {
		t.Fatal(err)
	}
	return append([]byte(nil), v.Cells...), r18ExecutedWPMKeys(t, runtime.Surface)
}

func r18HeightMeta(t *testing.T, d *editdoc.Document, name string) editdoc.Meta {
	t.Helper()
	s := d.State()
	runtime, err := d.TerrainRuntime(s.DocID, s.Revision)
	if err != nil {
		t.Fatal(err)
	}
	meta := r9CPUMeta(d, name)
	meta.TerrainOrder = runtime.Surface.ScheduleInfo().Order + 1
	return meta
}

func TestR18HeightPathingScopeRecoveryAndOldFlight(t *testing.T) {
	d, source, _ := R11TestFixture(t, 15, nil)
	r, resources := r11Open(t, source)
	R11TestMaintain(t, d, r)
	if !r.TerrainScopeReady() || r.TerrainState().ScheduleInfo().PendingCount != 0 {
		t.Fatal("高度维护合同必须从真正clean暖前态开始")
	}
	beforeState := r.TerrainState()
	beforeCells, beforeKeys := r18HeightWPM(t, d)
	beforeTouched := d.State().PathingTouched
	beforePoints := make([]cliff.SurfacePoint, 17*17)
	for i := range beforePoints {
		point, err := beforeState.Point(cliff.PointID(i))
		if err != nil {
			t.Fatal(err)
		}
		beforePoints[i] = point
	}
	const pointID, chunkID = 13*17 + 9, 3*4 + 2
	if len(r.scene.chunks[chunkID].groups) == 0 {
		t.Fatal("独立height点缺真实地表组")
	}
	oldPacket := r6Packet(t, r)
	t.Cleanup(oldPacket.Lease.Release)
	if len(oldPacket.Passes) != 1 || len(oldPacket.Uploads) == 0 {
		t.Fatal("缺实际冻结的旧packet")
	}
	oldPush := append([]byte(nil), oldPacket.Passes[0].Push...)
	oldRuns := append([]rendering.SceneDrawRun(nil), oldPacket.Passes[0].Runs...)
	oldUniform := append([]byte(nil), oldPacket.Uploads[0].Source...)
	oldBodies := make(map[rendering.SceneResourceRef]fakeGeometry)
	for _, run := range oldPacket.Passes[0].Runs {
		if body, ok := resources.geometry[run.Geometry]; ok {
			oldBodies[run.Geometry] = fakeGeometry{append([]rendering.Vertex(nil), body.vertices...), append([]uint32(nil), body.indices...)}
		}
	}
	oldReceipt := R10TestFrozenReceipt(t, r, oldPacket.Identity)
	shadow, err := r.ExportFixedShadowState()
	if err != nil {
		t.Fatal(err)
	}
	model, err := r.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	checkpoint, err := r.ExportCliffRecoveryState()
	if err != nil {
		t.Fatal(err)
	}
	checkpointInfo := checkpoint.Info()
	height, err := d.Apply(r18HeightMeta(t, d, "R18正向高度"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{9, 13, 9, 13}, DeltaRaw: 4}}})
	if err != nil {
		t.Fatal(err)
	}
	if height.Noop || len(height.Points) == 0 || height.Terrain == nil || !height.Terrain.Info().AuthorChanged {
		t.Fatal("正向高度没有实际作者净变化")
	}
	author := height.Terrain.Info()
	assertNoPathing := func(name string, p *editdoc.TerrainPlan, wantCells []byte, wantKeys []cliff.Key, wantTouched bool) {
		t.Helper()
		sp := p.SchedulePatch()
		if len(sp.PathingChunks) != 0 {
			t.Fatal(name, "无新原因的阶段新增WPM块", sp.PathingChunks)
		}
		for _, action := range sp.Actions {
			if action.Kind == cliff.SchedulePathing {
				t.Fatal(name, "无新原因的阶段新增真实WPM动作", action)
			}
		}
		cells, keys := r18HeightWPM(t, d)
		if !bytes.Equal(cells, wantCells) || !reflect.DeepEqual(keys, wantKeys) || d.State().PathingTouched != wantTouched {
			t.Fatal(name, "最近实际WPM或物化资格被无因改写")
		}
	}
	assertNoPathing("作者", height.Terrain, beforeCells, beforeKeys, beforeTouched)
	pathingPending := false
	for _, c := range height.Terrain.AfterSurface().ScheduleChunks() {
		if c.Dirty&0x8000 != 0 || c.Dirty&8 != 0 {
			t.Fatal("clean前态的正向height误加完整Build或旧0008原因", c)
		}
		pathingPending = pathingPending || c.Dirty&0x100 != 0
	}
	if !pathingPending {
		t.Fatal("正向height没有留下真实0100维护原因")
	}
	heightDelta := R11TestBridge(t, height)
	if err = r.Apply(heightDelta); err != nil {
		t.Fatal(err)
	}
	if r.TerrainScopeReady() || r.TerrainState().AuthorKey() == beforeState.AuthorKey() || r.Status().AppliedRevision != height.Revision {
		t.Fatal("作者未推进或借旧可见几何提前Ready")
	}
	// 维护前的完整typed tail保留pending；恢复不能靠冷推WPM或跳过当前scope门。
	tail := []ChangeSet{heightDelta}
	pendingSource := R11TestFresh(t, d, source, shadow, model, checkpoint, tail)
	pending, _ := r11Open(t, pendingSource)
	if pending.TerrainScopeReady() || pending.TerrainState().Info() != r.TerrainState().Info() || pending.TerrainState().ScheduleInfo() != r.TerrainState().ScheduleInfo() {
		t.Fatal("维护前恢复丢失真实pending根")
	}
	if packets, e := pending.CaptureSceneFrame(engine.RenderFrame{Width: 1280, Height: 780}); e != nil || len(packets) != 0 {
		t.Fatal("维护前恢复冒可画新帧", e)
	}
	maintenance := R11TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
	pathingPatch := maintenance.TerrainPlan.SchedulePatch()
	pathingAction := false
	for _, action := range pathingPatch.Actions {
		pathingAction = pathingAction || action.Kind == cliff.SchedulePathing
	}
	maintainedCells, maintainedKeys := r18HeightWPM(t, d)
	maintainedTouched := d.State().PathingTouched
	if len(pathingPatch.PathingChunks) == 0 || !pathingAction || !maintainedTouched || !reflect.DeepEqual(r18ExecutedWPMKeys(t, pathingPatch.Next), maintainedKeys) {
		t.Fatal("warm0100没有经真实M消费并封入同体执行根")
	}
	if !reflect.DeepEqual(r18ExecutedWPMKeys(t, beforeState), beforeKeys) || checkpoint.Info() != checkpointInfo {
		t.Fatal("真实层0维护追写了作者前旧根或CP")
	}
	heightAction := false
	for _, action := range maintenance.TerrainPlan.SchedulePatch().Actions {
		heightAction = heightAction || action.Kind == cliff.ScheduleHeight
	}
	if !heightAction {
		t.Fatal("正向高度没有真实Height维护")
	}
	for _, owner := range []*Renderer{r, pending} {
		if err = owner.Apply(maintenance); err != nil {
			t.Fatal(err)
		}
		if !owner.TerrainScopeReady() || !reflect.DeepEqual(r18ExecutedWPMKeys(t, owner.TerrainState()), maintainedKeys) || owner.TerrainState().ScheduleInfo() != maintenance.TerrainPlan.Info().AfterSchedule {
			t.Fatal("实际WPM执行根没有进入同体scope消费者")
		}
	}
	tail = append(tail, maintenance)
	clean := R11TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
	assertNoPathing("后续clean维护", clean.TerrainPlan, maintainedCells, maintainedKeys, maintainedTouched)
	for _, owner := range []*Renderer{r, pending} {
		if err = owner.Apply(clean); err != nil {
			t.Fatal(err)
		}
	}
	tail = append(tail, clean)
	after := r.TerrainState()
	point, err := after.Point(pointID)
	if err != nil || point.Position[2] != beforePoints[pointID].Position[2]+1 {
		t.Fatal("DeltaRaw4没有进入实际H7几何", point, err)
	}
	normalChanged := false
	for i, before := range beforePoints {
		current, e := after.Point(cliff.PointID(i))
		if e != nil {
			t.Fatal(e)
		}
		normalChanged = normalChanged || current.Normal != before.Normal
	}
	var newGeometry rendering.SceneResourceRef
	for _, group := range r.scene.chunks[chunkID].groups {
		for _, vertex := range resources.geometry[group.geometry].vertices {
			if vertex.Position[0] == beforePoints[pointID].Position[0] && vertex.Position[1] == beforePoints[pointID].Position[2]+1 && vertex.Position[2] == beforePoints[pointID].Position[1] {
				newGeometry = group.geometry
			}
		}
	}
	_, reusedOldBody := oldBodies[newGeometry]
	if !normalChanged || !newGeometry.Valid() || reusedOldBody {
		t.Fatal("Height/PN未进入实际登记几何")
	}
	currentPacket := r6Packet(t, r)
	defer currentPacket.Lease.Release()
	usesNewGeometry := false
	for _, run := range currentPacket.Passes[0].Runs {
		usesNewGeometry = usesNewGeometry || run.Geometry == newGeometry
	}
	currentReceipt := R10TestFrozenReceipt(t, r, currentPacket.Identity)
	id := currentReceipt.Identity
	if !usesNewGeometry || id.Revision != height.Revision || id.AuthorKey != AssetKey(author.AfterAuthorKey) || id.RequiredAuthorOrder != author.AfterOrder || id.VisibleExecutedThroughOrder < author.AfterOrder || id.Order != clean.TerrainPlan.Info().AfterOrder || id.CoverageKey == (AssetKey{}) {
		t.Fatal("实际packet未消费本次新几何/完整因果维护", id)
	}
	if !bytes.Equal(oldPush, oldPacket.Passes[0].Push) || !bytes.Equal(oldUniform, oldPacket.Uploads[0].Source) || !reflect.DeepEqual(oldRuns, oldPacket.Passes[0].Runs) || R10TestFrozenReceipt(t, r, oldPacket.Identity).Identity != oldReceipt.Identity {
		t.Fatal("新高度或维护改写了旧flight正文/身份")
	}
	for ref, body := range oldBodies {
		if !reflect.DeepEqual(body, resources.geometry[ref]) {
			t.Fatal("新高度或维护改写了旧flight几何正文", ref)
		}
	}
	presentTestFrame(r, currentPacket)
	completeTestFrame(r, currentPacket)
	presentTestFrame(r, oldPacket)
	completeTestFrame(r, oldPacket)
	if presented := r.Status().LastPresented; presented == nil || presented.Identity != id {
		t.Fatal("延迟旧flight把当前成功帧重标", presented)
	}
	// 维护后的三尾仍从相同CP恢复；最近实际M的执行根保持，不回到高度前旧键。
	completedSource := R11TestFresh(t, d, source, shadow, model, checkpoint, tail)
	restored, _ := r11Open(t, completedSource)
	if !restored.TerrainScopeReady() || restored.TerrainState().Info() != after.Info() || restored.TerrainState().ScheduleInfo() != after.ScheduleInfo() || !reflect.DeepEqual(r18ExecutedWPMKeys(t, restored.TerrainState()), maintainedKeys) || checkpoint.Info() != checkpointInfo {
		t.Fatal("维护后暖恢复重冷或消耗原CP")
	}
	restoredPacket := r6Packet(t, restored)
	defer restoredPacket.Lease.Release()
	if receipt := R10TestFrozenReceipt(t, restored, restoredPacket.Identity); receipt.Identity.AuthorKey != id.AuthorKey || receipt.Identity.Order != id.Order {
		t.Fatal("维护后恢复不能准备自己的新packet", receipt.Identity)
	}
	// 回放保原0x8000/实际M；不把M前旧值冒原机即时规则，也不要求同内容键必变。
	for _, redo := range []bool{false, true} {
		meta := r18HeightMeta(t, d, fmt.Sprintf("R18回放-%t", redo))
		var history editdoc.ChangeSet
		if redo {
			history, err = d.Redo(meta)
		} else {
			history, err = d.Undo(meta)
		}
		if err != nil || history.Noop || history.Terrain == nil {
			t.Fatal("真实高度回放失败", redo, err)
		}
		buildPending := false
		for _, c := range history.Terrain.AfterSurface().ScheduleChunks() {
			buildPending = buildPending || c.Dirty&0x8000 != 0
		}
		if !buildPending {
			t.Fatal("高度回放被错误改成正向height门", redo)
		}
		if err = r.Apply(R11TestBridge(t, history)); err != nil {
			t.Fatal(err)
		}
		maintained := R11TestMaintain(t, d, r)
		sp := maintained.TerrainPlan.SchedulePatch()
		pathingAction := false
		for _, action := range sp.Actions {
			pathingAction = pathingAction || action.Kind == cliff.SchedulePathing
		}
		_, executed := r18HeightWPM(t, d)
		if len(sp.PathingChunks) == 0 || !pathingAction || !d.State().PathingTouched || !r.TerrainScopeReady() || !reflect.DeepEqual(r18ExecutedWPMKeys(t, r.TerrainState()), executed) {
			t.Fatal("回放维护没有保真实WPM执行及同体消费者", redo)
		}
		packet := r6Packet(t, r)
		packet.Lease.Release()
		presentTestFrame(r, packet)
		completeTestFrame(r, packet)
	}
}

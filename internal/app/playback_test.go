package app

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"testing"
	"time"
)

// 原二进制字段夹具，只为跨包真实冷定义入口，不调用产品编码器造期望。
func r3TestDefinition() *mdx.ClassicDefinition {
	u32 := func(v uint32) []byte { var b [4]byte; binary.LittleEndian.PutUint32(b[:], v); return b[:] }
	floats := func(vs ...float32) []byte {
		b := []byte{}
		for _, v := range vs {
			b = append(b, u32(math.Float32bits(v))...)
		}
		return b
	}
	section := func(tag string, count uint32, body []byte) []byte {
		return append(append([]byte(tag), u32(count)...), body...)
	}
	chunk := func(tag string, body []byte) []byte { return section(tag, uint32(len(body)), body) }
	tex := make([]byte, 268)
	copy(tex[4:], "a.blp")
	layer := []byte{}
	for _, v := range []uint32{28, 0, 0, 0, math.MaxUint32, 0, math.Float32bits(1)} {
		layer = append(layer, u32(v)...)
	}
	mat := append(make([]byte, 12), section("LAYS", 1, layer)...)
	binary.LittleEndian.PutUint32(mat, uint32(len(mat)))
	g := make([]byte, 4)
	for _, part := range []struct {
		tag  string
		n    uint32
		body []byte
	}{{"VRTX", 3, floats(0, 0, 0, 1, 0, 0, 0, 1, 0)}, {"NRMS", 3, floats(0, 0, 1, 0, 0, 1, 0, 0, 1)}, {"PTYP", 1, u32(4)}, {"PCNT", 1, u32(3)}, {"PVTX", 3, []byte{0, 0, 1, 0, 2, 0}}, {"GNDX", 3, []byte{255, 255, 255}}, {"MTGC", 1, u32(1)}, {"MATS", 1, u32(0)}} {
		g = append(g, section(part.tag, part.n, part.body)...)
	}
	g = append(g, make([]byte, 44)...)
	g = append(g, section("UVAS", 1, section("UVBS", 3, floats(0, 0, 1, 0, 0, 1)))...)
	binary.LittleEndian.PutUint32(g, uint32(len(g)))
	data := append([]byte("MDLX"), chunk("VERS", u32(800))...)
	for _, c := range []struct {
		tag  string
		body []byte
	}{{"TEXS", tex}, {"MTLS", mat}, {"GEOS", g}} {
		data = append(data, chunk(c.tag, c.body)...)
	}
	d, err := mdx.CompileClassic(data, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		panic(err)
	}
	return d
}
func r3ClockFixture() *playbackClock {
	key := playbackAsset{render.AssetKey{1}, render.LogicalSourceKey{2}}
	d := playbackDefinition{defaultSequence: 0, sequences: []mdx.ClassicSequenceInfo{{Index: 0, Name: "Stand", Start: 167, End: 1167, Flags: 1, Compiled: true}, {Index: 1, Name: "Walk", Start: 2000, End: 3000, Compiled: true}, {Index: 2, Name: "uncompiled", Start: 0, End: 1}}}
	return &playbackClock{docID: "doc", revision: 7, speed: 1, assets: map[playbackAsset]playbackDefinition{key: d}, objects: map[render.ObjectID]playbackAnchor{{Slot: 5, Generation: 2}: {asset: key, sequence: 0, frame: 167}}}
}
func TestR3ControllerClockRealFlagsPauseSpeedAndSuspend(t *testing.T) {
	c := r3ClockFixture()
	id := render.ObjectID{Slot: 5, Generation: 2}
	now := time.Unix(10, 0)
	if err := c.advance(now, false); err != nil {
		t.Fatal(err)
	}
	if err := c.advance(now.Add(1500*time.Millisecond), false); err != nil {
		t.Fatal(err)
	}
	sample, err := (frozenModelTimes{c, c.timelineMS(), c.globalMS()}).ResolveClassicTime(id, render.AssetKey{1})
	if err != nil || sample.FrameMS != 1167 || sample.GlobalElapsedMS != 1500 {
		t.Fatal(sample, err)
	}
	c.objects[id] = playbackAnchor{asset: c.objects[id].asset, sequence: 1, frame: 2500, timeline: 1500}
	if err = c.advance(now.Add(2750*time.Millisecond), false); err != nil {
		t.Fatal(err)
	}
	sample, err = (frozenModelTimes{c, c.timelineMS(), c.globalMS()}).ResolveClassicTime(id, render.AssetKey{1})
	if err != nil || sample.FrameMS != 2750 {
		t.Fatal("没有按真实loop区间循环", sample, err)
	}
	before := c.timelineMS()
	c.paused = true
	c.advance(now.Add(5*time.Second), false)
	if c.timelineMS() != before {
		t.Fatal("暂停推进")
	}
	c.paused = false
	c.speed = .5
	c.advance(now.Add(6*time.Second), false)
	if c.timelineMS() != before+500 {
		t.Fatal("倍率被重复应用")
	}
	before = c.timelineMS()
	c.advance(now.Add(20*time.Second), true)
	c.advance(now.Add(40*time.Second), false)
	if c.timelineMS() != before {
		t.Fatal("最小化恢复补算隐藏dt")
	}
	c.advance(now.Add(42*time.Second), false)
	if c.timelineMS() != before+1000 {
		t.Fatal("恢复时基失效")
	}
	if err = c.advance(now, false); err == nil {
		t.Fatal("单调时间倒退未拒绝")
	}
}
func TestR3ControllerClockFractionGlobalWrapAndSaturation(t *testing.T) {
	c := r3ClockFixture()
	now := time.Unix(1, 0)
	c.speed = .25
	c.globalOffset = math.MaxUint32 - 1
	c.advance(now, false)
	for n := 1; n <= 16; n++ {
		if err := c.advance(now.Add(time.Duration(n)*250*time.Microsecond), false); err != nil {
			t.Fatal(err)
		}
	}
	if c.timelineMS() != 1 || c.globalMS() != math.MaxUint32 {
		t.Fatal("子毫秒积分或u32 global错误", c.snapshot(false))
	}
	c.advance(now.Add(8*time.Millisecond), false)
	if c.globalMS() != 0 {
		t.Fatal("global没有独立u32回绕")
	}
	c.timelineUS = math.MaxInt64 - 10
	c.lastNow = now
	if err := c.advance(now.Add(time.Second), false); err == nil || c.timelineUS != math.MaxInt64-10 {
		t.Fatal("容量失败部分推进")
	}
}
func TestR3ControllerPlaybackValidationCASAndOwnedPayload(t *testing.T) {
	c := r3ClockFixture()
	seq := int32(1)
	frame := int32(2250)
	speed := 2.0
	cmd := Command{Action: "playback", Playback: &PlaybackControl{ExpectedSimulationRevision: 7, Speed: &speed, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: 5, Generation: 2}, Asset: render.AssetKey{1}, Sequence: &seq, FrameMS: &frame}}}}
	if err := clonePlaybackCommand(&cmd); err != nil {
		t.Fatal(err)
	}
	seq = 0
	frame = 0
	speed = 4
	if *cmd.Playback.Objects[0].Sequence != 1 || *cmd.Playback.Objects[0].FrameMS != 2250 || *cmd.Playback.Speed != 2 {
		t.Fatal("借用客户端可写正文")
	}
	patch, err := planPlayback(c, *cmd.Playback)
	if err != nil || !patch.changed || patch.anchors[render.ObjectID{Slot: 5, Generation: 2}].frame != 2250 {
		t.Fatal(patch, err)
	}
	if c.revision != 7 || c.speed != 1 || c.objects[render.ObjectID{Slot: 5, Generation: 2}].sequence != 0 {
		t.Fatal("规划提前改活状态")
	}
	for _, tc := range []struct {
		name   string
		change func(*PlaybackControl)
	}{
		{"旧控制代", func(p *PlaybackControl) { p.ExpectedSimulationRevision-- }}, {"错generation", func(p *PlaybackControl) { p.Objects[0].Handle.Generation++ }}, {"错资源", func(p *PlaybackControl) { p.Objects[0].Asset = render.AssetKey{9} }}, {"未编译动作", func(p *PlaybackControl) { v := int32(2); p.Objects[0].Sequence = &v }}, {"越界seek", func(p *PlaybackControl) { v := int32(3001); p.Objects[0].FrameMS = &v }}, {"重复对象", func(p *PlaybackControl) { p.Objects = append(p.Objects, p.Objects[0]) }}, {"NaN倍率", func(p *PlaybackControl) { v := math.NaN(); p.Speed = &v }}, {"超256", func(p *PlaybackControl) { p.Objects = make([]ObjectPlaybackControl, 257) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := *cmd.Playback
			p.Objects = append([]ObjectPlaybackControl(nil), p.Objects...)
			tc.change(&p)
			if _, err := planPlayback(c, p); err == nil {
				t.Fatal("非法typed控制被接纳")
			}
		})
	}
	old := *cmd.Playback
	old.ExpectedSimulationRevision = 6
	if _, err = planPlayback(c, old); !errors.Is(err, editdoc.ErrRevisionConflict) {
		t.Fatal("CAS错误不可识别", err)
	}
	c.revision = math.MaxUint64
	p := PlaybackControl{ExpectedSimulationRevision: math.MaxUint64, Speed: cmd.Playback.Speed}
	if _, err = planPlayback(c, p); err == nil {
		t.Fatal("控制版本溢出")
	}
}
func TestR3ControllerPlaybackNoopAndControlFingerprint(t *testing.T) {
	c := r3ClockFixture()
	paused := false
	speed := 1.0
	p := PlaybackControl{ExpectedSimulationRevision: 7, Paused: &paused, Speed: &speed}
	if patch, err := planPlayback(c, p); err != nil || patch.changed {
		t.Fatal("无变化消耗控制代", patch, err)
	}
	a := Command{ID: "retry", DocID: "doc", ExpectedRevision: 1, Action: "playback", Playback: &p}
	h1, _ := playbackFingerprint(a)
	h2, _ := playbackFingerprint(a)
	if h1 != h2 {
		t.Fatal("相同重试正文不稳定")
	}
	a.ExpectedRevision++
	h2, _ = playbackFingerprint(a)
	if h1 == h2 {
		t.Fatal("指纹遗漏作者CAS")
	}
	a.ExpectedRevision--
	a.DocID = "other"
	h2, _ = playbackFingerprint(a)
	if h1 == h2 {
		t.Fatal("指纹遗漏文档")
	}
	a.DocID = "doc"
	p.ExpectedSimulationRevision++
	h2, _ = playbackFingerprint(a)
	if h1 == h2 {
		t.Fatal("指纹遗漏控制CAS")
	}
}
func TestR3ControllerWarmAddAndTransformKeepSparseAnchors(t *testing.T) {
	c := r3ClockFixture()
	c.timelineUS = 1000000
	old := c.objects[render.ObjectID{Slot: 5, Generation: 2}]
	id := render.ObjectID{Slot: 6, Generation: 1}
	object := render.Object{ID: id, Asset: old.asset.key, ModelSourceKey: old.asset.source}
	delta := render.ChangeSet{DocID: "doc", Upsert: []render.Object{object}, ObjectEvents: []render.ObjectEvent{{Kind: render.ObjectEventAdd, ID: id}}}
	patch, err := c.plan(delta)
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := c.objects[id]; exists {
		t.Fatal("规划提前发布")
	}
	c.commit(patch)
	a := c.objects[id]
	if a.frame != 167 || a.timeline != 1000 || a.sequence != 0 {
		t.Fatal("新运行体没有从默认动作Start起步", a)
	}
	before := object
	object.World[12] = 100
	delta = render.ChangeSet{DocID: "doc", Updated: []render.ObjectUpdate{{Before: before, After: object, ChangeMask: render.ObjectChangePosition}}}
	c.timelineUS = 2000000
	if err = c.apply(delta); err != nil || c.objects[id] != a {
		t.Fatal("移动重置动作锚点", err)
	}
	if err = c.apply(render.ChangeSet{DocID: "doc", Remove: []render.ObjectID{id}}); err != nil {
		t.Fatal(err)
	}
	if err = c.apply(render.ChangeSet{DocID: "doc", Upsert: []render.Object{object}}); err != nil {
		t.Fatal(err)
	}
	if c.objects[id].timeline != 2000 {
		t.Fatal("撤销恢复错误复用已销毁实例时基")
	}
	if _, err = (frozenModelTimes{c, 2000, c.globalMS()}).ResolveClassicTime(render.ObjectID{Slot: 6, Generation: 2}, object.Asset); err == nil {
		t.Fatal("裸slot ABA")
	}
}
func TestR3ControllerPlaybackPagesBindImmutableSourceAndOwnCopies(t *testing.T) {
	clock := r3ClockFixture()
	c := &Controller{playback: clock}
	page, err := c.ReadModelSequences("doc", render.AssetKey{1}, render.LogicalSourceKey{2}, 0, 1)
	if err != nil || page.Total != 3 || len(page.Sequences) != 1 {
		t.Fatal(page, err)
	}
	page.Sequences[0].Name = "changed"
	again, _ := c.ReadModelSequences("doc", render.AssetKey{1}, render.LogicalSourceKey{2}, 0, 1)
	if again.Sequences[0].Name != "Stand" {
		t.Fatal("静态页借用定义")
	}
	for _, p := range [][2]int{{-1, 1}, {0, 0}, {0, 129}, {4, 1}} {
		if _, _, err = playbackPageBounds(p[0], p[1], 3); err == nil {
			t.Fatal("分页未受限", p)
		}
	}
	if _, err = c.ReadModelSequences("new", render.AssetKey{1}, render.LogicalSourceKey{2}, 0, 1); err == nil {
		t.Fatal("静态页跨图")
	}
	if _, err = c.ReadModelSequences("doc", render.AssetKey{1}, render.LogicalSourceKey{9}, 0, 1); err == nil {
		t.Fatal("内容Key冒另一逻辑源")
	}
}
func TestR3ControllerModelRecoveryPreservesClockAndWholeTail(t *testing.T) {
	previous := r2RecoveryPrepared()
	clock, err := newPlaybackClock(previous.Scene)
	if err != nil {
		t.Fatal(err)
	}
	cp, err := render.NewModelRecoveryState(previous.Scene)
	if err != nil {
		t.Fatal(err)
	}
	shadow, err := render.NewFixedShadowState(previous.Scene)
	if err != nil {
		t.Fatal(err)
	}
	clock.paused = true
	clock.speed = 2
	clock.timelineUS = 12345000
	clock.lastSerial = 21
	old := previous.Placements[editdoc.Handle{Slot: 1, Generation: 1}]
	delta := editdoc.ChangeSet{DocID: "doc", BaseRevision: 1, Revision: 2, Removed: []editdoc.Placement{old}, PlacementEvents: []editdoc.PlacementEvent{{Kind: editdoc.PlacementEventRemove, Handle: old.Handle}}}
	fresh := r2RecoveredAuthor(previous, delta)
	if err = prepareRenderRecovery(previous, fresh, 1, &shadow, []renderTailEntry{{delta: &delta}}); err != nil {
		t.Fatal(err)
	}
	before := clock.clone()
	for attempt := 0; attempt < 2; attempt++ {
		recovered, e := prepareModelRecovery(clock, cp, fresh, 1)
		if e != nil {
			t.Fatal(e)
		}
		if recovered.timelineUS != clock.timelineUS || !recovered.paused || recovered.speed != 2 || recovered.lastSerial != 21 || len(recovered.objects) != 7 || fresh.Scene.ModelRecovery != cp {
			t.Fatal("恢复重置时钟或丢尾部", recovered)
		}
		if !reflect.DeepEqual(clock, before) {
			t.Fatal("失败可重试输入被消耗")
		}
	}
	if _, err = prepareModelRecovery(clock, cp, fresh, 2); err == nil {
		t.Fatal("接受错作者checkpoint")
	}
	clock.revision++
	if _, err = prepareModelRecovery(clock, cp, fresh, 1); err == nil {
		t.Fatal("接受错控制代checkpoint")
	}
}
func TestR3ControllerFrameGoalsBindSimulationAndFreshSample(t *testing.T) {
	g := frameGoal{Scene: 1, AfterToken: 3, Camera: 2, Environment: 1, Simulation: 7, AfterSample: 12}
	j := Job{DocID: "doc", Revision: 4}
	now := time.Unix(1, 0)
	r := render.Receipt{Identity: render.FrameIdentity{DocID: "doc", Scene: 1, Token: 4, Revision: 4, View: 1, ViewEpoch: 1, CameraRevision: 2, EnvironmentRevision: 1, SimulationRevision: 7, SampleSerial: 13}, Submission: 1, DeviceEpoch: 1, FlightCount: 2, Width: 800, Height: 600, CompletedUTC: now, PresentedUTC: now}
	if !goalMatches(g, j, &r, 800, 600) {
		t.Fatal("真实新sample身份被拒")
	}
	for _, change := range []func(*render.Receipt){func(r *render.Receipt) { r.Identity.SampleSerial = 12 }, func(r *render.Receipt) { r.Identity.SimulationRevision = 6 }, func(r *render.Receipt) { r.Identity.DocID = "new" }, func(r *render.Receipt) { r.PresentedUTC = time.Time{} }} {
		bad := r
		change(&bad)
		if goalMatches(g, j, &bad, 800, 600) {
			t.Fatal("旧sample/控制代/图或单门被接纳")
		}
	}
	r.Identity.SimulationRevision = 8
	if !goalSuperseded(g, j, &r) {
		t.Fatal("后续控制已呈现未终结原作业")
	}
}
func TestR3ControllerNativeCameraCarriesOriginalAxes(t *testing.T) {
	camera := Camera{Revision: 4, Eye: [3]float64{0, -10, 10}, Target: [3]float64{}, FOV: math.Pi / 3, Near: 1, Far: 100}
	v, err := camera.View(800, 600)
	if err != nil || !v.NativeCamera.Present || v.NativeCamera.Eye != [3]float32{0, -10, 10} || v.NativeCamera.Target != [3]float32{} {
		t.Fatal("原坐标被二次换轴", v.NativeCamera, err)
	}
	if v.NativeCamera.Direction[1] <= 0 || v.NativeCamera.Direction[2] >= 0 {
		t.Fatal("方向不是Eye到Target")
	}
	camera.Eye[0] = math.MaxFloat64
	if _, err = camera.View(800, 600); err == nil {
		t.Fatal("float32相机溢出未拒绝")
	}
}

func TestR3ControllerPlaybackSeekEndAndSignedRanges(t *testing.T) {
	d := playbackDefinition{defaultSequence: 0, sequences: []mdx.ClassicSequenceInfo{{Index: 0, Start: -200, End: -100, Compiled: true}}}
	a := playbackAnchor{sequence: 0, frame: -100, timeline: 50}
	value, err := resolveAnchor(a, d, 50, 99)
	if err != nil || value.FrameMS != -100 {
		t.Fatal("seek闭区间End被立即绕回Start", value, err)
	}
	value, err = resolveAnchor(a, d, 51, 100)
	if err != nil || value.FrameMS != -199 {
		t.Fatal("后续循环没有按真实signed区间继续", value, err)
	}
	d.sequences[0].End = -200
	a.frame = -200
	value, err = resolveAnchor(a, d, math.MaxInt64, 5)
	if err != nil || value.FrameMS != -200 {
		t.Fatal("单帧动作没有保持唯一端点", value, err)
	}
}
func TestR3ControllerPlaybackPreparedEndpointIsNotPresentation(t *testing.T) {
	c := &Controller{mirrorRevision: 4, jobs: map[string]Job{"current": {DocID: "doc", Revision: 4, Status: "state_accepted"}, "old-control": {DocID: "doc", Revision: 4, Status: "state_accepted"}, "old-author": {DocID: "doc", Revision: 3, Status: "state_accepted"}}, goals: map[string]frameGoal{"current": {Simulation: 7, AfterSample: 12}, "old-control": {Simulation: 6, AfterSample: 12}, "old-author": {Simulation: 7, AfterSample: 12}}}
	c.recordModelPreparedLocked(render.ModelFrameInput{DocID: "doc", SimulationRevision: 7, SampleSerial: 12})
	if !c.jobs["current"].ApplyAcceptedUTC.IsZero() {
		t.Fatal("旧sample冒准备成功")
	}
	c.recordModelPreparedLocked(render.ModelFrameInput{DocID: "doc", SimulationRevision: 7, SampleSerial: 13})
	current := c.jobs["current"]
	if current.ApplyAcceptedUTC.IsZero() || current.Status != "state_accepted" || current.Receipt != nil || !current.CompletedUTC.IsZero() {
		t.Fatal("准备被冒充真实呈现", current)
	}
	if !c.jobs["old-control"].ApplyAcceptedUTC.IsZero() || !c.jobs["old-author"].ApplyAcceptedUTC.IsZero() {
		t.Fatal("新准备回填另一状态")
	}
}

func TestR3ControllerNoFrameAndFailedSampleRequestBoundedOwnerIdle(t *testing.T) {
	c := &Controller{}
	if !c.OwnerFramePending() {
		t.Fatal("空场景沿FW无包早退空转")
	}
	c.renderer = &render.Renderer{}
	if c.OwnerFramePending() {
		t.Fatal("正常renderer被无故限速")
	}
	c.renderBlocked = true
	if !c.OwnerFramePending() {
		t.Fatal("完整采样失败后没有owner等待")
	}
	c.renderBlocked = false
	c.generation = 8
	c.jobs = map[string]Job{"old": {generation: 7}, "current": {generation: 8}}
	for _, test := range []struct {
		name, bootstrap  string
		loading, pending bool
	}{
		{"普通已安装", "", false, false},
		{"安装前", "", true, true},
		{"连续open旧bootstrap", "old", true, true},
		{"当前代首维护", "current", true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			c.loading, c.bootstrapJob = test.loading, test.bootstrap
			if got := c.OwnerFramePending(); got != test.pending {
				t.Fatal("加载代际与既有16ms空闲入口不同源", got, test.pending)
			}
		})
	}
}

func TestR3ControllerColdCPUBaseIsCompleteBeforeOwnerInstall(t *testing.T) {
	p := r2RecoveryPrepared()
	binding := p.Scene.Models[0].Textures[0]
	if binding.Texture == p.Scene.Ground[0].Texture || len(p.Scene.Textures) != 2 || len(p.Scene.Textures[1].Levels) != 2 || !p.Scene.Textures[1].ModelSampler || p.Scene.Textures[1].NativeSamplerFlags != binding.NativeSamplerFlags || p.Scene.Textures[1].Sampling != render.SamplingExistingModel {
		t.Fatal("冷恢复夹具没有保留地表与模型各自的实际像素/采样身份")
	}
	p.Scene.ModelState = render.ModelState{}
	clock, model, shadow, err := prepareColdModelState(p)
	if err != nil || clock == nil || model == nil || shadow == nil {
		t.Fatal(err)
	}
	info := model.Info()
	if info.DocID != p.Scene.DocID || info.Revision != p.Scene.Revision || info.SimulationRevision != 1 || shadow.Revision != info.Revision || clock.timelineMS() != 0 || clock.globalMS() != 0 || clock.paused || clock.speed != 1 {
		t.Fatal("冷基线没有同代初始化", info, clock.snapshot(false))
	}
	if p.Scene.ModelRecovery != nil || p.Scene.FixedShadowState != nil || len(p.Scene.PendingShadowChanges) != 0 {
		t.Fatal("真实冷base被误当热恢复")
	}
	// 走与后台冷导入相同的完整入口；不能靠修夹具放松实际纹理声明与模型绑定的核对。
	for _, test := range []struct {
		name   string
		mutate func(*render.InitialScene)
	}{
		{"missing-texture", func(s *render.InitialScene) { s.Textures = s.Textures[:1] }},
		{"missing-model-sampler", func(s *render.InitialScene) { s.Textures[1].ModelSampler = false }},
		{"different-gx-flags", func(s *render.InitialScene) { s.Textures[1].NativeSamplerFlags = 6 }},
		{"ground-sampling-mode", func(s *render.InitialScene) { s.Textures[1].Sampling = render.SamplingNativeGroundSingleLevel }},
		{"different-binding-flags", func(s *render.InitialScene) { s.Models[0].Textures[0].NativeSamplerFlags = 6 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			bad := r2RecoveryPrepared()
			test.mutate(&bad.Scene)
			clock, model, shadow, err := prepareColdModelState(bad)
			if !errors.Is(err, render.ErrConflict) || clock != nil || model != nil || shadow != nil {
				t.Fatalf("不匹配的实际采样声明未被完整拒绝：clock=%v model=%v shadow=%v err=%v", clock, model, shadow, err)
			}
			if bad.Scene.ModelRecovery != nil || bad.Scene.FixedShadowState != nil || len(bad.Scene.PendingShadowChanges) != 0 {
				t.Fatal("失败冷准备发布了部分恢复基线")
			}
		})
	}
}

func TestR11ControllerRampScopePendingDoesNotAdvanceReadyState(t *testing.T) {
	clock := r3ClockFixture()
	clock.readySerial = 7
	clock.readyRevision = clock.revision
	clock.dirty = true
	c := &Controller{playback: clock, jobs: map[string]Job{"goal": {ID: "goal", Status: "author_committed"}}, goals: map[string]frameGoal{"goal": {}}, renderWake: make(chan struct{})}
	input := render.ModelFrameInput{DocID: clock.docID, SimulationRevision: clock.revision, SampleSerial: 9}
	if err := c.finishModelFrame(clock, input, fmt.Errorf("等待：%w", render.ErrTerrainScopePending)); err != nil || c.renderBlocked || clock.readySerial != 7 || !clock.dirty || c.jobs["goal"].Status != "author_committed" {
		t.Fatal("正常等待误成失败/准备完成", err)
	}
	now := time.Now().UTC()
	g := frameGoal{Scene: 1, AfterToken: 7, AfterSample: 9, Camera: 2, Environment: 3, Simulation: 4, Order: 100, ScheduleRequired: true, RequiredAuthorOrder: 100, AuthorKey: render.AssetKey{1}, PaletteKey: render.AssetKey{2}, ScopeKey: render.AssetKey{3}}
	job := Job{DocID: "doc", Revision: 5}
	r := render.Receipt{Submission: 1, DeviceEpoch: 1, FlightCount: 2, Width: 80, Height: 60, CompletedUTC: now, PresentedUTC: now, TerrainDerivedHash: render.AssetKey{4}}
	r.Identity = render.FrameIdentity{DocID: "doc", Revision: 5, Scene: 1, Token: 8, View: 1, ViewEpoch: 1, CameraRevision: 2, EnvironmentRevision: 3, SimulationRevision: 4, SampleSerial: 10, Order: 101, RequiredAuthorOrder: 100, VisibleExecutedThroughOrder: 100, AuthorKey: g.AuthorKey, PaletteKey: g.PaletteKey, ScopeKey: g.ScopeKey, CoverageKey: render.AssetKey{5}, ScheduleKey: render.AssetKey{6}, DerivedKey: r.TerrainDerivedHash}
	if !goalMatches(g, job, &r, 80, 60) || goalOrderSuperseded(g, 101) {
		t.Fatal("作者100被因果维护101永久pending")
	}
	r.Identity.Order = 102
	r.Identity.ScheduleKey[0]++
	r.Identity.CoverageKey[0]++
	if !goalMatches(g, job, &r, 80, 60) {
		t.Fatal("同作者后续真实维护被请求前ScheduleKey误拒")
	}
	r.Identity.RequiredAuthorOrder = 101
	r.Identity.VisibleExecutedThroughOrder = 101
	if goalMatches(g, job, &r, 80, 60) || !goalSuperseded(g, job, &r) {
		t.Fatal("同revision的后继有效空事务借给旧目标，或原目标永久等待")
	}
	r.Identity.RequiredAuthorOrder = 100
	r.Identity.VisibleExecutedThroughOrder = 100
	if goalSuperseded(g, job, &r) {
		t.Fatal("纯维护推进Order错误终结同一作者目标")
	}
	r.Identity.AuthorKey[0]++
	if goalMatches(g, job, &r, 80, 60) {
		t.Fatal("后继作者借旧目标帧")
	}
	r.Identity.AuthorKey = g.AuthorKey
	r.Identity.ScopeKey[0]++
	if goalMatches(g, job, &r, 80, 60) {
		t.Fatal("旧scope冒当前帧")
	}
	r.Identity.ScopeKey = g.ScopeKey
	r.Identity.VisibleExecutedThroughOrder = 99
	if goalMatches(g, job, &r, 80, 60) {
		t.Fatal("scope相同但无作者覆盖")
	}
	r.Identity.VisibleExecutedThroughOrder = 100
	// 维护自身display扩头的目标可由自身真实覆盖帧完成，不强制再虚增Order。
	r.Identity.Order = 100
	if !goalMatches(g, job, &r, 80, 60) {
		t.Fatal("维护自身Required覆盖帧被误拒")
	}
}

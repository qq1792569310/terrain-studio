package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/weather"
)

type r71AppOracle struct {
	SchemaVersion   int
	Policy, Version string
	Source          struct {
		WeatherSlkText string
		Textures       []struct{ Path, TGABase64 string }
	}
}
type r71AppFixture struct {
	owner *ProcessRuntime
	doc   *editdoc.Document
	p     *sceneimport.Prepared
	fx    *effectDocument
	clock *playbackClock
}

func r71AppOpen(t *testing.T, completeTerrain ...bool) *r71AppFixture {
	t.Helper()
	body, e := os.ReadFile(os.Getenv("TERRAIN_V3_R71_EXPECTED_PATH"))
	if e != nil {
		t.Fatal(e)
	}
	var o r71AppOracle
	if e = json.Unmarshal(body, &o); e != nil || o.SchemaVersion != 1 || o.Policy != "r71-native-weather-independent-r0" || o.Version != "0.17.45" {
		t.Fatal("R71唯一表不符", e)
	}
	p, doc := r9AppPrepared(t, 0, false, func(m, g map[string][]byte) {
		// 真实冷Prepare仍需完整自动雾源，沿R68已证标准五键，不借W3I补默认。
		m["war3mapmisc.txt"] = []byte("[TerrainZFog]\nStyle=0\nStart=3000\nEnd=5000\nDensity=0.5\nColor=255,0,0,0\n")
		m[`TerrainArt\Weather.slk`] = []byte(o.Source.WeatherSlkText)
		if len(completeTerrain) != 0 && completeTerrain[0] {
			// 仅高度子提供完整可达地形资源；旧r9的三列预览表不能授予真实M。
			m[`terrainart\clifftypes.slk`] = []byte("ID;PWXL;N;E\nC;X1;Y1;K\"cliffID\"\nC;X2;K\"cliffModelDir\"\nC;X3;K\"rampModelDir\"\nC;X4;K\"groundTile\"\nC;X5;K\"upperTile\"\nC;X6;K\"texDir\"\nC;X7;K\"texFile\"\nC;X1;Y2;K\"CLIF\"\nC;X2;K\"Cliffs\"\nC;X3;K\"CliffTrans\"\nC;X4;K\"Ldrt\"\nC;X5;K\"_\"\nC;X6;K\"replacement\"\nC;X7;K\"cliff\"\nE\n")
			m[`replacement\cliff.tga`] = bytes.Clone(m[`ground\tile.tga`])
		}
		for _, v := range o.Source.Textures {
			raw, err := base64.StdEncoding.DecodeString(v.TGABase64)
			if err != nil {
				t.Fatal(err)
			}
			g[v.Path] = raw
		}
	})
	owner, _ := r36HostOwner(t)
	p, doc = r16BootstrapAuthorDocument(t, owner, p, doc)
	if len(completeTerrain) != 0 && completeTerrain[0] {
		snapshot, err := doc.TerrainRuntime(p.Scene.DocID, p.Scene.Revision)
		if err != nil {
			t.Fatalf("高度子真实地形绑定未就绪：%v；冷准备=%+v", err, p.Cliffs.TopologyPreparation)
		}
		if !p.RampReady() || snapshot.Surface == nil || !snapshot.Surface.Scheduled() || snapshot.Materials == nil {
			t.Fatalf("高度子未获真实M资格：RampReady=%t Surface=%t Materials=%t，冷准备=%+v", p.RampReady(), snapshot.Surface != nil, snapshot.Materials != nil, p.Cliffs.TopologyPreparation)
		}
	}
	fx, e := owner.installEffects(context.Background(), p, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if fx.weather != nil {
			fx.weather.system.Close()
			fx.weather = nil
		}
		_ = owner.retireEffects(context.Background(), fx)
	})
	return &r71AppFixture{owner: owner, doc: doc, p: p, fx: fx, clock: r33AppClock(t, p)}
}

func (f *r71AppFixture) prepare(t *testing.T, control *WeatherControl) *weatherWork {
	t.Helper()
	control.ExpectedSimulationRevision = f.clock.revision
	cmd := Command{ID: NewID(), Action: "weather", DocID: f.doc.State().DocID, ExpectedRevision: f.doc.State().Revision, Weather: control}
	if e := cloneWeatherCommand(&cmd); e != nil {
		t.Fatal(e)
	}
	needs, initial, e := f.owner.describeWeather(context.Background(), f.fx, f.p, cmd.Weather, 1)
	if e != nil {
		t.Fatal(e)
	}
	quality := uint32(0)
	if initial != nil {
		quality = initial.quality
	} else {
		quality = f.fx.weather.quality
	}
	addition, e := sceneimport.PrepareWeatherResources(context.Background(), f.doc, f.p, needs, quality)
	if e != nil {
		if initial != nil {
			initial.system.Close()
		}
		t.Fatal(e)
	}
	return &weatherWork{item: work{command: cmd, ctx: context.Background(), generation: 1}, prepared: f.p, document: f.fx, order: f.fx.terrainOrder, needs: needs, initial: initial, addition: addition}
}

func (f *r71AppFixture) apply(t *testing.T, w *weatherWork) (weather.CallResult, bool) {
	t.Helper()
	defer w.closeUnused()
	commits := 0
	result, stepped, summary, e := f.owner.acceptWeatherInput(context.Background(), w, weatherStamp(f.fx, f.clock.revision+1, f.clock.lastSerial+1, 1, 0), func(created, retired []weather.EmitterRef) {
		commits++
		for _, ref := range created {
			if ref.ProfileID == 0 {
				t.Fatal("真实创建未绑定资源身份")
			}
		}
	})
	if e != nil || commits != 1 || !summary.Initialized {
		t.Fatal("实际owner接纳未闭", e, commits, summary)
	}
	f.clock.revision++
	f.clock.lastSerial++
	f.p.Weather = f.fx.weather.catalog
	return result, stepped
}

func (f *r71AppFixture) call(t *testing.T, c *WeatherControl) (weather.CallResult, bool) {
	t.Helper()
	return f.apply(t, f.prepare(t, c))
}
func r71AppAdd(initial bool) *WeatherControl {
	c := &WeatherControl{Add: &WeatherAdd{RectNative: [4]float32{-1000, -1000, -600, -600}, EffectID: "RA71", NewEmitterSeeds: []uint32{0}}}
	if initial {
		c.Initial = &WeatherInitial{EmptyPoolSeed: 0}
	}
	return c
}
func r71AppLive(t *testing.T, f *r71AppFixture) *weather.RenderSnapshot {
	t.Helper()
	add, _ := f.call(t, r71AppAdd(true))
	f.call(t, &WeatherControl{Host: &WeatherHostControl{ManagerGate: true, PresentedGridIDs: []uint32{0}, EmissionQuality: 1}})
	f.call(t, &WeatherControl{Enable: &WeatherEnable{Handle: uint64(add.Handle), Enabled: true}})
	dt := float32(.125)
	f.call(t, &WeatherControl{Host: &WeatherHostControl{ManagerGate: true, PresentedGridIDs: []uint32{0}, EmissionQuality: 1, Step: &dt}})
	snapshot := freezeWeather(f.fx, mdx.PRE2ClockStamp{SimulationRevision: f.clock.revision, SampleSerial: f.clock.lastSerial})
	if snapshot.Info().AliveCount != 1 || snapshot.EmitterCount() != 1 {
		t.Fatal("真实首次出生前置不同", snapshot.Info())
	}
	return snapshot
}

func TestR71HostNativeWeatherLifecycle(t *testing.T) {
	t.Run("ordered_calls_memo_and_current_need_commit", func(t *testing.T) {
		f := r71AppOpen(t, true)
		publish := func(change editdoc.ChangeSet) {
			t.Helper()
			delta, e := bridgeDelta(change, f.p, f.fx.revision)
			if e != nil {
				t.Fatal(e)
			}
			if e = f.owner.maintainEffects(context.Background(), f.fx, delta); e != nil {
				t.Fatal(e)
			}
			f.p.Scene.NativePoints, f.p.Scene.Revision = f.fx.native, f.fx.revision
			f.p.Cliffs.State, f.p.Scene.Cliffs.State = f.fx.schedule, f.fx.schedule
			f.p.Blight.State, f.p.Scene.Blight.State = change.Terrain.AfterBlight(), change.Terrain.AfterBlight()
		}
		publish(r11Maintain(t, f.p, f.doc, "r71-inflight-initial-M", 1))
		change, e := f.doc.Apply(editdoc.Meta{CommandID: "r71-inflight-height", ExpectedRevision: f.doc.State().Revision, TerrainOrder: f.fx.terrainOrder + 1}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{3, 1, 3, 1}, DeltaRaw: 100}}})
		if e != nil {
			t.Fatal(e)
		}
		publish(change)
		first := f.prepare(t, r71AppAdd(true))
		stale := f.prepare(t, r71AppAdd(true))
		preflightSystem := first.initial.system
		// 资源已准备而owner尚未接纳：此M真正改变视觉高，Doc/作者/Simulation保持。
		publish(r11Maintain(t, f.p, f.doc, "r71-inflight-height-M", 2))
		gate := &Controller{doc: f.doc, prepared: f.p, fx: f.fx, playback: f.clock, renderer: &render.Renderer{}, runtime: f.owner}
		if e = gate.acceptWeather(event{weather: first}); !errors.Is(e, render.ErrNotOpen) {
			t.Fatal("在途M没有通过真实Controller门到明确未Open的资源阶段", e)
		}
		cmd := first.item.command
		result, _ := f.apply(t, first)
		if f.fx.weather.system == preflightSystem || f.fx.weather.system.Info().AliveCount != 0 {
			t.Fatal("首次在途M复用了旧空scope或提前出生")
		}
		before := f.fx.weather.system.Info()
		called := false
		_, _, _, e = f.owner.acceptWeatherInput(context.Background(), stale, weatherStamp(f.fx, 9, 9, 1, 0), func([]weather.EmitterRef, []weather.EmitterRef) { called = true })
		stale.closeUnused()
		if e == nil || called || f.fx.weather.system.Info() != before {
			t.Fatal("worker前需求被当当前需求安装", e, called)
		}
		zero := float32(0)
		f.call(t, &WeatherControl{Host: &WeatherHostControl{ManagerGate: true, PresentedGridIDs: []uint32{0}, EmissionQuality: 1, Step: &zero}})
		current := freezeWeather(f.fx, mdx.PRE2ClockStamp{}).Emitter(0)
		if current.Transform()[11] != 257 {
			t.Fatal("首次scope未读当前M视觉根的25/25+256", current.Transform())
		}
		f.call(t, &WeatherControl{Enable: &WeatherEnable{Handle: uint64(result.Handle), Enabled: true}})
		dt := float32(.125)
		f.call(t, &WeatherControl{Host: &WeatherHostControl{ManagerGate: true, PresentedGridIDs: []uint32{0}, EmissionQuality: 1, Step: &dt}})
		liveSystem := f.fx.weather.system
		liveBefore := freezeWeather(f.fx, mdx.PRE2ClockStamp{}).Emitter(0)
		reuse := r71AppAdd(false)
		reuse.Add.NewEmitterSeeds = nil
		reuseWork := f.prepare(t, reuse)
		// 已接纳system只继续当前态；资源窗口中的clean-M不应误拒或重建live。
		publish(r11Maintain(t, f.p, f.doc, "r71-inflight-clean-M", 3))
		if e = gate.acceptWeather(event{weather: reuseWork}); !errors.Is(e, render.ErrNotOpen) {
			t.Fatal("clean-M被Controller旧order门误拒", e)
		}
		got, _ := f.apply(t, reuseWork)
		if got.Handle == result.Handle || len(got.Created) != 0 || f.fx.weather.system.Info().EmitterCount != 1 || f.fx.weather.system.Info().RegionCount != 2 {
			t.Fatal("共享Add错误消耗新seed或丢顺序")
		}
		if f.fx.weather.system != liveSystem || f.fx.weather.system.Info().AliveCount != 1 || !reflect.DeepEqual(freezeWeather(f.fx, mdx.PRE2ClockStamp{}).Emitter(0), liveBefore) {
			t.Fatal("clean-M重建已接纳system或改写原live正文")
		}
		fingerprint, e := weatherFingerprint(cmd)
		if e != nil {
			t.Fatal(e)
		}
		c := &Controller{jobs: map[string]Job{"old": {ID: "old", Weather: &WeatherReceipt{Handle: uint64(result.Handle), Diagnostics: []string{"原诊断"}}, Status: "completed"}, "new": {ID: "new"}}, goals: map[string]frameGoal{}, weatherMemos: map[string]weatherMemo{cmd.ID: {fingerprint, "old"}}}
		if e = c.acceptWeather(event{job: "new", weather: &weatherWork{item: work{command: cmd}, fingerprint: fingerprint}}); e != nil || !c.jobs["new"].Replayed || c.jobs["new"].Weather.Handle != uint64(result.Handle) {
			t.Fatal("同ID重送未取原receipt", e)
		}
		public, _ := c.Job("new")
		public.Weather.Diagnostics[0] = "外部改写"
		if c.jobs["new"].Weather.Diagnostics[0] != "原诊断" {
			t.Fatal("天气Job借出可写正文")
		}
		cmd.Weather.Add.NewEmitterSeeds[0] = 7
		different, e := weatherFingerprint(cmd)
		if e != nil || different == fingerprint {
			t.Fatal("不同seed正文未参与命令冲突")
		}
		if e = c.acceptWeather(event{job: "new", weather: &weatherWork{item: work{command: cmd}, fingerprint: different}}); !errors.Is(e, editdoc.ErrCommandConflict) {
			t.Fatal(e)
		}
	})
	t.Run("host_nil_zero_owner_time_without_models", func(t *testing.T) {
		f := r71AppOpen(t)
		old := r71AppLive(t, f)
		if len(f.p.Scene.Models) != 0 || len(f.fx.objects) != 0 {
			t.Fatal("空模型宿主前置不符")
		}
		f.call(t, &WeatherControl{Host: &WeatherHostControl{ManagerGate: true, PresentedGridIDs: []uint32{0}, EmissionQuality: 1, UseOwnerStep: true}})
		f.clock.paused = true
		f.clock.speed = 0
		if e := f.owner.beginHostRound(context.Background(), time.Unix(400, 250000000)); e != nil {
			t.Fatal(e)
		}
		if f.owner.weatherDelta != .25 || !f.owner.weatherDeltaPresent {
			t.Fatal("owner原秒差误走毫秒或新增时基")
		}
		stamp := mdx.PRE2ClockStamp{SimulationRevision: f.clock.revision, SampleSerial: f.clock.lastSerial}
		summary, e := f.owner.weatherHostRound(context.Background(), f.fx, stamp, true)
		if e != nil || summary.AliveCount != 3 || !summary.UseOwnerStep {
			t.Fatal("天气被模型pause/speed抑制", e, summary)
		}
		frozen := freezeWeather(f.fx, stamp)
		again := freezeWeather(f.fx, stamp)
		if !reflect.DeepEqual(frozen, again) || old.Info().AliveCount != 1 {
			t.Fatal("camera/冻结推进或改写旧帧")
		}
		frame, _, e := f.owner.publishEffects(context.Background(), f.fx, f.clock, r13EffectView(t), time.Unix(400, 250000000))
		if e != nil || frame.Weather == nil || frame.Weather.Info().Stamp.SampleSerial != frame.SampleSerial {
			t.Fatal("空模型天气未进入真实同sample发布", e)
		}
		if e = f.owner.modelFrameResult(context.Background(), f.fx, frame, render.ErrConflict); e != nil {
			t.Fatal(e)
		}
		retry, _, e := f.owner.publishEffects(context.Background(), f.fx, f.clock, r13EffectView(t), time.Unix(400, 250000000))
		if e != nil || retry.SampleSerial <= frame.SampleSerial || retry.Weather.Info().AliveCount != frame.Weather.Info().AliveCount || retry.Weather.Info().Stamp.InputOrder != frame.Weather.Info().Stamp.InputOrder {
			t.Fatal("天气失败重封沿旧sample或重复Host步", e)
		}
		zero := float32(0)
		_, stepped := f.call(t, &WeatherControl{Host: &WeatherHostControl{ManagerGate: true, PresentedGridIDs: []uint32{0}, EmissionQuality: 1, Step: &zero}})
		if !stepped {
			t.Fatal("真正0被当nil")
		}
		before := f.fx.weather.system.Info().AliveCount
		f.call(t, &WeatherControl{Host: &WeatherHostControl{ManagerGate: false, PresentedGridIDs: []uint32{0}, EmissionQuality: 1, UseOwnerStep: true}})
		if _, e = f.owner.weatherHostRound(context.Background(), f.fx, stamp, true); e != nil {
			t.Fatal(e)
		}
		hidden := freezeWeather(f.fx, stamp)
		if hidden.EmitterCount() != 0 || hidden.Info().AliveCount != before {
			t.Fatal("manager gate没有同时藏oldAlive并保运行池")
		}
	})
	t.Run("rng_checkpoint_failure_and_close_scope", func(t *testing.T) {
		f := r71AppOpen(t)
		old := r71AppLive(t, f)
		clone := f.fx.weather.system.Clone()
		defer clone.Close()
		before := f.fx.weather.system.Info()
		bad := f.prepare(t, &WeatherControl{Host: &WeatherHostControl{ManagerGate: true, PresentedGridIDs: []uint32{before.GridCount}, EmissionQuality: 1}})
		_, _, _, e := f.owner.acceptWeatherInput(context.Background(), bad, weatherStamp(f.fx, 99, 99, 1, 0), func([]weather.EmitterRef, []weather.EmitterRef) { t.Fatal("坏资格仍提交") })
		if e == nil || f.fx.weather.system.Info() != before {
			t.Fatal("失败资格改掉已接纳运行根", e)
		}
		dt := float32(.25)
		host := weather.HostInput{ManagerGate: true, Presented: []weather.GridID{0}, EmissionQuality: 1, Step: &dt}
		stamp := weatherStamp(f.fx, 99, 100, 1, 100)
		if _, e = f.fx.weather.system.Host(stamp, host); e != nil {
			t.Fatal(e)
		}
		if _, e = clone.Host(stamp, host); e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(f.fx.weather.system.Freeze(stamp), clone.Freeze(stamp)) {
			t.Fatal("完整checkpoint遗漏两流／free／carry／顺序")
		}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		close(done)
		c := &Controller{ctx: ctx, cancel: cancel, done: done, events: make(chan event), runtime: f.owner, fx: f.fx, doc: f.doc}
		if e = c.Close(); e != nil || c.fx != nil || old.Info().AliveCount != 1 {
			t.Fatal("Doc结束破坏旧冻结正文或保留活scope", e)
		}
	})
	t.Run("height_undo_redo_and_old_particles", func(t *testing.T) {
		f := r71AppOpen(t, true)
		apply := func(change editdoc.ChangeSet) {
			t.Helper()
			delta, e := bridgeDelta(change, f.p, f.fx.revision)
			if e != nil {
				t.Fatal(e)
			}
			if e = f.owner.maintainEffects(context.Background(), f.fx, delta); e != nil {
				t.Fatal(e)
			}
			f.p.Scene.NativePoints = f.fx.native
			f.p.Scene.Revision = f.fx.revision
			f.p.Cliffs.State = f.fx.schedule
			f.p.Scene.Cliffs.State = f.fx.schedule
			f.p.Blight.State = change.Terrain.AfterBlight()
			f.p.Scene.Blight.State = change.Terrain.AfterBlight()
		}
		// 与真实宿主相同，先完成冷M；后续作者Plan只挂起视觉更新，不能代替实际维护。
		apply(r11Maintain(t, f.p, f.doc, "r71-initial-maintenance", 1))
		old := r71AppLive(t, f)
		emitter := old.Emitter(0)
		particle := emitter.Live(0)
		before := emitter.Transform()
		meta := func(id string) editdoc.Meta {
			return editdoc.Meta{CommandID: id, ExpectedRevision: f.doc.State().Revision, TerrainOrder: f.fx.terrainOrder + 1}
		}
		oldPoint, e := f.fx.schedule.Point(20)
		if e != nil {
			t.Fatal(e)
		}
		change, e := f.doc.Apply(meta("r71-height"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{3, 1, 3, 1}, DeltaRaw: 100}}})
		if e != nil {
			t.Fatal(e)
		}
		apply(change)
		deferredPoint, e := f.fx.schedule.Point(20)
		if e != nil {
			t.Fatal(e)
		}
		maintenance := r11Maintain(t, f.p, f.doc, "r71-height-maintenance", 2)
		visualPoint, e := maintenance.Terrain.AfterSurface().Point(20)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("实际视觉点20：冷Z=%g，作者Deferred后Z=%g，M后Z=%g；M净候选格=%v", oldPoint.Position[2], deferredPoint.Position[2], visualPoint.Position[2], maintenance.Terrain.SurfacePatch().ChangedSurfaceCells)
		apply(maintenance)
		// nil只交资格，保旧published；真正0步才经过原745840发布新变换。
		f.call(t, &WeatherControl{Host: &WeatherHostControl{ManagerGate: true, PresentedGridIDs: []uint32{0}, EmissionQuality: 1}})
		held := freezeWeather(f.fx, mdx.PRE2ClockStamp{}).Emitter(0)
		if held.Transform() != before || held.Live(0) != particle {
			t.Fatal("Host nil错误发布变换或推进world粒子")
		}
		zero := float32(0)
		f.call(t, &WeatherControl{Host: &WeatherHostControl{ManagerGate: true, PresentedGridIDs: []uint32{0}, EmissionQuality: 1, Step: &zero}})
		next := freezeWeather(f.fx, mdx.PRE2ClockStamp{})
		now := next.Emitter(0)
		live := now.Live(0)
		if now.Transform()[11] == before[11] || live != particle {
			t.Fatalf("高度没有读AfterSurface或重生旧粒子：published Z %g→%g，旧粒子=%+v，新粒子=%+v", before[11], now.Transform()[11], particle, live)
		}
		change, e = f.doc.Undo(meta("r71-undo"))
		if e != nil {
			t.Fatal(e)
		}
		apply(change)
		apply(r11Maintain(t, f.p, f.doc, "r71-undo-maintenance", 3))
		f.call(t, &WeatherControl{Host: &WeatherHostControl{ManagerGate: true, PresentedGridIDs: []uint32{0}, EmissionQuality: 1}})
		if held = freezeWeather(f.fx, mdx.PRE2ClockStamp{}).Emitter(0); held.Transform() != now.Transform() || held.Live(0) != particle {
			t.Fatal("Undo后Host nil提前发布或推进粒子")
		}
		f.call(t, &WeatherControl{Host: &WeatherHostControl{ManagerGate: true, PresentedGridIDs: []uint32{0}, EmissionQuality: 1, Step: &zero}})
		back := freezeWeather(f.fx, mdx.PRE2ClockStamp{}).Emitter(0)
		if back.Transform()[11] != before[11] || back.Live(0) != particle {
			t.Fatal("Undo没有重基回原视觉高")
		}
		change, e = f.doc.Redo(meta("r71-redo"))
		if e != nil {
			t.Fatal(e)
		}
		apply(change)
		apply(r11Maintain(t, f.p, f.doc, "r71-redo-maintenance", 4))
		if old.Info().AliveCount != 1 || emitter.Transform() != before {
			t.Fatal("编辑／历史改变旧flight冻结正文")
		}
	})
	t.Run("external_cold_replay_without_map_writer", func(t *testing.T) {
		f := r71AppOpen(t)
		old := r71AppLive(t, f)
		original, e := f.doc.ReadOriginalMember("war3map.w3i")
		if e != nil {
			t.Fatal(e)
		}
		saved := filepath.Join(t.TempDir(), "r71-save.w3x")
		receipt, e := f.doc.SaveAs(saved)
		if e != nil {
			t.Fatal(e)
		}
		for _, name := range receipt.WrittenMembers {
			if name == "war3map.w3i" || name == "war3map.w3r" || name == `TerrainArt\Weather.slk` {
				t.Fatal("运行天气进入作者写集", name)
			}
		}
		a, e := mpq.Open(saved)
		if e != nil {
			t.Fatal(e)
		}
		defer a.Close()
		body, e := a.Read("war3map.w3i")
		if e != nil || !bytes.Equal(body, original) {
			t.Fatal("Save改变原天气作者正文", e)
		}
		rules, e := sceneimport.ReadOpenRules(context.Background(), saved, f.p.GameDir, t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		holder := new(sceneimport.PolicyHolder)
		controller := &Controller{opts: Options{Random: f.owner.random, Runtime: f.owner}}
		doc, e := editdoc.Open(saved, controller.authorOpenOptions(t.TempDir(), f.p.GamePaths, &rules, holder))
		if e != nil {
			t.Fatal(e)
		}
		defer doc.Close()
		p, e := sceneimport.Prepare(context.Background(), doc, f.p.GameDir, nil)
		if e != nil {
			t.Fatal(e)
		}
		cold, e := f.owner.installEffects(context.Background(), p, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		defer f.owner.retireEffects(context.Background(), cold)
		if cold.docID == f.fx.docID || cold.weather != nil || p.Weather != nil {
			t.Fatal("冷开隐式恢复运行输入")
		}
		clock := r33AppClock(t, p)
		fresh := &r71AppFixture{owner: f.owner, doc: doc, p: p, fx: cold, clock: clock}
		fresh.call(t, r71AppAdd(true))
		if cold.weather.system.Info().AliveCount != 0 || f.fx.weather.system.Info().AliveCount != 1 || old.Info().AliveCount != 1 {
			t.Fatal("冷显式重放串写暖粒子或伪造出生")
		}
		cold.weather.system.Close()
		cold.weather = nil
	})
}

package app

import (
	"bytes"
	"context"
	"reflect"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/w3c"
	"terrainstudiokaijuv3/internal/war3/weather"
)

// 真实worker、作者Native与逻辑天气的CPU桥接；新帧呈现由根的实际地图验收。
func r93HostQueue(t *testing.T, p *sceneimport.Prepared, doc *editdoc.Document, runtime *ProcessRuntime, fx *effectDocument, clock *playbackClock) (*Controller, func(Command) (event, int)) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	c := &Controller{ctx: ctx, cancel: cancel, doc: doc, prepared: p, runtime: runtime, fx: fx, playback: clock, scene: 93, camera: FitCamera(p.Terrain), mirrorRevision: p.Scene.Revision, generation: 1, queue: make(chan work, 8), events: make(chan event, 8), done: make(chan struct{}), jobs: map[string]Job{}, goals: map[string]frameGoal{}}
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	go c.worker()
	t.Cleanup(func() { cancel(); <-c.done })
	return c, func(cmd Command) (event, int) {
		t.Helper()
		cmd.DocID, cmd.ExpectedRevision = doc.State().DocID, doc.State().Revision
		queued, err := c.Submit(cmd)
		if err != nil {
			t.Fatal(err)
		}
		var e event
		select {
		case e = <-c.events:
		case <-time.After(5 * time.Second):
			t.Fatal("静态作者事件未到owner")
		}
		if e.err != nil || e.delta == nil || e.delta.MetadataChanges == 0 || deltaSize(*e.delta) == 0 || !terrainNeedsRender(*e.delta) || cloneDelta(*e.delta).MetadataChanges != e.delta.MetadataChanges {
			t.Fatal("静态作者未沿完整delta发布", e.err, e.delta)
		}
		beforeCamera, beforeScene, beforeTime := c.camera, c.scene, clock.timelineUS
		ground := bytes.Clone(p.GroundBytes)
		if e.delta.Native == nil || e.delta.Native.Validate(p.Scene.NativePoints) != nil {
			t.Fatal("静态作者未经过真实Native发布强门")
		}
		delta, err := bridgeDelta(*e.delta, p, c.mirrorRevision)
		if err != nil {
			t.Fatal(err)
		}
		var plan terrainSurfacePlan
		if e.delta.Terrain != nil {
			plan, err = planTerrainDelta(surface, p, delta)
			if err != nil {
				t.Fatal(err)
			}
		}
		if err = runtime.maintainEffects(ctx, fx, delta); err != nil {
			t.Fatal(err)
		}
		if err = clock.apply(delta); err != nil {
			t.Fatal(err)
		}
		retired := 0
		if w := e.mapWeather; w != nil && w.refresh {
			changed, summary, err := runtime.applyMapWeather(ctx, fx, w, weatherStamp(fx, clock.revision+1, clock.lastSerial+1, 1, 0), func(_ []weather.EmitterRef, old []weather.EmitterRef) { retired += len(old) })
			if err != nil || !changed {
				t.Fatal("已开启区域天气未刷新", err)
			}
			clock.revision++
			p.Weather, c.weather = mapWeatherCatalog(fx), summary
		}
		if e.delta.Terrain != nil {
			if err = publishWaterMirror(p, clock, e.delta.Terrain); err != nil {
				t.Fatal(err)
			}
			publishTerrainMirror(p, plan, e.delta.Terrain.AfterSurface())
			p.Scene.Blight.State = e.delta.Terrain.AfterBlight()
			p.Blight.State = p.Scene.Blight.State
		}
		updatePreparedMirror(p, *e.delta)
		if e.mapWeather != nil {
			p.MapWeather = e.mapWeather.prepared.MapWeather
		}
		p.Scene.Revision = e.delta.Revision
		c.mu.Lock()
		c.mirrorRevision = e.delta.Revision
		c.renderAppliedLocked(*e.delta)
		c.mu.Unlock()
		if e.reply != nil {
			e.reply <- nil
		}
		job, _ := c.Job(queued.ID)
		if job.Status != "author_committed" || job.Receipt != nil || !job.CompletedUTC.IsZero() || job.Delta == nil || job.Delta.MetadataChanges != e.delta.MetadataChanges || c.mirrorRevision != doc.State().Revision || c.scene != beforeScene || c.camera != beforeCamera || clock.timelineUS != beforeTime || !bytes.Equal(ground, p.GroundBytes) || len(delta.Upsert)+len(delta.Remove)+len(delta.Updated)+len(delta.Terrain)+len(delta.Dirty) != 0 {
			t.Fatal("静态编辑重建场景、改变视口/地形/时钟或伪造完成帧", job, delta)
		}
		return e, retired
	}
}

func TestStaticMapHostBridge(t *testing.T) {
	t.Run("typed冻结与镜头不跳视口", func(t *testing.T) {
		p, doc := r9AppPrepared(t, 1, false, func(files, _ map[string][]byte) {
			table := bytes.Replace(files[`doodads\doodads.slk`], []byte("C;X4;K\"pathTex\"\n"), []byte("C;X4;K\"pathTex\"\nC;X5;K\"shadow\"\n"), 1)
			table = bytes.Replace(table, []byte("C;X4;K\"path.blp\"\n"), []byte("C;X4;K\"_\"\n"), 1)
			files[`doodads\doodads.slk`] = append(table, []byte("C;X5;Y2;K0\n")...)
			file, err := doo.Parse(files["war3map.doo"])
			if err != nil {
				t.Fatal(err)
			}
			file.Entries = []doo.Entry{{TypeID: [4]byte{'S', '0', '0', '0'}, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 1}}
			files["war3map.doo"], err = file.Build()
			if err != nil {
				t.Fatal(err)
			}
		})
		runtime, _ := r36HostOwner(t)
		p, doc = r16BootstrapAuthorDocument(t, runtime, p, doc)
		fx, err := runtime.installEffects(context.Background(), p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = runtime.retireEffects(context.Background(), fx) })
		clock := r13EffectClock(t, p)
		c, apply := r93HostQueue(t, p, doc, runtime, fx, clock)
		anchor, exists := clock.objects[render.ObjectID{Slot: 0, Generation: 1}]
		if !exists {
			t.Fatal("合法普通对象夹具未建立播放锚点")
		}
		camera := w3c.Camera{Target: [2]float32{128, 256}, ZOffset: 32, Rotation: 45, AngleOfAttack: 304, Distance: 1650, Roll: 0, FOV: 70, FarZ: 5000, NearZ: 16, Name: "保存镜头"}
		apply(Command{ID: "r93-camera", Action: "camera.edit", MapCamera: &editdoc.MapCameraEdit{Add: []w3c.Camera{camera}}})
		page, err := c.ReadCameras(doc.State().DocID, doc.State().Revision, 0, 8)
		if err != nil || page.Total != 1 || page.Items[0].Camera != camera || clock.objects[render.ObjectID{Slot: 0, Generation: 1}] != anchor {
			t.Fatal("地图镜头读面或现对象锚点改变", page, err)
		}
		rect, name, effect, ambient, color := [4]float32{1, 2, 3, 4}, "区域", [4]byte{'R', 'A', '7', '1'}, "环境音", [4]byte{1, 2, 3, 4}
		target, distance := [2]float32{5, 6}, float32(1024)
		region := Command{Action: "region.edit", Region: &editdoc.RegionEdit{Add: []editdoc.RegionSpec{{ColorBGRA: &color}}, Update: []editdoc.RegionUpdate{{Rect: &rect, Name: &name, WeatherID: &effect, AmbientSound: &ambient, ColorBGRA: &color}}, Remove: []editdoc.Handle{{Slot: 1, Generation: 1}}}}
		mapCamera := Command{Action: "camera.edit", MapCamera: &editdoc.MapCameraEdit{Add: []w3c.Camera{camera}, Update: []editdoc.MapCameraUpdate{{Target: &target, Distance: &distance, Name: &name}}, Remove: []editdoc.Handle{{Slot: 2, Generation: 1}}}}
		if err = cloneStaticMapCommand(&region); err != nil {
			t.Fatal(err)
		}
		if err = cloneStaticMapCommand(&mapCamera); err != nil {
			t.Fatal(err)
		}
		rect[0], target[0], distance, name, effect[0], ambient, color[0] = 99, 99, 99, "改变", 99, "改变", 99
		if region.Region.Update[0].Rect[0] != 1 || *region.Region.Update[0].Name != "区域" || region.Region.Update[0].WeatherID[0] != 'R' || *region.Region.Update[0].AmbientSound != "环境音" || region.Region.Add[0].ColorBGRA[0] != 1 || region.Region.Update[0].ColorBGRA[0] != 1 || mapCamera.MapCamera.Update[0].Target[0] != 5 || *mapCamera.MapCamera.Update[0].Distance != 1024 || *mapCamera.MapCamera.Update[0].Name != "区域" {
			t.Fatal("静态typed正文借用调用方指针")
		}
		if cloneStaticMapCommand(&Command{Action: "region.edit", Region: &editdoc.RegionEdit{}, MapCamera: &editdoc.MapCameraEdit{}}) == nil {
			t.Fatal("混合typed正文未拒绝")
		}
	})
	t.Run("区域天气刷新保原开关快照", func(t *testing.T) {
		f := r71AppOpen(t)
		f.call(t, r71AppAdd(true))
		host := cloneWeatherHost(f.fx.weather.host)
		c, apply := r93HostQueue(t, f.p, f.doc, f.owner, f.fx, f.clock)
		rect := [4]float32{-1000, -1000, -600, -600}
		apply(Command{ID: "r93-region", Action: "region.edit", Region: &editdoc.RegionEdit{Add: []editdoc.RegionSpec{{Rect: rect, Name: "天气区域", WeatherID: [4]byte{'S', 'N', '7', '1'}}}}})
		if len(f.p.MapWeather) != 1 || weatherSummary(f.fx).RegionCount != 1 || weatherSummary(f.fx).MapWeatherShown {
			t.Fatal("关闭预览时区域目录未同步或自动播放")
		}
		toggle := func(show bool) {
			t.Helper()
			w, err := c.prepareMapWeather(work{ctx: context.Background(), command: Command{TerrainView: &TerrainViewControl{ShowMapWeather: &show}}})
			if err != nil {
				t.Fatal(err)
			}
			changed, _, err := f.owner.applyMapWeather(context.Background(), f.fx, w, weatherStamp(f.fx, f.clock.revision+1, f.clock.lastSerial+1, 1, 0), func([]weather.EmitterRef, []weather.EmitterRef) {})
			if err != nil || !changed {
				t.Fatal("地图天气开关未接纳", err)
			}
			f.clock.revision++
			f.p.Weather = mapWeatherCatalog(f.fx)
		}
		toggle(true)
		saved := f.fx.weather.mapSaved
		page, err := c.ReadRegions(f.doc.State().DocID, f.doc.State().Revision, 0, 8)
		if err != nil || page.Total != 1 {
			t.Fatal(page, err)
		}
		rect = [4]float32{-800, -800, -400, -400}
		e, retired := apply(Command{ID: "r93-region-move", Action: "region.edit", Region: &editdoc.RegionEdit{Update: []editdoc.RegionUpdate{{Handle: page.Items[0].Handle, Rect: &rect}}}})
		if e.mapWeather == nil || !e.mapWeather.refresh || retired == 0 || f.fx.weather.mapSaved != saved || !reflect.DeepEqual(saved.host, host) || weatherSummary(f.fx).RegionCount != 2 || f.p.MapWeather[0].Rect != rect {
			t.Fatal("区域刷新误Noop、覆盖原宿主快照或丢显式天气")
		}
		fresh, err := sceneimport.PrepareRecovery(context.Background(), f.doc, f.p)
		if err != nil || len(fresh.MapWeather) != 1 || fresh.MapWeather[0].Rect != rect {
			t.Fatal("暖恢复回退到原W3R区域", err)
		}
		regions, err := f.doc.ReadRegionTable(f.doc.State().DocID, f.doc.State().Revision)
		if err != nil {
			t.Fatal(err)
		}
		global := sceneimport.MapWeather{Rect: [4]float32{-1024, -1024, 1024, 1024}, Effect: [4]byte{'R', 'A', '7', '1'}, Region: -1}
		entries := sceneimport.MapWeatherForRegions([]sceneimport.MapWeather{global, {Region: 9}}, regions)
		if len(entries) != 2 || entries[0] != global || entries[1].Region != 0 || entries[1].Rect != rect {
			t.Fatal("当前区域目录改写W3I全图项或作者序", entries)
		}
		_, retired = apply(Command{ID: "r93-region-remove", Action: "region.edit", Region: &editdoc.RegionEdit{Remove: []editdoc.Handle{page.Items[0].Handle}}})
		if retired == 0 || len(f.p.MapWeather) != 0 || len(f.fx.weather.mapHandles) != 0 || f.fx.weather.mapSaved != saved || !weatherSummary(f.fx).MapWeatherShown || weatherSummary(f.fx).RegionCount != 1 {
			t.Fatal("空区域目录未退地图天气或误关预览/显式天气")
		}
		apply(Command{ID: "r93-region-undo", Action: "undo"})
		if len(f.p.MapWeather) != 1 || f.fx.weather.mapSaved != saved || weatherSummary(f.fx).RegionCount != 2 {
			t.Fatal("Undo未沿metadata mask恢复区域天气")
		}
		apply(Command{ID: "r93-region-redo", Action: "redo"})
		if len(f.p.MapWeather) != 0 || f.fx.weather.mapSaved != saved || weatherSummary(f.fx).RegionCount != 1 {
			t.Fatal("Redo未沿metadata mask移除区域天气")
		}
		toggle(false)
		if f.fx.weather == nil || f.fx.weather.mapSaved != nil || weatherSummary(f.fx).RegionCount != 1 || !reflect.DeepEqual(f.fx.weather.host, host) {
			t.Fatal("刷新后关闭没有恢复原宿主输入")
		}
	})
}

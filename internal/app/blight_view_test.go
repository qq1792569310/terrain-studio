package app

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func TestR7TerrainViewEnvironmentRevisionAndNoop(t *testing.T) {
	show := false
	cmd := Command{Action: "terrain.view", TerrainView: &TerrainViewControl{ExpectedEnvironmentRevision: 7, ShowBlight: &show}}
	if e := cloneTerrainViewCommand(&cmd); e != nil {
		t.Fatal(e)
	}
	show = true
	if *cmd.TerrainView.ShowBlight {
		t.Fatal("调用方修改了排队bool")
	}
	old := render.EnvironmentState{Revision: 7, ShowBlight: true, Terrain: render.LightingState{Directional: []render.DirectionalLight{{Direction: [3]float32{0, 0, 1}}}}}
	next, changed, e := planTerrainView(old, *cmd.TerrainView)
	if e != nil || !changed || next.Revision != 8 || next.ShowBlight || old.Revision != 7 || !old.ShowBlight {
		t.Fatal(next, changed, e)
	}
	next.Terrain.Directional[0].Direction[2] = 9
	if old.Terrain.Directional[0].Direction[2] != 1 {
		t.Fatal("视觉克隆共享可变灯数组")
	}
	no := false
	again, changed, e := planTerrainView(next, TerrainViewControl{ExpectedEnvironmentRevision: 8, ShowBlight: &no})
	if e != nil || changed || !reflect.DeepEqual(again, next) {
		t.Fatal("Noop耗代或改参数", e)
	}
	if _, _, e = planTerrainView(old, TerrainViewControl{ExpectedEnvironmentRevision: 6, ShowBlight: &no}); !errors.Is(e, editdoc.ErrRevisionConflict) {
		t.Fatal("过期环境CAS通过", e)
	}
	old.Revision = math.MaxUint64
	if _, _, e = planTerrainView(old, TerrainViewControl{ExpectedEnvironmentRevision: math.MaxUint64, ShowBlight: &no}); e == nil {
		t.Fatal("饱和环境版本部分提交")
	}
	for _, mutate := range []func(*Command){func(c *Command) { c.TerrainView = nil }, func(c *Command) { c.TerrainView.ShowBlight = nil }, func(c *Command) { c.TerrainView.ExpectedEnvironmentRevision = 0 }, func(c *Command) { c.Playback = &PlaybackControl{} }, func(c *Command) { c.Path = "x" }, func(c *Command) { c.GameDir = "x" }, func(c *Command) { c.BrushEnd = &editdoc.BrushEnd{} }, func(c *Command) { c.Edit.Height = []editdoc.HeightEdit{{}} }} {
		v := false
		c := Command{Action: "terrain.view", TerrainView: &TerrainViewControl{ExpectedEnvironmentRevision: 1, ShowBlight: &v}}
		mutate(&c)
		if cloneTerrainViewCommand(&c) == nil {
			t.Fatal("混合或无typed正文被接纳", c)
		}
	}
	if cloneTerrainViewCommand(&Command{Action: "edit", TerrainView: cmd.TerrainView}) == nil {
		t.Fatal("其它action携带显示正文")
	}
}

// 纯CPU身份合同的构造票据不表示实际GPU、读回或呈现已经执行。
func TestR7TerrainViewCompletedFrameAndRestore(t *testing.T) {
	now := time.Unix(1, 0)
	view := TerrainViewSnapshot{EnvironmentRevision: 8, ShowBlight: false}
	receipt := render.Receipt{Identity: render.FrameIdentity{DocID: "doc", Scene: 2, Token: 6, Revision: 4, View: 1, ViewEpoch: 1, CameraRevision: 3, EnvironmentRevision: 8, SimulationRevision: 9, SampleSerial: 10}, Submission: 6, DeviceEpoch: 1, FlightCount: 3, FlightSlot: 1, CompletedUTC: now, PresentedUTC: now}
	receipt.BlightSampleHash = render.AssetKey{3}
	status := render.Status{DocID: "doc", Scene: 2, AppliedRevision: 4, DesiredSimulationRevision: 9, EnvironmentRevision: 8, LastPresented: &receipt}
	status.View.Revision = 3
	if !terrainViewPresented(view, status) {
		t.Fatal("完整同身份双门未识别")
	}
	for _, change := range []func(*render.Receipt){func(r *render.Receipt) { r.Identity.EnvironmentRevision = 7 }, func(r *render.Receipt) { r.Identity.DocID = "other" }, func(r *render.Receipt) { r.PresentedUTC = time.Time{} }, func(r *render.Receipt) { r.CompletedUTC = time.Time{} }, func(r *render.Receipt) { r.Submission = 0 }, func(r *render.Receipt) { r.Identity.SampleSerial = 0 }} {
		bad := receipt
		change(&bad)
		s := status
		s.LastPresented = &bad
		if terrainViewPresented(view, s) {
			t.Fatal("旧/未完成票据冒显示成功", bad)
		}
	}
	zeroHash := receipt
	zeroHash.BlightSampleHash = render.AssetKey{}
	status.LastPresented = &zeroHash
	if terrainViewPresented(view, status) {
		t.Fatal("未准备荒芜零hash冒显示完成")
	}
	status.LastPresented = &receipt
	previous := &sceneimport.Prepared{Blight: &sceneimport.PreparedBlight{CatalogHash: render.AssetKey{1}}, Scene: render.InitialScene{DocID: "doc", Environment: render.EnvironmentState{Revision: 8, ShowBlight: false}}}
	fresh := &sceneimport.Prepared{Blight: &sceneimport.PreparedBlight{CatalogHash: render.AssetKey{1}}, Scene: render.InitialScene{DocID: "doc", Environment: render.EnvironmentState{Revision: 1, ShowBlight: true}}}
	if e := restoreTerrainView(previous, fresh); e != nil || fresh.Scene.Environment.Revision != 8 || fresh.Scene.Environment.ShowBlight {
		t.Fatal("同Doc恢复丢视觉状态", e)
	}
	fresh.Blight.CatalogHash[0]++
	if restoreTerrainView(previous, fresh) == nil {
		t.Fatal("错误目录恢复视觉状态")
	}
	t.Run("只读来源摘要", func(t *testing.T) {
		m := sceneimport.BlightManifest{Outcome: render.BlightOrdinary, NativeObjectPresent: true, Requested: "x", Selected: "x.tga", OriginalWidth: 8, OriginalHeight: 4, Extended: true, Binding: render.BlightTextureBinding{NativeSamplerFlags: 14}, Attempts: []sceneimport.BlightTextureAttempt{{Candidate: "x.tga", Stage: sceneimport.BlightConstructorSelected, Source: sceneimport.ResourceSource{Path: "x.tga", Source: "map", SHA256: "actual", Bytes: 146}}}}
		p := &sceneimport.Prepared{Blight: &sceneimport.PreparedBlight{CatalogHash: render.AssetKey{9}, Manifest: m}, Scene: render.InitialScene{DocID: "doc", Blight: &render.BlightSource{}}}
		s := blightResourceSnapshot(p, "doc", false)
		if s == nil || s.Source.SHA256 != "actual" || s.Selected != "x.tga" || !s.Extended || s.NativeSamplerFlags != 14 || s.DocID != "doc" {
			t.Fatal("摘要借用了预期/错误来源", s)
		}
		s.Source.SHA256 = "mutated"
		s.Profile.FragmentShaderSHA[0]++
		if p.Blight.Manifest.Attempts[0].Source.SHA256 != "actual" || p.Blight.Manifest.Profile.FragmentShaderSHA[0] != 0 {
			t.Fatal("摘要暴露可变来源")
		}
		if blightResourceSnapshot(p, "other", false) != nil || blightResourceSnapshot(p, "doc", true) != nil || blightResourceSnapshot(nil, "doc", false) != nil {
			t.Fatal("错Doc或恢复中旧prepared拼新身份")
		}
		p.Blight.Manifest.Outcome = render.BlightNativeNullFallback
		p.Blight.Manifest.NativeObjectPresent = false
		if got := blightResourceSnapshot(p, "doc", false); got.Source != (sceneimport.ResourceSource{}) || got.NativeObjectPresent {
			t.Fatal("stock伪装原始资源来源", got)
		}
	})
}

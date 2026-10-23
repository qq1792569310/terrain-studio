package app

import (
	"bytes"
	"reflect"
	"testing"
	"time"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func r5AttachWater(t *testing.T, p *sceneimport.Prepared) {
	t.Helper()
	source := r5AppWaterSource(t)
	p.Water = &sceneimport.PreparedWater{Source: *source}
	p.Scene.Water = &p.Water.Source
	for n := 0; n < 4; n++ {
		p.Scene.Textures = append(p.Scene.Textures, render.TextureAsset{Key: render.AssetKey{byte(80 + n)}, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{byte(16 + n), 64, 192, 128}}}, Sampling: render.SamplingNativeWater, NativeSamplerFlags: 14, RepeatU: true, RepeatV: true})
	}
}

func TestR5ControllerWaterRecoveryKeepsAcceptedPhaseAndWholeAuthorTail(t *testing.T) {
	previous := r2RecoveryPrepared()
	r5AttachWater(t, previous)
	clock, model, shadow, err := prepareColdModelState(previous)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Unix(900, 0)
	if err = clock.advance(start, false); err != nil {
		t.Fatal(err)
	}
	if err = clock.advance(start.Add(time.Second), false); err != nil {
		t.Fatal(err)
	}
	clock.water.markPrepared(8)
	clock.lastSerial = 8
	if err = clock.advance(start.Add(1500*time.Millisecond), false); err != nil {
		t.Fatal(err)
	}
	clock.paused = true
	clock.speed = 2
	old := previous.Placements[editdoc.Handle{Slot: 1, Generation: 1}]
	delta := editdoc.ChangeSet{DocID: "doc", BaseRevision: 1, Revision: 2, Removed: []editdoc.Placement{old}, PlacementEvents: []editdoc.PlacementEvent{{Kind: editdoc.PlacementEventRemove, Handle: old.Handle}}}
	tail := []renderTailEntry{{job: "failed-author", delta: &delta}}
	fresh := r2RecoveredAuthor(previous, delta)
	if err = prepareRenderRecovery(previous, fresh, 1, shadow, tail); err != nil {
		t.Fatal(err)
	}
	original := clock.clone()
	phase := clock.water.states[0]
	coldPhase := previous.Scene.Water.Phase.Types[0]
	for attempt := 0; attempt < 2; attempt++ {
		recovered, e := prepareModelRecovery(clock, model, fresh, 1)
		if e != nil {
			t.Fatal(e)
		}
		if recovered.water == clock.water || len(recovered.objects) != 7 || !recovered.paused || recovered.speed != 2 || recovered.timelineUS != clock.timelineUS {
			t.Fatal("恢复重建了时钟或丢作者尾部")
		}
		r5WaterEqual(t, recovered.water.states[0], phase)
		r5WaterEqual(t, fresh.Scene.Water.Phase.Types[0], phase)
		if recovered.water.first || recovered.water.readySerial != 0 || len(recovered.water.prepared) != 0 || recovered.water.previousMS != clock.water.previousMS || recovered.water.anchor != clock.water.anchor {
			t.Fatal("恢复没有保时基/首次标志或误用旧prepared票据")
		}
		if !reflect.DeepEqual(clock, original) || previous.Scene.Water.Phase.Types[0] != coldPhase || previous.Scene.Water == fresh.Scene.Water || len(fresh.Scene.PendingShadowChanges) != 1 || model.Info().Revision != 1 || shadow.Revision != 1 {
			t.Fatal("失败重试消耗了原clock/base/tail")
		}
		// 后续GPU登记失败可以再试同一来源，不能将暖相位拿去调用冷构造。
		recovered.water.states[0].TextureTime = 99
		r5WaterEqual(t, clock.water.states[0], phase)
	}
	if _, err = newWaterClock(fresh.Scene.Water); err == nil {
		t.Fatal("暖恢复源被当新Doc重新构造")
	}
	newDoc := r2RecoveryPrepared()
	r5AttachWater(t, newDoc)
	cold, _, _, err := prepareColdModelState(newDoc)
	if err != nil {
		t.Fatal(err)
	}
	if !cold.water.first || cold.water.states[0].UpdateSerial != 0 || cold.water.states[0].TextureTime != 0 || cold.water.states[0].TextureIndex != 0 {
		t.Fatal("真正新Doc沿用了暖phase")
	}
}

func TestR5ControllerWaterRecoveryRejectsChangedCatalogAndRejectedStep(t *testing.T) {
	source := r5AppWaterSource(t)
	clock, err := newWaterClock(source)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Unix(1000, 0)
	if _, err = clock.advance(start, false); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name   string
		mutate func(*sceneimport.Prepared)
	}{
		{"missing", func(p *sceneimport.Prepared) { p.Scene.Water = nil }},
		{"changed-definition", func(p *sceneimport.Prepared) { p.Scene.Water.Definitions[0].Motion.Rate[0]++ }},
		{"changed-profile", func(p *sceneimport.Prepared) {
			p.Scene.Water.Definitions[0].Frames[1].Profile = render.WaterSlotNullFallbackV2
		}},
		{"changed-ground", func(p *sceneimport.Prepared) { p.Scene.Water.GroundRules.MaxHeight++ }},
		{"active-deformation", func(p *sceneimport.Prepared) { p.Scene.Water.Deformation = render.WaterDeformationUnsupportedActive }},
	} {
		t.Run(test.name, func(t *testing.T) {
			fresh := &sceneimport.Prepared{Scene: render.InitialScene{Water: r5AppWaterSource(t)}}
			test.mutate(fresh)
			before := clock.clone()
			if err := prepareWaterRecovery(clock, fresh); err == nil {
				t.Fatal("恢复偷偷替换了目录或运行形变资格")
			}
			if !reflect.DeepEqual(clock, before) {
				t.Fatal("拒绝后仍修改旧clock")
			}
		})
	}
	if err = prepareWaterRecovery(nil, &sceneimport.Prepared{Scene: render.InitialScene{Water: r5AppWaterSource(t)}}); err == nil {
		t.Fatal("无水同Doc凭恢复偷偷新增类型")
	}
	if err = prepareWaterRecovery(nil, &sceneimport.Prepared{}); err != nil {
		t.Fatal(err)
	}
	clock.states[0].Direction[0] = 0
	if _, err = clock.advance(start.Add(time.Second), false); err == nil {
		t.Fatal("无效step没有失败")
	}
	fresh := &sceneimport.Prepared{Scene: render.InitialScene{Water: r5AppWaterSource(t)}}
	before := clock.clone()
	ptr := fresh.Scene.Water
	if err = prepareWaterRecovery(clock, fresh); err == nil || fresh.Scene.Water != ptr || !reflect.DeepEqual(clock, before) {
		t.Fatal("恢复丢弃了未接纳step或部分发布", err)
	}
}

func TestR5ControllerWaterInitialGPUFailureKeepsRealColdBase(t *testing.T) {
	p := r2RecoveryPrepared()
	r5AttachWater(t, p)
	clock, model, shadow, err := prepareColdModelState(p)
	if err != nil {
		t.Fatal(err)
	}
	if clock.water == nil || !clock.water.first || model.Info().Revision != shadow.Revision {
		t.Fatal("真实冷base缺水或作者checkpoint不同代")
	}
	ground := bytes.Clone(p.GroundBytes)
	placements := make(map[editdoc.Handle]editdoc.Placement, len(p.Placements))
	for id, v := range p.Placements {
		placements[id] = v
	}
	doc := &editdoc.Document{}
	c := &Controller{brush: BrushSettings{Size: 3, Shape: editdoc.BrushSquare}}
	if !c.preserveInitialRenderBase(event{doc: doc, prepared: p, modelClock: clock, modelRecovery: model}, shadow, Camera{Revision: 9}) || c.playback != clock || c.doc != doc || !c.renderBlocked {
		t.Fatal("首次GPU失败丢水冷base")
	}
	if state := c.playback.water.snapshot(); !state.Present || state.Types[0].Accepted.UpdateSerial != 0 {
		t.Fatal("失败被冒成水首次update")
	}
	other := r2RecoveryPrepared()
	r5AttachWater(t, other)
	if c.preserveInitialRenderBase(event{doc: &editdoc.Document{}, prepared: other, modelClock: clock, modelRecovery: model}, shadow, Camera{}) || c.prepared != p {
		t.Fatal("失败候选覆盖已有Document")
	}
	if !bytes.Equal(p.GroundBytes, ground) || !reflect.DeepEqual(p.Placements, placements) || len(p.Scene.PendingShadowChanges) != 0 {
		t.Fatal("动画冷base改作者/待保存正文")
	}
	// 严格冷phase门在创建任一GPU对象前完成，不能借失败回退接受暖来源。
	bad := r2RecoveryPrepared()
	r5AttachWater(t, bad)
	bad.Scene.Water.Phase.Types[0].UpdateSerial = 1
	w, m, s, err := prepareColdModelState(bad)
	if err == nil || w != nil || m != nil || s != nil {
		t.Fatal("不合法冷水来源未整笔拒绝", err)
	}
}

package app

import (
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/water"
)

// R85：war3mapUnits.doo里HP明确为0的单位复用R82死亡外观锁定：停在Death末帧，
// 不随时间推进、不接受逐对象seek，局部地高派生只改World不重锚；HP0不留R78影子／ubersplat保持。
// 夹具沿R75 r75AppFixture：ordinal1为hfoo HP0，模型序列Stand／Stand Alternate／NonLooping Death{5000,6000}。
func TestR85PreplacedDeadUnitLockedAtDeathEnd(t *testing.T) {
	p, doc, _ := r75AppFixture(t)
	clock, _, _, err := prepareColdModelState(p)
	if err != nil {
		t.Fatal(err)
	}
	alive, dead := p.UnitItemObjects[0], p.UnitItemObjects[1]
	if !p.UnitItems.Entries[1].HasDeath || !dead.DeathAppearance || alive.DeathAppearance {
		t.Fatal("HP0单位未带死亡外观标记，或活单位误带", p.UnitItems.Entries[1].HasDeath, dead.DeathAppearance, alive.DeathAppearance)
	}
	a := clock.objects[dead.ID]
	sequence, err := sequenceByID(clock.assets[a.asset], a.sequence)
	if err != nil || !a.hold || sequence.Name != "Death" || a.frame != 6000 {
		t.Fatal("HP0单位没有锁在Death末帧", a, sequence, err)
	}
	if clock.objects[alive.ID].hold {
		t.Fatal("活单位被锁定")
	}
	clock.timelineUS, clock.speed = 4_321_000, 2
	got, err := frozenModelTimes{clock, clock.timelineMS(), clock.globalMS()}.ResolveClassicTime(dead.ID, dead.Asset)
	if err != nil || got.Sequence != a.sequence || got.FrameMS != 6000 || got.GlobalElapsedMS != 4321 {
		t.Fatal("HP0单位随时间推进或冻结了global", got, err)
	}
	clock.timelineUS, clock.speed = 0, 1
	for _, image := range p.UnitItems.GroundImages {
		if image.Ordinal == 1 {
			t.Fatal("HP0单位留下影子／ubersplat", image)
		}
	}

	// 逐对象seek：锁定单位在Death区间内也拒绝；活单位（Stand Alternate 3000..4000）照常接纳，证明拒绝来自锁定。
	seek := func(o render.Object, frame int32) error {
		_, err := planPlayback(clock, PlaybackControl{ExpectedSimulationRevision: clock.revision, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: o.ID.Slot, Generation: o.ID.Generation}, Asset: o.Asset, FrameMS: &frame}}})
		return err
	}
	if seek(dead, 5500) == nil {
		t.Fatal("锁定单位接受了逐对象seek")
	}
	if err = seek(alive, 3500); err != nil {
		t.Fatal("活单位逐对象seek被拒", err)
	}

	// 抬高HP0单位所在角点(12,12)：World随地高改变，锚点保持锁定。
	_, surface, err := prepareColdCliffState(p)
	if err != nil {
		t.Fatal(err)
	}
	r75PublishCPU(t, p, surface, clock, r11Maintain(t, p, doc, "r85-initial-M", 1))
	locked := clock.objects[dead.ID]
	change, err := doc.Apply(editdoc.Meta{CommandID: "r85-height", ExpectedRevision: doc.State().Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{12, 12, 12, 12}, DeltaRaw: 64}}})
	if err != nil {
		t.Fatal(err)
	}
	r75PublishCPU(t, p, surface, clock, change)
	r75PublishCPU(t, p, surface, clock, r11Maintain(t, p, doc, "r85-height-M", 2))
	if p.UnitItemObjects[1].World[13] == dead.World[13] || !p.UnitItemObjects[1].DeathAppearance {
		t.Fatal("HP0单位地高派生缺失或丢失死亡外观", p.UnitItemObjects[1].World[13], dead.World[13])
	}
	if clock.objects[dead.ID] != locked {
		t.Fatal("地高派生重锚了锁定单位", clock.objects[dead.ID], locked)
	}
}

// HP0但模型没有Death类序列：不锁定，沿R75保可见默认动作并给具名限制，不让冷建失败。
// 手建最小目录只用公开UnitItemCatalog字段与本包playbackClock.assets／objects（同R82测试），对象经公开UnitItemObjectFor生成。
func TestR85DeadUnitWithoutDeathKeepsDefault(t *testing.T) {
	key := playbackAsset{render.AssetKey{85}, render.LogicalSourceKey{85}}
	id := render.ObjectID{Slot: 7, Generation: 1}
	p := &sceneimport.Prepared{UnitItems: &sceneimport.UnitItemCatalog{File: &units.File{Placements: []units.Placement{{TypeID: [4]byte{'h', 'f', 'o', 'o'}, Scale: [3]float32{1, 1, 1}, HitPoints: 0}}}, Handles: []editdoc.Handle{{Slot: id.Slot, Generation: id.Generation}}, Entries: []sceneimport.UnitItemEntry{{Kind: sceneimport.UnitItemUnit, Ready: true, Asset: key.key, ModelSourceKey: key.source, DefinitionScale: 1}}}}
	object, _, err := sceneimport.UnitItemObjectFor(p, 0, nil, water.GroundView{})
	if err != nil || object.ID != id || object.DeathAppearance {
		t.Fatal("无Death模型的HP0单位误带死亡外观", object, err)
	}
	p.UnitItemObjects = []render.Object{object}
	clock := &playbackClock{docID: "r85", revision: 1, speed: 1, assets: map[playbackAsset]playbackDefinition{key: {sequences: []mdx.ClassicSequenceInfo{{Index: 0, Name: "Stand", Start: 0, End: 1000, Compiled: true}}}}, objects: map[render.ObjectID]playbackAnchor{}}
	if err := clock.add(object); err != nil {
		t.Fatal(err)
	}
	if err := seedUnitItemPlayback(clock, p); err != nil {
		t.Fatal(err)
	}
	if a := clock.objects[id]; a.hold || a.sequence != 0 || a.frame != 0 {
		t.Fatal("无Death模型的HP0单位被锁定或改选", a)
	}
	if len(p.Scene.Unsupported) != 1 || p.Scene.Unsupported[0].Feature != "单位动作兼容政策" {
		t.Fatal("缺少无Death的具名限制", p.Scene.Unsupported)
	}
}

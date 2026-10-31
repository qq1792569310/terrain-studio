package app

import (
	"context"
	"crypto/sha256"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// R82独立源：沿R16混合GEOS＋PRE2＋RIBB源，改为Stand／NonLooping Death两序列，
// 并给PRE2节点按两段键入不同平移，使节点世界能直接反映实际采样帧（Death末帧x=40）。
func r82AppSource() []byte {
	s := string(r16AppSource(true, true, true))
	s = strings.Replace(s, `Sequences 1 { Anim "Stand" { Interval {0,2000}, } }`, `Sequences 2 { Anim "Stand" { Interval {0,2000}, } Anim "Death" { Interval {3000,4000}, NonLooping, } }`, 1)
	return []byte(strings.Replace(s, "ObjectId 3, Parent 0,", "ObjectId 3, Parent 0, Translation 4 { Linear, 0: {0,0,0}, 2000: {0,0,20}, 3000: {0,0,0}, 4000: {40,0,0}, }", 1))
}

// 两个同源资产：带RIBB者由RIBB控制器出时基；无RIBB者走冻结时钟／PRE2发布。各放一活一死。
func r82AppPrepared(t *testing.T) (*sceneimport.Prepared, [4]render.ObjectID) {
	t.Helper()
	return r82AppPreparedSource(t, r82AppSource())
}

// r82AppPreparedSource按给定源建同一组活／死、带RIBB／无RIBB四对象；R88b用循环Death源复用。
func r82AppPreparedSource(t *testing.T, source []byte) (*sceneimport.Prepared, [4]render.ObjectID) {
	t.Helper()
	p := r13EffectPrepared(t, "r82", false, false)
	options := mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}
	q, err := mdx.QuoteRibbonCompile(source, options, sceneimport.ModelCompileMaxWorkSteps)
	if err != nil {
		t.Fatal(err)
	}
	ribbon, err := mdx.CompileRibbon(source, options, mdx.RibbonCompileBudget{MaxWorkspaceBytes: q.WorkspacePeakUpper, MaxRetainedBytes: q.RetainedUpper, MaxWorkSteps: q.WorkStepsUpper})
	if err != nil {
		t.Fatal(err)
	}
	binding := render.ModelTextureBinding{TextureID: 0, Texture: p.Scene.Textures[0].Key, SourceKey: sha256.Sum256([]byte("r82-texture")), NativeSamplerFlags: 2}
	build := func(tag string, withRibbon bool) render.ModelAsset {
		m := render.ModelAsset{Key: sha256.Sum256(append([]byte(tag), source...)), SourceKey: sha256.Sum256(append([]byte(tag+"-logical"), source...)), RuntimeSourceKey: sha256.Sum256(append([]byte(tag+"-runtime"), source...))}
		if m.Definition, err = mdx.CompileClassic(source, options); err != nil {
			t.Fatal(err)
		}
		if m.PRE2, err = mdx.CompilePRE2(source, options); err != nil {
			t.Fatal(err)
		}
		m.Textures = []render.ModelTextureBinding{binding}
		m.PRE2Textures = []render.PRE2TextureBinding{{SourceOrdinal: 0, Binding: binding}}
		if withRibbon {
			m.Ribbon = ribbon
			for n := uint32(0); n < 3; n++ {
				m.RibbonTextures = append(m.RibbonTextures, render.RibbonTextureBinding{SourceOrdinal: n, LayerOrdinal: 0, Binding: binding})
			}
		}
		return m
	}
	ribbonAsset, plainAsset := build("r82-ribbon", true), build("r82-plain", false)
	p.Scene.Models = []render.ModelAsset{ribbonAsset, plainAsset}
	var ids [4]render.ObjectID
	p.Scene.Objects = nil
	for n, asset := range []render.ModelAsset{ribbonAsset, ribbonAsset, plainAsset, plainAsset} {
		ids[n] = render.ObjectID{Slot: uint32(n), Generation: 1}
		// 同一对活／死共用位置，节点世界差异只来自采样帧。
		world := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, float32(n/2) * 512, 0, 0, 1}
		p.Scene.Objects = append(p.Scene.Objects, render.Object{ID: ids[n], Asset: asset.Key, ModelSourceKey: asset.SourceKey, DeathAppearance: n%2 == 1, World: world, Appearance: render.ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 255, EffectiveScale: [3]float32{1, 1, 1}}})
	}
	return p, ids
}

func r82EmitterWorld(t *testing.T, input render.ModelFrameInput, id render.ObjectID) mdx.ClassicMatrix48 {
	t.Helper()
	instance, ok := input.PRE2ObjectInstances[id]
	if !ok {
		t.Fatal("对象缺PRE2实例", id)
	}
	for n := 0; n < input.PRE2.EmitterCount(); n++ {
		emitter, err := input.PRE2.Emitter(n)
		if err != nil {
			t.Fatal(err)
		}
		if emitter.ModelInstanceID == instance {
			return emitter.NodeWorld
		}
	}
	t.Fatal("对象缺实际PRE2 emitter", id)
	return mdx.ClassicMatrix48{}
}

// 死亡外观锁在Death末帧：主网格时基、PRE2节点、RIBB控制器同一时间；活对象照常推进；
// 逐对象seek拒绝、全局暂停可用；暖克隆、变换规划与恢复目录门保留锁定。
func TestR82DeadAppearanceLockedAcrossConsumersAndLifecycle(t *testing.T) {
	ctx := context.Background()
	p, ids := r82AppPrepared(t)
	clock := r13EffectClock(t, p)
	for n, id := range ids {
		a := clock.objects[id]
		if n%2 == 1 && (!a.hold || a.sequence != 1 || a.frame != 4000) || n%2 == 0 && (a.hold || a.sequence != 0 || a.frame != 0) {
			t.Fatal("初始锚点不符", n, a)
		}
	}
	// 时间、倍率与GLBS推进后，死亡外观本序列帧不动，global照常前进。
	clock.timelineUS, clock.speed = 7_654_000, 3
	for n, id := range ids {
		got, err := frozenModelTimes{clock, clock.timelineMS(), clock.globalMS()}.ResolveClassicTime(id, p.Scene.Objects[n].Asset)
		if err != nil {
			t.Fatal(err)
		}
		if n%2 == 1 && (got.Sequence != 1 || got.FrameMS != 4000 || got.GlobalElapsedMS != 7654) {
			t.Fatal("死亡外观随时间推进或冻结了global", got)
		}
	}
	clock.timelineUS, clock.speed = 0, 1
	// 循环标志的Death也停在末帧：NonLooping本就夹在End，只有锁定能挡住回绕。
	key := playbackAsset{render.AssetKey{82}, render.LogicalSourceKey{82}}
	looping := &playbackClock{docID: "r82", revision: 1, speed: 1, assets: map[playbackAsset]playbackDefinition{key: {sequences: []mdx.ClassicSequenceInfo{{Index: 0, Name: "Stand", Start: 0, End: 1000, Compiled: true}, {Index: 1, Name: "Death", Start: 2000, End: 3000, Compiled: true}}}}, objects: map[render.ObjectID]playbackAnchor{}}
	if err := looping.add(render.Object{ID: render.ObjectID{Generation: 1}, Asset: key.key, ModelSourceKey: key.source, DeathAppearance: true}); err != nil {
		t.Fatal(err)
	}
	looping.timelineUS = 500_000
	if got, err := (frozenModelTimes{looping, looping.timelineMS(), looping.globalMS()}).ResolveClassicTime(render.ObjectID{Generation: 1}, key.key); err != nil || got.Sequence != 1 || got.FrameMS != 3000 {
		t.Fatal("循环Death回绕离开末帧", got, err)
	}

	ticks := &r16AppTicks{}
	owner := r16AppOwner(t, ticks)
	if err := owner.beginHostRound(ctx, time.Unix(100, 0)); err != nil {
		t.Fatal(err)
	}
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var worlds [3][4]mdx.ClassicMatrix48
	var inputs [3]render.ModelFrameInput
	for frame := range 3 {
		clock.timelineUS = int64(frame) * 400_000
		inputs[frame], _ = r16AppFrame(t, owner, doc, clock, time.Unix(100, int64(frame)*400_000_000))
		for n, id := range ids {
			worlds[frame][n] = r82EmitterWorld(t, inputs[frame], id)
		}
		for _, n := range []int{1, 3} {
			got, err := inputs[frame].Times.ResolveClassicTime(ids[n], p.Scene.Objects[n].Asset)
			if err != nil || got.Sequence != 1 || got.FrameMS != 4000 {
				t.Fatal("冻结时基没有锁在Death末帧", frame, n, got, err)
			}
		}
		pub, err := inputs[frame].ModelPublications.ResolveModelPublication(ids[1], p.Scene.Objects[1].Asset)
		if err != nil {
			t.Fatal(err)
		}
		if info := pub.Info(); info.Sequence != 1 || info.FrameMS != 4000 {
			t.Fatal("RIBB控制器未停在Death末帧", frame, info.Sequence, info.FrameMS)
		}
	}
	alivePub, err := inputs[2].ModelPublications.ResolveModelPublication(ids[0], p.Scene.Objects[0].Asset)
	if err != nil || alivePub.Info().Sequence != 0 || alivePub.Info().FrameMS == 0 {
		t.Fatal("活RIBB对象没有照常推进", alivePub.Info().FrameMS, err)
	}
	for _, n := range []int{1, 3} {
		if worlds[0][n] != worlds[1][n] || worlds[1][n] != worlds[2][n] {
			t.Fatal("死亡外观PRE2节点随时间变化", n, worlds[0][n], worlds[2][n])
		}
		if worlds[2][n] == worlds[2][n-1] {
			t.Fatal("死亡外观与活对象节点相同，未采到Death末帧", n)
		}
	}
	if worlds[0][2] == worlds[2][2] || worlds[0][0] == worlds[2][0] {
		t.Fatal("活对象PRE2节点没有推进")
	}

	// 逐对象seek对锁定对象拒绝；不带对象的全局暂停照常接纳且不改锁定帧。
	frameMS, sequence := int32(3000), int32(1)
	for _, control := range []ObjectPlaybackControl{{FrameMS: &frameMS}, {Sequence: &sequence}} {
		control.Handle, control.Asset = editdoc.Handle{Slot: ids[1].Slot, Generation: ids[1].Generation}, p.Scene.Objects[1].Asset
		if _, err = planPlayback(clock, PlaybackControl{ExpectedSimulationRevision: clock.revision, Objects: []ObjectPlaybackControl{control}}); err == nil {
			t.Fatal("锁定对象接受了逐对象seek")
		}
	}
	paused := true
	patch, err := planPlayback(clock, PlaybackControl{ExpectedSimulationRevision: clock.revision, Paused: &paused})
	if err != nil || !patch.changed {
		t.Fatal("全局暂停被死亡外观阻断", err)
	}
	applyPlaybackClockPatch(clock, patch, clock.revision+1)
	if a := clock.objects[ids[1]]; !a.hold || a.frame != 4000 {
		t.Fatal("全局暂停改写锁定锚点", a)
	}

	// 暖克隆保锁；同资产同标记变换不重锚，标记变化才按新外观重锚。
	warm := clock.clone()
	if warm.objects[ids[1]] != clock.objects[ids[1]] {
		t.Fatal("暖克隆丢失锁定")
	}
	moved := p.Scene.Objects[1]
	moved.World[12] += 64
	changes, err := clock.plan(render.ChangeSet{DocID: "r82", Updated: []render.ObjectUpdate{{Before: p.Scene.Objects[1], After: moved}}})
	if err != nil || len(changes) != 0 {
		t.Fatal("同外观变换重锚了死亡对象", changes, err)
	}
	alive := moved
	alive.DeathAppearance = false
	changes, err = clock.plan(render.ChangeSet{DocID: "r82", Updated: []render.ObjectUpdate{{Before: p.Scene.Objects[1], After: alive}}})
	if a := changes[ids[1]]; err != nil || a == nil || a.hold || a.sequence != 0 || a.frame != 0 {
		t.Fatal("外观标记变化未按默认序列重锚", a, err)
	}

	// 冷建与同Doc恢复：最终目录门同时核资产与锁定标记。本夹具无地表，按prepareColdModelState的模型两步直接建。
	cold, err := newPlaybackClock(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	p.Scene.ModelState = render.ModelState{DocID: p.Scene.DocID, SimulationRevision: cold.revision}
	model, err := render.NewModelRecoveryState(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	if a := cold.objects[ids[3]]; !a.hold || a.frame != 4000 {
		t.Fatal("冷建没有锁死亡外观", a)
	}
	if _, err = prepareModelRecovery(cold, model, p, p.Scene.Revision); err != nil {
		t.Fatal("同Doc恢复拒绝合法锁定目录", err)
	}
	broken := cold.clone()
	a := broken.objects[ids[3]]
	a.hold = false
	broken.objects[ids[3]] = a
	if _, err = prepareModelRecovery(broken, model, p, p.Scene.Revision); err == nil {
		t.Fatal("恢复目录门放过丢失锁定的锚点")
	}
	if err = owner.retireEffects(ctx, doc); err != nil {
		t.Fatal(err)
	}
}

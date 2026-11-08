package app

import (
	"context"
	"crypto/sha256"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestRibbonPreviewCadenceAndCatchup(t *testing.T) {
	ctx := context.Background()
	now := time.Unix(400, 0)
	p := r16AppPrepared(t, "ribbon-preview", true, true, true, false)
	// 沿R16的三个RIBB与真实混合骨骼源，缩短首条带寿命并给网格骨骼线性位移。
	source := strings.Replace(string(r16AppSource(true, true, true)), "LifeSpan 2, TextureSlot 0, EmissionRate 4,", "LifeSpan 0.25, TextureSlot 0, EmissionRate 20,", 1)
	source = strings.Replace(source, "ObjectId 4, GeosetId Multiple, GeosetAnimId None, }",
		"ObjectId 4, GeosetId Multiple, GeosetAnimId None, Translation 2 { Linear, 0:{0,0,0}, 2000:{2000,0,0}, } }", 1)
	definitions := r79AppCompile(t, source)
	asset := &p.Scene.Models[0]
	asset.Key = sha256.Sum256([]byte(source))
	asset.SourceKey, asset.RuntimeSourceKey = sha256.Sum256([]byte("logical"+source)), sha256.Sum256([]byte("runtime"+source))
	asset.Definition, asset.NodePose, asset.PRE2, asset.Ribbon = definitions.Classic, definitions.NodePose, definitions.PRE2, definitions.Ribbon
	asset.NodeDomain, asset.VisibilityDomain = mdx.ClassicNodeGameArithmetic, mdx.PRE2VisibilityGame
	asset.RibbonVisibilityDomain, asset.RibbonScalarDomain, asset.RibbonTextureSlotDomain = mdx.RIBBVisibilityGame, mdx.RIBBScalarGame, mdx.RIBBTextureSlotGame
	first := p.Scene.Objects[0]
	first.Asset, first.ModelSourceKey, first.Appearance.Opacity = asset.Key, asset.SourceKey, 255
	second := first
	second.ID.Slot, second.World[12] = 8, 256
	p.Scene.Objects = []render.Object{first, second}

	var tick uint32
	calls := 0
	owner, err := newProcessRuntimeWithTicks(r8AppProcess(t), &ribbonTickSource{read: func() (uint32, error) {
		calls++
		return tick, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := owner.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := owner.beginHostRound(ctx, now); err != nil {
		t.Fatal(err)
	}
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := owner.retireEffects(ctx, doc); err != nil {
			t.Error(err)
		}
	})
	clock, view := r13EffectClock(t, p), r13EffectView(t)
	hidden := effectDoodadCullMap{first.ID: true, second.ID: true}
	publish := func(ms int32, culled doodadCullSelection, poses int) render.ModelFrameInput {
		t.Helper()
		at := now.Add(time.Duration(ms) * time.Millisecond)
		// 冷clone读到0，首帧先经过125ms，让PRE2确有已活粒子可核全局fallback。
		tick = uint32(125 + ms)
		before := calls
		if err := owner.beginHostRound(ctx, at); err != nil {
			t.Fatal(err)
		}
		if err := owner.globalStep(ctx, at, clock.paused, mdx.PRE2ClockStamp{DocID: doc.docID}); err != nil {
			t.Fatal(err)
		}
		if err := clock.advance(at, false); err != nil {
			t.Fatal(err)
		}
		in, _, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, at, true, culled)
		if err != nil || deferred || calls-before != 1+3*poses {
			t.Fatalf("%dms真实姿态数应为%d，DWORD读取%d，延期%t，错误%v", ms, poses, calls-before, deferred, err)
		}
		return in
	}
	check := func(in, sampled render.ModelFrameInput, object render.Object, frame, absolute int32) *mdx.ModelPublication {
		t.Helper()
		pub, err := in.ModelPublications.ResolveModelPublication(object.ID, object.Asset)
		if err != nil {
			t.Fatal(err)
		}
		info := pub.Info()
		node, err := in.NodePoses.ResolveNodePoseResult(object.ID, object.Asset, object.ModelSourceKey)
		if err != nil {
			t.Fatal(err)
		}
		world, err := node.NodeWorld(4)
		scalar, present, scalarErr := clock.scalarPublished.lookup(object.ID)
		if err != nil || !info.PosePublished || info.SampleSerial != in.SampleSerial || info.LastPoseStamp.SampleSerial != sampled.SampleSerial ||
			info.FrameMS != frame || info.VisualFrameMS != frame || node.Info().Time.FrameMS != frame || node.Info().RibbonFrameStamp != info.RibbonFrameStamp ||
			node.Info().LastPoseStamp != info.LastPoseStamp || math.Abs(float64(world[9]-object.World[12]-float32(frame))) > 1e-4 ||
			scalarErr != nil || !present || scalar.LogicalPoseSerial != sampled.PosePublishSerial || scalar.Result.Time.FrameMS != frame ||
			scalar.Result.Opacity != object.Appearance.Opacity || doc.objects.get(object.ID).previousMS != absolute {
			t.Fatal("RIBB实际节点、标量、帧头或上次发布时基不符", object.ID, info, world, scalar, err, scalarErr)
		}
		return pub
	}
	ring := func(in render.ModelFrameInput) mdx.RibbonEmitterSnapshot {
		t.Helper()
		emitter, err := in.Ribbon.Emitter(0)
		if err != nil || emitter.ModelInstanceID != in.RibbonObjectInstances[first.ID] {
			t.Fatal("缺首个实例的真实环", err)
		}
		return emitter
	}
	particles := func(in render.ModelFrameInput) []mdx.PRE2LiveParticle {
		t.Helper()
		// 渲染投影省去culled模型，测试只读同一成功候选的完整PRE2正文。
		info := in.PRE2.Info()
		stamp := mdx.PRE2ClockStamp{DocID: info.DocID, Revision: info.Revision, TerrainOrder: info.TerrainOrder, SimulationRevision: info.SimulationRevision,
			SampleSerial: info.SampleSerial, StepSerial: info.StepSerial, PosePublishSerial: info.PosePublishSerial, CameraRevision: info.CameraRevision}
		full, err := owner.system.Snapshot(mdx.PRE2SnapshotInput{Stamp: stamp})
		if err != nil {
			t.Fatal(err)
		}
		emitter, err := full.Emitter(0)
		if err != nil || emitter.ModelInstanceID != in.PRE2ObjectInstances[first.ID] {
			t.Fatal("缺首个实例的真实粒子池", err)
		}
		return emitter.Live
	}

	initial := publish(0, hidden, 2)
	oldPub := check(initial, initial, first, 125, 0)
	oldInfo, oldRing, born := oldPub.Info(), ring(initial), particles(initial)
	if oldRing.PublishSerial != 1 || oldRing.Head != 2 || oldRing.IndexCount != 6 || len(born) != 1 {
		t.Fatal("125ms首帧未产生两对条带顶点和一粒PRE2", oldRing, born)
	}
	short := publish(40, hidden, 0)
	check(short, initial, first, 125, 0)
	if ring(short) != oldRing || !slices.Equal(particles(short), born) {
		t.Fatal("同桶延期改变条带环或活粒子")
	}
	// 半寿命125ms，槽8的相位为62ms，首个到期点分别为63和125ms。
	staggered := publish(63, hidden, 1)
	check(staggered, initial, first, 125, 0)
	check(staggered, staggered, second, 188, 63)
	due := publish(125, hidden, 1)
	duePub := check(due, due, first, 250, 125)
	check(due, staggered, second, 188, 63)
	dueRing, live := ring(due), particles(due)
	if dueRing.PublishSerial != 2 || dueRing.Head != 5 || dueRing.IndexCount != 12 || len(live) != 2 ||
		live[0].PoolSlot != born[0].PoolSlot || math.Abs(float64(live[0].Particle.Age-born[0].Particle.Age)-0.125) > 1e-6 {
		t.Fatal("到期没有按累计tick延续旧环和活粒子", dueRing, live)
	}
	publish(140, hidden, 0)
	held := publish(160, hidden, 0)
	heldPub := check(held, due, first, 250, 125)
	heldInfo := heldPub.Info()
	if ring(held) != dueRing || !slices.Equal(particles(held), live) || heldInfo.VisualKey != duePub.Info().VisualKey {
		t.Fatal("连续延期发生PRE2全局fallback或条带正文更新")
	}
	if err := owner.modelFrameResult(ctx, doc, held, render.ErrConflict); err != nil {
		t.Fatal(err)
	}
	word, before := r8AppPeek(t, owner.random), calls
	resend := func(previous render.ModelFrameInput) render.ModelFrameInput {
		t.Helper()
		in, _, deferred, err := owner.publishEffectsForScope(ctx, doc, clock, view, now.Add(160*time.Millisecond), true, hidden)
		if err != nil || deferred || in.SampleSerial <= previous.SampleSerial || in.PosePublishSerial != previous.PosePublishSerial || calls != before ||
			r8AppPeek(t, owner.random) != word || ring(in) != dueRing || !slices.Equal(particles(in), live) {
			t.Fatal("失败重送或暖态恢复重复采样或推进", err, deferred)
		}
		if pub := check(in, due, first, 250, 125); pub.Info().VisualKey != heldInfo.VisualKey {
			t.Fatal("重送改变了实际视觉正文")
		}
		if err := owner.modelFrameResult(ctx, doc, in, nil); err != nil {
			t.Fatal(err)
		}
		return in
	}
	retry := resend(held)
	state := doc.objects.get(first.ID).ribbon
	if warm, err := owner.installEffects(ctx, p, doc, nil); err != nil || warm != doc || doc.objects.get(first.ID).ribbon != state {
		t.Fatal("同Doc暖态未保留原环", err)
	}
	resend(retry)
	view.Revision++
	visible := publish(165, effectDoodadCullMap{second.ID: true}, 2)
	check(visible, visible, first, 290, 165)
	check(visible, visible, second, 290, 165)
	emitter, err := visible.PRE2.Emitter(0)
	if err != nil || emitter.ModelInstanceID != visible.PRE2ObjectInstances[first.ID] || len(emitter.Live) != 2 ||
		math.Abs(float64(emitter.Live[0].Particle.Age-live[0].Particle.Age)-0.040) > 1e-6 || ring(visible).PublishSerial != 3 ||
		oldPub.Info() != oldInfo || ring(initial) != oldRing || heldPub.Info() != heldInfo {
		t.Fatal("节拍内入镜未补当前姿态和累计粒子步进，或写穿旧帧", err)
	}

	update := func(after render.Object) {
		t.Helper()
		change := render.ChangeSet{DocID: doc.docID, BaseRevision: doc.revision, Revision: doc.revision + 1,
			Updated: []render.ObjectUpdate{{Before: first, After: after}}}
		if err := owner.maintainEffects(ctx, doc, change); err != nil {
			t.Fatal(err)
		}
		if err := clock.apply(change); err != nil {
			t.Fatal(err)
		}
		first = after
	}
	after := first
	after.World[12] += 32
	update(after)
	moved := publish(166, hidden, 1)
	check(moved, moved, first, 291, 166)
	after.Appearance.Opacity = 127
	update(after)
	opacity := publish(167, hidden, 1)
	check(opacity, opacity, first, 292, 167)
	frame, global, speed, paused := int32(500), uint32(1000), float64(2), true
	seek := ObjectPlaybackControl{Handle: editdoc.Handle{Slot: first.ID.Slot, Generation: first.ID.Generation}, Asset: first.Asset, FrameMS: &frame}
	for _, step := range []struct {
		control   PlaybackControl
		ms, frame int32
		global    uint32
		poses     int
		speed     float32
		paused    bool
	}{
		{PlaybackControl{Objects: []ObjectPlaybackControl{seek}}, 168, 501, 293, 1, 1, false},
		{PlaybackControl{GlobalElapsedMS: &global}, 169, 502, 1001, 2, 1, false},
		{PlaybackControl{Speed: &speed}, 170, 504, 1003, 2, 2, false},
		{PlaybackControl{Paused: &paused}, 171, 504, 1003, 2, 2, true},
		{PlaybackControl{Paused: new(bool)}, 172, 506, 1005, 2, 2, false},
	} {
		if !r36HostControl(t, clock, step.control) {
			t.Fatal("合法RIBB控制未接纳", step.ms)
		}
		in := publish(step.ms, hidden, step.poses)
		info := check(in, in, first, step.frame, step.ms).Info()
		if info.PreviewGlobalElapsedMS != step.global || info.Speed != step.speed || info.Paused != step.paused {
			t.Fatal("屏外控制没有立即进入真实RIBB姿态", step.ms, info)
		}
	}

	view.Revision++
	view.NativeCamera.Eye[0] += 32
	changedView := publish(173, hidden, 2)
	for _, want := range []struct {
		object render.Object
		frame  int32
	}{{first, 508}, {second, 300}} {
		pub := check(changedView, changedView, want.object, want.frame, 173)
		info := pub.NodePose().Info()
		if info.LastPoseStamp.CameraRevision != view.Revision || info.Camera != view.NativeCamera {
			t.Fatal("同桶换机位未刷新屏外RIBB的实际相机", want.object.ID, info.LastPoseStamp, info.Camera)
		}
	}
	steadyView := publish(174, hidden, 0)
	check(steadyView, changedView, first, 508, 173)
	check(steadyView, changedView, second, 300, 173)
}

package app

import (
	"context"
	"crypto/sha256"
	"maps"
	"reflect"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 两份独立纯源均无原五类。默认Stand索引1：普通WorldT(100,200,0)，
// EVTS祖先T10＋节点T30＋pivotX10应得(150,200,0)；LIGHT pivotZ90应得Kaiju(100,90,200)。
const r92fAppEvents = `Version { FormatVersion 800, }
Sequences 2 { Anim "Idle" { Interval {0,100}, } Anim "Stand" { Interval {200,1200}, NonLooping, } }
Helper "ancestor" { ObjectId 0, Translation 1 { DontInterp, 200:{10,0,0}, } }
EventObject "UBRLUBR1" { ObjectId 1, Parent 0, Translation 1 { DontInterp, 200:{30,0,0}, } EventTrack 2 {200,700,} }
PivotPoints 2 { {0,0,0},{10,0,0}, }`

const r92fAppLight = `Version { FormatVersion 800, }
Sequences 2 { Anim "Idle" { Interval {0,100}, } Anim "Stand" { Interval {200,1200}, NonLooping, } }
Light "provider" { ObjectId 0, Omnidirectional, static Color {0,1,0}, static Intensity 10, static AmbColor {0,0,0}, static AmbIntensity 0,
 Visibility 3 { DontInterp, 200:1, 700:0, 1000:1, } }
PivotPoints 1 { {0,0,90}, }`

func r92fAppAsset(t *testing.T, name, source string) render.ModelAsset {
	t.Helper()
	d := r79AppCompile(t, source)
	return render.ModelAsset{Key: sha256.Sum256([]byte(source)), SourceKey: sha256.Sum256([]byte(name + "-logical")), RuntimeSourceKey: sha256.Sum256([]byte(name + "-runtime")), NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: d.NodePose, Events: d.Events, Lights: d.Lights, Attachments: d.Attachments}
}

// Prepared只承C宿主：定义经公开Game聚合，UBR沿原R84合法参数／白纹理绑定，不伪造GEOS。
func r92fAppPrepared(t *testing.T, kind string) (*sceneimport.Prepared, render.ModelAsset, render.ModelAsset) {
	t.Helper()
	p := r84AppPrepared(t)
	event := r92fAppAsset(t, "r92f-events", r92fAppEvents)
	light := r92fAppAsset(t, "r92f-light", r92fAppLight)
	binding := p.Scene.Models[0].EventResources[0]
	binding.Uber.Scale = 60
	event.EventResources = []render.EventResourceBinding{binding}
	p.Scene.DocID = "r92f-" + kind
	object := p.Scene.Objects[0]
	object.Asset, object.ModelSourceKey = event.Key, event.SourceKey
	p.Scene.Models = []render.ModelAsset{event, light}
	p.Scene.Objects = []render.Object{object}
	switch kind {
	case "ordinary":
		second := object
		second.ID.Slot = 1
		second.Asset, second.ModelSourceKey = light.Key, light.SourceKey
		p.Scene.Objects = append(p.Scene.Objects, second)
	case "spawn":
		source := `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,60000}, NonLooping, } }
EventObject "SPNXEVF1" { ObjectId 0, EventTrack 1 {500,} }
EventObject "SPNXLGF1" { ObjectId 1, EventTrack 1 {500,} }
PivotPoints 2 { {0,0,50},{100,0,50}, }`
		parent := r92fAppAsset(t, "r92f-spawn", source)
		parent.EventResources = []render.EventResourceBinding{{SourceOrdinal: 0, Kind: mdx.EventSpawn, Asset: event.Key, SourceKey: event.SourceKey}, {SourceOrdinal: 1, Kind: mdx.EventSpawn, Asset: light.Key, SourceKey: light.SourceKey}}
		p.Scene.Models = append([]render.ModelAsset{parent}, p.Scene.Models...)
		p.Scene.Objects[0].Asset, p.Scene.Objects[0].ModelSourceKey = parent.Key, parent.SourceKey
	case "attachment":
		source := `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,2000}, NonLooping, } }
Attachment "events" { ObjectId 0, Path "R92f/Events.mdl", AttachmentID 1, Translation 1 { DontInterp, 0:{5,0,0}, } }
Attachment "light" { ObjectId 1, Path "R92f/Light.mdl", AttachmentID 2, Translation 1 { DontInterp, 0:{-5,0,0}, } }
PivotPoints 2 { {10,0,0},{-10,0,0}, }`
		parent := r92fAppAsset(t, "r92f-attachment", source)
		parent.AttachmentModels = []render.AttachmentModelBinding{{SourceOrdinal: 0, Asset: event.Key, SourceKey: event.SourceKey}, {SourceOrdinal: 1, Asset: light.Key, SourceKey: light.SourceKey}}
		p.Scene.Models = append([]render.ModelAsset{parent}, p.Scene.Models...)
		p.Scene.Objects[0].Asset, p.Scene.Objects[0].ModelSourceKey = parent.Key, parent.SourceKey
	default:
		t.Fatal("未知测试根类型", kind)
	}
	return p, event, light
}

func TestR92fVisualProviderPublication(t *testing.T) {
	ctx := context.Background()
	t.Run("普通纯提供者与原时钟", func(t *testing.T) {
		owner, err := NewProcessRuntime(r8AppProcess(t))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := owner.Close(); err != nil {
				t.Error(err)
			}
		})
		p, event, light := r92fAppPrepared(t, "ordinary")
		doc, err := owner.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		// Cleanup按后进先出：先归还当前Doc owner，再执行上方Process关闭；显式退休后不重复归还。
		t.Cleanup(func() {
			if owner.documents[doc.docID] == doc {
				if err := owner.retireEffects(ctx, doc); err != nil {
					t.Error(err)
				}
			}
		})
		// 源于installEffects的原五类FX根门：只有节点提供者，不应为本轮伪加FX根/绑定或粒子。
		if len(doc.objects.values) != 0 || len(doc.bindings) != 0 || len(doc.scalarObjects.states) != 2 {
			t.Fatal("纯provider没有沿原普通节点目录")
		}
		clock, view := r13EffectClock(t, p), r13EffectView(t)
		now := time.Unix(1200, 0)
		publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
			t.Helper()
			clock.timelineUS = ms * 1000
			in, s, e := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Duration(ms)*time.Millisecond))
			if e != nil {
				t.Fatal("普通provider发布", ms, e)
			}
			return in, s
		}
		first, status := publish(0)
		if status.EventCounters.Fired != 1 || len(first.GroundSplats) != 1 || first.GroundSplats[0].Center != ([2]float32{150, 200}) || first.GroundSplats[0].Half != 60 || first.GroundSplats[0].Layer != render.GroundSplatUber {
			t.Fatal("纯EVTS未由真实共同pose放UBR", status)
		}
		if len(first.LocalLights) != 1 || first.LocalLights[0].Vector != ([3]float32{100, 90, 200}) || first.LocalLights[0].Diffuse != ([3]float32{0, 10, 0}) || first.LocalLights[0].Intensity != 10 || !first.LocalLights[0].Point {
			t.Fatal("纯LIGHT默认序列/位置/Green输出错误", first.LocalLights)
		}
		for n, asset := range []render.ModelAsset{event, light} {
			metadata, count, e := modelPlaybackDefinition(asset)
			if e != nil || count != 2 || metadata.defaultSequence != 1 {
				t.Fatal("provider时钟metadata缺失或默认错选0", e)
			}
			pose, e := first.NodePoses.ResolveNodePoseResult(p.Scene.Objects[n].ID, asset.Key, asset.SourceKey)
			if e != nil || pose.Info().SampleSerial != first.SampleSerial || pose.Info().Time.Sequence != 1 || pose.Info().Time.FrameMS != 200 {
				t.Fatal("纯provider未发布真实普通节点身份", e)
			}
		}
		oldPose, err := first.NodePoses.ResolveNodePoseResult(p.Scene.Objects[0].ID, event.Key, event.SourceKey)
		if err != nil {
			t.Fatal(err)
		}
		heldInfo := oldPose.Info()
		_, status = publish(100)
		clock.paused = true
		paused, status := publish(100)
		clock.paused = false
		if status.EventCounters.Fired != 1 || len(paused.GroundSplats) != 1 || len(paused.LocalLights) != 1 {
			t.Fatal("pause重复发事件或丢灯", status)
		}
		warm, err := owner.installEffects(ctx, p, doc, nil)
		if err != nil || warm != doc || !doc.reframe {
			t.Fatal("纯provider暖恢复未重送", err)
		}
		again, status := publish(100)
		if status.EventCounters.Fired != 1 || len(again.GroundSplats) != 1 || len(again.LocalLights) != 1 || again.SampleSerial <= paused.SampleSerial {
			t.Fatal("重送重发事件/未换帧头", status)
		}
		if pose, e := again.NodePoses.ResolveNodePoseResult(p.Scene.Objects[0].ID, event.Key, event.SourceKey); e != nil || pose.Info().SampleSerial != again.SampleSerial {
			t.Fatal("重送节点身份未更新", e)
		}
		// 沿既有R84/R92d夹具显式模拟重送完成的呈现ack，之后才进入下一真pose；不冒真实GPU呈现。
		doc.lastBundle.pending = false
		// 删调用方clock的一行走真实metadata失败，保持owner已接纳树和旧bundle，不加产品注入。
		beforeBundle, beforeSystem, beforeSerial := doc.lastBundle, owner.system, owner.poseSerial
		assets := clock.assets
		clock.assets = maps.Clone(assets)
		delete(clock.assets, playbackAsset{light.Key, light.SourceKey})
		clock.timelineUS = 200000
		_, _, failed := owner.publishEffects(ctx, doc, clock, view, now.Add(200*time.Millisecond))
		clock.assets = assets
		if failed == nil || doc.lastBundle != beforeBundle || owner.system != beforeSystem || owner.poseSerial != beforeSerial {
			t.Fatal("纯provider失败发布半个候选", failed)
		}
		publish(200)
		current := append([]render.Object(nil), p.Scene.Objects...)
		opacity := func(value byte) {
			t.Helper()
			changes := make([]render.ObjectUpdate, 0, 2)
			for n, before := range current {
				after := before
				after.Appearance.Opacity = value
				changes = append(changes, render.ObjectUpdate{Before: before, After: after})
				current[n] = after
			}
			if err := owner.maintainEffects(ctx, doc, render.ChangeSet{DocID: doc.docID, BaseRevision: doc.revision, Revision: doc.revision + 1, Updated: changes}); err != nil {
				t.Fatal(err)
			}
		}
		opacity(0)
		hidden, status := publish(600)
		if len(hidden.LocalLights) != 0 || status.EventCounters.Fired != 1 {
			t.Fatal("隐藏提供者仍触发或发灯", status)
		}
		opacity(255)
		shown, status := publish(800)
		if len(shown.LocalLights) != 1 || status.EventCounters.Fired != 1 || len(shown.GroundSplats) != 1 {
			t.Fatal("再显补发了隐藏键或KLAV未恢复", status)
		}
		if !reflect.DeepEqual(oldPose.Info(), heldInfo) {
			t.Fatal("后续帧/恢复改写旧共同pose")
		}
		if err := owner.retireEffects(ctx, doc); err != nil || owner.documents[p.Scene.DocID] != nil {
			t.Fatal("关闭未释放纯provider文档", err)
		}
	})
	t.Run("SPN纯provider出生与退休", func(t *testing.T) {
		owner, err := NewProcessRuntime(r8AppProcess(t))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := owner.Close(); err != nil {
				t.Error(err)
			}
		})
		p, event, light := r92fAppPrepared(t, "spawn")
		doc, err := owner.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		// Cleanup按后进先出：先归还当前Doc owner，再执行上方Process关闭；显式退休后不重复归还。
		t.Cleanup(func() {
			if owner.documents[doc.docID] == doc {
				if err := owner.retireEffects(ctx, doc); err != nil {
					t.Error(err)
				}
			}
		})
		clock, view := r13EffectClock(t, p), r13EffectView(t)
		now := time.Unix(1300, 0)
		publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
			t.Helper()
			clock.timelineUS = ms * 1000
			in, s, e := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Duration(ms)*time.Millisecond))
			if e != nil {
				t.Fatal("SPN provider发布", ms, e)
			}
			return in, s
		}
		publish(0)
		beforeBundle, beforeSystem, beforeNext, beforeRandom := doc.lastBundle, owner.system, owner.nextModel, r8AppPeek(t, owner.random)
		assets := clock.assets
		clock.assets = maps.Clone(assets)
		delete(clock.assets, playbackAsset{light.Key, light.SourceKey})
		clock.timelineUS = 600000
		_, _, failed := owner.publishEffects(ctx, doc, clock, view, now.Add(600*time.Millisecond))
		clock.assets = assets
		if failed == nil || doc.lastBundle != beforeBundle || owner.system != beforeSystem || owner.nextModel != beforeNext || doc.events == nil || len(doc.events.spawns) != 0 || r8AppPeek(t, owner.random) != beforeRandom {
			t.Fatal("第二纯子源失败没有撤前一出生候选", failed)
		}
		in, status := publish(600)
		// R94：SPN取Idle索引0[0,100]，源UBR键200/700不在该区间；普通/附件仍取Stand索引1。
		if status.EventSpawns != 2 || status.EventCounters.Fired != 2 || status.EventCounters.Spawned != 2 || status.EventCounters.SplatsCreated != 0 || len(in.GroundSplats) != 0 || len(in.LocalLights) != 1 || in.LocalLights[0].Vector != ([3]float32{200, 140, 200}) {
			t.Fatal("SPN未按索引0窗口处理事件/灯", status, in.LocalLights)
		}
		for _, asset := range []render.ModelAsset{event, light} {
			frames := r79Particles(in, asset)
			if len(frames) != 1 || frames[0].NodePose == nil || frames[0].ScalarResult != nil || frames[0].Time.Sequence != 0 || frames[0].Time.FrameMS != 0 || frames[0].NodePose.Info().SampleSerial != in.SampleSerial {
				t.Fatal("纯SPN没有索引0独立anchor/同帧pose，或造了scalar替身", frames)
			}
		}
		later, status := publish(1100)
		if status.EventSpawns != 0 || status.EventCounters.Fired != 2 || status.EventCounters.SplatsCreated != 0 || len(later.GroundSplats) != 0 || len(later.LocalLights) != 0 {
			t.Fatal("SPN越过索引0跨度后未退休或误发Stand事件", status)
		}
		retired, status := publish(1700)
		if status.EventSpawns != 0 || len(retired.DerivedModels) != 0 || len(retired.LocalLights) != 0 || status.EventCounters.Fired != 2 {
			t.Fatal("纯provider没有沿一次序列寿命退休", status)
		}
	})
	t.Run("附件纯provider共同pose与独立metadata", func(t *testing.T) {
		owner, err := NewProcessRuntime(r8AppProcess(t))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := owner.Close(); err != nil {
				t.Error(err)
			}
		})
		p, event, light := r92fAppPrepared(t, "attachment")
		doc, err := owner.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		// Cleanup按后进先出：先归还当前Doc owner，再执行上方Process关闭；显式退休后不重复归还。
		t.Cleanup(func() {
			if owner.documents[doc.docID] == doc {
				if err := owner.retireEffects(ctx, doc); err != nil {
					t.Error(err)
				}
			}
		})
		clock, view := r13EffectClock(t, p), r13EffectView(t)
		in, status, err := owner.publishEffects(ctx, doc, clock, view, time.Unix(1400, 0))
		if err != nil {
			t.Fatal(err)
		}
		if status.AttachmentInstances != 2 || status.DrawnAttachmentInstances != 2 || len(in.GroundSplats) != 1 || in.GroundSplats[0].Center != ([2]float32{165, 200}) || len(in.LocalLights) != 1 || in.LocalLights[0].Vector != ([3]float32{85, 90, 200}) {
			t.Fatal("附件纯provider未到实际事件/灯消费者", status, in.LocalLights)
		}
		for _, asset := range []render.ModelAsset{event, light} {
			frames := r79Particles(in, asset)
			if len(frames) != 1 || frames[0].NodePose == nil || frames[0].Time.Sequence != 1 || frames[0].Time.FrameMS != 200 || frames[0].NodePose.Info().SampleSerial != in.SampleSerial {
				t.Fatal("附件把父metadata冒纯子默认clock", frames)
			}
		}
	})
}

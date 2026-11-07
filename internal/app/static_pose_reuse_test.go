package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestStaticOrdinaryPRE2Reuse(t *testing.T) {
	// 沿既有公开Game聚合及宿主夹具，只移除节点TRS；PRE2仍使用原真实发射器。
	source := strings.Replace(r86asOrdinarySource, "Translation 2 { Linear, 0:{0,0,0}, 2000:{128,0,0}, }", "", 1)
	emitter := r13EffectMDL[strings.Index(r13EffectMDL, "ParticleEmitter2"):strings.Index(r13EffectMDL, "PivotPoints")]
	emitter = strings.Replace(emitter, "ObjectId 0,", "ObjectId 1, Parent 0,", 1)
	source = strings.Replace(source, "PivotPoints 1 { {0,0,0}, }", emitter+"PivotPoints 2 { {0,0,0},{0,0,0}, }", 1)
	definitions := r79AppCompile(t, source)
	if definitions.PRE2 == nil || !definitions.Classic.StaticPose() || !definitions.NodePose.StaticBody() {
		t.Fatal("合法静态节点／标量与PRE2未形成独立资格")
	}
	prepared := r13EffectPrepared(t, "static-pose-pre2", false, false)
	asset := prepared.Scene.Models[0]
	asset.Definition, asset.PRE2, asset.NodePose = definitions.Classic, definitions.PRE2, definitions.NodePose
	asset.NodeDomain = mdx.ClassicNodeGameArithmetic
	asset.VisibilityDomain = mdx.PRE2VisibilityGame
	prepared.Scene.Models[0] = asset
	object := prepared.Scene.Objects[0]
	object.Appearance.Opacity = 255
	prepared.Scene.Objects[0] = object
	owner, tick := r36HostOwner(t)
	doc, clock, first := r36HostInstall(t, owner, tick, prepared)
	before := doc.scalarObjects.get(object.ID)
	oldNode, oldScalar := before.nodeResult.Info(), before.result.Info()
	stamp := mdx.PRE2ClockStamp{DocID: doc.docID, Revision: doc.revision, SimulationRevision: clock.revision, SampleSerial: first.SampleSerial, PosePublishSerial: first.PosePublishSerial, CameraRevision: 1}
	if err := owner.globalStep(context.Background(), time.Unix(400, 0), false, stamp); err != nil {
		t.Fatal(err)
	}
	next := r41HostStep(t, owner, tick, doc, clock, 250)
	after := doc.scalarObjects.get(object.ID)
	if after.nodeState != before.nodeState || after.state != before.state || after.nodeResult == before.nodeResult || after.result == before.result || after.nodeResult.Info().Time.FrameMS != 250 || after.result.Info().Time.FrameMS != 250 || after.nodeResult.Info().SampleSerial != next.SampleSerial {
		t.Fatal("静态复用未保当前帧的新结果与逻辑时间")
	}
	// globalStep先消费上一pose发布的delta；沿现R45的0／250／500ms步骤，500ms才观察首批出生。
	spawned := r41HostStep(t, owner, tick, doc, clock, 500)
	particles := r41HostEmitter(t, spawned, doc.objects.get(object.ID).key.ModelInstanceID)
	if len(particles.Live) == 0 {
		t.Fatal("静态复用跳过了PRE2发射")
	}
	advanced := r41HostStep(t, owner, tick, doc, clock, 750)
	current := r41HostEmitter(t, advanced, doc.objects.get(object.ID).key.ModelInstanceID)
	aged := false
	for _, particle := range current.Live {
		if particle.PoolSlot == particles.Live[0].PoolSlot && particle.Particle.Age > particles.Live[0].Particle.Age {
			aged = true
		}
	}
	if !aged || doc.scalarObjects.get(object.ID).nodeState != before.nodeState || doc.scalarObjects.get(object.ID).state != before.state || before.nodeResult.Info() != oldNode || before.result.Info() != oldScalar {
		t.Fatal("PRE2未继续步进，或新发布改写了旧冻结结果")
	}
	moved := object
	moved.World[12], moved.Appearance.Opacity = 64, 127
	change := render.ChangeSet{DocID: doc.docID, BaseRevision: doc.revision, Revision: doc.revision + 1, Updated: []render.ObjectUpdate{{Before: object, After: moved, ChangeMask: render.ObjectChangePosition | render.ObjectChangeDefinition}}, ObjectEvents: []render.ObjectEvent{{Kind: render.ObjectEventUpdate, ID: object.ID}}}
	if err := owner.maintainEffects(context.Background(), doc, change); err != nil {
		t.Fatal(err)
	}
	if err := clock.apply(change); err != nil {
		t.Fatal(err)
	}
	updated := r41HostStep(t, owner, tick, doc, clock, 1000)
	changed := doc.scalarObjects.get(object.ID)
	world, err := changed.nodeResult.NodeWorld(0)
	if err != nil || changed.nodeState == before.nodeState || changed.state == before.state || world[9] != 64 || changed.result.Info().Opacity != 127 || before.nodeResult.Info() != oldNode || before.result.Info() != oldScalar {
		t.Fatal("World／opacity更新保留旧值，或覆盖旧冻结正文", world, err)
	}
	if input, err := updated.NodePoses.ResolveNodePoseResult(object.ID, asset.Key, asset.SourceKey); err != nil || input != changed.nodeResult {
		t.Fatal("更新结果未进入本帧解析目录", err)
	}
}

func TestOrdinaryStaticQualificationExcludesRibbon(t *testing.T) {
	source := strings.Replace(r86asOrdinarySource, "Translation 2 { Linear, 0:{0,0,0}, 2000:{128,0,0}, }", "", 1)
	source = strings.Replace(source, "PivotPoints 1 { {0,0,0}, }", `RibbonEmitter "strip" { ObjectId 1, Parent 0, static HeightAbove 1, static HeightBelow 1, static Alpha 1, static Color {1,1,1}, LifeSpan 2, TextureSlot 0, EmissionRate 4, Rows 1, Columns 1, MaterialID 0, Gravity 0, } PivotPoints 2 { {0,0,0},{0,0,0}, }`, 1)
	definitions := r79AppCompile(t, source)
	if definitions.Ribbon == nil || !definitions.Classic.StaticPose() || !definitions.NodePose.StaticBody() {
		t.Fatal("合法RIBB源未到独立静态资格断言")
	}
	asset := render.ModelAsset{Key: render.AssetKey{1}, SourceKey: render.LogicalSourceKey{2}, Definition: definitions.Classic, NodePose: definitions.NodePose, NodeDomain: mdx.ClassicNodeGameArithmetic, Ribbon: definitions.Ribbon}
	object := render.Object{ID: render.ObjectID{Generation: 1}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}, Appearance: render.ModelAppearance{Opacity: 255}}
	state, ok := scalarObjectFor(asset, object, scalarObjectState{})
	if !ok || state.nodeStatic || state.scalarStatic {
		t.Fatal("RIBB错误进入独立静态复用路径")
	}
}

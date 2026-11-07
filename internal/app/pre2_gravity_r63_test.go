package app

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 只替换R13可信宿主母本的Gravity；保持真实Legacy0、纯PRE2和原构造链。
func r63HostGravityPrepared(t *testing.T, docID string) *sceneimport.Prepared {
	t.Helper()
	source := strings.Replace(r13EffectMDL, "static Gravity 0,", `Gravity 2 { Hermite,
0: 8, InTan 0, OutTan 0,
2000: 8, InTan 0, OutTan 0, }`, 1)
	definition, err := mdx.CompilePRE2([]byte(source), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("R63合法两键Gravity未完成编译", err)
	}
	p := r13EffectPrepared(t, docID, false, false)
	p.Scene.Models[0].PRE2 = definition
	asset := p.Scene.Models[0]
	work, err := definition.QuoteVisibilityWork(asset.VisibilityDomain)
	if err != nil || work != 144 || definition.Info().EmitterCount != 1 || asset.NodeDomain != mdx.ClassicNodeLegacy || asset.VisibilityDomain != mdx.PRE2VisibilityLegacy || asset.Definition != nil || asset.Ribbon != nil {
		t.Fatal("R63宿主前提不是Legacy0两键公共Gravity／144工作", work, err)
	}
	return p
}

func TestR63HostPRE2GravityLifecycle(t *testing.T) {
	t.Run("legacy_plain_anchor_and_global_f", func(t *testing.T) {
		ctx := context.Background()
		p := r63HostGravityPrepared(t, "r63-gravity-anchor")
		owner, tick := r36HostOwner(t)
		doc, err := owner.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		clock := r33AppClock(t, p)
		object := p.Scene.Objects[0]
		cold := doc.objects.get(object.ID)
		if cold.pre2VisibilityF || cold.ribbonAnchored || !cold.first || doc.hasPreparedModels() {
			t.Fatal("R63冷实例提前置F／锚或制造Game prepared状态")
		}
		first := r36HostStep(t, owner, tick, doc, clock, 0)
		current := doc.objects.get(object.ID)
		if first.PRE2 == nil || !current.pre2VisibilityF || !current.ribbonAnchored || current.ribbonAnchor != clock.objects[object.ID] || current.ribbonGlobalRevision != clock.ribbonGlobalRevision || current.first {
			t.Fatal("R63 Legacy0首次成功没有接纳共享preF和真实锚")
		}
		info := first.PRE2.Info()
		stamp := mdx.RibbonFrameStamp{DocID: info.DocID, Revision: info.Revision, TerrainOrder: info.TerrainOrder, SimulationRevision: info.SimulationRevision, SampleSerial: info.SampleSerial, PosePublishSerial: info.PosePublishSerial, CameraRevision: info.CameraRevision}
		plan, err := owner.planRibbonFrame(doc, clock, stamp, true)
		if err != nil || plan.work != 144 {
			t.Fatal("R63无Ribbon早返前未按真实绑定预付一次144工作", err)
		}
		oldAnchor := current.ribbonAnchor
		sought := r37HostSeek(t, owner, tick, doc, clock, object, 1000)
		current = doc.objects.get(object.ID)
		if !current.pre2VisibilityF || current.ribbonAnchor == oldAnchor || current.ribbonAnchor != clock.objects[object.ID] || sought.PosePublishSerial <= first.PosePublishSerial {
			t.Fatal("R63真实seek后没有重新接纳普通Legacy0控制锚和F")
		}
		beforeGlobal := current.ribbonGlobalRevision
		global := uint32(3000)
		if !r36HostControl(t, clock, PlaybackControl{GlobalElapsedMS: &global}) || clock.ribbonGlobalRevision == beforeGlobal {
			t.Fatal("R63真实global控制未改变控制代")
		}
		changed := r36HostStep(t, owner, tick, doc, clock, 0)
		current = doc.objects.get(object.ID)
		if !current.pre2VisibilityF || current.ribbonGlobalRevision != clock.ribbonGlobalRevision || current.ribbonAnchor != clock.objects[object.ID] || changed.GlobalElapsedMS != global || changed.PosePublishSerial <= sought.PosePublishSerial {
			t.Fatal("R63 Legacy0的global控制代未在成功pose接纳")
		}
		continued := r36HostStep(t, owner, tick, doc, clock, 0)
		if next := doc.objects.get(object.ID); !next.pre2VisibilityF || next.ribbonAnchor != current.ribbonAnchor || next.ribbonGlobalRevision != current.ribbonGlobalRevision || continued.PosePublishSerial <= changed.PosePublishSerial || first.PRE2.Info() != info {
			t.Fatal("R63同锚续F或旧冻结输入发生改变")
		}
	})
	t.Run("abort_retry_warm_and_cold", func(t *testing.T) {
		ctx := context.Background()
		p := r63HostGravityPrepared(t, "r63-gravity-warm")
		owner, tick := r36HostOwner(t)
		doc, clock, _ := r36HostInstall(t, owner, tick, p)
		object := p.Scene.Objects[0]
		accepted := r37HostSeek(t, owner, tick, doc, clock, object, 1000)
		before, bundle, system := doc.objects.get(object.ID), doc.lastBundle, owner.system
		pose, random := owner.poseSerial, r8AppPeek(t, owner.random)
		info := accepted.PRE2.Info()
		emitter, err := accepted.PRE2.Emitter(0)
		if err != nil || doc.hasPreparedModels() || !before.pre2VisibilityF {
			t.Fatal("R63重送前态不是已接纳Legacy0实例", err)
		}
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		_, _, err = owner.publishEffects(canceled, doc, clock, r13EffectView(t), time.Unix(400, 0))
		if !errors.Is(err, context.Canceled) || owner.system != system || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random || doc.lastBundle != bundle || !reflect.DeepEqual(doc.objects.get(object.ID), before) {
			t.Fatal("R63预算失败改变已接纳根／F／锚／随机", err)
		}
		if err = owner.modelFrameResult(ctx, doc, accepted, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		retry := r36HostStep(t, owner, tick, doc, clock, 0)
		if retry.PRE2 != accepted.PRE2 || retry.SampleSerial != accepted.SampleSerial || retry.PosePublishSerial != accepted.PosePublishSerial || doc.lastBundle != bundle || !bundle.pending || owner.system != system || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random || !reflect.DeepEqual(doc.objects.get(object.ID), before) {
			t.Fatal("R63纯Legacy0已接纳快返推进了pose／F／hint或随机")
		}
		if err = owner.modelFrameResult(ctx, doc, retry, nil); err != nil {
			t.Fatal(err)
		}
		warm, err := owner.installEffects(ctx, p, doc, nil)
		if err != nil || warm != doc || doc.reframe || owner.system != system || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random || !reflect.DeepEqual(doc.objects.get(object.ID), before) {
			t.Fatal("R63同Doc暖重绑重建实例／重采样或误入prepared重封", err)
		}
		coldPrepared := r63HostGravityPrepared(t, "r63-gravity-cold")
		cold, err := owner.installEffects(ctx, coldPrepared, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		coldModel := cold.objects.get(object.ID)
		if coldModel.key == before.key || coldModel.key.DocID != coldPrepared.Scene.DocID || coldModel.pre2VisibilityF || coldModel.ribbonAnchored || !coldModel.first {
			t.Fatal("R63新Doc没有经真实Clone得到冷实例／冷F")
		}
		coldInput := r36HostStep(t, owner, tick, cold, r33AppClock(t, coldPrepared), 0)
		if coldInput.DocID != coldPrepared.Scene.DocID || !cold.objects.get(object.ID).pre2VisibilityF || !reflect.DeepEqual(doc.objects.get(object.ID), before) || accepted.PRE2.Info() != info {
			t.Fatal("R63冷实例首次成功串写旧Doc或旧冻结输入")
		}
		oldEmitter, err := accepted.PRE2.Emitter(0)
		if err != nil || !reflect.DeepEqual(oldEmitter, emitter) {
			t.Fatal("R63候选／重送／暖冷建改写旧冻结emitter正文", err)
		}
	})
}

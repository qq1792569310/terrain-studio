package app

import (
	"context"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 此受信Prepared夹具复用R16合法BONE／GEOS／PRE2／RIBB源；真实资源producer由sceneimport主另验。
func TestR29EffectsMaterialDomainCrossSourceAndWarmRecovery(t *testing.T) {
	ctx := context.Background()
	process := r8AppProcess(t)
	ticks := &r16AppTicks{}
	owner, err := newProcessRuntimeWithTicks(process, &ribbonTickSource{read: ticks.read})
	if err != nil {
		t.Fatal(err)
	}
	p := r16AppPrepared(t, "r29-domains", true, true, true, false)
	source := r16AppSource(true, true, true)
	options := mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8}
	legacy := p.Scene.Models[0]
	game := legacy
	game.Definition, err = mdx.CompileClassic(source, options, mdx.ClassicMaterialGameD3D9)
	if err != nil || game.Definition == nil {
		t.Fatal("同源Game定义未准备：", err)
	}
	li, gi := legacy.Definition.Info(), game.Definition.Info()
	if li.MaterialDomain != mdx.ClassicMaterialLegacy || gi.MaterialDomain != mdx.ClassicMaterialGameD3D9 || li.SharedKey != gi.SharedKey || li.Key == gi.Key || legacy.PRE2 == nil || legacy.Ribbon == nil || legacy.PRE2.Info().EmitterCount != 1 {
		t.Fatal("夹具未形成真实共同动画与不同材质定义")
	}
	game.Key[0] ^= 1
	game.SourceKey = render.GameClassicMaterialSourceKey(legacy.SourceKey)
	if game.Key == legacy.Key || game.SourceKey == legacy.SourceKey || game.RuntimeSourceKey != legacy.RuntimeSourceKey {
		t.Fatal("受信夹具的完整来源与物理源边界错误")
	}
	p.Scene.Models = append(p.Scene.Models, game)
	second := p.Scene.Objects[0]
	second.ID = render.ObjectID{Slot: 1, Generation: 1}
	second.Asset, second.ModelSourceKey = game.Key, game.SourceKey
	p.Scene.Objects = append(p.Scene.Objects, second)

	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal("双域同物理源未完成真实效果构造：", err)
	}
	if len(owner.prototypes) != 1 || owner.system.Cost().PrototypeCount != 1 || owner.system.Cost().ModelCount != 2 || len(doc.objects) != 2 {
		t.Fatal("两个材质域重复了物理原型或漏实例", owner.system.Cost())
	}
	prototype := owner.prototypes[legacy.RuntimeSourceKey]
	if prototype.Definition == nil || prototype.Ribbon == nil || prototype.RibbonDefinition == nil || prototype.Definition.Info().Key != legacy.PRE2.Info().Key || prototype.RibbonDefinition.Info().Key != legacy.Ribbon.Info().Key {
		t.Fatal("PRE2和RIBB没有登记到同一实际源原型")
	}
	firstModel, secondModel := doc.objects[p.Scene.Objects[0].ID], doc.objects[second.ID]
	if firstModel.ribbon == nil || secondModel.ribbon == nil || firstModel.ribbon == secondModel.ribbon || firstModel.key.ModelInstanceID == secondModel.key.ModelInstanceID {
		t.Fatal("两个实例没有从共同原型独立clone")
	}
	// 一个PRE2原型和两个实例各消费两次Next15；窥视操作本身回滚。
	state := uint32(1)
	for range 7 {
		state = state*214013 + 2531011
	}
	if got, want := r8AppPeek(t, process), (state>>16)&0x7fff; got != want {
		t.Fatal("跨域构造改变了六次CRT随机消费：", got, want)
	}
	clock := r13EffectClock(t, p)
	frame, _ := r16AppFrame(t, owner, doc, clock, time.Unix(100, 0))
	if frame.PRE2 == nil || frame.Ribbon == nil || frame.PRE2.EmitterCount() != 2 {
		t.Fatal("双实例未产生共同效果发布")
	}
	for n, object := range p.Scene.Objects {
		asset := p.Scene.Models[n]
		publication, e := frame.ModelPublications.ResolveModelPublication(object.ID, asset.Key)
		if e != nil {
			t.Fatal("实例缺少真实共同publication：", n, e)
		}
		sample, e := asset.Definition.NewSampler().Sample(publication.ClassicInput(255))
		if e != nil || sample.Definition != asset.Definition.Info().Key {
			t.Fatal("共同pose无法按各自完整材质定义采样：", n, e)
		}
	}
	beforeRandom, beforeTicks := r8AppPeek(t, process), ticks.calls
	beforeFirst, beforeSecond := doc.objects[p.Scene.Objects[0].ID].ribbon, doc.objects[second.ID].ribbon
	beforeBundle := doc.lastBundle.input.Ribbon
	fresh := *p
	fresh.Scene = p.Scene
	fresh.Scene.Models = append([]render.ModelAsset(nil), p.Scene.Models...)
	fresh.Scene.Objects = append([]render.Object(nil), p.Scene.Objects...)
	warm, err := owner.installEffects(ctx, &fresh, doc, nil)
	if err != nil || warm != doc || warm.objects[p.Scene.Objects[0].ID].ribbon != beforeFirst || warm.objects[second.ID].ribbon != beforeSecond || warm.lastBundle.input.Ribbon != beforeBundle || ticks.calls != beforeTicks || r8AppPeek(t, process) != beforeRandom {
		t.Fatal("同Doc暖恢复重建原型／实例、改旧环或推进时钟／随机：", err)
	}
	bad := fresh
	bad.Scene = fresh.Scene
	bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
	bad.Scene.Models[1].Definition = legacy.Definition
	if _, err = owner.installEffects(ctx, &bad, doc, nil); err == nil || doc.objects[p.Scene.Objects[0].ID].ribbon != beforeFirst || doc.objects[second.ID].ribbon != beforeSecond || doc.lastBundle.input.Ribbon != beforeBundle || ticks.calls != beforeTicks || r8AppPeek(t, process) != beforeRandom {
		t.Fatal("同Doc错域定义未拒绝或污染已接受状态：", err)
	}
	// 已发布的Active实例先退休并保其冷正文，Held实例才同步释放。
	published := make(map[uint64]mdx.PRE2EmitterSnapshot, frame.PRE2.EmitterCount())
	for n := 0; n < frame.PRE2.EmitterCount(); n++ {
		emitter, e := frame.PRE2.Emitter(n)
		if e != nil || emitter.Retired || emitter.DefinitionKey != legacy.PRE2.Info().Key || published[emitter.ModelInstanceID].ModelInstanceID != 0 {
			t.Fatal("退休前共同发布的实例身份不同：", e)
		}
		published[emitter.ModelInstanceID] = emitter
	}
	if err = owner.retireEffects(ctx, doc); err != nil {
		t.Fatal("文档效果退休失败：", err)
	}
	if _, present := owner.documents[doc.docID]; present || len(owner.prototypes) != 0 || owner.system.Cost().PrototypeCount != 0 {
		t.Fatal("最后文档退出后仍持有文档或原型目录")
	}
	active := uint64(0)
	for _, model := range []effectModel{firstModel, secondModel} {
		emitter, found := published[model.key.ModelInstanceID]
		if !found || emitter.Generation != model.key.Generation {
			t.Fatal("退休前发射器未绑定实际clone")
		}
		refs := owner.system.ModelReferences(model.key)
		record, retained := owner.retained[model.key]
		if emitter.RuntimeFlags&0x800 != 0 {
			active++
			if refs != 1 || !retained || record.asset.Key != model.asset.key || record.asset.SourceKey != model.asset.source || record.runtimeDefinition == nil || record.runtimeDefinition.Info().Key != legacy.PRE2.Info().Key || len(record.textures) == 0 {
				t.Fatal("活动退休未保本实例真实来源和冷正文")
			}
		} else if refs != 0 || retained {
			t.Fatal("未活动实例没有即时退休")
		}
	}
	if cost := owner.system.Cost(); cost.EmitterCount != active || cost.ModelCount != active || uint64(len(owner.retained)) != active {
		t.Fatal("退休引用与真实活动实例数不符：", cost, active)
	}
	// 进程全局步进承担Active尾部寿命，不能把Doc退出冒成立即清空系统。
	now := time.Unix(100, 0)
	stamp := mdx.PRE2ClockStamp{DocID: "r29-retirement"}
	for n := 0; n <= 12; n++ {
		if err = owner.globalStep(ctx, now.Add(time.Duration(n)*time.Second), false, stamp); err != nil {
			t.Fatal("退休效果全局步进失败：", err)
		}
	}
	if len(owner.retained) != 0 || owner.system.Cost().EmitterCount != 0 || owner.system.Cost().ModelCount != 0 || r8AppPeek(t, process) != beforeRandom {
		t.Fatal("尾部寿命结束后未释放引用或改变CRT：", owner.system.Cost())
	}
	if bytes, e := owner.coldQuote(nil); e != nil || bytes != 0 {
		t.Fatal("尾部释放后仍持有冷资源：", bytes, e)
	}
	if err = owner.Close(); err != nil {
		t.Fatal(err)
	}
	if !owner.closed.Load() || owner.system != nil || owner.prototypes != nil || owner.retained != nil {
		t.Fatal("进程owner结束时未释放系统")
	}
}

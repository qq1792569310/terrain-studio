package app

import (
	"context"
	"slices"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// R84父的SPN键500分别改接R16 GEOS＋三RIBB／纯三RIBB子模型（Stand[0,2000]，无PRE2）。expected事前冻结：
// t=600越键出生但本帧不画（ribbon未预报价）；t=700起子实例进派生、RIBB快照与提交名单，绑定可解析；
// 重送保留；t=2700展开2100>2000退休，快照不再含该实例。
func r88bAppPrepared(t *testing.T, geometry bool) (*sceneimport.Prepared, render.ModelAsset) {
	t.Helper()
	p := r84AppPrepared(t)
	ribbon := r16AppPrepared(t, "r88b", false, geometry, true, false)
	child := ribbon.Scene.Models[0]
	p.Scene.Models = append(p.Scene.Models, child)
	p.Scene.Textures = append(p.Scene.Textures, ribbon.Scene.Textures...)
	parent := p.Scene.Models[0]
	resources := append([]render.EventResourceBinding(nil), parent.EventResources...)
	for n := range resources {
		if resources[n].Kind == mdx.EventSpawn {
			resources[n].Asset, resources[n].SourceKey = child.Key, child.SourceKey
		}
	}
	parent.EventResources = resources
	p.Scene.Models[0] = parent
	return p, child
}

func r88bRibbonModels(t *testing.T, in render.ModelFrameInput) map[uint64]mdx.RibbonModelSnapshot {
	t.Helper()
	out := map[uint64]mdx.RibbonModelSnapshot{}
	for i := 0; i < in.Ribbon.ModelCount(); i++ {
		m, err := in.Ribbon.Model(i)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err = in.RibbonBindings.ResolveRibbonBinding(m.Key.ModelInstanceID); err != nil {
			t.Fatal("RIBB快照模型缺可信绑定", m.Key, err)
		}
		out[m.Key.ModelInstanceID] = m
	}
	// 渲染侧闭合：提交名单与派生RIBB子实例都必须在快照中。
	for _, d := range in.RibbonDrawModels {
		if m, ok := out[d.ModelInstanceID]; !ok || m.Key.Generation != d.Generation {
			t.Fatal("RIBB提交名单不在快照中", d)
		}
	}
	return out
}

func TestR88bEventSpawnRibbonChild(t *testing.T) {
	for _, variant := range []struct {
		name     string
		geometry bool
	}{{"GEOS与RIBB", true}, {"纯RIBB", false}} {
		t.Run(variant.name, func(t *testing.T) {
			ctx := context.Background()
			owner, err := NewProcessRuntime(r8AppProcess(t))
			if err != nil {
				t.Fatal(err)
			}
			p, child := r88bAppPrepared(t, variant.geometry)
			if (child.Definition != nil) != variant.geometry || child.PRE2 != nil || child.Ribbon == nil {
				t.Fatal("SPN变体未到独立指定的纯/混资源前提")
			}
			doc, err := owner.installEffects(ctx, p, nil, nil)
			if err != nil {
				t.Fatal("带RIBB SPN子模型的父未进入效果目录", err)
			}
			clock, view := r13EffectClock(t, p), r13EffectView(t)
			now := time.Unix(500, 0)
			publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
				t.Helper()
				clock.timelineUS = ms * 1000
				// 非普通RIBB按宿主轮增量推进（同附件child），每帧先开宿主轮。
				at := now.Add(time.Duration(ms) * time.Millisecond)
				if e := owner.beginHostRound(ctx, at); e != nil {
					t.Fatal(e)
				}
				in, status, e := owner.publishEffects(ctx, doc, clock, view, at)
				if e != nil {
					t.Fatal("事件发布", ms, e)
				}
				return in, status
			}
			spawned := func(in render.ModelFrameInput) []render.DerivedModelFrame {
				var out []render.DerivedModelFrame
				for _, m := range in.DerivedModels {
					if m.Asset == child.Key && m.SourceKey == child.SourceKey {
						out = append(out, m)
					}
				}
				return out
			}
			publish(0)
			publish(300)
			f3, status := publish(600)
			if status.EventSpawns != 1 || status.EventCounters.Spawned != 1 || len(spawned(f3)) != 0 {
				t.Fatal("出生帧应只建实例不画", status.EventCounters, len(spawned(f3)))
			}
			f4, status := publish(700)
			kids := spawned(f4)
			if status.EventSpawns != 1 || len(kids) != 1 {
				t.Fatal("RIBB SPN子实例下一帧未画", status.EventSpawns, len(kids))
			}
			kid := kids[0]
			if kid.World != ([16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 100, 50, 200, 1}) || kid.Publication == nil || kid.Time.Sequence != 0 || kid.Time.FrameMS < 0 || kid.Time.FrameMS > 2000 {
				t.Fatal("RIBB SPN子实例世界／发布／时基不符", kid.World, kid.Publication == nil, kid.Time)
			}
			models := r88bRibbonModels(t, f4)
			if m, ok := models[kid.ModelInstanceID]; !ok || !m.SubmitEnabled || m.Key.Generation != kid.Generation {
				t.Fatal("RIBB SPN子实例未进快照或未提交", ok)
			}
			// 留住旧快照的当时值只核只读稳定；数值与时间线预期仍使用上方独立字面断言。
			oldModel := models[kid.ModelInstanceID]
			oldEmitter, err := f4.Ribbon.Emitter(int(oldModel.EmitterFirst))
			if err != nil {
				t.Fatal("SPN旧快照没有首发射器", err)
			}
			if !slices.Contains(f4.RibbonDrawModels, render.RibbonModelIdentity{ModelInstanceID: kid.ModelInstanceID, Generation: kid.Generation}) {
				t.Fatal("RIBB SPN子实例未进提交名单")
			}
			if a, s, e := f4.RibbonBindings.ResolveRibbonBinding(kid.ModelInstanceID); e != nil || a != child.Key || s != child.SourceKey {
				t.Fatal("RIBB SPN子实例绑定不符", e)
			}
			if !status.Ribbon.Present || status.Ribbon.Runtime.EmitterCount < 3 {
				t.Fatal("RIBB运行状态未计SPN子实例", status.Ribbon)
			}
			f5, _ := publish(1200)
			if k := spawned(f5); len(k) != 1 || k[0].Time.FrameMS <= kid.Time.FrameMS {
				t.Fatal("RIBB SPN子实例时基未推进", k)
			}
			r88bRibbonModels(t, f5)
			// 同Doc暖恢复只重送：RIBB子实例不pose重发布后仍在快照与提交名单。
			warm, err := owner.installEffects(ctx, p, doc, nil)
			if err != nil || warm != doc || !doc.reframe {
				t.Fatal("同Doc暖恢复未进入重送", err)
			}
			again, _ := publish(1200)
			if _, ok := r88bRibbonModels(t, again)[kid.ModelInstanceID]; !ok || len(spawned(again)) != 1 || spawned(again)[0].Publication == nil {
				t.Fatal("重送丢失RIBB SPN子实例")
			}
			doc.lastBundle.pending = false
			f6, status := publish(2700)
			if _, ok := r88bRibbonModels(t, f6)[kid.ModelInstanceID]; ok || len(spawned(f6)) != 0 || slices.Contains(f6.RibbonDrawModels, render.RibbonModelIdentity{ModelInstanceID: kid.ModelInstanceID, Generation: kid.Generation}) {
				t.Fatal("RIBB SPN子实例播完未退休", status.EventSpawns)
			}
			if r88bRibbonModels(t, f4)[kid.ModelInstanceID] != oldModel {
				t.Fatal("SPN后续发布/重送/退休改写旧模型快照")
			}
			if emitter, err := f4.Ribbon.Emitter(int(oldModel.EmitterFirst)); err != nil || emitter != oldEmitter {
				t.Fatal("SPN后续发布/重送/退休改写旧发射器快照", err)
			}
			if err = owner.retireEffects(ctx, doc); err != nil {
				t.Fatal("Doc关闭未覆盖RIBB SPN", err)
			}
		})
	}
}

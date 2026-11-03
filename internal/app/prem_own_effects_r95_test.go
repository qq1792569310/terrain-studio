package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 独立输入：父World为War3 T(100,200,300)·S(2,3,4)，发射pivot X10，速度0。
// Rate在0/500/1500为4/0/4，Life1；250ms只生一槽，其世界固定(120,200,300)。
// 子实例不继承父RGB(17,61,111)/Opacity128，附件KATV.5应独立得127而非63。
func r95PREMPrepared(t *testing.T, tree bool) (*sceneimport.Prepared, render.ModelAsset, render.ModelAsset) {
	t.Helper()
	p := r79AppPrepared(t)
	binding := p.Scene.Models[1].Textures[0]
	asset := func(name, source string) render.ModelAsset {
		c := r79AppCompile(t, source)
		m := render.ModelAsset{Key: sha256.Sum256([]byte(source)), SourceKey: sha256.Sum256([]byte(name + "-logical")), RuntimeSourceKey: sha256.Sum256([]byte(name + "-runtime")), NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: c.NodePose, Definition: c.Classic, PRE2: c.PRE2, Ribbon: c.Ribbon, Attachments: c.Attachments, PREM: c.PREM, Lights: c.Lights, Events: c.Events}
		if c.Classic != nil {
			m.Textures = []render.ModelTextureBinding{binding}
		}
		if c.PRE2 != nil {
			m.VisibilityDomain = mdx.PRE2VisibilityGame
			m.PRE2Textures = []render.PRE2TextureBinding{{SourceOrdinal: 0, Binding: binding}}
		}
		if c.Ribbon != nil {
			m.RibbonVisibilityDomain, m.RibbonScalarDomain, m.RibbonTextureSlotDomain = mdx.RIBBVisibilityGame, mdx.RIBBScalarGame, mdx.RIBBTextureSlotGame
			for n := uint32(0); n < 3; n++ {
				m.RibbonTextures = append(m.RibbonTextures, render.RibbonTextureBinding{SourceOrdinal: n, LayerOrdinal: 0, Binding: binding})
			}
		}
		return m
	}
	childSource := strings.Replace(string(r16AppSource(true, false, true)), `Sequences 1 { Anim "Stand" { Interval {0,2000}, } }`, `Sequences 2 { Anim "Stand" { Interval {100,2100}, } Anim "Stand 2" { Interval {3000,5000}, } }`, 1)
	leaf := render.ModelAsset{}
	if tree {
		childSource = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,4000}, NonLooping, } }
Attachment "socket" { ObjectId 0, Path "R95/Leaf.mdl", AttachmentID 1, Translation 1 { DontInterp, 0:{5,0,0}, } Visibility 1 { DontInterp, 0:0.5, } }
ParticleEmitter "nested" { ObjectId 1, EmitterUsesMDL, static EmissionRate 4, static Gravity 0, static Longitude 0, static Latitude 0,
 Particle { static LifeSpan 1, static InitVelocity 0, Path "R95/Leaf.mdl", } }
Light "green" { ObjectId 2, Omnidirectional, static Color {0,1,0}, static Intensity 10, static AmbColor {0,0,0}, static AmbIntensity 0, }
EventObject "UBRLUBR1" { ObjectId 3, EventTrack 1 {0,} }
PivotPoints 4 { {10,0,0},{0,7,0},{0,0,9},{0,0,0}, }`
		leaf = asset("r95-leaf", r79AppChild+` EventObject "UBRLUBR1" { ObjectId 0, EventTrack 1 {0,} } PivotPoints 1 { {0,0,0}, }`)
	}
	child := asset("r95-child", childSource)
	parent := asset("r95-parent", `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,4000}, NonLooping, } }
ParticleEmitter "root" { ObjectId 0, EmitterUsesMDL, EmissionRate 3 { DontInterp, 0:4, 500:0, 1500:4, }
 static Gravity 0, static Longitude 0, static Latitude 0, Particle { static LifeSpan 1, static InitVelocity 0, Path "R95/Child.mdl", } }
PivotPoints 1 { {10,0,0}, }`)
	parent.PREMModels = []render.PREMModelBinding{{SourceOrdinal: 0, Asset: child.Key, SourceKey: child.SourceKey}}
	p.Scene.DocID = "r95-own-fx"
	p.Scene.Models = []render.ModelAsset{parent, child}
	if tree {
		child.AttachmentModels = []render.AttachmentModelBinding{{SourceOrdinal: 0, Asset: leaf.Key, SourceKey: leaf.SourceKey}}
		child.PREMModels = []render.PREMModelBinding{{SourceOrdinal: 0, Asset: leaf.Key, SourceKey: leaf.SourceKey}}
		// 同一真实资源同时作普通对象与PREM下树：只普通根允许原可视callback。
		events := r84AppPrepared(t).Scene.Models[0].EventResources[0]
		child.EventResources, leaf.EventResources = []render.EventResourceBinding{events}, []render.EventResourceBinding{events}
		p.Scene.Models = []render.ModelAsset{parent, child, leaf}
		ordinary := p.Scene.Objects[0]
		ordinary.ID.Slot, ordinary.Asset, ordinary.ModelSourceKey = 1, leaf.Key, leaf.SourceKey
		ordinary.World[12] = -1000
		p.Scene.Objects = append(p.Scene.Objects, ordinary)
		p.Scene.Textures = append(p.Scene.Textures, r84AppPrepared(t).Scene.Textures...)
	}
	p.Scene.Objects[0].Asset, p.Scene.Objects[0].ModelSourceKey = parent.Key, parent.SourceKey
	p.Scene.Objects[0].World = [16]float32{2, 0, 0, 0, 0, 4, 0, 0, 0, 0, 3, 0, 100, 300, 200, 1}
	p.Scene.Objects[0].Appearance = render.ModelAppearance{DefinitionRGB: [3]byte{17, 61, 111}, Opacity: 128, EffectiveScale: [3]float32{2, 4, 3}}
	return p, child, leaf
}

func TestR95PREMOwnEffectsLifecycle(t *testing.T) {
	ctx := context.Background()
	for _, tree := range []bool{false, true} {
		name := "纯PRE2与RIBB"
		if tree {
			name = "纯附件嵌套PREM及灯"
		}
		t.Run(name, func(t *testing.T) {
			owner := r16AppOwner(t, &r16AppTicks{})
			t.Cleanup(func() {
				if err := owner.Close(); err != nil {
					t.Error(err)
				}
			})
			p, child, leaf := r95PREMPrepared(t, tree)
			if child.Definition != nil || !tree && (child.PRE2 == nil || child.Ribbon == nil) || tree && (child.Attachments == nil || child.PREM == nil || child.Lights == nil) {
				t.Fatal("夹具必须由公开Game编译得到无GEOS自身FX源")
			}
			doc, err := owner.installEffects(ctx, p, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if owner.documents[doc.docID] == doc {
					if err := owner.retireEffects(ctx, doc); err != nil {
						t.Error(err)
					}
				}
			})
			clock, view := r13EffectClock(t, p), r13EffectView(t)
			now := time.Unix(1900, 0)
			// 此夹具此前只发表pose：首个globalStep只立墙钟基点，不执行Step或抽随机。
			initialStamp := mdx.PRE2ClockStamp{DocID: doc.docID, Revision: doc.revision, TerrainOrder: doc.terrainOrder, SimulationRevision: clock.revision, SampleSerial: clock.lastSerial, StepSerial: owner.stepSerial, PosePublishSerial: owner.poseSerial, CameraRevision: view.Revision}
			if err := owner.globalStep(ctx, now, false, initialStamp); err != nil {
				t.Fatal(err)
			}
			publish := func(ms, timeline int64) (render.ModelFrameInput, EffectSnapshot) {
				t.Helper()
				// 来源为既有R84/R92e夹具的呈现ack，下一调用进入真pose；不冒GPU证明。
				if doc.lastBundle != nil {
					doc.lastBundle.pending = false
				}
				clock.timelineUS = timeline * 1000
				at := now.Add(time.Duration(ms) * time.Millisecond)
				if err := owner.beginHostRound(ctx, at); err != nil {
					t.Fatal(err)
				}
				in, status, err := owner.publishEffects(ctx, doc, clock, view, at)
				if err != nil {
					t.Fatal("PREM自身树发布", ms, err)
				}
				return in, status
			}
			publish(0, 0)
			birth, status := publish(250, 250)
			children := r79Particles(birth, child)
			if len(children) != 1 || children[0].Generation != 1 || children[0].World != ([16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 120, 300, 200, 1}) || children[0].Appearance.DefinitionRGB != ([3]byte{255, 255, 255}) || children[0].Appearance.Opacity != 255 || children[0].NodePose == nil || children[0].NodePose.Info().SampleSerial != birth.SampleSerial {
				t.Fatal("首物化同帧身份／非零pivot／中性外观不符", children)
			}
			firstID := children[0].ModelInstanceID
			heldPose := children[0].NodePose.Info()
			if tree {
				attached := r79Particles(birth, leaf)
				if status.PREMEmitters != 2 || status.AttachmentInstances != 1 || status.DrawnAttachmentInstances != 1 || len(attached) != 1 || attached[0].World != ([16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 135, 300, 200, 1}) || attached[0].Appearance.Opacity != 127 || attached[0].Appearance.DefinitionRGB != ([3]byte{255, 255, 255}) || len(birth.LocalLights) != 1 {
					t.Fatal("自身ATCH／嵌套PREM／LIGHT没进同帧或继承了父alpha", status, attached, birth.LocalLights)
				}
				if status.EventCounters.Fired != 1 || status.EventCounters.SplatsCreated != 1 {
					t.Fatal("PREM自身或其附件误注册了可视callback", status.EventCounters)
				}
				grown, after := publish(500, 500)
				particles := r79Particles(grown, leaf)
				if len(particles) != 2 || after.PREMLiveParticles != 2 || after.EventCounters.Fired != 1 || after.AttachmentInstances != 1 {
					t.Fatal("嵌套PREM没沿共用候选出生或同源callback隔离失效", after, particles)
				}
				if particles[0].World != ([16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 120, 300, 207, 1}) && particles[1].World != ([16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 120, 300, 207, 1}) {
					t.Fatal("下层PREM没有使用自己的非零pivot")
				}
				// 普通根作者sync必须保留已物化的PREM附件ID；移动并不把旧粒子绑回父身上。
				beforeID := attached[0].ModelInstanceID
				change := render.ChangeSet{DocID: doc.docID, BaseRevision: doc.revision, Revision: doc.revision + 1, Updated: []render.ObjectUpdate{{Before: p.Scene.Objects[0], After: p.Scene.Objects[0]}}}
				if err := owner.maintainEffects(ctx, doc, change); err != nil {
					t.Fatal(err)
				}
				if len(doc.attachments) != 1 {
					t.Fatal("作者sync丢PREM附件")
				}
				for _, instance := range doc.attachments {
					if instance.model.key.ModelInstanceID != beforeID || !instance.prem {
						t.Fatal("作者sync重构或丢来源标记")
					}
				}
				return
			}
			if children[0].Publication == nil || !slices.Contains(birth.PRE2DrawModels, render.PRE2ModelIdentity{ModelInstanceID: firstID, Generation: 1}) || !slices.Contains(birth.RibbonDrawModels, render.RibbonModelIdentity{ModelInstanceID: firstID, Generation: 1}) {
				t.Fatal("同出生帧缺PRE2/RIBB实际可信提交")
			}
			// 无粒子Step：PRE2原型＋实例两emitter，4096+2×256；一个普通根256、两个binding各128。
			if status.FrozenBytes != 5120 {
				t.Fatal("晚生实际目录冻结收据不符", status.FrozenBytes)
			}
			models := r88bRibbonModels(t, birth)
			oldRibbon := models[firstID]
			if !oldRibbon.SubmitEnabled || oldRibbon.EmitterCount != 3 || children[0].Publication.Info().VisualFrameMS != children[0].Time.FrameMS {
				t.Fatal("出生delta0不能变成整模型迟一帧", oldRibbon)
			}
			wordAfterBirth := r8AppPeek(t, owner.random)
			// MSVCRT种子1：Spawn三词、一个PRE2 prototype/instance各两词、Picker两词，共9词。
			// RIBB构造不借CRT；复生只用Spawn＋Picker五词，不重抽这四个构造词。
			draws := r79LCG(32)
			starts := [2]int32{100, 3000}
			firstStart := starts[int(float32(2)*(float32(draws[8])/32768))]
			if wordAfterBirth != draws[9] || children[0].Time.FrameMS != firstStart {
				t.Fatal("首次构造与Picker原随机顺序／首帧Start不符", children[0].Time, wordAfterBirth)
			}
			grown, _ := publish(500, 500)
			grownChild := r79Particles(grown, child)[0]
			if grownChild.Time.FrameMS != children[0].Time.FrameMS+250 {
				t.Fatal("ownFX钟未沿出生锚推进")
			}
			clock.paused = true
			paused, _ := publish(750, 500)
			clock.paused = false
			pausedChildren := r79Particles(paused, child)
			if len(pausedChildren) != 1 || pausedChildren[0].Time != grownChild.Time || paused.PosePublishSerial <= grown.PosePublishSerial || pausedChildren[0].Publication == nil || r8AppPeek(t, owner.random) != wordAfterBirth {
				t.Fatal("真pause零dt丢活树、重新积分或抽随机")
			}
			if _, err := owner.installEffects(ctx, p, doc, nil); err != nil {
				t.Fatal(err)
			}
			again, _ := publish(750, 500)
			if k := r79Particles(again, child); len(k) != 1 || k[0].Time != pausedChildren[0].Time || again.SampleSerial <= paused.SampleSerial || k[0].Publication.Info().LastPoseStamp != pausedChildren[0].Publication.Info().LastPoseStamp || r8AppPeek(t, owner.random) != wordAfterBirth {
				t.Fatal("重送未保树／只换帧头")
			}
			// 暖重送恢复了暂停包的paused=true；下一次真pose前显式恢复播放。
			clock.paused = false
			publish(1000, 750)
			dead, deadStatus := publish(1250, 1000)
			if len(r79Particles(dead, child)) != 0 || len(dead.PRE2DrawModels) != 0 || len(dead.RibbonDrawModels) != 0 || deadStatus.PREMLiveParticles != 0 || owner.system.Cost().ModelCount != 1 {
				t.Fatal("死槽仍draw或提前退休FX", deadStatus)
			}
			var retained premSlot
			for _, e := range doc.prem {
				if len(e.slots) != 1 || len(e.free) != 1 {
					t.Fatal("死槽实例未保留")
				}
				retained = e.slots[0]
			}
			if retained.model.key.ModelInstanceID != firstID || retained.model.key.Generation != 1 || retained.model.ribbon == nil {
				t.Fatal("死槽改ID／代或丢RIBB根")
			}
			publish(1500, 1250)
			nextModel, nextPrototype := owner.nextModel, owner.nextPrototype
			reborn, _ := publish(1750, 1500)
			kids := r79Particles(reborn, child)
			if len(kids) != 1 || kids[0].ModelInstanceID != firstID || kids[0].Generation != 1 || owner.nextModel != nextModel || owner.nextPrototype != nextPrototype || owner.system.Cost().ModelCount != 1 {
				t.Fatal("复生重新construct／换代或丢首帧", kids)
			}
			if kids[0].Time.FrameMS != starts[int(float32(2)*(float32(draws[13])/32768))] || r8AppPeek(t, owner.random) != draws[14] {
				t.Fatal("复生补死期dt／重构抽seed而非新序列Start", kids[0].Time)
			}
			counts, err := owner.ribbonCounts()
			if err != nil || counts.EmitterCount != 6 {
				t.Fatal("prototype＋一个物化槽三RIBB没有完整计账", counts, err)
			}
			// alpha0仍沿原父门隐藏draw；子自身255不应令未提交模型漏进RIBB快照。
			hidden := p.Scene.Objects[0]
			hidden.Appearance.Opacity = 0
			change := render.ChangeSet{DocID: doc.docID, BaseRevision: doc.revision, Revision: doc.revision + 1, Updated: []render.ObjectUpdate{{Before: p.Scene.Objects[0], After: hidden}}}
			if err := owner.maintainEffects(ctx, doc, change); err != nil {
				t.Fatal(err)
			}
			invisible, _ := publish(1751, 1501)
			if len(r79Particles(invisible, child)) != 0 || len(invisible.PRE2DrawModels) != 0 || len(invisible.RibbonDrawModels) != 0 || invisible.Ribbon != nil {
				t.Fatal("隐藏根的SubmitEnabled正文变成错误请求")
			}
			if r88bRibbonModels(t, birth)[firstID] != oldRibbon || children[0].NodePose.Info() != heldPose {
				t.Fatal("后续死活／重送改写旧bundle")
			}
			change = render.ChangeSet{DocID: doc.docID, BaseRevision: doc.revision, Revision: doc.revision + 1, Remove: []render.ObjectID{p.Scene.Objects[0].ID}}
			if err := owner.maintainEffects(ctx, doc, change); err != nil {
				t.Fatal(err)
			}
			removed, s := publish(1800, 1550)
			key := mdx.PRE2ModelKey{DocID: doc.docID, ModelInstanceID: firstID, Generation: 1}
			// active实例退休先进core队列，即使live0也要下一次Step才释放；本pose先取消拥有与draw。
			if len(doc.prem) != 0 || s.PREMEmitters != 0 || len(r79Particles(removed, child)) != 0 || len(removed.PRE2DrawModels) != 0 || len(removed.RibbonDrawModels) != 0 || owner.system.Cost().ModelCount != 1 || owner.system.ModelReferences(key) != 1 {
				t.Fatal("父池退出未接纳退休／取消draw，或提前跳过core退休队列", s)
			}
			at := now.Add(1801 * time.Millisecond)
			stamp := mdx.PRE2ClockStamp{DocID: removed.DocID, Revision: doc.revision, TerrainOrder: doc.terrainOrder, SimulationRevision: removed.SimulationRevision, SampleSerial: removed.SampleSerial, StepSerial: owner.stepSerial, PosePublishSerial: removed.PosePublishSerial, CameraRevision: view.Revision}
			if err := owner.beginHostRound(ctx, at); err != nil {
				t.Fatal(err)
			}
			if err := owner.globalStep(ctx, at, false, stamp); err != nil {
				t.Fatal("退休后下一全局维护", err)
			}
			// 漏RetireInstance时未退休的active emitter不会被Step删除，引用与model计数必须同时归零。
			if owner.system.ModelReferences(key) != 0 || owner.system.Cost().ModelCount != 0 {
				t.Fatal("下一全局维护未释放退休PRE2模型", owner.system.Cost())
			}
		})
	}
}

func TestR95PREMOwnEffectsBudgetAtomicity(t *testing.T) {
	ctx := context.Background()
	owner := r16AppOwner(t, &r16AppTicks{})
	t.Cleanup(func() {
		if err := owner.Close(); err != nil {
			t.Error(err)
		}
	})
	p, child, _ := r95PREMPrepared(t, false)
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if owner.documents[doc.docID] == doc {
			if err := owner.retireEffects(ctx, doc); err != nil {
				t.Error(err)
			}
		}
	})
	clock, view := r13EffectClock(t, p), r13EffectView(t)
	now := time.Unix(2100, 0)
	if err := owner.beginHostRound(ctx, now); err != nil {
		t.Fatal(err)
	}
	if err := owner.globalStep(ctx, now, false, mdx.PRE2ClockStamp{DocID: doc.docID}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := owner.publishEffects(ctx, doc, clock, view, now); err != nil {
		t.Fatal(err)
	}
	// 沿R84/R92e既有呈现ack，保证后面的缺clock失败确实进入下一次pose而不是旧包重送。
	doc.lastBundle.pending = false
	// globalStep是独立已接纳事件；后面的pose失败只能退本次候选，不能撤这一步。
	at := now.Add(250 * time.Millisecond)
	if err := owner.beginHostRound(ctx, at); err != nil {
		t.Fatal(err)
	}
	if err := owner.globalStep(ctx, at, false, mdx.PRE2ClockStamp{DocID: doc.docID}); err != nil {
		t.Fatal(err)
	}
	baseline, oldCost, oldStep := owner.system, owner.system.Cost(), owner.stepSerial
	oldNext, oldPrototype, oldPose, oldBundle, word := owner.nextModel, owner.nextPrototype, owner.poseSerial, doc.lastBundle, r8AppPeek(t, owner.random)
	oldPools := maps.Clone(doc.prem)
	assets := clock.assets
	clock.assets = maps.Clone(assets)
	delete(clock.assets, playbackAsset{child.Key, child.SourceKey})
	clock.timelineUS = 250000
	_, _, failed := owner.publishEffects(ctx, doc, clock, view, at)
	clock.assets = assets
	if failed == nil || !strings.Contains(failed.Error(), "PREM粒子子模型不属于当前时钟目录") || owner.system != baseline || owner.system.Cost() != oldCost || owner.stepSerial != oldStep || owner.nextModel != oldNext || owner.nextPrototype != oldPrototype || owner.poseSerial != oldPose || doc.lastBundle != oldBundle || !reflect.DeepEqual(doc.prem, oldPools) || len(doc.attachments) != 0 || len(owner.prototypes) != 0 || r8AppPeek(t, owner.random) != word {
		t.Fatal("首次construct之后失败回写system／目录／slots／CRT，或撤了已接纳globalStep", failed)
	}
	in, _, err := owner.publishEffects(ctx, doc, clock, view, at)
	if err != nil || len(r79Particles(in, child)) != 1 {
		t.Fatal("候选失败后未从原基线重试", err)
	}
	// 源于R92e真实联合银行入口：外Doc冻结占用是真正的同owner预算输入，非新产品注入。
	stamp := mdx.PRE2ClockStamp{DocID: doc.docID, Revision: doc.revision, TerrainOrder: doc.terrainOrder, SimulationRevision: clock.revision, SampleSerial: clock.lastSerial + 1, StepSerial: owner.stepSerial, PosePublishSerial: owner.poseSerial + 1, CameraRevision: view.Revision}
	plan, rr, rf, err := owner.planRibbonFrame(doc, clock, ribbonStamp(stamp), true)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := owner.beginEffects(stamp, rr, rf)
	if err != nil {
		t.Fatal(err)
	}
	plan.system = candidate
	frame, err := owner.newEventFrame(doc, clock, candidate, plan, nil, nil, modelPublishMaxWorkSteps-plan.work, 256, ribbonStamp(stamp), view.NativeCamera, 250, false)
	if err != nil {
		t.Fatal(err)
	}
	frame.prem = &premFrame{emitters: doc.prem}
	owned, err := owner.ribbonOwned(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	frozen, err := owner.frozenOwned()
	if err != nil {
		t.Fatal(err)
	}
	held := effectFrozenLimit - frozen - owned.PublicationBytes - owned.SnapshotBytes - plan.reserveFrozen - frame.pre2Reserve - 1
	owner.documents["r95-other-frozen"] = &effectDocument{frozenBytes: held}
	accepted := owner.system
	err = frame.narrowBudget(0, 2, nil)
	delete(owner.documents, "r95-other-frozen")
	if !errors.Is(err, mdx.ErrRibbonBudget) || frame.system != candidate || owner.system != accepted {
		t.Fatal("一字节余量未拒两字节新增或错接纳候选", err)
	}
}

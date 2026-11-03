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

// 源与expected先于执行冻结：父War3 T(100,200,0)·S(2,3,4)，事件pivot Z50，
// 挂点pivot X10+T(X5)，孙挂点pivot Y7；期望root(100,200,200)、child(130,200,200)、grand(130,221,200)。
// 下述asset由公开Game聚合编译，不用伪pose/renderer；观察私有map只为核已接纳实例与旧只读bundle的生命周期。
func r92eAppPrepared(t *testing.T, geometry, noSequence, visibility bool) (*sceneimport.Prepared, render.ModelAsset, render.ModelAsset, render.ModelAsset) {
	t.Helper()
	p := r84AppPrepared(t)
	parentSource := strings.Replace(r84AppParent, "Interval {0,1000},", "Interval {0,60000}, NonLooping,", 1)
	parent := p.Scene.Models[0]
	compiled := r79AppCompile(t, parentSource)
	parent.Key = sha256.Sum256([]byte(parentSource))
	parent.SourceKey = sha256.Sum256([]byte("R92e-parent-logical"))
	parent.RuntimeSourceKey = sha256.Sum256([]byte("R92e-parent-runtime"))
	parent.Definition, parent.NodePose, parent.Events = compiled.Classic, compiled.NodePose, compiled.Events
	parent.EventResources = slices.Clone(parent.EventResources)
	sequence := `Sequences 1 { Anim "Stand" { Interval {0,2000}, NonLooping, } }`
	if noSequence {
		sequence = ""
	}
	track := ""
	if visibility {
		track = `Visibility 3 { DontInterp, 0:0.5, 250:0, 500:1, }`
	}
	rootSource := `Version { FormatVersion 800, }` + sequence + `
Attachment "socket" { ObjectId 0, Path "R92e/Child.mdl", AttachmentID 7, Translation 1 { DontInterp, 0:{5,0,0}, } ` + track + ` }
PivotPoints 1 { {10,0,0}, }`
	mesh := r79AppChild[strings.Index(r79AppChild, "Textures 1"):]
	if geometry {
		// 混合根的visual0给Bone，挂点另用visual1；纯根不会借几何资格绕过准入门。
		rootSource = `Version { FormatVersion 800, }` + sequence + mesh + `
Bone "mesh" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
Attachment "socket" { ObjectId 1, Path "R92e/Child.mdl", AttachmentID 7, Translation 1 { DontInterp, 0:{5,0,0}, } ` + track + ` }
PivotPoints 2 { {0,0,0},{10,0,0}, }`
		rootSource = strings.Replace(rootSource, "VertexGroup { 255,255,255, }", "VertexGroup {0,0,0,}", 1)
	}
	childSource := `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,3000}, NonLooping, } }
` + strings.Replace(mesh, "VertexGroup { 255,255,255, }", "VertexGroup {0,0,0,}", 1) + `
Bone "mesh" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
Attachment "nested" { ObjectId 1, Path "R92e/Grand.mdl", AttachmentID 8, Visibility 1 { DontInterp, 0:0.5, } }
PivotPoints 2 { {0,0,0},{0,7,0}, }`
	model := func(name, source string) render.ModelAsset {
		c := r79AppCompile(t, source)
		return render.ModelAsset{Key: sha256.Sum256([]byte(source)), SourceKey: sha256.Sum256([]byte(name + "-logical")), RuntimeSourceKey: sha256.Sum256([]byte(name + "-runtime")), NodeDomain: mdx.ClassicNodeGameArithmetic, Definition: c.Classic, NodePose: c.NodePose, Attachments: c.Attachments, Events: c.Events, PREM: c.PREM, PRE2: c.PRE2, Textures: slices.Clone(parent.Textures)}
	}
	root := model("R92e-root", rootSource)
	child := model("R92e-child", childSource)
	grand := model("R92e-grand", strings.Replace(r79AppChild, "Interval {0,600},", "Interval {0,3000},", 1))
	child.AttachmentModels = []render.AttachmentModelBinding{{SourceOrdinal: 0, Asset: grand.Key, SourceKey: grand.SourceKey}}
	root.AttachmentModels = []render.AttachmentModelBinding{{SourceOrdinal: 0, Asset: child.Key, SourceKey: child.SourceKey}}
	parent.EventResources[2].Asset, parent.EventResources[2].SourceKey = root.Key, root.SourceKey
	p.Scene.Models = []render.ModelAsset{parent, root, child, grand}
	p.Scene.Objects[0].Asset, p.Scene.Objects[0].ModelSourceKey = parent.Key, parent.SourceKey
	p.Scene.Objects[0].World = [16]float32{2, 0, 0, 0, 0, 4, 0, 0, 0, 0, 3, 0, 100, 0, 200, 1}
	p.Scene.Objects[0].Appearance.EffectiveScale = [3]float32{2, 4, 3}
	return p, root, child, grand
}

func TestR92eEventSpawnAttachments(t *testing.T) {
	ctx := context.Background()
	for _, geometry := range []bool{false, true} {
		name := "纯ATCH"
		if geometry {
			name = "GEOS与ATCH"
		}
		t.Run(name, func(t *testing.T) {
			owner, err := NewProcessRuntime(r8AppProcess(t))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := owner.Close(); err != nil {
					t.Error(err)
				}
			})
			p, root, child, grand := r92eAppPrepared(t, geometry, false, true)
			if (root.Definition != nil) != geometry || root.Attachments == nil || child.Attachments == nil {
				t.Fatal("纯/混源未达真实前提")
			}
			doc, err := owner.installEffects(ctx, p, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(doc.attachments) != 0 {
				t.Fatal("尚未SPN出生却构造了其附件树")
			}
			clock, view := r13EffectClock(t, p), r13EffectView(t)
			now := time.Unix(800, 0)
			publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
				t.Helper()
				clock.timelineUS = ms * 1000
				in, status, err := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Duration(ms)*time.Millisecond))
				if err != nil {
					t.Fatal("SPN附件发布", ms, err)
				}
				return in, status
			}
			publish(0)
			publish(300)
			birth, status := publish(600)
			roots, children, grands := r79Particles(birth, root), r79Particles(birth, child), r79Particles(birth, grand)
			if status.EventSpawns != 1 || status.AttachmentInstances != 2 || status.DrawnAttachmentInstances != 2 || len(roots) != 1 || len(children) != 1 || len(grands) != 1 {
				t.Fatal("出生帧纯/混SPN附件未完整发布", status)
			}
			wantRoot := [16]float32{2, 0, 0, 0, 0, 4, 0, 0, 0, 0, 3, 0, 100, 200, 200, 1}
			wantChild := [16]float32{2, 0, 0, 0, 0, 4, 0, 0, 0, 0, 3, 0, 130, 200, 200, 1}
			wantGrand := [16]float32{2, 0, 0, 0, 0, 4, 0, 0, 0, 0, 3, 0, 130, 200, 221, 1}
			if roots[0].World != wantRoot || children[0].World != wantChild || grands[0].World != wantGrand || children[0].Appearance.Opacity != 127 || grands[0].Appearance.Opacity != 63 || children[0].Appearance.EffectiveScale != ([3]float32{2, 4, 3}) {
				t.Fatal("非零pivot/缩放/换轴/KATV逐层截断不符", roots, children, grands)
			}
			if children[0].ModelInstanceID == roots[0].ModelInstanceID || children[0].ModelInstanceID == grands[0].ModelInstanceID || children[0].Time.FrameMS != 0 || grands[0].Time.FrameMS != 0 || status.AttachmentSamples[0].ParentKind != "derived" || status.AttachmentSamples[0].ParentModelInstanceID != roots[0].ModelInstanceID || status.AttachmentSamples[1].ParentModelInstanceID != children[0].ModelInstanceID {
				t.Fatal("独立身份/anchor/DFS来源不符", status.AttachmentSamples)
			}
			heldPose := children[0].NodePose.Info()
			for _, frame := range []render.DerivedModelFrame{children[0], grands[0]} {
				asset := child
				if frame.Asset == grand.Key {
					asset = grand
				}
				if frame.NodePose == nil || frame.NodePose.Info().SampleSerial != birth.SampleSerial || frame.ScalarResult == nil {
					t.Fatal("附件共同pose/标量未跟本帧身份")
				}
				if _, err := asset.Definition.NewSampler().Sample(mdx.ClassicSampleInput{Time: frame.Time, InstanceWorld: war3ModelWorld(frame.World), Camera: view.NativeCamera, Opacity: frame.Appearance.Opacity, Scalar: frame.ScalarResult, NodePose: frame.NodePose}); err != nil {
					t.Fatal("附件未到真实网格消费者", err)
				}
			}
			hidden, status := publish(850)
			if status.DrawnAttachmentInstances != 0 || len(r79Particles(hidden, child)) != 0 || len(r79Particles(hidden, grand)) != 0 {
				t.Fatal("KATV0未保留逻辑树并停止绘制", status)
			}
			if len(doc.attachments) != 2 {
				t.Fatal("隐藏误销毁独立树")
			}
			// 仅删本次clock目录的孙行，真实resolveAnchor失败，不能写回已接纳map、system、ID或随机流。
			oldMap := maps.Clone(doc.attachments)
			oldSystem, oldEvents, oldBundle := owner.system, doc.events, doc.lastBundle
			oldNext, oldPose, oldRandom := owner.nextModel, owner.poseSerial, r8AppPeek(t, owner.random)
			assets := clock.assets
			clock.assets = maps.Clone(assets)
			delete(clock.assets, playbackAsset{grand.Key, grand.SourceKey})
			clock.timelineUS = 1100 * 1000
			_, _, failed := owner.publishEffects(ctx, doc, clock, view, now.Add(1100*time.Millisecond))
			clock.assets = assets
			if failed == nil || !reflect.DeepEqual(doc.attachments, oldMap) || owner.system != oldSystem || doc.events != oldEvents || doc.lastBundle != oldBundle || owner.nextModel != oldNext || owner.poseSerial != oldPose || r8AppPeek(t, owner.random) != oldRandom {
				t.Fatal("附件失败写回旧候选", failed)
			}
			shown, status := publish(1100)
			children, grands = r79Particles(shown, child), r79Particles(shown, grand)
			if status.DrawnAttachmentInstances != 2 || len(children) != 1 || len(grands) != 1 || children[0].Appearance.Opacity != 255 || grands[0].Appearance.Opacity != 127 || children[0].Time.FrameMS != 500 || children[0].ModelInstanceID != birth.DerivedModels[1].ModelInstanceID {
				t.Fatal("KATV再显重生或复制了父clock", status, children)
			}
			clock.paused = true
			paused, _ := publish(1100)
			clock.paused = false
			if frames := r79Particles(paused, child); len(frames) != 1 || frames[0].World != wantChild || frames[0].Time != children[0].Time || r8AppPeek(t, owner.random) != oldRandom {
				t.Fatal("附件暂停改变姿态/clock/随机流")
			}
			warm, err := owner.installEffects(ctx, p, doc, nil)
			if err != nil || warm != doc || !doc.reframe {
				t.Fatal("同Doc恢复未保附件树", err)
			}
			again, _ := publish(1100)
			if frames := r79Particles(again, child); len(frames) != 1 || frames[0].ModelInstanceID != children[0].ModelInstanceID || frames[0].Time != children[0].Time || frames[0].NodePose.Info().SampleSerial != again.SampleSerial || again.SampleSerial <= shown.SampleSerial {
				t.Fatal("重送未只更新帧头")
			}
			doc.lastBundle.pending = false
			// 原维护入口更新/移除普通父；SPN root已独立，sync必须按原ID保住子树。
			before := p.Scene.Objects[0]
			after := before
			after.World[12] += 64
			change := render.ChangeSet{DocID: p.Scene.DocID, BaseRevision: doc.revision, Revision: doc.revision + 1, Updated: []render.ObjectUpdate{{Before: before, After: after}}}
			if err := owner.maintainEffects(ctx, doc, change); err != nil {
				t.Fatal("作者Move维护", err)
			}
			kept := maps.Clone(doc.attachments)
			removed := render.ChangeSet{DocID: p.Scene.DocID, BaseRevision: doc.revision, Revision: doc.revision + 1, Remove: []render.ObjectID{before.ID}}
			if err := owner.maintainEffects(ctx, doc, removed); err != nil {
				t.Fatal("作者Delete维护", err)
			}
			if !reflect.DeepEqual(doc.attachments, kept) {
				t.Fatal("作者Move/Delete破坏独立SPN树")
			}
			afterDelete, _ := publish(1200)
			if frame := r79Particles(afterDelete, child); len(frame) != 1 || frame[0].World != wantChild || frame[0].ModelInstanceID != children[0].ModelInstanceID {
				t.Fatal("已出生树随原父Move/Delete重定位或换代")
			}
			retired, status := publish(2700)
			if status.EventSpawns != 0 || status.AttachmentInstances != 0 || len(doc.attachments) != 0 || len(r79Particles(retired, child)) != 0 {
				t.Fatal("SPN结束未退休整树", status)
			}
			if frames := r79Particles(birth, child); len(frames) != 1 || frames[0].World != wantChild || !reflect.DeepEqual(frames[0].NodePose.Info(), heldPose) {
				t.Fatal("后续失败/维护/退休改写旧bundle")
			}
			if err := owner.retireEffects(ctx, doc); err != nil || owner.documents[p.Scene.DocID] != nil {
				t.Fatal("关闭未覆盖动态附件树", err)
			}
		})
	}
	t.Run("无SEQS一帧静态树出生即发布", func(t *testing.T) {
		owner, err := NewProcessRuntime(r8AppProcess(t))
		if err != nil {
			t.Fatal(err)
		}
		defer owner.Close()
		p, _, child, grand := r92eAppPrepared(t, false, true, false)
		doc, err := owner.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		clock, view := r13EffectClock(t, p), r13EffectView(t)
		now := time.Unix(900, 0)
		publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
			t.Helper()
			clock.timelineUS = ms * 1000
			in, s, e := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Duration(ms)*time.Millisecond))
			if e != nil {
				t.Fatal(e)
			}
			return in, s
		}
		publish(0)
		in, s := publish(600)
		if s.AttachmentInstances != 2 || len(r79Particles(in, child)) != 1 || len(r79Particles(in, grand)) != 1 {
			t.Fatal("整树迟帧永久漏掉无SEQS静态附件", s)
		}
		_, s = publish(601)
		if s.EventSpawns != 0 || s.AttachmentInstances != 0 {
			t.Fatal("无SEQS源被人为延长寿命", s)
		}
	})
	t.Run("PRE2附件出生帧接可信提交", func(t *testing.T) {
		owner, err := NewProcessRuntime(r8AppProcess(t))
		if err != nil {
			t.Fatal(err)
		}
		defer owner.Close()
		p, root, _, _ := r92eAppPrepared(t, false, false, false)
		prepared := r84AppPrepared(t)
		child := prepared.Scene.Models[1]
		root.AttachmentModels = []render.AttachmentModelBinding{{SourceOrdinal: 0, Asset: child.Key, SourceKey: child.SourceKey}}
		p.Scene.Models = []render.ModelAsset{p.Scene.Models[0], root, child}
		doc, err := owner.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		clock, view := r13EffectClock(t, p), r13EffectView(t)
		now := time.Unix(950, 0)
		if _, _, err := owner.publishEffects(ctx, doc, clock, view, now); err != nil {
			t.Fatal(err)
		}
		clock.timelineUS = 600000
		in, status, err := owner.publishEffects(ctx, doc, clock, view, now.Add(600*time.Millisecond))
		if err != nil {
			t.Fatal(err)
		}
		frames := r79Particles(in, child)
		if status.DrawnAttachmentInstances != 1 || len(frames) != 1 || frames[0].NodePose == nil {
			t.Fatal("PRE2附件没有出生帧共同pose", status)
		}
		frame := frames[0]
		asset, source, e := in.PRE2Bindings.ResolvePRE2Binding(frame.ModelInstanceID)
		if e != nil || asset != child.Key || source != child.SourceKey || !slices.Contains(in.PRE2DrawModels, render.PRE2ModelIdentity{ModelInstanceID: frame.ModelInstanceID, Generation: frame.Generation}) {
			t.Fatal("PRE2附件缺实际可信绑定/绘制名单", e)
		}
		// 父仅GEOS/EVTS，installEffects不会将其加入objects/bindings；出生前普通FX metadata组成独立为0。
		frozen, e := effectFrozenQuote(owner.system.Cost())
		if e != nil || status.FrozenBytes != frozen {
			t.Fatal("PRE2附件冻结目录未按本候选增长", e, status.FrozenBytes, frozen)
		}
	})
	t.Run("新RIBB附件仅自身迟帧并占同银行", func(t *testing.T) {
		owner := r16AppOwner(t, &r16AppTicks{})
		defer owner.Close()
		p, root, _, _ := r92eAppPrepared(t, false, false, false)
		ribbons := r16AppPrepared(t, "r92e-ribbon", true, true, true, false)
		child := ribbons.Scene.Models[0]
		root.AttachmentModels = []render.AttachmentModelBinding{{SourceOrdinal: 0, Asset: child.Key, SourceKey: child.SourceKey}}
		p.Scene.Models = []render.ModelAsset{p.Scene.Models[0], root, child}
		p.Scene.Textures = append(p.Scene.Textures, ribbons.Scene.Textures...)
		doc, err := owner.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		clock, view := r13EffectClock(t, p), r13EffectView(t)
		now := time.Unix(1000, 0)
		publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
			t.Helper()
			clock.timelineUS = ms * 1000
			in, s, e := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Duration(ms)*time.Millisecond))
			if e != nil {
				t.Fatal(e)
			}
			return in, s
		}
		publish(0)
		birth, s := publish(600)
		if s.AttachmentInstances != 1 || s.DrawnAttachmentInstances != 0 || len(r79Particles(birth, child)) != 0 {
			t.Fatal("未报价的新RIBB在出生帧被pose", s)
		}
		// 父仅GEOS/EVTS，不进普通FX根/可信binding且无shore，metadata组成为0；新PRE2目录仍须计入候选cost。
		frozenNow, e := effectFrozenQuote(owner.system.Cost())
		if e != nil {
			t.Fatal(e)
		}
		if owner.system.Cost().EmitterCount == 0 || s.FrozenBytes != frozenNow || doc.frozenBytes != s.FrozenBytes {
			t.Fatal("birth后PRE2冻结收据仍沿旧emitter目录", s.FrozenBytes, frozenNow, owner.system.Cost())
		}
		in, s := publish(700)
		frames := r79Particles(in, child)
		if s.DrawnAttachmentInstances != 1 || len(frames) != 1 || frames[0].Publication == nil || frames[0].Time.FrameMS != 0 {
			t.Fatal("次帧RIBB未到真实publication", s)
		}
		if models := r88bRibbonModels(t, in); len(models) != 1 || models[frames[0].ModelInstanceID].Key.Generation != frames[0].Generation {
			t.Fatal("RIBB附件缺可信绑定/快照/提交名单")
		}
		// 私有eventFrame与实际candidate采用同一个PRE2指针；外Doc冻结占用是原联合银行的真实输入。
		// 只留1B再申请2B预留，调用生产收窄块应typed拒绝且不改已接纳根。
		stamp := mdx.PRE2ClockStamp{DocID: doc.docID, Revision: doc.revision, TerrainOrder: doc.terrainOrder, SimulationRevision: clock.revision, SampleSerial: clock.lastSerial + 1, StepSerial: owner.stepSerial, PosePublishSerial: owner.poseSerial + 1, CameraRevision: view.Revision}
		plan, rr, rf, e := owner.planRibbonFrame(doc, clock, ribbonStamp(stamp), true)
		if e != nil {
			t.Fatal(e)
		}
		candidate, e := owner.beginEffects(stamp, rr, rf)
		if e != nil {
			t.Fatal(e)
		}
		plan.system = candidate
		f := &eventFrame{r: owner, d: doc, plan: plan, system: candidate, stamp: ribbonStamp(stamp)}
		owned, e := owner.ribbonOwned(nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		frozen, e := owner.frozenOwned()
		if e != nil {
			t.Fatal(e)
		}
		held := effectFrozenLimit - frozen - owned.PublicationBytes - owned.SnapshotBytes - plan.reserveFrozen - 1
		owner.documents["r92e-held-bank"] = &effectDocument{frozenBytes: held}
		before := owner.system
		e = f.narrowBudget(0, 2, nil)
		delete(owner.documents, "r92e-held-bank")
		if !errors.Is(e, mdx.ErrRibbonBudget) || owner.system != before || len(doc.attachments) != 1 {
			t.Fatal("1B余量没有拒绝真实联合银行", e)
		}
	})
	t.Run("late附件PREM和视觉事件同候选", func(t *testing.T) {
		owner, err := NewProcessRuntime(r8AppProcess(t))
		if err != nil {
			t.Fatal(err)
		}
		defer owner.Close()
		p, root, _, _ := r92eAppPrepared(t, false, false, false)
		premPrepared, premChild, particle := r92dAppPrepared(t, false)
		// PREM自身再有一个UBR键0，冻结为已有可视消费者；此测试不扩PREM粒子的新子效果。
		source := `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,2000}, NonLooping, } }
ParticleEmitter "p" { ObjectId 0, EmitterUsesMDL, static EmissionRate 8, static Gravity 0, static Longitude 0, static Latitude 0,
 Particle { static LifeSpan 1, static InitVelocity 100, Path "R79/Child.mdl", } }
EventObject "UBRLUBR1" { ObjectId 1, EventTrack 1 {0,} }
PivotPoints 2 { {20,0,0},{0,0,0}, }`
		c := r79AppCompile(t, source)
		premChild.Key = sha256.Sum256([]byte(source))
		premChild.NodePose, premChild.PREM, premChild.Events = c.NodePose, c.PREM, c.Events
		premChild.EventResources = []render.EventResourceBinding{p.Scene.Models[0].EventResources[0]}
		premChild.EventResources[0].SourceOrdinal = 0
		root.AttachmentModels = []render.AttachmentModelBinding{{SourceOrdinal: 0, Asset: premChild.Key, SourceKey: premChild.SourceKey}}
		p.Scene.Models = []render.ModelAsset{p.Scene.Models[0], root, premChild, particle}
		p.Scene.Textures = append(p.Scene.Textures, premPrepared.Scene.Textures...)
		doc, err := owner.installEffects(ctx, p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		clock, view := r13EffectClock(t, p), r13EffectView(t)
		now := time.Unix(1100, 0)
		publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
			t.Helper()
			clock.timelineUS = ms * 1000
			in, s, e := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Duration(ms)*time.Millisecond))
			if e != nil {
				t.Fatal(e)
			}
			return in, s
		}
		publish(0)
		_, s := publish(600)
		if s.AttachmentInstances != 1 || s.PREMEmitters != 1 || s.PREMLiveParticles != 0 || s.EventCounters.SplatsCreated != 3 {
			t.Fatal("late附件PREM建池或出生键0的UBR漏接/重复", s)
		}
		in, s := publish(850)
		if s.PREMLiveParticles != 2 || s.PREMDrawnParticles != 2 || len(r79Particles(in, particle)) != 2 || r8AppPeek(t, owner.random) != r79LCG(11)[10] {
			t.Fatal("late附件PREM没有续同池/每粒五词", s)
		}
		_, s = publish(2700)
		if s.AttachmentInstances != 0 || s.PREMEmitters != 0 || s.PREMLiveParticles != 0 {
			t.Fatal("SPN树退休未去掉late PREM池", s)
		}
	})
}

package app

import (
	"context"
	"crypto/sha256"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 独立源与期望：Birth索引0[0,400]，Stand索引1[1000,3000]。
// 父键500在t600出生；应按Birth在t1100退出，不能按Stand再活2000ms。
const r94SpawnSequences = `Sequences 2 {
 Anim "Birth" { Interval {0,400}, NonLooping, }
 Anim "Stand" { Interval {1000,3000}, }
}`

// Prepared只承宿主：公开Game聚合编译，沿原R84资源与纹理绑定；不冒冷读或实际GPU绘制。
func r94SpawnSequencePrepared(t *testing.T, ribbon, geometry bool) (*sceneimport.Prepared, render.ModelAsset) {
	t.Helper()
	p := r84AppPrepared(t)
	parent := p.Scene.Models[0]
	parentSource := strings.Replace(r84AppParent, "Interval {0,1000},", "Interval {0,60000}, NonLooping,", 1)
	parentDefinitions := r79AppCompile(t, parentSource)
	parent.Key = sha256.Sum256([]byte(parentSource))
	parent.SourceKey = sha256.Sum256([]byte("R94-parent-logical"))
	parent.RuntimeSourceKey = sha256.Sum256([]byte("R94-parent-runtime"))
	parent.Definition, parent.NodePose, parent.Events = parentDefinitions.Classic, parentDefinitions.NodePose, parentDefinitions.Events
	parent.EventResources = slices.Clone(parent.EventResources)
	var source string
	if ribbon {
		// 原R16三RIBB；混合正例保真实Bone palette并同时带PRE2和GEOS。
		source = strings.Replace(string(r16AppSource(geometry, geometry, true)), `Sequences 1 { Anim "Stand" { Interval {0,2000}, } }`, r94SpawnSequences, 1)
	} else {
		source = strings.Replace(r84AppChild, `Sequences 1 { Anim "Birth" { Interval {0,400}, NonLooping, } }`, r94SpawnSequences, 1)
		mesh := r79AppChild[strings.Index(r79AppChild, "Materials 1"):]
		mesh = strings.Replace(mesh, "VertexGroup { 255,255,255, }", "VertexGroup {0,0,0,}", 1)
		source = strings.Replace(source, `PivotPoints 1 { {0,0,0}, }`, mesh+`
Bone "mesh" { ObjectId 1, GeosetId Multiple, GeosetAnimId None, }
PivotPoints 2 { {0,0,0},{0,0,0}, }`, 1)
	}
	c := r79AppCompile(t, source)
	child := render.ModelAsset{Key: sha256.Sum256([]byte(source)), SourceKey: sha256.Sum256([]byte("R94-child-logical")), RuntimeSourceKey: sha256.Sum256([]byte("R94-child-runtime")), NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: c.NodePose, Definition: c.Classic, PRE2: c.PRE2, Ribbon: c.Ribbon}
	binding := p.Scene.Models[1].PRE2Textures[0].Binding
	if c.Classic != nil {
		child.Textures = []render.ModelTextureBinding{binding}
	}
	if c.PRE2 != nil {
		child.VisibilityDomain = mdx.PRE2VisibilityGame
		child.PRE2Textures = []render.PRE2TextureBinding{{SourceOrdinal: 0, Binding: binding}}
	}
	if c.Ribbon != nil {
		child.RibbonVisibilityDomain, child.RibbonScalarDomain, child.RibbonTextureSlotDomain = mdx.RIBBVisibilityGame, mdx.RIBBScalarGame, mdx.RibbonTextureSlotGame
		for n := uint32(0); n < 3; n++ {
			child.RibbonTextures = append(child.RibbonTextures, render.RibbonTextureBinding{SourceOrdinal: n, LayerOrdinal: 0, Binding: binding})
		}
	}
	parent.EventResources[2].Asset, parent.EventResources[2].SourceKey = child.Key, child.SourceKey
	p.Scene.DocID = "r94-sequence-zero"
	p.Scene.Models = []render.ModelAsset{parent, child}
	p.Scene.Objects[0].Asset, p.Scene.Objects[0].ModelSourceKey = parent.Key, parent.SourceKey
	return p, child
}

func TestR94EventSpawnSequenceZero(t *testing.T) {
	for _, variant := range []struct {
		name             string
		ribbon, geometry bool
	}{{"GEOS与PRE2", false, true}, {"纯RIBB", true, false}, {"GEOS与PRE2及RIBB", true, true}} {
		t.Run(variant.name, func(t *testing.T) {
			ctx := context.Background()
			owner, err := NewProcessRuntime(r8AppProcess(t))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := owner.Close(); err != nil {
					t.Error(err)
				}
			})
			p, child := r94SpawnSequencePrepared(t, variant.ribbon, variant.geometry)
			metadata, count, err := modelPlaybackDefinition(child)
			if err != nil || count != 2 || metadata.defaultSequence != 1 || metadata.sequences[0].Name != "Birth" || metadata.sequences[1].Name != "Stand" || (child.Ribbon != nil) != variant.ribbon || (child.Definition != nil) != variant.geometry {
				t.Fatal("独立两序列/组件源未达目标前提", err, metadata, count)
			}
			doc, err := owner.installEffects(ctx, p, nil, nil)
			if err != nil {
				t.Fatal("SPN两序列源未进入真实宿主目录", err)
			}
			t.Cleanup(func() {
				if owner.documents[doc.docID] == doc {
					if err := owner.retireEffects(ctx, doc); err != nil {
						t.Error(err)
					}
				}
			})
			clock, view := r13EffectClock(t, p), r13EffectView(t)
			now := time.Unix(1700, 0)
			publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
				t.Helper()
				// CPU宿主夹具沿R84/R92e显式确认上一包呈现，使下一调用进入真pose；不冒GPU呈现证明。
				if doc.lastBundle != nil {
					doc.lastBundle.pending = false
				}
				clock.timelineUS = ms * 1000
				at := now.Add(time.Duration(ms) * time.Millisecond)
				if err := owner.beginHostRound(ctx, at); err != nil {
					t.Fatal(err)
				}
				in, status, err := owner.publishEffects(ctx, doc, clock, view, at)
				if err != nil {
					t.Fatal("SPN动作发布", ms, err)
				}
				return in, status
			}
			publish(0)
			birth, status := publish(600)
			if status.EventSpawns != 1 || status.EventCounters.Spawned != 1 {
				t.Fatal("父键500未按原入口生成一个子实例", status)
			}
			// 来源为已接纳SPN的真实出生状态：同时核模型字段和anchor，不用合成时钟代替生产接线。
			if len(doc.events.spawns) != 1 || doc.events.spawns[0].model.sequence != 0 || doc.events.spawns[0].model.sequenceStart != 0 || doc.events.spawns[0].anchor.sequence != 0 || doc.events.spawns[0].anchor.frame != 0 {
				t.Fatal("SPN出生未统一锁索引0/帧0")
			}
			born := r79Particles(birth, child)
			if variant.ribbon {
				if len(born) != 0 {
					t.Fatal("RIBB出生帧绕过原未预报价迟帧门")
				}
			} else if len(born) != 1 || born[0].Time.Sequence != 0 || born[0].Time.FrameMS != 0 {
				t.Fatal("非RIBB出生帧未按Birth起点发布", born)
			}
			first, status := publish(700)
			frames := r79Particles(first, child)
			if status.EventSpawns != 1 || len(frames) != 1 {
				t.Fatal("索引0有效期内子实例未发布", status.EventSpawns, len(frames))
			}
			frame := frames[0]
			if frame.Time.Sequence != 0 || frame.Time.FrameMS < 0 || frame.Time.FrameMS > 400 || frame.World != ([16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 100, 50, 200, 1}) || frame.NodePose == nil || frame.NodePose.Info().Time.Sequence != 0 || frame.NodePose.Info().SampleSerial != first.SampleSerial {
				t.Fatal("首次seek/共同pose/独立世界仍借Stand", frame.Time, frame.World)
			}
			if variant.geometry && frame.ScalarResult == nil {
				t.Fatal("混合GEOS丢失共同标量结果")
			}
			if child.PRE2 != nil && !slices.Contains(first.PRE2DrawModels, render.PRE2ModelIdentity{ModelInstanceID: frame.ModelInstanceID, Generation: frame.Generation}) {
				t.Fatal("混合PRE2未沿同一子身份提交")
			}
			heldPose := frame.NodePose.Info()
			var heldRibbon mdx.RibbonModelSnapshot
			if variant.ribbon {
				if frame.Publication == nil || !slices.Contains(first.RibbonDrawModels, render.RibbonModelIdentity{ModelInstanceID: frame.ModelInstanceID, Generation: frame.Generation}) {
					t.Fatal("RIBB首次索引0发布没有快照或提交名单")
				}
				heldRibbon = r88bRibbonModels(t, first)[frame.ModelInstanceID]
			}
			clock.paused = true
			paused, _ := publish(700)
			clock.paused = false
			if k := r79Particles(paused, child); len(k) != 1 || k[0].Time != frame.Time || k[0].ModelInstanceID != frame.ModelInstanceID {
				t.Fatal("pause重选动作或推进子时钟", k)
			}
			warm, err := owner.installEffects(ctx, p, doc, nil)
			if err != nil || warm != doc || !doc.reframe {
				t.Fatal("同Doc恢复未进入原重送", err)
			}
			again, status := publish(700)
			if k := r79Particles(again, child); len(k) != 1 || k[0].Time != frame.Time || k[0].ModelInstanceID != frame.ModelInstanceID || status.EventCounters.Spawned != 1 || again.SampleSerial <= paused.SampleSerial {
				t.Fatal("重送重抽/重生或换了动作", k, status)
			}
			publish(900)
			retired, status := publish(1100)
			if status.EventSpawns != 0 || len(r79Particles(retired, child)) != 0 || slices.Contains(retired.PRE2DrawModels, render.PRE2ModelIdentity{ModelInstanceID: frame.ModelInstanceID, Generation: frame.Generation}) || slices.Contains(retired.RibbonDrawModels, render.RibbonModelIdentity{ModelInstanceID: frame.ModelInstanceID, Generation: frame.Generation}) {
				t.Fatal("越Birth的400ms跨度后仍按Stand寿命提交", status)
			}
			// 下列值仅冻结旧只读包供稳定性核验，不作为索引0/动作时长的expected来源。
			if !reflect.DeepEqual(frame.NodePose.Info(), heldPose) {
				t.Fatal("后续发布/重送/退休改写旧pose")
			}
			if variant.ribbon {
				if _, ok := r88bRibbonModels(t, retired)[frame.ModelInstanceID]; ok || r88bRibbonModels(t, first)[frame.ModelInstanceID] != heldRibbon {
					t.Fatal("退休RIBB残留或旧快照被改写")
				}
			}
		})
	}
	t.Run("无有效SEQS仍一帧静态树", func(t *testing.T) {
		ctx := context.Background()
		owner, err := NewProcessRuntime(r8AppProcess(t))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := owner.Close(); err != nil {
				t.Error(err)
			}
		})
		p, root, _, _ := r92eAppPrepared(t, false, true, false)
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
		now := time.Unix(1800, 0)
		publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
			t.Helper()
			clock.timelineUS = ms * 1000
			in, status, err := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Duration(ms)*time.Millisecond))
			if err != nil {
				t.Fatal(err)
			}
			return in, status
		}
		publish(0)
		born, status := publish(600)
		frames := r79Particles(born, root)
		if status.EventSpawns != 1 || status.DrawnAttachmentInstances != 2 || len(frames) != 1 || frames[0].Time.Sequence != -1 || frames[0].Time.FrameMS != 0 {
			t.Fatal("无SEQS被伪造索引0或漏掉原出生帧树", status, frames)
		}
		dead, status := publish(601)
		if status.EventSpawns != 0 || status.AttachmentInstances != 0 || len(r79Particles(dead, root)) != 0 {
			t.Fatal("无SEQS静态源被延长寿命", status)
		}
	})
}

package app

import (
	"context"
	"crypto/sha256"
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

// 独立源：SPN默认Stand[0,2000]，PREM节点pivot(20,0,0)，Rate8/Life1得容量9。
// 父R84的事件pivot把实例放在War3(100,200,50)，粒子锚点应为(120,200,50)。
func r92dAppPrepared(t *testing.T, geometry bool) (*sceneimport.Prepared, render.ModelAsset, render.ModelAsset) {
	t.Helper()
	p := r84AppPrepared(t)
	parent := p.Scene.Models[0]
	// 只延长父序列并设NonLooping，避免退休断言期间下一圈再次SPN；保键500及所有原事件槽。
	parentSource := strings.Replace(r84AppParent, "Interval {0,1000},", "Interval {0,60000}, NonLooping,", 1)
	compiledParent := r79AppCompile(t, parentSource)
	parent.Key = sha256.Sum256([]byte(parentSource))
	parent.SourceKey = sha256.Sum256([]byte("R92d-parent-logical"))
	parent.RuntimeSourceKey = sha256.Sum256([]byte("R92d-parent-runtime"))
	parent.Definition, parent.NodePose, parent.Events = compiledParent.Classic, compiledParent.NodePose, compiledParent.Events
	particlePrepared := r79AppPrepared(t)
	particle := particlePrepared.Scene.Models[1]
	source := `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,2000}, NonLooping, } }
Textures 1 { Bitmap { Image "R79/Child.blp", } }
Materials 1 { Material { Layer { FilterMode Blend, static TextureID 0, } } }
ParticleEmitter "p" { ObjectId 0, EmitterUsesMDL, static EmissionRate 8, static Gravity 0, static Longitude 0, static Latitude 0,
 Particle { static LifeSpan 1, static InitVelocity 100, Path "R79/Child.mdl", } }`
	if geometry {
		// 混合正例另建Bone槽0（visual1），不把PREM的visual0冒充Bone；网格沿R79独立字面。
		source += `Bone "bound" { ObjectId 1, GeosetId Multiple, GeosetAnimId None, }`
		source += strings.Replace(r79AppChild[strings.Index(r79AppChild, "Geoset {"):], "VertexGroup { 255,255,255, }", "VertexGroup {0,0,0,}", 1)
		source += `PivotPoints 2 { {20,0,0},{0,0,0}, }`
	} else {
		source += `PivotPoints 1 { {20,0,0}, }`
	}
	compiled := r79AppCompile(t, source)
	spawn := render.ModelAsset{Key: sha256.Sum256([]byte(source)), SourceKey: sha256.Sum256([]byte("R92d-spawn-logical")), RuntimeSourceKey: sha256.Sum256([]byte("R92d-spawn-runtime")), NodeDomain: mdx.ClassicNodeGameArithmetic, NodePose: compiled.NodePose, Definition: compiled.Classic, PREM: compiled.PREM, PREMModels: []render.PREMModelBinding{{SourceOrdinal: 0, Asset: particle.Key, SourceKey: particle.SourceKey}}}
	if geometry {
		spawn.Textures = slices.Clone(particle.Textures)
	}
	parent.EventResources = slices.Clone(parent.EventResources)
	parent.EventResources[2].Asset, parent.EventResources[2].SourceKey = spawn.Key, spawn.SourceKey
	p.Scene.Models = []render.ModelAsset{parent, spawn, particle}
	p.Scene.Textures = append(p.Scene.Textures, particlePrepared.Scene.Textures...)
	p.Scene.Objects[0].Asset, p.Scene.Objects[0].ModelSourceKey = parent.Key, parent.SourceKey
	return p, spawn, particle
}

func TestR92dEventSpawnPREMChild(t *testing.T) {
	for _, variant := range []struct {
		name     string
		geometry bool
	}{{"纯PREM", false}, {"GEOS与PREM", true}} {
		t.Run(variant.name, func(t *testing.T) {
			ctx := context.Background()
			owner, err := NewProcessRuntime(r8AppProcess(t))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := owner.Close(); err != nil {
					t.Error("关闭SPN/PREM逻辑owner", err)
				}
			})
			p, spawn, particle := r92dAppPrepared(t, variant.geometry)
			if (spawn.Definition != nil) != variant.geometry || spawn.PREM == nil || spawn.PRE2 != nil || spawn.Ribbon != nil || spawn.NodePose == nil {
				t.Fatal("纯/混PREM输入未到实际消费者前提")
			}
			doc, err := owner.installEffects(ctx, p, nil, nil)
			if err != nil {
				t.Fatal("SPN/PREM冷目录安装", err)
			}
			clock, view := r13EffectClock(t, p), r13EffectView(t)
			now := time.Unix(600, 0)
			publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
				t.Helper()
				clock.timelineUS = ms * 1000
				in, status, err := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Duration(ms)*time.Millisecond))
				if err != nil {
					t.Fatal("SPN/PREM发布", ms, err)
				}
				return in, status
			}
			draws := r79LCG(32)
			publish(0)
			publish(300)
			birth, status := publish(600)
			parents := r79Particles(birth, spawn)
			if status.EventSpawns != 1 || status.EventCounters.Spawned != 1 || status.PREMEmitters != 1 || status.PREMLiveParticles != 0 || len(parents) != 1 || len(r79Particles(birth, particle)) != 0 || r8AppPeek(t, owner.random) != draws[0] {
				t.Fatal("SPN出生首tick应建池但不出生或抽随机", status)
			}
			parent := parents[0]
			if parent.World != ([16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 100, 50, 200, 1}) || parent.Time.FrameMS != 0 {
				t.Fatal("SPN非零事件pivot或自身锚点不符", parent.World, parent.Time)
			}
			first, status := publish(850)
			particles := r79Particles(first, particle)
			if status.PREMEmitters != 1 || status.PREMLiveParticles != 2 || status.PREMDrawnParticles != 2 || len(particles) != 2 || r8AppPeek(t, owner.random) != draws[10] {
				t.Fatal("SPN的PREM在250ms后未出生两粒子/各五词", status)
			}
			if particles[0].ModelInstanceID == particles[1].ModelInstanceID {
				t.Fatal("SPN的PREM粒子没有共享ID流中的独立实例")
			}
			for n, frame := range particles {
				age := float32(float32(draws[n*5])/32768) * .25
				// 出生先从Z50按起始龄预积分，再整帧加25；不交换两个f32加法次序。
				z := float32(float32(50+float32(100*age)) + 25)
				pick := int(float32(2) * (float32(draws[n*5+4]) / 32768))
				starts := [2]int32{0, 700}
				if frame.World != ([16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 120, z, 200, 1}) || frame.Time.Sequence != int32(pick) || frame.Time.FrameMS != starts[pick] || frame.DrawOrdinal != uint32(n+1) || frame.NodePose == nil || frame.ScalarResult == nil || frame.NodePose.Info().Key.ModelInstanceID != frame.ModelInstanceID || frame.ModelInstanceID == parent.ModelInstanceID {
					t.Fatal("SPN/PREM粒子的独立World/序列/派生身份不符", n, frame)
				}
				if _, err := particle.Definition.NewSampler().Sample(mdx.ClassicSampleInput{Time: frame.Time, InstanceWorld: war3ModelWorld(frame.World), Camera: view.NativeCamera, Opacity: frame.Appearance.Opacity, Scalar: frame.ScalarResult, NodePose: frame.NodePose}); err != nil {
					t.Fatal("SPN的PREM粒子未到主网格采样消费者", err)
				}
			}
			key := premKey{model: parent.ModelInstanceID, generation: parent.Generation, ordinal: 0}
			if pool := doc.prem[key]; len(doc.prem) != 1 || pool.capacity != 9 || len(pool.slots) != 2 || !slices.Equal(pool.live, []uint32{0, 1}) {
				t.Fatal("SPN真实身份未续同池或容量公式改变", key, pool.capacity)
			}
			oldPose := particles[0].NodePose.Info()
			clock.paused = true
			paused, _ := publish(850)
			pauseParticles := r79Particles(paused, particle)
			if len(pauseParticles) != 2 || pauseParticles[0].World != particles[0].World || pauseParticles[1].World != particles[1].World || r8AppPeek(t, owner.random) != draws[10] {
				t.Fatal("SPN/PREM暂停时积分或抽随机")
			}
			clock.paused = false

			// 源于原spawn顺序：PREMSpawn先取三随机词并分配候选ID，随后才查粒子时钟。
			// 仅删调用方clock的粒子行，走真实消费者失败；不加产品注入，也不改已接纳Doc目录。
			beforePool := doc.prem[key]
			beforePool.slots = slices.Clone(beforePool.slots)
			beforePool.live, beforePool.free = slices.Clone(beforePool.live), slices.Clone(beforePool.free)
			beforeNext, beforePose, beforeBundle, beforeEvents := owner.nextModel, owner.poseSerial, doc.lastBundle, doc.events
			assets := clock.assets
			clock.assets = maps.Clone(assets)
			delete(clock.assets, playbackAsset{particle.Key, particle.SourceKey})
			clock.timelineUS = 1100 * 1000
			_, _, failed := owner.publishEffects(ctx, doc, clock, view, now.Add(1100*time.Millisecond))
			clock.assets = assets
			if failed == nil || !strings.Contains(failed.Error(), "PREM粒子子模型不属于当前时钟目录") || !reflect.DeepEqual(doc.prem[key], beforePool) || owner.nextModel != beforeNext || owner.poseSerial != beforePose || doc.lastBundle != beforeBundle || doc.events != beforeEvents || r8AppPeek(t, owner.random) != draws[10] {
				t.Fatal("SPN/PREM失败回写旧池、ID、随机流或已接纳帧", failed)
			}
			continued, status := publish(1100)
			if status.PREMLiveParticles != 4 || len(r79Particles(continued, particle)) != 4 || len(doc.prem[key].slots) != 4 || r8AppPeek(t, owner.random) != draws[20] {
				t.Fatal("失败后未从原池/原随机词续接", status)
			}
			warm, err := owner.installEffects(ctx, p, doc, nil)
			if err != nil || warm != doc || !doc.reframe {
				t.Fatal("SPN/PREM同Doc恢复未进入重送", err)
			}
			again, _ := publish(1100)
			before, after := r79Particles(continued, particle), r79Particles(again, particle)
			if len(after) != 4 || again.SampleSerial <= continued.SampleSerial || r8AppPeek(t, owner.random) != draws[20] {
				t.Fatal("SPN/PREM重送改了粒子集或随机流")
			}
			for n := range before {
				if before[n].ModelInstanceID != after[n].ModelInstanceID || before[n].World != after[n].World || before[n].Time != after[n].Time || after[n].NodePose == nil || after[n].NodePose.Info().SampleSerial != again.SampleSerial {
					t.Fatal("SPN/PREM重送未只换帧头", n)
				}
			}
			doc.lastBundle.pending = false
			retired, status := publish(2700)
			if status.EventSpawns != 0 || status.PREMEmitters != 0 || status.PREMLiveParticles != 0 || len(doc.prem) != 0 || len(r79Particles(retired, particle)) != 0 || r8AppPeek(t, owner.random) != draws[20] {
				t.Fatal("SPN退休后旧PREM池/粒子仍进候选", status)
			}
			// 记录旧帧只验持有关系；World/时基的数值预期已在首次粒子处独立冻结。
			held := r79Particles(first, particle)
			if len(held) != 2 || held[0].World != particles[0].World || held[1].World != particles[1].World || held[0].Time != particles[0].Time || !reflect.DeepEqual(held[0].NodePose.Info(), oldPose) {
				t.Fatal("后续SPN/PREM失败、重送或退休改写旧bundle")
			}
			if err = owner.retireEffects(ctx, doc); err != nil || owner.documents[p.Scene.DocID] != nil {
				t.Fatal("关闭Doc未覆盖SPN/PREM", err)
			}
		})
	}
}

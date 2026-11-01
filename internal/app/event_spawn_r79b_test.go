package app

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

// R79b：SPN子模型自带UBR（仿NeutralBuildingExplosion的UBRxDHLB）；Birth[0,400]内键0与300。
// 子UBR节点pivot(20,0,0)，子世界T(100,200,50)⇒中心(120,200)。
const r79bAppChild = `Version { FormatVersion 800, }
Sequences 1 { Anim "Birth" { Interval {0,400}, NonLooping, } }
Textures 1 { Bitmap { Image "R84/Spark.blp", } }
ParticleEmitter2 "spark" { ObjectId 0, static Speed 0, static Variation 0, static Latitude 0,
static Gravity 0, LifeSpan 2, static EmissionRate 8, static Width 1, static Length 1,
Blend, Rows 1, Columns 1, Head, Time 0.5,
SegmentColor { Color {1,1,1}, Color {1,1,1}, Color {1,1,1}, }
Alpha {255,128,0}, ParticleScaling {1,1,1},
LifeSpanUVAnim {0,0,1}, DecayUVAnim {0,0,1}, TailUVAnim {0,0,1}, TailDecayUVAnim {0,0,1},
TextureID 0, PriorityPlane 0, ReplaceableId 0, }
EventObject "UBRLUBR1" { ObjectId 1, EventTrack 2 { 0, 300, } }
PivotPoints 2 { {0,0,0},{20,0,0}, }`

// 沿R84父（SPN键500）换上带自身UBR的子；子UBR绑定Scale60，与父UBR的100区分。
func r79bAppPrepared(t *testing.T) *sceneimport.Prepared {
	t.Helper()
	p := r84AppPrepared(t)
	parent, child := &p.Scene.Models[0], &p.Scene.Models[1]
	c := r79AppCompile(t, r79bAppChild)
	child.Key, child.SourceKey, child.RuntimeSourceKey = sha256.Sum256([]byte("R79b-child")), sha256.Sum256([]byte("R79b-child-logical")), sha256.Sum256([]byte("R79b-child-runtime"))
	child.NodePose, child.PRE2, child.Events = c.NodePose, c.PRE2, c.Events
	uber := parent.EventResources[0]
	uber.Uber.Scale = 60
	child.EventResources = []render.EventResourceBinding{uber}
	parent.EventResources[2].Asset, parent.EventResources[2].SourceKey = child.Key, child.SourceKey
	return p
}

// SPN子实例按自身播一次锚点越键：出生帧含端触发键0，其后(上次,本次]触发键300，退休后不再触发。
func TestR79bEventSpawnChildOwnEvents(t *testing.T) {
	ctx := context.Background()
	owner, err := NewProcessRuntime(r8AppProcess(t))
	if err != nil {
		t.Fatal(err)
	}
	p := r79bAppPrepared(t)
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal("带自身事件的SPN子未进入效果目录", err)
	}
	clock, view := r13EffectClock(t, p), r13EffectView(t)
	now := time.Unix(400, 0)
	publish := func(ms int64) (render.ModelFrameInput, EffectSnapshot) {
		t.Helper()
		clock.timelineUS = ms * 1000
		in, status, e := owner.publishEffects(ctx, doc, clock, view, now.Add(time.Duration(ms)*time.Millisecond))
		if e != nil {
			t.Fatal("事件发布", ms, e)
		}
		return in, status
	}
	kid := func(in render.ModelFrameInput) int {
		t.Helper()
		n := 0
		for _, g := range in.GroundSplats {
			if g.Center == ([2]float32{120, 200}) {
				if g.Layer != render.GroundSplatUber || g.Half != 60 {
					t.Fatal("子UBR未按子自身绑定放置", g)
				}
				n++
			}
		}
		return n
	}
	publish(0)
	publish(300)
	// F3 t=600：父SPN键500生子；子首见锚点[0,0]含端触发键0。
	f3, status := publish(600)
	if status.EventSpawns != 1 || status.EventCounters != (EventCounters{Fired: 4, Spawned: 1, SplatsCreated: 3}) || kid(f3) != 1 {
		t.Fatal("出生帧子自身键0未含端触发", status.EventCounters, kid(f3))
	}
	// F4 t=900：父(600,900]含SPL750；子(0,300]含键300。
	f4, status := publish(900)
	if status.EventCounters != (EventCounters{Fired: 6, Spawned: 1, SplatsCreated: 5}) || kid(f4) != 2 {
		t.Fatal("子自身键300未按子锚点越键", status.EventCounters, kid(f4))
	}
	// F5 t=1100：子播完退休不再越键；父下圈UBR0照常，已放splat按自身寿命留存。
	f5, status := publish(1100)
	if status.EventSpawns != 0 || status.EventCounters != (EventCounters{Fired: 7, Spawned: 1, SplatsCreated: 6}) || kid(f5) != 2 {
		t.Fatal("子退休后仍越键或splat提前消失", status.EventCounters, kid(f5))
	}
}

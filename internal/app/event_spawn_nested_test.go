package app

import (
	"context"
	"crypto/sha256"
	"slices"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 固定事件链：父SPN键500；子Birth[100,500]在100/300生孙；孙Birth[1000,1700]在1000/1200放UBR。
// 父于t600出生子与首孙，t800再生次孙；子退休后两个孙仍沿各自时钟存活。
func TestEventSpawnNestedSources(t *testing.T) {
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
	// 沿R84的完整地形、纹理与PRE2绑定，公开Game编译固定的新事件源。
	p := r84AppPrepared(t)
	parent, child, grand := p.Scene.Models[0], p.Scene.Models[1], p.Scene.Models[1]
	parentSource := strings.Replace(r84AppParent, "Interval {0,1000},", "Interval {0,3000}, NonLooping,", 1)
	parentDefinition := r79AppCompile(t, parentSource)
	parent.Key, parent.SourceKey, parent.RuntimeSourceKey = sha256.Sum256([]byte("nested-parent")), sha256.Sum256([]byte("nested-parent-logical")), sha256.Sum256([]byte("nested-parent-runtime"))
	parent.Definition, parent.NodePose, parent.Events = parentDefinition.Classic, parentDefinition.NodePose, parentDefinition.Events
	childSource := strings.Replace(r84AppChild, "Interval {0,400}", "Interval {100,500}", 1)
	childSource = strings.Replace(childSource, "PivotPoints 1 { {0,0,0}, }", `EventObject "SPNXGRD1" { ObjectId 1, EventTrack 2 { 100, 300, } }
PivotPoints 2 { {0,0,0},{10,0,0}, }`, 1)
	childDefinition := r79AppCompile(t, childSource)
	child.Key, child.SourceKey, child.RuntimeSourceKey = sha256.Sum256([]byte("nested-child")), sha256.Sum256([]byte("nested-child-logical")), sha256.Sum256([]byte("nested-child-runtime"))
	child.NodePose, child.PRE2, child.Events = childDefinition.NodePose, childDefinition.PRE2, childDefinition.Events
	grandSource := strings.Replace(r79bAppChild, "Interval {0,400}", "Interval {1000,1700}", 1)
	grandSource = strings.Replace(grandSource, "EventTrack 2 { 0, 300, }", "EventTrack 2 { 1000, 1200, }", 1)
	grandDefinition := r79AppCompile(t, grandSource)
	grand.Key, grand.SourceKey, grand.RuntimeSourceKey = sha256.Sum256([]byte("nested-grand")), sha256.Sum256([]byte("nested-grand-logical")), sha256.Sum256([]byte("nested-grand-runtime"))
	grand.NodePose, grand.PRE2, grand.Events = grandDefinition.NodePose, grandDefinition.PRE2, grandDefinition.Events
	if child.PRE2 == nil || child.Events == nil || child.Events.Info().VisualCount != 1 || grand.PRE2 == nil || grand.Events == nil || grand.Events.Info().VisualCount != 1 {
		t.Fatal("固定子孙源未到达PRE2与可视事件前提")
	}
	texture := p.Scene.Textures[0].Key
	parent.EventResources = []render.EventResourceBinding{{SourceOrdinal: 2, Kind: mdx.EventSpawn, Asset: child.Key, SourceKey: child.SourceKey}}
	child.EventResources = []render.EventResourceBinding{{SourceOrdinal: 0, Kind: mdx.EventSpawn, Asset: grand.Key, SourceKey: grand.SourceKey}}
	grand.EventResources = []render.EventResourceBinding{{SourceOrdinal: 0, Kind: mdx.EventUberSplat, Texture: texture, Uber: render.EventUberParams{
		Scale: 60, Birth: 1, Pause: 1, Decay: 2,
		Start: [4]uint8{255, 255, 255, 0}, Middle: [4]uint8{255, 255, 255, 255}, End: [4]uint8{255, 255, 255, 0},
	}}}
	p.Scene.DocID = "event-spawn-nested"
	p.Scene.Models = []render.ModelAsset{parent, child, grand}
	p.Scene.Objects[0].Asset, p.Scene.Objects[0].ModelSourceKey = parent.Key, parent.SourceKey
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal("多层事件源未进入真实宿主目录", err)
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
		// 沿R94的CPU宿主边界确认上一包，使下一次调用走真实pose；不冒GPU呈现。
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
			t.Fatal("多层SPN发布", ms, err)
		}
		return in, status
	}
	// 预期帧由上述字面区间和出生时刻给定；资源链不从发布结果反推。
	check := func(in render.ModelFrameInput, status EffectSnapshot, want EventCounters, childFrame int32, grandFrames ...int32) {
		t.Helper()
		children, grands := r79Particles(in, child), r79Particles(in, grand)
		childCount := 0
		if childFrame >= 0 {
			childCount = 1
		}
		if status.EventCounters != want || status.EventSpawns != uint64(childCount+len(grandFrames)) || status.EventSplats != want.SplatsCreated || len(in.GroundSplats) != int(want.SplatsCreated) || len(children) != childCount || len(grands) != len(grandFrames) || len(in.PRE2DrawModels) != childCount+len(grandFrames) {
			t.Fatal("固定事件链计数或独立存活不符", status.EventCounters, status.EventSpawns, len(children), len(grands), want, grandFrames)
		}
		frames := append(slices.Clone(children), grands...)
		for n, frame := range frames {
			asset, wantFrame := grand, int32(0)
			world := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 110, 50, 200, 1}
			if n < childCount {
				asset, wantFrame = child, childFrame
				world[12] = 100
			} else {
				wantFrame = grandFrames[n-childCount]
			}
			if frame.World != world || frame.Time.Sequence != 0 || frame.Time.FrameMS != wantFrame || frame.NodePose == nil || frame.NodePose.Info().SampleSerial != in.SampleSerial || frame.NodePose.Info().Key.ModelInstanceID != frame.ModelInstanceID {
				t.Fatal("子孙自身时钟、世界或本帧pose身份不符", frame.World, frame.Time, wantFrame)
			}
			if !slices.Contains(in.PRE2DrawModels, render.PRE2ModelIdentity{ModelInstanceID: frame.ModelInstanceID, Generation: frame.Generation}) {
				t.Fatal("子孙未进入真实PRE2提交名单", frame.ModelInstanceID)
			}
			if a, s, err := in.PRE2Bindings.ResolvePRE2Binding(frame.ModelInstanceID); err != nil || a != asset.Key || s != asset.SourceKey {
				t.Fatal("子孙PRE2绑定丢失自身资产或来源", err)
			}
		}
		// 父SPN位置(100,200,50)，子SPN偏移(10,0,0)，孙UBR再偏移(20,0,0)。
		for _, splat := range in.GroundSplats {
			if splat.Layer != render.GroundSplatUber || splat.Texture != texture || splat.Center != ([2]float32{130, 200}) || splat.Half != 60 {
				t.Fatal("孙自身UBR没有消费完整三层位置与资源链", splat)
			}
		}
	}
	zero, status := publish(0)
	check(zero, status, EventCounters{}, -1)
	before, status := publish(499)
	check(before, status, EventCounters{}, -1)
	// t600：父键500出生子；子自己的起点100出生首孙；孙自己的起点1000同帧放UBR。
	birth, status := publish(600)
	first := EventCounters{Fired: 3, Spawned: 2, SplatsCreated: 1}
	check(birth, status, first, 100, 1000)
	// t800：子帧300出生次孙；首孙帧1200放第二个UBR，次孙起点1000也放UBR。
	second, status := publish(800)
	secondCounters := EventCounters{Fired: 6, Spawned: 3, SplatsCreated: 3}
	check(second, status, secondCounters, 300, 1200, 1000)
	// t1001只退休子，两个孙继续自身时钟，次孙越过自身键1200再放UBR。
	complete := EventCounters{Fired: 7, Spawned: 3, SplatsCreated: 4}
	afterChild, status := publish(1001)
	check(afterChild, status, complete, -1, 1401, 1201)
	retired, status := publish(1501)
	check(retired, status, complete, -1)
}

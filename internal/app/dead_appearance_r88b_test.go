package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// R88b：同R82源只把Death改为循环（去NonLooping）。expected事前冻结：死亡外观的RIBB发布每帧都是Death末帧4000，
// PRE2节点世界三帧相同；活RIBB对象照常推进。锁帧前RIBB控制器按循环把4000+Δ回绕到3000+Δ。
func TestR88bLoopingDeathRibbonHeldAtEnd(t *testing.T) {
	source := strings.Replace(string(r82AppSource()), `Anim "Death" { Interval {3000,4000}, NonLooping, }`, `Anim "Death" { Interval {3000,4000}, }`, 1)
	if strings.Contains(source, "NonLooping") {
		t.Fatal("循环Death夹具未替换")
	}
	p, ids := r82AppPreparedSource(t, []byte(source))
	clock := r13EffectClock(t, p)
	if a := clock.objects[ids[1]]; !a.hold || a.sequence != 1 || a.frame != 4000 {
		t.Fatal("死亡外观初始锚点不符", a)
	}
	owner := r16AppOwner(t, &r16AppTicks{})
	ctx := context.Background()
	if err := owner.beginHostRound(ctx, time.Unix(100, 0)); err != nil {
		t.Fatal(err)
	}
	doc, err := owner.installEffects(ctx, p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var held [3]mdx.ClassicMatrix48
	aliveFrame := int32(0)
	for frame := range 3 {
		clock.timelineUS = int64(frame) * 400_000
		input, _ := r16AppFrame(t, owner, doc, clock, time.Unix(100, int64(frame)*400_000_000))
		pub, err := input.ModelPublications.ResolveModelPublication(ids[1], p.Scene.Objects[1].Asset)
		if err != nil {
			t.Fatal(err)
		}
		if info := pub.Info(); info.Sequence != 1 || info.FrameMS != 4000 {
			t.Fatal("循环Death的RIBB控制器离开末帧", frame, info.Sequence, info.FrameMS)
		}
		held[frame] = r82EmitterWorld(t, input, ids[1])
		alive, err := input.ModelPublications.ResolveModelPublication(ids[0], p.Scene.Objects[0].Asset)
		if err != nil || alive.Info().Sequence != 0 {
			t.Fatal("活RIBB对象发布不符", err)
		}
		aliveFrame = alive.Info().FrameMS
	}
	if held[0] != held[1] || held[1] != held[2] {
		t.Fatal("锁帧RIBB对象PRE2节点随时间变化", held[0], held[2])
	}
	if aliveFrame == 0 {
		t.Fatal("活RIBB对象没有推进")
	}
}

// 锁帧锚点的事件窗口：循环Death[3000,4000]锚在4000，经过2500ms仍为[1000,1000]；不锁则展开到3500由越键核逐圈回绕。
func TestR88bHeldAnchorEventWindowStops(t *testing.T) {
	metadata := playbackDefinition{sequences: []mdx.ClassicSequenceInfo{{Index: 0, Name: "Stand", Start: 0, End: 1000, Compiled: true}, {Index: 1, Name: "Death", Start: 3000, End: 4000, Compiled: true}}}
	for _, c := range []struct {
		hold bool
		to   int64
	}{{true, 1000}, {false, 3500}} {
		w, err := eventSequenceWindow(metadata, playbackAnchor{sequence: 1, frame: 4000, timeline: 500, hold: c.hold}, 3000)
		if err != nil || !w.Looping || w.From != 1000 || w.To != c.to {
			t.Fatal("锁帧事件窗口不符", c.hold, w, err)
		}
	}
}

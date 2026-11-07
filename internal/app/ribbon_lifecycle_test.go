package app

import (
	"context"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"testing"
	"time"
)

func TestR16ControllerRibbonPauseHiddenFailureAndFrozenBundle(t *testing.T) {
	ctx := context.Background()
	ticks := &r16AppTicks{}
	r := r16AppOwner(t, ticks)
	p := r16AppPrepared(t, "life", true, false, true, false)
	d, e := r.installEffects(ctx, p, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	clock := r13EffectClock(t, p)
	now := time.Unix(100, 0)
	first, _ := r16AppFrame(t, r, d, clock, now)
	id := p.Scene.Objects[0].ID
	before := d.objects.get(id).publication.Info()
	clock.paused = true
	clock.suspended = true
	d.poseSuspended = true
	calls := ticks.calls
	paused, _ := r16AppFrame(t, r, d, clock, now.Add(time.Second))
	after := d.objects.get(id).publication.Info()
	if ticks.calls != calls+4 || after.FrameMS != before.FrameMS || !after.Paused || paused.Ribbon.Info().ClockDigest == first.Ribbon.Info().ClockDigest {
		t.Fatal("暂停冻结了ring或未控制原动画")
	}
	failedBefore := paused.Ribbon.Info()
	calls = ticks.calls
	ticks.failAt = calls + 3
	_, _, e = r.publishEffects(ctx, d, clock, r13EffectView(t), now.Add(2*time.Second))
	if e == nil || d.lastRibbonSnapshot.Info() != failedBefore || ticks.calls <= calls {
		t.Fatal("候选失败回写已接纳根/回滚外clock", e)
	}
	ticks.failAt = 0
	if e = r.modelFrameResult(ctx, d, paused, render.ErrTerrainScopePending); e != nil {
		t.Fatal(e)
	}
	calls = ticks.calls
	retry, _, e := r.publishEffects(ctx, d, clock, r13EffectView(t), now.Add(3*time.Second))
	if e != nil || retry.SampleSerial != paused.SampleSerial || retry.Ribbon != paused.Ribbon || ticks.calls != calls {
		t.Fatal("重试额外发布", e)
	}
	if e = r.modelFrameResult(ctx, d, retry, nil); e != nil {
		t.Fatal(e)
	}
	// 0-pose只换共同头，controller可seek，视觉正文、时钟和环不变。
	m := d.objects.get(id)
	stamp := m.publication.Info().RibbonFrameStamp
	stamp.SampleSerial++
	q, e := m.ribbon.QuoteUpdate(0)
	if e != nil {
		t.Fatal(e)
	}
	c, e := m.ribbon.BeginUpdate(stamp, q, ribbonBudget())
	if e != nil {
		t.Fatal(e)
	}
	frame := int32(50)
	if e = c.SetPlayback(mdx.ModelPlaybackInput{FrameMS: &frame}); e != nil {
		t.Fatal(e)
	}
	_, pub, e := c.Freeze()
	if e != nil {
		t.Fatal(e)
	}
	if pub.Info().FrameMS != 50 || pub.Info().VisualFrameMS != m.publication.Info().VisualFrameMS || pub.Info().LastPoseStamp != m.publication.Info().LastPoseStamp || pub.ClassicInput(255).Time != m.publication.ClassicInput(255).Time {
		t.Fatal("0-pose把controller时刻冒视觉")
	}
	calls = ticks.calls
	if e = r.globalStep(ctx, now.Add(4*time.Second), true, mdx.PRE2ClockStamp{DocID: d.docID}); e != nil {
		t.Fatal(e)
	}
	if ticks.calls != calls {
		t.Fatal("Host无pose读tick")
	}
	clock.paused = false
	clock.suspended = false
	ticks.values = append(make([]uint32, ticks.calls), 6000, 6001, 6002, 6003)
	r16AppFrame(t, r, d, clock, now.Add(6*time.Second))
	if d.objects.get(id).publication.Info().Paused {
		t.Fatal("legacy suspended泄漏为native pause")
	}
}
func TestR16ControllerRibbonCrossDocOwnersAndWarmRecovery(t *testing.T) {
	ctx := context.Background()
	ticks := &r16AppTicks{}
	r := r16AppOwner(t, ticks)
	p := r16AppPrepared(t, "one", false, false, true, false)
	d, e := r.installEffects(ctx, p, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	clock := r13EffectClock(t, p)
	input, _ := r16AppFrame(t, r, d, clock, time.Unix(100, 0))
	second := *p
	second.Scene = p.Scene
	second.Scene.DocID = "two"
	d2, e := r.installEffects(ctx, &second, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	if len(r.prototypes) != 1 || d.objects.get(p.Scene.Objects[0].ID).key.ModelInstanceID == d2.objects.get(p.Scene.Objects[0].ID).key.ModelInstanceID {
		t.Fatal("同源跨Doc原型/实例生命周期错")
	}
	calls := ticks.calls
	state := d.objects.get(p.Scene.Objects[0].ID).ribbon
	warm, e := r.installEffects(ctx, p, d, nil)
	if e != nil || warm != d || warm.objects.get(p.Scene.Objects[0].ID).ribbon != state || ticks.calls != calls || warm.lastBundle.input.Ribbon != input.Ribbon {
		t.Fatal("暖恢复重建环/偷取时", e)
	}
	bad := *p
	bad.Scene = p.Scene
	bad.Scene.Models = append([]render.ModelAsset(nil), p.Scene.Models...)
	bad.Scene.Models[0].Key[0] ^= 1
	if _, e = r.installEffects(ctx, &bad, d, nil); e == nil || d.objects.get(p.Scene.Objects[0].ID).ribbon != state {
		t.Fatal("错误恢复目录改变已接纳根")
	}
	if e = r.retireEffects(ctx, d); e != nil || len(r.prototypes) != 1 {
		t.Fatal("第一Doc退出影响另一Doc", e)
	}
	digest := input.Ribbon.Info().Digest
	if e = r.retireEffects(ctx, d2); e != nil || len(r.prototypes) != 0 {
		t.Fatal("最后owner未退休", e)
	}
	if input.Ribbon.Info().Digest != digest {
		t.Fatal("销毁改写旧冻结输入")
	}
	if e = r.Close(); e != nil {
		t.Fatal(e)
	}
	t.Run("通用shore同体恢复", func(t *testing.T) {
		r := r16AppOwner(t, &r16AppTicks{})
		p := r16AppPrepared(t, "shore", true, false, true, true)
		d, e := r.installEffects(ctx, p, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		in, s := r16AppFrame(t, r, d, r13EffectClock(t, p), time.Unix(100, 0))
		if s.ShoreInstances == 0 || len(in.DerivedModels) == 0 || in.Ribbon == nil {
			t.Fatal("通用shore未接Ribbon")
		}
		for _, v := range in.DerivedModels {
			if v.Publication == nil || v.Publication.Info().Key.ModelInstanceID != v.ModelInstanceID {
				t.Fatal("shore共同发布身份缺失")
			}
		}
	})
	t.Run("岸浪宿主轮与无pose边界", func(t *testing.T) {
		ticks := &r16AppTicks{}
		r := r16AppOwner(t, ticks)
		p := r16AppPrepared(t, "shore-clocks", false, false, true, true)
		d, e := r.installEffects(ctx, p, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		clock := r13EffectClock(t, p)
		base := time.Unix(200, 0)
		in, _ := r16AppFrame(t, r, d, clock, base)
		previous := in.DerivedModels[0].Publication.Info().PreviewGlobalElapsedMS
		clock.installed(base)
		if _, e = r.installEffects(ctx, p, d, nil); e != nil {
			t.Fatal(e)
		}
		in, _ = r16AppFrame(t, r, d, clock, base.Add(time.Second))
		current := in.DerivedModels[0].Publication.Info().PreviewGlobalElapsedMS
		if current-previous != 1000 || r.hostIncrementMS != 1000 {
			t.Fatal("暖installed吞宿主实际增量", current-previous, r.hostIncrementMS)
		}
		previous = current
		calls := ticks.calls
		for _, ms := range []int{1200, 1400} {
			if e = r.beginHostRound(ctx, base.Add(time.Duration(ms)*time.Millisecond)); e != nil {
				t.Fatal(e)
			}
		}
		if ticks.calls != calls+2 {
			t.Fatal("无pose轮补取Ribbon tick")
		}
		in, _ = r16AppFrame(t, r, d, clock, base.Add(1600*time.Millisecond))
		current = in.DerivedModels[0].Publication.Info().PreviewGlobalElapsedMS
		if current-previous != 200 || r.hostIncrementMS != 200 {
			t.Fatal("shore把每模型距上次pose累计差冒本轮增量", current-previous)
		}
		previous = current
		in, _ = r16AppFrame(t, r, d, clock, base.Add(4*time.Second))
		current = in.DerivedModels[0].Publication.Info().PreviewGlobalElapsedMS
		if current-previous != 2400 || r.hostIncrementMS != 2400 {
			t.Fatal("真正无host轮长间隔被重基", current-previous)
		}
	})
}

package render

import (
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 外部GPU测试只借原R41系统做一次全局Step，不暴露产品写粒子入口。
func R55TestGlobalStep(t testing.TB, rt *R41VisibilityRuntime, seconds float32) {
	t.Helper()
	rt.particles.Step(t, seconds)
}

// 在首个全局Step前后按实际计数封印；不能套用R41固定StepSerial=1的演示头。
func r55BeginParticles(t testing.TB, rt *R41VisibilityRuntime, r *Renderer) (*mdx.PRE2System, mdx.PRE2ClockStamp) {
	t.Helper()
	stamp := r41ParticleStamp(rt.stamp(r))
	stamp.StepSerial = rt.particles.StepSerial
	particles, err := rt.particles.System.BeginStep(stamp)
	if err != nil {
		t.Fatal(err)
	}
	return particles, stamp
}

func r55PublishPlain(t testing.TB, rt *R41VisibilityRuntime, r *Renderer, time mdx.ClassicTime, delta float32, preF bool) {
	t.Helper()
	id := rt.order[0]
	rt.pose++
	particles, _ := r55BeginParticles(t, rt, r)
	a := rt.assets[id]
	if err := particles.PublishParams(rt.particles.Keys[id], mdx.PRE2PublishInput{NodeDomain: a.NodeDomain, VisibilityDomain: a.VisibilityDomain, VisibilityPreF: preF, Time: time, ModelWorld: war3World(rt.worlds[id]), Camera: r.view.NativeCamera, Deltas: []mdx.PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: delta}}}); err != nil {
		t.Fatal("R55纯效果真实发布失败", err)
	}
	rt.particles.System, rt.global = particles, time.GlobalElapsedMS
}

// mixed使用真实候选、正播放倍率和opaque node回调；不手填node token。
func r55PublishMixed(t testing.TB, rt *R41VisibilityRuntime, r *Renderer, increment int32) {
	t.Helper()
	id := rt.order[0]
	rt.pose++
	stamp := rt.stamp(r)
	particles, _ := r55BeginParticles(t, rt, r)
	quote, err := rt.states[id].QuoteUpdate(1)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := rt.states[id].BeginUpdate(stamp, quote, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	defer candidate.Abort()
	speed, paused := float32(1), false
	play := mdx.ModelPlaybackInput{Speed: &speed, Paused: &paused}
	if rt.publications[id] == nil {
		sequence, frame, global := int32(0), int32(0), uint32(0)
		play.Sequence, play.FrameMS, play.GlobalElapsedMS = &sequence, &frame, &global
	}
	if err = candidate.SetPlayback(play); err != nil {
		t.Fatal(err)
	}
	if err = candidate.AdvanceAnimation(mdx.ModelAnimationInput{IncrementMS: &increment}); err != nil {
		t.Fatal(err)
	}
	a := rt.assets[id]
	hooks := mdx.ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, nil }, PublishPRE2Node: func(node *mdx.ModelNodePublication) error {
		return particles.PublishModelNode(rt.particles.Keys[id], node)
	}}
	if err = candidate.Publish(mdx.ModelPoseInput{NodeDomain: a.NodeDomain, VisibilityDomain: a.VisibilityDomain, InstanceWorld: war3World(rt.worlds[id]), Camera: r.view.NativeCamera}, hooks); err != nil {
		t.Fatal(err)
	}
	state, publication, err := candidate.Freeze()
	if err != nil {
		t.Fatal(err)
	}
	if publication.Info().Speed != 1 || publication.Info().NodeDomain != a.NodeDomain || publication.Info().VisibilityDomain != a.VisibilityDomain {
		t.Fatal("R55共同publication丢失实际倍率或域")
	}
	rt.states[id], rt.publications[id], rt.particles.System = state, publication, particles
	rt.global = publication.Info().PreviewGlobalElapsedMS
}

// 首次零发布、正发布、全局清门、目标正发布各恰一次。
func R55TestWarmMotion(t testing.TB, rt *R41VisibilityRuntime, r *Renderer, mixed bool) {
	t.Helper()
	check := func(mask, want uint32) {
		particles, stamp := r55BeginParticles(t, rt, r)
		rt.particles.System = particles
		snapshot, err := particles.Snapshot(mdx.PRE2SnapshotInput{Stamp: stamp})
		if err != nil {
			t.Fatal(err)
		}
		emitter, err := snapshot.Emitter(0)
		if err != nil || emitter.RuntimeFlags&mask != want || len(emitter.Live) != 0 {
			t.Fatal("R55冷门顺序或预热出生错误", err, emitter.RuntimeFlags, len(emitter.Live))
		}
	}
	if mixed {
		r55PublishMixed(t, rt, r, 0)
		check(0x880, 0x80)
		r55PublishMixed(t, rt, r, 1)
		check(0x8c0, 0x8c0)
		R55TestGlobalStep(t, rt, .001)
		check(0x8c0, 0x800)
		r55PublishMixed(t, rt, r, 500)
	} else {
		r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 0}, 0, false)
		check(0x880, 0x80)
		r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 1, GlobalElapsedMS: 1}, .001, true)
		check(0x8c0, 0x8c0)
		R55TestGlobalStep(t, rt, .001)
		check(0x8c0, 0x800)
		r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 501, GlobalElapsedMS: 501}, .5, true)
	}
}

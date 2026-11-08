package mdx

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

func TestPRE2DeferredModelUpdateAndCatchup(t *testing.T) {
	const emitterCount = 2
	const tick float32 = .125
	source := r13System(t)
	key := PRE2ModelKey{"doc", 1, 1}
	process := r13Construct(t, source, r13PRE2Definition(t, emitterCount, "", "", []int{-1, 0}), key)
	if err := source.PublishParams(key, r13Publish(emitterCount, .5)); err != nil {
		t.Fatal(err)
	}
	if err := source.Step(tick); err != nil {
		t.Fatal(err)
	}
	before := r113PRE2Snapshot(t, source)
	candidate, err := source.BeginStep(source.stamp)
	if err != nil {
		t.Fatal(err)
	}
	// 私有模型时钟、发射器小头及池来自 pre2_runtime.go，由 R13 公开发布夹具生成。
	model := *source.getModel(key)
	model.emitters = slices.Clone(model.emitters)
	var heads [emitterCount]pre2Emitter
	var pools [emitterCount]r113PRE2PoolIdentity
	for i, id := range model.emitters {
		e := source.getEmitter(id)
		if e.flags&0xc0 != 0 || len(e.live) == 0 {
			t.Fatal("夹具需要真实活动粒子及已消费的发布标记", id)
		}
		heads[i], pools[i] = *e, r113PRE2Pool(e)
	}
	checkDeferred := func(flag uint32) {
		t.Helper()
		for i, id := range model.emitters {
			want := heads[i]
			want.flags |= flag
			want.headShared = false
			e := candidate.getEmitter(id)
			if e == nil || e == source.getEmitter(id) || *e != want || r113PRE2Pool(e) != pools[i] {
				t.Fatal("延期应只改变候选小头的本轮标记", id, flag)
			}
		}
		if !reflect.DeepEqual(candidate.getModel(key), &model) {
			t.Fatal("延期改写了模型时钟、发布状态或成员")
		}
	}
	for i := 0; i < 2; i++ {
		if err = candidate.DeferModelUpdate(key); err != nil {
			t.Fatal(err)
		}
		checkDeferred(0x40)
		r113PRE2Unchanged(t, source, before)
		if err = candidate.Step(tick); err != nil {
			t.Fatal(err)
		}
		checkDeferred(0)
		if got := r113PRE2Snapshot(t, candidate).Info(); got != before.Info() {
			t.Fatal("延期后的全局推进改写了逻辑正文或目录", got, before.Info())
		}
	}

	reference, err := source.BeginStep(source.stamp)
	if err != nil {
		t.Fatal(err)
	}
	catchup := r13Publish(emitterCount, 2*tick)
	catchup.Time.FrameMS += 250
	catchup.ModelWorld[12] = 32
	if err = reference.PublishParams(key, catchup); err != nil {
		t.Fatal(err)
	}
	if err = candidate.PublishParamsUniformDelta(key, catchup, 2*tick); err != nil {
		t.Fatal(err)
	}
	if got, want := r113PRE2Snapshot(t, candidate).Info(), r113PRE2Snapshot(t, reference).Info(); got != want || candidate.getModel(key).time != catchup.Time {
		t.Fatal("累计补算应等于同根单次发布", got, want)
	}

	other := PRE2ModelKey{"doc", 2, 1}
	tx, err := process.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err = candidate.CloneInstance(other, 1, tx); err != nil {
		tx.Abort()
		t.Fatal(err)
	}
	tx.Commit()
	if err = candidate.DeferModelUpdate(other); err != nil || candidate.getModel(other).published || len(candidate.active) != emitterCount {
		t.Fatal("构造后的 Held 实例应允许只置本轮标记", err)
	}
	if err = candidate.PublishParams(other, r13Publish(emitterCount, .5)); err != nil {
		t.Fatal(err)
	}
	if err = candidate.Step(tick); err != nil {
		t.Fatal(err)
	}
	firstParticle := func(key PRE2ModelKey) PRE2Particle {
		t.Helper()
		e := candidate.getEmitter(candidate.getModel(key).emitters[0])
		if e == nil || len(e.live) == 0 {
			t.Fatal("夹具缺少活动粒子", key)
		}
		return e.particles[e.live[0]]
	}
	old, oldOther := firstParticle(key), firstParticle(other)
	if err = candidate.DeferModelUpdate(key); err != nil {
		t.Fatal(err)
	}
	if err = candidate.Step(tick); err != nil || firstParticle(key) != old || firstParticle(other).Age != oldOther.Age+tick {
		t.Fatal("同轮仅目标实例延期，其它实例应全局推进", err)
	}
	if err = candidate.Step(tick); err != nil || firstParticle(key).Age != old.Age+tick {
		t.Fatal("下一轮应恢复目标实例的全局推进", err)
	}

	if err = candidate.DeferModelUpdate(key); err != nil {
		t.Fatal(err)
	}
	if err = candidate.RetireInstance(key); err != nil || candidate.ModelReferences(key) != emitterCount {
		t.Fatal("退休应保有仍活动的尾部", err)
	}
	if err = candidate.DeferModelUpdate(key); !errors.Is(err, ErrPRE2Input) {
		t.Fatal("已退休模型应拒绝新延期", err)
	}
	for i := 0; i < 8; i++ {
		if err = candidate.Step(.5); err != nil {
			t.Fatal(err)
		}
	}
	if candidate.ModelReferences(key) != 0 || candidate.ModelReferences(other) != emitterCount {
		t.Fatal("退休尾应自然释放并保有其它模型")
	}
	r113PRE2Unchanged(t, source, before)
}

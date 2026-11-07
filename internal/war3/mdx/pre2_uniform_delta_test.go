package mdx

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestPRE2UniformPublishDelta(t *testing.T) {
	source := r13System(t)
	key := PRE2ModelKey{"doc", 1, 1}
	r13Construct(t, source, r13PRE2Definition(t, 3, "", "", []int{-1, 0, 0}), key)
	initial := r113PRE2Snapshot(t, source)
	perSlot, uniform := source, source
	check := func(a, b *PRE2System) {
		t.Helper()
		if !reflect.DeepEqual(r113PRE2Snapshot(t, a), r113PRE2Snapshot(t, b)) || a.Cost() != b.Cost() {
			t.Fatal("统一delta改变了完整快照、随机续态、槽序或实际统计")
		}
	}
	for _, seconds := range []float32{0, .125, -.125, .5} {
		beforePerSlot, beforeUniform := r113PRE2Snapshot(t, perSlot), r113PRE2Snapshot(t, uniform)
		nextPerSlot, err := perSlot.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		nextUniform, err := uniform.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		input := r13Publish(3, seconds)
		if err = nextPerSlot.PublishParams(key, input); err != nil {
			t.Fatal("旧逐槽合法发布失败", seconds, err)
		}
		// 新入口不消费旧列：故意给错误数量、源序和非有限值，真实秒值只取scalar。
		input.Deltas = []PRE2EmitterDelta{{SourceOrdinal: 99, Seconds: float32(math.NaN())}}
		if err = nextUniform.PublishParamsUniformDelta(key, input, seconds); err != nil {
			t.Fatal("统一秒值发布失败或误消费旧delta列", seconds, err)
		}
		check(nextPerSlot, nextUniform)
		for _, system := range []*PRE2System{nextPerSlot, nextUniform} {
			if err = system.Step(.125); err != nil {
				t.Fatal(err)
			}
			if err = system.Step(.125); err != nil {
				t.Fatal(err)
			}
		}
		check(nextPerSlot, nextUniform)
		r113PRE2Unchanged(t, perSlot, beforePerSlot)
		r113PRE2Unchanged(t, uniform, beforeUniform)
		perSlot, uniform = nextPerSlot, nextUniform
	}
	r113PRE2Unchanged(t, source, initial)
	for _, seconds := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		candidate, err := source.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		before, cost := r113PRE2Snapshot(t, candidate), candidate.Cost()
		// 私有模型与统计来自pre2_runtime.go，有限性失败不得连冷域绑定一起接纳。
		model, sums := *candidate.getModel(key), candidate.sums
		input := r13Publish(3, 0)
		input.NodeDomain, input.VisibilityDomain = ClassicNodeGameArithmetic, PRE2VisibilityGame
		err = candidate.PublishParamsUniformDelta(key, input, seconds)
		if !errors.Is(err, ErrPRE2Input) || !reflect.DeepEqual(*candidate.getModel(key), model) || candidate.sums != sums || candidate.Cost() != cost {
			t.Fatal("非有限统一秒值未拒绝或改写了冷模型与统计", err)
		}
		r113PRE2Unchanged(t, candidate, before)
		r113PRE2Unchanged(t, source, initial)
	}
	var absent *PRE2System
	input := r13Publish(3, 0)
	badSeconds := float32(math.NaN())
	if err := absent.PublishParamsUniformDelta(key, input, badSeconds); err == nil || err.Error() != p2err("系统未构造").Error() {
		t.Fatal("统一入口改变了系统门先于秒值校验的顺序", err)
	}
	if err := source.PublishParamsUniformDelta(PRE2ModelKey{"doc", 99, 1}, input, badSeconds); err == nil || err.Error() != p2err("发布模型不在实际目录").Error() {
		t.Fatal("统一入口改变了实际模型门先于秒值校验的顺序", err)
	}
}

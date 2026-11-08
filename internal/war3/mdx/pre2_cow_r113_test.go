package mdx

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

type r113PRE2PoolIdentity struct {
	particles *PRE2Particle
	slots     *uint32
	capacity  [2]int
}

// 私有池来自公开构造和发布；以实际cap的backing身份核首写分离，包含len0的目录。
func r113PRE2Pool(e *pre2Emitter) r113PRE2PoolIdentity {
	out := r113PRE2PoolIdentity{capacity: [2]int{cap(e.particles), cap(e.slots)}}
	if cap(e.particles) != 0 {
		out.particles = unsafe.SliceData(e.particles)
	}
	if cap(e.slots) != 0 {
		out.slots = unsafe.SliceData(e.slots)
	}
	return out
}

func r113PRE2Setup(t testing.TB, source []byte, count int, delta float32) (*PRE2System, PRE2ModelKey) {
	t.Helper()
	d, err := CompilePRE2(source, ClassicCompileOptions{Format: ClassicTextMDL, Target: ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("合法R13源未到达PRE2构造", err)
	}
	s := r13System(t)
	key := PRE2ModelKey{"doc", 1, 1}
	r13Construct(t, s, d, key)
	in := r13Publish(count, delta)
	in.Time.FrameMS = 0
	if err = s.PublishParams(key, in); err != nil {
		t.Fatal("合法初次发布失败", err)
	}
	return s, key
}

func r113PRE2Snapshot(t testing.TB, s *PRE2System) *PRE2RenderSnapshot {
	t.Helper()
	snapshot, err := s.Snapshot(PRE2SnapshotInput{Stamp: s.stamp})
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func r113PRE2Unchanged(t testing.TB, s *PRE2System, before *PRE2RenderSnapshot) {
	t.Helper()
	if after := r113PRE2Snapshot(t, s); after.Info() != before.Info() {
		t.Fatal("另一分支写回了冻结的源根", after.Info(), before.Info())
	}
}

func r113PRE2Detached(t testing.TB, e *pre2Emitter, before r113PRE2PoolIdentity) {
	t.Helper()
	after := r113PRE2Pool(e)
	// 第十六批容量合同：原18个实际槽现在对应18容量，首写仍须分离两列。
	if before.capacity != ([2]int{18, 18}) || after.capacity != before.capacity ||
		after.particles == before.particles || after.slots == before.slots || unsafe.SliceData(e.live) != after.slots {
		t.Fatal("首次真实写入未分离两个backing、绑定live前缀或保留实际cap", before, after)
	}
}

func TestR113PRE2WarmCloneFirstWriteIsolation(t *testing.T) {
	t.Run("source_siblings_reclone_and_no_write", func(t *testing.T) {
		source, key := r113PRE2Setup(t, r13PRE2Source(1, "", "", nil), 1, .5)
		id := source.getModel(key).emitters[0]
		e := source.getEmitter(id)
		// R13事前冻结的rate8/life2仍形成18槽；第十六批容量为18，四次出生仍按LIFO取17..14。
		free := r13PRE2Free(e)
		if len(e.particles) != 18 || len(e.live) != 4 || len(free) != 14 || e.live[0] != 17 || e.live[3] != 14 || free[len(free)-1] != 13 {
			t.Fatal("公开输入未得到事前池/slot预期", e.live, free)
		}
		oldPool := r113PRE2Pool(e)
		oldState := e.pre2EmitterState
		before := r113PRE2Snapshot(t, source)
		frozen, err := before.BorrowEmitter(0)
		if err != nil || len(frozen.Live) != 4 {
			t.Fatal("未冻结实际live消费者", err)
		}
		oldLive := append([]PRE2LiveParticle(nil), frozen.Live...)
		first, err := source.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		second, err := source.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		// 私有小头与固定身份来自pre2_runtime.go，未写小头仍共享。
		if first.getEmitter(id) != e || second.getEmitter(id) != e || first.getModel(key) != source.getModel(key) ||
			first.getEmitter(id).pre2EmitterIdentity != e.pre2EmitterIdentity || second.getEmitter(id).pre2EmitterIdentity != e.pre2EmitterIdentity ||
			r113PRE2Pool(first.getEmitter(id)) != oldPool || r113PRE2Pool(second.getEmitter(id)) != oldPool ||
			first.getEmitter(id).pre2EmitterState != oldState || second.getEmitter(id).pre2EmitterState != oldState {
			t.Fatal("克隆未共享未写小头、固定身份及参数正文和两个backing")
		}
		if err = first.Step(.125); err != nil || r113PRE2Pool(first.getEmitter(id)) != oldPool || first.getEmitter(id).pre2EmitterState != oldState {
			t.Fatal("全局40跳过仍复制了参数正文或改写了粒子池", err)
		}
		tiny := r13Publish(1, float32(math.Ldexp(1, -23)))
		if err = first.PublishParams(key, tiny); err != nil || r113PRE2Pool(first.getEmitter(id)) != oldPool {
			t.Fatal("微小delta的头发布仍复制了粒子池", err)
		}
		for _, current := range first.emitters {
			emitterID := current.id
			sharedState := current.pre2EmitterState == source.getEmitter(emitterID).pre2EmitterState
			wantShared := emitterID != id
			if current.stateShared != wantShared || sharedState != wantShared {
				t.Fatal("首次参数写未分离已写状态或保留未触共享", emitterID)
			}
		}
		ownedState := first.getEmitter(id).pre2EmitterState
		if err = first.Step(0); err != nil {
			t.Fatal("Step0有live必须真实进入写门", err)
		}
		r113PRE2Detached(t, first.getEmitter(id), oldPool)
		firstPool := r113PRE2Pool(first.getEmitter(id))
		if err = first.Step(0); err != nil || r113PRE2Pool(first.getEmitter(id)) != firstPool || first.getEmitter(id).pre2EmitterState != ownedState {
			t.Fatal("独占参数正文或池的后续写又复制", err)
		}
		r113PRE2Unchanged(t, source, before)
		r113PRE2Unchanged(t, second, before)
		if err = source.PublishParams(key, r13Publish(1, .125)); err != nil {
			t.Fatal(err)
		}
		r113PRE2Detached(t, source.getEmitter(id), oldPool)
		r113PRE2Unchanged(t, second, before)
		if err = second.PublishParams(key, r13Publish(1, .125)); err != nil {
			t.Fatal(err)
		}
		r113PRE2Detached(t, second.getEmitter(id), oldPool)
		if r113PRE2Pool(source.getEmitter(id)) == r113PRE2Pool(second.getEmitter(id)) {
			t.Fatal("两个写分支仍共享同一可写池")
		}
		reclone, err := first.WarmClone()
		if err != nil || r113PRE2Pool(reclone.getEmitter(id)) != firstPool {
			t.Fatal("再clone未共享当前分支的池", err)
		}
		recloneBefore := r113PRE2Snapshot(t, reclone)
		if err = first.Step(.125); err != nil {
			t.Fatal(err)
		}
		r113PRE2Detached(t, first.getEmitter(id), firstPool)
		r113PRE2Unchanged(t, reclone, recloneBefore)
		firstBefore := r113PRE2Snapshot(t, first)
		if err = reclone.PublishParams(key, r13Publish(1, .125)); err != nil {
			t.Fatal(err)
		}
		r113PRE2Detached(t, reclone.getEmitter(id), firstPool)
		r113PRE2Unchanged(t, first, firstBefore)
		again, err := before.BorrowEmitter(0)
		if err != nil || !reflect.DeepEqual(again.Live, oldLive) || !reflect.DeepEqual(frozen.Live, oldLive) {
			t.Fatal("系统分支写回了旧冻结消费者", err)
		}
	})
	t.Run("empty_step_and_budget_shallow_clone", func(t *testing.T) {
		source := r13System(t)
		key := PRE2ModelKey{"doc", 1, 1}
		r13Construct(t, source, r13PRE2Definition(t, 1, "", "", nil), key)
		id := source.getModel(key).emitters[0]
		oldState := source.getEmitter(id).pre2EmitterState
		sourceBefore := r113PRE2Snapshot(t, source)
		// 显式预算使BeginStep经系统临时浅拷贝，真实emitter上的共享位仍须约束源根。
		candidate, err := source.BeginStep(source.stamp, source.options.Budget)
		if err != nil {
			t.Fatal(err)
		}
		e := candidate.writableEmitter(id)
		e.flags |= 0xc0
		if err = candidate.globalStepEmitter(e, 0); err != nil || e.flags&0xc0 != 0 || e.pre2EmitterState != oldState {
			t.Fatal("仅清flags分离了参数正文", err)
		}
		if err = candidate.stepEmitter(e, 0); err != nil || e.pre2EmitterState != oldState {
			t.Fatal("空池仅flags步进分离了参数正文", err)
		}
		r113PRE2Unchanged(t, source, sourceBefore)
		before := r113PRE2Snapshot(t, candidate)
		if err = source.PublishParams(key, r13Publish(1, 0)); err != nil || source.getEmitter(id).pre2EmitterState == oldState || e.pre2EmitterState != oldState {
			t.Fatal("临时浅拷贝路径未隔离源根的后续参数写", err)
		}
		r113PRE2Unchanged(t, candidate, before)
		sourceBefore = r113PRE2Snapshot(t, source)
		game := r13Publish(1, 0)
		game.NodeDomain, game.VisibilityDomain = ClassicNodeGameArithmetic, PRE2VisibilityGame
		if err = candidate.PublishParams(key, game); err != nil || e.nodeDomain != ClassicNodeGameArithmetic || e.visibilityDomain != PRE2VisibilityGame ||
			source.getEmitter(id).nodeDomain != ClassicNodeLegacy || source.getEmitter(id).visibilityDomain != PRE2VisibilityLegacy ||
			e.pre2EmitterIdentity != source.getEmitter(id).pre2EmitterIdentity {
			t.Fatal("共享固定身份后，两域绑定未保持候选独占", err)
		}
		r113PRE2Unchanged(t, source, sourceBefore)
	})
	t.Run("real_model_node_publication", func(t *testing.T) {
		body := r16MixedSource(true)
		model := r16New(t, r16Compile(t, body))
		source := r13System(t)
		key := PRE2ModelKey{"r16", 1, 1}
		r13Construct(t, source, r16PRE2Definition(t, body), key)
		for serial, tick := range []uint32{250, 500} {
			candidate := r16PRE2Candidate(t, source, r16Stamp(uint64(serial+1)))
			id := source.getModel(key).emitters[0]
			before := r113PRE2Snapshot(t, source)
			pool := r113PRE2Pool(source.getEmitter(id))
			oldState := source.getEmitter(id).pre2EmitterState
			c := r16Candidate(t, model, uint64(serial+1), 1)
			if err := c.AdvanceAnimation(ModelAnimationInput{AnimationCurrentMS: &tick}); err != nil {
				t.Fatal(err)
			}
			if err := c.Publish(r16Pose(8), ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return tick, nil }, PublishPRE2Node: func(n *ModelNodePublication) error { return candidate.PublishModelNode(key, n) }}); err != nil {
				t.Fatal("真实opaque node发布失败", err)
			}
			if len(candidate.getEmitter(id).live) != (serial+1)*2 {
				t.Fatal("rate8乘两次.25的事前出生数改变", len(candidate.getEmitter(id).live))
			}
			if candidate.getEmitter(id).pre2EmitterState == oldState || source.getEmitter(id).pre2EmitterState != oldState {
				t.Fatal("混合Ribbon同步参数发布未隔离状态正文")
			}
			if serial != 0 {
				r113PRE2Detached(t, candidate.getEmitter(id), pool)
			}
			r113PRE2Unchanged(t, source, before)
			var err error
			model, _, err = c.Freeze()
			if err != nil {
				t.Fatal(err)
			}
			source = candidate
		}
	})
}

func TestR113PRE2WarmCloneGrowthBudgetAndRetirement(t *testing.T) {
	t.Run("whole_growth_and_partial_candidate_failure", func(t *testing.T) {
		body := string(r13PRE2Source(2, "", "", nil))
		at := strings.LastIndex(body, "static EmissionRate 8,")
		body = body[:at] + strings.Replace(body[at:], "static EmissionRate 8,", "EmissionRate 2 { DontInterp, 0: 8, 100: 100, }", 1)
		source, key := r113PRE2Setup(t, []byte(body), 2, .5)
		before := r113PRE2Snapshot(t, source)
		ids := source.getModel(key).emitters
		{
			candidate, err := source.WarmClone()
			if err != nil {
				t.Fatal(err)
			}
			in := r13Publish(2, .125)
			in.Time.FrameMS = 100
			err = candidate.PublishParams(key, in)
			{
				e := candidate.getEmitter(ids[1])
				// 第十六批容量合同只去掉预留尾段，rate100的实际槽数仍是230。
				if err != nil || len(e.particles) != 230 || r113PRE2Pool(e).capacity != ([2]int{230, 230}) {
					t.Fatal("增长未保rate100的230槽及精确容量", err, len(e.particles), r113PRE2Pool(e))
				}
				grown := r113PRE2Pool(e)
				if err = candidate.Step(0); err != nil {
					t.Fatal(err)
				}
				if err = candidate.Step(0); err != nil || r113PRE2Pool(e) != grown {
					t.Fatal("增长成功后未保独占池", err)
				}
			}
			if candidate.sums.allocated != candidate.Cost().AllocatedParticles {
				t.Fatal("分离/增长改变了原预算和")
			}
			r113PRE2Unchanged(t, source, before)
		}
	})
	t.Run("exact_slot_budget_and_high_water", func(t *testing.T) {
		body := strings.Replace(string(r13PRE2Source(1, "", "", nil)), "static EmissionRate 8,", "EmissionRate 3 { DontInterp, 0: 8, 100: 100, 200: 8, }", 1)
		source, key := r113PRE2Setup(t, []byte(body), 1, .5)
		before := r113PRE2Snapshot(t, source)
		id := source.getModel(key).emitters[0]
		// 第十六批容量合同：两次f32乘法得到230实际槽，单发射器的总条数边界也是230。
		for _, limit := range []uint64{229, 230} {
			candidate, err := source.BeginStep(source.stamp, PRE2Budget{MaxParticles: limit})
			if err != nil {
				t.Fatal(err)
			}
			e := candidate.getEmitter(id)
			pool, sums := r113PRE2Pool(e), candidate.sums
			particles := append([]PRE2Particle(nil), e.particles...)
			slots := append([]uint32(nil), e.slots...)
			in := r13Publish(1, .125)
			in.Time.FrameMS = 100
			err = candidate.PublishParams(key, in)
			e = candidate.getEmitter(id)
			if limit == 229 {
				if !errors.Is(err, ErrPRE2Budget) || r113PRE2Pool(e) != pool || candidate.sums != sums || candidate.Cost().AllocatedParticles != 18 ||
					!reflect.DeepEqual(e.particles, particles) || !reflect.DeepEqual(e.slots, slots) || len(e.live) != 4 {
					t.Fatal("不足230条未拒绝或失败改写了原池、槽和统计", err, candidate.Cost())
				}
			} else {
				if err != nil || len(e.particles) != 230 || len(e.slots) != 230 || r113PRE2Pool(e).capacity != ([2]int{230, 230}) ||
					candidate.sums.allocated != 230 || candidate.Cost().AllocatedParticles != 230 {
					t.Fatal("230条精确边界未成功接纳实际池", err, candidate.Cost())
				}
				grown := r113PRE2Pool(e)
				in.Time.FrameMS = 200
				if err = candidate.PublishParams(key, in); err != nil || e.parameters.rate != 8 || len(e.particles) != 230 || len(e.slots) != 230 ||
					r113PRE2Pool(e) != grown || candidate.sums.allocated != 230 || candidate.Cost().AllocatedParticles != 230 {
					t.Fatal("降低rate改变了既有高水位池或条数统计", err, candidate.Cost())
				}
			}
			r113PRE2Unchanged(t, source, before)
		}
	})
	t.Run("retired_tail", func(t *testing.T) {
		source, key := r113PRE2Setup(t, r13PRE2Source(1, "", "", nil), 1, .5)
		before := r113PRE2Snapshot(t, source)
		id := source.getModel(key).emitters[0]
		pool := r113PRE2Pool(source.getEmitter(id))
		candidate, err := source.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		if err = candidate.RetireInstance(key); err != nil || r113PRE2Pool(candidate.getEmitter(id)) != pool || candidate.modelIndex != source.modelIndex {
			t.Fatal("退休头写不应复制尾池或提前分离模型身份索引", err)
		}
		if err = candidate.Step(.5); err != nil || r113PRE2Pool(candidate.getEmitter(id)) != pool {
			t.Fatal("退休尾首次40跳过不应复制", err)
		}
		if err = candidate.Step(.125); err != nil {
			t.Fatal(err)
		}
		r113PRE2Detached(t, candidate.getEmitter(id), pool)
		for n := 0; n < 8 && candidate.ModelReferences(key) != 0; n++ {
			if err = candidate.Step(.5); err != nil {
				t.Fatal(err)
			}
		}
		if candidate.ModelReferences(key) != 0 || candidate.getModel(key) != nil || candidate.getEmitter(id) != nil || candidate.modelIndex == source.modelIndex {
			t.Fatal("退休寿尽未释放本候选的目录和池引用")
		}
		r113PRE2Unchanged(t, source, before)
	})
	t.Run("empty_live_capacity_and_aux_release", func(t *testing.T) {
		source, key := r113PRE2Setup(t, r13PRE2Source(1, "", "", nil), 1, .01)
		id := source.getModel(key).emitters[0]
		// 第十六批容量合同保留live空前缀，底层实际18槽不再预留32容量。
		if len(source.getEmitter(id).live) != 0 || cap(source.getEmitter(id).live) != 18 {
			t.Fatal("合法短delta未保len0/cap18目录")
		}
		before := r113PRE2Snapshot(t, source)
		pool := r113PRE2Pool(source.getEmitter(id))
		candidate, err := source.WarmClone()
		if err != nil || r113PRE2Pool(candidate.getEmitter(id)) != pool {
			t.Fatal("len0实际cap未共享", err)
		}
		if err = candidate.Step(0); err != nil {
			t.Fatal(err)
		}
		// 独立R13字节参考预先求释放步，不读取产品aux的got倒填expected。
		reference := r13ReferenceRandomNew(0)
		reference.next()
		releaseAt := 1
		for uint64(reference.next())*32>>32 != 0 {
			releaseAt++
		}
		for step := 1; step <= releaseAt; step++ {
			if err = candidate.Step(0); err != nil {
				t.Fatal(err)
			}
			if step < releaseAt && r113PRE2Pool(candidate.getEmitter(id)) != pool {
				t.Fatal("空池在独立预期释放步之前复制或释放", step, releaseAt)
			}
		}
		e := candidate.getEmitter(id)
		if e.particles != nil || e.live != nil || e.slots != nil || candidate.Cost().AllocatedParticles != 0 || candidate.sums.allocated != candidate.Cost().AllocatedParticles {
			t.Fatal("原aux释放未仅清当前两个backing或预算和未归零")
		}
		r113PRE2Unchanged(t, source, before)
	})
}

package mdx

import (
	"errors"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

func r13Process(t testing.TB, seed uint32) *kkwerand.Process {
	t.Helper()
	p, err := kkwerand.NewProcess(func() (uint32, error) { return seed, nil })
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func r13System(t testing.TB) *PRE2System {
	t.Helper()
	s, err := NewPRE2System(PRE2SystemOptions{Density: 1, Budget: PRE2Budget{MaxEmitters: 100, MaxParticles: 10000, MaxRuntimeBytes: 4 << 20, MaxSnapshotBytes: 1 << 20}})
	if err != nil {
		t.Fatal(err)
	}
	s, err = s.BeginStep(r13Stamp("doc"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func r13Stamp(doc string) PRE2ClockStamp {
	return PRE2ClockStamp{DocID: doc, Revision: 1, TerrainOrder: 1, SimulationRevision: 1, SampleSerial: 1, StepSerial: 1, PosePublishSerial: 1, CameraRevision: 1}
}
func r13Publish(count int, seconds float32) PRE2PublishInput {
	in := PRE2PublishInput{Time: ClassicTime{Sequence: 0, FrameMS: 100}, ModelWorld: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}}
	for i := 0; i < count; i++ {
		in.Deltas = append(in.Deltas, PRE2EmitterDelta{SourceOrdinal: uint32(i), Seconds: seconds})
	}
	return in
}
func r13Construct(t testing.TB, s *PRE2System, d *PRE2Definition, key PRE2ModelKey) *kkwerand.Process {
	t.Helper()
	p := r13Process(t, 1)
	tx, _ := p.Begin()
	if err := s.RegisterPrototype(1, d, tx); err != nil {
		t.Fatal(err)
	}
	if err := s.CloneInstance(key, 1, tx); err != nil {
		t.Fatal(err)
	}
	if tx.Draws() != uint64(4*len(d.emitters)) {
		t.Fatal("构造/clone省略了原两词")
	}
	tx.Commit()
	return p
}

func TestR13PRE2ConstructorCloneHeldAndSharedCRT(t *testing.T) {
	s := r13System(t)
	d := r13PRE2Definition(t, 1, "", "", nil)
	key := PRE2ModelKey{"doc", 10, 1}
	process := r13Construct(t, s, d, key)
	proto := s.emitters[s.prototypes[1].emitters[0]]
	clone := s.emitters[s.models[key].emitters[0]]
	if proto.random.value != 0x00294823 || clone.random.value != 0x18be6784 || len(s.held) != 2 || len(s.active) != 0 || len(clone.live) != 0 {
		t.Fatal("构造两词/clone私有流/目录不符", proto, clone)
	}
	local, aux := clone.random, s.aux
	if err := s.Step(.25); err != nil || clone.random != local || s.aux != aux {
		t.Fatal("Held或prototype被错误全局推进", err)
	}
	tx, _ := process.Begin()
	if err := s.RegisterPrototype(1, d, tx); err != nil || tx.Draws() != 0 {
		t.Fatal("重复原型逻辑构造重复抽词", err)
	}
	word, _ := tx.Next15()
	tx.Abort()
	if word != 19169 {
		t.Fatal("真实跨域CRT未保下一词", word)
	}
	if err := s.RetireInstance(key); err != nil || s.ModelReferences(key) != 0 || len(s.held) != 1 {
		t.Fatal("未发布Held退休未即时放系统引用", err)
	}
	tx, _ = process.Begin()
	if err := s.CloneInstance(PRE2ModelKey{"other", 10, 2}, 1, tx); err != nil || tx.Draws() != 2 {
		t.Fatal("跨Doc clone重用局部seed或省构造", err)
	}
	tx.Commit()
	if err := s.ReleasePrototype(1); err != nil || len(s.prototypes) != 0 || len(s.held) != 1 {
		t.Fatal("原型释放影响独立clone", err)
	}
}
func TestR13PRE2PublicationPostorderAndNativeGlobalSkip(t *testing.T) {
	s := r13System(t)
	d := r13PRE2Definition(t, 3, "", "", []int{-1, 0, 0})
	key := PRE2ModelKey{"doc", 1, 1}
	process := r13Construct(t, s, d, key)
	ids := s.models[key].emitters
	if !reflect.DeepEqual(d.publicationOrder, []uint32{1, 2, 0}) {
		t.Fatal("原children正序/父后发布不符", d.publicationOrder)
	}
	if err := s.PublishParams(key, r13Publish(3, .1)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s.active, []uint64{ids[1], ids[2], ids[0]}) || len(s.held) != 3 {
		t.Fatal("即时推进后首次迁移目录不符", s.active, s.held)
	}
	ref := r13ReferenceRandomNew(0)
	for i := 0; i < 3; i++ {
		ref.next()
	}
	if s.aux.value != ref.value {
		t.Fatal("发布内部空池aux顺序不符")
	}
	before := s.aux
	if err := s.Step(.1); err != nil || s.aux != before {
		t.Fatal("下一全局重复推进已经发布的实例", err)
	}
	for _, id := range ids {
		if s.emitters[id].flags&0xc0 != 0 {
			t.Fatal("原全局未清40/80")
		}
	}
	if err := s.Step(0); err != nil || s.aux == before {
		t.Fatal("Step零被冒作冻结恒等", err)
	}
	tx, _ := process.Begin()
	if tx.Draws() != 0 {
		t.Fatal("纯模拟占CRT")
	}
	tx.Abort()
	bad := r13Publish(3, .1)
	bad.Deltas[1].SourceOrdinal = 0
	before = s.aux
	if err := s.PublishParams(key, bad); !errors.Is(err, ErrPRE2Input) || s.aux != before {
		t.Fatal("乱序delta没有在推进前拒", err)
	}
}
func TestR13PRE2PoolLIFOAliveSwapStrictStageAndTTL(t *testing.T) {
	s := r13System(t)
	d := r13PRE2Definition(t, 1, "ModelSpace,", "", nil)
	key := PRE2ModelKey{"doc", 1, 1}
	r13Construct(t, s, d, key)
	e := s.emitters[s.models[key].emitters[0]]
	e.flags |= 1
	if err := s.ensurePool(e); err != nil {
		t.Fatal(err)
	}
	if len(e.particles) != 18 || cap(e.particles) != 32 || e.free[len(e.free)-1] != 17 {
		t.Fatal("原1.15池数量/容量/free上升追加不符", len(e.particles), cap(e.particles), e.free)
	}
	if _, err := s.spawnCount(e, 1, 0); err != nil || e.live[0] != 17 || len(e.free) != 17 {
		t.Fatal("free未LIFO消费", err)
	}
	// 用明确32B原记录隔离积分与死亡目录；不借spawn结果倒造期望。
	e.flags = 0x800
	e.particles = []PRE2Particle{{Age: 2}, {Age: 2}, {Position: [3]float32{1, 2, 3}, Velocity: [3]float32{2, -2, 4}, Age: 1}}
	e.live = []uint32{0, 1, 2}
	e.free = nil
	e.parameters.life = 2
	e.parameters.gravity = 2
	if err := s.stepEmitter(e, .25); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(e.live, []uint32{2}) || !reflect.DeepEqual(e.free, []uint32{0, 1}) || e.particles[2].Position != ([3]float32{1.5, 1.5, 3.9375}) || e.particles[2].Velocity[2] != 3.5 || e.particles[2].Stage != 1 {
		t.Fatal("swap-revisit/积分/strict stage不符", e.live, e.free, e.particles[2])
	}
	e.particles[2].Age = 1
	e.particles[2].Stage = 0
	if err := s.stepEmitter(e, 0); err != nil || e.particles[2].Stage != 0 {
		t.Fatal("严格大于stage末端被改为大于等于", err)
	}
	e.particles[2].Age = 2
	if err := s.stepEmitter(e, 0); err != nil || len(e.live) != 0 {
		t.Fatal("TTL相等未在积分前移除", err)
	}
}
func TestR13PRE2RetiredLifetimeAndWarmCandidateIsolation(t *testing.T) {
	s := r13System(t)
	d := r13PRE2Definition(t, 1, "", "", nil)
	key := PRE2ModelKey{"doc", 1, 1}
	r13Construct(t, s, d, key)
	if err := s.PublishParams(key, r13Publish(1, .5)); err != nil {
		t.Fatal(err)
	}
	if s.Cost().LiveParticles == 0 {
		t.Fatal("夹具未真实出生")
	}
	before, err := s.Snapshot(PRE2SnapshotInput{s.stamp})
	if err != nil {
		t.Fatal(err)
	}
	borrowed, err := before.BorrowEmitter(0)
	if err != nil || len(borrowed.Live) == 0 || cap(borrowed.Live) != len(borrowed.Live) {
		t.Fatal("借用未取得真实冻结Live或容量不符", err)
	}
	shared, err := before.BorrowEmitter(0)
	if err != nil || &shared.Live[0] != &borrowed.Live[0] {
		t.Fatal("重复只读借用又复制了冻结正文", err)
	}
	oldParticle := borrowed.Live[0]
	for _, index := range []int{-1, before.EmitterCount()} {
		if _, err = before.BorrowEmitter(index); !errors.Is(err, ErrPRE2Input) {
			t.Fatal("借用接受了越界发射器", index, err)
		}
	}
	var missing *PRE2RenderSnapshot
	if _, err = missing.BorrowEmitter(0); !errors.Is(err, ErrPRE2Input) {
		t.Fatal("借用接受了空快照", err)
	}
	candidate, err := s.BeginStep(s.stamp)
	if err != nil {
		t.Fatal(err)
	}
	if err = candidate.RetireInstance(key); err != nil || candidate.ModelReferences(key) != 1 {
		t.Fatal("Active退休过早释放绑定", err)
	}
	retired, err := candidate.Snapshot(PRE2SnapshotInput{candidate.stamp})
	if err != nil {
		t.Fatal(err)
	}
	entry, _ := retired.Emitter(0)
	if !entry.Retired || len(entry.Live) == 0 {
		t.Fatal("退休正文与身份丢失")
	}
	for n := 0; n < 8; n++ {
		if err = candidate.Step(.5); err != nil {
			t.Fatal(err)
		}
	}
	if candidate.ModelReferences(key) != 0 {
		t.Fatal("退休寿命结束后引用未归零")
	}
	after, _ := s.Snapshot(PRE2SnapshotInput{s.stamp})
	if before.Info().Digest != after.Info().Digest || s.ModelReferences(key) != 1 {
		t.Fatal("候选写回旧暖运行系统")
	}
	warm, err := s.WarmClone()
	if err != nil {
		t.Fatal(err)
	}
	frozen, _ := warm.Snapshot(PRE2SnapshotInput{warm.stamp})
	if frozen.Info().Digest != before.Info().Digest {
		t.Fatal("暖克隆重抽/重置相位或局部流")
	}
	copyEntry, _ := before.Emitter(0)
	if &copyEntry.Live[0] == &borrowed.Live[0] {
		t.Fatal("旧getter失去独立Live所有权")
	}
	copyEntry.Live[0].Particle.Age = 999
	again, _ := before.Emitter(0)
	stillBorrowed, err := before.BorrowEmitter(0)
	if err != nil || again.Live[0].Particle.Age == 999 || borrowed.Live[0] != oldParticle || stillBorrowed.Live[0] != oldParticle {
		t.Fatal("候选推进或旧getter写回冻结借用正文", err)
	}
	stamp := s.stamp
	stamp.TerrainOrder++
	if _, err = s.Snapshot(PRE2SnapshotInput{stamp}); !errors.Is(err, ErrPRE2Input) {
		t.Fatal("旧地形和新FX允许混样", err)
	}
}
func TestR13PRE2BudgetsPrecedeCRTAndWholeCandidateCopies(t *testing.T) {
	s := r13System(t)
	d := r13PRE2Definition(t, 2, "", "", nil)
	p := r13Process(t, 1)
	tx, _ := p.Begin()
	s.options.Budget.MaxEmitters = 1
	if err := s.RegisterPrototype(1, d, tx); !errors.Is(err, ErrPRE2Budget) || tx.Draws() != 0 || len(s.emitters) != 0 {
		t.Fatal("构造预算在抽词/分配后才拒", err)
	}
	tx.Abort()
	s.options.Budget.MaxEmitters = 100
	r13Construct(t, s, d, PRE2ModelKey{"doc", 1, 1})
	cost := s.Cost()
	s.options.Budget.MaxRuntimeBytes = cost.RuntimeBytes*2 - 1
	if _, err := s.WarmClone(); !errors.Is(err, ErrPRE2Budget) {
		t.Fatal("双份目录/池峰值未在copy前拒", err)
	}
	s.options.Budget.MaxRuntimeBytes = 4 << 20
	s.options.Budget.MaxSnapshotBytes = 1
	if _, err := s.Snapshot(PRE2SnapshotInput{s.stamp}); !errors.Is(err, ErrPRE2Budget) {
		t.Fatal("只读整样本预算未在分配前拒", err)
	}
}

func TestR13PRE2PoolGrowthReservesWholeNewArrays(t *testing.T) {
	s := r13System(t)
	d := r13PRE2Definition(t, 1, "", "", nil)
	key := PRE2ModelKey{"doc", 1, 1}
	r13Construct(t, s, d, key)
	e := s.emitters[s.models[key].emitters[0]]
	if err := s.ensurePool(e); err != nil {
		t.Fatal(err)
	}
	e.parameters.rate = 100
	before := s.Cost()
	oldLen, oldCap := len(e.particles), cap(e.particles)
	s.options.Budget.MaxRuntimeBytes = before.RuntimeBytes + s.baseBytes + (256-32)*40 + 100
	if err := s.ensurePool(e); !errors.Is(err, ErrPRE2Budget) || len(e.particles) != oldLen || cap(e.particles) != oldCap {
		t.Fatal("扩容只扣净增长，已make/copy后才发现峰值", err)
	}
	s.options.Budget.MaxRuntimeBytes = before.RuntimeBytes + s.baseBytes + 256*40
	// 两次f32落点：100乘1.149999976先为115，再乘寿命2得到230。
	if err := s.ensurePool(e); err != nil || cap(e.particles) != 256 || len(e.particles) != 230 {
		t.Fatal("两次f32扩池/允许峰值边界不符", len(e.particles), cap(e.particles), err)
	}
}

func TestR13PRE2AuxGlobalAcrossDocumentsAndSnapshotsAreReadOnly(t *testing.T) {
	s := r13System(t)
	d := r13PRE2Definition(t, 1, "", "", nil)
	first := PRE2ModelKey{"doc", 1, 1}
	process := r13Construct(t, s, d, first)
	second := PRE2ModelKey{"other", 1, 1}
	tx, _ := process.Begin()
	if err := s.CloneInstance(second, 1, tx); err != nil {
		t.Fatal(err)
	}
	tx.Commit()
	for _, key := range []PRE2ModelKey{first, second} {
		if err := s.PublishParams(key, r13Publish(1, .01)); err != nil {
			t.Fatal(err)
		}
	}
	reference := r13ReferenceRandomNew(0)
	reference.next()
	reference.next()
	if s.aux.value != reference.value {
		t.Fatal("第二Doc另建空池辅助流")
	}
	before := s.aux
	for i := 0; i < 3; i++ {
		frozen, err := s.Snapshot(PRE2SnapshotInput{s.stamp})
		if err != nil {
			t.Fatal(err)
		}
		for index := 0; index < frozen.EmitterCount(); index++ {
			if _, err = frozen.Emitter(index); err != nil {
				t.Fatal(err)
			}
		}
	}
	if s.aux != before {
		t.Fatal("重复Prepare/capture只读借用推进了模拟")
	}
	if err := s.Step(0); err != nil {
		t.Fatal(err)
	}
	if s.aux != before {
		t.Fatal("跨Doc的40一次跳门失效")
	}
	if err := s.Step(0); err != nil {
		t.Fatal(err)
	}
	reference.next()
	reference.next()
	if s.aux.value != reference.value {
		t.Fatal("global Active逆序未包含其它Doc")
	}
}

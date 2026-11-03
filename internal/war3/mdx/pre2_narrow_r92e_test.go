package mdx

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

// 复用R13公开构造／发布夹具；内部预算、目录和池字段来源为pre2_runtime.go，
// 只观察候选收窄前后，不改写被测运行态或粒子语义。
func TestR92ePRE2NarrowStepBudgetCandidate(t *testing.T) {
	source := r13System(t)
	definition := r13PRE2Definition(t, 1, "", "", nil)
	first, second := PRE2ModelKey{"doc", 1, 1}, PRE2ModelKey{"doc", 2, 1}
	process := r13Construct(t, source, definition, first)
	if err := source.PublishParams(first, r13Publish(1, .5)); err != nil {
		t.Fatal(err)
	}
	sourceSnapshot, err := source.Snapshot(PRE2SnapshotInput{source.stamp})
	if err != nil {
		t.Fatal(err)
	}
	sourceCost, sourceOptions, sourceID, sourceAux := source.Cost(), source.options, source.nextID, source.aux
	stamp := source.stamp
	stamp.SampleSerial++
	stamp.PosePublishSerial++
	candidate, err := source.BeginStep(stamp)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := process.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	if err = candidate.CloneInstance(second, 1, tx); err != nil {
		t.Fatal(err)
	}
	if err = candidate.PublishParams(second, r13Publish(1, .5)); err != nil {
		t.Fatal(err)
	}
	cost := candidate.Cost()
	if cost.RuntimeBytes <= sourceCost.RuntimeBytes || cost.AllocatedParticles == 0 || candidate.baseBytes != sourceCost.RuntimeBytes {
		t.Fatal("夹具未形成带真实池的已增长候选或原base信用丢失", cost, sourceCost, candidate.baseBytes)
	}
	before := *candidate
	draws := tx.Draws()
	held, active, retired := slices.Clone(candidate.held), slices.Clone(candidate.active), slices.Clone(candidate.retired)
	model := candidate.models[second]
	emitter := candidate.emitters[model.emitters[0]]
	if len(candidate.held) == 0 || len(candidate.active) == 0 || len(emitter.particles) == 0 || len(emitter.live) == 0 {
		t.Fatal("夹具未形成可观察的目录和新实例真实粒子池")
	}
	heldRef, activeRef := &candidate.held[0], &candidate.active[0]
	pool := &emitter.particles[0]
	emitterRefs := make(map[uint64]*pre2Emitter, len(candidate.emitters))
	emitterValues := make(map[uint64]pre2Emitter, len(candidate.emitters))
	for id, e := range candidate.emitters {
		emitterRefs[id] = e
		value := *e
		value.particles, value.live, value.free = slices.Clone(e.particles), slices.Clone(e.live), slices.Clone(e.free)
		emitterValues[id] = value
	}
	checkUnchanged := func(budget PRE2Budget) {
		t.Helper()
		if candidate.options.Budget != budget || candidate.options.Density != before.options.Density || candidate.configuredBudget != before.configuredBudget || candidate.baseBytes != before.baseBytes || candidate.stamp != before.stamp || candidate.nextID != before.nextID || candidate.aux != before.aux || candidate.sums != before.sums || candidate.Cost() != cost || tx.Draws() != draws {
			t.Fatal("收窄改写了预算以外的候选值或随机事务")
		}
		if candidate.models[second] != model || candidate.emitters[model.emitters[0]] != emitter || &emitter.particles[0] != pool || &candidate.held[0] != heldRef || &candidate.active[0] != activeRef || !slices.Equal(candidate.held, held) || !slices.Equal(candidate.active, active) || !slices.Equal(candidate.retired, retired) {
			t.Fatal("收窄复制或改写了目录、模型、发射器或池引用")
		}
		for id, value := range emitterValues {
			if candidate.emitters[id] != emitterRefs[id] || !reflect.DeepEqual(*candidate.emitters[id], value) {
				t.Fatal("收窄改写了发射器、粒子或局部随机状态", id)
			}
		}
		if source.Cost() != sourceCost || source.options != sourceOptions || source.nextID != sourceID || source.aux != sourceAux {
			t.Fatal("收窄改写了已接纳旧根")
		}
	}
	limit := cost.RuntimeBytes + candidate.baseBytes
	for _, upper := range []PRE2Budget{{MaxRuntimeBytes: limit - 1}, {MaxEmitters: cost.EmitterCount - 1}, {MaxParticles: cost.AllocatedParticles - 1}} {
		if err = candidate.NarrowStepBudget(stamp, upper); !errors.Is(err, ErrPRE2Budget) {
			t.Fatal("不足的候选预算未拒绝", upper, err)
		}
		checkUnchanged(before.options.Budget)
	}
	wrongStamp := stamp
	wrongStamp.CameraRevision++
	if err = candidate.NarrowStepBudget(wrongStamp, PRE2Budget{MaxRuntimeBytes: limit}); !errors.Is(err, ErrPRE2Input) {
		t.Fatal("预算收窄接受了另一完整stamp", err)
	}
	checkUnchanged(before.options.Budget)
	narrowed := PRE2Budget{MaxEmitters: cost.EmitterCount, MaxParticles: cost.AllocatedParticles, MaxRuntimeBytes: limit, MaxSnapshotBytes: 1}
	if err = candidate.NarrowStepBudget(stamp, narrowed); err != nil {
		t.Fatal("当前运行态加原base的临界预算未接纳", err)
	}
	checkUnchanged(narrowed)
	for _, upper := range []PRE2Budget{{}, before.configuredBudget} {
		if err = candidate.NarrowStepBudget(stamp, upper); err != nil {
			t.Fatal("零或更大上界不应扩额或失败", err)
		}
		checkUnchanged(narrowed)
	}
	if _, err = candidate.Snapshot(PRE2SnapshotInput{stamp}); !errors.Is(err, ErrPRE2Budget) {
		t.Fatal("收窄后的快照上限未约束后续冻结", err)
	}
	checkUnchanged(narrowed)
	afterSource, err := source.Snapshot(PRE2SnapshotInput{source.stamp})
	if err != nil || afterSource.Info().Digest != sourceSnapshot.Info().Digest {
		t.Fatal("候选收窄改变了旧根冻结正文", err)
	}

	unbounded, err := NewPRE2System(PRE2SystemOptions{Density: 1})
	if err != nil {
		t.Fatal(err)
	}
	unbounded, err = unbounded.BeginStep(stamp)
	if err != nil {
		t.Fatal(err)
	}
	for _, upper := range []PRE2Budget{{}, {MaxRuntimeBytes: 4096}, {MaxSnapshotBytes: 256}} {
		if err = unbounded.NarrowStepBudget(stamp, upper); !errors.Is(err, ErrPRE2Budget) || unbounded.options.Budget != (PRE2Budget{}) {
			t.Fatal("无有限运行及快照上限时收窄未原子拒绝", upper, err)
		}
	}
	finite := PRE2Budget{MaxEmitters: 1, MaxParticles: 1, MaxRuntimeBytes: 4096, MaxSnapshotBytes: 256}
	if err = unbounded.NarrowStepBudget(stamp, finite); err != nil || unbounded.options.Budget != finite || unbounded.configuredBudget != (PRE2Budget{}) {
		t.Fatal("当前零上限未收窄为有限值或改写了构造天花板", err)
	}
}

package mdx

import (
	"reflect"
	"testing"
)

func TestPRE2WarmCloneSparseHeads(t *testing.T) {
	const blockSize = 128
	const modelCount = blockSize + 3
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	budget := PRE2Budget{MaxEmitters: modelCount + 1, MaxParticles: 10000}
	source, err := NewPRE2System(PRE2SystemOptions{Density: 1, Budget: budget})
	check(err)
	stamp := r13Stamp("doc")
	source, err = source.BeginStep(stamp)
	check(err)
	key := func(i int) PRE2ModelKey { return PRE2ModelKey{"doc", uint64(i + 1), 1} }
	process := r13Construct(t, source, r13PRE2Definition(t, 1, "", "", nil), key(0))
	tx, err := process.Begin()
	check(err)
	defer tx.Abort()
	for i := 1; i < modelCount; i++ {
		check(source.CloneInstance(key(i), 1, tx))
	}
	tx.Commit()
	publish := func(s *PRE2System, i int, x, seconds float32) {
		t.Helper()
		input := r13Publish(1, seconds)
		input.ModelWorld[12], input.Time.FrameMS = x, int32(x)
		check(s.PublishParams(key(i), input))
	}
	publish(source, 0, 1, .5)
	check(source.Step(0))
	before := r113PRE2Snapshot(t, source)
	frozen, err := before.Emitter(0)
	check(err)
	if len(frozen.Live) != 4 {
		t.Fatal("合法发布应生成四个存活粒子")
	}

	// 私有指针列和分配尾段来自pre2_runtime.go及pre2_heads.go，头只经公开入口写入。
	type heads struct {
		model   *pre2Model
		emitter *pre2Emitter
	}
	get := func(s *PRE2System, i int) heads {
		m := s.getModel(key(i))
		return heads{m, s.getEmitter(m.emitters[0])}
	}
	clone := func(s *PRE2System) *PRE2System {
		t.Helper()
		out, err := s.WarmClone()
		check(err)
		return out
	}
	first, err := source.BeginStep(stamp, budget)
	check(err)
	sibling := clone(source)
	r113PRE2Unchanged(t, first, before)
	if first.Cost() != source.Cost() || &first.models[0] == &source.models[0] || &first.emitters[0] == &source.emitters[0] {
		t.Fatal("暖候选应持独立指针列并保有原统计")
	}
	shared := get(source, 1)
	publish(first, 1, 10, 0)
	written := get(first, 1)
	if written.model == shared.model || written.emitter == shared.emitter || get(sibling, 1) != shared || get(source, 1) != shared {
		t.Fatal("首次发布未只分离当前分支的两个目标头")
	}
	for i := range modelCount {
		if i != 1 && get(first, i) != get(source, i) {
			t.Fatal("读面或单模型发布分离了未触小头", i)
		}
	}
	r113PRE2Unchanged(t, source, before)
	r113PRE2Unchanged(t, sibling, before)

	modelTail, emitterTail := first.freeModelHeads, first.freeEmitterHeads
	reclone := clone(first)
	if len(modelTail) != blockSize-1 || len(emitterTail) != blockSize-1 ||
		len(reclone.freeModelHeads) != 0 || len(reclone.freeEmitterHeads) != 0 || get(reclone, 1) != written {
		t.Fatal("再克隆应共享已用槽且仅源根保留空闲尾段")
	}
	branches := []*PRE2System{first, source, reclone, sibling}
	for i, branch := range branches {
		publish(branch, 1, float32(20+i), 0)
	}
	for i, branch := range branches {
		current := get(branch, 1)
		if current.model.time.FrameMS != int32(20+i) || current.emitter.sortCenter != ([3]float32{float32(20 + i)}) ||
			get(branch, modelCount-1) != get(source, modelCount-1) {
			t.Fatal("交错发布写回了其它分支或分离了未触小头", i)
		}
	}
	if got := get(first, 1); got.model != &modelTail[0] || got.emitter != &emitterTail[0] ||
		written.model.time.FrameMS != 10 || written.emitter.sortCenter != ([3]float32{10}) {
		t.Fatal("源根未继续使用空闲尾段或复写了已外借槽")
	}
	for i := 2; i < blockSize; i++ {
		publish(first, i, float32(i), 0)
	}
	if len(first.freeModelHeads) != 0 || len(first.freeEmitterHeads) != 0 {
		t.Fatal("128次首写后应恰好用完首块")
	}
	publish(first, blockSize, 50, 0)
	if len(first.freeModelHeads) != blockSize-1 || len(first.freeEmitterHeads) != blockSize-1 {
		t.Fatal("第129次首写应从新块分配")
	}

	cpu := get(first, 0)
	check(first.DeferModelUpdate(key(0)))
	deferred := get(first, 0)
	stepped := clone(first)
	check(stepped.Step(.125))
	active := get(stepped, 0)
	if cpu.model != deferred.model || cpu.model != active.model || cpu.emitter == deferred.emitter || active.emitter == deferred.emitter ||
		cpu.emitter.flags&0x40 != 0 || deferred.emitter.flags&0x40 == 0 || active.emitter.flags&0xc0 != 0 ||
		active.emitter.pre2EmitterState != cpu.emitter.pre2EmitterState {
		t.Fatal("CPU延期及标记消费应只分离写入的发射器小头")
	}
	check(stepped.RetireInstance(key(0)))
	for range 2 {
		check(stepped.Step(.5))
	}
	if stepped.ModelReferences(key(0)) != 1 || len(get(stepped, 0).emitter.live) == 0 {
		t.Fatal("退休尾应保留到最后一次步进")
	}
	retiredBefore := r113PRE2Snapshot(t, stepped)
	draining := clone(stepped)
	check(draining.Step(.5))
	if draining.ModelReferences(key(0)) != 0 || draining.getModel(key(0)) != nil {
		t.Fatal("退休步进应按本分支写入后的存活数释放尾部")
	}
	r113PRE2Unchanged(t, stepped, retiredBefore)

	const resident = blockSize + 1
	cold := get(source, resident)
	check(source.EnableResidentInstance(key(resident)))
	enabled := get(source, resident)
	if enabled.model == cold.model || enabled.emitter == cold.emitter || get(sibling, resident) != cold || cold.model.resident || cold.emitter.resident {
		t.Fatal("切换驻留写回了其它分支或未分离两个目标头")
	}
	publish(source, resident, 60, .125)
	frame, err := source.SnapshotResident(PRE2SnapshotInput{Stamp: stamp})
	check(err)
	update, err := frame.BorrowUpdate(0)
	check(err)
	if frame.EmitterCount() != 1 || frame.UpdateCount() != 1 || update.EmitterInstanceID != enabled.emitter.id || update.Capacity != 18 {
		t.Fatal("驻留发布应冻结真实发射器及容量", update)
	}
	residentClone := clone(source)
	check(residentClone.DeferModelUpdate(key(resident)))
	check(residentClone.Step(.125))
	if get(residentClone, resident) != enabled {
		t.Fatal("驻留延期或全局步进分离了未写小头")
	}
	check(residentClone.RetireInstance(key(resident)))
	emptyFrame, err := residentClone.SnapshotResident(PRE2SnapshotInput{Stamp: stamp})
	check(err)
	again, err := frame.BorrowUpdate(0)
	check(err)
	if emptyFrame != nil || residentClone.ModelReferences(key(resident)) != 0 || source.ModelReferences(key(resident)) != 1 || again != update {
		t.Fatal("驻留退休未只移除当前分支或改写了旧冻结命令")
	}
	old, err := before.BorrowEmitter(0)
	check(err)
	if !reflect.DeepEqual(old, frozen) {
		t.Fatal("后续首写、换块和退休改写了旧冻结快照")
	}
}

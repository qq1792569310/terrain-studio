package mdx

import (
	"reflect"
	"testing"
)

func TestPRE2SparseStateWrites(t *testing.T) {
	const blockSize = 128
	const modelCount = blockSize + 2
	source, err := NewPRE2System(PRE2SystemOptions{Density: 1, Budget: PRE2Budget{MaxEmitters: modelCount + 1, MaxParticles: 10000}})
	if err != nil {
		t.Fatal(err)
	}
	source, err = source.BeginStep(r13Stamp("doc"))
	if err != nil {
		t.Fatal(err)
	}
	key := func(i int) PRE2ModelKey { return PRE2ModelKey{"doc", uint64(i + 1), 1} }
	process := r13Construct(t, source, r13PRE2Definition(t, 1, "", "", nil), key(0))
	tx, err := process.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	for i := 1; i < modelCount; i++ {
		if err := source.CloneInstance(key(i), 1, tx); err != nil {
			t.Fatal(i, err)
		}
	}
	tx.Commit()
	if err := source.PublishParams(key(0), r13Publish(1, .5)); err != nil {
		t.Fatal(err)
	}

	// 私有状态、池和空闲片段均来自公开构造、发布和WarmClone。
	emitter := func(s *PRE2System, i int) *pre2Emitter { return s.getEmitter(s.getModel(key(i)).emitters[0]) }
	clone := func(s *PRE2System) *PRE2System {
		t.Helper()
		out, err := s.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	publish := func(s *PRE2System, i int, x float32) {
		t.Helper()
		in := r13Publish(1, 0)
		in.ModelWorld[12] = x
		if err := s.PublishParams(key(i), in); err != nil {
			t.Fatal(i, err)
		}
	}
	before := r113PRE2Snapshot(t, source)
	frozen, err := before.Emitter(0)
	if err != nil || len(frozen.Live) != 4 {
		t.Fatal("合法初次发布未得到rate8乘.5的四个存活粒子", err)
	}
	pool := r113PRE2Pool(emitter(source, 0))
	first, sibling := clone(source), clone(source)
	if err := first.Step(0); err != nil {
		t.Fatal(err)
	}
	publish(first, 0, 10)
	written := emitter(first, 0)
	for _, original := range source.emitters {
		current := first.getEmitter(original.id)
		wantShared := current != written
		if current.stateShared != wantShared || (current.pre2EmitterState == original.pre2EmitterState) != wantShared {
			t.Fatal("单模型参数发布改变了未触状态的共享关系或仍共享写入状态", original.id)
		}
	}
	if r113PRE2Pool(written) != pool || !written.poolShared {
		t.Fatal("仅写参数未保留共享粒子和槽目录")
	}
	r113PRE2Unchanged(t, source, before)
	r113PRE2Unchanged(t, sibling, before)

	tail := first.freeEmitterStates
	reclone := clone(first)
	if len(tail) != blockSize-1 || len(reclone.freeEmitterStates) != 0 {
		t.Fatal("首块粒度或再克隆的空闲片段错误")
	}
	shared := emitter(source, blockSize).pre2EmitterState
	branches := []struct {
		system *PRE2System
		x      float32
	}{{first, 11}, {source, 21}, {reclone, 31}, {sibling, 41}}
	for _, branch := range branches {
		publish(branch.system, blockSize, branch.x)
	}
	if emitter(first, blockSize).pre2EmitterState != &tail[0] {
		t.Fatal("再克隆后源根未继续按首写顺序使用自己的剩余槽")
	}
	recloneBefore := r113PRE2Snapshot(t, reclone)
	for i := 1; i < blockSize-1; i++ {
		publish(first, i, float32(i))
	}
	if len(first.freeEmitterStates) != 0 {
		t.Fatal("实际写满128项后首块仍有空闲槽")
	}
	publish(first, blockSize-1, 50)
	if len(first.freeEmitterStates) != blockSize-1 {
		t.Fatal("第129次首写未使用新块")
	}
	untouched := emitter(source, modelCount-1).pre2EmitterState
	for _, branch := range branches {
		current := emitter(branch.system, blockSize)
		last := emitter(branch.system, modelCount-1)
		if current.stateShared || current.pre2EmitterState == shared || current.sortCenter != ([3]float32{branch.x}) {
			t.Fatal("交错首写或换块覆盖了分支的独占状态", branch.x)
		}
		if !last.stateShared || last.pre2EmitterState != untouched {
			t.Fatal("稀疏发布或换块分离了未触状态", branch.x)
		}
	}

	oldHead := *written
	if err := first.Step(.125); err != nil {
		t.Fatal(err)
	}
	current := emitter(first, 0)
	if current == written || *written != oldHead {
		t.Fatal("再克隆后的全局步进未分离小头或改写了旧小头")
	}
	r113PRE2Detached(t, current, pool)
	r113PRE2Unchanged(t, reclone, recloneBefore)
	again, err := before.BorrowEmitter(0)
	if err != nil || !reflect.DeepEqual(again, frozen) {
		t.Fatal("后续实际池写回了旧冻结快照", err)
	}
}

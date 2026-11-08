package mdx

import (
	"reflect"
	"testing"
)

func TestPRE2EmitterIndexSharedMutation(t *testing.T) {
	source := r13System(t)
	firstKey, secondKey := PRE2ModelKey{"doc", 1, 1}, PRE2ModelKey{"doc", 2, 1}
	process := r13Construct(t, source, r13PRE2Definition(t, 2, "", "", nil), firstKey)
	insert := func(system *PRE2System, key PRE2ModelKey) {
		t.Helper()
		tx, err := process.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Abort()
		if err = system.CloneInstance(key, 1, tx); err != nil {
			t.Fatal(err)
		}
		tx.Commit()
	}
	check := func(system *PRE2System) {
		t.Helper()
		if len(system.emitters) != len(system.emitterIndex.slots) {
			t.Fatal("紧凑列与身份索引数量不同")
		}
		for slot, e := range system.emitters {
			if e == nil || system.emitterIndex.slots[e.id] != slot || system.getEmitter(e.id) != e {
				t.Fatal("紧凑列包含空洞或ID查询指向错误列槽", slot)
			}
		}
	}
	insert(source, secondKey)
	if err := source.PublishParams(secondKey, r13Publish(2, .5)); err != nil {
		t.Fatal(err)
	}
	before := r113PRE2Snapshot(t, source)
	index := source.emitterIndex
	// 显式预算使BeginStep使用系统临时浅拷贝，共享位必须在真实目录头可见。
	candidate, err := source.BeginStep(source.stamp, source.options.Budget)
	if err != nil {
		t.Fatal(err)
	}
	sibling, err := source.WarmClone()
	if err != nil {
		t.Fatal(err)
	}
	if !index.shared || candidate.emitterIndex != index || sibling.emitterIndex != index || source.getEmitter(0) != nil || source.getEmitter(source.nextID+1) != nil {
		t.Fatal("候选未共享真实身份索引或不存在的ID返回了头")
	}
	for slot, original := range source.emitters {
		if candidate.emitters[slot] != original || sibling.emitters[slot] != original ||
			candidate.getEmitter(original.id).pre2EmitterState != original.pre2EmitterState {
			t.Fatal("暖候选应共享未写小头和参数正文", original.id)
		}
		if &candidate.emitters[slot] == &source.emitters[slot] || &sibling.emitters[slot] == &source.emitters[slot] ||
			&candidate.emitters[slot] == &sibling.emitters[slot] {
			t.Fatal("各分支应独占发射器指针列", slot)
		}
	}
	column := candidate.emitters
	last := column[len(column)-1]
	removed := source.getModel(firstKey).emitters
	middleSlot := index.slots[removed[0]]
	if err = candidate.RetireInstance(firstKey); err != nil {
		t.Fatal(err)
	}
	if candidate.emitterIndex == index || candidate.emitterIndex.shared || len(candidate.emitters) != 4 || candidate.getEmitter(removed[0]) != nil || candidate.getEmitter(removed[1]) != nil || candidate.getEmitter(last.id) != last || candidate.emitterIndex.slots[last.id] != middleSlot || column[4] != nil || column[5] != nil {
		t.Fatal("中间删除未独立换槽、更新ID索引或清尾")
	}
	check(candidate)
	r113PRE2Unchanged(t, source, before)
	r113PRE2Unchanged(t, sibling, before)
	// 两次中间删除把物理列末尾变成倒序，三个快照入口仍须按真实ID输出。
	full := r113PRE2Snapshot(t, candidate)
	render, err := candidate.SnapshotForRender(PRE2SnapshotInput{Stamp: candidate.stamp})
	if err != nil {
		t.Fatal(err)
	}
	selected, err := candidate.SnapshotForRenderModels(PRE2SnapshotInput{Stamp: candidate.stamp}, []PRE2ModelKey{secondKey})
	if err != nil || render.EmitterCount() != 2 || selected.Info() != render.Info() {
		t.Fatal("列换槽改变了render或选择快照", err)
	}
	for i := 0; i < 2; i++ {
		want, _ := before.Emitter(i + 2)
		for _, snapshot := range []*PRE2RenderSnapshot{full, render, selected} {
			got, getErr := snapshot.Emitter(i)
			if getErr != nil || !reflect.DeepEqual(got, want) {
				t.Fatal("快照把物理列槽当作EmitterID或改变了原正文", i, getErr)
			}
		}
	}
	newKey := PRE2ModelKey{"doc", 3, 1}
	privateIndex := candidate.emitterIndex
	insert(candidate, newKey)
	newID := candidate.getModel(newKey).emitters[0]
	if candidate.emitterIndex != privateIndex || source.getEmitter(newID) != nil || sibling.getEmitter(newID) != nil {
		t.Fatal("独占索引重复分离或新插入写回旧根")
	}
	reclone, err := candidate.WarmClone()
	if err != nil {
		t.Fatal(err)
	}
	if reclone.emitterIndex != privateIndex {
		t.Fatal("重克隆没有复用身份索引")
	}
	if err = reclone.RetireInstance(newKey); err != nil || reclone.getEmitter(newID) != nil || candidate.getEmitter(newID) == nil || reclone.emitterIndex == privateIndex {
		t.Fatal("重克隆删除影响原分支", err)
	}
	insert(source, PRE2ModelKey{"doc", 4, 1})
	insert(sibling, PRE2ModelKey{"doc", 5, 1})
	if source.emitterIndex == index || sibling.emitterIndex == index || source.emitterIndex == sibling.emitterIndex || source.getEmitter(newID).model.ModelInstanceID != 4 || sibling.getEmitter(newID).model.ModelInstanceID != 5 || candidate.getEmitter(newID).model != newKey {
		t.Fatal("源根或兄弟插入没有独立身份索引")
	}
	for _, system := range []*PRE2System{source, candidate, sibling, reclone} {
		check(system)
	}
}

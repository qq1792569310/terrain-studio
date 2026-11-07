package mdx

import (
	"reflect"
	"testing"
)

func TestPRE2ModelIndexSharedMutation(t *testing.T) {
	// 只借pre2_model_index.go的私有布局观察共享和换槽；模型仍由公开入口构造与退休。
	check := func(t testing.TB, system *PRE2System, keys []PRE2ModelKey) {
		t.Helper()
		if len(system.models) != len(keys) || len(system.modelIndex.slots) != len(keys) || !reflect.DeepEqual(system.modelIndex.keys, keys) {
			t.Fatal("模型列、完整身份索引与事前键序不符", system.modelIndex.keys, keys)
		}
		for slot, key := range keys {
			model := system.getModel(key)
			if model == nil || system.models[slot] != model || system.modelIndex.slots[key] != slot || system.getEmitter(model.emitters[0]).model != key {
				t.Fatal("完整模型身份、反向键或指针列不一致", key, slot)
			}
		}
	}
	for _, mutation := range []string{"first_insert", "first_delete"} {
		t.Run(mutation, func(t *testing.T) {
			source := r13System(t)
			// 三个轴分别不同，不能把完整Doc／实例／代次压成局部身份。
			keys := []PRE2ModelKey{{"doc", 1, 1}, {"doc", 1, 2}, {"other", 1, 1}, {"doc", 2, 1}}
			process := r13Construct(t, source, r13PRE2Definition(t, 1, "", "", nil), keys[0])
			insert := func(system *PRE2System, key PRE2ModelKey) {
				t.Helper()
				tx, err := process.Begin()
				if err != nil {
					t.Fatal(err)
				}
				defer tx.Abort()
				if err = system.CloneInstance(key, 1, tx); err != nil || tx.Draws() != 2 {
					t.Fatal("完整模型身份插入失败或改变构造两词", key, err, tx.Draws())
				}
				tx.Commit()
			}
			for _, key := range keys[1:] {
				insert(source, key)
			}
			check(t, source, keys)
			before := r113PRE2Snapshot(t, source)
			index := source.modelIndex
			// 显式预算经BeginStep临时浅拷贝，共享位必须同样约束真实源根。
			candidate, err := source.BeginStep(source.stamp, source.options.Budget)
			if err != nil {
				t.Fatal(err)
			}
			sibling, err := source.WarmClone()
			if err != nil {
				t.Fatal(err)
			}
			if !index.shared || candidate.modelIndex != index || sibling.modelIndex != index ||
				source.getModel(PRE2ModelKey{"missing", 1, 1}) != nil || source.getModel(PRE2ModelKey{"doc", 1, 3}) != nil || source.getModel(PRE2ModelKey{"doc", 3, 1}) != nil {
				t.Fatal("暖候选未共享模型身份索引或缺项返回了其它完整身份")
			}
			for slot, model := range source.models {
				if candidate.models[slot] == model || sibling.models[slot] == model || candidate.models[slot] == sibling.models[slot] ||
					&candidate.models[slot] == &source.models[slot] || &sibling.models[slot] == &source.models[slot] {
					t.Fatal("暖候选未独占模型可写头和指针列", slot)
				}
			}
			branches := []*PRE2System{candidate, source, sibling}
			frozen := []*PRE2RenderSnapshot{before, before, before}
			newKeys := []PRE2ModelKey{{"doc", 3, 1}, {"doc", 4, 1}, {"doc", 5, 1}}
			deletedOrders := [][]PRE2ModelKey{{keys[3], keys[1], keys[2]}, {keys[0], keys[3], keys[2]}, {keys[0], keys[1], keys[3]}}
			for i, branch := range branches {
				if mutation == "first_insert" {
					insert(branch, newKeys[i])
					check(t, branch, []PRE2ModelKey{keys[0], keys[1], keys[2], keys[3], newKeys[i]})
				} else {
					column, moved := branch.models, branch.getModel(keys[3])
					if err = branch.RetireInstance(keys[i]); err != nil {
						t.Fatal(err)
					}
					check(t, branch, deletedOrders[i])
					if branch.getModel(keys[i]) != nil || branch.models[i] != moved || column[3] != nil || branch.modelIndex.keys[:4][3] != (PRE2ModelKey{}) {
						t.Fatal("删除未只换模型指针、同步反向键或清除尾引用")
					}
				}
				if branch.modelIndex == index || branch.modelIndex.shared {
					t.Fatal("首次真实插删未分离共享模型身份索引", i)
				}
				for j, other := range branches {
					if i != j {
						if branch.modelIndex == other.modelIndex {
							t.Fatal("两个可写分支仍共享模型身份索引", i, j)
						}
						r113PRE2Unchanged(t, other, frozen[j])
					}
				}
				frozen[i] = r113PRE2Snapshot(t, branch)
			}
		})
	}
	t.Run("retired_swap_revisit", func(t *testing.T) {
		source := r13System(t)
		keys := []PRE2ModelKey{{"doc", 1, 1}, {"doc", 2, 1}, {"doc", 3, 1}}
		process := r13Construct(t, source, r13PRE2Definition(t, 1, "", "", nil), keys[0])
		tx, err := process.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Abort()
		for _, key := range keys[1:] {
			if err = source.CloneInstance(key, 1, tx); err != nil {
				t.Fatal(err)
			}
		}
		tx.Commit()
		for _, key := range keys {
			// rate8乘.01不出生，但真实发布仍把发射器移入active。
			if err = source.PublishParams(key, r13Publish(1, .01)); err != nil {
				t.Fatal(err)
			}
		}
		before := r113PRE2Snapshot(t, source)
		candidate, err := source.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		column, kept := candidate.models, candidate.getModel(keys[1])
		for _, key := range []PRE2ModelKey{keys[0], keys[2]} {
			if err = candidate.RetireInstance(key); err != nil || candidate.ModelReferences(key) != 1 || candidate.modelIndex != source.modelIndex {
				t.Fatal("退休头提前删除模型或分离未变索引", key, err)
			}
		}
		// 同一次Step清除两个空退休尾，末槽换入首槽后必须继续删除。
		if err = candidate.Step(0); err != nil {
			t.Fatal(err)
		}
		check(t, candidate, []PRE2ModelKey{keys[1]})
		if candidate.getModel(keys[0]) != nil || candidate.getModel(keys[2]) != nil || candidate.models[0] != kept || column[1] != nil || column[2] != nil || candidate.modelIndex == source.modelIndex {
			t.Fatal("真实释放跳过换入槽、移动模型正文或保留已删尾引用")
		}
		r113PRE2Unchanged(t, source, before)
		check(t, source, keys)
	})
}

package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestModelSceneWorksetReuseAndInvalidation(t *testing.T) {
	t.Run("有序资格随成功对象事件和视图切换", func(t *testing.T) {
		s := r4Scene("dynamic", 3)
		s.Models[0].HasRootExtent = true
		s.Models[0].RootExtent = mdx.ModelExtent{Minimum: [3]float32{-64, -64, -64}, Maximum: [3]float32{64, 64, 64}}
		s.Objects[0].ID.Slot, s.Objects[1].ID.Slot, s.Objects[2].ID.Slot = 8, 3, 5
		s.Objects[0].DoodadVisibility, s.Objects[1].DoodadVisibility = true, true
		s.Objects[1].World[12] = 900
		a, b, c := s.Objects[0], s.Objects[1], s.Objects[2]
		s.ShadowMasks = []FixedShadowMask{{Key: AssetKey{31}, Width: 1, Height: 1, Mask: []byte{255}}}
		shadow := r2ShadowObject(1, s.ShadowMasks[0].Key, 0, 0)
		shadow.DoodadVisibility = true
		s.Objects = append(s.Objects, shadow)
		r, resources := r108Open(t, s, testView())

		type visibilityRow struct {
			id   ObjectID
			flag uint32
		}
		checkWork := func(visible, hidden []ObjectID, visibility ...visibilityRow) *modelSceneWorkset {
			t.Helper()
			// 场景指针来自R4真实MDL夹具，只核工作集借用当前目录与视图的所有权。
			work := r.modelSceneWorkset()
			if len(work.collect) != len(visible) || len(work.visible) != len(visible) || len(work.hiddenPRE2) != 0 || len(work.hiddenRibbon) != 0 || work.hasPRE2 || len(work.ribbons) != 0 {
				t.Fatal("普通工作行资格不符", work.collect, work.hiddenPRE2, work.hiddenRibbon)
			}
			for i, id := range visible {
				row, object := work.collect[i], r.scene.objects[id]
				if row.id != id || row.object != object || row.source != r.scene.modelSources[sourceID(object.object)] || row.culled || work.visible[i] != object {
					t.Fatal("工作行顺序或实际对象来源改变", id, row)
				}
			}
			selection := r.CulledDoodadObjects()
			if selection != work.selection || selection.Count() != len(hidden) || selection.viewRevision != r.view.Revision {
				t.Fatal("公开选择不属于同场景视图工作集")
			}
			for _, id := range hidden {
				if !selection.Contains(id) {
					t.Fatal("公开选择缺少实际隐藏代", id)
				}
			}
			// 独立按原逐项编码写期望，含原域长度和四字节可见标记。
			var want []byte
			for _, row := range visibility {
				const domain = "doodad-declared-visibility/1\x00"
				want = binary.LittleEndian.AppendUint64(want, uint64(len(domain)))
				want = append(want, domain...)
				want = binary.LittleEndian.AppendUint32(want, row.id.Slot)
				want = binary.LittleEndian.AppendUint32(want, row.id.Generation)
				want = binary.LittleEndian.AppendUint32(want, row.flag)
			}
			if !bytes.Equal(work.visibility, want) {
				t.Fatal("复用字流改变了原普通DOO域、代次、排除项或顺序", work.visibility, want)
			}
			return work
		}
		first := checkWork([]ObjectID{a.ID, c.ID}, []ObjectID{b.ID}, visibilityRow{a.ID, 1}, visibilityRow{b.ID, 0})
		firstBytes := bytes.Clone(first.visibility)
		times := r4Times{assets: s.Models}
		r4Prepare(t, r, times)
		oldFrame := r.modelFrame
		if oldFrame.stats.SampledInstances != 2 || len(oldFrame.geos) != 2 || oldFrame.geos[0].object.object.ID != a.ID || oldFrame.geos[1].object.object.ID != c.ID {
			t.Fatal("隐藏非RIBB对象进入了实际采样，或普通收集改序", oldFrame.stats)
		}
		old := r13Freeze(t, r)
		defer old.Lease.Release()
		oldPush := bytes.Clone(old.Passes[0].Push)
		times.frame = 250
		r4Prepare(t, r, times)
		if r.modelSceneWorkset() != first || r.modelFrame.hash == oldFrame.hash {
			t.Fatal("连续帧未复用目录，或借用了旧帧身份")
		}

		moved := a
		moved.World[12] = 1000
		pointBefore := s.Terrain.Points[0]
		pointAfter := pointBefore
		binary.LittleEndian.PutUint16(pointAfter[:2], 8192+256)
		move := ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{Index: 0, Before: pointBefore, After: pointAfter}}, Updated: []ObjectUpdate{{Before: a, After: moved, ChangeMask: ObjectChangePosition}}}
		resources.failGeometry = resources.geometryCalls + 1
		if err := r.Apply(move); err == nil || resources.geometryCalls != resources.failGeometry || r.modelSceneWorkset() != first {
			t.Fatal("候选资源失败撤销了原工作集", err)
		}
		resources.failGeometry = 0
		if err := r.Apply(move); err != nil || r.scene.modelWorkset != nil {
			t.Fatal("成功移动未使工作集失效", err)
		}
		movedWork := checkWork([]ObjectID{c.ID}, []ObjectID{a.ID, b.ID}, visibilityRow{a.ID, 0}, visibilityRow{b.ID, 0})
		badView := r.view
		badView.Revision++
		badView.Projection = [16]float32{}
		if err := r.SetView(badView); !errors.Is(err, ErrInvalidInput) || r.modelSceneWorkset() != movedWork {
			t.Fatal("失败视图替换了已接纳资格", err)
		}
		wide := r.view
		wide.Revision++
		wide.Projection[0] = 1.0 / 4096
		if err := r.SetView(wide); err != nil || r.scene.modelWorkset != nil {
			t.Fatal("成功视图未使工作集失效", err)
		}
		checkWork([]ObjectID{a.ID, b.ID, c.ID}, nil, visibilityRow{a.ID, 1}, visibilityRow{b.ID, 1})
		if err := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 2, Revision: 3, Remove: []ObjectID{b.ID}}); err != nil {
			t.Fatal("删除普通对象失败", err)
		}
		checkWork([]ObjectID{a.ID, c.ID}, nil, visibilityRow{a.ID, 1})
		replacement := b
		replacement.ID.Generation++
		if err := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 3, Revision: 4, Upsert: []Object{replacement}}); err != nil {
			t.Fatal("同槽新一代对象未接纳", err)
		}
		checkWork([]ObjectID{a.ID, c.ID, replacement.ID}, nil, visibilityRow{a.ID, 1}, visibilityRow{replacement.ID, 1})
		r4Prepare(t, r, times)
		if !first.selection.Contains(b.ID) || first.selection.Contains(replacement.ID) || !bytes.Equal(first.visibility, firstBytes) ||
			oldFrame.geos[0].object.object.World != a.World || !bytes.Equal(old.Passes[0].Push, oldPush) {
			t.Fatal("重建目录改写了旧选择、样本或冻结包正文")
		}
	})

	t.Run("完整PRE2与屏外RIBB仍消费本帧输入", func(t *testing.T) {
		extent := mdx.ModelExtent{Minimum: [3]float32{1024, -1, -1}, Maximum: [3]float32{1026, 1, 1}}
		s, rt := r108MixedSource(t, extent, true, false)
		r, _ := r108Open(t, s, testView())
		in := rt.Input(t, r)
		// 逻辑快照保两模型，当前可画目录只允许未被声明门隐藏的模型102。
		in.PRE2DrawModels = []PRE2ModelIdentity{{102, 1}}
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("完整普通混合输入未接纳", err)
		}
		work := r.modelSceneWorkset()
		f := r.modelFrame
		// R108真实混合模型101被声明门隐藏，模型102属于非DOO域。
		hidden := f.pre2.byModel[101]
		if !work.hasPRE2 || len(work.ribbons) != 2 || work.ribbons[0].id != s.Objects[0].ID || work.ribbons[1].id != s.Objects[1].ID ||
			len(work.collect) != 2 || !work.collect[0].culled || f.stats.SampledInstances != 2 || f.ribbon.stats.Collected != 2 || f.ribbon.stats.Accepted != 1 ||
			len(hidden) != 1 || hidden[0].visible || hidden[0].collected || len(hidden[0].emitter.Live) == 0 || f.pre2.stats.Accepted != 1 {
			t.Fatal("完整屏外效果正文过滤或RIBB实际收集改变", f.stats, f.pre2.stats, f.ribbon.stats)
		}
		oldInfo := in.PRE2.Info()
		bad := rt.Input(t, r)
		bad.PRE2 = nil
		if err := r.PrepareModelFrame(bad); !errors.Is(err, ErrConflict) || r.modelFrame != f || r.modelSceneWorkset() != work || in.PRE2.Info() != oldInfo || hidden[0].visible {
			t.Fatal("缺PRE2快照未按源报错，或失败改写了旧正文", err)
		}
	})
}

package render

import (
	"math"
	"slices"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestDoodadCullSparseIDsAndSources(t *testing.T) {
	s := testScene(9)
	s.Models = append(s.Models,
		r13Asset(t, false),
		R16TestAsset(t, []byte(r16Source(false, false, 1)), mdx.ClassicTextMDL, 181, false, false),
		R16TestAsset(t, []byte(r16Source(true, true, 1)), mdx.ClassicTextMDL, 182, true, true),
	)
	// 四族定义来自现有MDL夹具，共用本次冷场景提供的声明盒。
	extent := mdx.ModelExtent{Radius: 64, Minimum: [3]float32{-64, -64, -64}, Maximum: [3]float32{64, 64, 64}}
	for i := range s.Models {
		s.Models[i].HasRootExtent, s.Models[i].RootExtent = true, extent
	}
	plain, pre2, ribbon, mixed := s.Models[0], s.Models[1], s.Models[2], s.Models[3]
	object := func(id ObjectID, source ModelAsset, x float32) Object {
		world := identity()
		world[12] = x
		return Object{ID: id, Asset: source.Key, ModelSourceKey: source.SourceKey, World: world, Appearance: classicFixtureAppearance(), DoodadVisibility: true}
	}
	mixedHigh := object(ObjectID{1 << 24, 7}, mixed, 900)
	pre2Max := object(ObjectID{math.MaxUint32, math.MaxUint32}, pre2, 900)
	ribbonZero := object(ObjectID{0, 2}, ribbon, 900)
	pre2Low := object(ObjectID{65536, 3}, pre2, 900)
	ribbonHigh := object(ObjectID{1<<24 - 1, 5}, ribbon, 900)
	mixedFar := object(ObjectID{65535, 6}, mixed, 5000)
	mixedVisible := object(ObjectID{257, 8}, mixed, 0)
	s.Objects = []Object{
		mixedHigh, object(ObjectID{255, 1}, plain, 900), pre2Max, ribbonZero,
		pre2Low, object(ObjectID{256, 4}, plain, 900), ribbonHigh, mixedFar, mixedVisible,
	}
	view := testView()
	r, _ := r108Open(t, s, view)
	checkSelection := func(selection *DoodadCullSelection, want []Object) {
		t.Helper()
		if selection.Count() != len(want) {
			t.Fatalf("隐藏数不符：实际%d，期望%d", selection.Count(), len(want))
		}
		for _, o := range want {
			wrong := o.ID
			wrong.Generation ^= 1 << 31
			if !selection.Contains(o.ID) || selection.Contains(wrong) || selection.Contains(ObjectID{Slot: o.ID.Slot}) {
				t.Fatal("隐藏对象未按完整有效代次查询", o.ID, wrong)
			}
		}
	}
	hidden := s.Objects[:len(s.Objects)-1]
	narrow := r.CulledDoodadObjects()
	checkSelection(narrow, hidden)
	for _, id := range []ObjectID{
		mixedVisible.ID,
		{Slot: 1 << 31, Generation: 1},
		{Slot: 1 << 17, Generation: 1},
		{Slot: 512, Generation: 1},
		{Slot: 258, Generation: 1},
		{Slot: 258},
	} {
		if narrow.Contains(id) {
			t.Fatal("可见对象、缺页或空叶槽进入隐藏选择", id)
		}
	}
	// 私有列来自冷开后的当前工作集，核两族各自的原对象顺序及纯网格排除。
	work := r.modelSceneWorkset()
	wantPRE2 := []ObjectID{mixedHigh.ID, pre2Max.ID, pre2Low.ID, mixedFar.ID}
	wantRibbon := []ObjectID{mixedHigh.ID, ribbonZero.ID, ribbonHigh.ID, mixedFar.ID}
	if !slices.Equal(work.hiddenPRE2, wantPRE2) || !slices.Equal(work.hiddenRibbon, wantRibbon) {
		t.Fatal("隐藏效果列表的来源资格或相对顺序不符", work.hiddenPRE2, work.hiddenRibbon)
	}

	view.Revision++
	view.Projection[0] = 1.0 / 4096
	if err := r.SetView(view); err != nil {
		t.Fatal("宽视图未接纳", err)
	}
	wide := r.CulledDoodadObjects()
	checkSelection(wide, []Object{mixedFar})
	checkSelection(narrow, hidden)

	replacement := mixedFar
	replacement.ID.Generation++
	if err := r.Apply(ChangeSet{
		DocID: s.DocID, BaseRevision: 1, Revision: 2,
		Remove: []ObjectID{mixedFar.ID},
		Upsert: []Object{replacement},
	}); err != nil {
		t.Fatal("同槽新一代未接纳", err)
	}
	current := r.CulledDoodadObjects()
	checkSelection(current, []Object{replacement})
	checkSelection(wide, []Object{mixedFar})
	checkSelection(narrow, hidden)
	if current.Contains(mixedFar.ID) || wide.Contains(replacement.ID) || narrow.Contains(replacement.ID) {
		t.Fatal("同槽换代混淆了当前和旧选择")
	}
}

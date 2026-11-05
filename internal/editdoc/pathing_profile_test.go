package editdoc

import (
	"bytes"
	"errors"
	"testing"
)

func TestPathingProfileAppend(t *testing.T) {
	doc, rules := r2Document(t, 9, 9, nil)
	r2Bind(t, doc, rules)
	applyOK(t, doc, "已有高度历史", Edit{Height: []HeightEdit{{Rect: [4]int{2, 2, 2, 2}, DeltaRaw: 1}}})
	before, previous := doc.State(), doc.pathing
	wpm := previous.serialize()
	id := [4]byte{'N', 'E', 'W', '1'}
	image := r2Solid(2, 2, 255, 0, 0)
	rule := PlacementPathingRule{TypeID: id, Variation: 0, Kind: "doodad", Alive: image}
	for _, tc := range []struct {
		name     string
		doc      string
		revision uint64
		rule     PlacementPathingRule
		publish  func() error
	}{
		{"旧文档", "old", before.Revision, rule, nil},
		{"旧版本", before.DocID, before.Revision - 1, rule, nil},
		{"坏图片", before.DocID, before.Revision, PlacementPathingRule{TypeID: id, Kind: "doodad", Alive: &FootprintImage{Width: 1, Height: 1}}, nil},
		{"发布失败", before.DocID, before.Revision, rule, func() error { return ErrCommandConflict }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := doc.AppendPathingProfiles(tc.doc, tc.revision, []PlacementPathingRule{tc.rule}, tc.publish); err == nil || doc.pathing != previous || doc.State() != before || !bytes.Equal(wpm, doc.pathing.serialize()) {
				t.Fatalf("失败发生部分发布：%v", err)
			}
		})
	}
	published := false
	if err := doc.AppendPathingProfiles(before.DocID, before.Revision, []PlacementPathingRule{rule}, func() error {
		published = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !published || doc.State() != before || !bytes.Equal(wpm, doc.pathing.serialize()) || &doc.pathing.pages[0][0] != &previous.pages[0][0] || &doc.pathing.saved[0] != &previous.saved[0] || len(previous.profiles) != 1 {
		t.Fatal("追加改变现有格层、保存状态、历史或旧规则根")
	}
	image.RGBA[0] = 0
	if doc.pathing.profiles[pathingProfileKey{id, 0}].Alive.RGBA[0] != 255 {
		t.Fatal("追加借用了宿主可写图片")
	}
	if err := doc.AppendPathingProfiles(before.DocID, before.Revision, []PlacementPathingRule{rule}, nil); !errors.Is(err, ErrInvalidEdit) {
		t.Fatal("重复追加未拒绝", err)
	}
	spec := simplePlacement(-768, -1792)
	spec.TypeID, spec.Variation = id, 0
	added := applyOK(t, doc, "放置新增类型", Edit{Add: []PlacementSpec{spec}})
	if len(added.Added) != 1 || len(added.Pathing) == 0 {
		t.Fatal("新增规则未参与实际放置贡献", added)
	}
	if _, err := doc.Undo(command(doc, "撤销新增类型")); err != nil || !bytes.Equal(wpm, doc.pathing.serialize()) {
		t.Fatal("撤销未保原贡献", err)
	}
	if _, err := doc.Redo(command(doc, "重做新增类型")); err != nil {
		t.Fatal(err)
	}
}

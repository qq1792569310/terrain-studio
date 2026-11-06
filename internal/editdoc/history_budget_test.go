package editdoc

import (
	"bytes"
	"fmt"
	"testing"
)

func r24HistoryDOODocument(t *testing.T) *Document {
	t.Helper()
	terrain, doodads := fixtureMembers(t, 17, 17, 0)
	d, err := newFromMembers(terrain, doodads, true, testOptions(OpenOptions{DocumentID: "r24-history-doo"}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	x0, y0 := d.terrain.CenterX, d.terrain.CenterY
	x1, y1 := x0+float32(d.terrain.Width-1)*128, y0+float32(d.terrain.Height-1)*128
	rules := PathingRules{
		DocID: d.id, Revision: d.revision, ID: "r24-history-doo-pathing",
		Bounds: [4][2]float32{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}},
		Ground: []GroundPathingRule{{ID: [4]byte{'L', 'd', 'r', 't'}, Buildable: 1, Walkable: 1, Flyable: 1}},
		// 这些合成对象明确约定原pathTex为none；仍经完整冷绑定验证对象资格。
		Placements: []PlacementPathingRule{
			{TypeID: [4]byte{'T', '0', '0', '1'}, Variation: 0, Kind: "doodad", Alive: nil},
			{TypeID: [4]byte{'T', '0', '0', '2'}, Variation: 0, Kind: "doodad", Alive: nil},
			{TypeID: [4]byte{'T', '0', '0', '3'}, Variation: 0, Kind: "doodad", Alive: nil},
		},
	}
	if err := d.BindPathingRules(rules); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestHistoryUnlimitedRetainsUndoRedo(t *testing.T) {
	d := fixtureDocument(t, 5, 5, 0, OpenOptions{HistoryBytes: 1})
	original, _ := d.InitialScene()
	for i := 0; i < 32; i++ {
		applyOK(t, d, fmt.Sprintf("height-%d", i), Edit{Height: []HeightEdit{{Rect: [4]int{2, 2, 2, 2}, DeltaRaw: 1}}})
	}
	if len(d.history) != 32 || d.State().HistoryBytes <= 1 {
		t.Fatal("历史被字节额度截断")
	}
	changed, _ := d.InitialScene()
	for i := 0; i < 32; i++ {
		if _, err := d.Undo(command(d, fmt.Sprintf("undo-%d", i))); err != nil {
			t.Fatal(err)
		}
	}
	restored, _ := d.InitialScene()
	if !bytes.Equal(original.Terrain.Points, restored.Terrain.Points) || d.State().CanUndo || !d.State().CanRedo {
		t.Fatal("完整历史未回原")
	}
	for i := 0; i < 32; i++ {
		if _, err := d.Redo(command(d, fmt.Sprintf("redo-%d", i))); err != nil {
			t.Fatal(err)
		}
	}
	replayed, _ := d.InitialScene()
	if !bytes.Equal(changed.Terrain.Points, replayed.Terrain.Points) || !d.State().CanUndo || d.State().CanRedo {
		t.Fatal("完整历史不能重做")
	}
}

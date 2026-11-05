package app

import (
	"bytes"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
)

// 整图offset经唯一队列作者一次、一条历史，交接调度地形计划并走low14桥接；Undo同链回到原字节。
func TestTerrainGlobalControllerOffsetUndo(t *testing.T) {
	p, d := r11Fixture(t)
	initial := bytes.Clone(p.GroundBytes)
	c, start := r12NoiseController(t, p, d)
	start()
	body := &editdoc.TerrainGlobalEdit{Op: editdoc.TerrainGlobalOffset, Offset: 32}
	submitted, err := c.Submit(Command{ID: "global", DocID: "doc", ExpectedRevision: 1, Action: "terrain.global", TerrainGlobal: body})
	if err != nil {
		t.Fatal(err)
	}
	job := r12NoiseJob(t, c, submitted.ID)
	e := r12NoiseEvent(t, c)
	if g := job.TerrainGlobal; g == nil || g.Selected != 17*17 || g.Changed != 17*17 || g.Skipped != 0 || len(e.delta.Points) != 17*17 || d.State().Revision != 2 || !d.State().CanUndo {
		t.Fatal("整图offset作者结果不符", job.TerrainGlobal, len(e.delta.Points))
	}
	converted, err := bridgeDelta(*e.delta, p, 1)
	if err != nil || converted.TerrainChanges != render.TerrainChangeHeightLow14 || converted.TerrainPlan != e.delta.Terrain {
		t.Fatal("全图工具未走既有low14同体桥接", err)
	}
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	r11AcceptCPUController(t, c, surface, e)
	undo, err := c.Submit(Command{ID: "global-undo", DocID: "doc", ExpectedRevision: 2, Action: "undo"})
	if err != nil {
		t.Fatal(err)
	}
	r12NoiseJob(t, c, undo.ID)
	u := r12NoiseEvent(t, c)
	if surface, err = newTerrainSurface(p); err != nil {
		t.Fatal(err)
	}
	r11AcceptCPUController(t, c, surface, u)
	if len(u.delta.Points) != 17*17 || !bytes.Equal(initial, p.GroundBytes) || d.State().Dirty {
		t.Fatal("Undo未一次回到原地形字节")
	}
}

package sceneimport

import (
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

// 荒芜格高度：完整Plan政策不再按0x20拒绝；荒芜派生随同笔高度一起局部更新，Undo恢复原荒芜正文。
func TestEditGatesBlightHeightAuthorPlanAccepted(t *testing.T) {
	p, _, _, files := r10ColdFixture(t, func(_ resourceMap, p *Prepared) {
		for y := 6; y <= 10; y++ {
			for x := 6; x <= 10; x++ {
				n := y*p.Terrain.Width + x
				p.GroundBytes[n*7+4] |= 0x20
				p.Terrain.Points[n*7+4] |= 0x20
				p.Scene.Terrain.Points[n][4] |= 0x20
			}
		}
	})
	if !p.TopologyReady() || !p.Manifest.BlightReady() {
		t.Fatal("夹具缺完整层级/荒芜准备")
	}
	doc := r10BoundSceneDoc(t, files, p, p.Manifest.CheckTerrain)
	before := p.Blight.State.Info().DerivedKey
	_, e := doc.BeginBrush(editdoc.Meta{CommandID: "raise-begin", ExpectedRevision: 1}, editdoc.BrushBegin{StrokeID: "raise", Tool: editdoc.BrushRaise, Size: 1, Shape: editdoc.BrushSquare, RulesID: p.Rules.ID})
	if e != nil {
		t.Fatal(e)
	}
	r, e := doc.StampBrush(editdoc.Meta{CommandID: "raise-stamp", ExpectedRevision: 1}, editdoc.BrushStamp{StrokeID: "raise", Sequence: 1, World: [2]float64{32, 32}})
	if e != nil {
		t.Fatal("荒芜格高度仍被拒", e)
	}
	if r.Change.Terrain == nil || len(r.Change.Points) == 0 || r.Change.Terrain.AfterBlight().Info().DerivedKey == before {
		t.Fatal("荒芜派生未随高度更新", len(r.Change.Points))
	}
	for _, c := range r.Change.Points {
		if c.Before[4] != c.After[4] || c.After[4]&0x20 == 0 {
			t.Fatal("高度笔刷改动了荒芜位", c)
		}
	}
	if _, e = doc.EndBrush(editdoc.Meta{CommandID: "raise-end", ExpectedRevision: doc.State().Revision}, editdoc.BrushEnd{StrokeID: "raise", LastSequence: 1}); e != nil {
		t.Fatal(e)
	}
	u, e := doc.Undo(editdoc.Meta{CommandID: "raise-undo", ExpectedRevision: doc.State().Revision})
	if e != nil || u.Terrain == nil || u.Terrain.AfterBlight().Info().DerivedKey != before {
		t.Fatal("Undo未恢复荒芜派生", e)
	}
}

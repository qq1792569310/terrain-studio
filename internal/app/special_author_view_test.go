package app

import (
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

func TestR15ControllerSpecialReadersAndColdSnapshot(t *testing.T) {
	p, d := r15AppSpecialFixture(t)
	c := &Controller{doc: d, prepared: p}
	q := r15SpecialQuery(d)
	view, err := c.ReadSpecial(q)
	if err != nil || view.Total != 3 || view.Rows[1].PublicHandleOperable {
		t.Fatal(view, err)
	}
	cold := specialResourceSnapshot(p, "doc", false)
	if cold == nil || cold.RawCount != 4 || cold.RuntimeCount != 3 {
		t.Fatal(cold)
	}
	choices, err := c.ReadSpecialChoices(q)
	if err != nil || choices.Total != 4 {
		t.Fatal(choices, err)
	}
	q.Offset = 1
	q.Limit = 1
	page, err := c.ReadSpecial(q)
	if err != nil || len(page.Rows) != 1 || page.Rows[0].RuntimeIndex != 1 {
		t.Fatal(page, err)
	}
	page.Rows[0].Origin[0] = 99999
	again, _ := c.ReadSpecial(q)
	if again.Rows[0].Origin[0] == 99999 {
		t.Fatal("只读表借用作者")
	}
	change, err := d.ApplySpecial(editdoc.Meta{CommandID: "author-ahead", ExpectedRevision: 1}, editdoc.SpecialEdit{Steps: []editdoc.SpecialStep{{Remove: &editdoc.SpecialRemove{Handle: view.Rows[0].Handle}}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.ReadSpecial(q); !errors.Is(err, editdoc.ErrRevisionConflict) {
		t.Fatal("旧CAS仍读当前", err)
	}
	q = r15SpecialQuery(d)
	if q.ExpectedTerrainOrder != change.Terrain.Info().AfterOrder || p.Scene.Revision == d.State().Revision {
		t.Fatal("bootstrap来自render镜像")
	}
	c.renderBlocked = true
	ahead, err := c.ReadSpecial(q)
	if err != nil || ahead.Info.Revision != d.State().Revision || ahead.Info.TerrainOrder != d.State().TerrainOrder {
		t.Fatal("作者已提交GPU失败时无法读真实Order", err)
	}
	if now := specialResourceSnapshot(p, "doc", false); now.RawCount != cold.RawCount || now.DefinitionKey != cold.DefinitionKey {
		t.Fatal("当前查询污染冷来源快照")
	}
	q.ExpectedTerrainOrder++
	if _, err = c.ReadSpecialChoices(q); !errors.Is(err, editdoc.ErrRevisionConflict) {
		t.Fatal("choices未来Order接纳", err)
	}
	c.loading = true
	if _, err = c.ReadSpecial(r15SpecialQuery(d)); !errors.Is(err, editdoc.ErrBusy) {
		t.Fatal(err)
	}
}

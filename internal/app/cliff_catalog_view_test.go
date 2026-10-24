package app

import (
	"errors"
	"testing"
	"unicode/utf8"

	"terrainstudiokaijuv3/internal/editdoc"
)

func TestR10ControllerTopologyCatalogSnapshotIsBoundedAndOwned(t *testing.T) {
	t.Run("R11作者表领先时不冒已接纳冷摘要", func(t *testing.T) {
		p, d := r11Fixture(t)
		c := &Controller{prepared: p, doc: d}
		key := p.Scene.TerrainMaterials.PaletteKey
		id := [4]byte{'L', 'd', 'r', 'o'}
		variation := int32(7)
		change := r11Brush(t, p, d, "catalog-ahead", &editdoc.RampMaterial{Kind: editdoc.RampGround, GroundID: &id, Variation: &variation}, false)
		page, err := c.ReadTerrainChoices("doc", change.Revision, "ramp_materials", 0, 2)
		if err != nil || page.CurrentPaletteKey == key || page.AcceptedPaletteKey != ([32]byte{}) || p.Scene.TerrainMaterials.PaletteKey != key {
			t.Fatal("当前作者发现借旧Prepared或偷发接受", err)
		}
		if _, err = c.ReadCliffChoices("doc", change.Revision, 0, 1); err != nil {
			t.Fatal("原Cliff目录CAS误绑渲染镜像", err)
		}
	})
	p, doc := r9AppPrepared(t, 40, true)
	c := &Controller{prepared: p, doc: doc}
	s := c.State()
	if s.CliffCatalog == nil || s.CliffCatalog.TopologyPrepared || s.BrushRulesID != p.Rules.ID || len(s.CliffCatalog.Sources) > 32 || !s.CliffCatalog.Truncated {
		t.Fatal("旧缺列夹具未保preview-only或有界性", s.CliffCatalog)
	}
	budget := 0
	for _, f := range s.CliffCatalog.Sources {
		for _, v := range []string{f.Requested, f.Selected, f.Resource.Path, f.Resource.Source} {
			if len(v) > 1024 || !utf8.ValidString(v) {
				t.Fatal("字段超界")
			}
			budget += len(v)
		}
	}
	if budget > 32<<10 {
		t.Fatal("累计文本超界")
	}
	if len(s.CliffCatalog.Sources) > 0 {
		s.CliffCatalog.Sources[0].Resource.Path = "外部污染"
		if c.State().CliffCatalog.Sources[0].Resource.Path == "外部污染" {
			t.Fatal("快照共享可写目录")
		}
	}
	if cliffCatalogSnapshot(p, "other", false) != nil {
		t.Fatal("错Doc借旧准备")
	}
	c.loading = true
	if c.State().CliffCatalog != nil || c.State().BrushRulesID != "" {
		t.Fatal("恢复中旧摘要冒新身份")
	}
	if _, e := c.ReadCliffChoices("doc", 1, 0, 1); !errors.Is(e, editdoc.ErrBusy) {
		t.Fatal(e)
	}
	c.loading = false
	page, e := c.ReadCliffChoices("doc", 1, 0, 1)
	if e != nil || len(page.Choices) != 1 || page.Total != 1 || page.RulesID != p.Rules.ID {
		t.Fatal("真实规则/完整表小页", page, e)
	}
	page.Choices[0].Reason = "污染"
	again, e := c.ReadCliffChoices("doc", 1, 0, 1)
	if e != nil || again.Choices[0].Reason == "污染" {
		t.Fatal("选择页共享", e)
	}
	for _, args := range [][2]int{{-1, 1}, {0, 257}, {2, 1}} {
		if _, e := c.ReadCliffChoices("doc", 1, args[0], args[1]); e == nil {
			t.Fatal("错误分页接纳")
		}
	}
	if _, e = c.ReadCliffChoices("doc", 2, 0, 1); !errors.Is(e, editdoc.ErrRevisionConflict) {
		t.Fatal("CAS不独立于镜像", e)
	}
}

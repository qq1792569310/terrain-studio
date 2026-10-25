package app

import (
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
)

type CliffCatalogSnapshot = sceneimport.CliffCatalogFacts
type CliffChoicesSnapshot struct {
	DocID            string
	Revision         uint64
	RulesID          string
	TopologyPrepared bool
	Offset, Total    uint32
	Choices          []sceneimport.CliffChoice
}

func cliffCatalogSnapshot(p *sceneimport.Prepared, doc string, loading bool) *CliffCatalogSnapshot {
	if loading || p == nil || p.Scene.DocID == "" || p.Scene.DocID != doc {
		return nil
	}
	f := p.CliffColdFacts()
	if f == nil || f.DocID != doc {
		return nil
	}
	return f
}

// 只读同Doc实际作者版；不强等render镜像，不选择GUI工具或上传规则。
func (c *Controller) ReadCliffChoices(doc string, expected uint64, offset, limit int) (CliffChoicesSnapshot, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var out CliffChoicesSnapshot
	if c.closed {
		return out, editdoc.ErrClosed
	}
	if c.loading {
		return out, editdoc.ErrBusy
	}
	if c.doc == nil || c.prepared == nil || doc == "" || expected == 0 {
		return out, editdoc.ErrRevisionConflict
	}
	s := c.doc.State()
	p := c.prepared
	if s.DocID != doc || s.Revision != expected || p.Scene.DocID != doc {
		return out, editdoc.ErrRevisionConflict
	}
	palette, err := c.doc.ReadTerrainCliffPalette(expected)
	if err != nil {
		return out, err
	}
	total, choices, err := p.CliffChoicesFor(palette.CliffIDs, offset, limit)
	if err != nil {
		return out, err
	}
	if p.Rules.ID == "" || len(p.Rules.ID) > 128 {
		return out, editdoc.ErrUnsupported
	}
	return CliffChoicesSnapshot{DocID: doc, Revision: s.Revision, RulesID: p.Rules.ID, TopologyPrepared: p.TopologyReady(), Offset: uint32(offset), Total: total, Choices: choices}, nil
}

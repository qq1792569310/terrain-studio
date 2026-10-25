package app

import "terrainstudiokaijuv3/internal/editdoc"

// 列表取Document当前根；作者已提交而GPU落后时仍以真实Doc Order查询。
func (c *Controller) ReadSpecial(q editdoc.SpecialQuery) (editdoc.SpecialView, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.closed {
		return editdoc.SpecialView{}, editdoc.ErrClosed
	}
	if c.loading {
		return editdoc.SpecialView{}, editdoc.ErrBusy
	}
	if c.doc == nil || c.prepared == nil || c.prepared.Scene.DocID != q.DocID {
		return editdoc.SpecialView{}, editdoc.ErrRevisionConflict
	}
	return c.doc.ReadSpecial(q)
}

func (c *Controller) ReadSpecialChoices(q editdoc.SpecialChoiceQuery) (editdoc.SpecialChoicePage, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var out editdoc.SpecialChoicePage
	if c.closed {
		return out, editdoc.ErrClosed
	}
	if c.loading {
		return out, editdoc.ErrBusy
	}
	if c.doc == nil || c.prepared == nil || c.prepared.Scene.DocID != q.DocID || c.prepared.SpecialUniverse == nil {
		return out, editdoc.ErrRevisionConflict
	}
	info, err := c.doc.ReadSpecialInfo(q)
	if err != nil {
		return out, err
	}
	if info.UniverseKey != c.prepared.SpecialUniverse.ResourceUniverseKey() {
		return out, editdoc.ErrRevisionConflict
	}
	total, page, err := c.prepared.SpecialUniverse.Choices(q.Offset, q.Limit)
	if err != nil {
		return out, err
	}
	if _, err = c.doc.ReadSpecialInfo(q); err != nil {
		return out, err
	}
	return editdoc.SpecialChoicePage{Info: info, Offset: q.Offset, Total: total, Choices: page}, nil
}

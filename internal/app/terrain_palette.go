package app

import (
	"errors"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
)

// cloneTerrainPaletteCommand：terrain.palette只携唯一TerrainPalette正文，队列前深拷贝。
func cloneTerrainPaletteCommand(cmd *Command) error {
	if cmd.Action != "terrain.palette" {
		if cmd.TerrainPalette != nil {
			return errors.New("只有terrain.palette接受TerrainPalette")
		}
		return nil
	}
	if cmd.TerrainPalette == nil || cmd.Special != nil || cmd.Region != nil || cmd.MapCamera != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Weather != nil || cmd.ProfilePrepare != nil || cmd.Path != "" || cmd.GameDir != "" || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 {
		return errors.New("terrain.palette需要唯一TerrainPalette正文")
	}
	if err := editdoc.ValidateTerrainPaletteEdit(cmd.TerrainPalette); err != nil {
		return err
	}
	v := *cmd.TerrainPalette
	v.CliffTransition = nil
	for _, op := range []**editdoc.TerrainPaletteOp{&v.Ground, &v.Cliff} {
		if *op == nil {
			continue
		}
		o := **op
		o.Index, o.Replacement = cloneStaticValue(o.Index), cloneStaticValue(o.Replacement)
		o.GroundID, o.CliffID = cloneStaticValue(o.GroundID), cloneStaticValue(o.CliffID)
		*op = &o
	}
	cmd.TerrainPalette = &v
	return nil
}

// applyTerrainPalette在worker内执行：崖表操作先在真实universe内预编目录过渡（新增走前缀追加，
// 替换/删除走整表改写），工作区信用由调用方在提交后释放；Doc锁内不解析资源。
// 历史准入须在取得工作区信用之后才冻结（与brush.begin前缀同序）：先冻结再取信用时，
// admit核对的work信用向量与冻结值恒不符，崖表命令每次都报“历史预算准入忙”。
func (c *Controller) applyTerrainPalette(doc *editdoc.Document, prepared *sceneimport.Prepared, meta editdoc.Meta, edit editdoc.TerrainPaletteEdit, credit **terrainWorkspaceCredit, seal func() error) (editdoc.ChangeSet, error) {
	if edit.Cliff != nil {
		if err := c.prepareCliffPalette(doc, prepared, meta, &edit, credit); err != nil {
			return editdoc.ChangeSet{}, err
		}
	}
	if err := seal(); err != nil {
		return editdoc.ChangeSet{}, err
	}
	return doc.ApplyTerrainPalette(meta, edit)
}

func (c *Controller) prepareCliffPalette(doc *editdoc.Document, prepared *sceneimport.Prepared, meta editdoc.Meta, edit *editdoc.TerrainPaletteEdit, credit **terrainWorkspaceCredit) error {
	snapshot, err := doc.ReadTerrainCliffPalette(meta.ExpectedRevision)
	if errors.Is(err, editdoc.ErrRevisionConflict) {
		// 版本不符时交Doc按命令指纹重放或报冲突。
		return nil
	}
	if err != nil {
		return err
	}
	after, err := editdoc.TerrainCliffPaletteTarget(snapshot.CliffIDs, edit.Cliff)
	if err != nil {
		return err
	}
	runtime, err := doc.TerrainRuntime(snapshot.DocID, meta.ExpectedRevision)
	if err != nil {
		return err
	}
	c.mu.RLock()
	view := *prepared
	if prepared.Cliffs != nil {
		cliffs := *prepared.Cliffs
		if cliffs.Topology != nil {
			topology := *cliffs.Topology
			cliffs.Topology = &topology
		}
		view.Cliffs = &cliffs
	}
	c.mu.RUnlock()
	var quote sceneimport.CliffPrefixQuote
	if edit.Cliff.Op == "add" {
		quote, err = view.QuoteCliffPrefix(runtime.Catalog, snapshot.CliffIDs, *edit.Cliff.CliffID)
	} else {
		quote, err = view.QuoteCliffRewrite(runtime.Catalog, after)
	}
	if err != nil {
		return err
	}
	if quote.AdditionalPeakBytes != 0 {
		if *credit, err = c.acquireTerrainWorkspace(quote.AdditionalPeakBytes); err != nil {
			return err
		}
	}
	if edit.Cliff.Op == "add" {
		edit.CliffTransition, err = view.CliffPrefix(runtime.Catalog, snapshot.CliffIDs, *edit.Cliff.CliffID)
	} else {
		edit.CliffTransition, err = view.CliffRewrite(runtime.Catalog, after)
	}
	return err
}

// terrainGroundLimit：作者纹理净证可寻址上界取同体Plan的After表（含本笔追加/整表改写），不超过16。
func terrainGroundLimit(d editdoc.ChangeSet, p *sceneimport.Prepared) int {
	n := len(p.Terrain.GroundIDs)
	if d.Terrain != nil && d.Terrain.PaletteDelta().AfterGroundIDs != nil {
		n = len(d.Terrain.PaletteDelta().AfterGroundIDs)
	}
	return min(16, n)
}

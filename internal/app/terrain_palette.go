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

// 崖表操作在真实universe内预编目录过渡；Doc锁内不解析资源。
func (c *Controller) applyTerrainPalette(doc *editdoc.Document, prepared *sceneimport.Prepared, meta editdoc.Meta, edit editdoc.TerrainPaletteEdit) (editdoc.ChangeSet, error) {
	if edit.Cliff != nil {
		if err := c.prepareCliffPalette(doc, prepared, meta, &edit); err != nil {
			return editdoc.ChangeSet{}, err
		}
	}
	return doc.ApplyTerrainPalette(meta, edit)
}

func (c *Controller) prepareCliffPalette(doc *editdoc.Document, prepared *sceneimport.Prepared, meta editdoc.Meta, edit *editdoc.TerrainPaletteEdit) error {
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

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

// applyTerrainPalette在worker内执行；崖表目录（下一检查点）也在这里由真实universe预编后交Doc。
func (c *Controller) applyTerrainPalette(doc *editdoc.Document, prepared *sceneimport.Prepared, meta editdoc.Meta, edit editdoc.TerrainPaletteEdit) (editdoc.ChangeSet, error) {
	return doc.ApplyTerrainPalette(meta, edit)
}

// terrainGroundLimit：作者纹理净证可寻址上界取同体Plan的After表（含本笔追加/整表改写），不超过16。
func terrainGroundLimit(d editdoc.ChangeSet, p *sceneimport.Prepared) int {
	n := len(p.Terrain.GroundIDs)
	if d.Terrain != nil && d.Terrain.PaletteDelta().AfterGroundIDs != nil {
		n = len(d.Terrain.PaletteDelta().AfterGroundIDs)
	}
	return min(16, n)
}

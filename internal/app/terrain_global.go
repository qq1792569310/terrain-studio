package app

import (
	"errors"
)

// terrain.global只接受独占TerrainGlobal正文；Submit复制Rect，调用方之后改动不影响已入队命令。
func cloneTerrainGlobalCommand(cmd *Command) error {
	if cmd.Action != "terrain.global" {
		if cmd.TerrainGlobal != nil {
			return errors.New("只有terrain.global接受TerrainGlobal正文")
		}
		return nil
	}
	if cmd.TerrainGlobal == nil || cmd.Unit != nil || cmd.Region != nil || cmd.MapCamera != nil || cmd.Special != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Weather != nil || cmd.ProfilePrepare != nil || cmd.Path != "" || cmd.GameDir != "" || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 {
		return errors.New("terrain.global需要唯一TerrainGlobal正文")
	}
	value := *cmd.TerrainGlobal
	value.Rect = cloneStaticValue(value.Rect)
	cmd.TerrainGlobal = &value
	return nil
}

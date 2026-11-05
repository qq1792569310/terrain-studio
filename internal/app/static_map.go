package app

import (
	"errors"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/w3c"
)

func cloneStaticValue[T any](source *T) *T {
	if source == nil {
		return nil
	}
	value := *source
	return &value
}

func cloneStaticMapCommand(cmd *Command) error {
	if cmd.Edit.Regions != nil || cmd.Edit.Cameras != nil {
		return errors.New("静态地图编辑必须使用独立typed命令")
	}
	if cmd.Action != "region.edit" && cmd.Region != nil || cmd.Action != "camera.edit" && cmd.MapCamera != nil {
		return errors.New("静态地图正文与Action不符")
	}
	if cmd.Action != "region.edit" && cmd.Action != "camera.edit" {
		return nil
	}
	if cmd.Special != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Weather != nil || cmd.ProfilePrepare != nil || cmd.Path != "" || cmd.GameDir != "" || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 {
		return errors.New("静态地图命令需要唯一typed正文")
	}
	if cmd.Action == "region.edit" {
		if cmd.Region == nil || cmd.MapCamera != nil {
			return errors.New("region.edit需要Region正文")
		}
		value := *cmd.Region
		value.Add = append([]editdoc.RegionSpec(nil), value.Add...)
		for index := range value.Add {
			value.Add[index].ColorBGRA = cloneStaticValue(value.Add[index].ColorBGRA)
		}
		value.Update = append([]editdoc.RegionUpdate(nil), value.Update...)
		for index := range value.Update {
			update := &value.Update[index]
			update.Rect = cloneStaticValue(update.Rect)
			update.Name = cloneStaticValue(update.Name)
			update.WeatherID = cloneStaticValue(update.WeatherID)
			update.AmbientSound = cloneStaticValue(update.AmbientSound)
			update.ColorBGRA = cloneStaticValue(update.ColorBGRA)
		}
		value.Remove = append([]editdoc.Handle(nil), value.Remove...)
		cmd.Region = &value
		return nil
	}
	if cmd.MapCamera == nil || cmd.Region != nil {
		return errors.New("camera.edit需要MapCamera正文")
	}
	value := *cmd.MapCamera
	value.Add = append([]w3c.Camera(nil), value.Add...)
	value.Update = append([]editdoc.MapCameraUpdate(nil), value.Update...)
	for index := range value.Update {
		update := &value.Update[index]
		update.Target = cloneStaticValue(update.Target)
		update.ZOffset = cloneStaticValue(update.ZOffset)
		update.Rotation = cloneStaticValue(update.Rotation)
		update.AngleOfAttack = cloneStaticValue(update.AngleOfAttack)
		update.Distance = cloneStaticValue(update.Distance)
		update.Roll = cloneStaticValue(update.Roll)
		update.FOV = cloneStaticValue(update.FOV)
		update.FarZ = cloneStaticValue(update.FarZ)
		update.NearZ = cloneStaticValue(update.NearZ)
		update.Name = cloneStaticValue(update.Name)
	}
	value.Remove = append([]editdoc.Handle(nil), value.Remove...)
	cmd.MapCamera = &value
	return nil
}

func (c *Controller) ReadRegions(docID string, revision uint64, offset, limit int) (editdoc.RegionPage, error) {
	c.mu.RLock()
	doc := c.doc
	c.mu.RUnlock()
	if doc == nil {
		return editdoc.RegionPage{}, errors.New("尚未打开文档")
	}
	return doc.ReadRegions(docID, revision, offset, limit)
}

func (c *Controller) ReadCameras(docID string, revision uint64, offset, limit int) (editdoc.MapCameraPage, error) {
	c.mu.RLock()
	doc := c.doc
	c.mu.RUnlock()
	if doc == nil {
		return editdoc.MapCameraPage{}, errors.New("尚未打开文档")
	}
	return doc.ReadCameras(docID, revision, offset, limit)
}

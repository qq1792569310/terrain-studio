package observe

import (
	"fmt"

	"terrainstudiokaijuv3/internal/app"
)

// 本层只核typed正文；实际Doc/作者/环境CAS及同值Noop由同一worker决定。
func validateTerrainViewCommand(cmd app.Command) error {
	if cmd.Action != "terrain.view" {
		if cmd.TerrainView != nil {
			return fmt.Errorf("只有terrain.view接受地表显示参数")
		}
		return nil
	}
	v := cmd.TerrainView
	if v == nil || v.ExpectedEnvironmentRevision == 0 || v.ShowBlight == nil && v.Fog == nil && v.FogSource == nil && v.ShowSky == nil && v.Lighting == nil && v.ShowMapWeather == nil && v.TimeOfDayHours == nil {
		return fmt.Errorf("地表显示需要ShowBlight、Fog、FogSource、ShowSky、Lighting、ShowMapWeather或TimeOfDayHours及非零ExpectedEnvironmentRevision")
	}
	if cmd.Path != "" || cmd.GameDir != "" || cmd.Playback != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Height)+len(cmd.Edit.Update) != 0 {
		return fmt.Errorf("地表显示不接受作者、笔刷、播放或路径正文")
	}
	return nil
}

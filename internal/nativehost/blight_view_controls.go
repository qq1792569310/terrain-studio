package nativehost

import "terrainstudiokaijuv3/internal/app"

const menuShowBlight = 3600

// 菜单只产生显示bool；作者、时钟与几何均不进入正文。
func blightViewControlForMenu(id int, state app.TerrainViewSnapshot) (app.TerrainViewControl, bool) {
	if id != menuShowBlight || state.EnvironmentRevision == 0 {
		return app.TerrainViewControl{}, false
	}
	show := !state.ShowBlight
	return app.TerrainViewControl{ExpectedEnvironmentRevision: state.EnvironmentRevision, ShowBlight: &show}, true
}

package observe

import (
	"testing"

	"terrainstudiokaijuv3/internal/app"
)

// R85c：只带ShowSky或FogSource的terrain.view也是合法正文；全空仍拒。
func TestR85cTerrainViewPresence(t *testing.T) {
	show, source := false, app.FogSourceMap
	// R85d：只带Lighting或ShowMapWeather也合法。
	for _, v := range []app.TerrainViewControl{{ExpectedEnvironmentRevision: 1, ShowSky: &show}, {ExpectedEnvironmentRevision: 1, FogSource: &source}, {ExpectedEnvironmentRevision: 1, Lighting: &show}, {ExpectedEnvironmentRevision: 1, ShowMapWeather: &show}} {
		if err := validateTerrainViewCommand(app.Command{Action: "terrain.view", TerrainView: &v}); err != nil {
			t.Fatal(err)
		}
	}
	if validateTerrainViewCommand(app.Command{Action: "terrain.view", TerrainView: &app.TerrainViewControl{ExpectedEnvironmentRevision: 1}}) == nil {
		t.Fatal("空地表显示正文被接受")
	}
}

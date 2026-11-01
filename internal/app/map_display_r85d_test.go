package app

import (
	"context"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/weather"
)

// R85d：光照开关接EnvironmentState.LightingEnabled，默认开、同值no-op；ShowMapWeather只能单独提交；地图雾不可用时只有FogSource=map报错。
func TestR85dLightingAndFogAvailability(t *testing.T) {
	off, on := false, true
	e := render.EnvironmentState{Revision: 2, TimeOfDayHours: 12, LightingEnabled: true}
	dark, changed, err := planTerrainView(e, TerrainViewControl{ExpectedEnvironmentRevision: 2, Lighting: &off})
	if err != nil || !changed || dark.LightingEnabled || dark.Revision != 3 || !e.LightingEnabled {
		t.Fatal("关光照未生效或改了旧环境", err)
	}
	if _, changed, err = planTerrainView(dark, TerrainViewControl{ExpectedEnvironmentRevision: 3, Lighting: &off}); err != nil || changed {
		t.Fatal("重复关光照不是no-op", err)
	}
	if lit, changed, err := planTerrainView(dark, TerrainViewControl{ExpectedEnvironmentRevision: 3, Lighting: &on}); err != nil || !changed || !lit.LightingEnabled {
		t.Fatal("开光照未生效", err)
	}
	for _, bad := range []TerrainViewControl{{ExpectedEnvironmentRevision: 1, ShowMapWeather: &on, ShowSky: &off}, {ExpectedEnvironmentRevision: 1, ShowMapWeather: &on, Lighting: &on}} {
		if cloneTerrainViewCommand(&Command{Action: "terrain.view", TerrainView: &bad}) == nil {
			t.Fatal("ShowMapWeather与环境显示项同次提交被接受")
		}
	}
	alone := TerrainViewControl{ExpectedEnvironmentRevision: 1, ShowMapWeather: &on}
	cmd := Command{Action: "terrain.view", TerrainView: &alone}
	if err = cloneTerrainViewCommand(&cmd); err != nil || cmd.TerrainView.ShowMapWeather == alone.ShowMapWeather {
		t.Fatal("单独ShowMapWeather未接受或未冻结复制", err)
	}
	source := func(s FogSource) *FogSource { return &s }
	if _, err = resolveFogSource(TerrainViewControl{ExpectedEnvironmentRevision: 1, FogSource: source(FogSourceMap)}, render.EnvironmentFog{}, false); err == nil {
		t.Fatal("地图雾不可用时FogSource=map未报错")
	}
	if c, err := resolveFogSource(TerrainViewControl{ExpectedEnvironmentRevision: 1, FogSource: source(FogSourceNone)}, render.EnvironmentFog{}, false); err != nil || *c.Fog != (render.EnvironmentFog{}) {
		t.Fatal("地图雾不可用时FogSource=none也被拒", err)
	}
}

// R85d：地图天气经同一天气运行态打开／关闭；打开后区域与宿主就绪，重复打开no-op，关闭后宿主门关，显式weather照常可用。
func TestR85dMapWeatherShowHide(t *testing.T) {
	f := r71AppOpen(t)
	f.p.MapWeather = []sceneimport.MapWeather{{Rect: [4]float32{-1000, -1000, -600, -600}, Effect: [4]byte{'R', 'A', '7', '1'}, Region: 0}}
	toggle := func(show bool) (bool, WeatherSnapshot, int) {
		t.Helper()
		var needs []weather.CreationNeed
		if show {
			needs = append(needs, weather.CreationNeed{Effect: weather.EffectID(f.p.MapWeather[0].Effect)})
		}
		quality := uint32(0)
		if f.fx.weather != nil {
			quality = f.fx.weather.quality
		}
		addition, err := sceneimport.PrepareWeatherResources(context.Background(), f.doc, f.p, needs, quality)
		if err != nil {
			t.Fatal(err)
		}
		refs := 0
		changed, summary, err := f.owner.applyMapWeather(context.Background(), f.fx, &mapWeatherWork{show: show, prepared: f.p, addition: addition}, weatherStamp(f.fx, f.clock.revision+1, f.clock.lastSerial+1, 1, 0), func(created, retired []weather.EmitterRef) {
			for _, ref := range created {
				if ref.ProfileID == 0 {
					t.Fatal("地图天气发射器未绑定资源身份")
				}
			}
			refs += len(created) + len(retired)
		})
		if err != nil {
			t.Fatal(err)
		}
		if changed {
			f.clock.revision++
			f.clock.lastSerial++
			// R85f：预览建的系统关闭后整体丢掉，fx.weather与目录都为nil。
			f.p.Weather = mapWeatherCatalog(f.fx)
		}
		return changed, summary, refs
	}
	changed, s, refs := toggle(true)
	if !changed || !s.MapWeatherShown || s.RegionCount != 1 || s.EmitterCount == 0 || !s.ManagerGate || !s.UseOwnerStep || refs == 0 {
		t.Fatal("打开地图天气未建区域或宿主未开", s)
	}
	if changed, _, _ = toggle(true); changed {
		t.Fatal("重复打开不是no-op")
	}
	changed, s, refs = toggle(false)
	if !changed || s.MapWeatherShown || s.RegionCount != 0 || s.ManagerGate || s.UseOwnerStep || refs == 0 {
		t.Fatal("关闭地图天气未移除区域或未恢复宿主", s)
	}
	if mapWeatherSeed(0, 0) != mapWeatherSeed(0, 0) || mapWeatherSeed(0, 0) == mapWeatherSeed(1, 0) || mapWeatherSeed(0, 0) == mapWeatherSeed(0, 1) {
		t.Fatal("地图天气种子不是固定派生")
	}
	// R85f：天气系统是预览建的，关闭后整体丢掉；显式weather照首次规则带Initial照常可用。
	if add, _ := f.call(t, r71AppAdd(true)); add.Handle == 0 || f.fx.weather.system.Info().RegionCount != 1 {
		t.Fatal("地图天气关闭后显式weather不可用")
	}
}

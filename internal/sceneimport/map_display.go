package sceneimport

import (
	"errors"
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/w3i"
	"terrainstudiokaijuv3/internal/war3/w3r"
)

// MapFogOrigin说明地图雾取自哪里；空表示不可用（已记Unsupported），只有FogSource=map才报错。
const (
	MapFogW3I         = "w3i"
	MapFogTerrainZFog = "TerrainZFog"
)

// MapWeather是一条地图自带天气（R85d预览）：Game.dll只由脚本AddWeatherEffect建天气，
// WE按w3i全图天气与w3r区域天气在main／CreateRegions里生成AddWeatherEffect＋EnableWeatherEffect。
// 顺序同WE生成：全图天气在前，区域按w3r文件序。
type MapWeather struct {
	Rect   [4]float32 // JASS Rect(minx, miny, maxx, maxy)
	Effect [4]byte
	Region int // w3r区域序号；全图天气为-1
}

// MapWeatherForRegions保留W3I全图项，只以当前作者序重建区域天气目录。
func MapWeatherForRegions(previous []MapWeather, regions []editdoc.Region) []MapWeather {
	var out []MapWeather
	for _, entry := range previous {
		if entry.Region < 0 {
			out = append(out, entry)
		}
	}
	for index, region := range regions {
		if region.WeatherID != ([4]byte{}) {
			out = append(out, MapWeather{Rect: region.Rect, Effect: region.WeatherID, Region: index})
		}
	}
	return out
}

// V3政策，待原生证：w3i勾选地形雾时取w3i五值（WE据此在main生成SetTerrainFogEx，玩家所见即此），
// 否则取TerrainZFog链。取不到不阻断开图。
func (i *importer) mapFog(p *Prepared, env *w3i.Environment) {
	if env.Flags&w3i.HasTerrainFog != 0 {
		fog, err := w3iFog(env)
		if err == nil {
			p.MapFog, p.MapFogOrigin = fog, MapFogW3I
			return
		}
		p.Unsupported = append(p.Unsupported, Unsupported{TypeID: "MapFog", Count: 1, Reason: fmt.Sprintf("w3i地形雾不可用：%v", err)})
		return
	}
	fog, err := i.terrainFog()
	if err != nil {
		p.Unsupported = append(p.Unsupported, Unsupported{TypeID: "MapFog", Count: 1, Reason: fmt.Sprintf("地图雾不可用：%v", err)})
		return
	}
	p.MapFog, p.MapFogOrigin = fog, MapFogTerrainZFog
}

// w3i五值按WE生成的SetTerrainFogEx(style, start, end, density, r, g, b)映射：
// 颜色是FogBGRA的B、G、R字节各÷255（SetTerrainFogEx再×255打包为0xFFRRGGBB，docs/368 §10.1）。
func w3iFog(env *w3i.Environment) (render.EnvironmentFog, error) {
	fog := render.EnvironmentFog{Evaluation: render.FogEvaluationTable, Start: env.FogStart, End: env.FogEnd, Density: env.FogDensity}
	switch env.FogStyle {
	case 0:
		fog.Mode = render.FogLinear
	case 1:
		fog.Mode = render.FogExp
	case 2:
		fog.Mode = render.FogExp2
	default:
		return fog, fmt.Errorf("雾样式%d无法映射", env.FogStyle)
	}
	fog.Color = [3]float32{float32(env.FogBGRA[2]) / 255, float32(env.FogBGRA[1]) / 255, float32(env.FogBGRA[0]) / 255}
	return fog, nil
}

// 全图天气矩形取w3e整图范围：真实图里WE生成的main以整图Rect调AddWeatherEffect
// （4913CAE9：Rect(-4096,-12288,8192,12288)＝w3e整图，不是相机边界或可玩区）。
func (i *importer) mapWeather(p *Prepared, env *w3i.Environment) {
	p.MapWeather = nil
	if env.WeatherID != [4]byte{} {
		t := p.Terrain
		p.MapWeather = append(p.MapWeather, MapWeather{Rect: [4]float32{t.CenterX, t.CenterY, t.CenterX + float32(t.Width-1)*128, t.CenterY + float32(t.Height-1)*128}, Effect: env.WeatherID, Region: -1})
	}
	data, err := i.doc.ReadOriginalMember("war3map.w3r")
	if err == nil {
		i.record("war3map.w3r", "map", data)
	}
	if reader, ok := i.authorReader().(interface {
		ReadRegionTable(string, uint64) ([]editdoc.Region, error)
	}); ok {
		var regions []editdoc.Region
		regions, err = reader.ReadRegionTable(p.Scene.DocID, p.Scene.Revision)
		if err == nil {
			p.MapWeather = MapWeatherForRegions(p.MapWeather, regions)
			return
		}
	} else if errors.Is(err, editdoc.ErrMemberNotFound) {
		return
	} else if err == nil {
		// 独立原始资源reader没有作者域；仅该入口沿原codec读取，不让Document重复解析。
		var regions []w3r.Region
		if regions, err = w3r.Parse(data); err == nil {
			for n, g := range regions {
				if g.WeatherID != [4]byte{} {
					p.MapWeather = append(p.MapWeather, MapWeather{Rect: g.Rect, Effect: g.WeatherID, Region: n})
				}
			}
			return
		}
	}
	p.Unsupported = append(p.Unsupported, Unsupported{TypeID: "MapWeather", Count: 1, Reason: fmt.Sprintf("区域天气未读：%v", err)})
}

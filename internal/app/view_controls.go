package app

import (
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

// FogSource是R85c雾开关：无雾／地图雾／自定义。用户裁决雾是显示项，开图默认无雾。
type FogSource string

const (
	FogSourceNone   FogSource = "none"
	FogSourceMap    FogSource = "map"
	FogSourceCustom FogSource = "custom"
)

// none与map由V3按开关取值，不收Fog正文；custom必须带完整Fog。只给Fog不给开关时沿R67整体替换。
func checkFogSource(p *TerrainViewControl) error {
	if p.FogSource == nil {
		return nil
	}
	switch *p.FogSource {
	case FogSourceNone, FogSourceMap:
		if p.Fog != nil {
			return fmt.Errorf("%w：FogSource=%s不接受Fog正文", render.ErrInvalidInput, *p.FogSource)
		}
	case FogSourceCustom:
		if p.Fog == nil {
			return fmt.Errorf("%w：FogSource=custom需要完整Fog", render.ErrInvalidInput)
		}
	default:
		return fmt.Errorf("%w：FogSource只能是none、map或custom", render.ErrInvalidInput)
	}
	return nil
}

// resolveFogSource把none／map换成完整Fog，后续no-op、CAS与SetEnvironment只走原Fog一条路。
// R85d：地图雾不可用（MapFogOrigin为空）时，只有FogSource=map报错。
func resolveFogSource(p TerrainViewControl, mapFog render.EnvironmentFog, mapFogAvailable bool) (TerrainViewControl, error) {
	if err := checkFogSource(&p); err != nil || p.FogSource == nil {
		return p, err
	}
	switch *p.FogSource {
	case FogSourceNone:
		p.Fog = &render.EnvironmentFog{}
	case FogSourceMap:
		if !mapFogAvailable {
			return p, fmt.Errorf("%w：地图雾不可用，见Unsupported MapFog", render.ErrInvalidInput)
		}
		fog := mapFog
		p.Fog = &fog
	}
	p.FogSource = nil
	return p, nil
}

// 雾参数按位比较，保+0／-0差别。
func sameFog(a, b render.EnvironmentFog) bool {
	return a.Mode == b.Mode && a.Evaluation == b.Evaluation &&
		math.Float32bits(a.Color[0]) == math.Float32bits(b.Color[0]) &&
		math.Float32bits(a.Color[1]) == math.Float32bits(b.Color[1]) &&
		math.Float32bits(a.Color[2]) == math.Float32bits(b.Color[2]) &&
		math.Float32bits(a.Start) == math.Float32bits(b.Start) &&
		math.Float32bits(a.End) == math.Float32bits(b.End) &&
		math.Float32bits(a.Density) == math.Float32bits(b.Density)
}

// 读面开关由当前Fog推出，不另存状态：Mode=None为无雾，与地图雾逐位相同为地图雾，其余为自定义。
func fogSourceOf(current, mapFog render.EnvironmentFog) FogSource {
	if current.Mode == render.FogNone {
		return FogSourceNone
	}
	if sameFog(current, mapFog) {
		return FogSourceMap
	}
	return FogSourceCustom
}

func terrainViewSnapshot(p *sceneimport.Prepared) TerrainViewSnapshot {
	e := p.Scene.Environment
	s := TerrainViewSnapshot{EnvironmentRevision: e.Revision, TimeOfDayHours: e.TimeOfDayHours, ShowBlight: e.ShowBlight, Fog: e.Fog, MapFog: p.MapFog, MapFogOrigin: p.MapFogOrigin, FogSource: fogSourceOf(e.Fog, p.MapFog), ShowSky: !e.HideSky, Lighting: e.LightingEnabled, MapWeatherCount: len(p.MapWeather)}
	if p.Scene.Sky != nil {
		s.SkyModel = p.Scene.Sky.Path
	}
	return s
}

// DefaultCameraFar是R85c默认远裁剪；仍可经/v1/camera改。
const DefaultCameraFar = 30000

// 默认取景距离按地图跨度取，但不超过远裁剪一半。眼高0.8×距离、俯角约48.8°、FOV 45°时，
// 屏幕上沿射线约在1.67倍距离的深度着地，所以半个Far内整屏仍是地形，离滚轮外推上限0.9×Far也有余量。
func fitDistance(span float64) float64 {
	return math.Min(math.Max(512, span*1.05), DefaultCameraFar/2)
}

// 滚轮只拦越界方向：已在界外时仍可往界内缩放，避免客户端改小Far后两向都卡死。
func zoomAllowed(before, after, far float64) bool {
	if after < 16 && after < before {
		return false
	}
	return !(after > far*.9 && after > before)
}

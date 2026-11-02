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

// TerrainMenuState每轮只取菜单需要的值，资格与完整State一致，不复制资源或诊断目录。
func (c *Controller) TerrainMenuState() (environmentRevision uint64, showBlight bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.prepared == nil || c.prepared.Blight == nil {
		return 0, false
	}
	return c.prepared.Scene.Environment.Revision, c.prepared.Scene.Environment.ShowBlight
}

// DefaultCameraFar是R85c默认远裁剪；仍可经/v1/camera改。
const DefaultCameraFar = 30000

// R85f开图机位照KKWE map2开图实测VIEW（work50 notes/n4 §9、n6 §2）：眼(0,−922.7,1485.9)看地面(0,0,118)，
// 即距离1650、俯角56°、朝北，与游戏相机默认TargetDistance 1650、AOA 304°相同。
// FOV仍取V3默认45°（KKWE竖直约34.6°），远裁剪仍取30000。
const (
	DefaultCameraDistance = 1650
	DefaultCameraPitch    = 56
)

// 滚轮只拦越界方向：已在界外时仍可往界内缩放，避免客户端改小Far后两向都卡死。
func zoomAllowed(before, after, far float64) bool {
	if after < 16 && after < before {
		return false
	}
	return !(after > far*.9 && after > before)
}

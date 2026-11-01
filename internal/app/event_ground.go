package app

import (
	"math"

	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/water"
)

// R89：SPL/FPT出生时的地表／水面查询（原7646D0先76E630取水位，再对FPT走76E7D0地表门）。
// 只读Doc当前点（d.points／d.native随地形维护更新），不推进任何状态。
type eventGround struct {
	// 无水定义时nil：水上分支不成立。
	ground *water.GroundDefinition
	height float32
	origin [2]float32
	// 按W3E地表序；越界或缺表按允许（V3政策）。
	footprints []bool
}

func newEventGround(p *sceneimport.Prepared) *eventGround {
	g := &eventGround{origin: p.Scene.Terrain.Center, footprints: p.GroundFootprints}
	if p.Cliffs != nil && p.Cliffs.State != nil {
		g.origin = [2]float32(p.Cliffs.State.Layout().Info().NativeOrigin)
	}
	if w := p.Scene.Water; w != nil && len(w.Definitions) != 0 {
		if ground, err := water.CompileGround(w.GroundRules); err == nil {
			g.ground, g.height = ground, w.Definitions[0].HeightOffset
		}
	}
	return g
}

// V3政策（待原生证）：取离事件XY最近的格点；越出地图视为无水且允许脚印。
func (d *effectDocument) eventCorner(x, y float32) (uint32, bool) {
	g := d.eventGround
	if g == nil || d.width == 0 || d.height == 0 {
		return 0, false
	}
	cx := math.Round(float64(x-g.origin[0]) / 128)
	cy := math.Round(float64(y-g.origin[1]) / 128)
	if !(cx >= 0 && cy >= 0 && cx < float64(d.width) && cy < float64(d.height)) {
		return 0, false
	}
	return uint32(cy)*d.width + uint32(cx), true
}

// 原76E630→terrain_water_level_at 0x6F72DF50：该处有水时返回水皮高（work52 §1）。
// V3按水面网格同一判定（水标志且水皮高于地面），水皮=位域×0.25−2048＋类型height×128。
func (d *effectDocument) eventWaterLevel(x, y float32) (float32, bool) {
	at, ok := d.eventCorner(x, y)
	if !ok || d.eventGround.ground == nil {
		return 0, false
	}
	v, err := d.eventGround.ground.WaterCorner(d.groundView(), at, d.eventGround.height)
	if err != nil || !v.Wet {
		return 0, false
	}
	return v.StaticZ, true
}

// 原76E7D0：FPT陆上分支的地表门。V3政策取最近格点地表的Terrain.slk footprints列，显式0不画。
func (d *effectDocument) eventFootprintAllowed(x, y float32) bool {
	at, ok := d.eventCorner(x, y)
	if !ok {
		return true
	}
	p, err := d.groundView().Project(at, [7]byte{0, 0, 0, 0, 0x0f})
	if err != nil {
		return true
	}
	tile := int(p[4] & 0x0f)
	return tile >= len(d.eventGround.footprints) || d.eventGround.footprints[tile]
}

package render

import (
	"terrainstudiokaijuv3/internal/war3/water"
)

// R89：贴地图取水皮与水面alpha的只读视图；与水面网格同一WaterCorner与深度表。
// R89g：alpha只取深度LUT，不乘全局水色（原0x6F741330查water_depth_color_lookup即LUT本身，
// 全局水色只在水面绘制期sub_6F72F6E0乘到水面自己的顶点色上，batch04 §2、batch03 §2）。
type groundWater struct {
	typ    waterType
	ground *water.GroundDefinition
	view   water.GroundView
}

type groundWaterCorner struct {
	// 原水皮：corner水位位域×0.25−2048＋类型height×128（work52 terrain_water_level_at 0x6F72DF50）。
	z float32
	// 同水面网格：该角有水标志且水皮高于地面。
	wet bool
	// 该角点深度LUT的alpha（0..1），不乘全局水色。
	alpha float32
}

// 无水系统返回nil。patch语义同waterData.buildChunk：有native根时视图只读根，patch不参与。
// V3政策：只取首个水类型（当前准备只产一种），与水面chunk范围同源。
func newGroundWater(w *waterData, t *terrainData, patch map[uint32][7]byte) *groundWater {
	if w == nil || len(w.types) == 0 || w.ground == nil || t == nil {
		return nil
	}
	return &groundWater{typ: w.types[0], ground: w.ground, view: w.groundView(t, patch)}
}

func (g *groundWater) corner(index uint32) (groundWaterCorner, error) {
	v, err := g.ground.WaterCorner(g.view, index, g.typ.definition.HeightOffset)
	if err != nil {
		return groundWaterCorner{}, err
	}
	c, err := g.typ.depth.Color(v.Depth)
	if err != nil {
		return groundWaterCorner{}, err
	}
	return groundWaterCorner{z: v.StaticZ, wet: v.Wet, alpha: float32(c[3]) / 255}, nil
}

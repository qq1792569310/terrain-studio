package render

import (
	"kaijuengine.com/matrix"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 571CE0由A唯一纯核消费packed坐标/H7，上传边界只作一次XZY。
func (t *terrainData) normal(x, y int, patch map[uint32][7]byte) matrix.Vec3 {
	n, err := cliff.PointNormal(t.layout, cliff.GroundSnapshot{Stamp: t.stamp, View: terrainGroundView(t.source, patch), Ground: t.groundDefinition}, cliff.PointID(y*int(t.source.Width)+x))
	if err != nil {
		v := nonFiniteTerrain()
		return matrix.Vec3{v, v, v}
	}
	return matrix.Vec3{n[0], n[2], n[1]}
}

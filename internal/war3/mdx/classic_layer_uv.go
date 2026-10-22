package mdx

import "fmt"

// ClassicLayerUV按原Sphere共享CoordID=-1选择输入，不读取作者UV或该层自身TXAN。
// 经典GL fmt2/3仅默认单float2可定义索引0；正索引会触及另用全局，不能复现为稳定模型UV。
func ClassicLayerUV(geo Geoset, layer Layer) ([]float32, error) {
	if layer.Shading&2 == 0 {
		return geo.UVSet(layer.CoordID)
	}
	if layer.CoordID == ^uint32(0) {
		return nil, fmt.Errorf("Sphere源格式0没有建立稳定UV指针，原GL后续属性状态不能由模型定义，此层安全省略")
	}
	for _, draw := range geo.DrawGeosets() {
		for _, index := range draw.Indices {
			if index != 0 {
				return nil, fmt.Errorf("Sphere原GL NULL默认UV只包含一个float2，索引%d读取另用全局，此层安全省略", index)
			}
		}
	}
	return make([]float32, geo.VertexCount*2), nil
}

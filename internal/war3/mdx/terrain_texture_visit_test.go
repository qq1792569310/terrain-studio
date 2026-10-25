package mdx

import (
	"errors"
	"testing"
)

func TestR14TerrainLayerTextureVisitNoGeometryExport(t *testing.T) {
	d := &TerrainSourceDefinition{source: TerrainSource{Materials: []TerrainMaterial{{Layers: []TerrainLayer{{Ordinal: 4, TextureID: 2}, {Ordinal: 5, TextureID: 7}}}}, Geosets: []TerrainGeoset{{ID: 3, MaterialID: 0}}}}
	var ids []uint32
	var layers []TerrainLayerID
	if e := d.VisitLayerTextures(func(l TerrainLayerID, id uint32) error { layers = append(layers, l); ids = append(ids, id); return nil }); e != nil || len(ids) != 2 || ids[0] != 2 || ids[1] != 7 || layers[0] != (TerrainLayerID{3, 0, 4}) {
		t.Fatal("原层序/纹理身份不符", ids, layers, e)
	}
	stop := errors.New("停止")
	calls := 0
	if e := d.VisitLayerTextures(func(TerrainLayerID, uint32) error { calls++; return stop }); e != stop || calls != 1 {
		t.Fatal("只读校核首错未传播", e, calls)
	}
}

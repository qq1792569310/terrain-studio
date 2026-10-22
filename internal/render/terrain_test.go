package render

import (
	"encoding/binary"
	"math"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
)

func TestTerrainNativeCellsUVAndWinding(t *testing.T) {
	for _, tc := range []struct{ cols, variation, cell int }{{4, 0, 0}, {4, 1, 15}, {4, 2, 0}, {8, 0, 4}, {8, 15, 31}, {8, 16, 27}, {8, 17, 0}, {8, 18, 4}} {
		s := testScene(2)
		s.Terrain.Points[0][5] = byte(tc.variation)
		s.Ground[0].Columns = uint32(tc.cols)
		td, err := newTerrain(s.Terrain, s.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1, Generation: 1, Epoch: 1}})
		if err != nil {
			t.Fatal(err)
		}
		chunk := td.buildChunk(0, nil)
		g := chunk.groups[0]
		if !reflect.DeepEqual(g.indices, []uint32{0, 2, 1, 2, 3, 1}) {
			t.Fatal("地表反射后的绕序错误")
		}
		for i, v := range g.vertices {
			x, y := float32(i%2), float32(i/2)
			u := (1.0/64 + x*62.0/64 + float32(tc.cell%tc.cols)) / float32(tc.cols)
			vv := (1.0/64 + (1-y)*62.0/64 + float32(tc.cell/tc.cols)) / 4
			if math.Abs(float64(v.UV0[0]-u)) > 1e-6 || math.Abs(float64(v.UV0[1]-vv)) > 1e-6 || v.Position[1] != 0 || v.Normal[1] != 1 {
				t.Fatal("独立原tile格/内缩/高度期望不符", tc, i, v)
			}
		}
	}
}

func TestTerrainOverlayMaskAndHeightBoundary(t *testing.T) {
	s := testScene(9)
	s.Terrain.GroundTiles = append(s.Terrain.GroundTiles, 0x426c6162)
	s.Ground = append(s.Ground, GroundTexture{TileID: 0x426c6162, Texture: AssetKey{4}, Columns: 4})
	s.Terrain.Points[1][4] = 1
	td, err := newTerrain(s.Terrain, s.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1, Generation: 1, Epoch: 1}, {4}: {Slot: 2, Generation: 1, Epoch: 1}})
	if err != nil {
		t.Fatal(err)
	}
	keys, cells, _, mask := td.layers(0, 0, nil)
	if keys[0] != (AssetKey{1}) || keys[1] != (AssetKey{4}) || cells[1] != 1 || mask != 3 {
		t.Fatal("BR角掩码/调色板顺序错误", keys, cells, mask)
	}
	before := td.source.Points[0]
	before[1] |= 0xc0
	td.source.Points[0] = before
	after := before
	binary.LittleEndian.PutUint16(after[:2], binary.LittleEndian.Uint16(before[:2])+512)
	patch, dirty, err := td.planHeight([]HeightPoint{{Index: 0, Before: before, After: after}})
	if err != nil || len(dirty) != 1 || dirty[0] != 0 {
		t.Fatal("地图边沿dirty越界", dirty, err)
	}
	if td.height(0, 0, patch) != 128 || td.source.Points[0] != before {
		t.Fatal("ground高位混入高度或候选写源")
	}
	bad := after
	bad[4] ^= 1
	if _, _, err = td.planHeight([]HeightPoint{{Index: 0, Before: before, After: bad}}); err == nil {
		t.Fatal("纹理更改冒高度通过")
	}
}

func TestRendererFrustumAndBounds(t *testing.T) {
	v := multiply(testView().Projection, testView().View)
	inside := bounds{min: [3]float32{-10, -10, -10}, max: [3]float32{10, 10, 10}, valid: true}
	if !visible(inside, v) {
		t.Fatal("普通可见块误裁")
	}
	out := inside
	out.min[0] += 2000
	out.max[0] += 2000
	if visible(out, v) {
		t.Fatal("视锥外块未裁")
	}
	near := inside
	near.min[1] = 1100
	near.max[1] = 1200
	if visible(near, v) {
		t.Fatal("Vulkan近面外未裁")
	}
	far := inside
	far.min[1] = -1200
	far.max[1] = -1100
	if visible(far, v) {
		t.Fatal("Vulkan远面外未裁")
	}
	r, _ := testRenderer(t, 9)
	m := r.scene.objects[ObjectID{1, 1}].object
	m.World[12] = 10000
	if err := r.Apply(ChangeSet{DocID: "文档一", BaseRevision: 1, Revision: 2, Upsert: []Object{m}}); err != nil {
		t.Fatal(err)
	}
	testFrame(t, r)
	s := r.Status()
	if s.Stats.CulledObjects != 1 || s.Stats.VisibleObjects != 0 || s.Stats.VisibleChunks != 4 {
		t.Fatal("实际包消费剔除统计错误", s.Stats)
	}
}

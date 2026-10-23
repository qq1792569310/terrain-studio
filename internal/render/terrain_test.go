package render

import (
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
)

// 原Western的v11表声明17项，点仍是7B/低四位；这里只冻结原fourcc顺序，不引入外部地图夹具。
func terrainFullPaletteFixture() (TerrainSource, []GroundTexture, map[AssetKey]rendering.SceneResourceRef) {
	s := testScene(2).Terrain
	s.GroundTiles = nil
	var mapping []GroundTexture
	textures := make(map[AssetKey]rendering.SceneResourceRef)
	for i, id := range []string{"Dgrs", "Yhdg", "Oaby", "Zvin", "Ydtr", "Yrtl", "Ydrt", "Yblm", "Ysqd", "Kfst", "Ybtl", "Ygsb", "Ywmb", "Idki", "Zsan", "Alvd", "Osmb"} {
		fourcc := binary.LittleEndian.Uint32([]byte(id))
		key := AssetKey{byte(i + 1)}
		s.GroundTiles = append(s.GroundTiles, fourcc)
		mapping = append(mapping, GroundTexture{TileID: fourcc, Texture: key, Columns: 4})
		textures[key] = rendering.SceneResourceRef{Slot: uint32(i + 1), Generation: 1, Epoch: 1}
	}
	return s, mapping, textures
}

func TestTerrainFullPalettePreservesUnaddressedEntries(t *testing.T) {
	s, mapping, textures := terrainFullPaletteFixture()
	// 原byte4高位的水/边界标志不能把0、2、15误解成更大的地表槽。
	for i, value := range [4]byte{0x00, 0x4f, 0x82, 0x4f} {
		s.Points[i][4] = value
	}
	beforeIDs := append([]uint32(nil), s.GroundTiles...)
	beforePoints := append([][7]byte(nil), s.Points...)
	td, err := newTerrain(s, mapping, textures)
	if err != nil {
		t.Fatal("完整17项原表不能被误作非法索引范围", err)
	}
	if len(td.ground) != 17 || td.ground[16] != mapping[16] || !reflect.DeepEqual(td.source.GroundTiles, beforeIDs) {
		t.Fatal("未寻址的第16项Osmb被截断、重排或替换")
	}
	keys, _, _, mask := td.layers(0, 0, nil)
	if keys != ([4]AssetKey{{1}, {3}, {16}, {1}}) || mask != 7 {
		t.Fatal("低四位槽位、原表顺序或高位标志处理错误", keys, mask)
	}
	chunk := td.buildChunk(0, nil)
	if len(chunk.groups) != 3 || chunk.groups[0].texture != keys[0] || chunk.groups[1].texture != keys[1] || chunk.groups[2].texture != keys[2] || len(chunk.groups[0].indices) != 6 {
		t.Fatal("完整原表没有进入实际普通地表块构建", chunk)
	}
	if !reflect.DeepEqual(td.source.Points, beforePoints) || !reflect.DeepEqual(s.Points, beforePoints) || !reflect.DeepEqual(s.GroundTiles, beforeIDs) {
		t.Fatal("渲染登记改写了原点或原地面表")
	}
	// 未实际消费的原尾项只保raw，不因无关映射缺失拒图；实际层缺纹理仍由构建门拒绝。
	tail, err := newTerrain(s, mapping[:16], textures)
	if err != nil || len(tail.source.GroundTiles) != 17 || tail.source.GroundTiles[16] != beforeIDs[16] || len(tail.buildChunk(0, nil).groups) != 3 {
		t.Fatal("未寻址尾项缺映射不应丢表或阻止已准备层", err)
	}
}

func TestTerrainInputErrorsIdentifyField(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*TerrainSource)
		cause  error
		text   string
	}{
		{"尺寸", func(s *TerrainSource) { s.Width = 1 }, ErrInvalidInput, "地形尺寸1×2"},
		{"点正文", func(s *TerrainSource) { s.Points = s.Points[:3] }, ErrInvalidInput, "地形点正文3点与尺寸2×2所需4点不符"},
		{"空地表表", func(s *TerrainSource) { s.GroundTiles = nil }, ErrInvalidInput, "原地面表项数为0"},
		{"原表预算", func(s *TerrainSource) { s.GroundTiles = make([]uint32, maxGroundPaletteEntries+1) }, ErrUnsupported, "原地面表4097项超过首期输入预算4096项"},
		{"中心", func(s *TerrainSource) { s.Center[0] = float32(math.Inf(1)) }, ErrInvalidInput, "地形中心[+Inf"},
		{"索引越界", func(s *TerrainSource) { s.Points[2][4] = 0x81 }, ErrInvalidInput, "地形点2（0,1）的低四位地面索引1超出原表1项（原byte4=81）"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := testScene(2)
			tc.change(&s.Terrain)
			_, err := newTerrain(s.Terrain, s.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1, Generation: 1, Epoch: 1}})
			if !errors.Is(err, tc.cause) || !strings.Contains(err.Error(), tc.text) {
				t.Fatal("错误没有保留原因或指出实际失败字段", err, tc.text)
			}
		})
	}
}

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
	patch, dirty, err := td.planHeight([]TerrainPointChange{{Index: 0, Before: before, After: after}})
	if err != nil || len(dirty) != 1 || dirty[0] != 0 {
		t.Fatal("地图边沿dirty越界", dirty, err)
	}
	if td.height(0, 0, patch) != 128 || td.source.Points[0] != before {
		t.Fatal("ground高位混入高度或候选写源")
	}
	bad := after
	bad[4] ^= 1
	if _, _, err = td.planHeight([]TerrainPointChange{{Index: 0, Before: before, After: bad}}); err == nil {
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

package render

import (
	"encoding/binary"
	"testing"

	"kaijuengine.com/rendering"
)

// R86e：原W3E地面表可重复同一TileID（CC3E37FE的Xdrt在下标6与12）。sceneimport按下标逐项给出映射，
// 重复项与首项完全相同；渲染不能拒图，且两个下标都取该TileID的纹理，中间不同ID的下标取自己的纹理。
func TestR86eDuplicateGroundTileKeepsPaletteIndexTextures(t *testing.T) {
	s := testScene(2).Terrain
	xdrt, xbtl := binary.LittleEndian.Uint32([]byte("Xdrt")), binary.LittleEndian.Uint32([]byte("Xbtl"))
	s.GroundTiles = []uint32{xdrt, xbtl, xdrt}
	a, b := AssetKey{1}, AssetKey{2}
	mapping := []GroundTexture{{TileID: xdrt, Texture: a, Columns: 4}, {TileID: xbtl, Texture: b, Columns: 4}, {TileID: xdrt, Texture: a, Columns: 4}}
	textures := map[AssetKey]rendering.SceneResourceRef{a: {Slot: 1, Generation: 1, Epoch: 1}, b: {Slot: 2, Generation: 1, Epoch: 1}}
	// 四角依次用下标0、1、2、2：重复的下标2必须作为独立层取Xdrt。
	for i, index := range [4]byte{0, 1, 2, 2} {
		s.Points[i][4] = index
	}
	td, err := newTerrain(s, mapping, textures)
	if err != nil {
		t.Fatal("重复TileID的原表被拒绝", err)
	}
	if len(td.ground) != 3 || td.ground[0] != mapping[0] || td.ground[1] != mapping[1] || td.ground[2] != mapping[2] || td.runtimeObjects[0] != td.runtimeObjects[2] || td.runtimeObjects[0] == td.runtimeObjects[1] {
		t.Fatal("下标到纹理的对应错误", td.ground, td.runtimeObjects)
	}
	keys, _, _, mask := td.layers(0, 0, nil)
	if keys != ([4]AssetKey{a, b, a, a}) || mask != 7 {
		t.Fatal("重复下标未作为独立层取同一纹理", keys, mask)
	}
	chunk := td.buildChunk(0, nil)
	if chunk.err != nil || len(chunk.groups) != 3 || chunk.groups[0].texture != a || chunk.groups[1].texture != b || chunk.groups[2].texture != a || chunk.groups[2].palette != 2 {
		t.Fatal("实际地表块未按下标0、1、2各画一层", chunk.err, chunk.groups)
	}
}

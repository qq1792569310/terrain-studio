package render

import (
	"bytes"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
)

func r2MaterialScene(size int) InitialScene {
	s := r2Scene(size)
	s.Terrain.GroundTiles = append(s.Terrain.GroundTiles, 123)
	s.Ground = append(s.Ground, GroundTexture{TileID: 123, Texture: AssetKey{7}, Columns: 8})
	s.Textures = append(s.Textures, TextureAsset{Key: AssetKey{7}, Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{190, 80, 40, 255}}}})
	return s
}

func TestR2TerrainMaterialPatchLocalColdConsumerAndUndo(t *testing.T) {
	s := r2MaterialScene(17)
	at := 4*17 + 4
	s.Terrain.Points[at][4], s.Terrain.Points[at][5] = 128, 0xa0
	r, f := openR2(t, s)
	old := append([]terrainChunk(nil), r.scene.chunks...)
	oldKeys := append([]AssetKey(nil), r.scene.shade.keys...)
	oldRaw := append([]byte(nil), r.scene.shade.runtime...)
	oldTextures := r.Status().Stats.TextureAssets
	before := r.scene.terrain.source.Points[at]
	after := before
	after[4], after[5] = after[4]&0xf0|1, after[5]&0xe0|31
	for _, pair := range [][2][7]byte{{before, after}, {after, before}, {before, after}, {after, before}} {
		prior := append([]terrainChunk(nil), r.scene.chunks...)
		source := r.Status()
		d := ChangeSet{DocID: source.DocID, BaseRevision: source.AppliedRevision, Revision: source.AppliedRevision + 1, Terrain: []TerrainPointChange{{Index: uint32(at), Before: pair[0], After: pair[1]}}, Dirty: []DirtyChunk{{X: 1, Y: 1, Mask: DirtyGroundMaterial}}}
		if err := r.Apply(d); err != nil {
			t.Fatal(err)
		}
		// 这是R1已存在、未修改的完整冷消费者，与本批局部patch闭包独立；原UV另由literal合同约束。
		cold, err := newTerrain(r.scene.terrain.source, s.Ground, r.scene.textures)
		if err != nil {
			t.Fatal(err)
		}
		cold.profile = s.GroundProfile
		changed := map[int]bool{0: true, 1: true, 4: true, 5: true}
		for i, chunk := range r.scene.chunks {
			if chunk.shadeGeometry != old[i].shadeGeometry {
				t.Fatal("纯材质更改重建未变化的receiver", i)
			}
			if !changed[i] {
				if chunk.groups[0].geometry != prior[i].groups[0].geometry {
					t.Fatal("材质patch扩散到无关块", i)
				}
				continue
			}
			want := cold.buildChunk(i, nil)
			if len(chunk.groups) != len(want.groups) {
				t.Fatal("原层数不同", i)
			}
			for j, g := range chunk.groups {
				geometry := f.geometry[g.geometry]
				if g.palette != want.groups[j].palette || g.blend != want.groups[j].blend || g.texture != want.groups[j].texture || !reflect.DeepEqual(geometry.vertices, want.groups[j].vertices) || !reflect.DeepEqual(geometry.indices, want.groups[j].indices) {
					t.Fatal("完整7B/原层序/UV/法线的局部消费与冷消费者不同", i, j)
				}
			}
		}
		if r.scene.terrain.source.Points[at] != pair[1] || r.Status().Stats.ChangedChunks != 4 || r.Status().Stats.TextureAssets != oldTextures || !reflect.DeepEqual(oldKeys, r.scene.shade.keys) || !bytes.Equal(oldRaw, r.scene.shade.runtime) {
			t.Fatal("材质UndoRedo改写其他7B位或重新登记原纹理/影子")
		}
	}
}

func TestR2TerrainMaterialPatchWholeChunkTailAndPalette(t *testing.T) {
	s := r2MaterialScene(9)
	// 完整保留原17表尾，不热增、不重排，也不把索引16截低四位。
	for len(s.Terrain.GroundTiles) < 17 {
		id := uint32(1000 + len(s.Terrain.GroundTiles))
		s.Terrain.GroundTiles = append(s.Terrain.GroundTiles, id)
		s.Ground = append(s.Ground, GroundTexture{TileID: id, Texture: AssetKey{1}, Columns: 4})
	}
	var points []TerrainPointChange
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			i := y*9 + x
			s.Terrain.Points[i][4] |= 32
			before := s.Terrain.Points[i]
			after := before
			after[4] &^= 32
			if x == 1 && y == 1 {
				after[4] = 15
				after[5] = 31
			}
			points = append(points, TerrainPointChange{Index: uint32(i), Before: before, After: after})
		}
	}
	r, _ := openR2(t, s)
	if err := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Terrain: points, Dirty: []DirtyChunk{{X: 0, Y: 0, Mask: DirtyGroundMaterial}}}); err != nil {
		t.Fatal(err)
	}
	for _, p := range points {
		if r.scene.terrain.source.Points[p.Index] != p.After {
			t.Fatal("chunk去荒芜尾漏点", p.Index)
		}
	}
	if len(r.scene.terrain.source.GroundTiles) != 17 || len(r.scene.terrain.ground) != 17 || r.scene.terrain.source.GroundTiles[16] != s.Terrain.GroundTiles[16] {
		t.Fatal("未寻址原palette尾被截断或重排")
	}
	undo := make([]TerrainPointChange, len(points))
	for i, p := range points {
		undo[i] = TerrainPointChange{p.Index, p.After, p.Before}
	}
	if err := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 2, Revision: 3, Terrain: undo}); err != nil {
		t.Fatal(err)
	}
	for _, p := range points {
		if r.scene.terrain.source.Points[p.Index] != p.Before {
			t.Fatal("完整7B尾不能Undo", p.Index)
		}
	}
}

func TestR2TerrainMaterialPatchGuardsAndAtomicFailure(t *testing.T) {
	s := r2MaterialScene(9)
	r, f := openR2(t, s)
	p := r.scene.terrain.source.Points[40]
	for _, mode := range []string{"old", "duplicate", "palette", "water", "flags", "variantFlags", "cliff", "heightFlags", "dirty"} {
		t.Run(mode, func(t *testing.T) {
			a := p
			a[4], a[5] = 1, 31
			d := ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{40, p, a}}}
			switch mode {
			case "old":
				d.Terrain[0].Before[5] ^= 1
			case "duplicate":
				d.Terrain = append(d.Terrain, d.Terrain[0])
			case "palette":
				d.Terrain[0].After[4] = 15
			case "water":
				d.Terrain[0].After[2] ^= 1
			case "flags":
				d.Terrain[0].After[4] ^= 16
			case "variantFlags":
				d.Terrain[0].After[5] ^= 32
			case "cliff":
				d.Terrain[0].After[6] ^= 1
			case "heightFlags":
				d.Terrain[0].After[1] ^= 64
			case "dirty":
				d.Dirty = []DirtyChunk{{0, 0, DirtyCliff}}
			}
			calls := f.geometryCalls
			if err := r.Apply(d); err == nil || r.scene.revision != 1 || r.scene.terrain.source.Points[40] != p || f.geometryCalls != calls {
				t.Fatal("完整7B或dirty非法输入未在资源准备前拒绝", mode, err)
			}
		})
	}
	after := p
	after[4], after[5] = 1, 31
	d := ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{40, p, after}}}
	before := append([]terrainChunk(nil), r.scene.chunks...)
	f.failGeometry = f.geometryCalls + 2
	if err := r.Apply(d); err == nil || r.scene.revision != 1 || !reflect.DeepEqual(before, r.scene.chunks) || r.scene.terrain.source.Points[40] != p {
		t.Fatal("材质候选中途失败部分发布", err)
	}
	f.failGeometry = 0
	if err := r.Apply(d); err != nil {
		t.Fatal(err)
	}
}

package render

import (
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// R89g（batch01 #6）：Game.dll分配角点时清+12 bit3，之后无置位、无按位测试，special覆盖角点Z＋20原生不生效。
// 9×9平地，special覆盖格点x,y∈[2,3]（Words[3]&8仍由WithSpecialCoverage维护）；影子cell[1,5)全部贴地＋1。
// 只清覆盖位（作者7B、surface都不变、dirty为空）时贴地图不重建。
func TestR89gGroundImageIgnoresSpecialCoverage(t *testing.T) {
	s := testScene(9)
	limits := water.NativePointLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24}
	native, err := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: [32]byte{0x89, 0x0e}, Width: 9, Height: 9, GroundCount: 1, CenterX: s.Terrain.Center[0], CenterY: s.Terrain.Center[1], DiskPoints: s.Terrain.Points, Limits: limits})
	if err != nil {
		t.Fatal(err)
	}
	covered, err := native.WithSpecialCoverage([]water.NativeSpecialRange{{X0: 2, Y0: 2, X1: 3, Y1: 3}}, limits)
	if err != nil {
		t.Fatal(err)
	}
	cleared, err := native.WithSpecialCoverage(nil, limits)
	if err != nil {
		t.Fatal(err)
	}
	// 夹具到达性：覆盖角点确有覆盖位。
	if record, err := covered.Record(2*9 + 2); err != nil || record.Words[3]&0x08 == 0 {
		t.Fatal("夹具覆盖角点缺覆盖位", record.Words[3], err)
	}
	shadow := AssetKey{0x89, 0x0e}
	s.Textures = append(s.Textures, TextureAsset{Key: shadow, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{0, 0, 0, 191}}}})
	origin := s.Terrain.Center
	s.GroundImages = []GroundImage{{Kind: GroundImageShadow, Owner: ObjectID{1, 1}, Texture: shadow, Min: [2]float32{origin[0] + 150, origin[1] + 150}, Size: [2]float32{300, 300}, Color: [4]float32{0, 0, 0, 170.0 / 255}}}
	s.NativePoints = covered
	r, f := r4Open(t, s)
	defer r.Close()
	s.NativePoints = cleared
	after, _ := r4Open(t, s)
	defer after.Close()
	mesh := f.geometry[r.scene.groundImages.records[0].geometry]
	if len(mesh.vertices) != 16*4 {
		t.Fatal("影子cell数", len(mesh.vertices)/4)
	}
	for _, v := range mesh.vertices {
		if v.Position[1] != groundImageLift {
			t.Fatal("special覆盖角点不应抬升", r89Corner(origin, v), v.Position[1])
		}
	}
	var refs []rendering.SceneResourceRef
	p, err := r.planGroundImages(r.scene, after.scene.terrain.state, map[int]bool{}, &refs, nil, ChangeSet{})
	if err != nil || len(p.records) != 0 || len(refs) != 0 {
		t.Fatal("只清覆盖位不应重建贴地图", len(p.records), len(refs), err)
	}
}

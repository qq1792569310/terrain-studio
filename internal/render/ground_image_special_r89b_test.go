package render

import (
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// R89b：角点special覆盖位（Words[3]&8）使贴地图顶点Z＋20（原0x6F740F10；+12↔Words[3]为V3政策，待原生证）。
// 9×9平地（地面Z=0），special覆盖格点x,y∈[2,3]；影子cell[1,5)，覆盖角抬20，其余贴地。
func TestR89bGroundImageSpecialCoverLift(t *testing.T) {
	s := testScene(9)
	limits := water.NativePointLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24}
	native, err := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: [32]byte{0x89, 0x0b}, Width: 9, Height: 9, GroundCount: 1, CenterX: s.Terrain.Center[0], CenterY: s.Terrain.Center[1], DiskPoints: s.Terrain.Points, Limits: limits})
	if err != nil {
		t.Fatal(err)
	}
	if s.NativePoints, err = native.WithSpecialCoverage([]water.NativeSpecialRange{{X0: 2, Y0: 2, X1: 3, Y1: 3}}, limits); err != nil {
		t.Fatal(err)
	}
	shadow := AssetKey{0x89, 0x0b}
	s.Textures = append(s.Textures, TextureAsset{Key: shadow, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{0, 0, 0, 191}}}})
	origin := s.Terrain.Center
	s.GroundImages = []GroundImage{{Kind: GroundImageShadow, Owner: ObjectID{1, 1}, Texture: shadow, Min: [2]float32{origin[0] + 150, origin[1] + 150}, Size: [2]float32{300, 300}, Color: [4]float32{0, 0, 0, 170.0 / 255}}}
	r, f := r4Open(t, s)
	defer r.Close()
	mesh := f.geometry[r.scene.groundImages.records[0].geometry]
	if len(mesh.vertices) != 16*4 {
		t.Fatal("影子cell数", len(mesh.vertices)/4)
	}
	lifted := 0
	for _, v := range mesh.vertices {
		at := r89Corner(origin, v)
		x, y := at%9, at/9
		want := float32(groundImageLift)
		if x >= 2 && x <= 3 && y >= 2 && y <= 3 {
			want += groundImageSpecialLift
			lifted++
		}
		if v.Position[1] != want {
			t.Fatal("special覆盖角点抬升", x, y, v.Position[1], want)
		}
	}
	// 覆盖4个格点，都在影子内部，各被4个cell共享，合计16个顶点。
	if lifted != 16 {
		t.Fatal("抬升顶点数", lifted)
	}
}

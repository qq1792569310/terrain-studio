package render

import (
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// R89c：special Remove只清覆盖位（作者7B、surface与法线都不变）时，贴地图须按覆盖位差重建。
// 9×9平地，覆盖格点x,y∈[2,3]。影子A占cell[3,5)²，只经cell(3,3)共享覆盖角(3,3)，打开时1个顶点抬20；
// 影子B占cell[6,8)²，不邻覆盖角。候选后根为同一冷根重跑5F2DF0且无范围（即删掉最后一个special）。
func TestR89cGroundImageCoverageOnlyDirty(t *testing.T) {
	s := testScene(9)
	limits := water.NativePointLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24}
	native, err := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: [32]byte{0x89, 0x0c}, Width: 9, Height: 9, GroundCount: 1, CenterX: s.Terrain.Center[0], CenterY: s.Terrain.Center[1], DiskPoints: s.Terrain.Points, Limits: limits})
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
	shadow := AssetKey{0x89, 0x0c}
	s.Textures = append(s.Textures, TextureAsset{Key: shadow, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{0, 0, 0, 191}}}})
	origin := s.Terrain.Center
	image := func(cell float32) GroundImage {
		return GroundImage{Kind: GroundImageShadow, Owner: ObjectID{1, 1}, Texture: shadow, Min: [2]float32{origin[0] + cell*128 + 10, origin[1] + cell*128 + 10}, Size: [2]float32{100, 100}, Color: [4]float32{0, 0, 0, 170.0 / 255}}
	}
	s.GroundImages = []GroundImage{image(3), image(6)}
	s.NativePoints = covered
	r, f := r4Open(t, s)
	defer r.Close()
	s.NativePoints = cleared
	after, _ := r4Open(t, s)
	defer after.Close()
	lifted := func(ref rendering.SceneResourceRef) int {
		n := 0
		for _, v := range f.geometry[ref].vertices {
			if v.Position[1] != groundImageLift {
				n++
			}
		}
		return n
	}
	if got := lifted(r.scene.groundImages.records[0].geometry); got != 1 {
		t.Fatal("打开时影子A抬升顶点数", got)
	}
	var refs []rendering.SceneResourceRef
	// 覆盖未变：无dirty，任何记录都不重建。
	p, err := r.planGroundImages(r.scene, r.scene.terrain.state, map[int]bool{}, &refs, nil)
	if err != nil || len(p.records) != 0 {
		t.Fatal("覆盖未变时不应重建", len(p.records), err)
	}
	// 只清覆盖位：ChangedSurfaceCells与作者点都为空，仍须重建影子A且不再抬升；影子B不动。
	p, err = r.planGroundImages(r.scene, after.scene.terrain.state, map[int]bool{}, &refs, nil)
	if err != nil {
		t.Fatal(err)
	}
	record, ok := p.records[0]
	if !ok || len(p.records) != 1 || p.created != 1 {
		t.Fatal("覆盖位变化未只重建邻接记录", len(p.records), p.created)
	}
	if got := lifted(record.geometry); got != 0 {
		t.Fatal("清覆盖后影子A仍抬升", got)
	}
}

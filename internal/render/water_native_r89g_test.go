package render

import (
	"testing"
)

// R89g（batch03 §2）：Game水面顶点色只有深度LUT×全局水色两段，ObjectLUT属KKWE。
// shade Object行2/3填非白、开固定影子并给一点置边界位；内部格与末行末列的水面顶点色都只等于两段之积。
func TestR89gWaterVertexColorIgnoresObjectLUT(t *testing.T) {
	s := r5Scene(5, true)
	d := &s.Water.Definitions[0]
	d.GlobalRGBA = [4]byte{253, 128, 99, 200}
	for i := range d.DepthRGBA {
		d.DepthRGBA[i] = [4]byte{201, 147, 93, 233}
	}
	r5RefreshSource(s.Water)
	s.Shade.ShadowEnabled = true
	for row := 2; row < 4; row++ {
		for i := range s.Shade.LUT[row] {
			s.Shade.LUT[row][i] = [4]byte{117, 203, 51, 0}
		}
	}
	// 旧路径：该点取Object行3（边界），末行末列取行2的255项。
	s.Terrain.Points[0][4] |= 0x80
	r, f := r4Open(t, s)
	defer r.Close()
	want := r5ReferenceColor([4]byte{201, 147, 93, 233}, [4]byte{253, 128, 99, 200})
	n := 0
	for _, c := range r.scene.water.chunks {
		for _, g := range c.geometry {
			if !g.ref.Valid() {
				continue
			}
			for _, v := range f.geometry[g.ref].vertices {
				n++
				for ch := 0; ch < 4; ch++ {
					if got := byte(v.Color[ch]*255 + .5); got != want[ch] {
						t.Fatal("水面顶点色不是深度LUT×全局水色", v.Position, v.Color, want)
					}
				}
			}
		}
	}
	// 5×5全湿：4×4格每格4顶点。
	if n != 64 {
		t.Fatal("水面顶点数", n)
	}
}

// R89g（batch04 §2）：0x6F741330只在bit9与bit10同置时写alpha，按该角深度LUT的alpha调制，不乘全局水色。
// 全局水色alpha取128，水面网格alpha随之减半，水面影子alpha仍只取LUT；只置WaterAlpha的记录与陆地影子相同。
func TestR89gWaterShadowAlphaDepthLUTOnly(t *testing.T) {
	s, origin, _ := r89WaterScene(t)
	s.Water.Definitions[0].GlobalRGBA = [4]byte{255, 255, 255, 128}
	r5RefreshSource(s.Water)
	bit10 := s.GroundImages[0]
	bit10.WaterAlpha = true
	s.GroundImages = append(s.GroundImages, bit10)
	r, f := r4Open(t, s)
	defer r.Close()
	g := r.scene.groundImages
	if got := r.Status().GroundImages; got != (GroundImageStats{Records: 4, Shadows: 4, Meshes: 3, GeometryCreated: 3, WaterShadows: 2}) {
		t.Fatal("贴地图目录统计", got)
	}
	// 深度LUT：min10、max72、deep64，分段222；A通道10→219、219→250。手算各角alpha（深度＝水皮64−16x）。
	lut := map[int]float32{1: 156, 2: 94, 3: 32, 4: 10}
	surface := map[int]float32{}
	for _, c := range r.scene.water.chunks {
		for _, geo := range c.geometry {
			if geo.ref.Valid() {
				for _, v := range f.geometry[geo.ref].vertices {
					surface[r89Corner(origin, v)] = v.Color[3]
				}
			}
		}
	}
	water := f.geometry[g.records[1].geometry]
	if len(water.vertices) != 12*4 {
		t.Fatal("水面影子cell数", len(water.vertices)/4)
	}
	for _, v := range water.vertices {
		at := r89Corner(origin, v)
		want := lut[at%9] / 255
		if v.Color[3] != want {
			t.Fatal("水面影子alpha不是深度LUT的alpha", at, v.Color[3], want)
		}
		// 水面网格同角alpha已乘全局128/255（整数），与影子不同。
		if a, ok := surface[at]; !ok || a == want {
			t.Fatal("水面网格alpha应含全局水色", at, a, ok)
		}
	}
	only := f.geometry[g.records[3].geometry]
	if len(only.vertices) != 16*4 {
		t.Fatal("只置WaterAlpha的记录应按陆地影子建全部cell", len(only.vertices)/4)
	}
	for _, v := range only.vertices {
		if v.Position[1] != groundImageLift || v.Color[3] != 1 {
			t.Fatal("只置WaterAlpha不应取水皮或水alpha", v.Position, v.Color)
		}
	}
}

package editdoc

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"testing"

	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

type r2OriginalReader struct{ members map[string][]byte }

func (r *r2OriginalReader) read(name string) ([]byte, error) {
	v, ok := r.members[name]
	if !ok {
		return nil, ErrMemberNotFound
	}
	return bytes.Clone(v), nil
}
func (*r2OriginalReader) close() error { return nil }

func r2Document(t testing.TB, w, h int, entries []doo.Entry) (*Document, PathingRules) {
	t.Helper()
	terrain := w3e.Terrain{Version: 11, MainTileset: 'L', Width: int32(w), Height: int32(h), CenterX: -1024, CenterY: -2048, GroundIDs: [][4]byte{{'L', 'd', 'r', 't'}, {'L', 'g', 'r', 's'}}, Points: make([]byte, w*h*7)}
	for i := 0; i < w*h; i++ {
		binary.LittleEndian.PutUint16(terrain.Points[i*7:], 8192)
		binary.LittleEndian.PutUint16(terrain.Points[i*7+2:], 8192)
		terrain.Points[i*7+6] = 2
	}
	special, _ := doo.BuildSpecial(nil)
	file := doo.File{Version: 8, SubVersion: 11, Entries: entries, Special: special}
	body, err := file.Build()
	if err != nil {
		t.Fatal(err)
	}
	rules := &BrushRules{ID: "r2-brush", MinHeight: -128, MaxHeight: 1536, MaxSlope: 85, SmoothNormal: [2]float32{0.8, 0.2}, SmoothReverse: [2]float32{1, 0.05}}
	for i := range rules.TextureWeights {
		rules.TextureWeights[i] = int32(i + 1)
	}
	d, err := newFromMembers(terrain.Build(), body, true, testOptions(OpenOptions{DocumentID: "r2", BrushRules: rules}))
	if err != nil {
		t.Fatal(err)
	}
	x, y := terrain.CenterX, terrain.CenterY
	xx, yy := x+float32(w-1)*128, y+float32(h-1)*128
	p := PathingRules{DocID: d.id, Revision: 1, ID: "r2-pathing", Bounds: [4][2]float32{{x, y}, {xx, y}, {x, yy}, {xx, yy}}, Ground: []GroundPathingRule{{terrain.GroundIDs[0], 1, 1, 1}, {terrain.GroundIDs[1], 0, 1, 1}}, Placements: []PlacementPathingRule{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, Kind: "doodad"}}}
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": r2WPM((w-1)*4, (h-1)*4, bytes.Repeat([]byte{0x40}, (w-1)*(h-1)*16))}}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	return d, p
}
func r2WPM(w, h int, cells []byte) []byte {
	out := make([]byte, 16+len(cells))
	copy(out, "MP3W")
	binary.LittleEndian.PutUint32(out[8:], uint32(w))
	binary.LittleEndian.PutUint32(out[12:], uint32(h))
	copy(out[16:], cells)
	return out
}
func r2Bind(t testing.TB, d *Document, rules PathingRules) {
	t.Helper()
	if err := d.BindPathingRules(rules); err != nil {
		t.Fatal(err)
	}
}
func r2Image(w, h int, pixels []byte) *FootprintImage {
	copyPixels := bytes.Clone(pixels)
	sum := sha256.Sum256(copyPixels)
	return &FootprintImage{w, h, copyPixels, fmt.Sprintf("%x", sum)}
}
func r2Solid(w, h int, r, g, b byte) *FootprintImage {
	v := make([]byte, w*h*4)
	for i := 0; i < w*h; i++ {
		copy(v[i*4:], []byte{r, g, b, 255})
	}
	return r2Image(w, h, v)
}

// 下面是原PE 78b857d6…的5E7F50/5E8140/5E91C0独立标量参考。
// 使用分离的byte层和六个计数，不调用产品的packed位运算/合成/序列化函数。
type r2ReferenceCell struct {
	layers [4]byte
	counts [2][6]uint8
}

func (c *r2ReferenceCell) update(layer int, mask byte, add bool) {
	ci := 0
	if layer != 1 {
		ci = 1
	}
	flags := [6]byte{1, 4, 2, 16, 32, 64}
	for i, bit := range flags {
		if mask&bit != 0 && c.counts[ci][i] < 31 {
			if add {
				c.counts[ci][i]++
			} else if c.counts[ci][i] > 0 {
				c.counts[ci][i]--
			}
		}
	}
	out := c.layers[layer] & 0x88
	for i, bit := range flags {
		if c.counts[ci][i] != 0 {
			out |= bit
		}
	}
	c.layers[layer] = out
}
func (c r2ReferenceCell) merged(selector int) byte {
	var bytes [4]byte
	override := false
	for i := 0; i < 4; i++ {
		if selector&(1<<i) != 0 {
			bytes[i] = c.layers[i]
			override = override || bytes[i]&64 != 0
		}
	}
	var out byte
	for i, v := range bytes {
		if i != 0 || !override {
			out |= v
		}
	}
	return out
}
func (c r2ReferenceCell) disk(selector int) byte {
	v := c.merged(selector)
	var out byte
	for _, pair := range [][2]byte{{1, 2}, {2, 4}, {4, 8}, {8, 32}, {16, 64}, {32, 128}} {
		if v&pair[0] != 0 {
			out |= pair[1]
		}
	}
	return out
}

func TestR2PathingSelectorsAndPackedReference(t *testing.T) {
	s := &pathingState{width: 1, height: 1, pages: [][]pathingCell{{{}}}, saved: []byte{0}}
	p := newPathingPlan(s, 16)
	state := uint32(0x12345678)
	for n := 0; n < 4096; n++ {
		state = state*1664525 + 1013904223
		var ref r2ReferenceCell
		for i := 0; i < 4; i++ {
			ref.layers[i] = byte(state >> uint(i*8))
		}
		for selector := 1; selector < 16; selector++ {
			if got := pathingDisk(state, byte(selector)); got != ref.disk(selector) {
				t.Fatalf("selector=%d layers=%08x got=%x want=%x", selector, state, got, ref.disk(selector))
			}
		}
	}
	var ref r2ReferenceCell
	for n := 0; n < 4000; n++ {
		state = state*1664525 + 1013904223
		layer := 1 + int(state&1)
		mask := byte(state >> 8)
		add := state&0x80000000 != 0
		ref.update(layer, mask, add)
		if err := p.count(0, layer, mask, add); err != nil {
			t.Fatal(err)
		}
		c := p.cell(0)
		for i := 0; i < 4; i++ {
			if byte(c.layers>>uint(i*8)) != ref.layers[i] {
				t.Fatalf("计数重合成%d不同", n)
			}
		}
		for i := 0; i < 2; i++ {
			for j := 0; j < 6; j++ {
				if byte(c.counts[i]>>uint(j*5))&31 != ref.counts[i][j] {
					t.Fatalf("五位槽%d/%d不同", i, j)
				}
			}
		}
	}
}

// 原5E8540及其直接坡道/水/悬崖叶的冻结参考。直接访问SceneSeed，
// 不调用terrainPathingKernel、pointPlan或产品派生助手；不假称执行了原PE。
type r2ReferenceTerrain struct {
	seed      TerrainSeed
	rules     PathingRules
	maxHeight float32
}

func (r r2ReferenceTerrain) valid(x, y int) bool {
	return x >= 0 && y >= 0 && x < r.seed.Width && y < r.seed.Height
}
func (r r2ReferenceTerrain) point(x, y int) []byte { return r.seed.Points[(y*r.seed.Width+x)*7:][:7] }
func (r r2ReferenceTerrain) layer(x, y int) int    { return int(r.point(x, y)[6] & 15) }
func (r r2ReferenceTerrain) ramp(x, y int) bool    { return r.point(x, y)[4]&16 != 0 }
func (r r2ReferenceTerrain) high(x, y int) bool {
	lo, hi := int(math.Trunc((float64(r.maxHeight)+256)/128)), 0
	for tx := x - 1; tx <= x; tx++ {
		for ty := y - 1; ty <= y; ty++ {
			if tx < 0 || ty < 0 || tx >= r.seed.Width-1 || ty >= r.seed.Height-1 {
				continue
			}
			for nx := tx; nx <= tx+1; nx++ {
				for ny := ty; ny <= ty+1; ny++ {
					if r.ramp(nx, ny) {
						a := r.layer(nx, ny)
						if a < lo {
							lo = a
						}
						if a > hi {
							hi = a
						}
					}
				}
			}
		}
	}
	return lo != hi && hi == r.layer(x, y)
}
func (r r2ReferenceTerrain) rank(x, y int) int {
	if !r.ramp(x, y) {
		return -1
	}
	if r.high(x, y) {
		return 0
	}
	complete := true
	low, high := r.layer(x, y), r.layer(x, y)
	rlo, rhi := low, high
	for nx := x - 1; nx <= x+1; nx++ {
		for ny := y - 1; ny <= y+1; ny++ {
			if !r.valid(nx, ny) {
				complete = false
				continue
			}
			a := r.layer(nx, ny)
			low = min(low, a)
			high = max(high, a)
			if !r.ramp(nx, ny) {
				complete = false
			} else {
				rlo = min(rlo, a)
				rhi = max(rhi, a)
			}
		}
	}
	if complete && high == low || rhi-rlo > 1 {
		return -1
	}
	v := r.valid(x, y-1) && r.valid(x, y+1) && r.ramp(x, y-1) && r.ramp(x, y+1) && r.layer(x, y-1) != r.layer(x, y+1)
	h := r.valid(x-1, y) && r.valid(x+1, y) && r.ramp(x-1, y) && r.ramp(x+1, y) && r.layer(x-1, y) != r.layer(x+1, y)
	if complete && !v && !h {
		return 2
	}
	if v && h {
		if high-low <= 1 {
			return 2
		}
		return -1
	}
	if v || h {
		if high-low <= 1 {
			return 1
		}
		return -1
	}
	return 0
}
func (r r2ReferenceTerrain) class(x, y int) byte {
	if !r.ramp(x, y) {
		if r.high(x, y) {
			return 'B'
		}
		return 'A'
	}
	if r.high(x, y) {
		return 'H'
	}
	switch r.rank(x, y) {
	case 0:
		return 'L'
	case 1:
		return 'R'
	case 2:
		return 'S'
	default:
		return '!'
	}
}
func (r r2ReferenceTerrain) offset(x, y int) float64 {
	if r.class(x, y) == 'R' {
		return 64
	}
	if r.class(x, y) != 'S' || r.rank(x, y) != 2 {
		return 0
	}
	var grid [3][3]byte
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if !r.valid(x+i-1, y+j-1) {
				return 0
			}
			grid[i][j] = r.class(x+i-1, y+j-1)
		}
	}
	low, high := 0, 0
	lc, hc := [2]int{}, [2]int{}
	for _, c := range [...][2]int{{0, 0}, {0, 2}, {2, 0}, {2, 2}} {
		if grid[c[0]][c[1]] == 'L' {
			low++
			lc = c
		}
		if grid[c[0]][c[1]] == 'H' {
			high++
			hc = c
		}
	}
	if low == 1 && high == 3 && grid[lc[0]][1] == 'R' && grid[1][lc[1]] == 'R' && grid[2-lc[0]][1] == 'H' && grid[1][2-lc[1]] == 'H' {
		return 96
	}
	if low == 2 && high == 2 && grid[2-lc[0]][2-lc[1]] == 'L' && grid[0][1] == 'R' && grid[2][1] == 'R' && grid[1][0] == 'R' && grid[1][2] == 'R' {
		return 64
	}
	if low == 3 && high == 1 && grid[hc[0]][1] == 'R' && grid[1][hc[1]] == 'R' && grid[2-hc[0]][1] == 'L' && grid[1][2-hc[1]] == 'L' {
		return 32
	}
	return 0
}
func (r r2ReferenceTerrain) height(x, y int) float64 {
	p := r.point(x, y)
	return float64(binary.LittleEndian.Uint16(p)&16383)/4 - 2048 + float64(p[6]&15)*128 - 256 + r.offset(x, y)
}
func (r r2ReferenceTerrain) water(x, y int) (int, bool) {
	p := r.point(x, y)
	if !r.rules.Water.Present || p[4]&64 == 0 {
		return 0, false
	}
	w := float64(binary.LittleEndian.Uint16(p[2:])&16383)/4 - 2048 + float64(r.rules.Water.Height)
	g := r.height(x, y)
	if g > w {
		return 0, false
	}
	if g <= w-float64(r.rules.Water.DeepLevelPathing) {
		return 2, g < w
	}
	return 1, g < w
}
func (r r2ReferenceTerrain) tile(x, y int) (bool, int) {
	first := r.layer(x, y)
	cliff := false
	rampScore := 0
	water := 0
	for _, c := range [...][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		nx, ny := x+c[0], y+c[1]
		cliff = cliff || r.layer(nx, ny) != first
		switch r.class(nx, ny) {
		case 'R':
			rampScore++
		case 'S':
			rampScore += 2
		}
		_, above := r.water(nx, ny)
		if above {
			water++
		}
	}
	if rampScore != 0 {
		cliff = rampScore <= 1
	}
	return cliff, water
}
func (r r2ReferenceTerrain) allowed(x, y, category int) bool {
	px, py := (x+2)/4, (y+2)/4
	if category == 3 {
		return r.point(px, py)[4]&32 == 0
	}
	tx, ty := x/4, y/4
	b := r.rules.Bounds
	if r.point(tx, ty)[4]&128 != 0 {
		return false
	}
	loX := int((max(float64(r.seed.CenterX), min(float64(b[0][0]), float64(r.seed.CenterX)+float64(r.seed.Width-1)*128))-float64(r.seed.CenterX))/128 + 0.5)
	loY := int((max(float64(r.seed.CenterY), min(float64(b[0][1]), float64(r.seed.CenterY)+float64(r.seed.Height-1)*128))-float64(r.seed.CenterY))/128 + 0.5)
	hiX := int((max(float64(r.seed.CenterX), min(float64(b[3][0]), float64(r.seed.CenterX)+float64(r.seed.Width-1)*128))-float64(r.seed.CenterX))/128 + 0.5)
	hiY := int((max(float64(r.seed.CenterY), min(float64(b[3][1]), float64(r.seed.CenterY)+float64(r.seed.Height-1)*128))-float64(r.seed.CenterY))/128 + 0.5)
	if tx < loX || tx >= hiX || ty < loY || ty >= hiY {
		return false
	}
	for xx := tx; xx <= tx+1; xx++ {
		for yy := ty; yy <= ty+1; yy++ {
			wx, wy := float32(float64(r.seed.CenterX)+float64(xx)*128), float32(float64(r.seed.CenterY)+float64(yy)*128)
			if wx < b[0][0] || wy < b[0][1] || wx > b[3][0] || wy > b[3][1] {
				return false
			}
		}
	}
	water, _ := r.water(px, py)
	if r.rules.Water.Special != 0 {
		if category != 1 && water != 0 {
			return false
		}
	} else if water == 2 && (category == 0 || category == 2) || water == 1 && category == 2 {
		return false
	}
	for _, s := range r.rules.TerrainDoodads {
		if tx < int(s.X) || ty < int(s.Y) || tx >= int(s.X)+s.Image.Width/4 || ty >= int(s.Y)+s.Image.Height/4 {
			continue
		}
		sx, sy := x-int(s.X)*4, int(s.Y)*4-y+s.Image.Height-1
		p := s.Image.RGBA[(sy*s.Image.Width+sx)*4:]
		switch category {
		case 0, 4, 5:
			return p[0] != 255
		case 1:
			return p[1] != 255
		case 2:
			return p[2] != 255
		}
	}
	cliff, flooded := r.tile(tx, ty)
	if category != 1 {
		if (category == 0 || category == 2) && cliff {
			return false
		}
		if (category == 4 || category == 5) && !(water == 2 || !cliff && category != 4 || flooded >= 4) {
			return false
		}
	}
	i := int(r.point(px, py)[4] & 15)
	if i >= len(r.seed.GroundIDs) {
		return false
	}
	if len(r.seed.GroundIDs) == 0 {
		return false
	}
	for _, g := range r.rules.Ground {
		if g.ID == r.seed.GroundIDs[i] {
			switch category {
			case 0:
				return g.Walkable != 0
			case 1:
				return g.Flyable != 0
			case 2:
				return g.Buildable != 0
			default:
				return true
			}
		}
	}
	return false
}
func (r r2ReferenceTerrain) flags(x, y int) byte {
	var out byte
	for i := 0; i < 6; i++ {
		if !r.allowed(x, y, i) {
			out |= 1 << i
		}
	}
	return out
}

func TestR2PathingFullTerrainColdReference(t *testing.T) {
	for _, shape := range []string{"ordinary", "water", "impassable-water", "cliffs", "ramps", "boundary", "blight", "special"} {
		t.Run(shape, func(t *testing.T) {
			d, rules := r2Document(t, 9, 9, nil)
			rules.Water = WaterPathingRule{Present: true, Height: 12, DeepLevelPathing: 64}
			if shape == "impassable-water" {
				rules.Water.Special = 1
			}
			for y := 0; y < 9; y++ {
				for x := 0; x < 9; x++ {
					p := d.point(y*9 + x)
					switch shape {
					case "water", "impassable-water":
						p[4] |= 64
						binary.LittleEndian.PutUint16(p, 8192+uint16(x*32))
						binary.LittleEndian.PutUint16(p[2:], 8192+uint16(y*96))
					case "cliffs":
						p[6] = byte(2 + (x+y)%3)
					case "ramps":
						p[6] = byte(2 + x/3)
						if (x+y)%4 != 0 {
							p[4] |= 16
						}
					case "boundary":
						if x == 3 && y == 3 {
							p[4] |= 128
						}
						binary.LittleEndian.PutUint16(p[2:], 0x6000)
					case "blight":
						if (x+y)%3 == 0 {
							p[4] |= 32
						}
					}
				}
			}
			if shape == "boundary" {
				loX, loY := rules.Bounds[0][0]+64, rules.Bounds[0][1]+128
				hiX, hiY := rules.Bounds[3][0]-128, rules.Bounds[3][1]-64
				rules.Bounds = [4][2]float32{{loX, loY}, {hiX, loY}, {loX, hiY}, {hiX, hiY}}
			}
			if shape == "special" {
				id := [4]byte{'D', '0', '0', 'X'}
				d.dooSpecial, _ = doo.BuildSpecial([]doo.SpecialDoodad{{TypeID: id, Variation: 7, X: 2, Y: 2}})
				pixels := make([]byte, 8*8*4)
				for i := 0; i < 64; i++ {
					pixels[i*4] = byte((i % 2) * 255)
					pixels[i*4+1] = byte((i % 3 / 2) * 255)
					pixels[i*4+2] = byte((i % 5 / 4) * 255)
				}
				rules.TerrainDoodads = []TerrainDoodadPathingRule{{TypeID: id, Variation: 7, X: 2, Y: 2, Image: *r2Image(8, 8, pixels)}}
			}
			seed, _ := d.InitialScene()
			ref := r2ReferenceTerrain{seed.Terrain, rules, d.brushRules.MaxHeight}
			r2Bind(t, d, rules)
			for y := 0; y < 32; y++ {
				for x := 0; x < 32; x++ {
					want := ref.flags(x, y)
					if got := byte(d.pathing.cell(y*32 + x).layers); got != want {
						t.Fatalf("%s cell(%d,%d) got=%02x want=%02x", shape, x, y, got, want)
					}
				}
			}
		})
	}
	for _, tc := range []struct {
		name          string
		tile, nearest byte
		waterHeight   float32
		waterSpecial  int32
		pixel         *[4]byte
		outside       bool
		want          byte
	}{
		{name: "最近点荒芜与材质", nearest: 0x21, want: 0x1d},
		{name: "荒芜不借tile点", tile: 0x20, want: 0x10},
		{name: "tile阻挡仍读最近点荒芜", tile: 0x80, nearest: 0x20, want: 0x3f},
		{name: "边界外仍读最近点荒芜", nearest: 0x20, outside: true, want: 0x3f},
		{name: "浅水荒芜与特殊红位", nearest: 0x60, waterHeight: 32, pixel: &[4]byte{255, 0, 0, 255}, want: 0x3d},
		{name: "深水与特殊绿位", nearest: 0x40, waterHeight: 128, pixel: &[4]byte{0, 255, 0, 255}, want: 0x07},
		{name: "特殊水仍取飞行像素", nearest: 0x40, waterHeight: 32, waterSpecial: 1, pixel: &[4]byte{0, 255, 0, 255}, want: 0x37},
		{name: "越界材质仍读荒芜位", nearest: 0x2f, want: 0x3f},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, rules := r2Document(t, 9, 9, nil)
			rules.Ground[1].Buildable, rules.Ground[1].Walkable = 0, 0
			rules.Water = WaterPathingRule{Present: true, Height: tc.waterHeight, DeepLevelPathing: 64, Special: tc.waterSpecial}
			// 细格(10,10)事前固定为tile(2,2)及nearest(3,3)，不从产品投影取预期。
			d.point(2*9 + 2)[4], d.point(3*9 + 3)[4] = tc.tile, tc.nearest
			if tc.outside {
				loX, loY := d.terrain.CenterX+3*128, d.terrain.CenterY+3*128
				hiX, hiY := rules.Bounds[3][0], rules.Bounds[3][1]
				rules.Bounds = [4][2]float32{{loX, loY}, {hiX, loY}, {loX, hiY}, {hiX, hiY}}
			}
			if tc.pixel != nil {
				id := [4]byte{'D', '0', '0', 'X'}
				var err error
				d.dooSpecial, err = doo.BuildSpecial([]doo.SpecialDoodad{{TypeID: id, Variation: 7, X: 2, Y: 2}})
				if err != nil {
					t.Fatal(err)
				}
				pixels := make([]byte, 8*8*4)
				for i := 0; i < 64; i++ {
					copy(pixels[i*4:], tc.pixel[:])
				}
				rules.TerrainDoodads = []TerrainDoodadPathingRule{{TypeID: id, Variation: 7, X: 2, Y: 2, Image: *r2Image(8, 8, pixels)}}
			}
			seed, err := d.InitialScene()
			if err != nil {
				t.Fatal(err)
			}
			ref := r2ReferenceTerrain{seed.Terrain, rules, d.brushRules.MaxHeight}
			if got := ref.flags(10, 10); got != tc.want {
				t.Fatalf("声明组合未到独立六位预期：got=%02x want=%02x", got, tc.want)
			}
			want := make([]byte, 32*32)
			for y := 0; y < 32; y++ {
				for x := 0; x < 32; x++ {
					want[y*32+x] = ref.flags(x, y)
				}
			}
			r2Bind(t, d, rules)
			for i, value := range want {
				if got := byte(d.pathing.cell(i).layers); got != value {
					t.Fatalf("组合冷层cell(%d,%d)：got=%02x want=%02x", i%32, i/32, got, value)
				}
			}
		})
	}
}

func r2Hash(body []byte) string { return fmt.Sprintf("%x", sha256.Sum256(body)) }

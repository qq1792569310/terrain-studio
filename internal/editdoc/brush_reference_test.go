package editdoc

import (
	"encoding/binary"
	"math"
	"reflect"
	"testing"
)

// 独立标量参考来源：work43/ida/n3-03-tools.txt的5A54D0与work40/ida/
// n1-19-core-pseudocode.txt的5A6020/5A65A0/5A6710，以及dec_0x5A6780.txt。
// 参考独占完整小点阵并递归松弛，不调用产品核、pointPlan、dirty或量化辅助函数。
func referenceHeightStamp(seed TerrainSeed, rules BrushRules, begin BrushBegin, req BrushStamp, anchor float64) []TerrainPointChange {
	return referenceHeightStampInput(seed, rules, begin, req, anchor, nil)
}

// Noise的每次偏移由独立有理参考提供；旧四算子保持同一完整标量松弛参考。
func referenceHeightStampInput(seed TerrainSeed, rules BrushRules, begin BrushBegin, req BrushStamp, anchor float64, noise func() float64) []TerrainPointChange {
	w, h := seed.Width, seed.Height
	a := make([][7]byte, w*h)
	before := make([][7]byte, w*h)
	for i := range a {
		copy(a[i][:], seed.Points[i*7:])
		before[i] = a[i]
	}
	height := func(index int) float64 { return float64(binary.LittleEndian.Uint16(a[index][:])&0x3fff)*0.25 - 2048 }
	put := func(index int, value float64) bool {
		v := a[index]
		word := binary.LittleEndian.Uint16(v[:])
		binary.LittleEndian.PutUint16(v[:], word&0xc000|uint16(int64((value+2048)*4)))
		if v == a[index] {
			return false
		}
		a[index] = v
		return true
	}
	// 独立按5724D0原浮点存储/位提取计算，不调用产品的落点辅助函数。
	centers := [2]float32{seed.CenterX, seed.CenterY}
	var location [2]int
	for axis, world := range req.World {
		local := float32((float64(float32(world))-float64(centers[axis]))*(1.0/128) + 0.5)
		sign := int32(math.Float32bits(local) >> 31)
		word := math.Float32bits(float32(math.Abs(float64(local)) + 65536))
		location[axis] = int(int16(((int32(word>>7) & 0x7fff) ^ sign) - sign))
	}
	xc, yc := location[0], location[1]
	s := int(begin.Size)
	xmin, xmax := max(0, xc-s+1), min(w-1, xc+s-1)
	ymin, ymax := max(0, yc-s+1), min(h-1, yc+s-1)
	targets := []int{}
	pending := map[int]float32{}
	for x := xmin; x <= xmax; x++ {
		for y := ymin; y <= ymax; y++ {
			length := math.Hypot(float64(x-xc), float64(y-yc))
			if s > 1 {
				length /= float64(s - 1)
			}
			if (begin.Shape == BrushCircle || begin.Tool == BrushRaise || begin.Tool == BrushLower) && length > 1 {
				continue
			}
			index := y*w + x
			targets = append(targets, index)
			if begin.Tool == BrushSmooth {
				weights := rules.SmoothNormal
				if req.Shift {
					weights = rules.SmoothReverse
				}
				k := []float64{1, 2, 1, 2, 0, 2, 1, 2, 1}
				sum, div := 0.0, 0.0
				left, top := max(0, x-1), max(0, y-1)
				for yy := top; yy <= min(h-1, y+1); yy++ {
					for xx := left; xx <= min(w-1, x+1); xx++ {
						v := k[3*(yy-top)+xx-left]
						sum += height(yy*w+xx) * v
						div += v
					}
				}
				pending[index] = float32(sum/div*float64(weights[1]) + height(index)*float64(weights[0]))
			}
		}
	}
	chunks := [][2]int{}
	for _, index := range targets {
		x, y := index%w, index/w
		value := height(index)
		switch begin.Tool {
		case BrushRaise, BrushLower:
			d := math.Hypot(float64(x-xc), float64(y-yc))
			if s > 1 {
				d /= float64(s - 1)
			}
			delta := math.Cos(float64(float32(3.1415927))*0.5*d) * float64(s) * 6.400000095367432
			if begin.Tool == BrushLower {
				delta = -delta
			}
			if req.Shift {
				delta = -delta
			}
			value += delta
		case BrushPlateau:
			value = anchor
		case BrushNoise:
			value += noise()
		case BrushSmooth:
			value = float64(pending[index])
		}
		put(index, value)
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				c := [2]int{max(0, min((w-2)/4, int(math.Floor((float64(x)*128+sx)/512)))), max(0, min((h-2)/4, int(math.Floor((float64(y)*128+sy)/512))))}
				exists := false
				for _, old := range chunks {
					if old == c {
						exists = true
					}
				}
				if !exists {
					chunks = append(chunks, c)
				}
			}
		}
	}
	tags := make([]byte, w*h)
	// 独立重演574B70的两个float32输入相乘，不借用产品初始化位常量。
	angleFactor := float32(float64(float32(math.Pi)) * float64(float32(1.0/180)))
	slope := float32(math.Tan(float64(rules.MaxSlope) * float64(angleFactor)))
	var visit func(int, int, int)
	visit = func(x, y, depth int) {
		i := y*w + x
		if tags[i] != 0 && int(tags[i]) <= depth {
			return
		}
		base := float64(a[i][6]&15)*128 - 256
		low, high := float32(math.Min(float64(rules.MinHeight)-base, 0)), float32(float64(rules.MaxHeight)-base)
		if rules.MaxSlope < 85 {
			for xx := max(0, x-1); xx <= min(w-1, x+1); xx++ {
				for yy := max(0, y-1); yy <= min(h-1, y+1); yy++ {
					if xx == x && yy == y {
						continue
					}
					distance := 128.0
					if xx != x && yy != y {
						distance = 1.41421 * 128
					}
					span := distance * float64(slope)
					n := height(yy*w + xx)
					upper := float32(n + span)
					if upper < high {
						high = upper
					}
					if n-span > float64(low) {
						low = float32(n - span)
					}
				}
			}
		}
		if rules.EnforceWaterLimits {
			found := false
			floor := float32(0)
			if a[i][4]&64 != 0 {
				found = true
				floor = -64
			} else {
				for xx := max(0, x-1); xx <= min(w-1, x+1) && !found; xx++ {
					for yy := max(0, y-1); yy <= min(h-1, y+1); yy++ {
						if a[yy*w+xx][4]&64 != 0 {
							floor = float32(-6.400000095367432 / 2)
							found = true
							break
						}
					}
				}
			}
			if found && floor > low {
				low = floor
			}
			if low > high {
				high = float32(float64(low) + 6.400000095367432)
			}
		}
		if low > high {
			low, high = high, low
		}
		v := height(i)
		if v > float64(high) {
			v = float64(high)
		}
		if v < float64(low) {
			v = float64(low)
		}
		if !put(i, v) {
			return
		}
		tags[i] = byte(depth + 1)
		for xx := max(0, x-1); xx <= min(w-1, x+1); xx++ {
			for yy := max(0, y-1); yy <= min(h-1, y+1); yy++ {
				if xx != x || yy != y {
					visit(xx, yy, depth+1)
				}
			}
		}
	}
	for _, c := range chunks {
		for x := c[0] * 4; x <= min(w-1, c[0]*4+4); x++ {
			for y := c[1] * 4; y <= min(h-1, c[1]*4+4); y++ {
				visit(x, y, 1)
			}
		}
	}
	out := []TerrainPointChange{}
	for i := range a {
		if a[i] != before[i] {
			out = append(out, TerrainPointChange{i % w, i / w, before[i], a[i]})
		}
	}
	return out
}

func TestKKWEHeightBrushReference(t *testing.T) {
	for _, tool := range []BrushTool{BrushRaise, BrushLower, BrushPlateau, BrushSmooth} {
		for _, location := range [][2]int{{4, 4}, {0, 4}, {0, 0}} {
			for _, shift := range []bool{false, true} {
				t.Run(string(tool)+string(rune('a'+location[0]+location[1]))+map[bool]string{false: "normal", true: "shift"}[shift], func(t *testing.T) {
					d := brushFixture(t, 9, 9, 50)
					for i := 0; i < 81; i++ {
						binary.LittleEndian.PutUint16(d.point(i), 0xc000|uint16(8192+(i*17)%133))
					}
					rebaseFixturePoints(d)
					seed, _ := d.InitialScene()
					begin := BrushBegin{StrokeID: "reference", Tool: tool, Size: 3, Shape: BrushSquare, RulesID: d.brushRules.ID}
					req := BrushStamp{StrokeID: "reference", Sequence: 1, World: pointWorld(d, location[0], location[1]), Shift: shift}
					anchor := float64(binary.LittleEndian.Uint16(seed.Terrain.Points[(location[1]*9+location[0])*7:])&0x3fff)/4 - 2048
					want := referenceHeightStamp(seed.Terrain, *d.brushRules, begin, req, anchor)
					if _, err := d.BeginBrush(command(d, "begin"), begin); err != nil {
						t.Fatal(err)
					}
					got, err := d.StampBrush(command(d, "stamp"), req)
					if err != nil {
						t.Fatal(err)
					}
					if len(want) != len(got.Change.Points) || len(want) != 0 && !reflect.DeepEqual(want, got.Change.Points) {
						t.Fatalf("旧参考差异\nwant=%v\ngot=%v", want, got.Change.Points)
					}
				})
			}
		}
	}
}

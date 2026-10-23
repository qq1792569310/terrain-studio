package editdoc

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

// 夹具直接构造格式输入；期望来自事前14向量和下方独立标量参考。
func r8Input(w, h int, dct [25]int32) (w3e.Terrain, *BrushRules, PathingRules) {
	terrain := w3e.Terrain{Version: 11, MainTileset: 'L', Width: int32(w), Height: int32(h), GroundIDs: [][4]byte{{'T', '0', '0', '0'}, {'T', '1', '1', '1'}}, Points: make([]byte, w*h*7)}
	for n := 0; n < w*h; n++ {
		copy(terrain.Points[n*7:], []byte{0, 32, 86, 37, 0, 77, 2})
	}
	rules := &BrushRules{ID: "r8-independent", MinHeight: -128, MaxHeight: 1536, MaxSlope: 85, SmoothNormal: [2]float32{0.8, 0.2}, SmoothReverse: [2]float32{1, 0.05}, TextureWeights: [18]int32{2}, Blight: &BlightBrushRules{Ground: []BlightGroundRule{{terrain.GroundIDs[0], true, 5}, {terrain.GroundIDs[1], true, 1}}, DCT: dct}}
	x, y := float32(w-1)*128, float32(h-1)*128
	pathing := PathingRules{ID: "r8-independent-pathing", Bounds: [4][2]float32{{0, 0}, {x, 0}, {0, y}, {x, y}}, Ground: []GroundPathingRule{{terrain.GroundIDs[0], 1, 1, 1}, {terrain.GroundIDs[1], 1, 1, 1}}}
	return terrain, rules, pathing
}

func r8Process(t testing.TB, seed uint32) *kkwerand.Process {
	t.Helper()
	p, err := kkwerand.NewProcess(func() (uint32, error) { return seed, nil })
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func r8OpenInput(t testing.TB, terrain w3e.Terrain, rules *BrushRules, pathing PathingRules, process *kkwerand.Process, originalWPM byte, id string) *Document {
	t.Helper()
	special, err := doo.BuildSpecial(nil)
	if err != nil {
		t.Fatal(err)
	}
	body, err := (&doo.File{Version: 8, SubVersion: 11, Special: special}).Build()
	if err != nil {
		t.Fatal(err)
	}
	d, err := newFromMembers(terrain.Build(), body, true, OpenOptions{DocumentID: id, Random: process, BrushRules: rules, TerrainPolicy: func(TerrainIntent) error { return nil }, PlacementPolicy: func(PlacementIntent) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	w, h := (int(terrain.Width)-1)*4, (int(terrain.Height)-1)*4
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": r2WPM(w, h, bytes.Repeat([]byte{originalWPM}, w*h))}}
	pathing.DocID, pathing.Revision = d.id, d.revision
	r2Bind(t, d, pathing)
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	return d
}

func r8Fixture(t testing.TB, w, h int, dct [25]int32, seed uint32) (*Document, *kkwerand.Process) {
	t.Helper()
	terrain, rules, pathing := r8Input(w, h, dct)
	p := r8Process(t, seed)
	return r8OpenInput(t, terrain, rules, pathing, p, 0x40, "r8"), p
}

func r8Begin(t testing.TB, d *Document, id string, size uint8, shape BrushShape) {
	t.Helper()
	if _, err := d.BeginBrush(command(d, id+"-begin"), BrushBegin{StrokeID: id, Tool: BrushBlight, Size: size, Shape: shape, RulesID: d.brushRules.ID}); err != nil {
		t.Fatal(err)
	}
}

func r8Stamp(t testing.TB, d *Document, id string, sequence uint64, x, y int, clear bool) BrushReceipt {
	t.Helper()
	v, err := d.StampBrush(command(d, fmt.Sprintf("%s-stamp-%d", id, sequence)), BrushStamp{StrokeID: id, Sequence: sequence, World: pointWorld(d, x, y), Shift: clear})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func r8Points(t testing.TB, d *Document) []byte {
	t.Helper()
	s, err := d.InitialScene()
	if err != nil {
		t.Fatal(err)
	}
	return s.Terrain.Points
}

// 独立参考只用于已声明的平坦干陆输入；不调用生产setter、canBlight、随机或dirty助手。
// 显式先访问中心再按Y/X访问邻点，读取自有正文，因此能发现重排与静态资格错误。
func r8ReferencePaint(input []byte, w, h, cx, cy, size int, shape BrushShape, clear bool, target byte, dct [25]int32, seed uint32, buildable map[byte]bool) ([]byte, uint32, int) {
	out := bytes.Clone(input)
	draws := 0
	eligible := func(x, y int) bool {
		return buildable == nil || buildable[out[(y*w+x)*7+4]&15]
	}
	for x := cx - size + 1; x <= cx+size-1; x++ {
		for y := cy - size + 1; y <= cy+size-1; y++ {
			if x < 0 || y < 0 || x >= w || y >= h || shape == BrushCircle && math.Hypot(float64(x-cx), float64(y-cy)) > float64(max(1, size-1)) {
				continue
			}
			center := (y*w + x) * 7
			if (out[center+4]&32 != 0) != clear || !eligible(x, y) {
				continue
			}
			if clear {
				out[center+4] &= 223
				continue
			}
			out[center+4] = out[center+4]&208 | 32 | target&15
			for row := -2; row <= 2; row++ {
				for column := -2; column <= 2; column++ {
					nx, ny := x+column, y+row
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					index := (ny*w + nx) * 7
					if out[index+4]&32 != 0 || !eligible(nx, ny) {
						continue
					}
					seed = uint32((uint64(seed)*214013 + 2531011) % (uint64(1) << 32))
					draws++
					roll := int32((uint64(seed)/65536)%32768%99 + 1)
					if roll <= dct[(row+2)*5+column+2] {
						out[index+4] = out[index+4]&240 | target&15
					}
				}
			}
		}
	}
	return out, seed, draws
}

func TestR8BlightRulesFullPaletteAndDCT(t *testing.T) {
	wantDCT := [25]int32{20, 15, 10, 15, 20, 15, 5, 5, 5, 15, 10, 5, 100, 5, 10, 15, 5, 5, 5, 15, 20, 15, 10, 15, 20}
	if got := BuildBlightDCT(5, 10, 15, 5, 20); got != wantDCT {
		t.Fatal("真实25项布局不同", got)
	}
	for _, tc := range []struct {
		name          string
		count, choose int
		modify        func([]BlightGroundRule)
		wantByte      byte
	}{
		{"V11-index16", 17, 16, nil, 16},
		{"V12-first-tie", 17, 1, func(r []BlightGroundRule) { r[1].Priority, r[16].Priority = -2, -2 }, 1},
		{"V12-no-less-than1000", 17, -1, func(r []BlightGroundRule) {
			for i := range r {
				r[i].Priority = 1000 + int32(i%2)
			}
		}, 0},
		{"V12-missing-row", 17, 1, func(r []BlightGroundRule) { r[16].Present, r[16].Priority = false, -999 }, 1},
		{"V12-index255", 256, 255, nil, 255},
		{"V12-index256", 257, 256, nil, 0},
		{"重复ID仍按位置", 17, 16, func(r []BlightGroundRule) { r[16].ID = r[0].ID }, 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			terrain, rules, pathing := r8Input(7, 7, BuildBlightDCT(0, 0, 0, 0, 0))
			terrain.GroundIDs, rules.Blight.Ground, pathing.Ground = nil, nil, nil
			for n := 0; n < tc.count; n++ {
				var id [4]byte
				copy(id[:], fmt.Sprintf("T%03d", n))
				terrain.GroundIDs = append(terrain.GroundIDs, id)
				rules.Blight.Ground = append(rules.Blight.Ground, BlightGroundRule{id, true, 100})
			}
			if tc.choose >= 0 {
				rules.Blight.Ground[tc.choose].Priority = -3
			}
			if tc.modify != nil {
				tc.modify(rules.Blight.Ground)
			}
			seen := map[[4]byte]bool{}
			for n, row := range rules.Blight.Ground {
				terrain.GroundIDs[n] = row.ID
				if !seen[row.ID] {
					pathing.Ground = append(pathing.Ground, GroundPathingRule{row.ID, 1, 1, 1})
					seen[row.ID] = true
				}
			}
			for n := 0; n < 49; n++ {
				terrain.Points[n*7+4] = 2
			}
			p := r8Process(t, 1)
			d := r8OpenInput(t, terrain, rules, pathing, p, 0x40, "fullN")
			if d.blightGround != tc.wantByte || len(d.brushRules.Blight.Ground) != tc.count {
				t.Fatal("未保fullN/byte原语义", d.blightGround)
			}
			rules.Blight.Ground[0].Priority = math.MinInt32
			rules.Blight.DCT[0] = math.MaxInt32
			if d.brushRules.Blight.Ground[0].Priority == math.MinInt32 || d.brushRules.Blight.DCT[0] != 0 {
				t.Fatal("冷输入未深复制")
			}
			r8Begin(t, d, "set", 1, BrushSquare)
			r8Stamp(t, d, "set", 1, 3, 3, false)
			if d.pointValue(24)[4] != 32|tc.wantByte&15 || r8PeekRandom(t, p) != 292 {
				t.Fatal("low4转换或DCT0消费不同")
			}
			r8Stamp(t, d, "set", 2, 3, 3, true)
			if d.pointValue(24)[4] != tc.wantByte&15 || !reflect.DeepEqual(d.terrain.GroundIDs, terrain.GroundIDs) {
				t.Fatal("clear重写底纹或palette")
			}
		})
	}
	for _, bad := range []string{"length", "order", "center", "symmetry"} {
		t.Run("拒绝错配/"+bad, func(t *testing.T) {
			terrain, rules, _ := r8Input(7, 7, wantDCT)
			switch bad {
			case "length":
				rules.Blight.Ground = rules.Blight.Ground[:1]
			case "order":
				rules.Blight.Ground[1].ID = [4]byte{'B', 'A', 'D', '!'}
			case "center":
				rules.Blight.DCT[12] = 99
			case "symmetry":
				rules.Blight.DCT[24]++
			}
			if d, err := newFromMembers(terrain.Build(), nil, false, OpenOptions{BrushRules: rules}); d != nil || !errors.Is(err, ErrInvalidEdit) {
				t.Fatal("错配未失败关闭", err)
			}
		})
	}
}

func TestR8BlightIndependentSetClearReference(t *testing.T) {
	for _, tc := range []struct {
		name  string
		dct   [25]int32
		count int
	}{
		{"V01-synthetic", BuildBlightDCT(5, 10, 15, 5, 20), 2},
		{"V02-all100", BuildBlightDCT(100, 100, 100, 100, 100), 25},
		{"V03-all0", BuildBlightDCT(0, 0, 0, 0, 0), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, p := r8Fixture(t, 7, 7, tc.dct, 1)
			original := r8Points(t, d)
			want, state, draws := r8ReferencePaint(original, 7, 7, 3, 3, 1, BrushSquare, false, 1, tc.dct, 1, nil)
			// 字面矩阵再独立钉住稀疏命中，避免只用参考复制产品次序。
			literal := bytes.Clone(original)
			literal[24*7+4] = 33
			if tc.count == 2 {
				literal[(2*7+5)*7+4] = 1
			}
			if tc.count == 25 {
				for y := 1; y <= 5; y++ {
					for x := 1; x <= 5; x++ {
						if x != 3 || y != 3 {
							literal[(y*7+x)*7+4] = 1
						}
					}
				}
			}
			if !bytes.Equal(want, literal) || draws != 24 || state != 10044473 {
				t.Fatal("独立参考与事前字面向量不同")
			}
			r8Begin(t, d, "set", 1, BrushSquare)
			set := r8Stamp(t, d, "set", 1, 3, 3, false)
			endOK(t, d, "set", 1, false)
			if !bytes.Equal(r8Points(t, d), literal) || len(set.Change.Points) != tc.count || r8PeekRandom(t, p) != 292 {
				t.Fatal("完整7B或24抽不符")
			}
			for i, change := range set.Change.Points {
				if change.Before == change.After || i > 0 && change.Y*7+change.X <= set.Change.Points[i-1].Y*7+set.Change.Points[i-1].X {
					t.Fatal("净点未唯一稳定排序")
				}
			}
			r8Begin(t, d, "clear", 1, BrushSquare)
			clear := r8Stamp(t, d, "clear", 1, 3, 3, true)
			endOK(t, d, "clear", 1, false)
			literal[24*7+4] = 1
			if len(clear.Change.Points) != 1 || !bytes.Equal(r8Points(t, d), literal) || r8PeekRandom(t, p) != 292 {
				t.Fatal("V04清除重抽或不保邻点底纹")
			}
			for _, step := range []struct {
				redo bool
				want []byte
			}{{false, want}, {false, original}, {true, want}, {true, literal}} {
				var err error
				if step.redo {
					_, err = d.Redo(command(d, fmt.Sprintf("redo-%d", d.revision)))
				} else {
					_, err = d.Undo(command(d, fmt.Sprintf("undo-%d", d.revision)))
				}
				if err != nil || !bytes.Equal(r8Points(t, d), step.want) || r8PeekRandom(t, p) != 292 {
					t.Fatal("完整外层历史或随机相位不同", err)
				}
			}
		})
	}
	// V13仅(1,1)可抽，其余23邻点预置blight；阈值为完整signed int32。
	for _, tc := range []struct {
		seed      uint32
		threshold int32
		hit       bool
	}{
		{1, math.MinInt32, false}, {1, -1, false}, {1, 0, false}, {1, 1, false}, {1, 98, true}, {1, 99, true}, {1, math.MaxInt32, true},
		{49, 0, false}, {49, 1, true}, {79, 98, false}, {79, 99, true},
	} {
		t.Run(fmt.Sprintf("V13/%d/%d", tc.seed, tc.threshold), func(t *testing.T) {
			dct := BuildBlightDCT(tc.threshold, tc.threshold, tc.threshold, tc.threshold, tc.threshold)
			terrain, rules, pathing := r8Input(7, 7, dct)
			for y := 1; y <= 5; y++ {
				for x := 1; x <= 5; x++ {
					if x != 3 || y != 3 {
						terrain.Points[(y*7+x)*7+4] = 32
					}
				}
			}
			terrain.Points[8*7+4] = 0
			p := r8Process(t, tc.seed)
			d := r8OpenInput(t, terrain, rules, pathing, p, 0x40, "signed")
			want := bytes.Clone(terrain.Points)
			want[24*7+4] = 33
			if tc.hit {
				want[8*7+4] = 1
			}
			r8Begin(t, d, "set", 1, BrushSquare)
			r8Stamp(t, d, "set", 1, 3, 3, false)
			state := uint32((uint64(tc.seed)*214013 + 2531011) % (uint64(1) << 32))
			if !bytes.Equal(r8Points(t, d), want) || r8PeekRandom(t, p) != r8RawAfterState(state) {
				t.Fatal("signed阈值被裁值、短路抽样或资格顺序不同")
			}
		})
	}
}

func TestR8BlightOrderEligibilityAndBoundedPatch(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		size                        int
		shape                       BrushShape
		x, y, wantPoints, wantDraws int
		blocked, overlay            bool
	}{
		{"V05-edge", 1, BrushSquare, 0, 0, 9, 8, false, false},
		{"V06-filter", 1, BrushSquare, 3, 3, 23, 22, true, false},
		{"V07-overlap", 2, BrushSquare, 3, 3, 49, 180, false, false},
		{"circle", 2, BrushCircle, 3, 3, -1, -1, false, false},
		{"overlay资格", 2, BrushSquare, 3, 3, 25, 24, false, true},
		{"size8完整361点", 8, BrushSquare, 16, 16, 361, -1, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := 7
			if tc.size == 8 {
				w = 33
			}
			dct := BuildBlightDCT(100, 100, 100, 100, 100)
			terrain, rules, pathing := r8Input(w, w, dct)
			var eligibility map[byte]bool
			if tc.blocked {
				id := [4]byte{'T', '2', '2', '2'}
				terrain.GroundIDs = append(terrain.GroundIDs, id)
				rules.Blight.Ground = append(rules.Blight.Ground, BlightGroundRule{id, true, 9})
				pathing.Ground = append(pathing.Ground, GroundPathingRule{id, 0, 1, 1})
				terrain.Points[8*7+4], terrain.Points[9*7+4] = 32, 2
				eligibility = map[byte]bool{0: true, 1: true}
			}
			if tc.overlay {
				pathing.Ground[1].Buildable = 0
				eligibility = map[byte]bool{0: true}
			}
			p := r8Process(t, 1)
			d := r8OpenInput(t, terrain, rules, pathing, p, 0x40, "ordered")
			want, state, draws := r8ReferencePaint(terrain.Points, w, w, tc.x, tc.y, tc.size, tc.shape, false, 1, dct, 1, eligibility)
			r8Begin(t, d, "paint", uint8(tc.size), tc.shape)
			result := r8Stamp(t, d, "paint", 1, tc.x, tc.y, false)
			if !bytes.Equal(r8Points(t, d), want) || r8PeekRandom(t, p) != r8RawAfterState(state) || tc.wantPoints >= 0 && len(result.Change.Points) != tc.wantPoints || tc.wantDraws >= 0 && draws != tc.wantDraws || draws > 5400 {
				t.Fatalf("有序overlay/边界/独立消费不符：points=%d draws=%d", len(result.Change.Points), draws)
			}
			if tc.name == "V05-edge" && r8PeekRandom(t, p) != 26962 || tc.name == "V06-filter" && r8PeekRandom(t, p) != 3902 {
				t.Fatal("边界/资格字面相位不符")
			}
			for _, c := range result.Change.DirtyChunks {
				if c.Mask&DirtyGroundMaterial == 0 || c.Mask&DirtyPathing == 0 || c.Mask&(DirtyGeometry|DirtyCliff|DirtyWater) != 0 {
					t.Fatal("材料dirty分类错误")
				}
			}
			endOK(t, d, "paint", 1, false)
			if _, err := d.Undo(command(d, "undo")); err != nil || !bytes.Equal(r8Points(t, d), terrain.Points) {
				t.Fatal("有界完整历史缺点", err)
			}
		})
	}
}

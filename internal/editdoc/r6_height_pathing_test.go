package editdoc

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/doo"
)

func TestR6DryCliffRampHeightPathingHotReference(t *testing.T) {
	for _, shape := range []string{"cliff", "ramp"} {
		t.Run(shape, func(t *testing.T) {
			entries := []doo.Entry{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, X: -768, Y: -1792, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1}, {TypeID: [4]byte{'Z', 'P', 'f', 'x'}, Variation: 3, X: -640, Y: -1792, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1}}
			d, rules := r2Document(t, 9, 9, entries)
			for y := 0; y < 9; y++ {
				for x := 0; x < 9; x++ {
					p := d.point(y*9 + x)
					p[6] = byte(2 + x/3)
					if shape == "ramp" && (x+y)%4 != 0 {
						p[4] |= 16
					}
				}
			}
			rebaseFixturePoints(d)
			rules.Placements[0].Alive = r2Solid(1, 1, 1, 1, 1)
			second := rules.Placements[0]
			second.TypeID = [4]byte{'Z', 'P', 'f', 'x'}
			second.Kind = "destructible"
			second.Walkable = true
			rules.Placements = append(rules.Placements, second)
			r2Bind(t, d, rules)
			seed, e := d.InitialScene()
			if e != nil {
				t.Fatal(e)
			}
			ref := r2ReferenceTerrain{seed.Terrain, rules, d.brushRules.MaxHeight}
			want := make([]r2ReferenceCell, 32*32)
			baseline := make([]byte, len(want))
			for y := 0; y < 32; y++ {
				for x := 0; x < 32; x++ {
					i := y*32 + x
					want[i].layers[0] = ref.flags(x, y)
					if x == 7 && y == 7 {
						want[i].update(1, 0x37, true)
					}
					if x == 11 && y == 7 {
						want[i].update(1, 0x40, true)
						want[i].update(2, 0x37, true)
					}
					baseline[i] = want[i].disk(3)
				}
			}
			check := func(stage string) {
				t.Helper()
				now, e := d.InitialScene()
				if e != nil {
					t.Fatal(e)
				}
				r := r2ReferenceTerrain{now.Terrain, rules, d.brushRules.MaxHeight}
				for y := 0; y < 32; y++ {
					for x := 0; x < 32; x++ {
						i := y*32 + x
						c := d.pathing.cell(i)
						if r.flags(x, y) != want[i].layers[0] {
							t.Fatalf("%s dry selector3参考基线应不随raw变 cell%d", stage, i)
						}
						for layer := 0; layer < 4; layer++ {
							if byte(c.layers>>uint(layer*8)) != want[i].layers[layer] {
								t.Fatalf("%s layer%d cell%d", stage, layer, i)
							}
						}
						for a := 0; a < 2; a++ {
							for bit := 0; bit < 6; bit++ {
								if byte(c.counts[a]>>uint(bit*5))&31 != want[i].counts[a][bit] {
									t.Fatalf("%s count%d/%d cell%d", stage, a, bit, i)
								}
							}
						}
						if pathingDisk(c.layers, 3) != baseline[i] {
							t.Fatalf("%s selector3 cell%d", stage, i)
						}
					}
				}
			}
			check("cold")
			applyOK(t, d, "height", Edit{Height: []HeightEdit{{[4]int{3, 2, 5, 5}, 32}}})
			check("raw-low14")
			for _, tool := range []BrushTool{BrushRaise, BrushLower, BrushPlateau, BrushSmooth} {
				id := string(tool)
				beginOK(t, d, id, tool, 2)
				stampOK(t, d, id, 1, 4, 4)
				endOK(t, d, id, 1, false)
				check(id)
			}
			if _, e = d.Undo(command(d, "undo")); e != nil {
				t.Fatal(e)
			}
			check("undo")
			if _, e = d.Redo(command(d, "redo")); e != nil {
				t.Fatal(e)
			}
			check("redo")
			if !d.State().PathingTouched {
				t.Fatal("真实height未保物化义务")
			}
			dir := r2SavePaths(t, d)
			var writes map[string][]byte
			d.saver = func(_, target string, w map[string][]byte, c mpq.SaveChecks, _ mpq.Logf) error {
				if e := c.BeforePublish(); e != nil {
					return e
				}
				writes = map[string][]byte{}
				for n, b := range w {
					writes[n] = bytes.Clone(b)
				}
				*c.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(target)))
				return nil
			}
			if _, e = d.SaveAs(filepath.Join(dir, "dry-r6.w3x")); e != nil {
				t.Fatal(e)
			}
			// 原手工WPM为0x40且与派生基线不同；dry height不改派生，按格保存原样保留原字节。
			if bytes.Equal(baseline, bytes.Repeat([]byte{0x40}, 1024)) {
				t.Fatal("夹具没有区别原手工WPM")
			}
			if !bytes.Equal(writes["war3map.wpm"], r2WPM(32, 32, bytes.Repeat([]byte{0x40}, 1024))) {
				t.Fatal("派生未偏离基线却改写原WPM字节")
			}
			// 抬高区内的flags2对象按R95随地面写DOO的Z。
			for n := range writes {
				if n != "war3map.wpm" && n != "war3map.w3e" && n != doo.FileName {
					t.Fatal("意外保存写集", n)
				}
			}
		})
	}
}

package editdoc

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/doo"
)

// 冷全图寻路按行带并行与整图串行逐格相同（高度、层、坡、水位按格变化，带界跨核memo）。
func TestPathingColdParallelMatchesSerial(t *testing.T) {
	// 无Native根：冷核直接读作者点页。高度、水位、层、坡、水标按格变化。
	terrain, brush, rules := r8Input(33, 33, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.GroundIDs = [][4]byte{{'L', 'd', 'r', 't'}, {'L', 'g', 'r', 's'}}
	for i := 0; i < 33*33; i++ {
		p := terrain.Points[i*7:][:7]
		binary.LittleEndian.PutUint16(p, uint16(7936+(i*37)%600))
		binary.LittleEndian.PutUint16(p[2:], uint16(8000+(i*53)%400))
		p[4] = byte(i%2) | byte(0x40*(i%3/2))
		if i%11 == 0 {
			p[4] |= 0x10
		}
		p[6] = byte(2 + i%5/3)
	}
	brush.Blight.Ground = []BlightGroundRule{{ID: terrain.GroundIDs[0], Present: true, Priority: 2}, {ID: terrain.GroundIDs[1], Present: true, Priority: 3}}
	rules.Ground = []GroundPathingRule{{ID: terrain.GroundIDs[0], Buildable: 1, Walkable: 1, Flyable: 1}, {ID: terrain.GroundIDs[1], Walkable: 1, Flyable: 1}}
	rules.Water = WaterPathingRule{Present: true, DeepLevelPathing: 64}
	tail, e := doo.BuildSpecial(nil)
	if e != nil {
		t.Fatal(e)
	}
	body, e := (&doo.File{Version: 8, SubVersion: 11, Special: tail}).Build()
	if e != nil {
		t.Fatal(e)
	}
	d, e := newFromMembers(terrain.Build(), body, true, OpenOptions{DocumentID: "cold-pathing", BrushRules: brush, Random: r8Process(t, 1), TerrainPolicy: func(TerrainIntent) error { return nil }, PlacementPolicy: func(PlacementIntent) error { return nil }})
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": r2WPM(32*4, 32*4, bytes.Repeat([]byte{17}, 32*32*16))}}
	rules.DocID, rules.Revision = d.id, d.revision
	r2Bind(t, d, rules)
	cold := func(parallel bool) [][]pathingCell {
		s := *d.pathing
		s.pages = nil
		for i := 0; i < s.width*s.height; i += pathingPageCells {
			s.pages = append(s.pages, make([]pathingCell, min(pathingPageCells, s.width*s.height-i)))
		}
		p := newPathingPlan(&s)
		p.cold = true
		view := pointPlan{d: d}
		var err error
		if parallel {
			err = p.rebuildAllTerrainCold(&view)
		} else {
			// 串行参考沿用不缓存实际点的核，独立检验冷行带复用。
			k := newTerrainPathingKernelPalette(&view, p.source, p.palette)
			for y := 0; y < s.height; y++ {
				for x := 0; x < s.width; x++ {
					if e := p.replaceLayer(y*s.width+x, 0, k.flags(x, y)); e != nil {
						t.Fatal(e)
					}
				}
			}
			err = view.err
		}
		if err != nil {
			t.Fatal(err)
		}
		return s.pages
	}
	serial, parallel := cold(false), cold(true)
	if !reflect.DeepEqual(serial, parallel) {
		t.Fatal("行带并行与串行结果不同")
	}
	varied := map[uint32]bool{}
	for _, page := range serial {
		for _, c := range page {
			varied[c.layers&0xff] = true
		}
	}
	if len(varied) < 3 {
		t.Fatal("夹具flags没有变化，不能检验带界", len(varied))
	}
}

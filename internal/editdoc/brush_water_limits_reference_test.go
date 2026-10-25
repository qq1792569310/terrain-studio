package editdoc

import (
	"encoding/binary"
	"reflect"
	"testing"
)

func TestR13WaterLimitsAllHeightToolsIndependentReference(t *testing.T) {
	t.Run("干域冲突上下限仍走原135分支", func(t *testing.T) {
		for _, enabled := range []bool{false, true} {
			d := brushFixture(t, 9, 9, 0)
			d.brushRules.EnforceWaterLimits = enabled
			for i := 0; i < 81; i++ {
				value := uint16(8192 + 256)
				if i%2 == 0 {
					value = 8192 - 256
				}
				binary.LittleEndian.PutUint16(d.point(i), value)
				d.point(i)[4] = 0
			}
			rebaseFixturePoints(d)
			seed, _ := d.InitialScene()
			begin := beginOK(t, d, "dry-conflict", BrushPlateau, 1)
			request := BrushStamp{StrokeID: "dry-conflict", Sequence: 1, World: pointWorld(d, 4, 4)}
			want := referenceHeightStamp(seed.Terrain, *d.brushRules, begin, request, rawHeight(d.pointValue(40)))
			got, err := d.StampBrush(command(d, "dry-conflict-stamp"), request)
			if err != nil || !reflect.DeepEqual(got.Change.Points, want) {
				t.Fatal("无任何WaterFlag时冲突界被直接swap", enabled, err)
			}
		}
	})
	for _, tool := range []BrushTool{BrushRaise, BrushLower, BrushPlateau, BrushSmooth, BrushNoise} {
		for _, enabled := range []bool{false, true} {
			for _, corner := range [][2]int{{4, 4}, {0, 0}, {8, 8}} {
				for _, slope := range []float32{85, 10} {
					d, process := r12NoiseFixture(t, 9, 9, 1, slope)
					d.brushRules.EnforceWaterLimits = enabled
					for i := 0; i < 81; i++ {
						p := d.point(i)
						binary.LittleEndian.PutUint16(p[:], 0xc000|uint16(8192-500+(i*17)%80))
						binary.LittleEndian.PutUint16(p[2:4], uint16(9000+i))
						p[4] = 0xa0
						p[5] = 0x71
						p[6] = byte(0xb2)
						if i%13 == 0 {
							p[4] |= 64
						}
					}
					rebaseFixturePoints(d)
					before, _ := d.InitialScene()
					begin := BrushBegin{StrokeID: "limits", Tool: tool, Size: 2, Shape: BrushSquare, RulesID: d.brushRules.ID}
					if _, err := d.BeginBrush(command(d, "limits-begin"), begin); err != nil {
						t.Fatal(err)
					}
					req := BrushStamp{StrokeID: "limits", Sequence: 1, World: pointWorld(d, corner[0], corner[1])}
					anchor := rawHeight(d.pointValue(corner[1]*9 + corner[0]))
					want := []TerrainPointChange{}
					if tool == BrushNoise {
						want, _, _ = r12NoiseReference(before.Terrain, *d.brushRules, begin, req, 1)
					} else {
						want = referenceHeightStamp(before.Terrain, *d.brushRules, begin, req, anchor)
					}
					got, err := d.StampBrush(command(d, "limits-stamp"), req)
					if err != nil || !reflect.DeepEqual(got.Change.Points, want) {
						t.Fatal("135/所有高度工具/边界/独立完整松弛不符", tool, enabled, corner, slope, err)
					}
					for _, change := range got.Change.Points {
						if change.Before[1]&0xc0 != change.After[1]&0xc0 || string(change.Before[2:]) != string(change.After[2:]) {
							t.Fatal("水约束改写了水字/WaterFlag/其它5B", change)
						}
					}
					if tool != BrushNoise && r8PeekRandom(t, process) != 41 {
						t.Fatal("确定性水约束消耗共享随机")
					}
				}
			}
		}
	}
}

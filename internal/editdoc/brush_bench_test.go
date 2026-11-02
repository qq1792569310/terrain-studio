package editdoc

import (
	"encoding/binary"
	"fmt"
	"testing"
)

// 每op包含完整连续事务、三次事件、结束与一次Undo；不把只算数学称作编辑成本。
func BenchmarkKKWEContinuousHeight(b *testing.B) {
	for _, tool := range []BrushTool{BrushRaise, BrushLower, BrushPlateau, BrushSmooth} {
		b.Run(string(tool), func(b *testing.B) {
			d := brushFixture(b, 129, 129, 50)
			for i := 0; i < 129*129; i++ {
				binary.LittleEndian.PutUint16(d.point(i), 0xc000|uint16(8192+(i*17)%133))
			}
			rebaseFixturePoints(d)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				id := fmt.Sprintf("b%d", i)
				beginOK(b, d, id, tool, 3)
				stampOK(b, d, id, 1, 64, 64)
				stampOK(b, d, id, 2, 65, 64)
				stampOK(b, d, id, 3, 66, 64)
				endOK(b, d, id, 3, false)
				if _, err := d.Undo(command(d, id+"-undo")); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// 复用公开Compile/Bind的真实拓扑目录；每op含局部抬崖、结束及Undo，冷建不计时。
func BenchmarkTopologyCliffEditUndo(b *testing.B) {
	d := r10Fixture(b, 17, 17, 8192, false)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		id := fmt.Sprintf("topology-%d", i)
		r10Begin(b, d, id, CliffRaiseOne, 1)
		change := r10Stamp(b, d, id, 1, 8, 8).Change
		if change.Terrain == nil || len(change.Points) == 0 {
			b.Fatal("局部抬崖未经过实际拓扑作者")
		}
		if _, err := d.EndBrush(command(d, id+"-end"), BrushEnd{StrokeID: id, LastSequence: 1}); err != nil {
			b.Fatal(err)
		}
		if _, err := d.Undo(command(d, id+"-undo")); err != nil {
			b.Fatal(err)
		}
	}
}

package editdoc

import (
	"fmt"
	"strconv"
	"testing"
)

// 每次操作包括真实局部事务与一次撤销；不把冷载或完整序列化混入热路。
func BenchmarkResidentEdit(b *testing.B) {
	for _, count := range []int{320, 30000} {
		b.Run(fmt.Sprintf("Height/%d", count), func(b *testing.B) {
			d := fixtureDocument(b, 257, 257, count, OpenOptions{})
			b.ReportAllocs()
			b.ResetTimer()
			for index := 0; index < b.N; index++ {
				if _, err := d.Apply(command(d, "a"+strconv.Itoa(index)), Edit{Height: []HeightEdit{{[4]int{128, 128, 128, 128}, 1}}}); err != nil {
					b.Fatal(err)
				}
				if _, err := d.Undo(command(d, "u"+strconv.Itoa(index))); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(fmt.Sprintf("Placement/%d", count), func(b *testing.B) {
			d := fixtureDocument(b, 9, 9, count, OpenOptions{})
			b.ReportAllocs()
			b.ResetTimer()
			for index := 0; index < b.N; index++ {
				if _, err := d.Apply(command(d, "a"+strconv.Itoa(index)), Edit{Add: []PlacementSpec{simplePlacement(8, 9)}}); err != nil {
					b.Fatal(err)
				}
				if _, err := d.Undo(command(d, "u"+strconv.Itoa(index))); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

package w3i

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"
)

// 玩家记录紧跟环境段，RoC v18与TFT v25同布局；名称变长、盟友位在坐标之后。
func TestStartLocationsReadPlayerRecords(t *testing.T) {
	for _, version := range []int32{18, 25} {
		data, _ := boundsFixture(version)
		var out bytes.Buffer
		write := func(v any) { _ = binary.Write(&out, binary.LittleEndian, v) }
		out.Write(data[:len(data)-4])
		write(int32(2))
		for _, p := range []Start{{3, 1280, -6848}, {7, -576.5, 6272}} {
			write([4]int32{p.Player, 1, 2, 0})
			out.WriteString("TRIGSTR_00\x00")
			write([2]float32{p.X, p.Y})
			write([2]uint32{0xffffffff, 0})
		}
		out.WriteString("forces")
		starts, err := StartLocations(out.Bytes())
		if err != nil || !slices.Equal(starts, []Start{{3, 1280, -6848}, {7, -576.5, 6272}}) {
			t.Fatalf("v%d 起点读取错误：%v %v", version, starts, err)
		}
	}
}

// 只改目标记录的起点8字节；读回为新坐标，其余记录与字节不变。
func TestPatchStartLocationRewritesOneRecord(t *testing.T) {
	data, _ := boundsFixture(25)
	var out bytes.Buffer
	write := func(v any) { _ = binary.Write(&out, binary.LittleEndian, v) }
	out.Write(data[:len(data)-4])
	write(int32(2))
	for _, p := range []Start{{0, 1280, -6848}, {3, -576.5, 6272}} {
		write([4]int32{p.Player, 1, 2, 0})
		out.WriteString("TRIGSTR_00\x00")
		write([2]float32{p.X, p.Y})
		write([2]uint32{0xffffffff, 0})
	}
	out.WriteString("forces")
	before := out.Bytes()
	after, err := PatchStartLocation(before, 1, 100, -200)
	if err != nil {
		t.Fatal(err)
	}
	starts, err := StartLocations(after)
	if err != nil || !slices.Equal(starts, []Start{{0, 1280, -6848}, {3, 100, -200}}) || len(after) != len(before) {
		t.Fatalf("起点改写读回错误：%v %v", starts, err)
	}
	diff := 0
	for n := range before {
		if before[n] != after[n] {
			diff++
		}
	}
	if diff == 0 || diff > 8 {
		t.Fatalf("起点改写动了%d字节", diff)
	}
}

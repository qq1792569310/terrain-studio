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

package w3r

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// buildRegions按HiveWE布局写最小区域表，只供本测试使用。
func buildRegions(version uint32, regions []Region) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, [2]uint32{version, uint32(len(regions))})
	for _, g := range regions {
		_ = binary.Write(&b, binary.LittleEndian, g.Rect)
		b.WriteString(g.Name)
		b.WriteByte(0)
		_ = binary.Write(&b, binary.LittleEndian, g.CreationNumber)
		b.Write(g.WeatherID[:])
		b.WriteString("ambient")
		b.WriteByte(0)
		b.Write([]byte{1, 2, 3, 0xff})
		if version == 7 {
			b.Write(make([]byte, 8))
		}
	}
	return b.Bytes()
}

func TestR85dRegions(t *testing.T) {
	want := []Region{
		{Rect: [4]float32{-1000, -1000, 1000, 1000}, Name: "雨区", CreationNumber: 0, WeatherID: [4]byte{'R', 'A', 'h', 'r'}},
		{Rect: [4]float32{0, 0, 128, 128}, Name: "Region 001", CreationNumber: 1},
	}
	for _, version := range []uint32{5, 7} {
		got, err := Parse(buildRegions(version, want))
		if err != nil || len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
			t.Fatal("区域表读错", version, err, got)
		}
	}
	body := buildRegions(7, want)
	for _, bad := range [][]byte{body[:len(body)-3], append([]byte{6, 0, 0, 0}, body[4:]...), {5, 0, 0, 0, 0xff, 0xff, 0, 0}} {
		if _, err := Parse(bad); err == nil {
			t.Fatal("截断／版本／区域数越界未报错")
		}
	}
}

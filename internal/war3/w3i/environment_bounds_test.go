package w3i

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func boundsFixture(version int32) ([]byte, int) {
	var out bytes.Buffer
	write := func(v any) { _ = binary.Write(&out, binary.LittleEndian, v) }
	write(version)
	write([2]int32{17, 52240})
	out.Write([]byte("name\x00author\x00description\x00players\x00"))
	for _, value := range [8]uint32{0xc5300001, 0xc5200002, 0x45300003, 0x45200004, 0xc5300005, 0x45200006, 0x45300007, 0xc5200008} {
		write(value)
	}
	write([4]int32{3, 5, 7, 11})
	write([2]int32{448, 416})
	write(uint32(0x410))
	out.WriteByte('Y')
	write(int32(-1))
	if version == 25 {
		out.WriteByte(0)
	}
	out.Write([]byte("load text\x00load title\x00load sub\x00"))
	write(int32(0))
	if version == 25 {
		out.WriteByte(0)
	}
	out.Write([]byte("prologue\x00title\x00sub\x00"))
	weather := -1
	if version == 25 {
		write(int32(0))
		write([3]float32{100, 3000, .25})
		out.Write([]byte{4, 3, 2, 1})
		weather = out.Len()
		out.WriteString("RAhr")
		out.WriteByte(0)
		out.WriteByte('L')
		out.Write([]byte{7, 8, 9, 255})
	}
	out.Write([]byte{0xde, 0xad, 0xbe, 0xef})
	return out.Bytes(), weather
}

func TestR2W3IBoundsRetainRawFieldOrderAndPatchIsolation(t *testing.T) {
	for _, version := range []int32{18, 25} {
		data, weather := boundsFixture(version)
		env, err := ParseEnvironment(data)
		if err != nil {
			t.Fatal(err)
		}
		want := [8]uint32{0xc5300001, 0xc5200002, 0x45300003, 0x45200004, 0xc5300005, 0x45200006, 0x45300007, 0xc5200008}
		for n, bits := range want {
			if math.Float32bits(env.CameraBounds[n/2][n%2]) != bits {
				t.Fatal("原相机八值被重排、归一或转换")
			}
		}
		if env.CameraBoundsComplements != [4]int32{3, 5, 7, 11} || env.PlayableSize != [2]int32{448, 416} || env.Flags != 0x410 || env.Tileset != 'Y' {
			t.Fatal("补边/尺寸改变了后续原布局")
		}
		if version == 25 {
			changed, err := PatchWeatherID(data, [4]byte{'S', 'N', 'h', 's'})
			if err != nil {
				t.Fatal(err)
			}
			for n := range data {
				if n < weather || n >= weather+4 {
					if data[n] != changed[n] {
						t.Fatal("天气写入改变边界或未知尾部")
					}
				}
			}
		}
	}
}

func TestR2W3IBoundsTruncationDoesNotPublishPartialEnvironment(t *testing.T) {
	data, _ := boundsFixture(25)
	// 逐字节截断覆盖边界、补边、尺寸及其后的必要前缀。
	for length := 12; length < len(data)-4; length++ {
		if env, err := ParseEnvironment(data[:length]); err == nil || env != nil {
			t.Fatalf("截断长度%d仍发布半套边界", length)
		}
	}
}

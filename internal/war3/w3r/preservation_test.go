package w3r

import (
	"bytes"
	"encoding/hex"
	"math"
	"testing"
)

func TestRegionFilePreservation(t *testing.T) {
	// 独立冻结盘字节：含原始字符串、信号NaN、负零、重复负创建号和不同透明通道。
	const first = "000080c3000000804523817f0000807f" +
		"e58cbae59f9fff00feffffff52416872616d628000123456ab"
	const second = "0000803f000000400000404000008040" +
		"00feffffff00000000000000ffff"
	const tail = "deadbeef0001"
	for _, tc := range []struct {
		name    string
		version uint32
		body    string
		last    string
	}{
		{"版本5", 5, "0500000002000000" + first + second + tail, second},
		{"版本7", 7, "0700000002000000" + first + "78563412f0debc9a" + second + "ffffffff01000000" + tail, second + "ffffffff01000000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := hex.DecodeString(tc.body)
			if err != nil {
				t.Fatal(err)
			}
			f, err := ParseFile(body)
			if err != nil {
				t.Fatal(err)
			}
			if f.Version != tc.version || len(f.Regions) != 2 || !bytes.Equal(f.Tail, []byte{0xde, 0xad, 0xbe, 0xef, 0, 1}) {
				t.Fatalf("版本、区域数或尾部未保全：%+v", f)
			}
			g := f.Regions[0]
			for i, want := range [4]uint32{0xc3800000, 0x80000000, 0x7f812345, 0x7f800000} {
				if got := math.Float32bits(g.Rect[i]); got != want {
					t.Fatalf("坐标%d浮点位=%08x，期望%08x", i, got, want)
				}
			}
			if g.Name != "区域\xff" || g.CreationNumber != -2 || g.WeatherID != [4]byte{'R', 'A', 'h', 'r'} || g.AmbientSound != "amb\x80" || g.ColorBGRA != [4]byte{0x12, 0x34, 0x56, 0xab} {
				t.Fatalf("区域字段未按盘字节读取：%+v", g)
			}
			wantLast := Region{Rect: [4]float32{1, 2, 3, 4}, CreationNumber: -2, ColorBGRA: [4]byte{0, 0, 255, 255}}
			if tc.version == 7 {
				if g.BlockCamera != 0x12345678 || g.MinimapColor != 0x9abcdef0 {
					t.Fatalf("版本7额外字段未保全：%+v", g)
				}
				wantLast.BlockCamera, wantLast.MinimapColor = 0xffffffff, 1
			} else if g.BlockCamera != 0 || g.MinimapColor != 0 {
				t.Fatal("版本5出现额外字段")
			}
			if f.Regions[1] != wantLast {
				t.Fatalf("第二条区域未保全：%+v", f.Regions[1])
			}
			built, err := f.Build()
			if err != nil || !bytes.Equal(built, body) {
				t.Fatalf("原字节往返不一致：%v\n%x\n%x", err, body, built)
			}

			// 删除首条后，计数、行序、版本与未改记录仍由冻结字节独立约束。
			f.Regions = f.Regions[1:]
			want, err := hex.DecodeString(tc.body[:8] + "01000000" + tc.last + tail)
			if err != nil {
				t.Fatal(err)
			}
			built, err = f.Build()
			if err != nil || !bytes.Equal(built, want) {
				t.Fatalf("删除后条目或计数错误：%v\n%x\n%x", err, want, built)
			}

			// 未知尾不纳入结构边界；此前每个截断都必须报错。
			for end := 0; end < len(body)-len(f.Tail); end++ {
				if _, err := ParseFile(body[:end]); err == nil {
					t.Fatalf("正文在%d截断未报错", end)
				}
			}
		})
	}

	t.Run("格式边界", func(t *testing.T) {
		for _, body := range [][]byte{
			{6, 0, 0, 0, 0, 0, 0, 0},
			{5, 0, 0, 0, 255, 255, 255, 255},
		} {
			if _, err := ParseFile(body); err == nil {
				t.Fatal("不支持版本或越界计数未报错")
			}
		}
		for _, f := range []*File{
			nil,
			{Version: 6},
			{Version: 5, Regions: []Region{{Name: "含\x00零"}}},
			{Version: 7, Regions: []Region{{AmbientSound: "含\x00零"}}},
		} {
			if _, err := f.Build(); err == nil {
				t.Fatal("不可编码文件未报错")
			}
		}
		body, err := (&File{Version: 5}).Build()
		if err != nil || !bytes.Equal(body, []byte{5, 0, 0, 0, 0, 0, 0, 0}) {
			t.Fatalf("空区域表编码错误：%v %x", err, body)
		}
	})
}

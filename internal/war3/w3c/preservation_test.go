package w3c

import (
	"bytes"
	"encoding/hex"
	"math"
	"testing"
)

func TestMapCameraFilePreservation(t *testing.T) {
	// 独立冻结经典十浮点布局，名字含非UTF-8字节，尾部不参与记录解释。
	const first = "000080c3000000804523817f0000803f0000004000004040000080bf00008c420000807f01000000" +
		"e9959ce5a4b4ff00"
	const second = "0000803f0000004000004040000080400000a0400000c0400000e04000000041000010410000204100"
	const tail = "00deadbeef80"
	body, err := hex.DecodeString("0000000002000000" + first + second + tail)
	if err != nil {
		t.Fatal(err)
	}
	f, err := Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	if f.Version != 0 || len(f.Cameras) != 2 || !bytes.Equal(f.Tail, []byte{0, 0xde, 0xad, 0xbe, 0xef, 0x80}) {
		t.Fatalf("版本、镜头数或尾部未保全：%+v", f)
	}
	c := f.Cameras[0]
	values := [10]float32{c.Target[0], c.Target[1], c.ZOffset, c.Rotation, c.AngleOfAttack, c.Distance, c.Roll, c.FOV, c.FarZ, c.NearZ}
	for i, want := range [10]uint32{0xc3800000, 0x80000000, 0x7f812345, 0x3f800000, 0x40000000, 0x40400000, 0xbf800000, 0x428c0000, 0x7f800000, 1} {
		if got := math.Float32bits(values[i]); got != want {
			t.Fatalf("字段%d浮点位=%08x，期望%08x", i, got, want)
		}
	}
	if c.Name != "镜头\xff" {
		t.Fatalf("名字原字节未保全：%x", c.Name)
	}
	wantLast := Camera{Target: [2]float32{1, 2}, ZOffset: 3, Rotation: 4, AngleOfAttack: 5, Distance: 6, Roll: 7, FOV: 8, FarZ: 9, NearZ: 10}
	if f.Cameras[1] != wantLast {
		t.Fatalf("第二条镜头字段顺序错误：%+v", f.Cameras[1])
	}
	built, err := f.Build()
	if err != nil || !bytes.Equal(built, body) {
		t.Fatalf("原字节往返不一致：%v\n%x\n%x", err, body, built)
	}

	f.Cameras = f.Cameras[1:]
	want, err := hex.DecodeString("0000000001000000" + second + tail)
	if err != nil {
		t.Fatal(err)
	}
	built, err = f.Build()
	if err != nil || !bytes.Equal(built, want) {
		t.Fatalf("删除后条目或计数错误：%v\n%x\n%x", err, want, built)
	}

	for end := 0; end < len(body)-len(f.Tail); end++ {
		if _, err := Parse(body[:end]); err == nil {
			t.Fatalf("正文在%d截断未报错", end)
		}
	}
	t.Run("格式边界", func(t *testing.T) {
		for _, body := range [][]byte{
			{3, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 255, 255, 255, 255},
		} {
			if _, err := Parse(body); err == nil {
				t.Fatal("不支持版本或越界计数未报错")
			}
		}
		for _, f := range []*File{
			nil,
			{Version: 3},
			{Cameras: []Camera{{Name: "含\x00零"}}},
		} {
			if _, err := f.Build(); err == nil {
				t.Fatal("不可编码文件未报错")
			}
		}
		body, err := (&File{}).Build()
		if err != nil || !bytes.Equal(body, make([]byte, 8)) {
			t.Fatalf("空镜头表编码错误：%v %x", err, body)
		}
	})
}

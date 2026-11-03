package units

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"reflect"
	"testing"
)

func TestParseClassicPlacements(t *testing.T) {
	// wire及偏移在R75 A计划实施前冻结，未调用产品writer生成；expected独立手写。
	data, err := os.ReadFile("testdata/classic-8-11.doo")
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 524 {
		t.Fatalf("独立wire长度=%d，期望524", len(data))
	}
	expected := &File{Version: 8, SubVersion: 11, Placements: []Placement{
		{Ordinal: 0, TypeID: [4]byte{'h', 'f', 'o', 'o'}, Variation: 3, X: 128, Y: -256, Z: 37.5, Rotation: 0.5, Scale: [3]float32{1, 2, 0.5}, Flags: 2, Owner: 1, HitPoints: 75, CustomColor: 4, CreationNumber: -7, RandomMode: -1},
		{Ordinal: 1, TypeID: [4]byte{'r', 'a', 't', 'f'}, Variation: 0, X: -384, Y: 64, Z: -3.25, Rotation: -0.25, Scale: [3]float32{0.75, 0.5, 1.25}, Flags: 1, Owner: 15, HitPoints: -1, CustomColor: -1, CreationNumber: -7, RandomMode: 0},
		{Ordinal: 2, TypeID: [4]byte{'b', 'D', 'N', 'R'}, Variation: 5, X: 768, Y: -512, Z: 99.5, Rotation: 1, Scale: [3]float32{1.25, 1, 0.75}, Flags: 128, Owner: 12, HitPoints: 0, CustomColor: 7, CreationNumber: 0, RandomMode: 1},
		{Ordinal: 3, TypeID: [4]byte{'u', 'D', 'N', 'R'}, Variation: 2, X: 0, Y: 1024, Z: 12.25, Rotation: 3, Scale: [3]float32{2, 0.5, 1}, Flags: 255, Owner: 0, HitPoints: -1, CustomColor: 2, CreationNumber: 42, RandomMode: 2},
	}}
	original := bytes.Clone(data)
	file, err := Parse(data)
	if err != nil || !reflect.DeepEqual(file, expected) || !bytes.Equal(data, original) {
		t.Fatalf("经典目录字段／原序／嵌套跳过异常：got=%+v err=%v", file, err)
	}
	clear(data)
	if !reflect.DeepEqual(file, expected) {
		t.Fatal("已解析值借用了调用方缓冲")
	}
	empty := []byte{'W', '3', 'd', 'o', 8, 0, 0, 0, 11, 0, 0, 0, 0, 0, 0, 0}
	zero, err := Parse(empty)
	if err != nil || !reflect.DeepEqual(zero, &File{Version: 8, SubVersion: 11}) {
		t.Fatalf("合法空目录异常：%+v %v", zero, err)
	}
	t.Run("独立ROC四记录", func(t *testing.T) {
		data, err := os.ReadFile("testdata/classic-7-9.doo")
		if err != nil {
			t.Fatal(err)
		}
		if len(data) != 452 {
			t.Fatalf("独立ROC wire长度=%d，期望452", len(data))
		}
		// R92b A事前字段方案：131/95/99/111B，未从TFT删字节或由Parse结果生成。
		expected := &File{Version: 7, SubVersion: 9, Placements: []Placement{
			{Ordinal: 0, TypeID: [4]byte{'h', 'f', 'o', 'o'}, Variation: 3, X: 128, Y: -256, Z: 37.5, Rotation: .5, Scale: [3]float32{1, 2, .5}, Flags: 2, Owner: 1, HitPoints: 75, CustomColor: 4, CreationNumber: -7, RandomMode: -1},
			{Ordinal: 1, TypeID: [4]byte{'r', 'a', 't', 'f'}, X: -384, Y: 64, Z: -3.25, Rotation: -.25, Scale: [3]float32{.75, .5, 1.25}, Flags: 1, Owner: 15, HitPoints: -1, CustomColor: -1, CreationNumber: -7, RandomMode: 0},
			{Ordinal: 2, TypeID: [4]byte{'b', 'D', 'N', 'R'}, Variation: 5, X: 768, Y: -512, Z: 99.5, Rotation: 1, Scale: [3]float32{1.25, 1, .75}, Flags: 128, Owner: 12, HitPoints: 0, CustomColor: 7, RandomMode: 1},
			{Ordinal: 3, TypeID: [4]byte{'u', 'D', 'N', 'R'}, Variation: 2, X: 0, Y: 1024, Z: 12.25, Rotation: 3, Scale: [3]float32{2, .5, 1}, Flags: 255, Owner: 0, HitPoints: -1, CustomColor: 2, CreationNumber: 42, RandomMode: 2},
		}}
		original := bytes.Clone(data)
		file, err := Parse(data)
		if err != nil || !reflect.DeepEqual(file, expected) || !bytes.Equal(data, original) {
			t.Fatalf("ROC条件段／原序或作者值异常：got=%+v err=%v", file, err)
		}
		clear(data)
		if !reflect.DeepEqual(file, expected) {
			t.Fatal("ROC值目录借用了调用方字节")
		}
	})
	t.Run("ROC单条最短91字节", func(t *testing.T) {
		// 独立16B头＋91B记录，不能用四条较大记录掩盖仍按107B除的count门。
		data := []byte{
			'W', '3', 'd', 'o', 7, 0, 0, 0, 9, 0, 0, 0, 1, 0, 0, 0,
			'h', 'f', 'o', 'o', 0, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
			0, 0, 0x80, 0x3f, 0, 0, 0x80, 0x3f, 0, 0, 0x80, 0x3f,
			2, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 0,
			0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0,
		}
		if len(data) != 107 {
			t.Fatal("最短夹具不是单91B记录", len(data))
		}
		expected := &File{Version: 7, SubVersion: 9, Placements: []Placement{{TypeID: [4]byte{'h', 'f', 'o', 'o'}, Scale: [3]float32{1, 1, 1}, Flags: 2, HitPoints: -1, CustomColor: -1, RandomMode: -1}}}
		file, err := Parse(data)
		if err != nil || !reflect.DeepEqual(file, expected) {
			t.Fatalf("合法单91B条目未通过原计数／扫描链：%+v %v", file, err)
		}
	})
}

func TestParseRejectsMalformedClassic(t *testing.T) {
	data, err := os.ReadFile("testdata/classic-8-11.doo")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		mutate func([]byte) []byte
	}{
		{"头不足", func(b []byte) []byte { return b[:15] }},
		{"魔数", func(b []byte) []byte { b[0] = 'X'; return b }},
		{"版本", func(b []byte) []byte { binary.LittleEndian.PutUint32(b[8:], 12); return b }},
		{"条目数量", func(b []byte) []byte { binary.LittleEndian.PutUint32(b[12:], math.MaxInt32); return b }},
		{"负掉落组", func(b []byte) []byte { binary.LittleEndian.PutUint32(b[71:], math.MaxUint32); return b }},
		{"库存数量", func(b []byte) []byte { binary.LittleEndian.PutUint32(b[119:], math.MaxInt32); return b }},
		{"未知随机模式", func(b []byte) []byte { binary.LittleEndian.PutUint32(b[155:], 3); return b }},
		{"尾不足", func(b []byte) []byte { return b[:len(b)-1] }},
		{"多余文件尾", func(b []byte) []byte { return append(b, 0) }},
		{"非有限坐标", func(b []byte) []byte { binary.LittleEndian.PutUint32(b[24:], 0x7fc00000); return b }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			file, err := Parse(tc.mutate(bytes.Clone(data)))
			if err == nil || file != nil {
				t.Fatalf("坏输入发布了目录：%+v %v", file, err)
			}
		})
	}
	roc, err := os.ReadFile("testdata/classic-7-9.doo")
	if err != nil {
		t.Fatal(err)
	}
	crossPair := bytes.Clone(roc)
	binary.LittleEndian.PutUint32(crossPair[8:], 11)
	for _, tc := range []struct {
		name string
		data []byte
	}{{"ROC短尾", roc[:len(roc)-1]}, {"交叉pair7与11", crossPair}} {
		t.Run(tc.name, func(t *testing.T) {
			file, err := Parse(tc.data)
			if err == nil || file != nil {
				t.Fatalf("坏ROC布局发布了目录：%+v %v", file, err)
			}
		})
	}
}

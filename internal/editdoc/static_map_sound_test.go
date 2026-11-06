package editdoc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/w3r"
)

// 按w3s版本1盘序手写：三个C串加17个4字节字段。
func staticTestSounds(names ...string) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, [2]uint32{1, uint32(len(names))})
	for _, name := range names {
		b.WriteString(name + "\x00sound.wav\x00\x00")
		b.Write(make([]byte, 17*4))
	}
	return b.Bytes()
}

func TestRegionAmbientSoundFromW3S(t *testing.T) {
	old := w3r.Region{Rect: [4]float32{-64, -32, 64, 32}, Name: "旧区域", CreationNumber: 3, AmbientSound: "未定义旧音"}
	raw, err := (&w3r.File{Version: 5, Regions: []w3r.Region{old}}).Build()
	if err != nil {
		t.Fatal(err)
	}
	d, _ := staticTestDoc(t, map[string][]byte{"war3map.w3r": raw, "war3map.w3s": staticTestSounds("gg_snd_A", "gg_snd_B")}, nil)
	table, _ := d.ReadRegionTable(d.id, d.revision)
	h := table[0].Handle
	rect, bad, good, empty, name := [4]float32{0, 0, 128, 128}, "V3静态环境音_保全", "gg_snd_B", "", "改名"
	revision := d.revision
	for _, edit := range []RegionEdit{{Add: []RegionSpec{{Rect: rect, AmbientSound: bad}}}, {Update: []RegionUpdate{{Handle: h, AmbientSound: &bad}}}} {
		if _, err = d.ApplyRegions(command(d, "坏环境音"), edit); !errors.Is(err, ErrUnsupported) || !strings.Contains(err.Error(), "gg_snd_A, gg_snd_B") || d.revision != revision {
			t.Fatal("未定义声音未在提交前拒绝或未列可用名", err)
		}
	}
	// 未改环境音的更新不追溯旧值；新值与空串按w3s放行。
	if _, err = d.ApplyRegions(command(d, "保旧音"), RegionEdit{Update: []RegionUpdate{{Handle: h, Name: &name, AmbientSound: &old.AmbientSound}}}); err != nil {
		t.Fatal("原区域旧环境音被追溯校验", err)
	}
	if _, err = d.ApplyRegions(command(d, "合法音"), RegionEdit{Add: []RegionSpec{{Rect: rect, AmbientSound: good}, {Rect: rect}}, Update: []RegionUpdate{{Handle: h, AmbientSound: &empty}}}); err != nil {
		t.Fatal("w3s已有声音或空串被拒", err)
	}
	table, _ = d.ReadRegionTable(d.id, d.revision)
	if len(table) != 3 || table[0].AmbientSound != "" || table[1].AmbientSound != good || table[2].AmbientSound != "" {
		t.Fatal("环境音未按作者值写入", table)
	}
	none, _ := staticTestDoc(t, map[string][]byte{"war3map.w3r": raw}, nil)
	if _, err = none.ApplyRegions(command(none, "无声音图"), RegionEdit{Add: []RegionSpec{{Rect: rect, AmbientSound: good}}}); !errors.Is(err, ErrUnsupported) || !strings.Contains(err.Error(), "图中无声音") {
		t.Fatal("无w3s图未拒非空环境音", err)
	}
}

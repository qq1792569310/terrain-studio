package water

import (
	"encoding/binary"
	"reflect"
	"testing"
)

func TestR6GroundCliffBridgeKeepsFrozenReadDomains(t *testing.T) {
	v := groundView(7, 7)
	d := groundDefinition(t, 1536)
	v.Points[24][6] = 3
	binary.LittleEndian.PutUint16(v.Points[24][:2], 8193)
	before := append([][7]byte(nil), v.Points...)
	h, e := GroundBaseHeight(v, 24)
	if e != nil || h != .25 {
		t.Fatal(h, e)
	}
	h, e = GroundSurfaceHeight(v, 24, d)
	if e != nil || h != 128.25 {
		t.Fatal(h, e)
	}
	h, e = GroundSurfaceHeight(v, 24, nil)
	if e != nil || h != 128.25 {
		t.Fatal(h, e)
	}
	m, e := d.InitialMinLayer()
	if e != nil || m != 14 {
		t.Fatal(m, e)
	}
	// 前段24号点的第3层只用于H7分域；此处重新构造独立的2/2/3三点坡道。
	// 中心不是邻域最高层，左右ramp层不同且全邻域层差为1，故rank1/class R。
	rampLayers := [3]byte{2, 2, 3}
	for x := 2; x <= 4; x++ {
		v.Points[3*7+x][4] |= 16
		v.Points[3*7+x][6] = v.Points[3*7+x][6]&0xf0 | rampLayers[x-2]
	}
	reference := refTerrain{view: v, initial: 14}
	if reference.upper(3, 3) || reference.rank(3, 3) != 1 {
		t.Fatal("手写坡道没有形成非高端rank1中心")
	}
	for _, q := range []struct {
		x     uint32
		class byte
	}{{2, 'L'}, {3, 'R'}, {4, 'H'}} {
		got, e := d.RampClassAt(v, q.x, 3)
		if e != nil || got != q.class || reference.kind(int(q.x), 3) != q.class {
			t.Fatal(q, got, e)
		}
	}
	h, e = GroundSurfaceHeight(v, 24, d)
	if e != nil || h != 64.25 {
		t.Fatal("R中心须为raw0.25加64坡高", h, e)
	}
	if _, e = GroundSurfaceHeight(v, 24, nil); e == nil {
		t.Fatal("ramp规则缺失未拒")
	}
	patch := v.Points[24]
	binary.LittleEndian.PutUint16(patch[:2], 8200)
	v.Patch = map[uint32][7]byte{24: patch}
	frozen := map[uint32][7]byte{24: patch}
	for _, q := range []uint32{16, 24, 25} {
		old, e := d.GroundHeight(v, q)
		if e != nil {
			t.Fatal(e)
		}
		got, e := GroundSurfaceHeight(v, q, d)
		if e != nil || got != old {
			t.Fatal(got, old, e)
		}
	}
	if !reflect.DeepEqual(v.Patch, frozen) {
		t.Fatal("overlay被写")
	}
	for i := range before {
		if i != 23 && i != 24 && i != 25 && v.Points[i] != before[i] {
			t.Fatal("正文被写")
		}
	}
	// 大图保原记录H7，class只用传入实际坐标；不把桥变成alias正文读取。
	v = groundView(1025, 258)
	v.Points[262144][6] = 4
	binary.LittleEndian.PutUint16(v.Points[262144][:2], 8196)
	h, e = GroundSurfaceHeight(v, 262144, d)
	if e != nil || h != 257 {
		t.Fatal(h, e)
	}
	raw, e := GroundBaseHeight(v, 262144)
	if e != nil || raw != 1 {
		t.Fatal(raw, e)
	}
	if _, e = GroundBaseHeight(GroundView{}, 0); e == nil {
		t.Fatal("坏shape未拒")
	}
	if _, e = (*GroundDefinition)(nil).InitialMinLayer(); e == nil {
		t.Fatal("未编译规则未拒")
	}
}

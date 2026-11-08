package sceneimport

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/water"
)

func TestOrdinaryTiltWorld(t *testing.T) {
	p := editdoc.Placement{Position: [3]float32{128, 128, 19}, Angle: 2, RuntimeAngle: .73, Scale: [3]float32{2, 3, 5}}
	// 保留合法采样范围但不给格点；固定和零倾斜应无需读地形。
	ground := OrdinaryGround{View: water.GroundView{Width: 3, Height: 3}}
	t.Run("固定负弧度", func(t *testing.T) {
		o, err := ground.ObjectFor(p, Profile{DefinitionScale: 2, maxPitch: -105, maxRoll: -90})
		if err != nil {
			t.Fatal(err)
		}
		checkOrdinaryTiltBasis(t, o.World, p.Position, [3]float64{4, 6, 10}, float64(p.RuntimeAngle), 105, 90)
	})
	t.Run("零限制快路", func(t *testing.T) {
		o, err := ground.ObjectFor(p, Profile{DefinitionScale: 1, visibilityRadius: 40})
		if err != nil {
			t.Fatal(err)
		}
		s, c := float32(math.Sin(float64(p.RuntimeAngle))), float32(math.Cos(float64(p.RuntimeAngle)))
		want := [16]float32{c * 2, 0, s * 3, 0, 0, 5, 0, 0, -s * 2, 0, c * 3, 0, 128, 19, 128, 1}
		for n, v := range want {
			if math.Float32bits(o.World[n]) != math.Float32bits(v) {
				t.Fatalf("零倾斜矩阵[%d]=%v，原快路为%v", n, o.World[n], v)
			}
		}
	})
	t.Run("正限制地面斜率及限幅", func(t *testing.T) {
		p.RuntimeAngle = 0
		ground.View.Points = make([][7]byte, 9)
		ground.View.Deformation = water.GroundDeformationInactive
		for n := range ground.View.Points {
			v := &ground.View.Points[n]
			binary.LittleEndian.PutUint16(v[:2], uint16(8192+256*(n%3)))
			v[6] = 2
		}
		// 格距128、高差64，yaw为0时平面只产生-atan(1/2)的pitch。
		for _, tc := range []struct {
			limit float32
			pitch float64
		}{
			{.8, -math.Atan(.5)},
			{.2, -float64(float32(.2))},
		} {
			o, err := ground.ObjectFor(p, Profile{DefinitionScale: 1, maxPitch: tc.limit, maxRoll: -.35})
			if err != nil {
				t.Fatal(err)
			}
			checkOrdinaryTiltBasis(t, o.World, p.Position, [3]float64{2, 3, 5}, 0, tc.pitch, float64(float32(.35)))
		}
	})
}

// 独立旋转局部三个基向量，随后沿世界轴缩放并写成Kaiju坐标。
func checkOrdinaryTiltBasis(t *testing.T, world [16]float32, position [3]float32, scale [3]float64, yaw, pitch, roll float64) {
	t.Helper()
	want := [16]float64{12: float64(position[0]), 13: float64(position[2]), 14: float64(position[1]), 15: 1}
	for n, basis := range [3][3]float64{{1, 0, 0}, {0, 0, 1}, {0, 1, 0}} {
		x, y, z := basis[0], basis[1], basis[2]
		y, z = math.Cos(roll)*y-math.Sin(roll)*z, math.Sin(roll)*y+math.Cos(roll)*z
		x, z = math.Cos(pitch)*x+math.Sin(pitch)*z, -math.Sin(pitch)*x+math.Cos(pitch)*z
		x, y = math.Cos(yaw)*x-math.Sin(yaw)*y, math.Sin(yaw)*x+math.Cos(yaw)*y
		want[n*4], want[n*4+1], want[n*4+2] = x*scale[0], z*scale[2], y*scale[1]
	}
	for n, v := range want {
		if math.Abs(float64(world[n])-v) > 1e-6 {
			t.Fatalf("倾斜矩阵[%d]=%v，独立基向量为%v", n, world[n], v)
		}
	}
}

func TestOrdinaryTiltProfileInheritance(t *testing.T) {
	id := func(s string) [4]byte { return [4]byte([]byte(s)) }
	d := &slk.Table{ByID: map[string]map[string]string{
		"D000": {"file": "doodad", "maxpitch": ".125", "maxroll": ".25", "visradius": "75"},
	}}
	b := &slk.Table{ByID: map[string]map[string]string{
		"B000": {"file": "destructible", "maxpitch": ".5", "maxroll": ".625", "visradius": "25"},
	}}
	dm := &obj.Table{Entries: []obj.Entry{
		{OldID: id("D000"), NewID: id("D001"), Mods: []obj.Modification{
			{FieldID: id("dmar"), Type: obj.ValueReal, Real: -90},
			{FieldID: id("dvis"), Type: obj.ValueUnreal, Real: 50},
		}},
		{OldID: id("D001"), NewID: id("D002"), Mods: []obj.Modification{
			{FieldID: id("dmap"), Type: obj.ValueInt, Value: -105},
		}},
		{OldID: id("D002"), NewID: id("D003"), Mods: []obj.Modification{
			{FieldID: id("dmap"), Type: obj.ValueString, String: "105"},
		}},
	}}
	dm.Reindex()
	bm := &obj.Table{Entries: []obj.Entry{
		{OldID: id("B000"), NewID: id("B001"), Mods: []obj.Modification{
			{FieldID: id("bmap"), Type: obj.ValueReal, Real: .375},
		}},
		{OldID: id("B001"), NewID: id("B002"), Mods: []obj.Modification{
			{FieldID: id("bmar"), Type: obj.ValueUnreal, Real: -.25},
		}},
	}}
	bm.Reindex()
	for _, tc := range []struct {
		name string
		want [3]float32
	}{
		{"D000", [3]float32{.125, .25, 75}},
		{"D002", [3]float32{-105, -90, 50}},
		{"B002", [3]float32{.375, -.25, 25}},
	} {
		p := resolveProfile(id(tc.name), 0, d, b, dm, bm)
		if got := [3]float32{p.maxPitch, p.maxRoll, p.visibilityRadius}; got != tc.want || p.Error != "" {
			t.Fatalf("%s倾斜字段=%v，预期%v，错误=%q", tc.name, got, tc.want, p.Error)
		}
	}
	if p := resolveProfile(id("D003"), 0, d, b, dm, bm); !strings.Contains(p.Error, "dmap") {
		t.Fatal("坏覆盖被当成缺失", p.Error)
	}
}

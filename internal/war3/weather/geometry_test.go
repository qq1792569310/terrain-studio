package weather

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"terrainstudiokaijuv3/internal/gamedata"
	"testing"
)

func TestR71WeatherGeometry(t *testing.T) {
	var oracle struct {
		Cases []struct {
			Definition gamedata.WeatherDefinition
			Particle   Particle
			View       [12]float32
			Vertices   []struct {
				Position [3]float32
				RGBA     [4]uint8
				UV       [2]float32
			}
			Indices []uint32
		}
	}
	raw, err := os.ReadFile("testdata/native_geometry_r71.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &oracle); err != nil {
		t.Fatal(err)
	}
	if len(oracle.Cases) != 24 {
		t.Fatal("缺原24几何例")
	}
	for i, tc := range oracle.Cases {
		p, err := Compile(1, tc.Definition)
		if err != nil {
			t.Fatal(i, err)
		}
		flags := uint32(0)
		if tc.Definition.Head {
			flags |= 4
		}
		if tc.Definition.Tail {
			flags |= 8
		}
		snap := &RenderSnapshot{info: SystemInfo{ManagerCreated: true, ManagerGate: true}, emitters: []EmitterView{{ref: EmitterRef{0, 1, 1}, profile: p, flags: flags, transform: identity(), live: []LiveParticle{{0, tc.Particle}}}}}
		geo, err := BuildGeometry(snap, GeometryInput{WorldToNativeView: tc.View})
		if err != nil || len(geo.Quads)*4 != len(tc.Vertices) {
			t.Fatal("原图元数不符", i, err)
		}
		for v, want := range tc.Vertices {
			got := geo.Quads[v/4].Vertices[v%4]
			for axis := 0; axis < 3; axis++ {
				closeFloat(t, fmt.Sprintf("几何%d V%d axis%d", i, v, axis), got.Position[axis], want.Position[axis], 2)
			}
			wantColor := uint32(want.RGBA[3])<<24 | uint32(want.RGBA[0])<<16 | uint32(want.RGBA[1])<<8 | uint32(want.RGBA[2])
			if got.PackedARGB != wantColor || got.UV != want.UV {
				t.Fatal("原ARGB／UV不符", i, v, got)
			}
		}
		for q := range geo.Quads {
			for j, index := range [6]uint32{0, 1, 2, 3, 2, 1} {
				if tc.Indices[q*6+j] != uint32(q*4)+index {
					t.Fatal("原WORD顺序不符", i)
				}
			}
		}
	}
	// 合法local与速度朝向、旋转仅作原纯核受控入口；不在SLK伪造flag字段。
	d := testDefinition("RA71")
	d.Tail = false
	p, _ := Compile(1, d)
	particle := Particle{Position: [3]float32{1, 2, 3}, Velocity: [3]float32{0, 2, 0}, Age: .25}
	snap := &RenderSnapshot{info: SystemInfo{ManagerCreated: true, ManagerGate: true}, emitters: []EmitterView{{profile: p, flags: 0x204, transform: identity(), live: []LiveParticle{{0, particle}}}}}
	snap.emitters[0].transform[9] = 100
	local, _ := BuildGeometry(snap, GeometryInput{WorldToNativeView: identity()})
	snap.emitters[0].flags = 4
	world, _ := BuildGeometry(snap, GeometryInput{WorldToNativeView: identity()})
	if local.Quads[0].Vertices[0].Position[0] != world.Quads[0].Vertices[0].Position[0]+100 {
		t.Fatal("local未消费同次发布矩阵")
	}
	snap.emitters[0].flags = 0x404
	oriented, err := BuildGeometry(snap, GeometryInput{WorldToNativeView: identity()})
	if err != nil || oriented.Quads[0].Vertices[0].Position != ([3]float32{-15, 18, 3}) {
		t.Fatal("速度朝向轴不符", oriented, err)
	}
	snap.emitters[0].flags = 4
	snap.emitters[0].angular = 1
	rotated, err := BuildGeometry(snap, GeometryInput{WorldToNativeView: identity()})
	if err != nil || reflect.DeepEqual(rotated.Quads, world.Quads) {
		t.Fatal("原angular分支被省略", err)
	}
	snap.info.ManagerGate = false
	hidden, err := BuildGeometry(snap, GeometryInput{WorldToNativeView: identity()})
	if err != nil || len(hidden.Quads) != 0 || len(hidden.Runs) != 0 {
		t.Fatal("总门没隐藏旧alive")
	}
	// 完整合法大图元不沿原WORD溢出截断；B按连续run用uint32承载。
	snap.info.ManagerGate = true
	snap.emitters[0].angular = 0
	snap.emitters[0].live = make([]LiveParticle, 16385)
	for i := range snap.emitters[0].live {
		snap.emitters[0].live[i].Particle = particle
	}
	large, err := BuildGeometry(snap, GeometryInput{WorldToNativeView: identity()})
	if err != nil || len(large.Quads) != 16385 || large.Runs[0].QuadCount != 16385 {
		t.Fatal("合法尾部被预算／WORD截断", err)
	}
}

package weather

import (
	"errors"
	"reflect"
	"terrainstudiokaijuv3/internal/gamedata"
	"testing"
)

type testHeights struct {
	width  uint32
	values []float32
	flat   float32
	fail   bool
}

func (v testHeights) HeightAt(u, w uint32) (float32, error) {
	if v.fail {
		return 0, errors.New("受控高度失败")
	}
	if v.values == nil {
		return v.flat, nil
	}
	i := uint64(u) + uint64(w)*uint64(v.width)
	if i >= uint64(len(v.values)) {
		return 0, errors.New("受控高度索引越界")
	}
	return v.values[i], nil
}
func testDefinition(id string) gamedata.WeatherDefinition {
	return gamedata.WeatherDefinition{ID: id, TexturePath: "Textures\\R71.tga", FilterMode: 2, Height: 256, EmissionRate: 8, LifeSpan: 4, Velocity: -128, Rows: 1, Columns: 1, Head: true, Tail: true, TailLength: .5, MidTime: .5, Colors: [3][3]uint8{{255, 255, 255}, {255, 255, 255}, {255, 255, 255}}, Alpha: [3]uint8{255, 255, 255}, Scale: [3]float32{16, 16, 16}}
}
func testSystem(t *testing.T) *System {
	t.Helper()
	s, err := New(Scope{Stamp: Stamp{DocID: "weather-doc", Revision: 1, Generation: 1}, Bounds: RectNative{-512, -512, 512, 512}, NativeOrigin: [2]float32{-512, -512}, MaxU: 8, MaxV: 8, Heights: testHeights{}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func testStamp(s *System) Stamp {
	v := s.Info().Stamp
	v.InputOrder++
	v.SimulationRevision++
	v.SampleSerial++
	return v
}
func testAdd(t *testing.T, s *System, p *Profile, r RectNative, seed uint32) CallResult {
	t.Helper()
	needs, err := s.DescribeAdd(r, p.info.EffectID)
	if err != nil {
		t.Fatal(err)
	}
	bindings := make([]CreationBinding, len(needs))
	for i, n := range needs {
		bindings[i] = CreationBinding{n, p, seed + uint32(i)}
	}
	out, err := s.ApplyCall(testStamp(s), NativeCall{Kind: Add, Rect: r, Effect: p.info.EffectID}, bindings)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
func testCall(t *testing.T, s *System, call NativeCall) CallResult {
	t.Helper()
	v, e := s.ApplyCall(testStamp(s), call, nil)
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func testHost(t *testing.T, s *System, gate bool, dt *float32) {
	t.Helper()
	if _, err := s.Host(testStamp(s), HostInput{ManagerGate: gate, Presented: []GridID{0, 1}, EmissionQuality: 1, Step: dt}); err != nil {
		t.Fatal(err)
	}
}
func TestR71WeatherRegions(t *testing.T) {
	p, err := Compile(1, testDefinition("RA71"))
	if err != nil {
		t.Fatal(err)
	}
	s := testSystem(t)
	rect := RectNative{-511, -511, -1, -1}
	first := testAdd(t, s, p, rect, 7)
	second := testAdd(t, s, p, rect, 99)
	if len(first.Created) != 1 || len(second.Created) != 0 || s.grids[0].emitters[0].references != 2 || s.grids[0].emitters[0].random != newRandom(7) {
		t.Fatal("同类复用仍创建／消费seed")
	}
	testHost(t, s, true, nil)
	testCall(t, s, NativeCall{Kind: Enable, Handle: first.Handle, Enabled: true})
	dt := float32(.125)
	testHost(t, s, true, &dt)
	old := s.grids[0].emitters[0].particles[s.grids[0].emitters[0].alive[0]]
	r := testCall(t, s, NativeCall{Kind: Remove, Handle: first.Handle})
	if len(r.Retired) != 0 || s.grids[0].emitters[0].references != 1 || s.grids[0].emitters[0].particles[s.grids[0].emitters[0].alive[0]] != old {
		t.Fatal("中间共享退出丢oldAlive")
	}
	r = testCall(t, s, NativeCall{Kind: Remove, Handle: second.Handle})
	if len(r.Retired) != 1 || r.Retired[0] != first.Created[0] || len(s.EmitterRefs()) != 0 {
		t.Fatal("末引用未真实退休")
	}
	s = testSystem(t)
	first = testAdd(t, s, p, rect, 0)
	other, _ := Compile(2, testDefinition("RB71"))
	second = testAdd(t, s, other, rect, 1)
	testCall(t, s, NativeCall{Kind: Enable, Handle: second.Handle, Enabled: true})
	r = testCall(t, s, NativeCall{Kind: Remove, Handle: second.Handle})
	if len(r.Retired) != 0 || len(r.Diagnostics) != 1 || s.grids[0].emitters[0].references != 2 {
		t.Fatal("错ID被类别修正")
	}
	testCall(t, s, NativeCall{Kind: Remove, Handle: first.Handle})
	if s.Info().RegionCount != 0 || s.Info().EmitterCount != 1 || s.grids[0].emitters[0].references != 1 {
		t.Fatal("错ID残留被错误清理")
	}
	before := s.Clone()
	if _, err = s.ApplyCall(testStamp(s), NativeCall{Kind: Add, Rect: RectNative{-511, 1, -1, 511}, Effect: p.info.EffectID}, nil); err == nil || !reflect.DeepEqual(before, s) {
		t.Fatal("缺资源调用部分提交")
	}
	sn, _ := Compile(3, testDefinition("SN71"))
	fg, _ := Compile(4, testDefinition("FG71"))
	a := testAdd(t, s, sn, rect, 2)
	b := testAdd(t, s, fg, rect, 3)
	testCall(t, s, NativeCall{Kind: Remove, Handle: a.Handle})
	if s.grids[0].emitters[1].ref != b.Created[0] {
		t.Fatal("emitter未原swap-last")
	}
	if s.regions[0].handle != b.Handle {
		t.Fatal("region未原swap-last")
	}
	invalid := testCall(t, s, NativeCall{Kind: Remove, Handle: 999})
	if len(invalid.Diagnostics) != 1 || len(invalid.Retired) != 0 {
		t.Fatal("坏handle假退休")
	}
	// 所有活类别分率各自落f32，disable不借共享次数决定出生开关。
	testCall(t, s, NativeCall{Kind: Enable, Handle: b.Handle, Enabled: true})
	if s.grids[0].emitters[1].rate != 8 {
		t.Fatal("唯一活类别rate不完整")
	}
}

package weather

import (
	"reflect"
	"testing"
)

func TestR71WeatherSnapshot(t *testing.T) {
	s := testSystem(t)
	p, _ := Compile(1, testDefinition("RA71"))
	r := testAdd(t, s, p, RectNative{-511, -511, -1, -1}, 0)
	testHost(t, s, true, nil)
	testCall(t, s, NativeCall{Kind: Enable, Handle: r.Handle, Enabled: true})
	dt := float32(.125)
	testHost(t, s, true, &dt)
	checkpoint := s.Clone()
	if !reflect.DeepEqual(s, checkpoint) {
		t.Fatal("Clone漏运行正文")
	}
	snap := s.Freeze(s.stamp)
	geometry, err := BuildGeometry(snap, GeometryInput{WorldToNativeView: identity()})
	if err != nil || snap.EmitterCount() != 1 {
		t.Fatal(err)
	}
	got := snap.Emitter(0)
	particle := got.Live(0)
	particle.Particle.Position[0] = 999
	transform := got.Transform()
	transform[0] = 999
	info := snap.Info()
	info.Stamp.DocID = "changed"
	for i := 0; i < 3; i++ {
		testHost(t, s, true, &dt)
		testHost(t, checkpoint, true, &dt)
	}
	if !reflect.DeepEqual(s, checkpoint) {
		t.Fatal("暖Clone未同样接续RNG／carry／free／pool")
	}
	unchanged, err := BuildGeometry(snap, GeometryInput{WorldToNativeView: identity()})
	if err != nil || !reflect.DeepEqual(geometry, unchanged) {
		t.Fatal("旧Freeze随新Host变化", err)
	}
	changedView := identity()
	changedView[9] = 12
	if _, err = BuildGeometry(snap, GeometryInput{WorldToNativeView: changedView, CameraRevision: 2}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s, checkpoint) {
		t.Fatal("相机重绘改运行态")
	}
	testHost(t, s, true, nil)
	if s.Info().AliveCount == 0 {
		t.Fatal("没保oldAlive")
	}
	if refs := s.EmitterRefs(); len(refs) != 1 {
		t.Fatal("完整生命周期目录缺失")
	} else {
		refs[0].ProfileID = 999
		if s.EmitterRefs()[0].ProfileID == 999 {
			t.Fatal("目录泄漏可写slice")
		}
	}
	emptyList := HostInput{ManagerGate: true, EmissionQuality: 1}
	if _, err = s.Host(testStamp(s), emptyList); err != nil {
		t.Fatal(err)
	}
	if s.Freeze(s.stamp).EmitterCount() != 0 || len(s.EmitterRefs()) != 1 || s.Info().AliveCount == 0 {
		t.Fatal("inactive被按Freeze删运行态")
	}
	warm := s.Clone()
	testCall(t, s, NativeCall{Kind: Remove, Handle: r.Handle})
	if len(s.EmitterRefs()) != 0 || len(warm.EmitterRefs()) != 1 {
		t.Fatal("Remove污染checkpoint")
	}
	s.Close()
	if warm.Info().EmitterCount != 1 {
		t.Fatal("Close污染共享暖态")
	}
}

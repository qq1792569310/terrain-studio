package mdx

import (
	"math"
	"testing"
)

// 原19DDE0的32B记录：XYZ、stage、Vxyz、age；期望来自独立表，不调用运动核生成。
func r55MotionWords(p PRE2Particle) [8]uint32 {
	return [8]uint32{math.Float32bits(p.Position[0]), math.Float32bits(p.Position[1]), math.Float32bits(p.Position[2]), p.Stage, math.Float32bits(p.Velocity[0]), math.Float32bits(p.Velocity[1]), math.Float32bits(p.Velocity[2]), math.Float32bits(p.Age)}
}

func r55MotionSnapshot(t testing.TB, s *PRE2System) (*PRE2RenderSnapshot, PRE2EmitterSnapshot) {
	t.Helper()
	snapshot, err := s.Snapshot(PRE2SnapshotInput{Stamp: s.stamp})
	if err != nil || snapshot.EmitterCount() != 1 {
		t.Fatal("R55正常系统快照目录不同", err)
	}
	emitter, err := snapshot.Emitter(0)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot, emitter
}

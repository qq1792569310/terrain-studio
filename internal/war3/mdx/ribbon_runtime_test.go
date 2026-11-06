package mdx

import (
	"errors"
	"testing"
)

func r16Snapshot(t testing.TB, s *RibbonModelState) *RibbonRenderSnapshot {
	t.Helper()
	in := RibbonSnapshotInput{s.stamp}
	q, err := QuoteRibbonSnapshot(in, []*RibbonModelState{s})
	if err != nil {
		t.Fatal(err)
	}
	v, err := SnapshotRibbon(in, []*RibbonModelState{s}, q, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func TestR16RibbonRuntimeCloneAbortAndWarmRoots(t *testing.T) {
	s := r16Publish(t, r16New(t, r16Compile(t, r16Source("", 0))), 1, 0, 0)
	s = r16Publish(t, s, 2, 250, 4)
	oldHash := s.digest
	old := r16Snapshot(t, s)
	clone, err := s.CloneNative(RibbonModelKey{"other", 9, 2}, 500, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	if clone.rings[0] == s.rings[0] || &clone.rings[0].vertices[0] == &s.rings[0].vertices[0] || clone.rings[0].head != s.rings[0].head || clone.rings[0].lastTick != 250 {
		t.Fatal("native clone丢活环或未深拷")
	}
	c := r16Candidate(t, s, 3, 1)
	ticks := 0
	sentinel := errors.New("受控clock失败")
	if err = c.Publish(r16Pose(8), ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { ticks++; return 0, sentinel }}); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	if _, _, err = c.Freeze(); !errors.Is(err, sentinel) {
		t.Fatal("失败候选可以接纳", err)
	}
	c.Abort()
	if s.digest != oldHash || ticks != 1 || s.WarmClone() != s {
		t.Fatal("Abort/Warm回写旧根")
	}
	v, _ := old.Vertex(0, 0)
	if v.Position != ([3]float32{4, -1, 0}) {
		t.Fatal("旧snapshot受失败污染", v)
	}
}
func TestR16RibbonSnapshotPhysicalSlotsKnownAndBorrowing(t *testing.T) {
	s := r16Publish(t, r16New(t, r16Compile(t, r16Source("", 0))), 1, 0, 0)
	snap := r16Snapshot(t, s)
	e, _ := snap.Emitter(0)
	if snap.EmitterCount() != 1 || e.IndexCount != 0 || e.VertexCount != 20 || e.SourceOrdinal != 0 {
		t.Fatal("空环目录或原capacity丢失", e)
	}
	for i := uint32(0); i < e.VertexCount; i++ {
		v, err := snap.Vertex(0, i)
		if err != nil {
			t.Fatal(err)
		}
		if i > 1 && v != (RibbonVertex{}) {
			t.Fatal("原初始化全槽不是已证+0", i, v)
		}
	}
	s2 := r16Publish(t, s, 2, 250, 4)
	newSnap := r16Snapshot(t, s2)
	e2, _ := newSnap.Emitter(0)
	if e2.IndexCount != 4 || e2.Head != 1 || e2.Tail != 0 {
		t.Fatal(e2)
	}
	for i, want := range []uint16{0, 1, 2, 3} {
		got, err := newSnap.Index(0, uint32(i))
		if err != nil || got != want {
			t.Fatal("原WORD被compact／改序", i, got, err)
		}
	}
	value, _ := newSnap.Vertex(0, 0)
	value.Position[0] = 999
	again, _ := newSnap.Vertex(0, 0)
	if again.Position[0] != 4 {
		t.Fatal("getter返回可写正文")
	}
	if old, _ := snap.Emitter(0); old.IndexCount != 0 {
		t.Fatal("新发布污染旧冻结根")
	}
	in := RibbonSnapshotInput{s2.stamp}
	models := []*RibbonModelState{s2}
	q, _ := QuoteRibbonSnapshot(in, models)
	own, err := SnapshotRibbon(in, models, q, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	models[0] = nil
	if _, err = own.Model(0); err != nil {
		t.Fatal("snapshot借调用者目录", err)
	}
	if _, err = own.Index(0, 4); err == nil {
		t.Fatal("允许越过真实WORD片段")
	}
}

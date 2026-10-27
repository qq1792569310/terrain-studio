package cliff

import "testing"

func TestR25NativeTileQueryMode1UniformAndMask8(t *testing.T) {
	s, snap, cat := r11ScheduledFixture(t)
	q := s.NativeTileQueryInfo()
	if q.Representation != NativeTileQueryKnownUniform00 || q.EditorTerrainMode != 1 || !q.RulesAbsent || q.TargetRoleKey == q.QueryRoleKey || q.Width != 16 || q.Height != 16 || q.RowStride != 16 || q.ValueBufferBytes != 0 || q.DescriptorBytes == 0 {
		t.Fatal("Mode1冷来源或逻辑角色错误", q)
	}
	built := r11ScheduleMaintain(t, s, snap, [4]float32{-4096, -4096, 8192, 8192})
	if p := built.Next.NativeTileQueryInfo(); p.LastProducedCount != 0 || p.LastConsumedCount != 0 {
		t.Fatal("Build的marker尾伪造P8生产/消费", p)
	}
	s = built.Next
	snap.Stamp = s.stamp
	in := TopologyInput{UpdateInput: UpdateInput{Before: snap, Next: s.stamp, Limits: rlimits()}, Catalog: cat, Layers: s.layerState, Work: TopologyWork{TraceKey: Key{25, 8}, PrimaryDisplayChunks: []ChunkID{5}, TileQueryChunks: []ChunkID{5}}}
	_, p, e := PrepareAuthor(s, in, s.ScheduleInfo().Order+1)
	if e != nil {
		t.Fatal(e)
	}
	produced := p.Next.NativeTileQueryInfo()
	if produced.Pending8Count != 1 || produced.LastProducedCount != 1 || produced.ProducerTraceKey == (Key{}) {
		t.Fatal("NOTH真实0008来源丢失", produced)
	}
	s = p.Next
	snap.Stamp = s.stamp
	maint := r11ScheduleMaintain(t, s, snap, [4]float32{-4096, -4096, 8192, 8192})
	consumed := maint.Next.NativeTileQueryInfo()
	if consumed.Pending8Count != 0 || consumed.LastConsumedCount != 1 || consumed.QueryValue != 0 || consumed.TargetValue != 0 {
		t.Fatal("独立消费没有保来源/00", consumed)
	}
	for _, a := range maint.Actions {
		if a.Kind == ScheduleTileQueryProduce {
			t.Fatal("Material marker尾伪造P生产")
		}
	}
	// Build真实清0取消pending，不冒一次独立消费。
	s = producedStateR25(p.Next, 5, 0x8008)
	snap.Stamp = s.stamp
	reset := r11ScheduleMaintain(t, s, snap, [4]float32{-4096, -4096, 8192, 8192}).Next.NativeTileQueryInfo()
	if reset.Pending8Count != 0 || reset.LastConsumedCount != 0 {
		t.Fatal("Build清0冒消费", reset)
	}
}
func producedStateR25(s *State, id ChunkID, dirty uint16) *State {
	n := s.Clone()
	r := *s.schedule
	v := pageGet(r.chunks, uint32(id))
	v.Dirty = dirty
	scheduleSet(&r, v)
	r.seal(n.layout)
	n.schedule = &r
	n.seal()
	return n
}

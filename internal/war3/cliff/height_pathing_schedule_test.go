package cliff

import (
	"encoding/binary"
	"reflect"
	"testing"
)

func r18ForwardHeight(t *testing.T, s *State, snap GroundSnapshot, cat *TopologyCatalog, work TopologyWork, aliasMaterial bool) (SchedulePatch, GroundSnapshot) {
	t.Helper()
	const id = PointID(8*17 + 8)
	before := snap.View.Points[id]
	after := before
	raw := binary.LittleEndian.Uint16(before[:])
	binary.LittleEndian.PutUint16(after[:], raw&0xc000|((raw&0x3fff)+1))
	if aliasMaterial {
		// 受信高度复制别名记录可连带作者字段；不新增“净位只能低14”的准入门。
		after[5] = after[5]&0xe0 | 12
	}
	if work.TraceKey == (Key{}) {
		work.TraceKey = Key{0x18, 0xc1}
	}
	in := TopologyInput{UpdateInput: UpdateInput{Before: snap, Next: s.stamp, Limits: rlimits(), Changes: []PointChange{{Index: id, Before: before, After: after}}}, Catalog: cat, Layers: s.layerState, Work: work}
	in.Next.Revision++
	in.Before.Stamp = s.stamp
	in.Before.View.Patch = map[uint32][7]byte{uint32(id): after}
	_, p, err := PrepareAuthor(s, in, s.ScheduleInfo().Order+1)
	if err != nil {
		t.Fatal(err)
	}
	next := snap
	next.Stamp = p.Next.stamp
	next.View.Points = append([][7]byte(nil), snap.View.Points...)
	next.View.Points[id] = after
	next.View.Patch = nil
	return p, next
}

func r18PendingPathing(s *State, id ChunkID, bits uint16) *State {
	n := s.Clone()
	root := *s.schedule
	n.schedule = &root
	v := pageGet(root.chunks, uint32(id))
	v.Dirty |= bits
	scheduleSet(&root, v)
	root.seal(n.layout)
	n.seal()
	return n
}

func TestR18HeightOriginSchedulesGeometryWithoutNewPathing(t *testing.T) {
	for _, aliasMaterial := range []bool{false, true} {
		t.Run(map[bool]string{false: "普通高度", true: "受信别名作者字段"}[aliasMaterial], func(t *testing.T) {
			s, snap, cat := r11ScheduledFixture(t)
			s = r11ScheduleMaintain(t, s, snap, [4]float32{-4096, -4096, 8192, 8192}).Next
			held := s.ScheduleChunks()
			before, _ := s.Point(PointID(8*17 + 8))
			p, next := r18ForwardHeight(t, s, snap, cat, TopologyWork{HeightAuthor: true}, aliasMaterial)
			var marked bool
			for _, c := range p.Next.ScheduleChunks() {
				if c.Dirty&0x8008 != 0 {
					t.Fatal("受信正向高度新增寻路／Build位", c)
				}
				marked = marked || c.Dirty&3 != 0
				old, _ := s.ScheduleChunk(c.ID)
				if c.ExecutedWPMKey != old.ExecutedWPMKey {
					t.Fatal("作者输入身份强迫WPM键刷新", c.ID)
				}
			}
			if !marked || p.After.Order <= p.Before.Order {
				t.Fatal("高度未保必要维护或Order")
			}
			m := r11ScheduleMaintain(t, p.Next, next, [4]float32{-4096, -4096, 8192, 8192})
			var height bool
			for _, a := range m.Actions {
				if a.Kind == ScheduleBuild || a.Kind == SchedulePathing {
					t.Fatal("正向高度被重分类为Build／WPM", a)
				}
				height = height || a.Kind == ScheduleHeight
			}
			after, _ := m.Next.Point(PointID(8*17 + 8))
			if !height || len(m.PathingChunks) != 0 || after.Position[2] != before.Position[2]+0.25 || m.After.Tick != m.Before.Tick+1 || m.After.VisibleExecutedThroughOrder != m.After.RequiredAuthorOrder {
				t.Fatal("高度／维护／覆盖未真实完成", m.After, before, after)
			}
			if !reflect.DeepEqual(s.ScheduleChunks(), held) {
				t.Fatal("候选写穿旧调度根")
			}
		})
	}
	// 零来源保持旧策略；同样净位不能自动授予高度来源。
	s, snap, cat := r11ScheduledFixture(t)
	s = r11ScheduleMaintain(t, s, snap, [4]float32{-4096, -4096, 8192, 8192}).Next
	p, next := r18ForwardHeight(t, s, snap, cat, TopologyWork{}, false)
	m := r11ScheduleMaintain(t, p.Next, next, [4]float32{-4096, -4096, 8192, 8192})
	if len(m.PathingChunks) == 0 {
		t.Fatal("净低14位冒充受信来源，改变未知作者原策略")
	}
}

func TestR18HeightOriginPreservesExistingPathingAndBuild(t *testing.T) {
	for _, bits := range []uint16{0x0008, 0x8000} {
		t.Run(map[uint16]string{0x0008: "已有物理寻路请求", 0x8000: "已有真实Build"}[bits], func(t *testing.T) {
			s, snap, cat := r11ScheduledFixture(t)
			s = r11ScheduleMaintain(t, s, snap, [4]float32{-4096, -4096, 8192, 8192}).Next
			old := s.ScheduleInfo()
			s = r18PendingPathing(s, 5, bits)
			p, next := r18ForwardHeight(t, s, snap, cat, TopologyWork{HeightAuthor: true}, false)
			c, err := p.Next.ScheduleChunk(5)
			if err != nil || c.Dirty&bits != bits {
				t.Fatal("高度清除旧合法pending", c, err)
			}
			m := r11ScheduleMaintain(t, p.Next, next, [4]float32{-4096, -4096, 8192, 8192})
			var found bool
			for _, id := range m.PathingChunks {
				found = found || id == 5
			}
			if !found || bits == 0x8000 && len(m.Rebuilt) == 0 || m.After.Order <= old.Order {
				t.Fatal("已有真实请求被高度门吞掉", m.Actions)
			}
		})
	}
	for _, history := range []bool{false, true} {
		t.Run(map[bool]string{false: "真实水作者Work", true: "原8000历史域"}[history], func(t *testing.T) {
			s, snap, cat := r11ScheduledFixture(t)
			s = r11ScheduleMaintain(t, s, snap, [4]float32{-4096, -4096, 8192, 8192}).Next
			work := TopologyWork{HeightAuthor: true, DirtyRebuildChunks: []ChunkID{5}, History: history, Water: !history}
			p, next := r18ForwardHeight(t, s, snap, cat, work, false)
			m := r11ScheduleMaintain(t, p.Next, next, [4]float32{-4096, -4096, 8192, 8192})
			if len(m.PathingChunks) == 0 || len(m.Rebuilt) == 0 {
				t.Fatal("高度标记覆盖了真实其它作者／历史Build", m.Actions)
			}
		})
	}
}

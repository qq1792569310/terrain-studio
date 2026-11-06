package cliff

import (
	"encoding/binary"
	"errors"
	"reflect"
	"testing"
)

func TestR21NativeSchedulePathingProducerMatrix(t *testing.T) {
	for _, tc := range []struct {
		name            string
		work            TopologyWork
		edit            func(*[7]byte)
		want, forbidden uint16
	}{
		{"高度", TopologyWork{}, func(p *[7]byte) { binary.LittleEndian.PutUint16(p[:], binary.LittleEndian.Uint16(p[:])+1) }, 0x0103, 0x8008},
		{"高度别名材质", TopologyWork{}, func(p *[7]byte) { binary.LittleEndian.PutUint16(p[:], binary.LittleEndian.Uint16(p[:])+1); p[5] = 12 }, 0x8117, 0x0008},
		{"材质", TopologyWork{}, func(p *[7]byte) { p[5] = 12 }, 0x8114, 0x0008},
		{"荒芜", TopologyWork{}, func(p *[7]byte) { p[4] ^= 0x20 }, 0x0110, 0x8008},
		{"高度Work", TopologyWork{HeightChunks: []ChunkID{5}}, nil, 0x0103, 0x8008},
		{"普通重建", TopologyWork{DirtyRebuildChunks: []ChunkID{5}, PrimaryDisplayChunks: []ChunkID{5}}, nil, 0x8104, 0x0008},
		{"特殊独立Build", TopologyWork{DirtyRebuildChunks: []ChunkID{5}}, nil, 0x8000, 0x0108},
		{"纯调色板display", TopologyWork{PrimaryDisplayChunks: []ChunkID{5}}, nil, 0x0004, 0x8108},
		{"历史重建", TopologyWork{History: true, DirtyRebuildChunks: []ChunkID{5}, PrimaryDisplayChunks: []ChunkID{5}}, nil, 0x8100, 0x0008},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, snap, cat := r11ScheduledFixture(t)
			s = r11ScheduleMaintain(t, s, snap, [4]float32{-4096, -4096, 8192, 8192}).Next
			if tc.name == "特殊独立Build" {
				transition := *cat
				transition.specialBaseKey = s.TopologyCatalogKey()
				cat = &transition
			}
			held := s.ScheduleChunks()
			work := tc.work
			work.TraceKey = Key{21, 1}
			in := TopologyInput{UpdateInput: UpdateInput{Before: snap, Next: s.stamp, Limits: rlimits()}, Catalog: cat, Layers: s.layerState, Work: work}
			in.Before.Stamp = s.stamp
			if tc.edit != nil {
				id := PointID(8*17 + 8)
				before := snap.View.Points[id]
				after := before
				tc.edit(&after)
				in.Changes = []PointChange{{Index: id, Before: before, After: after}}
				in.Before.View.Patch = map[uint32][7]byte{uint32(id): after}
				in.Next.Revision++
			}
			_, p, e := PrepareAuthor(s, in, s.ScheduleInfo().Order+1)
			if e != nil {
				t.Fatal(e)
			}
			c, e := p.Next.ScheduleChunk(5)
			if e != nil || c.Dirty&tc.want != tc.want || c.Dirty&tc.forbidden != 0 {
				t.Fatalf("生产组合错误：%#x want %#x forbid %#x: %v", c.Dirty, tc.want, tc.forbidden, e)
			}
			if !reflect.DeepEqual(s.ScheduleChunks(), held) {
				t.Fatal("作者写穿旧COW根")
			}
		})
	}
	// 作者只累加旧0008；独立P消费者在后继维护的low/build之后接管。
	s, snap, cat := r11ScheduledFixture(t)
	s = r11ScheduleMaintain(t, s, snap, [4]float32{-4096, -4096, 8192, 8192}).Next
	s = r18PendingPathing(s, 5, 0x8088)
	p, _ := r18ForwardHeight(t, s, snap, cat, TopologyWork{}, false)
	c, _ := p.Next.ScheduleChunk(5)
	if c.Dirty&0x818b != 0x818b {
		t.Fatal("累加height吞旧请求", c.Dirty)
	}
}

func r21ScheduleChunk(s *State, id ChunkID, dirty uint16, built bool) *State {
	n := s.Clone()
	root := *s.schedule
	n.schedule = &root
	v := pageGet(root.chunks, uint32(id))
	v.Dirty = dirty
	if built {
		v.Flags |= 2
	} else {
		v.Flags &^= 2
	}
	scheduleSet(&root, v)
	root.seal(n.layout)
	n.refreshTopologyCost()
	n.seal()
	return n
}

func TestR21NativePathingPhysicalPassPolicyAndBuildOrder(t *testing.T) {
	for _, tc := range []struct {
		name                               string
		dirty                              uint16
		cold, outside, off, changed, empty bool
		calls                              int
	}{
		{"非resident100", 0x0100, false, true, false, true, false, 1},
		{"旧0008负控", 0x0008, false, false, false, false, false, 0},
		{"100后独立消费0008", 0x0108, false, false, false, false, false, 1},
		{"diagnostic后独立消费0008", 0x0028, false, false, false, false, false, 0},
		{"policy关闭仍独立消费0008", 0x0108, false, false, true, false, false, 0},
		{"policy关闭保100", 0x0100, false, false, true, false, false, 0},
		{"前置完整Build合法全清", 0x8100, true, false, false, false, false, 0},
		{"前置Build取消0008", 0x8108, true, false, false, false, false, 0},
		{"residentBuild取消0008", 0x8008, false, false, false, false, false, 1},
		{"policy关闭完整Build仍全清", 0x8100, true, false, true, false, false, 0},
		{"独立8000", 0x8000, false, false, false, true, false, 1},
		{"100及8000两call", 0x8100, false, false, false, true, false, 2},
		{"同值仍call", 0x0100, false, false, false, false, false, 1},
		{"声明空域回调", 0x0100, false, false, false, false, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, snap, _ := r11ScheduledFixture(t)
			if !tc.cold {
				s = r11ScheduleMaintain(t, s, snap, [4]float32{-4096, -4096, 8192, 8192}).Next
			}
			s = r21ScheduleChunk(s, 5, tc.dirty, !tc.cold)
			snap.Stamp = s.stamp
			in := r11ScheduleInput(s, [4]float32{-4096, -4096, 8192, 8192})
			if tc.outside {
				in.Camera.Rect = [4]float32{100000, 100000, 101000, 101000}
			}
			in.Policy.EditorPathingEnabled = !tc.off
			unique, upper := s.SchedulePathingUpperBound(in)
			if upper != uint32(tc.calls) || unique != uint32(min(tc.calls, 1)) {
				t.Fatal("信用上界错误", unique, upper)
			}
			held, heldInfo := s.ScheduleChunks(), s.Info()
			beforeP := s.NativeTileQueryInfo()
			calls := 0
			consumer := func(step ScheduleExecution) (SchedulePathingResult, error) {
				if step.Chunk != 5 {
					t.Fatal("消费了域外块", step.Chunk)
				}
				calls++
				v, e := r21SchedulePathingReference(step)
				if tc.empty {
					v.VisitedCells = 0
				}
				v.Selector1Changed = tc.changed && calls == 1
				return v, e
			}
			p, e := PrepareSchedulePathingConsumed(s, in, snap, rlimits(), nil, consumer)
			if e != nil || calls != tc.calls || len(p.PathingChunks) != tc.calls {
				t.Fatal("实际调用丢失或去重", e, calls, p.PathingChunks)
			}
			c, _ := p.Next.ScheduleChunk(5)
			want := uint16(0)
			if tc.off && !tc.cold {
				want = tc.dirty
			}
			// 5E54B0先维护low/build；其后独立P只消费仍在的8，不触发普通pathing。
			wantConsume := tc.dirty&8 != 0 && !tc.cold && tc.dirty&0x8000 == 0
			if wantConsume {
				want &^= 8
			}
			if tc.outside && tc.changed {
				want = 0x20
			}
			if c.Dirty != want {
				t.Fatalf("清位/低位消费错：%#x want %#x", c.Dirty, want)
			}
			var paths, diagnostic, destroy, build, tileQuery []int
			for i, a := range p.Actions {
				if a.Chunk != 5 {
					continue
				}
				switch a.Kind {
				case SchedulePathing:
					paths = append(paths, i)
					if tc.changed && len(paths) == 1 && a.Dirty&0x20 == 0 {
						t.Fatal("feedback未先OR20", a)
					}
				case ScheduleDiagnostic:
					diagnostic = append(diagnostic, i)
				case ScheduleDestroy:
					destroy = append(destroy, i)
				case ScheduleBuild:
					build = append(build, i)
				case ScheduleTileQueryConsume:
					tileQuery = append(tileQuery, i)
					if a.Dirty&8 != 0 {
						t.Fatal("独立P消费后仍有0008", a)
					}
				}
			}
			consumeCount := uint32(0)
			if wantConsume {
				consumeCount = 1
			}
			afterP := p.Next.NativeTileQueryInfo()
			if afterP.Representation != NativeTileQueryKnownUniform00 || afterP.QueryValue != 0 || afterP.TargetValue != 0 || afterP.Pending8Count != 0 || afterP.Pending8Key != (Key{}) || afterP.LastConsumedCount != consumeCount || len(tileQuery) != int(consumeCount) || afterP.ProducerTraceKey != beforeP.ProducerTraceKey || afterP.LastProducedCount != beforeP.LastProducedCount {
				t.Fatal("独立P来源、消费或00身份错误", beforeP, afterP, p.Actions)
			}
			if wantConsume {
				if afterP.LastConsumeOrder != in.AfterOrder || afterP.ConsumeTraceKey == beforeP.ConsumeTraceKey {
					t.Fatal("独立P未封本次真实消费身份", afterP)
				}
				for _, earlier := range [][]int{paths, diagnostic, destroy, build} {
					for _, index := range earlier {
						if index >= tileQuery[0] {
							t.Fatal("P提前到low/build之前", p.Actions)
						}
					}
				}
			} else if afterP.ConsumeTraceKey != beforeP.ConsumeTraceKey || afterP.LastConsumeOrder != beforeP.LastConsumeOrder {
				t.Fatal("无P调用或Build取消pending却伪造消费身份", beforeP, afterP)
			}
			if tc.dirty&8 != 0 && !wantConsume && len(build) == 0 {
				t.Fatal("取消0008的反例没有真实Build", p.Actions)
			}
			if tc.changed && tc.dirty == 0x100 && !tc.outside && (len(diagnostic) != 1 || diagnostic[0] <= paths[0]) {
				t.Fatal("OR20未在resident低位分派前完成", p.Actions)
			}
			if tc.calls == 2 && (len(destroy) == 0 || len(build) == 0 || paths[0] >= destroy[0] || destroy[0] >= paths[1] || paths[1] >= build[0]) {
				t.Fatal("100/8000真实顺序错误", p.Actions)
			}
			if s.Info() != heldInfo || !reflect.DeepEqual(s.ScheduleChunks(), held) {
				t.Fatal("维护写穿前驱")
			}
		})
	}
	s, snap, _ := r11ScheduledFixture(t)
	s = r11ScheduleMaintain(t, s, snap, [4]float32{-4096, -4096, 8192, 8192}).Next
	s = r21ScheduleChunk(s, 5, 0x0100, true)
	snap.Stamp = s.stamp
	in := r11ScheduleInput(s, [4]float32{-4096, -4096, 8192, 8192})
	held, info := s.ScheduleChunks(), s.Info()
	var typed *Error
	if _, e := PrepareSchedule(s, in, snap, rlimits()); !errors.As(e, &typed) || typed.Code != IdentityMismatch || typed.Stage != "schedule-pathing-consumer" {
		t.Fatal("旧nil入口冒真实执行", e)
	}
	stop := errors.New("声明的寻路消费者失败")
	if _, e := PrepareSchedulePathingConsumed(s, in, snap, rlimits(), nil, func(ScheduleExecution) (SchedulePathingResult, error) { return SchedulePathingResult{}, stop }); !errors.Is(e, stop) {
		t.Fatal("callback错误被吞", e)
	}
	if s.Info() != info || !reflect.DeepEqual(s.ScheduleChunks(), held) {
		t.Fatal("错误半清100")
	}
	in.CandidateBytes = 1024
	called := false
	if _, e := PrepareSchedulePathingConsumed(s, in, snap, rlimits(), nil, func(step ScheduleExecution) (SchedulePathingResult, error) {
		called = true
		return r21SchedulePathingReference(step)
	}); e == nil || called {
		t.Fatal("预算未在消费者前拒绝", e, called)
	}
}

// 物理0100寻路块信用不足时留待下一笔：已执行块清位，余块保留0100且本笔不再取，下一笔续做。
func TestScheduledPathingDeferredToNextPass(t *testing.T) {
	rect := [4]float32{-4096, -4096, 8192, 8192}
	s, snap, _ := r11ScheduledFixture(t)
	s = r11ScheduleMaintain(t, s, snap, rect).Next
	s = r21ScheduleChunk(r21ScheduleChunk(s, 5, 0x0100, true), 6, 0x0100, true)
	snap.Stamp = s.stamp
	var done []ChunkID
	calls := 0
	p, e := PrepareSchedulePathingConsumed(s, r11ScheduleInput(s, rect), snap, rlimits(), nil, func(step ScheduleExecution) (SchedulePathingResult, error) {
		calls++
		if !step.Deferrable {
			t.Fatal("物理寻路块未标可延后")
		}
		if calls > 1 {
			return SchedulePathingResult{Deferred: true}, nil
		}
		done = append(done, step.Chunk)
		return r21SchedulePathingReference(step)
	})
	if e != nil {
		t.Fatal(e)
	}
	left := ChunkID(5 + 6 - done[0])
	if calls != 2 || len(p.PathingChunks) != 1 || p.PathingChunks[0] != done[0] || pageGet(p.Next.schedule.chunks, uint32(done[0])).Dirty&0x0100 != 0 || pageGet(p.Next.schedule.chunks, uint32(left)).Dirty&0x0100 == 0 || !p.Next.PathingPending() {
		t.Fatal("延后块被计为已执行、丢0100或未停取后续块", calls, p.PathingChunks)
	}
	snap.Stamp = p.Next.stamp
	p, e = PrepareSchedulePathingConsumed(p.Next, r11ScheduleInput(p.Next, rect), snap, rlimits(), nil, r21SchedulePathingReference)
	if e != nil || len(p.PathingChunks) != 1 || p.PathingChunks[0] != left || pageGet(p.Next.schedule.chunks, uint32(left)).Dirty&0x0100 != 0 || p.Next.PathingPending() {
		t.Fatal("下一笔未续做延后块", e, p.PathingChunks)
	}
}

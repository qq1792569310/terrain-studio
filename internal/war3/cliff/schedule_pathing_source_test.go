package cliff

import (
	"encoding/binary"
	"errors"
	"reflect"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
)

func TestSchedulePathingReadSourceSnapshot(t *testing.T) {
	rect := [4]float32{-4096, -4096, 8192, 8192}
	for _, native := range []bool{false, true} {
		name := "作者页"
		if native {
			name = "Native和特殊来源"
		}
		t.Run(name, func(t *testing.T) {
			var s *State
			var snapshot GroundSnapshot
			if native {
				s, snapshot, _, _, _ = r15Cliff(t)
			} else {
				s, snapshot, _ = r11ScheduledFixture(t)
			}
			s = r11ScheduleMaintain(t, s, snapshot, rect).Next
			s = r21ScheduleChunk(r21ScheduleChunk(r21ScheduleChunk(s, 5, 0x8100, true), 6, 0x0105, true), 7, 0x0100, true)
			snapshot.Stamp, snapshot.View.Native = s.Info().GroundStamp, s.NativePoints()
			beforeInfo, beforeChunks := s.Info(), s.ScheduleChunks()
			p, held, expected := compareSchedulePathingReadPass(t, s, snapshot, 0)
			if len(held) != 4 {
				t.Fatal("夹具未覆盖三次物理寻路及一次Build前寻路", len(held))
			}
			for _, kind := range []ScheduleActionKind{ScheduleBuild, ScheduleHeight, ScheduleMaterial, ScheduleDiagnostic} {
				found := false
				for _, action := range p.Actions {
					found = found || action.Kind == kind
				}
				if !found {
					t.Fatal("夹具未到达完整阶段或反馈消费者", kind)
				}
			}

			// 沿公开作者入口继续改真实点、表及Native根，已保留的来源仍与旧完整阶段相同。
			id := PointID(8*17 + 8)
			before, err := p.Next.ProjectAuthorPoint(id, [7]byte{255, 255, 255, 255, 255, 255, 255})
			if err != nil {
				t.Fatal(err)
			}
			after := before
			binary.LittleEndian.PutUint16(after[:2], binary.LittleEndian.Uint16(before[:2])+1)
			authorSnapshot := snapshot
			authorSnapshot.Stamp, authorSnapshot.View.Native = p.Next.Info().GroundStamp, p.Next.NativePoints()
			authorSnapshot.View.Patch = map[uint32][7]byte{uint32(id): after}
			work := TopologyWork{TraceKey: Key{20, 1}, HeightChunks: []ChunkID{5}}
			if native {
				r, e := p.Next.NativePoints().Record(uint32(id))
				if e != nil {
					t.Fatal(e)
				}
				n, e := p.Next.NativePoints().Apply([]water.NativePointWrite{{SourceSlot: uint32(id), TargetSlot: uint32(id), Before: r, After: water.EncodeNativeAuthor(r, after)}}, water.NativePointLimits{MaxWorkSteps: 1 << 24})
				if e != nil {
					t.Fatal(e)
				}
				authorSnapshot.View.Native, authorSnapshot.View.Patch = n.Next, nil
			} else {
				work.GroundIDs = append(p.Next.GroundIDs(), FourCC{'L', 'g', 'r', 's'})
			}
			nextStamp := authorSnapshot.Stamp
			nextStamp.Revision++
			author, _, err := PrepareAuthor(p.Next, TopologyInput{UpdateInput: UpdateInput{Before: authorSnapshot, Next: nextStamp, Changes: []PointChange{{Index: id, Before: before, After: after}}, Limits: rlimits()}, Catalog: p.Next.TopologyCatalog(), Layers: p.Next.LayerState(), Work: work}, p.After.Order+1)
			if err != nil {
				t.Fatal("后继作者夹具未到达来源变更", err)
			}
			if author.After().AuthorKey() == p.Next.AuthorKey() || !native && author.After().PaletteKey() == p.Next.PaletteKey() || native && author.After().NativePoints().Info().Key == p.Next.NativePoints().Info().Key {
				t.Fatal("后继作者未实际更换作者、表或Native来源")
			}
			authorSnapshot.Stamp, authorSnapshot.View.Native = author.After().Info().GroundStamp, author.After().NativePoints()
			authorSnapshot.View.Points = append([][7]byte(nil), snapshot.View.Points...)
			authorSnapshot.View.Points[id] = after
			authorSnapshot.View.Patch = nil
			compareSchedulePathingReadPass(t, author.After(), authorSnapshot, 0)
			for i, source := range held {
				compareSchedulePathingSources(t, source, expected[i])
			}
			if s.Info() != beforeInfo || !reflect.DeepEqual(s.ScheduleChunks(), beforeChunks) {
				t.Fatal("维护或后继作者写穿旧root")
			}

			if native {
				// 来源：State.native持water.Apply的不可变根；仅在夹具替换读源，制造实际未知作者位。
				u := p.Next.Clone()
				r, err := u.NativePoints().Record(0)
				if err != nil {
					t.Fatal(err)
				}
				unknown := r
				unknown.KnownMask[0] &^= 1
				n, err := u.NativePoints().Apply([]water.NativePointWrite{{SourceSlot: 0, TargetSlot: 0, Before: r, After: unknown}}, water.NativePointLimits{MaxWorkSteps: 1 << 24})
				if err != nil {
					t.Fatal(err)
				}
				u.native = n.Next
				u.seal()
				u = r21ScheduleChunk(u, 5, 0x0100, true)
				snapshot.Stamp, snapshot.View.Native = u.Info().GroundStamp, u.NativePoints()
				info, chunks := u.Info(), u.ScheduleChunks()
				var reference *State
				_, oldErr := PrepareScheduleMarkerConsumed(u, r11ScheduleInput(u, rect), snapshot, rlimits(), nil, func(step ScheduleExecution) (SchedulePathingResult, error) {
					reference = step.Surface
					_, e := step.Surface.ProjectAuthorPoint(0, [7]byte{1})
					return SchedulePathingResult{}, e
				}, nil)
				_, newErr := PrepareScheduleMarkerReadConsumed(u, r11ScheduleInput(u, rect), snapshot, rlimits(), nil, func(step SchedulePathingReadExecution) (SchedulePathingResult, error) {
					compareSchedulePathingSources(t, step.Source, reference)
					_, e := step.Source.ProjectAuthorPoint(0, [7]byte{1})
					return SchedulePathingResult{}, e
				})
				if !errors.Is(oldErr, water.ErrNativePointUnknown) || !reflect.DeepEqual(oldErr, newErr) || u.Info() != info || !reflect.DeepEqual(u.ScheduleChunks(), chunks) {
					t.Fatal("未知位错误或失败旧root改变", oldErr, newErr)
				}
			}
		})
	}

	t.Run("延期和失败旧root", func(t *testing.T) {
		s, snapshot, _ := r11ScheduledFixture(t)
		s = r11ScheduleMaintain(t, s, snapshot, rect).Next
		s = r21ScheduleChunk(r21ScheduleChunk(r21ScheduleChunk(s, 5, 0x0100, true), 6, 0x0100, true), 7, 0x0100, true)
		snapshot.Stamp = s.Info().GroundStamp
		p, held, expected := compareSchedulePathingReadPass(t, s, snapshot, 2)
		if len(held) != 2 || len(p.PathingChunks) != 1 || !p.Next.PathingPending() {
			t.Fatal("Deferred未在原回调位置停取后续物理块")
		}
		snapshot.Stamp = p.Next.Info().GroundStamp
		next, _, _ := compareSchedulePathingReadPass(t, p.Next, snapshot, 0)
		if len(next.PathingChunks) != 2 || next.Next.PathingPending() {
			t.Fatal("后继维护未继续Deferred块")
		}
		for i, source := range held {
			compareSchedulePathingSources(t, source, expected[i])
		}

		stop := errors.New("受控只读寻路失败")
		for _, tc := range []struct {
			name string
			call func(bool) (SchedulePathingResult, error)
		}{
			{"缺消费者", nil},
			{"同步错误", func(bool) (SchedulePathingResult, error) { return SchedulePathingResult{}, stop }},
			{"访问超界", func(bool) (SchedulePathingResult, error) { return SchedulePathingResult{VisitedCells: 257}, nil }},
			{"空域变更", func(bool) (SchedulePathingResult, error) { return SchedulePathingResult{Selector1Changed: true}, nil }},
			{"Build前不得延期", func(deferrable bool) (SchedulePathingResult, error) {
				return SchedulePathingResult{VisitedCells: 256, Deferred: !deferrable}, nil
			}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				before := r21ScheduleChunk(s, 5, 0x8100, true)
				info, chunks := before.Info(), before.ScheduleChunks()
				var oldConsume SchedulePathingConsumer
				var readConsume SchedulePathingReadConsumer
				if tc.call != nil {
					oldConsume = func(step ScheduleExecution) (SchedulePathingResult, error) { return tc.call(step.Deferrable) }
					readConsume = func(step SchedulePathingReadExecution) (SchedulePathingResult, error) {
						return tc.call(step.Deferrable)
					}
				}
				old, oldErr := PrepareScheduleMarkerConsumed(before, r11ScheduleInput(before, rect), snapshot, rlimits(), nil, oldConsume, nil)
				got, newErr := PrepareScheduleMarkerReadConsumed(before, r11ScheduleInput(before, rect), snapshot, rlimits(), nil, readConsume)
				if oldErr == nil || !reflect.DeepEqual(oldErr, newErr) || old.Next != nil || got.Next != nil || before.Info() != info || !reflect.DeepEqual(before.ScheduleChunks(), chunks) {
					t.Fatal("失败反馈或旧root与原入口不符", oldErr, newErr)
				}
			})
		}
	})
}

func compareSchedulePathingReadPass(t *testing.T, before *State, snapshot GroundSnapshot, deferAt int) (SchedulePatch, []SchedulePathingSource, []*State) {
	t.Helper()
	in := r11ScheduleInput(before, [4]float32{-4096, -4096, 8192, 8192})
	var calls []ScheduleExecution
	var results []SchedulePathingResult
	var expected []*State
	old, err := PrepareScheduleMarkerConsumed(before, in, snapshot, rlimits(), func(step ScheduleExecution) error {
		calls = append(calls, step)
		return nil
	}, func(step ScheduleExecution) (SchedulePathingResult, error) {
		calls = append(calls, step)
		feedback, e := r21SchedulePathingReference(step)
		feedback.Selector1Changed = len(results)%2 == 0
		if deferAt == len(results)+1 {
			feedback = SchedulePathingResult{Deferred: true}
		}
		results = append(results, feedback)
		expected = append(expected, step.Surface)
		return feedback, e
	}, nil)
	if err != nil {
		t.Fatal("旧完整路径未到达对照断言", err)
	}
	index := 0
	var held []SchedulePathingSource
	checkCall := func(kind ScheduleActionKind, id ChunkID, deferrable bool) ScheduleExecution {
		t.Helper()
		if index >= len(calls) || calls[index].Kind != kind || calls[index].Chunk != id || calls[index].Deferrable != deferrable {
			t.Fatal("实际回调顺序、块或延期资格改变", index, kind, id, deferrable)
		}
		step := calls[index]
		index++
		return step
	}
	got, err := PrepareScheduleMarkerReadConsumed(before, in, snapshot, rlimits(), func(step ScheduleExecution) error {
		want := checkCall(step.Kind, step.Chunk, step.Deferrable)
		if step.Surface.Info() != want.Surface.Info() || step.Surface.ScheduleInfo() != want.Surface.ScheduleInfo() {
			t.Fatal("其它完整阶段的身份或冻结内容改变", step.Kind, step.Chunk)
		}
		compareSchedulePathingSources(t, step.Surface, want.Surface)
		return nil
	}, func(step SchedulePathingReadExecution) (SchedulePathingResult, error) {
		want := checkCall(SchedulePathing, step.Chunk, step.Deferrable)
		if _, exposesState := step.Source.(interface{ Info() StateInfo }); exposesState {
			t.Fatal("只读来源泄露完整State身份")
		}
		compareSchedulePathingSources(t, step.Source, want.Surface)
		feedback := results[len(held)]
		held = append(held, step.Source)
		return feedback, nil
	})
	if err != nil || index != len(calls) || len(held) == 0 || len(held) != len(expected) {
		t.Fatal("只读路径未完成同次真实回调", err, index, len(calls), len(held))
	}
	if got.Next.Info() != old.Next.Info() || got.Next.ScheduleInfo() != old.Next.ScheduleInfo() || got.Next.NativeTileQueryInfo() != old.Next.NativeTileQueryInfo() || !reflect.DeepEqual(got.Next.ScheduleChunks(), old.Next.ScheduleChunks()) {
		t.Fatal("最终State、调度/来源/Scope身份或dirty改变")
	}
	compareSchedulePathingSources(t, got.Next, old.Next)
	a, b := got, old
	a.Next, b.Next, a.Surface.Next, b.Surface.Next = nil, nil, nil, nil
	// 实际复制与分配可下降，不把旧完整冻结的成本锁为输出合同。
	a.CopiedBytes, a.AllocatedBytes, a.PeakBytes, a.RetainedBytes, a.Surface.CopiedBytes = 0, 0, 0, 0, 0
	b.CopiedBytes, b.AllocatedBytes, b.PeakBytes, b.RetainedBytes, b.Surface.CopiedBytes = 0, 0, 0, 0, 0
	if !reflect.DeepEqual(a, b) {
		t.Fatal("action、阶段输出或反馈清位与旧路径不同")
	}
	for i, source := range held {
		compareSchedulePathingSources(t, source, expected[i])
	}
	return got, held, expected
}

func compareSchedulePathingSources(t *testing.T, got, want SchedulePathingSource) {
	t.Helper()
	if got == nil || want == nil || got.Layout().Info() != want.Layout().Info() || got.AuthorKey() != want.AuthorKey() || got.PaletteKey() != want.PaletteKey() || got.RuntimeGroundCount() != want.RuntimeGroundCount() || got.SpecialRuntime() != want.SpecialRuntime() {
		t.Fatal("作者、表、布局或特殊来源读面不同")
	}
	for i := uint32(0); i <= want.RuntimeGroundCount(); i++ {
		a, ea := got.RuntimeGround(i)
		b, eb := want.RuntimeGround(i)
		if a != b || !reflect.DeepEqual(ea, eb) {
			t.Fatal("表内容或原越界错误改变", i, ea, eb)
		}
	}
	n, old := got.NativePoints(), want.NativePoints()
	if (n == nil) != (old == nil) || n != nil && n.Info() != old.Info() {
		t.Fatal("Native来源、已知位或内容键改变")
	}
	g := want.Layout().Info()
	for id := uint32(0); id <= g.Width*g.Height; id++ {
		for _, mask := range [][7]byte{{255, 63, 0, 0, 255, 0, 15}, {0, 0, 255, 63}, {255, 255, 255, 255, 255, 255, 255}} {
			a, ea := got.ProjectAuthorPoint(PointID(id), mask)
			b, eb := want.ProjectAuthorPoint(PointID(id), mask)
			if a != b || !reflect.DeepEqual(ea, eb) {
				t.Fatal("作者投影或原已知位/越界错误改变", id, mask, ea, eb)
			}
		}
		if n != nil {
			a, ea := n.Record(id)
			b, eb := old.Record(id)
			if a != b || !reflect.DeepEqual(ea, eb) {
				t.Fatal("Native记录或原错误改变", id, ea, eb)
			}
		}
	}
}

package editdoc

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"terrainstudiokaijuv3/internal/war3/doo"
	"testing"
	"unsafe"
)

type r24HistoryObserver struct {
	quotes []HistoryBudgetQuote
	deny   func(HistoryBudgetQuote) error
}

func r24HistoryDOODocument(t *testing.T) *Document {
	t.Helper()
	terrain, doodads := fixtureMembers(t, 17, 17, 0)
	d, err := newFromMembers(terrain, doodads, true, testOptions(OpenOptions{DocumentID: "r24-history-doo"}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	x0, y0 := d.terrain.CenterX, d.terrain.CenterY
	x1, y1 := x0+float32(d.terrain.Width-1)*128, y0+float32(d.terrain.Height-1)*128
	rules := PathingRules{
		DocID: d.id, Revision: d.revision, ID: "r24-history-doo-pathing",
		Bounds: [4][2]float32{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}},
		Ground: []GroundPathingRule{{ID: [4]byte{'L', 'd', 'r', 't'}, Buildable: 1, Walkable: 1, Flyable: 1}},
		// 这些合成对象明确约定原pathTex为none；仍经完整冷绑定验证对象资格。
		Placements: []PlacementPathingRule{
			{TypeID: [4]byte{'T', '0', '0', '1'}, Variation: 0, Kind: "doodad", Alive: nil},
			{TypeID: [4]byte{'T', '0', '0', '2'}, Variation: 0, Kind: "doodad", Alive: nil},
			{TypeID: [4]byte{'T', '0', '0', '3'}, Variation: 0, Kind: "doodad", Alive: nil},
		},
	}
	if err := d.BindPathingRules(rules); err != nil {
		t.Fatal(err)
	}
	return d
}

func r24BindHistory(t *testing.T, d *Document) *r24HistoryObserver {
	t.Helper()
	o := &r24HistoryObserver{}
	e := d.BindHistoryBudgetPolicy(d.id, d.revision, math.MaxUint64-1, func(q HistoryBudgetQuote) error {
		o.quotes = append(o.quotes, q)
		if o.deny != nil {
			return o.deny(q)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return o
}
func r24HistoryCall(t *testing.T, d *Document, o *r24HistoryObserver, f func() (ChangeSet, error)) ChangeSet {
	t.Helper()
	before, e := d.ReadHistoryBudgetSnapshot(d.id)
	if e != nil {
		t.Fatal(e)
	}
	start := len(o.quotes)
	c, e := f()
	if e != nil {
		t.Fatal(e)
	}
	after, e := d.ReadHistoryBudgetSnapshot(d.id)
	if e != nil {
		t.Fatal(e)
	}
	if c.Replayed {
		if len(o.quotes) != start || after != before {
			t.Fatal("memo重放执行预算或推进epoch")
		}
		return c
	}
	ordinal, peak, finals := uint64(0), before.HistoryManagedBytes, 0
	for _, q := range o.quotes[start:] {
		if q.Before != before.Costs || q.HBefore != before.HistoryManagedBytes || q.BeforeHistoryEpoch != before.HistoryEpoch || q.BaseRevision != before.Revision || q.Ordinal != ordinal+1 {
			t.Fatal("quote前态/序号不是真实同锁前驱", q, before)
		}
		ordinal = q.Ordinal
		if q.Phase == HistoryBudgetGrowth {
			if q.HPeakAbsolute <= peak {
				t.Fatal("Growth没有严格升高水位")
			}
			peak = q.HPeakAbsolute
			continue
		}
		if q.Phase != HistoryBudgetFinal {
			t.Fatal("未知phase")
		}
		finals++
		if q.HPeakAbsolute < peak || q.After != after.Costs || q.HAfter != after.HistoryManagedBytes || q.EndLeaseAfter != after.HistoryTransferLeaseBytes || q.AfterHistoryEpoch != after.HistoryEpoch || q.Revision != after.Revision {
			t.Fatal("Final不是实际成功后态", q, after)
		}
	}
	if finals != 1 || after.HistoryEpoch != before.HistoryEpoch+1 {
		t.Fatal("fresh命令Final/epoch不是一次", finals, before, after)
	}
	if after.HistoryTransferLeaseBytes > after.HistoryManagedBytes {
		t.Fatal("租约在Managed外重复收费")
	}
	actual, e := historyStorageBytes(historyStorageView{entries: d.history, directory: d.history, stroke: d.stroke, lease: after.HistoryTransferLeaseBytes}, nil)
	if e != nil || actual != after.HistoryManagedBytes {
		t.Fatal("缓存没有跟随真实持有状态", actual, after, e)
	}
	return c
}

func TestR24HistoryStorageAllAuthorsAndRedoCapacity(t *testing.T) {
	t.Run("原始高度Redo分支与旧CAS重放", func(t *testing.T) {
		d := r11ScaleDocument(t, 17)
		o := r24BindHistory(t, d)
		apply := func(id string, x int) ChangeSet {
			return r24HistoryCall(t, d, o, func() (ChangeSet, error) {
				return d.Apply(command(d, id), Edit{Height: []HeightEdit{{Rect: [4]int{x, 8, x, 8}, DeltaRaw: 1}}})
			})
		}
		apply("first", 8)
		apply("second", 9)
		stored, _ := d.ReadHistoryBudgetSnapshot(d.id)
		r24HistoryCall(t, d, o, func() (ChangeSet, error) { return d.Undo(command(d, "undo")) })
		undone, _ := d.ReadHistoryBudgetSnapshot(d.id)
		if undone.HistoryManagedBytes != stored.HistoryManagedBytes {
			t.Fatal("Undo释放了仍可Redo的正文")
		}
		apply("branch", 10)
		if d.cursor != 2 || len(d.history) != 2 || len(d.history[1].points) != 1 || d.history[1].points[0].X != 10 {
			t.Fatal("分支没有保旧prefix及真实新条目")
		}
		meta := command(d, "memo-noop")
		edit := Edit{}
		r24HistoryCall(t, d, o, func() (ChangeSet, error) { return d.Apply(meta, edit) })
		apply("advance", 11)
		o.deny = func(HistoryBudgetQuote) error { return ErrHistoryAdmissionBusy }
		r := r24HistoryCall(t, d, o, func() (ChangeSet, error) { return d.Apply(meta, edit) })
		if !r.Replayed {
			t.Fatal("旧CAS合法memo被改成CAS拒绝")
		}
	})
	t.Run("无Plan普通摆放", func(t *testing.T) {
		d := r24HistoryDOODocument(t)
		o := r24BindHistory(t, d)
		c := r24HistoryCall(t, d, o, func() (ChangeSet, error) {
			return d.Apply(command(d, "add"), Edit{Add: []PlacementSpec{{TypeID: [4]byte{'T', '0', '0', '1'}, Scale: [3]float32{1, 1, 1}, Life: 255}}})
		})
		if c.Terrain != nil || len(c.Added) != 1 || len(d.history[0].added) != 1 || len(d.history[0].events) != 1 {
			t.Fatal("DOO-only没有真实入栈或伪造Plan")
		}
		h := c.Added[0].Handle
		r24HistoryCall(t, d, o, func() (ChangeSet, error) {
			return d.Apply(command(d, "update"), Edit{Update: []PlacementTransform{{Handle: h, Position: [3]float32{128, 128, 0}, Scale: [3]float32{1, 1, 1}}}})
		})
		r24HistoryCall(t, d, o, func() (ChangeSet, error) { return d.Apply(command(d, "remove"), Edit{Remove: []Handle{h}}) })
		if len(d.history[1].updated) != 1 || len(d.history[2].removed) != 1 {
			t.Fatal("对象变换/移除正文未计入真实历史")
		}
		r24HistoryCall(t, d, o, func() (ChangeSet, error) { return d.Undo(command(d, "undo-object")) })
		r24HistoryCall(t, d, o, func() (ChangeSet, error) { return d.Redo(command(d, "redo-object")) })
	})
	for _, tool := range []BrushTool{BrushRaise, BrushLower, BrushPlateau, BrushNoise, BrushSmooth, BrushTexture, BrushBlight, BrushCliff, BrushRamp, BrushDeep, BrushShallow} {
		t.Run(string(tool), func(t *testing.T) {
			d := waterDoc(t)
			o := r24BindHistory(t, d)
			id := "history-" + string(tool)
			b := BrushBegin{StrokeID: id, Tool: tool, RulesID: d.brushRules.ID, Size: 2, Shape: BrushSquare}
			switch tool {
			case BrushTexture:
				b.Texture = &TextureBrush{GroundID: d.terrain.GroundIDs[0], Variation: 0}
			case BrushCliff:
				b.Cliff = &CliffBrush{CliffID: d.terrain.CliffIDs[0], Operation: CliffRaiseOne}
			case BrushRamp:
				b.Size = 0
				b.Shape = ""
				b.Ramp = &RampBrush{Entry: RampNative}
			case BrushDeep, BrushShallow:
				b.Water = &WaterBrush{CliffID: d.terrain.CliffIDs[0]}
			}
			r24HistoryCall(t, d, o, func() (ChangeSet, error) { r, e := d.BeginBrush(command(d, id+"-begin"), b); return r.Change, e })
			r24HistoryCall(t, d, o, func() (ChangeSet, error) {
				r, e := d.StampBrush(command(d, id+"-stamp"), BrushStamp{StrokeID: id, Sequence: 1, World: pointWorld(d, 8, 8)})
				return r.Change, e
			})
			r24HistoryCall(t, d, o, func() (ChangeSet, error) {
				r, e := d.EndBrush(command(d, id+"-end"), BrushEnd{StrokeID: id, LastSequence: 1, Cancelled: true})
				return r.Change, e
			})
			if d.stroke != nil {
				t.Fatal("取消End未释放活动owner")
			}
			if d.cursor > 0 {
				r24HistoryCall(t, d, o, func() (ChangeSet, error) { return d.Undo(command(d, id+"-undo")) })
				r24HistoryCall(t, d, o, func() (ChangeSet, error) { return d.Redo(command(d, id+"-redo")) })
			}
		})
	}
	t.Run("特殊原语树与清退", func(t *testing.T) {
		d, _ := r15Doc(t, []doo.SpecialDoodad{{TypeID: [4]byte{'C', '0', '0', '1'}, X: 8, Y: 8}})
		o := r24BindHistory(t, d)
		r24HistoryCall(t, d, o, func() (ChangeSet, error) {
			return d.ApplySpecial(command(d, "special"), SpecialEdit{Steps: []SpecialStep{r15Place([4]byte{'C', '0', '0', '3'}, 8, 8)}})
		})
		if d.history[d.cursor-1].special == nil {
			t.Fatal("显式special没有原语树")
		}
		r24HistoryCall(t, d, o, func() (ChangeSet, error) { return d.Undo(command(d, "special-undo")) })
		r24HistoryCall(t, d, o, func() (ChangeSet, error) { return d.Redo(command(d, "special-redo")) })
	})
}

func TestR24HistoryEndTransferLeaseAndAtomicRetry(t *testing.T) {
	t.Run("绑定与快照拒绝", func(t *testing.T) {
		x := fixtureDocument(t, 3, 3, 0, OpenOptions{})
		if _, e := x.ReadHistoryBudgetSnapshot("other"); !errors.Is(e, ErrRevisionConflict) {
			t.Fatal("跨Doc快照未拒绝", e)
		}
		allow := func(HistoryBudgetQuote) error { return nil }
		if e := x.BindHistoryBudgetPolicy(x.id, x.revision+1, 1024, allow); !errors.Is(e, ErrRevisionConflict) {
			t.Fatal("错版本绑定未拒绝", e)
		}
		for _, k := range []uint64{0, math.MaxUint64} {
			if e := x.BindHistoryBudgetPolicy(x.id, x.revision, k, allow); !errors.Is(e, ErrInvalidEdit) {
				t.Fatal("非法K未拒绝", e)
			}
		}
		if e := x.BindHistoryBudgetPolicy(x.id, x.revision, 1024, nil); !errors.Is(e, ErrInvalidEdit) {
			t.Fatal("nil policy未拒绝", e)
		}
		if e := x.BindHistoryBudgetPolicy(x.id, x.revision, math.MaxUint64-1, allow); e != nil {
			t.Fatal(e)
		}
		if e := x.BindHistoryBudgetPolicy(x.id, x.revision, 1024, allow); !errors.Is(e, ErrInvalidEdit) {
			t.Fatal("重复绑定未拒绝", e)
		}
		if e := x.Close(); e != nil {
			t.Fatal(e)
		}
		if _, e := x.ReadHistoryBudgetSnapshot(x.id); !errors.Is(e, ErrClosed) {
			t.Fatal("关闭后快照未拒绝", e)
		}
	})
	d := waterDoc(t)
	o := r24BindHistory(t, d)
	begin := BrushBegin{StrokeID: "lease", Tool: BrushRaise, RulesID: d.brushRules.ID, Size: 1, Shape: BrushSquare}
	r24HistoryCall(t, d, o, func() (ChangeSet, error) { r, e := d.BeginBrush(command(d, "lease-begin"), begin); return r.Change, e })
	stampMeta := command(d, "lease-stamp")
	stamp := BrushStamp{StrokeID: "lease", Sequence: 1, World: pointWorld(d, 8, 8)}
	before, _ := d.ReadHistoryBudgetSnapshot(d.id)
	state, raw, phase := d.State(), r8Points(t, d), r8PeekRandom(t, d.random)
	o.deny = func(q HistoryBudgetQuote) error {
		if q.Mutation == HistoryBudgetStamp && q.Phase == HistoryBudgetFinal && q.EndLeaseAfter > 0 {
			return ErrHistoryBudget
		}
		return nil
	}
	if _, e := d.StampBrush(stampMeta, stamp); !errors.Is(e, ErrHistoryBudget) {
		t.Fatal("未在Stamp拒绝未保障End", e)
	}
	after, _ := d.ReadHistoryBudgetSnapshot(d.id)
	if after != before || d.State() != state || !bytes.Equal(raw, r8Points(t, d)) || phase != r8PeekRandom(t, d.random) || d.stroke.sequence != 0 {
		t.Fatal("Stamp拒绝改变作者/缓存/随机/序号")
	}
	if _, ok := d.memos[stampMeta.CommandID]; ok {
		t.Fatal("失败抢占memo")
	}
	o.deny = nil
	r24HistoryCall(t, d, o, func() (ChangeSet, error) { r, e := d.StampBrush(stampMeta, stamp); return r.Change, e })
	before, _ = d.ReadHistoryBudgetSnapshot(d.id)
	minimum := uint64(len(d.stroke.points))*(uint64(unsafe.Sizeof(TerrainPointChange{}))+uint64(unsafe.Sizeof(int(0)))) + uint64(len(d.stroke.nativeRecords))*(uint64(nativeHistoryRecordBytes)+uint64(unsafe.Sizeof(int(0))))
	if before.HistoryTransferLeaseBytes < minimum || before.HistoryTransferLeaseBytes == 0 {
		t.Fatal("租约没有覆盖目标切片与排序目录", before, minimum)
	}
	endMeta := command(d, "lease-end")
	end := BrushEnd{StrokeID: "lease", LastSequence: 1, Cancelled: true}
	active := d.stroke
	state, raw, phase = d.State(), r8Points(t, d), r8PeekRandom(t, d.random)
	o.deny = func(q HistoryBudgetQuote) error {
		if q.Mutation == HistoryBudgetEnd && q.Phase == HistoryBudgetFinal {
			return ErrHistoryAdmissionBusy
		}
		return nil
	}
	start := len(o.quotes)
	if _, e := d.EndBrush(endMeta, end); !errors.Is(e, ErrHistoryAdmissionBusy) {
		t.Fatal("End Final拒绝未传播", e)
	}
	after, _ = d.ReadHistoryBudgetSnapshot(d.id)
	if after != before || d.stroke != active || d.State() != state || !bytes.Equal(raw, r8Points(t, d)) || phase != r8PeekRandom(t, d.random) {
		t.Fatal("End失败丢已提交stroke/租约")
	}
	for _, q := range o.quotes[start:] {
		if q.HPeakAbsolute > before.HistoryManagedBytes {
			t.Fatal("End兑换又收相同租约", q)
		}
	}
	o.deny = nil
	r24HistoryCall(t, d, o, func() (ChangeSet, error) { r, e := d.EndBrush(endMeta, end); return r.Change, e })
	sealed, _ := d.ReadHistoryBudgetSnapshot(d.id)
	if sealed.HistoryTransferLeaseBytes != 0 || d.stroke != nil || len(d.history) != 1 {
		t.Fatal("End成功没有转存/退租约")
	}
	for _, redo := range []bool{false, true} {
		r24HistoryCall(t, d, o, func() (ChangeSet, error) {
			if redo {
				return d.Redo(command(d, "lease-redo"))
			}
			return d.Undo(command(d, "lease-undo"))
		})
	}
	if d.historyUsed != d.history[0].cost {
		t.Fatal("storage修复改变逻辑quota")
	}
	t.Run("Begin增长忙与代次溢出", func(t *testing.T) {
		x := waterDoc(t)
		watch := r24BindHistory(t, x)
		snap, _ := x.ReadHistoryBudgetSnapshot(x.id)
		watch.deny = func(HistoryBudgetQuote) error { return ErrHistoryAdmissionBusy }
		meta := command(x, "busy-begin")
		if _, e := x.BeginBrush(meta, BrushBegin{StrokeID: "busy", Tool: BrushNoise, RulesID: x.brushRules.ID, Size: 1, Shape: BrushSquare}); !errors.Is(e, ErrHistoryAdmissionBusy) {
			t.Fatal(e)
		}
		got, _ := x.ReadHistoryBudgetSnapshot(x.id)
		if got != snap || x.stroke != nil {
			t.Fatal("Growth忙安装了活动状态")
		}
		watch.deny = nil
		x.historyBudget.epoch = math.MaxUint64
		if _, e := x.Apply(command(x, fmt.Sprint("overflow")), Edit{}); !errors.Is(e, ErrHistoryBudget) {
			t.Fatal("epoch溢出未在commit前拒绝", e)
		}
	})
	for _, operation := range []string{"begin", "raw", "doo", "undo", "redo", "stamp", "special"} {
		t.Run("原策略拒绝不发Final-"+operation, func(t *testing.T) {
			var x *Document
			if operation == "special" {
				x, _ = r15Doc(t, nil)
			} else if operation == "doo" {
				x = r24HistoryDOODocument(t)
			} else {
				x = waterDoc(t)
			}
			watch := r24BindHistory(t, x)
			if operation == "undo" || operation == "redo" {
				r24HistoryCall(t, x, watch, func() (ChangeSet, error) {
					return x.Apply(command(x, "policy-seed"), Edit{Height: []HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 1}}})
				})
				if operation == "redo" {
					r24HistoryCall(t, x, watch, func() (ChangeSet, error) { return x.Undo(command(x, "policy-seed-undo")) })
				}
			}
			b := BrushBegin{StrokeID: "policy-stroke", Tool: BrushNoise, Size: 2, Shape: BrushSquare, RulesID: ""}
			if x.brushRules != nil {
				b.RulesID = x.brushRules.ID
			}
			if operation == "stamp" {
				r24HistoryCall(t, x, watch, func() (ChangeSet, error) {
					r, e := x.BeginBrush(command(x, "policy-stroke-begin"), b)
					return r.Change, e
				})
			}
			meta := command(x, "policy-retry")
			invoke := func() (ChangeSet, error) {
				switch operation {
				case "begin":
					r, e := x.BeginBrush(meta, b)
					return r.Change, e
				case "stamp":
					r, e := x.StampBrush(meta, BrushStamp{StrokeID: b.StrokeID, Sequence: 1, World: pointWorld(x, 8, 8)})
					return r.Change, e
				case "undo":
					return x.Undo(meta)
				case "redo":
					return x.Redo(meta)
				case "special":
					return x.ApplySpecial(meta, SpecialEdit{Steps: []SpecialStep{r15Place([4]byte{'C', '0', '0', '1'}, 8, 8)}})
				case "doo":
					return x.Apply(meta, Edit{Add: []PlacementSpec{{TypeID: [4]byte{'T', '0', '0', '3'}, Scale: [3]float32{1, 1, 1}, Life: 255}}})
				default:
					return x.Apply(meta, Edit{Height: []HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 1}}})
				}
			}
			cause := errors.New("原作者政策拒绝")
			calls := 0
			checkProjected := func() {
				calls++
				a := x.historyAttempt
				if a == nil || !a.projected || a.final {
					t.Fatal("原政策没有位于完整后态规划与Final之间")
				}
			}
			terrainPolicy, placementPolicy := x.terrainPolicy, x.placementPolicy
			if operation == "doo" {
				x.placementPolicy = func(PlacementIntent) error { checkProjected(); return cause }
			} else {
				x.terrainPolicy = func(in TerrainIntent) error {
					checkProjected()
					if in.Terrain != nil && in.Terrain.BudgetAfterCosts().DocumentOwnedBytes < x.historyAttempt.finalManaged {
						t.Fatal("原政策未看到重封H后态")
					}
					return cause
				}
			}
			before, _ := x.ReadHistoryBudgetSnapshot(x.id)
			state, raw, cursor, count, native, stroke := x.State(), r8Points(t, x), x.cursor, len(x.history), x.nativePoints, x.stroke
			var random uint32
			if x.random != nil {
				random = r8PeekRandom(t, x.random)
			}
			start := len(watch.quotes)
			if _, e := invoke(); !errors.Is(e, cause) {
				t.Fatal("原策略拒绝未传播", operation, e)
			}
			if calls != 1 {
				t.Fatal("原政策没有且仅调用一次", operation, calls)
			}
			for _, q := range watch.quotes[start:] {
				if q.Phase == HistoryBudgetFinal {
					t.Fatal("原政策拒绝前已发Final", operation, q)
				}
			}
			after, _ := x.ReadHistoryBudgetSnapshot(x.id)
			if after != before || x.State() != state || !bytes.Equal(raw, r8Points(t, x)) || x.cursor != cursor || len(x.history) != count || x.nativePoints != native || x.stroke != stroke {
				t.Fatal("原策略拒绝安装persistent状态", operation)
			}
			if x.random != nil && r8PeekRandom(t, x.random) != random {
				t.Fatal("原策略拒绝消耗随机", operation)
			}
			if _, exists := x.memos[meta.CommandID]; exists {
				t.Fatal("原策略拒绝抢占memo", operation)
			}
			x.terrainPolicy, x.placementPolicy = terrainPolicy, placementPolicy
			r24HistoryCall(t, x, watch, invoke)
		})
	}
	for _, operation := range []string{"raw", "doo", "undo", "redo", "special"} {
		for _, rejectPhase := range []HistoryBudgetPhase{HistoryBudgetGrowth, HistoryBudgetFinal} {
			t.Run(fmt.Sprintf("原子拒绝-%s-%d", operation, rejectPhase), func(t *testing.T) {
				var x *Document
				if operation == "special" {
					x, _ = r15Doc(t, nil)
				} else if operation == "doo" {
					x = r24HistoryDOODocument(t)
				} else {
					x = r11ScaleDocument(t, 17)
				}
				watch := r24BindHistory(t, x)
				if operation == "undo" || operation == "redo" {
					r24HistoryCall(t, x, watch, func() (ChangeSet, error) {
						return x.Apply(command(x, "seed"), Edit{Height: []HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 1}}})
					})
					if operation == "redo" {
						r24HistoryCall(t, x, watch, func() (ChangeSet, error) { return x.Undo(command(x, "seed-undo")) })
					}
				}
				meta := command(x, "atomic-retry")
				invoke := func() (ChangeSet, error) {
					switch operation {
					case "undo":
						return x.Undo(meta)
					case "redo":
						return x.Redo(meta)
					case "special":
						return x.ApplySpecial(meta, SpecialEdit{Steps: []SpecialStep{r15Place([4]byte{'C', '0', '0', '1'}, 8, 8)}})
					case "doo":
						return x.Apply(meta, Edit{Add: []PlacementSpec{{TypeID: [4]byte{'T', '0', '0', '2'}, Scale: [3]float32{1, 1, 1}, Life: 255}}})
					default:
						return x.Apply(meta, Edit{Height: []HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 1}}})
					}
				}
				watch.deny = func(q HistoryBudgetQuote) error {
					if q.Phase == rejectPhase {
						return ErrHistoryAdmissionBusy
					}
					return nil
				}
				before, _ := x.ReadHistoryBudgetSnapshot(x.id)
				state, raw, cursor, count, native := x.State(), r8Points(t, x), x.cursor, len(x.history), x.nativePoints
				var random uint64
				if x.random != nil {
					random = uint64(r8PeekRandom(t, x.random))
				}
				if _, e := invoke(); !errors.Is(e, ErrHistoryAdmissionBusy) {
					t.Fatal("历史guard拒绝未传播", operation, rejectPhase, e)
				}
				after, _ := x.ReadHistoryBudgetSnapshot(x.id)
				if after != before || x.State() != state || !bytes.Equal(raw, r8Points(t, x)) || x.cursor != cursor || len(x.history) != count || x.nativePoints != native {
					t.Fatal("历史拒绝改变真实作者/历史/cache", operation, rejectPhase)
				}
				if x.random != nil && uint64(r8PeekRandom(t, x.random)) != random {
					t.Fatal("历史guard拒绝消耗随机")
				}
				if _, exists := x.memos[meta.CommandID]; exists {
					t.Fatal("历史guard拒绝抢占memo")
				}
				watch.deny = nil
				r24HistoryCall(t, x, watch, invoke)
			})
		}
	}
}

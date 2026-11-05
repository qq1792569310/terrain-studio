package editdoc

import (
	"bytes"
	"encoding/json"
	"errors"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
	"unsafe"
)

func TestR25CompositeForwardAtomicStagesAndLeafPolicies(t *testing.T) {
	d := waterDoc(t)
	before := d.State()
	native := d.nativePoints
	denied := errors.New("叶资格拒绝")
	r25Begin(t, d, "atomic", r25Nothing(RampNothing), 1)
	d.terrainPolicy = func(i TerrainIntent) error {
		if i.Terrain != nil {
			if e := i.Terrain.ValidateCompositeSeal(); e != nil {
				return e
			}
			return denied
		}
		return nil
	}
	meta := command(d, "atomic-stamp")
	req := BrushStamp{StrokeID: "atomic", Sequence: 1, World: r25World(d, 8, 8)}
	if _, e := d.StampBrush(meta, req); !errors.Is(e, denied) {
		t.Fatal("真实政策错误未原样传播", e)
	}
	if d.revision != before.Revision || d.nativePoints != native || d.stroke.sequence != 0 {
		t.Fatal("拒绝后安装了候选")
	}
	d.terrainPolicy = func(TerrainIntent) error { return nil }
	v, e := d.StampBrush(meta, req)
	if e != nil {
		t.Fatal(e)
	}
	p := v.Change.Terrain
	if e = p.ValidateCompositeSeal(); e != nil {
		t.Fatal(e)
	}
	// 正式helper在目录make/Many前就拒绝，不能先分配再借最终R补门。
	oldTrace := d.terrainRuntime.limits.MaxTraceBytes
	d.terrainRuntime.limits.MaxTraceBytes = 1
	allocs := testing.AllocsPerRun(10, func() {
		if _, e := d.sealTerrainNativeBudget(p, 0); e != ErrHistoryBudget {
			panic("分配前未按预算拒绝")
		}
	})
	d.terrainRuntime.limits.MaxTraceBytes = oldTrace
	if allocs != 0 {
		t.Fatal("不足信用时先分配Native目录/scratch", allocs)
	}
	if n := testing.AllocsPerRun(10, func() {
		if e := p.ValidateCompositeSeal(); e != nil {
			panic(e)
		}
	}); n != 0 {
		t.Fatal("预算前seal分配", n)
	}
	forged := *p
	forged.info.CommandID = "伪父"
	if forged.ValidateCompositeSeal() == nil {
		t.Fatal("失配父身份被接纳")
	}
	legacy := &TerrainPlan{info: TerrainPlanInfo{Kind: TerrainPlanHeightMaterial}}
	if legacy.ValidateCompositeSeal() != nil {
		t.Fatal("新增门拒绝旧计划")
	}
}

func TestR25CompositeHistoryReplaySealAndEndLease(t *testing.T) {
	d := waterDoc(t)
	watch := r24BindHistory(t, d)
	r25Begin(t, d, "stroke", r25Nothing(RampNothing), 1)
	v := r25Stamp(t, d, "stroke", 1, r25World(d, 7, 8), false)
	r25Stamp(t, d, "stroke", 2, r25World(d, 9, 8), false)
	if d.stroke.endHistoryCredit == 0 || d.stroke.compositeProof == nil {
		t.Fatal("活动来源或End租约缺失")
	}
	before, e := d.ReadHistoryBudgetSnapshot(d.id)
	if e != nil {
		t.Fatal(e)
	}
	active, surface, state := d.stroke, d.terrainRuntime.surface, d.State()
	native, raw, random := d.nativePoints, r8Points(t, d), r25ActualRandomState(t, d)
	proof := active.compositeProof
	endMeta := command(d, "stroke-end-retry")
	end := BrushEnd{StrokeID: "stroke", LastSequence: 2, Cancelled: true}
	watch.deny = func(q HistoryBudgetQuote) error {
		if q.Mutation == HistoryBudgetEnd && q.Phase == HistoryBudgetFinal {
			return ErrHistoryAdmissionBusy
		}
		return nil
	}
	start := len(watch.quotes)
	if _, e = d.EndBrush(endMeta, end); !errors.Is(e, ErrHistoryAdmissionBusy) {
		t.Fatal("组合End的Final拒绝未传播", e)
	}
	after, e := d.ReadHistoryBudgetSnapshot(d.id)
	if e != nil || after != before || d.stroke != active || d.nativePoints != native || d.terrainRuntime.surface != surface || d.State() != state || !bytes.Equal(raw, r8Points(t, d)) || r25ActualRandomState(t, d) != random || unsafe.SliceData(d.stroke.compositeProof) != unsafe.SliceData(proof) || d.stroke.sequence != 2 || len(d.history) != 0 {
		t.Fatal("组合End拒绝改动已提交作者/来源/租约/游标", e)
	}
	if _, ok := d.memos[endMeta.CommandID]; ok {
		t.Fatal("End拒绝抢占同命令memo")
	}
	finals := 0
	for _, q := range watch.quotes[start:] {
		if q.HPeakAbsolute > before.HistoryManagedBytes {
			t.Fatal("组合End转存没有兑换既有租约", q)
		}
		if q.Phase == HistoryBudgetFinal {
			finals++
		}
	}
	if finals != 1 {
		t.Fatal("未抵达唯一End Final拒绝门", finals)
	}
	watch.deny = nil
	var ended BrushReceipt
	r24HistoryCall(t, d, watch, func() (ChangeSet, error) {
		var err error
		ended, err = d.EndBrush(endMeta, end)
		return ended.Change, err
	})
	if !ended.Ended || !ended.Cancelled || d.stroke != nil {
		t.Fatal("同命令重试没有真正封存取消笔画")
	}
	if len(d.history) != 1 || d.history[0].composite == nil {
		t.Fatal("取消未封一条真实history")
	}
	sealed, e := d.ReadHistoryBudgetSnapshot(d.id)
	if e != nil || sealed.HistoryTransferLeaseBytes != 0 || unsafe.SliceData(d.history[0].composite.points) != unsafe.SliceData(proof) {
		t.Fatal("End没有转移原来源正文并退还租约", e)
	}
	r24HistoryCall(t, d, watch, func() (ChangeSet, error) {
		r, err := d.EndBrush(endMeta, end)
		if err == nil && (!r.Ended || !r.Cancelled || !r.Change.Replayed || r.Change.Terrain != nil) {
			t.Fatal("End memo重新封存或丢失回执")
		}
		return r.Change, err
	})
	for _, redo := range []bool{false, true} {
		meta := command(d, map[bool]string{false: "undo", true: "redo"}[redo])
		var got ChangeSet
		var e error
		if redo {
			got, e = d.Redo(meta)
		} else {
			got, e = d.Undo(meta)
		}
		if e != nil {
			t.Fatal(e)
		}
		p := got.Terrain
		i, ok := p.CompositeInfo()
		if !ok || p.StageCount() != 1 || i.ReplayProofCount == 0 {
			t.Fatal("未从自有紧凑证明生成一次Replay", i)
		}
		s, _ := p.CompositeStageInfo(0)
		if s.Source != TerrainCompositeHistoryReplay || p.Info().RandomDraws != 0 {
			t.Fatal(s)
		}
		again, e := func() (ChangeSet, error) {
			if redo {
				return d.Redo(meta)
			}
			return d.Undo(meta)
		}()
		if e != nil || !again.Replayed || again.Terrain != nil {
			t.Fatal("memo重新回放", e)
		}
	}
	if v.Change.Terrain.Info().StagesKey == ([32]byte{}) {
		t.Fatal("前向束身份缺失")
	}
	t.Run("真实别名目标及后继维护的非授权位", r25CompositeAliasReplay)
	t.Run("角色逐位捕获的可信局部边界", r25CompositeRoleCapture)
	t.Run("Native-only-End-H可信消费边界", r25CompositeNativeOnlyEnd)
}

func TestR25CompositeNetAuthorStampAndEndPayload(t *testing.T) {
	d := waterDoc(t)
	r25Begin(t, d, "same", r25Nothing(RampUnnothing), 1)
	base := d.revision
	before := d.terrainRuntime.surface.ScheduleInfo().Order
	v := r25Stamp(t, d, "same", 1, r25World(d, 8, 8), false)
	p := v.Change.Terrain
	if !v.Change.Noop || d.revision != base || p == nil || p.Info().AuthorChanged || p.Info().AfterOrder <= before {
		t.Fatal("同值真实副作用与净作者混淆")
	}
	for n := 0; n < p.StageCount(); n++ {
		s, _ := p.Stage(n)
		if s.next.Revision != base || s.info.Revision != base || s.before.Revision != base {
			t.Fatal("净零没有共同重封stamp")
		}
	}
	endOK(t, d, "same", 1, false)
	if len(d.history) != 0 {
		t.Fatal("空End伪造entry")
	}
	t.Run("真实ramp暂写失败归原保旧redo", func(t *testing.T) {
		var refs struct{ Failure struct{ BeforeHex string } }
		if e := json.Unmarshal(r11Reference(t)["author"], &refs); e != nil {
			t.Fatal(e)
		}
		// 复用已交原字面失败输入；另行编译并完整冷绑定Native，作者不走legacy夹具。
		template := r11Open(t, r11Hex(t, refs.Failure.BeforeHex), [][4]byte{{'L', 'd', 'r', 't'}}, false)
		x := r25QualifiedNativeDoc(t, template, nil, "R25-ramp净零", template.brushRules)
		r11Maintain(t, x)
		ground, variation := [4]byte{'N', 'E', 'W', '1'}, int32(7)
		b := CompositeBrush{Structure: CompositeStructure{Kind: CompositeRamp}, Material: RampMaterial{Kind: RampGround, GroundID: &ground, Variation: &variation}}
		r25CompositeSingleStampNetZero(t, x, b, [2]float64{544, 544}, TerrainCompositeRamp, TerrainCompositeLocalRampFailure, false)
	})
	t.Run("真实高度暂写后限高归原保旧redo", func(t *testing.T) {
		template := waterDoc(t)
		rules := *template.brushRules
		rules.MaxHeight = 0
		x := r25QualifiedNativeDoc(t, template, template.nativePoints, "R25-height净零", &rules)
		b := CompositeBrush{Structure: CompositeStructure{Kind: CompositeNone}, Material: RampMaterial{Kind: RampKeep}, Height: &CompositeHeight{Tool: BrushRaise}}
		r25CompositeSingleStampNetZero(t, x, b, pointWorld(x, 8, 8), TerrainCompositeHeight, TerrainCompositeApplied, true)
	})
	// 已知位也属于作者谓词，normal/runtime变化不属于作者谓词。
	a := waterRecordForR25()
	b := a
	b.KnownMask[3] &^= 0x40
	if !compositeNativePayload([]water.NativePointWrite{{Before: a, After: b}}) {
		t.Fatal("Known-only作者变化被丢")
	}
	b = a
	b.Words[4] ^= 1
	if compositeNativePayload([]water.NativePointWrite{{Before: a, After: b}}) {
		t.Fatal("normal冒作者payload")
	}
}

func waterRecordForR25() water.NativePointRecord {
	return water.NativePointRecord{KnownMask: [7]uint32{^uint32(0), ^uint32(0), ^uint32(0), ^uint32(0), ^uint32(0), ^uint32(0), ^uint32(0)}}
}

// 夹具只准备不可变Native及现有完整冷绑定；不伪造Composite计划、seal或历史来源。
func r25QualifiedNativeDoc(t testing.TB, template *Document, native *water.NativePointView, id string, rules *BrushRules) *Document {
	t.Helper()
	d, e := newFromMembers(template.rawTerrain, template.rawDoodads, true, OpenOptions{DocumentID: id, BrushRules: rules, Random: r8Process(t, 1), TerrainPolicy: func(TerrainIntent) error { return nil }, PlacementPolicy: func(PlacementIntent) error { return nil }})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = d.Close() })
	d.reader = template.reader
	if native == nil {
		points := make([][7]byte, int(d.terrain.Width)*int(d.terrain.Height))
		for n := range points {
			points[n] = d.pointValue(n)
		}
		native, e = water.CompileNativePoints(water.NativePointColdInput{SourceSHA: template.terrainRuntime.surface.Info().GroundStamp.SourceSHA, Width: uint32(d.terrain.Width), Height: uint32(d.terrain.Height), GroundCount: uint32(len(d.terrain.GroundIDs)), CenterX: d.terrain.CenterX, CenterY: d.terrain.CenterY, DiskPoints: points, Limits: water.NativePointLimits{MaxOwnedBytes: 512 << 20, MaxWorkSteps: 1 << 24}})
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = d.BindNativePoints(d.id, d.revision, native); e != nil {
		t.Fatal(e)
	}
	path := template.pathing.rules
	path.DocID, path.Revision = d.id, d.revision
	if e = d.BindPathingRules(path); e != nil {
		t.Fatal(e)
	}
	r14BindWaterDoc(t, d, 3)
	return d
}

func r25CompositeSingleStampNetZero(t *testing.T, d *Document, b CompositeBrush, world [2]float64, source TerrainCompositeSource, outcome TerrainCompositeOutcome, repair bool) {
	t.Helper()
	seed := applyOK(t, d, "netzero-redo-seed", Edit{Height: []HeightEdit{{Rect: [4]int{12, 12, 12, 12}, DeltaRaw: 1}}})
	if _, e := d.Undo(command(d, "netzero-redo-seed-undo")); e != nil {
		t.Fatal(e)
	}
	if len(d.history) != 1 || d.cursor != 0 {
		t.Fatal("旧redo前置未真实建立")
	}
	oldNative := d.nativePoints
	oldPoints, oldRevision := r8Points(t, d), d.revision
	oldHistory, oldCost := unsafe.SliceData(d.history), d.historyUsed
	oldOrder := d.terrainRuntime.surface.ScheduleInfo().Order
	r25Begin(t, d, "single-netzero", b, 1)
	phase := r25ActualRandomState(t, d)
	r := r25Stamp(t, d, "single-netzero", 1, world, false)
	p := r.Change.Terrain
	if p == nil || p.StageCount() != 1 || !r.Change.Noop || p.info.AuthorChanged || p.info.Revision != oldRevision || d.revision != oldRevision || len(r.Change.Points) != 0 || !bytes.Equal(oldPoints, r8Points(t, d)) || d.nativePoints.AuthorKey() != oldNative.AuthorKey() || p.info.AfterOrder <= oldOrder || r25ActualRandomState(t, d) != phase {
		t.Fatal("单Stamp暂写回原没有保作者净零和真实运行副作用")
	}
	if e := p.ValidateCompositeSeal(); e != nil {
		t.Fatal(e)
	}
	info, _ := p.CompositeInfo()
	stage, e := p.CompositeStageInfo(0)
	if e != nil || stage.Source != source || stage.Outcome != outcome || info.ReplayProofCount == 0 || stage.BeforeGroundStamp != p.before || stage.AfterGroundStamp != p.before || p.next != p.before || stage.BaseRevision != oldRevision || stage.Revision != oldRevision {
		t.Fatal("没有真实暂写位证或共同净零stamp", info, stage, e)
	}
	seenDirect, seenRepair := false, false
	for n := uint32(0); n < info.ReplayProofCount; n++ {
		v, e := p.CompositeReplayPoint(n)
		if e != nil || v.SourceKind != source {
			t.Fatal("来源失配", v, e)
		}
		seenDirect = seenDirect || v.WriteRole == TerrainCompositeDirect
		seenRepair = seenRepair || v.WriteRole == TerrainCompositeHeightLimitRepair
	}
	if !seenDirect || repair && !seenRepair || len(d.stroke.points) != 0 || len(d.stroke.nativeRecords) != 0 || d.stroke.special != nil || d.stroke.branched {
		t.Fatal("暂写/修复被吞，或净零提前剪掉redo")
	}
	endOK(t, d, "single-netzero", 1, false)
	if len(d.history) != 1 || d.cursor != 0 || unsafe.SliceData(d.history) != oldHistory || d.historyUsed != oldCost {
		t.Fatal("单Stamp净零End制造空entry或替换旧redo")
	}
	redo, e := d.Redo(command(d, "netzero-retained-redo"))
	if e != nil || len(redo.Points) != len(seed.Points) || d.cursor != 1 || len(d.history) != 1 {
		t.Fatal("净零End之后旧redo不可用", e)
	}
	for n := range seed.Points {
		if redo.Points[n] != seed.Points[n] {
			t.Fatal("旧redo正文被新笔画替换")
		}
	}
}

func r25CompositeAliasReplay(t *testing.T) {
	template := waterDoc(t)
	const source, target = uint32(8*17 + 8), uint32(8*17 + 9)
	r, e := template.nativePoints.Record(source)
	if e != nil {
		t.Fatal(e)
	}
	alias := r
	alias.Words[1] = alias.Words[1]&^0x3ffff | target
	patch, e := template.nativePoints.Apply([]water.NativePointWrite{{SourceSlot: source, TargetSlot: source, Before: r, After: alias}}, template.nativeLimits())
	if e != nil {
		t.Fatal(e)
	}
	d := r25QualifiedNativeDoc(t, template, patch.Next, "R25-真实源目标别名", template.brushRules)
	r25Begin(t, d, "alias", r25Nothing(RampNothing), 1)
	stamp := r25Stamp(t, d, "alias", 1, r25World(d, 8, 8), false)
	p := stamp.Change.Terrain
	i, ok := p.CompositeInfo()
	proof, e := p.CompositeReplayPoint(0)
	want := TerrainCompositeReplayPoint{SourceSlot: source, TargetSlot: target, SourceKind: TerrainCompositeNothing, WriteRole: TerrainCompositeDirect, ActualAuthorBits: [7]uint32{0, 0, 0, 0x40}}
	if !ok || i.ReplayProofCount != 1 || e != nil || proof != want || len(stamp.Change.Points) != 1 || stamp.Change.Points[0].X != 9 || stamp.Change.Points[0].Y != 8 {
		t.Fatal("真实作者将源槽冒成目标槽或扩大位证", proof, i, e)
	}
	endOK(t, d, "alias", 1, false)
	if len(d.history) != 1 || d.history[0].composite == nil || len(d.history[0].composite.points) != 1 || d.history[0].composite.points[0] != want || len(d.history[0].native) != 1 {
		t.Fatal("End没有保实际source/target/role位证")
	}
	// 后继真实维护会更新normal/display/stamp；Undo/Redo必须以该同体根为起点。
	maintained := r11Maintain(t, d)
	current, e := d.nativePoints.Record(target)
	if e != nil || maintained.Terrain == nil || maintained.Terrain.NativeAfter() != d.nativePoints || maintained.Terrain.NativeBefore().Info().Key == maintained.Terrain.NativeAfter().Info().Key {
		t.Fatal("维护没有发布同体Native", e)
	}
	entry := d.history[0].native[0]
	changedOutside := false
	for n, mask := range want.ActualAuthorBits {
		changedOutside = changedOutside || (current.Words[n]^entry.After.Words[n])&^mask != 0 || (current.KnownMask[n]^entry.After.KnownMask[n])&^mask != 0
	}
	if !changedOutside {
		t.Fatal("夹具未建立需要保留的实际非授权正文")
	}
	for _, redo := range []bool{false, true} {
		before := d.nativePoints
		old, e := before.Record(target)
		if e != nil {
			t.Fatal(e)
		}
		meta := command(d, "alias-undo")
		var got ChangeSet
		if redo {
			meta.CommandID = "alias-redo"
			got, e = d.Redo(meta)
		} else {
			got, e = d.Undo(meta)
		}
		if e != nil || got.Terrain == nil || got.Terrain.NativeBefore() != before || got.Terrain.StageCount() != 1 || got.Terrain.info.RandomDraws != 0 {
			t.Fatal("真实别名历史没有使用当前根的一次Replay", redo, e)
		}
		next, e := d.nativePoints.Record(target)
		if e != nil {
			t.Fatal(e)
		}
		for n, mask := range want.ActualAuthorBits {
			if (next.Words[n]^old.Words[n])&^mask != 0 || (next.KnownMask[n]^old.KnownMask[n])&^mask != 0 {
				t.Fatal("Replay回写非授权位或Known", redo, n, old, next)
			}
		}
		if (next.Words[3]&0x40 != 0) != redo {
			t.Fatal("真实目标C0没有按Undo/Redo恢复", redo, next)
		}
		if after, e := d.nativePoints.Record(source); e != nil || after.Words[3]&0x40 != 0 {
			t.Fatal("历史重新选源而写错物理槽", after, e)
		}
	}
}

// 这里只核实际pointPlan写的捕获边界：role由可信调用者指定，不声称逐个公网分支均已执行。
func r25CompositeRoleCapture(t *testing.T) {
	d := waterDoc(t)
	const source, target = uint32(8*17 + 8), uint32(8*17 + 9)
	flat := [7]byte{0, 32, 0, 32, 0, 7, 2}
	cases := []struct {
		name          string
		source        TerrainCompositeSource
		role          TerrainCompositeWriteRole
		before, after [7]byte
		bits          [7]uint32
	}{
		{"直接NOTH", TerrainCompositeNothing, TerrainCompositeDirect, flat, [7]byte{0, 32, 0, 32, 0x80, 7, 2}, [7]uint32{0, 0, 0, 0x40}},
		{"内部材料", TerrainCompositeRamp, TerrainCompositeInternalMaterial, flat, [7]byte{0, 32, 0, 32, 1, 6, 2}, [7]uint32{0, 0, 0x101}},
		{"悬崖修复", TerrainCompositeCliff, TerrainCompositeCliffRepair, [7]byte{0, 32, 0, 32, 0, 7, 3}, flat, [7]uint32{0, 0, 0x10000}},
		{"blight清理", TerrainCompositeGround, TerrainCompositeBlightCleanup, [7]byte{0, 32, 0, 32, 0x20, 7, 2}, flat, [7]uint32{0, 0, 0, 4}},
		{"特殊物清理", TerrainCompositeCliff, TerrainCompositeSpecialCleanup, [7]byte{0, 32, 0, 32, 0x10, 7, 2}, flat, [7]uint32{0, 0, 0, 2}},
		{"限高修复", TerrainCompositeHeight, TerrainCompositeHeightLimitRepair, [7]byte{1, 32, 0, 32, 0, 7, 2}, flat, [7]uint32{1}},
	}
	base := d.nativePoints
	defer func() { d.nativePoints, d.compositeCapture = base, nil }()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var writes []water.NativePointWrite
			for _, slot := range []uint32{source, target} {
				old, e := base.Record(slot)
				if e != nil {
					t.Fatal(e)
				}
				next := water.EncodeNativeAuthor(old, tc.before)
				if slot == source {
					next.Words[1] = next.Words[1]&^0x3ffff | target
				}
				writes = append(writes, water.NativePointWrite{SourceSlot: slot, TargetSlot: slot, Before: old, After: next})
			}
			prepared, e := base.Apply(writes, d.nativeLimits())
			if e != nil {
				t.Fatal(e)
			}
			d.nativePoints = prepared.Next
			d.compositeCapture = &compositeWriteCapture{source: tc.source, role: tc.role}
			p := pointPlan{d: d, before: prepared.Next}
			if e = p.setValue(int(source), tc.after); e != nil {
				t.Fatal(e)
			}
			actual, e := p.nativeAfter()
			want := TerrainCompositeReplayPoint{SourceSlot: source, TargetSlot: target, SourceKind: tc.source, WriteRole: tc.role, ActualAuthorBits: tc.bits}
			if e != nil || actual == prepared.Next || len(d.compositeCapture.points) != 1 || d.compositeCapture.points[0] != want {
				t.Fatal("角色捕获扩大/丢失实际位差", want, d.compositeCapture.points, e)
			}
			point, e := actual.AuthorPoint(target)
			if e != nil || point != tc.after {
				t.Fatal("捕获没有来自实际目标写", point, e)
			}
		})
	}
	d.nativePoints = base
	d.compositeCapture = &compositeWriteCapture{source: TerrainCompositeHeight, role: TerrainCompositeDerivedDisplay}
	old, e := base.Record(target)
	if e != nil {
		t.Fatal(e)
	}
	next := old
	next.Words[2] ^= 0x01000000
	write := water.NativePointWrite{SourceSlot: target, TargetSlot: target, Before: old, After: next}
	if _, e = base.Apply([]water.NativePointWrite{write}, d.nativeLimits()); e != nil {
		t.Fatal(e)
	}
	if e = d.captureCompositePoint(write); e != nil || len(d.compositeCapture.points) != 0 {
		t.Fatal("派生stamp冒为作者授权位证", e)
	}
}

func r25CompositeNativeOnlyEnd(t *testing.T) {
	d := waterDoc(t)
	watch := r24BindHistory(t, d)
	r25Begin(t, d, "native-only-boundary", r25Nothing(RampNothing), 1)
	const slot = uint32(8*17 + 8)
	known := d.nativePoints
	full, e := known.Record(slot)
	if e != nil {
		t.Fatal(e)
	}
	unknown := full
	unknown.KnownMask[3] &^= 0x40
	input, e := known.Apply([]water.NativePointWrite{{SourceSlot: slot, TargetSlot: slot, Before: full, After: unknown}}, d.nativeLimits())
	if e != nil {
		t.Fatal(e)
	}
	// 公开作者要求完整作者Known；此输入只能作为可信内部边界，不冒公网可达性。
	d.nativePoints = input.Next
	meta := command(d, "native-only-public-reject")
	if _, e = d.StampBrush(meta, BrushStamp{StrokeID: "native-only-boundary", Sequence: 1, World: r25World(d, 8, 8)}); !errors.Is(e, water.ErrNativePointUnknown) {
		t.Fatal("公开作者没有在未知作者位前拒绝", e)
	}
	d.nativePoints = known
	if d.stroke.sequence != 0 || len(d.stroke.points) != 0 || len(d.stroke.nativeRecords) != 0 {
		t.Fatal("失败的公网作者留下活动payload")
	}
	write := water.NativePointWrite{SourceSlot: slot, TargetSlot: slot, Before: unknown, After: full}
	actual, e := input.Next.Apply([]water.NativePointWrite{write}, d.nativeLimits())
	if e != nil {
		t.Fatal(e)
	}
	d.nativePoints = actual.Next
	// 以下显式构造可信活动会话消费边界：Native.Apply、位捕获及H builder均为真实实现；
	// 不构造TerrainPlan/seal，不称为公开Stamp或作者到End的端到端证据。
	hb, e := d.beginHistoryBudget(command(d, "native-only-trusted-input"), HistoryBudgetStamp, "native-only-boundary", 1)
	if e != nil {
		t.Fatal(e)
	}
	defer hb.close()
	d.compositeCapture = &compositeWriteCapture{source: TerrainCompositeNothing, role: TerrainCompositeDirect}
	if e = d.captureCompositePoint(write); e != nil {
		t.Fatal(e)
	}
	seed := *d.stroke
	seed.compositeProof = d.compositeCapture.points
	d.compositeCapture = nil
	delta := &NativePointDelta{before: input.Next, after: actual.Next, writes: actual.Writes}
	next, e := hb.prepareStroke(&seed, nil, delta, 0, nil, false, nil)
	if e != nil {
		t.Fatal(e)
	}
	next.nativeRecords = map[uint32]water.NativePointWrite{slot: write}
	next.sequence = 1
	next.cost, e = historyQuotaCost(0, 0, 0, 0, 1)
	if e != nil {
		t.Fatal(e)
	}
	if e = hb.admitFinal(); e != nil {
		t.Fatal(e)
	}
	d.stroke = next
	hb.commit()
	hb.close()
	before, e := d.ReadHistoryBudgetSnapshot(d.id)
	minimum := uint64(nativeHistoryRecordBytes) + uint64(unsafe.Sizeof(int(0))) + uint64(unsafe.Sizeof(compositeHistorySeal{}))
	if e != nil || len(next.points) != 0 || len(next.nativeRecords) != 1 || next.special != nil || before.HistoryTransferLeaseBytes < minimum || len(next.compositeProof) != 1 || next.compositeProof[0].ActualAuthorBits != ([7]uint32{0, 0, 0, 0x40}) {
		t.Fatal("可信Native-only输入未实际获得End租约", before, e)
	}
	proof := next.compositeProof
	start := len(watch.quotes)
	r24HistoryCall(t, d, watch, func() (ChangeSet, error) {
		r, err := d.EndBrush(command(d, "native-only-real-end"), BrushEnd{StrokeID: "native-only-boundary", LastSequence: 1})
		return r.Change, err
	})
	for _, q := range watch.quotes[start:] {
		if q.HPeakAbsolute > before.HistoryManagedBytes {
			t.Fatal("Native-only-End未消费既有H租约", q)
		}
	}
	if d.stroke != nil || len(d.history) != 1 || len(d.history[0].points) != 0 || len(d.history[0].native) != 1 || d.history[0].native[0] != write || d.history[0].composite == nil || unsafe.SliceData(d.history[0].composite.points) != unsafe.SliceData(proof) {
		t.Fatal("真实End未消费Native-only正文/转移来源")
	}
	after, e := d.ReadHistoryBudgetSnapshot(d.id)
	if e != nil || after.HistoryTransferLeaseBytes != 0 || after.HistoryEpoch != before.HistoryEpoch+1 {
		t.Fatal("Native-only-End未退租约或推进一次epoch", after, e)
	}
}

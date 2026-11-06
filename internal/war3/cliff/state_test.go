package cliff

import (
	"errors"
	"reflect"
	"runtime"
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/water"
)

func TestR6CliffHeightCOWFailureAndCheckpoint(t *testing.T) {
	t.Run("整页复制与逐项读取参考一致", r86yPageApplyReference)
	t.Run("合法作者两次封存回调及拒绝原子性", func(t *testing.T) {
		state, snap, cat := r10TopologyFixture(t, 17, 17, 14, false, 1, true)
		cold, e := ColdSchedule(state, rlimits())
		if e != nil {
			t.Fatal(e)
		}
		author := TopologyInput{UpdateInput: rupdate(t, cold, snap, []PointID{0}, 8), Catalog: cat, Layers: cold.LayerState(), Work: TopologyWork{TraceKey: Key{0x76, 10}}}
		before := cold.Info()
		raw, rawSchedule, e := PrepareAuthor(cold, author, 1)
		if e != nil || raw == nil || rawSchedule.Next != raw.After() || cold.Info() != before {
			t.Fatal("合法raw作者前置或旧根不符", e)
		}
		denied := errors.New("拒绝本次作者目录")
		for _, rejectFirst := range []bool{true, false} {
			if p, sp, e := PrepareAuthorWithWorkspace(cold, author, 1, func(_, workspace uint64) error {
				if rejectFirst || workspace != 0 {
					return denied
				}
				return nil
			}); !errors.Is(e, denied) || p != nil || sp.Next != nil || cold.Info() != before {
				t.Fatal("作者预扣/目录拒绝未保原子", e)
			}
		}
		var quotes int
		p, sp, e := PrepareAuthorWithWorkspace(cold, author, 1, func(addedUpper, workspace uint64) error {
			if workspace != 0 {
				quotes++
			}
			if addedUpper > 24<<20 || workspace > (24<<20)-addedUpper {
				return denied
			}
			return nil
		})
		if e != nil || quotes != 2 || p == nil || sp.Next != p.After() || sp.Next.Cost().OwnedBytes == ^uint64(0) || sp.After != rawSchedule.After || p.After().Info().Key != raw.After().Info().Key || cold.Info() != before {
			t.Fatal("已付作者未闭两次封存或改变raw作者结果", e, quotes)
		}
		bad := author
		bad.Work.PrimaryDisplayChunks = []ChunkID{ChunkID(cold.Layout().Info().ChunkWidth * cold.Layout().Info().ChunkHeight)}
		if _, e := PrepareTopologyWithWorkspace(cold, bad, func(uint64, uint64) error { t.Fatal("坏块在资格检查前报价"); return nil }); e == nil {
			t.Fatal("paid拓扑未保块资格门")
		}
	})
	t.Run("单根freeze先付票据再付真实目录且拒绝不改缓存", func(t *testing.T) {
		// 只测chunkMemory对真实base lane分配的冻结，不借地图规模或模型语义造上界。
		const count = 123000
		l, _ := rsnapshot(t, 9, 9, Vec2{})
		c := &chunkState{slots: []slotState{{base: make([][]Vec3, count+1)}}}
		for i := 0; i < count; i++ {
			c.slots[0].base[i] = []Vec3{{float32(i), 0, 0}}
		}
		c.slots[0].base[count] = c.slots[0].base[0]
		s := &State{layout: l, chunks: pageSet[*chunkState](nil, 0, c, chunkBytes)}
		s.freezeMemory()
		quote := memoryUnionWorkspace([]*State{s}, nil)
		if quote <= OwnedUnionWorkspaceBytes || quote > 24<<20 || s.Cost().OwnedBytes != ^uint64(0) {
			t.Fatal("单根夹具没有命中默认freeze哨兵", quote, s.Cost().OwnedBytes)
		}
		old := s.memory
		denied := errors.New("本子例拒绝未付单根目录")
		var calls []uint64
		check := func(limit uint64) func(uint64) error {
			return func(workspace uint64) error {
				calls = append(calls, workspace)
				if workspace > limit {
					return denied
				}
				return nil
			}
		}
		if e := s.freezeMemoryWithWorkspace(check(quote - 1)); !errors.Is(e, denied) || s.memory != old || s.Cost().OwnedBytes != ^uint64(0) || !reflect.DeepEqual(calls, []uint64{0, quote}) {
			t.Fatal("少付未拒绝、先make或改写原缓存", e, calls)
		}
		calls = nil
		if e := s.freezeMemoryWithWorkspace(func(workspace uint64) error { calls = append(calls, workspace); return denied }); !errors.Is(e, denied) || s.memory != old || !reflect.DeepEqual(calls, []uint64{0}) {
			t.Fatal("票据分配前拒绝未保持原缓存", e, calls)
		}
		calls = nil
		if e := s.freezeMemoryWithWorkspace(check(quote)); e != nil || s.Cost().OwnedBytes == ^uint64(0) || s.Cost().OwnedBytes == quote || !reflect.DeepEqual(calls, []uint64{0, quote}) {
			t.Fatal("足付没有测量并缓存真实owned", e, s.Cost().OwnedBytes, calls)
		}
		if got := NewOwnedBytesWithWorkspace(nil, s, quote); got != s.Cost().OwnedBytes {
			t.Fatal("单根缓存与真实alias并集不符", got, s.Cost().OwnedBytes)
		}
		checkpoint := s.Clone()
		s.freezeMemory()
		if s.Cost().OwnedBytes != ^uint64(0) || checkpoint.Cost().OwnedBytes == ^uint64(0) {
			t.Fatal("瞬时grant泄漏到默认freeze或改写旧根")
		}
		runtime.KeepAlive(c)
	})
	t.Run("已付并集工作区不改变默认八MiB及alias边界", func(t *testing.T) {
		// 只构造state.go的冻结分配票据；正文均为真实分配，不冒地图或模型夹具。
		const count, shared = 62000, 128
		beforeBody, afterBody := make([]*[8]byte, count), make([]*[8]byte, count)
		for i := range beforeBody {
			beforeBody[i] = new([8]byte)
			if i < shared {
				afterBody[i] = beforeBody[i]
			} else {
				afterBody[i] = new([8]byte)
			}
		}
		freeze := func(body []*[8]byte) *State {
			r := &memoryReceipt{allocations: make([]memoryAllocation, 0, len(body)+4)}
			m := &stateMemory{receipt: r}
			r.add(allocationOf(m))
			for _, p := range body {
				r.add(allocationOf(p))
			}
			r.finish()
			return &State{memory: m}
		}
		before, after := freeze(beforeBody), freeze(afterBody)
		for _, state := range []*State{before, after} {
			if NewOwnedWorkspaceBytes(nil, state) > OwnedUnionWorkspaceBytes || NewOwnedBytes(nil, state) == ^uint64(0) {
				t.Fatal("夹具单根不应越默认工作区")
			}
		}
		workspace := NewOwnedWorkspaceBytes(before, after)
		if workspace <= OwnedUnionWorkspaceBytes || workspace > 24<<20 || NewOwnedBytes(before, after) != ^uint64(0) {
			t.Fatal("未付并集没有保留八MiB门", workspace)
		}
		if _, err := OwnedUnionBytes([]*State{before, after}); err == nil {
			t.Fatal("默认held入口误取得额外工作区")
		}
		want := uint64(unsafe.Sizeof(*after))
		for _, a := range after.memory.receipt.allocations {
			want += a.bytes
		}
		want -= shared * uint64(unsafe.Sizeof([8]byte{}))
		if got := NewOwnedBytesWithWorkspace(before, after, workspace); got != want {
			t.Fatal("已付并集遗漏正文或alias重复收费", got, want)
		}
		held := []*State{before, after}
		heldWorkspace, e := OwnedUnionWorkspace(held)
		if e != nil || heldWorkspace != workspace || heldWorkspace <= OwnedUnionWorkspaceBytes {
			t.Fatal("held真实报价未覆盖八MiB外的目录", e, heldWorkspace, workspace)
		}
		wantHeld := want + uint64(unsafe.Sizeof(*before))
		for _, a := range before.memory.receipt.allocations {
			wantHeld += a.bytes
		}
		if got, e := OwnedUnionBytesWithWorkspace(held, heldWorkspace); e != nil || got != wantHeld {
			t.Fatal("held足付未按真实alias计量", e, got, wantHeld)
		}
		for _, grant := range []uint64{0, heldWorkspace - 1} {
			if got, e := OwnedUnionBytesWithWorkspace(held, grant); e == nil || got != 0 {
				t.Fatal("held少付仍分配并接纳正文", grant, got, e)
			}
		}
		var boundary [33]*State
		for i := range boundary {
			boundary[i] = held[i%len(held)]
		}
		quote32, e := OwnedUnionWorkspace(boundary[:32])
		if e != nil || quote32 != heldWorkspace+30*64 {
			t.Fatal("32根报价丢失真实State出现次数", quote32, e)
		}
		if got, e := OwnedUnionBytesWithWorkspace(boundary[:32], quote32); e != nil || got != wantHeld {
			t.Fatal("32根把共享正文按引用数收费", got, e)
		}
		if _, e := OwnedUnionWorkspace(boundary[:]); e == nil {
			t.Fatal("报价放宽32根边界")
		}
		if _, e := OwnedUnionBytesWithWorkspace(boundary[:], ^uint64(0)); e == nil {
			t.Fatal("已付量测放宽32根边界")
		}
		for _, invalid := range [][]*State{{nil}, {{}}} {
			if _, e := OwnedUnionWorkspace(invalid); e == nil {
				t.Fatal("报价接受未冻结票据")
			}
			if _, e := OwnedUnionBytesWithWorkspace(invalid, ^uint64(0)); e == nil {
				t.Fatal("已付量测接受未冻结票据")
			}
		}
		if NewOwnedBytesWithWorkspace(before, after, workspace-1) != ^uint64(0) || NewOwnedBytesWithWorkspace(before, after, 0) != ^uint64(0) {
			t.Fatal("少付或小于固定目录的信用未拒绝")
		}
		if NewOwnedWorkspaceBytes(before, nil) != 0 || NewOwnedBytesWithWorkspace(before, nil, 0) != 0 {
			t.Fatal("空后继错误制造并集分配")
		}
		runtime.KeepAlive(beforeBody)
		runtime.KeepAlive(afterBody)
	})
	p := KKWEEditorPreviewProfile()
	p.ColdSeam = false
	state, s := rcliff(t, 65, 65, Vec2{}, p, []Vec3{{-64, 64, 0}}, []Vec3{{0, 1, 0}}, 1)
	checkpoint := state.Clone()
	beforeInfo := state.Info()
	before, e := state.ExportChunks([]ChunkID{0, 16})
	if e != nil {
		t.Fatal(e)
	}
	in := rupdate(t, state, s, []PointID{2*65 + 2}, 32)
	patch, e := HeightUpdate(state, in)
	if e != nil {
		t.Fatal(e)
	}
	if patch.Next == state || patch.Next.Info().Key == beforeInfo.Key || patch.CopiedBytes == 0 || patch.CopiedBytes >= patch.OwnedBytes {
		t.Fatal("没有局部COW成本/新状态", patch.CopiedBytes, patch.OwnedBytes)
	}
	if state.Info() != beforeInfo || checkpoint.Info() != beforeInfo {
		t.Fatal("旧状态身份被写")
	}
	after, e := checkpoint.ExportChunks([]ChunkID{0, 16})
	if e != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("checkpoint被候选覆盖", e)
	}
	// 借用输入和公开副本在调用返回后都可改，不会回写任何旧/新状态。
	point, _ := patch.Next.Point(2*65 + 2)
	s.View.Points[2*65+2][0] = 0
	in.Before.View.Patch[2*65+2] = [7]byte{}
	after[0].Slots[0].Nodes[0].Position[0][2] = 999
	got, _ := patch.Next.Point(2*65 + 2)
	if !equalVec(got.Position, point.Position) {
		t.Fatal("retain作者slice")
	}
	restored := patch.Next.Clone()
	a, e := restored.ExportChunks(patch.Touched)
	if e != nil {
		t.Fatal(e)
	}
	b, e := patch.Next.ExportChunks(patch.Touched)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal("热checkpoint需冷重建", e)
	}
	bad := rupdate(t, state, s, []PointID{10}, 4)
	bad.Changes[0].After[6]++
	bad.Before.View.Patch[10] = bad.Changes[0].After
	if out, e := HeightUpdate(state, bad); e == nil || out.Next != nil {
		t.Fatal("拓扑失败发布部分候选", e)
	}
	if state.Info() != beforeInfo {
		t.Fatal("失败修改旧state")
	}
	bad = rupdate(t, state, s, []PointID{10}, 4)
	bad.Limits.MaxOwnedBytes = 1
	if out, e := HeightUpdate(state, bad); e == nil || out.Next != nil {
		t.Fatal("预算失败不原子", e)
	}
	if _, e = state.ExportChunks([]ChunkID{0, 0}); e == nil {
		t.Fatal("重复导出未拒")
	}
}

// 保留逐项pageGet的旧装页方式，独立核正文、封页身份和声明的复制量。
func r86yPageApplyOracle[T any](root *pageNode[T], values map[uint32]T, encode func(T) []byte) (*pageNode[T], uint64) {
	pages := make(map[uint32]*[256]T)
	for id, v := range values {
		p := id >> 8
		arr := pages[p]
		if arr == nil {
			arr = new([256]T)
			for i := range arr {
				arr[i] = pageGet(root, p<<8|uint32(i))
			}
			pages[p] = arr
		}
		arr[byte(id)] = v
	}
	var copied uint64
	for id, arr := range pages {
		copied += 256*uint64(unsafe.Sizeof(*new(T))) + pageDirectoryCopied(root, id<<8)
		root = pageInstall(root, id<<8, arr, 24, encode)
	}
	return root, copied
}

func r86yPageApplyReference(t *testing.T) {
	encode := func(v uint8) []byte { return []byte{v} }
	var before, checkpoint *pageNode[uint8]
	for _, v := range []struct {
		id    uint32
		value uint8
	}{{3, 17}, {0x109, 23}, {0x20a, 27}, {0x10004, 31}, {0x1000005, 47}} {
		before = pageSet(before, v.id, v.value, encode)
		checkpoint = pageSet(checkpoint, v.id, v.value, encode)
	}
	for _, tc := range []struct {
		name   string
		root   *pageNode[uint8]
		values map[uint32]uint8
	}{
		// 跨页只命中既有目录；缺页和缺分支均为单页批次，不受map安装顺序影响。
		{"既有目录跨页及同页多写", before, map[uint32]uint8{3: 0, 7: 4, 255: 250, 0x109: 29, 0x10004: 33}},
		{"缺叶保持其余零值", before, map[uint32]uint8{0x300: 9, 0x3ff: 7}},
		{"缺分支保持其余零值", before, map[uint32]uint8{0x2000001: 3, 0x20000ff: 8}},
		{"空根最高页", nil, map[uint32]uint8{0xffffffff: 1, 0xffffff00: 0}},
		{"同值仍按原粒度复制", before, map[uint32]uint8{3: 17, 0x10004: 31}},
		{"空更新保留原根", before, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want, wantCopied := r86yPageApplyOracle(tc.root, tc.values, encode)
			got, copied := pageApply(tc.root, tc.values, encode)
			if copied != wantCopied || pageKey(got) != pageKey(want) || pageOwned(got) != pageOwned(want) || !reflect.DeepEqual(got, want) {
				t.Fatal("整页复制的正文、键或计量偏离逐项参考", copied, wantCopied)
			}
			if !reflect.DeepEqual(before, checkpoint) {
				t.Fatal("更新改写了旧页或checkpoint")
			}
			if len(tc.values) == 0 {
				if got != tc.root || copied != 0 {
					t.Fatal("空更新分配了新根")
				}
				return
			}
			if tc.root != nil && got.branches[1] != tc.root.branches[1] {
				t.Fatal("未命中的旧分支没有共享")
			}
			if tc.name == "既有目录跨页及同页多写" {
				oldBranch, newBranch := before.branches[0].branches[0], got.branches[0].branches[0]
				if newBranch.branches[0].page == oldBranch.branches[0].page || newBranch.branches[1].page == oldBranch.branches[1].page || newBranch.branches[2] != oldBranch.branches[2] {
					t.Fatal("触达叶未复制或未触达叶失去共享")
				}
			}
		})
	}
	// 发布页的浅复制必须保留旧正文指针，不能把共享payload改成深复制或覆盖。
	old := &GroundCellPublication{Cell: 0, Visible: true, Layers: []GroundLayer{{Variation: 3}}}
	next := &GroundCellPublication{Cell: 1, Visible: true}
	root := pageSet[*GroundCellPublication](nil, 0, old, groundPublicationBytes)
	values := map[uint32]*GroundCellPublication{1: next}
	want, wantCopied := r86yPageApplyOracle(root, values, groundPublicationBytes)
	got, copied := pageApply(root, values, groundPublicationBytes)
	if copied != wantCopied || !reflect.DeepEqual(got, want) || pageGet(got, 0) != old || pageGet(got, 1) != next || pageGet(root, 1) != nil || old.Layers[0].Variation != 3 {
		t.Fatal("发布指针页没有保持正文、浅共享或旧页隔离")
	}
}

func TestR6CliffHeightMaterialAndStampCompatibility(t *testing.T) {
	l, s := rsnapshot(t, 9, 9, Vec2{})
	state, e := CompileSurface(SurfaceInput{l, s, []FourCC{{'L', 'd', 'r', 't'}, {'L', 'g', 'r', 's'}}, rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	old, _ := state.Point(0)
	derived := state.Info().DerivedKey
	in := rupdate(t, state, s, nil, 0)
	in.Before.View.Patch = map[uint32][7]byte{}
	out, e := HeightUpdate(state, in)
	if e != nil || out.Next.Info().GroundStamp.Revision != 2 || out.Next.Info().DerivedKey != derived || out.Next.Info().Key == state.Info().Key || out.CopiedBytes != 0 {
		t.Fatal("对象事务版本对齐", e)
	}
	in.Next = in.Before.Stamp
	out, e = HeightUpdate(state, in)
	if e != nil || out.Next.Info().Key != state.Info().Key {
		t.Fatal("Noop产生新可观察身份", e)
	}
	b := s.View.Points[0]
	b[4] |= 32
	s.View.Points[0] = b
	state, e = CompileSurface(SurfaceInput{l, s, []FourCC{{'L', 'd', 'r', 't'}, {'L', 'g', 'r', 's'}}, rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	a := b
	a[4] = a[4]&^byte(32) | 1
	a[5] = 17
	in = UpdateInput{Before: s, Next: s.Stamp, Changes: []PointChange{{0, b, a}}, Limits: rlimits()}
	in.Next.Revision++
	in.Before.View.Patch = map[uint32][7]byte{0: a}
	out, e = HeightUpdate(state, in)
	if e != nil || len(out.Touched) != 0 || len(out.PointNormals) != 0 || len(out.DisplayDelta) != 1 {
		t.Fatal("material误走height", e)
	}
	got, _ := out.Next.Point(0)
	if !equalVec(got.Position, old.Position) || !equalVec(got.Normal, old.Normal) || got.Display.RuntimeGroundIndex != 1 {
		t.Fatal(got)
	}
	if !reflect.DeepEqual(out.ChangedSurfaceCells, []CellID{0}) {
		t.Fatal("纯material实际发布格漏门", out.ChangedSurfaceCells)
	}
	wantPublication := GroundCellPublication{Cell: 0, Visible: true, CornerIndices: [4]uint8{1, 0, 0, 0}, Layers: []GroundLayer{
		{Ordinal: 0, RuntimeGroundIndex: 0, GroundID: FourCC{'L', 'd', 'r', 't'}, CornerMask: 15, Variation: 17, PackedMaterialByte: 0x00},
		{Ordinal: 1, RuntimeGroundIndex: 1, GroundID: FourCC{'L', 'g', 'r', 's'}, CornerMask: 2, Variation: 17, PackedMaterialByte: 0x01},
	}}
	publication, e := out.Next.GroundCell(0)
	if e != nil || !reflect.DeepEqual(publication, wantPublication) {
		t.Fatal("纯material实际有序层/variation不符", publication, e)
	}
	// 清兼容位会有DisplayDelta但不改实际发布；不能据该回执无条件发布incident格。
	clear := in
	clear.Changes = []PointChange{{0, b, b}}
	clear.Changes[0].After[4] &^= 32
	clear.Before.View.Patch = map[uint32][7]byte{0: clear.Changes[0].After}
	cleared, e := HeightUpdate(state, clear)
	if e != nil || len(cleared.DisplayDelta) != 1 || len(cleared.ChangedSurfaceCells) != 0 || len(cleared.Touched) != 0 || len(cleared.PointNormals) != 0 {
		t.Fatal("无实际发布变化的兼容位被当作地表变化", cleared, e)
	}
	// point1的variation只由cell1作起点消费，另一个incident cell0不能误发布。
	variation := in
	vb := s.View.Points[1]
	va := vb
	va[5] = 17
	variation.Changes = []PointChange{{1, vb, va}}
	variation.Before.View.Patch = map[uint32][7]byte{1: va}
	varied, e := HeightUpdate(state, variation)
	if e != nil || !reflect.DeepEqual(varied.ChangedSurfaceCells, []CellID{1}) || len(varied.Touched) != 0 || len(varied.PointNormals) != 0 {
		t.Fatal("variation未按实际GroundCell消费者分域", varied, e)
	}
	for _, mutate := range []func(*UpdateInput){func(x *UpdateInput) { x.Changes = append(x.Changes, x.Changes[0]) }, func(x *UpdateInput) { x.Changes[0].Before[0]++ }, func(x *UpdateInput) { x.Next.SourceSHA[0]++ }, func(x *UpdateInput) { x.Before.View.Patch = map[uint32][7]byte{} }, func(x *UpdateInput) { x.Changes[0].After[4] |= 0x10; x.Before.View.Patch[0] = x.Changes[0].After }} {
		bad := in
		bad.Changes = append([]PointChange(nil), in.Changes...)
		bad.Before.View.Patch = map[uint32][7]byte{0: a}
		mutate(&bad)
		if _, e = HeightUpdate(state, bad); e == nil {
			t.Fatal("完整净证预检漏门")
		}
	}
	// 空Changes也先核真实规则语义；等价min-layer规则可共享，非指针比较。
	empty := UpdateInput{Before: s, Next: s.Stamp, Limits: rlimits()}
	empty.Before.View.Patch = nil
	eq, _ := water.CompileGround(water.GroundRules{MaxHeight: 1536.25})
	empty.Before.Ground = eq
	if _, e = EstimateHeightUpdate(state, empty); e != nil {
		t.Fatal("等价规则被指针拒绝", e)
	}
	badRule, _ := water.CompileGround(water.GroundRules{MaxHeight: 1280})
	empty.Before.Ground = badRule
	if _, e = EstimateHeightUpdate(state, empty); e == nil {
		t.Fatal("空changes绕过规则身份")
	}

	// 同笔中心height和远端material必须并集，不能在height分支漏掉cell0。
	wideLayout, wide := rsnapshot(t, 17, 17, Vec2{})
	wideState, e := CompileSurface(SurfaceInput{wideLayout, wide, []FourCC{{'L', 'd', 'r', 't'}, {'L', 'g', 'r', 's'}}, rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	combined := rupdate(t, wideState, wide, []PointID{144}, 512)
	mb := wide.View.Points[0]
	ma := mb
	ma[4], ma[5] = 1, 17
	combined.Changes = append(combined.Changes, PointChange{0, mb, ma})
	combined.Before.View.Patch[0] = ma
	mixed, e := HeightUpdate(wideState, combined)
	if e != nil {
		t.Fatal(e)
	}
	wantCombined := []CellID{0, 103, 104, 118, 119, 120, 121, 134, 135, 136, 137, 151, 152}
	if !reflect.DeepEqual(mixed.ChangedSurfaceCells, wantCombined) || !reflect.DeepEqual(mixed.NativeVisits, []ChunkID{5, 6, 9, 10}) || !reflect.DeepEqual(mixed.Touched, []ChunkID{5, 6, 9, 10}) || len(mixed.PointNormals) != 4 || len(mixed.DisplayDelta) != 1 {
		t.Fatal("height/material真实消费者并集不完整", mixed.ChangedSurfaceCells, mixed.Touched)
	}
	publication, e = mixed.Next.GroundCell(0)
	if e != nil || !reflect.DeepEqual(publication, wantPublication) {
		t.Fatal("混合事务漏实际material发布", publication, e)
	}
}

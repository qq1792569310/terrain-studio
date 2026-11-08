package cliff

import (
	"reflect"
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/water"
)

func TestR6CliffHeightCOWFailureAndCheckpoint(t *testing.T) {
	t.Run("整页复制与逐项读取参考一致", r86yPageApplyReference)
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

	if out, e := HeightUpdate(state, bad); e != nil || out.Next == nil || state.Info() != beforeInfo {
		t.Fatal("旧额度阻止合法COW或污染前驱", e)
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
			if tc.root != nil && got.branches.children[1] != tc.root.branches.children[1] {
				t.Fatal("未命中的旧分支没有共享")
			}
			if tc.name == "既有目录跨页及同页多写" {
				oldBranch, newBranch := before.branches.children[0].branches.children[0], got.branches.children[0].branches.children[0]
				if newBranch.branches.children[0].page == oldBranch.branches.children[0].page || newBranch.branches.children[1].page == oldBranch.branches.children[1].page || newBranch.branches.children[2] != oldBranch.branches.children[2] {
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

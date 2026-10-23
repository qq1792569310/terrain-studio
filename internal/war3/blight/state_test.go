package blight

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func r7Limits() Limits {
	return Limits{MaxPoints: math.MaxUint32, MaxQuads: math.MaxUint32, MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}
}
func r7CliffLimits() cliff.Limits {
	return cliff.Limits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}
}
func r7Snapshot(t testing.TB, w, h uint32, origin cliff.Vec2) (*cliff.GridLayout, cliff.GroundSnapshot) {
	t.Helper()
	l, e := cliff.CompileLayout(cliff.GridInput{Width: w, Height: h, AuthorOrigin: origin})
	if e != nil {
		t.Fatal(e)
	}
	g, e := water.CompileGround(water.GroundRules{MaxHeight: 1536})
	if e != nil {
		t.Fatal(e)
	}
	points := make([][7]byte, uint64(w)*uint64(h))
	for i := range points {
		points[i][1] = 0x20
		points[i][6] = 2
	}
	return l, cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: "R7手写夹具", SourceSHA: sha256.Sum256([]byte("R7固定原W3E成员")), Revision: 1}, View: water.GroundView{Width: w, Height: h, Points: points, Deformation: water.GroundDeformationInactive}, Ground: g}
}
func r7Surface(t testing.TB, l *cliff.GridLayout, snap cliff.GroundSnapshot) *cliff.State {
	t.Helper()
	s, e := cliff.CompileSurface(cliff.SurfaceInput{Layout: l, Snapshot: snap, GroundIDs: []cliff.FourCC{{'L', 'd', 'r', 't'}, {'L', 'g', 'r', 's'}}, Limits: r7CliffLimits()})
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func r7Compile(t testing.TB, snap cliff.GroundSnapshot, surface *cliff.State, extended bool, quality uint8) *State {
	t.Helper()
	d, e := CompileDefinition(DefinitionInput{ResourceKey: Key{0x71, 0x19}, Extended: extended, UVQualityCache: quality})
	if e != nil {
		t.Fatal(e)
	}
	s, e := CompileCold(ColdInput{Definition: d, Ground: snap, Surface: surface, Limits: r7Limits()})
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func r7Input(t testing.TB, old *State, snap cliff.GroundSnapshot, changes []cliff.PointChange, revision uint64) UpdateInput {
	t.Helper()
	before := snap
	before.Stamp = old.Info().GroundStamp
	before.View.Patch = make(map[uint32][7]byte, len(changes))
	for _, c := range changes {
		before.View.Patch[uint32(c.Index)] = c.After
	}
	next := before.Stamp
	next.Revision = revision
	surface, e := cliff.HeightUpdate(old.surface, cliff.UpdateInput{Before: before, Next: next, Changes: changes, Limits: r7CliffLimits()})
	if e != nil {
		t.Fatal(e)
	}
	return UpdateInput{Before: before, Changes: append([]cliff.PointChange(nil), changes...), Surface: surface, Limits: r7Limits()}
}
func r7Height(snap cliff.GroundSnapshot, id cliff.PointID, delta int32) cliff.PointChange {
	b := snap.View.Points[id]
	a := b
	v := int32(binary.LittleEndian.Uint16(b[:2])&0x3fff) + delta
	binary.LittleEndian.PutUint16(a[:2], binary.LittleEndian.Uint16(b[:2])&0xc000|uint16(v)&0x3fff)
	return cliff.PointChange{Index: id, Before: b, After: a}
}
func r7Committed(snap cliff.GroundSnapshot, patch Patch, changes []cliff.PointChange) cliff.GroundSnapshot {
	n := snap
	n.Stamp = patch.Next.Info().GroundStamp
	n.View.Points = append([][7]byte(nil), snap.View.Points...)
	n.View.Patch = nil
	for _, c := range changes {
		n.View.Points[c.Index] = c.After
	}
	return n
}
func r7Error(t testing.TB, e error, code ErrorCode) {
	t.Helper()
	var typed *Error
	if e == nil || !errors.As(e, &typed) || typed.Code != code {
		t.Fatalf("typed错误 got=%v want=%v", e, code)
	}
}
func r7AllBlight(snap *cliff.GroundSnapshot) {
	for i := range snap.View.Points {
		snap.View.Points[i][4] |= 0x20
	}
}
func r7MetaPage(s *State, id uint32) *[256]pointMeta {
	n := s.meta.root
	for lev := s.meta.level; lev > 0; lev-- {
		if (id>>8)&(1<<uint(lev-1)) == 0 {
			n = n.left
		} else {
			n = n.right
		}
	}
	return n.page
}

func TestR7BlightDefinitionIdentityAndLimits(t *testing.T) {
	d, e := CompileDefinition(DefinitionInput{ResourceKey: Key{1}, UVQualityCache: 0})
	if e != nil {
		t.Fatal(e)
	}
	for _, input := range []DefinitionInput{{ResourceKey: Key{2}}, {ResourceKey: Key{1}, Extended: true}, {ResourceKey: Key{1}, UVQualityCache: 1}} {
		x, e := CompileDefinition(input)
		if e != nil || x.Info().Key == d.Info().Key {
			t.Fatal("定义身份漏输入", input, e)
		}
	}
	x, e := CompileDefinition(DefinitionInput{ResourceKey: Key{1}})
	if e != nil || x.Info() != d.Info() {
		t.Fatal("同值定义不稳定", e)
	}
	_, e = CompileDefinition(DefinitionInput{})
	r7Error(t, e, MissingResource)
	_, e = CompileDefinition(DefinitionInput{ResourceKey: Key{1}, UVQualityCache: 2})
	r7Error(t, e, UnsupportedDomain)
	l, snap := r7Snapshot(t, 5, 5, cliff.Vec2{})
	r7AllBlight(&snap)
	surface := r7Surface(t, l, snap)
	in := ColdInput{Definition: d, Ground: snap, Surface: surface, Limits: r7Limits()}
	estimate, e := EstimateCold(in)
	if e != nil {
		t.Fatal(e)
	}
	s, e := CompileCold(in)
	if e != nil || s.Cost() != estimate {
		t.Fatal("冷估算与完整态成本不相等", e, estimate, s.Cost())
	}
	for _, change := range []func(*ColdInput){func(p *ColdInput) { p.Limits.MaxPoints = 24 }, func(p *ColdInput) { p.Limits.MaxQuads = 15 }, func(p *ColdInput) { p.Limits.MaxOwnedBytes = estimate.OwnedBytes - 1 }, func(p *ColdInput) { p.Limits.MaxExportBytes = estimate.ExportBytes - 1 }} {
		bad := in
		change(&bad)
		_, e = EstimateCold(bad)
		r7Error(t, e, CapacityExceeded)
		got, e := CompileCold(bad)
		r7Error(t, e, CapacityExceeded)
		if got != nil {
			t.Fatal("预算失败发布半态")
		}
	}
	for _, change := range []func(*ColdInput){func(p *ColdInput) { p.Surface = &cliff.State{} }, func(p *ColdInput) { p.Definition = &Definition{} }, func(p *ColdInput) { p.Ground.View.Points = p.Ground.View.Points[:24] }, func(p *ColdInput) { p.Ground.View.Patch = map[uint32][7]byte{0: snap.View.Points[0]} }} {
		bad := in
		change(&bad)
		if got, e := CompileCold(bad); e == nil || got != nil {
			t.Fatal("坏冷输入被接纳")
		}
	}
	bad := in
	bad.Ground.Stamp.Revision++
	_, e = CompileCold(bad)
	r7Error(t, e, IdentityMismatch)
	bad = in
	bad.Ground.View.Deformation = water.GroundDeformationActive
	_, e = CompileCold(bad)
	r7Error(t, e, UnsupportedDomain)
	if _, e = checkedAdd(math.MaxUint64, 1); e == nil {
		t.Fatal("字节加法溢出未拒")
	}
	if _, e = checkedMul(math.MaxUint64, 2); e == nil {
		t.Fatal("字节乘法溢出未拒")
	}
}

func TestR7BlightCOWFailureAndCheckpoint(t *testing.T) {
	l, snap := r7Snapshot(t, 65, 65, cliff.Vec2{})
	r7AllBlight(&snap)
	old := r7Compile(t, snap, r7Surface(t, l, snap), false, 0)
	checkpoint := old.Clone()
	identity := old.Info()
	base, e := old.ExportChunks([]cliff.ChunkID{0, 136})
	if e != nil {
		t.Fatal(e)
	}
	change := r7Height(snap, cliff.PointID(32*65+32), 32)
	in := r7Input(t, old, snap, []cliff.PointChange{change}, 2)
	patch, e := Update(old, in)
	if e != nil {
		t.Fatal(e)
	}
	if patch.Next == old || patch.Next.Info().Key == identity.Key || patch.CopiedBytes == 0 || patch.CopiedBytes >= old.Cost().OwnedBytes || len(patch.ChangedChunks) == 0 {
		t.Fatal("暖更新未保持局部COW", patch.CopiedBytes, old.Cost(), patch.ChangedChunks)
	}
	if old.Info() != identity || checkpoint.Info() != identity || r7MetaPage(old, 0) != r7MetaPage(patch.Next, 0) {
		t.Fatal("旧checkpoint或未命中源页被写/复制")
	}
	after, e := checkpoint.ExportChunks([]cliff.ChunkID{0, 136})
	if e != nil || !reflect.DeepEqual(base, after) {
		t.Fatal("旧几何被覆盖", e)
	}
	// 返回后改借用输入、overlay与所有导出slice，不能回写新旧checkpoint。
	exported, e := patch.Next.ExportChunks(patch.ChangedChunks)
	if e != nil {
		t.Fatal(e)
	}
	want := exported[0].Position[0]
	in.Before.View.Points[0] = [7]byte{}
	in.Before.View.Patch[uint32(change.Index)] = [7]byte{}
	in.Changes[0].After = [7]byte{}
	exported[0].Position[0][0] = 999
	exported[0].Normal[0][0] = 999
	exported[0].UV[0][0] = 999
	exported[0].Indices[0] = 999
	exported[0].Records[0].RawMask = 0
	check, e := patch.Next.Clone().ExportChunks(patch.ChangedChunks)
	if e != nil || check[0].Position[0] != want {
		t.Fatal("公开副本泄漏可写引用", e)
	}
	// 重建独立canonical，以下失败只检A，不调用R6伪造错误next。
	_, clean := r7Snapshot(t, 65, 65, cliff.Vec2{})
	r7AllBlight(&clean)
	valid := r7Input(t, old, clean, []cliff.PointChange{change}, 2)
	for _, mutate := range []func(*UpdateInput){
		func(p *UpdateInput) { p.Changes = append(p.Changes, p.Changes[0]) },
		func(p *UpdateInput) { p.Changes[0].Before[0]++ },
		func(p *UpdateInput) { p.Before.View.Patch = map[uint32][7]byte{} },
		func(p *UpdateInput) { p.Before.View.Patch[0] = [7]byte{} },
		func(p *UpdateInput) {
			p.Changes[0].After[6]++
			p.Before.View.Patch[uint32(change.Index)] = p.Changes[0].After
		},
		func(p *UpdateInput) {
			p.Changes[0].After = p.Changes[0].Before
			p.Before.View.Patch[uint32(change.Index)] = p.Changes[0].After
		},
		func(p *UpdateInput) { p.Before.Stamp.SourceSHA[0]++ },
		func(p *UpdateInput) { p.Surface.Next = &cliff.State{} },
		func(p *UpdateInput) { p.Limits.MaxOwnedBytes = 1 },
		func(p *UpdateInput) { p.Limits.MaxExportBytes = 0 },
	} {
		bad := valid
		bad.Changes = append([]cliff.PointChange(nil), valid.Changes...)
		bad.Before.View.Patch = map[uint32][7]byte{uint32(change.Index): change.After}
		mutate(&bad)
		if got, e := Update(old, bad); e == nil || got.Next != nil {
			t.Fatal("失败发布半态", e)
		}
		if old.Info() != identity {
			t.Fatal("失败修改旧态")
		}
	}
}

// 独立走实际可达图计逻辑payload，不采用生产fullCost/tableBytes公式。
func r7WalkBytes[T any](n *tableNode[T]) uint64 {
	if n == nil {
		return 0
	}
	sum := uint64(unsafe.Sizeof(*n))
	if n.page != nil {
		sum += uint64(unsafe.Sizeof(*n.page))
	}
	return sum + r7WalkBytes(n.left) + r7WalkBytes(n.right)
}
func r7MeasuredCost(s *State) Cost {
	owned := uint64(unsafe.Sizeof(*s)) + uint64(len(s.stamp.DocumentID)) + r7WalkBytes(s.meta.root) + r7WalkBytes(s.chunks.root)
	var exported, quads uint64
	for i := uint64(0); i < s.chunkCount(); i++ {
		c := s.chunks.get(uint32(i))
		g := c.geometry
		payload := uint64(len(g.Records))*uint64(unsafe.Sizeof(CellRecord{})) + uint64(len(g.Position)+len(g.Normal))*uint64(unsafe.Sizeof(cliff.Vec3{})) + uint64(len(g.UV))*uint64(unsafe.Sizeof(cliff.Vec2{})) + uint64(len(g.Indices))*2
		owned += uint64(unsafe.Sizeof(*c)) + payload
		exported += uint64(unsafe.Sizeof(g)) + payload
		quads += uint64(len(g.Records))
	}
	return Cost{OwnedBytes: owned, ExportBytes: exported, QuadCount: quads, VertexCount: quads * 4, IndexCount: quads * 6}
}
func TestR7BlightCostAndExportOwnership(t *testing.T) {
	l, snap := r7Snapshot(t, 9, 9, cliff.Vec2{})
	snap.View.Points[0][4] |= 32
	s := r7Compile(t, snap, r7Surface(t, l, snap), false, 0)
	if s.Cost() != r7MeasuredCost(s) || s.Info().Cost != s.Cost() {
		t.Fatal("完整缓存账漏了自有页/目录/空头", s.Cost(), r7MeasuredCost(s))
	}
	all, e := s.ExportChunks(nil)
	if e != nil || len(all) != 4 {
		t.Fatal("全量恢复导出", e, len(all))
	}
	zero, e := s.ExportChunks([]cliff.ChunkID{})
	if e != nil || len(zero) != 0 {
		t.Fatal("非nil空ids冒全量导出", e)
	}
	ordered, e := s.ExportChunks([]cliff.ChunkID{3, 0})
	if e != nil || ordered[0].Chunk != 3 || ordered[1].Chunk != 0 {
		t.Fatal("导出顺序被重排", e)
	}
	for _, ids := range [][]cliff.ChunkID{{0, 0}, {4}} {
		if _, e := s.ExportChunks(ids); e == nil {
			t.Fatal("坏导出键未拒", ids)
		}
	}
	n, e := s.ExportChunks([]cliff.ChunkID{0})
	if e != nil {
		t.Fatal(e)
	}
	n[0].Position[0][2] = 123
	n[0].Normal[0][1] = 123
	n[0].UV[0][0] = 123
	n[0].Indices[0] = 123
	n[0].Records[0].Variation = 31
	read, e := s.ExportChunks([]cliff.ChunkID{0})
	if e != nil || !reflect.DeepEqual(read[0], all[0]) {
		t.Fatal("导出非自有", e)
	}
	b := snap.View.Points[0]
	a := b
	a[4] &^= 32
	in := r7Input(t, s, snap, []cliff.PointChange{{Index: 0, Before: b, After: a}}, 2)
	pre, e := EstimateUpdate(s, in)
	if e != nil {
		t.Fatal(e)
	}
	patch, e := Update(s, in)
	if e != nil || pre != patch.Cost {
		t.Fatal("热估算与本笔实际导出不一致", e)
	}
	if len(patch.RemovedChunks) != 1 || len(patch.ChangedChunks) != 0 || patch.Cost.ExportBytes != uint64(unsafe.Sizeof(ChunkGeometry{})) || patch.Next.Cost().ExportBytes != 4*uint64(unsafe.Sizeof(ChunkGeometry{})) || patch.Next.Cost() != r7MeasuredCost(patch.Next) {
		t.Fatal("移除空头/全量恢复账被热窄值污染", patch.Cost, patch.Next.Cost())
	}
	shrink := in
	shrink.Limits.MaxQuads = 0
	shrink.Limits.MaxOwnedBytes = patch.Next.Cost().OwnedBytes
	if got, e := EstimateUpdate(s, shrink); e != nil || got != patch.Cost {
		t.Fatal("移除事务被旧态预算提前拒绝", got, e)
	}
	removed, e := patch.Next.ExportChunks(patch.RemovedChunks)
	if e != nil || removed[0].HasGeometry || removed[0].NativeClass != 0xf0 || len(removed[0].Records)+len(removed[0].Position)+len(removed[0].Normal)+len(removed[0].UV)+len(removed[0].Indices) != 0 {
		t.Fatal("空批仍有可画正文", e)
	}
	committed := r7Committed(snap, patch, in.Changes)
	noop := r7Input(t, patch.Next, committed, nil, 2)
	np, e := Update(patch.Next, noop)
	if e != nil || np.Next != patch.Next || np.Cost.ExportBytes != 0 || np.CopiedBytes != 0 || len(np.ConsideredChunks) != 0 {
		t.Fatal("Noop产生变化", e)
	}
	objectOnly := r7Input(t, patch.Next, committed, nil, 7)
	op, e := Update(patch.Next, objectOnly)
	if e != nil || op.CopiedBytes != 0 || op.Cost.ExportBytes != 0 || op.Next.Info().DerivedKey != patch.Next.Info().DerivedKey || op.Next.Info().Key == patch.Next.Info().Key || op.Next.meta.root != patch.Next.meta.root || op.Next.chunks.root != patch.Next.chunks.root {
		t.Fatal("对象-only不是O(1)身份同步", e)
	}
	if op.Next.Cost() != patch.Next.Cost() {
		t.Fatal("对象-only污染完整账")
	}
}

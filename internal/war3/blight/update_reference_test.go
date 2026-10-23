package blight

import (
	"math"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

func r7ContainsChunk(ids []cliff.ChunkID, q cliff.ChunkID) bool {
	for _, id := range ids {
		if id == q {
			return true
		}
	}
	return false
}
func TestR7BlightHeightMaterialDependencyReference(t *testing.T) {
	t.Run("完整净patch的纯0x20四邻与Undo", func(t *testing.T) {
		l, snap := r7Snapshot(t, 9, 9, cliff.Vec2{})
		r7AllBlight(&snap)
		s := r7Compile(t, snap, r7Surface(t, l, snap), false, 0)
		b := snap.View.Points[40]
		a := b
		a[4] &^= 32
		c := cliff.PointChange{Index: 40, Before: b, After: a}
		in := r7Input(t, s, snap, []cliff.PointChange{c}, 2)
		if len(in.Surface.ChangedSurfaceCells) != 0 || len(in.Surface.Touched) != 0 {
			t.Fatal("纯blight夹具意外依赖R6变化列表")
		}
		patch, e := Update(s, in)
		if e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(patch.ChangedCells, []cliff.CellID{27, 28, 35, 36}) || !reflect.DeepEqual(patch.ChangedChunks, []cliff.ChunkID{0, 1, 2, 3}) || !reflect.DeepEqual(patch.ConsideredChunks, []cliff.ChunkID{0, 1, 2, 3}) || len(patch.NativeVisits)+len(patch.ReverseVisits) != 0 {
			t.Fatal("0x20四邻/跨chunk消费者丢失", patch.ChangedCells, patch.ChangedChunks, patch.ConsideredChunks)
		}
		current := r7Committed(snap, patch, in.Changes)
		got, e := patch.Next.ExportChunks(nil)
		if e != nil {
			t.Fatal(e)
		}
		for _, g := range got {
			if !reflect.DeepEqual(g.Records, r7ReferenceRecords(current, g.Chunk, false)) {
				t.Fatal("清位后的原记录不符", g.Chunk)
			}
		}
		undo := r7Input(t, patch.Next, current, []cliff.PointChange{{Index: 40, Before: a, After: b}}, 3)
		restored, e := Update(patch.Next, undo)
		if e != nil {
			t.Fatal(e)
		}
		if restored.Next.Info().DerivedKey != s.Info().DerivedKey || restored.Next.Info().Key == s.Info().Key {
			t.Fatal("Undo没有还原正文或错误回退作者身份")
		}
		before, _ := s.ExportChunks(nil)
		after, e := restored.Next.ExportChunks(nil)
		if e != nil || !reflect.DeepEqual(before, after) {
			t.Fatal("Undo未还原完整原bits", e)
		}
	})
	t.Run("variation起点与同值draw身份", func(t *testing.T) {
		l, snap := r7Snapshot(t, 9, 9, cliff.Vec2{})
		r7AllBlight(&snap)
		s := r7Compile(t, snap, r7Surface(t, l, snap), false, 0)
		before, _ := s.ExportChunks([]cliff.ChunkID{3})
		b := snap.View.Points[40]
		for _, v := range []byte{1, 2} {
			a := b
			a[5] = v
			in := r7Input(t, s, snap, []cliff.PointChange{{Index: 40, Before: b, After: a}}, 2)
			patch, e := Update(s, in)
			if e != nil {
				t.Fatal(e)
			}
			out, _ := patch.Next.ExportChunks([]cliff.ChunkID{3})
			if out[0].Records[0].Cell != 36 || out[0].Records[0].Variation != v {
				t.Fatal("variation未只由起点消费")
			}
			if v == 1 {
				if !reflect.DeepEqual(patch.ChangedCells, []cliff.CellID{36}) || !reflect.DeepEqual(patch.ChangedChunks, []cliff.ChunkID{3}) || out[0].Key == before[0].Key {
					t.Fatal("奇variation影响范围", patch.ChangedCells, patch.ChangedChunks)
				}
			} else {
				if len(patch.ChangedCells)+len(patch.ChangedChunks)+len(patch.RemovedChunks) != 0 || patch.Cost.ExportBytes != 0 || out[0].Key != before[0].Key || patch.Next.Info().DerivedKey == s.Info().DerivedKey || out[0].Records[0].PackedUV != 0 || patch.CopiedBytes == 0 {
					t.Fatal("纯诊断variation迫使同值draw重建或未保存诊断", patch.Cost, out[0].Records[0])
				}
			}
		}
		last := snap.View.Points[80]
		a := last
		a[5] = 17
		patch, e := Update(s, r7Input(t, s, snap, []cliff.PointChange{{Index: 80, Before: last, After: a}}, 2))
		if e != nil || len(patch.ConsideredChunks)+len(patch.ChangedChunks) != 0 || patch.Cost.ExportBytes != 0 {
			t.Fatal("无起点的末点variation误当四邻", e, patch.ConsideredChunks)
		}
	})
	t.Run("普通ground不改独立draw与混合消费者并集", func(t *testing.T) {
		l, snap := r7Snapshot(t, 9, 9, cliff.Vec2{})
		r7AllBlight(&snap)
		s := r7Compile(t, snap, r7Surface(t, l, snap), true, 0)
		b := snap.View.Points[40]
		a := b
		a[4] |= 1
		patch, e := Update(s, r7Input(t, s, snap, []cliff.PointChange{{Index: 40, Before: b, After: a}}, 2))
		if e != nil || len(patch.ChangedChunks)+len(patch.ChangedCells) != 0 || patch.Cost.ExportBytes != 0 || patch.CopiedBytes != 0 || patch.Next.Info().DerivedKey != s.Info().DerivedKey {
			t.Fatal("ground-only重建荒芜", e, patch.CopiedBytes)
		}
		l, wide := r7Snapshot(t, 17, 17, cliff.Vec2{})
		r7AllBlight(&wide)
		state := r7Compile(t, wide, r7Surface(t, l, wide), true, 0)
		h := r7Height(wide, 144, 512)
		mb := wide.View.Points[0]
		ma := mb
		ma[4] &^= 32
		in := r7Input(t, state, wide, []cliff.PointChange{h, {Index: 0, Before: mb, After: ma}}, 2)
		mixed, e := Update(state, in)
		if e != nil {
			t.Fatal(e)
		}
		wantCells := []cliff.CellID{0, 103, 104, 118, 119, 120, 121, 134, 135, 136, 137, 151, 152}
		if !reflect.DeepEqual(mixed.ChangedCells, wantCells) || !reflect.DeepEqual(mixed.ChangedChunks, []cliff.ChunkID{0, 5, 6, 9, 10}) || !reflect.DeepEqual(mixed.NativeVisits, in.Surface.NativeVisits) || !reflect.DeepEqual(mixed.ReverseVisits, in.Surface.ReverseVisits) {
			t.Fatal("height+material消费者并集或原访问身份丢失", mixed.ChangedCells, mixed.ChangedChunks)
		}
		if len(mixed.ConsideredChunks) < len(in.Surface.Touched) || !reflect.DeepEqual(mixed.ConsideredChunks[:len(in.Surface.Touched)], in.Surface.Touched) {
			t.Fatal("R6 Touched原序被排序替换")
		}
		r7CheckSurfaceCopies(t, mixed.Next, in.Surface.Next, mixed.ChangedChunks)
	})
	t.Run("真实packed别名反向访问与最终Point", func(t *testing.T) {
		l, snap := r7Snapshot(t, 1025, 3, cliff.Vec2{-32768, -32768})
		r7AllBlight(&snap)
		s := r7Compile(t, snap, r7Surface(t, l, snap), false, 0)
		q := cliff.PointID(1025 + 771)
		in := r7Input(t, s, snap, []cliff.PointChange{r7Height(snap, q, 128)}, 2)
		if !reflect.DeepEqual(in.Surface.NativeVisits, []cliff.ChunkID{64, 65}) || !reflect.DeepEqual(in.Surface.ReverseVisits, []cliff.ChunkID{192, 193}) {
			t.Fatal("手写实际packed折返没有形成远端反向域", in.Surface.NativeVisits, in.Surface.ReverseVisits)
		}
		patch, e := Update(s, in)
		if e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(patch.ChangedChunks, []cliff.ChunkID{192, 193}) || !reflect.DeepEqual(patch.ChangedCells, []cliff.CellID{769, 770, 771, 772, 1793, 1794, 1795, 1796}) || !r7ContainsChunk(patch.ConsideredChunks, 192) {
			t.Fatal("远端actual格被固定halo或native-only漏掉", patch.ChangedChunks, patch.ChangedCells)
		}
		r7CheckSurfaceCopies(t, patch.Next, in.Surface.Next, patch.ChangedChunks)
		g, e := patch.Next.ExportChunks([]cliff.ChunkID{192})
		if e != nil {
			t.Fatal(e)
		}
		found := false
		for i, r := range g[0].Records {
			if r.Cell == cliff.CellID(770) {
				if math.Float32bits(g[0].Position[i*4+3][2]) != math.Float32bits(32) {
					t.Fatal("远端最终点未取同笔R6位置")
				}
				found = true
			}
		}
		if !found {
			t.Fatal("远端四角夹具记录丢失")
		}
	})
	t.Run("同笔R6负零normal不被实数相等吞掉", func(t *testing.T) {
		l, snap := r7Snapshot(t, 9, 9, cliff.Vec2{})
		r7AllBlight(&snap)
		surface := r7Surface(t, l, snap)
		s := r7Compile(t, snap, surface, false, 0)
		in := r7Input(t, s, snap, []cliff.PointChange{r7Height(snap, 11, 128)}, 2)
		old, _ := surface.Point(20)
		next, _ := in.Surface.Next.Point(20)
		if math.Float32bits(old.Normal[0]) != 0 || math.Float32bits(next.Normal[0]) != 0x80000000 {
			t.Fatal("手写法线夹具未产生负零", old.Normal, next.Normal)
		}
		patch, e := Update(s, in)
		if e != nil || len(patch.ChangedCells) == 0 {
			t.Fatal("负零或同笔height未发布", e)
		}
		r7CheckSurfaceCopies(t, patch.Next, in.Surface.Next, patch.ChangedChunks)
		if sameVec3(cliff.Vec3{}, cliff.Vec3{math.Float32frombits(0x80000000), 0, 0}) {
			t.Fatal("原bits比较退化成实数相等")
		}
	})
	t.Run("空事务仍核Surface和Layout身份", func(t *testing.T) {
		l, snap := r7Snapshot(t, 5, 5, cliff.Vec2{})
		s := r7Compile(t, snap, r7Surface(t, l, snap), false, 0)
		in := r7Input(t, s, snap, nil, 2)
		bad := in
		bad.Before.Stamp.Revision++
		_, e := Update(s, bad)
		r7Error(t, e, IdentityMismatch)
		changed := r7Input(t, s, snap, []cliff.PointChange{r7Height(snap, 12, 4)}, 2)
		bad = in
		bad.Surface = changed.Surface
		_, e = Update(s, bad)
		r7Error(t, e, IdentityMismatch)
		otherLayout, other := r7Snapshot(t, 5, 5, cliff.Vec2{128, 0})
		bad = in
		bad.Surface.Next = r7Surface(t, otherLayout, other)
		_, e = Update(s, bad)
		r7Error(t, e, IdentityMismatch)
		bad = in
		bad.Surface.Touched = []cliff.ChunkID{0}
		_, e = Update(s, bad)
		r7Error(t, e, IdentityMismatch)
	})
}

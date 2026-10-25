package water

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"testing"
	"unsafe"
)

func r14Native(t testing.TB, w, h uint32) *NativePointView {
	t.Helper()
	p := make([][7]byte, w*h)
	for i := range p {
		p[i] = [7]byte{0, 32, 0, 32, 0, 7, 2}
	}
	v, e := CompileNativePoints(NativePointColdInput{SourceSHA: sha256.Sum256([]byte("R14独立冷输入")), Width: w, Height: h, GroundCount: 1, CenterX: -32768, CenterY: -32768, DiskPoints: p, Limits: NativePointLimits{512 << 20, 1 << 24}})
	if e != nil {
		t.Fatal(e)
	}
	return v
}

func TestR14NativeLow18ORPackedAndKnownDomains(t *testing.T) {
	v := r14Native(t, 513, 513)
	r, e := v.Record(0)
	if e != nil {
		t.Fatal(e)
	}
	if !r.HasDiskSource || r.LastDiskIndex != 262144 || r.Words[1]&0x3ffff != 0 || r.Words[1]>>18 != 8193 {
		t.Fatal("原loader OR真index/后source覆盖不符", r)
	}
	xy, e := v.PackedXY(0)
	if e != nil || xy != ([2]float32{-32640, 32640}) {
		t.Fatal("packed坐标冒名义slot0", xy, e)
	}
	if _, e = v.AuthorPoint(262144); !errors.Is(e, ErrNativePointUnknown) {
		t.Fatal("未初始化物理槽被disk填充", e)
	}
	if _, e = v.Require(0, [7]uint32{0, 0, 0, 0xffff0000}); !errors.Is(e, ErrNativePointUnknown) {
		t.Fatal("未证padding被补0", e)
	}
	g, e := CompileGround(GroundRules{MaxHeight: 1536})
	if e != nil {
		t.Fatal(e)
	}
	z, e := g.GroundHeight(GroundView{Width: 513, Height: 513, Native: v, Deformation: GroundDeformationInactive}, 0)
	if e != nil || z != 0 {
		t.Fatal("已知局部H7被尺寸/无关padding误拒", z, e)
	}
	q, e := v.AuthorPoint(0)
	if e != nil {
		t.Fatal(e)
	}
	q[0] = 1
	q[4] |= 0x40
	before, _ := v.Record(0)
	after, _ := v.EncodeAuthor(0, q)
	next, e := v.Apply([]NativePointWrite{{SourceSlot: 0, TargetSlot: 0, Before: before, After: after, DirtyMask: 0x8000}}, NativePointLimits{512 << 20, 1 << 24})
	if e != nil {
		t.Fatal("充分已知全局前提下局部作者被尺寸门拒", e)
	}
	out, e := next.Next.AuthorPoint(0)
	if e != nil || binary.LittleEndian.Uint16(out[:2]) != 8193 {
		t.Fatal("已知局部真实写不符", out, e)
	}
	if created, e := next.Next.HasWaterFlag(); e != nil || !created {
		t.Fatal("已知首flag未证明全局ensure，反而强读未知余槽", created, e)
	}
	if _, e = next.Next.AuthorPoint(262144); !errors.Is(e, ErrNativePointUnknown) {
		t.Fatal("编辑伪造未读未知槽", e)
	}
}

func TestR14NativeCOWRecordCopyPeakAndUnion(t *testing.T) {
	v := r14Native(t, 17, 17)
	r, _ := v.Record(8)
	next := r
	next.Words[0]++
	next.Words[2] |= 0x55000000
	p, e := v.Apply([]NativePointWrite{{SourceSlot: 8, TargetSlot: 8, Before: r, After: next, DirtyMask: 0x8000}}, NativePointLimits{512 << 20, 10000})
	if e != nil {
		t.Fatal(e)
	}
	got, _ := p.Next.Record(8)
	old, _ := v.Record(8)
	if old != r || got.Words[0] != next.Words[0] || got.Words[2]>>24 != r.Words[2]>>24 || p.Next.pages[1] != v.pages[1] || p.Next.pages[0] == v.pages[0] {
		t.Fatal("原writer保target stamp/不可变页失效")
	}
	owned, e := NativePointsOwnedBytes([]*NativePointView{v, p.Next, v})
	want := v.Info().OwnedBytes + uint64(unsafe.Sizeof(NativePointView{})) + uint64(len(v.pages))*8 + uint64(unsafe.Sizeof(nativePointPage{}))
	if e != nil || owned != want {
		t.Fatal("实际物理并集未去重", owned, want, e)
	}
	if _, e = v.Apply([]NativePointWrite{{SourceSlot: 8, TargetSlot: 8, Before: r, After: next}}, NativePointLimits{v.Info().OwnedBytes, 10000}); e == nil {
		t.Fatal("候选完整新页未预扣")
	}
	diff, e := p.Next.Changes(v, NativePointLimits{512 << 20, 10000})
	if e != nil || len(diff) != 1 || diff[0].Before != r || diff[0].After != got {
		t.Fatal("28B差分不符", diff, e)
	}
	bad := diff[0]
	bad.Before = got
	if _, e = v.Apply([]NativePointWrite{bad}, NativePointLimits{512 << 20, 10000}); e == nil {
		t.Fatal("错误物理Before被接纳")
	}
}

func TestR14NativeSemanticShortCircuitAndNormalProducer(t *testing.T) {
	v := r14Native(t, 9, 9)
	a, _ := v.Record(40)
	b := a
	b.KnownMask[4] = 0
	b.Words[0]++
	if same, e := NativeSemanticEqual(a, b); e != nil || same {
		t.Fatal("raw短路后不应读未证normal", same, e)
	}
	b = a
	b.KnownMask[4] = 0
	b.Words[2] ^= 1 << 16
	if _, e := NativeSemanticEqual(a, b); !errors.Is(e, ErrNativePointUnknown) {
		t.Fatal("layer前必须按原顺序读normal", e)
	}
	b = a
	b.KnownMask[3] &^= 0xffff0000
	b.Words[2] ^= 0x550000f0
	if same, e := NativeSemanticEqual(a, b); e != nil || !same {
		t.Fatal("display/stamp/padding不属原比较域", same, e)
	}
	n, e := v.WithNormals([]NativePointNormal{{Slot: 40, Normal: [3]float32{0, 0, 1}}}, NativePointLimits{512 << 20, 10000})
	if e != nil || n.AuthorKey() != v.AuthorKey() || n.Info().Key == v.Info().Key {
		t.Fatal("normal生产冒作者变化或丢运行身份", e)
	}
	r, _ := n.Record(40)
	if r.Words[6] != 0x3f800000 || r.KnownMask[6] != 0xffffffff {
		t.Fatal("真实producer未物化normal词")
	}
	old, _ := v.Record(40)
	if old.Words[6] != 0 {
		t.Fatal("normal COW污染旧CP根")
	}
}

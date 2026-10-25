package special

import (
	"errors"
	"reflect"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
)

func r15Special(t *testing.T, records []RawRecord, alpha byte) (*Definition, *water.NativePointView, *ResourceUniverse) {
	t.Helper()
	in := r9Input(t, 8, 8, 2, 2, alpha, 2)
	id := FourCC{'C', '0', '0', '1'}
	in.Identity.DocumentID = "R15-literal"
	in.Records = records
	f := in.Footprints[0]
	height := in.Height
	lim := Limits{256, 1 << 20, 1 << 20, 128 << 20}
	native, e := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: [32]byte(in.Identity.W3ESHA), Width: 9, Height: 9, GroundCount: 1, CenterX: -1024, CenterY: -1024, DiskPoints: in.Points, Limits: water.NativePointLimits{512 << 20, 1 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	feet := make([]FootprintInput, len(records))
	for i := range feet {
		feet[i] = f
	}
	p, e := ProbeColdAdmission(ColdAdmissionInput{Identity: in.Identity, Native: native, Records: records, Footprints: feet, Height: height, Limits: lim})
	if e != nil {
		t.Fatal(e)
	}
	u, e := CompileResourceUniverse(ResourceUniverseInput{Identity: in.Identity, ResourceUniverseKey: Key{0x15}, SourceKey: Key{0x15, 1}, Height: height, Entries: []ResourceEntryInput{{TypeID: id, Footprint: f, Model: ModelRule{TypeID: id, File: "fixture", NumVar: 1, FileSourceKey: Key{1}, NumVarSourceKey: Key{2}}}, {TypeID: FourCC{'L', '0', '0', '1'}, Footprint: f, Model: ModelRule{TypeID: FourCC{'L', '0', '0', '1'}, File: "fixture", NumVar: 1, FileSourceKey: Key{1}, NumVarSourceKey: Key{2}}}, {TypeID: FourCC{'C', 'N', 'O', 'N'}, Footprint: FootprintInput{Kind: PathTexNone, FieldSourceKey: Key{8}}}}, AuthorTypes: []AuthorTypeInput{{TypeID: id, EffectiveCategory: 'C', CategorySourceKey: Key{9}, ClassCSourceKey: Key{10}}, {TypeID: FourCC{'C', 'N', 'O', 'N'}, EffectiveCategory: 'C', CategorySourceKey: Key{9}, ClassCSourceKey: Key{10}}}, Limits: lim})
	if e != nil {
		t.Fatal(e)
	}
	d, n, e := CompileCold(ColdInput{Identity: in.Identity, CapturedRevision: 1, AdmissionKey: p.Info().Key, Native: native, Records: records, Universe: u, Limits: lim})
	if e != nil {
		t.Fatal(e)
	}
	return d, n, u
}

func TestR15SpecialHotPlacementNativeReference(t *testing.T) {
	d, n, u := r15Special(t, nil, 0)
	old := n.Info().Key
	// 原两snap＋偶数校正：world(-512,-512)在9²点(4,4)，8²pathtex原点(3,3)。
	r, ok, e := u.PlacementOrigin(PlacementInput{TypeID: FourCC{'C', '0', '0', '1'}, World: [2]float32{-512, -512}, Center: [2]float32{-1024, -1024}, Native: n})
	if e != nil || !ok || r.X != 3 || r.Y != 3 || r.DiskValue != 0 {
		t.Fatal(r, ok, e)
	}
	q, ok, e := d.Candidate(r, n)
	if e != nil || !ok {
		t.Fatal(e)
	}
	var visited [][3]int32
	if e = q.VisitFlatten(0, func(x, y, delta int32) error { visited = append(visited, [3]int32{x, y, delta}); return nil }); e != nil {
		t.Fatal(e)
	}
	want := [][3]int32{{3, 3, 0}, {3, 4, 0}, {3, 5, 0}, {4, 3, 0}, {4, 4, 0}, {4, 5, 0}, {5, 3, 0}, {5, 4, 0}, {5, 5, 0}}
	if !reflect.DeepEqual(visited, want) {
		t.Fatal(visited)
	}
	after, ok, e := d.AppendAdmitted(r, Handle{}, q, true)
	if e != nil || !ok || after.Info().RuntimeCount != 1 || d.Info().RuntimeCount != 0 || n.Info().Key != old {
		t.Fatal(e)
	}
	rr, _ := after.Runtime(0)
	if rr.Range != (Range{3, 3, 4, 4}) || rr.Variation != 0 {
		t.Fatal(rr)
	}
	negative, nn, _ := r15Special(t, nil, 11)
	q, ok, e = negative.Candidate(RawRecord{TypeID: r.TypeID, X: 2, Y: 2}, nn)
	if e != nil || !ok {
		t.Fatal(e)
	}
	if e = q.VisitFlatten(0, func(_, _ int32, delta int32) error {
		if delta != -1 {
			t.Fatal(delta)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}
func TestR15SpecialConflictAndSwapNativeReference(t *testing.T) {
	id := FourCC{'C', '0', '0', '1'}
	d, n, _ := r15Special(t, []RawRecord{{TypeID: id, X: 1, Y: 1}, {TypeID: id, X: 5, Y: 1}, {TypeID: id, X: 1, Y: 5}}, 0)
	q, _, e := d.Candidate(RawRecord{TypeID: id, X: 1, Y: 1}, n)
	if e != nil {
		t.Fatal(e)
	}
	origins, e := d.ConflictingOrigins(q, n.Record)
	if e != nil || !reflect.DeepEqual(origins, [][2]int32{{1, 1}}) {
		t.Fatal(origins, e)
	}
	// 两cell域不交、共顶点期望层2与3相撞，必须按原序收集两个相邻origin。
	point, _ := n.Record(1*9 + 3)
	value, _ := n.AuthorPoint(1*9 + 3)
	value[6] = value[6]&0xf0 | 3
	changed := water.EncodeNativeAuthor(point, value)
	patch, e := n.Apply([]water.NativePointWrite{{SourceSlot: 12, TargetSlot: 12, Before: point, After: changed}}, water.NativePointLimits{512 << 20, 1 << 20})
	if e != nil {
		t.Fatal(e)
	}
	neighbour, ok, e := d.Candidate(RawRecord{TypeID: id, X: 3, Y: 1}, patch.Next)
	if e != nil || !ok {
		t.Fatal(e)
	}
	origins, e = d.ConflictingOrigins(neighbour, patch.Next.Record)
	if e != nil || !reflect.DeepEqual(origins, [][2]int32{{1, 1}, {5, 1}}) {
		t.Fatal("共顶点冲突或原序不符", origins, e)
	}
	a, _, h, ok, e := d.RemoveOrigin(1, 1)
	if e != nil || !ok || h.Slot != 0 {
		t.Fatal(e)
	}
	r0, _ := a.Runtime(0)
	r1, _ := a.Runtime(1)
	if r0.X != 1 || r0.Y != 5 || r1.X != 5 || r1.Y != 1 {
		t.Fatal(r0, r1)
	}
	back, ok, e := a.Append(RawRecord{TypeID: id, X: 1, Y: 1}, h, n, false)
	if e != nil || !ok {
		t.Fatal(e)
	}
	last, _ := back.Runtime(2)
	if last.X != 1 || last.Y != 1 {
		t.Fatal(last)
	}
	bad, _, _ := r15Special(t, nil, 0)
	if _, _, e = bad.Append(RawRecord{TypeID: FourCC{'L', '0', '0', '1'}, X: 1, Y: 1}, Handle{}, n, true); e == nil {
		t.Fatal("冷legacy被热分类反向放开")
	}
}
func TestR15SpecialColdHotEligibilityAndNativeKnown(t *testing.T) {
	legacy := RawRecord{TypeID: FourCC{'L', '0', '0', '1'}, DiskValue: 91, X: 2, Y: 2}
	d, n, u := r15Special(t, []RawRecord{legacy, {TypeID: legacy.TypeID, DiskValue: 77, X: -2, Y: 1}}, 0)
	if d.Info().RuntimeCount != 1 || u.AuthorEligible(legacy.TypeID) {
		t.Fatal("冷active错误套热C门")
	}
	raw, _ := d.Raw(0)
	r, _ := d.Runtime(0)
	if raw.Record.DiskValue != 91 || r.Variation != 0 {
		t.Fatal(raw, r)
	}
	if n.SpecialCoverageInfo().KnownCoveredSlots != 4 {
		t.Fatal(n.SpecialCoverageInfo())
	}
	if _, e := n.Require(0, [7]uint32{0, 0, 0, 0xffff0000}); !errors.Is(e, water.ErrNativePointUnknown) {
		t.Fatal("未知padding被填零", e)
	}
	empty, base, _ := r15Special(t, nil, 0)
	if empty.Info().RuntimeCount != 0 || base.SpecialCoverageInfo().CoverageKey != ([32]byte{}) {
		t.Fatal("空cold伪造clear")
	}
	bad := ColdInput{Identity: u.Info().Identity, CapturedRevision: 1, AdmissionKey: Key{99}, Native: n, Records: []RawRecord{legacy}, Universe: u, Limits: Limits{256, 1 << 20, 1 << 20, 128 << 20}}
	if _, _, e := CompileCold(bad); e == nil {
		t.Fatal("Probe换输入被接纳")
	}
}

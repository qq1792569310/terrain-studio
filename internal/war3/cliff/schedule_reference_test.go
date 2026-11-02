package cliff

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func r11ScheduleInput(s *State, rect [4]float32) ScheduleInput {
	q := s.ScheduleInfo()
	c := ScheduleCamera{ProfileKey: Key{1}, SourceKey: Key{2}, Width: 1280, Height: 780, Rect: rect}
	for i := range c.Planes {
		c.Planes[i][3] = -1
	}
	return ScheduleInput{DocID: s.stamp.DocumentID, AuthorRevision: s.stamp.Revision, BeforeOrder: q.Order, AfterOrder: q.Order + 1, Tick: q.Tick, BeforeSurfaceKey: s.key, BeforeScheduleKey: q.Key, CurrentPaletteKey: s.PaletteKey(), LayoutKey: s.layout.info.Key, Camera: c, Policy: SchedulePolicy{Key: Key{3}, BootstrapKey: q.BootstrapKey, EditorPathingEnabled: true, EvictInactiveEnabled: true}}
}

func r86nColdScheduleReference(before *State) *State {
	n := before.Clone()
	r := &scheduleRoot{tileQuery: newNativeTileQuery(n)}
	h := sha256.New()
	h.Write([]byte("V3LogicalColdBounds1/PNUp1"))
	h.Write(n.layout.info.Key[:])
	for _, id := range n.layout.ColdChunkOrder() {
		bounds := chunkStoredBounds(n, id)
		v := ChunkSchedule{ID: id, Dirty: 0x8000, StoredBounds: bounds, StoredBoundsKey: boundsKey(bounds)}
		h.Write(v.StoredBoundsKey[:])
		scheduleSet(r, v)
	}
	copy(r.bootstrap[:], h.Sum(nil))
	r.seal(n.layout)
	n.schedule = r
	n.refreshTopologyCost()
	n.seal()
	return n
}

func r86nCompareColdSchedule(t *testing.T, before, cold *State) {
	t.Helper()
	reference := r86nColdScheduleReference(before)
	if cold.Info() != reference.Info() || cold.ScheduleInfo() != reference.ScheduleInfo() ||
		cold.NativeTileQueryInfo() != reference.NativeTileQueryInfo() ||
		!reflect.DeepEqual(cold.ScheduleChunks(), reference.ScheduleChunks()) {
		t.Fatal("按页冷调度与逐块构造的正文或身份不同")
	}
	if owned := r87cUnionOracle([]*State{cold}, nil); cold.Cost().OwnedBytes != owned {
		t.Fatal("冷调度自有量与独立并集不同", cold.Cost().OwnedBytes, owned)
	}
}

func r11ScheduleScaleReference(t *testing.T) {
	for _, tc := range []struct {
		edge  uint32
		count int
	}{{33, 64}, {65, 256}} {
		t.Run(fmt.Sprintf("%d点", tc.edge), func(t *testing.T) {
			s, snap, _ := r10TopologyFixture(t, tc.edge, tc.edge, 14, false, 1, true)
			before := s.Info()
			cold, e := ColdSchedule(s, rlimits())
			if e != nil {
				t.Fatal(e)
			}
			r86nCompareColdSchedule(t, s, cold)
			if s.Info() != before {
				t.Fatal("冷调度构造改写前驱")
			}
			old := cold.Info()
			oldChunks := cold.ScheduleChunks()
			in := r11ScheduleInput(cold, [4]float32{-20000, -20000, 20000, 20000})
			in.CandidateBytes = 24 << 20
			calls := 0
			p, e := PrepareScheduleConsumed(cold, in, snap, rlimits(), func(step ScheduleExecution) error {
				calls++
				if step.Kind != ScheduleBuild || step.Surface.ScheduleInfo().Tick != 0 {
					t.Fatal("Stage不是原物理Build阶段")
				}
				return nil
			})
			if e != nil {
				t.Fatal("正常全域首维护被固定收费拒绝", tc.edge, e)
			}
			if calls != tc.count || len(p.Rebuilt) != tc.count || len(p.Executions) != 0 || p.After.Tick != 1 || p.After.ResidentCount != uint32(tc.count) || p.PeakBytes > 24<<20 {
				t.Fatal("全域逐块/峰值/同步消费错误", p.After, calls, p.PeakBytes)
			}
			r86kScheduleSealAndRetained(t, cold, p)
			for i := 0; i < 3; i++ {
				before := p.Next
				info := before.Info()
				chunks := before.ScheduleChunks()
				snap.Stamp = before.stamp
				in = r11ScheduleInput(before, [4]float32{-20000, -20000, 20000, 20000})
				in.CandidateBytes = 24 << 20
				q, e := PrepareScheduleConsumed(before, in, snap, rlimits(), func(ScheduleExecution) error { t.Fatal("clean tick重建派生"); return nil })
				if e != nil {
					t.Fatal(e)
				}
				if q.After.Tick != uint32(i+2) || q.After.Order != uint64(i+2) || len(q.Actions) != 0 || len(q.Rebuilt) != 0 || len(q.Executions) != 0 || q.RetainedBytes > 4<<20 {
					t.Fatal("clean未保真实Tick/Order或冒重体", q.After, q.RetainedBytes)
				}
				for _, c := range q.Next.ScheduleChunks() {
					if c.LastUse != uint32(i+1) || c.Flags != 3 || c.Dirty != 0 || !c.CachePresent {
						t.Fatal("原LastUse/resident/built/cache错误", c)
					}
				}
				if before.Info() != info || !reflect.DeepEqual(before.ScheduleChunks(), chunks) {
					t.Fatal("clean写穿旧CP")
				}
				r86kScheduleSealAndRetained(t, before, q)
				p = q
			}
			if cold.Info() != old || !reflect.DeepEqual(cold.ScheduleChunks(), oldChunks) {
				t.Fatal("首冷根被写穿")
			}
			owned, e := OwnedUnionBytes([]*State{p.Next, p.Next})
			if e != nil || owned != p.Next.Cost().OwnedBytes {
				t.Fatal("同一分配按引用数重复收费", e, owned, p.Next.Cost())
			}
		})
	}
	t.Run("跨页末尾冷目录", func(t *testing.T) {
		s, _, _ := r10TopologyFixture(t, 69, 69, 14, false, 1, true)
		before := s.Info()
		cold, e := ColdSchedule(s, rlimits())
		if e != nil {
			t.Fatal(e)
		}
		r86nCompareColdSchedule(t, s, cold)
		if len(cold.ScheduleChunks()) != 289 || s.Info() != before {
			t.Fatal("跨页冷目录缺块或改写前驱")
		}
	})
}

func r86nCheckStageMemory(t *testing.T, before, stage *State) {
	t.Helper()
	if want := r87cUnionOracle([]*State{stage}, nil); stage.Cost().OwnedBytes != want {
		t.Fatal("Stage单根自有量与独立并集不同", stage.Cost().OwnedBytes, want)
	}
	states := []*State{before, stage}
	got, e := OwnedUnionBytes(states)
	if want := r87cUnionOracle(states, nil); e != nil || got != want {
		t.Fatal("Stage与旧根并集不同", got, want, e)
	}
	if got, want := NewOwnedBytes(before, stage), r87cUnionOracle([]*State{stage}, []*State{before}); got != want {
		t.Fatal("Stage相对旧根新增量不同", got, want)
	}
	slow := stage.Clone()
	slow.freezeMemory()
	if slow.Cost().OwnedBytes != stage.Cost().OwnedBytes || slow.memory.receipt.exported != stage.memory.receipt.exported {
		t.Fatal("Stage轻量封存与完整冻结的自有量或导出量不同")
	}
}

func r11ScheduleStagePins(t *testing.T) {
	s, snap, cat := r11ScheduledFixture(t)
	wall := r10WallInput(s, snap, cat)
	author, _, e := PrepareAuthor(s, wall, 1)
	if e != nil {
		t.Fatal(e)
	}
	wallSnapshot := snap
	wallSnapshot.Stamp = author.After().stamp
	wallSnapshot.View.Points = append([][7]byte(nil), snap.View.Points...)
	for _, c := range wall.Changes {
		wallSnapshot.View.Points[c.Index] = c.After
	}
	r86rTopologyQualification(t, author.After(), wallSnapshot, cat)
	native, nativeSnapshot, nativeCatalog, _, _ := r15Cliff(t)
	r86rTopologyQualification(t, native, nativeSnapshot, nativeCatalog)
	info := s.Info()
	chunks := s.ScheduleChunks()
	stop := errors.New("受控同步消费失败")
	in := r11ScheduleInput(s, [4]float32{-4096, -4096, 8192, 8192})
	in.CandidateBytes = 24 << 20
	seen := 0
	if _, e := PrepareScheduleConsumed(s, in, snap, rlimits(), func(ScheduleExecution) error {
		seen++
		if seen == 2 {
			return stop
		}
		return nil
	}); !errors.Is(e, stop) || s.Info() != info || !reflect.DeepEqual(s.ScheduleChunks(), chunks) {
		t.Fatal("consumer失败发布半事务", e)
	}
	var last *State
	var lastInfo StateInfo
	var lastChunks []ChunkSchedule
	var stageInfos []StateInfo
	var stageSchedules []ScheduleSummary
	p, e := PrepareScheduleConsumed(s, in, snap, rlimits(), func(step ScheduleExecution) error {
		if last != nil && (last.Info() != lastInfo || !reflect.DeepEqual(last.ScheduleChunks(), lastChunks)) {
			t.Fatal("上一BP pin的Stage被writer写穿")
		}
		r86nCheckStageMemory(t, s, step.Surface)
		if last != nil {
			states := []*State{last, step.Surface}
			got, e := OwnedUnionBytes(states)
			if want := r87cUnionOracle(states, nil); e != nil || got != want {
				t.Fatal("连续Stage共享票据并集不同", got, want, e)
			}
		}
		last = step.Surface
		lastInfo = last.Info()
		lastChunks = last.ScheduleChunks()
		stageInfos = append(stageInfos, lastInfo)
		stageSchedules = append(stageSchedules, last.ScheduleInfo())
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if len(p.Executions) != 0 || last == nil || last.ScheduleInfo().Tick != 0 || last.Info() != lastInfo || !reflect.DeepEqual(last.ScheduleChunks(), lastChunks) {
		t.Fatal("最终封口写穿最后Stage或残留Execution")
	}
	r86kScheduleSealAndRetained(t, s, p)
	collector, e := PrepareSchedule(s, in, snap, rlimits())
	if e != nil {
		t.Fatal(e)
	}
	if len(collector.Executions) != 16 || len(stageInfos) != len(collector.Executions) || collector.Executions[0].Surface.ScheduleInfo().Tick != 0 || collector.Executions[0].Surface.ScheduleChunks()[0].Flags != 2 || collector.RetainedBytes <= p.RetainedBytes {
		t.Fatal("收集入口未冻结/未按真保留收费")
	}
	for i, step := range collector.Executions {
		r86nCheckStageMemory(t, s, step.Surface)
		if step.Surface.Info() != stageInfos[i] || step.Surface.ScheduleInfo() != stageSchedules[i] {
			t.Fatal("同步Stage与收集阶段的身份或自有量不同", i)
		}
	}
	r86kScheduleSealAndRetained(t, s, collector)
	if collector.After != p.After || collector.Next.Info().Key != p.Next.Info().Key {
		t.Fatal("同步消费与收集改变最终coverage或Surface键")
	}
	in.CandidateBytes = p.PeakBytes - 1
	if failed, e := PrepareScheduleConsumed(s, in, snap, rlimits(), func(ScheduleExecution) error { return nil }); e == nil || failed.Next != nil || s.Info() != info || !reflect.DeepEqual(s.ScheduleChunks(), chunks) {
		t.Fatal("少于真实峰值仍发构造信用或改写旧根", e)
	}
	in.CandidateBytes = 1024
	if _, e = PrepareScheduleConsumed(s, in, snap, rlimits(), nil); e == nil || s.Info() != info {
		t.Fatal("分配前小预算拒绝未保原根")
	}
}

func r86rTopologyQualification(t *testing.T, before *State, snapshot GroundSnapshot, catalog *TopologyCatalog) {
	t.Helper()
	oldInfo, oldChunks := before.Info(), before.ScheduleChunks()
	oldNative := before.NativePoints()
	var oldNativeKey [32]byte
	if oldNative != nil {
		oldNativeKey = oldNative.Info().Key
	}
	points := make([]SurfacePoint, snapshot.View.PointCount())
	for q := range points {
		var e error
		points[q], e = before.Point(PointID(q))
		if e != nil {
			t.Fatal(e)
		}
	}
	in := TopologyInput{UpdateInput: UpdateInput{Before: snapshot, Next: before.stamp, Limits: rlimits()}, Catalog: catalog, Layers: before.LayerState(), Work: TopologyWork{DirtyRebuildChunks: []ChunkID{5}, QualificationPoints: []PointID{144}, TraceKey: Key{86, 18}, Ramp: true, nativeBaseline: snapshot.View.Native}}
	full, e := guardNativeRead(func() (*TopologyPlan, error) {
		return prepareTopologyWithSealNative(before, in, nil, nil, true)
	})
	if e != nil {
		t.Fatal("完整资格参考未到达被测阶段", e)
	}
	lean, e := guardNativeRead(func() (*TopologyPlan, error) {
		return prepareTopologyWithSealNative(before, in, nil, nil, false)
	})
	if e != nil {
		t.Fatal(e)
	}
	// 正文逐字段比较，只另核物理票据账与原生根身份，不把分配地址作内容预期。
	a, b := *lean.After(), *full.After()
	a.memory, b.memory = nil, nil
	a.native, b.native = nil, nil
	if !reflect.DeepEqual(a, b) || lean.After().Info() != full.After().Info() || lean.After().Cost() != full.After().Cost() {
		t.Fatal("省资格目录改变完整after或State成本")
	}
	x, y := lean.Patch(), full.Patch()
	x.Next, y.Next = nil, nil
	if !reflect.DeepEqual(x, y) {
		t.Fatal("省资格目录改变实际patch")
	}
	for _, p := range []*TopologyPlan{full, lean} {
		if owned := r87cUnionOracle([]*State{p.After()}, nil); p.After().Cost().OwnedBytes != owned || p.patch.OwnedBytes != owned || p.info.AfterKey != p.After().Info().Key {
			t.Fatal("after真实票据账/patch.Owned/AfterKey不符")
		}
	}
	if (lean.After().NativePoints() == nil) != (full.After().NativePoints() == nil) {
		t.Fatal("省资格目录改变Native存在性")
	}
	if n, expected := lean.After().NativePoints(), full.After().NativePoints(); n != nil {
		if n.Info() != expected.Info() {
			t.Fatal("省资格目录改变Native源或结果键")
		}
		for q := uint32(0); q < n.Info().PointCount; q++ {
			a, ea := n.Record(q)
			b, eb := expected.Record(q)
			if ea != nil || eb != nil || a != b {
				t.Fatal("省资格目录改变原生记录或已知位", q, ea, eb)
			}
		}
	}
	q := full.qualification
	planDelta := uint64(len(q.QualificationPoints)+len(q.QualificationCells)+len(q.QualificationChunks)) * 4
	retainedDelta := uint64(cap(q.NativeVisits)+cap(q.ReverseVisits)+cap(q.Execution)+cap(q.PointNormalWrites)+cap(q.SurfaceCells)+cap(q.QualificationPoints)+cap(q.QualificationCells)+cap(q.QualificationChunks)) * 4
	if planDelta == 0 || retainedDelta == 0 || !reflect.DeepEqual(lean.qualification, HeightClosure{}) || full.info.PlanBytes != lean.info.PlanBytes+planDelta || full.RetainedMetadataBytes() != lean.RetainedMetadataBytes()+retainedDelta {
		t.Fatal("临时资格元数据未按真实省掉的正文减账", full.info.PlanBytes, lean.info.PlanBytes, planDelta, retainedDelta)
	}
	fullInfo := full.Info()
	fullInfo.PlanBytes = lean.Info().PlanBytes
	if fullInfo != lean.Info() {
		t.Fatal("省资格目录改变其它Plan信息")
	}
	qa, ea := full.After().HeightDependencies().Query([]PointID{144})
	qb, eb := lean.After().HeightDependencies().Query([]PointID{144})
	if ea != nil || eb != nil || !reflect.DeepEqual(qa, qb) {
		t.Fatal("真实依赖目录或后继查询改变", ea, eb)
	}
	bad := in
	bad.Work = TopologyWork{QualificationPoints: []PointID{PointID(len(points))}, TraceKey: in.Work.TraceKey}
	if p, e := PrepareTopology(before, bad); e == nil || p != nil {
		t.Fatal("普通作者入口漏掉显式资格拒绝", e)
	}
	if p, e := PrepareTopologyWithWorkspace(before, bad, func(uint64, uint64) error { return nil }); e == nil || p != nil {
		t.Fatal("已付作者入口漏掉显式资格拒绝", e)
	}
	if before.Info() != oldInfo || before.NativePoints() != oldNative || !reflect.DeepEqual(before.ScheduleChunks(), oldChunks) || oldNative != nil && oldNative.Info().Key != oldNativeKey {
		t.Fatal("参考/减负/拒绝路径改写旧根")
	}
	for q, old := range points {
		if point, e := before.Point(PointID(q)); e != nil || point != old {
			t.Fatal("旧根点正文被写穿", q, e)
		}
	}
}

func r86kScheduleSealAndRetained(t *testing.T, before *State, p SchedulePatch) {
	t.Helper()
	states := []*State{p.Next}
	for _, step := range p.Executions {
		states = append(states, step.Surface)
	}
	if want := r87cUnionOracle(states, []*State{before}) + schedulePatchBytes(p); p.RetainedBytes != want {
		t.Fatal("最终R未按返回根独立去重或混入临时pinned", p.RetainedBytes, want)
	}
	if want := r87cUnionOracle([]*State{p.Next}, nil); p.Next.Cost().OwnedBytes != want {
		t.Fatal("键封存后cached owned与真实正文不符", p.Next.Cost().OwnedBytes, want)
	}
	info := p.Next.Info()
	fast := p.Next.Clone()
	frozen := fast.memory
	fast.sealKeys()
	if fast.memory != frozen || fast.Info() != info || p.Next.Info() != info {
		t.Fatal("只改键的封存重冻正文或改变身份")
	}
	// 慢封口用独立schedule小头，不能写入已返回的根。
	slow := p.Next.Clone()
	root := *slow.schedule
	slow.schedule = &root
	sealScheduleCoverage(slow)
	if slow.Info().Key != info.Key || slow.Info().DerivedKey != info.DerivedKey || slow.ScheduleInfo() != p.After || p.Next.Info() != info {
		t.Fatal("hash-only末封口与完整freeze封口的键不同")
	}
}

func r11ScheduledFixture(t *testing.T) (*State, GroundSnapshot, *TopologyCatalog) {
	t.Helper()
	s, snap, cat := r10TopologyFixture(t, 17, 17, 14, false, 1, true)
	n, e := ColdSchedule(s, rlimits())
	if e != nil {
		t.Fatal(e)
	}
	return n, snap, cat
}
func r11ScheduleMaintain(t *testing.T, s *State, snap GroundSnapshot, rect [4]float32) SchedulePatch {
	t.Helper()
	snap.Stamp = s.stamp
	snap.View.Patch = nil
	p, e := PrepareSchedulePathingConsumed(s, r11ScheduleInput(s, rect), snap, rlimits(), nil, r21SchedulePathingReference)
	if e != nil {
		t.Fatal(e)
	}
	return p
}

// Standalone声明每格selector1前后均为0；只证调度/BP阶段，不冒Doc真实WPM规则。
func r21SchedulePathingReference(step ScheduleExecution) (SchedulePathingResult, error) {
	if step.Kind != SchedulePathing || step.Surface == nil {
		return SchedulePathingResult{}, fault(IdentityMismatch, "reference-pathing", "参考阶段身份无效")
	}
	g := step.Surface.Layout().Info()
	x, y := uint32(step.Chunk)%g.ChunkWidth*16, uint32(step.Chunk)/g.ChunkWidth*16
	return SchedulePathingResult{VisitedCells: (min(x+16, g.CellWidth*4) - x) * (min(y+16, g.CellHeight*4) - y)}, nil
}
func r11ScheduleEdges(t *testing.T) {
	t.Helper()
	box := AABB{Min: Vec3{}, Max: Vec3{1, 1, 1}}
	camera := ScheduleCamera{}
	for i := range camera.Planes {
		camera.Planes[i][3] = -1
	}
	if !scheduleFrustum(box, camera) {
		t.Fatal("负面内点被拒")
	}
	camera.Planes[0][3] = 0
	if scheduleFrustum(box, camera) {
		t.Fatal("+0应拒绝")
	}
	camera.Planes[0] = [4]float32{math.Float32frombits(0x80000000), math.Float32frombits(0x80000000), math.Float32frombits(0x80000000), math.Float32frombits(0x80000000)}
	if !scheduleFrustum(box, camera) {
		t.Fatal("全负零存值sign应接受")
	}
}

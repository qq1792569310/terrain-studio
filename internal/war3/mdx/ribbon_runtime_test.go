package mdx

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"unsafe"
)

func r16Snapshot(t testing.TB, s *RibbonModelState) *RibbonRenderSnapshot {
	t.Helper()
	in := RibbonSnapshotInput{s.stamp}
	q, err := QuoteRibbonSnapshot(in, []*RibbonModelState{s})
	if err != nil {
		t.Fatal(err)
	}
	v, err := SnapshotRibbon(in, []*RibbonModelState{s}, q, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func TestR16RibbonRuntimeCloneAbortAndWarmRoots(t *testing.T) {
	s := r16Publish(t, r16New(t, r16Compile(t, r16Source("", 0))), 1, 0, 0)
	s = r16Publish(t, s, 2, 250, 4)
	oldHash := s.digest
	old := r16Snapshot(t, s)
	clone, err := s.CloneNative(RibbonModelKey{"other", 9, 2}, 500, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	if clone.rings[0] == s.rings[0] || &clone.rings[0].vertices[0] == &s.rings[0].vertices[0] || clone.rings[0].head != s.rings[0].head || clone.rings[0].lastTick != 250 {
		t.Fatal("native clone丢活环或未深拷")
	}
	c := r16Candidate(t, s, 3, 1)
	ticks := 0
	sentinel := errors.New("受控clock失败")
	if err = c.Publish(r16Pose(8), ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { ticks++; return 0, sentinel }}); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	if _, _, err = c.Freeze(); !errors.Is(err, sentinel) {
		t.Fatal("失败候选可以接纳", err)
	}
	c.Abort()
	if s.digest != oldHash || ticks != 1 || s.WarmClone() != s {
		t.Fatal("Abort/Warm回写旧根")
	}
	v, _ := old.Vertex(0, 0)
	if v.Position != ([3]float32{4, -1, 0}) {
		t.Fatal("旧snapshot受失败污染", v)
	}
}
func TestR16RibbonSnapshotPhysicalSlotsKnownAndBorrowing(t *testing.T) {
	s := r16Publish(t, r16New(t, r16Compile(t, r16Source("", 0))), 1, 0, 0)
	snap := r16Snapshot(t, s)
	e, _ := snap.Emitter(0)
	if snap.EmitterCount() != 1 || e.IndexCount != 0 || e.VertexCount != 20 || e.SourceOrdinal != 0 {
		t.Fatal("空环目录或原capacity丢失", e)
	}
	for i := uint32(0); i < e.VertexCount; i++ {
		v, err := snap.Vertex(0, i)
		if err != nil {
			t.Fatal(err)
		}
		if i > 1 && v != (RibbonVertex{}) {
			t.Fatal("原初始化全槽不是已证+0", i, v)
		}
	}
	s2 := r16Publish(t, s, 2, 250, 4)
	newSnap := r16Snapshot(t, s2)
	e2, _ := newSnap.Emitter(0)
	if e2.IndexCount != 4 || e2.Head != 1 || e2.Tail != 0 {
		t.Fatal(e2)
	}
	for i, want := range []uint16{0, 1, 2, 3} {
		got, err := newSnap.Index(0, uint32(i))
		if err != nil || got != want {
			t.Fatal("原WORD被compact／改序", i, got, err)
		}
	}
	value, _ := newSnap.Vertex(0, 0)
	value.Position[0] = 999
	again, _ := newSnap.Vertex(0, 0)
	if again.Position[0] != 4 {
		t.Fatal("getter返回可写正文")
	}
	if old, _ := snap.Emitter(0); old.IndexCount != 0 {
		t.Fatal("新发布污染旧冻结根")
	}
	in := RibbonSnapshotInput{s2.stamp}
	models := []*RibbonModelState{s2}
	q, _ := QuoteRibbonSnapshot(in, models)
	own, err := SnapshotRibbon(in, models, q, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	models[0] = nil
	if _, err = own.Model(0); err != nil {
		t.Fatal("snapshot借调用者目录", err)
	}
	if _, err = own.Index(0, 4); err == nil {
		t.Fatal("允许越过真实WORD片段")
	}
}
func TestR16RibbonBudgetsReserveBeforeClockAndUnionRoots(t *testing.T) {
	d := r16Compile(t, r16Source("", 0))
	q, err := QuoteNewRibbonModel(d)
	if err != nil {
		t.Fatal(err)
	}
	b := r16Budget()
	b.MaxRuntimeBytes = q.RuntimePeakUpper - 1
	if _, err = NewRibbonModel(d, RibbonModelCreateInput{RibbonModelKey{"r16", 1, 1}, b}); !errors.Is(err, ErrRibbonBudget) {
		t.Fatal("New差一未拒", err)
	}
	s := r16Publish(t, r16New(t, d), 1, 0, 0)
	uq, _ := s.QuoteUpdate(1)
	b = r16Budget()
	b.MaxRuntimeBytes = uq.RuntimePeakUpper - 1
	calls := 0
	if c, e := s.BeginUpdate(r16Stamp(2), uq, b); !errors.Is(e, ErrRibbonBudget) {
		if c != nil {
			_ = c.Publish(r16Pose(0), ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { calls++; return 0, nil }})
		}
		t.Fatal("Begin峰值未先拒", e)
	}
	if calls != 0 {
		t.Fatal("预算失败先读clock")
	}
	cq, _ := s.QuoteNativeClone()
	b = r16Budget()
	b.MaxRuntimeBytes = cq.RuntimePeakUpper - 1
	if _, err = s.CloneNative(RibbonModelKey{"r16", 2, 1}, 0, b); !errors.Is(err, ErrRibbonBudget) {
		t.Fatal("clone峰值差一", err)
	}
	snap := r16Snapshot(t, s)
	sq, _ := QuoteRibbonSnapshot(RibbonSnapshotInput{s.stamp}, []*RibbonModelState{s})
	b = r16Budget()
	b.MaxSnapshotBytes = sq.FrozenPeakUpper - 1
	if _, err = SnapshotRibbon(RibbonSnapshotInput{s.stamp}, []*RibbonModelState{s}, sq, b); !errors.Is(err, ErrRibbonBudget) {
		t.Fatal("snapshot差一", err)
	}
	one, err := RibbonRootsOwnedBytes([]RibbonBudgetRoot{{Model: s, Snapshot: snap}})
	if err != nil {
		t.Fatal(err)
	}
	duplicate, err := RibbonRootsOwnedBytes([]RibbonBudgetRoot{{Snapshot: snap}, {Model: s}, {Publication: s.publication}, {Snapshot: snap}})
	if err != nil || one != duplicate || one.TotalBytes != one.ModelBytes+one.PublicationBytes+one.SnapshotBytes {
		t.Fatal("并集重复／归域随顺序移动", one, duplicate, err)
	}
	// 65节点使第二套pose正文大于旧512裕量；尺寸直接从真实struct和slice容量推导。
	var nodes strings.Builder
	nodes.WriteString(r16Node(0, -1))
	for i := 1; i <= 64; i++ {
		fmt.Fprintf(&nodes, `Helper "h%d" { ObjectId %d, Parent 0, }`, i, i)
	}
	large := r16New(t, r16Compile(t, r16Source(nodes.String(), 65)))
	withPose := r16Publish(t, large, 10, 0, 0)
	headerBytes := uint64(unsafe.Sizeof(ModelPublication{}))
	poseBodyBytes := uint64(cap(withPose.publication.globals))*uint64(unsafe.Sizeof(uint32(0))) + uint64(cap(withPose.publication.stacks)+cap(withPose.publication.worlds))*uint64(unsafe.Sizeof(nativeNodeMatrix{}))
	oldPublicationBytes := headerBytes + poseBodyBytes + uint64(len(withPose.publication.info.DocID)+len(withPose.publication.info.Key.DocID)+len(withPose.publication.info.LastPoseStamp.DocID))
	oldOnePoseQuote := oldPublicationBytes + headerBytes + poseBodyBytes + 512
	if oldOnePoseQuote >= oldPublicationBytes+headerBytes*2+poseBodyBytes*2 {
		t.Fatal("反例节点数不足以暴露旧单pose报价")
	}
	for _, base := range []struct {
		name  string
		state *RibbonModelState
		old   uint64
	}{{"未发布", large, 0}, {"保旧根", withPose, oldPublicationBytes}} {
		var previous RibbonUpdateQuote
		for poses := uint32(0); poses <= 3; poses++ {
			t.Run(fmt.Sprintf("冻结峰值/%s/pose%d", base.name, poses), func(t *testing.T) {
				quote, e := base.state.QuoteUpdate(poses)
				if e != nil {
					t.Fatal(e)
				}
				expected := base.old + headerBytes
				if poses > 0 {
					expected = base.old + headerBytes*2 + poseBodyBytes
				}
				if poses > 1 {
					expected += poseBodyBytes
				}
				if quote.FrozenPeakUpper < expected {
					t.Fatal("冻结报价少于独立并存尺寸", quote.FrozenPeakUpper, expected)
				}
				if poses == 3 && (quote.FrozenPeakUpper != previous.FrozenPeakUpper || quote.RetainedUpper != previous.RetainedUpper || quote.AdditionalPeakUpper != previous.AdditionalPeakUpper) {
					t.Fatal("第三次pose仍累计历史正文", previous, quote)
				}
				previous = quote
				limit := r16Budget()
				limit.MaxSnapshotBytes = quote.FrozenPeakUpper - 1
				ticks := 0
				hooks := ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { ticks++; return uint32(ticks), nil }}
				candidate, e := base.state.BeginUpdate(r16Stamp(11), quote, limit)
				if candidate != nil {
					defer candidate.Abort()
					_ = candidate.Publish(r16Pose(0), hooks)
				}
				if !errors.Is(e, ErrRibbonBudget) || ticks != 0 {
					t.Fatal("冻结差一预算未在取clock前拒绝", e, ticks)
				}
				limit.MaxSnapshotBytes = quote.FrozenPeakUpper
				candidate, e = base.state.BeginUpdate(r16Stamp(11), quote, limit)
				if e != nil {
					t.Fatal("恰好冻结预算被拒绝", e)
				}
				defer candidate.Abort()
				for i := uint32(0); i < poses; i++ {
					if e = candidate.Publish(r16Pose(float32(i)), hooks); e != nil {
						t.Fatal("恰好冻结预算不能完成已报价pose", e)
					}
				}
				if _, _, e = candidate.Freeze(); e != nil || ticks != int(poses) {
					t.Fatal("恰好预算冻结或取clock次数错误", e, ticks)
				}
			})
		}
	}
	ps := r13System(t)
	small := PRE2Budget{MaxRuntimeBytes: 1024, MaxSnapshotBytes: 1024}
	tightened, err := ps.BeginStep(r13Stamp("r16"), small)
	if err != nil {
		t.Fatal("小空候选在配置上界内应可接纳", err)
	}
	restored, err := tightened.BeginStep(r13Stamp("r16"))
	if err != nil || restored.options.Budget != ps.configuredBudget {
		t.Fatal("前事件收窄永久降低省略参数的下一事件天花板", err)
	}
	if _, err = ps.BeginStep(r13Stamp("r16"), PRE2Budget{MaxRuntimeBytes: 5 << 20}); !errors.Is(err, ErrPRE2Budget) {
		t.Fatal("事件预算越配置天花板", err)
	}
}

package mdx

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

func r16MixedSource(pre2 bool) []byte {
	nodes := `Bone "b" { ObjectId 0, }` + r16Node(1, 0)
	count := 2
	if pre2 {
		p := string(r13PRE2Source(1, "", "", nil))
		p = p[strings.Index(p, "ParticleEmitter2"):strings.Index(p, "PivotPoints")]
		p = strings.Replace(p, "ObjectId 0,", "ObjectId 2, Parent 0,", 1)
		nodes += p
		count = 3
	}
	return append(r16Source(nodes, count), []byte(`Geoset { Vertices 3 { {0,0,0},{1,0,0},{0,1,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }`)...)
}
func r16PRE2Candidate(t testing.TB, s *PRE2System, stamp RibbonFrameStamp) *PRE2System {
	t.Helper()
	v, err := s.BeginStep(PRE2ClockStamp{DocID: stamp.DocID, Revision: stamp.Revision, TerrainOrder: stamp.TerrainOrder, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, StepSerial: stamp.SampleSerial, PosePublishSerial: stamp.PosePublishSerial, CameraRevision: stamp.CameraRevision})
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func r16PRE2Definition(t testing.TB, source []byte) *PRE2Definition {
	t.Helper()
	d, err := CompilePRE2(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	return d
}
func TestR16RibbonControllerIntegerSequencePauseAndClone(t *testing.T) {
	s := r16New(t, r16Compile(t, r16Source("", 0)))
	c := r16Candidate(t, s, 1, 0)
	speed := float32(.5)
	if err := c.SetPlayback(ModelPlaybackInput{Speed: &speed}); err != nil {
		t.Fatal(err)
	}
	one := int32(1)
	for i := 0; i < 2; i++ {
		if err := c.AdvanceAnimation(ModelAnimationInput{IncrementMS: &one}); err != nil {
			t.Fatal(err)
		}
	}
	s, p, err := c.Freeze()
	if err != nil || p.Info().FrameMS != 2 || s.controller.globals[0] != 2 {
		t.Fatal("逐事件ftol被累计double替代", p.Info(), err)
	}
	c = r16Candidate(t, s, 2, 0)
	pause := true
	if err = c.SetPlayback(ModelPlaybackInput{Paused: &pause}); err != nil {
		t.Fatal(err)
	}
	ms := uint32(500)
	if err = c.AdvanceAnimation(ModelAnimationInput{AnimationCurrentMS: &ms}); err != nil {
		t.Fatal(err)
	}
	paused, _, err := c.Freeze()
	if err != nil || paused.controller.frame != 2 || paused.controller.lastMS != 500 {
		t.Fatal("pause未更新last或错推进")
	}
	// 0-pose候选按合同共享不可变环；私有clone中间态必须用独立夹具，不能污染paused旧根。
	cloneSource := *s
	cloneSource.controller.globals = ribbonCopy(s.controller.globals)
	cloneSource.rings = make([]*ribbonRing, len(s.rings))
	for i, ring := range s.rings {
		cloneSource.rings[i] = ring.clone()
	}
	cloneSource.controller.flags = 0xc5
	cloneSource.rings[0].lastTick = 77
	cloneSource.controller.globals[0] = 13
	cloneSource.digest = cloneSource.hash()
	clone, err := cloneSource.CloneNative(RibbonModelKey{"clone", 2, 1}, 333, r16Budget())
	if err != nil || clone.controller.flags != 0x84 || clone.controller.lastMS != 333 || clone.rings[0].lastTick != 77 || clone.controller.globals[0] != 13 {
		t.Fatal("native clone末端或双clock错误", err)
	}
	if s.WarmClone() != s {
		t.Fatal("Warm不应native克隆或重基")
	}
	lastTick := paused.rings[0].lastTick
	c = r16Candidate(t, paused, 3, 0)
	future := uint32(1000)
	if err = c.AdvanceAnimation(ModelAnimationInput{AnimationCurrentMS: &future}); err != nil {
		t.Fatal(err)
	}
	if c.next.rings[0].lastTick != lastTick {
		t.Fatal("无pose读ring clock")
	}
	c.Abort()
}
func TestR16RibbonPublicationMutualLoopsPostorderAndTicks(t *testing.T) {
	// 文件发射器序[0,1,2]，visual树root1→[child2,helper→child0]。
	nodes := r16Node(2, 3) + r16Node(0, -1) + r16Node(1, 0) + `Helper "h" { ObjectId 3, Parent 0, }`
	d := r16Compile(t, r16Source(nodes, 4))
	s := r16New(t, d)
	c := r16Candidate(t, s, 1, 2)
	calls := []uint32{}
	hooks := ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { calls = append(calls, uint32(len(calls)+1)); return calls[len(calls)-1], nil }}
	if err := c.Publish(r16Pose(0), hooks); err != nil {
		t.Fatal(err)
	}
	for i, r := range c.next.rings {
		want := []uint32{2, 3, 1}[i]
		if r.lastTick != want {
			t.Fatal("不是实际postorder", i, r.lastTick, want)
		}
	}
	if c.next.controller.flags&1 == 0 {
		t.Fatal("全loop末未置F")
	}
	if err := c.Publish(r16Pose(0), hooks); err != nil || len(calls) != 6 {
		t.Fatal("重复真实pose被frame去重", err, len(calls))
	}
	s, _, err := c.Freeze()
	if err != nil {
		t.Fatal(err)
	}
	q, _ := QuoteRibbonSnapshot(RibbonSnapshotInput{s.stamp}, []*RibbonModelState{s})
	snap, err := SnapshotRibbon(RibbonSnapshotInput{s.stamp}, []*RibbonModelState{s}, q, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		e, _ := snap.Emitter(i)
		if e.SourceOrdinal != uint32(i) {
			t.Fatal("draw源序被publish序重排")
		}
	}
	// 只测试已封simple内核路径，source判定仍由compiler拥有，不新增公开mode grant。
	simple := *s
	simple.controller.flags &^= 0x81
	c = r16Candidate(t, &simple, 2, 1)
	if err = c.Publish(r16Pose(0), ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { t.Fatal("simple不该取RIBB tick"); return 0, nil }}); err != nil {
		t.Fatal(err)
	}
	if c.next.controller.flags&1 == 0 {
		t.Fatal("simple出口未置F")
	}
}
func TestR16RibbonMixedPublicationSharesPoseAndInterleavedPRE2(t *testing.T) {
	source := r16MixedSource(true)
	d := r16Compile(t, source)
	s := r16New(t, d)
	ps := r13System(t)
	key := PRE2ModelKey{"r16", 1, 1}
	r13Construct(t, ps, r16PRE2Definition(t, source), key)
	ps = r16PRE2Candidate(t, ps, r16Stamp(1))
	if err := ps.Step(.25); err != nil {
		t.Fatal(err)
	}
	c := r16Candidate(t, s, 1, 1)
	ms := uint32(250)
	if err := c.AdvanceAnimation(ModelAnimationInput{AnimationCurrentMS: &ms}); err != nil {
		t.Fatal(err)
	}
	events := []string{}
	err := c.Publish(r16Pose(8), ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { events = append(events, "r"); return 250, nil }, PublishPRE2Node: func(n *ModelNodePublication) error { events = append(events, "p"); return ps.PublishModelNode(key, n) }})
	if err != nil || !reflect.DeepEqual(events, []string{"r", "p"}) {
		t.Fatal("混合后序被分组改序", events, err)
	}
	// 真实token经pre2_publication.go写入该emitter；源节点静态identity、实例仅X平移8。
	emitter := ps.getEmitter(ps.getModel(key).emitters[0])
	wantWorld := [12]uint32{0xb33bbd2e, 0x3f800000, 0, 0xbf800000, 0xb33bbd2e, 0, 0, 0, 0x3f7fffff, 0x41000000, 0, 0}
	for i, want := range wantWorld {
		if got := math.Float32bits(emitter.world[i]); got != want {
			t.Fatalf("mixed发布矩阵第%d字：got=%08x want=%08x", i, got, want)
		}
	}
	if emitter.sortCenter != ([3]float32{8, 0, 0}) || ps.getModel(key).time != (ClassicTime{Sequence: 0, FrameMS: 250}) || len(emitter.live) != 2 {
		t.Fatal("mixed发布改变中心、相位或rate8乘delta.25的两粒数量", emitter, ps.getModel(key).time)
	}
	s, p, err := c.Freeze()
	if err != nil {
		t.Fatal(err)
	}
	classic, err := CompileClassic(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	sample, err := classic.NewSampler().Sample(p.ClassicInput(255))
	if err != nil || sample.Time.FrameMS != 250 {
		t.Fatal("主网格未用同publication", err)
	}
	q, _ := QuoteRibbonSnapshot(RibbonSnapshotInput{s.stamp}, []*RibbonModelState{s})
	snap, err := SnapshotRibbon(RibbonSnapshotInput{s.stamp}, []*RibbonModelState{s}, q, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	m, _ := snap.Model(0)
	if m.PublicationDigest != p.Info().Digest {
		t.Fatal("sample未封同pub")
	}
}
func TestR16ClassicPublicationKeyDoesNotRetainAndNilBehavior(t *testing.T) {
	source := r16MixedSource(false)
	d := r16Compile(t, source)
	s := r16Publish(t, r16New(t, d), 1, 0, 0)
	s2 := r16Publish(t, s, 2, 250, 0)
	classic, err := CompileClassic(source, ClassicCompileOptions{ClassicTextMDL, ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	k1, err := classic.PrepareSampleKey(s.publication.ClassicInput(255))
	if err != nil {
		t.Fatal(err)
	}
	k2, err := classic.PrepareSampleKey(s2.publication.ClassicInput(255))
	if err != nil {
		t.Fatal(err)
	}
	if k1.input.Publication != nil || k2.input.Publication != nil || !k1.Equivalent(k2) || k1.publicationDigest == k2.publicationDigest {
		t.Fatal("key保活pub或只tick强制重建GEOS")
	}
	before := s2.publication.Info()
	c := r16Candidate(t, s2, 3, 0)
	ms := uint32(500)
	if err = c.AdvanceAnimation(ModelAnimationInput{AnimationCurrentMS: &ms}); err != nil {
		t.Fatal(err)
	}
	_, p, err := c.Freeze()
	if err != nil || p.Info().FrameMS != 500 || p.Info().VisualFrameMS != 250 || p.Info().LastPoseStamp != before.LastPoseStamp {
		t.Fatal("0-pose混用controller和visual", err, p.Info())
	}
	fake := p.ClassicInput(255)
	fake.Time.FrameMS = 500
	if _, err = classic.PrepareSampleKey(fake); err == nil {
		t.Fatal("新controller时刻冒旧visual")
	}
	nilInput := p.ClassicInput(255)
	nilInput.Publication = nil
	if _, err = classic.NewSampler().Sample(nilInput); err != nil {
		t.Fatal("旧nil路径破坏", err)
	}
}
func TestR16PRE2PublicationNodeAuthorityAndLegacyPath(t *testing.T) {
	d := r16Compile(t, r16MixedSource(true))
	s := r16New(t, d)
	ps := r13System(t)
	key := PRE2ModelKey{"r16", 1, 1}
	r13Construct(t, ps, r16PRE2Definition(t, r16MixedSource(true)), key)
	if err := ps.PublishModelNode(key, &ModelNodePublication{}); err == nil {
		t.Fatal("伪token授发布")
	}
	ps = r16PRE2Candidate(t, ps, r16Stamp(1))
	c := r16Candidate(t, s, 1, 1)
	var held *ModelNodePublication
	err := c.Publish(r16Pose(0), ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, nil }, PublishPRE2Node: func(n *ModelNodePublication) error {
		held = n
		if e := ps.PublishModelNode(PRE2ModelKey{"wrong", 1, 1}, n); e == nil {
			t.Fatal("错模型获准")
		}
		if e := ps.PublishModelNode(key, n); e != nil {
			return e
		}
		if e := ps.PublishModelNode(key, n); e == nil {
			t.Fatal("重复token获准")
		}
		return nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err = ps.PublishModelNode(key, held); err == nil {
		t.Fatal("过期token获准")
	}
	legacy := r16PRE2Candidate(t, r13System(t), r16Stamp(1))
	ld := r13PRE2Definition(t, 1, "", "", nil)
	r13Construct(t, legacy, ld, key)
	if err = legacy.PublishParams(key, r13Publish(1, .25)); err != nil {
		t.Fatal("旧无Ribbon发布改变", err)
	}
	before, err := legacy.Snapshot(PRE2SnapshotInput{legacy.stamp})
	if err != nil {
		t.Fatal(err)
	}
	frozen, err := before.Emitter(0)
	if err != nil || len(frozen.Live) != 2 {
		t.Fatal("旧发布夹具未按rate8乘delta.25产生两粒", frozen, err)
	}
	stamp := legacy.stamp
	stamp.SimulationRevision++
	stamp.SampleSerial++
	stamp.StepSerial++
	stamp.PosePublishSerial++
	// 空策略继承原条数配置；新候选仍须保持事件顺序、帧身份和旧根隔离。
	next, err := legacy.BeginStep(stamp, PRE2Budget{})
	if err != nil {
		t.Fatal("空事件策略拒绝合法候选", err)
	}
	if err = next.Step(.25); err != nil {
		t.Fatal(err)
	}
	if err = next.PublishParams(key, r13Publish(1, .25)); err != nil {
		t.Fatal(err)
	}
	after, err := next.Snapshot(PRE2SnapshotInput{stamp})
	if err != nil {
		t.Fatal(err)
	}
	published, err := after.Emitter(0)
	if err != nil || len(published.Live) != 4 || published.Live[0].Particle.Age != frozen.Live[0].Particle.Age+.25 {
		t.Fatal("新事件出生数量或全局步与发布的推进顺序改变", published, err)
	}
	if _, err = next.Snapshot(PRE2SnapshotInput{legacy.stamp}); !errors.Is(err, ErrPRE2Input) {
		t.Fatal("新候选接受旧帧身份", err)
	}
	old, err := legacy.Snapshot(PRE2SnapshotInput{legacy.stamp})
	if err != nil || old.Info() != before.Info() {
		t.Fatal("新候选写回旧运行根", err)
	}
	stillFrozen, err := before.Emitter(0)
	if err != nil || !reflect.DeepEqual(stillFrozen, frozen) {
		t.Fatal("新候选写回旧快照正文", err)
	}
}

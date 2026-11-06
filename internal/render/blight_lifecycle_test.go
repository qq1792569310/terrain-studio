package render

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
)

var r7InjectedFailure = errors.New("R7真实私有候选定向失败")

type r7FailureResources struct {
	*fakeResources
	armed, late, hit                                  bool
	textureCalls, blightCalls, cliffCalls, waterCalls int
	allocated, blightAllocated                        []rendering.SceneResourceRef
}

func (f *r7FailureResources) CreateTexture(name string, levels []rendering.TextureMipRGBA, opts rendering.TextureSamplerOptions) (rendering.SceneResourceRef, error) {
	f.textureCalls++
	ref, err := f.fakeResources.CreateTexture(name, levels, opts)
	if f.armed && err == nil {
		f.allocated = append(f.allocated, ref)
	}
	return ref, err
}
func (f *r7FailureResources) CreateGeometry(name string, v []rendering.Vertex, i []uint32) (rendering.SceneResourceRef, error) {
	blight := strings.Contains(name, "/blight/")
	if f.armed {
		if blight {
			f.blightCalls++
			if !f.late && f.blightCalls == 2 {
				f.hit = true
				return rendering.SceneResourceRef{}, r7InjectedFailure
			}
		}
		if strings.Contains(name, "/cliff/") {
			f.cliffCalls++
		}
		if strings.Contains(name, "/water/") {
			f.waterCalls++
		}
	}
	ref, err := f.fakeResources.CreateGeometry(name, v, i)
	if f.armed && err == nil {
		f.allocated = append(f.allocated, ref)
		if blight {
			f.blightAllocated = append(f.blightAllocated, ref)
		}
	}
	return ref, err
}
func (f *r7FailureResources) CreateBindings(d rendering.SceneBindingsDesc) (rendering.SceneResourceRef, error) {
	if f.armed && f.late {
		f.hit = true
		return rendering.SceneResourceRef{}, r7InjectedFailure
	}
	return f.fakeResources.CreateBindings(d)
}

func TestR7BlightJointFailureAtomicityAndRetry(t *testing.T) {
	t.Run("冷第二荒芜候选", func(t *testing.T) {
		s := r7Scene(t, 9)
		f := &r7FailureResources{fakeResources: newFakeResources()}
		r := newRenderer(f, 881)
		r.camera = f.ref()
		if err := r.SetView(testView()); err != nil {
			t.Fatal(err)
		}
		f.armed = true
		if err := r.Open(s); !errors.Is(err, r7InjectedFailure) || !f.hit || len(f.blightAllocated) != 1 || r.scene != nil {
			t.Fatal("未在真实首个成功后命中第二荒芜", err, f.blightCalls)
		}
		for _, ref := range f.allocated {
			if _, ok := f.retired[ref]; !ok {
				t.Fatal("冷失败候选未完整退休", ref)
			}
		}
		f.armed = false
		if err := r.Open(s); err != nil {
			t.Fatal("冷原输入重试失败", err)
		}
		_ = r.Close()
	})
	for _, late := range []bool{false, true} {
		t.Run(map[bool]string{false: "热第二荒芜", true: "真实cliff水荒芜后绑定"}[late], func(t *testing.T) {
			base := r5Scene(9, true)
			base.Water.Definitions[0].DepthRGBA[0] = [4]byte{0, 0, 0, 255}
			base.Water.Definitions[0].DepthRGBA[1] = [4]byte{255, 255, 255, 255}
			r5RefreshSource(base.Water)
			for i := range base.Terrain.Points {
				base.Terrain.Points[i][4] |= 0x20
			}
			base.Terrain.GroundTiles = append(base.Terrain.GroundTiles, 123)
			base.Ground = append(base.Ground, GroundTexture{TileID: 123, Texture: AssetKey{119}, Columns: 4})
			base.Textures = append(base.Textures, TextureAsset{Key: AssetKey{119}, Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{90, 80, 70, 255}}}})
			s := r6CompileFixture(t, base, r6FixtureOptions{size: 9, layers: 2})
			s = r7Attach(t, s, r7Texture(14, [4]byte{255, 0, 0, 128}), BlightOrdinary, false)
			f := &r7FailureResources{fakeResources: newFakeResources()}
			r := newRenderer(f, 882)
			r.camera = f.ref()
			if err := r.SetView(testView()); err != nil {
				t.Fatal(err)
			}
			if err := r.Open(s); err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			packet := r6Packet(t, r)
			defer packet.Lease.Release()
			oldFrame, oldSurface, oldBlight := r.modelFrame, r.scene.terrain.state, r.scene.blight.source.State
			oldChunk := append([]*blightChunkGPU(nil), r.scene.blight.chunks...)
			raw := append([][7]byte(nil), r.scene.terrain.source.Points...)
			oldWater := append([]WaterPhaseState(nil), r.scene.water.lastPhase...)
			status := r.Status()
			cacheBytes := uint64(len(r.modelSnapshots.entries))
			d := r6Delta(r, 3, 48)
			if !late {
				d = r6Delta(r, 4*9+4, 48)
			}
			if late {
				before := r.scene.terrain.source.Points[0]
				after := before
				after[4] = after[4]&0xf0 | 1
				d.Terrain = append(d.Terrain, TerrainPointChange{Index: 0, Before: before, After: after})
				d.TerrainChanges |= TerrainChangeGroundMaterial
			}
			f.armed, f.late = true, late
			if err := r.Apply(d); !errors.Is(err, r7InjectedFailure) || !f.hit {
				t.Fatal("精确失败未命中", err)
			}
			if !late && len(f.blightAllocated) != 1 || late && (len(f.blightAllocated) == 0 || f.cliffCalls == 0 || f.waterCalls == 0) {
				t.Fatal("失败前缺真实私有域分配", len(f.blightAllocated), f.cliffCalls, f.waterCalls)
			}
			if r.modelFrame != oldFrame || r.scene.terrain.state != oldSurface || r.scene.blight.source.State != oldBlight || r.scene.revision != 1 || !reflect.DeepEqual(raw, r.scene.terrain.source.Points) || !reflect.DeepEqual(oldWater, r.scene.water.lastPhase) || r.Status().Stats != status.Stats || r.Status().BlightUpdate != status.BlightUpdate || r.Status().ReadySampleSerial != status.ReadySampleSerial || uint64(len(r.modelSnapshots.entries)) != cacheBytes {
				t.Fatal("失败污染联合旧态/phase/cache/ready/stats")
			}
			for i, c := range r.scene.blight.chunks {
				if c != oldChunk[i] {
					t.Fatal("失败部分发布荒芜", i)
				}
			}
			for _, ref := range f.allocated {
				if _, ok := f.retired[ref]; !ok {
					t.Fatal("失败私有Ref未退休", ref)
				}
			}
			f.armed = false
			if err := r.Apply(d); err != nil {
				t.Fatal("同delta完整重试失败", err)
			}
			if r.scene.revision != 2 || r.scene.blight.source.State == oldBlight || r.Status().BlightUpdate.GeometryCreated == 0 {
				t.Fatal("重试未接纳完整候选")
			}
		})
	}
}

func TestR7BlightCompletedShowStateOldFlightsAndCache(t *testing.T) {
	s := testScene(9)
	for i := range s.Terrain.Points {
		s.Terrain.Points[i][4] |= 0x20
	}
	second := s.Objects[0]
	second.ID.Slot = 2
	second.World[12] = 64
	s.Objects = append(s.Objects, second)
	s = r7Attach(t, s, r7Texture(14, [4]byte{255, 0, 0, 128}), BlightOrdinary, false)
	r, _ := r6Open(t, s)
	old := r6Packet(t, r)
	defer old.Lease.Release()
	oldHash := r.progress[old.Identity.Token].receipt.BlightSampleHash
	push := append([]byte(nil), old.Passes[0].Push...)
	uniform := append([]byte(nil), old.Uploads[0].Source...)
	ready := r.modelFrame
	oldStatus := r.Status()
	oldCache := make(map[ObjectID]*modelSnapshot)
	for k, v := range r.modelSnapshots.entries {
		oldCache[k] = v
	}
	if err := r.PrepareModelFrame(ModelFrameInput{DocID: s.DocID, SimulationRevision: 1, SampleSerial: r.lastSampleSerial + 1, Times: classicTestTime{frame: 80, error: true, fail: second.ID}}); err == nil {
		t.Fatal("后段真实resolver未失败")
	}
	if r.modelFrame != ready || r.Status().ReadySampleSerial != oldStatus.ReadySampleSerial || !reflect.DeepEqual(oldCache, r.modelSnapshots.entries) {
		t.Fatal("失败Prepare污染联合frame/R4缓存")
	}
	e := r.scene.environment
	e.Revision++
	e.ShowBlight = false
	if err := r.SetEnvironment(e); err != nil {
		t.Fatal(err)
	}
	if packets, err := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64}); err != nil || len(packets) != 0 {
		t.Fatal("旧冻结页被重标新env", err)
	}
	off := r6Packet(t, r)
	defer off.Lease.Release()
	offHash := r.progress[off.Identity.Token].receipt.BlightSampleHash
	if offHash == (AssetKey{}) || offHash == oldHash || r.modelFrame.blight.stats.Draws != 0 {
		t.Fatal("关闭没有独立真实空draw身份")
	}
	completeTestFrame(r, off)
	if r.Status().LastPresented != nil {
		t.Fatal("completion单门冒完成呈现")
	}
	presentTestFrame(r, off)
	if got := r.Status().LastPresented; got == nil || got.BlightSampleHash != offHash || got.Identity.EnvironmentRevision != e.Revision {
		t.Fatal("completed回执不是同冻结页", got)
	}
	completeTestFrame(r, old)
	presentTestFrame(r, old)
	if got := r.Status().LastPresented; got == nil || got.BlightSampleHash != offHash || got.Identity.EnvironmentRevision != e.Revision {
		t.Fatal("迟到旧包重标新状态", got)
	}
	v := r.view
	v.Revision++
	v.Width = 96
	if err := r.SetView(v); err != nil {
		t.Fatal(err)
	}
	resized := r6Packet(t, r)
	defer resized.Lease.Release()
	if !bytes.Equal(push, old.Passes[0].Push) || !bytes.Equal(uniform, old.Uploads[0].Source) || r.progress[old.Identity.Token] != nil && r.progress[old.Identity.Token].receipt.BlightSampleHash != oldHash {
		t.Fatal("旧flight正文/原hash被改写")
	}
	e.Revision++
	e.ShowBlight = true
	if err := r.SetEnvironment(e); err != nil {
		t.Fatal(err)
	}
	on := r6Packet(t, r)
	defer on.Lease.Release()
	if r.modelFrame.blight.stats.Draws == 0 || r.modelFrame.blight.hash == (AssetKey{}) {
		t.Fatal("恢复显示没有真实新draw")
	}
}

func TestR7BlightHotCheckpointAndOrderedTailRecovery(t *testing.T) {
	s := r7Scene(t, 9)
	r, _ := r6Open(t, s)
	shadow, err := NewFixedShadowState(s)
	if err != nil {
		t.Fatal(err)
	}
	model, err := NewModelRecoveryState(s)
	if err != nil {
		t.Fatal(err)
	}
	cp, err := NewCliffRecoveryState(s)
	if err != nil {
		t.Fatal(err)
	}
	baseKey := cp.blight.State.Info().Key
	var tail []ChangeSet
	d := r6Delta(r, 4*9+4, 64)
	if err = r.Apply(d); err != nil {
		t.Fatal(err)
	}
	tail = append(tail, d)
	before := r.scene.terrain.source.Points[4*9+4]
	after := before
	after[5] = 1
	d = r7Material(r, []TerrainPointChange{{Index: 4*9 + 4, Before: before, After: after}})
	if err = r.Apply(d); err != nil {
		t.Fatal(err)
	}
	tail = append(tail, d)
	d = ChangeSet{DocID: s.DocID, BaseRevision: r.scene.revision, Revision: r.scene.revision + 1}
	if err = r.Apply(d); err != nil {
		t.Fatal(err)
	}
	tail = append(tail, d)
	e := r.scene.environment
	e.Revision++
	e.ShowBlight = false
	if err = r.SetEnvironment(e); err != nil {
		t.Fatal(err)
	}
	fresh := s
	fresh.Revision = r.scene.revision
	fresh.Terrain.Points = append([][7]byte(nil), r.scene.terrain.source.Points...)
	fresh.Environment = e
	fresh.FixedShadowState = &shadow
	fresh.ModelRecovery = model
	fresh.CliffRecovery = cp
	fresh.PendingShadowChanges = tail
	fresh.PendingCliffChanges = tail
	restored, _ := r6Open(t, fresh)
	if restored.scene.blight.source.State.Info() != r.scene.blight.source.State.Info() || restored.TerrainState().Info() != r.TerrainState().Info() || restored.scene.environment.ShowBlight || cp.blight.State.Info().Key != baseKey {
		t.Fatal("同CP热正文/同base/显式显示/旧CP所有权未保")
	}
	p := r6Packet(t, restored)
	defer p.Lease.Release()
	if restored.modelFrame.blight.stats.Draws != 0 {
		t.Fatal("恢复偷偷回冷默认true")
	}
	for _, kind := range []string{"missing domain", "profile", "integrity", "hole", "tail", "mode"} {
		t.Run(kind, func(t *testing.T) {
			bad := fresh
			source := *fresh.Blight
			bad.Blight = &source
			switch kind {
			case "missing domain":
				bad.Blight = nil
			case "profile":
				source.Profile.LODBiasBits = 0
			case "mode":
				source.Extended = !source.Extended
			case "integrity":
				copyCP := *cp
				copyCP.points = append([][7]byte(nil), cp.points...)
				copyCP.points[0][0] ^= 1
				bad.CliffRecovery = &copyCP
			case "hole":
				bad.PendingCliffChanges = tail[1:]
			case "tail":
				bad.PendingCliffChanges = append([]ChangeSet(nil), tail...)
				bad.PendingCliffChanges[0].Terrain = append([]TerrainPointChange(nil), tail[0].Terrain...)
				bad.PendingCliffChanges[0].Terrain[0].Before[0] ^= 1
			}
			f := &r7FailureResources{fakeResources: newFakeResources()}
			candidate := newRenderer(f, 884)
			candidate.camera = f.ref()
			if err := candidate.SetView(testView()); err != nil {
				t.Fatal(err)
			}
			if err := candidate.Open(bad); err == nil || candidate.scene != nil || f.textureCalls != 0 {
				t.Fatal("坏恢复未在GPU前整笔拒且保重试", kind, err)
			}
			if err := candidate.Open(fresh); err != nil {
				t.Fatal("原恢复输入不可重试", err)
			}
			_ = candidate.Close()
		})
	}
	checkpoint, err := r.ExportCliffRecoveryState()
	if err != nil || checkpoint.blight.State.Info().Key != r.scene.blight.source.State.Info().Key {
		t.Fatal("低频导出未保完整新态", err)
	}
}

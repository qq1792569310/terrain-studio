package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

var r5WaterGeometryFailure = errors.New("定向第二笔水候选几何失败")

// 只包装本合同的资源拥有者；普通地面分配不能冒作水失败命中。
type r5WaterFailResources struct {
	*fakeResources
	armed          bool
	waterCalls     int
	hitWater       bool
	allocated      []rendering.SceneResourceRef
	waterAllocated []rendering.SceneResourceRef
}

func (f *r5WaterFailResources) CreateGeometry(name string, vertices []rendering.Vertex, indices []uint32) (rendering.SceneResourceRef, error) {
	water := strings.Contains(name, "/water/")
	if f.armed && water {
		f.waterCalls++
		if f.waterCalls == 2 {
			f.hitWater = true
			return rendering.SceneResourceRef{}, r5WaterGeometryFailure
		}
	}
	ref, err := f.fakeResources.CreateGeometry(name, vertices, indices)
	if f.armed && err == nil {
		f.allocated = append(f.allocated, ref)
		if water {
			f.waterAllocated = append(f.waterAllocated, ref)
		}
	}
	return ref, err
}

type r5ResolvedTimes struct {
	r4Times
	resolved []ObjectID
}

func (s *r5ResolvedTimes) ResolveClassicTime(id ObjectID, key AssetKey) (mdx.ClassicTime, error) {
	value, err := s.r4Times.ResolveClassicTime(id, key)
	if err == nil {
		s.resolved = append(s.resolved, id)
	}
	return value, err
}

func TestR5WaterAtomicFrameAndOwnership(t *testing.T) {
	s := r5Scene(9, true)
	r, _ := r4Open(t, s)
	defer r.Close()
	r5Prepare(t, r, s, s.Water.Phase)
	old := r.modelFrame
	oldPhase := append([]WaterPhaseState(nil), r.scene.water.lastPhase...)
	cache := r.Status().Models
	phase := s.Water.Phase
	phase.Types = append([]WaterPhaseState(nil), phase.Types...)
	phase.Types[0].UpdateSerial = 1
	phase.Types[0].Offset[0] = .25
	in := r4Input(r, r4Times{assets: s.Models, fail: s.Objects[0].ID})
	in.Water = &phase
	if e := r.PrepareModelFrame(in); e == nil {
		t.Fatal("定向模型失败未发生")
	}
	if r.modelFrame != old || !reflect.DeepEqual(r.scene.water.lastPhase, oldPhase) || r.Status().Models != cache {
		t.Fatal("联合准备失败发布半新水/缓存")
	}
	r5Prepare(t, r, s, phase)
	p := r5Packet(t, r)
	defer p.Lease.Release()
	push := append([]byte(nil), p.Passes[0].Push...)
	upload := append([]byte(nil), p.Uploads[len(p.Uploads)-1].Source...)
	phase.Types[0].Offset[0] = 99
	if r.modelFrame.water.phase[0].Offset[0] != .25 {
		t.Fatal("冻结仍借用调用者phase")
	}
	phase.Types[0].UpdateSerial++
	phase.Types[0].Offset[0] = .5
	r5Prepare(t, r, s, phase)
	next := r5Packet(t, r)
	defer next.Lease.Release()
	if !bytes.Equal(push, p.Passes[0].Push) || !bytes.Equal(upload, p.Uploads[len(p.Uploads)-1].Source) || r.modelPages[0].uniform == r.modelPages[1].uniform {
		t.Fatal("旧包或其相机/环境页被重用")
	}
	t.Run("第二笔水候选失败与同事务重试", func(t *testing.T) {
		input := r5Scene(9, true)
		// 真实深度变化必须改变共享四块的顶点色，避免仅改bounds而没有水分配。
		input.Water.Definitions[0].DepthRGBA = [4][4]byte{{0, 0, 0, 255}, {128, 192, 224, 255}, {128, 192, 224, 255}, {255, 255, 255, 255}}
		r5RefreshSource(input.Water)
		candidate, base := r4Open(t, input)
		defer candidate.Close()
		r5Prepare(t, candidate, input, input.Water.Phase)
		resources := &r5WaterFailResources{fakeResources: base, armed: true}
		candidate.resources = resources
		oldStatus, oldFrame := candidate.Status(), candidate.modelFrame
		oldPoints := append([][7]byte(nil), candidate.scene.terrain.source.Points...)
		oldPhase := append([]WaterPhaseState(nil), candidate.scene.water.lastPhase...)
		oldWaterStats := candidate.scene.water.lastUpdate
		oldPointers := append([]*waterChunk(nil), candidate.scene.water.chunks...)
		oldChunks := make([]waterChunk, len(oldPointers))
		for i, chunk := range oldPointers {
			oldChunks[i] = *chunk
			oldChunks[i].geometry = append([]waterGeometry(nil), chunk.geometry...)
		}
		before := oldPoints[40]
		after := before
		binary.LittleEndian.PutUint16(after[:2], 8256)
		delta := ChangeSet{DocID: input.DocID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{40, before, after}}}
		if err := candidate.Apply(delta); !errors.Is(err, r5WaterGeometryFailure) {
			t.Fatal("未精确命中第二笔水候选分配", err)
		}
		if !resources.hitWater || resources.waterCalls != 2 || len(resources.waterAllocated) != 1 {
			t.Fatal("失败被地面路径冒领，或缺首笔真实私有水分配", resources.hitWater, resources.waterCalls, resources.waterAllocated)
		}
		gotStatus := candidate.Status()
		if candidate.scene.revision != 1 || !reflect.DeepEqual(oldPoints, candidate.scene.terrain.source.Points) || candidate.modelFrame != oldFrame || !reflect.DeepEqual(oldPhase, candidate.scene.water.lastPhase) || candidate.scene.water.lastUpdate != oldWaterStats || gotStatus.AppliedRevision != oldStatus.AppliedRevision || gotStatus.ReadySimulationRevision != oldStatus.ReadySimulationRevision || gotStatus.ReadySampleSerial != oldStatus.ReadySampleSerial || gotStatus.Stats != oldStatus.Stats || gotStatus.Water != oldStatus.Water || gotStatus.Models != oldStatus.Models || gotStatus.ShadowUpdate != oldStatus.ShadowUpdate {
			t.Fatal("水候选失败发布了作者、phase、ready或统计的部分状态", gotStatus, oldStatus)
		}
		for i, chunk := range candidate.scene.water.chunks {
			if chunk != oldPointers[i] || !reflect.DeepEqual(*chunk, oldChunks[i]) {
				t.Fatal("失败原地改写旧水块或其Ref", i)
			}
			for _, geometry := range chunk.geometry {
				if geometry.ref.Valid() {
					if _, retired := base.retired[geometry.ref]; retired {
						t.Fatal("失败错误退休了仍活的旧水几何", i, geometry.ref)
					}
				}
			}
		}
		for _, ref := range resources.allocated {
			if _, retired := base.retired[ref]; !retired {
				t.Fatal("失败遗留本次私有候选资源", ref, resources.waterAllocated)
			}
		}
		resources.armed = false
		if err := candidate.Apply(delta); err != nil {
			t.Fatal("同作者delta不能完整重试", err)
		}
		if candidate.scene.revision != 2 || candidate.scene.terrain.source.Points[40] != after || candidate.scene.water.lastUpdate.ChangedChunks != 4 || candidate.scene.water.lastUpdate.GeometryCreated != 4 || candidate.scene.water.lastUpdate.GeometryRetired != 4 || !reflect.DeepEqual(oldPhase, candidate.scene.water.lastPhase) {
			t.Fatal("水失败重试未一次提交四个真实水候选", candidate.scene.water.lastUpdate)
		}
		r5Prepare(t, candidate, input, input.Water.Phase)
		if candidate.modelFrame.author != 2 || candidate.Status().ReadySampleSerial <= oldStatus.ReadySampleSerial {
			t.Fatal("合法重试没有产生新作者完整样本")
		}
	})
	t.Run("后段模型失败不提交水与新缓存", func(t *testing.T) {
		input := r4Scene("dynamic", 3)
		wet := r5Scene(9, true)
		input.Terrain, input.Water = wet.Terrain, wet.Water
		input.Textures = append(input.Textures, wet.Textures[2:]...)
		joint, _ := r4Open(t, input)
		defer joint.Close()
		r5Prepare(t, joint, input, input.Water.Phase)
		previous, previousStatus := joint.modelFrame, joint.Status()
		previousPhase := append([]WaterPhaseState(nil), joint.scene.water.lastPhase...)
		previousBytes := joint.modelSnapshots.bytes
		previousCache := make(map[ObjectID]*modelSnapshot, len(joint.modelSnapshots.entries))
		for id, body := range joint.modelSnapshots.entries {
			previousCache[id] = body
		}
		ahead := input.Water.Phase
		ahead.Types = append([]WaterPhaseState(nil), ahead.Types...)
		ahead.Types[0].UpdateSerial, ahead.Types[0].Offset[1] = 1, .375
		times := &r5ResolvedTimes{r4Times: r4Times{assets: input.Models, frame: 250, fail: input.Objects[2].ID}}
		request := r4Input(joint, times.r4Times)
		request.Times, request.Water = times, &ahead
		if err := joint.PrepareModelFrame(request); !errors.Is(err, r4ResolverError) {
			t.Fatal("没有命中后段实例真实resolver失败", err)
		}
		if !reflect.DeepEqual(times.resolved, []ObjectID{input.Objects[0].ID, input.Objects[1].ID}) || joint.modelFrame != previous || !reflect.DeepEqual(previousPhase, joint.scene.water.lastPhase) || joint.modelSnapshots.bytes != previousBytes || len(joint.modelSnapshots.entries) != len(previousCache) || joint.Status().Models != previousStatus.Models || joint.Status().Water != previousStatus.Water || joint.Status().ReadySampleSerial != previousStatus.ReadySampleSerial {
			t.Fatal("后段失败没有保留整个联合正文和实际缓存", times.resolved, joint.Status())
		}
		for id, body := range previousCache {
			if joint.modelSnapshots.entries[id] != body {
				t.Fatal("后段失败提前提交前实例的新缓存", id)
			}
		}
		times.fail, times.resolved = ObjectID{}, nil
		request = r4Input(joint, times.r4Times)
		request.Times, request.Water = times, &ahead
		if err := joint.PrepareModelFrame(request); err != nil || joint.Status().Models.SamplerCalls != 3 || !reflect.DeepEqual(joint.scene.water.lastPhase, ahead.Types) || joint.modelFrame == previous {
			t.Fatal("后段失败后的合法新号未完整联合重试", err, joint.Status())
		}
	})
}

func TestR5WaterCompletionCaptureAndRecovery(t *testing.T) {
	s := r5Scene(9, true)
	r, _ := r4Open(t, s)
	r5Prepare(t, r, s, s.Water.Phase)
	old := r5Packet(t, r)
	oldHash := r.modelFrame.water.hash
	completeTestFrame(r, old)
	if r.Status().LastPresented != nil {
		t.Fatal("只有GPU完成就发布水票据")
	}
	presentTestFrame(r, old)
	if r.Status().LastPresented.WaterSampleHash != oldHash {
		t.Fatal("双门没有真实冻结水hash")
	}
	phase := s.Water.Phase
	phase.Types = append([]WaterPhaseState(nil), phase.Types...)
	phase.Types[0].UpdateSerial = 1
	phase.Types[0].Offset[2] = 1
	r5Prepare(t, r, s, phase)
	next := r5Packet(t, r)
	presentTestFrame(r, next)
	completeTestFrame(r, next)
	latest := *r.Status().LastPresented
	if latest.WaterSampleHash == oldHash || latest.Identity.SampleSerial <= 1 {
		t.Fatal("新phase没有新真实样本")
	}
	presentTestFrame(r, old)
	completeTestFrame(r, old)
	if *r.Status().LastPresented != latest {
		t.Fatal("迟到旧水帧倒退完整新票据")
	}
	cp, e := r.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	sh, e := r.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	s.ModelRecovery = cp
	s.FixedShadowState = &sh
	s.Water.Phase = phase
	s.Terrain.Points = append([][7]byte(nil), s.Terrain.Points...)
	old.Lease.Release()
	next.Lease.Release()
	if e = r.Close(); e != nil {
		t.Fatal(e)
	}
	recovered, _ := r4Open(t, s)
	defer recovered.Close()
	r5Prepare(t, recovered, s, phase)
	if recovered.modelFrame.water.hash != latest.WaterSampleHash || !reflect.DeepEqual(recovered.scene.water.lastPhase, phase.Types) {
		t.Fatal("同Doc恢复重置phase/槽或改变实际水正文")
	}
	if e = recovered.SetSuspended(true); e != nil {
		t.Fatal(e)
	}
	if e = recovered.SetSuspended(false); e != nil {
		t.Fatal(e)
	}
	if recovered.modelFrame != nil || recovered.Status().LastPresented != nil {
		t.Fatal("恢复借旧frame冒新成功")
	}
}

func TestR5WaterAliasInvalidationAndLocalBounds(t *testing.T) {
	typ := &terrainData{source: TerrainSource{Width: 513, Height: 513, Points: make([][7]byte, 513*513)}, columns: 128, rows: 128}
	got := waterAffectedChunks(typ, map[uint32][7]byte{0: {}})
	if len(got) != 128*128 || got[0] != 0 || got[len(got)-1] != 128*128-1 {
		t.Fatal("低18位alias反向影响未全覆盖", len(got))
	}
	s := r5Scene(17, true)
	r, _ := r4Open(t, s)
	defer r.Close()
	before := s.Terrain.Points[0]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 8192+512)
	old := append([]*waterChunk(nil), r.scene.water.chunks...)
	if e := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{0, before, after}}}); e != nil {
		t.Fatal(e)
	}
	if r.scene.water.chunks[0] == old[0] || r.scene.water.chunks[len(old)-1] != old[len(old)-1] || r.scene.water.lastUpdate.ChangedChunks >= uint64(len(old)) {
		t.Fatal("普通高度未局部换bounds/不该全renderer重建")
	}
}

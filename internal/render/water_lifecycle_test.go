package render

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"
)

func TestR5WaterAtomicFrameAndOwnership(t *testing.T) {
	s := r5Scene(9, true)
	r, fake := r4Open(t, s)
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
	// 几何失败前值、chunk目录和phase保持；实际合法water height由renderer消费，作者门仍在上层。
	before := r.scene.terrain.source.Points[40]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 8208)
	chunks := append([]*waterChunk(nil), r.scene.water.chunks...)
	fake.failGeometry = fake.geometryCalls + 1
	if e := r.Apply(ChangeSet{DocID: s.DocID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{40, before, after}}}); e == nil {
		t.Fatal("几何定向失败未发生")
	}
	if r.scene.revision != 1 || r.scene.terrain.source.Points[40] != before || !reflect.DeepEqual(chunks, r.scene.water.chunks) {
		t.Fatal("Apply失败污染原作者/水目录")
	}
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

package render

import (
	"encoding/binary"
	"math"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 合法MDL和公开系统构造产生测试输入；粒子运动expected在GPU父独立固定。
func R37TestResidentFixture(t testing.TB, scene InitialScene) (InitialScene, *R13TestRuntime) {
	t.Helper()
	body := `Version {FormatVersion 800,} Sequences 1 {Anim "Stand" {Interval {0,10000},}} Textures 1 {Bitmap {Image "r37-resident.blp",}}` + r13EmitterMDL(0, "Unshaded, ModelSpace, SortPrimsFarZ,", "Blend", 6, 0) + `PivotPoints 1 {{0,0,0},}`
	body = strings.NewReplacer("static Speed 0", "static Speed 4", "static Gravity 0", "static Gravity 2", "LifeSpan 10", "LifeSpan 1", "static EmissionRate 16,", "EmissionRate 2 {DontInterp, 0:4, 1000:8,}").Replace(body)
	definition, err := mdx.CompilePRE2([]byte(body), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	asset := ModelAsset{Key: AssetKey{113}, SourceKey: LogicalSourceKey{114}, RuntimeSourceKey: LogicalSourceKey{118}, PRE2: definition, PRE2Textures: []PRE2TextureBinding{{SourceOrdinal: 0, Binding: ModelTextureBinding{TextureID: 0, Texture: AssetKey{2}, SourceKey: LogicalSourceKey{115}, NativeSamplerFlags: 2}}}}
	scene.Models = []ModelAsset{asset}
	scene.Objects = []Object{{ID: ObjectID{1, 1}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: identity(), Appearance: classicFixtureAppearance()}}
	rt := R13TestRuntimeFor(t, scene.DocID, scene.Models, []uint64{101})
	if err = rt.System.EnableResidentInstance(rt.Keys[101]); err != nil {
		t.Fatal(err)
	}
	return scene, rt
}

func R37TestResidentInput(t testing.TB, r *Renderer, rt *R13TestRuntime, advance bool, seconds float32, previous *mdx.PRE2ResidentFrame) ModelFrameInput {
	t.Helper()
	status := r.Status()
	if advance {
		rt.PosePublishSerial++
		rt.StepSerial++
	}
	stamp := mdx.PRE2ClockStamp{DocID: status.DocID, Revision: status.AppliedRevision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: status.DesiredSimulationRevision, SampleSerial: r.lastSampleSerial + 1, StepSerial: rt.StepSerial, PosePublishSerial: rt.PosePublishSerial, CameraRevision: status.View.Revision}
	system, err := rt.System.BeginStep(stamp)
	if err != nil {
		t.Fatal(err)
	}
	rt.System = system
	if advance {
		if err = system.PublishParams(rt.Keys[101], mdx.PRE2PublishInput{Time: mdx.ClassicTime{Sequence: 0, FrameMS: int32(rt.StepSerial * 250)}, ModelWorld: war3World(r.scene.objects[ObjectID{1, 1}].object.World), Camera: r.view.NativeCamera, Deltas: []mdx.PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: seconds}}}); err != nil {
			t.Fatal(err)
		}
	}
	cpu, err := system.Snapshot(mdx.PRE2SnapshotInput{Stamp: stamp})
	if err != nil {
		t.Fatal(err)
	}
	var resident *mdx.PRE2ResidentFrame
	if !advance && previous != nil {
		resident, err = previous.Reframe(stamp)
	} else {
		resident, err = system.SnapshotResident(mdx.PRE2SnapshotInput{Stamp: stamp})
	}
	if err != nil {
		t.Fatal(err)
	}
	return ModelFrameInput{DocID: stamp.DocID, SimulationRevision: stamp.SimulationRevision, SampleSerial: stamp.SampleSerial, PosePublishSerial: stamp.PosePublishSerial, Times: classicTestTime{}, PRE2: cpu, PRE2Resident: resident, PRE2Bindings: rt, PRE2ObjectInstances: map[ObjectID]uint64{{1, 1}: 101}, PRE2DrawModels: []PRE2ModelIdentity{{101, 1}}}
}

// 仅显式GPU父调用：普通产品帧不申请Observation或复制粒子正文。
func R37TestResidentReadbacks(t testing.TB, r *Renderer, packet *rendering.SceneFramePacket) {
	t.Helper()
	lease := r.modelLeases[packet.Identity.Token]
	if lease == nil || lease.resident == nil {
		t.Fatal("驻留测试未到实际lease")
	}
	layout := lease.resident.layout
	packet.Readbacks = append(packet.Readbacks,
		rendering.SceneReadback{Source: rendering.SceneBufferRange{Resource: layout.states, Bytes: layout.stateBytes}, Tag: 371, Mode: rendering.SceneReadbackObservation},
		rendering.SceneReadback{Source: rendering.SceneBufferRange{Resource: layout.particles, Bytes: layout.particleBytes}, Tag: 372, Mode: rendering.SceneReadbackObservation},
		rendering.SceneReadback{Source: rendering.SceneBufferRange{Resource: lease.page.resident.output.ref, Bytes: lease.page.resident.output.bytes}, Tag: 373, Mode: rendering.SceneReadbackObservation})
}

func TestPRE2ResidentPackingReplayOwnership(t *testing.T) {
	t.Run("完整命令编码", func(t *testing.T) {
		u := mdx.PRE2ResidentUpdate{Serial: 0x123456789abcdef0, RuntimeFlags: 0x247, Capacity: 19, NodeWorld: mdx.ClassicMatrix48{0: 1, 4: 2, 8: 3, 9: 4, 10: 5, 11: 6}, Seconds: .25, Speed: 4, Variation: .5, Latitude: 1, Longitude: 2, Gravity: 2, Rate: 4, Life: 1, Width: 5, Length: 6, Density: 1}
		bytes := make([]byte, 128)
		encodePRE2ResidentCommand(bytes, 0, u)
		word := func(i int) uint32 { return binary.LittleEndian.Uint32(bytes[i*4:]) }
		if word(0) != 0x9abcdef0 || word(1) != 0x12345678 || word(2) != 0x247 || word(3) != 19 || word(15) != math.Float32bits(6) || word(16) != math.Float32bits(.25) || word(21) != math.Float32bits(2) || word(26) != math.Float32bits(1) || word(31) != 0 {
			t.Fatalf("参数ABI错位：%x", bytes)
		}
	})
	t.Run("待提交顺序和取消重放", func(t *testing.T) {
		scene, rt := R37TestResidentFixture(t, testScene(9))
		r, _ := r13Open(t, scene)
		input := R37TestResidentInput(t, r, rt, true, .25, nil)
		identity, err := input.PRE2Resident.BorrowEmitter(0)
		if err != nil {
			t.Fatal(err)
		}
		update, err := input.PRE2Resident.BorrowUpdate(0)
		if err != nil {
			t.Fatal(err)
		}
		p := &pre2ResidentPrepared{frame: input.PRE2Resident, catalog: input.PRE2Resident.Catalog(), entries: []pre2ResidentEntry{{identity: identity, definition: scene.Models[0].PRE2.PRE2Emitters()[0]}}, indices: map[uint64]int{identity.EmitterInstanceID: 0}, updates: []mdx.PRE2ResidentUpdate{update}}
		r.commitPRE2ResidentFrame(&classicFrame{resident: p})
		s := r.pre2Resident
		first := append([]mdx.PRE2ResidentUpdate(nil), s.pending[identity.EmitterInstanceID]...)
		r.commitPRE2ResidentFrame(&classicFrame{resident: p})
		if !reflect.DeepEqual(first, s.pending[identity.EmitterInstanceID]) || p.entries[0].capacity != 0 {
			t.Fatal("同Serial重送或旧冻结目录被修改")
		}
		old := &pre2ResidentLayout{}
		next := &pre2ResidentLayout{parent: old}
		ticket := &pre2ResidentSubmission{store: s, layout: next, through: map[uint64]uint64{identity.EmitterInstanceID: update.Serial}}
		// 未调用RecordSubmission等同取消/未提交，不得撤销pending。
		update.Serial++
		update.Seconds = .125
		p.updates = []mdx.PRE2ResidentUpdate{update}
		r.commitPRE2ResidentFrame(&classicFrame{resident: p})
		if len(s.pending[identity.EmitterInstanceID]) != 2 {
			t.Fatal("新参数覆盖未提交旧增量")
		}
		ticket.record(17)
		left := s.pending[identity.EmitterInstanceID]
		if len(left) != 1 || left[0].Serial != update.Serial || next.submitted != 17 || old.submitted != 17 {
			t.Fatal("提交没有精确消费所携带前缀")
		}
		ticket.record(17)
		if len(s.pending[identity.EmitterInstanceID]) != 1 {
			t.Fatal("幂等提交误消费新增量")
		}
		r.commitPRE2ResidentFrame(&classicFrame{})
		if len(s.entries) != 0 || len(s.pending) != 0 || s.requestedCapacity != 0 || !s.dirty {
			t.Fatal("最后成员删除未撤销驻留目录")
		}
	})
	t.Run("共享归属与完成摘要", func(t *testing.T) {
		device := &rendering.GPUDevice{}
		old := &Renderer{device: device, scene: &sceneData{docID: "共享"}, camera: rendering.SceneResourceRef{Epoch: 7}}
		next := &Renderer{device: device, scene: &sceneData{docID: "共享"}, camera: rendering.SceneResourceRef{Epoch: 7}}
		if err := next.SharePRE2ResidentState(old); err != nil {
			t.Fatal("合法空续态", err)
		}
		old.pre2Resident = newPRE2ResidentStore("共享", device, 7)
		if err := next.SharePRE2ResidentState(old); err != nil {
			t.Fatal(err)
		}
		if old.pre2Resident.references != 2 || next.pre2Resident != old.pre2Resident {
			t.Fatal("续态没有显式共用store")
		}
		if err := next.pre2Resident.release(); err != nil || old.pre2Resident.references != 1 {
			t.Fatal("失败候选释放损坏旧引用", err)
		}
		next.pre2Resident = nil
		next.camera.Epoch = 8
		if err := next.SharePRE2ResidentState(old); err == nil {
			t.Fatal("跨设备代静默重置")
		}
		bytes := make([]byte, 64)
		pre2PutWord(bytes, 0, 9)
		pre2PutWord(bytes, 2, 1)
		pre2PutWord(bytes, 3, 3)
		pre2PutWord(bytes, 4, 5)
		stats, err := decodePRE2ResidentSummary(bytes, 9)
		if err != nil || stats.CompletedToken != 9 || stats.LiveParticles != 3 || stats.Capacity != 5 {
			t.Fatal(stats, err)
		}
		if _, err = decodePRE2ResidentSummary(bytes, 10); err == nil {
			t.Fatal("完成Token未核")
		}
	})
}

package render

import (
	"bytes"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

func R14TestWaterHash(r *Renderer) AssetKey {
	if r.modelFrame == nil || r.modelFrame.water == nil {
		return AssetKey{}
	}
	return r.modelFrame.water.hash
}

// FW五字段只负责设备身份；维护前缀读取本包lease冻结的V3身份，不借latest补值。
func r14FrozenPacketIdentity(t *testing.T, r *Renderer, packet rendering.SceneFramePacket) FrameIdentity {
	t.Helper()
	lease, ok := packet.Lease.(*modelPageLease)
	if !ok || lease == nil || lease.renderer != r || !sameIdentity(lease.identity, packet.Identity) {
		t.Fatal("冻结包lease与FW/V3身份非同体")
	}
	return lease.identity
}

// 验真实资源owner已登记的水Ref和当前完成包使用的draw，不把CPU点表当GPU消费证明。
func R14TestInspectPacket(t *testing.T, r *Renderer, packet rendering.SceneFramePacket, wantWaterIndices uint32) {
	t.Helper()
	identity := r14FrozenPacketIdentity(t, r, packet)
	if identity.Order != r.scene.terrainBoundary.order || identity.DocID != r.scene.docID || identity.Revision != r.scene.revision || !r.TerrainScopeReady() {
		t.Fatal("冻结包没有覆盖当前真实作者/维护前缀")
	}
	refs := map[rendering.SceneResourceRef]uint32{}
	if r.scene.water != nil {
		for _, chunk := range r.scene.water.chunks {
			for _, g := range chunk.geometry {
				if g.count != 0 {
					if !g.ref.Valid() {
						t.Fatal("水quad无真实资源Ref")
					}
					refs[g.ref] = g.count
				}
			}
		}
	}
	var count uint32
	seen := map[rendering.SceneResourceRef]bool{}
	for _, pass := range packet.Passes {
		for _, packed := range pass.Runs {
			// R86起水网格拼进共享页，capture后run是页Ref；按水chunk登记的虚Ref计数。
			run := R86TestLogicalRun(t, r, packed)
			if n, ok := refs[run.Geometry]; ok {
				if n != run.IndexCount || run.InstanceCount != 1 || seen[run.Geometry] {
					t.Fatal("水draw重复或未消费实际完整索引", run)
				}
				seen[run.Geometry] = true
				count += run.IndexCount
			}
		}
	}
	if count != wantWaterIndices || len(seen) != len(refs) {
		t.Fatal("真实冻结包水索引不等独立旗位格数", count, wantWaterIndices, len(seen), len(refs))
	}
}

func TestR14WaterPacketTypedResourcesAndFrozenOldFlight(t *testing.T) {
	d, s, _ := R14TestFixture(t)
	r, owner := r14Open(t, s)
	R11TestMaintain(t, d, r)
	old := r6Packet(t, r)
	defer old.Lease.Release()
	R14TestInspectPacket(t, r, old, 0)
	oldIdentity := r14FrozenPacketIdentity(t, r, old)
	push := append([]byte(nil), old.Passes[0].Push...)
	id := [4]byte{'C', 'L', 'g', 'r'}
	prefix := R14TestPrefix(t, d, id)
	change := R14TestBridge(t, R14TestWater(t, d, "冻结后首水", editdoc.BrushShallow, [2]float64{-512, 0}, prefix, id))
	if err := r.Apply(change); err != nil {
		t.Fatal(err)
	}
	if p, err := r.CaptureSceneFrame(engine.RenderFrame{Width: 320, Height: 256}); err != nil || len(p) != 0 {
		t.Fatal("首水作者不能冒已维护的新图", err)
	}
	R11TestMaintain(t, d, r)
	current := r6Packet(t, r)
	defer current.Lease.Release()
	R14TestInspectPacket(t, r, current, 16*6)
	currentIdentity := r14FrozenPacketIdentity(t, r, current)
	if R14TestWaterHash(r) == (AssetKey{}) || !bytes.Equal(push, old.Passes[0].Push) || r14FrozenPacketIdentity(t, r, old) != oldIdentity || oldIdentity.Order >= currentIdentity.Order || oldIdentity.Revision >= currentIdentity.Revision {
		t.Fatal("首水样本/旧flight COW身份断开")
	}
	// 原5EF710只在Build/bit2；Height和bit40岸浪事件不能偷建普通水。
	for _, kind := range []cliff.ScheduleActionKind{cliff.ScheduleHeight, cliff.ScheduleShore} {
		var refs []rendering.SceneResourceRef
		calls := owner.geometryCalls
		patch, err := r.scene.water.planScheduled(r, r.scene, nil, cliff.SchedulePatch{Actions: []cliff.ScheduleAction{{Kind: kind, Chunk: 4}}}, r.scene.terrainMaterials.cache, &refs, r.scene.terrain.state.Cost(), r.scene.blight.source.State.Cost())
		if err != nil || len(patch.chunks) != 0 || len(refs) != 0 || owner.geometryCalls != calls {
			t.Fatal("非原water构造动作被当水更新", kind, err)
		}
	}
}

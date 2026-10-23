package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func r2RecoveryPrepared() *sceneimport.Prepared {
	groundTexture, model, mask, modelTexture := render.AssetKey{1}, render.AssetKey{2}, render.AssetKey{3}, render.AssetKey{4}
	profile := sceneimport.Profile{TypeID: [4]byte{'T', 'E', 'S', 'T'}, Kind: "destructible", Ready: true, Editable: true, DefinitionScale: 1, Asset: model, ShadowMask: mask}
	p := &sceneimport.Prepared{Scene: render.InitialScene{DocID: "doc", Revision: 1}, Terrain: editdoc.TerrainSeed{Width: 5, Height: 5, GroundIDs: [][4]byte{{'T', '0', '0', '0'}}}, GroundBytes: make([]byte, 5*5*7), Placements: map[editdoc.Handle]editdoc.Placement{}, Profiles: []sceneimport.Profile{profile}}
	p.Scene.Terrain = render.TerrainSource{Width: 5, Height: 5, Points: make([][7]byte, 25), GroundTiles: []uint32{1}}
	for n := range p.Scene.Terrain.Points {
		p.Scene.Terrain.Points[n] = [7]byte{0, 0x20, 0, 0, 0, 0, 2}
		copy(p.GroundBytes[n*7:], p.Scene.Terrain.Points[n][:])
	}
	p.Scene.Ground = []render.GroundTexture{{TileID: 1, Texture: groundTexture, Columns: 4}}
	// 地表单级clamp与经典模型Gx采样属于不同内容身份，即使像素同为白色也不能混用。
	p.Scene.Textures = []render.TextureAsset{
		{Key: groundTexture, Levels: []rendering.TextureMipRGBA{{Width: 4, Height: 4, Pixels: bytes.Repeat([]byte{255, 255, 255, 255}, 16)}}, Sampling: render.SamplingNativeGroundSingleLevel},
		{Key: modelTexture, Levels: []rendering.TextureMipRGBA{
			{Width: 2, Height: 2, Pixels: bytes.Repeat([]byte{255, 255, 255, 255}, 4)},
			{Width: 1, Height: 1, Pixels: []byte{255, 255, 255, 255}},
		}, Sampling: render.SamplingExistingModel, ModelSampler: true, NativeSamplerFlags: 2},
	}
	p.Scene.ShadowMasks = []render.FixedShadowMask{{Key: mask, Width: 1, Height: 1, Mask: []byte{255}}}
	p.Profiles[0].ModelSourceKey = render.LogicalSourceKey{2}
	p.Profiles[0].DefinitionRGB = [3]byte{255, 255, 255}
	profile = p.Profiles[0]
	p.Scene.ModelState = render.ModelState{DocID: "doc", SimulationRevision: 1}
	p.Scene.Models = []render.ModelAsset{{Key: model, SourceKey: profile.ModelSourceKey, Definition: r3TestDefinition(), Textures: []render.ModelTextureBinding{{TextureID: 0, Texture: modelTexture, NativeSamplerFlags: 2, SourceKey: render.LogicalSourceKey{1}}}}}

	for n := uint32(1); n <= 8; n++ {
		v := editdoc.Placement{Handle: editdoc.Handle{Slot: n, Generation: 1}, TypeID: profile.TypeID, Life: 100, Position: [3]float32{32, 32, 0}, Scale: [3]float32{1, 1, 1}}
		p.Placements[v.Handle] = v
		p.Scene.Objects = append(p.Scene.Objects, sceneimport.ObjectFor(v, profile))
	}
	return p
}

func r2RecoveredAuthor(previous *sceneimport.Prepared, changes ...editdoc.ChangeSet) *sceneimport.Prepared {
	fresh := *previous
	fresh.GroundBytes = bytes.Clone(previous.GroundBytes)
	fresh.Placements = map[editdoc.Handle]editdoc.Placement{}
	for id, v := range previous.Placements {
		fresh.Placements[id] = v
	}
	for _, d := range changes {
		updatePreparedMirror(&fresh, d)
		fresh.Scene.Revision = d.Revision
	}
	fresh.Scene.Objects = nil
	for n := uint32(1); n <= 16; n++ {
		if v, ok := fresh.Placements[editdoc.Handle{Slot: n, Generation: 1}]; ok {
			fresh.Scene.Objects = append(fresh.Scene.Objects, sceneimport.ObjectFor(v, fresh.Profiles[0]))
		}
	}
	fresh.Scene.Terrain.Points = make([][7]byte, len(fresh.GroundBytes)/7)
	for n := range fresh.Scene.Terrain.Points {
		copy(fresh.Scene.Terrain.Points[n][:], fresh.GroundBytes[n*7:n*7+7])
	}
	fresh.Scene.FixedShadowState = nil
	fresh.Scene.PendingShadowChanges = nil
	return &fresh
}

func TestR2ControllerRecoveryKeepsWarmSaturationAndRetriesWholeTail(t *testing.T) {
	previous := r2RecoveryPrepared()
	cp, err := render.NewFixedShadowState(previous.Scene)
	if err != nil {
		t.Fatal(err)
	}
	old := previous.Placements[editdoc.Handle{Slot: 1, Generation: 1}]
	remove := editdoc.ChangeSet{DocID: "doc", BaseRevision: 1, Revision: 2, Removed: []editdoc.Placement{old}, PlacementEvents: []editdoc.PlacementEvent{{Kind: editdoc.PlacementEventRemove, Handle: old.Handle}}}
	tail := []renderTailEntry{{job: "failed", delta: &remove}}
	fresh := r2RecoveredAuthor(previous, remove)
	raw := bytes.Clone(cp.Runtime)
	for attempt := 0; attempt < 2; attempt++ {
		if err = prepareRenderRecovery(previous, fresh, 1, &cp, tail); err != nil {
			t.Fatal(err)
		}
		warm, err := render.NewFixedShadowState(fresh.Scene)
		if err != nil {
			t.Fatal(err)
		}
		if warm.Runtime[17] != 236 || !bytes.Equal(cp.Runtime, raw) || previous.Scene.Revision != 1 || len(previous.Placements) != 8 || len(tail[0].delta.Removed) != 1 {
			t.Fatal("失败重试改变base/tail或把8删1热236冷归一")
		}
		unchanged := r2RecoveredAuthor(fresh)
		if err = prepareRenderRecovery(fresh, unchanged, 2, &warm, nil); err != nil {
			t.Fatal(err)
		}
		again, err := render.NewFixedShadowState(unchanged.Scene)
		if err != nil || again.Runtime[17] != 236 {
			t.Fatal("无pending的同Doc恢复丢失暖计数", err)
		}
	}
	cold := r2RecoveredAuthor(fresh)
	coldState, err := render.NewFixedShadowState(cold.Scene)
	if err != nil || coldState.Runtime[17] != 238 {
		t.Fatal("真实冷7的独立端点错误", err)
	}
	undo := editdoc.ChangeSet{DocID: "doc", BaseRevision: 2, Revision: 3, Added: []editdoc.Placement{old}, PlacementEvents: []editdoc.PlacementEvent{{Kind: editdoc.PlacementEventAdd, Handle: old.Handle}}}
	final := r2RecoveredAuthor(previous, remove, undo)
	if err = prepareRenderRecovery(previous, final, 1, &cp, append(tail, renderTailEntry{delta: &undo})); err != nil {
		t.Fatal(err)
	}
	state, err := render.NewFixedShadowState(final.Scene)
	if err != nil || state.Runtime[17] != 238 || len(state.Objects) != 8 {
		t.Fatal("完整未Apply remove→Undo尾部未按原序消费", err)
	}
}

func TestR2ControllerRecoveryRetainsAuthoritativeRuntimeAngle(t *testing.T) {
	previous := r2RecoveryPrepared()
	id := editdoc.Handle{Slot: 1, Generation: 1}
	before := previous.Placements[id]
	before.Angle, before.RuntimeAngle = 1, math.Float32frombits(0x3c8efa36)
	previous.Placements[id] = before
	previous.Scene.Objects[0] = sceneimport.ObjectFor(before, previous.Profiles[0])
	cp, err := render.NewFixedShadowState(previous.Scene)
	if err != nil {
		t.Fatal(err)
	}
	after := before
	after.RuntimeAngle = 1
	d := editdoc.ChangeSet{DocID: "doc", BaseRevision: 1, Revision: 2, Updated: []editdoc.PlacementChange{{Before: before, After: after}}, PlacementEvents: []editdoc.PlacementEvent{{Kind: editdoc.PlacementEventUpdate, Handle: id}}}
	tail := []renderTailEntry{{delta: &d}}
	fresh := r2RecoveredAuthor(previous, d)
	if err := prepareRenderRecovery(previous, fresh, 1, &cp, tail); err != nil {
		t.Fatal(err)
	}
	state, err := render.NewFixedShadowState(fresh.Scene)
	if err != nil {
		t.Fatal("恢复尾部丢失实际运行角", err)
	}
	want := sceneimport.ObjectFor(after, fresh.Profiles[0])
	found := false
	for _, object := range state.Objects {
		if object.ID == want.ID {
			found = object.World == want.World
		}
	}
	if !found || state.Runtime[17] != cp.Runtime[17] || before.Angle != after.Angle {
		t.Fatal("恢复重新冷解释角度或纯旋转错误触发bitmap饱和计数")
	}
	bad := r2RecoveredAuthor(previous, d)
	bad.Placements[id] = before
	if prepareRenderRecovery(previous, bad, 1, &cp, tail) == nil {
		t.Fatal("作者raw相同掩盖了运行姿态缺失")
	}
}

func TestR2ControllerRecoveryRejectsMissingForeignOrRepeatedTail(t *testing.T) {
	previous := r2RecoveryPrepared()
	cp, err := render.NewFixedShadowState(previous.Scene)
	if err != nil {
		t.Fatal(err)
	}
	old := previous.Placements[editdoc.Handle{Slot: 1, Generation: 1}]
	d := editdoc.ChangeSet{DocID: "doc", BaseRevision: 1, Revision: 2, Removed: []editdoc.Placement{old}, PlacementEvents: []editdoc.PlacementEvent{{Kind: editdoc.PlacementEventRemove, Handle: old.Handle}}}
	gap := d
	gap.BaseRevision = 2
	gap.Revision = 3
	foreign := d
	foreign.DocID = "other"
	for name, tail := range map[string][]renderTailEntry{"丢失": nil, "nil正文": {{}}, "漏代": {{delta: &gap}}, "跨图": {{delta: &foreign}}, "重复": {{delta: &d}, {delta: &d}}} {
		t.Run(name, func(t *testing.T) {
			fresh := r2RecoveredAuthor(previous, d)
			if err := prepareRenderRecovery(previous, fresh, 1, &cp, tail); err == nil {
				t.Fatal("恢复缺口被最终集合冷建吞掉")
			}
			if fresh.Scene.FixedShadowState != nil || len(fresh.Scene.PendingShadowChanges) != 0 || len(previous.Placements) != 8 {
				t.Fatal("失败发布了部分输入或改原镜像")
			}
		})
	}
	// 已Apply记录只能按相同Doc/revision过滤，不能因此接受跨图旧记录。
	fresh := r2RecoveredAuthor(previous)
	foreign.Revision = 1
	if prepareRenderRecovery(previous, fresh, 1, &cp, []renderTailEntry{{delta: &foreign}}) == nil {
		t.Fatal("低代跨图记录被无声过滤")
	}
}

func r2TailController() *Controller {
	c := &Controller{prepared: &sceneimport.Prepared{Scene: render.InitialScene{DocID: "doc"}}, generation: 7}
	for n := 0; n < maxRenderTail; n++ {
		_ = c.reserveRenderSlot(context.Background(), "doc", 7)
		d := &editdoc.ChangeSet{DocID: "doc", BaseRevision: uint64(n + 1), Revision: uint64(n + 2), Points: make([]editdoc.TerrainPointChange, 300)}
		c.queueRenderDelta(fmt.Sprint(n), 7, d, true)
	}
	return c
}

func waitRecoveryResult(t *testing.T, result <-chan error) error {
	t.Helper()
	select {
	case err := <-result:
		return err
	case <-time.After(2 * time.Second):
		t.Fatal("恢复槽等待没有被owner/关闭唤醒")
		return nil
	}
}

func TestR2ControllerRecoveryBackpressurePrecedesAuthorAndKeepsCanonicalDelta(t *testing.T) {
	c := r2TailController()
	result := make(chan error, 1)
	go func() { result <- c.reserveRenderSlot(context.Background(), "doc", 7) }()
	select {
	case <-result:
		t.Fatal("第五笔在owner接纳前取得槽位")
	default:
	}
	head := c.renderTail[0]
	if len(head.delta.Points) != 300 || c.renderApplyOrder(event{job: head.job, delta: head.delta}) != nil {
		t.Fatal("完整delta被Job256摘要截断或首项身份不符")
	}
	c.mu.Lock()
	c.renderAppliedLocked(*head.delta)
	c.mu.Unlock()
	if err := waitRecoveryResult(t, result); err != nil {
		t.Fatal(err)
	}
	c.mu.RLock()
	total := len(c.renderTail) + c.renderReserved
	c.mu.RUnlock()
	if total != 4 {
		t.Fatal("预留与完整尾部突破四槽有界")
	}
	c.releaseRenderReservation()
	c.blockRender()
	if c.reserveRenderSlot(context.Background(), "doc", 7) == nil {
		t.Fatal("失败后新作者仍可提交")
	}
	if len(c.renderTail) != 3 || len(c.renderTail[0].delta.Points) != 300 {
		t.Fatal("失败背压丢掉已提交尾部")
	}
	for _, action := range []string{"save", "recover", "brush.end", "brush.begin"} {
		if renderWritingAction(action) {
			t.Fatal("结束/保存/恢复被当实际作者delta")
		}
	}
}

func TestR2ControllerRecoveryWaitersExitOnFailureSwitchCancelAndClose(t *testing.T) {
	for _, mode := range []string{"失败", "切图", "取消", "关闭"} {
		t.Run(mode, func(t *testing.T) {
			c := r2TailController()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			result := make(chan error, 1)
			go func() { result <- c.reserveRenderSlot(ctx, "doc", 7) }()
			switch mode {
			case "失败":
				c.blockRender()
			case "切图":
				c.mu.Lock()
				c.generation++
				c.wakeRenderLocked()
				c.mu.Unlock()
			case "取消":
				cancel()
			case "关闭":
				c.cancel = cancel
				c.done = make(chan struct{})
				close(c.done)
				if err := c.Close(); err != nil {
					t.Fatal(err)
				}
			}
			if err := waitRecoveryResult(t, result); err == nil {
				t.Fatal("等待者没有拒绝已失效的提交")
			}
			if len(c.renderTail) != 4 || c.renderReserved != 0 {
				t.Fatal("唤醒误释放了未Apply正文")
			}
		})
	}
}

func TestR2ControllerFirstGPUFailureRetainsRealBaseWithoutChangingOldDocument(t *testing.T) {
	p := r2RecoveryPrepared()
	cp, err := render.NewFixedShadowState(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	clock, err := newPlaybackClock(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	modelCP, err := render.NewModelRecoveryState(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	doc := &editdoc.Document{}
	c := &Controller{brush: BrushSettings{Size: 3, Shape: editdoc.BrushSquare}}
	if !c.preserveInitialRenderBase(event{doc: doc, prepared: p, modelClock: clock, modelRecovery: modelCP}, &cp, Camera{Revision: 9}) || c.doc != doc || c.recovery != &cp || !c.renderBlocked || c.mirrorRevision != 1 || c.camera.Revision != 9 {
		t.Fatal("首次GPU错误丢掉作者/真实冷基线")
	}
	if c.brush.Size != 3 || c.brush.Shape != editdoc.BrushSquare || c.brush.GroundID != p.Terrain.GroundIDs[0] {
		t.Fatal("失败基线缺少可恢复的实际工具目录")
	}
	old := c.doc
	if c.preserveInitialRenderBase(event{doc: &editdoc.Document{}, prepared: p}, &cp, Camera{}) || c.doc != old {
		t.Fatal("失败候选覆盖已打开作者")
	}
	if !errors.Is(c.renderWriteAllowed("other", 0), editdoc.ErrRevisionConflict) {
		t.Fatal("恢复保护把跨图当当前图")
	}
}

func TestR2ControllerRecoveryBlockedPhaseSurvivesNoopAndPreservesFailedJobs(t *testing.T) {
	c := &Controller{generation: 1, prepared: &sceneimport.Prepared{Scene: render.InitialScene{DocID: "doc"}}, jobs: map[string]Job{
		"applied-fail": {ID: "applied-fail", generation: 1, order: 1, AuthorCommittedUTC: time.Now().UTC()},
		"rejected":     {ID: "rejected", generation: 1, order: 2},
		"end":          {ID: "end", generation: 1, order: 3},
	}}
	c.fail("applied-fail", errors.New("作者已提交但Apply失败"))
	c.blockRender()
	c.fail("rejected", errors.New("请先恢复画面"))
	c.updateJob("end", func(j *Job) { j.Status = "completed"; j.Noop = true })
	if !strings.Contains(c.State().LastError, "画面恢复未完成") || c.jobs["applied-fail"].Status != "failed" || c.jobs["rejected"].Status != "failed" {
		t.Fatal("End/Noop隐藏了尚未恢复的作者尾部或回填旧失败成功")
	}
}

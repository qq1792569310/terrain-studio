package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r77AppSample struct {
	ID                              string
	ParentFrameMS                   int32
	Visibility                      float32
	ChildOpacity, GrandchildOpacity byte
	ChildDrawn, GrandchildDrawn     bool
}
type r77AppExpected struct {
	Policy            string
	AttachmentPreview struct {
		OrdinaryPlacement struct {
			Ordinal         int
			TypeID          string
			Position, Scale [3]float32
			Angle           float32
			World           [16]float32
		}
		UnitPlacement                                        struct{ Ordinal int }
		UnitParentWorld, UnitChildWorld, UnitGrandchildWorld [16]float32
		SourcePaths                                          []string
		Shore                                                struct {
			Family, Slot                               int
			RequestedModel, OverrideMember, SourcePath string
		}
		Design struct {
			Models   struct{ Parent, Child, Grandchild, Grid struct{ Member string } }
			Ordinary struct {
				InitialPositionWar3, SavedPositionWar3                                                       [3]float32
				InitialChildWorldYUp, InitialGrandchildWorldYUp, SavedChildWorldYUp, SavedGrandchildWorldYUp [16]float32
				DefinitionRGB                                                                                [3]byte
			}
			Samples []r77AppSample
			Camera  Camera
		}
	}
	SafeHeightCandidates []struct {
		Rect     [4]int
		DeltaRaw int32
	}
	Save struct{ LogicalWritten []string }
}

func r77AppRoots(t *testing.T, p *sceneimport.Prepared) (render.ObjectID, render.ObjectID) {
	t.Helper()
	var ordinary render.ObjectID
	for handle, placement := range p.Placements {
		if placement.TypeID == ([4]byte{'R', '7', '7', 'P'}) {
			ordinary = render.ObjectID{Slot: handle.Slot, Generation: handle.Generation}
		}
	}
	if ordinary.Generation == 0 || p.UnitItems == nil || len(p.UnitItems.Handles) <= 155 {
		t.Fatal("真实普通/单位父目录缺失")
	}
	handle := p.UnitItems.Handles[155]
	return ordinary, render.ObjectID{Slot: handle.Slot, Generation: handle.Generation}
}

func r77SeekParents(t *testing.T, clock *playbackClock, ids []render.ObjectID, frame int32) {
	t.Helper()
	paused := true
	control := PlaybackControl{ExpectedSimulationRevision: clock.revision, Paused: &paused}
	for _, id := range ids {
		anchor, ok := clock.objects[id]
		if !ok {
			continue
		}
		sequence := int32(0)
		control.Objects = append(control.Objects, ObjectPlaybackControl{Handle: editdoc.Handle{Slot: id.Slot, Generation: id.Generation}, Asset: anchor.asset.key, Sequence: &sequence, FrameMS: &frame})
	}
	patch, err := planPlayback(clock, control)
	if err != nil {
		t.Fatal(err)
	}
	if patch.changed {
		applyPlaybackClockPatch(clock, patch, clock.revision+1)
	}
}

func r77Publish(t *testing.T, owner *ProcessRuntime, effect *effectDocument, clock *playbackClock, p *sceneimport.Prepared, dnc *dncRuntime, view render.ViewState, now time.Time) (render.ModelFrameInput, EffectSnapshot) {
	t.Helper()
	if err := owner.beginHostRound(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	work, err := dnc.frameWork(p.Scene.Environment)
	if err != nil {
		t.Fatal(err)
	}
	input, status, err := owner.publishEffects(context.Background(), effect, clock, view, now, work)
	if err != nil {
		t.Fatal("真实附件发布", err)
	}
	if status.AttachmentInstances != uint64(len(effect.attachments)) || status.AttachmentSampleCount > 8 || status.AttachmentSamplesTruncated != (len(effect.attachments) > int(status.AttachmentSampleCount)) {
		t.Fatal("附件总数/固定观察页不符")
	}
	shore := map[uint64]bool{}
	for _, list := range effect.chunks {
		for _, model := range list {
			shore[model.key.ModelInstanceID] = true
		}
	}
	var drawnShore uint64
	for _, model := range input.DerivedModels {
		if shore[model.ModelInstanceID] {
			drawnShore++
		}
	}
	if status.DrawnShoreInstances != drawnShore {
		t.Fatal("附件污染旧岸浪提交分母")
	}
	return input, status
}

func r77CheckBranch(t *testing.T, effect *effectDocument, input render.ModelFrameInput, camera mdx.ClassicCamera, parent render.ObjectID, childWorld, grandWorld [16]float32, want r77AppSample) (attachmentInstance, attachmentInstance) {
	t.Helper()
	child, ok := effect.attachments[attachmentKey{attachmentParent{ordinary: true, object: parent}, 0}]
	if !ok {
		t.Fatal("实际父未生成child", parent)
	}
	grand, ok := effect.attachments[attachmentKey{derivedAttachmentParent(child.model), 0}]
	if !ok {
		t.Fatal("实际derived child未生成grandchild")
	}
	for _, value := range []struct {
		instance attachmentInstance
		world    [16]float32
		opacity  byte
		drawn    bool
	}{{child, childWorld, want.ChildOpacity, want.ChildDrawn}, {grand, grandWorld, want.GrandchildOpacity, want.GrandchildDrawn}} {
		model := value.instance.model
		if war3ModelWorld(model.world) != value.world || value.instance.appearance.Opacity != value.opacity || value.instance.drawn != value.drawn {
			t.Fatal("真实附件World/逐层alpha/显隐不同", want.ID, model.key.ModelInstanceID, war3ModelWorld(model.world), value.instance.appearance)
		}
		geos, pre2, ribbon := false, false, false
		for _, frame := range input.DerivedModels {
			if frame.ModelInstanceID == model.key.ModelInstanceID && frame.Generation == model.key.Generation {
				geos = true
				if frame.World != value.world || frame.Appearance.Opacity != value.opacity || frame.Time != value.instance.time || frame.NodePose != model.nodeResult {
					t.Fatal("派生frame没有使用同事件实际值")
				}
				asset := effect.assets[model.asset]
				sample := mdx.ClassicSampleInput{Time: frame.Time, InstanceWorld: model.world, Camera: camera, Opacity: frame.Appearance.Opacity, Scalar: frame.ScalarResult, NodePose: frame.NodePose}
				if frame.Publication != nil {
					sample = frame.Publication.ClassicInput(frame.Appearance.Opacity)
					sample.Scalar, sample.NodePose = frame.ScalarResult, frame.NodePose
					if frame.NodePose != frame.Publication.NodePose() {
						t.Fatal("child的GEOS/FX未共借本次pose")
					}
				}
				if _, err := asset.Definition.NewSampler().Sample(sample); err != nil {
					t.Fatal("真实alpha/pose不能进入GEOS消费者", err)
				}
			}
		}
		for _, id := range input.PRE2DrawModels {
			if id.ModelInstanceID == model.key.ModelInstanceID && id.Generation == model.key.Generation {
				pre2 = true
			}
		}
		for _, id := range input.RibbonDrawModels {
			if id.ModelInstanceID == model.key.ModelInstanceID && id.Generation == model.key.Generation {
				ribbon = true
			}
		}
		asset := effect.assets[model.asset]
		if geos != value.drawn || pre2 != (value.drawn && asset.PRE2 != nil) || ribbon != (value.drawn && asset.Ribbon != nil) {
			t.Fatal("三提交名单未按同一整件门闭合", want.ID, geos, pre2, ribbon)
		}
	}
	return child, grand
}

func TestR77AttachmentNestedLifecycleAndRecovery(t *testing.T) {
	started := time.Now()
	root := filepath.Clean(os.Getenv("TERRAIN_V3_R77_INPUT_DIRECTORY"))
	if !filepath.IsAbs(root) {
		t.Fatal("缺少R77冻结输入目录")
	}
	var fixture r76AppFixture
	if err := json.Unmarshal(r76AppRead(t, filepath.Join(root, "fixture.json")), &fixture); err != nil {
		t.Fatal(err)
	}
	var expected r77AppExpected
	if err := json.Unmarshal(r76AppRead(t, fixture.ExpectedPath), &expected); err != nil {
		t.Fatal(err)
	}
	if fixture.Policy != "r77-attachment-input-and-save-r0" || expected.Policy != fixture.Policy || len(expected.AttachmentPreview.Design.Samples) != 4 || len(expected.SafeHeightCandidates) != 1 {
		t.Fatal("共享附件输入合同不符")
	}
	zero, err := attachmentAppearance(render.ModelAppearance{Opacity: 1}, expected.AttachmentPreview.Design.Ordinary.InitialChildWorldYUp, 0.5)
	if err != nil || zero.Opacity != 0 {
		t.Fatal("正KATV截断为零的外观门错误", zero, err)
	}
	ctx := context.Background()
	owner := r16AppOwner(t, &r16AppTicks{})
	t.Cleanup(func() {
		if err := owner.Close(); err != nil {
			t.Error(err)
		}
	})
	doc, base, credit := r76AppOpen(t, fixture, fixture.MapPath, owner)
	clock, _, shadow, err := prepareColdModelState(base)
	if err != nil {
		t.Fatal(err)
	}
	cliffCP, _, err := prepareColdCliffState(base)
	if err != nil {
		t.Fatal(err)
	}
	if err = credit.keep(base); err != nil {
		t.Fatal(err)
	}
	credit.release()
	live := r76AppMirror(base)
	effect, err := owner.installEffects(ctx, live, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := owner.retireEffects(ctx, effect); err != nil {
			t.Error(err)
		}
	})
	dnc, err := newDNCRuntime(live)
	if err != nil {
		t.Fatal(err)
	}
	camera := expected.AttachmentPreview.Design.Camera
	camera.Revision = 1
	view, err := camera.View(1280, 780)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := newTerrainSurface(live)
	if err != nil {
		t.Fatal(err)
	}
	var tail []renderTailEntry
	apply := func(change editdoc.ChangeSet) {
		t.Helper()
		delta, err := bridgeDelta(change, live, live.Scene.Revision)
		if err != nil {
			t.Fatal(err)
		}
		if err = owner.maintainEffects(ctx, effect, delta); err != nil {
			t.Fatal(err)
		}
		r75PublishCPU(t, live, surface, clock, change)
		binding, err := render.BindTerrainPlan(change.Terrain, change.Terrain.Info().BeforeOrder, change.Terrain.Info().AfterOrder)
		if err != nil {
			t.Fatal(err)
		}
		copy := change
		tail = append(tail, renderTailEntry{delta: &copy, binding: binding, beforeOrder: change.Terrain.Info().BeforeOrder, afterOrder: change.Terrain.Info().AfterOrder})
	}
	apply(r11Maintain(t, live, doc, "r77-initial-M", 1))
	ordinary, unit := r77AppRoots(t, live)
	parents := []render.ObjectID{ordinary, unit}
	shoreParents := map[uint64]bool{}
	for _, list := range effect.chunks {
		for _, model := range list {
			if effect.assets[model.asset].Attachments != nil {
				shoreParents[model.key.ModelInstanceID] = true
			}
		}
	}
	actualShore := false
	for key := range effect.attachments {
		if !key.parent.ordinary && shoreParents[key.parent.model] {
			actualShore = true
		}
	}
	if !actualShore {
		t.Fatal("真实Prepare/首M未到达带ATCH的shore派生父")
	}
	now := time.Unix(100, 0)
	var input render.ModelFrameInput
	var status EffectSnapshot
	var firstChild attachmentInstance
	for index, sample := range expected.AttachmentPreview.Design.Samples {
		r77SeekParents(t, clock, parents, sample.ParentFrameMS)
		input, status = r77Publish(t, owner, effect, clock, live, dnc, view, now)
		child, _ := r77CheckBranch(t, effect, input, view.NativeCamera, ordinary, expected.AttachmentPreview.Design.Ordinary.InitialChildWorldYUp, expected.AttachmentPreview.Design.Ordinary.InitialGrandchildWorldYUp, sample)
		r77CheckBranch(t, effect, input, view.NativeCamera, unit, expected.AttachmentPreview.UnitChildWorld, expected.AttachmentPreview.UnitGrandchildWorld, sample)
		if child.model.appearance.DefinitionRGB != expected.AttachmentPreview.Design.Ordinary.DefinitionRGB {
			t.Fatal("父RGB被子类型重复烘焙")
		}
		if index == 0 {
			firstChild = child
		} else if child.model.key != firstChild.model.key || child.anchor != firstChild.anchor || child.time.FrameMS != firstChild.time.FrameMS {
			t.Fatal("暂停seek父导致child重生或复制父帧")
		}
		now = now.Add(100 * time.Millisecond)
	}
	if status.AttachmentSampleCount == 0 {
		t.Fatal("真实附件观察页为空")
	}
	t.Logf("R77首Prepare、真实shore与四时点完成：%s", time.Since(started))
	before := effect.attachments
	if err = owner.modelFrameResult(ctx, effect, input, errors.New("受控B准备失败")); err != nil {
		t.Fatal(err)
	}
	retry, _ := r77Publish(t, owner, effect, clock, live, dnc, view, now)
	if retry.PosePublishSerial != input.PosePublishSerial || retry.SampleSerial <= input.SampleSerial {
		t.Fatal("重送重新推进逻辑pose或未换attempt")
	}
	for key, instance := range before {
		after := effect.attachments[key]
		if after.model.key != instance.model.key || after.anchor != instance.anchor || after.time != instance.time || after.model.nodeState != instance.model.nodeState {
			t.Fatal("重送重采或重建附件运行态")
		}
	}
	if err = owner.modelFrameResult(ctx, effect, retry, nil); err != nil {
		t.Fatal(err)
	}
	base.Scene.ModelState = render.ModelState{DocID: clock.docID, SimulationRevision: clock.revision}
	modelCP, err := render.NewModelRecoveryState(base.Scene)
	if err != nil {
		t.Fatal(err)
	}
	candidate := expected.SafeHeightCandidates[0]
	change, err := doc.Apply(editdoc.Meta{CommandID: "r77-height", ExpectedRevision: doc.State().Revision}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: candidate.Rect, DeltaRaw: candidate.DeltaRaw}}})
	if err != nil {
		t.Fatal(err)
	}
	apply(change)
	apply(r11Maintain(t, live, doc, "r77-height-M", 2))
	if len(tail) != 3 {
		t.Fatal("CPU暖恢复不是原CP合法三尾窗口")
	}
	warmCredit, err := owner.newModelColdCredit(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { warmCredit.release(); warmCredit.release() })
	fresh, err := sceneimport.PrepareRecovery(ctx, doc, base, warmCredit)
	if err != nil {
		t.Fatal(err)
	}
	fresh.Scene.ModelRecovery, fresh.Scene.CliffRecovery = modelCP, cliffCP
	if err = prepareRenderRecovery(base, fresh, base.Scene.Revision, shadow, tail, tail[len(tail)-1].afterOrder); err != nil {
		t.Fatal(err)
	}
	warmClock, err := prepareModelRecovery(clock, modelCP, fresh, base.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if err = warmCredit.keep(fresh); err != nil {
		t.Fatal(err)
	}
	warmCredit.release()
	warmBefore := effect.attachments
	warm, err := owner.installEffects(ctx, fresh, effect, nil)
	if err != nil {
		t.Fatal(err)
	}
	if warm != effect || !reflect.DeepEqual(warm.attachments, warmBefore) {
		t.Fatal("同Doc暖恢复丢原子树")
	}
	effect, clock, live = warm, warmClock, fresh
	dnc, err = dnc.cloneFor(live)
	if err != nil {
		t.Fatal(err)
	}
	surface, err = newTerrainSurface(live)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Second)
	input, _ = r77Publish(t, owner, effect, clock, live, dnc, view, now)
	if effect.attachments[attachmentKey{attachmentParent{ordinary: true, object: ordinary}, 0}].model.key != firstChild.model.key {
		t.Fatal("暖恢复改变child身份")
	}
	t.Logf("R77三尾暖恢复完成：%s", time.Since(started))
	last := expected.AttachmentPreview.Design.Samples[3]
	spec := expected.AttachmentPreview.OrdinaryPlacement
	handle := editdoc.Handle{Slot: ordinary.Slot, Generation: ordinary.Generation}
	for _, action := range []string{"move", "delete", "undo", "redo", "undo-final"} {
		meta := editdoc.Meta{CommandID: "r77-" + action, ExpectedRevision: doc.State().Revision}
		switch action {
		case "move":
			change, err = doc.Apply(meta, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: handle, Position: expected.AttachmentPreview.Design.Ordinary.SavedPositionWar3, Scale: spec.Scale, Angle: spec.Angle}}})
		case "delete":
			change, err = doc.Apply(meta, editdoc.Edit{Remove: []editdoc.Handle{handle}})
		case "redo":
			change, err = doc.Redo(meta)
		default:
			change, err = doc.Undo(meta)
		}
		if err != nil || change.Noop {
			t.Fatal("真实父作者/历史未到达", action, err)
		}
		apply(change)
		r77SeekParents(t, clock, parents, last.ParentFrameMS)
		now = now.Add(time.Second)
		input, _ = r77Publish(t, owner, effect, clock, live, dnc, view, now)
		_, exists := effect.attachments[attachmentKey{attachmentParent{ordinary: true, object: ordinary}, 0}]
		if action == "delete" || action == "redo" {
			if exists {
				t.Fatal("父删除未退休整子树")
			}
			continue
		}
		child, _ := r77CheckBranch(t, effect, input, view.NativeCamera, ordinary, expected.AttachmentPreview.Design.Ordinary.SavedChildWorldYUp, expected.AttachmentPreview.Design.Ordinary.SavedGrandchildWorldYUp, last)
		if action == "move" && child.model.key != firstChild.model.key {
			t.Fatal("父移动重建child")
		}
		if action != "move" && child.model.key == firstChild.model.key {
			t.Fatal("Undo复活了已退休旧FX")
		}
	}
	protected := []string{"war3mapUnits.doo", expected.AttachmentPreview.Design.Models.Parent.Member, expected.AttachmentPreview.Design.Models.Child.Member, expected.AttachmentPreview.Design.Models.Grandchild.Member, expected.AttachmentPreview.Design.Models.Grid.Member, expected.AttachmentPreview.Shore.OverrideMember}
	originals := map[string][]byte{}
	for _, member := range protected {
		raw, err := doc.ReadOriginalMember(strings.ReplaceAll(member, "/", `\`))
		if err != nil {
			t.Fatal(err)
		}
		originals[member] = raw
	}
	saved := filepath.Join(t.TempDir(), "r77-save.w3x")
	receipt, err := doc.SaveAs(saved)
	if err != nil || !reflect.DeepEqual(receipt.WrittenMembers, expected.Save.LogicalWritten) {
		t.Fatal("真实Save写集不同", receipt.WrittenMembers, err)
	}
	archive, err := mpq.Open(saved)
	if err != nil {
		t.Fatal(err)
	}
	for member, raw := range originals {
		after, err := archive.Read(strings.ReplaceAll(member, "/", `\`))
		if err != nil || !bytes.Equal(raw, after) {
			t.Fatal("Save改写附件/单位源", member, err)
		}
	}
	dooRaw, err := archive.Read(doo.FileName)
	if err != nil {
		t.Fatal(err)
	}
	_ = archive.Close()
	savedDoo, err := doo.Parse(dooRaw)
	if err != nil || spec.Ordinal >= len(savedDoo.Entries) {
		t.Fatal("保存DOO缺原ordinal", err)
	}
	if savedDoo.Entries[spec.Ordinal].X != expected.AttachmentPreview.Design.Ordinary.SavedPositionWar3[0] {
		t.Fatal("Save未保留真实父Move")
	}
	originalDooRaw, err := doc.ReadOriginalMember(doo.FileName)
	if err != nil {
		t.Fatal(err)
	}
	originalDoo, err := doo.Parse(originalDooRaw)
	if err != nil {
		t.Fatal(err)
	}
	if len(originalDoo.Entries) != len(savedDoo.Entries) || !bytes.Equal(originalDoo.Special, savedDoo.Special) {
		t.Fatal("Save改变DOO总数或特殊尾")
	}
	for ordinal, entry := range originalDoo.Entries {
		before, after := entry.OriginalBytes(), savedDoo.Entries[ordinal].OriginalBytes()
		if ordinal == spec.Ordinal {
			if !bytes.Equal(before[:8], after[:8]) || !bytes.Equal(before[12:], after[12:]) {
				t.Fatal("受控父Save越过X字段")
			}
		} else if !bytes.Equal(before, after) {
			t.Fatal("Save改写其它原DOO", ordinal)
		}
	}
	t.Logf("R77作者历史与Save完成：%s", time.Since(started))
	coldOwner := r16AppOwner(t, &r16AppTicks{})
	t.Cleanup(func() {
		if err := coldOwner.Close(); err != nil {
			t.Error(err)
		}
	})
	coldDoc, cold, coldCredit := r76AppOpen(t, fixture, saved, coldOwner)
	coldClock, _, _, err := prepareColdModelState(cold)
	if err != nil {
		t.Fatal(err)
	}
	if err = coldCredit.keep(cold); err != nil {
		t.Fatal(err)
	}
	coldCredit.release()
	coldEffect, err := coldOwner.installEffects(ctx, cold, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := coldOwner.retireEffects(ctx, coldEffect); err != nil {
			t.Error(err)
		}
	})
	coldSurface, err := newTerrainSurface(cold)
	if err != nil {
		t.Fatal(err)
	}
	maintenance := r11Maintain(t, cold, coldDoc, "r77-cold-M", 1)
	delta, err := bridgeDelta(maintenance, cold, cold.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if err = coldOwner.maintainEffects(ctx, coldEffect, delta); err != nil {
		t.Fatal(err)
	}
	r75PublishCPU(t, cold, coldSurface, coldClock, maintenance)
	coldDNC, err := newDNCRuntime(cold)
	if err != nil {
		t.Fatal(err)
	}
	coldOrdinary, coldUnit := r77AppRoots(t, cold)
	r77SeekParents(t, coldClock, []render.ObjectID{coldOrdinary, coldUnit}, last.ParentFrameMS)
	coldInput, _ := r77Publish(t, coldOwner, coldEffect, coldClock, cold, coldDNC, view, time.Unix(1000, 0))
	r77CheckBranch(t, coldEffect, coldInput, view.NativeCamera, coldOrdinary, expected.AttachmentPreview.Design.Ordinary.SavedChildWorldYUp, expected.AttachmentPreview.Design.Ordinary.SavedGrandchildWorldYUp, last)
	if cold.Scene.DocID == base.Scene.DocID || coldClock.timelineMS() != 0 {
		t.Fatal("新Doc冷建借用了暖时钟")
	}
	t.Logf("R77新Doc冷建完成：%s", time.Since(started))
}

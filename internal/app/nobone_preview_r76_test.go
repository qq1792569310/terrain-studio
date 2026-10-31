package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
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
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

type r76AppProfile struct {
	ID, ModelPath, SourcePath string
	BoneCount                 uint32
	SkinMode                  mdx.ClassicSkinMode
	Placement                 struct {
		TypeID    string
		Variation int32
		Position  [3]float32
		World     [16]float32
	}
}

type r76AppTime struct {
	ID                                    string
	Sequence, FrameMS                     int32
	GlobalElapsedMS                       uint32
	Paused                                bool
	GeosetAlpha, LayerAlpha               [2]float32
	GeosetAlphaByte, LayerVisibility      [2]byte
	TextureTranslation, HelperTranslation [3]float32
}

type r76AppFixture struct {
	SchemaVersion                          int
	Policy, MapPath, GameDir, ExpectedPath string
	ClientArchives                         []struct{ Path string }
}

type r76AppExpected struct {
	SchemaVersion int
	Policy        string
	NoBonePreview struct {
		Profiles                   []r76AppProfile
		TimeSamples                []r76AppTime
		TextureMember, TexturePath string
		Camera                     Camera
	}
	SafeHeightCandidates []struct {
		Ordinal  int
		TypeID   string
		Rect     [4]int
		DeltaRaw int32
		Points   []struct {
			X, Y                      int
			BeforeBase64, AfterBase64 string
		}
	}
	Save struct{ LogicalWritten []string }
}

func r76AppRead(t *testing.T, path string) []byte {
	t.Helper()
	if !filepath.IsAbs(path) || strings.EqualFold(filepath.Base(path), "config.json") {
		t.Fatal("R76具名输入路径无效", path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func r76AppInput(t *testing.T) (r76AppFixture, r76AppExpected) {
	t.Helper()
	root := filepath.Clean(os.Getenv("TERRAIN_V3_R76_INPUT_DIRECTORY"))
	if !filepath.IsAbs(root) {
		t.Fatal("缺少R76已冻结输入目录")
	}
	var fixture r76AppFixture
	if err := json.Unmarshal(r76AppRead(t, filepath.Join(root, "fixture.json")), &fixture); err != nil {
		t.Fatal(err)
	}
	var expected r76AppExpected
	if err := json.Unmarshal(r76AppRead(t, fixture.ExpectedPath), &expected); err != nil {
		t.Fatal(err)
	}
	const policy = "r76-game-nobone-world-input-and-save-r0"
	if fixture.SchemaVersion != 1 || expected.SchemaVersion != 1 || fixture.Policy != policy || expected.Policy != policy || len(expected.NoBonePreview.Profiles) != 2 || len(expected.NoBonePreview.TimeSamples) != 2 || len(expected.SafeHeightCandidates) != 1 || expected.SafeHeightCandidates[0].Ordinal != 41 || expected.SafeHeightCandidates[0].TypeID != "e002" {
		t.Fatal("R76共享schema／真实源／作者候选不符")
	}
	return fixture, expected
}

// 与生产cold安装同用公开Open／Prepare及真实ModelPreparationCredit，不借手制Prepared补资格。
func r76AppOpen(t *testing.T, fixture r76AppFixture, path string, owner *ProcessRuntime) (*editdoc.Document, *sceneimport.Prepared, *modelColdCredit) {
	t.Helper()
	ctx, work := context.Background(), t.TempDir()
	profile, err := sceneimport.ResolveEditorProfile("")
	if err != nil {
		t.Fatal(err)
	}
	rules, err := sceneimport.ReadOpenRulesWithProfile(ctx, path, fixture.GameDir, work, profile)
	if err != nil {
		t.Fatal("真实Open规则前置", err)
	}
	holder := &sceneimport.PolicyHolder{}
	protected := []string{fixture.MapPath}
	for _, archive := range fixture.ClientArchives {
		protected = append(protected, archive.Path)
	}
	doc, err := editdoc.Open(path, editdoc.OpenOptions{WorkDir: work, BrushRules: &rules, Random: owner.random, ProtectedPaths: protected, TerrainPolicy: holder.Terrain, PlacementPolicy: holder.Placement})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = doc.Close() })
	credit, err := owner.newModelColdCredit(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { credit.release(); credit.release() })
	p, err := sceneimport.PrepareWithProfile(ctx, doc, fixture.GameDir, profile, nil, credit)
	if err != nil {
		t.Fatal("真实完整Prepare前置", err)
	}
	if !p.RampReady() || !p.TopologyReady() || p.Rules.ID != rules.ID {
		t.Fatal("真实Topo／规则前置不完整")
	}
	if err = bindPreparedNative(doc, p); err != nil {
		t.Fatal(err)
	}
	if err = doc.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal(err)
	}
	if err = bindPreparedTerrain(doc, p); err != nil {
		t.Fatal(err)
	}
	if err = holder.Publish(p.Manifest); err != nil {
		t.Fatal(err)
	}
	return doc, p, credit
}

func r76AppObject(t *testing.T, p *sceneimport.Prepared, want r76AppProfile) (render.Object, render.ModelAsset) {
	t.Helper()
	var handle editdoc.Handle
	count := 0
	for _, value := range p.Placements {
		if string(value.TypeID[:]) == want.Placement.TypeID {
			handle = value.Handle
			count++
		}
	}
	if count != 1 {
		t.Fatal("真实DOO受控类型分母不同", want.ID, count)
	}
	id := render.ObjectID{Slot: handle.Slot, Generation: handle.Generation}
	for _, object := range p.Scene.Objects {
		if object.ID != id {
			continue
		}
		if object.World != want.Placement.World {
			t.Fatal("真实Scene的WORLD改变", want.ID, object.World)
		}
		for _, asset := range p.Scene.Models {
			if asset.Key == object.Asset && asset.SourceKey == object.ModelSourceKey {
				return object, asset
			}
		}
	}
	t.Fatal("实际Scene对象或模型目录缺失", want.ID)
	return render.Object{}, render.ModelAsset{}
}

// 复制范围沿prepareRenderRecovery的真实镜像COW；保原冷基线，热接纳不覆盖其正文。
func r76AppMirror(p *sceneimport.Prepared) *sceneimport.Prepared {
	v := *p
	v.GroundBytes = bytes.Clone(p.GroundBytes)
	v.Scene.Terrain.Points = append([][7]byte(nil), p.Scene.Terrain.Points...)
	v.UnitItemObjects = append([]render.Object(nil), p.UnitItemObjects...)
	v.Placements = make(map[editdoc.Handle]editdoc.Placement, len(p.Placements))
	for id, value := range p.Placements {
		v.Placements[id] = value
	}
	cliffs, topology := *p.Cliffs, *p.Cliffs.Topology
	cliffs.Topology = &topology
	v.Cliffs = &cliffs
	cliffSource := *p.Scene.Cliffs
	v.Scene.Cliffs = &cliffSource
	blight, blightSource := *p.Blight, *p.Scene.Blight
	v.Blight, v.Scene.Blight = &blight, &blightSource
	return &v
}

func r76AppSeek(t *testing.T, clock *playbackClock, p *sceneimport.Prepared, profiles []r76AppProfile, sample r76AppTime) {
	t.Helper()
	control := PlaybackControl{ExpectedSimulationRevision: clock.revision, Paused: &sample.Paused, GlobalElapsedMS: &sample.GlobalElapsedMS}
	for _, want := range profiles {
		object, _ := r76AppObject(t, p, want)
		control.Objects = append(control.Objects, ObjectPlaybackControl{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sample.Sequence, FrameMS: &sample.FrameMS})
	}
	patch, err := planPlayback(clock, control)
	if err != nil {
		t.Fatal(err)
	}
	if patch.changed {
		applyPlaybackClockPatch(clock, patch, clock.revision+1)
	}
}

func r76AppFrame(t *testing.T, owner *ProcessRuntime, effect *effectDocument, clock *playbackClock, p *sceneimport.Prepared, dnc *dncRuntime, view render.ViewState, now time.Time, profiles []r76AppProfile, want r76AppTime) render.ModelFrameInput {
	t.Helper()
	if err := owner.beginHostRound(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	work, err := dnc.frameWork(p.Scene.Environment)
	if err != nil {
		t.Fatal(err)
	}
	input, _, err := owner.publishEffects(context.Background(), effect, clock, view, now, work)
	if err != nil {
		t.Fatal("真实完整模型发布", err)
	}
	if input.SampleSerial == 0 || input.ModelPublications == nil || input.ScalarResults == nil || input.NodePoses == nil || input.PRE2 == nil || input.Ribbon == nil {
		t.Fatal("真实同帧消费者不完整")
	}
	for _, profile := range profiles {
		object, asset := r76AppObject(t, p, profile)
		model, ok := effect.objects[object.ID]
		if !ok || model.world != war3ModelWorld(profile.Placement.World) {
			t.Fatal("真实FX实例的WORLD不符", profile.ID)
		}
		id := input.RibbonObjectInstances[object.ID]
		if id == 0 || id != input.PRE2ObjectInstances[object.ID] {
			t.Fatal("主模型的PRE2／RIBB实例分裂", profile.ID)
		}
		publication, err := input.ModelPublications.ResolveModelPublication(object.ID, asset.Key)
		if err != nil || publication.Info().Key.ModelInstanceID != id || publication.Info().SampleSerial != input.SampleSerial {
			t.Fatal("真实共同publication身份不符", profile.ID, err)
		}
		time, err := input.Times.ResolveClassicTime(object.ID, asset.Key)
		if err != nil || time.Sequence != want.Sequence || time.FrameMS != want.FrameMS || time.GlobalElapsedMS != want.GlobalElapsedMS {
			t.Fatal("实际播放时间不符", profile.ID, time, err)
		}
		scalar, err := input.ScalarResults.ResolveClassicScalarResult(object.ID, asset.Key, asset.SourceKey)
		if err != nil {
			t.Fatal(err)
		}
		pose, err := input.NodePoses.ResolveNodePoseResult(object.ID, asset.Key, asset.SourceKey)
		if err != nil || pose == nil || pose != publication.NodePose() {
			t.Fatal("实际共同NodePose不符", profile.ID, err)
		}
		for _, node := range []uint32{1, 2} {
			matrix, err := pose.NodeWorld(node)
			position := profile.Placement.Position
			if err != nil || matrix[9] != position[0]+want.HelperTranslation[0] || matrix[10] != position[1]+want.HelperTranslation[1] || matrix[11] != position[2]+want.HelperTranslation[2] {
				t.Fatal("真实HELP没有驱动其FX节点", profile.ID, want.ID, node, matrix, err)
			}
		}
		sampleInput := publication.ClassicInput(object.Appearance.Opacity)
		sampleInput.Scalar, sampleInput.NodePose = scalar, pose
		sample, err := asset.Definition.NewSampler().Sample(sampleInput)
		if err != nil || len(sample.Geosets) != 2 || len(sample.Layers) != 2 || len(sample.TextureMatrices) != 1 {
			t.Fatal("共同帧不能采样真实GEOS／材质", profile.ID, err)
		}
		position := profile.Placement.Position
		world := mdx.ClassicMatrix48{1, 0, 0, 0, 1, 0, 0, 0, 1, position[0], position[1], position[2]}
		for i, geo := range sample.Geosets {
			if geo.SkinMode != profile.SkinMode || geo.GroupCount != 1 || sample.Groups[geo.FirstGroup] != world || geo.RawAlpha != want.GeosetAlpha[i] || byte(geo.PackedBGRA>>24) != want.GeosetAlphaByte[i] || !geo.Visible {
				t.Fatal("真实几何跟错HELP或GEOA未消费", profile.ID, want.ID, geo)
			}
		}
		for i, layer := range sample.Layers {
			if layer.RawAlpha != want.LayerAlpha[i] || layer.Visibility != want.LayerVisibility[i] {
				t.Fatal("真实KMTA未消费", profile.ID, want.ID, layer)
			}
		}
		texture := mdx.ClassicMatrix48{1, 0, 0, 0, 1, 0, 0, 0, 1, want.TextureTranslation[0], want.TextureTranslation[1], want.TextureTranslation[2]}
		if sample.TextureMatrices[0].Matrix != texture {
			t.Fatal("真实TXAN未消费", profile.ID, want.ID, sample.TextureMatrices)
		}
	}
	return input
}

func TestR76NoBoneWorldAuthorRecoveryAndSave(t *testing.T) {
	startedAt := time.Now()
	stageAt := startedAt
	t.Logf("R76阶段：开始真实全图准备")
	fixture, expected := r76AppInput(t)
	mapBytes := r76AppRead(t, fixture.MapPath)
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
	cliffCheckpoint, _, err := prepareColdCliffState(base)
	if err != nil {
		t.Fatal(err)
	}
	if err = credit.keep(base); err != nil {
		t.Fatal("真实冷安装收据", err)
	}
	credit.release()
	if len(owner.sceneCold[credit]) == 0 {
		t.Fatal("安装返回丢失scene冷叶")
	}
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
	camera := expected.NoBonePreview.Camera
	camera.Revision = 1
	view, err := camera.View(1280, 780)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("R76阶段：首轮Prepare／安装完成，阶段耗时=%s，累计=%s", time.Since(stageAt), time.Since(startedAt))
	stageAt = time.Now()
	now := time.Unix(100, 0)
	var input render.ModelFrameInput
	for _, point := range expected.NoBonePreview.TimeSamples {
		r76AppSeek(t, clock, live, expected.NoBonePreview.Profiles, point)
		input = r76AppFrame(t, owner, effect, clock, live, dnc, view, now, expected.NoBonePreview.Profiles, point)
		now = now.Add(time.Second)
	}
	t.Logf("R76阶段：两时点真实发布完成，阶段耗时=%s，累计=%s", time.Since(stageAt), time.Since(startedAt))
	stageAt = time.Now()
	last := expected.NoBonePreview.TimeSamples[1]
	// 真实对象仍在原冷基线；以实际已接纳播放头构造公开CPU CP，不冒GPU导出或呈现。
	base.Scene.ModelState = render.ModelState{DocID: input.DocID, SimulationRevision: input.SimulationRevision}
	model, err := render.NewModelRecoveryState(base.Scene)
	if err != nil {
		t.Fatal(err)
	}
	anchors := clock.clone()
	surface, err := newTerrainSurface(live)
	if err != nil {
		t.Fatal(err)
	}
	tail := []renderTailEntry{}
	apply := func(change editdoc.ChangeSet) {
		t.Helper()
		delta, err := bridgeDelta(change, live, live.Scene.Revision)
		if err != nil {
			t.Fatal(err)
		}
		plan, err := planTerrainDelta(surface, live, delta)
		if err != nil {
			t.Fatal(err)
		}
		if err = owner.maintainEffects(ctx, effect, delta); err != nil {
			t.Fatal(err)
		}
		if err = clock.apply(delta); err != nil {
			t.Fatal(err)
		}
		publishUnitItemMirror(live, delta)
		if err = publishWaterMirror(live, clock, change.Terrain); err != nil {
			t.Fatal(err)
		}
		publishTerrainMirror(live, plan, change.Terrain.AfterSurface())
		live.Scene.Blight.State, live.Blight.State = change.Terrain.AfterBlight(), change.Terrain.AfterBlight()
		updatePreparedMirror(live, change)
		for _, point := range change.Points {
			live.Scene.Terrain.Points[point.Y*live.Terrain.Width+point.X] = point.After
		}
		live.Scene.Revision = change.Revision
		beforeOrder, afterOrder := change.Terrain.Info().BeforeOrder, change.Terrain.Info().AfterOrder
		binding, err := render.BindTerrainPlan(change.Terrain, beforeOrder, afterOrder)
		if err != nil {
			t.Fatal(err)
		}
		copy := change
		tail = append(tail, renderTailEntry{delta: &copy, binding: binding, beforeOrder: beforeOrder, afterOrder: afterOrder})
	}
	apply(r11Maintain(t, live, doc, "r76-initial-M", 1))
	candidate := expected.SafeHeightCandidates[0]
	for n, action := range []string{"height", "undo", "redo"} {
		meta := editdoc.Meta{CommandID: "r76-" + action, ExpectedRevision: doc.State().Revision}
		var change editdoc.ChangeSet
		switch action {
		case "height":
			change, err = doc.Apply(meta, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: candidate.Rect, DeltaRaw: candidate.DeltaRaw}}})
		case "undo":
			change, err = doc.Undo(meta)
		case "redo":
			change, err = doc.Redo(meta)
		}
		if err != nil || change.Noop || len(change.Points) != len(candidate.Points) {
			t.Fatal("真实作者／历史未到达四点", action, err)
		}
		for _, point := range change.Points {
			matched := false
			for _, wanted := range candidate.Points {
				if point.X != wanted.X || point.Y != wanted.Y {
					continue
				}
				before, e1 := base64.StdEncoding.DecodeString(wanted.BeforeBase64)
				after, e2 := base64.StdEncoding.DecodeString(wanted.AfterBase64)
				if action == "undo" {
					before, after = after, before
				}
				if e1 != nil || e2 != nil || !bytes.Equal(point.Before[:], before) || !bytes.Equal(point.After[:], after) {
					t.Fatal("真实四点与独立作者净证不同", action)
				}
				matched = true
			}
			if !matched {
				t.Fatal("真实作者改变了未授权点", point.X, point.Y)
			}
		}
		apply(change)
		apply(r11Maintain(t, live, doc, "r76-"+action+"-M", uint64(n+2)))
		for _, profile := range expected.NoBonePreview.Profiles {
			object, _ := r76AppObject(t, live, profile)
			if clock.objects[object.ID] != anchors.objects[object.ID] {
				t.Fatal("局部地形重置原DOO动作锚", action, profile.ID)
			}
		}
		input = r76AppFrame(t, owner, effect, clock, live, dnc, view, now, expected.NoBonePreview.Profiles, last)
		now = now.Add(time.Second)
		if n == 0 {
			// CPU没有暖GPU三CP导出；在原冷三CP的合法三尾窗口恢复，再沿暖实例继续Undo／Redo。
			if len(tail) != 3 || len(tail) > maxRenderTail || doc.State().Revision != 2 {
				t.Fatal("暖恢复测试前置不是完整initial M＋H/M三尾", len(tail), doc.State().Revision)
			}
			warmCredit, err := owner.newModelColdCredit(ctx)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { warmCredit.release(); warmCredit.release() })
			fresh, err := sceneimport.PrepareRecovery(ctx, doc, base, warmCredit)
			if err != nil || !sceneimport.SameResources(base, fresh) {
				t.Fatal("真实暖资源来源改变", err)
			}
			fresh.Scene.ModelRecovery, fresh.Scene.CliffRecovery = model, cliffCheckpoint
			afterOrder := tail[len(tail)-1].afterOrder
			if err = prepareRenderRecovery(base, fresh, base.Scene.Revision, shadow, tail, afterOrder); err != nil {
				comparison, comparisonErr := terrainRecoveryWorkspace(base, fresh, len(tail))
				tailWork, tailErr := terrainRecoveryTailWorkspace(base, tail)
				rootOwned, rootErr := editdoc.TerrainRootsOwnedBytes([]editdoc.TerrainBudgetRoot{terrainPreparedRoot(base)})
				var retained uint64
				for _, entry := range tail {
					retained += entry.delta.Terrain.Info().RetainedBytes
				}
				t.Fatalf("合法暖窗口恢复失败：tail=%d/%d rev=%d order=%d root=%d retained=%d comparison=%d tailWork=%d limit=%d quoteErr=%v/%v/%v：%v", len(tail), maxRenderTail, doc.State().Revision, afterOrder, rootOwned, retained, comparison, tailWork, cliff.InstanceBudgetBytes, comparisonErr, tailErr, rootErr, err)
			}
			warmClock, err := prepareModelRecovery(clock, model, fresh, base.Scene.Revision)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(warmClock.objects, clock.objects) || warmClock.timelineUS != clock.timelineUS || warmClock.revision != clock.revision || warmClock.globalMS() != clock.globalMS() || warmClock.paused != clock.paused || len(fresh.Scene.PendingShadowChanges) != len(tail) {
				t.Fatal("暖恢复改变真实动作／时钟或漏完整尾")
			}
			if err = warmCredit.keep(fresh); err != nil {
				t.Fatal("暖目录真实安装收据", err)
			}
			warmCredit.release()
			keys := map[render.ObjectID]mdx.PRE2ModelKey{}
			for _, profile := range expected.NoBonePreview.Profiles {
				object, _ := r76AppObject(t, live, profile)
				keys[object.ID] = effect.objects[object.ID].key
			}
			warmEffect, err := owner.installEffects(ctx, fresh, effect, nil)
			if err != nil {
				t.Fatal("暖模型真实FX目录恢复", err)
			}
			for _, profile := range expected.NoBonePreview.Profiles {
				object, _ := r76AppObject(t, fresh, profile)
				if warmEffect.objects[object.ID].key != keys[object.ID] {
					t.Fatal("暖恢复重建了实际FX身份", profile.ID)
				}
			}
			dnc, err = dnc.cloneFor(fresh)
			if err != nil {
				t.Fatal(err)
			}
			effect, clock, live = warmEffect, warmClock, fresh
			credit.release()
			r76AppFrame(t, owner, effect, clock, live, dnc, view, now, expected.NoBonePreview.Profiles, last)
			now = now.Add(time.Second)
			if len(owner.sceneCold[warmCredit]) == 0 {
				t.Fatal("暖scene冷叶未保活")
			}
		}
	}
	if doc.State().Revision != 4 {
		t.Fatal("真实height／Undo／Redo作者代不同")
	}
	t.Logf("R76阶段：三尾暖恢复及Undo／Redo历史完成，阶段耗时=%s，累计=%s", time.Since(stageAt), time.Since(startedAt))
	stageAt = time.Now()
	protected := []string{doo.FileName, "war3mapUnits.doo", `Doodads\Doodads.slk`, expected.NoBonePreview.TextureMember}
	for _, profile := range expected.NoBonePreview.Profiles {
		protected = append(protected, profile.ModelPath)
	}
	originalMembers := map[string][]byte{}
	for _, name := range protected {
		raw, err := doc.ReadOriginalMember(strings.ReplaceAll(name, "/", `\`))
		if err != nil {
			t.Fatal(err)
		}
		originalMembers[name] = raw
	}
	saved := filepath.Join(t.TempDir(), "r76-save.w3x")
	receipt, err := doc.SaveAs(saved)
	if err != nil || !reflect.DeepEqual(receipt.WrittenMembers, expected.Save.LogicalWritten) {
		t.Fatal("唯一Save实际写集不同", receipt.WrittenMembers, err)
	}
	archive, err := mpq.Open(saved)
	if err != nil {
		t.Fatal(err)
	}
	for name, before := range originalMembers {
		after, err := archive.Read(strings.ReplaceAll(name, "/", `\`))
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("Save改变只读DOO／原资源成员", name, err)
		}
	}
	_ = archive.Close()
	if !bytes.Equal(r76AppRead(t, fixture.MapPath), mapBytes) {
		t.Fatal("作者／暖恢复／Save改写原派生输入")
	}
	t.Logf("R76阶段：Save及原成员核验完成，阶段耗时=%s，累计=%s", time.Since(stageAt), time.Since(startedAt))
	stageAt = time.Now()
	// 新Doc与新Process重新读保存源；CPU冷建不冒同EXE新PID的真实产品验收。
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
	if cold.Scene.DocID == base.Scene.DocID || coldClock.revision != 1 || coldClock.paused {
		t.Fatal("新Doc冷建借了暖时钟")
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
	initial := r11Maintain(t, cold, coldDoc, "r76-cold-M", 1)
	delta, err := bridgeDelta(initial, cold, cold.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if err = coldOwner.maintainEffects(ctx, coldEffect, delta); err != nil {
		t.Fatal(err)
	}
	coldSurface, err := newTerrainSurface(cold)
	if err != nil {
		t.Fatal(err)
	}
	r75PublishCPU(t, cold, coldSurface, coldClock, initial)
	coldDNC, err := newDNCRuntime(cold)
	if err != nil {
		t.Fatal(err)
	}
	r76AppSeek(t, coldClock, cold, expected.NoBonePreview.Profiles, last)
	r76AppFrame(t, coldOwner, coldEffect, coldClock, cold, coldDNC, view, time.Unix(1000, 0), expected.NoBonePreview.Profiles, last)
	if doc.State().SourcePath == coldDoc.State().SourcePath {
		t.Fatal("冷建没有重新打开SaveAs来源")
	}
	for _, profile := range expected.NoBonePreview.Profiles {
		_, before := r76AppObject(t, base, profile)
		_, after := r76AppObject(t, cold, profile)
		// map逻辑来源包含SourcePath／BaseSHA；两路FX纹理来源也进入AssetKey，跨SaveAs应异。
		if before.Key == after.Key || after.Key == (render.AssetKey{}) || before.SourceKey == after.SourceKey || after.SourceKey == (render.LogicalSourceKey{}) || before.RuntimeSourceKey == after.RuntimeSourceKey || after.RuntimeSourceKey == (render.LogicalSourceKey{}) {
			t.Fatal("冷建未按新地图来源生成模型逻辑身份", profile.ID)
		}
		if before.Definition.Info() != after.Definition.Info() || before.NodePose.Info() != after.NodePose.Info() || before.PRE2.Info() != after.PRE2.Info() || before.Ribbon.Info() != after.Ribbon.Info() || !reflect.DeepEqual(before.Definition.ExportGeometry(), after.Definition.ExportGeometry()) {
			t.Fatal("冷建改变原编译定义／几何正文", profile.ID)
		}
		if len(before.Textures) != len(after.Textures) || len(before.PRE2Textures) != len(after.PRE2Textures) || len(before.RibbonTextures) != len(after.RibbonTextures) {
			t.Fatal("冷建改变三路纹理绑定数量", profile.ID)
		}
		beforeBindings := append([]render.ModelTextureBinding(nil), before.Textures...)
		afterBindings := append([]render.ModelTextureBinding(nil), after.Textures...)
		for n, binding := range before.PRE2Textures {
			other := after.PRE2Textures[n]
			if binding.SourceOrdinal != other.SourceOrdinal {
				t.Fatal("冷建改变PRE2原emitter序", profile.ID)
			}
			beforeBindings = append(beforeBindings, binding.Binding)
			afterBindings = append(afterBindings, other.Binding)
		}
		for n, binding := range before.RibbonTextures {
			other := after.RibbonTextures[n]
			if binding.SourceOrdinal != other.SourceOrdinal || binding.LayerOrdinal != other.LayerOrdinal || binding.ReplaceableID != other.ReplaceableID {
				t.Fatal("冷建改变RIBB原层声明", profile.ID)
			}
			beforeBindings = append(beforeBindings, binding.Binding)
			afterBindings = append(afterBindings, other.Binding)
		}
		for n, binding := range beforeBindings {
			other := afterBindings[n]
			if binding.SourceKey == (render.LogicalSourceKey{}) || other.SourceKey == (render.LogicalSourceKey{}) || binding.SourceKey == other.SourceKey {
				t.Fatal("冷建纹理未使用新地图逻辑来源", profile.ID, n)
			}
			binding.SourceKey, other.SourceKey = render.LogicalSourceKey{}, render.LogicalSourceKey{}
			if binding != other {
				t.Fatal("冷建改变三路纹理内容／采样声明", profile.ID, n)
			}
		}
	}
	rawTerrain, err := coldDoc.ReadOriginalMember("war3map.w3e")
	if err != nil {
		t.Fatal(err)
	}
	terrain, err := w3e.Parse(rawTerrain)
	if err != nil {
		t.Fatal(err)
	}
	for _, wanted := range candidate.Points {
		after, err := base64.StdEncoding.DecodeString(wanted.AfterBase64)
		at := (wanted.Y*int(terrain.Width) + wanted.X) * 7
		if err != nil || !bytes.Equal(terrain.Points[at:at+7], after) {
			t.Fatal("保存源冷建未保留独立四点终态", err)
		}
	}
	t.Logf("R76阶段：冷建新帧及终态核验完成，阶段耗时=%s，累计=%s", time.Since(stageAt), time.Since(startedAt))
}

package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r42HostRing struct {
	Visible                                           bool
	Head, Tail, IndexCount, VertexCount, RuntimeFlags uint32
}
type r42HostStepGold struct {
	TickMS       uint32
	FrameMS      int32
	WorldX       float32
	ExpectedGame r42HostRing
}
type r42HostConsumer struct {
	ID, SourceBase64                string
	Bytes, Format                   int
	HasGeometry, HasPRE2, HasRibbon bool
	Time                            struct {
		Sequence, FrameMS int32
		GlobalElapsedMS   uint32
	}
	Steps []r42HostStepGold
}

func r42HostSource(t *testing.T, id string) ([]byte, r42HostConsumer) {
	t.Helper()
	filename := filepath.Join("..", "..", "tmp", "r42-game-ribb-visibility-20261029", "a", "cpu-expected-r0.json")
	before, err := os.Stat(filename)
	if err != nil || before.Size() != 621992 || before.ModTime().UnixNano() != 1793252837434876400 {
		t.Fatal("R42宿主独立源metadata不同", err)
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var gold struct {
		SchemaVersion int
		Policy        string
		ConsumerCases []r42HostConsumer
	}
	if err = json.Unmarshal(raw, &gold); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(filename)
	if err != nil || after.Size() != before.Size() || after.ModTime() != before.ModTime() || gold.SchemaVersion != 1 || gold.Policy != "r42-game-ribb-visibility-independent-r0" || len(gold.ConsumerCases) != 14 {
		t.Fatal("R42宿主独立源漂移或schema不同", err)
	}
	var body []byte
	var entry r42HostConsumer
	found := 0
	for _, item := range gold.ConsumerCases {
		if item.ID != id {
			continue
		}
		body, err = base64.StdEncoding.Strict().DecodeString(item.SourceBase64)
		if err != nil || len(body) != item.Bytes || item.Format != 1 || !item.HasRibbon || item.Time.Sequence != 0 || item.Time.FrameMS != 1 || len(item.Steps) < 3 {
			t.Fatal("R42宿主合法源/时间/三pose不同", id, err)
		}
		entry, found = item, found+1
	}
	if found != 1 || !bytes.HasPrefix(body, []byte("MDLX")) {
		t.Fatal("R42宿主源不唯一或非MDX", id)
	}
	return body, entry
}

// 沿完整R36母本；反斜纹理名经MPQ及Document公开层回读，不以Upsert成功代替接纳。
func r42HostPrepared(t *testing.T, owner *ProcessRuntime, id string, derived bool) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	body, spec := r42HostSource(t, id)
	base, previous := r36HostPrepared(t, true, !derived)
	original, err := os.ReadFile(previous.State().SourcePath)
	if err != nil {
		t.Fatal(err)
	}
	pixel, err := previous.ReadOriginalMember("native.tga")
	if err != nil {
		t.Fatal(err)
	}
	model, err := mdx.ParseSource(body)
	if err != nil || len(model.RibbonEmitters) != 1 || (len(model.ParticleEmitters2) != 0) != spec.HasPRE2 || (len(model.Geosets) != 0) != spec.HasGeometry {
		t.Fatal("R42输入不是冻结实际四消费者形态", id, err)
	}
	filename := filepath.Join(t.TempDir(), "r42-ribb-host.w3x")
	if err = os.WriteFile(filename, original, 0600); err != nil {
		t.Fatal(err)
	}
	member := "ordinary0.mdx"
	if derived {
		member = "shore\\good\\good0.mdl"
	}
	members := r41HostMemberExpectations(t, member, body, pixel, model)
	if derived {
		// 沿R15真实Prepare的完整CLIF行补齐调度资源，不手造Topology或材质Universe。
		members[`terrainart\clifftypes.slk`] = []byte("ID;PWXL;N;E\nC;X1;Y1;K\"ID\"\nC;X2;K\"cliffModelDir\"\nC;X3;K\"rampModelDir\"\nC;X4;K\"groundTile\"\nC;X5;K\"upperTile\"\nC;X6;K\"texDir\"\nC;X7;K\"texFile\"\nC;X1;Y2;K\"CLIF\"\nC;X2;K\"Cliffs\"\nC;X3;K\"CliffTrans\"\nC;X4;K\"Ldrt\"\nC;X5;K\"Ldrt\"\nC;X6;K\"replacement\"\nC;X7;K\"cliff\"\n")
	}
	archive, err := mpq.OpenRW(filename)
	if err != nil {
		t.Fatal(err)
	}
	for name, expected := range members {
		if err = archive.Upsert(name, expected); err != nil {
			_ = archive.Close()
			t.Fatal(err)
		}
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	r41HostArchiveMembers(t, filename, id, members)
	if err = previous.Close(); err != nil {
		t.Fatal(err)
	}
	prepared, document := r40HostOpen(t, filename, base, "r42-ribb-host", owner.random)
	r41HostDocumentMembers(t, document, id, members)
	if derived {
		var fact sceneimport.TopologyPreparationFact
		if prepared.Cliffs != nil {
			fact = prepared.Cliffs.TopologyPreparation
		}
		if !prepared.TopologyReady() || !prepared.RampReady() || prepared.Scene.NativePoints == nil {
			t.Fatalf("R42派生调度缺完整Topology/Ramp/Native前提：id=%s fact=%+v", id, fact)
		}
		runtime, err := document.TerrainRuntime(prepared.Scene.DocID, prepared.Scene.Revision)
		if err != nil || runtime.Surface == nil || !runtime.Surface.Scheduled() || runtime.Surface != prepared.Cliffs.State || runtime.Catalog != prepared.Cliffs.Topology.Catalog || runtime.NativePoints != prepared.Scene.NativePoints || runtime.Materials != prepared.Ramp.Universe || runtime.Blight != prepared.Scene.Blight.State {
			t.Fatalf("R42派生调度未接纳同根完整Terrain/Schedule/Materials：id=%s fact=%+v runtime=%+v err=%v", id, fact, runtime, err)
		}
		if prepared.Shore == nil || !prepared.Shore.Complete() || !prepared.Shore.UsesGameStand() {
			t.Fatal("R42缺真实完整Game岸浪目录")
		}
		for _, family := range prepared.Shore.Families {
			if family.DeclaredCount != 1 || len(family.Slots) != 1 || family.Slots[0].State != sceneimport.ShoreSlotReady || family.Slots[0].Asset.Ribbon == nil || family.Slots[0].Asset.RibbonVisibilityDomain != mdx.RIBBVisibilityGame {
				t.Fatal("R42三族完整槽或独立域未接纳")
			}
		}
	} else {
		r42HostOrdinary(t, prepared, document, id, body, spec)
	}
	return prepared, document
}

func r42HostOrdinary(t *testing.T, p *sceneimport.Prepared, d *editdoc.Document, id string, body []byte, spec r42HostConsumer) render.Object {
	t.Helper()
	raw, err := d.ReadOriginalMember("war3map.doo")
	if err != nil {
		t.Fatal(err)
	}
	disk, err := doo.Parse(raw)
	if err != nil || disk == nil || len(disk.Entries) != 1 || disk.Entries[0].TypeID != ([4]byte{'R', '0', '3', '6'}) || disk.Entries[0].Life != 255 {
		t.Fatal("R42普通DOO真实前提不同", id, err)
	}
	authors := d.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
	profile, found := p.FindProfile([4]byte{'R', '0', '3', '6'}, 0)
	if !found || !profile.Ready || !profile.Editable || profile.Error != "" || profile.ConsumerReason != "" || len(authors) != 1 || len(p.Placements) != 1 || len(p.Scene.Objects) != 1 {
		t.Fatalf("R42普通资源未接纳 id=%s Profile=%+v authors=%+v Objects=%+v", id, profile, authors, p.Scene.Objects)
	}
	selected, err := d.ReadOriginalMember(profile.Path)
	if err != nil || !bytes.Equal(selected, body) {
		t.Fatal("R42普通选源不等独立body", id, profile.Path, err)
	}
	object := p.Scene.Objects[0]
	if object.ID.Slot != authors[0].Handle.Slot || object.ID.Generation != authors[0].Handle.Generation || object.Asset != profile.Asset || object.ModelSourceKey != profile.ModelSourceKey {
		t.Fatal("R42权威作者/Scene/profile完整绑定不同", id)
	}
	matched := 0
	for _, asset := range p.Scene.Models {
		if asset.Key != object.Asset || asset.SourceKey != object.ModelSourceKey {
			continue
		}
		matched++
		wantPRE2 := mdx.PRE2VisibilityLegacy
		if spec.HasPRE2 {
			wantPRE2 = mdx.PRE2VisibilityGame
		}
		if asset.Ribbon == nil || (asset.Definition != nil) != spec.HasGeometry || (asset.PRE2 != nil) != spec.HasPRE2 || asset.NodeDomain != mdx.ClassicNodeGameArithmetic || asset.VisibilityDomain != wantPRE2 || asset.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || asset.RuntimeSourceKey == (render.LogicalSourceKey{}) {
			t.Fatal("R42普通实际消费者/独立域/来源不同", id)
		}
	}
	if matched != 1 {
		t.Fatal("R42普通Asset/Source未唯一匹配", id, matched)
	}
	return object
}

func r42HostRibbon(t *testing.T, input render.ModelFrameInput, instance uint64) (mdx.RibbonModelSnapshot, mdx.RibbonEmitterSnapshot) {
	t.Helper()
	if input.Ribbon == nil {
		t.Fatal("R42真实帧缺Ribbon冻结正文")
	}
	for n := 0; n < input.Ribbon.ModelCount(); n++ {
		model, err := input.Ribbon.Model(n)
		if err != nil {
			t.Fatal(err)
		}
		if model.Key.ModelInstanceID != instance {
			continue
		}
		if model.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || model.NodeDomain != mdx.ClassicNodeGameArithmetic || model.EmitterCount != 1 {
			t.Fatal("R42真实冻结模型独立域/目录不同")
		}
		emitter, err := input.Ribbon.Emitter(int(model.EmitterFirst))
		if err != nil {
			t.Fatal(err)
		}
		return model, emitter
	}
	t.Fatal("R42真实模型未进入冻结目录", instance)
	return mdx.RibbonModelSnapshot{}, mdx.RibbonEmitterSnapshot{}
}

func r42HostMaintain(t *testing.T, p *sceneimport.Prepared, d *editdoc.Document, owner *ProcessRuntime, fx *effectDocument, clock *playbackClock, cycle uint64, visible bool) {
	t.Helper()
	runtime, err := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if err != nil {
		t.Fatal(err)
	}
	request := r11Request(runtime.Surface, cycle, 1)
	if !visible {
		request.Camera.Planes[0][3] = 16384
	}
	input, err := scheduleWorkerInput(runtime, request)
	if err != nil {
		t.Fatal("R42合法scheduled前提未接纳", err)
	}
	change, err := d.PlanMaintenance(editdoc.Meta{CommandID: "r42-schedule-" + time.Duration(cycle).String(), ExpectedRevision: runtime.Revision, TerrainOrder: input.AfterOrder}, input)
	if err != nil {
		t.Fatal("R42真实调度维护失败", err)
	}
	// 沿R21完整CPU接纳顺序：桥与候选仍读旧根，成功后再发布Plan.NativeAfter。
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	delta, err := bridgeDelta(change, p, p.Scene.Revision)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := planTerrainDelta(surface, p, delta)
	if err != nil {
		t.Fatal(err)
	}
	if fx != nil {
		if err = owner.maintainEffects(context.Background(), fx, delta); err != nil {
			t.Fatal(err)
		}
		if err = clock.apply(delta); err != nil {
			t.Fatal(err)
		}
	}
	if err = publishWaterMirror(p, clock, change.Terrain); err != nil {
		t.Fatal(err)
	}
	publishTerrainMirror(p, plan, change.Terrain.AfterSurface())
	p.Scene.Blight.State = change.Terrain.AfterBlight()
	p.Blight.State = p.Scene.Blight.State
	updatePreparedMirror(p, change)
	p.Scene.Revision = change.Revision
	accepted, err := d.TerrainRuntime(p.Scene.DocID, p.Scene.Revision)
	if err != nil || accepted.NativePoints == nil || accepted.NativePoints != p.Scene.NativePoints || accepted.NativePoints != change.Terrain.NativeAfter() || accepted.Surface == nil || accepted.Surface != p.Cliffs.State || accepted.Surface != p.Scene.Cliffs.State || accepted.Blight == nil || accepted.Blight != p.Scene.Blight.State || accepted.Blight != p.Blight.State || accepted.Schedule.Order != input.AfterOrder || accepted.Surface.ScheduleInfo().Order != input.AfterOrder {
		t.Fatal("R42完整CPU接纳未发布同Doc的Native/Surface/Blight/Order", accepted, err)
	}
}

func TestR42HostGameRIBBVisibilityLifecycle(t *testing.T) {
	t.Run("ordinary_derived_pref_and_author_history", func(t *testing.T) {
		for _, id := range []string{"plain_hermite", "plain_single", "plain_default", "mixed_hermite", "mixed_single", "mixed_default", "geos_hermite", "geos_single", "geos_default", "geos_mixed_hermite", "geos_mixed_single", "geos_mixed_default"} {
			owner, tick := r36HostOwner(t)
			formal, document := r42HostPrepared(t, owner, id, false)
			p := r33RuntimePrepared(formal)
			fx, err := owner.installEffects(context.Background(), p, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			clock := r33AppClock(t, p)
			object := p.Scene.Objects[0]
			_, spec := r42HostSource(t, id)
			speed, paused, sequence, frame := 0.001, false, spec.Time.Sequence, spec.Time.FrameMS
			if !r36HostControl(t, clock, PlaybackControl{Speed: &speed, Paused: &paused, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}}) {
				t.Fatal("R42正式控制未实际改变")
			}
			apply := func(change editdoc.ChangeSet) {
				t.Helper()
				delta, err := bridgeDelta(change, p, p.Scene.Revision)
				if err != nil {
					t.Fatal(err)
				}
				if err = owner.maintainEffects(context.Background(), fx, delta); err != nil {
					t.Fatal(err)
				}
				if err = clock.apply(delta); err != nil {
					t.Fatal(err)
				}
				updatePreparedMirror(p, change)
				p.Scene.Revision = change.Revision
			}
			for n, step := range spec.Steps {
				if n > 0 {
					change, err := document.Apply(editdoc.Meta{CommandID: "r42-pose-" + time.Duration(step.TickMS).String(), ExpectedRevision: document.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Position: [3]float32{step.WorldX, 0, 0}, Scale: [3]float32{1, 1, 1}}}})
					if err != nil {
						t.Fatal(err)
					}
					apply(change)
				}
				input := r41HostStep(t, owner, tick, fx, clock, int64(step.TickMS))
				model := fx.objects[object.ID]
				_, emitter := r42HostRibbon(t, input, model.key.ModelInstanceID)
				gold := step.ExpectedGame
				if emitter.Head != gold.Head || emitter.Tail != gold.Tail || emitter.IndexCount != gold.IndexCount || emitter.VertexCount != gold.VertexCount || emitter.RuntimeFlags != gold.RuntimeFlags || (emitter.RuntimeFlags&1 != 0) != gold.Visible || model.publication == nil || model.publication.Info().RibbonVisibilityDomain != mdx.RIBBVisibilityGame || model.publication.Info().VisualFrameMS != step.FrameMS {
					t.Fatal("R42宿主三真实pose未消费独立环期望", id, n, emitter, gold)
				}
				asset := fx.assets[model.asset]
				if asset.Definition == nil && len(fx.scalarObjects) != 0 {
					t.Fatal("pure RIBB被制造GEOS ScalarState")
				}
				stamp := input.Ribbon.Info().RibbonFrameStamp
				plan, _, _, err := owner.planRibbonFrame(fx, clock, stamp, true)
				if err != nil {
					t.Fatal(err)
				}
				visibility, err := asset.Ribbon.QuoteVisibilityWork(asset.RibbonVisibilityDomain)
				if err != nil {
					t.Fatal(err)
				}
				wantVisibility := uint64(272)
				if id[len(id)-7:] == "default" {
					wantVisibility = 256
				} else if id[len(id)-6:] == "single" {
					wantVisibility = 264
				}
				scalarWork, err := asset.Ribbon.QuoteScalarWork(asset.RibbonScalarDomain)
				if err != nil || scalarWork != 512 {
					t.Fatal("R42无三scalar轨的R43增量报价应为512", id, scalarWork, err)
				}
				textureSlotWork, err := asset.Ribbon.QuoteTextureSlotWork(asset.RibbonTextureSlotDomain)
				if err != nil || textureSlotWork != 256 {
					t.Fatal("R42无KRTX轨的R44增量报价应为256", id, textureSlotWork, err)
				}
				want := plan.quote[model.key.ModelInstanceID].WorkStepsUpper + wantVisibility + 512 + 256
				if asset.PRE2 != nil {
					q, err := asset.PRE2.QuoteVisibilityWork(asset.VisibilityDomain)
					if err != nil {
						t.Fatal(err)
					}
					want += q
				}
				if visibility != wantVisibility || plan.work != want {
					t.Fatal("R42 KRVS及R43三scalar未沿原wallet按每pose恰好扣一次", id, plan.work, want, visibility, scalarWork)
				}
			}
			if id == "geos_mixed_single" {
				oldAsset, oldSource := object.Asset, object.ModelSourceKey
				change, err := document.Undo(editdoc.Meta{CommandID: "r42-author-undo", ExpectedRevision: document.State().Revision})
				if err != nil {
					t.Fatal(err)
				}
				apply(change)
				r41HostStep(t, owner, tick, fx, clock, 500)
				change, err = document.Redo(editdoc.Meta{CommandID: "r42-author-redo", ExpectedRevision: document.State().Revision})
				if err != nil {
					t.Fatal(err)
				}
				apply(change)
				r41HostStep(t, owner, tick, fx, clock, 500)
				if p.Scene.Objects[0].Asset != oldAsset || p.Scene.Objects[0].ModelSourceKey != oldSource {
					t.Fatal("R42作者UndoRedo改变完整资源")
				}
			}
		}

		// 真实Rect内/frustum外生成010；构造及RNG先发生，render资格不提前绑定域。
		owner, tick := r36HostOwner(t)
		formal, document := r42HostPrepared(t, owner, "geos_mixed_hermite", true)
		r42HostMaintain(t, formal, document, owner, nil, nil, 1, false)
		fx, err := owner.installEffects(context.Background(), formal, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		clock := r33AppClock(t, formal)
		cold := r41HostStep(t, owner, tick, fx, clock, 0)
		keys := map[uint64]mdx.PRE2ModelKey{}
		for _, items := range fx.chunks {
			for _, m := range items {
				if m.ribbon != nil {
					if m.publication == nil || m.publication.Info().PosePublished {
						t.Fatal("010冷项已被提前pose")
					}
					keys[m.key.ModelInstanceID] = m.key
				}
			}
		}
		if len(keys) == 0 || len(cold.DerivedModels) != 0 || cold.Ribbon != nil || cold.PRE2 == nil || cold.PRE2.EmitterCount() != 0 {
			t.Fatal("010未pose混合体未同时省两窄正文", len(keys), cold.DerivedModels)
		}
		info := cold.PRE2.Info()
		stamp := mdx.PRE2ClockStamp{DocID: info.DocID, Revision: info.Revision, TerrainOrder: info.TerrainOrder, SimulationRevision: info.SimulationRevision, SampleSerial: info.SampleSerial, StepSerial: info.StepSerial, PosePublishSerial: info.PosePublishSerial, CameraRevision: info.CameraRevision}
		full, err := owner.system.Snapshot(mdx.PRE2SnapshotInput{Stamp: stamp})
		if err != nil || full.EmitterCount() != len(keys) || full.Info().Digest == info.Digest {
			t.Fatal("默认完整PRE2快照被过滤或两正文共用digest", err)
		}
		random := r8AppPeek(t, owner.random)
		r42HostMaintain(t, formal, document, owner, fx, clock, 2, true)
		visible := r41HostStep(t, owner, tick, fx, clock, 1)
		if len(visible.DerivedModels) != len(keys) || visible.PRE2 == nil || visible.PRE2.EmitterCount() != len(keys) || visible.Ribbon == nil || visible.Ribbon.ModelCount() != len(keys) || r8AppPeek(t, owner.random) != random {
			t.Fatal("010→111改ID/构造RNG或混合目录不完整")
		}
		for _, items := range fx.chunks {
			for _, m := range items {
				if m.ribbon != nil {
					if keys[m.key.ModelInstanceID] != m.key || !m.publication.Info().PosePublished || m.publication.Info().RibbonVisibilityDomain != mdx.RIBBVisibilityGame || m.publication.Info().VisualFrameMS != 1 {
						t.Fatal("原未发布实例首次真实F0未接纳同ID/Frame1/新域")
					}
					r42HostRibbon(t, visible, m.key.ModelInstanceID)
				}
			}
		}
		r42HostMaintain(t, formal, document, owner, fx, clock, 3, false)
		hidden := r41HostStep(t, owner, tick, fx, clock, 1)
		if len(hidden.DerivedModels) != 0 || hidden.Ribbon == nil || hidden.Ribbon.ModelCount() != len(keys) || hidden.PRE2 == nil || hidden.PRE2.EmitterCount() != len(keys) {
			t.Fatal("已发布非提交旧尾/零Live目录被冷过滤")
		}
	})
	t.Run("candidate_abort_warm_and_new_doc_cold", func(t *testing.T) {
		owner, tick := r36HostOwner(t)
		formal, document := r42HostPrepared(t, owner, "geos_mixed_single", false)
		p := r33RuntimePrepared(formal)
		fx, err := owner.installEffects(context.Background(), p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		clock := r33AppClock(t, p)
		object := p.Scene.Objects[0]
		speed, paused, sequence, frame := 0.001, false, int32(0), int32(1)
		if !r36HostControl(t, clock, PlaybackControl{Speed: &speed, Paused: &paused, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}}) {
			t.Fatal("R42暖尾前的真实播放控制未改变")
		}
		r41HostStep(t, owner, tick, fx, clock, 0)
		r41HostStep(t, owner, tick, fx, clock, 250)
		accepted := r41HostStep(t, owner, tick, fx, clock, 500)
		_, expected := r42HostSource(t, "geos_mixed_single")
		_, tail := r42HostRibbon(t, accepted, fx.objects[object.ID].key.ModelInstanceID)
		if tail.IndexCount != expected.Steps[2].ExpectedGame.IndexCount || tail.Head != expected.Steps[2].ExpectedGame.Head {
			t.Fatal("R42暖恢复前没有独立三pose活尾")
		}
		before, system, pose, random := fx.objects[object.ID], owner.system, owner.poseSerial, r8AppPeek(t, owner.random)
		owner.ownerWorkspace = effectMetadataLimit
		if _, _, err := owner.publishEffects(context.Background(), fx, clock, r13EffectView(t), time.Unix(400, 0)); err == nil || owner.system != system || owner.poseSerial != pose || fx.objects[object.ID].ribbon != before.ribbon || fx.objects[object.ID].publication != before.publication || r8AppPeek(t, owner.random) != random {
			t.Fatal("R42预算失败改变旧候选/域/hint/root")
		}
		owner.ownerWorkspace = 0
		if err := owner.modelFrameResult(context.Background(), fx, accepted, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		retry := r36HostStep(t, owner, tick, fx, clock, 500)
		if owner.poseSerial != pose || retry.Ribbon.Info().ClockDigest != accepted.Ribbon.Info().ClockDigest || fx.objects[object.ID].publication.Info().VisualKey != before.publication.Info().VisualKey || r8AppPeek(t, owner.random) != random {
			t.Fatal("R42 pending重封重新推进KRVS")
		}
		if err := owner.modelFrameResult(context.Background(), fx, retry, nil); err != nil {
			t.Fatal(err)
		}
		kept := fx.objects[object.ID].publication
		fresh, err := sceneimport.PrepareRecovery(context.Background(), document, formal)
		if err != nil {
			t.Fatal(err)
		}
		warm, err := owner.installEffects(context.Background(), r33RuntimePrepared(fresh), fx, nil)
		if err != nil || warm != fx || fx.objects[object.ID].publication != kept || !fx.reframe {
			t.Fatal("R42暖恢复丢已发布执行域/旧尾", err)
		}
		warmInput := r36HostStep(t, owner, tick, fx, clock, 500)
		_, warmTail := r42HostRibbon(t, warmInput, before.key.ModelInstanceID)
		if warmTail.IndexCount != tail.IndexCount || warmTail.Head != tail.Head || warmTail.Tail != tail.Tail {
			t.Fatal("R42暖新Scene丢已发布活尾")
		}
		if owner.poseSerial != pose || r8AppPeek(t, owner.random) != random {
			t.Fatal("R42暖新Scene重采KRVS")
		}
		bad := *fresh
		bad.Scene = fresh.Scene
		bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
		for n := range bad.Scene.Models {
			if bad.Scene.Models[n].Ribbon != nil {
				bad.Scene.Models[n].RibbonVisibilityDomain = mdx.RIBBVisibilityLegacy
			}
		}
		if _, err = owner.installEffects(context.Background(), r33RuntimePrepared(&bad), fx, nil); err == nil {
			t.Fatal("R42错误域被同物理暖接纳")
		}
		state := document.State()
		authors := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
		coldOwner, coldTick := r36HostOwner(t)
		coldPrepared, coldDocument := r40HostOpen(t, state.SourcePath, formal, "r42-ribb-cold", coldOwner.random)
		body, spec := r42HostSource(t, "geos_mixed_single")
		r42HostOrdinary(t, coldPrepared, coldDocument, "cold/geos_mixed_single", body, spec)
		parsed, err := mdx.ParseSource(body)
		if err != nil {
			t.Fatal(err)
		}
		pixel, err := document.ReadOriginalMember("native.tga")
		if err != nil {
			t.Fatal(err)
		}
		r41HostDocumentMembers(t, coldDocument, "cold/geos_mixed_single", r41HostMemberExpectations(t, "ordinary0.mdx", body, pixel, parsed))
		coldDoc, _, coldInput := r36HostInstall(t, coldOwner, coldTick, r33RuntimePrepared(coldPrepared))
		coldModel := coldDoc.objects[coldPrepared.Scene.Objects[0].ID]
		r42HostRibbon(t, coldInput, coldModel.key.ModelInstanceID)
		if coldDoc.docID == fx.docID || coldOwner.system == owner.system || coldModel.publication == kept || document.State() != state || !reflect.DeepEqual(authors, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) {
			t.Fatal("R42新Doc冷建误借暖运行体或改作者/保存根")
		}
	})
}

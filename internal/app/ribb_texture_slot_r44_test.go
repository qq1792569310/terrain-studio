package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"math"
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

type r44HostVertex struct {
	PositionBits [3]uint32
	UVBits       [2]uint32
}
type r44HostRing struct {
	Error                                             string
	Accepted, BeforeTick, Visible                     bool
	Head, Tail, IndexCount, VertexCount, RuntimeFlags uint32
	PackedARGB                                        uint32
	WORD                                              []uint16
	Vertices                                          []r44HostVertex
}
type r44HostStepGold struct {
	TickMS                          uint32
	FrameMS                         int32
	WorldX                          float32
	WorldWar3                       [16]float32
	ExpectedGame, ExpectedNode1Game r44HostRing
}
type r44HostConsumer struct {
	ID, SourceBase64                string
	Bytes, Format                   int
	HasGeometry, HasPRE2, HasRibbon bool
	Time                            struct {
		Sequence, FrameMS int32
		GlobalElapsedMS   uint32
	}
	Steps []r44HostStepGold
}

func r44HostSource(t *testing.T, id string) ([]byte, r44HostConsumer) {
	t.Helper()
	filename := filepath.Join("..", "..", "tmp", "r44-game-ribb-krtx-20261029", "a", "cpu-expected-r1.json")
	before, err := os.Stat(filename)
	if err != nil || before.Size() != 1552209 || before.ModTime().UnixNano() != 1793279290783732400 {
		t.Fatal("R44宿主独立源metadata不同", err)
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var gold struct {
		SchemaVersion int
		Policy        string
		ConsumerCases []r44HostConsumer
	}
	if err = json.Unmarshal(raw, &gold); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(filename)
	if err != nil || after.Size() != before.Size() || after.ModTime() != before.ModTime() || gold.SchemaVersion != 1 || gold.Policy != "r44-game-ribb-texture-slot-independent-r0" || len(gold.ConsumerCases) != 12 {
		t.Fatal("R44宿主独立源漂移或schema不同", err)
	}
	wantFrame, wantSteps := int32(1), 3
	var body []byte
	var entry r44HostConsumer
	found := 0
	for _, item := range gold.ConsumerCases {
		if item.ID != id {
			continue
		}
		body, err = base64.StdEncoding.Strict().DecodeString(item.SourceBase64)
		if err != nil || len(body) != item.Bytes || item.Format != 1 || !item.HasRibbon || item.Time.Sequence != 0 || item.Time.FrameMS != wantFrame || len(item.Steps) != wantSteps {
			t.Fatal("R44宿主合法源/时间/三pose不同", id, err)
		}
		entry, found = item, found+1
	}
	if found != 1 || !bytes.HasPrefix(body, []byte("MDLX")) {
		t.Fatal("R44宿主源不唯一或非MDX", id)
	}
	return body, entry
}

// 沿完整R36母本；反斜纹理名经MPQ及Document公开层回读，不以Upsert成功代替接纳。
func r44HostPrepared(t *testing.T, owner *ProcessRuntime, id string, derived bool) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	body, spec := r44HostSource(t, id)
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
		t.Fatal("R44输入不是冻结实际四消费者形态", id, err)
	}
	filename := filepath.Join(t.TempDir(), "r44-ribb-host.w3x")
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
	prepared, document := r40HostOpen(t, filename, base, "r44-ribb-host", owner.random)
	r41HostDocumentMembers(t, document, id, members)
	if derived {
		var fact sceneimport.TopologyPreparationFact
		if prepared.Cliffs != nil {
			fact = prepared.Cliffs.TopologyPreparation
		}
		if !prepared.TopologyReady() || !prepared.RampReady() || prepared.Scene.NativePoints == nil {
			t.Fatalf("R44派生调度缺完整Topology/Ramp/Native前提：id=%s fact=%+v", id, fact)
		}
		runtime, err := document.TerrainRuntime(prepared.Scene.DocID, prepared.Scene.Revision)
		if err != nil || runtime.Surface == nil || !runtime.Surface.Scheduled() || runtime.Surface != prepared.Cliffs.State || runtime.Catalog != prepared.Cliffs.Topology.Catalog || runtime.NativePoints != prepared.Scene.NativePoints || runtime.Materials != prepared.Ramp.Universe || runtime.Blight != prepared.Scene.Blight.State {
			t.Fatalf("R44派生调度未接纳同根完整Terrain/Schedule/Materials：id=%s fact=%+v runtime=%+v err=%v", id, fact, runtime, err)
		}
		if prepared.Shore == nil || !prepared.Shore.Complete() || !prepared.Shore.UsesGameStand() {
			t.Fatal("R44缺真实完整Game岸浪目录")
		}
		for _, family := range prepared.Shore.Families {
			if family.DeclaredCount != 1 || len(family.Slots) != 1 || family.Slots[0].State != sceneimport.ShoreSlotReady || family.Slots[0].Asset.Ribbon == nil || family.Slots[0].Asset.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || family.Slots[0].Asset.RibbonScalarDomain != mdx.RIBBScalarGame || family.Slots[0].Asset.RibbonTextureSlotDomain != mdx.RIBBTextureSlotGame {
				t.Fatal("R44三族完整槽或独立域未接纳")
			}
		}
	} else {
		r44HostOrdinary(t, prepared, document, id, body, spec)
	}
	return prepared, document
}

func r44HostOrdinary(t *testing.T, p *sceneimport.Prepared, d *editdoc.Document, id string, body []byte, spec r44HostConsumer) render.Object {
	t.Helper()
	raw, err := d.ReadOriginalMember("war3map.doo")
	if err != nil {
		t.Fatal(err)
	}
	disk, err := doo.Parse(raw)
	if err != nil || disk == nil || len(disk.Entries) != 1 || disk.Entries[0].TypeID != ([4]byte{'R', '0', '3', '6'}) || disk.Entries[0].Life != 255 {
		t.Fatal("R44普通DOO真实前提不同", id, err)
	}
	authors := d.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
	profile, found := p.FindProfile([4]byte{'R', '0', '3', '6'}, 0)
	if !found || !profile.Ready || !profile.Editable || profile.Error != "" || profile.ConsumerReason != "" || len(authors) != 1 || len(p.Placements) != 1 || len(p.Scene.Objects) != 1 {
		t.Fatalf("R44普通资源未接纳 id=%s Profile=%+v authors=%+v Objects=%+v", id, profile, authors, p.Scene.Objects)
	}
	selected, err := d.ReadOriginalMember(profile.Path)
	if err != nil || !bytes.Equal(selected, body) {
		t.Fatal("R44普通选源不等独立body", id, profile.Path, err)
	}
	object := p.Scene.Objects[0]
	if object.ID.Slot != authors[0].Handle.Slot || object.ID.Generation != authors[0].Handle.Generation || object.Asset != profile.Asset || object.ModelSourceKey != profile.ModelSourceKey {
		t.Fatal("R44权威作者/Scene/profile完整绑定不同", id)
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
		if asset.Ribbon == nil || (asset.Definition != nil) != spec.HasGeometry || (asset.PRE2 != nil) != spec.HasPRE2 || asset.NodeDomain != mdx.ClassicNodeGameArithmetic || asset.VisibilityDomain != wantPRE2 || asset.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || asset.RibbonScalarDomain != mdx.RIBBScalarGame || asset.RibbonTextureSlotDomain != mdx.RIBBTextureSlotGame || asset.RuntimeSourceKey == (render.LogicalSourceKey{}) {
			t.Fatal("R44普通实际消费者/独立域/来源不同", id)
		}
	}
	if matched != 1 {
		t.Fatal("R44普通Asset/Source未唯一匹配", id, matched)
	}
	return object
}

func r44HostRibbon(t *testing.T, input render.ModelFrameInput, instance uint64) (mdx.RibbonModelSnapshot, mdx.RibbonEmitterSnapshot) {
	t.Helper()
	if input.Ribbon == nil {
		t.Fatal("R44真实帧缺Ribbon冻结正文")
	}
	for n := 0; n < input.Ribbon.ModelCount(); n++ {
		model, err := input.Ribbon.Model(n)
		if err != nil {
			t.Fatal(err)
		}
		if model.Key.ModelInstanceID != instance {
			continue
		}
		if model.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || model.RibbonScalarDomain != mdx.RIBBScalarGame || model.RibbonTextureSlotDomain != mdx.RIBBTextureSlotGame || model.NodeDomain != mdx.ClassicNodeGameArithmetic || model.EmitterCount != 1 {
			t.Fatal("R44真实冻结模型独立域/目录不同")
		}
		emitter, err := input.Ribbon.Emitter(int(model.EmitterFirst))
		if err != nil {
			t.Fatal(err)
		}
		return model, emitter
	}
	t.Fatal("R44真实模型未进入冻结目录", instance)
	return mdx.RibbonModelSnapshot{}, mdx.RibbonEmitterSnapshot{}
}

func r44HostCheckSlots(t *testing.T, input render.ModelFrameInput, instance uint64, gold r44HostRing) {
	t.Helper()
	model, emitter := r44HostRibbon(t, input, instance)
	if !gold.Accepted || gold.Error != "" || emitter.PackedARGB != gold.PackedARGB || emitter.VertexCount != uint32(len(gold.Vertices)) || emitter.IndexCount != uint32(len(gold.WORD)) {
		t.Fatal("Node1真实冻结ARGB或完整物理槽不等独立事前值", emitter, gold)
	}
	for slot, expected := range gold.Vertices {
		vertex, err := input.Ribbon.Vertex(int(model.EmitterFirst), uint32(slot))
		if err != nil {
			t.Fatal(err)
		}
		for axis, value := range vertex.Position {
			if math.Float32bits(value) != expected.PositionBits[axis] {
				t.Fatalf("Node1物理槽%d位置轴%d不等独立bits：%08x/%08x", slot, axis, math.Float32bits(value), expected.PositionBits[axis])
			}
		}
		for axis, value := range vertex.UV {
			if math.Float32bits(value) != expected.UVBits[axis] {
				t.Fatalf("物理槽%d UV轴%d不等独立bits：%08x/%08x", slot, axis, math.Float32bits(value), expected.UVBits[axis])
			}
		}
	}
	for ordinal, expected := range gold.WORD {
		word, err := input.Ribbon.Index(int(model.EmitterFirst), uint32(ordinal))
		if err != nil || word != expected {
			t.Fatal("原WORD片段不同", ordinal, word, expected, err)
		}
	}
}

func TestR44HostGameRIBBTextureSlotLifecycle(t *testing.T) {
	t.Run("ordinary_derived_texture_slot_pref_and_author_history", func(t *testing.T) {
		for _, id := range []string{"plain_mode1", "plain_single", "plain_default", "mixed_mode1", "mixed_single", "mixed_default", "geos_mode1", "geos_single", "geos_default", "geos_mixed_mode1", "geos_mixed_single", "geos_mixed_default"} {
			owner, tick := r36HostOwner(t)
			formal, document := r44HostPrepared(t, owner, id, false)
			p := r33RuntimePrepared(formal)
			fx, err := owner.installEffects(context.Background(), p, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			clock := r33AppClock(t, p)
			object := p.Scene.Objects[0]
			_, spec := r44HostSource(t, id)
			speed, paused, sequence, frame := 0.001, false, spec.Time.Sequence, spec.Time.FrameMS
			if !r36HostControl(t, clock, PlaybackControl{Speed: &speed, Paused: &paused, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}}) {
				t.Fatal("R44正式控制未实际改变")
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
				{
					change, err := document.Apply(editdoc.Meta{CommandID: "r44-pose-" + time.Duration(step.TickMS).String(), ExpectedRevision: document.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Position: [3]float32{step.WorldWar3[12], step.WorldWar3[13], step.WorldWar3[14]}, Scale: [3]float32{1, 1, 1}}}})
					if err != nil {
						t.Fatal(err)
					}
					apply(change)
				}
				input := r41HostStep(t, owner, tick, fx, clock, int64(step.TickMS))
				model := fx.objects[object.ID]
				_, emitter := r44HostRibbon(t, input, model.key.ModelInstanceID)
				gold := step.ExpectedNode1Game
				if emitter.Head != gold.Head || emitter.Tail != gold.Tail || emitter.IndexCount != gold.IndexCount || emitter.VertexCount != gold.VertexCount || emitter.RuntimeFlags != gold.RuntimeFlags || (emitter.RuntimeFlags&1 != 0) != gold.Visible || model.publication == nil || model.publication.Info().RibbonVisibilityDomain != mdx.RIBBVisibilityGame || model.publication.Info().RibbonScalarDomain != mdx.RIBBScalarGame || model.publication.Info().RibbonTextureSlotDomain != mdx.RIBBTextureSlotGame || model.publication.Info().VisualFrameMS != step.FrameMS {
					t.Fatal("R44宿主三真实pose未消费独立环期望", id, n, emitter, gold)
				}
				r44HostCheckSlots(t, input, model.key.ModelInstanceID, gold)
				asset := fx.assets[model.asset]
				if asset.Definition == nil && len(fx.scalarObjects) != 0 {
					t.Fatal("pure RIBB被制造GEOS ScalarState")
				}
				stamp := input.Ribbon.Info().RibbonFrameStamp
				plan, _, _, err := owner.planRibbonFrame(fx, clock, stamp, true)
				if err != nil {
					t.Fatal(err)
				}
				scalarWork, err := asset.Ribbon.QuoteScalarWork(asset.RibbonScalarDomain)
				if err != nil || scalarWork != 512 {
					t.Fatal("KRTX母本无三scalar轨的报价应为512", id, scalarWork, err)
				}
				visibilityWork, err := asset.Ribbon.QuoteVisibilityWork(asset.RibbonVisibilityDomain)
				if err != nil || visibilityWork != 256 {
					t.Fatal("KRTX母本无KRVS轨的报价应为256", id, visibilityWork, err)
				}
				textureSlotWork, err := asset.Ribbon.QuoteTextureSlotWork(asset.RibbonTextureSlotDomain)
				wantTextureSlotWork := uint64(256)
				if strings.HasSuffix(id, "_single") {
					wantTextureSlotWork = 264
				} else if strings.HasSuffix(id, "_mode1") {
					wantTextureSlotWork = 272
				}
				if err != nil || textureSlotWork != wantTextureSlotWork {
					t.Fatal("KRTX编译窗的独立增量报价不同", id, textureSlotWork, wantTextureSlotWork, err)
				}
				want := plan.quote[model.key.ModelInstanceID].WorkStepsUpper + 256 + 512 + wantTextureSlotWork
				if asset.PRE2 != nil {
					q, err := asset.PRE2.QuoteVisibilityWork(asset.VisibilityDomain)
					if err != nil {
						t.Fatal(err)
					}
					want += q
				}
				if plan.work != want {
					t.Fatal("KRTX未沿原wallet按每pose恰好扣一次", id, plan.work, want)
				}
			}
			if id == "geos_mixed_single" {
				oldAsset, oldSource := object.Asset, object.ModelSourceKey
				change, err := document.Undo(editdoc.Meta{CommandID: "r44-author-undo", ExpectedRevision: document.State().Revision})
				if err != nil {
					t.Fatal(err)
				}
				apply(change)
				r41HostStep(t, owner, tick, fx, clock, 500)
				change, err = document.Redo(editdoc.Meta{CommandID: "r44-author-redo", ExpectedRevision: document.State().Revision})
				if err != nil {
					t.Fatal(err)
				}
				apply(change)
				r41HostStep(t, owner, tick, fx, clock, 500)
				if p.Scene.Objects[0].Asset != oldAsset || p.Scene.Objects[0].ModelSourceKey != oldSource {
					t.Fatal("R44作者UndoRedo改变完整资源")
				}
			}
		}

		// 真实Rect内/frustum外生成010；构造及RNG先发生，render资格不提前绑定域。
		owner, tick := r36HostOwner(t)
		formal, document := r44HostPrepared(t, owner, "geos_mixed_mode1", true)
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
		_, derivedExpected := r44HostSource(t, "geos_mixed_mode1")
		if len(visible.DerivedModels) != len(keys) || visible.PRE2 == nil || visible.PRE2.EmitterCount() != len(keys) || visible.Ribbon == nil || visible.Ribbon.ModelCount() != len(keys) || r8AppPeek(t, owner.random) != random {
			t.Fatal("010→111改ID/构造RNG或混合目录不完整")
		}
		for _, items := range fx.chunks {
			for _, m := range items {
				if m.ribbon != nil {
					if keys[m.key.ModelInstanceID] != m.key || !m.publication.Info().PosePublished || m.publication.Info().RibbonVisibilityDomain != mdx.RIBBVisibilityGame || m.publication.Info().RibbonScalarDomain != mdx.RIBBScalarGame || m.publication.Info().RibbonTextureSlotDomain != mdx.RIBBTextureSlotGame || m.publication.Info().VisualFrameMS != 1 {
						t.Fatal("原未发布实例首次真实F0未接纳同ID/Frame1/新域")
					}
					derivedModel, emitter := r44HostRibbon(t, visible, m.key.ModelInstanceID)
					if emitter.PackedARGB != derivedExpected.Steps[0].ExpectedNode1Game.PackedARGB {
						t.Fatal("首次真实派生F0改变原ARGB", emitter.PackedARGB)
					}
					// 派生World来自原构造；只按独立首F0期望核完整UV，不猜随机位置。
					for slot, expected := range derivedExpected.Steps[0].ExpectedNode1Game.Vertices {
						vertex, err := visible.Ribbon.Vertex(int(derivedModel.EmitterFirst), uint32(slot))
						if err != nil || math.Float32bits(vertex.UV[0]) != expected.UVBits[0] || math.Float32bits(vertex.UV[1]) != expected.UVBits[1] {
							t.Fatal("首次派生F0未实际消费独立KRTX完整UV", slot, vertex.UV, expected.UVBits, err)
						}
					}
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
		formal, document := r44HostPrepared(t, owner, "geos_mixed_single", false)
		p := r33RuntimePrepared(formal)
		fx, err := owner.installEffects(context.Background(), p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		clock := r33AppClock(t, p)
		object := p.Scene.Objects[0]
		speed, paused, sequence, frame := 0.001, false, int32(0), int32(1)
		if !r36HostControl(t, clock, PlaybackControl{Speed: &speed, Paused: &paused, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}}) {
			t.Fatal("R44暖尾前的真实播放控制未改变")
		}
		r41HostStep(t, owner, tick, fx, clock, 0)
		r41HostStep(t, owner, tick, fx, clock, 250)
		accepted := r41HostStep(t, owner, tick, fx, clock, 500)
		_, expected := r44HostSource(t, "geos_mixed_single")
		_, tail := r44HostRibbon(t, accepted, fx.objects[object.ID].key.ModelInstanceID)
		if tail.IndexCount != expected.Steps[2].ExpectedGame.IndexCount || tail.Head != expected.Steps[2].ExpectedGame.Head {
			t.Fatal("R44暖恢复前没有独立三pose活尾")
		}
		before, system, pose, random := fx.objects[object.ID], owner.system, owner.poseSerial, r8AppPeek(t, owner.random)
		owner.ownerWorkspace = effectMetadataLimit
		if _, _, err := owner.publishEffects(context.Background(), fx, clock, r13EffectView(t), time.Unix(400, 0)); err == nil || owner.system != system || owner.poseSerial != pose || fx.objects[object.ID].ribbon != before.ribbon || fx.objects[object.ID].publication != before.publication || r8AppPeek(t, owner.random) != random {
			t.Fatal("R44预算失败改变旧候选/域/hint/root")
		}
		owner.ownerWorkspace = 0
		// 错第五域只拒当前候选；此前globalStep与作者不纳入全tick回滚承诺。
		asset := fx.assets[before.asset]
		wrong := asset
		wrong.RibbonTextureSlotDomain = mdx.RIBBTextureSlotLegacy
		stateBefore := document.State()
		fx.assets[before.asset] = wrong
		_, _, rejected := owner.publishEffects(context.Background(), fx, clock, r13EffectView(t), time.Unix(400, 0).Add(500*time.Millisecond))
		fx.assets[before.asset] = asset
		if rejected == nil || owner.system != system || owner.poseSerial != pose || fx.objects[object.ID].ribbon != before.ribbon || fx.objects[object.ID].publication != before.publication || r8AppPeek(t, owner.random) != random || document.State() != stateBefore {
			t.Fatal("错误TextureSlot域未Abort当前候选或改了作者", rejected)
		}
		if err := owner.modelFrameResult(context.Background(), fx, accepted, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		retry := r36HostStep(t, owner, tick, fx, clock, 500)
		if owner.poseSerial != pose || retry.Ribbon.Info().ClockDigest != accepted.Ribbon.Info().ClockDigest || fx.objects[object.ID].publication.Info().VisualKey != before.publication.Info().VisualKey || r8AppPeek(t, owner.random) != random {
			t.Fatal("R44 pending重封重新推进KRTX")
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
			t.Fatal("R44暖恢复丢已发布执行域/旧尾", err)
		}
		warmInput := r36HostStep(t, owner, tick, fx, clock, 500)
		_, warmTail := r44HostRibbon(t, warmInput, before.key.ModelInstanceID)
		if warmTail.IndexCount != tail.IndexCount || warmTail.Head != tail.Head || warmTail.Tail != tail.Tail {
			t.Fatal("R44暖新Scene丢已发布活尾")
		}
		if owner.poseSerial != pose || r8AppPeek(t, owner.random) != random {
			t.Fatal("R44暖新Scene重采KRTX")
		}
		// install与Q0 Input重封分别设书签；不把合法新wrapper误当warm丢根。
		postInput := fx.objects[object.ID]
		if postInput.publication == nil || postInput.publication.Info().VisualKey != kept.Info().VisualKey || postInput.publication.Info().RibbonTextureSlotDomain != mdx.RIBBTextureSlotGame {
			t.Fatal("Q0重封改变TextureSlot视觉身份")
		}
		bad := *fresh
		bad.Scene = fresh.Scene
		bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
		for n := range bad.Scene.Models {
			if bad.Scene.Models[n].Ribbon != nil {
				bad.Scene.Models[n].RibbonTextureSlotDomain = mdx.RIBBTextureSlotLegacy
			}
		}
		if _, err = owner.installEffects(context.Background(), r33RuntimePrepared(&bad), fx, nil); err == nil || fx.objects[object.ID].ribbon != postInput.ribbon || fx.objects[object.ID].publication != postInput.publication {
			t.Fatal("R44错误TextureSlot域被同物理暖接纳")
		}
		state := document.State()
		authors := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
		coldOwner, coldTick := r36HostOwner(t)
		coldPrepared, coldDocument := r40HostOpen(t, state.SourcePath, formal, "r44-ribb-cold", coldOwner.random)
		body, spec := r44HostSource(t, "geos_mixed_single")
		r44HostOrdinary(t, coldPrepared, coldDocument, "cold/geos_mixed_single", body, spec)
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
		r44HostRibbon(t, coldInput, coldModel.key.ModelInstanceID)
		if coldDoc.docID == fx.docID || coldOwner.system == owner.system || coldModel.publication == kept || document.State() != state || !reflect.DeepEqual(authors, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) {
			t.Fatal("R44新Doc冷建误借暖运行体或改作者/保存根")
		}
	})
}

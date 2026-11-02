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

type r43HostVertex struct {
	PositionBits [3]uint32
	UVBits       [2]uint32
}
type r43HostRing struct {
	Error                                             string
	Accepted, BeforeTick, Visible                     bool
	Head, Tail, IndexCount, VertexCount, RuntimeFlags uint32
	PackedARGB                                        uint32
	WORD                                              []uint16
	Vertices                                          []r43HostVertex
}
type r43HostStepGold struct {
	TickMS                          uint32
	FrameMS                         int32
	WorldX                          float32
	WorldWar3                       [16]float32
	ExpectedGame, ExpectedNode1Game r43HostRing
}
type r43HostConsumer struct {
	ID, SourceBase64                string
	Bytes, Format                   int
	HasGeometry, HasPRE2, HasRibbon bool
	Time                            struct {
		Sequence, FrameMS int32
		GlobalElapsedMS   uint32
	}
	Steps []r43HostStepGold
}

func r43HostSource(t *testing.T, id string) ([]byte, r43HostConsumer) {
	t.Helper()
	filename := filepath.Join("..", "..", "tmp", "r43-game-ribb-scalars-20261029", "a", "cpu-expected-r1.json")
	before, err := os.Stat(filename)
	if err != nil || before.Size() != 1988988 || before.ModTime().UnixNano() != 1793267677970532100 {
		t.Fatal("R43宿主独立源metadata不同", err)
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var gold struct {
		SchemaVersion int
		Policy        string
		ConsumerCases []r43HostConsumer
	}
	if err = json.Unmarshal(raw, &gold); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(filename)
	if err != nil || after.Size() != before.Size() || after.ModTime() != before.ModTime() || gold.SchemaVersion != 1 || gold.Policy != "r43-game-ribb-scalars-independent-r0" || len(gold.ConsumerCases) != 16 {
		t.Fatal("R43宿主独立源漂移或schema不同", err)
	}
	wantFrame, wantSteps := int32(1), 3
	if strings.HasSuffix(id, "_alpha_write_error") {
		wantFrame, wantSteps = 0, 2
	}
	var body []byte
	var entry r43HostConsumer
	found := 0
	for _, item := range gold.ConsumerCases {
		if item.ID != id {
			continue
		}
		body, err = base64.StdEncoding.Strict().DecodeString(item.SourceBase64)
		if err != nil || len(body) != item.Bytes || item.Format != 1 || !item.HasRibbon || item.Time.Sequence != 0 || item.Time.FrameMS != wantFrame || len(item.Steps) != wantSteps {
			t.Fatal("R43宿主合法源/时间/三pose不同", id, err)
		}
		entry, found = item, found+1
	}
	if found != 1 || !bytes.HasPrefix(body, []byte("MDLX")) {
		t.Fatal("R43宿主源不唯一或非MDX", id)
	}
	return body, entry
}

// 沿完整R36母本；反斜纹理名经MPQ及Document公开层回读，不以Upsert成功代替接纳。
func r43HostPrepared(t *testing.T, owner *ProcessRuntime, id string, derived bool) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	body, spec := r43HostSource(t, id)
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
		t.Fatal("R43输入不是冻结实际四消费者形态", id, err)
	}
	filename := filepath.Join(t.TempDir(), "r43-ribb-host.w3x")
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
	prepared, document := r40HostOpen(t, filename, base, "r43-ribb-host", owner.random)
	r41HostDocumentMembers(t, document, id, members)
	if derived {
		var fact sceneimport.TopologyPreparationFact
		if prepared.Cliffs != nil {
			fact = prepared.Cliffs.TopologyPreparation
		}
		if !prepared.TopologyReady() || !prepared.RampReady() || prepared.Scene.NativePoints == nil {
			t.Fatalf("R43派生调度缺完整Topology/Ramp/Native前提：id=%s fact=%+v", id, fact)
		}
		runtime, err := document.TerrainRuntime(prepared.Scene.DocID, prepared.Scene.Revision)
		if err != nil || runtime.Surface == nil || !runtime.Surface.Scheduled() || runtime.Surface != prepared.Cliffs.State || runtime.Catalog != prepared.Cliffs.Topology.Catalog || runtime.NativePoints != prepared.Scene.NativePoints || runtime.Materials != prepared.Ramp.Universe || runtime.Blight != prepared.Scene.Blight.State {
			t.Fatalf("R43派生调度未接纳同根完整Terrain/Schedule/Materials：id=%s fact=%+v runtime=%+v err=%v", id, fact, runtime, err)
		}
		if prepared.Shore == nil || !prepared.Shore.Complete() || !prepared.Shore.UsesGameStand() {
			t.Fatal("R43缺真实完整Game岸浪目录")
		}
		for _, family := range prepared.Shore.Families {
			if family.DeclaredCount != 1 || len(family.Slots) != 1 || family.Slots[0].State != sceneimport.ShoreSlotReady || family.Slots[0].Asset.Ribbon == nil || family.Slots[0].Asset.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || family.Slots[0].Asset.RibbonScalarDomain != mdx.RIBBScalarGame {
				t.Fatal("R43三族完整槽或独立域未接纳")
			}
		}
	} else {
		r43HostOrdinary(t, prepared, document, id, body, spec)
	}
	return prepared, document
}

func r43HostOrdinary(t *testing.T, p *sceneimport.Prepared, d *editdoc.Document, id string, body []byte, spec r43HostConsumer) render.Object {
	t.Helper()
	raw, err := d.ReadOriginalMember("war3map.doo")
	if err != nil {
		t.Fatal(err)
	}
	disk, err := doo.Parse(raw)
	if err != nil || disk == nil || len(disk.Entries) != 1 || disk.Entries[0].TypeID != ([4]byte{'R', '0', '3', '6'}) || disk.Entries[0].Life != 255 {
		t.Fatal("R43普通DOO真实前提不同", id, err)
	}
	authors := d.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
	profile, found := p.FindProfile([4]byte{'R', '0', '3', '6'}, 0)
	if !found || !profile.Ready || !profile.Editable || profile.Error != "" || profile.ConsumerReason != "" || len(authors) != 1 || len(p.Placements) != 1 || len(p.Scene.Objects) != 1 {
		t.Fatalf("R43普通资源未接纳 id=%s Profile=%+v authors=%+v Objects=%+v", id, profile, authors, p.Scene.Objects)
	}
	selected, err := d.ReadOriginalMember(profile.Path)
	if err != nil || !bytes.Equal(selected, body) {
		t.Fatal("R43普通选源不等独立body", id, profile.Path, err)
	}
	object := p.Scene.Objects[0]
	if object.ID.Slot != authors[0].Handle.Slot || object.ID.Generation != authors[0].Handle.Generation || object.Asset != profile.Asset || object.ModelSourceKey != profile.ModelSourceKey {
		t.Fatal("R43权威作者/Scene/profile完整绑定不同", id)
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
		if asset.Ribbon == nil || (asset.Definition != nil) != spec.HasGeometry || (asset.PRE2 != nil) != spec.HasPRE2 || asset.NodeDomain != mdx.ClassicNodeGameArithmetic || asset.VisibilityDomain != wantPRE2 || asset.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || asset.RibbonScalarDomain != mdx.RIBBScalarGame || asset.RuntimeSourceKey == (render.LogicalSourceKey{}) {
			t.Fatal("R43普通实际消费者/独立域/来源不同", id)
		}
	}
	if matched != 1 {
		t.Fatal("R43普通Asset/Source未唯一匹配", id, matched)
	}
	return object
}

func r43HostRibbon(t *testing.T, input render.ModelFrameInput, instance uint64) (mdx.RibbonModelSnapshot, mdx.RibbonEmitterSnapshot) {
	t.Helper()
	if input.Ribbon == nil {
		t.Fatal("R43真实帧缺Ribbon冻结正文")
	}
	for n := 0; n < input.Ribbon.ModelCount(); n++ {
		model, err := input.Ribbon.Model(n)
		if err != nil {
			t.Fatal(err)
		}
		if model.Key.ModelInstanceID != instance {
			continue
		}
		if model.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || model.RibbonScalarDomain != mdx.RIBBScalarGame || model.NodeDomain != mdx.ClassicNodeGameArithmetic || model.EmitterCount != 1 {
			t.Fatal("R43真实冻结模型独立域/目录不同")
		}
		emitter, err := input.Ribbon.Emitter(int(model.EmitterFirst))
		if err != nil {
			t.Fatal(err)
		}
		return model, emitter
	}
	t.Fatal("R43真实模型未进入冻结目录", instance)
	return mdx.RibbonModelSnapshot{}, mdx.RibbonEmitterSnapshot{}
}

func r43HostCheckSlots(t *testing.T, input render.ModelFrameInput, instance uint64, gold r43HostRing) {
	t.Helper()
	model, emitter := r43HostRibbon(t, input, instance)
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

// 旧错误ID的合法finite源经真实作者提交再seek，按R53独立低字节核接纳，不改历史gold。
func r43HostAlphaWrite(t *testing.T, id string) {
	t.Helper()
	filename := os.Getenv("R53_ALPHA_EXPECTED")
	if filename == "" {
		t.Fatal("缺少R53共同独立预期路径")
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var gold struct {
		SchemaVersion int
		Policy        string
		R43Overrides  map[string]struct {
			StepIndex             int
			Accepted              bool
			Error                 string
			BeforeTick            bool
			AlphaByte, PackedARGB uint32
			TickCalls             int
		}
	}
	if err = json.Unmarshal(raw, &gold); err != nil {
		t.Fatal(err)
	}
	want, found := gold.R43Overrides[id]
	if gold.SchemaVersion != 1 || gold.Policy != "r53-game-ribb-alpha-independent-r0" || !found || want.StepIndex != 1 || !want.Accepted || want.Error != "" || want.BeforeTick || want.AlphaByte != 0 {
		t.Fatal("R53旧alpha源的当前独立覆盖项不同", id)
	}
	tick, tickReads := new(uint32), 0
	// 计数只包既有ribbonTickSource的真实ReadRibbonTick；不改变返回值或运行策略。
	owner, err := newProcessRuntimeWithTicks(r8AppProcess(t), &ribbonTickSource{read: func() (uint32, error) {
		tickReads++
		return *tick, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = owner.Close() })
	if err = owner.beginHostRound(context.Background(), time.Unix(400, 0)); err != nil {
		t.Fatal(err)
	}
	formal, document := r43HostPrepared(t, owner, id, false)
	p := r33RuntimePrepared(formal)
	fx, err := owner.installEffects(context.Background(), p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	clock := r33AppClock(t, p)
	object := p.Scene.Objects[0]
	_, spec := r43HostSource(t, id)
	if len(spec.Steps) != 2 || spec.Steps[1].ExpectedNode1Game.Error != "ErrRibbonUnsupported" || spec.Steps[1].ExpectedNode1Game.Accepted || !spec.Steps[1].ExpectedNode1Game.BeforeTick {
		t.Fatal("R43历史alpha错误源的冻结前置不同", id)
	}
	speed, paused, sequence, frame := 0.001, false, int32(0), int32(0)
	if !r36HostControl(t, clock, PlaybackControl{Speed: &speed, Paused: &paused, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}}) {
		t.Fatal("alpha首Frame0真实控制未改变")
	}
	accepted := r41HostStep(t, owner, tick, fx, clock, 0)
	_, first := r43HostRibbon(t, accepted, fx.objects[object.ID].key.ModelInstanceID)
	if first.PackedARGB != spec.Steps[0].ExpectedNode1Game.PackedARGB {
		t.Fatal("finite alpha首write未实际接纳", id, first.PackedARGB)
	}
	change, err := document.Apply(editdoc.Meta{CommandID: "r43-alpha-author-" + id, ExpectedRevision: document.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Position: [3]float32{32, 0, 256}, Scale: [3]float32{1, 1, 1}}}})
	if err != nil {
		t.Fatal(err)
	}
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
	frame = 1000
	if !r36HostControl(t, clock, PlaybackControl{Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, FrameMS: &frame}}}) {
		t.Fatal("合法SEQ[0,1001]内的Frame1000 seek未改变")
	}
	state := document.State()
	authors := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
	now := time.Unix(400, 0).Add(250 * time.Millisecond)
	*tick = 250
	if err = owner.beginHostRound(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if err = clock.advance(now, false); err != nil {
		t.Fatal(err)
	}
	stamp := mdx.PRE2ClockStamp{DocID: fx.docID, Revision: fx.revision, TerrainOrder: fx.terrainOrder, SimulationRevision: clock.revision, SampleSerial: clock.lastSerial + 1, StepSerial: owner.stepSerial, PosePublishSerial: owner.poseSerial, CameraRevision: 1}
	if err = owner.globalStep(context.Background(), now, clock.paused || clock.suspended, stamp); err != nil {
		t.Fatal(err)
	}
	// globalStep已先行；本次实际write应接纳新候选，原作者与旧冻结帧各守其revision。
	before, system, pose, bundle, reads := fx.objects[object.ID], owner.system, owner.poseSerial, fx.lastBundle, tickReads
	input, _, err := owner.publishEffects(context.Background(), fx, clock, r13EffectView(t), now)
	after := fx.objects[object.ID]
	if err != nil || owner.system == system || owner.poseSerial != pose+1 || fx.lastBundle == nil || fx.lastBundle == bundle || after.key != before.key || after.ribbon == before.ribbon || after.publication == nil || after.publication == before.publication || tickReads != reads+want.TickCalls {
		t.Fatal("R53异常q低字节未继续ReadTick并接纳实际候选", id, err)
	}
	_, written := r43HostRibbon(t, input, after.key.ModelInstanceID)
	if written.PackedARGB != want.PackedARGB || written.PackedARGB>>24 != want.AlphaByte || after.publication.Info().VisualFrameMS != frame || input.Ribbon.Info().Revision != state.Revision || input.SampleSerial <= accepted.SampleSerial {
		t.Fatal("R53实际write的alpha／新冻结帧身份不同", id, written.PackedARGB)
	}
	if state.Revision != change.Revision || document.State() != state || !reflect.DeepEqual(authors, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) || accepted.Ribbon.Info().Revision == state.Revision {
		t.Fatal("R53运行write改变作者或把旧帧标为新revision", id)
	}
}

func TestR43HostGameRIBBScalarLifecycle(t *testing.T) {
	t.Run("ordinary_derived_scalars_pref_and_author_history", func(t *testing.T) {
		for _, id := range []string{"plain_hermite", "plain_single", "plain_default", "mixed_hermite", "mixed_single", "mixed_default", "geos_hermite", "geos_single", "geos_default", "geos_mixed_hermite", "geos_mixed_single", "geos_mixed_default"} {
			owner, tick := r36HostOwner(t)
			formal, document := r43HostPrepared(t, owner, id, false)
			p := r33RuntimePrepared(formal)
			fx, err := owner.installEffects(context.Background(), p, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			clock := r33AppClock(t, p)
			object := p.Scene.Objects[0]
			_, spec := r43HostSource(t, id)
			speed, paused, sequence, frame := 0.001, false, spec.Time.Sequence, spec.Time.FrameMS
			if !r36HostControl(t, clock, PlaybackControl{Speed: &speed, Paused: &paused, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}}) {
				t.Fatal("R43正式控制未实际改变")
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
					change, err := document.Apply(editdoc.Meta{CommandID: "r43-pose-" + time.Duration(step.TickMS).String(), ExpectedRevision: document.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Position: [3]float32{step.WorldWar3[12], step.WorldWar3[13], step.WorldWar3[14]}, Scale: [3]float32{1, 1, 1}}}})
					if err != nil {
						t.Fatal(err)
					}
					apply(change)
				}
				input := r41HostStep(t, owner, tick, fx, clock, int64(step.TickMS))
				model := fx.objects[object.ID]
				_, emitter := r43HostRibbon(t, input, model.key.ModelInstanceID)
				gold := step.ExpectedNode1Game
				if emitter.Head != gold.Head || emitter.Tail != gold.Tail || emitter.IndexCount != gold.IndexCount || emitter.VertexCount != gold.VertexCount || emitter.RuntimeFlags != gold.RuntimeFlags || (emitter.RuntimeFlags&1 != 0) != gold.Visible || model.publication == nil || model.publication.Info().RibbonVisibilityDomain != mdx.RIBBVisibilityGame || model.publication.Info().RibbonScalarDomain != mdx.RIBBScalarGame || model.publication.Info().VisualFrameMS != step.FrameMS {
					t.Fatal("R43宿主三真实pose未消费独立环期望", id, n, emitter, gold)
				}
				r43HostCheckSlots(t, input, model.key.ModelInstanceID, gold)
				asset := fx.assets[model.asset]
				if v := fx.scalarObjects[object.ID]; asset.Definition == nil && (v.state != nil || v.result != nil) {
					t.Fatal("pure RIBB被制造GEOS ScalarState")
				}
				stamp := input.Ribbon.Info().RibbonFrameStamp
				plan, _, _, err := owner.planRibbonFrame(fx, clock, stamp, true)
				if err != nil {
					t.Fatal(err)
				}
				scalarWork, err := asset.Ribbon.QuoteScalarWork(asset.RibbonScalarDomain)
				wantScalarWork := uint64(512)
				if strings.HasSuffix(id, "_single") {
					wantScalarWork = 536
				} else if strings.HasSuffix(id, "_hermite") {
					wantScalarWork = 560
				}
				if err != nil || scalarWork != wantScalarWork {
					t.Fatal("三scalar编译窗的独立增量报价不同", id, scalarWork, wantScalarWork, err)
				}
				visibilityWork, err := asset.Ribbon.QuoteVisibilityWork(asset.RibbonVisibilityDomain)
				if err != nil {
					t.Fatal(err)
				}
				textureSlotWork, err := asset.Ribbon.QuoteTextureSlotWork(asset.RibbonTextureSlotDomain)
				if err != nil || textureSlotWork != 256 {
					t.Fatal("R43无KRTX轨的R44增量报价应为256", id, textureSlotWork, err)
				}
				want := plan.quote[model.key.ModelInstanceID].WorkStepsUpper + visibilityWork + wantScalarWork + 256
				if asset.PRE2 != nil {
					q, err := asset.PRE2.QuoteVisibilityWork(asset.VisibilityDomain)
					if err != nil {
						t.Fatal(err)
					}
					want += q
				}
				if plan.work != want {
					t.Fatal("三scalar未沿原wallet按每pose恰好扣一次", id, plan.work, want)
				}
			}
			if id == "geos_mixed_single" {
				oldAsset, oldSource := object.Asset, object.ModelSourceKey
				change, err := document.Undo(editdoc.Meta{CommandID: "r43-author-undo", ExpectedRevision: document.State().Revision})
				if err != nil {
					t.Fatal(err)
				}
				apply(change)
				r41HostStep(t, owner, tick, fx, clock, 500)
				change, err = document.Redo(editdoc.Meta{CommandID: "r43-author-redo", ExpectedRevision: document.State().Revision})
				if err != nil {
					t.Fatal(err)
				}
				apply(change)
				r41HostStep(t, owner, tick, fx, clock, 500)
				if p.Scene.Objects[0].Asset != oldAsset || p.Scene.Objects[0].ModelSourceKey != oldSource {
					t.Fatal("R43作者UndoRedo改变完整资源")
				}
			}
		}

		// 真实Rect内/frustum外生成010；构造及RNG先发生，render资格不提前绑定域。
		owner, tick := r36HostOwner(t)
		formal, document := r43HostPrepared(t, owner, "geos_mixed_hermite", true)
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
		_, derivedExpected := r43HostSource(t, "geos_mixed_hermite")
		if len(visible.DerivedModels) != len(keys) || visible.PRE2 == nil || visible.PRE2.EmitterCount() != len(keys) || visible.Ribbon == nil || visible.Ribbon.ModelCount() != len(keys) || r8AppPeek(t, owner.random) != random {
			t.Fatal("010→111改ID/构造RNG或混合目录不完整")
		}
		for _, items := range fx.chunks {
			for _, m := range items {
				if m.ribbon != nil {
					if keys[m.key.ModelInstanceID] != m.key || !m.publication.Info().PosePublished || m.publication.Info().RibbonVisibilityDomain != mdx.RIBBVisibilityGame || m.publication.Info().RibbonScalarDomain != mdx.RIBBScalarGame || m.publication.Info().VisualFrameMS != 1 {
						t.Fatal("原未发布实例首次真实F0未接纳同ID/Frame1/新域")
					}
					_, emitter := r43HostRibbon(t, visible, m.key.ModelInstanceID)
					if emitter.PackedARGB != derivedExpected.Steps[0].ExpectedNode1Game.PackedARGB {
						t.Fatal("首次真实派生F0未消费独立KRAL alpha96", emitter.PackedARGB, derivedExpected.Steps[0].ExpectedNode1Game.PackedARGB)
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
		formal, document := r43HostPrepared(t, owner, "geos_mixed_single", false)
		p := r33RuntimePrepared(formal)
		fx, err := owner.installEffects(context.Background(), p, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		clock := r33AppClock(t, p)
		object := p.Scene.Objects[0]
		speed, paused, sequence, frame := 0.001, false, int32(0), int32(1)
		if !r36HostControl(t, clock, PlaybackControl{Speed: &speed, Paused: &paused, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}}) {
			t.Fatal("R43暖尾前的真实播放控制未改变")
		}
		r41HostStep(t, owner, tick, fx, clock, 0)
		r41HostStep(t, owner, tick, fx, clock, 250)
		accepted := r41HostStep(t, owner, tick, fx, clock, 500)
		_, expected := r43HostSource(t, "geos_mixed_single")
		_, tail := r43HostRibbon(t, accepted, fx.objects[object.ID].key.ModelInstanceID)
		if tail.IndexCount != expected.Steps[2].ExpectedGame.IndexCount || tail.Head != expected.Steps[2].ExpectedGame.Head {
			t.Fatal("R43暖恢复前没有独立三pose活尾")
		}
		before, system, pose, random := fx.objects[object.ID], owner.system, owner.poseSerial, r8AppPeek(t, owner.random)
		owner.ownerWorkspace = effectMetadataLimit
		if _, _, err := owner.publishEffects(context.Background(), fx, clock, r13EffectView(t), time.Unix(400, 0)); err == nil || owner.system != system || owner.poseSerial != pose || fx.objects[object.ID].ribbon != before.ribbon || fx.objects[object.ID].publication != before.publication || r8AppPeek(t, owner.random) != random {
			t.Fatal("R43预算失败改变旧候选/域/hint/root")
		}
		owner.ownerWorkspace = 0
		if err := owner.modelFrameResult(context.Background(), fx, accepted, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		retry := r36HostStep(t, owner, tick, fx, clock, 500)
		if owner.poseSerial != pose || retry.Ribbon.Info().ClockDigest != accepted.Ribbon.Info().ClockDigest || fx.objects[object.ID].publication.Info().VisualKey != before.publication.Info().VisualKey || r8AppPeek(t, owner.random) != random {
			t.Fatal("R43 pending重封重新推进KRVS")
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
			t.Fatal("R43暖恢复丢已发布执行域/旧尾", err)
		}
		warmInput := r36HostStep(t, owner, tick, fx, clock, 500)
		_, warmTail := r43HostRibbon(t, warmInput, before.key.ModelInstanceID)
		if warmTail.IndexCount != tail.IndexCount || warmTail.Head != tail.Head || warmTail.Tail != tail.Tail {
			t.Fatal("R43暖新Scene丢已发布活尾")
		}
		if owner.poseSerial != pose || r8AppPeek(t, owner.random) != random {
			t.Fatal("R43暖新Scene重采KRVS")
		}
		bad := *fresh
		bad.Scene = fresh.Scene
		bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
		for n := range bad.Scene.Models {
			if bad.Scene.Models[n].Ribbon != nil {
				bad.Scene.Models[n].RibbonScalarDomain = mdx.RIBBScalarLegacy
			}
		}
		if _, err = owner.installEffects(context.Background(), r33RuntimePrepared(&bad), fx, nil); err == nil {
			t.Fatal("R43错误域被同物理暖接纳")
		}
		state := document.State()
		authors := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
		coldOwner, coldTick := r36HostOwner(t)
		coldPrepared, coldDocument := r40HostOpen(t, state.SourcePath, formal, "r43-ribb-cold", coldOwner.random)
		body, spec := r43HostSource(t, "geos_mixed_single")
		r43HostOrdinary(t, coldPrepared, coldDocument, "cold/geos_mixed_single", body, spec)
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
		r43HostRibbon(t, coldInput, coldModel.key.ModelInstanceID)
		if coldDoc.docID == fx.docID || coldOwner.system == owner.system || coldModel.publication == kept || document.State() != state || !reflect.DeepEqual(authors, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) {
			t.Fatal("R43新Doc冷建误借暖运行体或改作者/保存根")
		}
		for _, id := range []string{"plain_alpha_write_error", "mixed_alpha_write_error"} {
			r43HostAlphaWrite(t, id)
		}
	})
}

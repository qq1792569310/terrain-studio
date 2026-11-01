package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path"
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

type r41HostConsumer struct {
	ID, SourceBase64                string
	Bytes                           int
	HasGeometry, HasPRE2, HasRibbon bool
	GameVisible                     bool
	Sequence, FrameMS               int32
	GlobalElapsedMS                 uint32
}

func r41HostSource(t *testing.T, id string) ([]byte, r41HostConsumer) {
	t.Helper()
	filename := filepath.Join("..", "..", "tmp", "r41-game-pre2-visibility-20261029", "a", "cpu-expected-r0.json")
	before, err := os.Stat(filename)
	if err != nil || before.Size() != 107977 || before.ModTime().UnixNano() != 1793241244450467600 {
		t.Fatal("独立CPU oracle的事前大小／mtime不同", err)
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var expected struct {
		SchemaVersion int
		Policy        string
		ConsumerCases []r41HostConsumer
	}
	if err = json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(filename)
	if err != nil || after.Size() != before.Size() || after.ModTime() != before.ModTime() || expected.SchemaVersion != 1 || expected.Policy != "r41-game-pre2-visibility-independent-r0" || len(expected.ConsumerCases) != 13 {
		t.Fatal("独立CPU oracle加载漂移或schema不同", err)
	}
	var result []byte
	var entry r41HostConsumer
	found := 0
	for _, candidate := range expected.ConsumerCases {
		if candidate.ID != id {
			continue
		}
		result, err = base64.StdEncoding.Strict().DecodeString(candidate.SourceBase64)
		if err != nil || len(result) != candidate.Bytes || !candidate.HasPRE2 || !candidate.GameVisible || candidate.Sequence != 0 || candidate.FrameMS != 1 {
			t.Fatal("独立宿主PRE2 source的实际字节／时间不同", id, err)
		}
		entry, found = candidate, found+1
	}
	if found != 1 || !bytes.HasPrefix(result, []byte("MDLX")) {
		t.Fatal("独立宿主PRE2 source不唯一或非MDX", id)
	}
	return result, entry
}

// 沿R36合法ordinary/derived母本和R40完整双policy冷开，替换的只有独立模型与实际纹理。
func r41HostPrepared(t *testing.T, owner *ProcessRuntime, id string, derived bool) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	body, spec := r41HostSource(t, id)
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
	if err != nil || len(model.ParticleEmitters2) != 1 || (len(model.RibbonEmitters) != 0) != spec.HasRibbon || (len(model.Geosets) != 0) != spec.HasGeometry {
		t.Fatal("实际源不是事前消费者组合", err)
	}
	filename := filepath.Join(t.TempDir(), "r41-visibility-host.w3x")
	if err = os.WriteFile(filename, original, 0600); err != nil {
		t.Fatal(err)
	}
	member := "ordinary0.mdx"
	if derived {
		member = "shore\\good\\good0.mdl"
	}
	members := r41HostMemberExpectations(t, member, body, pixel, model)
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
	// 可写句柄成功不证明消费名称可达；只读重开后逐层核真实名称、大小和正文。
	r41HostArchiveMembers(t, filename, id, members)
	if err = previous.Close(); err != nil {
		t.Fatal(err)
	}
	prepared, document := r40HostOpen(t, filename, base, "r41-visibility-host", owner.random)
	r41HostDocumentMembers(t, document, id, members)
	if derived {
		if prepared.Shore == nil || !prepared.Shore.Complete() || !prepared.Shore.UsesGameStand() {
			t.Fatal("PRE2真实派生未保完整Game目录")
		}
		for _, family := range prepared.Shore.Families {
			if family.DeclaredCount != 1 || len(family.Slots) != 1 || family.Slots[0].State != sceneimport.ShoreSlotReady || family.Slots[0].Asset.VisibilityDomain != mdx.PRE2VisibilityGame {
				t.Fatal("PRE2真实三族声明槽或策略不完整")
			}
		}
	} else {
		r41HostOrdinaryTarget(t, prepared, document, id, body, spec)
	}
	return prepared, document
}

func r41HostMemberExpectations(t *testing.T, member string, body, pixel []byte, model *mdx.Model) map[string][]byte {
	t.Helper()
	members := map[string][]byte{member: body}
	for _, texture := range model.Textures {
		name := strings.ReplaceAll(texture.Path, "\\", "/")
		if name == "" {
			t.Fatal("独立PRE2源缺明确纹理路径")
		}
		name = strings.ToLower(strings.ReplaceAll(strings.TrimSuffix(name, path.Ext(name))+".tga", "/", "\\"))
		members[name] = pixel
	}
	return members
}

func r41HostArchiveMembers(t *testing.T, filename, id string, members map[string][]byte) {
	t.Helper()
	archive, err := mpq.Open(filename)
	if err != nil {
		t.Fatal("PRE2输入只读重开失败", id, err)
	}
	sized, ok := archive.(interface{ Size(string) (uint32, error) })
	if !ok {
		_ = archive.Close()
		t.Fatal("PRE2输入归档缺独立大小查询", id)
	}
	for name, expected := range members {
		found, err := mpq.HasNamedMember(archive, name)
		if err != nil || !found {
			_ = archive.Close()
			t.Fatalf("PRE2输入MPQ真实名称缺失 id=%s name=%s found=%t err=%v", id, name, found, err)
		}
		size, err := sized.Size(name)
		if err != nil || uint64(size) != uint64(len(expected)) {
			_ = archive.Close()
			t.Fatalf("PRE2输入MPQ大小不同 id=%s name=%s got=%d want=%d err=%v", id, name, size, len(expected), err)
		}
		actual, err := archive.Read(name)
		if err != nil || !bytes.Equal(actual, expected) {
			_ = archive.Close()
			t.Fatalf("PRE2输入MPQ正文不同 id=%s name=%s gotBytes=%d wantBytes=%d err=%v", id, name, len(actual), len(expected), err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal("PRE2输入只读关闭失败", id, err)
	}
}

func r41HostDocumentMembers(t *testing.T, document *editdoc.Document, id string, members map[string][]byte) {
	t.Helper()
	for name, expected := range members {
		found, err := document.HasOriginalMember(name)
		if err != nil || !found {
			t.Fatalf("PRE2输入Document名称缺失 id=%s name=%s found=%t err=%v", id, name, found, err)
		}
		size, err := document.OriginalMemberSize(name)
		if err != nil || size != uint64(len(expected)) {
			t.Fatalf("PRE2输入Document大小不同 id=%s name=%s got=%d want=%d err=%v", id, name, size, len(expected), err)
		}
		actual, err := document.ReadOriginalMember(name)
		if err != nil || !bytes.Equal(actual, expected) {
			t.Fatalf("PRE2输入Document正文不同 id=%s name=%s gotBytes=%d wantBytes=%d err=%v", id, name, len(actual), len(expected), err)
		}
	}
}

// 冷根成功不代表目标profile已接纳；先报告完整源前提，不能用[0]panic遮住加载错误。
func r41HostOrdinaryTarget(t *testing.T, prepared *sceneimport.Prepared, document *editdoc.Document, id string, body []byte, spec r41HostConsumer) render.Object {
	t.Helper()
	rawDOO, err := document.ReadOriginalMember("war3map.doo")
	if err != nil {
		t.Fatalf("PRE2 ordinary前提 id=%s Source=%s：读取原DOO：%v", id, document.State().SourcePath, err)
	}
	disk, err := doo.Parse(rawDOO)
	if err != nil || disk == nil || len(disk.Entries) != 1 || disk.Entries[0].TypeID != ([4]byte{'R', '0', '3', '6'}) || disk.Entries[0].Variation != 0 || disk.Entries[0].Life != 255 {
		t.Fatalf("PRE2 ordinary前提 id=%s：DOO原一作者R036/0/Life255不同，rawBytes=%d parsed=%+v err=%v", id, len(rawDOO), disk, err)
	}
	authors := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
	if len(authors) != 1 || authors[0].TypeID != ([4]byte{'R', '0', '3', '6'}) || authors[0].Variation != 0 || authors[0].Life != 255 || len(prepared.Placements) != 1 {
		t.Fatalf("PRE2 ordinary前提 id=%s：权威作者未保原DOO，Query=%+v preparedPlacements=%d Source=%s", id, authors, len(prepared.Placements), document.State().SourcePath)
	}
	profile, found := prepared.FindProfile([4]byte{'R', '0', '3', '6'}, 0)
	if !found || !profile.Ready || !profile.Editable || profile.Error != "" || profile.ConsumerReason != "" || strings.ToLower(strings.ReplaceAll(profile.Path, "/", "\\")) != "ordinary0.mdx" {
		t.Fatalf("PRE2 ordinary前提 id=%s：目标R036资源未完整接纳，found=%t Profile=%+v authors=%d Objects=%d Models=%d Source=%s", id, found, profile, len(authors), len(prepared.Scene.Objects), len(prepared.Scene.Models), document.State().SourcePath)
	}
	selected, err := document.ReadOriginalMember(profile.Path)
	if err != nil || !bytes.Equal(selected, body) {
		t.Fatalf("PRE2 ordinary前提 id=%s：实际选源%s不等冻结Consumer，gotBytes=%d wantBytes=%d err=%v", id, profile.Path, len(selected), len(body), err)
	}
	if len(prepared.Scene.Objects) != 1 {
		t.Fatalf("PRE2 ordinary前提 id=%s：实际Scene没有唯一目标，Profile=%+v authors=%+v Objects=%+v Models=%d", id, profile, authors, prepared.Scene.Objects, len(prepared.Scene.Models))
	}
	object := prepared.Scene.Objects[0]
	if object.ID.Slot != authors[0].Handle.Slot || object.ID.Generation != authors[0].Handle.Generation || object.Asset != profile.Asset || object.ModelSourceKey != profile.ModelSourceKey {
		t.Fatalf("PRE2 ordinary前提 id=%s：作者/Scene/profile完整绑定不同，author=%+v object=%+v Profile=%+v", id, authors[0], object, profile)
	}
	matched := 0
	for _, asset := range prepared.Scene.Models {
		if asset.Key != object.Asset || asset.SourceKey != object.ModelSourceKey {
			continue
		}
		matched++
		if asset.PRE2 == nil || asset.PRE2.Info().EmitterCount != 1 || (asset.Definition != nil) != spec.HasGeometry || (asset.Ribbon != nil) != spec.HasRibbon || asset.VisibilityDomain != mdx.PRE2VisibilityGame || asset.NodeDomain != mdx.ClassicNodeGameArithmetic || asset.RuntimeSourceKey == (render.LogicalSourceKey{}) {
			t.Fatalf("PRE2 ordinary前提 id=%s：实际资产消费者/完整域不等冻结声明，spec=%+v asset=%+v", id, spec, asset)
		}
	}
	if matched != 1 {
		t.Fatalf("PRE2 ordinary前提 id=%s：目标完整Asset/Source没有唯一实际资产，matches=%d object=%+v Models=%d", id, matched, object, len(prepared.Scene.Models))
	}
	return object
}

// 包含真实全局Step清理/采样顺序；只重用r36 pose helper会遗漏70AEE0前的flags重置。
func r41HostStep(t *testing.T, owner *ProcessRuntime, tick *uint32, doc *effectDocument, clock *playbackClock, ms int64) render.ModelFrameInput {
	t.Helper()
	now := time.Unix(400, 0).Add(time.Duration(ms) * time.Millisecond)
	*tick = uint32(ms)
	if err := owner.beginHostRound(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if err := clock.advance(now, false); err != nil {
		t.Fatal(err)
	}
	stamp := mdx.PRE2ClockStamp{DocID: doc.docID, Revision: doc.revision, TerrainOrder: doc.terrainOrder, SimulationRevision: clock.revision, SampleSerial: clock.lastSerial + 1, StepSerial: owner.stepSerial, PosePublishSerial: owner.poseSerial, CameraRevision: 1}
	if err := owner.globalStep(context.Background(), now, clock.paused || clock.suspended, stamp); err != nil {
		t.Fatal("正式全局FX步骤失败", err)
	}
	input, _, err := owner.publishEffects(context.Background(), doc, clock, r13EffectView(t), now)
	if err != nil {
		t.Fatal("PRE2实际发布未到完整冻结帧", err)
	}
	return input
}

func r41HostEmitter(t *testing.T, input render.ModelFrameInput, instance uint64) mdx.PRE2EmitterSnapshot {
	t.Helper()
	if input.PRE2 == nil {
		t.Fatal("实际帧缺PRE2冻结正文")
	}
	for n := 0; n < input.PRE2.EmitterCount(); n++ {
		emitter, err := input.PRE2.Emitter(n)
		if err != nil {
			t.Fatal(err)
		}
		if emitter.ModelInstanceID == instance {
			if emitter.VisibilityDomain != mdx.PRE2VisibilityGame || emitter.NodeDomain != mdx.ClassicNodeGameArithmetic {
				t.Fatal("实际snapshot不是同源独立Visibility/Node策略")
			}
			return emitter
		}
	}
	t.Fatal("实际模型实例没有PRE2 emitter")
	return mdx.PRE2EmitterSnapshot{}
}

func TestR41HostGamePRE2VisibilityLifecycle(t *testing.T) {
	t.Run("ordinary_derived_publish_f_and_author_history", func(t *testing.T) {
		for _, id := range []string{"plain_hermite", "geos_hermite", "geos_mixed_hermite", "plain_single", "geos_mixed_single"} {
			owner, tick := r36HostOwner(t)
			formal, document := r41HostPrepared(t, owner, id, false)
			p := r33RuntimePrepared(formal)
			doc, clock, _ := r36HostInstall(t, owner, tick, p)
			object := p.Scene.Objects[0]
			model := doc.objects[object.ID]
			speed, paused, sequence, frame := 0.001, false, int32(0), int32(1)
			if !r36HostControl(t, clock, PlaybackControl{Speed: &speed, Paused: &paused, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}}) {
				t.Fatal("实际低正速/seek控制没有发生")
			}
			r41HostStep(t, owner, tick, doc, clock, 250)
			first := r41HostStep(t, owner, tick, doc, clock, 500)
			second := r41HostStep(t, owner, tick, doc, clock, 750)
			a, b := r41HostEmitter(t, first, model.key.ModelInstanceID), r41HostEmitter(t, second, model.key.ModelInstanceID)
			if len(a.Live) == 0 || len(b.Live) <= len(a.Live) {
				t.Fatal("Game Hermite/单键F1没有在两个真实正delta重复出生", id, len(a.Live), len(b.Live))
			}
			current := doc.objects[object.ID]
			if current.ribbon == nil {
				if !current.pre2VisibilityF || !current.ribbonAnchored || current.ribbonAnchor != clock.objects[object.ID] {
					t.Fatal("独立plain F没有随实际控制/成功pose接纳")
				}
				q, err := current.definition.QuoteVisibilityWork(mdx.PRE2VisibilityGame)
				info := second.PRE2.Info()
				stamp := mdx.RibbonFrameStamp{DocID: info.DocID, Revision: info.Revision, TerrainOrder: info.TerrainOrder, SimulationRevision: info.SimulationRevision, SampleSerial: info.SampleSerial, PosePublishSerial: info.PosePublishSerial, CameraRevision: info.CameraRevision}
				plan, _, _, quoteErr := owner.planRibbonFrame(doc, clock, stamp, true)
				if err != nil || quoteErr != nil || plan.work != q {
					t.Fatal("独立PRE2被无Ribbon早返漏掉工作预扣", err, quoteErr)
				}
				global, stop := uint32(1), true
				if !r36HostControl(t, clock, PlaybackControl{Paused: &stop, GlobalElapsedMS: &global}) {
					t.Fatal("普通PRE2真实global控制未改变代")
				}
				r41HostStep(t, owner, tick, doc, clock, 750)
				if next := doc.objects[object.ID]; !next.pre2VisibilityF || next.ribbonGlobalRevision != clock.ribbonGlobalRevision {
					t.Fatal("plain F未随真实global控制重新接纳")
				}
				if strings.HasSuffix(id, "_hermite") {
					for _, target := range []int32{0, 1} {
						if !r36HostControl(t, clock, PlaybackControl{Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, FrameMS: &target}}}) {
							t.Fatal("实际plain seek误作noop")
						}
						seek := r41HostStep(t, owner, tick, doc, clock, 750)
						if (r41HostEmitter(t, seek, model.key.ModelInstanceID).RuntimeFlags&1 != 0) != (target == 1) {
							t.Fatal("paused真实Frame0/1没有重设KP2V布尔")
						}
					}
				}
			} else if current.publication == nil || current.publication.Info().VisibilityDomain != mdx.PRE2VisibilityGame || current.pre2VisibilityF {
				t.Fatal("mixed未用真实opaque策略或误用了plain F")
			}
			// R46起普通目录按“有scalar或合格节点”准入，纯PRE2对象带节点姿态也进scalarObjects（R46计划§普通无Ribbon），
			// 原“整个目录为空”断言随之过时。改为逐项核：无GEOS定义时不得有标量完整键、ScalarState或ScalarResult。
			if doc.assets[current.asset].Definition == nil {
				for oid, s := range doc.scalarObjects {
					if s.fullKey != (mdx.ClassicDefinitionKey{}) || s.state != nil || s.result != nil {
						t.Fatal("纯PRE2被制造GEOS ScalarState", oid)
					}
				}
			}
			if id == "geos_mixed_single" {
				authors := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
				apply := func(change editdoc.ChangeSet) {
					t.Helper()
					delta, err := bridgeDelta(change, p, p.Scene.Revision)
					if err != nil {
						t.Fatal(err)
					}
					if err = owner.maintainEffects(context.Background(), doc, delta); err != nil {
						t.Fatal(err)
					}
					if err = clock.apply(delta); err != nil {
						t.Fatal(err)
					}
					updatePreparedMirror(p, change)
					p.Scene.Revision = change.Revision
					r41HostStep(t, owner, tick, doc, clock, 750)
				}
				change, err := document.Apply(editdoc.Meta{CommandID: "r41-visibility-move", ExpectedRevision: document.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Position: [3]float32{32, 0, 0}, Scale: [3]float32{1, 1, 1}}}})
				if err != nil {
					t.Fatal(err)
				}
				apply(change)
				change, err = document.Undo(editdoc.Meta{CommandID: "r41-visibility-undo", ExpectedRevision: document.State().Revision})
				if err != nil {
					t.Fatal(err)
				}
				apply(change)
				if !reflect.DeepEqual(authors, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) {
					t.Fatal("Visibility续态进入作者Undo")
				}
				change, err = document.Redo(editdoc.Meta{CommandID: "r41-visibility-redo", ExpectedRevision: document.State().Revision})
				if err != nil {
					t.Fatal(err)
				}
				apply(change)
				if p.Scene.Objects[0].Asset != object.Asset || p.Scene.Objects[0].ModelSourceKey != object.ModelSourceKey {
					t.Fatal("作者历史改变PRE2完整来源")
				}
			}
		}
		for _, id := range []string{"geos_hermite", "geos_mixed_hermite"} {
			owner, tick := r36HostOwner(t)
			formal, _ := r41HostPrepared(t, owner, id, true)
			doc, clock, initial := r36HostInstall(t, owner, tick, r33RuntimePrepared(formal))
			last := r41HostStep(t, owner, tick, doc, clock, 1)
			if len(initial.DerivedModels) == 0 || len(last.DerivedModels) == 0 {
				t.Fatal("PRE2派生不是实际水/岸浪实例")
			}
			for _, derived := range last.DerivedModels {
				emitter := r41HostEmitter(t, last, derived.ModelInstanceID)
				asset := doc.assets[playbackAsset{derived.Asset, derived.SourceKey}]
				if emitter.DefinitionKey != asset.PRE2.Info().Key || asset.VisibilityDomain != mdx.PRE2VisibilityGame {
					t.Fatal("派生实际PRE2与完整来源不匹配")
				}
				if asset.Ribbon != nil && (derived.Publication == nil || derived.Publication.Info().VisibilityDomain != asset.VisibilityDomain || derived.Publication.ClassicInput(255).Time != derived.Time) {
					t.Fatal("派生opaque策略/自身视觉Time不一致")
				}
			}
		}
	})
	t.Run("warm_pending_abort_and_new_doc_cold", func(t *testing.T) {
		owner, tick := r36HostOwner(t)
		formal, document := r41HostPrepared(t, owner, "geos_mixed_hermite", false)
		p := r33RuntimePrepared(formal)
		doc, clock, _ := r36HostInstall(t, owner, tick, p)
		object := p.Scene.Objects[0]
		accepted := r37HostSeek(t, owner, tick, doc, clock, object, 1)
		before, system, pose, random := doc.objects[object.ID], owner.system, owner.poseSerial, r8AppPeek(t, owner.random)
		owner.ownerWorkspace = effectMetadataLimit
		if _, _, err := owner.publishEffects(context.Background(), doc, clock, r13EffectView(t), time.Unix(400, 0)); err == nil || owner.system != system || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random || doc.objects[object.ID].publication != before.publication {
			t.Fatal("预算失败改变PRE2候选或既有F/hint owner")
		}
		owner.ownerWorkspace = 0
		if err := owner.modelFrameResult(context.Background(), doc, accepted, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		retry := r36HostStep(t, owner, tick, doc, clock, 0)
		if owner.poseSerial != pose || owner.system == nil || doc.objects[object.ID].publication == nil || doc.objects[object.ID].publication.Info().VisualKey != before.publication.Info().VisualKey || r8AppPeek(t, owner.random) != random {
			t.Fatal("pending重封重新推进PRE2逻辑pose")
		}
		if err := owner.modelFrameResult(context.Background(), doc, retry, nil); err != nil {
			t.Fatal(err)
		}
		keptPublication := doc.objects[object.ID].publication
		fresh, err := sceneimport.PrepareRecovery(context.Background(), document, formal)
		if err != nil {
			t.Fatal("完整Native/Pathing/Terrain/Special根恢复失败", err)
		}
		warm, err := owner.installEffects(context.Background(), r33RuntimePrepared(fresh), doc, nil)
		if err != nil || warm != doc || doc.objects[object.ID].publication != keptPublication || !doc.reframe {
			t.Fatal("同Doc策略恢复清掉已接纳实例", err)
		}
		r36HostStep(t, owner, tick, doc, clock, 0)
		if owner.poseSerial != pose || r8AppPeek(t, owner.random) != random || accepted.PRE2.Info().Digest == ([32]byte{}) || retry.PRE2.Info().Digest == ([32]byte{}) {
			t.Fatal("warm新Scene重算pose或丢完整冻结身份")
		}
		bad := *fresh
		bad.Scene = fresh.Scene
		bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
		for n := range bad.Scene.Models {
			if bad.Scene.Models[n].PRE2 != nil {
				bad.Scene.Models[n].VisibilityDomain = mdx.PRE2VisibilityLegacy
			}
		}
		if _, err = owner.installEffects(context.Background(), r33RuntimePrepared(&bad), doc, nil); err == nil || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random {
			t.Fatal("同physical错误执行域被暖接纳")
		}
		state := document.State()
		coldOwner, coldTick := r36HostOwner(t)
		coldPrepared, coldDocument := r40HostOpen(t, state.SourcePath, formal, "r41-visibility-cold", coldOwner.random)
		coldBody, coldSpec := r41HostSource(t, "geos_mixed_hermite")
		coldSource, err := mdx.ParseSource(coldBody)
		if err != nil {
			t.Fatal(err)
		}
		coldPixel, err := document.ReadOriginalMember("native.tga")
		if err != nil {
			t.Fatal(err)
		}
		coldMembers := r41HostMemberExpectations(t, "ordinary0.mdx", coldBody, coldPixel, coldSource)
		r41HostDocumentMembers(t, coldDocument, "cold/geos_mixed_hermite", coldMembers)
		coldObject := r41HostOrdinaryTarget(t, coldPrepared, coldDocument, "cold/geos_mixed_hermite", coldBody, coldSpec)
		coldDoc, _, coldInput := r36HostInstall(t, coldOwner, coldTick, r33RuntimePrepared(coldPrepared))
		coldModel := coldDoc.objects[coldObject.ID]
		r41HostEmitter(t, coldInput, coldModel.key.ModelInstanceID)
		if coldDoc.docID == doc.docID || coldModel.publication == before.publication || coldOwner.system == owner.system || document.State() != state {
			t.Fatal("新Doc复用了旧暖运行体或改作者根")
		}

		// 以下只冻结CPU已接纳View夹具，不冒真实Renderer.SetView或GPU Present。
		now := time.Unix(400, 0)
		for _, variant := range []struct {
			name           string
			paused, resize bool
		}{{"正常相机", false, false}, {"paused相机", true, false}, {"正尺寸", false, true}} {
			viewOwner, viewTick := r36HostOwner(t)
			viewDoc, viewClock, _ := r36HostInstall(t, viewOwner, viewTick, p)
			r37HostSeek(t, viewOwner, viewTick, viewDoc, viewClock, object, 1)
			if !variant.paused {
				paused := false
				if !r36HostControl(t, viewClock, PlaybackControl{Paused: &paused}) {
					t.Fatal("固定交错的正常播放必须是真正控制", variant.name)
				}
			}
			controller := &Controller{camera: FitCamera(formal.Terrain), width: 1280, height: 780, lifecycle: HostActive}
			view1, err := controller.camera.View(controller.width, controller.height)
			if err != nil || view1.Revision != 1 {
				t.Fatal("固定交错V1夹具不同", variant.name, err)
			}
			committed := render.Status{View: view1}
			if variant.resize {
				err = controller.HostState(HostActive, 1600, 900)
			} else {
				next := controller.camera
				next.Eye[0] += 32
				err = controller.SetCamera(next)
			}
			if err != nil || controller.camera.Revision != 2 || !controller.cameraPending {
				t.Fatal("夹入的相机／尺寸没有保期望V2和pending", variant.name, err)
			}
			checkHeader := func(input render.ModelFrameInput, revision uint64) {
				t.Helper()
				if input.PRE2 == nil || input.PRE2.EmitterCount() != 1 || input.PRE2Bindings == nil || len(input.PRE2DrawModels) != 1 || input.ModelPublications == nil {
					t.Fatal("固定交错未保一个真实mixed PRE2和完整目录", variant.name)
				}
				info := input.PRE2.Info()
				model := viewDoc.objects[object.ID]
				if model.publication == nil || info.CameraRevision != revision || info.SampleSerial != input.SampleSerial || info.SimulationRevision != input.SimulationRevision || model.publication.Info().CameraRevision != revision {
					t.Fatal("固定交错PRE2／opaque头混入期望相机或裂开采样代", variant.name, revision)
				}
				modelTime := model.publication.ClassicInput(255).Time
				emitter := r41HostEmitter(t, input, model.key.ModelInstanceID)
				asset := viewDoc.assets[model.asset]
				boundAsset, boundSource, err := input.PRE2Bindings.ResolvePRE2Binding(model.key.ModelInstanceID)
				if err != nil || boundAsset != object.Asset || boundSource != object.ModelSourceKey || emitter.DefinitionKey != asset.PRE2.Info().Key || modelTime.Sequence != 0 || modelTime.FrameMS != 1 || viewClock.paused != variant.paused {
					t.Fatal("固定交错改变实际来源／Frame1／暂停语义", variant.name, err)
				}
				if !controller.cameraPending || controller.camera.Revision != 2 {
					t.Fatal("CPU发布消费了尚未SetView的期望代", variant.name)
				}
			}
			first, _, err := viewOwner.publishEffects(context.Background(), viewDoc, viewClock, committed.View, now)
			if err != nil {
				t.Fatal("固定交错V1发布失败", variant.name, err)
			}
			checkHeader(first, 1)
			view2, err := controller.camera.View(controller.width, controller.height)
			if err != nil || view2.Revision != 2 || variant.resize && (view2.Width != 1600 || view2.Height != 900) {
				t.Fatal("下一已接纳V2夹具不同", variant.name, err)
			}
			second, _, err := viewOwner.publishEffects(context.Background(), viewDoc, viewClock, view2, now)
			if err != nil || second.SampleSerial <= first.SampleSerial {
				t.Fatal("下一已接纳View未用新attempt", variant.name, err)
			}
			checkHeader(second, 2)
		}

		// 沿既有R5零renderer真实入口拒绝：没有已接纳View不能先发布逻辑pose。
		for _, paused := range []bool{false, true} {
			rejectOwner, rejectTick := r36HostOwner(t)
			rejectDoc, rejectClock, _ := r36HostInstall(t, rejectOwner, rejectTick, p)
			r37HostSeek(t, rejectOwner, rejectTick, rejectDoc, rejectClock, object, 1)
			if !paused && !r36HostControl(t, rejectClock, PlaybackControl{Paused: &paused}) {
				t.Fatal("零View正常播放必须是真正控制")
			}
			controller := &Controller{ctx: context.Background(), runtime: rejectOwner, fx: rejectDoc, playback: rejectClock, renderer: &render.Renderer{}, ownerNow: now, camera: FitCamera(formal.Terrain), width: 1280, height: 780, lifecycle: HostActive, jobs: map[string]Job{"pending": {ID: "pending", Status: "state_accepted"}}}
			next := controller.camera
			next.Eye[0] += 32
			if err := controller.SetCamera(next); err != nil || controller.camera.Revision != 2 || !controller.cameraPending {
				t.Fatal("零View拒绝未建合法期望V2", err)
			}
			keptClock, keptSystem, keptPose, keptRandom := *rejectClock, rejectOwner.system, rejectOwner.poseSerial, r8AppPeek(t, rejectOwner.random)
			keptBundle, keptSnapshot, keptOpaque := rejectDoc.lastBundle, rejectDoc.lastSnapshot, rejectDoc.objects[object.ID].publication
			err := controller.prepareModelFrame()
			if err == nil || !strings.Contains(err.Error(), "效果发布Doc/相机身份无效") || !controller.renderBlocked {
				t.Fatal("无已接纳View没有在真实prepare入口拒绝", paused, err)
			}
			if controller.playback != rejectClock || !reflect.DeepEqual(*rejectClock, keptClock) || rejectOwner.system != keptSystem || rejectOwner.poseSerial != keptPose || r8AppPeek(t, rejectOwner.random) != keptRandom || rejectDoc.lastBundle != keptBundle || rejectDoc.lastSnapshot != keptSnapshot || rejectDoc.objects[object.ID].publication != keptOpaque {
				t.Fatal("无已接纳View却提前发布pose／候选／clock", paused)
			}
			job := controller.jobs["pending"]
			if !controller.cameraPending || controller.camera.Revision != 2 || job.Status != "state_accepted" || job.Receipt != nil || !job.CompletedUTC.IsZero() {
				t.Fatal("无View拒绝吞pending或伪造作业完成", paused)
			}
		}

		noRuntimeClock := r33AppClock(t, p)
		noRuntimeClock.lastSerial, noRuntimeClock.readySerial, noRuntimeClock.readyRevision = 7, 7, noRuntimeClock.revision
		noRuntime := &Controller{lifecycle: HostActive, renderer: &render.Renderer{}, playback: noRuntimeClock}
		if err := noRuntime.prepareModelFrame(); err == nil || !noRuntime.renderBlocked || noRuntimeClock.lastSerial != 8 || noRuntimeClock.readySerial != 7 {
			t.Fatal("无runtime真实拒绝改变占号／ready或吞失败", err)
		}
	})
}

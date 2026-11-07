package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

type r45HostCase struct {
	ID                  string
	Format, SourceBytes int
	SourceBase64        []byte
	Structure           struct{ HasGeometry, HasPRE2, HasRibbon bool }
	ExpectedIdentity    struct{ NativeDefinitionKeyHex string }
}

// 使用独立事前夹具，不调用旧typed入口解析8B源或以产品输出反推预期。
func r45HostSource(t *testing.T, id string) r45HostCase {
	t.Helper()
	name := filepath.Join("..", "war3", "mdx", "testdata", "r45_krtx_native8_reference.json")
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		SchemaVersion int
		Policy        string
		Cases         []r45HostCase
	}
	if err = json.Unmarshal(raw, &fixture); err != nil || fixture.SchemaVersion != 1 || fixture.Policy != "r45-krtx-native8-independent-v1" || len(fixture.Cases) != 24 {
		t.Fatal("R45宿主持久夹具格式不同", err)
	}
	var result r45HostCase
	count := 0
	for _, item := range fixture.Cases {
		if item.ID == id {
			result, count = item, count+1
		}
	}
	if count != 1 || result.Format != int(mdx.ClassicBinaryMDX) || len(result.SourceBase64) != result.SourceBytes || !result.Structure.HasPRE2 || !result.Structure.HasRibbon || !bytes.HasPrefix(result.SourceBase64, []byte("MDLX")) {
		t.Fatal("R45混合源资格不同", id, count)
	}
	return result
}

// 从R36完整冷母本沿公开MPQ和Prepare接线，普通与岸浪都指向同一实际文件。
func r45HostPrepared(t *testing.T, owner *ProcessRuntime, c r45HostCase) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	base, previous := r36HostPrepared(t, true, false)
	original, err := os.ReadFile(previous.State().SourcePath)
	if err != nil {
		t.Fatal(err)
	}
	pixel, err := previous.ReadOriginalMember("native.tga")
	if err != nil {
		t.Fatal(err)
	}
	table, err := previous.ReadOriginalMember(`doodads\doodads.slk`)
	if err != nil {
		t.Fatal(err)
	}
	before := bytes.Clone(table)
	table = bytes.Replace(table, []byte("C;X4;K\"pathTex\"\n"), []byte("C;X4;K\"pathTex\"\nC;X5;K\"shadow\"\n"), 1)
	if bytes.Equal(before, table) {
		t.Fatal("R45普通profile表头不存在")
	}
	table = append(table, []byte("C;X1;Y2;K\"R036\"\nC;X2;K\"shore\\good\\good\"\nC;X3;K1\nC;X4;K\"_\"\nC;X5;K0\n")...)
	rawDOO, err := previous.ReadOriginalMember("war3map.doo")
	if err != nil {
		t.Fatal(err)
	}
	objects, err := doo.Parse(rawDOO)
	if err != nil {
		t.Fatal(err)
	}
	objects.Entries = []doo.Entry{{TypeID: [4]byte{'R', '0', '3', '6'}, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1, UniqueID: 1}}
	rawDOO, err = objects.Build()
	if err != nil {
		t.Fatal(err)
	}
	cliffs := []byte("ID;PWXL;N;E\nC;X1;Y1;K\"ID\"\nC;X2;K\"cliffModelDir\"\nC;X3;K\"rampModelDir\"\nC;X4;K\"groundTile\"\nC;X5;K\"upperTile\"\nC;X6;K\"texDir\"\nC;X7;K\"texFile\"\nC;X1;Y2;K\"CLIF\"\nC;X2;K\"Cliffs\"\nC;X3;K\"CliffTrans\"\nC;X4;K\"Ldrt\"\nC;X5;K\"Ldrt\"\nC;X6;K\"replacement\"\nC;X7;K\"cliff\"\n")
	filename := filepath.Join(t.TempDir(), "r45-native-host.w3x")
	if err = os.WriteFile(filename, original, 0600); err != nil {
		t.Fatal(err)
	}
	archive, err := mpq.OpenRW(filename)
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string][]byte{
		`shore\good\good0.mdx`:      c.SourceBase64,
		`r44\atlas.tga`:             pixel,
		`doodads\doodads.slk`:       table,
		`terrainart\clifftypes.slk`: cliffs,
		"war3map.doo":               rawDOO,
	} {
		if err = archive.Upsert(name, body); err != nil {
			_ = archive.Close()
			t.Fatal(err)
		}
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err = previous.Close(); err != nil {
		t.Fatal(err)
	}
	p, doc := r40HostOpen(t, filename, base, "r45-native-host", owner.random)
	profile, found := p.FindProfile([4]byte{'R', '0', '3', '6'}, 0)
	if !found || !profile.Ready || !profile.Editable || len(p.Scene.Objects) != 1 || !p.TopologyReady() || !p.RampReady() || p.Shore == nil || !p.Shore.Complete() || !p.Shore.UsesGameStand() {
		t.Fatalf("R45正式普通／岸浪准备前置不同：profile=%+v shore=%+v", profile, p.Shore)
	}
	selected, err := doc.ReadOriginalMember(profile.Path)
	if err != nil || !bytes.Equal(selected, c.SourceBase64) {
		t.Fatal("普通DOO未读冻结原始正文", profile.Path, err)
	}
	object := p.Scene.Objects[0]
	var ordinary render.ModelAsset
	foundAsset := false
	for _, asset := range p.Scene.Models {
		if asset.Key == object.Asset && asset.SourceKey == object.ModelSourceKey {
			ordinary, foundAsset = asset, true
		}
	}
	if !foundAsset || ordinary.PRE2 == nil || ordinary.Ribbon == nil || (ordinary.Definition != nil) != c.Structure.HasGeometry || ordinary.RuntimeSourceKey == (render.LogicalSourceKey{}) || fmt.Sprintf("%x", ordinary.Ribbon.Info().Key) != c.ExpectedIdentity.NativeDefinitionKeyHex {
		t.Fatal("普通profile未绑定真实native混合定义", c.ID)
	}
	for _, family := range p.Shore.Families {
		if family.DeclaredCount != 1 || len(family.Slots) != 1 {
			t.Fatal("岸浪声明没有完整槽")
		}
		slot := family.Slots[0]
		if slot.State != sceneimport.ShoreSlotReady || slot.Format != mdx.ClassicBinaryMDX || !strings.EqualFold(strings.ReplaceAll(slot.Selected, `\`, "/"), strings.ReplaceAll(profile.Path, `\`, "/")) || slot.Asset.RuntimeSourceKey != ordinary.RuntimeSourceKey || slot.Asset.PRE2 == nil || slot.Asset.Ribbon == nil || slot.Asset.PRE2.Info().Key != ordinary.PRE2.Info().Key || slot.Asset.Ribbon.Info().Key != ordinary.Ribbon.Info().Key {
			t.Fatal("普通／岸浪没有引用同一实际源与定义", c.ID, slot.Selected, profile.Path)
		}
	}
	return p, doc
}

// 事务先读取期望序列再Abort；实际构造随后提交同一进程CRT。
func r45HostRandomSequence(t *testing.T, owner *ProcessRuntime, n int) []uint32 {
	t.Helper()
	tx, err := owner.random.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	values := make([]uint32, n)
	for i := range values {
		values[i], err = tx.Next15()
		if err != nil {
			t.Fatal(err)
		}
	}
	return values
}

func r45HostSetup(t *testing.T, id string) (*ProcessRuntime, *uint32, *sceneimport.Prepared, *editdoc.Document, *effectDocument, *playbackClock) {
	t.Helper()
	owner, tick := r36HostOwner(t)
	p, document := r45HostPrepared(t, owner, r45HostSource(t, id))
	r42HostMaintain(t, p, document, owner, nil, nil, 1, true)
	fx, err := owner.installEffects(context.Background(), p, nil, nil)
	if err != nil {
		t.Fatal("R45真实ProcessRuntime未接纳", err)
	}
	return owner, tick, p, document, fx, r33AppClock(t, p)
}

func TestR45HostGameKRTXNativeWireLifecycle(t *testing.T) {
	t.Run("mixed_ordinary_shore_pre2_prototype_and_crt", func(t *testing.T) {
		for _, id := range []string{"mixed_fx_mode2", "mixed_geos_mode3"} {
			owner, tick := r36HostOwner(t)
			p, document := r45HostPrepared(t, owner, r45HostSource(t, id))
			r42HostMaintain(t, p, document, owner, nil, nil, 1, true)
			expected := r45HostRandomSequence(t, owner, 1100)
			// 原型安装前的seed1流和下方首粒子位字由根事前独立冻结；局部流依据R13独立字节表。
			firstWords := []uint32{41, 18467, 6334, 26500, 19169, 15724, 11478, 29358, 26962, 24464, 5705, 28145}
			if !reflect.DeepEqual(expected[:len(firstWords)], firstWords) {
				t.Fatal("安装前CRT不是事前冻结的seed1序列", id, expected[:len(firstWords)])
			}
			fx, err := owner.installEffects(context.Background(), p, nil, nil)
			if err != nil {
				t.Fatal("R45真实混合实例未安装", id, err)
			}
			object := p.Scene.Objects[0]
			ordinary, ok := fx.objects.lookup(object.ID)
			if !ok {
				t.Fatal("普通作者未构造真实混合实例", id)
			}
			asset := fx.assets[ordinary.asset]
			prototype, ok := owner.prototypes[asset.RuntimeSourceKey]
			if !ok || prototype.Definition == nil || prototype.Ribbon == nil || ordinary.definition != prototype.Definition || ordinary.ribbon == nil || prototype.Definition.Info().Key != asset.PRE2.Info().Key || prototype.RibbonDefinition.Info().Key != asset.Ribbon.Info().Key {
				t.Fatal("普通源未进入真实共享原型", id)
			}
			shoreCount := 0
			var firstShore effectModel
			for _, models := range fx.chunks {
				for _, model := range models {
					if shoreCount == 0 || model.key.ModelInstanceID < firstShore.key.ModelInstanceID {
						firstShore = model
					}
					shoreCount++
					shoreAsset := fx.assets[model.asset]
					if shoreAsset.RuntimeSourceKey != asset.RuntimeSourceKey || model.definition != prototype.Definition || model.ribbon == nil || model.ribbon == ordinary.ribbon || model.key == ordinary.key {
						t.Fatal("岸浪未clone同一实际源原型", id)
					}
				}
			}
			draws := 2 + 2 + 4*shoreCount
			if shoreCount == 0 || firstShore.key.ModelInstanceID <= ordinary.key.ModelInstanceID || draws >= len(expected) || len(owner.prototypes) != 1 || owner.system.Cost().PrototypeCount != 1 || owner.system.Cost().ModelCount != uint64(shoreCount+1) || r8AppPeek(t, owner.random) != expected[draws] {
				t.Fatal("同源PRE2原型、实例或CRT抽数不同", id, shoreCount, draws)
			}
			clock := r33AppClock(t, p)
			speed, paused, sequence, frame := 0.001, false, int32(0), int32(1)
			if !r36HostControl(t, clock, PlaybackControl{Speed: &speed, Paused: &paused, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}}) {
				t.Fatal("普通Game帧控制未接纳")
			}
			input := r41HostStep(t, owner, tick, fx, clock, 0)
			r44HostRibbon(t, input, ordinary.key.ModelInstanceID)
			published := fx.objects.get(object.ID).publication
			if input.PRE2 == nil || input.Ribbon == nil || published == nil || published.Info().VisualFrameMS != 1 {
				t.Fatal("混合PRE2／Ribbon未到真实发布", id)
			}
			r41HostEmitter(t, input, ordinary.key.ModelInstanceID)
			r41HostStep(t, owner, tick, fx, clock, 250)
			input = r41HostStep(t, owner, tick, fx, clock, 500)
			ordinary = fx.objects.get(object.ID)
			foundShore := false
			for _, models := range fx.chunks {
				for _, model := range models {
					if model.key == firstShore.key {
						firstShore, foundShore = model, true
					}
				}
			}
			// 若先抽Stand再clone，岸浪首粒子Age为0x3eda7089；总抽数不变，不能只核末词。
			for _, want := range []struct {
				name    string
				model   effectModel
				ageBits uint32
			}{{"普通", ordinary, 0x3ef3048a}, {"首个岸浪", firstShore, 0x3ea64735}} {
				if want.name == "首个岸浪" && !foundShore || want.model.publication == nil || !want.model.publication.Info().PosePublished {
					t.Fatal("500ms实际实例没有完整pose", id, want.name)
				}
				emitter := r41HostEmitter(t, input, want.model.key.ModelInstanceID)
				if emitter.Generation != want.model.key.Generation || emitter.SourceOrdinal != 0 || emitter.DefinitionKey != prototype.Definition.Info().Key || len(emitter.Live) != 1 || emitter.Live[0].PoolSlot != 8 || math.Float32bits(emitter.Live[0].Particle.Age) != want.ageBits {
					t.Fatal("500ms实际首粒子与冻结的CRT构造顺序不同", id, want.name, emitter)
				}
			}
			frozen, ring := r44HostRibbon(t, input, ordinary.key.ModelInstanceID)
			// R45事前GPU期望的slot1前六UV；world位置不套另一个对象的预期。
			wantUV := [6][2]float32{{0, 0.5625}, {0.5, 0.5625}, {0, 0.5}, {0.5, 0.5}, {0, 0.5}, {0.5, 0.5}}
			if ring.VertexCount != 20 || ring.IndexCount != 6 {
				t.Fatal("真实普通环未达到冻结三pose形态", id, ring)
			}
			for n, expectedUV := range wantUV {
				vertex, e := input.Ribbon.Vertex(int(frozen.EmitterFirst), uint32(n))
				if e != nil || math.Float32bits(vertex.UV[0]) != math.Float32bits(expectedUV[0]) || math.Float32bits(vertex.UV[1]) != math.Float32bits(expectedUV[1]) {
					t.Fatal("实际普通RIBB未消费冻结slot1 UV", id, n, vertex.UV, e)
				}
			}
		}
	})
	t.Run("author_undo_redo_abort_pending_and_warm", func(t *testing.T) {
		owner, tick, p, document, fx, clock := r45HostSetup(t, "mixed_geos_mode3")
		object := p.Scene.Objects[0]
		initial := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
		surface, err := newTerrainSurface(p)
		if err != nil || surface == nil || !p.TopologyReady() {
			t.Fatal("作者测试缺完整地形前驱", err)
		}
		apply := func(change editdoc.ChangeSet) {
			t.Helper()
			delta, err := bridgeDelta(change, p, p.Scene.Revision)
			if err != nil {
				t.Fatal(err)
			}
			if change.Terrain == nil || change.Terrain.AfterSurface() == nil || change.Terrain.AfterBlight() == nil {
				t.Fatal("作者变更缺完整同体地形后态")
			}
			clockPatch, err := clock.plan(delta)
			if err != nil {
				t.Fatal(err)
			}
			terrainPlan, err := planTerrainDelta(surface, p, delta)
			if err != nil {
				t.Fatal(err)
			}
			defer terrainPlan.abort()
			if err = acceptWaterTransition(clock, p, change.Terrain); err != nil {
				t.Fatal(err)
			}
			if err = owner.maintainEffects(context.Background(), fx, delta); err != nil {
				t.Fatal(err)
			}
			if err = publishWaterMirror(p, clock, change.Terrain); err != nil {
				t.Fatal(err)
			}
			clock.commit(clockPatch)
			// 只模拟CPU成功接纳后的同体镜像交接；GPU Apply由独立验收证明。
			publishTerrainMirror(p, terrainPlan, change.Terrain.AfterSurface())
			p.Scene.Blight.State = change.Terrain.AfterBlight()
			p.Blight.State = p.Scene.Blight.State
			updatePreparedMirror(p, change)
			p.Scene.Revision = change.Revision
			accepted, err := document.TerrainRuntime(p.Scene.DocID, p.Scene.Revision)
			if err != nil || !p.TopologyReady() || accepted.DocID != change.DocID || accepted.Revision != change.Revision || accepted.Schedule.Order != change.Terrain.Info().AfterOrder || accepted.Surface != change.Terrain.AfterSurface() || accepted.Surface != p.Cliffs.State || accepted.Surface != p.Scene.Cliffs.State || accepted.Blight != change.Terrain.AfterBlight() || accepted.Blight != p.Blight.State || accepted.Blight != p.Scene.Blight.State || accepted.NativePoints != p.Scene.NativePoints || fx.docID != accepted.DocID || fx.revision != accepted.Revision || fx.terrainOrder != accepted.Schedule.Order || fx.native != accepted.NativePoints || fx.schedule != accepted.Surface {
				t.Fatal("作者CPU接纳未保同Doc／revision／Order及地形镜像", err)
			}
		}
		change, err := document.Apply(editdoc.Meta{CommandID: "r45-native-move", ExpectedRevision: document.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Position: [3]float32{32, 0, 0}, Scale: [3]float32{1, 1, 1}}}})
		if err != nil {
			t.Fatal(err)
		}
		apply(change)
		moved := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
		change, err = document.Undo(editdoc.Meta{CommandID: "r45-native-undo", ExpectedRevision: document.State().Revision})
		if err != nil {
			t.Fatal(err)
		}
		apply(change)
		if !reflect.DeepEqual(initial, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) {
			t.Fatal("Undo未还原作者")
		}
		change, err = document.Redo(editdoc.Meta{CommandID: "r45-native-redo", ExpectedRevision: document.State().Revision})
		if err != nil {
			t.Fatal(err)
		}
		apply(change)
		if !reflect.DeepEqual(moved, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) {
			t.Fatal("Redo未还原作者")
		}
		accepted := r41HostStep(t, owner, tick, fx, clock, 0)
		model := fx.objects.get(object.ID)
		r44HostRibbon(t, accepted, model.key.ModelInstanceID)
		beforeSystem, beforePose, beforeRandom := owner.system, owner.poseSerial, r8AppPeek(t, owner.random)
		beforePublication, beforeRibbon, beforeState := model.publication, model.ribbon, document.State()
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		_, _, rejected := owner.publishEffects(canceled, fx, clock, r13EffectView(t), time.Unix(400, 0))
		if !errors.Is(rejected, context.Canceled) || owner.system != beforeSystem || owner.poseSerial != beforePose || r8AppPeek(t, owner.random) != beforeRandom || fx.objects.get(object.ID).publication != beforePublication || fx.objects.get(object.ID).ribbon != beforeRibbon || document.State() != beforeState {
			t.Fatal("预算Abort改变作者、候选或CRT", rejected)
		}
		if err = owner.modelFrameResult(context.Background(), fx, accepted, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		retry := r36HostStep(t, owner, tick, fx, clock, 0)
		if owner.poseSerial != beforePose || r8AppPeek(t, owner.random) != beforeRandom || retry.Ribbon.Info().ClockDigest != accepted.Ribbon.Info().ClockDigest || fx.objects.get(object.ID).publication.Info().VisualKey != beforePublication.Info().VisualKey {
			t.Fatal("pending重封重新推进RIBB或CRT")
		}
		if err = owner.modelFrameResult(context.Background(), fx, retry, nil); err != nil {
			t.Fatal(err)
		}
		kept := fx.objects.get(object.ID).publication
		fresh, err := sceneimport.PrepareRecovery(context.Background(), document, p)
		if err != nil {
			t.Fatal("真实同Doc资源恢复", err)
		}
		warm, err := owner.installEffects(context.Background(), fresh, fx, nil)
		if err != nil || warm != fx || fx.objects.get(object.ID).publication != kept || !fx.reframe || r8AppPeek(t, owner.random) != beforeRandom {
			t.Fatal("同Doc暖恢复丢publication或重抽", err)
		}
		warmInput := r36HostStep(t, owner, tick, fx, clock, 0)
		r44HostRibbon(t, warmInput, model.key.ModelInstanceID)
		if owner.poseSerial != beforePose || r8AppPeek(t, owner.random) != beforeRandom || fx.objects.get(object.ID).publication.Info().VisualKey != kept.Info().VisualKey {
			t.Fatal("暖重封改变旧pose或CRT")
		}
	})
	t.Run("new_doc_cold_resource_identity", func(t *testing.T) {
		owner, tick, p, document, fx, clock := r45HostSetup(t, "mixed_geos_mode3")
		old := r41HostStep(t, owner, tick, fx, clock, 0)
		object := p.Scene.Objects[0]
		oldModel := fx.objects.get(object.ID)
		r44HostRibbon(t, old, oldModel.key.ModelInstanceID)
		oldAsset := fx.assets[oldModel.asset]
		state := document.State()
		coldOwner, coldTick := r36HostOwner(t)
		cold, coldDoc := r40HostOpen(t, state.SourcePath, p, "r45-native-cold", coldOwner.random)
		r42HostMaintain(t, cold, coldDoc, coldOwner, nil, nil, 1, true)
		coldFX, err := coldOwner.installEffects(context.Background(), cold, nil, nil)
		if err != nil {
			t.Fatal("新Doc冷实例安装失败", err)
		}
		coldClock := r33AppClock(t, cold)
		coldInput := r41HostStep(t, coldOwner, coldTick, coldFX, coldClock, 0)
		coldModel := coldFX.objects.get(cold.Scene.Objects[0].ID)
		coldAsset := coldFX.assets[coldModel.asset]
		r44HostRibbon(t, coldInput, coldModel.key.ModelInstanceID)
		if coldFX.docID == fx.docID || coldOwner.system == owner.system || coldModel.publication == oldModel.publication || coldAsset.RuntimeSourceKey != oldAsset.RuntimeSourceKey || coldAsset.PRE2.Info().Key != oldAsset.PRE2.Info().Key || coldAsset.Ribbon.Info().Key != oldAsset.Ribbon.Info().Key || document.State() != state {
			t.Fatal("新Doc冷建混淆运行体或丢失源身份")
		}
	})
}

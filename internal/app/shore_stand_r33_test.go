package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

const r33AppSequences = `Sequences 2 { Anim "Stand Edge" { Interval {0,999}, Rarity 5.05889368057251, } Anim "Stand Main" { Interval {1000,1999}, } }`
const r33AppStandSource = `Version { FormatVersion 800, }
Sequences 2 { Anim "Stand Edge" { Interval {0,999}, Rarity 5.05889368057251, } Anim "Stand Main" { Interval {1000,1999}, } }
Textures 1 { Bitmap { Image "native.blp", } }
Materials 1 { Material { Layer { FilterMode None, Unshaded, static TextureID 0, } } }
Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, Translation 2 { Linear, 0:{0,0,0}, 1000:{128,48,32}, } }
Geoset { Vertices 3 { {0,0,0},{32,0,0},{0,32,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }
PivotPoints 1 { {0,0,0}, }`

// 原R16文本按显式ID注册；本夹具要作为Game二进制源，遇见次序也必须是0..4。
func r33AppMixedStandSource(t *testing.T) []byte {
	t.Helper()
	source := strings.Replace(string(r16AppSource(true, true, true)), `Sequences 1 { Anim "Stand" { Interval {0,2000}, } }`, r33AppSequences, 1)
	start := strings.Index(source, "ParticleEmitter2")
	if start < 0 {
		t.Fatal("原混合源缺PRE2块")
	}
	end := strings.Index(source[start:], "RibbonEmitter")
	if end < 0 {
		t.Fatal("原混合源缺后继RIBB块")
	}
	end += start
	particle := source[start:end]
	source = source[:start] + source[end:]
	bone := strings.Index(source, `Bone "r16-bound"`)
	if bone < 0 {
		t.Fatal("原混合源缺末尾Bone槽")
	}
	// 只移动整块，保RIBB父链、PRE2属性与PIVT原槽；不改共享MDL编码器。
	return []byte(source[:bone] + particle + source[bone:])
}

func r33AssertGameMixedBinary(t *testing.T, source []byte) {
	t.Helper()
	parsed, err := mdx.ParseSource(source)
	if err != nil {
		t.Fatal("合法Game混合raw结构前置：", err)
	}
	kinds := []string{"RIBB", "RIBB", "RIBB", "PRE2", "BONE"}
	parents := []int32{1, -1, 0, 0, -1}
	if len(parsed.Nodes) != 5 || len(parsed.SourceNodes) != 5 || !reflect.DeepEqual(parsed.Pivots, [][3]float32{{}, {}, {}, {}, {11, 13, 17}}) {
		t.Fatal("Game混合raw未保五节点及原PIVT槽")
	}
	for n, kind := range kinds {
		for _, node := range []mdx.Node{parsed.SourceNodes[n], parsed.Nodes[n]} {
			if node.Kind != kind || node.FileObjectID != int32(n) || node.ObjectID != int32(n) || node.ParentID != parents[n] {
				t.Fatalf("Game混合raw源／视觉编号或父链错配：slot=%d node=%+v", n, node)
			}
		}
	}
	if len(parsed.ParticleEmitters2) != 1 || parsed.ParticleEmitters2[0].NodeIndex != 3 || len(parsed.RibbonEmitters) != 3 || len(parsed.Geosets) != 1 || !reflect.DeepEqual(parsed.Geosets[0].MatrixGroups, [][]uint32{{0}}) {
		t.Fatal("Game混合raw的效果索引或GEOS Bone槽不符")
	}
	for n, emitter := range parsed.RibbonEmitters {
		if emitter.NodeIndex != n {
			t.Fatal("RIBB实际节点索引未沿源0..2")
		}
	}
	if _, err = parsed.BuildParticleRig(); err != nil {
		t.Fatal("Game混合raw的PRE2父链前置：", err)
	}
	if _, err = parsed.BuildLegacyEffectRig("RIBB"); err != nil {
		t.Fatal("Game混合raw的RIBB父链前置：", err)
	}
}

// 完整容器走正式Prepare；Game私有mode、Asset和纹理不由宿主测试手填。
func r33AppPrepared(t *testing.T, effects, rejected, ordinary bool) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	source := []byte(r33AppStandSource)
	if effects {
		source = r33AppMixedStandSource(t)
	}
	binaryModel, err := mdx.CompileMDL(source)
	if err != nil {
		t.Fatal("双动作正式输入前置：", err)
	}
	if effects {
		r33AssertGameMixedBinary(t, binaryModel.Binary)
	}
	prepared, document := r9AppPrepared(t, 0, false, func(files, _ map[string][]byte) {
		terrain, parseErr := w3e.Parse(files["war3map.w3e"])
		if parseErr != nil {
			t.Fatal(parseErr)
		}
		for n := 0; n < 289; n++ {
			x, y := n%17, n/17
			point := []byte{128, 31, 0, 32, 0, 7, 2}
			if x >= 4 && x <= 12 && y >= 4 && y <= 12 {
				point[4] = 0x40
			}
			copy(terrain.Points[n*7:], point)
		}
		files["war3map.w3e"] = terrain.Build()
		binary.LittleEndian.PutUint32(files["war3map.w3i"][72:], binary.LittleEndian.Uint32(files["war3map.w3i"][72:])|1<<11|1<<12)
		row := map[string]string{"height": "0", "cells": "2", "numtex": "1", "texrate": "1", "texoffset": "0", "lighting": "1", "alphamode": "0", "texfile": `water\frame`, "revx": "1", "revy": "0", "mmred": "1", "mmgreen": "2", "mmblue": "3", "mmalpha": "4", "shoreinfog": "1", "impassable": "0", "shoresvar": "1", "shoreocvar": "1", "shoreicvar": "1", "shoredir": "shore", "shoresfile": "good", "shoreocfile": "good", "shoreicfile": "good"}
		if rejected {
			row["shoresfile"] = "bad"
		}
		if ordinary {
			row["shoresvar"], row["shoreocvar"], row["shoreicvar"] = "0", "0", "0"
		}
		for _, axis := range []string{"x", "y", "z"} {
			row["min"+axis], row["max"+axis], row["rate"+axis] = "0", "256", "8"
		}
		for _, name := range []string{"smin", "smax", "dmin", "dmax"} {
			for _, channel := range []string{"r", "g", "b", "a"} {
				row[name+"_"+channel] = "128"
			}
		}
		keys := make([]string, 0, len(row))
		for key := range row {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		quote := func(value string) string { return `"` + strings.ReplaceAll(value, `"`, `""`) + `"` }
		var table strings.Builder
		table.WriteString("ID;PWXL;N;E\nC;X1;Y1;K\"waterID\"\nC;X1;Y2;K\"LSha\"\n")
		for n, key := range keys {
			fmt.Fprintf(&table, "C;X%d;Y1;K%s\nC;X%d;Y2;K%s\n", n+2, quote(key), n+2, quote(row[key]))
		}
		table.WriteString("E\n")
		files[`terrainart\water.slk`] = []byte(table.String())
		parsed, parseErr := slk.Parse(files[`terrainart\water.slk`])
		if parseErr != nil || parsed.Get("LSha", "texfile") != `water\frame` {
			t.Fatal("SYLK路径前置不是原单反斜线：", parseErr)
		}
		files[`water\frame00.tga`], files["native.tga"] = bytes.Clone(files["pixel.tga"]), bytes.Clone(files["pixel.tga"])
		files[`ui\miscdata.txt`] = append(files[`ui\miscdata.txt`], []byte("\n[Water]\nMinDepth=10\nMaxDepth=74\nDeepLevel=42\nWavesDepth=16\n")...)
		files[`shore\good\good0.mdl`] = bytes.Clone(binaryModel.Binary)
		files[`shore\bad\bad0.mdl`] = []byte("text")
		if ordinary {
			table := bytes.Replace(files[`doodads\doodads.slk`], []byte("C;X4;K\"pathTex\"\n"), []byte("C;X4;K\"pathTex\"\nC;X5;K\"shadow\"\n"), 1)
			files[`doodads\doodads.slk`] = append(table, []byte("C;X1;Y2;K\"R033\"\nC;X2;K\"ordinary\"\nC;X3;K1\nC;X4;K\"_\"\nC;X5;K0\n")...)
			files["ordinary0.mdx"] = bytes.Clone(binaryModel.Binary)
			rows, parseErr := doo.Parse(files["war3map.doo"])
			if parseErr != nil {
				t.Fatal(parseErr)
			}
			rows.Entries = []doo.Entry{{TypeID: [4]byte{'R', '0', '3', '3'}, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1, UniqueID: 1}}
			files["war3map.doo"], parseErr = rows.Build()
			if parseErr != nil {
				t.Fatal(parseErr)
			}
		}
	})
	if prepared.Shore == nil {
		t.Fatalf("正式Game Prepare缺岸浪目录，水准备：%+v", prepared.WaterPreparation)
	}
	if !prepared.Shore.Complete() || !prepared.Shore.UsesGameStand() {
		var facts [3]sceneimport.PreparationFact
		var declared [3]int32
		var slots [3]int
		for n, family := range prepared.Shore.Families {
			facts[n], declared[n], slots[n] = family.Fact, family.DeclaredCount, len(family.Slots)
		}
		t.Fatalf("正式Game Prepare没有授给完整岸浪目录：Game=%t BaseReady=%t failure=%+v familyFacts=%+v declared=%v slots=%v water=%+v", prepared.Shore.UsesGameStand(), prepared.Shore.BaseReady(), prepared.Shore.Failure, facts, declared, slots, prepared.WaterPreparation)
	}
	if effects {
		for _, family := range prepared.Shore.Families {
			if family.DeclaredCount != 1 || len(family.Slots) != 1 {
				t.Fatal("正式混合族未保一个完整声明槽")
			}
			slot := family.Slots[0]
			if slot.State != sceneimport.ShoreSlotReady || slot.Format != mdx.ClassicBinaryMDX || slot.Asset.Definition == nil || slot.Asset.PRE2 == nil || slot.Asset.Ribbon == nil {
				t.Fatal("正式混合Game资源未同时准备GEOS／PRE2／RIBB")
			}
			geometry := slot.Asset.Definition.ExportGeometry()
			if !reflect.DeepEqual(geometry.BoneSlotToVisualNode, []uint32{4}) || len(geometry.Geosets) != 1 || !reflect.DeepEqual(geometry.Geosets[0].MTGC, []uint32{1}) || !reflect.DeepEqual(geometry.Geosets[0].MATS, []uint32{0}) || geometry.Geosets[0].SkinMode != mdx.ClassicRigidWorld || len(geometry.Identities) != 5 {
				t.Fatal("正式混合资源未保MTGC／MATS Bone槽0到视觉Bone4的映射")
			}
			bone := geometry.Identities[4]
			if bone.Kind != "BONE" || bone.VisualID != 4 || bone.FileObjectID != 4 || bone.BoneSlot != 0 {
				t.Fatal("正式混合资源把Bone槽与视觉编号混用")
			}
		}
	}
	return prepared, document
}

func r33AppOwner(t *testing.T, seed uint32) *ProcessRuntime {
	t.Helper()
	random, err := kkwerand.NewProcess(func() (uint32, error) { return seed, nil })
	if err != nil {
		t.Fatal(err)
	}
	owner, err := NewProcessRuntime(random)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = owner.Close() })
	if err = owner.beginHostRound(context.Background(), time.Unix(400, 0)); err != nil {
		t.Fatal(err)
	}
	return owner
}

func r33AppPlan(t *testing.T, p *sceneimport.Prepared, rejected bool) plannedShore {
	t.Helper()
	document := &effectDocument{width: p.Scene.Terrain.Width, height: p.Scene.Terrain.Height, points: p.Scene.Terrain.Points, native: p.Scene.NativePoints, shore: p.Shore}
	for y := uint32(0); y < document.height-1; y++ {
		for x := uint32(0); x < document.width-1; x++ {
			selection, err := p.Shore.Ground.ShoreCell(document.groundView(), x, y, p.Shore.Rules)
			if err != nil {
				t.Fatal(err)
			}
			if !selection.Present {
				continue
			}
			slots := p.Shore.Families[selection.Family].Slots
			if len(slots) == 1 && (slots[0].State == sceneimport.ShoreSlotNativeRejected) == rejected {
				return plannedShore{selection: selection, family: slots}
			}
		}
	}
	t.Fatal("正式输入没有目标岸格")
	return plannedShore{}
}

func r33ConstructOne(t *testing.T, owner *ProcessRuntime, p *sceneimport.Prepared, plan plannedShore, legacyZero bool) ([]effectModel, uint64) {
	t.Helper()
	shore := p.Shore
	if legacyZero {
		// 只验证旧零mode分支兼容，不称这是正式Legacy producer。
		shore = &sceneimport.PreparedShore{Key: shore.Key, Rules: shore.Rules, Ground: shore.Ground, Families: shore.Families}
		if shore.UsesGameStand() {
			t.Fatal("旧零mode夹具误授Game")
		}
	}
	tx, err := owner.random.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	directory := clonePrototypes(owner.prototypes)
	nextPrototype, nextModel := owner.nextPrototype, owner.nextModel
	models, err := owner.constructShore(owner.system, directory, &nextPrototype, &nextModel, &effectDocument{docID: p.Scene.DocID, shore: shore}, []plannedShore{plan}, tx)
	if err != nil {
		t.Fatal(err)
	}
	draws := tx.Draws()
	tx.Commit()
	owner.prototypes, owner.nextPrototype, owner.nextModel = directory, nextPrototype, nextModel
	return models, draws
}

func r33SampleClassic(t *testing.T, p *sceneimport.Prepared, model effectModel) mdx.ClassicSample {
	t.Helper()
	assets, _ := preparedEffectCatalog(p)
	asset := assets[model.asset]
	definition, _, err := modelPlaybackDefinition(asset)
	if err != nil {
		t.Fatal(err)
	}
	sampleTime, err := resolveAnchor(playbackAnchor{asset: model.asset, sequence: model.sequence, frame: model.sequenceStart}, definition, model.sequenceElapsed, uint32(model.sequenceElapsed))
	if err != nil {
		t.Fatal(err)
	}
	sampleInput := r34AppScalarInput(t, asset.Definition, mdx.ClassicSampleInput{Time: sampleTime, InstanceWorld: model.world, Camera: r13EffectView(t).NativeCamera, Opacity: 255})
	sample, err := asset.Definition.NewSampler().Sample(sampleInput)
	if err != nil {
		t.Fatal("选中动作未到真实Classic采样：", err)
	}
	if len(sample.Groups) != 1 || len(sample.Geosets) != 1 || !sample.Geosets[0].Visible {
		t.Fatal("真实GEOS样本不完整")
	}
	sample.Groups = append([]mdx.ClassicMatrix48(nil), sample.Groups...)
	return sample
}

func r33ExpectedPeek(seed uint32, draws uint64) uint32 {
	state := seed
	for n := uint64(0); n <= draws; n++ {
		state = state*214013 + 2531011
	}
	return (state >> 16) & 32767
}

// CPU只隔离既有非scheduled消费者；正式mode/全部模型仍借完整Prepare，scheduled证据由本轮HTTP承担。
func r33RuntimePrepared(formal *sceneimport.Prepared) *sceneimport.Prepared {
	local := *formal
	local.Scene = formal.Scene
	local.Cliffs = nil
	local.Scene.Cliffs = nil
	return &local
}
func r33AppClock(t *testing.T, p *sceneimport.Prepared) *playbackClock {
	t.Helper()
	clock, err := newPlaybackClock(p.Scene)
	if err != nil {
		t.Fatal(err)
	}
	clock.water, err = newWaterClock(p.Scene.Water)
	if err != nil {
		t.Fatal(err)
	}
	return clock
}
func r33Install(t *testing.T, owner *ProcessRuntime, p *sceneimport.Prepared) (*effectDocument, *playbackClock, render.ModelFrameInput, EffectSnapshot) {
	t.Helper()
	doc, err := owner.installEffects(context.Background(), p, nil, nil)
	if err != nil {
		t.Fatal("正式Game资源未到逻辑安装：", err)
	}
	clock := r33AppClock(t, p)
	input, status, err := owner.publishEffects(context.Background(), doc, clock, r13EffectView(t), time.Unix(400, 0))
	if err != nil {
		t.Fatal("完整发布失败：", err)
	}
	return doc, clock, input, status
}

func TestR33GameShoreStandSelectionAndRecovery(t *testing.T) {
	t.Run("formal_game_selection_reaches_classic_sample", func(t *testing.T) {
		p, _ := r33AppPrepared(t, false, false, false)
		plan := r33AppPlan(t, p, false)
		game, legacy := r33AppOwner(t, 387), r33AppOwner(t, 387)
		gameModels, gameDraws := r33ConstructOne(t, game, p, plan, false)
		legacyModels, legacyDraws := r33ConstructOne(t, legacy, p, plan, true)
		if len(gameModels) != 1 || len(legacyModels) != 1 || gameModels[0].sequence != 0 || legacyModels[0].sequence != 1 || gameDraws != 2 || legacyDraws != 2 || r8AppPeek(t, game.random) != 20624 || r8AppPeek(t, legacy.random) != 20624 {
			t.Fatal("真实Game/旧零mode未按独立字面选到不同序列")
		}
		gameSample, legacySample := r33SampleClassic(t, p, gameModels[0]), r33SampleClassic(t, p, legacyModels[0])
		if gameSample.Time.FrameMS != 0 || legacySample.Time.FrameMS != 1000 || reflect.DeepEqual(gameSample.Groups, legacySample.Groups) {
			t.Fatal("两选序未产生实际不同姿态")
		}
		if gameModels[0].asset != legacyModels[0].asset || gameModels[0].world != legacyModels[0].world {
			t.Fatal("用不同资源或World伪造选择差异")
		}
	})
	t.Run("ordinary_default_sequence_does_not_draw", func(t *testing.T) {
		formal, _ := r33AppPrepared(t, false, false, true)
		p := r33RuntimePrepared(formal)
		owner := r33AppOwner(t, 387)
		if len(p.Scene.Objects) != 1 {
			t.Fatal("普通DOO正式producer未形成一个对象")
		}
		before := r8AppPeek(t, owner.random)
		doc, clock, _, status := r33Install(t, owner, p)
		object := p.Scene.Objects[0]
		anchor, ok := clock.objects[object.ID]
		if !ok || anchor.sequence != 0 || len(doc.objects.values) != 0 || status.ShoreInstances != 0 || r8AppPeek(t, owner.random) != before {
			t.Fatal("普通默认出生额外weighted选择或抽数")
		}
	})
	t.Run("native_rejected_slot_does_not_select_stand", func(t *testing.T) {
		p, _ := r33AppPrepared(t, false, true, false)
		owner := r33AppOwner(t, 0)
		models, draws := r33ConstructOne(t, owner, p, r33AppPlan(t, p, true), false)
		if len(models) != 0 || draws != 1 || r8AppPeek(t, owner.random) != 7719 || len(owner.prototypes) != 0 || owner.system.Cost().ModelCount != 0 {
			t.Fatal("拒槽未只消耗声明Range，或进入构造/Stand")
		}
	})
	t.Run("effect_clone_and_runtime_keys_keep_order", func(t *testing.T) {
		formal, _ := r33AppPrepared(t, true, false, false)
		p := r33RuntimePrepared(formal)
		owner := r33AppOwner(t, 1)
		doc, _, input, status := r33Install(t, owner, p)
		n := status.ShoreInstances
		if n < 2 || len(owner.prototypes) != 1 || owner.system.Cost().PrototypeCount != 1 || owner.system.Cost().ModelCount != n || input.Ribbon == nil || input.PRE2 == nil || uint64(len(input.DerivedModels)) != n {
			t.Fatal("正式混合FX未到共享原型和完整发布", n)
		}
		// 首PRE2原型两词；每实例依序为family一词、clone两词、Stand一词；RIBB不抽CRT。
		if r8AppPeek(t, owner.random) != r33ExpectedPeek(1, 2+4*n) {
			t.Fatal("原型/clone/Stand抽数或顺序改变")
		}
		assets, _ := preparedEffectCatalog(p)
		for _, derived := range input.DerivedModels {
			if derived.Publication == nil {
				t.Fatal("混合GEOS缺同体publication")
			}
			asset := assets[playbackAsset{derived.Asset, derived.SourceKey}]
			sampleInput := derived.Publication.ClassicInput(255)
			sampleInput.Scalar = derived.ScalarResult
			sample, err := asset.Definition.NewSampler().Sample(sampleInput)
			if err != nil || len(sample.Geosets) != 1 || !sample.Geosets[0].Visible {
				t.Fatal("真实混合选序未到Classic消费者：", err)
			}
			if _, present := owner.prototypes[asset.RuntimeSourceKey]; !present {
				t.Fatal("选择域拆分物理原型")
			}
		}
		if len(doc.bindings) != int(n) {
			t.Fatal("混合实例绑定目录未闭")
		}
	})
	t.Run("failed_transaction_preserves_random_and_old_bundle", func(t *testing.T) {
		formal, _ := r33AppPrepared(t, false, false, false)
		p := r33RuntimePrepared(formal)
		owner := r33AppOwner(t, 0)
		doc, clock, old, status := r33Install(t, owner, p)
		if status.ShoreInstances == 0 {
			t.Fatal("Abort前置没有真实岸浪")
		}
		frozen := append([]render.DerivedModelFrame(nil), old.DerivedModels...)
		before, nextModel := r8AppPeek(t, owner.random), owner.nextModel
		stop := errors.New("拒绝已经完成选序的候选")
		candidateSeen := false
		_, err := owner.installEffects(context.Background(), p, nil, func(candidate *effectDocument, _ func()) error {
			for _, models := range candidate.chunks {
				candidateSeen = candidateSeen || len(models) > 0
			}
			return stop
		})
		if !errors.Is(err, stop) || !candidateSeen || owner.nextModel != nextModel || owner.documents[p.Scene.DocID] != doc || r8AppPeek(t, owner.random) != before || !reflect.DeepEqual(frozen, old.DerivedModels) {
			t.Fatal("候选失败改CRT、目录或旧bundle：", err)
		}
		if err = owner.modelFrameResult(context.Background(), doc, old, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		retry, _, err := owner.publishEffects(context.Background(), doc, clock, r13EffectView(t), time.Unix(401, 0))
		// 正式GameScalar复用原逻辑值，但renderer每次尝试必须重封递增sample头。
		if err != nil || retry.SampleSerial <= old.SampleSerial || r8AppPeek(t, owner.random) != before || len(frozen) != len(retry.DerivedModels) {
			t.Fatal("渲染失败重送重抽或重建：", err)
		}
		// R46起DerivedModelFrame带共同节点姿态，renderer要求其SampleSerial等于本次sample头，
		// 重送经Reframe只换帧头、保原姿态正文；故NodePose单独核“仅SampleSerial随重封改变”，其余字段仍整帧相等。
		for i, a := range frozen {
			b := retry.DerivedModels[i]
			if (a.NodePose == nil) != (b.NodePose == nil) {
				t.Fatal("渲染失败重送增删节点姿态", i)
			}
			if a.NodePose != nil {
				x, y := a.NodePose.Info(), b.NodePose.Info()
				if y.SampleSerial != retry.SampleSerial {
					t.Fatal("重送节点姿态未按新sample头重封", i, y.SampleSerial, retry.SampleSerial)
				}
				x.SampleSerial = y.SampleSerial
				if x != y {
					t.Fatal("渲染失败重送重算节点姿态", i)
				}
			}
			a.NodePose, b.NodePose = nil, nil
			if !reflect.DeepEqual(a, b) {
				t.Fatal("渲染失败重送重建派生模型", i)
			}
		}
	})
	t.Run("warm_recovery_and_local_rebuild_lifecycle", func(t *testing.T) {
		formal, document := r33AppPrepared(t, false, false, false)
		p := r33RuntimePrepared(formal)
		owner := r33AppOwner(t, 0)
		doc, clock, old, status := r33Install(t, owner, p)
		if status.ShoreInstances == 0 {
			t.Fatal("暖恢复前没有真实岸浪")
		}
		before := r8AppPeek(t, owner.random)
		nextModel := owner.nextModel
		fresh, err := sceneimport.PrepareRecovery(context.Background(), document, formal)
		if err != nil {
			t.Fatal("正式同Doc资源恢复：", err)
		}
		warm, err := owner.installEffects(context.Background(), r33RuntimePrepared(fresh), doc, nil)
		if err != nil || warm != doc || owner.nextModel != nextModel || r8AppPeek(t, owner.random) != before {
			t.Fatal("同Doc暖恢复重新选序：", err)
		}
		indices := orderedShoreChunks(doc.chunks)
		if len(indices) < 2 {
			t.Fatal("局部重建缺少未影响块对照")
		}
		index, unaffected := indices[0], indices[len(indices)-1]
		oldKey := doc.chunks[index][0].key
		unaffectedKey := doc.chunks[unaffected][0].key
		rebuiltCount := len(doc.chunks[index])
		frozen := append([]render.DerivedModelFrame(nil), old.DerivedModels...)
		columns := (doc.width-2)/4 + 1
		change := render.ChangeSet{DocID: doc.docID, BaseRevision: doc.revision, Revision: doc.revision + 1, Dirty: []render.DirtyChunk{{X: index % columns, Y: index / columns, Mask: render.DirtyShoreline}}}
		if err = owner.maintainEffects(context.Background(), doc, change); err != nil {
			t.Fatal("真实局部construct重建：", err)
		}
		if len(doc.chunks[index]) != rebuiltCount || doc.chunks[index][0].key == oldKey || doc.chunks[unaffected][0].key != unaffectedKey || r8AppPeek(t, owner.random) != r33ExpectedPeek(0, 2*status.ShoreInstances+2*uint64(rebuiltCount)) {
			t.Fatal("重建未重新Stand、误改邻块或多抽数")
		}
		after := r8AppPeek(t, owner.random)
		if err = owner.maintainEffects(context.Background(), doc, change); err != nil || r8AppPeek(t, owner.random) != after {
			t.Fatal("无新序重复维护仍抽数：", err)
		}
		input, _, err := owner.publishEffects(context.Background(), doc, clock, r13EffectView(t), time.Unix(402, 0))
		if err != nil || len(input.DerivedModels) != len(old.DerivedModels) || !reflect.DeepEqual(frozen, old.DerivedModels) {
			t.Fatal("新构造未到帧或覆盖旧帧：", err)
		}
	})
}

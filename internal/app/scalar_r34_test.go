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
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

// 沿R33完整容器和合法父图，只在本新夹具追加两个窗口各一键的GEOA。
func r34AppPrepared(t *testing.T, effects, rejected, ordinary bool) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	source := []byte(r33AppStandSource)
	if effects {
		source = r33AppMixedStandSource(t)
	}
	source = append(source, []byte(" GeosetAnim { Alpha 2 { DontInterp, 0:0.5, 1000:0.75, } GeosetId 0, }")...)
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
	if effects && !ordinary {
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

func r34AppScalarInput(t *testing.T, definition *mdx.ClassicDefinition, input mdx.ClassicSampleInput) mdx.ClassicSampleInput {
	t.Helper()
	if definition.Info().ScalarDomain != mdx.ClassicScalarGame {
		return input
	}
	before, err := definition.NewScalarState()
	if err != nil {
		t.Fatal(err)
	}
	_, input.Scalar, err = definition.PrepareScalar(before, mdx.ClassicScalarPrepareInput{Time: input.Time, Opacity: input.Opacity, Publication: input.Publication})
	if err != nil {
		t.Fatal(err)
	}
	return input
}

func r34Publish(t *testing.T, owner *ProcessRuntime, doc *effectDocument, clock *playbackClock) (render.ModelFrameInput, EffectSnapshot) {
	t.Helper()
	input, status, err := owner.publishEffects(context.Background(), doc, clock, r13EffectView(t), time.Unix(400, 0))
	if err != nil {
		t.Fatal("真实逻辑scalar发布：", err)
	}
	return input, status
}

func r34CheckScalar(t *testing.T, result *mdx.ClassicScalarResult, raw uint32, alpha byte, preF bool) {
	t.Helper()
	if result == nil {
		t.Fatal("真实消费者缺冻结scalar")
	}
	bits, packed, err := result.Geoset(0)
	if err != nil || bits != raw || packed != alpha || result.Info().PreF != preF {
		t.Fatalf("scalar正文或前F错误：bits=%08x byte=%d preF=%t，期望%08x/%d/%t：%v", bits, packed, result.Info().PreF, raw, alpha, preF, err)
	}
}

func TestR34HostScalarOwnershipAndRecovery(t *testing.T) {
	t.Run("plain_cold_pref_carry_and_public_readout", func(t *testing.T) {
		formal, document := r34AppPrepared(t, false, false, true)
		p := r33RuntimePrepared(formal)
		owner := r33AppOwner(t, 387)
		random := r8AppPeek(t, owner.random)
		doc, clock, input, _ := r33Install(t, owner, p)
		object := p.Scene.Objects[0]
		value := doc.scalarObjects.get(object.ID)
		if len(doc.objects.values) != 0 || len(doc.scalarObjects.states) != 1 || owner.nextModel != 0 || len(owner.prototypes) != 0 || r8AppPeek(t, owner.random) != random || !value.plainF {
			t.Fatal("纯GEOS注册了FX身份／随机或没有唯一carry")
		}
		r34CheckScalar(t, value.result, 0x3f000000, 127, false)
		result, err := input.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
		if err != nil || result != value.result {
			t.Fatal("冻结普通resolver没有实际结果", err)
		}
		asset := doc.assets[value.asset]
		modelTime, err := input.Times.ResolveClassicTime(object.ID, object.Asset)
		if err != nil {
			t.Fatal(err)
		}
		sample, err := asset.Definition.NewSampler().Sample(mdx.ClassicSampleInput{Time: modelTime, Opacity: object.Appearance.Opacity, InstanceWorld: war3ModelWorld(object.World), Camera: r13EffectView(t).NativeCamera, Scalar: result})
		if err != nil || len(sample.Geosets) != 1 || byte(sample.Geosets[0].PackedBGRA>>24) != 127 {
			t.Fatal("正式结果没有进入真实Classic消费者", err)
		}
		controller := &Controller{doc: document, playback: clock, mirrorRevision: p.Scene.Revision}
		page, err := controller.ReadPlayback(doc.docID, p.Scene.Revision, clock.revision, 0, 1)
		if err != nil || len(page.Objects) != 1 || page.Objects[0].Scalar == nil || page.Objects[0].Scalar.GeosetRawBits != 0x3f000000 || page.Objects[0].Scalar.Frame.SampleSerial != input.SampleSerial {
			t.Fatal("现分页没有导出实际冻结值和attempt", err)
		}
		page.Objects[0].Scalar.GeosetRawBits = 0
		page, err = controller.ReadPlayback(doc.docID, p.Scene.Revision, clock.revision, 0, 1)
		if err != nil || page.Objects[0].Scalar.GeosetRawBits != 0x3f000000 {
			t.Fatal("只读投影借出了可写正文", err)
		}
		controller.selectedObject = &editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}
		selected, _, err := controller.SelectedPlayback()
		if err != nil || selected.Scalar == nil || selected.Scalar.GeosetRawBits != 0x3f000000 {
			t.Fatal("所选对象查询未导出实际标量值", err)
		}
		selected.Scalar.GeosetRawBits = 0
		selected, _, err = controller.SelectedPlayback()
		if err != nil || selected.Scalar.GeosetRawBits != 0x3f000000 {
			t.Fatal("所选对象查询借出了可写正文", err)
		}
		// scalar_runtime.go的查询头只借只读来源；克隆来源目录制造原helper的定义错误，旧头不改。
		published := clock.scalarPublished
		bad := published
		badIndex := *published.scalars.index
		badIndex.sources = append([]ordinaryResultSource(nil), badIndex.sources...)
		badIndex.sources[badIndex.slots[badIndex.objects[object.ID]].source].scalar = nil
		bad.scalars.index = &badIndex
		clock.scalarPublished = bad
		const wantError = "标量观察缺少同完整定义的冻结结果"
		if _, err = controller.ReadPlayback(doc.docID, p.Scene.Revision, clock.revision, 0, 1); err == nil || err.Error() != wantError {
			t.Fatal("分页查询吞掉了观测构造错误", err)
		}
		if _, _, err = controller.SelectedPlayback(); err == nil || err.Error() != wantError {
			t.Fatal("所选对象查询吞掉了观测构造错误", err)
		}
		clock.scalarPublished = published
		r34Publish(t, owner, doc, clock)
		r34CheckScalar(t, doc.scalarObjects.get(object.ID).result, 0x3f000000, 127, true)
	})
	t.Run("mixed_publication_pref_and_shared_clock", func(t *testing.T) {
		formal, _ := r34AppPrepared(t, true, false, true)
		p, owner := r33RuntimePrepared(formal), r33AppOwner(t, 1)
		doc, clock, _, _ := r33Install(t, owner, p)
		id := p.Scene.Objects[0].ID
		before := doc.scalarObjects.get(id)
		model := doc.objects.get(id)
		if model.publication == nil || !before.result.Info().HasPublication || before.result.Info().PoseKey == ([32]byte{}) || len(doc.scalarObjects.states) != 1 || model.scalarState != nil {
			t.Fatal("混合模型出现第二套carry或缺实际publication")
		}
		r34CheckScalar(t, before.result, 0x3f000000, 127, false)
		input, _ := r34Publish(t, owner, doc, clock)
		after := doc.scalarObjects.get(id)
		r34CheckScalar(t, after.result, 0x3f000000, 127, true)
		pub := doc.objects.get(id).publication
		if after.result.Info().Time != pub.ClassicInput(255).Time || after.result.Info().BodyKey != before.result.Info().BodyKey || after.result.Info().PoseKey == before.result.Info().PoseKey || pub.Info().SampleSerial != input.SampleSerial {
			t.Fatal("mixed数学／pose／attempt分层错误")
		}
		sampleInput := pub.ClassicInput(255)
		sampleInput.Scalar = after.result
		if _, err := doc.assets[after.asset].Definition.NewSampler().Sample(sampleInput); err != nil {
			t.Fatal("混合前F没有到实际Classic采样", err)
		}
	})
	t.Run("logical_abort_budget_and_rng_rollback", func(t *testing.T) {
		formal, _ := r34AppPrepared(t, false, false, true)
		p, owner := r33RuntimePrepared(formal), r33AppOwner(t, 7)
		doc, clock, old, _ := r33Install(t, owner, p)
		id := p.Scene.Objects[0].ID
		before, bundle, system := doc.scalarObjects.get(id), doc.lastBundle, owner.system
		random, pose := r8AppPeek(t, owner.random), owner.poseSerial
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		_, _, err := owner.publishEffects(canceled, doc, clock, r13EffectView(t), time.Unix(400, 0))
		if !errors.Is(err, context.Canceled) || doc.scalarObjects.get(id) != before || doc.lastBundle != bundle || owner.system != system || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random || old.SampleSerial != clock.lastSerial {
			t.Fatal("首分配前预算失败改了接纳根／F／随机", err)
		}
		// 经真实时钟clone隔离原帧关联，再构造缺锚候选。
		bad := clock.clone()
		bad.objects = map[render.ObjectID]playbackAnchor{}
		_, _, err = owner.publishEffects(context.Background(), doc, bad, r13EffectView(t), time.Unix(400, 0))
		if err == nil || doc.scalarObjects.get(id) != before || doc.lastBundle != bundle || owner.poseSerial != pose {
			t.Fatal("候选后部失败发布了半份标量")
		}

	})
	t.Run("accepted_bundle_renderer_failure_and_retry", func(t *testing.T) {
		formal, _ := r34AppPrepared(t, false, false, false)
		p, owner := r33RuntimePrepared(formal), r33AppOwner(t, 387)
		doc, clock, old, _ := r33Install(t, owner, p)
		if len(old.DerivedModels) == 0 || old.DerivedModels[0].ScalarResult == nil {
			t.Fatal("重送前置没有真实派生scalar")
		}
		before, random, pose := old.DerivedModels[0].ScalarResult, r8AppPeek(t, owner.random), owner.poseSerial
		if err := owner.modelFrameResult(context.Background(), doc, old, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		retry, _ := r34Publish(t, owner, doc, clock)
		if retry.SampleSerial <= old.SampleSerial || retry.DerivedModels[0].ScalarResult != before || retry.DerivedModels[0].ScalarResult.Info() != before.Info() || r8AppPeek(t, owner.random) != random || owner.poseSerial != pose || old.SampleSerial == retry.SampleSerial || !doc.lastBundle.pending {
			t.Fatal("B失败后没有保同一逻辑值或重送推进了F／RNG")
		}
	})
	t.Run("playback_noop_seek_global_and_opacity", func(t *testing.T) {
		formal, _ := r34AppPrepared(t, false, false, true)
		p, owner := r33RuntimePrepared(formal), r33AppOwner(t, 1)
		doc, clock, _, _ := r33Install(t, owner, p)
		object := p.Scene.Objects[0]
		paused := true
		patch, err := planPlayback(clock, PlaybackControl{ExpectedSimulationRevision: clock.revision, Paused: &paused})
		if err != nil {
			t.Fatal(err)
		}
		applyPlaybackClockPatch(clock, patch, clock.revision+1)
		r34Publish(t, owner, doc, clock)
		r34CheckScalar(t, doc.scalarObjects.get(object.ID).result, 0x3f000000, 127, true)
		sequence, frame := int32(1), int32(1000)
		patch, err = planPlayback(clock, PlaybackControl{ExpectedSimulationRevision: clock.revision, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}})
		if err != nil || !patch.changed {
			t.Fatal("实际播放锚变化未规划", err)
		}
		applyPlaybackClockPatch(clock, patch, clock.revision+1)
		r34Publish(t, owner, doc, clock)
		r34CheckScalar(t, doc.scalarObjects.get(object.ID).result, 0x3f400000, 191, false)
		patch, err = planPlayback(clock, PlaybackControl{ExpectedSimulationRevision: clock.revision, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}})
		if err != nil || patch.changed {
			t.Fatal("noop改了实际锚", err)
		}
		global := uint32(700)
		patch, err = planPlayback(clock, PlaybackControl{ExpectedSimulationRevision: clock.revision, GlobalElapsedMS: &global})
		if err != nil {
			t.Fatal(err)
		}
		applyPlaybackClockPatch(clock, patch, clock.revision+1)
		r34Publish(t, owner, doc, clock)
		r34CheckScalar(t, doc.scalarObjects.get(object.ID).result, 0x3f400000, 191, false)
		after := object
		after.Appearance.Opacity = 0
		change := render.ChangeSet{DocID: doc.docID, BaseRevision: doc.revision, Revision: doc.revision + 1, Updated: []render.ObjectUpdate{{Before: object, After: after}}}
		if err = owner.maintainEffects(context.Background(), doc, change); err != nil {
			t.Fatal(err)
		}
		if err = clock.apply(change); err != nil {
			t.Fatal(err)
		}
		r34Publish(t, owner, doc, clock)
		r34CheckScalar(t, doc.scalarObjects.get(object.ID).result, 0x3f400000, 0, true)
		if doc.scalarObjects.get(object.ID).result.Info().Opacity != 0 {
			t.Fatal("真实Object opacity被强填255")
		}
	})
	t.Run("author_lifecycle_and_local_shore_rebuild", func(t *testing.T) {
		formal, _ := r34AppPrepared(t, false, false, false)
		p, owner := r33RuntimePrepared(formal), r33AppOwner(t, 0)
		doc, clock, old, _ := r33Install(t, owner, p)
		indices := orderedShoreChunks(doc.chunks)
		if len(indices) < 2 {
			t.Fatal("局部重建前置缺两块")
		}
		index, unaffected := indices[0], indices[len(indices)-1]
		before, stable := doc.chunks[index][0], doc.chunks[unaffected][0]
		columns := (doc.width-2)/4 + 1
		change := render.ChangeSet{DocID: doc.docID, BaseRevision: doc.revision, Revision: doc.revision + 1, Dirty: []render.DirtyChunk{{X: index % columns, Y: index / columns, Mask: render.DirtyShoreline}}}
		if err := owner.maintainEffects(context.Background(), doc, change); err != nil {
			t.Fatal(err)
		}
		if doc.chunks[index][0].key == before.key || doc.chunks[index][0].scalarState != nil || doc.chunks[unaffected][0].scalarResult != stable.scalarResult {
			t.Fatal("重建没有冷状态或覆盖未受影响块")
		}
		input, _ := r34Publish(t, owner, doc, clock)
		if len(input.DerivedModels) != len(old.DerivedModels) || doc.chunks[index][0].scalarResult.Info().PreF || !doc.chunks[unaffected][0].scalarResult.Info().PreF || old.DerivedModels[0].ScalarResult == nil {
			t.Fatal("真实重建首F与未影响carry没有进入新冻结帧")
		}
	})
	t.Run("warm_rebind_pending_and_old_bundle", func(t *testing.T) {
		formal, document := r34AppPrepared(t, true, false, true)
		p, owner := r33RuntimePrepared(formal), r33AppOwner(t, 1)
		doc, clock, old, _ := r33Install(t, owner, p)
		id := p.Scene.Objects[0].ID
		before := doc.scalarObjects.get(id)
		fresh, err := sceneimport.PrepareRecovery(context.Background(), document, formal)
		if err != nil {
			t.Fatal(err)
		}
		warm, err := owner.installEffects(context.Background(), r33RuntimePrepared(fresh), doc, nil)
		if err != nil || warm != doc || doc.scalarObjects.get(id) != before || !doc.reframe {
			t.Fatal("暖恢复冷置carry／F或未要求重封", err)
		}
		clock.lastSerial += 7
		retry, _ := r34Publish(t, owner, doc, clock)
		observed, _, err := clock.scalarPublished.lookup(id)
		if err != nil || retry.SampleSerial <= old.SampleSerial+7 || doc.scalarObjects.get(id) != before || old.SampleSerial != 1 || doc.objects.get(id).publication.Info().LastPoseStamp.SampleSerial != old.SampleSerial || observed.LogicalPoseSerial != before.poseSerial {
			t.Fatal("新Scene attempt没有保原逻辑pose／正文")
		}
		pubInput := doc.objects.get(id).publication.ClassicInput(255)
		pubInput.Scalar = before.result
		if _, err = doc.assets[before.asset].Definition.NewSampler().Sample(pubInput); err != nil {
			t.Fatal("fresh完整键不能消费旧不可变结果", err)
		}
	})
	t.Run("new_doc_cold_state_and_save_boundary", func(t *testing.T) {
		formal, document := r34AppPrepared(t, false, false, true)
		p, owner := r33RuntimePrepared(formal), r33AppOwner(t, 1)
		doc, clock, _, _ := r33Install(t, owner, p)
		id := p.Scene.Objects[0].ID
		old := doc.scalarObjects.get(id)
		r34Publish(t, owner, doc, clock)
		before := document.State()
		cold, err := editdoc.Open(before.SourcePath, editdoc.OpenOptions{DocumentID: "r34-cold-independent", WorkDir: t.TempDir(), BrushRules: &formal.Rules, Random: owner.random})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = cold.Close() })
		fresh, err := sceneimport.PrepareWithProfile(context.Background(), cold, formal.GameDir, formal.EditorProfile, nil)
		if err != nil {
			t.Fatal("新Doc正式资源闭包", err)
		}
		newDoc, err := owner.installEffects(context.Background(), r33RuntimePrepared(fresh), doc, nil)
		if err != nil {
			t.Fatal(err)
		}
		newClock := r33AppClock(t, fresh)
		r34Publish(t, owner, newDoc, newClock)
		newValue := newDoc.scalarObjects.get(fresh.Scene.Objects[0].ID)
		if newDoc.docID == doc.docID || newValue.state == old.state || newValue.result == old.result || newValue.result.Info().PreF || document.State() != before {
			t.Fatal("新Doc偷搬旧运行历史或scalar写入作者")
		}
		r34CheckScalar(t, newValue.result, 0x3f000000, 127, false)
	})
}

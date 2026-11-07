package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"path/filepath"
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

// 沿R34真实容器和R33合法Game父图，只替换本批local轨道；不手填资源策略或状态。
func r36HostPrepared(t *testing.T, effects, ordinary bool) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	source := []byte(r33AppStandSource)
	if effects {
		source = r33AppMixedStandSource(t)
	}
	source = bytes.Replace(source, []byte(r33AppSequences), []byte("Sequences 1 { Anim \"Stand\" { Interval {0,2000}, } }"), 1)
	layer := []byte("Alpha 3 { DontInterp, 0:0.04, 1000:0.02, 0:0.015625, }")
	if effects {
		source = bytes.Replace(source, []byte("static Alpha 0.25,"), layer, 1)
	} else {
		source = bytes.Replace(source, []byte("static TextureID 0,"), append([]byte("static TextureID 0, "), layer...), 1)
	}
	source = append(source, []byte(" GeosetAnim { Alpha 3 { DontInterp, 0:0.5, 1000:0.75, 0:1, } GeosetId 0, }")...)
	binaryModel, err := mdx.CompileMDL(source)
	if err != nil {
		t.Fatal("单动作正式输入前置：", err)
	}
	if effects {
		r33AssertGameMixedBinary(t, binaryModel.Binary)
	}
	parsed, err := mdx.ParseSource(binaryModel.Binary)
	if err != nil || len(parsed.Sequences) != 1 || parsed.Sequences[0].Start != 0 || parsed.Sequences[0].End != 2000 ||
		len(parsed.GeosetAnimations) != 1 || parsed.GeosetAnimations[0].AlphaTrack == nil ||
		len(parsed.Materials) != 1 || len(parsed.Materials[0].Layers) != 1 || parsed.Materials[0].Layers[0].AlphaTrack == nil {
		t.Fatal("正式local源的目录前置不完整", err)
	}
	for _, track := range []*mdx.Track{parsed.GeosetAnimations[0].AlphaTrack, parsed.Materials[0].Layers[0].AlphaTrack} {
		if track.GlobalSequence != -1 || track.Interpolation != 0 || len(track.Keys) != 3 ||
			track.Keys[0].Frame != 0 || track.Keys[1].Frame != 1000 || track.Keys[2].Frame != 0 {
			t.Fatal("正式源被排序、缺键或误入global域")
		}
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
			files[`doodads\doodads.slk`] = append(table, []byte("C;X1;Y2;K\"R036\"\nC;X2;K\"ordinary\"\nC;X3;K1\nC;X4;K\"_\"\nC;X5;K0\n")...)
			files["ordinary0.mdx"] = bytes.Clone(binaryModel.Binary)
			rows, parseErr := doo.Parse(files["war3map.doo"])
			if parseErr != nil {
				t.Fatal(parseErr)
			}
			// R42..R45冻结步把对象放到世界Z=256；R95起flags&4==0的Z由地面派生，故用固定Z（flags 6）保持该世界Z。
			rows.Entries = []doo.Entry{{TypeID: [4]byte{'R', '0', '3', '6'}, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 1}}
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

func r36HostOwner(t *testing.T) (*ProcessRuntime, *uint32) {
	t.Helper()
	tick := new(uint32)
	owner, err := newProcessRuntimeWithTicks(r8AppProcess(t), &ribbonTickSource{read: func() (uint32, error) { return *tick, nil }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = owner.Close() })
	if err = owner.beginHostRound(context.Background(), time.Unix(400, 0)); err != nil {
		t.Fatal(err)
	}
	return owner, tick
}

// 只驱动既有宿主轮和clock；mixed仍使用真实共同controller，不写opaque ScalarState。
func r36HostStep(t *testing.T, owner *ProcessRuntime, tick *uint32, doc *effectDocument, clock *playbackClock, ms int64) render.ModelFrameInput {
	t.Helper()
	now := time.Unix(400, 0).Add(time.Duration(ms) * time.Millisecond)
	*tick = uint32(ms)
	if err := owner.beginHostRound(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if err := clock.advance(now, false); err != nil {
		t.Fatal(err)
	}
	input, _, err := owner.publishEffects(context.Background(), doc, clock, r13EffectView(t), now)
	if err != nil {
		t.Fatal("真实local历史未到冻结帧", err)
	}
	return input
}

func r36HostInstall(t *testing.T, owner *ProcessRuntime, tick *uint32, p *sceneimport.Prepared) (*effectDocument, *playbackClock, render.ModelFrameInput) {
	t.Helper()
	doc, err := owner.installEffects(context.Background(), p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	clock := r33AppClock(t, p)
	return doc, clock, r36HostStep(t, owner, tick, doc, clock, 0)
}

func r36HostValues(t *testing.T, result *mdx.ClassicScalarResult, warm bool, frame int32) {
	t.Helper()
	geo, layer, geoByte, layerByte := uint32(0x3f000000), uint32(0x3d23d70a), uint8(127), uint8(10)
	if warm {
		geo, layer, geoByte, layerByte = 0x3f800000, 0x3c800000, 255, 3
	}
	if result == nil || result.Info().Time.Sequence != 0 || result.Info().Time.FrameMS != frame {
		t.Fatal("实际冻结Time不符", result)
	}
	g, gb, ge := result.Geoset(0)
	l, lb, le := result.Layer(0)
	if ge != nil || le != nil || g != geo || gb != geoByte || l != layer || lb != layerByte {
		t.Fatalf("local历史正文不同：geo=%08x/%d layer=%08x/%d warm=%t：%v/%v", g, gb, l, lb, warm, ge, le)
	}
}

func r36HostControl(t *testing.T, clock *playbackClock, control PlaybackControl) bool {
	t.Helper()
	control.ExpectedSimulationRevision = clock.revision
	patch, err := planPlayback(clock, control)
	if err != nil {
		t.Fatal(err)
	}
	if patch.changed {
		applyPlaybackClockPatch(clock, patch, clock.revision+1)
	}
	return patch.changed
}

func r36HostSample(t *testing.T, doc *effectDocument, input render.ModelFrameInput, object render.Object) mdx.ClassicSample {
	t.Helper()
	asset := doc.assets[playbackAsset{object.Asset, object.ModelSourceKey}]
	scalar, err := input.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
	if err != nil {
		t.Fatal(err)
	}
	modelTime, err := input.Times.ResolveClassicTime(object.ID, object.Asset)
	if err != nil {
		t.Fatal(err)
	}
	in := mdx.ClassicSampleInput{Time: modelTime, InstanceWorld: war3ModelWorld(object.World), Camera: r13EffectView(t).NativeCamera, Opacity: object.Appearance.Opacity, Scalar: scalar}
	if model := doc.objects.get(object.ID); model.publication != nil {
		in = model.publication.ClassicInput(object.Appearance.Opacity)
		in.Scalar = scalar
	}
	sample, err := asset.Definition.NewSampler().Sample(in)
	if err != nil || len(sample.Geosets) != 1 || len(sample.Layers) != 1 ||
		math.Float32bits(sample.Geosets[0].RawAlpha) != func() uint32 { v, _, _ := scalar.Geoset(0); return v }() ||
		sample.Layers[0].Visibility != func() uint8 { _, v, _ := scalar.Layer(0); return v }() {
		t.Fatal("冻结历史未进入实际GEOS／KMTA采样", err)
	}
	return sample
}

func TestR36HostLocalScalarHistory(t *testing.T) {
	t.Run("ordinary_loop_seek_controls_and_readout", func(t *testing.T) {
		formal, document := r36HostPrepared(t, false, true)
		p := r33RuntimePrepared(formal)
		owner, tick := r36HostOwner(t)
		doc, clock, cold := r36HostInstall(t, owner, tick, p)
		object := p.Scene.Objects[0]
		id := object.ID
		// 第十二批scalar_runtime.go紧凑锚；零初锚仍以实际首帧F0开始。
		coldValue := doc.scalarObjects.get(id)
		if coldValue.scalarObjectAuthor == nil || coldValue.anchor != (ordinaryPlaybackAnchor{}) || coldValue.result.Info().PreF {
			t.Fatal("零历史锚误作已成立的首帧F")
		}
		// 第十四批复用node_runtime.go已核时钟；真实节点结果须与scalar同Time及首帧F0。
		if coldValue.nodeResult == nil || coldValue.nodeResult.Info().Time != coldValue.result.Info().Time || coldValue.nodeResult.Info().PreF {
			t.Fatal("普通首帧未到共同节点时钟或节点F错误")
		}
		r36HostValues(t, doc.scalarObjects.get(id).result, false, 0)
		rng := r8AppPeek(t, owner.random)
		r36HostStep(t, owner, tick, doc, clock, 1500)
		history := r36HostStep(t, owner, tick, doc, clock, 2750)
		value := doc.scalarObjects.get(id)
		r36HostValues(t, value.result, true, 750)
		if !value.plainF || !value.result.Info().PreF || len(doc.objects.values) != 0 || owner.nextModel != 0 || len(owner.prototypes) != 0 || r8AppPeek(t, owner.random) != rng {
			t.Fatal("普通loop清F或标量历史创建了FX／随机")
		}
		if value.nodeResult.Info().Time != value.result.Info().Time || !value.nodeResult.Info().PreF {
			t.Fatal("普通循环节点与标量Time或前F分离")
		}
		r36HostSample(t, doc, history, object)
		oldResult, err := cold.ScalarResults.ResolveClassicScalarResult(id, object.Asset, object.ModelSourceKey)
		if err != nil {
			t.Fatal(err)
		}
		r36HostValues(t, oldResult, false, 0)
		paused, speed := true, float64(2)
		if !r36HostControl(t, clock, PlaybackControl{Paused: &paused, Speed: &speed}) {
			t.Fatal("实际pause／speed控制未接纳")
		}
		r36HostStep(t, owner, tick, doc, clock, 2750)
		r36HostValues(t, doc.scalarObjects.get(id).result, true, 750)
		sequence, frame := int32(0), int32(750)
		control := PlaybackControl{Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: id.Slot, Generation: id.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}}
		if r36HostControl(t, clock, control) {
			t.Fatal("同当前帧的noop清了历史")
		}
		frame = 250
		if !r36HostControl(t, clock, control) {
			t.Fatal("中间真正seek未接纳")
		}
		r36HostStep(t, owner, tick, doc, clock, 2750)
		frame = 750
		if !r36HostControl(t, clock, control) {
			t.Fatal("回同目标的真正seek被当noop")
		}
		input := r36HostStep(t, owner, tick, doc, clock, 2750)
		r36HostValues(t, doc.scalarObjects.get(id).result, false, 750)
		seekValue := doc.scalarObjects.get(id)
		if seekValue.anchor != (ordinaryPlaybackAnchor{sequence: 0, frame: 750, timeline: 2750}) || seekValue.scalarObjectAuthor != coldValue.scalarObjectAuthor || coldValue.anchor != (ordinaryPlaybackAnchor{}) {
			t.Fatal("seek未记录紧凑实际锚、重建作者头或改写旧历史")
		}
		if seekValue.nodeResult.Info().Time != seekValue.result.Info().Time || seekValue.nodeResult.Info().PreF {
			t.Fatal("seek后的节点与标量Time或前F分离")
		}
		if seekValue.result.Info().PreF {
			t.Fatal("真正seek没有给local F0")
		}
		global := uint32(17)
		r36HostControl(t, clock, PlaybackControl{GlobalElapsedMS: &global})
		r36HostStep(t, owner, tick, doc, clock, 2750)
		globalValue := doc.scalarObjects.get(id)
		if globalValue.anchor != seekValue.anchor || globalValue.globalRevision != clock.ribbonGlobalRevision || globalValue.globalRevision == seekValue.globalRevision || globalValue.scalarObjectAuthor != coldValue.scalarObjectAuthor {
			t.Fatal("global控制改写实际锚或没有单独更新global历史")
		}
		if globalValue.nodeResult.Info().Time != globalValue.result.Info().Time || globalValue.nodeResult.Info().PreF {
			t.Fatal("global变化后的节点与标量Time或前F分离")
		}
		if globalValue.result.Info().PreF {
			t.Fatal("显式global锚控制丢了原F0兼容")
		}
		controller := &Controller{doc: document, playback: clock, mirrorRevision: p.Scene.Revision}
		page, err := controller.ReadPlayback(doc.docID, p.Scene.Revision, clock.revision, 0, 1)
		if err != nil || len(page.Objects) != 1 || page.Objects[0].Scalar == nil || page.Objects[0].Scalar.GeosetRawBits != 0x3f000000 || page.Objects[0].Scalar.LayerAlpha != 10 || input.SampleSerial >= page.Objects[0].Scalar.Frame.SampleSerial {
			t.Fatal("只读投影没有真实历史结果／新attempt", err)
		}
		page.Objects[0].Scalar.GeosetRawBits = 0
		again, err := controller.ReadPlayback(doc.docID, p.Scene.Revision, clock.revision, 0, 1)
		if err != nil || again.Objects[0].Scalar.GeosetRawBits != 0x3f000000 {
			t.Fatal("只读观察借出可写正文", err)
		}
	})
	t.Run("mixed_and_derived_history_consumers", func(t *testing.T) {
		formal, _ := r36HostPrepared(t, true, true)
		p := r33RuntimePrepared(formal)
		owner, tick := r36HostOwner(t)
		doc, clock, _ := r36HostInstall(t, owner, tick, p)
		object := p.Scene.Objects[0]
		rng, modelID := r8AppPeek(t, owner.random), doc.objects.get(object.ID).key
		r36HostStep(t, owner, tick, doc, clock, 1500)
		mixed := r36HostStep(t, owner, tick, doc, clock, 2750)
		value, model := doc.scalarObjects.get(object.ID), doc.objects.get(object.ID)
		r36HostValues(t, value.result, true, 750)
		if !value.result.Info().HasPublication || !value.result.Info().PreF || value.result.Info().PoseKey == ([32]byte{}) ||
			value.result.Info().Time != model.publication.ClassicInput(255).Time || model.key != modelID || model.scalarState != nil || r8AppPeek(t, owner.random) != rng {
			t.Fatal("mixed没有唯一前F／State，或为hint重建了物理模型")
		}
		r36HostSample(t, doc, mixed, object)

		shore, _ := r36HostPrepared(t, false, false)
		dOwner, dTick := r36HostOwner(t)
		dDoc, dClock, first := r36HostInstall(t, dOwner, dTick, r33RuntimePrepared(shore))
		if len(first.DerivedModels) == 0 {
			t.Fatal("正式派生资源缺真实实例")
		}
		r36HostStep(t, dOwner, dTick, dDoc, dClock, 1500)
		last := r36HostStep(t, dOwner, dTick, dDoc, dClock, 2750)
		for _, derived := range last.DerivedModels {
			r36HostValues(t, derived.ScalarResult, true, 750)
			asset := dDoc.assets[playbackAsset{derived.Asset, derived.SourceKey}]
			_, err := asset.Definition.NewSampler().Sample(mdx.ClassicSampleInput{Time: derived.Time, InstanceWorld: war3ModelWorld(derived.World), Camera: r13EffectView(t).NativeCamera, Opacity: 255, Scalar: derived.ScalarResult})
			if err != nil || derived.ScalarResult.Info().HasPublication || !derived.ScalarResult.Info().PreF {
				t.Fatal("派生自己的water local历史未到实际消费者", err)
			}
		}
		r36HostValues(t, first.DerivedModels[0].ScalarResult, false, 0)
	})
	t.Run("candidate_failure_budget_and_accepted_retry", func(t *testing.T) {
		formal, _ := r36HostPrepared(t, false, true)
		p := r33RuntimePrepared(formal)
		owner, tick := r36HostOwner(t)
		doc, clock, old := r36HostInstall(t, owner, tick, p)
		object := p.Scene.Objects[0]
		before, bundle, system := doc.scalarObjects.get(object.ID), doc.lastBundle, owner.system
		pose, rng := owner.poseSerial, r8AppPeek(t, owner.random)
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		_, _, err := owner.publishEffects(canceled, doc, clock, r13EffectView(t), time.Unix(400, 0))
		if !errors.Is(err, context.Canceled) || doc.scalarObjects.get(object.ID) != before || doc.lastBundle != bundle || owner.system != system || owner.poseSerial != pose || r8AppPeek(t, owner.random) != rng {
			t.Fatal("报价失败改了State／hint／随机", err)
		}
		// 经真实时钟clone隔离原帧关联，再构造缺锚候选。
		bad := clock.clone()
		bad.objects = map[render.ObjectID]playbackAnchor{}
		_, _, err = owner.publishEffects(context.Background(), doc, bad, r13EffectView(t), time.Unix(400, 0))
		if err == nil || doc.scalarObjects.get(object.ID) != before || doc.lastBundle != bundle || owner.poseSerial != pose {
			t.Fatal("后部失败发布半份local历史")
		}
		accepted := r36HostStep(t, owner, tick, doc, clock, 1500)
		kept, acceptedPose := doc.scalarObjects.get(object.ID), owner.poseSerial
		if err = owner.modelFrameResult(context.Background(), doc, accepted, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		retry := r36HostStep(t, owner, tick, doc, clock, 1500)
		if retry.SampleSerial <= accepted.SampleSerial || doc.scalarObjects.get(object.ID) != kept || owner.poseSerial != acceptedPose || r8AppPeek(t, owner.random) != rng || !doc.lastBundle.pending {
			t.Fatal("B失败重送重新搜索、冷置hint或抽随机")
		}
		if err = owner.modelFrameResult(context.Background(), doc, retry, nil); err != nil {
			t.Fatal(err)
		}
		r36HostStep(t, owner, tick, doc, clock, 2750)
		r36HostValues(t, doc.scalarObjects.get(object.ID).result, true, 750)
		oldResult, err := old.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
		if err != nil {
			t.Fatal(err)
		}
		r36HostValues(t, oldResult, false, 0)

	})
	t.Run("warm_lifecycle_cold_and_save_boundary", func(t *testing.T) {
		formal, previous := r36HostPrepared(t, false, true)
		owner, tick := r36HostOwner(t)
		formal, document := r16BootstrapAuthorDocument(t, owner, formal, previous)
		p := r33RuntimePrepared(formal)
		doc, clock, _ := r36HostInstall(t, owner, tick, p)
		id, object := p.Scene.Objects[0].ID, p.Scene.Objects[0]
		r36HostStep(t, owner, tick, doc, clock, 1500)
		old := r36HostStep(t, owner, tick, doc, clock, 2750)
		paused := true
		r36HostControl(t, clock, PlaybackControl{Paused: &paused})
		old = r36HostStep(t, owner, tick, doc, clock, 2750)
		before := doc.scalarObjects.get(id)
		fresh, err := sceneimport.PrepareRecovery(context.Background(), document, formal)
		if err != nil {
			t.Fatal(err)
		}
		warm, err := owner.installEffects(context.Background(), r33RuntimePrepared(fresh), doc, nil)
		if err != nil || warm != doc || doc.scalarObjects.get(id) != before || !doc.reframe {
			t.Fatal("fresh同FullKey暖恢复丢hint", err)
		}
		clock.lastSerial += 3
		reframed := r36HostStep(t, owner, tick, doc, clock, 2750)
		if reframed.SampleSerial <= old.SampleSerial+3 || doc.scalarObjects.get(id) != before {
			t.Fatal("暖重封没有保原State／Result")
		}
		r36HostValues(t, before.result, true, 750)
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
		}
		authorBefore := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
		transform := editdoc.PlacementTransform{Handle: editdoc.Handle{Slot: id.Slot, Generation: id.Generation}, Position: [3]float32{32, 0, 0}, Scale: [3]float32{1, 1, 1}}
		change, err := document.Apply(editdoc.Meta{CommandID: "r36-local-move", ExpectedRevision: document.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{transform}})
		if err != nil {
			t.Fatal(err)
		}
		apply(change)
		r36HostStep(t, owner, tick, doc, clock, 2750)
		r36HostValues(t, doc.scalarObjects.get(id).result, true, 750)
		change, err = document.Undo(editdoc.Meta{CommandID: "r36-local-undo", ExpectedRevision: document.State().Revision})
		if err != nil {
			t.Fatal(err)
		}
		apply(change)
		r36HostStep(t, owner, tick, doc, clock, 2750)
		r36HostValues(t, doc.scalarObjects.get(id).result, true, 750)
		if !reflect.DeepEqual(authorBefore, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) {
			t.Fatal("运行history污染Undo作者正文")
		}
		saved := filepath.Join(t.TempDir(), "r36-local-saved.w3x")
		receipt, err := document.SaveAs(saved)
		if err != nil || receipt.DocID != doc.docID || receipt.Revision != document.State().Revision {
			t.Fatal("实际保存边界失败", err)
		}
		for _, name := range receipt.WrittenMembers {
			if name != "war3map.wpm" {
				t.Fatal("净Undo后hint成为新的文件writer", receipt.WrittenMembers)
			}
		}
		cold, err := editdoc.Open(saved, editdoc.OpenOptions{DocumentID: "r36-cold-history", WorkDir: t.TempDir(), BrushRules: &formal.Rules, Random: owner.random})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = cold.Close() })
		coldPrepared, err := sceneimport.PrepareWithProfile(context.Background(), cold, formal.GameDir, formal.EditorProfile, nil)
		if err != nil {
			t.Fatal("保存后新Doc正式Prepare", err)
		}
		coldDoc, err := owner.installEffects(context.Background(), r33RuntimePrepared(coldPrepared), doc, nil)
		if err != nil {
			t.Fatal(err)
		}
		coldClock := r33AppClock(t, coldPrepared)
		coldID := coldPrepared.Scene.Objects[0].ID
		frame, seq := int32(750), int32(0)
		r36HostControl(t, coldClock, PlaybackControl{Paused: &paused, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: coldID.Slot, Generation: coldID.Generation}, Asset: coldPrepared.Scene.Objects[0].Asset, Sequence: &seq, FrameMS: &frame}}})
		r36HostStep(t, owner, tick, coldDoc, coldClock, 2750)
		coldValue := coldDoc.scalarObjects.get(coldID)
		r36HostValues(t, coldValue.result, false, 750)
		if coldDoc.docID == doc.docID || coldValue.state == before.state || coldValue.result == before.result || coldValue.result.Info().PreF || object.ModelSourceKey == coldPrepared.Scene.Objects[0].ModelSourceKey {
			t.Fatal("新Doc／保存冷开偷搬暖hint或实际来源身份")
		}
		r36HostValues(t, before.result, true, 750)
	})
}

package app

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 正式原包／DOO／Prepare形成Game资源；纯PRE2另用单节点合法二进制，不删节点造成ordinal错位。
func r37HostPrepared(t *testing.T, kind string, count int) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	source := []byte(r33AppStandSource)
	if kind == "mixed" {
		source = r33AppMixedStandSource(t)
	} else if kind == "pre2" {
		source = []byte(r13EffectMDL)
	}
	if kind == "pre2" {
		source = bytes.Replace(source, []byte("Interval {0,2000}"), []byte("Interval {0,33554435}"), 1)
	} else {
		source = bytes.Replace(source, []byte(r33AppSequences), []byte(`Sequences 1 { Anim "Stand" { Interval {0,33554435}, } }`), 1)
	}
	if kind == "plain" {
		source = bytes.Replace(source, []byte("0:{0,0,0}, 1000:{128,48,32}"), []byte("0:{-2000000000,0,0}, 33554435:{2000000000,0,0}"), 1)
	}
	binary, err := mdx.CompileMDL(source)
	if err != nil {
		t.Fatal("正式节点输入编码", err)
	}
	if kind == "mixed" {
		r33AssertGameMixedBinary(t, binary.Binary)
	}
	parsed, err := mdx.ParseSource(binary.Binary)
	if err != nil || len(parsed.Sequences) != 1 || parsed.Sequences[0].Start != 0 || parsed.Sequences[0].End != 33554435 {
		t.Fatal("正式节点输入SEQ前置不符", err)
	}
	prepared, document := r9AppPrepared(t, 0, false, func(files, _ map[string][]byte) {
		table := bytes.Replace(files[`doodads\doodads.slk`], []byte("C;X4;K\"pathTex\"\n"), []byte("C;X4;K\"pathTex\"\nC;X5;K\"shadow\"\n"), 1)
		files[`doodads\doodads.slk`] = append(table, []byte("C;X1;Y2;K\"R037\"\nC;X2;K\"r37\"\nC;X3;K1\nC;X4;K\"_\"\nC;X5;K0\n")...)
		files["r370.mdx"], files["native.tga"] = bytes.Clone(binary.Binary), bytes.Clone(files["pixel.tga"])
		rows, e := doo.Parse(files["war3map.doo"])
		if e != nil {
			t.Fatal(e)
		}
		rows.Entries = nil
		for n := 0; n < count; n++ {
			rows.Entries = append(rows.Entries, doo.Entry{TypeID: [4]byte{'R', '0', '3', '7'}, X: float32(n * 64), ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1, UniqueID: int32(n + 1)})
		}
		files["war3map.doo"], e = rows.Build()
		if e != nil {
			t.Fatal(e)
		}
	})
	if len(prepared.Scene.Objects) != count {
		t.Fatal("正式DOO没有形成所需同源实例")
	}
	for _, object := range prepared.Scene.Objects {
		asset := r37HostAsset(t, prepared, object)
		if asset.NodeDomain != mdx.ClassicNodeGameArithmetic || asset.Definition != nil && asset.Definition.Info().NodeDomain != asset.NodeDomain ||
			kind == "pre2" && (asset.Definition != nil || asset.PRE2 == nil || asset.Ribbon != nil) ||
			kind == "mixed" && (asset.Definition == nil || asset.PRE2 == nil || asset.Ribbon == nil) {
			t.Fatal("正式Game资源消费者或节点域前置不符")
		}
	}
	return prepared, document
}

func r37HostAsset(t *testing.T, prepared *sceneimport.Prepared, object render.Object) render.ModelAsset {
	t.Helper()
	for _, asset := range prepared.Scene.Models {
		if asset.Key == object.Asset && asset.SourceKey == object.ModelSourceKey {
			return asset
		}
	}
	t.Fatal("实际对象没有同逻辑来源资源")
	return render.ModelAsset{}
}

func r37HostSeek(t *testing.T, owner *ProcessRuntime, tick *uint32, doc *effectDocument, clock *playbackClock, object render.Object, frame int32) render.ModelFrameInput {
	t.Helper()
	paused, sequence := true, int32(0)
	if !r36HostControl(t, clock, PlaybackControl{Paused: &paused, Objects: []ObjectPlaybackControl{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Asset: object.Asset, Sequence: &sequence, FrameMS: &frame}}}) {
		t.Fatal("节点见证必须是真正控制，不能以noop伪造")
	}
	return r36HostStep(t, owner, tick, doc, clock, 0)
}

func r37HostActualDomains(t *testing.T, doc *effectDocument, input render.ModelFrameInput) {
	t.Helper()
	for _, model := range doc.objects.values {
		asset := doc.assets[model.asset]
		if model.publication != nil && model.publication.Info().NodeDomain != asset.NodeDomain {
			t.Fatal("共同publication不是实际逻辑源节点域")
		}
	}
	if input.PRE2 != nil {
		for n := 0; n < input.PRE2.EmitterCount(); n++ {
			emitter, err := input.PRE2.Emitter(n)
			if err != nil || emitter.NodeDomain != mdx.ClassicNodeGameArithmetic {
				t.Fatal("正式Game的opaque PRE2没有实际执行域", err)
			}
		}
	}
}

func TestR37HostGameNodePublicationAndRecovery(t *testing.T) {
	t.Run("ordinary_pre2_and_mixed_real_publish", func(t *testing.T) {
		for _, kind := range []string{"plain", "pre2", "mixed"} {
			formal, _ := r37HostPrepared(t, kind, 1)
			p := r33RuntimePrepared(formal)
			owner, tick := r36HostOwner(t)
			doc, clock, first := r36HostInstall(t, owner, tick, p)
			object := p.Scene.Objects[0]
			input := r37HostSeek(t, owner, tick, doc, clock, object, 16777217)
			r37HostActualDomains(t, doc, input)
			if kind == "pre2" {
				// R46起Game节点域对象都进共同姿态目录；纯PRE2只登记姿态，不得带标量定义、状态或结果。
				for _, state := range doc.scalarObjects.states {
					if state.fullKey != (mdx.ClassicDefinitionKey{}) || state.state != nil || state.result != nil {
						t.Fatal("纯PRE2为节点域创建了标量")
					}
				}
				if input.PRE2 == nil || input.PRE2.EmitterCount() != 1 {
					t.Fatal("纯PRE2漏实际消费者")
				}
				continue
			}
			before := r36HostSample(t, doc, input, object)
			if kind == "plain" {
				next := r37HostSeek(t, owner, tick, doc, clock, object, 16777218)
				after := r36HostSample(t, doc, next, object)
				if before.Time.FrameMS != 16777217 || after.Time.FrameMS != 16777218 || reflect.DeepEqual(before.Groups, after.Groups) {
					t.Fatal("两个旧ratio别名没有进入新节点实际矩阵")
				}
			}
			if first.SampleSerial >= input.SampleSerial {
				t.Fatal("真实控制没有产生新attempt")
			}
		}
	})
	t.Run("derived_time_and_minus_one_sequence", func(t *testing.T) {
		formal, _ := r36HostPrepared(t, true, false)
		owner, tick := r36HostOwner(t)
		doc, clock, old := r36HostInstall(t, owner, tick, r33RuntimePrepared(formal))
		last := r36HostStep(t, owner, tick, doc, clock, 1500)
		if len(old.DerivedModels) == 0 || len(last.DerivedModels) == 0 {
			t.Fatal("正式shore缺派生实例")
		}
		for _, derived := range last.DerivedModels {
			asset := doc.assets[playbackAsset{derived.Asset, derived.SourceKey}]
			if asset.NodeDomain != mdx.ClassicNodeGameArithmetic || derived.Publication == nil || derived.Publication.Info().NodeDomain != asset.NodeDomain {
				t.Fatal("water local派生未携同一真实节点域")
			}
			in := derived.Publication.ClassicInput(255)
			in.Scalar = derived.ScalarResult
			if _, err := asset.Definition.NewSampler().Sample(in); err != nil {
				t.Fatal("派生真实publication未到Classic消费者", err)
			}
		}
		if old.DerivedModels[0].Publication.Info().NodeDomain != mdx.ClassicNodeGameArithmetic {
			t.Fatal("旧派生冻结被新事件改写")
		}
		pure, _ := r37HostPrepared(t, "pre2", 1)
		pOwner, pTick := r36HostOwner(t)
		pDoc, _, _ := r36HostInstall(t, pOwner, pTick, r33RuntimePrepared(pure))
		object := pure.Scene.Objects[0]
		model := pDoc.objects.get(object.ID)
		asset := pDoc.assets[model.asset]
		random := r8AppPeek(t, pOwner.random)
		// 同产品帧路径：PRE2发布前先以同一时间与相机求共同姿态。
		minusOne, camera := mdx.ClassicTime{Sequence: -1, GlobalElapsedMS: 900}, r13EffectView(t).NativeCamera
		var err error
		model.nodeState, model.nodeResult, err = prepareNodePose(gameNodeDefinition(asset), nil, mdx.NodePosePrepareInput{Key: mdx.RibbonModelKey{DocID: pDoc.docID, ModelInstanceID: uint64(object.ID.Slot) + 1, Generation: uint64(object.ID.Generation)}, Ordinary: true, NodeDomain: asset.NodeDomain, Time: minusOne, InstanceWorld: model.world, Camera: camera})
		if err != nil {
			t.Fatal("旧PRE2 -1组合的共同姿态被新增SEQ要求拒绝", err)
		}
		if err = publishEffectModel(pOwner.system, &model, asset, minusOne, camera, true); err != nil || r8AppPeek(t, pOwner.random) != random {
			t.Fatal("旧PRE2 -1组合被新增SEQ要求或随机拒绝", err)
		}
	})
	t.Run("candidate_abort_pending_and_physical_rng", func(t *testing.T) {
		formal, _ := r37HostPrepared(t, "mixed", 2)
		p := r33RuntimePrepared(formal)
		owner, tick := r36HostOwner(t)
		doc, clock, accepted := r36HostInstall(t, owner, tick, p)
		if len(owner.prototypes) != 1 || owner.system.Cost().PrototypeCount != 1 || owner.system.Cost().ModelCount != 2 {
			t.Fatal("同源节点实例拆了物理原型")
		}
		state := uint32(1)
		for range 7 {
			state = state*214013 + 2531011
		}
		if got := r8AppPeek(t, owner.random); got != (state>>16)&0x7fff {
			t.Fatal("一个原型／两个实例不再是原六次Next15", got)
		}
		r37HostActualDomains(t, doc, accepted)
		bundle, system, pose, random := doc.lastBundle, owner.system, owner.poseSerial, r8AppPeek(t, owner.random)
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		_, _, err := owner.publishEffects(canceled, doc, clock, r13EffectView(t), time.Unix(400, 0))
		if !errors.Is(err, context.Canceled) || doc.lastBundle != bundle || owner.system != system || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random {
			t.Fatal("域候选预算失败改变了真实根或RNG", err)
		}
		before := doc.objects.get(p.Scene.Objects[0].ID).publication
		if err = owner.modelFrameResult(context.Background(), doc, accepted, render.ErrConflict); err != nil {
			t.Fatal(err)
		}
		retry := r36HostStep(t, owner, tick, doc, clock, 0)
		after := doc.objects.get(p.Scene.Objects[0].ID).publication
		if retry.SampleSerial <= accepted.SampleSerial || after.Info().NodeDomain != before.Info().NodeDomain || after.Info().VisualKey != before.Info().VisualKey || after.Info().LastPoseStamp != before.Info().LastPoseStamp || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random {
			t.Fatal("接纳后B失败重送重新发布域／pose／随机")
		}
		if err = owner.modelFrameResult(context.Background(), doc, retry, nil); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("author_warm_cold_and_save_boundary", func(t *testing.T) {
		formal, previous := r37HostPrepared(t, "mixed", 1)
		owner, tick := r36HostOwner(t)
		formal, document := r16BootstrapAuthorDocument(t, owner, formal, previous)
		p := r33RuntimePrepared(formal)
		doc, clock, _ := r36HostInstall(t, owner, tick, p)
		object := p.Scene.Objects[0]
		old := r37HostSeek(t, owner, tick, doc, clock, object, 500)
		before := doc.objects.get(object.ID).publication
		fresh, err := sceneimport.PrepareRecovery(context.Background(), document, formal)
		if err != nil {
			t.Fatal(err)
		}
		warm, err := owner.installEffects(context.Background(), r33RuntimePrepared(fresh), doc, nil)
		if err != nil || warm != doc {
			t.Fatal("正式同Doc暖重绑失败", err)
		}
		reframed := r36HostStep(t, owner, tick, doc, clock, 0)
		after := doc.objects.get(object.ID).publication
		if reframed.SampleSerial <= old.SampleSerial || after.Info().NodeDomain != mdx.ClassicNodeGameArithmetic || after.Info().VisualKey != before.Info().VisualKey || after.Info().LastPoseStamp != before.Info().LastPoseStamp {
			t.Fatal("warm没有只重封已接纳域／pose")
		}
		apply := func(change editdoc.ChangeSet) {
			t.Helper()
			delta, e := bridgeDelta(change, p, p.Scene.Revision)
			if e != nil {
				t.Fatal(e)
			}
			if e = owner.maintainEffects(context.Background(), doc, delta); e != nil {
				t.Fatal(e)
			}
			if e = clock.apply(delta); e != nil {
				t.Fatal(e)
			}
			updatePreparedMirror(p, change)
			p.Scene.Revision = change.Revision
		}
		authors := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
		change, err := document.Apply(editdoc.Meta{CommandID: "r37-node-move", ExpectedRevision: document.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Position: [3]float32{32, 0, 0}, Scale: [3]float32{1, 1, 1}}}})
		if err != nil {
			t.Fatal(err)
		}
		apply(change)
		r37HostActualDomains(t, doc, r36HostStep(t, owner, tick, doc, clock, 0))
		change, err = document.Undo(editdoc.Meta{CommandID: "r37-node-undo", ExpectedRevision: document.State().Revision})
		if err != nil {
			t.Fatal(err)
		}
		apply(change)
		last := r36HostStep(t, owner, tick, doc, clock, 0)
		if !reflect.DeepEqual(authors, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) {
			t.Fatal("节点运行域进入作者Undo正文")
		}
		r37HostActualDomains(t, doc, last)
		saved := filepath.Join(t.TempDir(), "r37-node-saved.w3x")
		receipt, err := document.SaveAs(saved)
		if err != nil {
			t.Fatal(err)
		}
		for _, member := range receipt.WrittenMembers {
			if member != "war3map.wpm" {
				t.Fatal("净Undo后节点域成为文件writer", receipt.WrittenMembers)
			}
		}
		cold, err := editdoc.Open(saved, editdoc.OpenOptions{DocumentID: "r37-cold-node", WorkDir: t.TempDir(), BrushRules: &formal.Rules, Random: owner.random})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = cold.Close() })
		coldPrepared, err := sceneimport.PrepareWithProfile(context.Background(), cold, formal.GameDir, formal.EditorProfile, nil)
		if err != nil {
			t.Fatal("保存新Doc正式Game准备", err)
		}
		coldDoc, err := owner.installEffects(context.Background(), r33RuntimePrepared(coldPrepared), doc, nil)
		if err != nil {
			t.Fatal(err)
		}
		coldClock := r33AppClock(t, coldPrepared)
		coldInput := r37HostSeek(t, owner, tick, coldDoc, coldClock, coldPrepared.Scene.Objects[0], 500)
		r37HostActualDomains(t, coldDoc, coldInput)
		if coldDoc.docID == doc.docID || coldDoc.objects.get(coldPrepared.Scene.Objects[0].ID).publication == before || before.Info().NodeDomain != mdx.ClassicNodeGameArithmetic || !strings.Contains(cold.State().SourcePath, "r37-node-saved") {
			t.Fatal("保存冷开搬了旧publication或改旧冻结域")
		}
	})
}

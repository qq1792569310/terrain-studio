package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 只复制原材质给GEOS，保FX实际消费的MTLS0及原全部轨道；数值期望另读A独立oracle。
func r40HostTXANBinary(t *testing.T, source []byte) []byte {
	t.Helper()
	if len(source) < 4 || string(source[:4]) != "MDLX" {
		t.Fatal("TXAN母本不是MDX")
	}
	result := []byte("MDLX")
	materials, geos := 0, 0
	for offset := 4; offset < len(source); {
		if len(source)-offset < 8 {
			t.Fatal("TXAN母本chunk头截断")
		}
		size := int(binary.LittleEndian.Uint32(source[offset+4:]))
		if size < 0 || size > len(source)-offset-8 {
			t.Fatal("TXAN母本chunk跨度越界")
		}
		tag := string(source[offset : offset+4])
		body := bytes.Clone(source[offset+8 : offset+8+size])
		switch tag {
		case "TXAN":
			t.Fatal("TXAN母本意外已有动画目录")
		case "MTLS":
			if len(body) < 48 || int(binary.LittleEndian.Uint32(body)) != len(body) || string(body[12:16]) != "LAYS" || binary.LittleEndian.Uint32(body[16:]) != 1 || binary.LittleEndian.Uint32(body[36:]) != ^uint32(0) || binary.LittleEndian.Uint32(body[40:]) != 0 {
				t.Fatal("TXAN母本不是单材质单非default层")
			}
			layer := bytes.Clone(body)
			binary.LittleEndian.PutUint32(layer[36:], 0)
			body = append(body, layer...)
			materials++
		case "GEOS":
			if len(body) < 4 || int(binary.LittleEndian.Uint32(body)) != len(body) {
				t.Fatal("TXAN母本不是单GEOS")
			}
			at := 4
			for _, section := range []struct {
				tag    string
				stride int
			}{{"VRTX", 12}, {"NRMS", 12}, {"PTYP", 4}, {"PCNT", 4}, {"PVTX", 2}, {"GNDX", 1}, {"MTGC", 4}, {"MATS", 4}} {
				if len(body)-at < 8 || string(body[at:at+4]) != section.tag {
					t.Fatal("TXAN母本GEOS子块不同", section.tag)
				}
				count := int(binary.LittleEndian.Uint32(body[at+4:]))
				if count < 0 || count > (len(body)-at-8)/section.stride {
					t.Fatal("TXAN母本GEOS子块越界")
				}
				at += 8 + count*section.stride
			}
			if len(body)-at < 44 || binary.LittleEndian.Uint32(body[at:]) != 0 {
				t.Fatal("TXAN母本材质索引或extent尾不同")
			}
			binary.LittleEndian.PutUint32(body[at:], 1)
			geos++
		}
		result = append(result, tag...)
		result = binary.LittleEndian.AppendUint32(result, uint32(len(body)))
		result = append(result, body...)
		offset += 8 + size
	}
	if materials != 1 || geos != 1 {
		t.Fatal("TXAN母本目录不唯一")
	}
	record := make([]byte, 4)
	for _, track := range []struct {
		tag    string
		values []uint32
	}{{"KTAT", []uint32{0, 0, 0}}, {"KTAS", []uint32{0x3f800000, 0x3f800000, 0x3f800000}}, {"KTAR", []uint32{0, 0, 0x3f800000, 0x3f800000}}} {
		record = append(record, track.tag...)
		for _, value := range []uint32{2, 1, ^uint32(0)} {
			record = binary.LittleEndian.AppendUint32(record, value)
		}
		for _, frame := range []uint32{0, 1000} {
			record = binary.LittleEndian.AppendUint32(record, frame)
			for _, value := range track.values {
				record = binary.LittleEndian.AppendUint32(record, value)
			}
		}
	}
	if len(record) != 156 {
		t.Fatal("TXAN独立wire跨度不同")
	}
	binary.LittleEndian.PutUint32(record, uint32(len(record)))
	result = append(result, "TXAN"...)
	result = binary.LittleEndian.AppendUint32(result, uint32(len(record)))
	return append(result, record...)
}

// 只消费事前冻结的独立算式，不从Sampler结果回填；此例与宿主原节点/标量轨无关。
func r40HostMatrixGold(t *testing.T, game bool) [12]uint32 {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "tmp", "r40-game-txan-20261029", "a", "cpu-expected-r0.json"))
	if err != nil {
		t.Fatal(err)
	}
	var oracle struct {
		Cases []struct {
			ID                               string
			GameMatrixBits, LegacyMatrixBits []uint32
			Time                             struct{ Sequence, FrameMS int32 }
		}
	}
	if err = json.Unmarshal(raw, &oracle); err != nil {
		t.Fatal(err)
	}
	found := 0
	var out [12]uint32
	for _, entry := range oracle.Cases {
		if entry.ID != "http_rst_identity_trs" {
			continue
		}
		bits := entry.LegacyMatrixBits
		if game {
			bits = entry.GameMatrixBits
		}
		if len(bits) != len(out) || entry.Time.Sequence != 0 || entry.Time.FrameMS != 500 {
			t.Fatal("独立TXAN有限见证不完整")
		}
		copy(out[:], bits)
		found++
	}
	if found != 1 {
		t.Fatal("独立TXAN有限见证不唯一")
	}
	return out
}

func r40HostCheckSample(t *testing.T, definition *mdx.ClassicDefinition, sample mdx.ClassicSample, gold [12]uint32) {
	t.Helper()
	geometry := definition.ExportGeometry()
	if len(geometry.Geosets) != 1 || geometry.Geosets[0].MaterialID != 1 || len(geometry.Materials) != 2 || len(geometry.Materials[1].Layers) != 1 || geometry.Materials[1].Layers[0].ID != 1 ||
		len(sample.Layers) != 2 || sample.Layers[1].LayerID != 1 || sample.Layers[1].TextureAnimationID != 0 || len(sample.TextureMatrices) != 1 || sample.TextureMatrices[0].TextureAnimationID != 0 {
		t.Fatal("真实GEOS未消费新材质的Layer1/TXAN0")
	}
	for index, value := range sample.TextureMatrices[0].Matrix {
		if math.Float32bits(value) != gold[index] {
			t.Fatalf("Layer1矩阵[%d]=%08x want=%08x", index, math.Float32bits(value), gold[index])
		}
	}
}

// 冷开按实际产品双policy和完整运行根接纳，不以Prepare成功代替宿主绑定。
func r40HostOpen(t *testing.T, path string, base *sceneimport.Prepared, id string, random *kkwerand.Process) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	work := t.TempDir()
	rules, err := sceneimport.ReadOpenRulesWithProfile(context.Background(), path, base.GameDir, work, base.EditorProfile)
	if err != nil {
		t.Fatal(err)
	}
	policy := new(sceneimport.PolicyHolder)
	controller := &Controller{opts: Options{Random: random}}
	options := controller.authorOpenOptions(work, base.GamePaths, &rules, policy)
	options.DocumentID = id
	document, err := editdoc.Open(path, options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = document.Close() })
	prepared, err := sceneimport.PrepareWithProfile(context.Background(), document, base.GameDir, base.EditorProfile, nil)
	if err != nil || prepared.Rules.ID != rules.ID {
		t.Fatal("TXAN正式冷Prepare失败", err)
	}
	if prepared.Scene.DocID == "" || document.State().DocID != prepared.Scene.DocID {
		t.Fatal("TXAN冷根缺实际Doc身份", id)
	}
	if err = bindPreparedNative(document, prepared); err != nil {
		t.Fatal(err)
	}
	if err = document.BindPathingRules(prepared.PathingRules); err != nil {
		t.Fatal(err)
	}
	if err = bindPreparedTerrain(document, prepared); err != nil {
		t.Fatal(err)
	}
	if err = policy.Publish(prepared.Manifest); err != nil {
		t.Fatal(err)
	}
	return prepared, document
}

func r40HostPrepared(t *testing.T, derived bool) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	// R36只在effects&&!ordinary核三族一槽；不重用R33矛盾的ordinary组合。
	base, previous := r36HostPrepared(t, true, !derived)
	member := "ordinary0.mdx"
	if derived {
		member = "shore\\good\\good0.mdl"
	}
	raw, err := previous.ReadOriginalMember(member)
	if err != nil {
		t.Fatal(err)
	}
	body := r40HostTXANBinary(t, raw)
	archiveBytes, err := os.ReadFile(previous.State().SourcePath)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "r40-txan-host.w3x")
	if err = os.WriteFile(path, archiveBytes, 0600); err != nil {
		t.Fatal(err)
	}
	archive, err := mpq.OpenRW(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = archive.Upsert(member, body); err != nil {
		_ = archive.Close()
		t.Fatal(err)
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err = previous.Close(); err != nil {
		t.Fatal(err)
	}
	prepared, document := r40HostOpen(t, path, base, "r40-txan-host", r8AppProcess(t))
	if derived {
		if prepared.Shore == nil || !prepared.Shore.Complete() || !prepared.Shore.UsesGameStand() {
			t.Fatal("TXAN正式水岸浪目录不完整")
		}
		for _, family := range prepared.Shore.Families {
			if family.DeclaredCount != 1 || len(family.Slots) != 1 || family.Slots[0].State != sceneimport.ShoreSlotReady || family.Slots[0].Asset.Definition == nil || family.Slots[0].Asset.PRE2 == nil || family.Slots[0].Asset.Ribbon == nil {
				t.Fatal("TXAN三族未保真实GEOS/PRE2/RIBB完整槽")
			}
		}
	}
	return prepared, document
}

func r40HostSample(t *testing.T, asset render.ModelAsset, input mdx.ClassicSampleInput) mdx.ClassicSample {
	t.Helper()
	if asset.Definition == nil || asset.Definition.Info().MaterialDomain != mdx.ClassicMaterialGameD3D9 || asset.Definition.Info().ScalarDomain != mdx.ClassicScalarGame || asset.NodeDomain != mdx.ClassicNodeGameArithmetic || input.Scalar == nil ||
		input.Scalar.Info().DefinitionKey != asset.Definition.Info().Key || input.Scalar.Info().Time != input.Time {
		t.Fatal("TXAN实际Scalar/Time/完整定义未绑定")
	}
	key, err := asset.Definition.PrepareSampleKey(input)
	if err != nil {
		t.Fatal("TXAN真实publication未到proof", err)
	}
	sample, err := asset.Definition.NewSampler().Sample(input)
	if err != nil {
		t.Fatal("TXAN宿主冻结输入未到Sampler", err)
	}
	r40HostCheckSample(t, asset.Definition, sample, r40HostMatrixGold(t, true))
	raw, alpha, err := input.Scalar.Layer(sample.Layers[1].LayerID)
	if err != nil || math.Float32bits(sample.Layers[1].RawAlpha) != raw || sample.Layers[1].Visibility != alpha {
		t.Fatal("把Layer0读面冒作真实Layer1标量", err)
	}
	again, err := asset.Definition.PrepareSampleKey(input)
	if err != nil || !key.Equivalent(again) {
		t.Fatal("同冻结输入的TXAN proof漂移", err)
	}
	return sample
}

func r40HostOrdinary(t *testing.T, doc *effectDocument, frame render.ModelFrameInput, object render.Object) *mdx.ClassicScalarResult {
	t.Helper()
	asset := doc.assets[playbackAsset{object.Asset, object.ModelSourceKey}]
	result, err := frame.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
	if err != nil || result == nil || doc.scalarObjects[object.ID].fullKey != asset.Definition.Info().Key {
		t.Fatal("TXAN宿主Scalar目录未按实际完整身份解析", err)
	}
	time, err := frame.Times.ResolveClassicTime(object.ID, object.Asset)
	if err != nil {
		t.Fatal(err)
	}
	input := mdx.ClassicSampleInput{Time: time, InstanceWorld: war3ModelWorld(object.World), Camera: r13EffectView(t).NativeCamera, Opacity: object.Appearance.Opacity, Scalar: result}
	model, exists := doc.objects[object.ID]
	if !exists || model.publication == nil {
		t.Fatal("普通mixed没有实际共同publication")
	}
	input = model.publication.ClassicInput(object.Appearance.Opacity)
	input.Scalar = result
	r40HostSample(t, asset, input)
	return result
}

func TestR40HostGameTXANLifecycle(t *testing.T) {
	t.Run("ordinary_and_derived_publication_author_history", func(t *testing.T) {
		formal, previous := r40HostPrepared(t, false)
		owner, tick := r36HostOwner(t)
		formal, document := r16BootstrapAuthorDocument(t, owner, formal, previous)
		original, err := os.ReadFile(document.State().SourcePath)
		if err != nil {
			t.Fatal(err)
		}
		p := r33RuntimePrepared(formal)
		doc, clock, initial := r36HostInstall(t, owner, tick, p)
		object := p.Scene.Objects[0]
		before := r40HostOrdinary(t, doc, initial, object)
		beforeInfo := before.Info()
		authors := document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})
		apply := func(change editdoc.ChangeSet) render.ModelFrameInput {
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
			return r36HostStep(t, owner, tick, doc, clock, 0)
		}
		change, err := document.Apply(editdoc.Meta{CommandID: "r40-txan-move", ExpectedRevision: document.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Position: [3]float32{32, 0, 0}, Scale: [3]float32{1, 1, 1}}}})
		if err != nil {
			t.Fatal(err)
		}
		moved := apply(change)
		if r40HostOrdinary(t, doc, moved, p.Scene.Objects[0]).Info().DefinitionKey != beforeInfo.DefinitionKey || p.Scene.Objects[0].Asset != object.Asset || p.Scene.Objects[0].ModelSourceKey != object.ModelSourceKey {
			t.Fatal("作者变换改变TXAN完整资源")
		}
		change, err = document.Undo(editdoc.Meta{CommandID: "r40-txan-undo", ExpectedRevision: document.State().Revision})
		if err != nil {
			t.Fatal(err)
		}
		undone := apply(change)
		r40HostOrdinary(t, doc, undone, p.Scene.Objects[0])
		if !reflect.DeepEqual(authors, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) {
			t.Fatal("TXAN运行体进入作者Undo")
		}
		change, err = document.Redo(editdoc.Meta{CommandID: "r40-txan-redo", ExpectedRevision: document.State().Revision})
		if err != nil {
			t.Fatal(err)
		}
		redone := apply(change)
		r40HostOrdinary(t, doc, redone, p.Scene.Objects[0])
		after, err := os.ReadFile(document.State().SourcePath)
		if err != nil || !bytes.Equal(original, after) || before.Info() != beforeInfo {
			t.Fatal("TXAN维护改写原图或旧冻结结果", err)
		}
		derivedPrepared, _ := r40HostPrepared(t, true)
		derivedOwner, derivedTick := r36HostOwner(t)
		derivedDoc, derivedClock, first := r36HostInstall(t, derivedOwner, derivedTick, r33RuntimePrepared(derivedPrepared))
		last := r36HostStep(t, derivedOwner, derivedTick, derivedDoc, derivedClock, 1500)
		if len(first.DerivedModels) == 0 || len(last.DerivedModels) == 0 {
			t.Fatal("TXAN未形成真正水岸浪派生")
		}
		for _, derived := range last.DerivedModels {
			asset := derivedDoc.assets[playbackAsset{derived.Asset, derived.SourceKey}]
			if derived.ModelInstanceID == 0 || derived.Generation == 0 || derived.Publication == nil || derived.ScalarResult == nil {
				t.Fatal("TXAN派生未绑定实际实例/来源/publication")
			}
			input := derived.Publication.ClassicInput(255)
			input.Scalar = derived.ScalarResult
			if input.Time != derived.Time {
				t.Fatal("TXAN混同公共global与实例视觉Time")
			}
			r40HostSample(t, asset, input)
		}
	})
	t.Run("same_doc_reframe_and_new_doc_cold", func(t *testing.T) {
		formal, document := r40HostPrepared(t, false)
		owner, tick := r36HostOwner(t)
		p := r33RuntimePrepared(formal)
		doc, clock, old := r36HostInstall(t, owner, tick, p)
		object := p.Scene.Objects[0]
		r40HostOrdinary(t, doc, old, object)
		r36HostStep(t, owner, tick, doc, clock, 1500)
		history := r36HostStep(t, owner, tick, doc, clock, 2750)
		before := doc.scalarObjects[object.ID]
		r40HostOrdinary(t, doc, history, object)
		pose, random := owner.poseSerial, r8AppPeek(t, owner.random)
		fresh, err := sceneimport.PrepareRecovery(context.Background(), document, formal)
		if err != nil {
			t.Fatal("TXAN完整水/地形根未到fresh恢复", err)
		}
		warm, err := owner.installEffects(context.Background(), r33RuntimePrepared(fresh), doc, nil)
		if err != nil || warm != doc || doc.scalarObjects[object.ID] != before || !doc.reframe {
			t.Fatal("M3暖恢复清carry或未重封", err)
		}
		retry := r36HostStep(t, owner, tick, doc, clock, 2750)
		if retry.SampleSerial <= history.SampleSerial || doc.scalarObjects[object.ID] != before || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random {
			t.Fatal("新Scene重封重新推进逻辑pose/Scalar/随机")
		}
		r40HostOrdinary(t, doc, retry, fresh.Scene.Objects[0])
		bad := *fresh
		bad.Scene = fresh.Scene
		bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
		bad.Scene.Models[0].SourceKey[0] ^= 0x80
		if _, err = owner.installEffects(context.Background(), r33RuntimePrepared(&bad), doc, nil); err == nil || doc.scalarObjects[object.ID] != before || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random {
			t.Fatal("来源漂移被接纳或损旧根")
		}
		state := document.State()
		coldOwner, coldTick := r36HostOwner(t)
		coldPrepared, _ := r40HostOpen(t, state.SourcePath, formal, "r40-txan-cold", coldOwner.random)
		coldDoc, _, coldFrame := r36HostInstall(t, coldOwner, coldTick, r33RuntimePrepared(coldPrepared))
		coldObject := coldPrepared.Scene.Objects[0]
		r40HostOrdinary(t, coldDoc, coldFrame, coldObject)
		cold := coldDoc.scalarObjects[coldObject.ID]
		if coldDoc.docID == doc.docID || cold.state == before.state || cold.result == before.result || document.State() != state {
			t.Fatal("新Doc搬运旧暖运行体或改变作者根")
		}
	})
}

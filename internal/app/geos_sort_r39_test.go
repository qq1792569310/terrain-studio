package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 只改自造源的两个主extent词；小顶点、节点、FX及序列正文保持。
func r39HostSortBinary(t *testing.T, source []byte) []byte {
	t.Helper()
	raw := bytes.Clone(source)
	geos := 0
	for offset := 4; offset < len(raw); {
		if len(raw)-offset < 8 {
			t.Fatal("宿主排序源chunk头截断")
		}
		size := int(binary.LittleEndian.Uint32(raw[offset+4:]))
		if size < 0 || size > len(raw)-offset-8 {
			t.Fatal("宿主排序源chunk跨度越界")
		}
		if string(raw[offset:offset+4]) == "GEOS" {
			body := raw[offset+8 : offset+8+size]
			if len(body) < 4 || int(binary.LittleEndian.Uint32(body)) != len(body) {
				t.Fatal("宿主排序母本必须为单GEOS记录")
			}
			at := 4
			for _, section := range []struct {
				tag    string
				stride int
			}{{"VRTX", 12}, {"NRMS", 12}, {"PTYP", 4}, {"PCNT", 4}, {"PVTX", 2}, {"GNDX", 1}, {"MTGC", 4}, {"MATS", 4}} {
				if len(body)-at < 8 || string(body[at:at+4]) != section.tag {
					t.Fatal("宿主排序母本GEOS子块不同", section.tag)
				}
				count := int(binary.LittleEndian.Uint32(body[at+4:]))
				if count < 0 || count > (len(body)-at-8)/section.stride {
					t.Fatal("宿主排序GEOS子块越界", section.tag)
				}
				at += 8 + count*section.stride
			}
			if len(body)-at < 44 {
				t.Fatal("宿主排序GEOS缺主extent尾")
			}
			for _, valueOffset := range []int{at + 16, at + 20, at + 24, at + 28, at + 32, at + 36} {
				if binary.LittleEndian.Uint32(body[valueOffset:])&0x7f800000 == 0x7f800000 {
					t.Fatal("宿主排序母本不是finite主extent")
				}
			}
			binary.LittleEndian.PutUint32(body[at+16:], 0x7f7fffff)
			binary.LittleEndian.PutUint32(body[at+28:], 0x7f7fffff)
			geos++
		}
		offset += 8 + size
	}
	if geos != 1 {
		t.Fatal("宿主排序源没有唯一主GEOS")
	}
	return raw
}

// 复用既有正式水岸／普通母本，另建归档副本后重新Open，不改母本或手填Definition。
func r39HostPrepared(t *testing.T, derived bool) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	var base *sceneimport.Prepared
	var previous *editdoc.Document
	member := "ordinary0.mdx"
	if derived {
		base, previous = r33AppPrepared(t, true, false, false)
		member = `shore\good\good0.mdl`
	} else {
		// 普通混合源使用已有合法母本；R33混合岸浪前置要求三族各一完整槽。
		base, previous = r36HostPrepared(t, true, true)
	}
	model, err := previous.ReadOriginalMember(member)
	if err != nil {
		t.Fatal(err)
	}
	archiveBytes, err := os.ReadFile(previous.State().SourcePath)
	if err != nil {
		t.Fatal(err)
	}
	mapPath := filepath.Join(t.TempDir(), "r39-sort-host.w3x")
	if err = os.WriteFile(mapPath, archiveBytes, 0600); err != nil {
		t.Fatal(err)
	}
	archive, err := mpq.OpenRW(mapPath)
	if err != nil {
		t.Fatal(err)
	}
	if err = archive.Upsert(member, r39HostSortBinary(t, model)); err != nil {
		_ = archive.Close()
		t.Fatal(err)
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err = previous.Close(); err != nil {
		t.Fatal(err)
	}
	rules, err := sceneimport.ReadOpenRulesWithProfile(context.Background(), mapPath, base.GameDir, t.TempDir(), base.EditorProfile)
	if err != nil {
		t.Fatal(err)
	}
	holder := new(sceneimport.PolicyHolder)
	document, err := editdoc.Open(mapPath, editdoc.OpenOptions{DocumentID: "r39-sort-host", WorkDir: t.TempDir(), BrushRules: &rules, TerrainPolicy: holder.Terrain, Random: r8AppProcess(t)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = document.Close() })
	prepared, err := sceneimport.PrepareWithProfile(context.Background(), document, base.GameDir, base.EditorProfile, nil)
	if err != nil {
		t.Fatal("排序源补丁未到正式宿主冷装配", err)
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
	if err = holder.Publish(prepared.Manifest); err != nil {
		t.Fatal(err)
	}
	return prepared, document
}

func r39HostCenter(t *testing.T, asset render.ModelAsset) {
	t.Helper()
	if asset.Definition == nil || asset.Definition.Info().MaterialDomain != mdx.ClassicMaterialGameD3D9 || asset.Definition.Info().ScalarDomain != mdx.ClassicScalarGame || asset.NodeDomain != mdx.ClassicNodeGameArithmetic {
		t.Fatal("宿主资源没有完整Game定义")
	}
	geometry := asset.Definition.ExportGeometry()
	if len(geometry.Geosets) != 1 || !geometry.Geosets[0].HasSortCenter || math.Float32bits(geometry.Geosets[0].SortCenter[0]) != 0x7f800000 || len(geometry.Materials) != 1 || geometry.Materials[0].Layers[0].FilterMode != 2 {
		t.Fatal("宿主实际透明几何丢失finite源派生中心")
	}
}

func r39HostScalarBinding(t *testing.T, doc *effectDocument, input render.ModelFrameInput, object render.Object) *mdx.ClassicScalarResult {
	t.Helper()
	asset := doc.assets[playbackAsset{object.Asset, object.ModelSourceKey}]
	r39HostCenter(t, asset)
	if input.ScalarResults == nil {
		t.Fatal("宿主没有同次冻结标量目录")
	}
	result, err := input.ScalarResults.ResolveClassicScalarResult(object.ID, object.Asset, object.ModelSourceKey)
	if err != nil || result == nil || result.Info().DefinitionKey != asset.Definition.Info().Key || doc.scalarObjects.get(object.ID).fullKey != asset.Definition.Info().Key {
		t.Fatal("宿主标量未绑定当前完整定义和实际来源", err)
	}
	r36HostSample(t, doc, input, object)
	return result
}

func TestR39HostGameGEOSSortKeyLifecycle(t *testing.T) {
	t.Run("ordinary_derived_fullkey_and_author_lifecycle", func(t *testing.T) {
		formal, previous := r39HostPrepared(t, false)
		owner, tick := r36HostOwner(t)
		formal, document := r16BootstrapAuthorDocument(t, owner, formal, previous)
		original, err := os.ReadFile(document.State().SourcePath)
		if err != nil {
			t.Fatal(err)
		}
		p := r33RuntimePrepared(formal)
		doc, clock, initial := r36HostInstall(t, owner, tick, p)
		object := p.Scene.Objects[0]
		before := r39HostScalarBinding(t, doc, initial, object)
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
		change, err := document.Apply(editdoc.Meta{CommandID: "r39-sort-move", ExpectedRevision: document.State().Revision}, editdoc.Edit{Update: []editdoc.PlacementTransform{{Handle: editdoc.Handle{Slot: object.ID.Slot, Generation: object.ID.Generation}, Position: [3]float32{32, 0, 0}, Scale: [3]float32{1, 1, 1}}}})
		if err != nil {
			t.Fatal(err)
		}
		moved := apply(change)
		movedObject := p.Scene.Objects[0]
		if movedObject.Asset != object.Asset || movedObject.ModelSourceKey != object.ModelSourceKey || r39HostScalarBinding(t, doc, moved, movedObject).Info().DefinitionKey != beforeInfo.DefinitionKey {
			t.Fatal("作者变换改变了排序源完整身份")
		}
		change, err = document.Undo(editdoc.Meta{CommandID: "r39-sort-undo", ExpectedRevision: document.State().Revision})
		if err != nil {
			t.Fatal(err)
		}
		undone := apply(change)
		r39HostScalarBinding(t, doc, undone, p.Scene.Objects[0])
		if !reflect.DeepEqual(authors, document.QueryPlacements([4]float32{-4096, -4096, 4096, 4096})) {
			t.Fatal("排序运行元数据进入了作者Undo正文")
		}
		change, err = document.Redo(editdoc.Meta{CommandID: "r39-sort-redo", ExpectedRevision: document.State().Revision})
		if err != nil {
			t.Fatal(err)
		}
		redone := apply(change)
		r39HostScalarBinding(t, doc, redone, p.Scene.Objects[0])
		afterArchive, err := os.ReadFile(document.State().SourcePath)
		if err != nil || !bytes.Equal(original, afterArchive) || before.Info() != beforeInfo {
			t.Fatal("维护改写了原图或旧冻结结果", err)
		}
		// 真正岸浪实例另走现有构造／publication／ScalarResult，不把普通对象手填成派生。
		derivedPrepared, _ := r39HostPrepared(t, true)
		derivedOwner, derivedTick := r36HostOwner(t)
		derivedDoc, derivedClock, first := r36HostInstall(t, derivedOwner, derivedTick, r33RuntimePrepared(derivedPrepared))
		last := r36HostStep(t, derivedOwner, derivedTick, derivedDoc, derivedClock, 1500)
		if len(first.DerivedModels) == 0 || len(last.DerivedModels) == 0 {
			t.Fatal("排序源没有形成真实岸浪派生")
		}
		for _, derived := range last.DerivedModels {
			asset := derivedDoc.assets[playbackAsset{derived.Asset, derived.SourceKey}]
			r39HostCenter(t, asset)
			if derived.ModelInstanceID == 0 || derived.Generation == 0 || derived.Publication == nil || derived.ScalarResult == nil || derived.ScalarResult.Info().DefinitionKey != asset.Definition.Info().Key {
				t.Fatal("派生排序资源未绑定实际实例及完整定义")
			}
			input := derived.Publication.ClassicInput(255)
			input.Scalar = derived.ScalarResult
			if input.Time != derived.Time {
				t.Fatal("派生排序资源的scalar与实际视觉Time不同")
			}
			if _, err = asset.Definition.NewSampler().Sample(input); err != nil {
				t.Fatal("真实派生冻结结果未到Classic消费者", err)
			}
		}
	})
	t.Run("same_doc_warm_and_new_doc_cold_bindings", func(t *testing.T) {
		formal, document := r39HostPrepared(t, false)
		owner, tick := r36HostOwner(t)
		p := r33RuntimePrepared(formal)
		doc, clock, old := r36HostInstall(t, owner, tick, p)
		object := p.Scene.Objects[0]
		before := doc.scalarObjects.get(object.ID)
		r39HostScalarBinding(t, doc, old, object)
		pose, random := owner.poseSerial, r8AppPeek(t, owner.random)
		fresh, err := sceneimport.PrepareRecovery(context.Background(), document, formal)
		if err != nil {
			t.Fatal(err)
		}
		warm, err := owner.installEffects(context.Background(), r33RuntimePrepared(fresh), doc, nil)
		if err != nil || warm != doc || doc.scalarObjects.get(object.ID) != before || !doc.reframe {
			t.Fatal("fresh M2恢复冷置carry或未重封", err)
		}
		retry := r36HostStep(t, owner, tick, doc, clock, 0)
		if retry.SampleSerial <= old.SampleSerial || doc.scalarObjects.get(object.ID) != before || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random {
			t.Fatal("新Scene重封重新推进pose／scalar／随机")
		}
		r39HostScalarBinding(t, doc, retry, fresh.Scene.Objects[0])
		bad := *fresh
		bad.Scene = fresh.Scene
		bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
		bad.Scene.Models[0].SourceKey[0] ^= 0x80
		if _, err = owner.installEffects(context.Background(), r33RuntimePrepared(&bad), doc, nil); err == nil || doc.scalarObjects.get(object.ID) != before || owner.poseSerial != pose || r8AppPeek(t, owner.random) != random {
			t.Fatal("来源漂移恢复被接纳或改变旧逻辑根")
		}
		state := document.State()
		cold, err := editdoc.Open(state.SourcePath, editdoc.OpenOptions{DocumentID: "r39-sort-cold", WorkDir: t.TempDir(), BrushRules: &formal.Rules, Random: owner.random})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = cold.Close() })
		coldPrepared, err := sceneimport.PrepareWithProfile(context.Background(), cold, formal.GameDir, formal.EditorProfile, nil)
		if err != nil {
			t.Fatal(err)
		}
		coldDoc, _, coldInput := r36HostInstall(t, owner, tick, r33RuntimePrepared(coldPrepared))
		coldObject := coldPrepared.Scene.Objects[0]
		coldValue := coldDoc.scalarObjects.get(coldObject.ID)
		r39HostScalarBinding(t, coldDoc, coldInput, coldObject)
		if coldDoc.docID == doc.docID || coldValue.state == before.state || coldValue.result == before.result || document.State() != state {
			t.Fatal("新Doc搬运旧运行正文或改变作者保存边界")
		}
	})
}

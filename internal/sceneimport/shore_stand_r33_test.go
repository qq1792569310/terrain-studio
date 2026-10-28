package sceneimport

import (
	"bytes"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

const r33SceneStandSource = `Version { FormatVersion 800, }
Sequences 2 { Anim "Stand Edge" { Interval {0,999}, Rarity 5.05889368057251, } Anim "Stand Main" { Interval {1000,1999}, } }
Textures 1 { Bitmap { Image "a.blp", } }
Materials 1 { Material { Layer { FilterMode None, Unshaded, static TextureID 0, } } }
Bone "root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, Translation 2 { Linear, 0:{0,0,0}, 1000:{128,48,32}, } }
Geoset { Vertices 3 { {0,0,0},{32,0,0},{0,32,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, } TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup {0,0,0,} Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, } MaterialID 0, }
PivotPoints 1 { {0,0,0}, }`

// 使用正式水岸准备入口；模式由生产者写入，不从材质或文件后缀注入。
func r33SceneStandResources(t *testing.T, mode shoreRequestMode) (*importer, *Prepared) {
	t.Helper()
	row := r13ShoreRow()
	row["shoredir"], row["shoresfile"], row["shoresvar"] = "shore", "stand", "1"
	files := r13ShoreFiles(row)
	body := []byte(r33SceneStandSource)
	if mode == shoreRequestGame {
		compiled, err := mdx.CompileMDL(body)
		if err != nil {
			t.Fatal("双动作二进制夹具前置：", err)
		}
		body = compiled.Binary
	}
	files[`shore\stand\stand0.mdl`] = body
	files["a.blp"] = fixtureMips()
	importer, _ := r32ShoreImporter(files)
	prepared := r5WaterPrepared()
	var err error
	if mode == shoreRequestGame {
		err = importer.prepareWaterAndShore(prepared, nil)
	} else {
		err = importer.prepareWaterAndShoreWithMode(prepared, nil, mode)
	}
	if err != nil || prepared.Shore == nil || !prepared.Shore.Complete() || len(prepared.Shore.Families[0].Slots) != 1 {
		t.Fatal("正式岸浪producer未形成完整目录：", err)
	}
	slot := prepared.Shore.Families[0].Slots[0]
	if slot.State != ShoreSlotReady || slot.Asset.Definition == nil || len(slot.Asset.Definition.Sequences()) != 2 {
		t.Fatal("双动作未到真实Classic定义", slot.State)
	}
	return importer, prepared
}

func TestR33SceneImportShoreStandModeAndRecovery(t *testing.T) {
	t.Run("formal_game_requests_bind_mode", func(t *testing.T) {
		importer, prepared := r33SceneStandResources(t, shoreRequestGame)
		slot := prepared.Shore.Families[0].Slots[0]
		if !prepared.Shore.UsesGameStand() || slot.Format != mdx.ClassicBinaryMDX {
			t.Fatal("正式Game模式或binary-in-mdl格式未接纳")
		}
		// 生产加载器保存正斜线选中路径；按现有资源规范化合同核同一来源。
		want := normalizedResource(`shore\stand\stand0.mdl`)
		if normalizedResource(slot.Requested) != want || normalizedResource(slot.Selected) != want || normalizedResource(slot.Source.Path) != want || slot.Source.Source != "map" {
			t.Fatalf("声明／选中／胜出来源未绑定同一夹具：%+v", slot.Source)
		}
		registered, ok := importer.models[modelIdentity{slot.Asset.Key, slot.Asset.SourceKey}]
		if !ok || registered.Definition != slot.Asset.Definition || registered.RuntimeSourceKey != slot.Asset.RuntimeSourceKey {
			t.Fatal("正式Ready未登记同一资产／来源／物理运行定义")
		}
		beforeKey, beforeAsset, beforeSource, beforeRuntime := prepared.Shore.Key, slot.Asset.Key, slot.Asset.SourceKey, slot.Asset.RuntimeSourceKey
		if !prepared.Shore.UsesGameStand() || beforeKey != prepared.Shore.Key || beforeAsset != slot.Asset.Key || beforeSource != slot.Asset.SourceKey || beforeRuntime != slot.Asset.RuntimeSourceKey {
			t.Fatal("只读模式查询改变资源身份")
		}
	})
	t.Run("explicit_legacy_requests_bind_mode", func(t *testing.T) {
		_, prepared := r33SceneStandResources(t, shoreRequestLegacy)
		slot := prepared.Shore.Families[0].Slots[0]
		if prepared.Shore.UsesGameStand() || prepared.Shore.mode != shoreRequestLegacy || slot.Format != mdx.ClassicTextMDL {
			t.Fatal("明确Legacy producer误授Game")
		}
		seqs := slot.Asset.Definition.Sequences()
		if len(seqs) != 2 || seqs[0].Name != "Stand Edge" || seqs[1].Start != 1000 {
			t.Fatal("Legacy定义元数据被选择域改写")
		}
	})
	t.Run("nil_zero_and_invalid_do_not_grant_game", func(t *testing.T) {
		var absent *PreparedShore
		if absent.UsesGameStand() || (&PreparedShore{}).UsesGameStand() || (&PreparedShore{mode: shoreRequestMode(255)}).UsesGameStand() {
			t.Fatal("非Game模式被当作Game授权")
		}
		importer, _ := r32ShoreImporter(r13ShoreFiles(r13ShoreRow()))
		prepared := r5WaterPrepared()
		before := bytes.Clone(prepared.GroundBytes)
		if err := importer.prepareWaterAndShoreWithMode(prepared, nil, shoreRequestInvalid); err == nil || prepared.Shore != nil || importer.modelBudget != nil || !bytes.Equal(before, prepared.GroundBytes) {
			t.Fatal("正式invalid未在fork前拒绝或改了状态：", err)
		}
	})
	t.Run("recovery_and_catalog_keep_mode_without_rekey", func(t *testing.T) {
		_, old := r33SceneStandResources(t, shoreRequestGame)
		_, fresh := r33SceneStandResources(t, shoreRequestGame)
		if !old.Shore.UsesGameStand() || !fresh.Shore.UsesGameStand() || !sameShoreResources(old.Shore, fresh.Shore) {
			t.Fatal("相同源模式查询使目录重新定键")
		}
		_, legacy := r33SceneStandResources(t, shoreRequestLegacy)
		if sameShoreResources(old.Shore, legacy.Shore) {
			t.Fatal("Game与Legacy目录混用")
		}
		// 复用正式Document的PrepareWithProfile→绑定→PrepareRecovery全链，原件不改。
		r32FormalShoreRecovery(t)
	})
}

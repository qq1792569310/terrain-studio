package sceneimport

import (
	"context"
	"errors"
	"maps"
	"reflect"
	"testing"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 两view只分逻辑节点及实际PRE2策略，不能改变物理正文、纹理或实际效果源。
func r37CheckFXViews(t *testing.T, a, b render.ModelAsset) {
	t.Helper()
	if a.Definition != nil || b.Definition != nil || a.Key != b.Key || a.PRE2 != b.PRE2 || a.Ribbon != b.Ribbon || a.RuntimeSourceKey != b.RuntimeSourceKey ||
		!reflect.DeepEqual(a.PRE2Textures, b.PRE2Textures) || !reflect.DeepEqual(a.RibbonTextures, b.RibbonTextures) {
		t.Fatal("节点view拆了纯FX物理正文或绑定")
	}
	if a.NodeDomain == b.NodeDomain {
		if a.SourceKey != b.SourceKey || a.VisibilityDomain != b.VisibilityDomain {
			t.Fatal("同节点域暖view改变逻辑源")
		}
		return
	}
	legacy, game := a, b
	if a.NodeDomain == mdx.ClassicNodeGameArithmetic {
		legacy, game = b, a
	}
	wantDomain := mdx.PRE2VisibilityLegacy
	if game.PRE2 != nil {
		wantDomain = mdx.PRE2VisibilityGame
	}
	if legacy.NodeDomain != mdx.ClassicNodeLegacy || game.NodeDomain != mdx.ClassicNodeGameArithmetic || legacy.VisibilityDomain != mdx.PRE2VisibilityLegacy || game.VisibilityDomain != wantDomain || game.SourceKey != r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(render.GameClassicNodeSourceKey(legacy.SourceKey), game.PRE2 != nil), game.Ribbon != nil), game.Ribbon != nil), game.Ribbon != nil) {
		t.Fatal("纯FX没有按实际PRE2 presence形成PV1(N(L))或原N(L)")
	}
}

// 第二逻辑目录只允许其header、source切片和实际新来源字符串入账。
// typed定义、纹理和原缓存仍共享；按真实cap／identity独立核增量，不能一概要求bank不增。
func r37CheckViewDirectoryCost(t *testing.T, i *importer, before ModelPreparationCost, billed map[any]uint64, directories map[modelIdentity]*modelColdDirectory) {
	t.Helper()
	bank := i.modelBank()
	allowed := map[any]uint64{}
	newDirectories := 0
	for id, directory := range bank.directories {
		if old, exists := directories[id]; exists {
			if old != directory {
				t.Fatal("暖view替换了已拥有的冷目录")
			}
			continue
		}
		newDirectories++
		allowed[directory] = uint64(unsafe.Sizeof(*directory))
		if data := unsafe.SliceData(directory.sources); data != nil {
			allowed[data] = uint64(cap(directory.sources)) * uint64(unsafe.Sizeof(ResourceSource{}))
		}
		for _, source := range directory.sources {
			for _, value := range []string{source.Path, source.Source, source.SHA256} {
				if len(value) != 0 {
					allowed[unsafe.StringData(value)] = uint64(len(value))
				}
			}
		}
	}
	if newDirectories > 1 || len(bank.directories) != len(directories)+newDirectories {
		t.Fatal("一个view生成多份逻辑目录")
	}
	var extra uint64
	for id, size := range allowed {
		if old, exists := billed[id]; exists {
			if old != size {
				t.Fatal("共享来源分配尺寸漂移")
			}
			continue
		}
		if bank.billed[id] != size {
			t.Fatal("真实逻辑目录分配漏账")
		}
		extra += size
	}
	for id, size := range bank.billed {
		if _, exists := billed[id]; !exists && allowed[id] != size {
			t.Fatal("节点view重复计费了物理正文")
		}
	}
	if bank.cost.EncodedBytes != before.EncodedBytes || bank.cost.WorkspaceBytes != before.WorkspaceBytes || bank.cost.RetainedBytes != before.RetainedBytes+extra {
		t.Fatal("纯FX view未按实际逻辑目录增量归账", bank.cost, before, extra)
	}
}

func TestR37SceneGameNodeDomainAndPhysicalIdentity(t *testing.T) {
	t.Run("formal_game_classic_fx_and_shore", func(t *testing.T) {
		files := r3ModelFiles()
		i, _ := r3Importer(files)
		game, err := i.model(&Profile{Path: `models\tree.mdx`})
		if err != nil || game.Definition == nil || game.NodeDomain != mdx.ClassicNodeGameArithmetic || game.Definition.Info().NodeDomain != game.NodeDomain || game.Definition.Info().ScalarDomain != mdx.ClassicScalarGame {
			t.Fatal("正式普通producer没有组合Game节点策略", err)
		}
		mixedImporter, _ := r3Importer(r16ResourceFiles(r16ResourceSource(true, true, 1)))
		mixed, err := mixedImporter.model(&Profile{Path: "ribbon.mdl"})
		if err != nil || mixed.Definition == nil || mixed.PRE2 == nil || mixed.Ribbon == nil || mixed.NodeDomain != mdx.ClassicNodeGameArithmetic || mixed.Definition.Info().NodeDomain != mixed.NodeDomain {
			t.Fatal("正式混合资源未持同一节点域", err)
		}
		_, shore := r33SceneStandResources(t, shoreRequestGame)
		_, legacy := r33SceneStandResources(t, shoreRequestLegacy)
		if shore.Shore.Families[0].Slots[0].Asset.NodeDomain != mdx.ClassicNodeGameArithmetic || legacy.Shore.Families[0].Slots[0].Asset.NodeDomain != mdx.ClassicNodeLegacy {
			t.Fatal("岸浪未按正式producer分节点域")
		}
	})
	t.Run("pure_fx_bidirectional_cache_views", func(t *testing.T) {
		for _, source := range [][]byte{[]byte(r13ResourceFX), r16ResourceSource(false, false, 1), r16ResourceSource(true, false, 1)} {
			for _, gameFirst := range []bool{false, true} {
				i, _ := r3Importer(r16ResourceFiles(source))
				first, err := r30Load(t, i, gameFirst, "ribbon.mdl")
				if err != nil {
					t.Fatal("正式纯FX首域", err)
				}
				cost, billed, directories := i.modelBank().cost, maps.Clone(i.modelBank().billed), maps.Clone(i.modelBank().directories)
				second, err := r30Load(t, i, !gameFirst, "ribbon.mdl")
				if err != nil {
					t.Fatal("正式纯FX第二域", err)
				}
				r37CheckFXViews(t, first, second)
				r37CheckViewDirectoryCost(t, i, cost, billed, directories)
				if len(i.modelCache) != 1 || len(i.modelBank().directories) != 2 {
					t.Fatal("物理单槽与两逻辑目录未分开")
				}
				for _, cached := range i.modelCache {
					if cached.NodeDomain != mdx.ClassicNodeLegacy || cached.Definition != nil {
						t.Fatal("Game view污染canonical纯FX槽")
					}
				}
				before := i.modelBank().cost
				warm, err := r30Load(t, i, true, "ribbon.mdl")
				if err != nil || warm.NodeDomain != mdx.ClassicNodeGameArithmetic || i.modelBank().cost != before {
					t.Fatal("同Game域暖命中重计目录", err)
				}
				r37CheckFXViews(t, first, warm)
				again, err := r30Load(t, i, true, "ribbon.mdl")
				if err != nil || again.NodeDomain != mdx.ClassicNodeGameArithmetic || again.SourceKey != warm.SourceKey || i.modelBank().cost != before || len(i.modelCache) != 1 || len(i.modelBank().directories) != 2 {
					t.Fatal("连续Game请求改变逻辑view／单槽／真实计费", err)
				}
				r37CheckFXViews(t, warm, again)
				for _, cached := range i.modelCache {
					if cached.NodeDomain != mdx.ClassicNodeLegacy || cached.VisibilityDomain != mdx.PRE2VisibilityLegacy || cached.Definition != nil || again.SourceKey != r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(render.GameClassicNodeSourceKey(cached.SourceKey), again.PRE2 != nil), again.Ribbon != nil), again.Ribbon != nil), again.Ribbon != nil) {
						t.Fatal("连续Game请求污染canonical槽或重复N包装")
					}
				}
			}
		}
	})
	t.Run("logical_domain_and_shared_physical_identity", func(t *testing.T) {
		i, _ := r3Importer(r16ResourceFiles(r16ResourceSource(true, true, 1)))
		game, err := i.model(&Profile{Path: "ribbon.mdl"})
		if err != nil {
			t.Fatal(err)
		}
		legacy, err := i.modelRequest(&Profile{Path: "ribbon.mdl"}, true)
		if err != nil || game.RuntimeSourceKey != legacy.RuntimeSourceKey || game.PRE2 != legacy.PRE2 && game.PRE2.Info().Key != legacy.PRE2.Info().Key || game.Ribbon.Info().Key != legacy.Ribbon.Info().Key || game.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey || game.Definition.Info().Key == legacy.Definition.Info().Key || game.SourceKey != r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(render.GameClassicNodeSourceKey(render.GameClassicScalarSourceKey(render.GameClassicMaterialSourceKey(legacy.SourceKey))), true), game.Ribbon != nil), game.Ribbon != nil), game.Ribbon != nil) {
			t.Fatal("新完整策略拆物理身份或未形成严格N(S(M(L)))", err)
		}
		fxImporter, _ := r3Importer(r16ResourceFiles(r16ResourceSource(true, false, 1)))
		a, e := r30Load(t, fxImporter, false, "ribbon.mdl")
		if e != nil {
			t.Fatal(e)
		}
		b, e := r30Load(t, fxImporter, true, "ribbon.mdl")
		if e != nil {
			t.Fatal(e)
		}
		fxImporter.registerModel(a)
		fxImporter.registerModel(b)
		if a.Key != b.Key || len(fxImporter.models) != 2 || fxImporter.models[modelIdentity{a.Key, a.SourceKey}].NodeDomain != mdx.ClassicNodeLegacy || fxImporter.models[modelIdentity{b.Key, b.SourceKey}].NodeDomain != mdx.ClassicNodeGameArithmetic {
			t.Fatal("同Asset两source被末次域覆盖")
		}
	})
	t.Run("fresh_recovery_budget_and_rejected_source", func(t *testing.T) {
		prepared, document := r30Prepared(t)
		fresh, err := PrepareRecovery(context.Background(), document, prepared)
		if err != nil || !SameResources(prepared, fresh) {
			t.Fatal("正式同Doc fresh资源改变节点域", err)
		}
		bad := *fresh
		bad.Scene = fresh.Scene
		bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
		bad.Scene.Models[0].NodeDomain = mdx.ClassicNodeLegacy
		if err = retainModelSourceOrder(prepared, &bad); err == nil {
			t.Fatal("warm目录未拒绝节点域漂移")
		}
		_, shore := r33SceneStandResources(t, shoreRequestGame)
		_, other := r33SceneStandResources(t, shoreRequestGame)
		other.Shore.Families[0].Slots[0].Asset.NodeDomain = mdx.ClassicNodeLegacy
		if sameShoreResources(shore.Shore, other.Shore) {
			t.Fatal("shore显式域漂移被同key掩盖")
		}
		i, _ := r3Importer(r3ModelFiles())
		bank := i.modelBank()
		before := bank.cost
		bank.limit = 1
		_, err = i.model(&Profile{Path: `models\tree.mdx`})
		var budget *ModelPreparationBudgetError
		if !errors.As(err, &budget) || len(i.modelCache) != 0 || bank.cost != before || len(bank.billed) != 0 {
			t.Fatal("Game节点源预算拒绝未保旧目录／成本", err)
		}
	})
}

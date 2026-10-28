package sceneimport

import (
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r34ImportScalarInput(t *testing.T, definition *mdx.ClassicDefinition, input mdx.ClassicSampleInput) mdx.ClassicSampleInput {
	t.Helper()
	if definition.Info().ScalarDomain != mdx.ClassicScalarGame {
		return input
	}
	state, err := definition.NewScalarState()
	if err != nil {
		t.Fatal(err)
	}
	_, input.Scalar, err = definition.PrepareScalar(state, mdx.ClassicScalarPrepareInput{Time: input.Time, Opacity: input.Opacity, Publication: input.Publication})
	if err != nil {
		t.Fatal("真实Game Scalar输入准备：", err)
	}
	return input
}

func TestR34SceneImportScalarStrategyAndIdentity(t *testing.T) {
	t.Run("formal_game_plain_mixed_and_shore_policy", func(t *testing.T) {
		files := r3ModelFiles()
		files[`models\tree0.mdx`] = r31AppearanceSource(t)
		i, _ := r3Importer(files)
		plain, err := i.model(&Profile{Path: `models\tree.mdx`})
		if err != nil || plain.Definition == nil || plain.Definition.Info().ScalarDomain != mdx.ClassicScalarGame {
			t.Fatal("普通正式producer未选择Game scalar", err)
		}
		r31CheckImportedAppearance(t, plain, mdx.ClassicMaterialGameD3D9, 4)
		mixedImporter, _ := r3Importer(r16ResourceFiles(r16ResourceSource(true, true, 1)))
		mixed, err := mixedImporter.model(&Profile{Path: "ribbon.mdl"})
		if err != nil || mixed.Definition == nil || mixed.PRE2 == nil || mixed.Ribbon == nil || mixed.Definition.Info().ScalarDomain != mdx.ClassicScalarGame || len(mixed.Unsupported) != 0 {
			t.Fatal("正式混合producer未形成完整Game scalar资源", err)
		}
		_, shore := r33SceneStandResources(t, shoreRequestGame)
		if shore.Shore.Families[0].Slots[0].Asset.Definition.Info().ScalarDomain != mdx.ClassicScalarGame {
			t.Fatal("Ready岸浪没有显式新域")
		}
	})
	t.Run("legacy_keys_and_qualified_source_aliases", func(t *testing.T) {
		files := r3ModelFiles()
		files[`models\tree0.mdx`] = r31AppearanceSource(t)
		for _, gameFirst := range []bool{false, true} {
			i, _ := r3Importer(files)
			load := func(game bool) render.ModelAsset {
				profile := Profile{Path: `models\tree.mdx`}
				var asset render.ModelAsset
				var err error
				if game {
					asset, err = i.model(&profile)
				} else {
					asset, err = i.modelRequest(&profile, false)
				}
				if err != nil {
					t.Fatal(err)
				}
				return asset
			}
			first, second := load(gameFirst), load(!gameFirst)
			game, legacy := first, second
			if !gameFirst {
				game, legacy = second, first
			}
			old, err := mdx.CompileClassic(files[`models\tree0.mdx`], mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
			if err != nil || legacy.Definition.Info().Key != old.Info().Key || legacy.Definition.Info().ScalarDomain != mdx.ClassicScalarLegacy || game.Definition.Info().SharedKey != old.Info().SharedKey || game.SourceKey != render.GameClassicNodeSourceKey(render.GameClassicScalarSourceKey(render.GameClassicMaterialSourceKey(legacy.SourceKey))) || game.Key == legacy.Key || game.RuntimeSourceKey != legacy.RuntimeSourceKey {
				t.Fatal("Legacy键或有向严格source策略被改写", err)
			}
			if len(i.modelCache) != 2 {
				t.Fatal("新域与Legacy冷缓存未分离")
			}
		}
	})
	t.Run("runtime_shared_identity_and_no_duplicate_fx", func(t *testing.T) {
		i, _ := r3Importer(r16ResourceFiles(r16ResourceSource(true, true, 1)))
		game, err := i.model(&Profile{Path: "ribbon.mdl"})
		if err != nil {
			t.Fatal(err)
		}
		legacy, err := i.modelRequest(&Profile{Path: "ribbon.mdl"}, true)
		if err != nil || game.RuntimeSourceKey != legacy.RuntimeSourceKey || game.PRE2.Info().Key != legacy.PRE2.Info().Key || game.Ribbon.Info().Key != legacy.Ribbon.Info().Key || game.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey || game.Definition.Info().Key == legacy.Definition.Info().Key {
			t.Fatal("GEOS新策略拆了实际FX共同源", err)
		}
		_, explicitLegacy := r33SceneStandResources(t, shoreRequestLegacy)
		if explicitLegacy.Shore.Families[0].Slots[0].Asset.Definition.Info().ScalarDomain != mdx.ClassicScalarLegacy {
			t.Fatal("明确Legacy岸浪被材质名或后缀授新域")
		}
	})
	t.Run("recovery_budget_and_owned_scalar_metadata", func(t *testing.T) {
		r32FormalShoreRecovery(t)
		_, before := r33SceneStandResources(t, shoreRequestGame)
		_, after := r33SceneStandResources(t, shoreRequestGame)
		if !sameShoreResources(before.Shore, after.Shore) {
			t.Fatal("同源fresh完整键恢复改变岸浪目录")
		}
		definition := before.Shore.Families[0].Slots[0].Asset.Definition
		quote, err := definition.QuoteScalar()
		if err != nil {
			t.Fatal(err)
		}
		input := r34ImportScalarInput(t, definition, mdx.ClassicSampleInput{Time: mdx.ClassicTime{Sequence: 0}, Opacity: 255})
		var owned uint64
		seen := map[any]bool{}
		err = mdx.VisitClassicScalarAllocations([]mdx.ClassicScalarBudgetRoot{{Result: input.Scalar}, {Result: input.Scalar}}, func(identity any, bytes uint64) error {
			if !seen[identity] {
				seen[identity] = true
				owned += bytes
			}
			return nil
		})
		if err != nil || owned != quote.StateBytes+quote.ResultBytes || quote.WorkspacePeakUpper != 2048 {
			t.Fatal("Scalar共享正文或报价根不符", owned, quote, err)
		}
	})
}

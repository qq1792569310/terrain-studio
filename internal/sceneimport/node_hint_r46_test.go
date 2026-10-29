package sceneimport

import (
	"maps"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r46SceneNodeAlias(t *testing.T, asset render.ModelAsset) {
	t.Helper()
	if asset.NodeDomain != mdx.ClassicNodeGameArithmetic || asset.NodePose == nil || asset.NodePose != modelNodePoseDefinition(asset) {
		t.Fatal("R46正式Game资源缺现定义提供的只读节点别名")
	}
	key := asset.NodePose.Info().Key
	if asset.Definition != nil && asset.Definition.NodePoseDefinition().Info().Key != key || asset.PRE2 != nil && asset.PRE2.NodePoseDefinition().Info().Key != key || asset.Ribbon != nil && asset.Ribbon.NodePoseDefinition().Info().Key != key {
		t.Fatal("R46同源三消费者没有共同节点计划身份")
	}
}

func TestR46SceneNodePoseAliasAndViewIdentity(t *testing.T) {
	t.Run("game_definitions_and_restore_alias", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			body := r38SceneBinary(t, mixed)
			i, _ := r3Importer(resourceMap{"node.mdx": body, "a.blp": fixtureMips(), "b.blp": fixtureMips()})
			game, err := i.model(&Profile{Path: "node.mdx"})
			if err != nil {
				t.Fatal(err)
			}
			r46SceneNodeAlias(t, game)
			legacy, err := i.modelRequest(&Profile{Path: "node.mdx"}, true)
			if err != nil || legacy.NodePose != nil || game.RuntimeSourceKey != legacy.RuntimeSourceKey {
				t.Fatal("R46节点view改变物理来源或污染Legacy", err)
			}
			base := render.GameClassicScalarSourceKey(render.GameClassicMaterialSourceKey(legacy.SourceKey))
			v5 := render.LogicalSourceKey(r38SceneProtocol("game-model-node-arithmetic-source-v5", base))
			v4 := render.LogicalSourceKey(r38SceneProtocol("game-model-node-arithmetic-source-v4", base))
			v3 := render.LogicalSourceKey(r38SceneProtocol("game-model-node-arithmetic-source-v3", base))
			v2 := render.LogicalSourceKey(r38SceneProtocol("game-model-node-arithmetic-source-v2", base))
			wrap := func(key render.LogicalSourceKey) render.LogicalSourceKey {
				return r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(key, mixed), mixed), mixed), mixed)
			}
			if game.SourceKey != wrap(v5) || game.SourceKey == wrap(v4) || game.SourceKey == wrap(v3) || game.SourceKey == wrap(v2) {
				t.Fatal("正式节点逻辑源未独立升级v5或混用了旧v4／v3／v2")
			}
			old := &Prepared{Scene: render.InitialScene{Models: []render.ModelAsset{game}}}
			fresh := &Prepared{Scene: render.InitialScene{Models: []render.ModelAsset{game}}}
			if err = retainModelSourceOrder(old, fresh); err != nil {
				t.Fatal("R46同完整计划暖目录被拒", err)
			}
			fresh.Scene.Models[0].NodePose = nil
			if err = retainModelSourceOrder(old, fresh); err == nil {
				t.Fatal("R46恢复目录漏共同节点计划仍被接纳")
			}
		}
	})
	t.Run("pure_fx_views_share_physical_plan", func(t *testing.T) {
		for _, gameFirst := range []bool{false, true} {
			i, _ := r3Importer(r16ResourceFiles([]byte(r13ResourceFX)))
			first, err := r30Load(t, i, gameFirst, "ribbon.mdl")
			if err != nil {
				t.Fatal(err)
			}
			cost, billed, directories := i.modelBank().cost, maps.Clone(i.modelBank().billed), maps.Clone(i.modelBank().directories)
			second, err := r30Load(t, i, !gameFirst, "ribbon.mdl")
			if err != nil {
				t.Fatal(err)
			}
			r37CheckFXViews(t, first, second)
			r37CheckViewDirectoryCost(t, i, cost, billed, directories)
			game, legacy := first, second
			if !gameFirst {
				game, legacy = second, first
			}
			r46SceneNodeAlias(t, game)
			if legacy.NodePose != nil || len(i.modelCache) != 1 || game.PRE2 != legacy.PRE2 || game.Ribbon != legacy.Ribbon {
				t.Fatal("R46节点别名新增第四编译或拆纯FX原型")
			}
		}
	})
}

package sceneimport

import (
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 复用原完整混合源，只接真实HELP64祖先；子BONE和效果节点均保无KGRT。
func r49SceneLockZBinary(t *testing.T, geometry bool) []byte {
	t.Helper()
	source := string(r16ResourceSource(true, true, 1))
	for _, edit := range [][2]string{
		{"ObjectId 0,", "ObjectId 0, Parent 3,"},
		{"ObjectId 1,", "ObjectId 1, Parent 3,"},
		{"ObjectId 2,", "ObjectId 2, Parent 3,"},
		{"ObjectId 3,", "ObjectId 3, Parent 4,"},
		{"PivotPoints 4 { {0,0,0},{0,0,0},{0,0,0},{3,5,7}, }", "PivotPoints 5 { {0,0,0},{0,0,0},{0,0,0},{3,5,7},{0,0,0}, }"},
	} {
		if strings.Count(source, edit[0]) != 1 {
			t.Fatal("R49原混合源的具名接点不唯一", edit[0])
		}
		source = strings.Replace(source, edit[0], edit[1], 1)
	}
	source += `Helper "r49-lockz" { ObjectId 4, BillboardedLockZ, }`
	if !geometry {
		start, end := strings.Index(source, "Geoset {"), strings.Index(source, "PivotPoints")
		if start < 0 || end <= start {
			t.Fatal("R49纯效果view缺原GEOS区间")
		}
		source = source[:start] + source[end:]
	}
	body := r30Binary(t, []byte(source), 800)
	parsed, err := mdx.ParseSource(body)
	if err != nil || len(parsed.Nodes) != 5 || len(parsed.ParticleEmitters2) != 2 || len(parsed.RibbonEmitters) != 1 {
		t.Fatal("R49真实编码未保完整节点与效果源", err)
	}
	var helper, bone *mdx.Node
	for n := range parsed.Nodes {
		node := &parsed.Nodes[n]
		if node.Name == "r49-lockz" {
			helper = node
		}
		if node.Kind == "BONE" {
			bone = node
		}
		if node.Rotation != nil {
			t.Fatal("R49资源夹具不能用identity键掩盖无KGRT路径")
		}
	}
	if helper == nil || helper.Kind != "HELP" || helper.Flags != 0x40 || bone == nil || bone.ParentID != int32(helper.ObjectID) {
		t.Fatal("R49未形成真实HELP64到无轨BONE的父图")
	}
	for _, node := range parsed.Nodes {
		if (node.Kind == "PRE2" || node.Kind == "RIBB") && node.ParentID != int32(bone.ObjectID) {
			t.Fatal("R49实际效果没有共享无轨BONE祖先", node.Name)
		}
	}
	return body
}

func TestR49SceneGameLockZViews(t *testing.T) {
	t.Run("ordinary_and_shore_game_views", func(t *testing.T) {
		body := r49SceneLockZBinary(t, true)
		files := resourceMap{"lockz.mdx": body, "a.blp": fixtureMips(), "b.blp": fixtureMips()}
		i, _ := r3Importer(files)
		game, err := i.model(&Profile{Path: "lockz.mdx"})
		if err != nil {
			t.Fatal("R49正式普通Game源被拒", err)
		}
		r46SceneNodeAlias(t, game)
		if game.Definition == nil || game.PRE2 == nil || game.Ribbon == nil || len(game.Unsupported) != 0 || !game.Definition.Info().CameraDependent || !game.PRE2.Info().CameraDependent || !game.Ribbon.Info().CameraDependent {
			t.Fatal("R49实际相机祖先未准入全部三消费者")
		}
		legacy, err := i.modelRequest(&Profile{Path: "lockz.mdx"}, true)
		if err != nil || legacy.NodeDomain != mdx.ClassicNodeLegacy || legacy.NodePose != nil || legacy.RuntimeSourceKey != game.RuntimeSourceKey || legacy.SourceKey == game.SourceKey || legacy.Definition.Info().SharedKey != game.Definition.Info().SharedKey || legacy.PRE2.Info().Key != game.PRE2.Info().Key || legacy.Ribbon.Info().Key != game.Ribbon.Info().Key {
			t.Fatal("R49Game策略改变同源物理身份或污染Legacy", err)
		}
		base := render.GameClassicScalarSourceKey(render.GameClassicMaterialSourceKey(legacy.SourceKey))
		sourceFor := func(tag string) render.LogicalSourceKey {
			node := render.LogicalSourceKey(r38SceneProtocol(tag, base))
			return r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(node, true), true), true), true)
		}
		if game.SourceKey != sourceFor("game-model-node-arithmetic-source-v7") || game.SourceKey == sourceFor("game-model-node-arithmetic-source-v6") || game.SourceKey == sourceFor("game-model-node-arithmetic-source-v5") || game.SourceKey == sourceFor("game-model-node-arithmetic-source-v4") || game.SourceKey == sourceFor("game-model-node-arithmetic-source-v3") {
			t.Fatal("R49正式Game源没有使用独立v7策略或误收旧v6／v5")
		}
		warm, err := i.model(&Profile{Path: "lockz.mdx"})
		if err != nil || warm.Definition != game.Definition || warm.NodePose != game.NodePose || warm.SourceKey != game.SourceKey {
			t.Fatal("R49同域暖请求重建共同节点定义", err)
		}
		previous := &Prepared{Scene: render.InitialScene{Models: []render.ModelAsset{game}}}
		fresh := &Prepared{Scene: render.InitialScene{Models: []render.ModelAsset{warm}}}
		if err = retainModelSourceOrder(previous, fresh); err != nil || fresh.Scene.Models[0].NodePose != game.NodePose {
			t.Fatal("R49同Doc资源目录恢复丢共同节点别名", err)
		}
		shoreImporter, _ := r32ShoreImporter(resourceMap{"lockz0.mdl": body, "a.blp": fixtureMips(), "b.blp": fixtureMips()})
		shore, evidence, err := shoreImporter.modelGameShore(&Profile{Path: "lockz0.mdl"})
		if err != nil || evidence.Format != mdx.ClassicBinaryMDX || evidence.Selected != "lockz0.mdl" {
			t.Fatal("R49正式Game岸浪请求没有消费真实二进制源", err)
		}
		r46SceneNodeAlias(t, shore)
		if shore.NodePose.Info().Key != game.NodePose.Info().Key || !shore.Definition.Info().CameraDependent || !shore.PRE2.Info().CameraDependent || !shore.Ribbon.Info().CameraDependent {
			t.Fatal("R49普通与岸浪同源节点计划或实际相机依赖不符")
		}
	})
	t.Run("pure_fx_physical_sharing", func(t *testing.T) {
		body := r49SceneLockZBinary(t, false)
		for _, gameFirst := range []bool{false, true} {
			i, _ := r3Importer(resourceMap{"lockz.mdx": body, "a.blp": fixtureMips(), "b.blp": fixtureMips()})
			first, err := r30Load(t, i, gameFirst, "lockz.mdx")
			if err != nil {
				t.Fatal(err)
			}
			second, err := r30Load(t, i, !gameFirst, "lockz.mdx")
			if err != nil {
				t.Fatal(err)
			}
			r37CheckFXViews(t, first, second)
			game := first
			if !gameFirst {
				game = second
			}
			r46SceneNodeAlias(t, game)
			if len(i.modelCache) != 1 || !game.PRE2.Info().CameraDependent || !game.Ribbon.Info().CameraDependent {
				t.Fatal("R49纯FX相机祖先拆物理缓存或丢依赖")
			}
		}
	})
}

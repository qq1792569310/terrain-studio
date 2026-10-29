package sceneimport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"maps"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const r38SceneRotation = `Rotation 2 { Linear, 0:{0,0,1,1}, 1000:{0,0,1,1}, }`

// 真实编码保两条相同但非单位的键，不用编译器计算旋转预期。
func r38SceneBinary(t *testing.T, mixed bool) []byte {
	t.Helper()
	source := r33SceneStandSource
	marker := "ObjectId 0,"
	if mixed {
		source, marker = string(r16ResourceSource(true, true, 1)), "ObjectId 3,"
		source = strings.Replace(source, "Interval {0,1000}", "Interval {0,2000}", 1)
	} else {
		start, end := strings.Index(source, "Sequences 2"), strings.Index(source, "Textures 1")
		if start < 0 || end <= start {
			t.Fatal("原普通源缺完整动作目录")
		}
		source = source[:start] + `Sequences 1 { Anim "Stand" { Interval {0,2000}, } } ` + source[end:]
	}
	if strings.Count(source, marker) != 1 {
		t.Fatal("旋转源的目标节点不唯一")
	}
	source = strings.Replace(source, marker, marker+" "+r38SceneRotation, 1)
	binary := r30Binary(t, []byte(source), 800)
	parsed, err := mdx.ParseSource(binary)
	if err != nil || len(parsed.Nodes) == 0 || len(parsed.Sequences) != 1 || parsed.Sequences[0].End != 2000 {
		t.Fatal("旋转源正式SEQ前置", err)
	}
	node := parsed.Nodes[len(parsed.Nodes)-1]
	if node.Kind != "BONE" || node.Rotation == nil || node.Rotation.Interpolation != 1 || node.Rotation.GlobalSequence != -1 || len(node.Rotation.Keys) != 2 ||
		node.Rotation.Keys[0].Frame != 0 || node.Rotation.Keys[1].Frame != 1000 || node.Rotation.Keys[0].Value != ([4]float32{0, 0, 1, 1}) || node.Rotation.Keys[1].Value != node.Rotation.Keys[0].Value {
		t.Fatal("合法非unit双键被改写或未到真实Bone")
	}
	return binary
}

// 此处只计算产品身份协议，不对文件计算hash。
func r38SceneProtocol(tag string, base [32]byte) [32]byte {
	h := sha256.New()
	h.Write([]byte(tag))
	h.Write([]byte{0, 1})
	h.Write(base[:])
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func TestR38SceneGameNodeRotationIdentity(t *testing.T) {
	t.Run("formal_sources_and_v3_cache_views", func(t *testing.T) {
		for _, mixed := range []bool{false, true} {
			body := r38SceneBinary(t, mixed)
			i, _ := r3Importer(resourceMap{"rotation.mdx": body, "a.blp": fixtureMips(), "b.blp": fixtureMips()})
			game, err := i.model(&Profile{Path: "rotation.mdx"})
			if err != nil || game.Definition == nil || game.NodeDomain != mdx.ClassicNodeGameArithmetic || mixed && (game.PRE2 == nil || game.Ribbon == nil) {
				t.Fatal("正式Game旋转资源没有完整消费者", err)
			}
			legacy, err := i.modelRequest(&Profile{Path: "rotation.mdx"}, true)
			if err != nil || legacy.Definition == nil || legacy.NodeDomain != mdx.ClassicNodeLegacy || game.RuntimeSourceKey != legacy.RuntimeSourceKey || game.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey {
				t.Fatal("同源节点策略拆了物理身份", err)
			}
			base := render.GameClassicScalarSourceKey(render.GameClassicMaterialSourceKey(legacy.SourceKey))
			if game.SourceKey != r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(render.LogicalSourceKey(r38SceneProtocol("game-model-node-arithmetic-source-v6", base)), mixed), game.Ribbon != nil), game.Ribbon != nil), game.Ribbon != nil) || game.SourceKey == r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(render.LogicalSourceKey(r38SceneProtocol("game-model-node-arithmetic-source-v1", base)), mixed), game.Ribbon != nil), game.Ribbon != nil), game.Ribbon != nil) {
				t.Fatal("正式producer未形成v6逻辑源")
			}
			for key, cached := range i.modelCache {
				if cached.NodeDomain == mdx.ClassicNodeGameArithmetic && !strings.HasSuffix(key, "|scalar=game|node=game-arithmetic-v6") {
					t.Fatal("Game完整定义仍使用旧cache语义", key)
				}
			}
			warm, err := i.model(&Profile{Path: "rotation.mdx"})
			if err != nil || warm.Definition != game.Definition || warm.SourceKey != game.SourceKey {
				t.Fatal("同域cache未保真实定义／来源", err)
			}
		}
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
			for range 2 {
				game, err := r30Load(t, i, true, "ribbon.mdl")
				if err != nil || len(i.modelCache) != 1 {
					t.Fatal("重复Game请求拆了纯FX物理槽", err)
				}
				for _, canonical := range i.modelCache {
					if canonical.NodeDomain != mdx.ClassicNodeLegacy || canonical.VisibilityDomain != mdx.PRE2VisibilityLegacy || canonical.Definition != nil || game.SourceKey != r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(r42SceneRibbonSource(r41SceneVisibilitySource(render.LogicalSourceKey(r38SceneProtocol("game-model-node-arithmetic-source-v6", canonical.SourceKey)), true), game.Ribbon != nil), game.Ribbon != nil), game.Ribbon != nil) || game.Key != canonical.Key || game.PRE2 != canonical.PRE2 {
						t.Fatal("v6 view污染物理槽、重复N或改变PRE2正文")
					}
				}
			}
		}
		row := r13ShoreRow()
		row["shoredir"], row["shoresfile"], row["shoresvar"] = "shore", "rotation", "1"
		files := r13ShoreFiles(row)
		files[`shore\rotation\rotation0.mdl`], files["a.blp"] = r38SceneBinary(t, false), fixtureMips()
		i, _ := r32ShoreImporter(files)
		shore := r5WaterPrepared()
		if err := i.prepareWaterAndShore(shore, nil); err != nil || shore.Shore == nil || !shore.Shore.Complete() || !shore.Shore.UsesGameStand() || shore.Shore.Families[0].Slots[0].Asset.NodeDomain != mdx.ClassicNodeGameArithmetic {
			t.Fatal("正式Game岸浪未承接旋转策略", err)
		}
	})
	t.Run("old_semantic_keys_and_fresh_recovery", func(t *testing.T) {
		body := r38SceneBinary(t, false)
		options := mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}
		base, err := mdx.CompileClassicGameScalar(body, options)
		if err != nil {
			t.Fatal(err)
		}
		game, err := mdx.CompileClassicGameNodeArithmetic(body, options)
		if err != nil || game.Info().Key != mdx.ClassicDefinitionKey(r38SceneProtocol("classic-game-node-arithmetic-definition-v2", base.Info().Key)) || game.Info().Key == mdx.ClassicDefinitionKey(r38SceneProtocol("classic-game-node-arithmetic-definition-v1", base.Info().Key)) {
			t.Fatal("正式v2定义仍与旧旋转语义同名", err)
		}
		prepared, document := r30Prepared(t)
		fresh, err := PrepareRecovery(context.Background(), document, prepared)
		if err != nil || !SameResources(prepared, fresh) {
			t.Fatal("正式同Doc fresh资源未按当前完整目录恢复", err)
		}
		before := bytes.Clone(prepared.Scene.Models[0].SourceKey[:])
		bad := *fresh
		bad.Scene = fresh.Scene
		bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
		// 同raw的v1／v2身份已独立核；这里仅构造来源漂移负例，不伪造旧opaque定义。
		bad.Scene.Models[0].SourceKey = render.LogicalSourceKey(r38SceneProtocol("game-model-node-arithmetic-source-v1", bad.Scene.Models[0].SourceKey))
		if err = retainModelSourceOrder(prepared, &bad); err == nil || !bytes.Equal(before, prepared.Scene.Models[0].SourceKey[:]) {
			t.Fatal("同Node1来源漂移被恢复或改变旧根")
		}
	})
}

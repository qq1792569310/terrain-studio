package sceneimport

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r43SceneConsumer struct {
	ID, SourceBase64                string
	Bytes                           int
	Format                          int
	HasGeometry, HasPRE2, HasRibbon bool
	TexturePaths                    []string
	Time                            struct {
		Sequence, FrameMS int32
		GlobalElapsedMS   uint32
	}
}

// 只读A事前冻结的合法源，不以产品编译结果反求输入或数学期望。
func r43SceneSource(t *testing.T, id string) ([]byte, r43SceneConsumer) {
	t.Helper()
	filename := filepath.Join("..", "..", "tmp", "r43-game-ribb-scalars-20261029", "a", "cpu-expected-r1.json")
	before, err := os.Stat(filename)
	if err != nil || before.Size() != 1988988 || before.ModTime().UnixNano() != 1793267677970532100 {
		t.Fatal("R43独立CPU源事前metadata不同", err)
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	var gold struct {
		SchemaVersion int
		Policy        string
		ConsumerCases []r43SceneConsumer
	}
	if err = json.Unmarshal(raw, &gold); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(filename)
	if err != nil || after.Size() != before.Size() || after.ModTime() != before.ModTime() || gold.SchemaVersion != 1 || gold.Policy != "r43-game-ribb-scalars-independent-r0" || len(gold.ConsumerCases) != 16 {
		t.Fatal("R43独立CPU源漂移或schema不同", err)
	}
	var body []byte
	var entry r43SceneConsumer
	found := 0
	for _, item := range gold.ConsumerCases {
		if item.ID != id {
			continue
		}
		body, err = base64.StdEncoding.Strict().DecodeString(item.SourceBase64)
		if err != nil || len(body) != item.Bytes || item.Format != 1 || !item.HasRibbon || item.Time.Sequence != 0 || item.Time.FrameMS != 1 || len(item.TexturePaths) != 1 {
			t.Fatal("R43正式RIBB源资格不同", id, err)
		}
		entry, found = item, found+1
	}
	if found != 1 || !bytes.HasPrefix(body, []byte("MDLX")) {
		t.Fatal("R43正式RIBB源不唯一或非MDX", id)
	}
	return body, entry
}

func r43SceneRibbonScalarSource(base render.LogicalSourceKey, hasRibbon bool) render.LogicalSourceKey {
	if !hasRibbon {
		return base
	}
	return render.LogicalSourceKey(r38SceneProtocol("game-ribb-scalars-source-v2", base))
}

func r43SceneFiles(t *testing.T, body []byte, source r43SceneConsumer) resourceMap {
	t.Helper()
	files := resourceMap{"ribbscalars.mdx": bytes.Clone(body), "ribbscalars.mdl": bytes.Clone(body)}
	for _, name := range source.TexturePaths {
		name = strings.ReplaceAll(name, "\\", "/")
		if name == "" {
			t.Fatal("R43源缺实际纹理路径")
		}
		name = strings.ToLower(strings.ReplaceAll(strings.TrimSuffix(name, path.Ext(name))+".tga", "/", "\\"))
		files[name] = r5WaterTGA(1, 1, []byte{255, 255, 255, 255})
	}
	return files
}

func TestR43SceneGameRIBBScalarViews(t *testing.T) {
	t.Run("formal_views_canonical_cache_and_physical_sharing", func(t *testing.T) {
		for _, id := range []string{"plain_hermite", "plain_single", "plain_default", "mixed_hermite", "mixed_single", "mixed_default", "geos_hermite", "geos_single", "geos_default", "geos_mixed_hermite", "geos_mixed_single", "geos_mixed_default"} {
			body, spec := r43SceneSource(t, id)
			for _, gameFirst := range []bool{false, true} {
				i, _ := r3Importer(r43SceneFiles(t, body, spec))
				first, err := r30Load(t, i, gameFirst, "ribbscalars.mdx")
				if err != nil {
					t.Fatal("R43正式首域", id, gameFirst, err)
				}
				second, err := r30Load(t, i, !gameFirst, "ribbscalars.mdx")
				if err != nil {
					t.Fatal("R43正式次域", id, gameFirst, err)
				}
				legacy, game := first, second
				if gameFirst {
					legacy, game = second, first
				}
				wantPRE2 := mdx.PRE2VisibilityLegacy
				if spec.HasPRE2 {
					wantPRE2 = mdx.PRE2VisibilityGame
				}
				if legacy.Ribbon == nil || game.Ribbon == nil || legacy.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy || game.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || legacy.RibbonScalarDomain != mdx.RIBBScalarLegacy || game.RibbonScalarDomain != mdx.RIBBScalarGame || game.VisibilityDomain != wantPRE2 || game.NodeDomain != mdx.ClassicNodeGameArithmetic || (game.Definition != nil) != spec.HasGeometry || (game.PRE2 != nil) != spec.HasPRE2 || game.RuntimeSourceKey != legacy.RuntimeSourceKey || game.Ribbon.Info() != legacy.Ribbon.Info() {
					t.Fatal("R43正式域或同raw物理定义不同", id)
				}
				base := legacy.SourceKey
				if spec.HasGeometry {
					if game.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey || game.Key == legacy.Key {
						t.Fatal("R43 GEOS完整身份或Shared门不同", id)
					}
					base = render.LogicalSourceKey(r38SceneProtocol("game-geos-material-source-v3", base))
					base = render.LogicalSourceKey(r38SceneProtocol("game-geos-scalar-source-v1", base))
				} else if game.Key != legacy.Key || game.Ribbon != legacy.Ribbon || game.PRE2 != legacy.PRE2 {
					t.Fatal("R43 pureFX拆了canonical物理槽", id)
				}
				base = render.LogicalSourceKey(r38SceneProtocol("game-model-node-arithmetic-source-v3", base))
				base = r41SceneVisibilitySource(base, spec.HasPRE2)
				base = r42SceneRibbonSource(base, true)
				if game.SourceKey != r44SceneRibbonTextureSlotSource(r43SceneRibbonScalarSource(base, true), true) || game.SourceKey == base {
					t.Fatal("RS1没有在完整RV1/PV1外仅包一次", id)
				}
				if !spec.HasGeometry {
					canonicalCount := 0
					for _, cached := range i.modelCache {
						if cached.Definition != nil || cached.Key != legacy.Key {
							continue
						}
						canonicalCount++
						if cached.NodeDomain != mdx.ClassicNodeLegacy || cached.VisibilityDomain != mdx.PRE2VisibilityLegacy || cached.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy || cached.RibbonScalarDomain != mdx.RIBBScalarLegacy || cached.SourceKey != legacy.SourceKey {
							t.Fatal("Game scalar view污染pureFX canonical0", id, gameFirst)
						}
					}
					if canonicalCount != 1 {
						t.Fatal("pureFX没有恰好一个canonical物理槽", id, gameFirst, canonicalCount)
					}
				}
				cost := i.modelBank().cost
				again, err := r30Load(t, i, true, "ribbscalars.mdx")
				if err != nil || again.SourceKey != game.SourceKey || again.RibbonVisibilityDomain != game.RibbonVisibilityDomain || again.RibbonScalarDomain != game.RibbonScalarDomain || again.Ribbon != game.Ribbon || i.modelBank().cost != cost {
					t.Fatal("R43暖缓存重复包装或重计正文", id, err)
				}
				shore, _, err := i.modelGameShore(&Profile{Path: "ribbscalars.mdl", Life: 255})
				if err != nil || shore.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || shore.RibbonScalarDomain != mdx.RIBBScalarGame || shore.Ribbon == nil || shore.Ribbon.Info() != game.Ribbon.Info() {
					t.Fatal("R43正式岸浪producer漏策略", id, err)
				}
			}
		}
		body, oldSpec := r41SceneSource(t, "plain_hermite")
		i, _ := r3Importer(r41SceneFiles(t, body))
		neighbor, err := r30Load(t, i, true, "visibility.mdx")
		if err != nil || oldSpec.HasRibbon || neighbor.Ribbon != nil || neighbor.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy || neighbor.RibbonScalarDomain != mdx.RIBBScalarLegacy {
			t.Fatal("无RIBB邻居被套新域", err)
		}
	})
	t.Run("warm_recovery_and_source_binding", func(t *testing.T) {
		body, _ := r43SceneSource(t, "geos_mixed_hermite")
		prepared, document := r41ScenePrepared(t, body)
		state := document.State()
		fresh, err := PrepareRecovery(context.Background(), document, prepared)
		if err != nil || document.State() != state || len(fresh.Scene.Models) != len(prepared.Scene.Models) {
			t.Fatal("R43完整Native/Pathing/Terrain/Special暖恢复失败", err)
		}
		for n, old := range prepared.Scene.Models {
			got := fresh.Scene.Models[n]
			if got.SourceKey != old.SourceKey || got.Key != old.Key || got.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || got.RibbonScalarDomain != mdx.RIBBScalarGame || got.VisibilityDomain != old.VisibilityDomain || got.RuntimeSourceKey != old.RuntimeSourceKey || got.Ribbon.Info() != old.Ribbon.Info() {
				t.Fatal("R43暖恢复丢执行域/完整来源", n)
			}
		}
		for _, sourceDrift := range []bool{false, true} {
			bad := *fresh
			bad.Scene = fresh.Scene
			bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
			if sourceDrift {
				bad.Scene.Models[0].SourceKey[0] ^= 0x80
			} else {
				bad.Scene.Models[0].RibbonScalarDomain = mdx.RIBBScalarLegacy
			}
			if err = retainModelSourceOrder(prepared, &bad); err == nil {
				t.Fatal("R43错source/域借物理相同被恢复", sourceDrift)
			}
		}
		cold, _ := r41ScenePrepared(t, body)
		if cold.Scene.DocID == prepared.Scene.DocID && cold.Scene.Models[0].SourceKey == prepared.Scene.Models[0].SourceKey {
			t.Fatal("新冷目录复用了旧Doc来源")
		}
		if document.State() != state {
			t.Fatal("R43恢复测试修改作者根")
		}
	})
}

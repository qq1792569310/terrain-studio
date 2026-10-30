package sceneimport

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

type r70SceneLightExpected struct {
	AmbientWords [3]string
	DiffuseWords [3]string
	Direction    [3]float32
}

type r70SceneDNCExpected struct {
	SchemaVersion             int
	Policy, Version           string
	TerrainFile, UnitFile     string
	TerrainSource, UnitSource string
	Hour, Scaled, Day         float32
	FrameMS, Elapsed          int64
	Terrain, Unit             r70SceneLightExpected
}

func r70SceneExpected(t *testing.T) r70SceneDNCExpected {
	t.Helper()
	body, err := os.ReadFile(os.Getenv("TERRAIN_V3_R70_EXPECTED_PATH"))
	if err != nil {
		t.Fatal("读取R70事前独立表：", err)
	}
	var expected r70SceneDNCExpected
	if err = json.Unmarshal(body, &expected); err != nil {
		t.Fatal(err)
	}
	if expected.SchemaVersion != 1 || expected.Policy != "r70-dnc-color-independent-r0" || expected.Version != "0.17.44" || expected.Hour != 12 || expected.Scaled != 2 || expected.Day != 24 || expected.FrameMS != 1000 || expected.Elapsed != 0 {
		t.Fatal("R70表身份或固定时基前置不符")
	}
	return expected
}

func r70SceneLighting(t *testing.T, got render.LightingState, want r70SceneLightExpected) {
	t.Helper()
	if len(got.Directional) != 1 || got.Directional[0].Direction != want.Direction {
		t.Fatal("DNC实际方向／灯数不符：", got)
	}
	for c := 0; c < 3; c++ {
		for _, pair := range []struct {
			got  float32
			word string
		}{{got.Ambient[c], want.AmbientWords[c]}, {got.Directional[0].Diffuse[c], want.DiffuseWords[c]}} {
			word, err := strconv.ParseUint(pair.word, 16, 32)
			if err != nil || math.Float32bits(pair.got) != uint32(word) {
				t.Fatalf("DNC颜色分量%d：got=%08x want=%s err=%v", c, math.Float32bits(pair.got), pair.word, err)
			}
		}
	}
}

func r70SceneOpen(t *testing.T, mapPath, gameDir string) (*editdoc.Document, *Prepared, *PolicyHolder) {
	t.Helper()
	rules, err := ReadOpenRules(context.Background(), mapPath, gameDir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	holder := &PolicyHolder{}
	doc, err := editdoc.Open(mapPath, editdoc.OpenOptions{WorkDir: t.TempDir(), BrushRules: &rules, Random: random, TerrainPolicy: holder.Terrain, PlacementPolicy: holder.Placement})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = doc.Close() })
	prepared, err := Prepare(context.Background(), doc, gameDir, nil)
	if err != nil {
		t.Fatal("R70真实公开Prepare：", err)
	}
	return doc, prepared, holder
}

func TestR70SceneImportDNCGameColor(t *testing.T) {
	expected := r70SceneExpected(t)
	fixture := func(t *testing.T) (string, string, []byte) {
		t.Helper()
		mapFiles, gameFiles := r8FullColdFiles()
		world := string(gameFiles[`ui\worldeditdata.txt`])
		world = strings.Replace(world, "[TerrainLights]\nL=dnc\n", "[TerrainLights]\nL="+strings.TrimSuffix(expected.TerrainFile, ".mdl")+"\n", 1)
		world = strings.Replace(world, "[UnitLights]\nL=dnc\n", "[UnitLights]\nL="+strings.TrimSuffix(expected.UnitFile, ".mdl")+"\n", 1)
		gameFiles[`ui\worldeditdata.txt`] = []byte(world)
		gameFiles[`ui\miscdata.txt`] = []byte(strings.Replace(string(gameFiles[`ui\miscdata.txt`]), "ScaledAnimTime=60\nDayHours=24\n", "ScaledAnimTime=2\nDayHours=24\n", 1))
		gameFiles[expected.TerrainFile] = []byte(expected.TerrainSource)
		gameFiles[expected.UnitFile] = []byte(expected.UnitSource)
		gameDir := t.TempDir()
		mapPath := filepath.Join(t.TempDir(), "r70.w3x")
		r8Archive(t, filepath.Join(gameDir, "war3.mpq"), gameFiles)
		r8Archive(t, mapPath, mapFiles)
		return mapPath, gameDir, bytes.Clone(mapFiles["war3map.w3i"])
	}
	check := func(t *testing.T, p *Prepared) {
		t.Helper()
		env := p.Scene.Environment
		if env.Revision != 1 || env.TimeOfDayHours != expected.Hour || !env.LightingEnabled {
			t.Fatal("正式冷Env初值不符：", env)
		}
		r70SceneLighting(t, env.Terrain, expected.Terrain)
		r70SceneLighting(t, env.Unit, expected.Unit)
		for _, source := range []struct{ name, body string }{{expected.TerrainFile, expected.TerrainSource}, {expected.UnitFile, expected.UnitSource}} {
			found := false
			for _, actual := range p.Sources {
				if actual.Path == source.name && actual.Source != "" && actual.Bytes == len(source.body) && actual.SHA256 != "" {
					found = true
				}
			}
			if !found {
				t.Fatal("真实DNC资源没有进入来源目录：", source.name)
			}
		}
	}
	t.Run("public_prepare_two_domains_and_source_identity", func(t *testing.T) {
		mapPath, gameDir, original := fixture(t)
		doc, prepared, _ := r70SceneOpen(t, mapPath, gameDir)
		check(t, prepared)
		body, err := doc.ReadOriginalMember("war3map.w3i")
		if err != nil || !bytes.Equal(body, original) {
			t.Fatal("DNC冷准备改变W3I原作者正文", err)
		}
	})
	t.Run("same_doc_recovery_and_cold_environment", func(t *testing.T) {
		mapPath, gameDir, original := fixture(t)
		doc, prepared, holder := r70SceneOpen(t, mapPath, gameDir)
		check(t, prepared)
		// 与正式宿主同版接纳能力及Native根，再进入公开恢复路径。
		if err := holder.Publish(prepared.Manifest); err != nil {
			t.Fatal(err)
		}
		if err := doc.BindNativePoints(prepared.Scene.DocID, prepared.Scene.Revision, prepared.Scene.NativePoints); err != nil {
			t.Fatal(err)
		}
		if err := doc.BindPathingRules(prepared.PathingRules); err != nil {
			t.Fatal(err)
		}
		fresh, err := PrepareRecovery(context.Background(), doc, prepared)
		if err != nil || !SameResources(prepared, fresh) || fresh.Scene.DocID != prepared.Scene.DocID {
			t.Fatal("同Doc真实恢复改变来源或未闭合：", err)
		}
		check(t, fresh)
		coldDoc, cold, _ := r70SceneOpen(t, mapPath, gameDir)
		if cold.Scene.DocID == prepared.Scene.DocID || !SameResources(prepared, cold) {
			t.Fatal("新Doc冷建未保持资源或误复用旧Doc")
		}
		check(t, cold)
		for _, document := range []*editdoc.Document{doc, coldDoc} {
			body, err := document.ReadOriginalMember("war3map.w3i")
			if err != nil || !bytes.Equal(body, original) {
				t.Fatal("恢复／冷建改变W3I原作者正文", err)
			}
		}
	})
}

package sceneimport

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 独立原文：Color先两项再续两项，最后的冲突行不占首四索引。
const r72FogAppend = "\n[TerrainZFog]\nStyle=0\nStyle=2\nStart=3000\nStart=4000\nEnd=5000\nEnd=9000\nDensity=0.5\nDensity=0.75\nColor=255,0\nColor=0,0\nColor=128,255,255,255\n"

type r72SceneExpected struct {
	SchemaVersion   int
	Policy, Version string
	HTTPSource      struct {
		Member, ModelBase64         string
		FilterOffset, ShadingOffset int
		RawFilter, RawShading       uint32
		Textures                    []struct{ Member, BodyBase64 string }
	}
}

func r72SceneSource(t *testing.T) (r72SceneExpected, resourceMap) {
	t.Helper()
	body, err := os.ReadFile(os.Getenv("TERRAIN_V3_R72_EXPECTED_PATH"))
	if err != nil {
		t.Fatal("读取R72事前独立源：", err)
	}
	var expected r72SceneExpected
	if err = json.Unmarshal(body, &expected); err != nil {
		t.Fatal(err)
	}
	source := expected.HTTPSource
	if expected.SchemaVersion != 1 || expected.Policy != "r72-game-material-input-independent-r0" || expected.Version != "0.17.46" || source.Member != `R16\plain0.mdx` || source.FilterOffset != 1092 || source.ShadingOffset != 1096 || source.RawFilter != 7 || source.RawShading != 13 || len(source.Textures) != 3 {
		t.Fatal("R72表或实际原始字前置不符")
	}
	model, err := base64.StdEncoding.DecodeString(source.ModelBase64)
	if err != nil || len(model) != 2092 || binary.LittleEndian.Uint32(model[1092:]) != 7 || binary.LittleEndian.Uint32(model[1096:]) != 13 {
		t.Fatal("R008原始MDX不是事前两字节派生源：", err)
	}
	files := resourceMap{normalizedResource(source.Member): model}
	for _, texture := range source.Textures {
		decoded, err := base64.StdEncoding.DecodeString(texture.BodyBase64)
		if err != nil || len(decoded) != 82 {
			t.Fatal("R008完整冷纹理源不符：", texture.Member, err)
		}
		files[normalizedResource(texture.Member)] = decoded
	}
	return expected, files
}

func TestR72SceneImportNativeInputs(t *testing.T) {
	t.Run("fog_value_chain_and_quoted_tokens", func(t *testing.T) {
		body := []byte("\ufeff[TerrainZFog]\nStyle=\"0\",2\nStart=100,200\nEnd=900\nDensity=.125\nColor=\"255\",\"10\",\"20\"\n[TerrainZFog]\nColor=\"30\",99\nNote=\"a,b\",tail\n")
		_, chains, err := parseINIWithFog(body)
		if err != nil || !reflect.DeepEqual(chains["style"], []string{"0", "2"}) || !reflect.DeepEqual(chains["color"], []string{"255", "10", "20", "30", "99"}) || !reflect.DeepEqual(chains["note"], []string{"a,b", "tail"}) {
			t.Fatal("引号逗号、重复section或逐token追加错误：", chains, err)
		}
		if _, err = parseINI(body); err != nil {
			t.Fatal("公开Prepare前其它INI读者仍误拒合法雾重复：", err)
		}
		i, _ := r3Importer(resourceMap{"war3mapmisc.txt": body})
		want := render.EnvironmentFog{Mode: render.FogLinear, Evaluation: render.FogEvaluationTable, Start: 100, End: 900, Density: .125, Color: [3]float32{10.0 / 255, 20.0 / 255, 30.0 / 255}}
		if got, err := i.terrainFog(); err != nil || got != want {
			t.Fatal("雾没有消费链索引0／Color0..3：", got, err)
		}
	})
	t.Run("fog_base_files_layers_and_bad_winner", func(t *testing.T) {
		i, game := r3Importer(resourceMap{})
		game.files = resourceMap{
			`units\miscdata.txt`:        []byte("[TerrainZFog]\nStyle=0\nStart=100\nEnd=900\nDensity=.125\nColor=255,10\n"),
			`ui\miscdata.txt`:           []byte("[TerrainZFog]\nStart=200\nColor=20,30,99\n"),
			`ui\miscui.txt`:             []byte("[TerrainZFog]\nDensity=.25\n"),
			`ui\soundinfo\miscdata.txt`: []byte("[TerrainZFog]\nEnd=1600\n"),
		}
		baseWant := render.EnvironmentFog{Mode: render.FogLinear, Evaluation: render.FogEvaluationTable, Start: 100, End: 900, Density: .125, Color: [3]float32{10.0 / 255, 20.0 / 255, 30.0 / 255}}
		if got, err := i.terrainFog(); err != nil || got != baseWant {
			t.Fatal("base4前文件首索引或跨文件Color续链错误：", got, err)
		}
		game.files[`units\miscgame.txt`] = []byte("[TerrainZFog]\nStart=300\nColor=128,40\nColor=80,120\n")
		i.doc = resourceMap{"war3campaignmisc.txt": []byte("[TerrainZFog]\nEnd=2400\nDensity=.5\n"), "war3mapmisc.txt": []byte("[TerrainZFog]\nStyle=7\n")}
		want := render.EnvironmentFog{Mode: render.FogExp, Evaluation: render.FogEvaluationTable, Start: 300, End: 2400, Density: .5, Color: [3]float32{40.0 / 255, 80.0 / 255, 120.0 / 255}}
		if got, err := i.terrainFog(); err != nil || got != want || len(i.sourceList()) != 7 {
			t.Fatal("层间没有逐key选完整链或来源丢失：", got, err)
		}
		for _, bad := range []string{"Color=255,1,2\n", "Start=bad\nStart=3000\n"} {
			i.doc = resourceMap{"war3mapmisc.txt": []byte("[TerrainZFog]\n" + bad)}
			if _, err := i.terrainFog(); err == nil {
				t.Fatal("高层短链／坏首值从其它层或后值补齐：", bad)
			}
		}
	})
	t.Run("public_prepare_recovery_and_cold_source", func(t *testing.T) {
		mapFiles, gameFiles := r8FullColdFiles()
		mapFiles["war3mapmisc.txt"] = []byte("[Misc]\nScaledAnimTime=60\nDayHours=24\n" + r72FogAppend)
		originalMisc, originalInfo := bytes.Clone(mapFiles["war3mapmisc.txt"]), bytes.Clone(mapFiles["war3map.w3i"])
		gameDir, mapPath := t.TempDir(), filepath.Join(t.TempDir(), "r72-fog.w3x")
		r8Archive(t, filepath.Join(gameDir, "war3.mpq"), gameFiles)
		r8Archive(t, mapPath, mapFiles)
		doc, prepared, holder := r70SceneOpen(t, mapPath, gameDir)
		want := render.EnvironmentFog{Mode: render.FogLinear, Evaluation: render.FogEvaluationTable, Start: 3000, End: 5000, Density: .5}
		// R85c用户裁决：地图雾照旧逐键解析并暴露在MapFog，开图环境默认无雾。
		if prepared.Scene.Environment.Revision != 1 || prepared.MapFog != want || prepared.Scene.Environment.Fog != (render.EnvironmentFog{}) || math.Float32bits(want.Start) != 0x453b8000 || math.Float32bits(want.End) != 0x459c4000 {
			t.Fatal("真实公开Prepare仍先拒重复或消费错误源，或开图仍应用地图雾：", prepared.MapFog, prepared.Scene.Environment)
		}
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
		if err != nil || !SameResources(prepared, fresh) || fresh.Scene.DocID != prepared.Scene.DocID || fresh.MapFog != want || fresh.Scene.Environment.Fog != (render.EnvironmentFog{}) {
			t.Fatal("合法重复源没有沿真实同Doc恢复：", err)
		}
		coldDoc, cold, _ := r70SceneOpen(t, mapPath, gameDir)
		if cold.Scene.DocID == prepared.Scene.DocID || !SameResources(prepared, cold) || cold.MapFog != want || cold.Scene.Environment.Fog != (render.EnvironmentFog{}) {
			t.Fatal("冷建误复用Doc或改变首索引来源")
		}
		found := false
		for _, source := range cold.Sources {
			if source.Path == "war3mapmisc.txt" && source.Source == "map" && source.Bytes == len(originalMisc) {
				found = true
			}
		}
		if !found {
			t.Fatal("雾胜出原文没有进入实际来源目录")
		}
		for _, document := range []*editdoc.Document{doc, coldDoc} {
			for name, want := range map[string][]byte{"war3mapmisc.txt": originalMisc, "war3map.w3i": originalInfo} {
				got, err := document.ReadOriginalMember(name)
				if err != nil || !bytes.Equal(got, want) {
					t.Fatal("准备／恢复改变原作者或配置字节：", name, err)
				}
			}
		}
	})
	t.Run("game_material_raw_identity_and_scope", func(t *testing.T) {
		expected, files := r72SceneSource(t)
		mapFiles, gameFiles := r8FullColdFiles()
		for name, body := range files {
			mapFiles[name] = bytes.Clone(body)
		}
		gameFiles[`doodads\doodads.slk`] = r2SLK([]string{"ID", "file", "pathTex", "shadow", "defScale"}, []string{"R008", "R16/plain.mdx", "_", "0", "1"})
		placement, err := (&doo.File{Version: 8, SubVersion: 11, Entries: []doo.Entry{{TypeID: [4]byte{'R', '0', '0', '8'}, X: 128, Y: 128, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 1}}, Special: make([]byte, 8)}).Build()
		if err != nil {
			t.Fatal(err)
		}
		mapFiles["war3map.doo"] = placement
		gameDir, mapPath := t.TempDir(), filepath.Join(t.TempDir(), "r72-material.w3x")
		r8Archive(t, filepath.Join(gameDir, "war3.mpq"), gameFiles)
		r8Archive(t, mapPath, mapFiles)
		doc, prepared, _ := r70SceneOpen(t, mapPath, gameDir)
		profile, ready := prepared.FindProfile([4]byte{'R', '0', '0', '8'}, 0)
		if !ready || !profile.Ready || profile.Error != "" || len(prepared.Scene.Objects) != 1 {
			t.Fatal("原始越界／未知层位没有经真实公开Prepare进入实例：", profile, prepared.Unsupported)
		}
		var imported render.ModelAsset
		for _, model := range prepared.Scene.Models {
			if model.Key == profile.Asset && model.SourceKey == profile.ModelSourceKey {
				imported = model
			}
		}
		if imported.Definition == nil || imported.Definition.Info().MaterialDomain != mdx.ClassicMaterialGameD3D9 || imported.PRE2 == nil || imported.Ribbon != nil || len(imported.Textures) != 3 {
			t.Fatal("真实材质域／完整PRE2或三纹理资源链不同：", imported)
		}
		found := false
		for _, material := range imported.Definition.ExportGeometry().Materials {
			for _, layer := range material.Layers {
				if layer.ID == 2 && layer.FilterMode == expected.HTTPSource.RawFilter && layer.Shading == expected.HTTPSource.RawShading {
					found = true
				}
			}
		}
		if !found {
			t.Fatal("新准入擅自归一化原始Filter／Shading字")
		}
		for name, want := range files {
			got, err := doc.ReadOriginalMember(name)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatal("公开Prepare改变原始模型／纹理正文：", name, err)
			}
		}
		// 同源的高位只改原字，既有实际消费者与身份保持分开。
		highFiles := resourceMap{}
		for name, body := range files {
			highFiles[name] = bytes.Clone(body)
		}
		highRaw := highFiles[normalizedResource(expected.HTTPSource.Member)]
		binary.LittleEndian.PutUint32(highRaw[1092:], ^uint32(0))
		binary.LittleEndian.PutUint32(highRaw[1096:], 0x8000000d)
		i, _ := r3Importer(highFiles)
		high, err := i.model(&Profile{Path: expected.HTTPSource.Member})
		if err != nil || high.Definition == nil || high.SourceKey == imported.SourceKey || high.Definition.Info().Key == imported.Definition.Info().Key {
			t.Fatal("Game高位被新mask拒绝或raw身份被视觉等价合并：", err)
		}
		legacy, _ := r3Importer(r3ModelFiles())
		if _, err := legacy.modelRequest(&Profile{Path: `models\tree.mdx`}, true); err != nil {
			t.Fatal("Legacy负控的原合法冷源前置失败：", err)
		}
		for _, words := range [][2]uint32{{7, 0}, {0, 0x0c}, {0, 2}} {
			raw := r3SourceModel()
			at := bytes.Index(raw, []byte("MTLS"))
			if at < 0 || at+40 > len(raw) {
				t.Fatal("Legacy负控缺原完整MTLS层")
			}
			binary.LittleEndian.PutUint32(raw[at+32:], words[0])
			binary.LittleEndian.PutUint32(raw[at+36:], words[1])
			legacyFiles := r3ModelFiles()
			legacyFiles[`models\tree.mdx`] = raw
			i, _ := r3Importer(legacyFiles)
			if _, err := i.modelRequest(&Profile{Path: `models\tree.mdx`}, true); err == nil {
				t.Fatal("Game准入误放Legacy原三个门：", words)
			}
		}
		parentFiles := r3ModelFiles()
		parentRaw := parentFiles[`models\tree.mdx`]
		at := strings.Index(string(parentRaw), "MTLS")
		if at < 0 || at+20 > len(parentRaw) {
			t.Fatal("父RenderMode夹具缺原MTLS")
		}
		binary.LittleEndian.PutUint32(parentRaw[at+16:], 2)
		parent, _ := r3Importer(parentFiles)
		parentModel, err := parent.model(&Profile{Path: `models\tree.mdx`})
		if err != nil || parentModel.Definition == nil || parentModel.Definition.Info().MaterialDomain != mdx.ClassicMaterialGameD3D9 || parentModel.Definition.ExportGeometry().Materials[0].RenderMode != 2 || len(parentModel.Textures) != 3 {
			t.Fatal("Game父RenderMode未按原字独立准入", err)
		}
	})
}

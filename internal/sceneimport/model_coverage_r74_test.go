package sceneimport

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r74ModelCoverageExpected struct {
	SchemaVersion                                        int
	Policy, Version, ModelFile, ControlFile, TextureFile string
	FlaggedSource, ControlSource, TextureBase64          string
	ParentWords, LayerWords                              [2]uint32
	NativeSamplerFlags                                   uint32
}

// 真实MPQ与公开Prepare承证源到Ready；实际draw及保存冷开另由GPU／HTTP承担。
func TestR74SceneImportModelCoverage(t *testing.T) {
	body, err := os.ReadFile(os.Getenv("TERRAIN_V3_R74_EXPECTED_PATH"))
	if err != nil {
		t.Fatal(err)
	}
	var expected r74ModelCoverageExpected
	if err = json.Unmarshal(body, &expected); err != nil {
		t.Fatal(err)
	}
	if expected.SchemaVersion != 1 || expected.Policy != "r74-game-model-coverage-independent-r0" || expected.Version != "0.17.48" || expected.ParentWords != ([2]uint32{0, 0x3f}) || expected.LayerWords != ([2]uint32{0x0c, 0x0d}) {
		t.Fatal("R74独立源表身份／原字不符")
	}
	texture, err := base64.StdEncoding.DecodeString(expected.TextureBase64)
	if err != nil || len(texture) != 22 {
		t.Fatal("独立TGA正文不完整", err)
	}
	mapFiles, gameFiles := r8FullColdFiles()
	ids := [2][4]byte{{'C', '0', '7', '4'}, {'F', '0', '7', '4'}}
	files := [2]string{expected.ControlFile, expected.ModelFile}
	sources := [2]string{expected.ControlSource, expected.FlaggedSource}
	mapFiles[`doodads\doodads.slk`] = r2SLK([]string{"ID", "file", "numVar", "pathTex", "shadow"}, []string{string(ids[0][:]), files[0], "1", "_", "0"}, []string{string(ids[1][:]), files[1], "1", "_", "0"})
	for slot, file := range files {
		mapFiles[normalizedResource(file)] = []byte(sources[slot])
	}
	mapFiles[normalizedResource(expected.TextureFile)] = texture
	placements, err := doo.Parse(mapFiles["war3map.doo"])
	if err != nil {
		t.Fatal(err)
	}
	placements.Entries = []doo.Entry{
		{TypeID: ids[0], X: 128, Y: 128, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 740},
		{TypeID: ids[1], X: 256, Y: 128, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 6, Life: 255, ItemTable: -1, UniqueID: 741},
	}
	mapFiles["war3map.doo"], err = placements.Build()
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		stem := strings.TrimSuffix(normalizedResource(file), ".mdl")
		for _, candidate := range []string{stem + ".mdx", stem + "0.mdx", stem + "0.mdl"} {
			if _, ok := mapFiles[candidate]; ok {
				t.Fatal("MDL夹具被另一map候选遮蔽", candidate)
			}
			if _, ok := gameFiles[candidate]; ok {
				t.Fatal("MDL夹具被另一client候选遮蔽", candidate)
			}
		}
	}
	mapPath, gameDir := filepath.Join(t.TempDir(), "r74-models.w3x"), t.TempDir()
	r8Archive(t, mapPath, mapFiles)
	r8Archive(t, filepath.Join(gameDir, "war3.mpq"), gameFiles)
	doc, prepared, holder := r70SceneOpen(t, mapPath, gameDir)
	check := func(p *Prepared) [2]render.ModelAsset {
		t.Helper()
		var models [2]render.ModelAsset
		for slot, id := range ids {
			profile, ok := p.FindProfile(id, 0)
			if !ok || !profile.Ready || profile.Error != "" || normalizedResource(profile.Path) != normalizedResource(files[slot]) || profile.Asset == (render.AssetKey{}) {
				t.Fatal("真实MDL普通对象未Ready", slot, profile)
			}
			for _, model := range p.Scene.Models {
				if model.Key == profile.Asset {
					models[slot] = model
					break
				}
			}
			model := models[slot]
			if model.Definition == nil || model.SourceKey != profile.ModelSourceKey || len(model.Textures) != 1 || model.Textures[0].NativeSamplerFlags != expected.NativeSamplerFlags || model.Textures[0].Texture == (render.AssetKey{}) || len(model.Unsupported) != 0 {
				t.Fatal("真实模型／贴图／来源链不完整", slot, model)
			}
			info, geometry := model.Definition.Info(), model.Definition.ExportGeometry()
			if info.Format != mdx.ClassicTextMDL || info.MaterialDomain != mdx.ClassicMaterialGameD3D9 || info.BoneCount != 1 || len(geometry.Geosets) != 2 || len(geometry.Materials) != 2 {
				t.Fatal("公开Prepare未用实际Game文本／BONE／两GEOS", slot, info)
			}
			for layer, material := range geometry.Materials {
				if material.RenderMode != expected.ParentWords[slot] || len(material.Layers) != 1 || material.Layers[0].Shading != expected.LayerWords[layer] {
					t.Fatal("父或层原字被归零／下放", slot, material)
				}
			}
			found := false
			for _, object := range p.Scene.Objects {
				if object.Asset == profile.Asset && object.ModelSourceKey == model.SourceKey && !object.ShadowOnly {
					found = true
				}
			}
			if !found {
				t.Fatal("Ready没有产生真实非ShadowOnly对象", slot)
			}
		}
		if models[0].Key == models[1].Key || models[0].SourceKey == models[1].SourceKey || models[0].Definition.Info().Key == models[1].Definition.Info().Key {
			t.Fatal("视觉等价把父0与3f来源合并")
		}
		for name, want := range map[string]int{normalizedResource(files[0]): len(sources[0]), normalizedResource(files[1]): len(sources[1]), normalizedResource(expected.TextureFile): len(texture)} {
			found := false
			for _, source := range p.Sources {
				if source.Path == name && source.Source == "map" && source.Bytes == want && source.SHA256 != "" {
					found = true
				}
			}
			if !found {
				t.Fatal("MDL／TGA未记真实map来源", name)
			}
		}
		allocations := 0
		if err := p.VisitModelColdAllocations(func(identity any, n uint64) error {
			if identity == nil || n == 0 {
				t.Fatal("真实冷收据包含空身份／零字节")
			}
			allocations++
			return nil
		}); err != nil || allocations == 0 || p.ModelPreparationCost.RetainedBytes == 0 {
			t.Fatal("真实冷收据未接模型", err)
		}
		return models
	}
	check(prepared)
	if err = holder.Publish(prepared.Manifest); err != nil {
		t.Fatal(err)
	}
	if err = doc.BindNativePoints(prepared.Scene.DocID, prepared.Scene.Revision, prepared.Scene.NativePoints); err != nil {
		t.Fatal(err)
	}
	if err = doc.BindPathingRules(prepared.PathingRules); err != nil {
		t.Fatal(err)
	}
	fresh, err := PrepareRecovery(context.Background(), doc, prepared)
	if err != nil || !SameResources(prepared, fresh) {
		t.Fatal("同Doc恢复丢失真实模型源", err)
	}
	check(fresh)
	_, cold, _ := r70SceneOpen(t, mapPath, gameDir)
	if cold.Scene.DocID == prepared.Scene.DocID || !SameResources(prepared, cold) {
		t.Fatal("新Doc冷建误借旧实例或改变资源")
	}
	check(cold)
	for name, want := range mapFiles {
		got, err := doc.ReadOriginalMember(name)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatal("Prepare／恢复改写原成员", name, err)
		}
	}
}

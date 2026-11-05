package sceneimport

import (
	"bytes"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
)

func TestSceneImportFXReplaceableTextureDefaults(t *testing.T) {
	// 复用源内纯效果夹具，只调整本批需要的TEXS与own声明；没有GEOS消费者替效果补绑定。
	pre2Source := strings.Replace(r13ResourceFX,
		`Textures 1 { Bitmap { Image "a.blp", WrapWidth, } }`,
		`Textures 2 { Bitmap { Image "", ReplaceableId 11, WrapWidth, } Bitmap { Image "", ReplaceableId 31, WrapWidth, } }`, 1)
	pre2Source = strings.Replace(pre2Source, "TextureID 0, ReplaceableId 32,", "TextureID 1, ReplaceableId 32,", 1)
	ribbonSource := strings.NewReplacer(
		`Image "a.blp", ReplaceableId 31,`, `Image "", ReplaceableId 11,`,
		`Image "b.blp", ReplaceableId 32,`, `Image "", ReplaceableId 31,`,
	).Replace(string(r16ResourceSource(false, false, 3)))
	cliff := [4]byte{19, 31, 53, 255}
	tree := [4]byte{23, 37, 59, 255}
	ashen := [4]byte{29, 41, 61, 255}
	explicit := [4]byte{67, 71, 73, 255}
	override := [4]byte{79, 83, 89, 255}
	teamColor := [4]byte{97, 101, 103, 255}
	teamGlow := [4]byte{107, 109, 113, 255}
	load := func(t *testing.T, source string, profile Profile) (*importer, render.ModelAsset) {
		t.Helper()
		files := resourceMap{"fx.mdl": []byte(source)}
		for name, pixels := range map[string][4]byte{
			`replaceabletextures\cliff\cliff0.tga`:                      cliff,
			`replaceabletextures\lordaerontree\lordaeronsummertree.tga`: tree,
			`replaceabletextures\ashenvaletree\ashentree.tga`:           ashen,
			"explicit.tga": explicit,
			"override.tga": override,
			`replaceabletextures\teamcolor\teamcolor03.tga`: teamColor,
			`replaceabletextures\teamglow\teamglow03.tga`:   teamGlow,
		} {
			files[name] = r2TGA(1, 1, pixels[:])
		}
		i, _ := r3Importer(files)
		profile.Path = "fx.mdl"
		model, err := i.model(&profile)
		if err != nil {
			t.Fatal("纯效果纹理冷绑定失败", err)
		}
		return i, model
	}
	checkPixels := func(t *testing.T, i *importer, key render.AssetKey, want [4]byte) {
		t.Helper()
		texture, ok := i.textures[key]
		if !ok || texture.Key != key || len(texture.Levels) != 1 || texture.Levels[0].Width != 1 || texture.Levels[0].Height != 1 || !bytes.Equal(texture.Levels[0].Pixels, want[:]) {
			t.Fatal("绑定没有消费预置的实际纹理像素", texture, want)
		}
	}
	checkUnbound := func(t *testing.T, i *importer, model render.ModelAsset, kind string) {
		t.Helper()
		var details string
		for _, diagnostic := range model.Unsupported {
			if diagnostic.Feature != "模型源值替代" {
				t.Fatal("未绑定被写成文件缺失、坏读或其它未支持", diagnostic)
			}
			details += diagnostic.Detail + "\n"
		}
		for _, want := range []string{kind, "未绑定", "991", "992"} {
			if !strings.Contains(details, want) {
				t.Fatal("未绑定诊断丢失效果来源或原replaceable", want, details)
			}
		}
		if len(i.sources) != 1 || i.sources["fx.mdl"].Source != "map" {
			t.Fatal("未绑定伪造了实际纹理资源来源", i.sources)
		}
	}

	t.Run("纯PRE2默认与原覆盖优先级", func(t *testing.T) {
		i, model := load(t, pre2Source, Profile{})
		if model.Definition != nil || model.Ribbon != nil || model.PRE2 == nil || len(model.Textures) != 0 || len(model.PRE2Textures) != 2 || len(model.Unsupported) != 0 {
			t.Fatal("纯PRE2默认纹理没有完整准入", model)
		}
		requirements := model.PRE2.PRE2TextureRequirements()
		if len(requirements) != 2 || requirements[0].ReplaceableID != 31 || requirements[0].Source.ReplaceableID != 11 || requirements[1].ReplaceableID != 32 || requirements[1].Source.ReplaceableID != 31 {
			t.Fatal("夹具未保留相互独立的own与TEXS声明", requirements)
		}
		for ordinal, binding := range model.PRE2Textures {
			if binding.SourceOrdinal != uint32(ordinal) || binding.Binding.TextureID != uint32(ordinal) || binding.Binding.NativeSamplerFlags != 6 || binding.Binding.SourceKey == (render.LogicalSourceKey{}) {
				t.Fatal("PRE2源序、TEXS或采样身份漂移", binding)
			}
		}
		checkPixels(t, i, model.PRE2Textures[0].Binding.Texture, cliff)
		checkPixels(t, i, model.PRE2Textures[1].Binding.Texture, tree)
		for _, name := range []string{`replaceabletextures\cliff\cliff0.tga`, `replaceabletextures\lordaerontree\lordaeronsummertree.tga`} {
			if source := i.sources[name]; source.Path == "" || source.Source != "map" || source.Bytes != 22 {
				t.Fatal("默认纹理没有实际读取来源", name, source)
			}
		}
		knownImporter, known := load(t, pre2Source, Profile{teamColorKnown: true})
		checkPixels(t, knownImporter, known.PRE2Textures[0].Binding.Texture, tree)
		checkPixels(t, knownImporter, known.PRE2Textures[1].Binding.Texture, ashen)
		wrongImporter, wrong := load(t, pre2Source, Profile{TextureID: 11, TextureFile: "override.tga"})
		checkPixels(t, wrongImporter, wrong.PRE2Textures[0].Binding.Texture, cliff)
		overrideImporter, changed := load(t, pre2Source, Profile{TextureID: 31, TextureFile: "override.tga"})
		checkPixels(t, overrideImporter, changed.PRE2Textures[0].Binding.Texture, override)
		checkPixels(t, overrideImporter, changed.PRE2Textures[1].Binding.Texture, tree)
		if changed.RuntimeSourceKey != model.RuntimeSourceKey || changed.SourceKey == model.SourceKey || changed.Key == model.Key {
			t.Fatal("PRE2对象覆盖混淆模型源与绑定身份")
		}
		named := strings.Replace(pre2Source, `Image "", ReplaceableId 11,`, `Image "explicit.tga", ReplaceableId 11,`, 1)
		namedImporter, namedModel := load(t, named, Profile{})
		checkPixels(t, namedImporter, namedModel.PRE2Textures[0].Binding.Texture, explicit)
		namedImporter, namedModel = load(t, named, Profile{TextureID: 31, TextureFile: "override.tga"})
		checkPixels(t, namedImporter, namedModel.PRE2Textures[0].Binding.Texture, override)
		team := strings.Replace(named, "TextureID 0, ReplaceableId 31,", "TextureID 0, ReplaceableId 2,", 1)
		teamImporter, teamModel := load(t, team, Profile{teamColorKnown: true, teamColor: 3})
		checkPixels(t, teamImporter, teamModel.PRE2Textures[0].Binding.Texture, teamGlow)
		teamImporter, teamModel = load(t, team, Profile{teamColorKnown: true, teamColor: 3, TextureID: 2, TextureFile: "override.tga"})
		checkPixels(t, teamImporter, teamModel.PRE2Textures[0].Binding.Texture, override)
	})

	t.Run("纯PRE2未知绑定保白替代和own身份", func(t *testing.T) {
		unknown := strings.Replace(pre2Source, `Image "", ReplaceableId 11,`, `Image "", ReplaceableId 991,`, 1)
		unknown = strings.Replace(unknown, `Image "", ReplaceableId 31,`, `Image "", ReplaceableId 992,`, 1)
		i, model := load(t, unknown, Profile{})
		if model.Definition != nil || model.Ribbon != nil || model.PRE2 == nil || len(model.PRE2Textures) != 2 {
			t.Fatal("未知绑定使纯PRE2整件丢失", model)
		}
		checkUnbound(t, i, model, "PRE2")
		for ordinal, binding := range model.PRE2Textures {
			if binding.SourceOrdinal != uint32(ordinal) || binding.Binding.TextureID != uint32(ordinal) || binding.Binding.NativeSamplerFlags != 6 {
				t.Fatal("白替代改变PRE2源序或sampler", binding)
			}
			checkPixels(t, i, binding.Binding.Texture, [4]byte{255, 255, 255, 255})
		}
		if model.PRE2Textures[0].Binding.Texture != model.PRE2Textures[1].Binding.Texture || model.PRE2Textures[0].Binding.SourceKey == model.PRE2Textures[1].Binding.SourceKey {
			t.Fatal("PRE2白像素未共享或逻辑来源被合并")
		}
		changedOwn := strings.Replace(unknown, "TextureID 0, ReplaceableId 31,", "TextureID 0, ReplaceableId 33,", 1)
		_, own := load(t, changedOwn, Profile{})
		changedTEXS := strings.Replace(unknown, `Image "", ReplaceableId 991,`, `Image "", ReplaceableId 993,`, 1)
		_, texs := load(t, changedTEXS, Profile{})
		for _, changed := range []render.ModelAsset{own, texs} {
			if changed.PRE2Textures[0].Binding.Texture != model.PRE2Textures[0].Binding.Texture || changed.PRE2Textures[0].Binding.SourceKey == model.PRE2Textures[0].Binding.SourceKey || changed.PRE2Textures[1].Binding != model.PRE2Textures[1].Binding {
				t.Fatal("PRE2 own与TEXS没有分别进入绑定身份，或污染其它发射器")
			}
		}
	})

	t.Run("纯RIBB默认与原覆盖优先级", func(t *testing.T) {
		i, model := load(t, ribbonSource, Profile{})
		if model.Definition != nil || model.PRE2 != nil || model.Ribbon == nil || len(model.Textures) != 0 || len(model.RibbonTextures) != 3 || len(model.Unsupported) != 0 {
			t.Fatal("纯RIBB默认纹理没有完整准入", model)
		}
		for ordinal, binding := range model.RibbonTextures {
			textureID, replaceable, flags, pixels := uint32(0), uint32(11), uint32(6), cliff
			if ordinal == 1 {
				textureID, replaceable, flags, pixels = 1, 31, 10, tree
			}
			if binding.SourceOrdinal != 0 || binding.LayerOrdinal != uint32(ordinal) || binding.ReplaceableID != replaceable || binding.Binding.TextureID != textureID || binding.Binding.NativeSamplerFlags != flags || binding.Binding.SourceKey == (render.LogicalSourceKey{}) {
				t.Fatal("RIBB源层、TEXS或采样身份漂移", binding)
			}
			checkPixels(t, i, binding.Binding.Texture, pixels)
		}
		if model.RibbonTextures[0].Binding.Texture != model.RibbonTextures[2].Binding.Texture || model.RibbonTextures[0].Binding.SourceKey == model.RibbonTextures[2].Binding.SourceKey {
			t.Fatal("RIBB重复纹理层内容未共享或层身份被合并")
		}
		overrideImporter, changed := load(t, ribbonSource, Profile{TextureID: 11, TextureFile: "override.tga"})
		checkPixels(t, overrideImporter, changed.RibbonTextures[0].Binding.Texture, override)
		checkPixels(t, overrideImporter, changed.RibbonTextures[1].Binding.Texture, tree)
		checkPixels(t, overrideImporter, changed.RibbonTextures[2].Binding.Texture, override)
		if changed.RuntimeSourceKey != model.RuntimeSourceKey || changed.SourceKey == model.SourceKey || changed.Key == model.Key {
			t.Fatal("RIBB对象覆盖混淆模型源与绑定身份")
		}
		named := strings.Replace(ribbonSource, `Image "", ReplaceableId 11,`, `Image "explicit.tga", ReplaceableId 11,`, 1)
		namedImporter, namedModel := load(t, named, Profile{})
		checkPixels(t, namedImporter, namedModel.RibbonTextures[0].Binding.Texture, explicit)
		namedImporter, namedModel = load(t, named, Profile{TextureID: 11, TextureFile: "override.tga"})
		checkPixels(t, namedImporter, namedModel.RibbonTextures[0].Binding.Texture, override)
		team := strings.Replace(named, `Image "explicit.tga", ReplaceableId 11,`, `Image "explicit.tga", ReplaceableId 1,`, 1)
		teamImporter, teamModel := load(t, team, Profile{teamColorKnown: true, teamColor: 3})
		checkPixels(t, teamImporter, teamModel.RibbonTextures[0].Binding.Texture, teamColor)
		teamImporter, teamModel = load(t, team, Profile{teamColorKnown: true, teamColor: 3, TextureID: 1, TextureFile: "override.tga"})
		checkPixels(t, teamImporter, teamModel.RibbonTextures[0].Binding.Texture, override)
	})

	t.Run("纯RIBB未知绑定保白替代与层身份", func(t *testing.T) {
		unknown := strings.Replace(ribbonSource, `Image "", ReplaceableId 11,`, `Image "", ReplaceableId 991,`, 1)
		unknown = strings.Replace(unknown, `Image "", ReplaceableId 31,`, `Image "", ReplaceableId 992,`, 1)
		i, model := load(t, unknown, Profile{})
		if model.Definition != nil || model.PRE2 != nil || model.Ribbon == nil || len(model.RibbonTextures) != 3 {
			t.Fatal("未知绑定使纯RIBB整件丢失", model)
		}
		checkUnbound(t, i, model, "RIBB")
		for ordinal, binding := range model.RibbonTextures {
			textureID, replaceable, flags := uint32(0), uint32(991), uint32(6)
			if ordinal == 1 {
				textureID, replaceable, flags = 1, 992, 10
			}
			if binding.SourceOrdinal != 0 || binding.LayerOrdinal != uint32(ordinal) || binding.ReplaceableID != replaceable || binding.Binding.TextureID != textureID || binding.Binding.NativeSamplerFlags != flags {
				t.Fatal("白替代改变RIBB源层或sampler", binding)
			}
			checkPixels(t, i, binding.Binding.Texture, [4]byte{255, 255, 255, 255})
		}
		if model.RibbonTextures[0].Binding.Texture != model.RibbonTextures[2].Binding.Texture || model.RibbonTextures[0].Binding.SourceKey == model.RibbonTextures[2].Binding.SourceKey {
			t.Fatal("RIBB白像素未共享或源层身份被合并")
		}
	})
}

package sceneimport

import (
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/units"
)

func r81Unsupported(model render.ModelAsset, feature string) string {
	for _, u := range model.Unsupported {
		if u.Feature == feature {
			return u.Detail
		}
	}
	return ""
}

// R81：真实地图在1×1之后写重复/垃圾表项（buildings2.blp 512²的mip10/11为0xD9填充、
// Gargoyle.blp 128²的mip8为随机字节），原7BEA60级数止于1×1，不读不验；级数内的空洞仍是坏值。
func TestR81BLPTableAfterNativeOnePixelLevelIgnoredButInnerHoleStaysBad(t *testing.T) {
	clean, err := textureLevels("clean.blp", fixtureMips())
	if err != nil {
		t.Fatal(err)
	}
	data := fixtureMips()
	for level := 3; level <= 4; level++ {
		binary.LittleEndian.PutUint32(data[28+level*4:], 156+1024)
		binary.LittleEndian.PutUint32(data[92+level*4:], 324)
	}
	levels, err := textureLevels("buildings2-shape.blp", data)
	if err != nil || len(levels) != 3 || textureIdentity(levels, 0) != textureIdentity(clean, 0) {
		t.Fatal("原生不读的1×1后填充表项改变了结果", err)
	}
	data = fixtureMips()
	binary.LittleEndian.PutUint32(data[28+4:], 0)
	binary.LittleEndian.PutUint32(data[92+4:], 0)
	var content textureContentError
	if _, err = textureLevels("hole.blp", data); err == nil || !errors.As(err, &content) {
		t.Fatal("原生级数内的空洞仍须为坏值，并标为正文不可解", err)
	}
}

// R81：正文不可解时整件照画，绑定1×1白替代并记“坏读替代”；R81b起明确缺失同样替代但记“缺失”，地图坏读I/O保持原拒绝。
func TestR81ClassicTextureUndecodableSubstitutesAndKeepsModel(t *testing.T) {
	files := r3ModelFiles()
	files[`b.blp`] = append([]byte("BLP1"), make([]byte, 60)...)
	i, _ := r3Importer(files)
	p := Profile{Path: `models\tree.mdx`}
	model, err := i.model(&p)
	if err != nil {
		t.Fatal("单张坏贴图拒了整件模型", err)
	}
	detail := r81Unsupported(model, "模型贴图坏读替代")
	if !strings.Contains(detail, "b.blp") || !strings.Contains(detail, "坏读") || strings.Contains(detail, "缺失") {
		t.Fatal("坏读诊断缺失或被降格为缺失", model.Unsupported)
	}
	var substitute render.ModelTextureBinding
	for _, b := range model.Textures {
		if b.TextureID == 1 {
			substitute = b
		}
	}
	tex := i.textures[substitute.Texture]
	if len(model.Textures) != 3 || len(tex.Levels) != 1 || tex.Levels[0].Width != 1 || string(tex.Levels[0].Pixels) != "\xff\xff\xff\xff" || !tex.ModelSampler || tex.NativeSamplerFlags != substitute.NativeSamplerFlags {
		t.Fatal("替代纹理绑定或采样身份不符", model.Textures, tex)
	}
	if model.Textures[0].SourceKey == substitute.SourceKey || substitute.SourceKey == (render.LogicalSourceKey{}) {
		t.Fatal("替代绑定没有独立逻辑来源")
	}
	// R81b起明确缺失同样整件照画，但诊断保持“缺失”，不与坏读混同，逻辑来源也与坏读替代分开。
	badReadSource := substitute.SourceKey
	delete(files, `b.blp`)
	i, _ = r3Importer(files)
	p = Profile{Path: `models\tree.mdx`}
	model, err = i.model(&p)
	if err != nil {
		t.Fatal("明确缺失的贴图仍拒整件", err)
	}
	missing := r81Unsupported(model, "模型贴图缺失替代")
	if !strings.Contains(missing, "b.blp") || !strings.Contains(missing, "缺失") || strings.Contains(missing, "坏读") || r81Unsupported(model, "模型贴图坏读替代") != "" {
		t.Fatal("缺失诊断缺失或被混同为坏读", model.Unsupported)
	}
	for _, b := range model.Textures {
		if b.TextureID == 1 && (b.Texture != substitute.Texture || b.SourceKey == badReadSource || b.SourceKey == (render.LogicalSourceKey{})) {
			t.Fatal("缺失替代未绑同一1×1白或逻辑来源未与坏读分开", b)
		}
	}
}

// R81：KMTF/静态层TextureID超出TEXS（真实LampPillar2形状）时绑定替代纹理并记坏值，整件照画。
func TestR81ClassicLayerOutsideTEXSBindsSubstitute(t *testing.T) {
	files := r3ModelFiles()
	raw := files[`models\tree.mdx`]
	at := strings.Index(string(raw), "KMTF")
	// KMTF：tag、count、interp、global，再是(frame,id)×3；末键TextureID 2改5。
	binary.LittleEndian.PutUint32(raw[at+16+20:], 5)
	delete(files, `c.blp`)
	i, _ := r3Importer(files)
	p := Profile{Path: `models\tree.mdx`}
	model, err := i.model(&p)
	if err != nil {
		t.Fatal("越界层TextureID仍拒整件", err)
	}
	ids := map[uint32]render.ModelTextureBinding{}
	for _, b := range model.Textures {
		ids[b.TextureID] = b
	}
	bad, ok := ids[5]
	if len(ids) != 3 || !ok || len(i.textures[bad.Texture].Levels) != 1 || !strings.Contains(r81Unsupported(model, "模型源值替代"), "TextureID 5") {
		t.Fatal("越界层未绑定替代或未记坏值", model.Textures, model.Unsupported)
	}
}

// R81：源法线含NaN时整件照画并记修复诊断，不冒原法线。
func TestR81ClassicRepairedNormalsKeepModelWithDiagnostic(t *testing.T) {
	files := r3ModelFiles()
	raw := files[`models\tree.mdx`]
	at := strings.Index(string(raw), "NRMS")
	binary.LittleEndian.PutUint32(raw[at+8:], math.Float32bits(float32(math.NaN())))
	i, _ := r3Importer(files)
	p := Profile{Path: `models\tree.mdx`}
	model, err := i.model(&p)
	if err != nil {
		t.Fatal("坏源法线仍拒整件", err)
	}
	if !model.Definition.Info().SourceNormalsRepaired || r81Unsupported(model, "模型源法线修复") == "" {
		t.Fatal("法线修复未标明", model.Unsupported)
	}
}

// R81：物编把umdl显式写空或只写扩展名是马甲单位惯例，诊断须说明物编原值，不报成表内缺file。
func TestR81UnitExplicitEmptyModelReason(t *testing.T) {
	id := [4]byte{'h', 'f', 'o', 'o'}
	for _, value := range []string{"", ".mdl"} {
		mods := r3ColorMods(t, []obj.Entry{{OldID: id, Block: obj.OriginalBlock, Mods: []obj.Modification{{FieldID: [4]byte{'u', 'm', 'd', 'l'}, Type: obj.ValueString, String: value}}}}, false)
		_, _, err := resolveUnitItem(units.Placement{TypeID: id}, nil, nil, nil, mods, nil, ini{})
		if err == nil || !strings.Contains(err.Error(), "物编umdl显式为空模型") {
			t.Fatal("物编显式空模型被报成其它原因", value, err)
		}
	}
}

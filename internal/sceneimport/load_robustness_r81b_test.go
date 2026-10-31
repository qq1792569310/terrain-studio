package sceneimport

import (
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
)

// R81b：主网格、PRE2、RIBB三路共用的贴图明确缺失时整件照画，三路都绑同一1×1白替代并记“缺失”，不记坏读。
func TestR81bMissingTextureSubstitutesOnMeshPRE2AndRibbon(t *testing.T) {
	files := r16ResourceFiles(r16ResourceSource(true, true, 1))
	delete(files, "a.blp")
	i, _ := r3Importer(files)
	p := Profile{Path: "ribbon.mdl"}
	m, err := i.modelRequest(&p, true)
	if err != nil {
		t.Fatal("三路共用贴图缺失拒了整件模型", err)
	}
	var mesh, pre2, ribb bool
	for _, u := range m.Unsupported {
		if u.Feature == "模型贴图坏读替代" {
			t.Fatal("缺失被记成坏读", u)
		}
		if u.Feature != "模型贴图缺失替代" || !strings.Contains(u.Detail, "a.blp") || !strings.Contains(u.Detail, "缺失") {
			continue
		}
		switch {
		case strings.Contains(u.Detail, "：PRE2 "):
			pre2 = true
		case strings.Contains(u.Detail, "：RIBB "):
			ribb = true
		default:
			mesh = true
		}
	}
	if !mesh || !pre2 || !ribb {
		t.Fatal("三路缺失诊断不全", mesh, pre2, ribb, m.Unsupported)
	}
	white := func(key render.AssetKey) bool {
		tex := i.textures[key]
		return len(tex.Levels) == 1 && tex.Levels[0].Width == 1 && string(tex.Levels[0].Pixels) == "\xff\xff\xff\xff"
	}
	for _, b := range m.Textures {
		if b.TextureID == 0 && !white(b.Texture) {
			t.Fatal("主网格缺失贴图未绑替代", b)
		}
	}
	if len(m.PRE2Textures) != 2 || len(m.RibbonTextures) != 1 || !white(m.PRE2Textures[0].Binding.Texture) || !white(m.PRE2Textures[1].Binding.Texture) || !white(m.RibbonTextures[0].Binding.Texture) {
		t.Fatal("PRE2/RIBB缺失贴图未绑替代", m.PRE2Textures, m.RibbonTextures)
	}
}

// R81b：PRE2一个发射器寿命为负只停用它并具名诊断；模型、其余发射器与逐源纹理绑定照常。
func TestR81bPRE2BadEmitterDiagnosedAndModelKept(t *testing.T) {
	second := strings.Index(r13ResourceFX, `ParticleEmitter2 "B"`)
	source := r13ResourceFX[:second] + strings.Replace(r13ResourceFX[second:], "LifeSpan 1,", "LifeSpan -1,", 1)
	i, _ := r3Importer(resourceMap{`models\fx.mdl`: []byte(source), `a.blp`: fixtureMips()})
	p := Profile{Path: `models\fx.mdl`}
	m, err := i.modelRequest(&p, true)
	if err != nil {
		t.Fatal("单个坏发射器拒了整个PRE2模型", err)
	}
	detail := r81Unsupported(m, "PRE2发射器停用")
	if m.PRE2 == nil || len(m.PRE2.DisabledEmitters()) != 1 || len(m.PRE2Textures) != 2 || !strings.Contains(detail, "PRE2#1") || !strings.Contains(detail, "寿命-1为负") || strings.Contains(detail, "PRE2#0") {
		t.Fatal("坏发射器停用诊断或其余绑定不符", m.Unsupported, len(m.PRE2Textures))
	}
}

package sceneimport

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR85bScriptSkyModel(t *testing.T) {
	for _, c := range []struct{ script, want string }{
		{`call SetSkyModel(null)` + "\n" + `call SetSkyModel( "Environment\\Sky\\BlizzardSky\\BlizzardSky.mdl" )`, `Environment\Sky\BlizzardSky\BlizzardSky.mdl`},
		{`call setskymodel("war3mapImported\\skyLight.mdx")`, `war3mapImported\skyLight.mdx`},
		{`call SetSkyModel(udg_sky)` + "\n" + `call SetDayNightModels("a","b")`, ``},
		{`function main takes nothing returns nothing` + "\n" + `endfunction`, ``},
	} {
		if got := scriptSkyModel([]byte(c.script)); got != c.want {
			t.Fatalf("%q→%q，期望%q", c.script, got, c.want)
		}
	}
}

const r85bImportSky = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,60000}, } }
Textures 1 { Bitmap { Image "SkyTex.blp", } }
Materials 1 { Material { Layer { FilterMode None, TwoSided, Unfogged, NoDepthTest, NoDepthSet, static TextureID 0, static Alpha 1, } } }
Geoset {
 Vertices 3 { {-100,-100,50}, {100,-100,50}, {0,100,50}, }
 Normals 3 { {0,0,-1}, {0,0,-1}, {0,0,-1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, }
 VertexGroup { 0,0,0, }
 Faces 1 3 { Triangles { {0,1,2}, } }
 Groups 1 1 { Matrices {0}, }
 MaterialID 0,
}
Bone "Root" { ObjectId 0, GeosetId 0, GeosetAnimId None, }
Light "Sun" { ObjectId 1, Directional, static Color {1,1,1}, static Intensity 1, static AmbColor {1,1,1}, static AmbIntensity 0.8, }
PivotPoints 2 { {0,0,0}, {0,0,0}, }
`

func TestR85bPrepareSky(t *testing.T) {
	prepare := func(script string) *Prepared {
		t.Helper()
		mapFiles, gameFiles := r8FullColdFiles()
		if script != "" {
			mapFiles["war3map.j"] = []byte(script)
		}
		gameFiles[`environment\sky\testsky\testsky.mdl`] = []byte(r85bImportSky)
		gameFiles[`skytex.tga`] = r2TGA(2, 2, bytes.Repeat([]byte{200, 120, 40, 255}, 4))
		mapPath := filepath.Join(t.TempDir(), "r85b.w3x")
		gameDir := t.TempDir()
		r8Archive(t, mapPath, mapFiles)
		r8Archive(t, filepath.Join(gameDir, "war3.mpq"), gameFiles)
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
		t.Cleanup(func() { doc.Close() })
		p, err := Prepare(context.Background(), doc, gameDir, nil)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	skyReason := func(p *Prepared) string {
		for _, u := range p.Unsupported {
			if u.TypeID == "Sky" {
				return u.Reason
			}
		}
		return ""
	}
	p := prepare(`call SetSkyModel(null)` + "\n" + `call SetSkyModel("Environment\\Sky\\TestSky\\TestSky.mdl")`)
	sky := p.Scene.Sky
	if sky == nil || !strings.EqualFold(strings.ReplaceAll(sky.Path, "/", `\`), `Environment\Sky\TestSky\TestSky.mdl`) || sky.Light == nil || sky.Clock != (mdx.DNCCompileConfig{ScaledAnimTime: 60, DayHours: 24}) || skyReason(p) != "" {
		t.Fatal("脚本字面量天空未按DNC节律准备", sky, skyReason(p))
	}
	info := sky.Model.Definition.Info()
	if info.MaterialDomain != mdx.ClassicMaterialGameD3D9 || info.NodeDomain != mdx.ClassicNodeLegacy || info.ScalarDomain != mdx.ClassicScalarLegacy || len(sky.Model.Textures) != 1 {
		t.Fatal("天空定义域或纹理绑定不对", info, sky.Model.Textures)
	}
	found := false
	for _, texture := range p.Scene.Textures {
		found = found || texture.Key == sky.Model.Textures[0].Texture && texture.ModelSampler && len(texture.Levels) != 0 && texture.Levels[0].Width == 2
	}
	if !found {
		t.Fatal("天空纹理未以模型采样合同进入场景纹理表")
	}
	// 引用不存在的模型：与原生加载失败同样不画，原因进Unsupported，开图继续。
	p = prepare(`call SetSkyModel("war3mapImported\\Missing.mdx")`)
	if p.Scene.Sky != nil || !strings.Contains(skyReason(p), "Missing") {
		t.Fatal("缺失天空模型未记原因", skyReason(p))
	}
	// 无脚本：原生未设天空，不画也不记原因。
	p = prepare("")
	if p.Scene.Sky != nil || skyReason(p) != "" {
		t.Fatal("无脚本却出现天空或原因")
	}
}

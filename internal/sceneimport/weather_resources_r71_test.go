package sceneimport

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/weather"
)

type r71SceneOracle struct {
	SchemaVersion   int
	Policy, Version string
	Source          struct {
		WeatherSlkText string
		Textures       []struct{ Path, TGABase64 string }
	}
}

func r71SceneExpected(t *testing.T) r71SceneOracle {
	t.Helper()
	body, err := os.ReadFile(os.Getenv("TERRAIN_V3_R71_EXPECTED_PATH"))
	if err != nil {
		t.Fatal(err)
	}
	var o r71SceneOracle
	if err = json.Unmarshal(body, &o); err != nil || o.SchemaVersion != 1 || o.Policy != "r71-native-weather-independent-r0" || o.Version != "0.17.45" || len(o.Source.Textures) != 3 {
		t.Fatal("R71唯一事前输入身份不符", err)
	}
	return o
}

func r71SceneFixture(t *testing.T) (*editdoc.Document, *Prepared, *PolicyHolder) {
	t.Helper()
	o := r71SceneExpected(t)
	m, g := r8FullColdFiles()
	m[`TerrainArt\Weather.slk`] = []byte(o.Source.WeatherSlkText)
	// 地图命中优先，客户端同名坏正文不能被实际消费。
	g[`TerrainArt\Weather.slk`] = []byte("此客户端表不得参与地图覆盖")
	for _, texture := range o.Source.Textures {
		body, e := base64.StdEncoding.DecodeString(texture.TGABase64)
		if e != nil {
			t.Fatal(e)
		}
		g[texture.Path] = body
	}
	game := t.TempDir()
	mapPath := filepath.Join(t.TempDir(), "r71-weather.w3x")
	r8Archive(t, filepath.Join(game, "war3.mpq"), g)
	r8Archive(t, mapPath, m)
	return r70SceneOpen(t, mapPath, game)
}

type r71SceneHeight struct {
	state *cliff.State
	width uint32
}

func (v r71SceneHeight) HeightAt(u, w uint32) (float32, error) {
	p, e := v.state.Point(cliff.PointID(u + w*v.width))
	return p.Position[2], e
}

func TestR71SceneImportWeatherResources(t *testing.T) {
	t.Run("selected_rows_texture_sources_and_reuse", func(t *testing.T) {
		doc, p, _ := r71SceneFixture(t)
		before, e := doc.ReadOriginalMember("war3map.w3i")
		if e != nil {
			t.Fatal(e)
		}
		id := weather.EffectID{'R', 'A', '7', '1'}
		add, e := PrepareWeatherResources(context.Background(), doc, p, []weather.CreationNeed{{Grid: 0, Effect: id}, {Grid: 1, Effect: id}}, 0)
		if e != nil || len(add.Bindings) != 1 || add.Catalog.Profile(id) == nil || len(add.Catalog.Sources()) != 2 {
			t.Fatal("真实新建需求没有按profile去重或来源未闭", e)
		}
		if add.Catalog.Sources()[0].Path == "" || add.Catalog.tableSource.Source != "map" {
			t.Fatal("Weather.slk实际来源没有保留地图优先")
		}
		next := *p
		next.Weather = add.Catalog
		next.GameDir = filepath.Join(t.TempDir(), "明确不存在的客户端")
		reused, e := PrepareWeatherResources(context.Background(), doc, &next, nil, 0)
		if e != nil || len(reused.Bindings) != 0 || reused.Catalog.Profile(id) != add.Catalog.Profile(id) {
			t.Fatal("类别复用重新读取未消费资源", e)
		}
		after, e := doc.ReadOriginalMember("war3map.w3i")
		if e != nil || !bytes.Equal(before, after) {
			t.Fatal("天气资源准备改变作者天气正文", e)
		}
	})
	t.Run("native_scope_and_original_levels", func(t *testing.T) {
		doc, p, _ := r71SceneFixture(t)
		id := weather.EffectID{'S', 'N', '7', '1'}
		add, e := PrepareWeatherResources(context.Background(), doc, p, []weather.CreationNeed{{Effect: id}}, 1)
		if e != nil || len(add.Bindings) != 1 {
			t.Fatal(e)
		}
		b := add.Bindings[0]
		if b.IsBLP || b.RelativeQuality != 1 || b.SourceMip != 0 || b.Texture.NativeSamplerFlags != 14 || len(b.Texture.Levels) != 3 || b.Texture.Levels[0].Width != 4 || b.Texture.Levels[0].Height != 2 || b.Texture.Levels[2].Width != 1 || b.Texture.Levels[2].Height != 1 {
			t.Fatal("TGA原级/连续生成/质量交接被水512或预选级替换")
		}
		scope := weather.Scope{Stamp: weather.Stamp{DocID: p.Scene.DocID, Revision: p.Scene.Revision}, Bounds: weather.RectNative{0, 0, 512, 512}, NativeOrigin: [2]float32{}, MaxU: 4, MaxV: 4, Heights: r71SceneHeight{p.Cliffs.State, 5}}
		s, e := weather.New(scope, 0)
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		needs, e := s.DescribeAdd(weather.RectNative{16, 32, 64, 96}, id)
		if e != nil || len(needs) != 1 || needs[0].Grid != 0 {
			t.Fatal("真实Native四槽或作用域错误", needs, e)
		}
		bad, game := r3Importer(resourceMap{})
		game.files = resourceMap{`x.tga`: []byte("坏TGA"), `x.blp`: []byte("不能回退")}
		if _, e = bad.weatherTexture("x", 0); e == nil || game.reads != 1 {
			t.Fatal("坏TGA被降格缺失后尝试BLP", e, game.reads)
		}
		// 四块原级之和为16；1×1须从原4×4生成，不能递归累积2×2整数截断。
		pixels := make([]byte, 4*4*4)
		for n := 3; n < len(pixels); n += 4 {
			pixels[n] = 255
		}
		for n, value := range []byte{3, 3, 3, 7} {
			x, y := (n%2)*2, (n/2)*2
			pixels[(y*4+x)*4] = value
		}
		clientDir := t.TempDir()
		r8Archive(t, filepath.Join(clientDir, "war3.mpq"), resourceMap{"r71-mip.tga": r2TGA(4, 4, pixels)})
		client, e := gamedata.Open(clientDir)
		if e != nil {
			t.Fatal(e)
		}
		defer client.Close()
		actual := &importer{ctx: context.Background(), doc: resourceMap{}, game: client}
		mips, e := actual.weatherTexture("r71-mip", 0)
		if e != nil || len(mips.Texture.Levels) != 3 || !bytes.Equal(mips.Texture.Levels[2].Pixels, []byte{1, 0, 0, 255}) || actual.source("r71-mip.tga").Source == "" || actual.source("r71-mip.tga").Source == "map" {
			t.Fatal("真实客户端原级被递归降采样或来源未入账", e)
		}
	})
	t.Run("warm_catalog_and_cold_reload", func(t *testing.T) {
		doc, p, holder := r71SceneFixture(t)
		id := weather.EffectID{'R', 'A', '7', '1'}
		add, e := PrepareWeatherResources(context.Background(), doc, p, []weather.CreationNeed{{Effect: id}}, 0)
		if e != nil {
			t.Fatal(e)
		}
		p.Weather = add.Catalog
		if e = holder.Publish(p.Manifest); e != nil {
			t.Fatal(e)
		}
		if e = doc.BindNativePoints(p.Scene.DocID, p.Scene.Revision, p.Scene.NativePoints); e != nil {
			t.Fatal(e)
		}
		if e = doc.BindPathingRules(p.PathingRules); e != nil {
			t.Fatal(e)
		}
		fresh, e := PrepareRecovery(context.Background(), doc, p)
		if e != nil || !SameResources(p, fresh) || fresh.Weather != p.Weather {
			t.Fatal("同Doc恢复未保实际天气来源目录", e)
		}
		coldDoc, cold, _ := r70SceneOpen(t, doc.State().SourcePath, p.GameDir)
		if cold.Scene.DocID == p.Scene.DocID || cold.Weather != nil {
			t.Fatal("新Doc冷建伪造运行输入或沿用暖目录")
		}
		again, e := PrepareWeatherResources(context.Background(), coldDoc, cold, []weather.CreationNeed{{Effect: id}}, 0)
		if e != nil || !sameWeatherResources(p.Weather, again.Catalog) {
			t.Fatal("新Doc明确重放没读回同一实际资源", e)
		}
		if len(p.Weather.Retain(nil).Bindings()) != 0 || len(p.Weather.Bindings()) != 1 {
			t.Fatal("末引用退出污染原不可变资源目录")
		}
	})
}

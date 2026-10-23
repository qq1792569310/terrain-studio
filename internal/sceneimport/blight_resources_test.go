package sceneimport

import (
	"context"
	"errors"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
)

func r7BlightProfile() render.BlightProfile {
	return render.DefaultBlightProfile(render.DefaultGroundProfile())
}

type r7BlightReadMap struct {
	*r6CliffMap
	fail map[string]error
}
type r7BlightDriftGame struct{ *r6CliffGame }

func (g *r7BlightDriftGame) ReadSource(name string) ([]byte, string, error) {
	raw, _, e := g.resourceGame.ReadSource(name)
	return raw, "client/changed.mpq", e
}

func (m *r7BlightReadMap) ReadOriginalMember(name string) ([]byte, error) {
	if e := m.fail[normalizedResource(name)]; e != nil {
		m.reads = append(m.reads, normalizedResource(name))
		return nil, e
	}
	return m.r6CliffMap.ReadOriginalMember(name)
}

func TestR7BlightTileSetFieldOneAndEmptyPath(t *testing.T) {
	for _, tc := range []struct{ raw, state, value string }{{"[TileSets]\nL=WESTRING_NAME,TerrainArt\\Blight\\Lords_Blight\n", "value", `TerrainArt\Blight\Lords_Blight`}, {"[TileSets]\nL=Name,\"123\"\n", "value", "123"}, {"[Other]\nL=Name,path\n", "missing-section", ""}, {"[TileSets]\nX=Name,path\n", "missing-key", ""}, {"[TileSets]\nL=Name\n", "missing-field", ""}, {"[TileSets]\nL=Name,\n", "empty", ""}} {
		f, e := blightTileSetField([]byte(tc.raw), 'L', ResourceSource{Source: "map", SHA256: "actual"})
		if e != nil || f.Index != 1 || f.State != tc.state || f.Value != tc.value || f.Resource.SHA256 != "actual" {
			t.Fatal(f, e)
		}
	}
	for _, raw := range []string{"[TileSets]\nL=x,path\nBAD\n", "[TileSets]\nL=x,WESTRING_PATH\n", "[TileSets]\nL=x,\"unterminated\n", "[TileSets]\nL=x,a\x00b\n"} {
		if _, e := blightTileSetField([]byte(raw), 'L', ResourceSource{}); e == nil {
			t.Fatal("坏配置/未解析值被默认", raw)
		}
	}
	f, e := blightTileSetField([]byte("[TileSets]\nL=name,"+strings.Repeat("a", 300)), 'L', ResourceSource{})
	if e != nil || len(f.Value) != 259 {
		t.Fatal("未按原byte缓冲有界", f, e)
	}
	i, m, _ := r6CliffImporter(nil)
	got, _, e := i.loadBlight("", r7BlightProfile(), newCliffBudget(1<<20))
	if e != nil || len(got.Attempts) != 2 || got.Attempts[0].Candidate != ".tga" || got.Attempts[1].Candidate != ".blp" || len(m.probes) != 2 {
		t.Fatal("空字段没有实际suffix候选", got, e)
	}
}
func TestR7BlightSuffixFailureDiagnosticsAndNativeNull(t *testing.T) {
	bad := errors.New("地图CRC坏读")
	i, m, g := r6CliffImporter(resourceMap{"x.tga": []byte("占位"), "x.blp": r5WaterBLP(2, 2)})
	i.doc = &r7BlightReadMap{r6CliffMap: m, fail: map[string]error{"x.tga": bad}}
	g.files = resourceMap{"x.tga": r5WaterTGA(2, 2, []byte{0, 255, 0, 255})}
	got, _, e := i.loadBlight("x", r7BlightProfile(), newCliffBudget(1<<20))
	if e != nil || got.Selected != "x.blp" || got.Attempts[0].Stage != BlightBadRead || got.Attempts[0].Source.Source != "map" || got.Attempts[0].Source.SHA256 != "" || g.reads != 0 {
		t.Fatal("坏最高源换同suffix低源或丢诊断", got, e)
	}
	i, _, _ = r6CliffImporter(resourceMap{"x.tga": []byte("坏容器")})
	got, levels, e := i.loadBlight("x", r7BlightProfile(), newCliffBudget(1<<20))
	if e != nil || got.Outcome != render.BlightNativeNullFallback || got.NativeObjectPresent || got.Extended || got.Binding.NativeSamplerFlags != 0x80ff0001 || got.Attempts[0].Stage != BlightBadDecode || got.Attempts[0].Source.SHA256 == "" || len(levels) != 1 || levels[0].Width != 8 {
		t.Fatal("全NULL分型/原stock错误", got, e)
	}
	for n := 0; n < len(levels[0].Pixels); n += 4 {
		p := levels[0].Pixels[n : n+4]
		if p[0] != 255 || p[1] != 0 || p[2] != 0 || p[3] != 128 {
			t.Fatal("NULL套用了水或崖颜色", p)
		}
	}
}
func TestR7BlightSelectedObjectDoesNotRechooseSource(t *testing.T) {
	i, m, _ := r6CliffImporter(resourceMap{"x.tga": r5WaterTGA(4, 4, []byte{2, 3, 4, 255}), "x_mip1.tga": r5WaterTGA(1, 1, []byte{1, 2, 3, 4}), "x.blp": r5WaterBLP(4, 4)})
	_, _, e := i.loadBlight("x", r7BlightProfile(), newCliffBudget(1<<20))
	var cold *BlightColdError
	if !errors.As(e, &cold) || cold.Selected != "x.tga" || cold.Stage != "external-decode" || cold.Source.Path != "x_mip1.tga" || cold.Source.SHA256 == "" || len(cold.Attempts) != 1 || cold.Attempts[0].Stage != BlightConstructorSelected {
		t.Fatal("锁源后失败改选", e)
	}
	for _, name := range m.reads {
		if name == "x.blp" {
			t.Fatal("锁源后读了BLP")
		}
	}
	i, _, g := r6CliffImporter(nil)
	g.presenceError = errors.New("目录查询坏")
	if _, _, e = i.loadBlight("x", r7BlightProfile(), newCliffBudget(1<<20)); !errors.Is(e, errBlightSourceIdentity) {
		t.Fatal("查询坏被NULL掩盖", e)
	}
	i, _, _ = r6CliffImporter(nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	i.ctx = ctx
	if _, _, e = i.loadBlight("x", r7BlightProfile(), newCliffBudget(1<<20)); !errors.Is(e, context.Canceled) {
		t.Fatal("取消被NULL掩盖", e)
	}
	i, _, g = r6CliffImporter(nil)
	g.files = resourceMap{"x.tga": r5WaterTGA(1, 1, []byte{1, 2, 3, 4})}
	i.game = &r7BlightDriftGame{g}
	if _, _, e = i.loadBlight("x", r7BlightProfile(), newCliffBudget(1<<20)); !errors.Is(e, errBlightSourceIdentity) {
		t.Fatal("来源漂移被下一suffix/stock掩盖", e)
	}
	i, _, _ = r6CliffImporter(resourceMap{"x.tga": r5WaterTGA(1, 1, []byte{9, 8, 7, 6})})
	i.record("x.tga", "map", r5WaterTGA(1, 1, []byte{1, 2, 3, 4}))
	old := i.source("x.tga")
	if _, _, e = i.loadBlight("x", r7BlightProfile(), newCliffBudget(1<<20)); !errors.Is(e, errBlightSourceIdentity) || i.source("x.tga") != old {
		t.Fatal("同冷目录源字节漂移被覆盖或改选", e)
	}
}

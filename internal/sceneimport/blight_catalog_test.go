package sceneimport

import (
	"bytes"
	"errors"
	"math"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/slk"
)

func TestR7BlightCatalogLogicalIdentity(t *testing.T) {
	var manifests [2]BlightManifest
	for n, name := range []string{"x", "y"} {
		i, _, _ := r6CliffImporter(resourceMap{name + ".tga": r5WaterTGA(1, 1, []byte{1, 2, 3, 255})})
		m, levels, e := i.loadBlight(name, r7BlightProfile(), newCliffBudget(1<<20))
		if e != nil {
			t.Fatal(e)
		}
		m.Binding.Texture = blightPhysicalKey(levels, 14)
		m.Binding.SourceKey = i.blightSourceKey(m)
		manifests[n] = m
	}
	if manifests[0].Binding.Texture != manifests[1].Binding.Texture || manifests[0].Binding.SourceKey == manifests[1].Binding.SourceKey {
		t.Fatal("同RGBA未共享物理正文或误合逻辑来源")
	}
	a := &Prepared{Blight: &PreparedBlight{CatalogHash: blightCatalogIdentity(manifests[0])}}
	b := &Prepared{Blight: &PreparedBlight{CatalogHash: blightCatalogIdentity(manifests[0])}}
	a.Scene.Environment = render.EnvironmentState{Revision: 1, ShowBlight: true}
	b.Scene.Environment = render.EnvironmentState{Revision: 2, ShowBlight: false}
	if !SameResources(a, b) {
		t.Fatal("视觉状态污染资源比较")
	}
	m := manifests[0]
	m.Extended = !m.Extended
	b.Blight.CatalogHash = blightCatalogIdentity(m)
	if SameResources(a, b) {
		t.Fatal("mode未纳目录身份")
	}
	for _, change := range []func(*BlightManifest){func(m *BlightManifest) { m.Binding.NativeSamplerFlags++ }, func(m *BlightManifest) { m.Profile.LODBiasBits++ }, func(m *BlightManifest) { m.Profile.FragmentShaderSHA[0]++ }, func(m *BlightManifest) { m.Field.State = "empty" }} {
		m := manifests[0]
		change(&m)
		if blightCatalogIdentity(m) == a.Blight.CatalogHash {
			t.Fatal("关键输入未纳身份")
		}
	}
}
func TestR7BlightBudgetPreflightAtomicity(t *testing.T) {
	var increment uint64
	for _, tc := range []struct {
		name   string
		marked bool
		quads  uint64
	}{{"全格达到真实cell上限", true, 16}, {"有点零quad仍完整准备", false, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			i, p, b := r7BlightColdFixture(t, tc.marked)
			before := bytes.Clone(p.GroundBytes)
			surface := p.Cliffs.State
			if e := i.prepareBlight(p, b, nil); e != nil {
				t.Fatal("实际冷准备拒绝有效布局", e)
			}
			if p.Blight == nil || p.Scene.Blight == nil || p.Blight.State == nil || p.Scene.Blight.State != p.Blight.State || p.Blight.State.Cost().QuadCount != tc.quads {
				t.Fatal("实际冷准备未安装完整非空/空态", p.Blight, p.Scene.Blight)
			}
			info := p.Blight.State.Info()
			if info.SurfaceKey != surface.Info().Key || info.LayoutKey != surface.Info().LayoutKey || info.GroundStamp != surface.Info().GroundStamp || p.Cliffs.State != surface {
				t.Fatal("荒芜脱离同份R6布局或改动基底")
			}
			if p.Blight.Manifest.Outcome != render.BlightOrdinary || !p.Blight.Manifest.NativeObjectPresent || p.Blight.Manifest.Selected != "x.tga" || p.Blight.Manifest.Binding.NativeSamplerFlags != 14 || !p.Scene.Environment.ShowBlight {
				t.Fatal("真实冷准备丢资源分型、选中源或冷显示")
			}
			if !bytes.Equal(before, p.GroundBytes) || !bytes.Equal(before, p.Terrain.Points) || p.Scene.Revision != 1 {
				t.Fatal("实际冷准备改变作者原7B或版本")
			}
			for n, point := range p.Scene.Terrain.Points {
				if !bytes.Equal(point[:], before[n*7:n*7+7]) {
					t.Fatal("实际冷准备改变作者点", n)
				}
			}
			if p.Blight.CatalogIncrementBytes == 0 || p.Cliffs.CatalogBytes != b.budget.limit-b.budget.remaining || p.Scene.Cliffs.ColdCatalogBytes != p.Cliffs.CatalogBytes || p.Scene.Cliffs.Key != p.Cliffs.CatalogHash {
				t.Fatal("R6/R7联合目录没有按真实准备发布")
			}
			if tc.marked {
				increment = p.Blight.CatalogIncrementBytes
			}
		})
	}
	if increment == 0 {
		t.Fatal("没有取得有效完整冷准备的目录账")
	}
	for _, tc := range []struct {
		name string
		less uint64
	}{{"联合目录恰好容纳", 0}, {"联合目录差一字节", 1}} {
		t.Run(tc.name, func(t *testing.T) {
			i, p, b := r7BlightColdFixture(t, true)
			before := bytes.Clone(p.GroundBytes)
			catalog, directory, textureCount := p.Cliffs.CatalogHash, p.Cliffs.CatalogBytes, len(i.textures)
			remaining := increment - tc.less
			b.budget.limit -= b.budget.remaining - remaining
			b.budget.remaining = remaining
			err := i.prepareBlight(p, b, nil)
			if tc.less == 0 {
				if err != nil || p.Blight == nil || p.Blight.State.Cost().QuadCount != 16 || b.budget.remaining != 0 {
					t.Fatal("恰好预算未通过真实冷入口", err)
				}
				return
			}
			var budget *CliffBudgetError
			if !errors.As(err, &budget) || p.Blight != nil || p.Scene.Blight != nil || len(i.textures) != textureCount || p.Cliffs.CatalogHash != catalog || p.Cliffs.CatalogBytes != directory || p.Scene.Cliffs.Key != catalog || p.Scene.Cliffs.ColdCatalogBytes != directory || p.Scene.Environment.ShowBlight || !bytes.Equal(before, p.GroundBytes) || !bytes.Equal(before, p.Terrain.Points) {
				t.Fatal("真实冷入口超额发布半资源/目录或改变作者", err)
			}
		})
	}
	t.Run("拒绝canonical与真实布局不符", func(t *testing.T) {
		i, p, b := r7BlightColdFixture(t, true)
		catalog, directory, textureCount := p.Cliffs.CatalogHash, p.Cliffs.CatalogBytes, len(i.textures)
		p.Scene.Terrain.Points = p.Scene.Terrain.Points[:24]
		err := i.prepareBlight(p, b, nil)
		var cold *BlightColdError
		if !errors.As(err, &cold) || cold.Stage != "estimate" || p.Blight != nil || p.Scene.Blight != nil || len(i.textures) != textureCount || p.Cliffs.CatalogHash != catalog || p.Cliffs.CatalogBytes != directory || p.Scene.Cliffs.Key != catalog || p.Scene.Cliffs.ColdCatalogBytes != directory || p.Scene.Environment.ShowBlight {
			t.Fatal("不一致canonical被接纳或发布半态", err)
		}
	})
	i, m, _ := r6CliffImporter(resourceMap{"x.tga": r5WaterTGA(2, 2, []byte{1, 2, 3, 255})})
	b := newCliffBudget(0)
	started := 0
	b.started = func(string) { started++ }
	_, _, e := i.loadBlight("x", r7BlightProfile(), b)
	var budget *CliffBudgetError
	if !errors.As(e, &budget) || started != 0 || len(m.probes) != 0 || len(i.textures) != 0 {
		t.Fatal("预算在I/O/解码后才拒绝", e)
	}
	if _, e = blightJointInstanceBytes(cliff.Cost{}, blight.Cost{VertexCount: math.MaxUint64}); e == nil {
		t.Fatal("联合乘法溢出未拒绝")
	}
	if _, e = blightJointInstanceBytes(cliff.Cost{OwnedBytes: math.MaxUint64}, blight.Cost{OwnedBytes: 1}); e == nil {
		t.Fatal("联合加法溢出未拒绝")
	}
	cost, e := blightJointInstanceBytes(cliff.Cost{OwnedBytes: 100, ExportBytes: 20}, blight.Cost{OwnedBytes: 40, ExportBytes: 8, VertexCount: 4, IndexCount: 6})
	if e != nil || cost != 624 {
		t.Fatal("共享Surface重复计费或stride错误", cost, e)
	}
}

// 先走真实R6冷准备，再由被测入口读取字段、构造资源、编译并安装荒芜。
func r7BlightColdFixture(t *testing.T, marked bool) (*importer, *Prepared, *cliffBuilder) {
	t.Helper()
	p := r6CliffPrepared()
	p.Terrain.MainTileset = 'L'
	if marked {
		for n := range p.Scene.Terrain.Points {
			p.Scene.Terrain.Points[n][4] = 0x20
			p.Terrain.Points[n*7+4] = 0x20
			p.GroundBytes[n*7+4] = 0x20
		}
	}
	// 普通ground采用四行四列atlas；独立荒芜样本x.tga仍可为1×1。
	// 共享mock只规范查询名，夹具字典也必须直接保存小写反斜线键。
	files := resourceMap{
		"war3map.w3e":          bytes.Clone(p.GroundBytes),
		`ui\worldeditdata.txt`: []byte("[TileSets]\nL=名称,x\n"),
		`grounddir\ground.tga`: r5WaterTGA(4, 4, []byte{1, 2, 3, 255}),
		"x.tga":                r5WaterTGA(1, 1, []byte{4, 5, 6, 255}),
	}
	for name := range files {
		if name != normalizedResource(name) {
			t.Fatalf("冷准备夹具资源键未规范化：%q", name)
		}
	}
	i, _, _ := r6CliffImporter(files)
	b, e := newCliffBuilder(i, p, 1<<20)
	if e != nil {
		t.Fatal(e)
	}
	ground, object, e := b.ground(p.Terrain.GroundIDs[0], "grounddir", "ground")
	if e != nil {
		t.Fatal(e)
	}
	p.Scene.Ground = append(p.Scene.Ground, ground)
	b.baseGroundObjects = append(b.baseGroundObjects, object)
	if e = i.prepareCliffs(p, &slk.Table{}, b, nil); e != nil {
		t.Fatal(e)
	}
	return i, p, b
}

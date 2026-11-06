package sceneimport

import (
	"bytes"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/water"
)

func TestR7BlightCatalogLogicalIdentity(t *testing.T) {
	var manifests [2]BlightManifest
	for n, name := range []string{"x", "y"} {
		i, _, _ := r6CliffImporter(resourceMap{name + ".tga": r5WaterTGA(1, 1, []byte{1, 2, 3, 255})})
		m, levels, e := i.loadBlight(name, r7BlightProfile(), &terrainPreparation{})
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
func TestBlightResourceIdentityAndAtomicity(t *testing.T) {
	t.Run("同Native唯一读取及所需已知位", func(t *testing.T) {
		for _, logical := range []bool{false, true} {
			for _, requiredUnknown := range []bool{false, true} {
				i, p, b := r7BlightColdFixture(t, true, true, logical)
				before := bytes.Clone(p.GroundBytes)
				// 作者dense镜像故意相反；Blight应只读同一真实Native中的旗。
				for n := range p.Scene.Terrain.Points {
					p.Scene.Terrain.Points[n][4] &^= 0x20
				}
				native := p.Scene.NativePoints
				record, err := native.Record(0)
				if err != nil {
					t.Fatal(err)
				}
				after := record
				if requiredUnknown {
					after.KnownMask[3] &^= 4
				} else {
					after.KnownMask[3] &^= 0x80
				}
				patch, err := native.Apply([]water.NativePointWrite{{Before: record, After: after}}, water.NativePointLimits{MaxOwnedBytes: 1 << 20, MaxWorkSteps: 10000})
				if err != nil {
					t.Fatal(err)
				}
				stamp := p.Cliffs.State.Info().GroundStamp
				update, err := cliff.HeightUpdate(p.Cliffs.State, cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, Ground: p.Cliffs.Ground, View: water.GroundView{Width: 5, Height: 5, Native: patch.Next, Deformation: water.GroundDeformationInactive}}, Next: stamp, Limits: cliff.Limits{MaxOwnedBytes: 1 << 20, MaxExportBytes: 1 << 20}})
				if err != nil {
					t.Fatal(err)
				}
				p.Scene.NativePoints, p.Cliffs.State, p.Scene.Cliffs.State = patch.Next, update.Next, update.Next
				err = i.prepareBlight(p, b, nil)
				if requiredUnknown {
					if !errors.Is(err, water.ErrNativePointUnknown) || p.Blight != nil || p.Scene.Blight != nil {
						t.Fatal("必需Unknown未原样拒绝或错误发布", err)
					}
				} else {
					want := uint64(16)
					if logical {
						want = 0
					}
					if err != nil || p.Blight == nil || p.Blight.State == nil || p.Blight.State.Cost().QuadCount != want {
						t.Fatal("无关Unknown或相反dense污染唯一Native读取", logical, err)
					}
					// 普通CompileCold按既有合同Clone Surface头，逻辑冷口直借；两者都保同值及同Native。
					root := p.Blight.State.SurfaceRoot()
					if root == nil || root.Info() != update.Next.Info() || root.NativePoints() != patch.Next || logical && root != update.Next {
						t.Fatal("荒芜未持有同一已知位/运行根或逻辑冷口改了借用身份", logical)
					}
				}
				if p.Scene.NativePoints != patch.Next || p.Cliffs.State.NativePoints() != patch.Next || !bytes.Equal(before, p.GroundBytes) {
					t.Fatal("荒芜冷准备重造Native或改变作者")
				}
			}
		}
	})
	t.Run("Native错根与单侧nil在读取前拒绝", func(t *testing.T) {
		for _, mode := range []string{"scene-nil", "surface-nil", "different-key", "different-source"} {
			i, p, b := r7BlightColdFixture(t, true, mode != "surface-nil")
			old := p.Scene.NativePoints
			switch mode {
			case "scene-nil":
				p.Scene.NativePoints = nil
			case "surface-nil":
				p.Scene.NativePoints = mustR7Native(t, p, cliff.Key{91})
			case "different-key":
				r, _ := old.Record(0)
				a := r
				a.Words[4] ^= 1
				n, err := old.Apply([]water.NativePointWrite{{Before: r, After: a}}, water.NativePointLimits{MaxOwnedBytes: 1 << 20, MaxWorkSteps: 10000})
				if err != nil {
					t.Fatal(err)
				}
				p.Scene.NativePoints = n.Next
			case "different-source":
				p.Scene.NativePoints = mustR7Native(t, p, cliff.Key{92})
			}
			reads := len(i.doc.(*r6CliffMap).reads)
			err := i.prepareBlight(p, b, nil)
			if !errors.Is(err, render.ErrConflict) || len(i.doc.(*r6CliffMap).reads) != reads || p.Blight != nil || p.Scene.Blight != nil {
				t.Fatal("错Native未在冷读取前拒绝", mode, err)
			}
		}
	})
	t.Run("Native构造不改变资源目录身份", func(t *testing.T) {
		var catalog render.AssetKey
		for n, native := range []bool{false, true} {
			i, p, b := r7BlightColdFixture(t, true, native)
			if err := i.prepareBlight(p, b, nil); err != nil {
				t.Fatal(err)
			}
			if native && (p.Scene.NativePoints == nil || p.Cliffs.State.NativePoints() != p.Scene.NativePoints) {
				t.Fatal("真实Native根脱离Surface")
			}
			if n == 0 {
				catalog = p.Cliffs.CatalogHash
			} else if p.Cliffs.CatalogHash != catalog {
				t.Fatal("同源目录受Native构造方式污染")
			}
		}
	})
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
			if p.Scene.Cliffs.Key != p.Cliffs.CatalogHash {
				t.Fatal("联合目录身份未保全")
			}
		})
	}
	t.Run("拒绝canonical与真实布局不符", func(t *testing.T) {
		i, p, b := r7BlightColdFixture(t, true)
		catalog, textureCount := p.Cliffs.CatalogHash, len(i.textures)
		p.Scene.Terrain.Points = p.Scene.Terrain.Points[:24]
		err := i.prepareBlight(p, b, nil)
		var cold *BlightColdError
		if !errors.As(err, &cold) || cold.Stage != "compile" || p.Blight != nil || p.Scene.Blight != nil || len(i.textures) != textureCount || p.Cliffs.CatalogHash != catalog || p.Scene.Cliffs.Key != catalog || p.Scene.Environment.ShowBlight {
			t.Fatal("不一致canonical被接纳或发布半态", err)
		}
	})

}

// 先走真实R6冷准备，再由被测入口读取字段、构造资源、编译并安装荒芜。
func r7BlightColdFixture(t *testing.T, marked bool, native ...bool) (*importer, *Prepared, *cliffBuilder) {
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
	b, e := newCliffBuilder(i, p)
	if e != nil {
		t.Fatal(e)
	}
	if len(native) > 0 && native[0] {
		if e = i.prepareNativePoints(p); e != nil {
			t.Fatal(e)
		}
	}
	if len(native) > 1 && native[1] {
		i.logicalCold, i.topologyDisabled = true, true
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

// 只为错来源/单侧nil合同生成显式不同输入，不修改既有原生根。
func mustR7Native(t *testing.T, p *Prepared, source cliff.Key) *water.NativePointView {
	t.Helper()
	n, err := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: [32]byte(source), Width: 5, Height: 5, GroundCount: 1, DiskPoints: p.Scene.Terrain.Points, Limits: water.NativePointLimits{MaxOwnedBytes: 1 << 20, MaxWorkSteps: 10000}})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

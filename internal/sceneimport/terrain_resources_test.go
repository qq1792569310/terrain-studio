package sceneimport

import (
	"bytes"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/war3/slk"
)

func TestTerrainResourcesDecodeWithoutByteCredit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files resourceMap
	}{
		{"生成尾级", nil},
		{"外挂尾级", resourceMap{"test_mip1.tga": r5WaterTGA(1, 1, []byte{7, 8, 9, 255})}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, _, _ := r6CliffImporter(tc.files)
			levels, sources, err := i.cliffTextureLevels("test.tga", r5WaterTGA(2, 2, []byte{1, 2, 3, 255}), nil, false)
			if err != nil || len(levels) != 2 || len(sources) != 2 || len(levels[0].Pixels) != 16 || len(levels[1].Pixels) != 4 {
				t.Fatal("合法纹理无需字节信用即可完整解码", err)
			}
		})
	}
	b, _, _ := r6CliffBuilder(t, nil)
	if _, err := b.stock(2, false); err != nil || len(b.importer.textures) != 1 || len(b.manifest.Objects) != 1 {
		t.Fatal("合法stock未完整登记", err)
	}
	const modelPath = `doodads\terrain\cliffs\cliffsaaab1.mdx`
	source := r6TerrainModel()
	builder, _, _ := r6CliffBuilder(t, resourceMap{modelPath: source, `doodads\terrain\cliffs\cliffsaaab0.mdx`: source})
	plan, rows := r6CliffPlan(t)
	selected, _, err := builder.importer.cliffSelect(plan, rows)
	if err != nil {
		t.Fatal(err)
	}
	resources, err := builder.models(selected, &cliffCatalog{})
	if err != nil || len(resources.Models) != 1 || len(resources.Textures) != 2 {
		t.Fatal("合法崖模型未完整准备", err)
	}
}

func TestTerrainResourcesKeepFailedDecodeAtomic(t *testing.T) {
	const model = `doodads\terrain\cliffs\cliffsaaab0.mdx`
	files := resourceMap{model: r6TerrainModel(), "a.tga": r5WaterTGA(1, 1, []byte{1, 2, 3, 255}), "b.tga": r5WaterTGA(1, 1, []byte{4, 5, 6, 255})[:18], `terrainart\clifftypes.slk`: r6CliffRows(), "war3map.w3e": []byte("fixture原W3E来源身份")}
	b, _, _ := r6CliffBuilder(t, files)
	p := b.prepared
	p.Scene.Terrain.Points[0][6] = 3
	p.Terrain.Points[6] = 3
	p.GroundBytes[6] = 3
	err := b.importer.prepareCliffs(p, &slk.Table{}, b, nil)
	var cold *CliffColdError
	if !errors.As(err, &cold) || p.Cliffs != nil || p.Scene.Cliffs != nil || len(b.importer.textures) != 1 {
		t.Fatal("第二资源坏像素仍须拒绝发布，保第一资源事实", err, len(b.importer.textures))
	}
	if !bytes.Equal(files["b.tga"], r5WaterTGA(1, 1, []byte{4, 5, 6, 255})[:18]) {
		t.Fatal("坏资源输入被改写")
	}
	// 完整原palette大于512仍保留，不因未使用尾项缺行而强读资源。
	p = r6CliffPrepared()
	p.Terrain.CliffIDs = make([][4]byte, 513)
	for n := range p.Terrain.CliffIDs {
		p.Terrain.CliffIDs[n] = [4]byte{'B', 'A', 'D', '!'}
	}
	i, _, _ := r6CliffImporter(resourceMap{"war3map.w3e": []byte("原source"), `grounddir\ground.tga`: r5WaterTGA(4, 4, []byte{1, 2, 3, 255})})
	large, err := newCliffBuilder(i, p)
	if err != nil {
		t.Fatal(err)
	}
	ground, object, err := large.ground(p.Terrain.GroundIDs[0], "grounddir", "ground")
	if err != nil {
		t.Fatal(err)
	}
	p.Scene.Ground = append(p.Scene.Ground, ground)
	large.baseGroundObjects = append(large.baseGroundObjects, object)
	if err = i.prepareCliffs(p, &slk.Table{}, large, nil); err != nil || len(p.Cliffs.Manifest.CliffIDs) != 513 || len(p.Cliffs.Manifest.Models) != 0 || p.Scene.Cliffs.Key != p.Cliffs.CatalogHash {
		t.Fatal("未用尾palette截断、强读或目录身份不符", err)
	}
}

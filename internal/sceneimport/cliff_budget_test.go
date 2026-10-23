package sceneimport

import (
	"errors"
	"math"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/slk"
)

func TestR6SceneImportCliffBudgetPrecedesDecodeCloneAndRegister(t *testing.T) {
	for _, tc := range []struct {
		name, stage string
		limit       uint64
		files       resourceMap
		raw         []byte
	}{{"base", "base-decode", 15, nil, r5WaterTGA(2, 2, []byte{1, 2, 3, 255})[:18]}, {"external", "external-decode", 16, resourceMap{"test_mip1.tga": r5WaterTGA(1, 1, []byte{1, 2, 3, 255})[:18]}, r5WaterTGA(2, 2, []byte{1, 2, 3, 255})}, {"generated", "generated-mip", 16, nil, r5WaterTGA(2, 2, []byte{1, 2, 3, 255})}} {
		t.Run(tc.name, func(t *testing.T) {
			i, _, _ := r6CliffImporter(tc.files)
			budget := newCliffBudget(tc.limit)
			started := map[string]int{}
			budget.started = func(s string) { started[s]++ }
			_, _, e := i.cliffTextureLevels("test.tga", tc.raw, budget, false)
			var capacity *CliffBudgetError
			if !errors.As(e, &capacity) || capacity.Stage != tc.stage || started[tc.stage] != 0 {
				t.Fatal("超额步骤先decode/生成", started, e)
			}
		})
	}
	b, _, _ := r6CliffBuilder(t, nil)
	b.budget = newCliffBudget(255)
	started := 0
	b.budget.started = func(string) { started++ }
	if _, e := b.stock(2, false); e == nil || started != 0 || len(b.importer.textures) != 0 {
		t.Fatal("stock超额先分配/登记", e)
	}
	b, _, _ = r6CliffBuilder(t, nil)
	b.budget = newCliffBudget(256)
	if _, e := b.stock(2, false); e == nil || len(b.importer.textures) != 0 || len(b.manifest.Objects) != 0 {
		t.Fatal("目录登记不先预留", e)
	}
	// 即使坏正文可读，原source字节预检先于专用reader/克隆；不制造巨额分配。
	const modelPath = `doodads\terrain\cliffs\cliffsaaab1.mdx`
	source := r6TerrainModel()
	sourceBuilder, _, _ := r6CliffBuilder(t, resourceMap{modelPath: source, `doodads\terrain\cliffs\cliffsaaab0.mdx`: source})
	plan, rows := r6CliffPlan(t)
	selected, _, e := sourceBuilder.importer.cliffSelect(plan, rows, newCliffBudget(4096))
	if e != nil {
		t.Fatal(e)
	}
	request := selected.ModelRequests()[0].RequestedPath
	sourceBuilder.budget = newCliffBudget(uint64(256 + len(request) + len(source) - 1))
	compiled := 0
	sourceBuilder.budget.started = func(stage string) {
		if stage == "source-compile" {
			compiled++
		}
	}
	if _, e = sourceBuilder.models(selected, &cliffCatalog{}); e == nil || compiled != 0 {
		t.Fatal("source预算前先编译/克隆", e)
	} else {
		var cap *CliffBudgetError
		if !errors.As(e, &cap) || cap.Stage != "source-input" {
			t.Fatal(e)
		}
	}

	for _, c := range []cliff.Cost{{OwnedBytes: math.MaxUint64, ExportBytes: 1}, {ReceiverVertexCount: math.MaxUint64}, {NormalLineIndexCount: math.MaxUint64}} {
		if _, e := cliffInstanceBytes(c); e == nil {
			t.Fatal("完整声明溢出未拒绝", c)
		}
	}
	if e := checkCliffInstance(cliff.Cost{OwnedBytes: cliff.InstanceBudgetBytes - 108, ReceiverVertexCount: 1}); e != nil {
		t.Fatal(e)
	}
	if e := checkCliffInstance(cliff.Cost{OwnedBytes: cliff.InstanceBudgetBytes - 107, ReceiverVertexCount: 1}); e == nil {
		t.Fatal("receiver漏预算")
	}
}
func TestR6SceneImportCliffNextResourceOverBudgetIsAtomic(t *testing.T) {
	const model = `doodads\terrain\cliffs\cliffsaaab0.mdx`
	files := resourceMap{model: r6TerrainModel(), "a.tga": r5WaterTGA(1, 1, []byte{1, 2, 3, 255}), "b.tga": r5WaterTGA(1, 1, []byte{4, 5, 6, 255})[:18], `terrainart\clifftypes.slk`: r6CliffRows(), "war3map.w3e": []byte("fixture原W3E来源身份")}
	b, _, _ := r6CliffBuilder(t, files)
	p := b.prepared
	p.Scene.Terrain.Points[0][6] = 3
	p.Terrain.Points[6] = 3
	p.GroundBytes[6] = 3
	b.budget.started = func(stage string) {
		if stage == "texture-register" {
			b.budget.remaining = uint64(384 + len("b.blp")*3 + 3)
		}
	}
	err := b.importer.prepareCliffs(p, &slk.Table{}, b, nil)
	var capacity *CliffBudgetError
	if !errors.As(err, &capacity) || capacity.Stage != "texture-level-directory" || p.Cliffs != nil || p.Scene.Cliffs != nil || len(b.importer.textures) != 1 {
		t.Fatal("第二资源超额丢首序/部分发布或先decode", capacity, err, len(b.importer.textures))
	}
	// 完整原palette大于512仍保留；不因未使用尾项缺行/纹理失败。
	p = r6CliffPrepared()
	p.Terrain.CliffIDs = make([][4]byte, 513)
	for n := range p.Terrain.CliffIDs {
		p.Terrain.CliffIDs[n] = [4]byte{'B', 'A', 'D', '!'}
	}
	i, _, _ := r6CliffImporter(resourceMap{"war3map.w3e": []byte("原source"), `grounddir\ground.tga`: r5WaterTGA(4, 4, []byte{1, 2, 3, 255})})
	large, e := newCliffBuilder(i, p, 1<<20)
	if e != nil {
		t.Fatal(e)
	}
	ground, object, e := large.ground(p.Terrain.GroundIDs[0], "grounddir", "ground")
	if e != nil {
		t.Fatal(e)
	}
	p.Scene.Ground = append(p.Scene.Ground, ground)
	large.baseGroundObjects = append(large.baseGroundObjects, object)
	if e = i.prepareCliffs(p, &slk.Table{}, large, nil); e != nil || len(p.Cliffs.Manifest.CliffIDs) != 513 || len(p.Cliffs.Manifest.Models) != 0 || p.Scene.Cliffs.ColdCatalogBytes == 0 || p.Scene.Cliffs.ColdCatalogBytes != p.Cliffs.CatalogBytes {
		t.Fatal("未用尾palette截断/强读", e)
	}
}

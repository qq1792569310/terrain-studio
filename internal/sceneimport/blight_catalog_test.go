package sceneimport

import (
	"errors"
	"math"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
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

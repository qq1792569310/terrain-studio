package sceneimport

import (
	"terrainstudiokaijuv3/internal/render"
	"testing"
)

func TestR16SceneImportRibbonRecoveryCatalogAndOwnedCopies(t *testing.T) {
	source := r16ResourceSource(true, true, 2)
	_, m := r16ImportModel(t, source)
	p := &Prepared{Scene: render.InitialScene{DocID: "r16", Models: []render.ModelAsset{m}}}
	_, n := r16ImportModel(t, source)
	fresh := &Prepared{Scene: render.InitialScene{DocID: "r16", Models: []render.ModelAsset{n}}}
	if e := retainModelSourceOrder(p, fresh); e != nil {
		t.Fatal("同源完整恢复被拒", e)
	}
	bad := *fresh
	bad.Scene = fresh.Scene
	bad.Scene.Models = append([]render.ModelAsset(nil), fresh.Scene.Models...)
	bad.Scene.Models[0].RibbonTextures = append([]render.RibbonTextureBinding(nil), n.RibbonTextures...)
	bad.Scene.Models[0].RibbonTextures[1].Binding.NativeSamplerFlags ^= 4
	if e := retainModelSourceOrder(p, &bad); e == nil {
		t.Fatal("恢复全层sampler来源漂移未拒")
	}
	old := m.Ribbon.Info()
	emitters := m.Ribbon.Emitters()
	emitters[0].Capacity++
	if m.Ribbon.Info() != old || m.Ribbon.Emitters()[0].Capacity == emitters[0].Capacity {
		t.Fatal("定义getter泄漏正文")
	}
	// 已存在坏地图成员不转客户端；源缺失与格式坏值分域。
	files := r16ResourceFiles(source)
	files["ribbon.mdl"] = []byte("bad mdl")
	broken, game := r3Importer(files)
	game.files = r16ResourceFiles(source)
	if _, e := broken.modelRequest(&Profile{Path: "ribbon.mdl"}, true); e == nil || game.reads != 0 {
		t.Fatal("坏map覆盖转客户端", e)
	}
}

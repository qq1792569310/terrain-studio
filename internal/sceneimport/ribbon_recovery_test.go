package sceneimport

import (
	"errors"
	"reflect"
	"terrainstudiokaijuv3/internal/render"
	"testing"
)

func TestR16SceneImportRibbonRecoveryCatalogAndOwnedCopies(t *testing.T) {
	source := r16ResourceSource(true, true, 2)
	i, m := r16ImportModel(t, source)
	p := &Prepared{Scene: render.InitialScene{DocID: "r16", Models: []render.ModelAsset{m}}}
	if e := i.freezeModelColdReceipt(p); e != nil {
		t.Fatal(e)
	}
	seen := map[any]uint64{}
	var bytes uint64
	visit := func(id any, n uint64) error {
		if id == nil || n == 0 || !reflect.TypeOf(id).Comparable() {
			return errors.New("无效allocation")
		}
		if old, ok := seen[id]; ok {
			if old != n {
				return errors.New("同identity异bytes")
			}
			return nil
		}
		seen[id] = n
		bytes += n
		return nil
	}
	if e := p.VisitModelColdAllocations(visit); e != nil || bytes == 0 {
		t.Fatal("实际冷收据缺失", e)
	}
	once := bytes
	copyP := *p
	if e := copyP.VisitModelColdAllocations(visit); e != nil || bytes != once {
		t.Fatal("同backing副本重复收费", e)
	}
	j, n := r16ImportModel(t, source)
	fresh := &Prepared{Scene: render.InitialScene{DocID: "r16", Models: []render.ModelAsset{n}}}
	if e := j.freezeModelColdReceipt(fresh); e != nil {
		t.Fatal(e)
	}
	if e := fresh.VisitModelColdAllocations(visit); e != nil || bytes <= once {
		t.Fatal("独立同SHA资源假共享", e)
	}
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
	t.Run("BLP1编码源按实际owner入恢复收据", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			raw  []byte
		}{{"JPEG", fixtureR86pModelJPEG(t)}, {"调色板", fixtureR86zModelPalette()}} {
			t.Run(tc.name, func(t *testing.T) {
				files := r16ResourceFiles(source)
				files["a.blp"] = tc.raw
				load := func() (*Prepared, any, uint64) {
					loader, _ := r3Importer(files)
					model, err := loader.modelRequest(&Profile{Path: "ribbon.mdl"}, true)
					if err != nil {
						t.Fatal(err)
					}
					var id any
					var size uint64
					for _, texture := range loader.textures {
						if candidate, bytes := texture.ModelBLP1Allocation(); candidate != nil {
							id, size = candidate, bytes
						}
					}
					if id == nil || size == 0 {
						t.Fatal("FX夹具未取得BLP1编码源")
					}
					prepared := &Prepared{Scene: render.InitialScene{Models: []render.ModelAsset{model}}}
					if err = loader.freezeModelColdReceipt(prepared); err != nil {
						t.Fatal(err)
					}
					return prepared, id, size
				}
				first, firstID, firstBytes := load()
				second, secondID, secondBytes := load()
				if firstID == secondID || firstBytes != secondBytes {
					t.Fatal("独立读取的编码分配被误作同一owner")
				}
				counts := map[any]int{}
				visitSource := func(id any, bytes uint64) error {
					if id == firstID && bytes != firstBytes || id == secondID && bytes != secondBytes {
						return errors.New("编码源收据尺寸改变")
					}
					counts[id]++
					return nil
				}
				if err := first.VisitModelColdAllocations(visitSource); err != nil {
					t.Fatal(err)
				}
				if err := second.VisitModelColdAllocations(visitSource); err != nil {
					t.Fatal(err)
				}
				if counts[firstID] != 1 || counts[secondID] != 1 {
					t.Fatal("编码源身份未按实际分配分别记录", counts[firstID], counts[secondID])
				}
				if err := retainModelSourceOrder(first, second); err != nil {
					t.Fatal("编码源改变同Doc模型目录", err)
				}
			})
		}
	})
}

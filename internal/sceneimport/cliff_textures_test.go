package sceneimport

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	"reflect"
	"testing"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 三个原JPEG级均为独立固定灰度，像素期望不用被测解码结果回填。
func r86vGroundJPEG(t *testing.T, size int, shade byte) []byte {
	t.Helper()
	raw := make([]byte, 160)
	copy(raw, "BLP1")
	binary.LittleEndian.PutUint32(raw[12:], uint32(size))
	binary.LittleEndian.PutUint32(raw[16:], uint32(size))
	binary.LittleEndian.PutUint32(raw[24:], 1)
	for level := 0; level < 3; level++ {
		picture := image.NewGray(image.Rect(0, 0, size, size))
		for n := range picture.Pix {
			picture.Pix[n] = shade
		}
		var encoded bytes.Buffer
		if err := jpeg.Encode(&encoded, picture, &jpeg.Options{Quality: 100}); err != nil {
			t.Fatal(err)
		}
		binary.LittleEndian.PutUint32(raw[28+level*4:], uint32(len(raw)))
		binary.LittleEndian.PutUint32(raw[92+level*4:], uint32(encoded.Len()))
		raw = append(raw, encoded.Bytes()...)
		size = max(1, size/2)
	}
	return raw
}

func TestR6SceneImportCliffTextureProfilesAndStockRemainDistinct(t *testing.T) {
	b, _, _ := r6CliffBuilder(t, resourceMap{"same.tga": r5WaterTGA(8, 8, []byte{255, 0, 0, 255}), "alias.tga": r5WaterTGA(8, 8, []byte{255, 0, 0, 255})})
	a, e := b.texture("same.blp", 14, false)
	if e != nil {
		t.Fatal(e)
	}
	again, e := b.texture("same.tga", 14, false)
	if e != nil || again.object != a.object {
		t.Fatal("请求别名拆开实际相同对象", e)
	}
	alias, e := b.texture("alias.blp", 14, false)
	if e != nil || alias.object == a.object || alias.texture != a.texture {
		t.Fatal("同RGBA错误合逻辑对象或不能复用物理正文", e)
	}
	for _, tc := range []struct {
		id     uint32
		ground bool
		rgba   []byte
		flags  uint32
	}{{0, true, []byte{0, 0, 0, 255}, 0xff000001}, {2, false, []byte{255, 0, 0, 255}, 0xffff0001}, {12, false, []byte{128, 128, 255, 255}, 0xff8080c1}} {
		v, e := b.stock(tc.id, tc.ground)
		if e != nil {
			t.Fatal(e)
		}
		image := b.importer.textures[v.texture]
		object := b.manifest.Objects[len(b.manifest.Objects)-1]
		if image.Levels[0].Width != 8 || image.Levels[0].Height != 8 || !bytes.Equal(image.Levels[0].Pixels[:4], tc.rgba) || object.Flags != tc.flags {
			t.Fatal("stock像素/全flags错误", tc.id, object, image)
		}
		if tc.ground {
			if image.Sampling != render.SamplingNativeGroundSingleLevel || image.NativeSamplerFlags != 0 {
				t.Fatal("stock0污染普通地面物理采样")
			}
		} else if image.Sampling != render.SamplingNativeCliff || image.NativeSamplerFlags != tc.flags {
			t.Fatal("stock完整flags被低六位替换")
		}
		if v.object == a.object {
			t.Fatal("stock与读入图片误合逻辑对象")
		}
	}
}
func TestR6SceneImportCliffTextureConstructionAndPostDecodeStayDistinct(t *testing.T) {
	b, _, _ := r6CliffBuilder(t, resourceMap{"test.tga": []byte("构造NULL"), "test.blp": fixtureMips()})
	v, e := b.texture("test", 14, false)
	if e != nil || b.manifest.Objects[0].Selected != "test.blp" || b.manifest.TextureRequests[0].Attempts[0].Stage != "constructor-null" || b.importer.textures[v.texture].Sampling != render.SamplingNativeCliff {
		t.Fatal(v, e)
	}
	b, _, _ = r6CliffBuilder(t, resourceMap{"test.tga": r5WaterTGA(2, 2, []byte{1, 2, 3, 255})[:18], "test.blp": fixtureMips()})
	_, e = b.texture("test", 14, false)
	var cold *CliffColdError
	if !errors.As(e, &cold) || cold.Stage != "selected-decode" || cold.Selected != "test.tga" || len(b.manifest.Objects) != 0 {
		t.Fatal("后置坏像素被常量/BLP遮盖", e)
	}
	b, _, _ = r6CliffBuilder(t, nil)
	fallback, e := b.texture("missing", 14, false)
	if e != nil || b.manifest.Objects[0].Flags != 0xffff0001 || b.manifest.TextureRequests[0].Object != fallback.object || len(b.manifest.TextureRequests[0].Attempts) != 2 {
		t.Fatal("NULL替代丢请求链/实际stock", e)
	}
	if _, e = b.texture("missing", 0, true); e == nil {
		t.Fatal("地面缺资源套用cliff stock2")
	}
}
func TestR6SceneImportCliffOriginalMipsAndSourcesRemainWhole(t *testing.T) {
	t.Run("地表编码仍保旧键原级与完整坏尾检查", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			raw       []byte
			mip, size uint32
		}{{"首原级", fixtureR86pModelJPEG(t), 0, 64}, {"封顶后原级", r86vGroundJPEG(t, 1024, 255), 1, 512}} {
			t.Run(tc.name, func(t *testing.T) {
				const selected = `terrain\ground.blp`
				before := bytes.Clone(tc.raw)
				b, _, _ := r6CliffBuilder(t, resourceMap{selected: tc.raw, `terrain\alias.blp`: tc.raw})
				if tc.mip == 1 {
					// 封顶夹具保完整级并存，局部沿生产目录额度，保留已付目录信用。
					b.budget.remaining += cliff.CatalogBudgetBytes - b.budget.limit
					b.budget.limit = cliff.CatalogBudgetBytes
				}
				ground, object, err := b.ground([4]byte{'L', 'd', 'r', 't'}, "terrain", "ground")
				if err != nil {
					t.Fatal(err)
				}
				asset := b.importer.textures[ground.Texture]
				pixels := bytes.Repeat([]byte{255, 255, 255, 255}, int(tc.size*tc.size))
				oldLevels := []rendering.TextureMipRGBA{{Width: tc.size, Height: tc.size, Pixels: pixels}}
				identity, owned := asset.ModelJPEGAllocation()
				if ground.SourceMip != tc.mip || ground.Columns != 4 || ground.Texture != nativeGroundIdentity(oldLevels, tc.mip, b.prepared.Scene.GroundProfile) || identity == nil || owned < uint64(len(tc.raw)) || len(asset.Levels) != 1 || asset.Levels[0].Width != tc.size || asset.Levels[0].Height != tc.size || asset.Levels[0].Pixels != nil || asset.ModelSampler || asset.Sampling != render.SamplingNativeGroundSingleLevel || asset.NativeSamplerFlags != 0 {
					t.Fatal("地表编码丢原级、旧像素身份或原采样", ground, asset)
				}
				q, err := modelTextureHeaderQuote(selected, tc.raw, int(tc.mip))
				if err != nil {
					t.Fatal(err)
				}
				wantWorkspace := uint64(unsafe.Sizeof(rendering.TextureMipRGBA{})) + q.Retained + q.Workspace + 256
				if asset.ModelJPEGDecodeWorkspace() != wantWorkspace {
					t.Fatal("未报价实选原级解码峰值", asset.ModelJPEGDecodeWorkspace(), wantWorkspace)
				}
				entry := b.manifest.Objects[0]
				if entry.Object != object || normalizedResource(entry.Selected) != selected || entry.Source != b.importer.source(selected) || entry.Source.SHA256 == "" || len(entry.Levels) != 1 || entry.Levels[0].Level != tc.mip || entry.Levels[0].SourceSHA256 != entry.Source.SHA256 {
					t.Fatal("编码保留改变原来源或选中级目录", entry)
				}
				alias, err := b.texture(`terrain\alias`, 0, true)
				aliasIdentity, _ := b.importer.textures[alias.texture].ModelJPEGAllocation()
				if err != nil || alias.texture != ground.Texture || alias.object == object || aliasIdentity != identity || len(b.importer.textures) != 1 || b.manifest.Objects[1].SourceKey == entry.SourceKey {
					t.Fatal("同像素重复移交编码源或混淆逻辑来源", err)
				}
				padded := make([]byte, len(pixels))
				copy(padded, tc.raw)
				eager, _, _ := r6CliffBuilder(t, resourceMap{selected: padded})
				if tc.mip == 1 {
					eager.budget.remaining += cliff.CatalogBudgetBytes - eager.budget.limit
					eager.budget.limit = cliff.CatalogBudgetBytes
				}
				old, _, err := eager.ground([4]byte{'L', 'd', 'r', 't'}, "terrain", "ground")
				plain := eager.importer.textures[old.Texture]
				plainIdentity, _ := plain.ModelJPEGAllocation()
				if err != nil || old != ground || plainIdentity != nil || !bytes.Equal(plain.Levels[0].Pixels, pixels) || !bytes.Equal(tc.raw, before) {
					t.Fatal("保留编码改变旧RGBA路径或原输入", err)
				}
				broken := bytes.Clone(tc.raw)
				binary.LittleEndian.PutUint32(broken[28+2*4:], 0)
				bad, _, _ := r6CliffBuilder(t, resourceMap{selected: broken})
				if tc.mip == 1 {
					bad.budget.remaining += cliff.CatalogBudgetBytes - bad.budget.limit
					bad.budget.limit = cliff.CatalogBudgetBytes
				}
				_, _, err = bad.ground([4]byte{'L', 'd', 'r', 't'}, "terrain", "ground")
				var cold *CliffColdError
				if !errors.As(err, &cold) || cold.Stage != "selected-decode" || normalizedResource(cold.Selected) != selected || len(bad.importer.textures) != 0 || len(bad.manifest.Objects) != 0 {
					t.Fatal("地表单级选择遮住坏尾原级", err)
				}
			})
		}
	})
	t.Run("stock同键两顺序保256字节RGBA", func(t *testing.T) {
		for _, stockFirst := range []bool{false, true} {
			b, _, _ := r6CliffBuilder(t, resourceMap{"black.blp": r86vGroundJPEG(t, 8, 0)})
			var stock cliffLoadedTexture
			var err error
			if stockFirst {
				stock, err = b.stock(0, true)
				if err != nil {
					t.Fatal(err)
				}
			}
			ground, err := b.texture("black", 0, true)
			if err != nil {
				t.Fatal(err)
			}
			if !stockFirst {
				stock, err = b.stock(0, true)
			}
			asset := b.importer.textures[ground.texture]
			identity, _ := asset.ModelJPEGAllocation()
			if err != nil || stock.texture != ground.texture || stock.object == ground.object || identity != nil || len(b.importer.textures) != 1 || asset.Levels[0].Width != 8 || asset.Levels[0].Height != 8 || len(asset.Levels[0].Pixels) != 256 || !bytes.Equal(asset.Levels[0].Pixels, bytes.Repeat([]byte{0, 0, 0, 255}, 64)) {
				t.Fatal("stock同键先后序改变原黑RGBA", stockFirst, err)
			}
		}
	})
	t.Run("普通崖及非JPEG地表不移交编码源", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			raw    []byte
			ground bool
		}{{"cliff.blp", fixtureR86pModelJPEG(t), false}, {"palette.blp", fixtureMips(), true}, {"plain.tga", r5WaterTGA(4, 4, []byte{1, 2, 3, 255}), true}} {
			b, _, _ := r6CliffBuilder(t, resourceMap{tc.name: tc.raw})
			loaded, err := b.texture(tc.name, 0, tc.ground)
			asset := b.importer.textures[loaded.texture]
			identity, _ := asset.ModelJPEGAllocation()
			if err != nil || identity != nil || len(asset.Levels) == 0 || len(asset.Levels[0].Pixels) == 0 || (!tc.ground && len(asset.Levels) != 3) {
				t.Fatal("编码保留扩大到普通崖或其它格式", tc.name, err)
			}
		}
	})
	t.Run("地表编码强持跨原图Close", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		document := r86uTextureDocument(t, resourceMap{"ground.blp": raw})
		b, _, _ := r6CliffBuilder(t, nil)
		b.importer.doc = document
		loaded, err := b.texture("ground", 0, true)
		if err != nil {
			t.Fatal(err)
		}
		asset := b.importer.textures[loaded.texture]
		identity, owned := asset.ModelJPEGAllocation()
		if identity == nil || asset.Levels[0].Pixels != nil || asset.ModelJPEGDecodeWorkspace() == 0 {
			t.Fatal("真实Doc未进入经济编码分支")
		}
		if err = document.Close(); err != nil {
			t.Fatal(err)
		}
		if after, bytes := asset.ModelJPEGAllocation(); after != identity || bytes != owned || asset.Key != loaded.texture || asset.Levels[0].Width != 64 {
			t.Fatal("原图Close解除地表编码资产所有权")
		}
	})
	raw := r5WaterBLP(1024, 512)
	before := bytes.Clone(raw)
	i, _, _ := r6CliffImporter(nil)
	i.record("original.blp", "map", raw)
	levels, sources, e := i.cliffTextureLevels("original.blp", raw, newCliffBudget(1<<20), false)
	if e != nil || levels[0].Width != 512 || levels[0].Height != 256 || sources[0].Level != 1 || sources[0].SourceSHA256 == "" || levels[len(levels)-1].Width != 1 || !bytes.Equal(before, raw) {
		t.Fatal(sources, e)
	}
	bad := bytes.Clone(raw)
	binary.LittleEndian.PutUint32(bad[28+2*4:], 0)
	if _, _, e = i.cliffTextureLevels("broken.blp", bad, newCliffBudget(1<<20), false); e == nil {
		t.Fatal("坏原mip被截断")
	}
	i, _, _ = r6CliffImporter(resourceMap{"test_mip1.tga": r5WaterTGA(2, 2, []byte{7, 8, 9, 200})})
	base := r5WaterTGA(4, 4, []byte{100, 100, 100, 255})
	i.record("test.tga", "map", base)
	levels, sources, e = i.cliffTextureLevels("test.tga", base, newCliffBudget(4096), false)
	if e != nil || sources[1].Kind != "external" || sources[2].Kind != "V2-generated" || sources[2].Path != "test_mip1.tga" || !reflect.DeepEqual(levels[2].Pixels, []byte{7, 8, 9, 200}) {
		t.Fatal(sources, e)
	}
	i, _, _ = r6CliffImporter(resourceMap{"test_mip1.tga": r5WaterTGA(1, 1, []byte{1, 2, 3, 4})})
	if _, _, e = i.cliffTextureLevels("test.tga", base, newCliffBudget(4096), false); e == nil {
		t.Fatal("坏外挂被生成掩盖")
	}
	// base相同而真实sidecar不同，完整对象/source身份必须变，不能只hash首级。
	var objects [2]cliff.TextureObjectKey
	var keys [2]render.LogicalSourceKey
	for n := 0; n < 2; n++ {
		b, _, _ := r6CliffBuilder(t, resourceMap{"test.tga": base, "test_mip1.tga": r5WaterTGA(2, 2, []byte{byte(7 + n), 8, 9, 200})})
		v, e := b.texture("test", 14, false)
		if e != nil {
			t.Fatal(e)
		}
		objects[n] = v.object
		keys[n] = b.manifest.Objects[0].SourceKey
	}
	if objects[0] == objects[1] || keys[0] == keys[1] {
		t.Fatal("实际sidecar来源未纳完整source/object key")
	}

}

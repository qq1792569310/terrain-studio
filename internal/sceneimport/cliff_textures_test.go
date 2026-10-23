package sceneimport

import (
	"bytes"
	"encoding/binary"
	"errors"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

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

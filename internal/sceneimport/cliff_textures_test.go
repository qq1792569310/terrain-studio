package sceneimport

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	"path/filepath"
	"reflect"
	"testing"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blp"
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

func r86xGroundClient(t *testing.T, files resourceMap) *gamedata.Client {
	t.Helper()
	dir := t.TempDir()
	r8Archive(t, filepath.Join(dir, "war3.mpq"), files)
	client, err := gamedata.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

// SOF之前的相同量化前缀作为共享头；原级1复用1024图，冻结裁取期望为512白图。
func r86xSharedGroundJPEG(t *testing.T) []byte {
	t.Helper()
	original := r86vGroundJPEG(t, 1024, 255)
	firstOffset, firstSize := binary.LittleEndian.Uint32(original[28:]), binary.LittleEndian.Uint32(original[92:])
	first := original[firstOffset : firstOffset+firstSize]
	sof := bytes.Index(first, []byte{0xff, 0xc0})
	if sof <= 2 {
		t.Fatal("灰度JPEG夹具缺共享量化前缀")
	}
	header := first[:sof]
	raw := make([]byte, 160+len(header))
	copy(raw, original[:160])
	copy(raw[160:], header)
	binary.LittleEndian.PutUint32(raw[156:], uint32(len(header)))
	for level := 0; level < 3; level++ {
		offset, size := binary.LittleEndian.Uint32(original[28+level*4:]), binary.LittleEndian.Uint32(original[92+level*4:])
		body := original[offset : offset+size]
		if level == 1 {
			body = first
		}
		if !bytes.HasPrefix(body, header) {
			t.Fatal("共享量化头与真实JPEG不符", level)
		}
		binary.LittleEndian.PutUint32(raw[28+level*4:], uint32(len(raw)))
		binary.LittleEndian.PutUint32(raw[92+level*4:], uint32(len(body)-len(header)))
		raw = append(raw, body[len(header):]...)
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
	t.Run("地表调色板尾像素退账后解持且不改同源普通崖", func(t *testing.T) {
		raw := fixtureMips()
		before := bytes.Clone(raw)
		b, _, _ := r6CliffBuilder(t, resourceMap{"palette.blp": raw})
		ordinary, err := b.texture("palette", 14, false)
		if err != nil {
			t.Fatal(err)
		}
		source := b.importer.source("palette.blp")
		ground, err := b.texture("palette", 0, true)
		if err != nil {
			t.Fatal(err)
		}
		want := []rendering.TextureMipRGBA{{Width: 4, Height: 4, Pixels: bytes.Repeat([]byte{255, 0, 0, 255}, 16)}}
		asset := b.importer.textures[ground.texture]
		encoded, _ := asset.ModelBLP1Allocation()
		if encoded != nil || len(asset.Levels) != 1 || cap(asset.Levels) < 3 || ground.sourceMip != 0 || ground.texture != nativeGroundIdentity(want, 0, b.prepared.Scene.GroundProfile) || !reflect.DeepEqual(asset.Levels, want) {
			t.Fatal("合法调色板未到达完整原链截尾后的RGBA地表分支", ground, asset)
		}
		// 读取实际asset backing仅观测本次已退账的强引用，不写只读资产或借用正文。
		for i, level := range asset.Levels[:cap(asset.Levels)][1:] {
			if level.Width != 0 || level.Height != 0 || level.Pixels != nil {
				t.Fatal("地表隐藏尾描述符仍持有已退账正文", i+1, level)
			}
		}
		object := b.manifest.Objects[len(b.manifest.Objects)-1]
		if source.SHA256 == "" || b.importer.source("palette.blp") != source || object.Source != source || len(object.Levels) != 1 || object.Levels[0].SourceSHA256 != source.SHA256 || object.Levels[0].Level != 0 || !bytes.Equal(raw, before) {
			t.Fatal("截尾改变原mip0来源、SHA或原始纹理资源", object)
		}
		full := b.importer.textures[ordinary.texture]
		if len(full.Levels) != 3 || full.NativeSamplerFlags != 14 || ordinary.texture == ground.texture {
			t.Fatal("地表截尾影响同源普通崖目录", full)
		}
		var tailBytes int
		for i, expected := range []struct {
			size  uint32
			color []byte
		}{{4, []byte{255, 0, 0, 255}}, {2, []byte{0, 255, 0, 255}}, {1, []byte{0, 0, 255, 255}}} {
			level := full.Levels[i]
			if level.Width != expected.size || level.Height != expected.size || !bytes.Equal(level.Pixels, bytes.Repeat(expected.color, int(expected.size*expected.size))) {
				t.Fatal("清私有地表尾引用改写了已发布普通崖像素", i, level)
			}
			if i != 0 {
				tailBytes += cap(level.Pixels)
			}
		}
		if tailBytes != 20 {
			t.Fatal("夹具未形成真实16B加4B尾RGBA", tailBytes)
		}
		t.Log("合法调色板原链尾RGBA为20B；地表backing尾强引用归零，同源普通崖保留20B")
		broken := bytes.Clone(raw)
		binary.LittleEndian.PutUint32(broken[92+1*4:], 1)
		bad, _, _ := r6CliffBuilder(t, resourceMap{"broken.blp": broken})
		_, err = bad.texture("broken", 0, true)
		var cold *CliffColdError
		if !errors.As(err, &cold) || cold.Stage != "selected-decode" || cold.Selected != "broken.blp" || len(bad.importer.textures) != 0 || len(bad.manifest.Objects) != 0 {
			t.Fatal("地表单级消费遮住调色板坏尾或发布了半份资产", err)
		}
	})
	t.Run("客户端地表紧凑原槽保持完整来源与像素", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			raw       []byte
			mip, size uint32
		}{{"原级0独立JPEG", fixtureR86pModelJPEG(t), 0, 64}, {"原级1共享头裁取", r86xSharedGroundJPEG(t), 1, 512}} {
			t.Run(tc.name, func(t *testing.T) {
				const selected = `terrain\ground.blp`
				before := bytes.Clone(tc.raw)
				client := r86xGroundClient(t, resourceMap{selected: tc.raw, `terrain\alias.blp`: tc.raw})
				b, _, _ := r6CliffBuilder(t, nil)
				b.importer.game = client
				b.budget.remaining += cliff.CatalogBudgetBytes - b.budget.limit
				b.budget.limit = cliff.CatalogBudgetBytes
				b.budget.fixedInputs = tc.mip == 1
				b.importer.record(selected, client.Paths()[0], tc.raw)
				originalSource := b.importer.source(selected)
				ground, object, err := b.ground([4]byte{'L', 'd', 'r', 't'}, "terrain", "ground")
				if err != nil {
					t.Fatal(err)
				}
				pixels := bytes.Repeat([]byte{255, 255, 255, 255}, int(tc.size*tc.size))
				plain := render.TextureAsset{Levels: []rendering.TextureMipRGBA{{Width: tc.size, Height: tc.size, Pixels: pixels}}}
				asset := b.importer.textures[ground.Texture]
				identity, owned := asset.ModelBLP1Allocation()
				headerEnd := uint64(160) + uint64(binary.LittleEndian.Uint32(tc.raw[156:]))
				offset, scan := binary.LittleEndian.Uint32(tc.raw[28+tc.mip*4:]), binary.LittleEndian.Uint32(tc.raw[92+tc.mip*4:])
				compactBytes := headerEnd + uint64(scan)
				whole := render.TakeGroundJPEGTexture(plain, tc.raw, tc.mip, asset.ModelBLP1DecodeWorkspace())
				_, wholeBytes := whole.ModelBLP1Allocation()
				if identity == nil || owned != wholeBytes-uint64(cap(tc.raw))+compactBytes || compactBytes >= uint64(len(tc.raw)) || ground.SourceMip != tc.mip || ground.Texture != nativeGroundIdentity(plain.Levels, tc.mip, b.prepared.Scene.GroundProfile) || len(asset.Levels) != 1 || asset.Levels[0].Pixels != nil {
					t.Fatal("真实客户端未紧凑或改变旧原级/像素身份", owned, compactBytes, ground)
				}
				entry := b.manifest.Objects[0]
				if entry.Object != object || entry.Source != originalSource || entry.Source.Source != client.Paths()[0] || entry.Source.Bytes != len(tc.raw) || len(entry.Levels) != 1 || entry.Levels[0].Level != tc.mip || entry.Levels[0].SourceSHA256 != originalSource.SHA256 {
					t.Fatal("私有容器冒作原资源来源", entry)
				}
				compact := compactGroundJPEG(tc.raw, tc.mip)
				if uint64(len(compact)) != compactBytes || cap(compact) != len(compact) || &compact[0] == &tc.raw[0] || !bytes.Equal(compact[:28], tc.raw[:28]) || !bytes.Equal(compact[156:headerEnd], tc.raw[156:headerEnd]) || !bytes.Equal(compact[headerEnd:], tc.raw[offset:offset+scan]) {
					t.Fatal("紧凑容器未独立持有原头与原扫描")
				}
				for level := uint32(0); level < 16; level++ {
					wantOffset, wantSize := uint32(0), uint32(0)
					if level == tc.mip {
						wantOffset, wantSize = uint32(headerEnd), scan
					}
					if binary.LittleEndian.Uint32(compact[28+level*4:]) != wantOffset || binary.LittleEndian.Uint32(compact[92+level*4:]) != wantSize {
						t.Fatal("未清其它槽或将原级归零", level)
					}
				}
				decoded, err := blp.DecodeNativeMip(compact, int(tc.mip))
				if err != nil || uint32(decoded.Width) != tc.size || uint32(decoded.Height) != tc.size || !bytes.Equal(decoded.Pix, pixels) || !bytes.Equal(tc.raw, before) {
					t.Fatal("紧凑原级改变共享头解码/裁取或原输入", err)
				}
				alias, err := b.texture(`terrain\alias`, 0, true)
				aliasID, _ := b.importer.textures[alias.texture].ModelBLP1Allocation()
				if err != nil || alias.texture != ground.Texture || alias.object == object || aliasID != identity || len(b.importer.textures) != 1 || b.manifest.Objects[1].SourceKey == entry.SourceKey {
					t.Fatal("紧凑同内容别名重复占有或混淆来源", err)
				}
				broken := bytes.Clone(tc.raw)
				binary.LittleEndian.PutUint32(broken[28+2*4:], 0)
				badClient := r86xGroundClient(t, resourceMap{selected: broken})
				bad, _, _ := r6CliffBuilder(t, nil)
				bad.importer.game = badClient
				bad.budget.remaining += cliff.CatalogBudgetBytes - bad.budget.limit
				bad.budget.limit = cliff.CatalogBudgetBytes
				_, _, err = bad.ground([4]byte{'L', 'd', 'r', 't'}, "terrain", "ground")
				var cold *CliffColdError
				if !errors.As(err, &cold) || cold.Stage != "selected-decode" || len(bad.importer.textures) != 0 || len(bad.manifest.Objects) != 0 {
					t.Fatal("紧凑资格绕过完整坏尾校验", err)
				}
			})
		}
	})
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
				identity, owned := asset.ModelBLP1Allocation()
				if ground.SourceMip != tc.mip || ground.Columns != 4 || ground.Texture != nativeGroundIdentity(oldLevels, tc.mip, b.prepared.Scene.GroundProfile) || identity == nil || owned < uint64(len(tc.raw)) || len(asset.Levels) != 1 || asset.Levels[0].Width != tc.size || asset.Levels[0].Height != tc.size || asset.Levels[0].Pixels != nil || asset.ModelSampler || asset.Sampling != render.SamplingNativeGroundSingleLevel || asset.NativeSamplerFlags != 0 {
					t.Fatal("地表编码丢原级、旧像素身份或原采样", ground, asset)
				}
				q, err := modelTextureHeaderQuote(selected, tc.raw, int(tc.mip))
				if err != nil {
					t.Fatal(err)
				}
				wantWorkspace := uint64(unsafe.Sizeof(rendering.TextureMipRGBA{})) + q.Retained + q.Workspace + 256
				if asset.ModelBLP1DecodeWorkspace() != wantWorkspace {
					t.Fatal("未报价实选原级解码峰值", asset.ModelBLP1DecodeWorkspace(), wantWorkspace)
				}
				entry := b.manifest.Objects[0]
				if entry.Object != object || normalizedResource(entry.Selected) != selected || entry.Source != b.importer.source(selected) || entry.Source.SHA256 == "" || len(entry.Levels) != 1 || entry.Levels[0].Level != tc.mip || entry.Levels[0].SourceSHA256 != entry.Source.SHA256 {
					t.Fatal("编码保留改变原来源或选中级目录", entry)
				}
				alias, err := b.texture(`terrain\alias`, 0, true)
				aliasIdentity, _ := b.importer.textures[alias.texture].ModelBLP1Allocation()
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
				plainIdentity, _ := plain.ModelBLP1Allocation()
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
			identity, _ := asset.ModelBLP1Allocation()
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
			identity, _ := asset.ModelBLP1Allocation()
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
		identity, owned := asset.ModelBLP1Allocation()
		if identity == nil || asset.Levels[0].Pixels != nil || asset.ModelBLP1DecodeWorkspace() == 0 {
			t.Fatal("真实Doc未进入经济编码分支")
		}
		if err = document.Close(); err != nil {
			t.Fatal(err)
		}
		if after, bytes := asset.ModelBLP1Allocation(); after != identity || bytes != owned || asset.Key != loaded.texture || asset.Levels[0].Width != 64 {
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

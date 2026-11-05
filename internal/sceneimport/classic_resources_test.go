package sceneimport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	"kaijuengine.com/rendering"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/obj"
	"testing"
	"unsafe"
)

// 冷导入夹具直接写原chunk：初帧隐藏，未来动作/纹理仍必须完整准备。
func r3SourceModel() []byte {
	u32 := func(v uint32) []byte { var b [4]byte; binary.LittleEndian.PutUint32(b[:], v); return b[:] }
	floats := func(vs ...float32) []byte {
		b := []byte{}
		for _, v := range vs {
			b = append(b, u32(math.Float32bits(v))...)
		}
		return b
	}
	section := func(tag string, count uint32, body []byte) []byte {
		return append(append([]byte(tag), u32(count)...), body...)
	}
	chunk := func(tag string, body []byte) []byte { return section(tag, uint32(len(body)), body) }
	seq := make([]byte, 264)
	copy(seq, "Stand")
	copy(seq[132:], "Death")
	for off, v := range map[int]uint32{80: 0, 84: 100, 92: 1, 212: 200, 216: 300, 224: 1} {
		binary.LittleEndian.PutUint32(seq[off:], v)
	}
	tex := make([]byte, 268*3)
	for n, name := range []string{"a.blp", "b.blp", "c.blp"} {
		copy(tex[n*268+4:], name)
	}
	track := section("KMTF", 3, append(append(append(append(u32(0), u32(math.MaxUint32)...), u32(0)...), u32(0)...), append(append(append(u32(100), u32(1)...), u32(200)...), u32(2)...)...))
	layer := []byte{}
	for _, v := range []uint32{uint32(28 + len(track)), 0, 0, 0, math.MaxUint32, 0, 0} {
		layer = append(layer, u32(v)...)
	}
	layer = append(layer, track...)
	mat := append(make([]byte, 12), section("LAYS", 1, layer)...)
	binary.LittleEndian.PutUint32(mat, uint32(len(mat)))
	g := make([]byte, 4)
	for _, part := range []struct {
		tag  string
		n    uint32
		body []byte
	}{{"VRTX", 3, floats(0, 0, 0, 1, 0, 0, 0, 1, 0)}, {"NRMS", 3, floats(0, 0, 1, 0, 0, 1, 0, 0, 1)}, {"PTYP", 1, u32(4)}, {"PCNT", 1, u32(3)}, {"PVTX", 3, []byte{0, 0, 1, 0, 2, 0}}, {"GNDX", 3, []byte{0, 0, 0}}, {"MTGC", 1, u32(1)}, {"MATS", 1, u32(0)}} {
		g = append(g, section(part.tag, part.n, part.body)...)
	}
	g = append(g, make([]byte, 44)...)
	g = append(g, section("UVAS", 1, section("UVBS", 3, floats(0, 0, 1, 0, 0, 1)))...)
	binary.LittleEndian.PutUint32(g, uint32(len(g)))
	bone := make([]byte, 104)
	binary.LittleEndian.PutUint32(bone, 96)
	copy(bone[4:], "root")
	binary.LittleEndian.PutUint32(bone[88:], math.MaxUint32)
	binary.LittleEndian.PutUint32(bone[92:], 0x100)
	binary.LittleEndian.PutUint32(bone[96:], math.MaxUint32)
	binary.LittleEndian.PutUint32(bone[100:], math.MaxUint32)
	data := append([]byte("MDLX"), chunk("VERS", u32(800))...)
	for _, c := range []struct {
		tag  string
		body []byte
	}{{"SEQS", seq}, {"TEXS", tex}, {"MTLS", mat}, {"GEOS", g}, {"BONE", bone}, {"PIVT", make([]byte, 12)}} {
		data = append(data, chunk(c.tag, c.body)...)
	}
	return data
}
func r3Importer(files resourceMap) (*importer, *resourceGame) {
	game := &resourceGame{files: resourceMap{}}
	return &importer{ctx: context.Background(), doc: files, game: game, textures: map[render.AssetKey]render.TextureAsset{}}, game
}

// 共享旧冷资源夹具提供与Read同源的只读尺寸，不用正文读取冒预算前Size。
func (m resourceMap) OriginalMemberSize(name string) (uint64, error) {
	v, ok := m[strings.ToLower(strings.ReplaceAll(name, "/", `\`))]
	if !ok {
		return 0, editdoc.ErrMemberNotFound
	}
	return uint64(len(v)), nil
}
func (g *resourceGame) SizeSource(name string) (uint64, string, error) {
	if g.bad != nil {
		return 0, "client/patch.mpq", g.bad
	}
	n, e := g.files.OriginalMemberSize(name)
	return n, "client/patch.mpq", e
}
func r3ModelFiles() resourceMap {
	return resourceMap{`models\tree.mdx`: r3SourceModel(), `a.blp`: fixtureMips(), `b.blp`: fixtureMips(), `c.blp`: fixtureMips()}
}

// 独立构造三个白色JPEG级；第二级较大，按BLP尺寸裁到32×32。
func fixtureR86pModelJPEG(t *testing.T) []byte {
	t.Helper()
	data := make([]byte, 160)
	copy(data, "BLP1")
	binary.LittleEndian.PutUint32(data[12:], 64)
	binary.LittleEndian.PutUint32(data[16:], 64)
	binary.LittleEndian.PutUint32(data[24:], 1)
	for level, size := range []int{64, 128, 16} {
		picture := image.NewGray(image.Rect(0, 0, size, size))
		for n := range picture.Pix {
			picture.Pix[n] = 255
		}
		var encoded bytes.Buffer
		if err := jpeg.Encode(&encoded, picture, &jpeg.Options{Quality: 100}); err != nil {
			t.Fatal(err)
		}
		binary.LittleEndian.PutUint32(data[28+level*4:], uint32(len(data)))
		binary.LittleEndian.PutUint32(data[92+level*4:], uint32(encoded.Len()))
		data = append(data, encoded.Bytes()...)
	}
	return data
}

// 按R86ae冻结格式与夹具64/32/16三原级独立拼字节，不读producer的Key或Levels。
func fixtureR86aeJPEGKey(raw []byte, flags uint32) render.AssetKey {
	payload := []byte("classic-model-blp1-jpeg-encoded-v1\x00")
	var fields [44]byte
	for n, word := range [9]uint32{1, flags, 3, 64, 64, 32, 32, 16, 16} {
		binary.LittleEndian.PutUint32(fields[n*4:], word)
	}
	binary.LittleEndian.PutUint64(fields[36:], uint64(len(raw)))
	payload = append(payload, fields[:]...)
	payload = append(payload, raw...)
	return render.AssetKey(sha256.Sum256(payload))
}

// 独立写三个原级的双色索引和8位alpha，不借产品decoder构造期望。
func fixtureR86zModelPalette() []byte {
	data := make([]byte, 156+1024+2*(64*64+32*32+16*16))
	copy(data, "BLP1")
	binary.LittleEndian.PutUint32(data[4:], 1)
	binary.LittleEndian.PutUint32(data[8:], 8)
	binary.LittleEndian.PutUint32(data[12:], 64)
	binary.LittleEndian.PutUint32(data[16:], 64)
	binary.LittleEndian.PutUint32(data[24:], 1)
	copy(data[156+4:], []byte{83, 37, 211, 0, 61, 173, 29, 0})
	offset := 156 + 1024
	for level, size := range []int{64, 32, 16} {
		count := size * size
		binary.LittleEndian.PutUint32(data[28+level*4:], uint32(offset))
		binary.LittleEndian.PutUint32(data[92+level*4:], uint32(count*2))
		alpha := []byte{64, 128, 192}[level]
		for n := 0; n < count; n++ {
			data[offset+n] = byte(1 + n%2)
			data[offset+count+n] = alpha
			if n%2 != 0 {
				data[offset+count+n] = 255 - alpha
			}
		}
		offset += count * 2
	}
	return data
}

// 复用既有合法原图和开图规则，专用读取由真实Document提供，不把泛地图冒作独占源。
func r86uTextureDocument(t *testing.T, members resourceMap) *editdoc.Document {
	t.Helper()
	files, gameFiles := r8FullColdFiles()
	for name, body := range members {
		files[name] = body
	}
	mapPath, gameDir := filepath.Join(t.TempDir(), "r86u-texture.w3x"), t.TempDir()
	r8Archive(t, mapPath, files)
	r8Archive(t, filepath.Join(gameDir, "war3.mpq"), gameFiles)
	rules, err := ReadOpenRules(context.Background(), mapPath, gameDir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	document, err := editdoc.Open(mapPath, editdoc.OpenOptions{WorkDir: t.TempDir(), BrushRules: &rules, Random: random})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = document.Close() })
	return document
}

// 嵌入文档会提升同名View方法，但覆盖的普通读取仍必须决定此wrapper的来源与失败。
type r86uDocumentReader struct {
	*editdoc.Document
	reads int
	err   error
}

func (r *r86uDocumentReader) ReadOriginalMember(name string) ([]byte, error) {
	r.reads++
	if r.err != nil {
		return nil, r.err
	}
	return r.Document.ReadOriginalMember(name)
}

func TestR3SceneImportColdDefinitionRetainsHiddenLayersAndReachableTextures(t *testing.T) {
	i, g := r3Importer(r3ModelFiles())
	p := Profile{Path: `Models\Tree.MDX`, Variation: 0}
	model, err := i.model(&p)
	if err != nil {
		t.Fatal(err)
	}
	info := model.Definition.Info()
	if info.GeosetCount != 1 || info.LayerCount != 1 || len(model.Textures) != 3 || info.DefaultSequence != 0 || len(model.Definition.ExportGeometry().Materials[0].Layers) != 1 {
		t.Fatal(info, model.Textures)
	}
	geometry := model.Definition.ExportGeometry()
	if geometry.Materials[0].Layers[0].StaticAlpha != 0 {
		t.Fatal("隐藏源层被烘成初帧可见")
	}
	if len(i.textures) != 1 {
		t.Fatal("相同像素未独立按GPU内容去重", len(i.textures))
	}
	for _, b := range model.Textures {
		tex := i.textures[b.Texture]
		if len(tex.Levels) != 3 || !tex.ModelSampler || tex.Sampling != render.SamplingExistingModel || tex.NativeSamplerFlags != b.NativeSamplerFlags || b.NativeSamplerFlags != 2 || tex.RepeatU != (b.NativeSamplerFlags&4 != 0) || tex.RepeatV != (b.NativeSamplerFlags&8 != 0) || b.SourceKey == (render.LogicalSourceKey{}) {
			t.Fatal("原mip/真实采样或逻辑身份丢失", b, tex)
		}
	}
	if model.Textures[0].SourceKey == model.Textures[1].SourceKey {
		t.Fatal("相同像素合并了不同逻辑贴图源")
	}
	if g.reads != 0 {
		t.Fatal("地图已有资源错误回退客户端")
	}
	reads := g.reads
	for n := 0; n < 16; n++ {
		ObjectFor(editdoc.Placement{Life: 255, Scale: [3]float32{1, 1, 1}}, Profile{Asset: model.Key, ModelSourceKey: model.SourceKey, DefinitionRGB: [3]byte{5, 6, 7}, DefinitionScale: 1})
	}
	if g.reads != reads {
		t.Fatal("热对象转换读取资源")
	}
	t.Run("模型JPEG编码域与非经济像素域分离", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		const pixelBytes = (64*64 + 32*32 + 16*16) * 4
		if len(raw) >= pixelBytes {
			t.Fatal("夹具没有进入编码经济分支", len(raw))
		}
		padded := make([]byte, pixelBytes)
		copy(padded, raw)
		files := r3ModelFiles()
		files["a.blp"], files["b.blp"], files["c.blp"] = raw, padded, raw
		candidate, _ := r3Importer(files)
		profile := Profile{Path: `Models\Tree.MDX`}
		asset, e := candidate.model(&profile)
		if e != nil {
			t.Fatal(e)
		}
		if len(candidate.textures) != 2 || len(asset.Textures) != 3 || asset.Textures[0].Texture == asset.Textures[1].Texture || asset.Textures[0].Texture != asset.Textures[2].Texture || asset.Textures[0].SourceKey == asset.Textures[1].SourceKey || asset.Textures[0].SourceKey == asset.Textures[2].SourceKey || asset.Textures[0].Texture != fixtureR86aeJPEGKey(raw, 2) {
			t.Fatal("编码相同未共享、不同域误合并或混淆逻辑来源", asset.Textures)
		}
		deferred := candidate.textures[asset.Textures[0].Texture]
		id, encodedBytes := deferred.ModelBLP1Allocation()
		if id == nil || encodedBytes < uint64(len(raw)) || deferred.ModelBLP1DecodeWorkspace() == 0 || len(deferred.Levels) != 3 {
			t.Fatal("经济JPEG未保留真实编码源", encodedBytes, deferred.Levels)
		}
		for n, size := range []uint32{64, 32, 16} {
			if deferred.Levels[n].Width != size || deferred.Levels[n].Height != size || len(deferred.Levels[n].Pixels) != 0 {
				t.Fatal("编码源丢失原级描述或继续持像素", n, deferred.Levels[n])
			}
		}
		eagerFiles := r3ModelFiles()
		eagerFiles["a.blp"], eagerFiles["b.blp"], eagerFiles["c.blp"] = padded, padded, padded
		eager, _ := r3Importer(eagerFiles)
		eagerProfile := Profile{Path: `Models\Tree.MDX`}
		baseline, e := eager.model(&eagerProfile)
		if e != nil || baseline.Key == asset.Key || baseline.SourceKey != asset.SourceKey || baseline.Textures[0].Texture != asset.Textures[1].Texture {
			t.Fatal("派生编码身份未进模型Key或改变模型逻辑来源", e)
		}
		original := eager.textures[baseline.Textures[0].Texture]
		if originalID, _ := original.ModelBLP1Allocation(); originalID != nil {
			t.Fatal("编码等于像素仍进入压缩分支")
		}
		for n, size := range []int{64, 32, 16} {
			want := bytes.Repeat([]byte{255, 255, 255, 255}, size*size)
			if !bytes.Equal(original.Levels[n].Pixels, want) {
				t.Fatal("夹具原级不等于独立固定白色", n)
			}
		}
	})
	t.Run("模型调色板保原级内容键采样与真实容量门", func(t *testing.T) {
		raw := fixtureR86zModelPalette()
		frozen := bytes.Clone(raw)
		want := []rendering.TextureMipRGBA{
			{Width: 64, Height: 64, Pixels: bytes.Repeat([]byte{211, 37, 83, 64, 29, 173, 61, 191}, 64*64/2)},
			{Width: 32, Height: 32, Pixels: bytes.Repeat([]byte{211, 37, 83, 128, 29, 173, 61, 127}, 32*32/2)},
			{Width: 16, Height: 16, Pixels: bytes.Repeat([]byte{211, 37, 83, 192, 29, 173, 61, 63}, 16*16/2)},
		}
		const pixelBytes = (64*64 + 32*32 + 16*16) * 4
		padded := make([]byte, pixelBytes)
		copy(padded, raw)
		files := r3ModelFiles()
		files["a.blp"], files["b.blp"], files["c.blp"] = raw, padded, raw
		loader, _ := r3Importer(files)
		profile := Profile{Path: `Models\Tree.MDX`}
		model, err := loader.model(&profile)
		if err != nil || len(model.Textures) != 3 || model.Textures[0].Texture != classicTextureIdentity(want, 2) || model.Textures[0].Texture != model.Textures[1].Texture || model.Textures[0].SourceKey == model.Textures[1].SourceKey || len(loader.textures) != 1 {
			t.Fatal("调色板原像素键去重或逻辑来源改变", err, model.Textures)
		}
		original := loader.textures[model.Textures[0].Texture]
		identity, sourceBytes := original.ModelBLP1Allocation()
		if identity == nil || sourceBytes < uint64(len(raw)) || len(original.Levels) != len(want) {
			t.Fatal("合法经济调色板未保编码源和全部原级")
		}
		for n, level := range want {
			if original.Levels[n].Width != level.Width || original.Levels[n].Height != level.Height || original.Levels[n].Pixels != nil {
				t.Fatal("调色板编码源没有保留完整只读描述", n)
			}
		}
		keys := map[render.AssetKey]bool{}
		for rawFlags := uint32(0); rawFlags < 4; rawFlags++ {
			flags := 2 | rawFlags<<2
			key, source, substitution, err := loader.classicTexture("a.blp", rawFlags, flags, 0)
			asset := loader.textures[key]
			if err != nil || substitution.Feature != "" || key != classicTextureIdentity(want, flags) || keys[key] || source == (render.LogicalSourceKey{}) || asset.NativeSamplerFlags != flags || !asset.ModelSampler || asset.Sampling != render.SamplingExistingModel || asset.RepeatU != (flags&4 != 0) || asset.RepeatV != (flags&8 != 0) {
				t.Fatal("调色板全sampler或完整原级键改变", rawFlags, err, substitution)
			}
			keys[key] = true
		}
		again, source, substitution, err := loader.classicTexture("a.tga", 0, 2, 7)
		if reused, _ := loader.textures[again].ModelBLP1Allocation(); err != nil || substitution.Feature != "" || again != original.Key || reused != identity || source == model.Textures[0].SourceKey {
			t.Fatal("调色板请求命中丢失原源或当前声明", err)
		}
		actual := loader.source("a.blp")
		if actual.Path != "a.blp" || actual.Source != "map" || actual.Bytes != len(raw) || !bytes.Equal(raw, frozen) {
			t.Fatal("调色板保留改变原输入或实际来源", actual)
		}
		descriptors := len(want) * int(unsafe.Sizeof(rendering.TextureMipRGBA{}))
		boundary := pixelBytes - 256 - descriptors
		for _, capacity := range []int{boundary - 1, boundary} {
			probe := &r16ReadProbe{resourceMap: resourceMap{"a.blp": raw}, capacity: capacity}
			candidate, _ := r3Importer(nil)
			candidate.doc = probe
			key, _, substitution, err := candidate.classicTexture("a.blp", 0, 2, 0)
			asset := candidate.textures[key]
			id, _ := asset.ModelBLP1Allocation()
			if err != nil || substitution.Feature != "" || key != original.Key || (id != nil) != (capacity < boundary) || probe.reads != 1 || probe.viewReads != 0 {
				t.Fatal("调色板容量与元数据的严格经济边界错误", capacity, err)
			}
			for n, level := range want {
				if capacity < boundary && asset.Levels[n].Pixels != nil || capacity == boundary && !bytes.Equal(asset.Levels[n].Pixels, level.Pixels) {
					t.Fatal("经济或不经济调色板的实际表示错误", capacity, n)
				}
			}
		}
	})
	t.Run("成功请求复用原纹理和来源", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		probe := &r16ReadProbe{resourceMap: resourceMap{"a.blp": raw}}
		loader, _ := r3Importer(nil)
		loader.doc = probe
		first, firstSource, substitution, err := loader.classicTexture("A.BLP", 0, 2, 0)
		if err != nil || substitution.Feature != "" || probe.reads != 1 {
			t.Fatal("首个JPEG请求未完整读取", err, substitution, probe.reads)
		}
		asset := loader.textures[first]
		encoded, _ := asset.ModelBLP1Allocation()
		if encoded == nil || len(asset.Levels) != 3 || asset.Levels[1].Width != 32 || asset.Levels[2].Width != 16 {
			t.Fatal("首个请求没有保留JPEG原编码和全部原级", asset.Levels)
		}
		stage := &modelPreparationStage{bank: loader.modelBank()}
		loader.modelStage = stage
		again, changedSource, substitution, err := loader.classicTexture("a.tga", 0, 2, 7)
		if err != nil || substitution.Feature != "" || again != first || changedSource == firstSource || probe.reads != 1 {
			t.Fatal("重复请求未复用内容或丢失本次声明来源", err, substitution, probe.reads)
		}
		if got := stage.sources["a.blp"]; got != loader.source("a.blp") || got.Path != "a.blp" || stage.held == 0 {
			t.Fatal("命中未为当前候选预付并记录胜出来源", got, stage.held)
		}
		if reused, _ := loader.textures[again].ModelBLP1Allocation(); reused != encoded {
			t.Fatal("重复请求没有复用原JPEG编码源")
		}
		stage.release(stage.held)
		loader.modelStage = nil
		independent, _ := r3Importer(resourceMap{"a.blp": raw})
		wantKey, wantSource, _, err := independent.classicTexture("a.tga", 0, 2, 7)
		if err != nil || wantKey != again || wantSource != changedSource {
			t.Fatal("命中改变了本次逻辑来源或内容键", err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		loader.ctx = ctx
		cancel()
		if _, _, _, err = loader.classicTexture("a.blp", 0, 2, 0); !errors.Is(err, context.Canceled) || probe.reads != 1 {
			t.Fatal("缓存命中没有先检查取消", err, probe.reads)
		}
		loader.ctx = context.Background()
		stage = &modelPreparationStage{bank: loader.modelBank()}
		loader.modelStage = stage
		stage.bank.limit = 1
		if _, _, _, err = loader.classicTexture("a.blp", 0, 2, 0); err == nil || probe.reads != 1 || stage.held != 0 || len(stage.sources) != 0 {
			t.Fatal("命中来源预算拒绝后仍登记或读取", err, probe.reads)
		}
		stage.bank.limit = ModelColdLimitBytes
		loader.modelStage = nil
		wrapped, _, _, err := loader.classicTexture("a.blp", 1, 6, 0)
		if err != nil || wrapped == first || probe.reads != 2 || !loader.textures[wrapped].RepeatU || loader.textures[wrapped].NativeSamplerFlags != 6 {
			t.Fatal("不同完整采样标志错误复用请求", err, probe.reads)
		}
		freshProbe := &r16ReadProbe{resourceMap: resourceMap{"a.blp": raw}}
		fresh, _ := r3Importer(nil)
		fresh.doc = freshProbe
		if _, _, _, err = fresh.classicTexture("a.blp", 0, 2, 0); err != nil || freshProbe.reads != 1 {
			t.Fatal("新准备错误借用了前次请求缓存", err, freshProbe.reads)
		}
	})
	t.Run("真实文档纹理共享和普通读取隔离", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		palette := fixtureMips()
		pixel := r2TGA(1, 1, []byte{12, 34, 56, 255})
		document := r86uTextureDocument(t, resourceMap{"a.blp": raw, "palette.blp": palette, "pixel.tga": pixel,
			"model.mdl": r16ResourceSource(false, false, 2), "table.txt": []byte("[纹理]\nvalue=1\n")})
		loader, _ := r3Importer(nil)
		loader.doc = document
		borrowed, lease, err := loader.modelReadClassicTextureLease("a.blp")
		if err != nil {
			t.Fatal("真实文档首次纹理读取失败", err)
		}
		view, err := document.ReadOriginalTextureView("a.blp")
		if err != nil || len(borrowed) == 0 || len(view) != len(raw) || &borrowed[0] != &view[0] || cap(borrowed) != cap(view) {
			t.Fatal("专用读取没有借同一正文及真实容量", err)
		}
		lease.close()
		ordinary, release, err := loader.modelRead("a.blp")
		if err != nil {
			t.Fatal(err)
		}
		if &ordinary[0] == &view[0] {
			t.Fatal("普通模型读取借用了文档纹理正文")
		}
		ordinary[0] ^= 0xff
		release()
		ordinary, err = loader.read("a.blp")
		if err != nil || &ordinary[0] == &view[0] || !bytes.Equal(ordinary, raw) {
			t.Fatal("普通读取未保独占副本", err)
		}
		ordinary[0] ^= 0xff
		if !bytes.Equal(view, raw) || loader.modelBank().cost != (ModelPreparationCost{}) {
			t.Fatal("普通副本改写了原纹理或读取信用未归还")
		}
		for _, name := range []string{"model.mdl", "table.txt", "war3map.w3e", "war3map.doo"} {
			original, err := document.ReadOriginalMember(name)
			if err != nil {
				t.Fatal(err)
			}
			copyBody, release, err := loader.modelRead(name)
			if err != nil || !bytes.Equal(copyBody, original) {
				t.Fatal("普通原成员读取变化", name, err)
			}
			copyBody[0] ^= 0xff
			release()
			again, err := loader.read(name)
			if err != nil || !bytes.Equal(again, original) {
				t.Fatal("普通MDL、表或作者成员失去副本隔离", name, err)
			}
		}
		whiteLevels := make([]rendering.TextureMipRGBA, 3)
		for n, size := range []uint32{64, 32, 16} {
			whiteLevels[n] = rendering.TextureMipRGBA{Width: size, Height: size, Pixels: bytes.Repeat([]byte{255, 255, 255, 255}, int(size*size))}
		}
		wrapper := &r86uDocumentReader{Document: document}
		independent, _ := r3Importer(nil)
		independent.doc = wrapper
		for _, tc := range []struct {
			name   string
			raw    []byte
			levels []rendering.TextureMipRGBA
		}{
			{"a.blp", raw, whiteLevels},
			{"palette.blp", palette, []rendering.TextureMipRGBA{
				{Width: 4, Height: 4, Pixels: bytes.Repeat([]byte{255, 0, 0, 255}, 16)},
				{Width: 2, Height: 2, Pixels: bytes.Repeat([]byte{0, 255, 0, 255}, 4)},
				{Width: 1, Height: 1, Pixels: []byte{0, 0, 255, 255}},
			}},
			{"pixel.tga", pixel, []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{12, 34, 56, 255}}}},
		} {
			key, source, substitution, err := loader.classicTexture(tc.name, 0, 2, 0)
			wantKey := classicTextureIdentity(tc.levels, 2)
			if tc.name == "a.blp" {
				wantKey = fixtureR86aeJPEGKey(tc.raw, 2)
			}
			if err != nil || substitution.Feature != "" || key != wantKey {
				t.Fatal("真实只读纹理未采用对应像素或编码域", tc.name, substitution, err)
			}
			asset := loader.textures[key]
			if len(asset.Levels) != len(tc.levels) {
				t.Fatal("真实只读纹理丢失原mip", tc.name)
			}
			for n, level := range tc.levels {
				if asset.Levels[n].Width != level.Width || asset.Levels[n].Height != level.Height || tc.name != "a.blp" && !bytes.Equal(asset.Levels[n].Pixels, level.Pixels) {
					t.Fatal("真实只读纹理改变原级尺寸或RGBA", tc.name, n)
				}
			}
			beforeReads := wrapper.reads
			sameKey, sameSource, otherSubstitution, err := independent.classicTexture(tc.name, 0, 2, 0)
			if err != nil || otherSubstitution.Feature != "" || sameKey != key || sameSource != source || wrapper.reads != beforeReads+1 {
				t.Fatal("嵌入Doc的未知wrapper绕过普通读取或改变逻辑来源", tc.name, err, wrapper.reads)
			}
			actual := loader.source(tc.name)
			after, err := document.ReadOriginalTextureView(tc.name)
			if err != nil || !bytes.Equal(after, tc.raw) || actual.Source != "map" || actual.Path != tc.name || actual.Bytes != len(tc.raw) {
				t.Fatal("纹理解码改写原输入或丢失地图来源", tc.name, actual, err)
			}
		}
		asset := loader.textures[fixtureR86aeJPEGKey(raw, 2)]
		identity, encodedBytes := asset.ModelBLP1Allocation()
		if identity == nil || encodedBytes < uint64(cap(view)) || asset.ModelBLP1DecodeWorkspace() == 0 {
			t.Fatal("真实经济JPEG没有强持原编码及首用额度")
		}
		if err := document.Close(); err != nil {
			t.Fatal(err)
		}
		if afterIdentity, afterBytes := asset.ModelBLP1Allocation(); afterIdentity != identity || afterBytes != encodedBytes || !bytes.Equal(view, raw) {
			t.Fatal("文档关闭改变了已移交编码源或只读正文")
		}
	})
}
func TestR3SceneImportLogicalSourcesKeepEncounterOrderAndRecoverCatalog(t *testing.T) {
	files := r3ModelFiles()
	files[`models\alias.mdx`] = append([]byte(nil), files[`models\tree.mdx`]...)
	i, _ := r3Importer(files)
	probe := &r6CliffMap{files: files}
	i.doc = probe
	a := Profile{Path: `models\tree.mdx`}
	b := Profile{Path: `models\alias.mdx`}
	first, err := i.model(&a)
	if err != nil {
		t.Fatal(err)
	}
	firstReads := len(probe.reads)
	second, err := i.model(&b)
	if err != nil {
		t.Fatal(err)
	}
	if first.Key != second.Key || first.SourceKey == second.SourceKey {
		t.Fatal("源身份与GPU内容未分离")
	}
	if len(probe.reads) != firstReads+1 || probe.reads[firstReads] != `models\alias.mdx` || !reflect.DeepEqual(first.Textures, second.Textures) {
		t.Fatal("别名模型重复读取贴图或改变贴图来源", probe.reads)
	}
	i.registerModel(second)
	i.registerModel(first)
	i.registerModel(second)
	if !reflect.DeepEqual(i.modelOrder, []modelIdentity{{second.Key, second.SourceKey}, {first.Key, first.SourceKey}}) {
		t.Fatal("按哈希/重复登记改变源序")
	}
	previous := &Prepared{Scene: render.InitialScene{Models: []render.ModelAsset{second, first}}}
	fresh := &Prepared{Scene: render.InitialScene{Models: []render.ModelAsset{first, second}}}
	if err = retainModelSourceOrder(previous, fresh); err != nil || fresh.Scene.Models[0].SourceKey != second.SourceKey {
		t.Fatal("恢复没保原源序", err)
	}
	fresh.Scene.Models[0].SourceKey = render.LogicalSourceKey{9}
	if retainModelSourceOrder(previous, fresh) == nil {
		t.Fatal("恢复静默接受catalog变化")
	}
}
func TestR3SceneImportModelSamplingIdentityCoversWrapAndEveryMip(t *testing.T) {
	levels, err := textureLevels("a.blp", fixtureMips())
	if err != nil {
		t.Fatal(err)
	}
	keys := map[render.AssetKey]bool{}
	for raw := uint32(0); raw < 4; raw++ {
		flags, e := classicSamplerFlags(raw)
		if e != nil || flags != 2|(raw&1)<<2|(raw&2)<<2 {
			t.Fatal(flags, e)
		}
		key := classicTextureIdentity(levels, flags)
		if keys[key] {
			t.Fatal("不同wrap被GPU身份合并")
		}
		keys[key] = true
	}
	if _, err = classicSamplerFlags(4); err == nil {
		t.Fatal("未知TEXS采样声明未拒绝")
	}
	copyLevels := append([]rendering.TextureMipRGBA(nil), levels...)
	copyLevels[2].Pixels = append([]byte(nil), copyLevels[2].Pixels...)
	copyLevels[2].Pixels[0] ^= 1
	if classicTextureIdentity(levels, 2) == classicTextureIdentity(copyLevels, 2) {
		t.Fatal("模型key遗漏后级mip")
	}
	if classicTextureIdentity(levels, 2) == textureIdentity(levels, 2) {
		t.Fatal("新旧采样profile没有独立身份")
	}
	t.Run("JPEG编码域固定字节与全部采样位", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		loader, _ := r3Importer(resourceMap{"encoded.blp": raw})
		key, _, substitution, err := loader.classicTexture("encoded.blp", 3, 14, 0)
		if err != nil || substitution.Feature != "" || key != fixtureR86aeJPEGKey(raw, 14) {
			t.Fatal("生产入口未采用冻结编码Key格式", err, substitution, key)
		}
		asset := loader.textures[key]
		if id, _ := asset.ModelBLP1Allocation(); id == nil || len(asset.Levels) != 3 {
			t.Fatal("编码Key夹具未进入真实编码源")
		}
		seen := map[render.AssetKey]bool{}
		for flags := uint32(0); flags < 64; flags++ {
			got := classicEncodedJPEGTextureIdentity(raw, asset.Levels, flags)
			if got != fixtureR86aeJPEGKey(raw, flags) || seen[got] {
				t.Fatal("编码域遗漏完整采样位或改变冻结格式", flags)
			}
			seen[got] = true
		}
	})
	t.Run("JPEG到1x1后的未读槽仍参与完整编码Key", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		// 已冻结第三段为16×16白JPEG，可覆盖8/4/2/1四级；不重编码或改期望像素。
		offset := binary.LittleEndian.Uint32(raw[28+2*4:])
		size := binary.LittleEndian.Uint32(raw[92+2*4:])
		for level := 3; level <= 6; level++ {
			binary.LittleEndian.PutUint32(raw[28+level*4:], offset)
			binary.LittleEndian.PutUint32(raw[92+level*4:], size)
		}
		junk := bytes.Clone(raw)
		binary.LittleEndian.PutUint32(junk[28+7*4:], ^uint32(0))
		binary.LittleEndian.PutUint32(junk[92+7*4:], 31)
		loader, _ := r3Importer(resourceMap{"chain.blp": raw, "junk.blp": junk})
		first, _, substitution, err := loader.classicTexture("chain.blp", 0, 2, 0)
		if err != nil || substitution.Feature != "" {
			t.Fatal("合法到1x1链被拒", err, substitution)
		}
		second, _, substitution, err := loader.classicTexture("junk.blp", 0, 2, 0)
		if err != nil || substitution.Feature != "" || first == second || len(loader.textures[first].Levels) != 7 || len(loader.textures[second].Levels) != 7 {
			t.Fatal("未读槽被拒或未进入完整编码身份", err, substitution)
		}
		decoded, err := textureLevels("junk.blp", junk)
		if err != nil || len(decoded) != 7 || !bytes.Equal(decoded[6].Pixels, []byte{255, 255, 255, 255}) {
			t.Fatal("未读垃圾改变原native像素或旧默认入口", err)
		}
	})
}

// Size与Read为同一map故障源；尺寸可读不等于正文必定可读。
type r3MapReadFailure struct {
	sizeCalls, readCalls int
	err                  error
}

func (m *r3MapReadFailure) OriginalMemberSize(string) (uint64, error) {
	m.sizeCalls++
	return 32, nil
}
func (m *r3MapReadFailure) ReadOriginalMember(string) ([]byte, error) {
	m.readCalls++
	return nil, m.err
}

func TestR3SceneImportFormatPriorityAndCorruptReadStayDistinct(t *testing.T) {
	files := r3ModelFiles()
	files[`a.tga`] = r2TGA(1, 1, []byte{12, 34, 56, 255})
	i, _ := r3Importer(files)
	goodTextureProbe := &r16ReadProbe{resourceMap: files}
	i.doc = goodTextureProbe
	key, firstSource, _, err := i.classicTexture("a.BLP", 0, 2, 0)
	if err != nil || i.textures[key].Levels[0].Width != 1 || i.textures[key].Levels[0].Pixels[0] != 12 {
		t.Fatal("普通加载没有按TGA再BLP真实顺序", err)
	}
	again, secondSource, _, err := i.classicTexture("a.TGA", 0, 2, 0)
	if err != nil || again != key || firstSource == secondSource || goodTextureProbe.reads != 1 || i.textures[again].Levels[0].Pixels[0] != 12 {
		t.Fatal("TGA胜出后的请求未复用或丢失本次逻辑来源", err, goodTextureProbe.reads)
	}
	files[`a.tga`] = []byte("broken")
	i, _ = r3Importer(files)
	badTextureProbe := &r16ReadProbe{resourceMap: files}
	i.doc = badTextureProbe
	// R81起坏TGA按原197F80换默认纹理：照画替代并记坏读，但仍不得被同名BLP掩盖。
	key, _, substitution, err := i.classicTexture("a.blp", 0, 2, 0)
	if err != nil || substitution.Feature != "模型贴图坏读替代" || !strings.Contains(substitution.Detail, "a.tga") || len(i.textures[key].Levels) != 1 || i.textures[key].Levels[0].Pixels[0] != 255 {
		t.Fatal("坏TGA未按坏读替代或被BLP掩盖", substitution, err)
	}
	_, _, repeated, err := i.classicTexture("a.blp", 0, 2, 0)
	if err != nil || repeated != substitution || badTextureProbe.reads != 2 {
		t.Fatal("坏正文替代被缓存或改变诊断", err, repeated, badTextureProbe.reads)
	}
	files[`a.tga`] = r2TGA(1, 1, []byte{12, 34, 56, 255})
	key, _, substitution, err = i.classicTexture("a.blp", 0, 2, 0)
	if err != nil || substitution.Feature != "" || badTextureProbe.reads != 3 || i.textures[key].Levels[0].Pixels[0] != 12 {
		t.Fatal("坏正文修复后仍复用替代", err, substitution, badTextureProbe.reads)
	}
	delete(files, `a.tga`)
	delete(files, `c.blp`)
	i, _ = r3Importer(files)
	p := Profile{Path: `models\tree.mdx`}
	// R81b起缺图按原生换默认纹理；只由未来KMTF可达的c.blp仍须冷准备并记“缺失”，不被Stand初始状态掩盖。
	model, err := i.model(&p)
	if err != nil || !strings.Contains(r81Unsupported(model, "模型贴图缺失替代"), "c.blp") {
		t.Fatal("缺未来KMTF纹理被Stand初始状态掩盖或未记缺失", err, model.Unsupported)
	}
	bad := errors.New("明确地图坏读")
	game := &resourceGame{files: files}
	mapSource := &r3MapReadFailure{err: bad}
	i = &importer{ctx: context.Background(), doc: mapSource, game: game, textures: map[render.AssetKey]render.TextureAsset{}}
	var readError *ResourceReadError
	if _, _, _, err = i.classicTexture("a.blp", 0, 2, 0); !errors.Is(err, bad) || !errors.As(err, &readError) || readError.Source != "map" || readError.Path != "a.tga" || mapSource.sizeCalls != 1 || mapSource.readCalls != 1 || game.reads != 0 {
		t.Fatal("坏地图覆盖被客户端掩盖", err)
	}
	if _, _, _, err = i.classicTexture("a.blp", 0, 2, 0); !errors.Is(err, bad) || mapSource.sizeCalls != 2 || mapSource.readCalls != 2 {
		t.Fatal("真实I/O错误被缓存", err, mapSource.readCalls)
	}
	missingFiles := resourceMap{}
	missing, _ := r3Importer(missingFiles)
	_, _, absent, err := missing.classicTexture("later.blp", 0, 2, 0)
	if err != nil || absent.Feature != "模型贴图缺失替代" {
		t.Fatal("明确缺失分类改变", err, absent)
	}
	missingFiles["later.blp"] = fixtureMips()
	_, _, present, err := missing.classicTexture("later.blp", 0, 2, 0)
	if err != nil || present.Feature != "" {
		t.Fatal("缺失替代被缓存", err, present)
	}
	t.Run("坏JPEG与不经济JPEG保原分派", func(t *testing.T) {
		tiny := fixtureJPEGRepeatedOnePixelMips(t)
		loader, _ := r3Importer(resourceMap{"tiny.blp": tiny})
		key, _, substitution, e := loader.classicTexture("tiny.blp", 0, 2, 0)
		if e != nil || substitution.Feature != "" {
			t.Fatal("合法小JPEG被替代", substitution, e)
		}
		if id, _ := loader.textures[key].ModelBLP1Allocation(); id != nil || len(loader.textures[key].Levels[0].Pixels) == 0 {
			t.Fatal("不经济JPEG没有保原像素")
		}
		broken := fixtureR86pModelJPEG(t)
		offset := binary.LittleEndian.Uint32(broken[28:])
		broken[offset] = 0
		loader, _ = r3Importer(resourceMap{"bad.blp": broken})
		key, _, substitution, e = loader.classicTexture("bad.blp", 0, 2, 0)
		if e != nil || substitution.Feature != "模型贴图坏读替代" || len(loader.textures[key].Levels) != 1 || !bytes.Equal(loader.textures[key].Levels[0].Pixels, []byte{255, 255, 255, 255}) {
			t.Fatal("坏JPEG未保原白替代", substitution, e)
		}
	})
	t.Run("经济JPEG未选熵坏尾仍冷白替代", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		broken := bytes.Clone(raw)
		offset := int(binary.LittleEndian.Uint32(broken[28+2*4:]))
		size := int(binary.LittleEndian.Uint32(broken[92+2*4:]))
		scan := broken[offset : offset+size]
		sos := bytes.Index(scan, []byte{0xff, 0xda})
		if sos < 0 || sos+4 > len(scan) {
			t.Fatal("冻结JPEG夹具缺少SOS")
		}
		// 保SOF与完整SOS但截去所有MCU熵；仅首级采样不能把坏第三原级拖到首绑。
		entropy := sos + 2 + int(binary.BigEndian.Uint16(scan[sos+2:]))
		binary.LittleEndian.PutUint32(broken[92+2*4:], uint32(entropy))
		files := resourceMap{"entropy.blp": broken}
		loader, game := r3Importer(files)
		game.files["entropy.blp"] = raw
		key, _, substitution, err := loader.classicTexture("entropy.blp", 0, 0, 0)
		if err != nil || substitution.Feature != "模型贴图坏读替代" || game.reads != 0 || len(loader.classicTextureCache) != 0 || !bytes.Equal(loader.textures[key].Levels[0].Pixels, []byte{255, 255, 255, 255}) {
			t.Fatal("未选熵坏尾未冷替代、转客户端或缓存失败", err, substitution)
		}
		files["entropy.blp"] = raw
		key, _, substitution, err = loader.classicTexture("entropy.blp", 0, 0, 0)
		if id, _ := loader.textures[key].ModelBLP1Allocation(); err != nil || substitution.Feature != "" || id == nil || len(loader.textures[key].Levels) != 3 {
			t.Fatal("修正熵数据后仍复用白替代", err, substitution)
		}
	})
	t.Run("调色板未选坏尾先白替代且失败请求不缓存", func(t *testing.T) {
		raw := fixtureR86zModelPalette()
		broken := bytes.Clone(raw)
		binary.LittleEndian.PutUint32(broken[92+2*4:], 16*16*2-1)
		files := resourceMap{"palette.blp": broken}
		loader, game := r3Importer(files)
		game.files["palette.blp"] = raw
		key, _, substitution, err := loader.classicTexture("palette.blp", 0, 0, 0)
		if err != nil || substitution.Feature != "模型贴图坏读替代" || game.reads != 0 || len(loader.textures[key].Levels) != 1 || !bytes.Equal(loader.textures[key].Levels[0].Pixels, []byte{255, 255, 255, 255}) || len(loader.classicTextureCache) != 0 {
			t.Fatal("仅首级采样绕过坏尾或错误转客户端", err, substitution)
		}
		files["palette.blp"] = raw
		key, _, substitution, err = loader.classicTexture("palette.blp", 0, 0, 0)
		identity, _ := loader.textures[key].ModelBLP1Allocation()
		if err != nil || substitution.Feature != "" || identity == nil || len(loader.textures[key].Levels) != 3 || game.reads != 0 {
			t.Fatal("修正后调色板请求仍借坏源替代", err, substitution)
		}
	})
	t.Run("未知同名口和嵌入文档不绕过失败语义", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		probe := &r16ReadProbe{resourceMap: resourceMap{"a.blp": raw}, drift: true}
		loader, game := r3Importer(nil)
		loader.doc = probe
		if _, _, _, err := loader.classicTexture("a.blp", 0, 2, 0); err == nil || !strings.Contains(err.Error(), "来源/尺寸漂移") || probe.reads != 1 || probe.viewReads != 0 || game.reads != 0 || loader.modelBank().cost != (ModelPreparationCost{}) {
			t.Fatal("未知同名View绕过尺寸漂移或泄漏读取信用", err, probe.reads, probe.viewReads)
		}
		document := r86uTextureDocument(t, resourceMap{"a.blp": raw})
		bad := errors.New("嵌入文档wrapper明确坏读")
		wrapper := &r86uDocumentReader{Document: document, err: bad}
		loader, game = r3Importer(nil)
		loader.doc = wrapper
		game.files["a.blp"] = raw
		var readError *ResourceReadError
		if _, _, _, err := loader.classicTexture("a.blp", 0, 2, 0); !errors.Is(err, bad) || !errors.As(err, &readError) || readError.Source != "map" || readError.Path != "a.blp" || wrapper.reads != 1 || game.reads != 0 || loader.modelBank().cost != (ModelPreparationCost{}) {
			t.Fatal("方法提升绕过wrapper坏读或被客户端掩盖", err, wrapper.reads, game.reads)
		}
	})
	t.Run("真实文档缺失回退和关闭取消保持", func(t *testing.T) {
		document := r86uTextureDocument(t, nil)
		pixel := []byte{12, 34, 56, 255}
		loader, game := r3Importer(nil)
		loader.doc = document
		game.files["client.tga"] = r2TGA(1, 1, pixel)
		key, source, substitution, err := loader.classicTexture("client.blp", 0, 2, 0)
		want := []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: pixel}}
		actual := loader.source("client.tga")
		if err != nil || substitution.Feature != "" || key != classicTextureIdentity(want, 2) || source == (render.LogicalSourceKey{}) || game.reads != 1 || actual.Source != "client/patch.mpq" || actual.Path != "client.tga" {
			t.Fatal("专用地图缺失改变原客户端来源或像素", err, substitution, actual, game.reads)
		}
		if err := document.Close(); err != nil {
			t.Fatal(err)
		}
		closed, _ := r3Importer(nil)
		closed.doc = document
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		closed.ctx = ctx
		if _, _, _, err := closed.classicTexture("closed.blp", 0, 2, 0); !errors.Is(err, context.Canceled) || closed.modelBank().cost != (ModelPreparationCost{}) {
			t.Fatal("关闭文档的专用读取没有先保取消", err)
		}
		closed.ctx = context.Background()
		var readError *ResourceReadError
		if _, _, _, err := closed.classicTexture("closed.blp", 0, 2, 0); !errors.Is(err, editdoc.ErrClosed) || !errors.As(err, &readError) || readError.Source != "map" || closed.modelBank().cost != (ModelPreparationCost{}) {
			t.Fatal("专用读取改变关闭错误或泄漏信用", err)
		}
	})
}
func r3ColorMods(t *testing.T, entries []obj.Entry, leveled bool) *obj.Table {
	t.Helper()
	data, err := (&obj.Table{Version: 2, Leveled: leveled, Entries: entries}).Build()
	if err != nil {
		t.Fatal(err)
	}
	table, err := obj.ParsePreservingTail(data, leveled)
	if err != nil {
		t.Fatal(err)
	}
	return table
}
func TestR3SceneImportDefinitionColorUsesActualVariationAndTypedInheritance(t *testing.T) {
	id := [4]byte{'T', 'E', 'S', 'T'}
	child := [4]byte{'X', '0', '0', '0'}
	grand := [4]byte{'X', '0', '0', '1'}
	row := map[string]string{"vertr01": "10", "vertg01": "20", "vertb01": "30", "vertr02": "40", "vertg02": "50", "vertb02": "60"}
	table := r3ColorMods(t, []obj.Entry{{OldID: id, NewID: child, Block: obj.CustomBlock, Mods: []obj.Modification{{FieldID: [4]byte{'d', 'v', 'r', '1'}, Type: obj.ValueInt, Level: 2, Value: 70}}}, {OldID: child, NewID: grand, Block: obj.CustomBlock, Mods: []obj.Modification{{FieldID: [4]byte{'d', 'v', 'b', '1'}, Type: obj.ValueInt, Level: 2, Value: 80}}}}, true)
	rgb, source, err := definitionColor(row, table, grand, "doodad", 1)
	if err != nil || rgb != [3]byte{70, 50, 80} || !strings.Contains(source, "覆盖") {
		t.Fatal(rgb, source, err)
	}
	rgb, _, err = definitionColor(row, table, grand, "doodad", 0)
	if err != nil || rgb != [3]byte{10, 20, 30} {
		t.Fatal("variation覆盖误用到别的槽", rgb, err)
	}
	p := Profile{DefinitionRGB: [3]byte{70, 50, 80}, DefinitionScale: 2, Asset: render.AssetKey{1}, ModelSourceKey: render.LogicalSourceKey{2}}
	o := ObjectFor(editdoc.Placement{Life: 1, Scale: [3]float32{1, 2, -3}}, p)
	if o.Appearance.DefinitionRGB != p.DefinitionRGB || o.Appearance.Opacity != 255 || o.Appearance.EffectiveScale != [3]float32{2, 4, -6} {
		t.Fatal("Life当透明度或有效scale丢失", o.Appearance)
	}
}
func TestR3SceneImportDefinitionColorSparseDefaultsRejectMalformedValues(t *testing.T) {
	id := [4]byte{'T', 'E', 'S', 'T'}
	rgb, source, err := definitionColor(map[string]string{"colorr": "", "colorg": "_", "colorb": "-"}, nil, id, "destructible", 0)
	if err != nil || rgb != [3]byte{255, 255, 255} || !strings.Contains(source, "V2") {
		t.Fatal("稀疏参考默认来源丢失", rgb, source, err)
	}
	for _, value := range []string{"bad", "NaN", "Inf", "256", "-1", "1.5"} {
		if _, _, err = definitionColor(map[string]string{"colorr": value}, nil, id, "destructible", 0); err == nil {
			t.Fatal("坏颜色降级白色", value)
		}
	}
	for _, typ := range []int32{obj.ValueReal, obj.ValueUnreal, obj.ValueString} {
		table := r3ColorMods(t, []obj.Entry{{OldID: id, Block: obj.OriginalBlock, Mods: []obj.Modification{{FieldID: [4]byte{'b', 'v', 'c', 'r'}, Type: typ, Real: 50, String: "50"}}}}, false)
		if _, _, err = definitionColor(nil, table, id, "destructible", 0); err == nil {
			t.Fatal("坏typed颜色被接纳", typ)
		}
	}
}
func TestR3SceneImportUnsupportedMaterialCannotPoisonWholeScene(t *testing.T) {
	t.Run("RenderMode1保完整冷层与可达采样", func(t *testing.T) {
		plainImporter, _ := r3Importer(r3ModelFiles())
		plain, err := plainImporter.model(&Profile{Path: `models\tree.mdx`})
		if err != nil {
			t.Fatal(err)
		}
		data := r3SourceModel()
		at := strings.Index(string(data), "MTLS")
		if at < 0 {
			t.Fatal("夹具缺MTLS")
		}
		binary.LittleEndian.PutUint32(data[at+16:], 1)
		files := r3ModelFiles()
		files[`models\tree.mdx`] = data
		i, client := r3Importer(files)
		model, err := i.model(&Profile{Path: `models\tree.mdx`})
		if err != nil {
			t.Fatal("原父RenderMode1未进入完整普通冷链", err)
		}
		before, after := plain.Definition.ExportGeometry(), model.Definition.ExportGeometry()
		if len(after.Materials) != 1 || after.Materials[0].RenderMode != 1 || after.Materials[0].PriorityPlane != before.Materials[0].PriorityPlane || len(after.Materials[0].Layers) != 1 || after.Materials[0].Layers[0].StaticAlpha != 0 || !reflect.DeepEqual(after.Materials[0].Layers, before.Materials[0].Layers) || !reflect.DeepEqual(after.Geosets, before.Geosets) {
			t.Fatal("父word被归零、白化或篡改原隐藏层/GEOS", after)
		}
		if model.Key == plain.Key || model.SourceKey == plain.SourceKey || model.RuntimeSourceKey == plain.RuntimeSourceKey || len(model.Textures) != 3 || !reflect.DeepEqual(model.Textures, plain.Textures) || !reflect.DeepEqual(model.Definition.TextureRequirements(), plain.Definition.TextureRequirements()) || len(model.Unsupported) != 0 || client.reads != 0 {
			t.Fatal("父word源身份、KMTF完整可达纹理或消费者资格丢失", model)
		}
		world := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
		baseline, flagged := plain.Definition.NewSampler(), model.Definition.NewSampler()
		oldState, err := plain.Definition.NewScalarState()
		if err != nil {
			t.Fatal(err)
		}
		gotState, err := model.Definition.NewScalarState()
		if err != nil {
			t.Fatal(err)
		}
		for _, sample := range []struct {
			sequence, frame, texture int32
		}{{0, 0, 0}, {0, 100, 1}, {1, 200, 2}} {
			input := mdx.ClassicSampleInput{Time: mdx.ClassicTime{Sequence: sample.sequence, FrameMS: sample.frame}, InstanceWorld: world, Opacity: 255}
			// 沿当前Game标量入口，各定义分别准备同时间／opacity的票据，不跨定义复用。
			scalarInput := mdx.ClassicScalarPrepareInput{Time: input.Time, Opacity: input.Opacity, PreF: true}
			oldState, input.Scalar, err = plain.Definition.PrepareScalar(oldState, scalarInput)
			if err != nil {
				t.Fatal("原定义标量准备失败", sample, err)
			}
			old, oldErr := baseline.Sample(input)
			gotState, input.Scalar, err = model.Definition.PrepareScalar(gotState, scalarInput)
			if err != nil {
				t.Fatal("RenderMode1定义标量准备失败", sample, err)
			}
			got, gotErr := flagged.Sample(input)
			if oldErr != nil || gotErr != nil || len(got.Layers) != 1 || got.Layers[0].TextureID != sample.texture || !reflect.DeepEqual(got.Layers, old.Layers) || !reflect.DeepEqual(got.Geosets, old.Geosets) || !reflect.DeepEqual(got.Groups, old.Groups) {
				t.Fatal("父word另造采样/颜色分支或遗漏未来KMTF", sample, got, oldErr, gotErr)
			}
		}
	})
	for _, tc := range []struct {
		name   string
		offset int
		value  uint32
	}{{"RenderMode", 8, 2}, {"RenderMode组合", 8, 3}, {"Sphere", 28, 2}} {
		t.Run(tc.name, func(t *testing.T) {
			data := r3SourceModel()
			at := strings.Index(string(data), "MTLS")
			if at < 0 {
				t.Fatal("夹具")
			}
			binary.LittleEndian.PutUint32(data[at+8+tc.offset:], tc.value)
			files := r3ModelFiles()
			files[`models\tree.mdx`] = data
			i, _ := r3Importer(files)
			p := Profile{Path: `models\tree.mdx`}
			var err error
			if tc.name == "Sphere" {
				_, err = i.modelRequest(&p, false)
			} else {
				model, err := i.model(&p)
				if err != nil || model.Definition == nil || model.Definition.Info().MaterialDomain != mdx.ClassicMaterialGameD3D9 || len(model.Textures) != 3 || len(model.Unsupported) != 0 {
					t.Fatal("Game父原字未进入完整冷模型／纹理链", tc.value, err)
				}
				geometry := model.Definition.ExportGeometry()
				if len(geometry.Materials) != 1 || geometry.Materials[0].RenderMode != tc.value || geometry.Materials[0].Layers[0].StaticAlpha != 0 {
					t.Fatal("Game父字被归零或白化原隐藏层", geometry)
				}
				return
			}
			if err == nil {
				t.Fatal("不支持主材质仍进入GPU目录")
			}
			if len(i.models) != 0 || len(i.modelOrder) != 0 || len(i.modelCache) != 0 || len(i.textures) != 0 || len(i.textureCache) != 0 || len(i.modelConsumer) != 0 {
				t.Fatal("失败留下半模型/纹理/消费者目录")
			}
		})
	}
}

func TestR3SceneImportTextMDLFallbackKeepsActualFormat(t *testing.T) {
	source := []byte(`Version { FormatVersion 800, }
 Model "fallback" { NumGeosets 1, }
 Textures 1 { Bitmap { Image "a.blp", } }
 Materials 1 { Material { Layer { FilterMode None, static TextureID 0, } } }
 Geoset {
  Vertices 3 { {0,0,0}, {1,0,0}, {0,1,0}, }
  Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
  TVertices 3 { {0,0}, {1,0}, {0,1}, }
  VertexGroup { 255,255,255, }
  Faces 1 3 { Triangles { {0,1,2}, } }
  Groups 1 1 { Matrices {0}, }
  MaterialID 0, SelectionGroup 0,
 }`)
	i, _ := r3Importer(resourceMap{`models\text.mdl`: source, `a.blp`: fixtureMips()})
	p := Profile{Path: `models\text.MDL`}
	model, err := i.model(&p)
	if err != nil {
		t.Fatal(err)
	}
	if model.Definition.Info().Format != mdx.ClassicTextMDL || !strings.EqualFold(p.Path, "models/text.mdl") {
		t.Fatal("把fallback格式或实际路径记成请求", model.Definition.Info(), p.Path)
	}
}

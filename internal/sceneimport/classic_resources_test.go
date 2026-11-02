package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	"kaijuengine.com/rendering"
	"math"
	"reflect"
	"strings"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/obj"
	"testing"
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
	t.Run("模型JPEG保留原编码与原内容键", func(t *testing.T) {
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
		if len(candidate.textures) != 1 || len(asset.Textures) != 3 || asset.Textures[0].Texture != asset.Textures[1].Texture || asset.Textures[0].SourceKey == asset.Textures[1].SourceKey {
			t.Fatal("同像素来源未复用内容键或混淆逻辑来源", asset.Textures)
		}
		deferred := candidate.textures[asset.Textures[0].Texture]
		id, encodedBytes := deferred.ModelJPEGAllocation()
		if id == nil || encodedBytes < uint64(len(raw)) || deferred.ModelJPEGDecodeWorkspace() == 0 || len(deferred.Levels) != 3 {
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
		if e != nil || baseline.Key != asset.Key || baseline.Textures[0].Texture != asset.Textures[0].Texture {
			t.Fatal("压缩来源改变旧模型或完整像素键", e)
		}
		original := eager.textures[baseline.Textures[0].Texture]
		if originalID, _ := original.ModelJPEGAllocation(); originalID != nil {
			t.Fatal("编码等于像素仍进入压缩分支")
		}
		for n, size := range []int{64, 32, 16} {
			want := bytes.Repeat([]byte{255, 255, 255, 255}, size*size)
			if !bytes.Equal(original.Levels[n].Pixels, want) {
				t.Fatal("夹具原级不等于独立固定白色", n)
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
		encoded, _ := asset.ModelJPEGAllocation()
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
		if reused, _ := loader.textures[again].ModelJPEGAllocation(); reused != encoded {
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
		if id, _ := loader.textures[key].ModelJPEGAllocation(); id != nil || len(loader.textures[key].Levels[0].Pixels) == 0 {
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
		for _, sample := range []struct {
			sequence, frame, texture int32
		}{{0, 0, 0}, {0, 100, 1}, {1, 200, 2}} {
			input := mdx.ClassicSampleInput{Time: mdx.ClassicTime{Sequence: sample.sequence, FrameMS: sample.frame}, InstanceWorld: world, Opacity: 255}
			old, oldErr := baseline.Sample(input)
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

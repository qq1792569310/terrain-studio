package sceneimport

import (
	"bytes"
	"errors"
	"maps"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/special"
)

// 尺寸桩仅查独立容器目录，不读正文；共享旧夹具因此仍走真实size-before-read。
func (m *r6CliffMap) OriginalMemberSize(name string) (uint64, error) {
	key := normalizedResource(name)
	if e := m.bad[key]; e != nil {
		return 0, e
	}
	v, ok := m.files[key]
	if !ok {
		return 0, editdoc.ErrMemberNotFound
	}
	return uint64(len(v)), nil
}
func (m *r9ReadFailureMap) OriginalMemberSize(name string) (uint64, error) {
	v, ok := m.files[normalizedResource(name)]
	if !ok {
		return 0, editdoc.ErrMemberNotFound
	}
	return uint64(len(v)), nil
}
func (g *r6CliffGame) SizeSource(name string) (uint64, string, error) {
	if g.presenceError != nil {
		return 0, "client/patch.mpq", g.presenceError
	}
	v, ok := g.files[normalizedResource(name)]
	if !ok {
		return 0, "client/patch.mpq", ErrMissing
	}
	return uint64(len(v)), "client/patch.mpq", nil
}

var r15HotType = [4]byte{'S', 'C', '0', '1'}
var r15OtherType = [4]byte{'S', 'C', '0', '2'}

func r15ClassifiedCold(t *testing.T, change func(resourceMap, *Prepared), clients ...*gamedata.Client) (*Prepared, *importer, *cliffBuilder, resourceMap) {
	t.Helper()
	raw := []doo.SpecialDoodad{{TypeID: r9Type, Variation: 0xfedcba98, X: 8, Y: 8}, {TypeID: r9Type, Variation: 17, X: 8, Y: 8}, {TypeID: r9Type, Variation: 33, X: 16, Y: 16}}
	files, p := r9ColdFiles(t, raw)
	p.Terrain.CliffIDs = p.Terrain.CliffIDs[:1]
	r9RewriteAuthor(files, p)
	// SLK引号不采用Go转义；路径只含真实单反斜杠，numVar是原I值而非S数字。
	files[`doodads\doodads.slk`] = []byte(`ID;PWXL;N;E
C;X1;Y1;K"ID"
C;X2;K"file"
C;X3;K"numVar"
C;X4;K"pathTex"
C;X5;K"category"
C;X1;Y2;K"SP01"
C;X2;K"models\floor"
C;X3;K1
C;X4;K"p.blp"
C;X5;K"B"
C;X1;Y3;K"SC01"
C;X2;K"models\floor"
C;X3;K1
C;X4;K"p.blp"
C;X5;K"C"
C;X1;Y4;K"SC02"
C;X2;K"models\floor2"
C;X3;K1
C;X4;K"q.blp"
C;X5;K"C"
C;X1;Y5;K"NONE"
C;X2;K"unused"
C;X3;K1
C;X4;K"_"
C;X5;K"C"
`)
	files[`models\floor2.mdx`] = bytes.Clone(files[`models\floor.mdx`])
	files["q.tga"] = r5WaterTGA(12, 8, []byte{1, 2, 3, 0})
	if change != nil {
		change(files, p)
	}
	i, b, ground, table := r9ColdSetup(t, files, p)
	i.logicalCold = true
	if len(clients) != 0 {
		i.game = clients[0]
		p.GameDir, p.GamePaths = clients[0].Dir, clients[0].Paths()
	} else {
		game := i.game.(*r6CliffGame)
		game.files[`ui\worldeditdata.txt`] = []byte("[DoodadCategories]\nC=登记\n")
	}
	if err := i.prepareNativePoints(p); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareSpecial(p, r9Seed(p), table, nil, b, nil); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareR2Resources(p, r9Seed(p), ground, table, nil); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareTerrainCold(p, ground, b, nil); err != nil {
		t.Fatal(err)
	}
	if !p.TopologyReady() {
		t.Fatal("真实固定池/原层根未完整准备", p.Cliffs.TopologyPreparation)
	}
	p.Special.freezeColdFacts(p.Cliffs)
	var err error
	p.Manifest, err = i.newCapabilityManifest(r9Seed(p), nil, capabilityPreparation{Rules: p.Rules, Cliffs: p.Cliffs, Blight: p.Blight, Special: p.Special, SpecialUniverse: p.SpecialUniverse, Native: p.Scene.NativePoints})
	if err != nil {
		t.Fatal(err)
	}
	p.Sources = i.sourceList()
	return p, i, b, files
}

// 沿原R6手写MDX/TGA与真实size/read桩，只补尚未封存的固定池，直接走生产单模型冷事务。
func r86aiFixedCold(t *testing.T, model []byte) (*cliffBuilder, *r6CliffMap, resourceMap) {
	t.Helper()
	files := resourceMap{`models\one.mdx`: bytes.Clone(model), `models\two.mdx`: bytes.Clone(model), "a.tga": r5WaterTGA(4, 4, []byte{1, 2, 3, 255}), "b.tga": r5WaterTGA(2, 2, []byte{4, 5, 6, 255})}
	b, original, _ := r6CliffBuilder(t, files)
	b.preparation = &terrainPreparation{}
	b.preparation.fixedInputs = true
	b.prepared.SpecialUniverse = &PreparedSpecialUniverse{pool: &PreparedCliffUniverse{Models: map[cliffUniverseModelKey]cliffUniverseModel{}}}
	return b, original, files
}

// 嵌入wrapper是独占读取对照，不具备产品要求的具体Client资格。
type r86amExclusiveClient struct{ *gamedata.Client }

func r86amFixedClient(t *testing.T) (*cliffBuilder, resourceMap, resourceMap, *gamedata.Client) {
	t.Helper()
	b, _, files := r86aiFixedCold(t, r6TerrainModel())
	clientFiles := resourceMap{"a.tga": files["a.tga"], "b.tga": files["b.tga"], "c.tga": r5WaterTGA(8, 8, []byte{7, 8, 9, 255}), "d.tga": r5WaterTGA(16, 16, []byte{10, 11, 12, 255}), "e.tga": r5WaterTGA(2, 2, []byte{1, 2, 3, 255})[:18], "s.tga": r5WaterTGA(4, 4, []byte{31, 32, 33, 255}), "s_mip1.tga": r5WaterTGA(2, 2, []byte{41, 42, 43, 255}), "ground.blp": r86vGroundJPEG(t, 128, 255)}
	delete(files, "a.tga")
	delete(files, "b.tga")
	client := r86xGroundClient(t, clientFiles)
	b.importer.game = client
	b.prepared.GameDir, b.prepared.GamePaths = client.Dir, client.Paths()
	return b, files, clientFiles, client
}

func TestR15SceneImportSpecialClassifiedUniverseAndSources(t *testing.T) {
	p, _, _, _ := r15ClassifiedCold(t, nil)
	u := p.SpecialUniverse
	for _, field := range p.Special.Manifest.Fields {
		if field.Field == "numvar" && (field.ValueKind != "I" || field.Int32 != 1) {
			t.Fatal("夹具未保真实I1字段", field)
		}
		if field.Field == "file" && field.TypeID == r9Type && field.StringValue != `models\floor` {
			t.Fatal("夹具路径被重复转义", field)
		}
	}
	if u == nil || u.ResourceUniverseKey() == ([32]byte{}) || p.Special.Definition.ResourceUniverse() != u.Universe || p.Scene.NativePoints != p.Cliffs.State.NativePoints() || p.Special.Definition.Info().RuntimeCount != 2 {
		t.Fatal("唯一cold根/实际active非C失配")
	}
	total, choices, err := u.Choices(0, 256)
	if err != nil || total != 4 {
		t.Fatal(total, choices, err)
	}
	for _, v := range choices {
		if v.TypeID == r9Type && (v.AuthorEligible || v.ReasonCode != "legacy_cold_only") {
			t.Fatal("把hot类门反加冷尾或开放非C", v)
		}
		if v.TypeID == r15HotType && (!v.AuthorEligible || !v.ResourceReady || v.CategorySourceKey == (special.Key{}) || v.ClassCSourceKey == (special.Key{})) {
			t.Fatal(v)
		}
	}
	choices[0].Reason = "外部修改"
	_, again, _ := u.Choices(0, 256)
	if again[0].Reason == "外部修改" {
		t.Fatal("choices暴露别名")
	}
	if p.Special.Manifest.Raw[0].Record.DiskValue != 0xfedcba98 || p.Special.Manifest.Raw[2].State != special.NoRuntimeBounds {
		t.Fatal("原raw与inactive没有保源")
	}
	if p.Special.Definition.AuthorKey() == p.Special.Manifest.Identity.DOOTailSHA {
		t.Fatal("原非零+4/inactive被冒作canonical")
	}
	if _, _, err = u.Choices(0, 0); err == nil {
		t.Fatal("无界读")
	}
	// Map同名class不是可信全局目录；此处实际global C源不可被Map篡改。
	p2, _, _, _ := r15ClassifiedCold(t, func(f resourceMap, _ *Prepared) {
		f[`ui\worldeditdata.txt`] = append(f[`ui\worldeditdata.txt`], []byte("[DoodadCategories]\nC=地图伪造\n")...)
	})
	_, c2, _ := p2.SpecialUniverse.Choices(0, 256)
	for _, v := range c2 {
		if v.TypeID == r15HotType {
			for _, old := range again {
				if old.TypeID == v.TypeID && old.ClassCSourceKey != v.ClassCSourceKey {
					t.Fatal("class源被Map替换")
				}
			}
		}
	}
	t.Run("冷单模型增量接纳与实际重复读取", func(t *testing.T) {
		b, original, _ := r86aiFixedCold(t, r6TerrainModel())
		i, p := b.importer, b.prepared
		id := [4]byte{'C', 'L', 'I', 'F'}
		compiled, registered := 0, 0
		b.preparation.started = func(stage string) {
			if stage == "source-compile" {
				compiled++
			}
			if stage == "texture-register" {
				registered++
			}
		}
		if err := i.prewarmFixedModel(p, b, id, cliff.ModelRequest{ID: 1, RequestedPath: `models\one.mdx`}, &cliffCatalog{}); err != nil {
			t.Fatal(err)
		}
		first := p.SpecialUniverse.pool.Models[cliffUniverseModelKey{id, `models\one.mdx`}]
		textures := maps.Clone(i.textures)
		if err := i.prewarmFixedModel(p, b, id, cliff.ModelRequest{ID: 2, RequestedPath: `models\two.mdx`}, &cliffCatalog{}); err != nil {
			t.Fatal(err)
		}
		second := p.SpecialUniverse.pool.Models[cliffUniverseModelKey{id, `models\two.mdx`}]
		if compiled != 1 || registered != 2 || len(i.textures) != 2 || len(i.sources) != 4 || len(b.objects) != 2 || len(b.images) != 2 || len(b.textureCache) != 2 || len(b.definitions) != 1 || len(b.bindings) != 2 || len(b.manifest.Objects) != 2 || len(b.manifest.TextureRequests) != 4 || len(b.manifest.Models) != 0 || len(p.SpecialUniverse.pool.Models) != 2 {
			t.Fatal("增量接纳丢既存目录或重复复制实际正文", compiled, registered, len(i.textures), len(i.sources), len(b.manifest.TextureRequests))
		}
		if first.Source == nil || second.Source != first.Source || first.Fact.Requested != `models\one.mdx` || second.Fact.Requested != `models\two.mdx` || first.Fact.Resource != i.source(`models\one.mdx`) || second.Fact.Resource != i.source(`models\two.mdx`) || !reflect.DeepEqual(first.Textures, second.Textures) {
			t.Fatal("同源正文共享抹掉逻辑请求或来源")
		}
		for n, request := range []string{"a.blp", "b.blp", "a.blp", "b.blp"} {
			if b.manifest.TextureRequests[n].Requested != request {
				t.Fatal("成功请求原顺序变化", b.manifest.TextureRequests)
			}
		}
		for key, asset := range textures {
			next := i.textures[key]
			if &asset.Levels[0].Pixels[0] != &next.Levels[0].Pixels[0] {
				t.Fatal("借用的已完成像素被重复制")
			}
		}
		reads := map[string]int{}
		for _, name := range original.reads {
			reads[name]++
		}
		if reads[`models\one.mdx`] != 1 || reads[`models\two.mdx`] != 1 || reads["a.tga"] != 2 || reads["b.tga"] != 2 || b.prewarmBase != nil || b.preparation.sourceBase != nil {
			t.Fatal("冷命中跳过真实读取或接纳后仍持父事务", reads)
		}
	})
	t.Run("真实客户端冷纹理复用增长与独占资源隔离", func(t *testing.T) {
		b, files, clientFiles, client := r86amFixedClient(t)
		i, p := b.importer, b.prepared
		id := [4]byte{'C', 'L', 'I', 'F'}
		first := cliff.ModelRequest{ID: 1, RequestedPath: `models\one.mdx`}
		if err := i.prewarmFixedModel(p, b, id, first, &cliffCatalog{}); err != nil || cap(b.readScratch) != len(clientFiles["a.tga"]) || !bytes.Equal(b.readScratch[:len(clientFiles["b.tga"])], clientFiles["b.tga"]) {
			t.Fatal("真实Client到cold cliff未复用首个allocation", cap(b.readScratch), err)
		}
		base := &b.readScratch[0]
		parentScratch := b.readScratch
		textures, sources := maps.Clone(i.textures), maps.Clone(i.sources)
		objects, cache := maps.Clone(b.objects), maps.Clone(b.textureCache)
		_, _, fb := forkFixedModel(i, p, b)
		var err error
		if _, err = fb.texture("a.blp", 14, false); err != nil {
			t.Fatal("真实cache重读失败", err)
		}
		// 候选正文按本次读取长度核对；共享scratch可重写，父切片头和发布目录不随候选改变。
		if &fb.readScratch[0] != base || !bytes.Equal(fb.readScratch, clientFiles["a.tga"]) {
			t.Fatalf("真实cache命中未重读到原scratch：同一缓冲=%t，候选长度/容量=%d/%d", &fb.readScratch[0] == base, len(fb.readScratch), cap(fb.readScratch))
		}
		if &b.readScratch[0] != base || len(b.readScratch) != len(parentScratch) || cap(b.readScratch) != cap(parentScratch) || !reflect.DeepEqual(i.textures, textures) || !reflect.DeepEqual(i.sources, sources) || !reflect.DeepEqual(b.objects, objects) || !reflect.DeepEqual(b.textureCache, cache) {
			t.Fatal("真实cache候选修改了父scratch切片头或发布目录")
		}
		control, _, controlFiles := r86aiFixedCold(t, r6TerrainModel())
		delete(controlFiles, "a.tga")
		delete(controlFiles, "b.tga")
		control.importer.game = &r86amExclusiveClient{client}
		control.prepared.GameDir, control.prepared.GamePaths = client.Dir, client.Paths()
		for _, row := range []struct {
			request cliff.ModelRequest
			body    []byte
		}{
			{first, files[first.RequestedPath]},
			{cliff.ModelRequest{ID: 2, RequestedPath: `models\two.mdx`}, files[`models\two.mdx`]},
			{cliff.ModelRequest{ID: 3, RequestedPath: `models\three.mdx`}, bytes.ReplaceAll(bytes.ReplaceAll(r6TerrainModel(), []byte("a.blp"), []byte("c.blp")), []byte("b.blp"), []byte("d.blp"))},
		} {
			files[row.request.RequestedPath], controlFiles[row.request.RequestedPath] = row.body, row.body
			if row.request.ID != 1 {
				if err = i.prewarmFixedModel(p, b, id, row.request, &cliffCatalog{}); err != nil {
					t.Fatal(err)
				}
			}
			if err = control.importer.prewarmFixedModel(control.prepared, control, id, row.request, &cliffCatalog{}); err != nil {
				t.Fatal("原独占读取对照未到同一资源", err)
			}
		}
		if cap(b.readScratch) != len(clientFiles["d.tga"]) || &b.readScratch[0] == base || control.readScratch != nil || !reflect.DeepEqual(i.textures, control.importer.textures) || !reflect.DeepEqual(i.sources, control.importer.sources) {
			t.Fatal("读取缓冲增长或原Key/来源/像素发生变化", cap(b.readScratch))
		}
		for n, want := range [][4]byte{{1, 2, 3, 255}, {4, 5, 6, 255}, {7, 8, 9, 255}, {10, 11, 12, 255}} {
			asset := i.textures[b.manifest.Objects[n].Texture]
			if !bytes.Equal(asset.Levels[0].Pixels[:4], want[:]) || i.source(b.manifest.Objects[n].Selected).Source != client.Paths()[0] {
				t.Fatal("后读覆盖已发布RGBA或实际来源", n)
			}
		}
	})
	t.Run("真实冷scope在固定池封口前归还scratch", func(t *testing.T) {
		client := r86xGroundClient(t, resourceMap{`ui\worldeditdata.txt`: []byte("[DoodadCategories]\nC=登记\n"), `terrainart\123.tga`: r5WaterTGA(1, 1, []byte{7, 8, 9, 255}), "b.tga": r5WaterTGA(1, 1, []byte{10, 11, 12, 255})})
		full, _, builder, _ := r15ClassifiedCold(t, func(files resourceMap, _ *Prepared) {
			delete(files, `terrainart\123.tga`)
			delete(files, "b.tga")
		}, client)
		if !full.TopologyReady() || builder.readScratch != nil {
			t.Fatal("冷包成功后scratch仍进入稳定目录")
		}
	})
	t.Run("真实Doc候选的map sidecar与ground编码源不借scratch", func(t *testing.T) {
		b, _, clientFiles, _ := r86amFixedClient(t)
		i, p := b.importer, b.prepared
		if err := i.prewarmFixedModel(p, b, [4]byte{'C', 'L', 'I', 'F'}, cliff.ModelRequest{ID: 1, RequestedPath: `models\one.mdx`}, &cliffCatalog{}); err != nil {
			t.Fatal(err)
		}
		_, _, fb := forkFixedModel(i, p, b)
		if _, ok := fb.importer.game.(*gamedata.Client); !ok || fb.prewarmBase == nil || !fb.preparation.fixedInputs {
			t.Fatal("夹具未到真实Client固定池冷分支")
		}
		var err error
		ptr, before := &fb.readScratch[0], bytes.Clone(fb.readScratch)
		mapRaw := r5WaterTGA(4, 4, []byte{51, 52, 53, 255})
		document := r86uTextureDocument(t, resourceMap{"map.tga": mapRaw})
		fb.importer.doc = document
		mapView, err := document.ReadOriginalTextureView("map.tga")
		if err != nil || &mapView[0] == ptr {
			t.Fatal("真实地图正文未与客户端scratch分离", err)
		}
		mapTexture, err := fb.texture("map.blp", 14, false)
		if err != nil || &fb.readScratch[0] != ptr || !bytes.Equal(fb.readScratch, before) {
			t.Fatal("地图读取借了客户端scratch", err)
		}
		mapSource := fb.importer.source("map.tga")
		mapPixels := bytes.Clone(fb.importer.textures[mapTexture.texture].Levels[0].Pixels)
		if mapSource.Source != "map" || mapSource.Bytes != len(mapRaw) || !bytes.Equal(mapPixels[:4], []byte{51, 52, 53, 255}) {
			t.Fatal("真实地图纹理未保持选源与原像素", mapSource)
		}
		if again, err := fb.texture("map.blp", 14, false); err != nil || again != mapTexture || fb.importer.source("map.tga") != mapSource || &fb.readScratch[0] != ptr || !bytes.Equal(fb.readScratch, before) {
			t.Fatal("真实地图cache重读改变来源或客户端scratch", err)
		}
		ground, err := fb.texture("ground.blp", 0, true)
		if err != nil || &fb.readScratch[0] != ptr || !bytes.Equal(fb.readScratch, before) {
			t.Fatal("ground读取覆盖了普通cliff输入", err)
		}
		groundID, _ := fb.importer.textures[ground.texture].ModelBLP1Allocation()
		if groundID == nil {
			t.Fatal("真实JPEG未到达保留编码源正控")
		}
		sidecar, err := fb.texture("s.blp", 14, false)
		asset := fb.importer.textures[sidecar.texture]
		if err != nil || &fb.readScratch[0] != ptr || !bytes.Equal(fb.readScratch, clientFiles["s.tga"]) || len(asset.Levels) != 3 || !bytes.Equal(asset.Levels[0].Pixels[:4], []byte{31, 32, 33, 255}) || !bytes.Equal(asset.Levels[1].Pixels[:4], []byte{41, 42, 43, 255}) {
			t.Fatal("sidecar重用了尚在消费的原级输入或像素未独立", err)
		}
		if after, _ := fb.importer.textures[ground.texture].ModelBLP1Allocation(); after != groundID {
			t.Fatal("后读替换了既存ground编码源")
		}
		if after, err := document.ReadOriginalTextureView("map.tga"); err != nil || &after[0] != &mapView[0] || !bytes.Equal(after, mapRaw) || !bytes.Equal(fb.importer.textures[mapTexture.texture].Levels[0].Pixels, mapPixels) || fb.importer.source("map.tga") != mapSource {
			t.Fatal("后续客户端scratch覆盖地图正文、已发布像素或来源", err)
		}
	})
}

func TestSpecialReadyFailuresPreserveResources(t *testing.T) {
	p, _, _, _ := r15ClassifiedCold(t, func(f resourceMap, _ *Prepared) { f[`models\floor2.mdx`] = []byte("坏但未消费的C模型") })
	_, choices, err := p.SpecialUniverse.Choices(0, 256)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range choices {
		if v.TypeID == r15OtherType && (v.ResourceReady || v.ReasonCode != "model_unavailable") {
			t.Fatal("unused坏选择变Ready", v)
		}
	}
	if p.Special.Definition.Info().RuntimeCount != 2 {
		t.Fatal("unused失败破坏旧active")
	}
	i, original, _ := r6CliffImporter(resourceMap{"x.tga": r5WaterTGA(4, 4, []byte{1, 2, 3, 255})})
	body, err := i.terrainRead("x.tga", &terrainPreparation{fixedInputs: true})
	if err != nil || len(body) != len(original.files["x.tga"]) {
		t.Fatal("合法固定来源读取被拒", err)
	}
	t.Run("合法纹理与sidecar完整读取", func(t *testing.T) {
		b, original, _ := r6CliffBuilder(t, resourceMap{"x.tga": r5WaterTGA(8, 8, []byte{1, 2, 3, 255}), "x_mip1.tga": r5WaterTGA(4, 4, []byte{1, 2, 3, 255})})
		b.preparation.fixedInputs = true
		loaded, err := b.texture("x.blp", 14, false)
		if err != nil || len(b.importer.textures[loaded.texture].Levels) != 4 || len(original.reads) != 2 {
			t.Fatal("合法固定纹理未完整解码", err, original.reads)
		}
	})
	t.Run("固定源漂移拒绝", func(t *testing.T) {
		i.record("x.tga", "map", []byte("不同旧正文"))
		if _, err := i.terrainRead("x.tga", &terrainPreparation{fixedInputs: true}); !errors.Is(err, errSpecialSourceIdentity) {
			t.Fatal(err)
		}
	})
	for _, kind := range []string{"模型坏正文", "后纹理I/O失败", "模型同名正文漂移", "纹理同名正文漂移", "纹理实际来源漂移"} {
		t.Run(kind, func(t *testing.T) {
			model := r6TerrainModel()
			b, original, files := r86aiFixedCold(t, model)
			i, p := b.importer, b.prepared
			id := [4]byte{'C', 'L', 'I', 'F'}
			if err := i.prewarmFixedModel(p, b, id, cliff.ModelRequest{ID: 1, RequestedPath: `models\one.mdx`}, &cliffCatalog{}); err != nil {
				t.Fatal("既存成功模型未就绪", err)
			}
			request := cliff.ModelRequest{ID: 2, RequestedPath: `models\two.mdx`}
			wantStage := ""
			var wantCause error
			switch kind {
			case "模型坏正文":
				files[request.RequestedPath] = []byte("MDLX坏正文")
				wantStage = "source-compile"
			case "后纹理I/O失败":
				files[request.RequestedPath] = bytes.ReplaceAll(model, []byte("a.blp"), []byte("c.blp"))
				files["c.tga"] = r5WaterTGA(4, 4, []byte{7, 8, 9, 255})
				wantCause = errors.New("真实后纹理读取失败")
				original.bad = map[string]error{"b.tga": wantCause}
				wantStage = "source-texture"
			case "模型同名正文漂移":
				_, err := i.terrainRead(request.RequestedPath, b.preparation)
				if err != nil {
					t.Fatal(err)
				}
				files[request.RequestedPath][15] ^= 1
				wantCause = errSpecialSourceIdentity
			case "纹理同名正文漂移":
				files["a.tga"][18] ^= 1
				wantCause = errSpecialSourceIdentity
			case "纹理实际来源漂移":
				i.game.(*r6CliffGame).files["a.tga"] = files["a.tga"]
				delete(files, "a.tga")
				wantCause = errSpecialSourceIdentity
			}
			// 冻结的是进入本次生产事务前的私有目录；不从失败got反填期望。
			sources, textures := maps.Clone(i.sources), maps.Clone(i.textures)
			objects, cache := maps.Clone(b.objects), maps.Clone(b.textureCache)
			images, definitions := maps.Clone(b.images), maps.Clone(b.definitions)
			models := maps.Clone(p.SpecialUniverse.pool.Models)
			manifest, bindings := b.manifest, append([]render.CliffTextureBinding(nil), b.bindings...)
			preparation := b.preparation
			err := i.prewarmFixedModel(p, b, id, request, &cliffCatalog{})
			if err == nil || wantCause != nil && !errors.Is(err, wantCause) {
				t.Fatal("真实冷失败未保原分类", err)
			}
			if wantStage != "" {
				var cold *CliffColdError
				if !errors.As(err, &cold) || cold.Stage != wantStage {
					t.Fatal("坏源/I/O阶段变化", err)
				}
			}
			if !reflect.DeepEqual(i.sources, sources) || !reflect.DeepEqual(i.textures, textures) || !reflect.DeepEqual(b.objects, objects) || !reflect.DeepEqual(b.textureCache, cache) || !reflect.DeepEqual(b.images, images) || !reflect.DeepEqual(b.definitions, definitions) || !reflect.DeepEqual(p.SpecialUniverse.pool.Models, models) || !reflect.DeepEqual(b.manifest, manifest) || !reflect.DeepEqual(b.bindings, bindings) || b.preparation != preparation {
				t.Fatal("失败发布了部分目录或资源池", kind)
			}
		})
	}
	for _, kind := range []string{"真实客户端SHA漂移", "增长后坏像素"} {
		t.Run(kind, func(t *testing.T) {
			b, files, clientFiles, client := r86amFixedClient(t)
			i, p := b.importer, b.prepared
			id := [4]byte{'C', 'L', 'I', 'F'}
			if err := i.prewarmFixedModel(p, b, id, cliff.ModelRequest{ID: 1, RequestedPath: `models\one.mdx`}, &cliffCatalog{}); err != nil || cap(b.readScratch) != len(clientFiles["a.tga"]) {
				t.Fatal("真实旧scratch未到达", err)
			}
			if kind == "真实客户端SHA漂移" {
				// prior冻结自独立不同正文，模拟同源同尺寸漂移；本次实际MPQ仍读原a.tga。
				i.record("a.tga", client.Paths()[0], r5WaterTGA(4, 4, []byte{21, 22, 23, 255}))
			}
			ptr, capacity, preparation := &b.readScratch[0], cap(b.readScratch), b.preparation
			sources, textures, models := maps.Clone(i.sources), maps.Clone(i.textures), maps.Clone(p.SpecialUniverse.pool.Models)
			manifest := b.manifest
			var err error
			{
				path := `models\two.mdx`
				if kind == "增长后坏像素" {
					files[path] = bytes.ReplaceAll(bytes.ReplaceAll(r6TerrainModel(), []byte("a.blp"), []byte("c.blp")), []byte("b.blp"), []byte("e.blp"))
				}
				err = i.prewarmFixedModel(p, b, id, cliff.ModelRequest{ID: 2, RequestedPath: path}, &cliffCatalog{})
				if kind == "真实客户端SHA漂移" && !errors.Is(err, errSpecialSourceIdentity) {
					t.Fatal("复用读取绕过prior完整SHA", err)
				}
			}
			if err == nil || &b.readScratch[0] != ptr || cap(b.readScratch) != capacity || b.preparation != preparation || !reflect.DeepEqual(i.sources, sources) || !reflect.DeepEqual(i.textures, textures) || !reflect.DeepEqual(p.SpecialUniverse.pool.Models, models) || !reflect.DeepEqual(b.manifest, manifest) {
				t.Fatal("失败保留了新cap或污染父资源目录", kind, err)
			}
		})
	}
}

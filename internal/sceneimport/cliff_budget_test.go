package sceneimport

import (
	"encoding/binary"
	"errors"
	"math"
	"testing"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/slk"
)

func TestR6SceneImportCliffBudgetPrecedesDecodeCloneAndRegister(t *testing.T) {
	t.Run("客户端紧凑Q预付恰差一及原输入退款", func(t *testing.T) {
		client := r86xGroundClient(t, resourceMap{"ground.blp": fixtureR86pModelJPEG(t)})
		raw, origin, err := client.ReadSource("ground.blp")
		if err != nil || origin != client.Paths()[0] {
			t.Fatal("真实客户端夹具未提供实际来源", err)
		}
		i, _, _ := r6CliffImporter(nil)
		i.record("ground.blp", origin, raw)
		levels, sources, err := i.cliffTextureLevels("ground.blp", raw, newCliffBudget(1<<20), true)
		if err != nil {
			t.Fatal(err)
		}
		levels, sources = levels[:1], sources[:1]
		pixels, rawBytes := uint64(len(levels[0].Pixels)), uint64(cap(raw))
		descriptor := uint64(unsafe.Sizeof(rendering.TextureMipRGBA{}))
		metadata := uint64(256) + descriptor
		compactBytes := uint64(160) + uint64(binary.LittleEndian.Uint32(raw[92:]))
		register := uint64(160 + 2*len("ground.blp") + 80)
		if binary.LittleEndian.Uint32(raw[156:]) != 0 || rawBytes+metadata >= pixels || compactBytes >= rawBytes {
			t.Fatal("真实客户端夹具未到达严格经济/紧凑边界")
		}
		// 只有首级且正文紧贴固定头，Q恰等于真实cap；无需复制或新预付。
		only := make([]byte, int(compactBytes))
		copy(only, raw[:compactBytes])
		clear(only[32:92])
		clear(only[96:156])
		for _, tc := range []struct {
			name, origin string
			raw          []byte
			peak, held   uint64
			compact      bool
		}{
			{"Q加M恰好", origin, raw, compactBytes + metadata, rawBytes, true},
			{"Q加M差一仍整raw", origin, raw, compactBytes + metadata - 1, rawBytes / 2, false},
			{"仅M仍整raw", origin, raw, metadata, rawBytes, false},
			{"无输入预扣的紧凑源", origin, raw, compactBytes + metadata, 0, true},
			{"地图仍整raw", "map", raw, compactBytes + metadata, rawBytes, false},
			{"空来源仍整raw", "", raw, compactBytes + metadata, rawBytes, false},
			{"Q等于cap仍原路", origin, only, compactBytes + metadata, compactBytes, false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				b, _, _ := r6CliffBuilder(t, nil)
				if tc.origin != "" {
					b.importer.record("ground.blp", tc.origin, tc.raw)
				}
				originalSource := b.importer.source("ground.blp")
				rowSources := []CliffMipSource{sources[0]}
				rowSources[0].SourceSHA256 = originalSource.SHA256
				b.budget = newCliffBudget(tc.held + pixels + register + tc.peak)
				if err := b.budget.reserve("夹具已付输入和RGBA", "ground.blp", tc.held+pixels); err != nil {
					t.Fatal(err)
				}
				started, leftAtTake := 0, uint64(0)
				b.budget.started = func(stage string) {
					if stage == "ground-jpeg-source" {
						started++
						leftAtTake = b.budget.remaining
					}
				}
				loaded, kept, err := b.registerTexture("ground", "ground.blp", "ground.blp", 0, render.LogicalSourceKey{1}, levels, rowSources, nil, pixels, tc.raw, tc.held)
				if err != nil {
					t.Fatal("紧凑峰值不足新增失败或合法源未接纳", err)
				}
				asset := b.importer.textures[loaded.texture]
				identity, sourceBytes := asset.ModelBLP1Allocation()
				whole := render.TakeGroundJPEGTexture(render.TextureAsset{Levels: levels}, tc.raw, 0, asset.ModelBLP1DecodeWorkspace())
				_, wantBytes := whole.ModelBLP1Allocation()
				wantKept, quote := min(tc.held, uint64(cap(tc.raw))), metadata
				if tc.compact {
					wantBytes = wantBytes - uint64(cap(tc.raw)) + compactBytes
					wantKept, quote = 0, compactBytes+metadata
				}
				if identity == nil || kept != wantKept || sourceBytes != wantBytes || started != 1 || leftAtTake != tc.peak-quote || loaded.texture != nativeGroundIdentity(levels, 0, b.prepared.Scene.GroundProfile) || b.manifest.Objects[0].Source != originalSource {
					t.Fatal("Q预付、整raw转留或原身份不符", kept, wantKept, sourceBytes, wantBytes, leftAtTake, tc.peak-quote)
				}
				b.budget.refund(tc.held - kept)
				wantUsed := register + sourceBytes + uint64(cap(asset.Levels))*descriptor
				if b.budget.limit-b.budget.remaining != wantUsed {
					t.Fatal("Q/旧RGBA/输入预扣退款不闭合", b.budget.limit-b.budget.remaining, wantUsed)
				}
			})
		}
	})
	t.Run("地表raw按真实cap转留且仅预扣源元数据", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		i, _, _ := r6CliffImporter(nil)
		levels, sources, err := i.cliffTextureLevels("ground.blp", raw, newCliffBudget(1<<20), true)
		if err != nil {
			t.Fatal(err)
		}
		levels, sources = levels[:1], sources[:1]
		pixels, rawBytes := uint64(len(levels[0].Pixels)), uint64(cap(raw))
		descriptor := uint64(unsafe.Sizeof(rendering.TextureMipRGBA{}))
		metadata := uint64(256) + descriptor
		register := uint64(160 + 2*len("ground.blp") + 80)
		if rawBytes+metadata >= pixels {
			t.Fatal("合法JPEG夹具未进入经济门")
		}
		for _, held := range []uint64{0, rawBytes / 2, rawBytes, 3 * rawBytes} {
			b, _, _ := r6CliffBuilder(t, nil)
			b.budget = newCliffBudget(held + pixels + register + metadata)
			if err = b.budget.reserve("夹具已付输入和选中RGBA", "ground.blp", held+pixels); err != nil {
				t.Fatal(err)
			}
			loaded, kept, err := b.registerTexture("ground", "ground.blp", "ground.blp", 0, render.LogicalSourceKey{1}, levels, sources, nil, pixels, raw, held)
			if err != nil || kept != min(held, rawBytes) {
				t.Fatal("恰好元数据峰值被拒或输入转留不符", held, kept, err)
			}
			b.budget.refund(held - kept)
			asset := b.importer.textures[loaded.texture]
			identity, sourceBytes := asset.ModelBLP1Allocation()
			actual := sourceBytes + uint64(cap(asset.Levels))*descriptor
			if identity == nil || b.budget.limit-b.budget.remaining != register+actual || actual >= pixels || asset.Levels[0].Pixels != nil {
				t.Fatal("raw双扣、无账保留或未兑现实际元数据", held, b.budget.limit-b.budget.remaining, register+actual)
			}
		}
		b, _, _ := r6CliffBuilder(t, nil)
		b.budget = newCliffBudget(pixels + register + metadata - 1)
		_ = b.budget.reserve("夹具已付选中RGBA", "ground.blp", pixels)
		started := 0
		b.budget.started = func(stage string) {
			if stage == "ground-jpeg-source" {
				started++
			}
		}
		_, kept, err := b.registerTexture("ground", "ground.blp", "ground.blp", 0, render.LogicalSourceKey{1}, levels, sources, nil, pixels, raw, 0)
		var capacity *CliffBudgetError
		if !errors.As(err, &capacity) || capacity.Stage != "ground-jpeg-source" || capacity.Required != metadata || capacity.Remaining != metadata-1 || kept != 0 || started != 0 || len(b.images) != 0 || len(b.objects) != 0 || len(b.importer.textures) != 0 || len(b.manifest.Objects) != 0 {
			t.Fatal("元数据差一额度未在Take及发布前拒绝", err, started)
		}
		for _, delta := range []int{-1, 0, 1} {
			padded := make([]byte, len(raw), int(pixels-metadata)+delta)
			copy(padded, raw)
			b, _, _ := r6CliffBuilder(t, nil)
			b.budget = newCliffBudget(pixels + register + metadata)
			_ = b.budget.reserve("夹具已付选中RGBA", "ground.blp", pixels)
			loaded, kept, err := b.registerTexture("ground", "ground.blp", "ground.blp", 0, render.LogicalSourceKey{1}, levels, sources, nil, pixels, padded, 0)
			asset := b.importer.textures[loaded.texture]
			identity, sourceBytes := asset.ModelBLP1Allocation()
			if err != nil || kept != 0 || (identity != nil) != (delta < 0) {
				t.Fatal("严格经济边界未按真实cap和256上界判断", delta, err)
			}
			want := register + pixels
			if delta < 0 {
				want = register + sourceBytes + uint64(cap(asset.Levels))*descriptor
			}
			if b.budget.limit-b.budget.remaining != want {
				t.Fatal("经济门边界改变旧像素退款", delta, b.budget.limit-b.budget.remaining, want)
			}
		}
	})
	t.Run("地表输入defer转留重复与fork保持原域", func(t *testing.T) {
		raw := fixtureR86pModelJPEG(t)
		b, _, _ := r6CliffBuilder(t, resourceMap{"ground.blp": raw, "alias.blp": raw})
		b.budget.fixedInputs = true
		before := b.budget.remaining
		loaded, err := b.texture("ground", 0, true)
		if err != nil {
			t.Fatal(err)
		}
		asset := b.importer.textures[loaded.texture]
		identity, sourceBytes := asset.ModelBLP1Allocation()
		directory, err := cliffLevelDirectoryBytes("ground.blp", raw, true)
		if err != nil {
			t.Fatal(err)
		}
		request := uint64(384 + len("ground")*3)
		register := uint64(160 + len("ground") + len("ground.blp") + 80 + 2*112)
		actual := sourceBytes + uint64(cap(asset.Levels))*uint64(unsafe.Sizeof(rendering.TextureMipRGBA{}))
		if identity == nil || before-b.budget.remaining != request+directory+register+actual {
			t.Fatal("外层defer将已转留raw再次退款或保留输入峰值", before-b.budget.remaining, request+directory+register+actual)
		}
		before = b.budget.remaining
		again, err := b.texture("ground", 0, true)
		if err != nil || again != loaded || before-b.budget.remaining != request {
			t.Fatal("请求命中仍转留输入或重建源", err)
		}
		before = b.budget.remaining
		alias, err := b.texture("alias", 0, true)
		aliasID, _ := b.importer.textures[alias.texture].ModelBLP1Allocation()
		aliasDirectory, _ := cliffLevelDirectoryBytes("alias.blp", raw, true)
		aliasRequest := uint64(384 + len("alias")*3)
		aliasRegister := uint64(160 + len("alias") + len("alias.blp") + 80 + 2*112)
		if err != nil || alias.texture != loaded.texture || aliasID != identity || before-b.budget.remaining != aliasRequest+aliasDirectory+aliasRegister {
			t.Fatal("物理去重仍保输入或新RGBA信用", err)
		}
		original, _, _ := r6CliffBuilder(t, resourceMap{"ground.blp": raw})
		before = original.budget.remaining
		fi, fp, fb, err := forkTopology(original.importer, original.prepared, original)
		if err != nil {
			t.Fatal(err)
		}
		fb.budget.fixedInputs = true
		candidate, err := fb.texture("ground", 0, true)
		candidateID, _ := fi.textures[candidate.texture].ModelBLP1Allocation()
		if err != nil || candidateID == nil {
			t.Fatal("私有fork未到达编码移交", err)
		}
		discardTopologyCandidate(fi, fp, fb)
		if original.budget.remaining != before || len(original.importer.textures) != 0 || len(original.importer.sources) != 0 || len(original.objects) != 0 || len(original.textureCache) != 0 || len(original.images) != 0 || len(original.manifest.Objects) != 0 {
			t.Fatal("失败候选泄漏纹理来源目录或原256MiB域信用")
		}
	})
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

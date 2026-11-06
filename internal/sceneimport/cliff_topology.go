package sceneimport

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/special"
)

// PreparedTopology是冷阶段完整成功包；失败只保明确原因，不发布半份目录。
type PreparedTopology struct {
	Catalog                *cliff.TopologyCatalog
	SourceKey              cliff.Key
	Unavailable            string
	GroundPool             []render.TopologyGroundBinding
	Height                 *special.HeightDefinition
	Manifest               TopologyCatalogManifest
	ColdFacts              *CliffCatalogFacts
	InitialBlightQuadCount uint64
	Materials              *editdoc.MaterialUniverse
	WaterReady             bool
	Universe               *PreparedCliffUniverse
	UniversePreparation    PreparationFact
}

func (p *Prepared) TopologyReady() bool {
	return p != nil && p.Cliffs != nil && p.Cliffs.Topology != nil && p.Cliffs.Topology.Catalog != nil && p.Cliffs.State != nil && p.Cliffs.State.TopologyCatalogKey() == p.Cliffs.Topology.Catalog.Info().Key
}

func topologySource(p *Prepared) cliff.Key {
	w := cliffHashWriter{sha256.New()}
	w.text("v3/topology-source/1")
	w.text(p.Rules.ID)
	w.fixed(p.Cliffs.State.Info().GroundStamp.SourceSHA)
	w.fixed(p.Cliffs.Topology.Height.Info())
	w.fixed(p.Cliffs.Manifest.GeometryProfile)
	w.fixed(p.Cliffs.Manifest.DrawProfile)
	for _, id := range p.Terrain.GroundIDs {
		w.fixed(id)
	}
	for _, id := range p.Terrain.CliffIDs {
		w.fixed(id)
	}
	var key cliff.Key
	copy(key[:], w.h.Sum(nil))
	return key
}

type topologyMemoryPart struct{ count, stride uint64 }

func topologyMemoryBytes(parts ...topologyMemoryPart) (uint64, error) {
	var total uint64
	for _, part := range parts {
		n, err := cliffArrayBytes(part.count, part.stride)
		if err != nil {
			return 0, err
		}
		total, err = cliffAdd(total, n)
		if err != nil {
			return 0, err
		}
	}
	return total, nil
}

// map声明为两倍键值正文加每项64B目录；不把它冒实际Go heap测量。
func topologyMapPart(count int, key, value uintptr) topologyMemoryPart {
	return topologyMemoryPart{uint64(count), 2 * (uint64(key) + uint64(value) + 64)}
}

func topologyForkBytes(i *importer, p *Prepared, b *cliffBuilder) (uint64, error) {
	parts := []topologyMemoryPart{
		{1, uint64(unsafe.Sizeof(*i)+unsafe.Sizeof(*p)+unsafe.Sizeof(*b)+unsafe.Sizeof(*p.Cliffs)+unsafe.Sizeof(*p.Scene.Cliffs)+unsafe.Sizeof(*b.budget)) + 2048},
		topologyMapPart(len(i.textures), unsafe.Sizeof(render.AssetKey{}), unsafe.Sizeof(render.TextureAsset{})),
		topologyMapPart(len(i.sources), unsafe.Sizeof(""), unsafe.Sizeof(ResourceSource{})),
		topologyMapPart(len(b.objects), unsafe.Sizeof(cliff.TextureObjectKey{}), unsafe.Sizeof(cliffLoadedTexture{})),
		topologyMapPart(len(b.textureCache), unsafe.Sizeof(cliff.TextureObjectKey{}), unsafe.Sizeof(cliffLoadedTexture{})),
		topologyMapPart(len(b.images), unsafe.Sizeof(render.AssetKey{}), unsafe.Sizeof(true)),
		topologyMapPart(len(b.definitions), unsafe.Sizeof(""), unsafe.Sizeof((*mdx.TerrainSourceDefinition)(nil))),
		{uint64(len(b.bindings)), 2 * uint64(unsafe.Sizeof(render.CliffTextureBinding{}))},
		{uint64(len(b.manifest.Objects)), 2 * uint64(unsafe.Sizeof(CliffTextureObject{}))},
		{uint64(len(b.manifest.TextureRequests)), 2 * uint64(unsafe.Sizeof(CliffTextureRequest{}))},
		{uint64(len(b.manifest.Fields)), 2 * uint64(unsafe.Sizeof(CliffFieldSource{}))},
		{uint64(len(b.manifest.Probes)), 2 * uint64(unsafe.Sizeof(CliffPresenceSource{}))},
		{uint64(len(p.Scene.Unsupported)) + 1, 2 * uint64(unsafe.Sizeof(render.UnsupportedFeature{}))},
	}
	if p.Special != nil {
		parts = append(parts, topologyMemoryPart{1, uint64(unsafe.Sizeof(*p.Special))}, topologyMapPart(len(p.Special.modelTextures), unsafe.Sizeof(uint32(0)), unsafe.Sizeof([]specialTextureReference(nil))))
	}
	return topologyMemoryBytes(parts...)
}

// ground与stock-ground不在专用cliff绑定表；只能按真实对象记录取得同一源和flags。
func (b *cliffBuilder) topologyGroundObject(object cliff.TextureObjectKey, texture render.AssetKey) (render.CliffTextureBinding, error) {
	for _, item := range b.manifest.Objects {
		if item.Object != object {
			continue
		}
		if item.Texture != texture || item.SourceKey == (render.LogicalSourceKey{}) || item.Profile != "ground" && item.Profile != "stock-ground" {
			return render.CliffTextureBinding{}, errors.New("完整地表对象的真实纹理/来源/采样域不符")
		}
		return render.CliffTextureBinding{ObjectKey: item.Object, Texture: item.Texture, NativeSamplerFlags: item.Flags, SourceKey: item.SourceKey}, nil
	}
	return render.CliffTextureBinding{}, errors.New("完整地表对象缺原来源记录")
}

func (i *importer) topologyCliffTable(b *cliffBuilder, stage string) (*cliffCatalog, error) {
	if i.specialCliffTable != nil {
		c := &cliffCatalog{table: i.specialCliffTable.table, resource: i.specialCliffTable.resource, alias: cliffRowAlias(i.specialCliffTable.table, b.prepared.Terrain.CliffIDs, b.prepared.GroundBytes)}
		b.prepared.cliffAlias = c.alias
		return c, nil
	}
	raw, inputHeld, err := i.cliffBudgetRead(`TerrainArt\CliffTypes.slk`, b.budget)
	if err != nil {
		return nil, err
	}
	defer b.budget.refund(inputHeld)
	parseBytes, err := cliffArrayBytes(uint64(len(raw)), 16)
	if err != nil {
		return nil, err
	}
	if err = b.budget.reserve(stage, "CliffTypes", parseBytes); err != nil {
		return nil, err
	}
	b.budget.step(stage + "-parse")
	table, err := slk.Parse(raw)
	if err != nil {
		return nil, err
	}
	c := &cliffCatalog{table: table, resource: i.source(`TerrainArt\CliffTypes.slk`), alias: cliffRowAlias(table, b.prepared.Terrain.CliffIDs, b.prepared.GroundBytes)}
	b.prepared.cliffAlias = c.alias
	return c, nil
}

func (b *cliffBuilder) topologyGroundPool(table *slk.Table, ids []cliff.FourCC) ([]render.TopologyGroundBinding, error) {
	poolBytes, err := cliffArrayBytes(uint64(len(ids)), uint64(unsafe.Sizeof(render.TopologyGroundBinding{})))
	if err != nil {
		return nil, err
	}
	if err = b.budget.reserve("topology-ground-pool", "", poolBytes); err != nil {
		return nil, err
	}
	b.budget.step("topology-ground-pool")
	pool := make([]render.TopologyGroundBinding, 0, len(ids))
	for _, id := range ids {
		row := table.Row(string(id[:]))
		if row == nil {
			return nil, fmt.Errorf("%w：完整目录地表%s缺行", editdoc.ErrUnsupported, id)
		}
		texture, object, err := b.ground([4]byte(id), row["dir"], row["file"])
		if err != nil {
			return nil, err
		}
		binding, err := b.topologyGroundObject(object, texture.Texture)
		if err != nil {
			return nil, err
		}
		pool = append(pool, render.TopologyGroundBinding{Ground: texture, ObjectKey: object, SourceKey: binding.SourceKey})
	}
	return pool, nil
}

// 分叉拥有所有可变目录。纹理/GEOS正文只读共享，临时目录仍预留联合冷预算。
func forkTopology(i *importer, p *Prepared, b *cliffBuilder) (*importer, *Prepared, *cliffBuilder, error) {
	fi, fp, fb := *i, *p, *b
	budget := *b.budget
	fb.budget = &budget
	owned, err := topologyForkBytes(i, p, b)
	if err != nil {
		return nil, nil, nil, err
	}
	if e := fb.budget.reserve("topology-private-fork", "", owned); e != nil {
		return nil, nil, nil, e
	}
	fb.budget.step("topology-private-fork")
	fi.textures = make(map[render.AssetKey]render.TextureAsset, len(i.textures))
	for k, v := range i.textures {
		fi.textures[k] = v
	}
	fi.sources = make(map[string]ResourceSource, len(i.sources))
	for k, v := range i.sources {
		fi.sources[k] = v
	}
	if p.Cliffs != nil {
		fc := *p.Cliffs
		fp.Cliffs = &fc
	}
	if p.Special != nil {
		fs := *p.Special
		fs.modelTextures = make(map[uint32][]specialTextureReference, len(p.Special.modelTextures))
		for k, v := range p.Special.modelTextures {
			fs.modelTextures[k] = v
		}
		fp.Special = &fs
	}
	if p.Scene.Cliffs != nil {
		source := *p.Scene.Cliffs
		fp.Scene.Cliffs = &source
	}
	fp.Scene.Unsupported = append([]render.UnsupportedFeature(nil), p.Scene.Unsupported...)
	fb.importer, fb.prepared = &fi, &fp
	fb.objects = make(map[cliff.TextureObjectKey]cliffLoadedTexture, len(b.objects))
	for k, v := range b.objects {
		fb.objects[k] = v
	}
	fb.textureCache = make(map[cliff.TextureObjectKey]cliffLoadedTexture, len(b.textureCache))
	for k, v := range b.textureCache {
		fb.textureCache[k] = v
	}
	fb.images = make(map[render.AssetKey]bool, len(b.images))
	for k, v := range b.images {
		fb.images[k] = v
	}
	fb.definitions = make(map[string]*mdx.TerrainSourceDefinition, len(b.definitions))
	for k, v := range b.definitions {
		fb.definitions[k] = v
	}
	fb.bindings = append([]render.CliffTextureBinding(nil), b.bindings...)
	fb.manifest = b.manifest
	fb.manifest.Models = nil
	fb.manifest.Objects = append([]CliffTextureObject(nil), b.manifest.Objects...)
	fb.manifest.TextureRequests = append([]CliffTextureRequest(nil), b.manifest.TextureRequests...)
	fb.manifest.Fields = append([]CliffFieldSource(nil), b.manifest.Fields...)
	fb.manifest.Probes = append([]CliffPresenceSource(nil), b.manifest.Probes...)
	if fp.Special != nil {
		fb.manifest.SpecialRuntime = &fp.Special.Manifest
	}
	return &fi, &fp, &fb, nil
}

// 候选没有GPU或外部句柄；断开全部自有目录／根后再进预览，绝不保留半份表或Grant。
func discardTopologyCandidate(i *importer, p *Prepared, b *cliffBuilder) {
	if p != nil {
		*p = Prepared{}
	}
	if b != nil {
		*b = cliffBuilder{}
	}
	if i != nil {
		*i = importer{}
	}
}

func topologyFailureFact(err error) TopologyPreparationFact {
	fact := TopologyPreparationFact{State: "unavailable", Stage: "optional-bundle", Reason: err.Error()}
	var ce *CliffColdError
	if errors.As(err, &ce) {
		fact.Stage, fact.Requested, fact.Selected, fact.Source = ce.Stage, ce.Requested, ce.Selected, ce.Resource
	}
	var blight *BlightColdError
	if errors.As(err, &blight) {
		fact.Stage, fact.Requested, fact.Selected, fact.Source = "blight-"+blight.Stage, blight.Requested, blight.Selected, blight.Source
	}
	var field *CliffFieldError
	if errors.As(err, &field) {
		fact.Stage, fact.Requested, fact.Source = "cliff-field", field.Field.ID+"."+field.Field.Field, field.Field.Resource
	}
	var budget *CliffBudgetError
	if errors.As(err, &budget) {
		fact.Stage, fact.Requested = budget.Stage, budget.Path
	}
	var read *ResourceReadError
	if errors.As(err, &read) {
		fact.Stage, fact.Requested = "resource-read", read.Path
		fact.Source = ResourceSource{Path: read.Path, Source: read.Source}
	}
	return fact
}

// 完整编辑包成功之前只拥有私有逻辑根；旧预览只作为明确的一次失败回退。
func (i *importer) prepareTerrainCold(p *Prepared, ground *slk.Table, b *cliffBuilder, progress func(string)) error {
	if !i.logicalCold || i.topologyDisabled {
		if err := i.prepareCliffs(p, ground, b, progress); err != nil {
			return err
		}
		return i.prepareBlight(p, b, progress)
	}
	fact, err := i.tryLogicalTerrainCold(p, ground, b, progress)
	if err == nil {
		return nil
	}
	if cancelled := i.ctx.Err(); cancelled != nil {
		return cancelled
	}
	// try已经释放候选拥有引用；原目录与原作者N从未被写入，回退不再尝试完整包。
	b.budget.step("logical-cold-discarded")
	logical, disabled := i.logicalCold, i.topologyDisabled
	i.logicalCold, i.topologyDisabled = false, true
	defer func() { i.logicalCold, i.topologyDisabled = logical, disabled }()
	b.budget.step("legacy-preview-fallback")
	if previewErr := i.prepareCliffs(p, ground, b, progress); previewErr != nil {
		return fmt.Errorf("完整编辑包不可用（%s：%s）；旧预览也失败：%w", fact.Stage, fact.Reason, previewErr)
	}
	if previewErr := i.prepareBlight(p, b, progress); previewErr != nil {
		return fmt.Errorf("完整编辑包不可用（%s：%s）；旧预览荒芜失败：%w", fact.Stage, fact.Reason, previewErr)
	}
	p.Cliffs.Topology, p.Ramp, p.Scene.TerrainMaterials = nil, nil, nil
	p.Cliffs.TopologyPreparation = fact
	return nil
}

func (i *importer) tryLogicalTerrainCold(p *Prepared, ground *slk.Table, b *cliffBuilder, progress func(string)) (fact TopologyPreparationFact, err error) {
	fi, fp, fb, err := forkTopology(i, p, b)
	if err != nil {
		return topologyFailureFact(err), err
	}
	defer func() {
		if err != nil {
			discardTopologyCandidate(fi, fp, fb)
		}
	}()
	if err = fi.prepareCliffs(fp, ground, fb, progress); err != nil {
		return topologyFailureFact(err), err
	}
	if !fp.RampReady() {
		fact = fp.Cliffs.TopologyPreparation
		if fp.TopologyReady() && !fp.Cliffs.Topology.WaterReady {
			fact = TopologyPreparationFact{State: "unavailable", Stage: "ramp-water-consumer", Reason: "现存普通水缺少完整真实消费者"}
		}
		return fact, fmt.Errorf("完整逻辑冷包未就绪：%s", fact.Reason)
	}
	if err = fi.prepareBlight(fp, fb, progress); err != nil {
		return topologyFailureFact(err), err
	}
	// 所有资源、真实逻辑冷状态与紧凑荒芜都完整后，才一次交出候选所有权。
	*p, *b = *fp, *fb
	i.textures, i.sources = fi.textures, fi.sources
	b.importer, b.prepared = i, p
	return TopologyPreparationFact{State: "complete", Stage: "logical-cold-bound"}, nil
}

func (i *importer) prepareOptionalTopology(p *Prepared, ground *slk.Table, b *cliffBuilder, initial cliff.SelectionInput, selection *cliff.Selection, progress func(string)) {
	p.Cliffs.Topology = nil
	if i.topologyDisabled {
		p.Cliffs.TopologyPreparation = TopologyPreparationFact{State: "unavailable", Stage: "recovery-preview-only", Reason: "原文档完整作者包未安装；恢复保持原能力"}
		return
	}
	fi, fp, fb, err := forkTopology(i, p, b)
	if err == nil {
		if progress != nil {
			progress("准备完整坡道、材质及层级作者有限可达资源包")
		}
		err = fi.compileTopology(fp, ground, fb, initial, selection)
	}
	if err != nil {
		p.Cliffs.TopologyPreparation = topologyFailureFact(err)
		discardTopologyCandidate(fi, fp, fb)
		return
	}
	// 只有全部资源、层状态和目录校验通过才交出分叉所有权。
	*p, *b = *fp, *fb
	i.textures, i.sources = fi.textures, fi.sources
	b.importer, b.prepared = i, p
}

func (i *importer) compileTopology(p *Prepared, table *slk.Table, b *cliffBuilder, initial cliff.SelectionInput, selected *cliff.Selection) error {
	// 分叉期间原preview仍活；该峰值预留在发布后归还，不混入稳定目录身份。
	temporary := p.Cliffs.State.Cost().OwnedBytes
	if e := b.budget.reserve("topology-preview-overlap", "", temporary); e != nil {
		return e
	}
	defer func() { b.budget.refund(temporary) }()
	reserveTemporary := func(stage string, n uint64) error {
		next, err := cliffAdd(temporary, n)
		if err != nil {
			return err
		}
		if err = b.budget.reserve(stage, "", n); err != nil {
			return err
		}
		temporary = next
		return nil
	}
	height := (*special.HeightDefinition)(nil)
	if p.Special != nil {
		height = p.Special.Height
	}
	if height == nil {
		var hs SpecialHeightSource
		var e error
		height, hs, e = i.specialHeight(b.budget)
		if e != nil {
			return &CliffColdError{Stage: "topology-height", Row: "Terrain", Field: "MaxHeight", Resource: hs.Selected, Cause: e}
		}
		_ = hs // 完整来源已经写入importer，原值进入Height语义Key。
		initial.Snapshot.Ground = height.Ground()
		planSelection := cliff.PlanSelection
		if i.logicalCold {
			planSelection = cliff.PlanLogicalSelection
		}
		plan, e := planSelection(initial)
		if e != nil {
			return e
		}
		cat := &cliffCatalog{}
		needs := plan.RequiredCliffTypes()
		if len(needs) > 0 {
			cat, e = i.topologyCliffTable(b, "topology-initial-table")
			if e != nil {
				return e
			}
		}
		rows, e := cat.rows(needs)
		if e != nil {
			return e
		}
		var probes []CliffPresenceSource
		selected, probes, e = i.cliffSelect(plan, rows, b.budget)
		if e != nil {
			return e
		}
		b.manifest.Probes = append(b.manifest.Probes, probes...)
		b.manifest.Fields = append(b.manifest.Fields, cat.fields...)
	}
	p.Cliffs.Topology = &PreparedTopology{Height: height}
	b.manifest.MaxHeightBits = height.Info().ValueBits
	source := topologySource(p)
	// 只作有限域容量上界：四角各至多三差值、四位类型；不重算A的原生选择。
	groups := uint64((81 + 16) * 16)
	planBytes, err := topologyMemoryBytes(topologyMemoryPart{groups, 512}, topologyMemoryPart{uint64(len(initial.GroundIDs)) + uint64(len(initial.CliffIDs)), 16}, topologyMemoryPart{1, 4096})
	if err != nil {
		return err
	}
	if err = reserveTemporary("topology-plan-workspace", planBytes); err != nil {
		return err
	}
	b.budget.step("topology-plan-workspace")
	catalogInput := cliff.TopologyCatalogInput{Initial: initial, InitialSelection: selected, Height: height, SourceKey: source}
	if p.SpecialUniverse != nil && p.SpecialUniverse.sealed {
		catalogInput.UniverseKey = p.SpecialUniverse.pool.Key
	}
	plan, err := cliff.PlanTopologyCatalog(catalogInput)
	if err != nil {
		return err
	}
	catalog := &cliffCatalog{}
	needs := plan.RequiredCliffTypes()
	if len(needs) > 0 {
		catalog, err = i.topologyCliffTable(b, "topology-table")
		if err != nil {
			return err
		}
	}
	rows, err := catalog.rows(needs)
	if err != nil {
		return err
	}
	maxPath := uint64(64)
	for _, row := range rows {
		maxPath = max(maxPath, uint64(len(row.ModelStem))+64, uint64(len(row.RampStem))+64)
	}
	for _, rule := range initial.SpecialModels {
		maxPath = max(maxPath, uint64(len(rule.File))+64)
	}
	// 每有限普通组/原16条ramp至多4变体，另保全部special类型；旧请求前缀仍由A决定。
	requests := uint64((81+16)*16*4) + uint64(len(initial.SpecialModels))*16 + uint64(len(b.manifest.Models))
	selectionBytes, err := topologyMemoryBytes(topologyMemoryPart{requests, 2 * (uint64(unsafe.Sizeof(cliff.ModelRequest{})) + maxPath + 128)}, topologyMemoryPart{groups, 256}, topologyMemoryPart{uint64(len(initial.GroundIDs)) + uint64(len(rows))*2, 64})
	if err != nil {
		return err
	}
	if err = reserveTemporary("topology-selection-workspace", selectionBytes); err != nil {
		return err
	}
	b.budget.step("topology-selection-workspace")
	step, err := cliff.BeginTopologyCatalog(plan, rows)
	for err == nil && step.Selection == nil {
		if step.Cursor == nil || len(step.Probes) != 1 {
			return errors.New("完整目录没有唯一有序存在探针")
		}
		probe := step.Probes[0]
		if err = b.budget.reserve("topology-probe", probe.Path, uint64(48+len(probe.Path))); err != nil {
			return err
		}
		present, origin, e := i.cliffPresence(probe.Path)
		if e != nil {
			return e
		}
		b.manifest.Probes = append(b.manifest.Probes, CliffPresenceSource{probe.ID, probe.Path, origin, present})
		step, err = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: probe.ID, Path: probe.Path, Present: present})
	}
	if err != nil {
		return err
	}
	resources, err := b.models(step.Selection, catalog)
	if err != nil {
		return err
	}
	if p.Special == nil {
		ids := map[cliff.ModelID]bool{}
		for _, r := range selected.ModelRequests() {
			ids[r.ID] = true
		}
		base := cliff.Resources{NormalLineTexture: resources.NormalLineTexture}
		for _, r := range resources.Models {
			if ids[r.ID] {
				base.Models = append(base.Models, r)
			}
		}
		for _, r := range resources.Textures {
			if ids[r.Model] {
				base.Textures = append(base.Textures, r)
			}
		}
		compile := cliff.CompileCold
		if i.logicalCold {
			compile = cliff.CompileLogicalCold
		}
		candidate, e := compile(cliff.ColdInput{Layout: initial.Layout, Snapshot: initial.Snapshot, Selection: selected, Resources: base, Limits: initial.Limits})
		if e != nil {
			return e
		}
		p.Cliffs.State, p.Cliffs.Ground = candidate, height.Ground()
		p.Scene.Cliffs.State, p.Scene.Cliffs.Ground = candidate, height.Ground()
		b.manifest.InitialMinLayer = height.Info().MaxLayer
	}
	if err = i.prepareRampMaterials(p, table, b); err != nil {
		return err
	}
	ids := make([]cliff.FourCC, 0, len(p.Ramp.Sources))
	for _, row := range p.Ramp.Sources {
		ids = append(ids, cliff.FourCC(row.Rule.ID))
	}
	ids = append(ids, unusedUnknownGround(p.Terrain, ids)...)
	pool := p.Ramp.Bindings
	runtimeBytes, err := cliffArrayBytes(uint64(len(initial.GroundIDs))+uint64(len(rows))*2, 2*(uint64(unsafe.Sizeof(render.GroundTexture{}))+uint64(unsafe.Sizeof(cliff.TextureObjectKey{}))))
	if err != nil {
		return err
	}
	if err = b.budget.reserve("topology-runtime-ground-directory", "", runtimeBytes); err != nil {
		return err
	}
	// 只用实际状态的完整表；逻辑冷根保持原N，pool排序永不分配运行index。
	var runtime []render.GroundTexture
	var runtimeObjects []cliff.TextureObjectKey
	used := groundIndexUsed(p.GroundBytes)
	for _, id := range p.Cliffs.State.GroundIDs() {
		found := false
		for _, binding := range pool {
			if binding.Ground.TileID == binary.LittleEndian.Uint32(id[:]) {
				runtime = append(runtime, binding.Ground)
				runtimeObjects = append(runtimeObjects, binding.ObjectKey)
				found = true
				break
			}
		}
		// 原表头无点引用的未知行沿开图stock0占位槽；不进材质pool与候选。
		if index := len(runtime); !found && index < len(p.Scene.Ground) && p.Terrain.GroundIDs[index] == [4]byte(id) && table.Row(string(id[:])) == nil && (index >= 16 || !used[index]) {
			runtime = append(runtime, p.Scene.Ground[index])
			runtimeObjects = append(runtimeObjects, b.baseGroundObjects[index])
			found = true
		}
		if !found {
			return errors.New("完整pool缺真实初始运行Ground")
		}
	}
	b.manifest.RuntimeGround, b.manifest.RuntimeGroundObjects = runtime, runtimeObjects
	stock, err := b.stock(0, true)
	if err != nil {
		return err
	}
	fallback, err := b.topologyGroundObject(stock.object, stock.texture)
	if err != nil {
		return err
	}
	p.Scene.Cliffs.GroundFallback = &fallback
	b.manifest.Fields = append(b.manifest.Fields, catalog.fields...)
	metadata, err := topologyMemoryBytes(topologyMemoryPart{1, 4096}, topologyMemoryPart{uint64(len(resources.Models)), 512}, topologyMemoryPart{uint64(len(resources.Textures)), 256}, topologyMemoryPart{uint64(len(rows)), 512}, topologyMemoryPart{groups, 128}, topologyMemoryPart{uint64(len(initial.GroundIDs)) + uint64(len(initial.CliffIDs)), 8}, topologyMemoryPart{uint64(len(ids)), 128}, topologyMemoryPart{uint64(len(initial.SpecialModels)), 2 * uint64(unsafe.Sizeof(special.ModelRule{}))})
	if err != nil {
		return err
	}
	if err = b.budget.reserve("topology-catalog-metadata", "", metadata); err != nil {
		return err
	}
	b.budget.step("topology-catalog-metadata")
	// 只读逐层纹理校核不复制GEOS；临时索引按真实模型/绑定目录预扣。
	exportBytes, err := topologyMemoryBytes(topologyMemoryPart{uint64(len(resources.Models)), 256}, topologyMemoryPart{uint64(len(resources.Textures)), 128})
	if err != nil {
		return err
	}
	if err = reserveTemporary("topology-texture-validation-workspace", exportBytes); err != nil {
		return err
	}
	b.budget.step("topology-texture-validation-workspace")
	w := cliffHashWriter{sha256.New()}
	w.fixed(source)
	w.fixed(p.Ramp.Universe.Info().Key)
	w.fixed(cliffCatalogIdentity(b.manifest))
	for _, binding := range pool {
		w.fixed(binding.Ground)
		w.fixed(binding.ObjectKey)
		w.fixed(binding.SourceKey)
	}
	copy(source[:], w.h.Sum(nil))
	compiled, err := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{UniverseKey: catalogInput.UniverseKey, Resources: resources, GroundIDs: ids, SourceKey: source, OwnedBytes: b.budget.catalogBytes(temporary)})
	if err != nil {
		return err
	}
	baseCatalog := compiled
	// 潜在append资源整包分叉：失败只收回该能力，不污染已成功的原干陆目录。
	var universe *PreparedCliffUniverse
	universeFact := PreparationFact{State: "unavailable", Stage: "cliff-universe"}
	forkBytes, universeErr := topologyForkBytes(i, p, b)
	if p.SpecialUniverse != nil && p.SpecialUniverse.sealed {
		// 首次Surface之前已备实际共同源；这里仅接逻辑头，不能重建第二个universe。
		universe = p.SpecialUniverse.pool
		universeErr = nil
	} else if universeErr == nil {
		var fi *importer
		var fp *Prepared
		var fb *cliffBuilder
		fi, fp, fb, universeErr = forkTopology(i, p, b)
		if universeErr == nil {
			universe, universeErr = fi.prepareCliffUniverse(fp, fb, catalogInput, step.Selection, resources, ids)
			if universeErr == nil {
				fb.budget.refund(forkBytes)
				originalModels := b.manifest.Models
				*b = *fb
				b.importer, b.prepared, b.manifest.Models = i, p, originalModels
				// 此分叉只新增Cliff资源；当前完整Special仍由父Prepared唯一持有。
				if p.Special != nil {
					b.manifest.SpecialRuntime = &p.Special.Manifest
				}
				i.textures, i.sources = fi.textures, fi.sources
				compiled, universeErr = cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{UniverseKey: universe.Key, Resources: resources, GroundIDs: ids, SourceKey: source, OwnedBytes: b.budget.catalogBytes(temporary)})
			}
		}
	}
	if universeErr != nil {
		universeFact.Reason = universeErr.Error()
		universe = nil
		compiled = baseCatalog
		// 资源构造器失败不能抹去原已成功的目录正文。
		if compiled == nil {
			return universeErr
		}
	} else {
		universeFact = PreparationFact{State: "complete", Stage: "resource-precooled"}
		universe.CatalogBytes = compiled.Info().OwnedBytes
	}
	var definition *special.Definition
	if p.Special != nil {
		definition = p.Special.Definition
	}
	layers, err := special.CompileLayerState(special.LayerInput{Definition: definition, Width: uint32(p.Terrain.Width), Height: uint32(p.Terrain.Height), Point: func(id uint32) ([7]byte, error) {
		if int(id) >= len(p.Scene.Terrain.Points) {
			return [7]byte{}, editdoc.ErrUnsupported
		}
		return preparedLayerPoint(p, id)
	}, Limits: special.LayerLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxValidationPoints: 16777216}})
	if err != nil {
		return err
	}
	if layers.Info().InconsistentCount != 0 {
		_, e := special.PreserveLayers(layers, special.LayerUpdate{Point: func(id uint32) ([7]byte, error) { return preparedLayerPoint(p, id) }, Limits: special.LayerLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxValidationPoints: 16777216}})
		if e != nil {
			return &CliffColdError{Stage: "special-layer-consistency", Cause: e}
		}
		return errors.New("冷special层状态存在未识别的不一致")
	}
	state, err := cliff.BindTopology(p.Cliffs.State, cliff.TopologyBindInput{Catalog: compiled, Layers: layers, Snapshot: initial.Snapshot, Limits: initial.Limits})
	if err != nil {
		return err
	}
	if i.logicalCold {
		state, err = cliff.ColdSchedule(state, initial.Limits)
		if err != nil {
			return err
		}
	}
	if err = checkCliffInstance(state.Cost()); err != nil {
		return err
	}
	b.manifest.CatalogBytes = b.budget.catalogBytes(temporary)
	hash := cliffCatalogIdentity(b.manifest)
	p.Cliffs.Topology = &PreparedTopology{Catalog: compiled, SourceKey: source, GroundPool: pool, Height: height, Materials: p.Ramp.Universe, WaterReady: p.Water != nil && p.WaterPreparation.State == "complete" || !rampHasWater(p.Terrain.Points), Universe: universe, UniversePreparation: universeFact, Manifest: TopologyCatalogManifest{DomainKey: compiled.Info().DomainKey, Resources: resources, GroundPool: pool, Fields: b.manifest.Fields, Probes: b.manifest.Probes, Models: b.manifest.Models, Objects: b.manifest.Objects, GroundIDs: b.manifest.GroundIDs, CliffIDs: b.manifest.CliffIDs, CatalogBytes: b.manifest.CatalogBytes}}
	p.Cliffs.TopologyPreparation = TopologyPreparationFact{State: "complete", Stage: "bound"}
	p.Cliffs.State, p.Cliffs.Manifest, p.Cliffs.CatalogHash, p.Cliffs.CatalogBytes = state, b.manifest, hash, b.manifest.CatalogBytes
	p.Scene.Cliffs.State, p.Scene.Cliffs.Key, p.Scene.Cliffs.ColdCatalogBytes = state, hash, b.manifest.CatalogBytes
	p.Scene.Cliffs.Textures = append([]render.CliffTextureBinding(nil), b.bindings...)
	p.Scene.Cliffs.TopologyGroundPool = pool
	if unbound := p.Scene.TerrainMaterials.Unbound; len(unbound) != 0 {
		// 原表头无点引用的未知行：渲染池按stock0回退对象登记，供运行表逐项对池；不作材质来源（材质池与候选不含）。
		scene := append([]render.TopologyGroundBinding(nil), pool...)
		for _, id := range unbound {
			scene = append(scene, render.TopologyGroundBinding{Ground: render.GroundTexture{TileID: binary.LittleEndian.Uint32(id[:]), Texture: fallback.Texture, Columns: 4}, ObjectKey: fallback.ObjectKey, SourceKey: fallback.SourceKey})
		}
		p.Scene.Cliffs.TopologyGroundPool = scene
	}
	p.Scene.Cliffs.ResourceUniverseKey = cliffUniverseRenderKey(universe)
	p.Scene.Cliffs.RuntimeGround, p.Scene.Cliffs.RuntimeGroundObjects = runtime, runtimeObjects
	material := *p.Scene.TerrainMaterials
	material.GroundIDs = make([][4]byte, 0, state.RuntimeGroundCount())
	for _, id := range state.GroundIDs() {
		material.GroundIDs = append(material.GroundIDs, [4]byte(id))
	}
	material.PaletteKey = state.PaletteKey()
	p.Scene.TerrainMaterials = &material
	return nil
}

// 核原目录的每个真实命中及每个存在探针；不从当前活动Selection重新编号。
func (i *importer) restoreTopology(p, old *Prepared, runtime editdoc.TerrainRuntimeSnapshot) error {
	if !old.TopologyReady() || runtime.Catalog == nil || runtime.DocID != p.Scene.DocID || runtime.Revision != p.Scene.Revision || runtime.Surface == nil || runtime.Blight == nil {
		return editdoc.ErrRevisionConflict
	}
	if runtime.Catalog != old.Cliffs.Topology.Catalog && (runtime.Catalog.Info().UniverseKey == (cliff.Key{}) || runtime.Catalog.Info().UniverseKey != old.Cliffs.Topology.Catalog.Info().UniverseKey) {
		return editdoc.ErrRevisionConflict
	}
	for _, s := range old.Sources {
		body, err := i.read(s.Path)
		if err != nil {
			return err
		}
		if i.source(s.Path) != s || len(body) != s.Bytes {
			return fmt.Errorf("恢复来源漂移：%s", s.Path)
		}
	}
	for _, probe := range old.Cliffs.Manifest.Probes {
		found, origin, err := i.cliffPresence(probe.Path)
		if err != nil {
			return err
		}
		if found != probe.Present || !strings.EqualFold(origin, probe.Source) {
			return fmt.Errorf("恢复存在目录漂移：%s", probe.Path)
		}
	}
	c := *old.Cliffs
	c.State = runtime.Surface
	topology := *old.Cliffs.Topology
	topology.Catalog = runtime.Catalog
	c.Topology = &topology
	p.Cliffs = &c
	s := *old.Scene.Cliffs
	s.State = runtime.Surface
	p.Scene.Cliffs = &s
	// R7摘要继续描述原冷Prepared，不把当前热quad数移入该摘要。
	bl := *old.Blight
	bl.State = runtime.Blight
	p.Blight = &bl
	bs := *old.Scene.Blight
	bs.State = runtime.Blight
	p.Scene.Blight = &bs
	if old.Ramp != nil {
		p.Ramp = old.Ramp
		materials := *old.Scene.TerrainMaterials
		materials.GroundIDs = append([][4]byte(nil), p.Terrain.GroundIDs...)
		materials.PaletteKey = rampPaletteKey(materials.GroundIDs)
		p.Scene.TerrainMaterials = &materials
		p.PathingRules.Ground = append([]editdoc.GroundPathingRule(nil), old.PathingRules.Ground...)
		p.PathingRules.ID = old.PathingRules.ID
	}
	return nil
}

type TopologyCatalogManifest struct {
	DomainKey           cliff.Key
	Resources           cliff.Resources
	GroundPool          []render.TopologyGroundBinding
	Fields              []CliffFieldSource
	Probes              []CliffPresenceSource
	Models              []CliffModelSource
	Objects             []CliffTextureObject
	GroundIDs, CliffIDs [][4]byte
	CatalogBytes        uint64
}
type TopologyPreparationFact struct {
	State, Stage, Requested, Selected string
	Source                            ResourceSource
	Reason                            string
}
type CliffChoice struct {
	PaletteIndex        uint32
	ID                  [4]byte
	FirstPaletteIndex   uint32
	Selectable          bool
	Reason              string
	FromMaster          bool
	ExpectedAppendIndex *uint32 `json:",omitempty"`
	StoredType          uint8
	ConsumedCliffID     *[4]byte `json:",omitempty"`
}
type CliffCatalogSourceFact struct {
	Role                string
	PaletteIndex        uint32
	Requested, Selected string
	Resource            ResourceSource
	ContentKey          string
}
type CliffCatalogFacts struct {
	DocID, CatalogHash, DomainKey, ResourceKey                                    string
	TopologyPrepared                                                              bool
	Preparation                                                                   TopologyPreparationFact
	GroundCount, CliffCount                                                       uint32
	ModelCount, GroundBindingCount, TextureObjectCount, CatalogBytes, SourceCount uint64
	Sources                                                                       []CliffCatalogSourceFact
	Choices                                                                       []CliffChoice
	Truncated                                                                     bool
}

func (p *Prepared) CliffChoices(offset, limit int) (uint32, []CliffChoice, error) {
	if p == nil || p.Cliffs == nil || offset < 0 || limit < 1 || limit > 256 || offset > len(p.Terrain.CliffIDs) {
		return 0, nil, editdoc.ErrUnsupported
	}
	first := map[[4]byte]uint32{}
	out := make([]CliffChoice, 0, min(limit, len(p.Terrain.CliffIDs)-offset))
	for n, id := range p.Terrain.CliffIDs {
		f, ok := first[id]
		if !ok {
			f = uint32(n)
			first[id] = f
		}
		if n < offset || n >= offset+limit {
			continue
		}
		choice := CliffChoice{PaletteIndex: uint32(n), ID: id, FirstPaletteIndex: f, Selectable: p.TopologyReady()}
		if !choice.Selectable {
			choice.Reason = "完整冷作者资源未安装"
		} else if _, aliased := p.cliffAlias[id]; aliased {
			choice.Selectable, choice.Reason = false, "表头ID不在CliffTypes，仅按首个真实崖型显示"
		}
		out = append(out, choice)
	}
	return uint32(len(p.Terrain.CliffIDs)), out, nil
}

// 冷末端缓存短摘要，热State只复制小页，不遍历完整模型/来源目录。
func (p *Prepared) freezeCliffFacts() {
	if p == nil || p.Cliffs == nil {
		return
	}
	c := p.Cliffs
	f := &CliffCatalogFacts{DocID: p.Scene.DocID, CatalogHash: fmt.Sprintf("%x", c.CatalogHash), TopologyPrepared: p.TopologyReady(), Preparation: c.TopologyPreparation, GroundCount: uint32(len(p.Terrain.GroundIDs)), CliffCount: uint32(len(p.Terrain.CliffIDs)), TextureObjectCount: uint64(len(c.Manifest.Objects)), CatalogBytes: c.CatalogBytes}
	if c.Topology != nil && c.Topology.Catalog != nil {
		i := c.Topology.Catalog.Info()
		f.DomainKey, f.ResourceKey = fmt.Sprintf("%x", i.DomainKey), fmt.Sprintf("%x", i.ResourceKey)
		f.ModelCount, f.GroundBindingCount = i.ModelCount, i.GroundBindingCount
	}
	budget := 32 << 10
	short := func(s string, maxBytes int) string {
		n := min(len(s), maxBytes, budget)
		for n > 0 && !utf8.ValidString(s[:n]) {
			n--
		}
		if n < len(s) {
			f.Truncated = true
		}
		budget -= n
		return strings.Clone(s[:n])
	}
	fixSource := func(s ResourceSource) ResourceSource {
		s.Path = short(s.Path, 1024)
		s.Source = short(s.Source, 1024)
		return s
	}
	f.Preparation.Stage = short(f.Preparation.Stage, 128)
	f.Preparation.Requested = short(f.Preparation.Requested, 1024)
	f.Preparation.Selected = short(f.Preparation.Selected, 1024)
	f.Preparation.Reason = short(f.Preparation.Reason, 1024)
	f.Preparation.Source = fixSource(f.Preparation.Source)
	for _, model := range c.Manifest.Models {
		f.SourceCount++
		if len(f.Sources) >= 32 {
			f.Truncated = true
			continue
		}
		f.Sources = append(f.Sources, CliffCatalogSourceFact{Role: "model", PaletteIndex: model.TypeIndex, Requested: short(model.Requested, 1024), Selected: short(model.Selected, 1024), Resource: fixSource(model.Resource), ContentKey: fmt.Sprintf("%x", model.Info.Key)})
	}
	for _, field := range c.Manifest.Fields {
		f.SourceCount++
		if len(f.Sources) >= 32 {
			f.Truncated = true
			continue
		}
		f.Sources = append(f.Sources, CliffCatalogSourceFact{Role: "field", PaletteIndex: field.PaletteIndex, Requested: short(field.Field, 1024), Selected: short(field.Effective, 1024), Resource: fixSource(field.Resource)})
	}
	for _, object := range c.Manifest.Objects {
		f.SourceCount++
		if len(f.Sources) >= 32 {
			f.Truncated = true
			continue
		}
		f.Sources = append(f.Sources, CliffCatalogSourceFact{Role: "texture", Requested: short(object.Requested, 1024), Selected: short(object.Selected, 1024), Resource: fixSource(object.Source), ContentKey: fmt.Sprintf("%x", object.Object)})
	}
	_, f.Choices, _ = p.CliffChoices(0, 32)
	if len(f.Choices) < len(p.Terrain.CliffIDs) {
		f.Truncated = true
	}
	// 未完成包也保缓存，独立于可用能力指针。
	c.coldFacts = f
	if c.Topology != nil {
		c.Topology.ColdFacts = f
	}
}
func (p *Prepared) CliffColdFacts() *CliffCatalogFacts {
	if p == nil || p.Cliffs == nil || p.Cliffs.coldFacts == nil {
		return nil
	}
	f := *p.Cliffs.coldFacts
	f.Sources = append([]CliffCatalogSourceFact(nil), f.Sources...)
	f.Choices = append([]CliffChoice(nil), f.Choices...)
	return &f
}

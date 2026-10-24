package sceneimport

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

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

// 分叉拥有所有可变目录。纹理/GEOS正文只读共享，临时目录仍预留联合冷预算。
func forkTopology(i *importer, p *Prepared, b *cliffBuilder) (*importer, *Prepared, *cliffBuilder, error) {
	fi, fp, fb := *i, *p, *b
	budget := *b.budget
	fb.budget = &budget
	if e := fb.budget.reserve("topology-private-fork", "", uint64(512)+uint64(len(b.objects))*192+uint64(len(i.sources))*192+uint64(len(b.bindings))*128+uint64(len(b.manifest.Models))*256); e != nil {
		return nil, nil, nil, e
	}
	fi.textures = make(map[render.AssetKey]render.TextureAsset, len(i.textures))
	for k, v := range i.textures {
		fi.textures[k] = v
	}
	fi.sources = make(map[string]ResourceSource, len(i.sources))
	for k, v := range i.sources {
		fi.sources[k] = v
	}
	fc := *p.Cliffs
	fp.Cliffs = &fc
	if p.Special != nil {
		fs := *p.Special
		fs.modelTextures = make(map[uint32][]specialTextureReference, len(p.Special.modelTextures))
		for k, v := range p.Special.modelTextures {
			fs.modelTextures[k] = v
		}
		fp.Special = &fs
	}
	source := *p.Scene.Cliffs
	fp.Scene.Cliffs = &source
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

func (i *importer) prepareOptionalTopology(p *Prepared, ground *slk.Table, b *cliffBuilder, initial cliff.SelectionInput, selection *cliff.Selection, progress func(string)) {
	p.Cliffs.Topology = nil
	if i.topologyDisabled {
		p.Cliffs.TopologyPreparation = TopologyPreparationFact{State: "unavailable", Stage: "recovery-preview-only", Reason: "原文档完整作者包未安装；恢复保持原能力"}
		return
	}
	fi, fp, fb, err := forkTopology(i, p, b)
	if err == nil {
		if progress != nil {
			progress("准备干陆层级作者有限可达资源包")
		}
		err = fi.compileTopology(fp, ground, fb, initial, selection)
	}
	if err != nil {
		fact := TopologyPreparationFact{State: "unavailable", Stage: "optional-bundle", Reason: err.Error()}
		var ce *CliffColdError
		if errors.As(err, &ce) {
			fact.Stage, fact.Requested, fact.Selected, fact.Source = ce.Stage, ce.Requested, ce.Selected, ce.Resource
		}
		var field *CliffFieldError
		if errors.As(err, &field) {
			fact.Stage = "cliff-field"
			fact.Requested = field.Field.ID + "." + field.Field.Field
			fact.Source = field.Field.Resource
		}
		var budget *CliffBudgetError
		if errors.As(err, &budget) {
			fact.Stage = budget.Stage
			fact.Requested = budget.Path
		}
		var read *ResourceReadError
		if errors.As(err, &read) {
			fact.Stage = "resource-read"
			fact.Requested = read.Path
			fact.Source = ResourceSource{Path: read.Path, Source: read.Source}
		}
		p.Cliffs.TopologyPreparation = fact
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
	defer b.budget.refund(temporary)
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
		plan, e := cliff.PlanSelection(initial)
		if e != nil {
			return e
		}
		cat := &cliffCatalog{}
		needs := plan.RequiredCliffTypes()
		if len(needs) > 0 {
			raw, e := i.cliffRead(`TerrainArt\CliffTypes.slk`)
			if e != nil {
				return e
			}
			cat.table, e = slk.Parse(raw)
			if e != nil {
				return e
			}
			cat.resource = i.source(`TerrainArt\CliffTypes.slk`)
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
	plan, err := cliff.PlanTopologyCatalog(cliff.TopologyCatalogInput{Initial: initial, InitialSelection: selected, Height: height, SourceKey: source})
	if err != nil {
		return err
	}
	catalog := &cliffCatalog{}
	needs := plan.RequiredCliffTypes()
	if len(needs) > 0 {
		body, e := i.cliffRead(`TerrainArt\CliffTypes.slk`)
		if e != nil {
			return e
		}
		if e = b.budget.reserve("topology-table", "CliffTypes", uint64(len(body))*16); e != nil {
			return e
		}
		catalog.table, err = slk.Parse(body)
		if err != nil {
			return err
		}
		catalog.resource = i.source(`TerrainArt\CliffTypes.slk`)
	}
	rows, err := catalog.rows(needs)
	if err != nil {
		return err
	}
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
		candidate, e := cliff.CompileCold(cliff.ColdInput{Layout: initial.Layout, Snapshot: initial.Snapshot, Selection: selected, Resources: base, Limits: initial.Limits})
		if e != nil {
			return e
		}
		p.Cliffs.State, p.Cliffs.Ground = candidate, height.Ground()
		p.Scene.Cliffs.State, p.Scene.Cliffs.Ground = candidate, height.Ground()
		b.manifest.InitialMinLayer = height.Info().MaxLayer
	}
	var pool []render.TopologyGroundBinding
	ids := step.Selection.RequiredGroundIDs()
	for _, id := range ids {
		row := table.Row(string(id[:]))
		if row == nil {
			return fmt.Errorf("%w：完整目录地表%s缺行", editdoc.ErrUnsupported, id)
		}
		texture, object, e := b.ground([4]byte(id), row["dir"], row["file"])
		if e != nil {
			return e
		}
		var logical render.LogicalSourceKey
		for _, binding := range b.bindings {
			if binding.ObjectKey == object {
				logical = binding.SourceKey
				break
			}
		}
		pool = append(pool, render.TopologyGroundBinding{Ground: texture, ObjectKey: object, SourceKey: logical})
	}
	if err = b.budget.reserve("topology-ground-pool", "", uint64(len(pool))*128); err != nil {
		return err
	}
	// 此时才按真实初始Selection填运行前缀，pool排序永不分配运行index。
	var runtime []render.GroundTexture
	var runtimeObjects []cliff.TextureObjectKey
	for _, g := range selected.RuntimeGrounds() {
		if g.Index != uint32(len(runtime)) {
			return errors.New("真实初始运行Ground前缀不连续")
		}
		found := false
		for _, binding := range pool {
			if binding.Ground.TileID == binary.LittleEndian.Uint32(g.ID[:]) {
				runtime = append(runtime, binding.Ground)
				runtimeObjects = append(runtimeObjects, binding.ObjectKey)
				found = true
				break
			}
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
	for _, binding := range b.bindings {
		if binding.ObjectKey == stock.object {
			v := binding
			p.Scene.Cliffs.GroundFallback = &v
			break
		}
	}
	b.manifest.Fields = append(b.manifest.Fields, catalog.fields...)
	if err = b.budget.reserve("topology-catalog-metadata", "", uint64(1024+len(resources.Models)*192+len(resources.Textures)*96+len(rows)*256+len(ids)*64)); err != nil {
		return err
	}
	w := cliffHashWriter{sha256.New()}
	w.fixed(source)
	w.fixed(cliffCatalogIdentity(b.manifest))
	for _, binding := range pool {
		w.fixed(binding.Ground)
		w.fixed(binding.ObjectKey)
		w.fixed(binding.SourceKey)
	}
	copy(source[:], w.h.Sum(nil))
	compiled, err := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{Resources: resources, GroundIDs: ids, SourceKey: source, OwnedBytes: b.budget.limit - b.budget.remaining - temporary})
	if err != nil {
		return err
	}
	var definition *special.Definition
	if p.Special != nil {
		definition = p.Special.Definition
	}
	layers, err := special.CompileLayerState(special.LayerInput{Definition: definition, Width: uint32(p.Terrain.Width), Height: uint32(p.Terrain.Height), Point: func(id uint32) ([7]byte, error) {
		if int(id) >= len(p.Scene.Terrain.Points) {
			return [7]byte{}, editdoc.ErrUnsupported
		}
		return p.Scene.Terrain.Points[id], nil
	}, Limits: special.LayerLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxValidationPoints: 16777216}})
	if err != nil {
		return err
	}
	if layers.Info().InconsistentCount != 0 {
		_, e := special.PreserveLayers(layers, special.LayerUpdate{Point: func(id uint32) ([7]byte, error) { return p.Scene.Terrain.Points[id], nil }, Limits: special.LayerLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxValidationPoints: 16777216}})
		if e != nil {
			return &CliffColdError{Stage: "special-layer-consistency", Cause: e}
		}
		return errors.New("冷special层状态存在未识别的不一致")
	}
	state, err := cliff.BindTopology(p.Cliffs.State, cliff.TopologyBindInput{Catalog: compiled, Layers: layers, Snapshot: initial.Snapshot, Limits: initial.Limits})
	if err != nil {
		return err
	}
	if err = checkCliffInstance(state.Cost()); err != nil {
		return err
	}
	b.manifest.CatalogBytes = b.budget.limit - b.budget.remaining - temporary
	hash := cliffCatalogIdentity(b.manifest)
	p.Cliffs.Topology = &PreparedTopology{Catalog: compiled, SourceKey: source, GroundPool: pool, Height: height, Manifest: TopologyCatalogManifest{DomainKey: compiled.Info().DomainKey, Resources: resources, GroundPool: pool, Fields: b.manifest.Fields, Probes: b.manifest.Probes, Models: b.manifest.Models, Objects: b.manifest.Objects, GroundIDs: b.manifest.GroundIDs, CliffIDs: b.manifest.CliffIDs, CatalogBytes: b.manifest.CatalogBytes}}
	p.Cliffs.TopologyPreparation = TopologyPreparationFact{State: "complete", Stage: "bound"}
	p.Cliffs.State, p.Cliffs.Manifest, p.Cliffs.CatalogHash, p.Cliffs.CatalogBytes = state, b.manifest, hash, b.manifest.CatalogBytes
	p.Scene.Cliffs.State, p.Scene.Cliffs.Key, p.Scene.Cliffs.ColdCatalogBytes = state, hash, b.manifest.CatalogBytes
	p.Scene.Cliffs.Textures = append([]render.CliffTextureBinding(nil), b.bindings...)
	p.Scene.Cliffs.TopologyGroundPool = pool
	p.Scene.Cliffs.RuntimeGround, p.Scene.Cliffs.RuntimeGroundObjects = runtime, runtimeObjects
	return nil
}

// 核原目录的每个真实命中及每个存在探针；不从当前活动Selection重新编号。
func (i *importer) restoreTopology(p, old *Prepared, runtime editdoc.TerrainRuntimeSnapshot) error {
	if !old.TopologyReady() || runtime.Catalog != old.Cliffs.Topology.Catalog || runtime.DocID != p.Scene.DocID || runtime.Revision != p.Scene.Revision || runtime.Surface == nil || runtime.Blight == nil {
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
	PaletteIndex      uint32
	ID                [4]byte
	FirstPaletteIndex uint32
	Selectable        bool
	Reason            string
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

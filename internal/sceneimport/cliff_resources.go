package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"math"
	"path"
	"strings"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

type CliffModelSource struct {
	ID                  cliff.ModelID
	TypeIndex           uint32
	Requested, Selected string
	Format              mdx.ClassicFormat
	Resource            ResourceSource
	Attempts            []CliffTextureAttempt
	Info                mdx.TerrainSourceInfo
}
type CliffTextureRequest struct {
	Requested string
	Flags     uint32
	Ground    bool
	Object    cliff.TextureObjectKey
	Attempts  []CliffTextureAttempt
}
type CliffManifest struct {
	GroundIDs, CliffIDs  [][4]byte
	Fields               []CliffFieldSource
	Probes               []CliffPresenceSource
	Special              []cliff.SpecialTerrain
	SpecialRuntime       *SpecialCatalogManifest
	Models               []CliffModelSource
	Objects              []CliffTextureObject
	TextureRequests      []CliffTextureRequest
	RuntimeGround        []render.GroundTexture
	RuntimeGroundObjects []cliff.TextureObjectKey
	GeometryProfile      cliff.Profile
	DrawProfile          render.CliffProfile
	GroundProfile        render.GroundProfile
	GroundRulesID        string
	MaxHeightBits        uint32
	InitialMinLayer      int32
	CatalogBytes         uint64
}
type PreparedCliffs struct {
	Topology                        *PreparedTopology
	TopologyPreparation             TopologyPreparationFact
	coldFacts                       *CliffCatalogFacts
	CatalogHash                     render.AssetKey
	Manifest                        CliffManifest
	State                           *cliff.State
	Ground                          *water.GroundDefinition
	CatalogBytes, SurfaceIndexBytes uint64
	SurfaceNodeCapacity             uint32
}
type cliffBuilder struct {
	importer          *importer
	prepared          *Prepared
	budget            *cliffBudget
	manifest          CliffManifest
	objects           map[cliff.TextureObjectKey]cliffLoadedTexture
	textureCache      map[cliff.TextureObjectKey]cliffLoadedTexture
	images            map[render.AssetKey]bool
	bindings          []render.CliffTextureBinding
	baseGroundObjects []cliff.TextureObjectKey
	definitions       map[string]*mdx.TerrainSourceDefinition
	surfaceBytes      uint64
	surfaceNodes      uint32
}

func newCliffBuilder(i *importer, p *Prepared, limit uint64) (*cliffBuilder, error) {
	if i == nil || p == nil {
		return nil, errors.New("崖坡冷准备没有输入")
	}
	b := &cliffBuilder{importer: i, prepared: p, budget: newCliffBudget(limit), objects: map[cliff.TextureObjectKey]cliffLoadedTexture{}, textureCache: map[cliff.TextureObjectKey]cliffLoadedTexture{}, images: map[render.AssetKey]bool{}, definitions: map[string]*mdx.TerrainSourceDefinition{}}
	if i.textures == nil {
		i.textures = map[render.AssetKey]render.TextureAsset{}
	}
	palette, e := cliffArrayBytes(uint64(len(p.Terrain.GroundIDs))+uint64(len(p.Terrain.CliffIDs)), 4)
	if e != nil {
		return nil, e
	}
	if e = b.budget.reserve("palette-directory", "", palette+256); e != nil {
		return nil, e
	}
	authorDirectory, e := cliffArrayBytes(uint64(len(p.Terrain.GroundIDs)), 80)
	if e != nil {
		return nil, e
	}
	if e = b.budget.reserve("author-ground-directory", "", authorDirectory); e != nil {
		return nil, e
	}
	cells, e := cliffMul(uint64(p.Terrain.Width-1), uint64(p.Terrain.Height-1))
	if e != nil || cells == 0 {
		return nil, errors.New("崖坡surface维度无效")
	}
	nodes, e := cliffMul(cells, 4)
	if e != nil || nodes > math.MaxUint32 {
		return nil, errors.New("surface目录数量溢出")
	}
	nodes--
	// 每node为44B正文+32B候选+4B标记，每cell两int32 leaf，128B目录；完整预留后才建树。
	n, e := cliffMul(nodes, 80)
	if e != nil {
		return nil, e
	}
	leaves, e := cliffMul(cells, 8)
	if e != nil {
		return nil, e
	}
	n, e = cliffAdd(n, leaves)
	if e != nil {
		return nil, e
	}
	n, e = cliffAdd(n, 128)
	if e != nil {
		return nil, e
	}
	if e = b.budget.reserve("surface-index-directory", "", n); e != nil {
		return nil, e
	}
	b.surfaceBytes, b.surfaceNodes = n, uint32(nodes)
	b.manifest = CliffManifest{GroundIDs: append([][4]byte(nil), p.Terrain.GroundIDs...), CliffIDs: append([][4]byte(nil), p.Terrain.CliffIDs...), GeometryProfile: cliff.KKWEEditorPreviewProfile(), DrawProfile: render.DefaultCliffProfile(), GroundProfile: p.Scene.GroundProfile, GroundRulesID: p.Rules.ID, MaxHeightBits: math.Float32bits(p.Rules.MaxHeight)}
	return b, nil
}

func (i *importer) cliffSelectedBody(request string) ([]byte, string, mdx.ClassicFormat, []CliffTextureAttempt, error) {
	format := mdx.ClassicBinaryMDX
	ext := strings.ToLower(path.Ext(strings.ReplaceAll(request, `\`, "/")))
	candidates := []string{request}
	if ext == ".mdl" {
		candidates = []string{request[:len(request)-4] + ".mdx", request}
	} else if ext != ".mdx" {
		return nil, "", format, nil, errors.New("选中模型扩展不是MDX/MDL")
	}
	var attempts []CliffTextureAttempt
	for _, candidate := range candidates {
		data, e := i.cliffRead(candidate)
		a := CliffTextureAttempt{Path: candidate, Source: i.source(candidate)}
		if e != nil {
			a.Source = waterFailedReadSource(candidate, e)
			a.Error = e.Error()
			a.Stage = "missing"
			if !errors.Is(e, ErrMissing) {
				a.Stage = "read-failed"
			}
			attempts = append(attempts, a)
			if errors.Is(e, ErrMissing) {
				continue
			}
			return nil, candidate, format, attempts, cliffFailure("model-read", request, candidate, a.Source, attempts, e)
		}
		a.Stage = "selected"
		attempts = append(attempts, a)
		if strings.EqualFold(path.Ext(candidate), ".mdl") && !bytes.HasPrefix(data, []byte("MDLX")) {
			format = mdx.ClassicTextMDL
		}
		return data, candidate, format, attempts, nil
	}
	return nil, "", format, attempts, cliffFailure("selected-model-missing", request, "", ResourceSource{Path: request}, attempts, ErrMissing)
}

type cliffModelSelection interface {
	ModelRequests() []cliff.ModelRequest
	SpecialModelIDs() []cliff.ModelID
}

func (b *cliffBuilder) models(selection cliffModelSelection, catalog *cliffCatalog) (cliff.Resources, error) {
	var resources cliff.Resources
	specialIDs := map[cliff.ModelID]bool{}
	for _, id := range selection.SpecialModelIDs() {
		specialIDs[id] = true
	}
	for _, request := range selection.ModelRequests() {
		if e := b.budget.reserve("model-directory", request.RequestedPath, uint64(256+len(request.RequestedPath))); e != nil {
			return resources, e
		}
		data, actual, format, attempts, e := b.importer.cliffSelectedBody(request.RequestedPath)
		if e != nil {
			return resources, e
		}
		source := b.importer.source(actual)
		identity := fmt.Sprintf("%d/%s", format, source.SHA256)
		definition, ok := b.definitions[identity]
		if !ok {
			if uint64(len(data)) > b.budget.remaining {
				return resources, cliffFailure("source-input", request.RequestedPath, actual, source, attempts, &CliffBudgetError{"source-input", actual, uint64(len(data)), b.budget.remaining})
			}
			b.budget.step("source-compile")
			definition, e = mdx.CompileTerrainSource(data, mdx.TerrainSourceOptions{Format: format, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: b.budget.remaining, MaxRetainedBytes: b.budget.remaining}})
			if e != nil {
				return resources, cliffFailure("source-compile", request.RequestedPath, actual, source, attempts, e)
			}
			if e = b.budget.reserve("source-retained", actual, definition.Info().RetainedBytes); e != nil {
				return resources, cliffFailure("source-retained", request.RequestedPath, actual, source, attempts, e)
			}
			b.definitions[identity] = definition
		}
		info := definition.Info()
		requirementsBytes, e := cliffArrayBytes(uint64(info.TextureCount), 80)
		if e == nil {
			var refs uint64
			refs, e = cliffMul(uint64(info.GeosetCount), uint64(info.LayerCount))
			if e == nil {
				refs, e = cliffMul(refs, 12)
				if e == nil {
					requirementsBytes, e = cliffAdd(requirementsBytes, refs)
				}
			}
		}
		if e != nil {
			return resources, e
		}
		if e = b.budget.reserve("source-requirement-directory", actual, requirementsBytes); e != nil {
			return resources, cliffFailure("source-requirement-directory", request.RequestedPath, actual, source, attempts, e)
		}
		resources.Models = append(resources.Models, cliff.ModelResource{ID: request.ID, Source: definition})
		b.manifest.Models = append(b.manifest.Models, CliffModelSource{request.ID, request.CliffTypeIndex, request.RequestedPath, actual, format, source, append([]CliffTextureAttempt(nil), attempts...), info})
		var specialRefs []specialTextureReference
		if specialIDs[request.ID] {
			n, err := cliffArrayBytes(uint64(info.TextureCount), 40)
			if err != nil {
				return resources, err
			}
			if err = b.budget.reserve("special-model-bindings", actual, n); err != nil {
				return resources, err
			}
		}
		for _, requirement := range definition.TextureRequirements() {
			var image cliffLoadedTexture
			if requirement.Source.Path == "" {
				image, e = b.stock(2, false)
			} else {
				image, e = b.texture(requirement.Source.Path, 14, false)
			}
			if e != nil {
				return resources, cliffFailure("source-texture", request.RequestedPath, actual, source, attempts, e)
			}
			if requirement.Source.ReplaceableID == 11 {
				if uint64(request.CliffTypeIndex) >= uint64(len(b.prepared.Terrain.CliffIDs)) {
					return resources, errors.New("模型类型不在原CliffIDs表")
				}
				id := cliff.FourCC(b.prepared.Terrain.CliffIDs[request.CliffTypeIndex])
				name, err := catalog.texture(request.CliffTypeIndex, id)
				if err != nil {
					return resources, err
				}
				flags := ((request.CliffTypeIndex & 0xffffffd0) ^ 1) | 0x10
				image, e = b.texture(name, flags, false)
				if e != nil {
					return resources, e
				}
			}
			resources.Textures = append(resources.Textures, cliff.TextureBinding{Model: request.ID, TextureID: requirement.TextureID, Object: image.object})
			if specialIDs[request.ID] {
				specialRefs = append(specialRefs, specialTextureReference{requirement.TextureID, [32]byte(image.object)})
			}
		}
		if specialIDs[request.ID] {
			b.prepared.Special.recordModelTextures(uint32(request.ID), specialRefs)
		}
	}
	if b.manifest.GeometryProfile.DebugNormals {
		image, e := b.stock(12, false)
		if e != nil {
			return resources, e
		}
		resources.NormalLineTexture = image.object
	}
	return resources, nil
}

func (i *importer) prepareCliffs(p *Prepared, groundTable *slk.Table, b *cliffBuilder, progress func(string)) (err error) {
	defer func() {
		if err == nil {
			return
		}
		var outer *CliffColdError
		if errors.As(err, &outer) {
			return
		}
		source := ResourceSource{}
		stage := "cold-compile"
		var field *CliffFieldError
		var budget *CliffBudgetError
		if errors.As(err, &field) {
			f := field.Field
			outer := &CliffColdError{Stage: "cliff-field", Row: f.ID, Field: f.Field, PaletteIndex: f.PaletteIndex, Resource: f.Resource, Cause: err}
			copy(outer.TypeID[:], f.ID)
			err = outer
			return
		}
		if errors.As(err, &budget) {
			stage = budget.Stage
			source = i.source(budget.Path)
		}
		err = cliffFailure(stage, source.Path, source.Path, source, nil, err)
	}()
	if progress == nil {
		progress = func(string) {}
	}
	progress("准备普通崖坡原目录与地表空间")
	var ground *water.GroundDefinition
	var e error
	if p.Special != nil {
		ground = p.Special.Height.Ground()
	} else {
		ground, e = water.CompileGround(water.GroundRules{MaxHeight: p.Rules.MaxHeight})
	}
	if e != nil {
		return e
	}
	minimum, e := ground.InitialMinLayer()
	if e != nil {
		return e
	}
	b.manifest.InitialMinLayer = minimum
	layout, e := cliff.CompileLayout(cliff.GridInput{Width: uint32(p.Terrain.Width), Height: uint32(p.Terrain.Height), AuthorOrigin: cliff.Vec2{p.Terrain.CenterX, p.Terrain.CenterY}})
	if e != nil {
		return e
	}
	raw, e := i.doc.ReadOriginalMember("war3map.w3e")
	if e != nil {
		return cliffFailure("original-w3e", "war3map.w3e", "", waterFailedReadSource("war3map.w3e", e), nil, e)
	}
	i.record("war3map.w3e", "map", raw)
	sha := sha256.Sum256(raw)
	var legacy []cliff.SpecialTerrain
	var specialRuntime *special.Definition
	var modelRules []special.ModelRule
	if p.Special != nil {
		specialRuntime, modelRules = p.Special.Definition, p.Special.Manifest.ModelRules
		b.manifest.SpecialRuntime = &p.Special.Manifest
		b.manifest.MaxHeightBits = p.Special.Height.Info().ValueBits
	} else {
		if e = b.budget.reserve("special-directory", "", uint64(len(p.PathingRules.TerrainDoodads))*64); e != nil {
			return e
		}
		legacy, e = cliffSpecial(p.PathingRules.TerrainDoodads)
		if e != nil {
			return e
		}
	}
	b.manifest.Special = legacy
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: p.Scene.DocID, SourceSHA: sha, Revision: p.Scene.Revision}, View: water.GroundView{Width: uint32(p.Terrain.Width), Height: uint32(p.Terrain.Height), Points: p.Scene.Terrain.Points, Deformation: water.GroundDeformationInactive}, Ground: ground}
	groundIDs := make([]cliff.FourCC, len(p.Terrain.GroundIDs))
	for n, id := range p.Terrain.GroundIDs {
		groundIDs[n] = cliff.FourCC(id)
	}
	cliffIDs := make([]cliff.FourCC, len(p.Terrain.CliffIDs))
	for n, id := range p.Terrain.CliffIDs {
		cliffIDs[n] = cliff.FourCC(id)
	}
	limits := cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
	selectionInput := cliff.SelectionInput{Layout: layout, Snapshot: snapshot, GroundIDs: groundIDs, CliffIDs: cliffIDs, Special: legacy, SpecialRuntime: specialRuntime, SpecialModels: modelRules, Profile: b.manifest.GeometryProfile, Limits: limits}
	planSelection := cliff.PlanSelection
	if i.logicalCold {
		planSelection = cliff.PlanLogicalSelection
	}
	plan, e := planSelection(selectionInput)
	if e != nil {
		return e
	}
	catalog := &cliffCatalog{}
	needs := plan.RequiredCliffTypes()
	if len(needs) > 0 {
		body, err := i.cliffRead(`TerrainArt\CliffTypes.slk`)
		if err != nil {
			return cliffFailure("cliff-table-read", `TerrainArt\CliffTypes.slk`, "", waterFailedReadSource(`TerrainArt\CliffTypes.slk`, err), nil, err)
		}
		// SYLK的行/单元/token索引在Parse前保守计费，未用表不读。
		n, err := cliffArrayBytes(uint64(len(body)), 16)
		if err != nil {
			return err
		}
		if err = b.budget.reserve("cliff-table-directory", `TerrainArt\CliffTypes.slk`, n); err != nil {
			return err
		}
		catalog.table, e = slk.Parse(body)
		catalog.resource = i.source(`TerrainArt\CliffTypes.slk`)
		if e != nil {
			return cliffFailure("cliff-table-parse", `TerrainArt\CliffTypes.slk`, `TerrainArt\CliffTypes.slk`, catalog.resource, nil, e)
		}
	}
	rows, e := catalog.rows(needs)
	if e != nil {
		return e
	}
	// runtime保完整作者前缀及实际消费field可能追加的capacity；不拿低nibble截原表。
	runtimeCapacity := uint64(len(p.Terrain.GroundIDs))
	for _, row := range rows {
		for _, f := range []cliff.CliffTileField{row.GroundTile, row.UpperTile} {
			if f.Kind == cliff.CliffTileID {
				runtimeCapacity++
			}
		}
	}
	runtimeDirectory, e := cliffArrayBytes(runtimeCapacity, 84)
	if e != nil {
		return e
	}
	if e = b.budget.reserve("runtime-ground-directory", "", runtimeDirectory); e != nil {
		return e
	}
	selection, probes, e := i.cliffSelect(plan, rows, b.budget)
	if e != nil {
		return e
	}
	b.manifest.Probes = probes
	resources, e := b.models(selection, catalog)
	if e != nil {
		return e
	}
	input := cliff.ColdInput{Layout: layout, Snapshot: snapshot, Selection: selection, Resources: resources, Limits: limits}
	estimate, compile := cliff.EstimateCold, cliff.CompileCold
	if i.logicalCold {
		estimate, compile = cliff.EstimateLogicalCold, cliff.CompileLogicalCold
	}
	cost, e := estimate(input)
	if e != nil {
		return e
	}
	if e = checkCliffInstance(cost); e != nil {
		return e
	}
	if i.logicalCold {
		progress("建立原N／无实例的逻辑冷根，实际派生等待首维护")
	} else {
		progress("编译旧无调度预览的冷几何与冷热依赖")
	}
	state, e := compile(input)
	if e != nil {
		return e
	}
	var runtime []render.GroundTexture
	var runtimeObjects []cliff.TextureObjectKey
	for _, id := range state.GroundIDs() {
		index := len(runtime)
		var texture render.GroundTexture
		var object cliff.TextureObjectKey
		if index < len(p.Scene.Ground) && p.Terrain.GroundIDs[index] == [4]byte(id) {
			texture, object = p.Scene.Ground[index], b.baseGroundObjects[index]
		} else {
			row := groundTable.Row(string(id[:]))
			if row == nil {
				return &CliffColdError{Stage: "runtime-ground", Row: string(id[:]), Field: "dir/file", Resource: i.source(`TerrainArt\Terrain.slk`), Cause: errors.New("实际运行地表行缺失")}
			}
			texture, object, e = b.ground([4]byte(id), row["dir"], row["file"])
			if e != nil {
				return e
			}
		}
		runtime = append(runtime, texture)
		runtimeObjects = append(runtimeObjects, object)
	}
	var fallback *render.CliffTextureBinding
	// 未执行的逻辑格不调用旧全图primitive扫描；未来stock0由完整目录无条件预备。
	for id, total := uint64(0), uint64(p.Terrain.Width-1)*uint64(p.Terrain.Height-1); !i.logicalCold && id < total; id++ {
		cell, err := state.GroundCell(cliff.CellID(id))
		if err != nil {
			return err
		}
		for _, layer := range cell.Layers {
			if layer.UsesStock0 {
				stock, err := b.stock(0, true)
				if err != nil {
					return err
				}
				for _, o := range b.manifest.Objects {
					if o.Object == stock.object {
						fallback = &render.CliffTextureBinding{ObjectKey: o.Object, Texture: o.Texture, NativeSamplerFlags: o.Flags, SourceKey: o.SourceKey}
						break
					}
				}
				break
			}
		}
		if fallback != nil {
			break
		}
	}
	b.manifest.Fields = append([]CliffFieldSource(nil), catalog.fields...)
	b.manifest.RuntimeGround = runtime
	b.manifest.RuntimeGroundObjects = runtimeObjects
	b.manifest.CatalogBytes = b.budget.limit - b.budget.remaining
	catalogHash := cliffCatalogIdentity(b.manifest)
	p.Scene.Cliffs = &render.CliffSource{Key: catalogHash, State: state, Ground: ground, ColdCatalogBytes: b.budget.limit - b.budget.remaining, Textures: append([]render.CliffTextureBinding(nil), b.bindings...), Profile: b.manifest.DrawProfile, RuntimeGround: runtime, RuntimeGroundObjects: runtimeObjects, GroundFallback: fallback}
	p.Cliffs = &PreparedCliffs{CatalogHash: catalogHash, Manifest: b.manifest, State: state, Ground: ground, CatalogBytes: b.budget.limit - b.budget.remaining, SurfaceIndexBytes: b.surfaceBytes, SurfaceNodeCapacity: b.surfaceNodes}
	i.prepareOptionalTopology(p, groundTable, b, selectionInput, selection, progress)
	return nil
}

func sameCliffCatalog(a, b *Prepared) bool {
	if a == nil || b == nil {
		return false
	}
	if a.Cliffs == nil || b.Cliffs == nil {
		return a.Cliffs == b.Cliffs
	}
	return a.Cliffs.CatalogHash == b.Cliffs.CatalogHash
}

// 规范流逐项写hash，不为目录hash再分配整份JSON；每个数组保原序/重复项。
type cliffHashWriter struct{ h hash.Hash }

func (w cliffHashWriter) fixed(v any)   { _ = binary.Write(w.h, binary.LittleEndian, v) }
func (w cliffHashWriter) text(v string) { w.fixed(uint64(len(v))); _, _ = io.WriteString(w.h, v) }
func (w cliffHashWriter) source(v ResourceSource) {
	w.text(v.Path)
	w.text(v.Source)
	w.text(v.SHA256)
	w.fixed(uint64(v.Bytes))
}
func (w cliffHashWriter) attempts(v []CliffTextureAttempt) {
	w.fixed(uint64(len(v)))
	for _, a := range v {
		w.text(a.Path)
		w.text(a.Stage)
		w.text(a.Error)
		w.source(a.Source)
	}
}
func cliffCatalogIdentity(m CliffManifest) render.AssetKey {
	w := cliffHashWriter{sha256.New()}
	w.text("v3/cliff-catalog/v1")
	for _, ids := range [][][4]byte{m.GroundIDs, m.CliffIDs} {
		w.fixed(uint64(len(ids)))
		for _, id := range ids {
			w.fixed(id)
		}
	}
	w.fixed(m.GeometryProfile)
	w.fixed(m.DrawProfile)
	w.fixed(m.GroundProfile)
	w.text(m.GroundRulesID)
	w.fixed(m.MaxHeightBits)
	w.fixed(m.InitialMinLayer)
	w.fixed(m.CatalogBytes)
	w.fixed(uint64(len(m.Fields)))
	for _, f := range m.Fields {
		w.fixed(f.PaletteIndex)
		w.text(f.ID)
		w.text(f.Field)
		w.text(f.State)
		w.text(f.Raw)
		w.text(f.Effective)
		w.fixed(f.Cell.Kind)
		w.text(f.Cell.Token)
		w.fixed(f.Cell.MalformedQuote)
		w.source(f.Resource)
	}
	w.fixed(uint64(len(m.Probes)))
	for _, p := range m.Probes {
		w.fixed(p.ProbeID)
		w.text(p.Path)
		w.text(p.Source)
		w.fixed(p.Present)
	}
	w.fixed(uint64(len(m.Special)))
	for _, s := range m.Special {
		w.fixed(s)
	}
	w.fixed(uint64(len(m.Models)))
	for _, v := range m.Models {
		w.fixed(v.ID)
		w.fixed(v.TypeIndex)
		w.text(v.Requested)
		w.text(v.Selected)
		w.fixed(v.Format)
		w.source(v.Resource)
		w.attempts(v.Attempts)
		w.fixed(v.Info)
	}
	w.fixed(uint64(len(m.Objects)))
	for _, v := range m.Objects {
		w.fixed(v.Object)
		w.fixed(v.Texture)
		w.fixed(v.SourceKey)
		w.text(v.Profile)
		w.text(v.Requested)
		w.text(v.Selected)
		w.fixed(v.Flags)
		w.source(v.Source)
		w.attempts(v.Attempts)
		w.fixed(uint64(len(v.Levels)))
		for _, l := range v.Levels {
			w.fixed(l.Level)
			w.text(l.Kind)
			w.text(l.Path)
			w.text(l.SourceSHA256)
			w.fixed(l.Width)
			w.fixed(l.Height)
		}
	}
	w.fixed(uint64(len(m.TextureRequests)))
	for _, v := range m.TextureRequests {
		w.text(v.Requested)
		w.fixed(v.Flags)
		w.fixed(v.Ground)
		w.fixed(v.Object)
		w.attempts(v.Attempts)
	}
	w.fixed(uint64(len(m.RuntimeGround)))
	for n, g := range m.RuntimeGround {
		w.fixed(g)
		w.fixed(m.RuntimeGroundObjects[n])
	}
	var out render.AssetKey
	if m.SpecialRuntime != nil {
		writeSpecialManifest(w, *m.SpecialRuntime)
	}
	copy(out[:], w.h.Sum(nil))
	return out
}

// 编译期不依赖归档SHA的字符串伪值；实际SourceSHA仍来自原成员字节。
func cliffSHA(raw string) ([32]byte, error) {
	var out [32]byte
	b, e := hex.DecodeString(raw)
	if e != nil || len(b) != 32 {
		return out, errors.New("资源SHA不是32字节")
	}
	copy(out[:], b)
	return out, nil
}

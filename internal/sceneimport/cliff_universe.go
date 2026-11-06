package sceneimport

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

type cliffUniverseModelKey struct {
	ID   [4]byte
	Path string
}
type cliffUniverseModel struct {
	Source   *mdx.TerrainSourceDefinition
	Textures []cliff.TextureBinding
	Fact     CliffModelSource
}

// 一次冷资源正文独立于运行头；热前缀只复用已解析模型/纹理及存在探针。
type PreparedCliffUniverse struct {
	Key          cliff.Key
	IDs          [][4]byte
	Rows         map[[4]byte]cliff.CliffTypeRow
	Failures     map[[4]byte]string
	Presence     map[string]bool
	Models       map[cliffUniverseModelKey]cliffUniverseModel
	GroundIDs    []cliff.FourCC
	Line         cliff.TextureObjectKey
	OwnedBytes   uint64
	CatalogBytes uint64
	InitialCount uint32
}

type universeModelSelection []cliff.ModelRequest

func (s universeModelSelection) ModelRequests() []cliff.ModelRequest { return s }
func (s universeModelSelection) SpecialModelIDs() []cliff.ModelID    { return nil }

func universePath(path string) string { return strings.ToLower(strings.ReplaceAll(path, "/", `\`)) }

func cliffRowTextBytes(row cliff.CliffTypeRow) uint64 {
	return uint64(len(row.ModelStem) + len(row.RampStem) + len(row.GroundTile.Raw) + len(row.UpperTile.Raw))
}

// 目录报价沿已冷备的实际路径，不以固定路径常量代替实际数据上界。
func (u *PreparedCliffUniverse) pathBytesUpper() uint64 {
	var n uint64
	for key := range u.Models {
		n = max(n, uint64(len(key.Path)))
	}
	for path := range u.Presence {
		n = max(n, uint64(len(path)))
	}
	for _, row := range u.Rows {
		n = max(n, uint64(len(row.ModelStem)), uint64(len(row.RampStem)))
	}
	return n
}

func cliffProbeOriginBytes(p *Prepared, request string) uint64 {
	n := uint64(len("client"))
	if p != nil {
		n = max(n, uint64(len(p.GameDir)+1+len(request)))
		for _, path := range p.GamePaths {
			n = max(n, uint64(len(path)))
		}
	}
	return n
}

func (u *PreparedCliffUniverse) capture(ids []cliff.FourCC, requests []cliff.ModelRequest, resources cliff.Resources, budget *cliffBudget, facts ...[]CliffModelSource) error {
	work, err := topologyMemoryBytes(topologyMemoryPart{uint64(len(resources.Models)), 96}, topologyMemoryPart{uint64(len(requests)), uint64(unsafe.Sizeof(cliffUniverseModelKey{})) + uint64(unsafe.Sizeof(cliffUniverseModel{})) + 512})
	if err != nil {
		return err
	}
	if err = budget.reserve("cliff-universe-capture-workspace", "", work); err != nil {
		return err
	}
	defer budget.refund(work)
	models := make(map[cliff.ModelID]*mdx.TerrainSourceDefinition, len(resources.Models))
	for _, m := range resources.Models {
		models[m.ID] = m.Source
	}
	var retained uint64
	for _, request := range requests {
		var id [4]byte
		if int(request.CliffTypeIndex) < len(ids) {
			id = [4]byte(ids[request.CliffTypeIndex])
		}
		source := models[request.ID]
		if source == nil {
			return errors.New("Cliff universe缺少实际模型正文")
		}
		key := cliffUniverseModelKey{id, universePath(request.RequestedPath)}
		if old, ok := u.Models[key]; ok {
			if old.Source.Info().Key != source.Info().Key {
				return errors.New("同源Cliff模型路径正文冲突")
			}
			continue
		}
		var textures uint64
		for _, binding := range resources.Textures {
			if binding.Model == request.ID {
				textures++
			}
		}
		n, e := topologyMemoryBytes(topologyMemoryPart{2, uint64(unsafe.Sizeof(key)) + uint64(unsafe.Sizeof(cliffUniverseModel{})) + 64}, topologyMemoryPart{uint64(len(key.Path)), 1}, topologyMemoryPart{textures, uint64(unsafe.Sizeof(cliff.TextureBinding{}))})
		if e != nil {
			return e
		}
		retained, e = cliffAdd(retained, n)
		if e != nil {
			return e
		}
	}
	if err = budget.reserve("cliff-universe-model-directory", "", retained); err != nil {
		return err
	}
	staged := make(map[cliffUniverseModelKey]cliffUniverseModel, len(requests))
	for _, request := range requests {
		var id [4]byte
		if int(request.CliffTypeIndex) < len(ids) {
			id = [4]byte(ids[request.CliffTypeIndex])
		}
		source := models[request.ID]
		if source == nil {
			return errors.New("Cliff universe缺少实际模型正文")
		}
		key := cliffUniverseModelKey{id, universePath(request.RequestedPath)}
		if _, exists := u.Models[key]; exists {
			continue
		}
		v := cliffUniverseModel{Source: source}
		for _, list := range facts {
			for _, fact := range list {
				if fact.ID == request.ID && fact.Requested == request.RequestedPath && fact.Info.Key == source.Info().Key {
					v.Fact = fact
					break
				}
			}
		}
		for _, b := range resources.Textures {
			if b.Model == request.ID {
				b.Model = 0
				v.Textures = append(v.Textures, b)
			}
		}
		if old, ok := u.Models[key]; ok && old.Source.Info().Key != source.Info().Key {
			return errors.New("同源Cliff模型路径正文冲突")
		}
		staged[key] = v
	}
	for key, v := range staged {
		u.Models[key] = v
	}
	u.OwnedBytes += retained
	return nil
}

func (u *PreparedCliffUniverse) selection(in cliff.TopologyCatalogInput) (*cliff.TopologyCatalogSelection, error) {
	plan, err := cliff.PlanTopologyCatalog(in)
	if err != nil {
		return nil, err
	}
	rows := make([]cliff.CliffTypeRow, 0, len(plan.RequiredCliffTypes()))
	for _, need := range plan.RequiredCliffTypes() {
		r, ok := u.Rows[[4]byte(need.ID)]
		if !ok {
			return nil, fmt.Errorf("%w：Cliff行%s未准备", editdoc.ErrUnsupported, need.ID)
		}
		r.PaletteIndex = need.PaletteIndex
		rows = append(rows, r)
	}
	step, err := cliff.BeginTopologyCatalog(plan, rows)
	for err == nil && step.Selection == nil {
		if step.Cursor == nil || len(step.Probes) != 1 {
			return nil, errors.New("Cliff候选没有唯一有限探针")
		}
		probe := step.Probes[0]
		present, ok := u.Presence[universePath(probe.Path)]
		if !ok {
			return nil, fmt.Errorf("%w：Cliff潜在探针%s未冷准备", editdoc.ErrUnsupported, probe.Path)
		}
		step, err = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: probe.ID, Path: probe.Path, Present: present})
	}
	return step.Selection, err
}

func (u *PreparedCliffUniverse) resources(ids []cliff.FourCC, selection *cliff.TopologyCatalogSelection) (cliff.Resources, error) {
	out := cliff.Resources{NormalLineTexture: u.Line}
	for _, request := range selection.ModelRequests() {
		var id [4]byte
		if int(request.CliffTypeIndex) < len(ids) {
			id = [4]byte(ids[request.CliffTypeIndex])
		}
		v, ok := u.Models[cliffUniverseModelKey{id, universePath(request.RequestedPath)}]
		if !ok {
			return out, fmt.Errorf("%w：Cliff模型%s尚未冷准备", editdoc.ErrUnsupported, request.RequestedPath)
		}
		out.Models = append(out.Models, cliff.ModelResource{ID: request.ID, Source: v.Source})
		for _, b := range v.Textures {
			b.Model = request.ID
			out.Textures = append(out.Textures, b)
		}
	}
	return out, nil
}

// 只在Open调用；每个潜在行的失败留在该行，不发布半行、不废原干陆能力。
func (i *importer) prepareCliffUniverse(p *Prepared, b *cliffBuilder, input cliff.TopologyCatalogInput, selected *cliff.TopologyCatalogSelection, resources cliff.Resources, groundIDs []cliff.FourCC) (*PreparedCliffUniverse, error) {
	table, err := i.topologyCliffTable(b, "water-cliff-master")
	if err != nil {
		return nil, err
	}
	var textBytes uint64
	for _, row := range table.table.Rows {
		for _, value := range row {
			var e error
			textBytes, e = cliffAdd(textBytes, 2*uint64(len(value)))
			if e != nil {
				return nil, e
			}
		}
	}
	for _, probe := range b.manifest.Probes {
		var e error
		textBytes, e = cliffAdd(textBytes, 2*uint64(len(probe.Path)+len(probe.Source)))
		if e != nil {
			return nil, e
		}
	}
	directory, err := topologyMemoryBytes(topologyMemoryPart{1, uint64(unsafe.Sizeof(PreparedCliffUniverse{})) + 512}, topologyMemoryPart{uint64(len(table.table.Rows)), 2 * (uint64(unsafe.Sizeof(cliff.CliffTypeRow{})) + 512)}, topologyMemoryPart{uint64(len(groundIDs)), 4}, topologyMemoryPart{uint64(len(b.manifest.Probes)), 2 * (uint64(unsafe.Sizeof(CliffPresenceSource{})) + 64)}, topologyMemoryPart{1, textBytes})
	if err != nil {
		return nil, err
	}
	if err = b.budget.reserve("cliff-universe-base-directory", "", directory); err != nil {
		return nil, err
	}
	u := &PreparedCliffUniverse{Rows: map[[4]byte]cliff.CliffTypeRow{}, Failures: map[[4]byte]string{}, Presence: map[string]bool{}, Models: map[cliffUniverseModelKey]cliffUniverseModel{}, GroundIDs: append([]cliff.FourCC(nil), groundIDs...), Line: resources.NormalLineTexture, InitialCount: uint32(len(input.Initial.CliffIDs)), OwnedBytes: directory}
	if err = u.capture(input.Initial.CliffIDs, selected.ModelRequests(), resources, b.budget); err != nil {
		return nil, err
	}
	for _, probe := range b.manifest.Probes {
		u.Presence[universePath(probe.Path)] = probe.Present
	}
	basePlan, err := cliff.PlanTopologyCatalog(input)
	if err != nil {
		return nil, err
	}
	baseRows, err := table.rows(basePlan.RequiredCliffTypes())
	if err != nil {
		return nil, err
	}
	for _, row := range baseRows {
		u.Rows[[4]byte(row.ID)] = row
	}
	seen := map[[4]byte]bool{}
	// SLK Columns与ByID均以首物理列1为ID，0槽是解析器保留项。
	if len(table.table.Columns) < 2 || table.table.Columns[1] == "" {
		return nil, errors.New("CliffTypes缺首物理ID列")
	}
	idColumn := strings.ToLower(table.table.Columns[1])
	for _, row := range table.table.Rows {
		name := row[idColumn]
		if len(name) != 4 {
			continue
		}
		var id [4]byte
		copy(id[:], name)
		if seen[id] {
			continue
		}
		seen[id] = true
		u.IDs = append(u.IDs, id)
		found := false
		for _, old := range input.Initial.CliffIDs {
			if [4]byte(old) == id {
				found = true
				break
			}
		}
		// 原byte投影落旧槽或哨兵时，新增头行不会产生该行的新模型消费者。
		if found || len(input.Initial.CliffIDs) >= 15 {
			continue
		}
		if err = i.warmCliffUniverseRow(p, b, input, id, u); err != nil {
			reason := err.Error()
			if len(reason) > 1024 {
				reason = reason[:1024] + "（后续省略）"
			}
			if e := b.budget.reserve("cliff-universe-failure-reason", "", uint64(len(reason))); e != nil {
				reason = "该行资源不可用，诊断信用已耗尽"
			} else {
				u.OwnedBytes += uint64(len(reason))
			}
			u.Failures[id] = reason
		}
	}
	w := cliffHashWriter{sha256.New()}
	w.text("R14/cliff-resource-universe/1")
	w.source(table.resource)
	w.fixed(input.Initial.Layout.Info().Key)
	w.fixed(input.Height.Info().Key)
	w.fixed(input.Initial.Profile)
	for _, id := range u.IDs {
		w.fixed(id)
		w.text(u.Failures[id])
	}
	keys := make([]cliffUniverseModelKey, 0, len(u.Models))
	for key := range u.Models {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(a, b int) bool {
		if keys[a].ID != keys[b].ID {
			return string(keys[a].ID[:]) < string(keys[b].ID[:])
		}
		return keys[a].Path < keys[b].Path
	})
	for _, key := range keys {
		v := u.Models[key]
		w.fixed(key.ID)
		w.text(key.Path)
		w.fixed(v.Source.Info().Key)
		for _, binding := range v.Textures {
			w.fixed(binding)
		}
	}
	copy(u.Key[:], w.h.Sum(nil))
	return u, nil
}

func (i *importer) warmCliffUniverseRow(p *Prepared, b *cliffBuilder, input cliff.TopologyCatalogInput, id [4]byte, u *PreparedCliffUniverse) error {
	forkBytes, err := topologyForkBytes(i, p, b)
	if err != nil {
		return err
	}
	fi, fp, fb, err := forkTopology(i, p, b)
	if err != nil {
		return err
	}
	work, err := topologyMemoryBytes(topologyMemoryPart{uint64(len(input.Initial.CliffIDs) + 1), 2048}, topologyMemoryPart{97 * uint64(min(15, len(input.Initial.CliffIDs)+1)), 1024})
	if err != nil {
		return err
	}
	if err = fb.budget.reserve("cliff-universe-row-selection-workspace", "", work); err != nil {
		return err
	}
	ids := append(append([]cliff.FourCC(nil), input.Initial.CliffIDs...), cliff.FourCC(id))
	fp.Terrain.CliffIDs = make([][4]byte, len(ids))
	for n, q := range ids {
		fp.Terrain.CliffIDs[n] = [4]byte(q)
	}
	input.Initial.CliffIDs = ids
	plan, err := cliff.PlanTopologyCatalog(input)
	if err != nil {
		return err
	}
	table, err := fi.topologyCliffTable(fb, "water-cliff-row")
	if err != nil {
		return err
	}
	rows, err := table.rows(plan.RequiredCliffTypes())
	if err != nil {
		return err
	}
	step, err := cliff.BeginTopologyCatalog(plan, rows)
	probes := map[string]bool{}
	for err == nil && step.Selection == nil {
		if step.Cursor == nil || len(step.Probes) != 1 {
			return errors.New("潜在Cliff行探针无效")
		}
		probe := step.Probes[0]
		key := universePath(probe.Path)
		present, known := u.Presence[key]
		if !known {
			probeBytes, quoteErr := topologyMemoryBytes(topologyMemoryPart{1, 2 * (uint64(len(key)+len(probe.Path)) + cliffProbeOriginBytes(fp, probe.Path) + 128)})
			if quoteErr != nil {
				return quoteErr
			}
			if e := fb.budget.reserve("cliff-universe-probe", "", probeBytes); e != nil {
				return e
			}
			var origin string
			var e error
			present, origin, e = fi.cliffPresence(probe.Path)
			if e != nil {
				return e
			}
			probes[key] = present
			fb.manifest.Probes = append(fb.manifest.Probes, CliffPresenceSource{probe.ID, probe.Path, origin, present})
		}
		step, err = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: probe.ID, Path: probe.Path, Present: present})
	}
	if err != nil {
		return err
	}
	var requests universeModelSelection
	for _, request := range step.Selection.ModelRequests() {
		if request.CliffTypeIndex == uint32(len(ids)-1) {
			requests = append(requests, request)
		}
	}
	loaded, err := fb.models(requests, table)
	if err != nil {
		return err
	}
	var rowText, probeText uint64
	for _, row := range rows {
		var e error
		rowText, e = cliffAdd(rowText, 2*cliffRowTextBytes(row))
		if e != nil {
			return e
		}
	}
	for path := range probes {
		var e error
		probeText, e = cliffAdd(probeText, 2*uint64(len(path)))
		if e != nil {
			return e
		}
	}
	rowBytes, e := topologyMemoryBytes(topologyMemoryPart{uint64(len(rows)), 2 * (uint64(unsafe.Sizeof(cliff.CliffTypeRow{})) + 64)}, topologyMemoryPart{uint64(len(probes)), 2 * (32 + 64)}, topologyMemoryPart{1, rowText}, topologyMemoryPart{1, probeText})
	if e != nil {
		return e
	}
	if err = fb.budget.reserve("cliff-universe-row-directory", "", rowBytes); err != nil {
		return err
	}
	if err = u.capture(ids, requests, loaded, fb.budget); err != nil {
		return err
	}
	u.OwnedBytes += rowBytes
	for _, row := range rows {
		if [4]byte(row.ID) == id {
			u.Rows[id] = row
		}
	}
	for path, present := range probes {
		u.Presence[path] = present
	}
	fb.budget.refund(forkBytes + work)
	oldModels := b.manifest.Models
	*b = *fb
	b.importer, b.prepared = i, p
	b.manifest.Models = oldModels
	if p.Special != nil {
		b.manifest.SpecialRuntime = &p.Special.Manifest
	}
	i.textures, i.sources = fi.textures, fi.sources
	return nil
}

func (p *Prepared) CliffPrefix(before *cliff.TopologyCatalog, ids [][4]byte, target [4]byte) (*cliff.CliffPrefixTransition, error) {
	if p == nil || p.Cliffs == nil || p.Cliffs.Topology == nil || p.Cliffs.Topology.Universe == nil || before == nil {
		return nil, fmt.Errorf("%w：完整Cliff资源universe未准备", editdoc.ErrUnsupported)
	}
	u := p.Cliffs.Topology.Universe
	for _, id := range ids {
		if id == target {
			return nil, nil
		}
	}
	known := false
	for _, id := range u.IDs {
		if id == target {
			known = true
			break
		}
	}
	if !known {
		return nil, fmt.Errorf("%w：CliffTypes确无%s行", editdoc.ErrUnsupported, target)
	}
	if why := u.Failures[target]; why != "" {
		return nil, fmt.Errorf("%w：CliffTypes[%s]未准备：%s", editdoc.ErrUnsupported, target, why)
	}
	quote, err := p.QuoteCliffPrefix(before, ids, target)
	if err != nil {
		return nil, err
	}
	if quote.CandidateBytes > cliff.CatalogBudgetBytes || quote.OldCatalogBytes > cliff.InstanceBudgetBytes || quote.AdditionalPeakBytes > cliff.InstanceBudgetBytes-quote.OldCatalogBytes {
		return nil, editdoc.ErrHistoryBudget
	}
	beforeIDs := make([]cliff.FourCC, len(ids))
	for n, id := range ids {
		beforeIDs[n] = cliff.FourCC(id)
	}
	afterIDs := append(append([]cliff.FourCC(nil), beforeIDs...), cliff.FourCC(target))
	input, err := before.PrefixInput(afterIDs)
	if err != nil {
		return nil, err
	}
	input.UniverseKey = u.Key
	selection, err := u.selection(input)
	if err != nil {
		return nil, err
	}
	resources, err := u.resources(afterIDs, selection)
	if err != nil {
		return nil, err
	}
	owned := quote.CandidateBytes
	after, err := cliff.CompileTopologyCatalog(selection, cliff.TopologyCatalogResources{UniverseKey: u.Key, Resources: resources, GroundIDs: u.GroundIDs, SourceKey: input.SourceKey, OwnedBytes: owned})
	if err != nil {
		return nil, err
	}
	return cliff.CompileCliffPrefix(cliff.CliffPrefixInput{UniverseKey: u.Key, Before: before, After: after, BeforeIDs: beforeIDs, AfterIDs: afterIDs, MaxOwnedBytes: cliff.CatalogBudgetBytes, MaxExportBytes: cliff.CatalogBudgetBytes})
}

// 只对实际缓存行/纹理计数；共享GEOS/纹理正文不复制、不按旧catalog总量冒新目录。
type CliffPrefixQuote struct {
	OldCatalogBytes, CandidateBytes, WorkspaceBytes, AdditionalPeakBytes uint64
	ModelCountUpper, TextureBindingCountUpper, GroupCountUpper           uint64
}

func (p *Prepared) QuoteCliffPrefix(before *cliff.TopologyCatalog, ids [][4]byte, target [4]byte) (CliffPrefixQuote, error) {
	var out CliffPrefixQuote
	for _, id := range ids {
		if id == target {
			return out, nil
		}
	}
	if p == nil || p.Cliffs == nil || p.Cliffs.Topology == nil || p.Cliffs.Topology.Universe == nil || before == nil {
		return out, editdoc.ErrUnsupported
	}
	u := p.Cliffs.Topology.Universe
	if before.Info().UniverseKey != u.Key {
		return out, editdoc.ErrRevisionConflict
	}
	known := false
	for _, id := range u.IDs {
		if id == target {
			known = true
			break
		}
	}
	if !known {
		return out, editdoc.ErrUnsupported
	}
	if u.Failures[target] != "" {
		return out, editdoc.ErrUnsupported
	}
	if why := p.cliffTileReason(target); why != "" {
		return out, fmt.Errorf("%w：CliffTypes[%s]不可选：%s", editdoc.ErrUnsupported, target, why)
	}
	if uint64(len(ids)) >= uint64(^uint32(0)) {
		return out, editdoc.ErrHistoryBudget
	}
	out.OldCatalogBytes = before.MetadataBytes()
	for slot := 0; slot < min(15, len(ids)+1); slot++ {
		id := target
		if slot < len(ids) {
			id = ids[slot]
		}
		for key, model := range u.Models {
			if key.ID == id {
				out.ModelCountUpper++
				out.TextureBindingCountUpper += uint64(len(model.Textures))
			}
		}
	}
	// 特殊模型不属于Cliff行，但同目录前缀仍保它们及其纹理。
	for key, model := range u.Models {
		if key.ID == ([4]byte{}) {
			out.ModelCountUpper++
			out.TextureBindingCountUpper += uint64(len(model.Textures))
		}
	}
	// 每个物理type完整81普通组与16条坡组；不是对地图点数的资格限制。
	out.GroupCountUpper = uint64(min(15, len(ids)+1)) * 97
	maxPath := u.pathBytesUpper()
	var err error
	out.CandidateBytes, err = topologyMemoryBytes(
		topologyMemoryPart{1, 4096}, topologyMemoryPart{uint64(len(ids)+1) + uint64(len(u.GroundIDs)), 8},
		topologyMemoryPart{uint64(min(15, len(ids)+1)), 2 * (uint64(unsafe.Sizeof(cliff.CliffTypeRow{})) + maxPath*3 + 96)},
		topologyMemoryPart{out.GroupCountUpper, 2 * (64 + maxPath)},
		topologyMemoryPart{out.ModelCountUpper, 2 * (uint64(unsafe.Sizeof(cliff.ModelResource{})) + maxPath + 160)},
		topologyMemoryPart{out.ModelCountUpper, uint64(unsafe.Sizeof(cliff.ModelRequest{})) + maxPath},
		topologyMemoryPart{out.ModelCountUpper, uint64(unsafe.Sizeof(cliff.ModelID(0)))},
		topologyMemoryPart{out.TextureBindingCountUpper, 2 * (uint64(unsafe.Sizeof(cliff.TextureBinding{})) + 64)})
	if err != nil {
		return out, err
	}
	out.WorkspaceBytes, err = topologyMemoryBytes(
		topologyMemoryPart{uint64(len(ids) + 1), 16}, topologyMemoryPart{out.GroupCountUpper, 512},
		topologyMemoryPart{out.ModelCountUpper, 2 * (uint64(unsafe.Sizeof(cliff.ModelRequest{})) + maxPath + 128)},
		topologyMemoryPart{out.ModelCountUpper, uint64(unsafe.Sizeof(cliff.ModelID(0)))},
		topologyMemoryPart{out.TextureBindingCountUpper, 2 * uint64(unsafe.Sizeof(cliff.TextureBinding{}))})
	if err != nil {
		return out, err
	}
	out.AdditionalPeakBytes, err = cliffAdd(out.CandidateBytes, out.WorkspaceBytes)
	return out, err
}

func cliffUniverseRenderKey(u *PreparedCliffUniverse) render.AssetKey {
	if u == nil {
		return render.AssetKey{}
	}
	return render.AssetKey(u.Key)
}

// 2x2仅是有限目录枚举输入，绝不作为真实地图Native、Surface或保存正文。
func specialResourceEnumeration(id [4]byte, height *special.HeightDefinition, profile cliff.Profile) (cliff.TopologyCatalogInput, error) {
	layout, err := cliff.CompileLayout(cliff.GridInput{Width: 2, Height: 2})
	if err != nil {
		return cliff.TopologyCatalogInput{}, err
	}
	points := [][7]byte{{0, 32, 0, 0, 15, 0, 2}, {0, 32, 0, 0, 15, 0, 2}, {0, 32, 0, 0, 15, 0, 2}, {0, 32, 0, 0, 15, 0, 2}}
	source := sha256.Sum256([]byte("R15/resource-enumeration-only/" + string(id[:])))
	in := cliff.SelectionInput{Layout: layout, Snapshot: cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: "R15/resource-enumeration-only", SourceSHA: source, Revision: 1}, View: water.GroundView{Width: 2, Height: 2, Points: points, Deformation: water.GroundDeformationInactive}, Ground: height.Ground()}, CliffIDs: []cliff.FourCC{cliff.FourCC(id)}, Profile: profile, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
	plan, err := cliff.PlanSelection(in)
	if err != nil {
		return cliff.TopologyCatalogInput{}, err
	}
	step, err := cliff.BeginSelection(plan, nil)
	if err != nil || step.Selection == nil {
		return cliff.TopologyCatalogInput{}, errors.Join(err, errors.New("无special纯目录初选未结束"))
	}
	return cliff.TopologyCatalogInput{Initial: in, InitialSelection: step.Selection, Height: height, SourceKey: cliff.Key(source)}, nil
}

func (i *importer) prewarmSpecialOrdinaryPool(p *Prepared, b *cliffBuilder, height *special.HeightDefinition) error {
	u := p.SpecialUniverse.pool
	body, src, held, err := i.specialRead(`TerrainArt\CliffTypes.slk`, b.budget)
	if err != nil {
		return err
	}
	parse, err := cliffMul(uint64(len(body)), 16)
	if err != nil {
		b.budget.refund(held)
		return err
	}
	if err = b.budget.reserve("special-fixed-cliff-table", "TerrainArt/CliffTypes.slk", parse); err != nil {
		b.budget.refund(held)
		return err
	}
	table, err := slk.Parse(body)
	b.budget.refund(held)
	if err != nil {
		return err
	}
	i.specialCliffTable = &cliffCatalog{table: table, resource: src}
	if len(table.Columns) < 2 {
		return errors.New("固定Cliff表缺首ID列")
	}
	dir, err := topologyMemoryBytes(topologyMemoryPart{uint64(len(table.Rows)), 2048}, topologyMemoryPart{1, 4096})
	if err != nil {
		return err
	}
	if err = b.budget.reserve("special-fixed-cliff-row-directory", "", dir); err != nil {
		return err
	}
	u.OwnedBytes += dir
	seen := map[[4]byte]bool{}
	column := strings.ToLower(table.Columns[1])
	for _, row := range table.Rows {
		text := row[column]
		if len(text) != 4 {
			continue
		}
		var id [4]byte
		copy(id[:], text)
		if seen[id] {
			continue
		}
		seen[id] = true
		u.IDs = append(u.IDs, id)
		if i.ctx != nil && i.ctx.Err() != nil {
			return i.ctx.Err()
		}
		if err = i.prewarmSpecialOrdinaryRow(p, b, id); err != nil {
			u.Failures[id] = specialShortReason(err)
		}
	}
	// 完整材质的实际RGBA也先准备；坏unused只记候选，旧实际地表已在前面严格加载。
	ground, err := i.rampTerrainTable(b)
	if err != nil {
		return err
	}
	if len(ground.Columns) > 1 {
		col := strings.ToLower(ground.Columns[1])
		seenGround := map[[4]byte]bool{}
		for _, row := range ground.Rows {
			name := row[col]
			if len(name) != 4 {
				continue
			}
			var id [4]byte
			copy(id[:], name)
			if seenGround[id] {
				continue
			}
			seenGround[id] = true
			u.GroundIDs = append(u.GroundIDs, cliff.FourCC(id))
			fi, fp, fb, e := forkTopology(i, p, b)
			if e != nil {
				continue
			}
			fork, e := topologyForkBytes(i, p, b)
			if e != nil {
				return e
			}
			_, _, e = fb.rampPreviewGround(id, row["dir"], row["file"])
			if e == nil {
				fb.budget.refund(fork)
				oldModels := b.manifest.Models
				*b = *fb
				b.importer, b.prepared = i, p
				b.manifest.Models = oldModels
				i.textures, i.sources = fi.textures, fi.sources
				_ = fp
			}
		}
	}
	u.GroundIDs = append(u.GroundIDs, unusedUnknownGround(p.Terrain, u.GroundIDs)...)
	for _, stock := range []struct {
		index  uint32
		ground bool
	}{{0, true}, {2, false}} {
		if _, err = b.stock(stock.index, stock.ground); err != nil {
			return err
		}
	}
	return nil
}

func (i *importer) prewarmSpecialOrdinaryRow(p *Prepared, b *cliffBuilder, id [4]byte) error {
	u := p.SpecialUniverse.pool
	input, err := specialResourceEnumeration(id, p.SpecialUniverse.height, b.manifest.GeometryProfile)
	if err != nil {
		return err
	}
	plan, err := cliff.PlanTopologyCatalog(input)
	if err != nil {
		return err
	}
	catalog := &cliffCatalog{}
	if i.specialCliffTable != nil {
		catalog.table, catalog.resource = i.specialCliffTable.table, i.specialCliffTable.resource
	}
	rows, err := catalog.rows(plan.RequiredCliffTypes())
	if err != nil {
		return err
	}
	for _, row := range rows {
		u.Rows[id] = row
	}
	pathUpper := uint64(64)
	for _, row := range rows {
		pathUpper = max(pathUpper, uint64(len(row.ModelStem)+len(row.RampStem))+64)
	}
	workspace, err := topologyMemoryBytes(topologyMemoryPart{97 * 4, 2 * (uint64(unsafe.Sizeof(cliff.ModelRequest{})) + pathUpper + 128)}, topologyMemoryPart{97, 512})
	if err != nil {
		return err
	}
	if err = b.budget.reserve("special-resource-only-selection", "", workspace); err != nil {
		return err
	}
	// 每个成功模型都可能接纳新分叉账本，目录工作区也须释放到最后的接纳体。
	defer func() { b.budget.refund(workspace) }()
	step, err := cliff.BeginTopologyCatalog(plan, rows)
	for err == nil && step.Selection == nil {
		if step.Cursor == nil || len(step.Probes) != 1 {
			return errors.New("纯目录潜在模型没有唯一探针")
		}
		probe := step.Probes[0]
		key := universePath(probe.Path)
		present, known := u.Presence[key]
		if !known {
			var origin string
			present, origin, err = i.cliffPresence(probe.Path)
			_ = origin
			if err != nil {
				return err
			}
			if err = b.budget.reserve("special-fixed-presence-directory", probe.Path, uint64(128+2*len(key))); err != nil {
				return err
			}
			u.Presence[key] = present
		}
		step, err = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: probe.ID, Path: probe.Path, Present: present})
	}
	if err != nil {
		return err
	}
	var failures []error
	for _, request := range step.Selection.ModelRequests() {
		if err = i.prewarmFixedModel(p, b, id, request, catalog); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

// 冷单模型只持本次增量；父目录只读，仍沿完整分叉的保守工作区前置准入。
func forkFixedModel(i *importer, p *Prepared, b *cliffBuilder) (*importer, *Prepared, *cliffBuilder, uint64, error) {
	fi, fp, fb := *i, *p, *b
	budget := *b.budget
	fb.budget = &budget
	owned, err := topologyForkBytes(i, p, b)
	if err != nil {
		return nil, nil, nil, 0, err
	}
	if err = fb.budget.reserve("topology-private-fork", "", owned); err != nil {
		return nil, nil, nil, 0, err
	}
	fb.budget.step("topology-private-fork")
	fi.textures = make(map[render.AssetKey]render.TextureAsset)
	fi.sources = make(map[string]ResourceSource)
	fb.importer, fb.prepared = &fi, &fp
	fb.prewarmBase, fb.budget.sourceBase = b, i.sources
	fb.scratchAdded = 0
	fb.objects = make(map[cliff.TextureObjectKey]cliffLoadedTexture)
	fb.textureCache = make(map[cliff.TextureObjectKey]cliffLoadedTexture)
	fb.images = make(map[render.AssetKey]bool)
	fb.definitions = make(map[string]*mdx.TerrainSourceDefinition)
	fb.bindings = nil
	fb.manifest.Models, fb.manifest.Objects, fb.manifest.TextureRequests = nil, nil, nil
	return &fi, &fp, &fb, owned, nil
}

// 单模型分叉失败不污染已备池，也不让其它成功的实际required资源被一并丢掉。
func (i *importer) prewarmFixedModel(p *Prepared, b *cliffBuilder, id [4]byte, request cliff.ModelRequest, catalog *cliffCatalog) error {
	u := p.SpecialUniverse.pool
	key := cliffUniverseModelKey{id, universePath(request.RequestedPath)}
	if _, ok := u.Models[key]; ok {
		return nil
	}
	fi, fp, fb, fork, err := forkFixedModel(i, p, b)
	if err != nil {
		return err
	}
	fp.Terrain.CliffIDs = [][4]byte{id}
	request.CliffTypeIndex = 0
	resources, err := fb.models(universeModelSelection{request}, catalog)
	if err != nil {
		return err
	}
	if err = u.capture([]cliff.FourCC{cliff.FourCC(id)}, []cliff.ModelRequest{request}, resources, fb.budget, fb.manifest.Models); err != nil {
		return err
	}
	// capture成功之后不再有可失败步骤；只合并本次增量，既存Models仍属原逻辑目录。
	for k, v := range fi.textures {
		i.textures[k] = v
	}
	if i.sources == nil {
		i.sources = fi.sources
	} else {
		for k, v := range fi.sources {
			i.sources[k] = v
		}
	}
	for k, v := range fb.objects {
		b.objects[k] = v
	}
	for k, v := range fb.textureCache {
		b.textureCache[k] = v
	}
	for k, v := range fb.images {
		b.images[k] = v
	}
	for k, v := range fb.definitions {
		b.definitions[k] = v
	}
	b.bindings = append(b.bindings, fb.bindings...)
	b.manifest.Objects = append(b.manifest.Objects, fb.manifest.Objects...)
	b.manifest.TextureRequests = append(b.manifest.TextureRequests, fb.manifest.TextureRequests...)
	oldScratch := uint64(cap(b.readScratch))
	b.readScratch = fb.readScratch
	fb.prewarmBase, fb.budget.sourceBase = nil, nil
	if fb.scratchAdded != 0 {
		fb.budget.refund(oldScratch)
	}
	b.scratchAdded, fb.scratchAdded = 0, 0
	fb.budget.refund(fork)
	b.budget = fb.budget
	return nil
}

func (i *importer) prewarmSpecialModel(p *Prepared, b *cliffBuilder, rule special.ModelRule, required bool) error {
	requestPath, err := special.ColdModelPath(rule)
	if err != nil {
		return err
	}
	ids := append([][4]byte(nil), p.Terrain.CliffIDs...)
	if !required {
		for _, id := range p.SpecialUniverse.pool.IDs {
			exists := false
			for _, old := range ids {
				exists = exists || old == id
			}
			if !exists {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return fmt.Errorf("%w：特殊模型没有真实CliffID域", editdoc.ErrUnsupported)
	}
	catalog := &cliffCatalog{}
	if i.specialCliffTable != nil {
		catalog.table, catalog.resource = i.specialCliffTable.table, i.specialCliffTable.resource
	}
	for _, id := range ids {
		err = i.prewarmFixedModel(p, b, id, cliff.ModelRequest{ID: 1, RequestedPath: requestPath}, catalog)
		if err != nil {
			actual := false
			for _, old := range p.Terrain.CliffIDs {
				actual = actual || id == old
			}
			if actual {
				return err
			}
		}
	}
	return nil
}

func (p *Prepared) CliffChoicesFor(ids [][4]byte, offset, limit int) (uint32, []CliffChoice, error) {
	if p == nil || p.Cliffs == nil || offset < 0 || limit < 1 || limit > 256 {
		return 0, nil, editdoc.ErrUnsupported
	}
	var u *PreparedCliffUniverse
	if p.Cliffs.Topology != nil {
		u = p.Cliffs.Topology.Universe
	}
	masterCount := 0
	if u != nil {
		masterCount = len(u.IDs)
	}
	if uint64(len(ids))*68+uint64(masterCount)*256 > 32<<20 {
		return 0, nil, fmt.Errorf("%w：Cliff完整查询工作区超过32MiB", editdoc.ErrHistoryBudget)
	}
	first := make(map[[4]byte]uint32, len(ids))
	for n, id := range ids {
		if _, ok := first[id]; !ok {
			first[id] = uint32(n)
		}
	}
	total := len(ids)
	if u != nil {
		for _, id := range u.IDs {
			if _, ok := first[id]; !ok {
				total++
			}
		}
	}
	if offset > total || uint64(total) > uint64(^uint32(0)) {
		return 0, nil, editdoc.ErrUnsupported
	}
	out := make([]CliffChoice, 0, min(limit, total-offset))
	ordinal := 0
	add := func(id [4]byte, index uint32, master bool) {
		defer func() { ordinal++ }()
		if ordinal < offset || ordinal >= offset+limit {
			return
		}
		v := CliffChoice{PaletteIndex: index, ID: id, FirstPaletteIndex: index, Selectable: p.TopologyReady(), FromMaster: master, StoredType: uint8(index) & 15}
		if f, ok := first[id]; ok {
			v.FirstPaletteIndex = f
			v.StoredType = uint8(f) & 15
			if _, aliased := p.cliffAlias[id]; aliased && v.Selectable {
				v.Selectable, v.Reason = false, "表头ID不在CliffTypes，仅按首个真实崖型显示"
			}
		} else {
			appendAt := uint32(len(ids))
			v.ExpectedAppendIndex = &appendAt
			if u == nil {
				v.Selectable = false
				v.Reason = "真实Cliff追加资源未准备"
			} else if why := u.Failures[id]; why != "" {
				v.Selectable = false
				v.Reason = why
			} else if why := p.cliffTileReason(id); why != "" {
				v.Selectable = false
				v.Reason = why
			}
		}
		if !v.Selectable && v.Reason == "" {
			v.Reason = "完整冷作者资源未安装"
		}
		if v.StoredType != 15 && int(v.StoredType) < len(ids) {
			q := ids[v.StoredType]
			v.ConsumedCliffID = &q
		} else if v.StoredType != 15 && int(v.StoredType) == len(ids) {
			q := id
			v.ConsumedCliffID = &q
		}
		out = append(out, v)
	}
	for n, id := range ids {
		add(id, uint32(n), false)
	}
	if u != nil {
		for _, id := range u.IDs {
			if _, ok := first[id]; !ok {
				add(id, uint32(len(ids)), true)
			}
		}
	}
	return uint32(total), out, nil
}

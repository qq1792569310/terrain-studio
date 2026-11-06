package render

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// Universe只读共享；表和绑定切片由同步Open复制。完整像素仍由Textures登记。
type TerrainMaterialState struct {
	Universe   *editdoc.MaterialUniverse
	PaletteKey cliff.Key
	GroundIDs  [][4]byte
	Bindings   []TopologyGroundBinding
	// Unbound：原表头无点引用、不在材质universe的地面ID（沿stock0占位，不作材质来源）。
	Unbound [][4]byte
}

type terrainMaterialData struct {
	state           TerrainMaterialState
	bindings        map[[4]byte]TopologyGroundBinding
	resident, cache []bool
	summary         cliff.ScheduleSummary
}

func ownTerrainMaterialState(s *TerrainMaterialState) *TerrainMaterialState {
	if s == nil {
		return nil
	}
	out := *s
	out.GroundIDs = append([][4]byte(nil), s.GroundIDs...)
	out.Bindings = append([]TopologyGroundBinding(nil), s.Bindings...)
	out.Unbound = append([][4]byte(nil), s.Unbound...)
	return &out
}

// 基内容摘要使用原flags、级数、尺寸和像素次序，避免再复制整张图。
func groundTextureBaseDigest(asset TextureAsset) AssetKey {
	h := sha256.New()
	var word [4]byte
	writeWord := func(v uint32) {
		binary.LittleEndian.PutUint32(word[:], v)
		_, _ = h.Write(word[:])
	}
	writeWord(0)
	writeWord(uint32(len(asset.Levels)))
	for _, l := range asset.Levels {
		writeWord(l.Width)
		writeWord(l.Height)
		_, _ = h.Write(l.Pixels)
	}
	var base AssetKey
	copy(base[:], h.Sum(nil))
	return base
}

// 与冷来源同一像素+原级+采样编码；只核登记身份，不运行资源loader。
func terrainMaterialTextureKey(asset TextureAsset, g GroundTexture, p GroundProfile) AssetKey {
	var base AssetKey
	if source := asset.modelBLP1; source != nil && source.ground {
		if len(asset.Levels) != 1 || len(asset.Levels[0].Pixels) != 0 || asset.Levels[0].Width != source.groundWidth || asset.Levels[0].Height != source.groundHeight || g.SourceMip != source.sourceMip {
			return AssetKey{}
		}
		base = source.groundBase
	} else {
		base = groundTextureBaseDigest(asset)
	}
	var identity [44]byte
	copy(identity[:32], base[:])
	binary.LittleEndian.PutUint32(identity[32:36], g.SourceMip)
	identity[36], identity[37], identity[38], identity[39] = byte(SamplingNativeGroundSingleLevel), byte(p.Target), p.TextureQuality, p.UVQualityCache
	binary.LittleEndian.PutUint32(identity[40:44], p.LegacyMaxDimension)
	return AssetKey(sha256.Sum256(identity[:]))
}

func prepareTerrainMaterials(input InitialScene, state *cliff.State) (*terrainMaterialData, error) {
	if input.TerrainMaterials == nil {
		return nil, nil
	}
	in := input.TerrainMaterials
	if in.Universe == nil || state == nil || in.Universe.Info().Key == ([32]byte{}) || in.PaletteKey == (cliff.Key{}) || len(in.GroundIDs) == 0 || uint64(len(in.GroundIDs)) > uint64(^uint32(0)) {
		return nil, fmt.Errorf("%w：完整材质目录/作者表缺失", ErrInvalidInput)
	}
	if in.PaletteKey != editdoc.TerrainPaletteKey(in.GroundIDs) || !sameTerrainGroundIDs(in.GroundIDs, state.GroundIDs()) || !sameTerrainGroundIDs(in.GroundIDs, groundIDs(input.Terrain)) {
		return nil, fmt.Errorf("%w：材质完整表/State/作者正文不一致", ErrConflict)
	}
	chunks := int((input.Terrain.Width+2)/4) * int((input.Terrain.Height+2)/4)
	// 含Rows副本、实际纹理头map、绑定与两位表，及ScheduleChunks一次只读临时副本。
	bytes := uint64(len(in.GroundIDs))*8 + uint64(len(in.Bindings))*(3*uint64(unsafe.Sizeof(TopologyGroundBinding{}))+128)
	bytes += uint64(len(input.Textures)) * (uint64(unsafe.Sizeof(TextureAsset{})) + 64)
	bytes += uint64(chunks) * (2 + uint64(unsafe.Sizeof(cliff.ChunkSchedule{})))
	bytes += uint64(in.Universe.Info().MaterialCount) * uint64(unsafe.Sizeof(editdoc.GroundMaterialRule{}))
	if uint64(in.Universe.Info().MaterialCount) != uint64(len(in.Bindings)) || bytes > cliff.CatalogBudgetBytes || in.Universe.Info().OwnedBytes > cliff.CatalogBudgetBytes-bytes {
		return nil, fmt.Errorf("%w：材质目录声明/联合预算", ErrUnsupported)
	}
	rows := in.Universe.Rows()
	textures := make(map[AssetKey]TextureAsset, len(input.Textures))
	for _, t := range input.Textures {
		textures[t.Key] = t
	}
	out := &terrainMaterialData{state: *ownTerrainMaterialState(in), bindings: make(map[[4]byte]TopologyGroundBinding, len(rows))}
	for i, row := range rows {
		binding := in.Bindings[i]
		g := binding.Ground
		var id [4]byte
		binary.LittleEndian.PutUint32(id[:], g.TileID)
		asset, ok := textures[g.Texture]
		if row.ID != id || [32]byte(binding.ObjectKey) != row.ObjectKey || [32]byte(binding.SourceKey) != row.SourceKey || [32]byte(binding.ProfileKey) != row.ProfileKey || [32]byte(g.Texture) != row.TextureKey || !ok || asset.Sampling != SamplingNativeGroundSingleLevel || asset.ModelSampler || asset.RepeatU || asset.RepeatV || len(asset.Levels) != 1 || (g.Columns != 4 && g.Columns != 8) || terrainMaterialTextureKey(asset, g, input.GroundProfile) != g.Texture {
			return nil, fmt.Errorf("%w：材质目录第%d项真实来源/采样/像素键不符", ErrConflict, i)
		}
		out.bindings[id] = binding
	}
	for _, id := range in.GroundIDs {
		if _, ok := out.bindings[id]; !ok && !slices.Contains(in.Unbound, id) {
			return nil, fmt.Errorf("%w：完整作者表缺材质来源", ErrInvalidInput)
		}
	}
	out.resident = make([]bool, chunks)
	out.cache = make([]bool, chunks)
	out.summary = state.ScheduleInfo()
	for _, c := range state.ScheduleChunks() {
		if int(c.ID) >= chunks {
			return nil, ErrConflict
		}
		out.resident[c.ID] = c.Flags&1 != 0
		out.cache[c.ID] = c.CachePresent
	}
	return out, nil
}

func cloneTerrainPaletteDelta(in editdoc.TerrainPaletteDelta) *editdoc.TerrainPaletteDelta {
	in.AfterGroundIDs = append([][4]byte(nil), in.AfterGroundIDs...)
	in.Appended = append([]editdoc.TerrainPaletteAppend(nil), in.Appended...)
	in.Grants = append([]*editdoc.TerrainMaterialGrant(nil), in.Grants...)
	return &in
}

func validatePaletteGrant(g *editdoc.TerrainMaterialGrant, doc string, u *editdoc.MaterialUniverse, before cliff.Key) error {
	if g == nil {
		return ErrConflict
	}
	i := g.Info()
	row, ok := u.Rule(i.GroundID)
	if !ok || i.DocID != doc || i.RulesID != u.Info().RulesID || i.UniverseKey != u.Info().Key || i.BeforePaletteKey != before || i.SourceKey != row.SourceKey || i.ObjectKey != row.ObjectKey || i.TextureKey != row.TextureKey || i.ProfileKey != row.ProfileKey {
		return fmt.Errorf("%w：材质授信并非同Doc/前驱/完整目录", ErrConflict)
	}
	return nil
}

func (m *terrainMaterialData) plan(delta ChangeSet, state *cliff.State) (*terrainMaterialData, error) {
	if m == nil {
		if delta.TerrainMaterials != nil {
			return nil, ErrConflict
		}
		return nil, nil
	}
	if delta.TerrainPlan == nil || delta.TerrainMaterials == nil {
		return nil, fmt.Errorf("%w：材质作用域必须有同体Plan/表证", ErrConflict)
	}
	want := delta.TerrainPlan.PaletteDelta()
	if e := m.validateCompositePalette(delta.TerrainPlan, delta.DocID); e != nil {
		return nil, e
	}
	got := delta.TerrainMaterials
	// 作者「修改地形设置」整表改写：不按前缀/append序，只证同前驱、同After表且每行都有已登记绑定（原图无引用的Unbound行除外）。
	rewrite := got.Rewrite && len(got.Appended) == 0 && len(got.Grants) == 0
	for _, id := range got.AfterGroundIDs {
		if _, ok := m.bindings[id]; rewrite && !ok && !slices.Contains(m.state.Unbound, id) {
			return nil, fmt.Errorf("%w：改写表含未登记材质", ErrConflict)
		}
	}
	if !paletteDeltaEqual(*got, want) || got.Rewrite && !rewrite || got.UniverseKey != m.state.Universe.Info().Key || got.BeforePaletteKey != m.state.PaletteKey || got.BeforeCount != uint32(len(m.state.GroundIDs)) || got.AfterPaletteKey != editdoc.TerrainPaletteKey(got.AfterGroundIDs) || !sameTerrainGroundIDs(got.AfterGroundIDs, state.GroundIDs()) || !rewrite && (len(got.AfterGroundIDs) != len(m.state.GroundIDs)+len(got.Appended) || !slices.Equal(got.AfterGroundIDs[:len(m.state.GroundIDs)], m.state.GroundIDs)) {
		return nil, fmt.Errorf("%w：完整palette前驱/Plan/append序不同", ErrConflict)
	}
	for _, g := range got.Grants {
		if e := validatePaletteGrant(g, delta.DocID, m.state.Universe, m.state.PaletteKey); e != nil {
			return nil, e
		}
	}
	for j, a := range got.Appended {
		row, ok := m.state.Universe.Rule(a.GroundID)
		if !ok || a.FullIndex != uint32(len(m.state.GroundIDs)+j) || a.GroundID != got.AfterGroundIDs[a.FullIndex] || a.Reason != editdoc.PaletteAppendAuthor && a.Reason != editdoc.PaletteAppendDisplay || a.SourceKey != row.SourceKey || a.ObjectKey != row.ObjectKey || a.TextureKey != row.TextureKey || a.ProfileKey != row.ProfileKey {
			return nil, fmt.Errorf("%w：append来源/原因/原序不完整", ErrConflict)
		}
	}
	base, e := cliffInstanceBytes(state.Cost())
	if e != nil {
		return nil, e
	}
	owned := m.candidateBytes(len(got.AfterGroundIDs), delta.TerrainPlan.Info().EventKind == editdoc.TerrainEventMaintenance)
	if owned > cliff.InstanceBudgetBytes || base > cliff.InstanceBudgetBytes-owned {
		return nil, fmt.Errorf("%w：完整表/绑定/调度候选联合实例预算", ErrUnsupported)
	}
	out := *m
	out.state = m.state
	out.state.GroundIDs = append([][4]byte(nil), got.AfterGroundIDs...)
	out.state.PaletteKey = cliff.Key(got.AfterPaletteKey)
	out.summary = delta.TerrainPlan.Info().AfterSchedule
	if delta.TerrainPlan.Info().EventKind == editdoc.TerrainEventMaintenance {
		if uint64(len(m.resident))*uint64(unsafe.Sizeof(cliff.ChunkSchedule{})) > cliff.InstanceBudgetBytes {
			return nil, ErrUnsupported
		}
		out.resident = make([]bool, len(m.resident))
		out.cache = make([]bool, len(m.cache))
		for _, c := range state.ScheduleChunks() {
			if int(c.ID) >= len(out.resident) {
				return nil, ErrConflict
			}
			out.resident[c.ID] = c.Flags&1 != 0
			out.cache[c.ID] = c.CachePresent
		}
	}
	return &out, nil
}

// 根空grant和叶私有grant必须一起证明；完整头与append原序逐段严格折叠。
func (m *terrainMaterialData) validateCompositePalette(p *editdoc.TerrainPlan, doc string) error {
	if err := p.ValidateCompositeSeal(); err != nil {
		return err
	}
	if _, ok := p.CompositeInfo(); !ok {
		return nil
	}
	root := p.PaletteDelta()
	if len(root.Grants) != 0 {
		return fmt.Errorf("%w：组合根不得携叶grant", ErrConflict)
	}
	key, count, appended := m.state.PaletteKey, len(m.state.GroundIDs), 0
	for ordinal := 0; ordinal < p.StageCount(); ordinal++ {
		stage, err := p.Stage(ordinal)
		if err != nil || stage == nil {
			return ErrConflict
		}
		leaf := stage.PaletteDelta()
		if leaf.UniverseKey != root.UniverseKey || leaf.BeforePaletteKey != key || leaf.BeforeCount != uint32(count) || len(leaf.AfterGroundIDs) != count+len(leaf.Appended) || len(leaf.AfterGroundIDs) > len(root.AfterGroundIDs) || !slices.Equal(leaf.AfterGroundIDs, root.AfterGroundIDs[:len(leaf.AfterGroundIDs)]) || leaf.AfterPaletteKey != editdoc.TerrainPaletteKey(leaf.AfterGroundIDs) {
			return fmt.Errorf("%w：组合叶完整palette前驱/头不同", ErrConflict)
		}
		for _, grant := range leaf.Grants {
			if err = validatePaletteGrant(grant, doc, m.state.Universe, key); err != nil {
				return err
			}
		}
		if len(leaf.Appended) != 0 && len(leaf.Grants) == 0 {
			return fmt.Errorf("%w：组合叶append缺真实前缀grant", ErrConflict)
		}
		for _, item := range leaf.Appended {
			if appended >= len(root.Appended) || item != root.Appended[appended] {
				return fmt.Errorf("%w：组合append未精确折叠", ErrConflict)
			}
			appended++
		}
		key, count = leaf.AfterPaletteKey, len(leaf.AfterGroundIDs)
	}
	if key != root.AfterPaletteKey || count != len(root.AfterGroundIDs) || appended != len(root.Appended) {
		return fmt.Errorf("%w：组合palette折叠末端不同", ErrConflict)
	}
	return nil
}

func paletteDeltaEqual(a, b editdoc.TerrainPaletteDelta) bool {
	return a.UniverseKey == b.UniverseKey && a.BeforePaletteKey == b.BeforePaletteKey && a.AfterPaletteKey == b.AfterPaletteKey && a.BeforeCount == b.BeforeCount && a.Rewrite == b.Rewrite && slices.Equal(a.AfterGroundIDs, b.AfterGroundIDs) && slices.Equal(a.Appended, b.Appended) && slices.Equal(a.Grants, b.Grants)
}

func sameTerrainGroundIDs(a [][4]byte, b []cliff.FourCC) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != [4]byte(b[i]) {
			return false
		}
	}
	return true
}

func (m *terrainMaterialData) installPalette(t *terrainData) {
	if m == nil {
		return
	}
	t.source.GroundTiles = make([]uint32, len(m.state.GroundIDs))
	t.ground = make([]GroundTexture, len(m.state.GroundIDs))
	for i, id := range m.state.GroundIDs {
		t.source.GroundTiles[i] = binary.LittleEndian.Uint32(id[:])
		t.ground[i] = m.bindings[id].Ground
	}
}

func (m *terrainMaterialData) bindTerrain(t *terrainData) error {
	if m == nil {
		return nil
	}
	t.topologyGround = make(map[uint32]TopologyGroundBinding, len(m.bindings))
	t.objectTokens = make(map[cliff.TextureObjectKey]uint32, len(m.bindings)+1)
	for _, b := range m.state.Bindings {
		if _, ok := t.textures[b.Ground.Texture]; !ok {
			return ErrInvalidInput
		}
		t.topologyGround[b.Ground.TileID] = b
		if _, ok := t.objectTokens[b.ObjectKey]; !ok {
			t.objectTokens[b.ObjectKey] = uint32(len(t.objectTokens) + 1)
		}
	}
	if t.groundFallback != nil {
		key := t.groundFallback.ObjectKey
		if _, ok := t.objectTokens[key]; !ok {
			t.objectTokens[key] = uint32(len(t.objectTokens) + 1)
		}
	}
	return nil
}

// 完整表与渲染映射按真实N计；old/candidate两份及维护临时分页读回均先预扣。
func (m *terrainMaterialData) candidateBytes(count int, maintenance bool) uint64 {
	if m == nil {
		return 0
	}
	n := uint64(count) * 2 * (4 + uint64(unsafe.Sizeof(GroundTexture{})))
	n += uint64(len(m.bindings)) * (uint64(unsafe.Sizeof(TopologyGroundBinding{})) + 64)
	n += uint64(len(m.resident)) * 4
	if maintenance {
		n += uint64(len(m.resident)) * uint64(unsafe.Sizeof(cliff.ChunkSchedule{}))
	}
	return n
}

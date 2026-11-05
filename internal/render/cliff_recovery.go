package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"reflect"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 报价绑定owner实际已接纳边界；连续窗口内不得穿插Apply/Prepare/SetView。
type TerrainBudgetIdentity struct {
	DocID                                       string
	Revision, Scene, Order                      uint64
	SurfaceKey, BlightKey, PaletteKey, ScopeKey AssetKey
	WaterCatalog                                AssetKey
	WaterPreparedCatalog                        AssetKey
	WaterCreated                                bool
	NativePointsKey                             AssetKey
	CliffPaletteKey, CliffCatalogKey            AssetKey
	CliffResourceUniverse                       AssetKey
	SpecialRuntimeKey, SpecialAuthorKey         AssetKey
	SimulationRevision, SampleSerial            uint64
}

type TerrainRecoveryQuote struct {
	Identity              TerrainBudgetIdentity
	TerrainOwnedBytes     uint64
	RecoveryRetainedBytes uint64
	// Peak已含Retained；调用方只扣Peak一次，阶段结束才降到Retained。
	RecoveryPeakBytes uint64
}

func (r *Renderer) terrainBudgetIdentity() (TerrainBudgetIdentity, error) {
	r.mu.Lock()
	closed := r.closed
	r.mu.Unlock()
	if closed {
		return TerrainBudgetIdentity{}, ErrClosed
	}
	s := r.scene
	if s == nil || s.terrain == nil || s.terrain.state == nil {
		return TerrainBudgetIdentity{}, ErrNotOpen
	}
	id := TerrainBudgetIdentity{DocID: s.docID, Revision: s.revision, Scene: r.sceneID, Order: s.terrainBoundary.order, SurfaceKey: AssetKey(s.terrain.state.Info().Key), PaletteKey: s.terrainBoundary.palette, ScopeKey: s.terrainBoundary.scope, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial}
	if s.blight != nil && s.blight.source.State != nil {
		id.BlightKey = AssetKey(s.blight.source.State.Info().Key)
	}
	if s.water != nil {
		id.WaterCatalog = s.water.catalog
		id.WaterCreated = true
	}
	if s.waterResources != nil {
		id.WaterPreparedCatalog = s.waterResources.info.CatalogHash
	}
	id.NativePointsKey = nativePointsKey(s.terrain.native)
	id.CliffPaletteKey, id.CliffCatalogKey, id.CliffResourceUniverse = cliffStateIdentities(s.terrain.state)
	id.SpecialRuntimeKey, id.SpecialAuthorKey = specialStateKeys(s.terrain.state)
	return id, nil
}

// map采用每项两倍载荷加32B目录的保守逻辑上界；不读取Go私有bucket。
func terrainMapBytes(b *terrainByteBudget, count int, key, value uint64) {
	b.add(64, 1)
	b.add(uint64(count), 2*key+2*value+32)
}

func terrainWaterBodyBytes(b *terrainByteBudget, c, shared *waterChunk) {
	if c == nil || c == shared {
		return
	}
	b.add(1, uint64(unsafe.Sizeof(*c)))
	if shared == nil || len(c.geometry) == 0 || len(shared.geometry) == 0 || &c.geometry[0] != &shared.geometry[0] {
		b.add(uint64(cap(c.geometry)), uint64(unsafe.Sizeof(waterGeometry{})))
	}
	for i, g := range c.geometry {
		var old waterGeometry
		if shared != nil && i < len(shared.geometry) {
			old = shared.geometry[i]
		}
		if len(g.vertices) > 0 && (len(old.vertices) == 0 || &g.vertices[0] != &old.vertices[0]) {
			b.add(uint64(cap(g.vertices)), uint64(unsafe.Sizeof(g.vertices[0])))
		}
		if len(g.baseColors) > 0 && (len(old.baseColors) == 0 || &g.baseColors[0] != &old.baseColors[0]) {
			b.add(uint64(cap(g.baseColors)), 4)
		}
		if len(g.indices) > 0 && (len(old.indices) == 0 || &g.indices[0] != &old.indices[0]) {
			b.add(uint64(cap(g.indices)), 4)
		}
	}
}

func terrainCliffBodyBytes(b *terrainByteBudget, c *cliffChunkGPU) {
	if c == nil {
		return
	}
	b.add(1, uint64(unsafe.Sizeof(*c)))
	b.add(uint64(cap(c.slots)), uint64(unsafe.Sizeof(cliffSlotGPU{})))
	b.add(uint64(cap(c.receivers)), uint64(unsafe.Sizeof(cliffDraw{})))
	terrainMapBytes(b, len(c.geometries), 32, uint64(unsafe.Sizeof(cliffGeometry{})))
	for _, s := range c.slots {
		b.add(uint64(cap(s.entities)), uint64(unsafe.Sizeof(cliffDraw{})))
		b.add(uint64(cap(s.normals)), uint64(unsafe.Sizeof(cliffDraw{})))
	}
}

// 只数B真实常驻辅助CPU，A根、冷定义/像素、普通动画与GPU租约各走原账。
func (r *Renderer) terrainOwnedBytes() (uint64, error) {
	return r.terrainAuxiliaryBytes(true)
}

func (r *Renderer) terrainAuxiliaryBytes(withFrame bool) (uint64, error) {
	s, t := r.scene, r.scene.terrain
	var b terrainByteBudget
	b.add(1, uint64(unsafe.Sizeof(*t)))
	b.add(1, uint64(unsafe.Sizeof(r.terrainCamera)))
	terrainMapBytes(&b, len(s.derived), uint64(unsafe.Sizeof(derivedModelKey{})), uint64(unsafe.Sizeof((*objectGPU)(nil))))
	for _, o := range s.derived {
		b.add(1, uint64(unsafe.Sizeof(objectGPU{})))
		b.add(uint64(cap(o.geoTokens)+cap(o.descTokens)), 4)
	}
	b.add(uint64(cap(t.source.Points)), 7)
	b.add(uint64(cap(t.source.GroundTiles)), 4)
	b.add(uint64(cap(t.ground)), uint64(unsafe.Sizeof(GroundTexture{})))
	b.add(uint64(cap(t.runtimeGround)), uint64(unsafe.Sizeof(GroundTexture{})))
	b.add(uint64(cap(t.runtimeObjects)), uint64(unsafe.Sizeof(cliff.TextureObjectKey{})))
	terrainMapBytes(&b, len(t.topologyGround), 4, uint64(unsafe.Sizeof(TopologyGroundBinding{})))
	terrainMapBytes(&b, len(t.objectTokens), 32, 4)
	terrainMapBytes(&b, len(s.textures), 32, uint64(unsafe.Sizeof(rendering.SceneResourceRef{})))
	terrainMapBytes(&b, len(s.sourceTextures), 32, uint64(unsafe.Sizeof(TextureAsset{})))
	terrainMapBytes(&b, len(s.sampling), 32, uint64(unsafe.Sizeof(TextureSampling(0))))
	if v := r.target; v != nil {
		terrainMapBytes(&b, len(v.bindings), uint64(unsafe.Sizeof(bindingKey{})), uint64(unsafe.Sizeof(rendering.SceneResourceRef{})))
		terrainMapBytes(&b, len(v.textureBindings), 32, 8)
		for _, m := range v.textureBindings {
			terrainMapBytes(&b, len(m), uint64(unsafe.Sizeof(bindingKey{})), 1)
		}
	}
	if withFrame {
		b.add(uint64(cap(r.pendingRetire)), uint64(unsafe.Sizeof(rendering.SceneResourceRef{})))
		b.add(r.pre2Spare.bytes(), 1)
	}
	for _, page := range r.modelPages {
		if !withFrame {
			break
		}
		if page == nil {
			continue
		}
		// 页目录仍等CPU Release和真实finished；PRE2另记Source、mirror及全部flight描述容量。
		terrainMapBytes(&b, len(page.waterBindings), uint64(unsafe.Sizeof(waterBindingKey{})), uint64(unsafe.Sizeof(rendering.SceneResourceRef{})))
		terrainMapBytes(&b, len(page.cliffBindings), uint64(unsafe.Sizeof(cliffBindingKey{})), uint64(unsafe.Sizeof(rendering.SceneResourceRef{})))
		terrainMapBytes(&b, len(page.pre2Bindings), uint64(unsafe.Sizeof(pre2BindingKey{})), uint64(unsafe.Sizeof(rendering.SceneResourceRef{})))
		terrainMapBytes(&b, len(page.pre2Geometry), 32, uint64(unsafe.Sizeof(pre2DrawRanges{})))
		b.add(uint64(cap(page.pre2Streams)), uint64(unsafe.Sizeof(pre2StreamPage{})))
		for _, ranges := range page.pre2Geometry {
			b.add(uint64(cap(ranges.more)), uint64(unsafe.Sizeof(pre2StreamRange{})))
		}
		b.add(page.pre2Bytes, 1)
		terrainMapBytes(&b, len(page.ribbonBindings), uint64(unsafe.Sizeof(waterBindingKey{})), uint64(unsafe.Sizeof(rendering.SceneResourceRef{})))
		terrainMapBytes(&b, len(page.ribbonGeometry), 32, uint64(unsafe.Sizeof(ribbonGeometryRef{})))
		b.add(page.ribbonBytes, 1)
	}
	b.add(uint64(cap(s.chunks)), uint64(unsafe.Sizeof(terrainChunk{})))
	for _, c := range s.chunks {
		b.add(uint64(cap(c.groups)), uint64(unsafe.Sizeof(terrainGroup{})))
		b.add(uint64(cap(c.shadeVertices)), uint64(unsafe.Sizeof(rendering.Vertex{})))
		b.add(uint64(cap(c.shadeIndices)), 4)
		for _, g := range c.groups {
			b.add(uint64(cap(g.vertices)), uint64(unsafe.Sizeof(rendering.Vertex{})))
			b.add(uint64(cap(g.indices)), 4)
		}
	}
	if m := s.terrainMaterials; m != nil {
		b.add(1, uint64(unsafe.Sizeof(*m)))
		b.add(uint64(cap(m.state.GroundIDs)), 4)
		b.add(uint64(cap(m.state.Bindings)), uint64(unsafe.Sizeof(TopologyGroundBinding{})))
		b.add(uint64(cap(m.resident)+cap(m.cache)), 1)
		terrainMapBytes(&b, len(m.bindings), 4, uint64(unsafe.Sizeof(TopologyGroundBinding{})))
	}
	if sh := s.shade; sh != nil {
		b.add(1, uint64(unsafe.Sizeof(*sh)))
		b.add(uint64(cap(sh.runtime)+cap(sh.combined)), 1)
		b.add(uint64(cap(sh.keys)), 32)
		terrainMapBytes(&b, len(sh.uses), 32, 8)
		terrainMapBytes(&b, len(sh.masks), 32, uint64(unsafe.Sizeof(FixedShadowMask{})))
		for _, m := range sh.masks {
			b.add(uint64(cap(m.Mask)), 1)
		}
	}
	if c := s.cliffs; c != nil {
		b.add(1, uint64(unsafe.Sizeof(*c)))
		b.add(uint64(cap(c.chunks)), uint64(unsafe.Sizeof((*cliffChunkGPU)(nil))))
		terrainMapBytes(&b, len(c.bindings), 32, uint64(unsafe.Sizeof(CliffTextureBinding{})))
		for _, body := range c.chunks {
			terrainCliffBodyBytes(&b, body)
		}
	}
	if v := s.blight; v != nil {
		b.add(1, uint64(unsafe.Sizeof(*v)))
		b.add(uint64(cap(v.chunks)), uint64(unsafe.Sizeof((*blightChunkGPU)(nil))))
		for _, c := range v.chunks {
			if c != nil {
				b.add(1, uint64(unsafe.Sizeof(*c)))
			}
		}
	}
	if f := r.modelFrame; withFrame && f != nil {
		if f.pre2 != nil {
			b.add(f.pre2.stats.OwnedBytes, 1)
		}
		if f.ribbon != nil {
			b.add(f.ribbon.stats.OwnedBytes, 1)
		}
		if f.cliff != nil {
			b.add(1, uint64(unsafe.Sizeof(*f.cliff)))
			b.add(uint64(cap(f.cliff.entities)+cap(f.cliff.receivers)), uint64(unsafe.Sizeof(cliffDraw{})))
		}
		if f.blight != nil {
			b.add(1, uint64(unsafe.Sizeof(*f.blight)))
			b.add(uint64(cap(f.blight.visible)), 1)
			b.add(uint64(cap(f.blight.draws)), uint64(unsafe.Sizeof((*blightChunkGPU)(nil))))
			for i, c := range f.blight.draws {
				if c != nil && (s.blight == nil || i >= len(s.blight.chunks) || c != s.blight.chunks[i]) {
					b.add(1, uint64(unsafe.Sizeof(*c)))
				}
			}
		}
	}
	if w := s.water; w != nil {
		b.add(1, uint64(unsafe.Sizeof(*w)))
		if w.resources == nil {
			b.add(uint64(cap(w.source.Definitions)), uint64(unsafe.Sizeof(WaterDefinition{})))
			for _, d := range w.source.Definitions {
				b.add(uint64(cap(d.Frames)), uint64(unsafe.Sizeof(WaterTextureSlot{})))
			}
		}
		b.add(uint64(cap(w.source.Phase.Types)), uint64(unsafe.Sizeof(WaterPhaseState{})))
		b.add(uint64(cap(w.types)), uint64(unsafe.Sizeof(waterType{})))
		if w.ground != nil && w.resources == nil {
			b.add(1, uint64(unsafe.Sizeof(*w.ground)))
		}
		for _, t := range w.types {
			if t.depth != nil && w.resources == nil {
				b.add(1, uint64(unsafe.Sizeof(*t.depth)))
			}
		}
		b.add(uint64(cap(w.lastPhase)), uint64(unsafe.Sizeof(WaterPhaseState{})))
		b.add(uint64(cap(w.chunks)), uint64(unsafe.Sizeof((*waterChunk)(nil))))
		for _, c := range w.chunks {
			terrainWaterBodyBytes(&b, c, nil)
		}
		if withFrame && r.modelFrame != nil && r.modelFrame.water != nil {
			f := r.modelFrame.water
			b.add(1, uint64(unsafe.Sizeof(*f)))
			b.add(uint64(cap(f.phase)), uint64(unsafe.Sizeof(WaterPhaseState{})))
			b.add(uint64(cap(f.active)), uint64(unsafe.Sizeof((*waterChunk)(nil))))
			for _, c := range f.active {
				if c == nil || c.index < 0 || c.index >= len(w.chunks) {
					return 0, ErrConflict
				}
				// 同块旧frame可能只换Ref头而借同一顶点；指针比较排除重复正文。
				terrainWaterBodyBytes(&b, c, w.chunks[c.index])
			}
		}
	}
	if s.waterResources != nil {
		b.add(s.waterResources.info.RetainedBytes, 1)
	}
	for _, m := range s.models {
		if m != nil && m.definition != nil {
			addDefaultUVBudget(&b, m.definition.Info(), false)
		}
	}
	for _, source := range s.modelSources {
		b.add(uint64(cap(source.asset.RibbonTextures)), uint64(unsafe.Sizeof(RibbonTextureBinding{})))
		b.add(uint64(cap(source.asset.AttachmentModels)), uint64(unsafe.Sizeof(AttachmentModelBinding{})))
		b.add(uint64(cap(source.asset.PREMModels)), uint64(unsafe.Sizeof(PREMModelBinding{})))
		b.add(uint64(cap(source.asset.EventResources)), uint64(unsafe.Sizeof(EventResourceBinding{})))
		terrainMapBytes(&b, len(source.ribbonTextures), uint64(unsafe.Sizeof(ribbonLayerKey{})), uint64(unsafe.Sizeof(RibbonTextureBinding{})))
	}
	// 这里只读拥有量；准入由使用该标量的构造阶段门决定。
	return b.bytes, b.err
}

// 独立默认UV的FW初值持续持有到Scene teardown；2D覆盖已核Go容量上界，2KiB/GEOS覆盖新增引用头。
// 构造时再并存builder D；这只是逻辑信用上界，不冒heap或驱动实测。
func addDefaultUVBudget(b *terrainByteBudget, info mdx.ClassicDefinitionInfo, construction bool) {
	if info.DefaultUVBytes == 0 {
		return
	}
	multiplier := uint64(2)
	if construction {
		multiplier++
	}
	b.add(info.DefaultUVBytes, multiplier)
	b.add(uint64(info.GeosetCount), 2048)
}

func terrainTokenBytes(b *terrainByteBudget, t modelTokens) {
	for _, m := range []map[LogicalSourceKey]uint32{t.models, t.textures} {
		terrainMapBytes(b, len(m), 32, 4)
	}
	for _, m := range []map[LogicalSourceKey][]uint32{t.geos, t.descriptors} {
		terrainMapBytes(b, len(m), 32, 24)
		for _, v := range m {
			b.add(uint64(len(v)), 8)
		}
	}
}

// 该报价没有getter副本或临时map；恢复故障时仍可读真实已接纳CPU根。
func (r *Renderer) QuoteTerrainRecovery() (TerrainRecoveryQuote, error) {
	var q TerrainRecoveryQuote
	id, e := r.terrainBudgetIdentity()
	if e != nil {
		return q, e
	}
	q.Identity = id
	q.TerrainOwnedBytes, e = r.terrainOwnedBytes()
	if e != nil {
		return TerrainRecoveryQuote{}, e
	}
	s := r.scene
	if s.shade == nil {
		return TerrainRecoveryQuote{}, ErrConflict
	}
	var held, work, encoding terrainByteBudget
	held.add(1, uint64(unsafe.Sizeof(CliffRecoveryState{}))+uint64(unsafe.Sizeof(ModelRecoveryState{}))+uint64(unsafe.Sizeof(FixedShadowState{}))+uint64(unsafe.Sizeof(cliff.State{})))
	if s.blight != nil {
		held.add(1, uint64(unsafe.Sizeof(BlightSource{}))+uint64(unsafe.Sizeof(blight.State{})))
	}
	held.add(uint64(len(s.terrain.source.Points)), 14)
	held.add(uint64(len(s.shade.runtime)), 2)
	// 两个append式对象目录按2N上界计；私有token切片逐项拥有。
	held.add(uint64(len(s.order)), 2*(uint64(unsafe.Sizeof(Object{}))+uint64(unsafe.Sizeof(recoveredModelInstance{}))))
	held.add(uint64(len(s.derived)), 2*uint64(unsafe.Sizeof(recoveredDerivedModel{})))
	for _, o := range s.derived {
		held.add(uint64(len(o.geoTokens)+len(o.descTokens)), 8)
	}
	terrainTokenBytes(&held, s.modelTokens)
	for _, id := range s.order {
		o := s.objects[id]
		if o == nil {
			return TerrainRecoveryQuote{}, ErrConflict
		}
		held.add(uint64(len(o.geoTokens)+len(o.descTokens)), 8)
	}
	if m := s.terrainMaterials; m != nil {
		held.add(1, uint64(unsafe.Sizeof(TerrainMaterialState{})))
		held.add(uint64(len(m.state.GroundIDs)), 8)
		held.add(uint64(len(m.state.Bindings)), 2*uint64(unsafe.Sizeof(TopologyGroundBinding{})))
		encoding.add(uint64(len(m.state.GroundIDs)), 4)
		encoding.add(uint64(len(m.state.Bindings)), uint64(unsafe.Sizeof(TopologyGroundBinding{})))
		if w := s.water; w != nil {
			held.add(uint64(len(w.chunks)), uint64(unsafe.Sizeof((*waterChunk)(nil))))
			for _, c := range w.chunks {
				// 深拷append容量取2N上界；编码另按现有正文上界，不改原字节。
				var body terrainByteBudget
				terrainWaterBodyBytes(&body, c, nil)
				if body.err != nil {
					return TerrainRecoveryQuote{}, body.err
				}
				held.add(body.bytes, 2)
				encoding.add(body.bytes, 1)
			}
		}
	}
	encoding.add(uint64(len(s.terrain.source.Points)), 7)
	encoding.add(uint64(len(s.docID)), 1)
	encoding.add(4096, 1)
	if encoding.err != nil {
		return TerrainRecoveryQuote{}, encoding.err
	}
	// bytes.Buffer增长及完整性编码同时峰值；排序key只在当前一张token表存在。
	work.add(encoding.bytes, 2)
	work.add(uint64(max(len(s.modelTokens.models), len(s.modelTokens.textures), len(s.modelTokens.geos), len(s.modelTokens.descriptors))), 32)
	work.add(4096, 1)
	if held.err != nil {
		return TerrainRecoveryQuote{}, held.err
	}
	if work.err != nil {
		return TerrainRecoveryQuote{}, work.err
	}
	q.RecoveryRetainedBytes = held.bytes
	// 新CP仍活时还要建立新owner。Export和Open暂存不并存，按阶段最大值预扣。
	open, e := r.terrainRecoveryOpenWorkspace()
	if e != nil {
		return TerrainRecoveryQuote{}, e
	}
	held.add(max(work.bytes, open), 1)
	q.RecoveryPeakBytes = held.bytes
	// 报价不是恢复准入；成功Apply后读辅助标量不能因未来恢复工作区而失败。
	// C完整阶段信用及ExportCliff内部必要门均在真正分配前使用这份Peak。
	if held.err != nil {
		return TerrainRecoveryQuote{}, held.err
	}
	return q, nil
}

func (r *Renderer) terrainRecoveryOpenWorkspace() (uint64, error) {
	s := r.scene
	owned, e := r.terrainAuxiliaryBytes(false)
	if e != nil {
		return 0, e
	}
	var b terrainByteBudget
	b.add(owned, 1) // 新owner的真实目录、7B、shade/ground和水执行缓存并存副本。
	if s.terrainMaterials != nil {
		// 当前受信ground profile的原级上限已在Open验证；完整性hash只同时编码一张。
		if e := validateGroundProfile(s.terrain.profile); e != nil {
			return 0, e
		}
		d := uint64(s.terrain.profile.LegacyMaxDimension)
		b.add(d, d*8)
		b.add(uint64(len(s.terrainMaterials.state.Bindings)), 4*uint64(unsafe.Sizeof(TopologyGroundBinding{}))+256)
		b.add(uint64(len(s.textures)), 2*uint64(unsafe.Sizeof(TextureAsset{}))+256)
		b.add(uint64(len(s.chunks)), uint64(unsafe.Sizeof(cliff.ChunkSchedule{}))+128)
	}
	if s.terrainMaterials != nil {
		for i, present := range s.terrainMaterials.cache {
			if !present {
				continue
			}
			n, err := s.terrain.state.ChunkExportBytes(cliff.ChunkID(i))
			if err != nil {
				return 0, err
			}
			b.add(n, 8)
			if i >= len(s.chunks) {
				return 0, ErrConflict
			}
			ground := s.chunks[i]
			// new owner重建同一缓存的records/稳定排序及append增长暂存，不导出作者。
			b.add(uint64(len(ground.shadeVertices)), uint64(unsafe.Sizeof(rendering.Vertex{})))
			b.add(uint64(len(ground.shadeIndices)), 4)
			b.add(uint64(len(ground.groups)), uint64(unsafe.Sizeof(terrainGroup{})))
			for _, g := range ground.groups {
				b.add(uint64(len(g.vertices)), uint64(unsafe.Sizeof(rendering.Vertex{})))
				b.add(uint64(len(g.indices)), 4)
				b.add(uint64(len(g.vertices)/4), 2*uint64(unsafe.Sizeof(groundRecord{})))
			}
			if s.blight != nil && i < len(s.blight.chunks) && s.blight.chunks[i] != nil {
				c := s.blight.chunks[i]
				b.add(1, 5*uint64(unsafe.Sizeof(blight.ChunkGeometry{})))
				b.add(uint64(c.count/6), 5*(uint64(unsafe.Sizeof(blight.CellRecord{}))+4*(2*uint64(unsafe.Sizeof(cliff.Vec3{}))+uint64(unsafe.Sizeof(cliff.Vec2{})))+6*2))
			}
		}
	} else {
		// 无调度旧preview本来构造全部块，保持该兼容域。
		b.add(s.terrain.state.Cost().ExportBytes, 8)
		if s.blight != nil && s.blight.source.State != nil {
			b.add(s.blight.source.State.Cost().ExportBytes, 5)
		}
	}
	if s.shade != nil {
		b.add(uint64(len(s.shade.runtime)), 8)
		b.add(uint64(len(s.shade.keys)), 2048)
	}
	if s.water != nil {
		for _, d := range s.water.source.Definitions {
			b.add(uint64(len(d.Frames)), 128)
			b.add(uint64(len(d.RowID)), 2)
		}
	}
	hasAttachments := false
	for _, m := range s.models {
		// 驻留模型已在冷登记时核源与组件资格，暖报价不再按GPU可绘字段重判纯提供者。
		if m == nil {
			return 0, ErrConflict
		}
		if m.attachments != nil {
			hasAttachments = true
			b.add(uint64(m.attachments.Info().SlotCount), uint64(unsafe.Sizeof(mdx.AttachmentSlot{})))
		}
		if m.prem != nil {
			hasAttachments = true
		}
		if m.pre2 != nil {
			b.add(m.pre2.Info().RetainedBytes, 2)
		}
		if m.ribbon != nil {
			b.add(ribbonSourceWorkspace(ModelAsset{Ribbon: m.ribbon}), 2)
		}
		if m.definition == nil {
			continue
		}
		i := m.definition.Info()
		// GEOS、interleaved、UV/descriptor及校验工作仍按已编译Info保守给界。
		b.add(i.RetainedBytes, 6)
		b.add(uint64(i.GeosetCount)+uint64(i.LayerCount)+uint64(i.SourceNodeCount), 256)
		// owned基数已有新owner的U，只补builder D，使此阶段新增U+D=P。
		b.add(i.DefaultUVBytes, 1)
	}
	for _, o := range s.objects {
		if o == nil {
			return 0, ErrConflict
		}
		if !o.object.ShadowOnly {
			m := s.models[o.object.Asset]
			if m == nil {
				return 0, ErrConflict
			}
			if m.definition != nil {
				// 与冷报价同：每实例只多一份sampler私有scratch。
				b.add(m.definition.SamplerBytes(), 2)
			}
		}
		b.add(1, uint64(unsafe.Sizeof(objectGPU{}))+256)
	}
	for _, o := range s.derived {
		if o == nil {
			return 0, ErrConflict
		}
		m := s.models[o.object.Asset]
		if m == nil {
			return 0, ErrConflict
		}
		b.add(1, uint64(unsafe.Sizeof(objectGPU{}))+256)
		b.add(uint64(len(o.geoTokens)+len(o.descTokens)), 8)
		if m.definition != nil {
			b.add(m.definition.SamplerBytes(), 2)
		}
	}
	// 完整来源目录校核与新owner各自持有附件绑定；节点冷根由C借用并沿原账。
	if hasAttachments {
		terrainMapBytes(&b, len(s.modelSources), uint64(unsafe.Sizeof(modelSourceID{})), 1)
		terrainMapBytes(&b, len(s.modelSources), uint64(unsafe.Sizeof(AssetKey{})), uint64(unsafe.Sizeof([]AttachmentModelBinding{})))
		for _, source := range s.modelSources {
			b.add(uint64(cap(source.asset.AttachmentModels)), uint64(unsafe.Sizeof(AttachmentModelBinding{})))
			b.add(uint64(cap(source.asset.PREMModels)), uint64(unsafe.Sizeof(PREMModelBinding{})))
		}
	}
	terrainTokenBytes(&b, s.modelTokens)
	b.add(8192, 1)
	return b.bytes, b.err
}

// 冷报价只读已编译定义Info及输入长度；不调用构造器/ExportGeometry或作者全图重算。
func QuoteColdTerrainRecovery(input InitialScene) (TerrainRecoveryQuote, error) {
	var q TerrainRecoveryQuote
	// 首次报价先于clock构造，ModelState可全零；模型构造器仍核其后实际非零时基。
	if input.DocID == "" || input.Revision == 0 || input.ModelState.DocID != "" && input.ModelState.DocID != input.DocID || input.Cliffs == nil || input.Cliffs.State == nil || input.Blight == nil || input.Blight.State == nil || input.TerrainMaterials == nil || input.ModelRecovery != nil || input.FixedShadowState != nil || input.CliffRecovery != nil || len(input.PendingCliffChanges) != 0 || len(input.PendingShadowChanges) != 0 {
		return q, ErrConflict
	}
	s := input.Cliffs.State
	z := s.ScheduleInfo()
	if !s.LogicalCold() || !s.Scheduled() || z.Order != 0 || z.Tick != 0 || z.ResidentCount != 0 || s.Info().SlotCount != 0 || input.Blight.State.Cost().QuadCount != 0 || input.Blight.State.Info().SurfaceKey != s.Info().Key || s.Info().GroundStamp.DocumentID != input.DocID || s.Info().GroundStamp.Revision != input.Revision || input.TerrainMaterials.PaletteKey != s.PaletteKey() || uint64(len(input.Terrain.Points)) != uint64(input.Terrain.Width)*uint64(input.Terrain.Height) {
		return q, ErrConflict
	}
	q.Identity = TerrainBudgetIdentity{DocID: input.DocID, Revision: input.Revision, SurfaceKey: AssetKey(s.Info().Key), BlightKey: AssetKey(input.Blight.State.Info().Key), PaletteKey: AssetKey(s.PaletteKey()), SimulationRevision: input.ModelState.SimulationRevision}
	if input.Water != nil {
		q.Identity.WaterCatalog = input.Water.Phase.CatalogHash
		q.Identity.WaterCreated = true
		q.Identity.WaterPreparedCatalog = input.Water.Phase.CatalogHash
	}
	if input.WaterResources != nil {
		q.Identity.WaterPreparedCatalog = input.WaterResources.info.CatalogHash
	}
	q.Identity.NativePointsKey = nativePointsKey(input.NativePoints)
	q.Identity.CliffPaletteKey, q.Identity.CliffCatalogKey, q.Identity.CliffResourceUniverse = cliffStateIdentities(s)
	q.Identity.SpecialRuntimeKey, q.Identity.SpecialAuthorKey = specialStateKeys(s)
	var held, work terrainByteBudget
	held.add(1, uint64(unsafe.Sizeof(CliffRecoveryState{}))+uint64(unsafe.Sizeof(ModelRecoveryState{}))+uint64(unsafe.Sizeof(FixedShadowState{}))+uint64(unsafe.Sizeof(cliff.State{}))+uint64(unsafe.Sizeof(blight.State{}))+uint64(unsafe.Sizeof(BlightSource{}))+uint64(unsafe.Sizeof(TerrainMaterialState{})))
	held.add(uint64(len(input.Terrain.Points)), 14)
	var mask terrainByteBudget
	if input.Terrain.Width < 2 || input.Terrain.Height < 2 {
		return TerrainRecoveryQuote{}, ErrInvalidInput
	}
	mask.add(uint64(input.Terrain.Width-1), uint64(input.Terrain.Height-1)*16)
	if mask.err != nil {
		return TerrainRecoveryQuote{}, mask.err
	}
	held.add(mask.bytes, 2)
	held.add(uint64(len(input.Objects)), 2*(uint64(unsafe.Sizeof(Object{}))+uint64(unsafe.Sizeof(recoveredModelInstance{}))))
	held.add(uint64(len(input.TerrainMaterials.GroundIDs)), 8)
	held.add(uint64(len(input.TerrainMaterials.Bindings)), 2*uint64(unsafe.Sizeof(TopologyGroundBinding{})))
	// 各来源token map和对象实例索引；允许同内容不同source，不误按内容合并。
	terrainMapBytes(&held, len(input.Models), 32, 4)
	terrainMapBytes(&held, len(input.Models), 32, 24)
	terrainMapBytes(&held, len(input.Models), 32, 24)
	textureCount := terrainByteBudget{}
	// 同Asset的多个逻辑来源复用同一GPU资源；逐项只读回看去重，不分配报价目录。
	for n, m := range input.Models {
		if m.Definition == nil || m.Definition.Info().DefaultUVBytes == 0 {
			continue
		}
		first := true
		for j := 0; j < n; j++ {
			if input.Models[j].Key == m.Key {
				first = false
				break
			}
		}
		if first {
			addDefaultUVBudget(&work, m.Definition.Info(), true)
		}
	}
	hasAttachments := false
	for _, m := range input.Models {
		if m.Definition == nil && m.PRE2 == nil && m.Ribbon == nil && m.Attachments == nil && m.PREM == nil && (m.NodeDomain != mdx.ClassicNodeGameArithmetic || (m.Events == nil || m.Events.Info().VisualCount == 0) && (m.Lights == nil || m.Lights.Info().LightCount == 0)) {
			return TerrainRecoveryQuote{}, ErrInvalidInput
		}
		if m.Attachments != nil {
			hasAttachments = true
			// 冷定义借C物理根；B拥有绑定副本，校核临时拷贝源序槽。
			held.add(uint64(len(m.AttachmentModels)), 2*uint64(unsafe.Sizeof(AttachmentModelBinding{})))
			work.add(uint64(m.Attachments.Info().SlotCount), uint64(unsafe.Sizeof(mdx.AttachmentSlot{})))
		}
		if m.PREM != nil {
			hasAttachments = true
			held.add(uint64(len(m.PREMModels)), 2*uint64(unsafe.Sizeof(PREMModelBinding{})))
		}
		held.add(uint64(len(m.EventResources)), uint64(unsafe.Sizeof(EventResourceBinding{})))
		textureCount.add(uint64(len(m.Textures)+len(m.PRE2Textures)+len(m.RibbonTextures)), 1)
		if m.Ribbon != nil {
			i := m.Ribbon.Info()
			// 冷定义借C同一物理根；这里只算B getter/层目录与校核工作区。
			held.add(uint64(len(m.RibbonTextures)), 2*uint64(unsafe.Sizeof(RibbonTextureBinding{}))+128)
			work.add(uint64(i.EmitterCount), uint64(unsafe.Sizeof(mdx.RibbonEmitterDefinition{}))+256)
			work.add(uint64(i.LayerCount), uint64(unsafe.Sizeof(mdx.RibbonLayerDefinition{}))+256)
		}
		if m.PRE2 != nil {
			i := m.PRE2.Info()
			held.add(i.RetainedBytes, 1)
			work.add(i.RetainedBytes, 2)
			work.add(uint64(i.EmitterCount), 256)
		}
		if m.Definition == nil {
			continue
		}
		i := m.Definition.Info()
		held.add(uint64(i.GeosetCount)+uint64(i.LayerCount), 4)
		// 冷Model借用已冻结GEOS；纹理requirements、sampler及临时目录仍保守合并。
		work.add(i.RetainedBytes, 4)
		work.add(uint64(i.GeosetCount)+uint64(i.LayerCount)+uint64(i.SourceNodeCount), 256)
		for _, o := range input.Objects {
			if o.Asset == m.Key {
				held.add(uint64(i.GeosetCount)+uint64(i.LayerCount), 4)
				// 每实例只新建sampler私有scratch；GEOS/动画正文由同Definition共享，不按对象重复计。
				work.add(m.Definition.SamplerBytes(), 2)
			}
		}
	}
	if textureCount.err != nil {
		return TerrainRecoveryQuote{}, textureCount.err
	}
	if hasAttachments {
		terrainMapBytes(&work, len(input.Models), uint64(unsafe.Sizeof(modelSourceID{})), 1)
		terrainMapBytes(&work, len(input.Models), uint64(unsafe.Sizeof(AssetKey{})), uint64(unsafe.Sizeof([]AttachmentModelBinding{})))
	}
	held.add(64, 1)
	held.add(textureCount.bytes, 2*32+2*4+32)
	// NewShadow临时terrain镜像、runtime/combined及mask；NewCliff材质校验也有临时目录。
	work.add(1, uint64(unsafe.Sizeof(cliff.ScheduleCamera{})))
	work.add(uint64(len(input.Terrain.Points)), 7)
	work.add(mask.bytes, 4)
	work.add(uint64(len(input.TerrainMaterials.GroundIDs)), 24+2*uint64(unsafe.Sizeof(GroundTexture{})))
	work.add(uint64(len(input.TerrainMaterials.Bindings)), 4*uint64(unsafe.Sizeof(TopologyGroundBinding{}))+256)
	work.add(uint64(z.PhysicalCount), uint64(unsafe.Sizeof(cliff.ChunkSchedule{}))+128)
	work.add(uint64(len(input.Textures)), uint64(unsafe.Sizeof(TextureAsset{}))*2+256)
	// 原sourceTextures目录值由bool扩为TextureAsset；冷预付补足每项两倍值的差额。
	work.add(uint64(len(input.Textures)), 2*(uint64(unsafe.Sizeof(TextureAsset{}))-1))
	var largest uint64
	for _, t := range input.Textures {
		var pixels terrainByteBudget
		for _, l := range t.Levels {
			pixels.add(uint64(len(l.Pixels)), 1)
		}
		if pixels.err != nil {
			return TerrainRecoveryQuote{}, pixels.err
		}
		largest = max(largest, pixels.bytes)
	}
	work.add(largest, 2) // 所选真实像素的完整性hash增长暂存，原encoded/像素保持借用。
	work.add(uint64(len(input.Objects)), uint64(unsafe.Sizeof(objectGPU{}))*4+256)
	for _, m := range input.ShadowMasks {
		work.add(uint64(len(m.Mask)), 1)
		work.add(1, uint64(unsafe.Sizeof(FixedShadowMask{}))+128)
	}
	work.add(held.bytes, 2) // 三CP完整性编码、token排序和append增长的额外上界。
	work.add(8192, 1)
	if held.err != nil {
		return TerrainRecoveryQuote{}, held.err
	}
	if work.err != nil {
		return TerrainRecoveryQuote{}, work.err
	}
	q.RecoveryRetainedBytes = held.bytes
	held.add(work.bytes, 1)
	q.RecoveryPeakBytes = held.bytes
	if e := held.check("冷三CP构造额外峰值"); e != nil {
		return TerrainRecoveryQuote{}, e
	}
	return q, nil
}

// 仅低频checkpoint拥有完整base7B；A常驻State不持第二套可写作者正文。
type CliffRecoveryState struct {
	info  CliffRecoveryInfo
	state *cliff.State
	// 显式dense兼容正文；有Native时仅保旧盘来源/尺寸，Before与采样始终读nativePoints。
	points          [][7]byte
	groundBound     bool
	groundMin       int32
	blight          *BlightSource
	terrainBoundary terrainBoundary
	materials       *TerrainMaterialState
	waterBody       []*waterChunk
	waterCatalog    AssetKey
	nativePoints    *water.NativePointView
	waterResources  *TerrainWaterBinding
	cliffUniverse   AssetKey
}

func (s *CliffRecoveryState) Info() CliffRecoveryInfo {
	if s == nil {
		return CliffRecoveryInfo{}
	}
	return s.info
}

func (s *CliffRecoveryState) bindRuntimeIdentity(native *water.NativePointView, binding *TerrainWaterBinding, universe AssetKey, created bool, active AssetKey) {
	s.nativePoints, s.waterResources, s.cliffUniverse = native, binding, universe
	s.info.NativePointsKey = nativePointsKey(native)
	s.info.WaterCreated, s.info.WaterCatalog = created, active
	if binding != nil {
		s.info.WaterPreparedCatalog = binding.info.CatalogHash
	}
	s.info.CliffPaletteKey, s.info.CliffCatalogKey, s.info.CliffResourceUniverse = cliffStateIdentities(s.state)
	s.info.SpecialRuntimeKey, s.info.SpecialAuthorKey = specialStateKeys(s.state)
}

func cliffRecoveryIntegrity(s *CliffRecoveryState) AssetKey {
	var b bytes.Buffer
	b.WriteString("v3/cliff-recovery/v1\x00")
	if s.terrainBoundary != (terrainBoundary{}) {
		b.WriteString("terrain-order/1")
		waterWord(&b, uint32(s.terrainBoundary.mode))
		waterWord(&b, uint32(s.terrainBoundary.mode>>32))
		waterWord(&b, uint32(s.terrainBoundary.order))
		waterWord(&b, uint32(s.terrainBoundary.order>>32))
	}
	writeTerrainBoundary(&b, s.terrainBoundary)
	if s.nativePoints != nil || s.waterResources != nil || s.cliffUniverse != (AssetKey{}) {
		b.WriteString("native/water/cliff-prefix/1")
		waterKey(&b, nativePointsKey(s.nativePoints))
		if s.nativePoints != nil {
			i := s.nativePoints.Info()
			b.Write(i.SourceSHA[:])
			b.Write(i.InitializationKey[:])
		}
		for _, k := range []AssetKey{s.info.NativePointsKey, s.info.WaterPreparedCatalog, s.info.WaterCatalog, s.info.CliffPaletteKey, s.info.CliffCatalogKey, s.info.CliffResourceUniverse, s.cliffUniverse} {
			waterKey(&b, k)
		}
		if s.info.WaterCreated {
			waterWord(&b, 1)
		} else {
			waterWord(&b, 0)
		}
	}
	if s.state != nil && s.state.SpecialRuntime() != nil || s.info.SpecialRuntimeKey != (AssetKey{}) || s.info.SpecialAuthorKey != (AssetKey{}) {
		b.WriteString("special/runtime-canonical/1")
		waterKey(&b, s.info.SpecialRuntimeKey)
		waterKey(&b, s.info.SpecialAuthorKey)
		runtime, author := specialStateKeys(s.state)
		waterKey(&b, runtime)
		waterKey(&b, author)
	}
	if s.terrainBoundary.mode == 2 {
		b.Write(s.waterCatalog[:])
		waterWord(&b, uint32(len(s.waterBody)))
		for _, c := range s.waterBody {
			waterRecoveryBytes(&b, c)
		}
	}
	if s.materials != nil {
		b.WriteString("materials/1")
		b.Write(s.materials.PaletteKey[:])
		for _, id := range s.materials.GroundIDs {
			b.Write(id[:])
		}
		if s.materials.Universe != nil {
			k := s.materials.Universe.Info().Key
			b.Write(k[:])
		}
		for _, binding := range s.materials.Bindings {
			waterWord(&b, binding.Ground.TileID)
			b.Write(binding.Ground.Texture[:])
			waterWord(&b, binding.Ground.Columns)
			waterWord(&b, binding.Ground.SourceMip)
			b.Write(binding.ObjectKey[:])
			b.Write(binding.SourceKey[:])
			b.Write(binding.ProfileKey[:])
		}
	}
	waterWord(&b, uint32(len(s.info.DocID)))
	b.WriteString(s.info.DocID)
	waterWord(&b, uint32(s.info.Revision))
	waterWord(&b, uint32(s.info.Revision>>32))
	for _, k := range []AssetKey{s.info.CatalogHash, s.info.LayoutKey, s.info.StateKey} {
		b.Write(k[:])
	}
	if s.groundBound {
		waterWord(&b, 1)
	} else {
		waterWord(&b, 0)
	}
	waterWord(&b, uint32(s.groundMin))
	waterWord(&b, uint32(len(s.points)))
	for _, p := range s.points {
		b.Write(p[:])
	}
	if s.state != nil {
		info := s.state.Info()
		b.Write(info.Key[:])
		b.Write(info.DerivedKey[:])
		b.Write(info.GroundStamp.SourceSHA[:])
	}
	if s.blight != nil {
		waterWord(&b, 1)
		if s.blight.State == nil || s.blight.Definition == nil {
			b.WriteString("荒芜checkpoint正文缺失")
			return AssetKey(sha256.Sum256(b.Bytes()))
		}
		info := s.blight.State.Info()
		definition := s.blight.Definition.Info()
		b.Write(info.Key[:])
		b.Write(info.DerivedKey[:])
		b.Write(info.SurfaceKey[:])
		b.Write(definition.Key[:])
		key, err := BlightResourceKey(s.blight.Texture, s.blight.Outcome, s.blight.Extended, s.blight.Profile)
		if err != nil {
			b.WriteString("荒芜checkpoint资源无效")
		} else {
			b.Write(key[:])
		}
	} else {
		waterWord(&b, 0)
	}
	return AssetKey(sha256.Sum256(b.Bytes()))
}

func newCliffCheckpoint(doc string, rev uint64, catalog AssetKey, state *cliff.State, points [][7]byte, ground *water.GroundDefinition, blights ...*BlightSource) (*CliffRecoveryState, error) {
	bound, minLayer, err := groundRuleIdentity(ground)
	if err != nil {
		return nil, err
	}
	info := state.Info()
	out := &CliffRecoveryState{info: CliffRecoveryInfo{DocID: doc, Revision: rev, CatalogHash: catalog, LayoutKey: AssetKey(info.LayoutKey), StateKey: AssetKey(info.Key)}, state: state.Clone(), points: append([][7]byte(nil), points...), groundBound: bound, groundMin: minLayer}
	out.info.SpecialRuntimeKey, out.info.SpecialAuthorKey = specialStateKeys(out.state)
	if state.TopologyCatalogKey() != (cliff.Key{}) {
		out.terrainBoundary.mode = 1
	}
	if len(blights) > 0 && blights[0] != nil {
		source := *blights[0]
		if source.State == nil || source.Definition == nil || source.State.Info().SurfaceKey != info.Key || source.State.Info().GroundStamp != info.GroundStamp {
			return nil, fmt.Errorf("%w：荒芜checkpoint不是同base", ErrConflict)
		}
		source.State = source.State.Clone()
		out.blight = &source
	}
	out.info.Integrity = cliffRecoveryIntegrity(out)
	return out, nil
}

// 在复制7B、完整表或水执行体之前合并同一实例、候选副本和完整性临时编码上限。
func checkCliffCheckpointBudget(state *cliff.State, source *BlightSource, count int, materials *TerrainMaterialState, bodies []*waterChunk) error {
	var extra blight.Cost
	if source != nil && source.State != nil {
		extra = source.State.Cost()
	}
	total, e := jointTerrainInstanceBytes(state.Cost(), extra)
	if state.Scheduled() {
		// 暖执行根保其真实缓存；这里不把全图GEOS导出/转换假作checkpoint自有正文。
		var root terrainByteBudget
		root.add(state.Cost().OwnedBytes, 1)
		root.add(extra.OwnedBytes, 1)
		total, e = root.bytes, root.check("checkpoint真实已执行根")
	}
	if e != nil {
		return e
	}
	add := func(n uint64) error {
		if n > cliff.InstanceBudgetBytes || total > cliff.InstanceBudgetBytes-n {
			return fmt.Errorf("%w：checkpoint作者/完整表/水缓存副本联合预算", ErrUnsupported)
		}
		total += n
		return nil
	}
	if e = add(uint64(count) * 21); e != nil {
		return e
	}
	if native := state.NativePoints(); native != nil {
		if e = add(native.Info().OwnedBytes); e != nil {
			return e
		}
	}
	if materials != nil {
		if e = add(uint64(len(materials.GroundIDs))*8 + uint64(len(materials.Bindings))*uint64(unsafe.Sizeof(TopologyGroundBinding{}))*2); e != nil {
			return e
		}
	}
	for _, c := range bodies {
		n := waterBodyBytes(c)
		for i := 0; i < 3; i++ {
			if e = add(n); e != nil {
				return e
			}
		}
	}
	return nil
}

func NewCliffRecoveryState(input InitialScene) (*CliffRecoveryState, error) {
	if input.DocID == "" || input.Revision == 0 {
		return nil, ErrInvalidInput
	}
	if input.TerrainMaterials != nil {
		q, err := QuoteColdTerrainRecovery(input)
		if err != nil {
			return nil, err
		}
		var base terrainByteBudget
		base.add(input.Cliffs.State.Cost().OwnedBytes, 1)
		base.add(input.Blight.State.Cost().OwnedBytes, 1)
		base.add(q.RecoveryPeakBytes, 1)
		if err = base.check("冷根与三CP构造额外峰值"); err != nil {
			return nil, err
		}
	}
	state, ground, catalog, err := prepareTerrainState(input)
	if err != nil {
		return nil, err
	}
	extra, err := prepareBlightState(input, state, ground)
	if err != nil {
		return nil, err
	}
	var source *BlightSource
	if input.Blight != nil {
		owned := *input.Blight
		owned.State = extra
		source = &owned
	}
	if input.TerrainMaterials != nil {
		if input.Water != nil {
			for _, c := range state.ScheduleChunks() {
				if c.Flags&2 != 0 || c.CachePresent {
					return nil, fmt.Errorf("%w：已执行水缓存只能从真实Renderer导出", ErrConflict)
				}
			}
		}
		if err = checkCliffCheckpointBudget(state, source, len(input.Terrain.Points), input.TerrainMaterials, nil); err != nil {
			return nil, err
		}
	}
	out, err := newCliffCheckpoint(input.DocID, input.Revision, catalog, state, input.Terrain.Points, ground, source)
	if err != nil {
		return nil, err
	}
	out.terrainBoundary, err = terrainRecoveryFinal(input)
	if err != nil {
		return nil, err
	}
	binding, err := terrainWaterResources(input)
	if err != nil {
		return nil, err
	}
	var universe, active AssetKey
	if input.Cliffs != nil && input.Cliffs.ResourceUniverseKey != (AssetKey{}) {
		universe, err = cliffCatalogBase(input.Cliffs, state, ground)
		if err != nil {
			return nil, err
		}
	}
	if input.Water != nil {
		active, err = WaterCatalogHash(*input.Water)
		if err != nil {
			return nil, err
		}
	}
	out.bindRuntimeIdentity(input.NativePoints, binding, universe, input.Water != nil, active)
	if input.TerrainMaterials != nil {
		if _, err = prepareTerrainMaterials(input, state); err != nil {
			return nil, err
		}
		out.materials = ownTerrainMaterialState(input.TerrainMaterials)
		if input.Water != nil {
			out.waterCatalog, err = WaterCatalogHash(*input.Water)
			if err != nil {
				return nil, err
			}
		}
	}
	out.info.Integrity = cliffRecoveryIntegrity(out)
	return out, nil
}

func (r *Renderer) ExportCliffRecoveryState() (*CliffRecoveryState, error) {
	r.mu.Lock()
	closed := r.closed
	r.mu.Unlock()
	if closed {
		return nil, ErrClosed
	}
	if r.scene == nil {
		return nil, ErrNotOpen
	}
	if r.scene.terrainMaterials != nil {
		q, err := r.QuoteTerrainRecovery()
		if err != nil {
			return nil, err
		}
		if err = r.checkTerrainOwnerBudget(q.TerrainOwnedBytes, q.RecoveryPeakBytes); err != nil {
			return nil, err
		}
	}
	s := r.scene
	var source *BlightSource
	if s.blight != nil {
		source = &s.blight.source
	}
	if s.terrainMaterials != nil {
		var bodies []*waterChunk
		if s.water != nil {
			bodies = s.water.chunks
		}
		if err := checkCliffCheckpointBudget(s.terrain.state, source, len(s.terrain.source.Points), &s.terrainMaterials.state, bodies); err != nil {
			return nil, err
		}
	}
	out, err := newCliffCheckpoint(s.docID, s.revision, s.terrain.catalog, s.terrain.state, s.terrain.source.Points, s.terrain.groundDefinition, source)
	if err != nil {
		return nil, err
	}
	out.terrainBoundary = s.terrainBoundary
	var active AssetKey
	if s.water != nil {
		active = s.water.catalog
	}
	out.bindRuntimeIdentity(s.terrain.native, s.waterResources, s.terrain.cliffUniverse, s.water != nil, active)
	if s.terrainMaterials != nil {
		out.materials = ownTerrainMaterialState(&s.terrainMaterials.state)
	}
	if s.terrainMaterials != nil && s.water != nil {
		out.waterBody = make([]*waterChunk, len(s.water.chunks))
		for i, c := range s.water.chunks {
			out.waterBody[i] = copyWaterChunk(c, true, true)
		}
		out.waterCatalog = s.water.catalog
	}
	out.info.Integrity = cliffRecoveryIntegrity(out)
	return out, nil
}

func restoreCliffState(input InitialScene, fresh *cliff.State, ground *water.GroundDefinition, catalog AssetKey) (*cliff.State, error) {
	cp := input.CliffRecovery
	binding, err := terrainWaterResources(input)
	if err != nil {
		return nil, err
	}
	var prepared AssetKey
	if binding != nil {
		prepared = binding.info.CatalogHash
	}
	bound, minLayer, err := groundRuleIdentity(ground)
	if err != nil {
		return nil, err
	}
	catalogMatches := cp != nil && cp.info.CatalogHash == catalog
	if cp != nil && cp.state != nil && input.Cliffs != nil && input.Cliffs.ResourceUniverseKey != (AssetKey{}) {
		base, e := cliffCatalogBase(input.Cliffs, fresh, ground)
		if e != nil {
			return nil, e
		}
		catalogMatches = cp.cliffUniverse == base && cp.info.CliffResourceUniverse == input.Cliffs.ResourceUniverseKey && cp.info.CatalogHash == cliffPrefixCatalogKey(base, cp.state.TopologyCatalogKey())
	}
	if cp == nil || cp.state == nil || cp.info.DocID != input.DocID || cp.info.Revision == 0 || cp.info.Revision > input.Revision || !catalogMatches || cp.info.LayoutKey != AssetKey(fresh.Info().LayoutKey) || cp.info.StateKey != AssetKey(cp.state.Info().Key) || cp.info.Integrity != cliffRecoveryIntegrity(cp) || cp.groundBound != bound || cp.groundMin != minLayer || len(cp.points) != len(input.Terrain.Points) || cp.state.Info().GroundStamp.SourceSHA != fresh.Info().GroundStamp.SourceSHA || cp.info.NativePointsKey != nativePointsKey(cp.nativePoints) || cp.info.WaterPreparedCatalog != prepared {
		return nil, fmt.Errorf("%w：崖坡checkpoint目录/布局/规则/正文身份", ErrConflict)
	}
	actualRuntime, actualAuthor := specialStateKeys(cp.state)
	if cp.info.SpecialRuntimeKey != actualRuntime || cp.info.SpecialAuthorKey != actualAuthor {
		return nil, fmt.Errorf("%w：special checkpoint两键不是实际强根", ErrConflict)
	}
	if input.FixedShadowState != nil && input.FixedShadowState.Revision != cp.info.Revision || input.ModelRecovery != nil && input.ModelRecovery.Info().Revision != cp.info.Revision {
		return nil, fmt.Errorf("%w：三checkpoint不在同base", ErrConflict)
	}
	if (input.FixedShadowState != nil || input.ModelRecovery != nil) && !reflect.DeepEqual(input.PendingCliffChanges, input.PendingShadowChanges) {
		return nil, fmt.Errorf("%w：三域恢复不是同一完整有序tail", ErrConflict)
	}
	points := append([][7]byte(nil), cp.points...)
	native := cp.nativePoints
	created := cp.info.WaterCreated
	state := cp.state.Clone()
	rev := cp.info.Revision
	boundary, err := terrainRecoveryBase(input)
	if err != nil {
		return nil, err
	}
	var extra *blight.State
	if cp.blight != nil {
		extra = cp.blight.State
	}
	var materials *terrainMaterialData
	if boundary.mode == 2 {
		if cp.materials == nil || input.TerrainMaterials == nil || cp.materials.Universe == nil || input.TerrainMaterials.Universe == nil || cp.materials.Universe.Info() != input.TerrainMaterials.Universe.Info() || !reflect.DeepEqual(cp.materials.Bindings, input.TerrainMaterials.Bindings) {
			return nil, fmt.Errorf("%w：checkpoint材质目录/来源不同", ErrConflict)
		}
		base := input
		base.Terrain = input.Terrain
		base.Terrain.Points = cp.points
		base.Terrain.GroundTiles = make([]uint32, len(cp.materials.GroundIDs))
		for i, id := range cp.materials.GroundIDs {
			base.Terrain.GroundTiles[i] = binary.LittleEndian.Uint32(id[:])
		}
		base.TerrainMaterials = cp.materials
		materials, err = prepareTerrainMaterials(base, state)
		if err != nil {
			return nil, err
		}
	}
	for _, delta := range input.PendingCliffChanges {
		afterNative, e := nativeAfterChange(delta, native)
		if e != nil {
			return nil, e
		}
		if e = validateNativeNet(delta.Terrain, native, afterNative); e != nil {
			return nil, e
		}
		if _, e = validateSpecialTerrainPlan(delta.TerrainPlan, state, cp.info.CliffResourceUniverse); e != nil {
			return nil, e
		}
		if e = validateCliffPrefixPlan(delta.TerrainPlan, state, cp.info.CliffResourceUniverse); e != nil {
			return nil, e
		}
		if e = validateTerrainBatch(delta.TerrainPlan, state, extra, native, cp.info.CliffResourceUniverse); e != nil {
			return nil, e
		}
		created, e = planWaterCreated(delta.TerrainPlan, created)
		if e != nil {
			return nil, e
		}
		if delta.TerrainPlan != nil {
			if e := validateTerrainBudgetBefore(delta.TerrainPlan, state, extra); e != nil {
				return nil, e
			}
		}
		boundary, err = validateTerrainEvent(delta, input.DocID, rev, boundary)
		if err != nil {
			return nil, fmt.Errorf("崖坡恢复tail边界：%w", err)
		}
		patch := make(map[uint32][7]byte, len(delta.Terrain))
		changes := make([]cliff.PointChange, len(delta.Terrain))
		for i, p := range delta.Terrain {
			if uint64(p.Index) >= uint64(len(points)) || native == nil && points[p.Index] != p.Before {
				return nil, fmt.Errorf("%w：崖坡tail旧7B", ErrConflict)
			}
			if _, ok := patch[p.Index]; ok {
				return nil, fmt.Errorf("%w：崖坡tail重复点", ErrInvalidInput)
			}
			patch[p.Index] = p.After
			changes[i] = cliff.PointChange{Index: cliff.PointID(p.Index), Before: p.Before, After: p.After}
		}
		if delta.TerrainChanges != 0 && delta.TerrainChanges != actualTerrainKind(delta.Terrain) {
			return nil, fmt.Errorf("%w：崖坡tail净证类型", ErrInvalidInput)
		}
		terrain := input.Terrain
		terrain.Points = points
		if materials != nil {
			terrain.GroundTiles = make([]uint32, len(materials.state.GroundIDs))
			for i, id := range materials.state.GroundIDs {
				terrain.GroundTiles[i] = binary.LittleEndian.Uint32(id[:])
			}
		}
		if delta.TerrainPlan != nil {
			if err := validateTerrainPlanStates(delta, state, extra, terrain, patch, ground, afterNative); err != nil {
				return nil, err
			}
			if materials != nil {
				materials, err = materials.plan(delta, delta.TerrainPlan.AfterSurface())
				if err != nil {
					return nil, err
				}
			}
			state, extra = delta.TerrainPlan.AfterSurface(), delta.TerrainPlan.AfterBlight()
			native = afterNative
			for at, value := range patch {
				points[at] = value
			}
			rev = delta.Revision
			continue
		}
		stamp := state.Info().GroundStamp
		next := stamp
		next.Revision = delta.Revision
		update := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, View: terrainGroundView(terrain, patch, afterNative), Ground: ground}, Next: next, Changes: changes, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
		cost, e := cliff.EstimateHeightUpdate(state, update)
		if e != nil {
			return nil, e
		}
		update.Limits, e = checkedCliffLimits(cost)
		if e != nil {
			return nil, e
		}
		result, e := cliff.HeightUpdate(state, update)
		if e != nil {
			return nil, e
		}
		state = result.Next
		native = afterNative
		for at, p := range patch {
			points[at] = p
		}
		rev = delta.Revision
	}
	if rev != input.Revision {
		return nil, fmt.Errorf("%w：崖坡tail没有到达作者终点", ErrConflict)
	}
	if nativePointsKey(native) != nativePointsKey(input.NativePoints) || created != (input.Water != nil) {
		return nil, fmt.Errorf("%w：Native/暖Created恢复未到同体终点", ErrConflict)
	}
	finalRuntime, finalAuthor := specialStateKeys(state)
	expectedRuntime, expectedAuthor := specialStateKeys(fresh)
	if finalRuntime != expectedRuntime || finalAuthor != expectedAuthor {
		return nil, fmt.Errorf("%w：special恢复未到同Doc真实动态终点", ErrConflict)
	}
	finalCatalog, e := cliffCatalogKey(input.Cliffs, state, ground)
	if e != nil || finalCatalog != catalog {
		return nil, fmt.Errorf("%w：Cliff前缀恢复未到最终目录", ErrConflict)
	}
	if materials != nil && (materials.state.PaletteKey != input.TerrainMaterials.PaletteKey || !reflect.DeepEqual(materials.state.GroundIDs, input.TerrainMaterials.GroundIDs) || !sameTerrainGroundIDs(materials.state.GroundIDs, groundIDs(input.Terrain))) {
		return nil, fmt.Errorf("%w：恢复终点完整作者材质表不同", ErrConflict)
	}
	for i, p := range points {
		if native != nil {
			break
		}
		if p != input.Terrain.Points[i] {
			return nil, fmt.Errorf("%w：崖坡恢复终点7B不同 %d", ErrConflict, i)
		}
	}
	if _, err = cliffInstanceBytes(state.Cost()); err != nil {
		return nil, err
	}
	return state, nil
}

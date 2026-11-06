package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"reflect"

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

// 读取已接纳根的身份；不扫描CPU/GPU正文或预估恢复内存。
func (r *Renderer) QuoteTerrainRecovery() (TerrainRecoveryQuote, error) {
	id, err := r.terrainBudgetIdentity()
	if err != nil {
		return TerrainRecoveryQuote{}, err
	}
	if r.scene.shade == nil {
		return TerrainRecoveryQuote{}, ErrConflict
	}
	return TerrainRecoveryQuote{Identity: id}, nil
}

// 冷入口只校验初根与绑定身份，不建立内存报价。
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
	if input.Terrain.Width < 2 || input.Terrain.Height < 2 {
		return TerrainRecoveryQuote{}, ErrInvalidInput
	}
	for _, m := range input.Models {
		if m.Definition == nil && m.PRE2 == nil && m.Ribbon == nil && m.Attachments == nil && m.PREM == nil && (m.NodeDomain != mdx.ClassicNodeGameArithmetic || (m.Events == nil || m.Events.Info().VisualCount == 0) && (m.Lights == nil || m.Lights.Info().LightCount == 0)) {
			return TerrainRecoveryQuote{}, ErrInvalidInput
		}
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

func NewCliffRecoveryState(input InitialScene) (*CliffRecoveryState, error) {
	if input.DocID == "" || input.Revision == 0 {
		return nil, ErrInvalidInput
	}
	if input.TerrainMaterials != nil {
		_, err := QuoteColdTerrainRecovery(input)
		if err != nil {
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
	s := r.scene
	var source *BlightSource
	if s.blight != nil {
		source = &s.blight.source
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
	return state, nil
}

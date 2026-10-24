package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"reflect"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 仅低频checkpoint拥有完整base7B；A常驻State不持第二套可写作者正文。
type CliffRecoveryState struct {
	info            CliffRecoveryInfo
	state           *cliff.State
	points          [][7]byte
	groundBound     bool
	groundMin       int32
	blight          *BlightSource
	terrainBoundary terrainBoundary
	materials       *TerrainMaterialState
	waterBody       []*waterChunk
	waterCatalog    AssetKey
}

func (s *CliffRecoveryState) Info() CliffRecoveryInfo {
	if s == nil {
		return CliffRecoveryInfo{}
	}
	return s.info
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
	bound, minLayer, err := groundRuleIdentity(ground)
	if err != nil {
		return nil, err
	}
	if cp == nil || cp.state == nil || cp.info.DocID != input.DocID || cp.info.Revision == 0 || cp.info.Revision > input.Revision || cp.info.CatalogHash != catalog || cp.info.LayoutKey != AssetKey(fresh.Info().LayoutKey) || cp.info.StateKey != AssetKey(cp.state.Info().Key) || cp.info.Integrity != cliffRecoveryIntegrity(cp) || cp.groundBound != bound || cp.groundMin != minLayer || len(cp.points) != len(input.Terrain.Points) || cp.state.Info().GroundStamp.SourceSHA != fresh.Info().GroundStamp.SourceSHA {
		return nil, fmt.Errorf("%w：崖坡checkpoint目录/布局/规则/正文身份", ErrConflict)
	}
	if input.FixedShadowState != nil && input.FixedShadowState.Revision != cp.info.Revision || input.ModelRecovery != nil && input.ModelRecovery.Info().Revision != cp.info.Revision {
		return nil, fmt.Errorf("%w：三checkpoint不在同base", ErrConflict)
	}
	if (input.FixedShadowState != nil || input.ModelRecovery != nil) && !reflect.DeepEqual(input.PendingCliffChanges, input.PendingShadowChanges) {
		return nil, fmt.Errorf("%w：三域恢复不是同一完整有序tail", ErrConflict)
	}
	points := append([][7]byte(nil), cp.points...)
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
		boundary, err = validateTerrainEvent(delta, input.DocID, rev, boundary)
		if err != nil {
			return nil, fmt.Errorf("崖坡恢复tail边界：%w", err)
		}
		patch := make(map[uint32][7]byte, len(delta.Terrain))
		changes := make([]cliff.PointChange, len(delta.Terrain))
		for i, p := range delta.Terrain {
			if uint64(p.Index) >= uint64(len(points)) || points[p.Index] != p.Before {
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
			if err := validateTerrainPlanStates(delta, state, extra, terrain, patch, ground); err != nil {
				return nil, err
			}
			if materials != nil {
				materials, err = materials.plan(delta, delta.TerrainPlan.AfterSurface())
				if err != nil {
					return nil, err
				}
			}
			state, extra = delta.TerrainPlan.AfterSurface(), delta.TerrainPlan.AfterBlight()
			for at, value := range patch {
				points[at] = value
			}
			rev = delta.Revision
			continue
		}
		stamp := state.Info().GroundStamp
		next := stamp
		next.Revision = delta.Revision
		update := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, View: terrainGroundView(terrain, patch), Ground: ground}, Next: next, Changes: changes, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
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
		for at, p := range patch {
			points[at] = p
		}
		rev = delta.Revision
	}
	if rev != input.Revision {
		return nil, fmt.Errorf("%w：崖坡tail没有到达作者终点", ErrConflict)
	}
	if materials != nil && (materials.state.PaletteKey != input.TerrainMaterials.PaletteKey || !reflect.DeepEqual(materials.state.GroundIDs, input.TerrainMaterials.GroundIDs) || !sameTerrainGroundIDs(materials.state.GroundIDs, groundIDs(input.Terrain))) {
		return nil, fmt.Errorf("%w：恢复终点完整作者材质表不同", ErrConflict)
	}
	for i, p := range points {
		if p != input.Terrain.Points[i] {
			return nil, fmt.Errorf("%w：崖坡恢复终点7B不同 %d", ErrConflict, i)
		}
	}
	if _, err = cliffInstanceBytes(state.Cost()); err != nil {
		return nil, err
	}
	return state, nil
}

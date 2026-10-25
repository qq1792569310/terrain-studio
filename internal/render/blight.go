package render

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"sort"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// R6的共享Surface正文只在原账计一次；R7 Cost仅含其独有派生正文。
func jointTerrainInstanceBytes(surface cliff.Cost, extra blight.Cost) (uint64, error) {
	total, err := cliffInstanceBytes(surface)
	if err != nil {
		return 0, err
	}
	for _, term := range [][2]uint64{{extra.OwnedBytes, 1}, {extra.ExportBytes, 1}, {extra.VertexCount, 108}, {extra.IndexCount, 4}} {
		if term[0] > math.MaxUint64/term[1] || total > math.MaxUint64-term[0]*term[1] {
			return 0, fmt.Errorf("%w：R6/R7联合实例声明乘加溢出", ErrInvalidInput)
		}
		total += term[0] * term[1]
	}
	if total > cliff.InstanceBudgetBytes {
		return 0, fmt.Errorf("%w：R6/R7联合实例声明%d超过%d", ErrUnsupported, total, cliff.InstanceBudgetBytes)
	}
	return total, nil
}

func blightLimits(t TerrainSource) blight.Limits {
	return blight.Limits{MaxPoints: uint64(t.Width) * uint64(t.Height), MaxQuads: uint64(t.Width-1) * uint64(t.Height-1), MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
}

// 估算后收紧A的实际物化上限；不能把两个独立512MiB闸门当联合预算。
func checkedBlightLimits(t TerrainSource, surface cliff.Cost, extra blight.Cost) (blight.Limits, error) {
	total, err := jointTerrainInstanceBytes(surface, extra)
	if err != nil {
		return blight.Limits{}, err
	}
	l := blightLimits(t)
	l.MaxOwnedBytes = cliff.InstanceBudgetBytes - (total - extra.OwnedBytes)
	l.MaxExportBytes = cliff.InstanceBudgetBytes - (total - extra.ExportBytes)
	return l, nil
}

func validateBlightSource(input InitialScene) error {
	source := input.Blight
	if source == nil {
		if input.CliffRecovery != nil && input.CliffRecovery.blight != nil {
			return fmt.Errorf("%w：恢复输入丢失已准备荒芜域", ErrConflict)
		}
		return nil
	}
	if input.Cliffs == nil || input.Cliffs.State == nil || source.Definition == nil || source.State == nil || source.Profile.Ground != input.GroundProfile {
		return fmt.Errorf("%w：荒芜缺真实R6/Definition/State或同scene质量", ErrInvalidInput)
	}
	key, err := BlightResourceKey(source.Texture, source.Outcome, source.Extended, source.Profile)
	if err != nil {
		return err
	}
	definition := source.Definition.Info()
	if definition.ResourceKey != key || definition.Extended != source.Extended || definition.UVQualityCache != input.GroundProfile.UVQualityCache || source.State.Info().DefinitionKey != definition.Key {
		return fmt.Errorf("%w：荒芜Definition与实际资源/profile不同", ErrConflict)
	}
	info, base := source.State.Info(), input.Cliffs.State.Info()
	if info.SurfaceKey != base.Key || info.LayoutKey != base.LayoutKey || info.GroundStamp != base.GroundStamp {
		return fmt.Errorf("%w：冷资源荒芜State与其R6源不在同一base", ErrConflict)
	}
	found := false
	for _, asset := range input.Textures {
		if asset.Key != source.Texture.Texture {
			continue
		}
		if found || asset.Sampling != SamplingNativeBlight || asset.NativeSamplerFlags != source.Texture.NativeSamplerFlags {
			return fmt.Errorf("%w：荒芜真实纹理/独立采样域不唯一", ErrInvalidInput)
		}
		if _, err = blightSampler(asset); err != nil {
			return err
		}
		found = true
	}
	if !found {
		return fmt.Errorf("%w：荒芜真实纹理未登记", ErrInvalidInput)
	}
	if source.Outcome == BlightNativeNullFallback && source.Extended {
		return fmt.Errorf("%w：本批冷NULL mode必须显式false", ErrInvalidInput)
	}
	return nil
}

func prepareBlightState(input InitialScene, surface *cliff.State, ground *water.GroundDefinition) (*blight.State, error) {
	if err := validateBlightSource(input); err != nil {
		return nil, err
	}
	if input.Blight == nil {
		return nil, nil
	}
	if input.CliffRecovery != nil {
		return restoreBlightState(input, surface, ground)
	}
	source := input.Blight
	info := source.State.Info()
	if info.SurfaceKey != surface.Info().Key || info.LayoutKey != surface.Info().LayoutKey || info.GroundStamp != surface.Info().GroundStamp {
		return nil, fmt.Errorf("%w：荒芜State与canonical R6身份不同", ErrConflict)
	}
	cold := blight.ColdInput{Definition: source.Definition, Ground: cliff.GroundSnapshot{Stamp: surface.Info().GroundStamp, View: terrainGroundView(input.Terrain, nil, input.NativePoints), Ground: ground}, Surface: surface, Limits: blightLimits(input.Terrain)}
	estimate, compile := blight.EstimateCold, blight.CompileCold
	if surface.LogicalCold() {
		q := surface.ScheduleInfo()
		if q.Order != 0 || q.Tick != 0 || q.ResidentCount != 0 || q.ScopeKey != (cliff.Key{}) || surface.Info().SlotCount != 0 || source.State.Cost().QuadCount != 0 {
			return nil, fmt.Errorf("%w：已执行逻辑来源的荒芜必须从真实checkpoint和完整tail恢复", ErrConflict)
		}
		// 逻辑冷根只核紧凑作者页；实际维护前不得预建全图荒芜几何。
		estimate, compile = blight.EstimateLogicalCold, blight.CompileLogicalCold
	}
	cost, err := estimate(cold)
	if err != nil {
		return nil, err
	}
	cold.Limits, err = checkedBlightLimits(input.Terrain, surface.Cost(), cost)
	if err != nil {
		return nil, err
	}
	// 冷入口核C给出的不可变State来自同一canonical；暖路由完整checkpoint恢复。
	actual, err := compile(cold)
	if err != nil {
		return nil, err
	}
	if actual.Info() != info {
		return nil, fmt.Errorf("%w：冷荒芜正文与canonical/完整成本不同", ErrConflict)
	}
	return source.State.Clone(), nil
}

func sameBlightSource(a, b *BlightSource) bool {
	return a != nil && b != nil && a.Definition != nil && b.Definition != nil && a.Definition.Info() == b.Definition.Info() && a.Texture == b.Texture && a.Outcome == b.Outcome && a.Extended == b.Extended && a.Profile == b.Profile
}

func validateTerrainPlanStates(delta ChangeSet, surface *cliff.State, extra *blight.State, terrain TerrainSource, overlay map[uint32][7]byte, ground *water.GroundDefinition, native ...*water.NativePointView) error {
	p := delta.TerrainPlan
	if p == nil || surface == nil || extra == nil || surface.TopologyCatalogKey() == (cliff.Key{}) {
		return ErrConflict
	}
	i := p.Info()
	if i.BeforeBlightKey != extra.Info().Key || i.BeforeSurfaceKey != surface.Info().Key || !planBeforeCatalogMatches(p, surface) {
		return ErrConflict
	}
	if err := CheckTerrainPlanBudget(p); err != nil {
		return err
	}
	changes := make([]cliff.PointChange, len(delta.Terrain))
	for index, point := range delta.Terrain {
		changes[index] = cliff.PointChange{Index: cliff.PointID(point.Index), Before: point.Before, After: point.After}
	}
	stamp := surface.Info().GroundStamp
	next := stamp
	next.Revision = delta.Revision
	var after *water.NativePointView
	if len(native) != 0 {
		after = native[0]
	}
	after = planNativeAfter(p, after)
	in := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, View: terrainGroundView(terrain, overlay, after), Ground: ground}, Next: next, Changes: changes, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
	if err := p.Validate(surface, extra, in, surface.TopologyCatalogKey()); err != nil {
		return err
	}
	if p.AfterSurface() == nil || p.AfterBlight() == nil || p.AfterSurface().Info().Key != i.AfterSurfaceKey || p.AfterBlight().Info().Key != i.AfterBlightKey || p.AfterBlight().Info().SurfaceKey != p.AfterSurface().Info().Key {
		return ErrConflict
	}
	return nil
}

// 只在低频恢复沿原同base的R6逐笔产物重放；不能由最终7B重冷法线。
func restoreBlightState(input InitialScene, finalSurface *cliff.State, ground *water.GroundDefinition) (*blight.State, error) {
	cp := input.CliffRecovery
	if cp == nil || cp.blight == nil || !sameBlightSource(cp.blight, input.Blight) || cp.blight.State == nil || cp.info.Integrity != cliffRecoveryIntegrity(cp) {
		return nil, fmt.Errorf("%w：荒芜checkpoint完整性/目录/模式/profile不同", ErrConflict)
	}
	state, surface := cp.blight.State.Clone(), cp.state.Clone()
	if state.Info().GroundStamp != surface.Info().GroundStamp || state.Info().SurfaceKey != surface.Info().Key || state.Info().DefinitionKey != cp.blight.Definition.Info().Key {
		return nil, fmt.Errorf("%w：荒芜checkpoint不是同一R6 base", ErrConflict)
	}
	points := append([][7]byte(nil), cp.points...)
	native := cp.nativePoints
	boundary, err := terrainRecoveryBase(input)
	if err != nil {
		return nil, err
	}
	for _, delta := range input.PendingCliffChanges {
		afterNative, err := nativeAfterChange(delta, native)
		if err != nil {
			return nil, err
		}
		if err = validateNativeNet(delta.Terrain, native, afterNative); err != nil {
			return nil, err
		}
		terrain := input.Terrain
		terrain.Points = points
		patch := make(map[uint32][7]byte, len(delta.Terrain))
		changes := make([]cliff.PointChange, len(delta.Terrain))
		for i, p := range delta.Terrain {
			if uint64(p.Index) >= uint64(len(points)) || native == nil && points[p.Index] != p.Before || p.Before == p.After {
				return nil, fmt.Errorf("%w：荒芜tail完整7B净证", ErrConflict)
			}
			if _, ok := patch[p.Index]; ok {
				return nil, fmt.Errorf("%w：荒芜tail重复点", ErrInvalidInput)
			}
			patch[p.Index] = p.After
			changes[i] = cliff.PointChange{Index: cliff.PointID(p.Index), Before: p.Before, After: p.After}
		}
		stamp := surface.Info().GroundStamp
		boundary, err = validateTerrainEvent(delta, input.DocID, stamp.Revision, boundary)
		if err != nil {
			return nil, err
		}
		if delta.TerrainPlan != nil {
			if err := validateTerrainPlanStates(delta, surface, state, terrain, patch, ground, afterNative); err != nil {
				return nil, err
			}
			surface, state = delta.TerrainPlan.AfterSurface(), delta.TerrainPlan.AfterBlight()
			native = afterNative
			for at, value := range patch {
				points[at] = value
			}
			continue
		}
		if delta.DocID != input.DocID || delta.BaseRevision != stamp.Revision || delta.Revision != stamp.Revision+1 || delta.Revision == 0 {
			return nil, fmt.Errorf("%w：荒芜tail不连续", ErrConflict)
		}
		next := stamp
		next.Revision = delta.Revision
		before := cliff.GroundSnapshot{Stamp: stamp, View: terrainGroundView(terrain, patch, afterNative), Ground: ground}
		r6input := cliff.UpdateInput{Before: before, Next: next, Changes: changes, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
		r6cost, err := cliff.EstimateHeightUpdate(surface, r6input)
		if err != nil {
			return nil, err
		}
		r6input.Limits, err = checkedCliffLimits(r6cost)
		if err != nil {
			return nil, err
		}
		r6patch, err := cliff.HeightUpdate(surface, r6input)
		if err != nil {
			return nil, err
		}
		update := blight.UpdateInput{Before: before, Changes: changes, Surface: r6patch, Limits: blightLimits(terrain)}
		cost, err := blight.EstimateUpdate(state, update)
		if err != nil {
			return nil, err
		}
		update.Limits, err = checkedBlightLimits(terrain, r6cost, cost)
		if err != nil {
			return nil, err
		}
		result, err := blight.Update(state, update)
		if err != nil {
			return nil, err
		}
		state, surface = result.Next, r6patch.Next
		native = afterNative
		for at, p := range patch {
			points[at] = p
		}
	}
	if surface.Info().Key != finalSurface.Info().Key || state.Info().GroundStamp != finalSurface.Info().GroundStamp {
		return nil, fmt.Errorf("%w：荒芜tail未到同笔R6终点", ErrConflict)
	}
	if nativePointsKey(native) != nativePointsKey(input.NativePoints) {
		return nil, fmt.Errorf("%w：荒芜恢复Native终点不同", ErrConflict)
	}
	for i, p := range points {
		if native != nil {
			break
		}
		if p != input.Terrain.Points[i] {
			return nil, fmt.Errorf("%w：荒芜恢复终点7B不同%d", ErrConflict, i)
		}
	}
	if _, err := jointTerrainInstanceBytes(finalSurface.Cost(), state.Cost()); err != nil {
		return nil, err
	}
	return state, nil
}

func planBlightUpdate(s *sceneData, delta ChangeSet, overlay map[uint32][7]byte, surface cliff.HeightPatch, r6cost cliff.Cost, native ...*water.NativePointView) (blight.Patch, error) {
	if delta.TerrainPlan != nil {
		if s.blight == nil {
			return blight.Patch{}, ErrConflict
		}
		if err := validateTerrainPlanStates(delta, s.terrain.state, s.blight.source.State, s.terrain.source, overlay, s.terrain.groundDefinition, native...); err != nil {
			return blight.Patch{}, err
		}
		out := delta.TerrainPlan.BlightPatch()
		if out.Next == nil || out.Next.Info().Key != delta.TerrainPlan.Info().AfterBlightKey || out.Next.Info().SurfaceKey != surface.Next.Info().Key || out.Cost != delta.TerrainPlan.Info().BlightCost {
			return blight.Patch{}, ErrConflict
		}
		return out, nil
	}
	if s.blight == nil {
		return blight.Patch{}, nil
	}
	changes := make([]cliff.PointChange, len(delta.Terrain))
	for i, p := range delta.Terrain {
		changes[i] = cliff.PointChange{Index: cliff.PointID(p.Index), Before: p.Before, After: p.After}
	}
	var after *water.NativePointView
	if len(native) != 0 {
		after = native[0]
	}
	input := blight.UpdateInput{Before: cliff.GroundSnapshot{Stamp: s.terrain.stamp, View: terrainGroundView(s.terrain.source, overlay, after), Ground: s.terrain.groundDefinition}, Changes: changes, Surface: surface, Limits: blightLimits(s.terrain.source)}
	cost, err := blight.EstimateUpdate(s.blight.source.State, input)
	if err != nil {
		return blight.Patch{}, err
	}
	input.Limits, err = checkedBlightLimits(s.terrain.source, r6cost, cost)
	if err != nil {
		return blight.Patch{}, err
	}
	result, err := blight.Update(s.blight.source.State, input)
	if err == nil && result.Cost != cost {
		return blight.Patch{}, fmt.Errorf("%w：荒芜实际候选成本与预检不同", ErrConflict)
	}
	return result, err
}

func newBlights(source *BlightSource, state *blight.State, count int) *blightData {
	if source == nil {
		return nil
	}
	owned := *source
	owned.State = state.Clone()
	return &blightData{source: owned, chunks: make([]*blightChunkGPU, count)}
}

func (r *Renderer) prepareBlightChunks(data *blightData, next *blight.State, ids []cliff.ChunkID, r6cost cliff.Cost, cost blight.Cost, refs *[]rendering.SceneResourceRef) (*blightPatch, error) {
	if data == nil {
		return nil, nil
	}
	instance, err := jointTerrainInstanceBytes(r6cost, cost)
	if err != nil {
		return nil, err
	}
	chunks, err := next.ExportChunks(ids)
	if err != nil {
		return nil, err
	}
	out := &blightPatch{next: next, chunks: make(map[int]*blightChunkGPU, len(chunks)), stats: BlightUpdateStats{ExportBytes: cost.ExportBytes, InstanceBytes: instance}}
	for _, g := range chunks {
		i := int(g.Chunk)
		if i < 0 || i >= len(data.chunks) {
			return nil, fmt.Errorf("%w：荒芜chunk范围", ErrInvalidInput)
		}
		old := data.chunks[i]
		if old != nil && old.key == AssetKey(g.Key) && (!g.HasGeometry || old.geometry.Valid()) {
			out.chunks[i] = old
			if old.geometry.Valid() {
				out.stats.GeometryReused++
			}
			continue
		}
		c := &blightChunkGPU{index: i, key: AssetKey(g.Key)}
		if g.HasGeometry {
			if g.NativeClass != 0xfe || len(g.Position) != len(g.Records)*4 || len(g.Position) != len(g.Normal) || len(g.Position) != len(g.UV) || len(g.Indices) != len(g.Records)*6 || len(g.Indices) == 0 {
				return nil, fmt.Errorf("%w：荒芜独立几何shape/class", ErrInvalidInput)
			}
			vertices := make([]rendering.Vertex, len(g.Position))
			indices := make([]uint32, len(g.Indices))
			for j, p := range g.Position {
				vertices[j], err = cliffVertex(p, g.Normal[j], g.UV[j])
				if err != nil {
					return nil, err
				}
			}
			for j := 0; j < len(g.Indices); j += 3 {
				for k, at := range [3]uint16{g.Indices[j], g.Indices[j+2], g.Indices[j+1]} {
					if int(at) >= len(vertices) {
						return nil, fmt.Errorf("%w：荒芜索引越界", ErrInvalidInput)
					}
					indices[j+k] = uint32(at)
				}
			}
			for axis := 0; axis < 3; axis++ {
				if !finite(g.Bounds.Min[axis]) || !finite(g.Bounds.Max[axis]) || g.Bounds.Min[axis] > g.Bounds.Max[axis] {
					return nil, fmt.Errorf("%w：荒芜实际bounds", ErrInvalidInput)
				}
			}
			c.box.add([3]float32{g.Bounds.Min[0], g.Bounds.Min[2], g.Bounds.Min[1]})
			c.box.add([3]float32{g.Bounds.Max[0], g.Bounds.Max[2], g.Bounds.Max[1]})
			c.geometry, err = r.resources.CreateGeometry(fmt.Sprintf("v3/%d/blight/%d/%d", r.sceneID, i, r.nextGeometry), vertices, indices)
			if err != nil {
				return nil, err
			}
			r.nextGeometry++
			*refs = append(*refs, c.geometry)
			c.count = uint32(len(indices))
			out.stats.GeometryCreated++
			out.stats.ChangedChunks++
		} else {
			if g.NativeClass != 0xf0 || len(g.Position) != 0 || len(g.Normal) != 0 || len(g.UV) != 0 || len(g.Indices) != 0 || len(g.Records) != 0 {
				return nil, fmt.Errorf("%w：荒芜空批仍带几何", ErrInvalidInput)
			}
			if old != nil && old.geometry.Valid() {
				out.stats.RemovedChunks++
			}
		}
		if old != nil && old.geometry.Valid() {
			out.retire = append(out.retire, old.geometry)
			out.stats.GeometryRetired++
		}
		out.chunks[i] = c
	}
	return out, nil
}

func (p *blightPatch) commit(data *blightData) {
	if p == nil {
		return
	}
	for i, c := range p.chunks {
		data.chunks[i] = c
	}
	data.source.State = p.next
	data.instanceBytes = p.stats.InstanceBytes
	data.lastUpdate = p.stats
}

func blightChangedIDs(p blight.Patch) []cliff.ChunkID {
	ids := make([]cliff.ChunkID, 0, len(p.ChangedChunks)+len(p.RemovedChunks))
	ids = append(ids, p.ChangedChunks...)
	ids = append(ids, p.RemovedChunks...)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (r *Renderer) filterScheduledBlightFrame(f *classicFrame) {
	if r.scene.terrainMaterials == nil || f.blight == nil {
		return
	}
	b, bf := r.scene.blight, f.blight
	bf.stats.Draws, bf.stats.Quads = 0, 0
	var key bytes.Buffer
	key.WriteString("v3/scheduled-blight-frame/1\x00")
	key.Write(bf.hash[:])
	writeTerrainBoundary(&key, r.scene.terrainBoundary)
	for i, c := range b.chunks {
		bf.visible[i] = r.terrainResident(i)
		bf.draws[i] = nil
		if !bf.visible[i] || !r.scene.terrainMaterials.cache[i] || !r.scene.environment.ShowBlight || c == nil || !c.geometry.Valid() || c.count == 0 {
			continue
		}
		bf.draws[i] = c
		bf.stats.Draws++
		bf.stats.Quads += uint64(c.count / 6)
		waterWord(&key, uint32(i))
		key.Write(c.key[:])
		waterWord(&key, c.count)
	}
	bf.hash = AssetKey(sha256.Sum256(key.Bytes()))
}

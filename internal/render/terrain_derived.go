package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"sort"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func legacyGroundSHA(s TerrainSource) [32]byte {
	var b bytes.Buffer
	b.WriteString("v3/legacy-ground/v1\x00")
	waterWord(&b, s.Width)
	waterWord(&b, s.Height)
	for _, n := range s.Center {
		waterFloat(&b, n)
	}
	waterWord(&b, uint32(len(s.GroundTiles)))
	for _, id := range s.GroundTiles {
		waterWord(&b, id)
	}
	for _, p := range s.Points {
		b.Write(p[:])
	}
	return sha256.Sum256(b.Bytes())
}

func groundRuleIdentity(d *water.GroundDefinition) (bool, int32, error) {
	if d == nil {
		return false, 0, nil
	}
	n, err := d.InitialMinLayer()
	return true, n, err
}

func terrainGroundView(s TerrainSource, patch map[uint32][7]byte) water.GroundView {
	return water.GroundView{Width: s.Width, Height: s.Height, Points: s.Points, Patch: patch, Deformation: water.GroundDeformationInactive}
}

func groundIDs(s TerrainSource) []cliff.FourCC {
	out := make([]cliff.FourCC, len(s.GroundTiles))
	for i, id := range s.GroundTiles {
		binary.LittleEndian.PutUint32(out[i][:], id)
	}
	return out
}

func cliffInstanceBytes(c cliff.Cost) (uint64, error) {
	total := uint64(0)
	add := func(n, m uint64) error {
		if n > math.MaxUint64/m || total > math.MaxUint64-n*m {
			return fmt.Errorf("%w：崖坡声明预算乘加溢出", ErrInvalidInput)
		}
		total += n * m
		return nil
	}
	for _, v := range []uint64{c.OwnedBytes, c.ExportBytes} {
		if err := add(v, 1); err != nil {
			return 0, err
		}
	}
	for _, v := range []uint64{c.LayerVertexCount, c.ReceiverVertexCount, c.NormalLineVertexCount} {
		if err := add(v, 108); err != nil {
			return 0, err
		}
	}
	for _, v := range []uint64{c.IndexCount, c.ReceiverIndexCount, c.NormalLineIndexCount} {
		if err := add(v, 4); err != nil {
			return 0, err
		}
	}
	if total > cliff.InstanceBudgetBytes {
		return 0, fmt.Errorf("%w：崖坡完整实例声明%d超过%d", ErrUnsupported, total, cliff.InstanceBudgetBytes)
	}
	return total, nil
}

func checkedCliffLimits(c cliff.Cost) (cliff.Limits, error) {
	total, err := cliffInstanceBytes(c)
	if err != nil {
		return cliff.Limits{}, err
	}
	return cliff.Limits{MaxOwnedBytes: max(uint64(1), cliff.InstanceBudgetBytes-(total-c.OwnedBytes)), MaxExportBytes: max(uint64(1), cliff.InstanceBudgetBytes-(total-c.ExportBytes))}, nil
}

func cliffCatalogKey(source *CliffSource, state *cliff.State, ground *water.GroundDefinition) (AssetKey, error) {
	bound, minLayer, err := groundRuleIdentity(ground)
	if err != nil {
		return AssetKey{}, err
	}
	var b bytes.Buffer
	b.WriteString("v3/cliff-catalog/v1\x00")
	info := state.Info()
	b.Write(info.LayoutKey[:])
	b.Write(info.SelectionKey[:])
	b.Write(info.ResourceKey[:])
	if bound {
		waterWord(&b, 1)
	} else {
		waterWord(&b, 0)
	}
	waterWord(&b, uint32(minLayer))
	if source == nil {
		b.Write(info.GroundStamp.SourceSHA[:])
		return AssetKey(sha256.Sum256(b.Bytes())), nil
	}
	if source.Key == (AssetKey{}) {
		return AssetKey{}, fmt.Errorf("%w：崖坡冷目录身份为空", ErrInvalidInput)
	}
	b.Write(source.Key[:])
	waterWord(&b, uint32(source.ColdCatalogBytes))
	waterWord(&b, uint32(source.ColdCatalogBytes>>32))
	for _, v := range []uint32{uint32(source.Profile.Target), source.Profile.BaseFlags, source.Profile.MaterialARGB, uint32(source.Profile.Lighting)} {
		waterWord(&b, v)
	}
	waterWord(&b, uint32(len(source.Textures)))
	for _, t := range source.Textures {
		b.Write(t.ObjectKey[:])
		b.Write(t.Texture[:])
		waterWord(&b, t.NativeSamplerFlags)
		b.Write(t.SourceKey[:])
	}
	waterWord(&b, uint32(len(source.RuntimeGround)))
	if len(source.RuntimeGround) != len(source.RuntimeGroundObjects) {
		return AssetKey{}, fmt.Errorf("%w：runtime ground对象目录不同长", ErrInvalidInput)
	}
	for i, g := range source.RuntimeGround {
		waterWord(&b, g.TileID)
		b.Write(g.Texture[:])
		waterWord(&b, g.Columns)
		waterWord(&b, g.SourceMip)
		b.Write(source.RuntimeGroundObjects[i][:])
	}
	if source.GroundFallback != nil {
		waterWord(&b, 1)
		t := source.GroundFallback
		b.Write(t.ObjectKey[:])
		b.Write(t.Texture[:])
		waterWord(&b, t.NativeSamplerFlags)
		b.Write(t.SourceKey[:])
	} else {
		waterWord(&b, 0)
	}
	return AssetKey(sha256.Sum256(b.Bytes())), nil
}

// 冷准备和恢复只读验证；不把一次预检产生的retag候选作为作者或画面接纳。
func validateCliffGround(state *cliff.State, source TerrainSource, ground *water.GroundDefinition) error {
	stamp := state.Info().GroundStamp
	next := stamp
	if next.Revision < math.MaxUint64 {
		next.Revision++
	}
	_, err := cliff.EstimateHeightUpdate(state, cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, View: terrainGroundView(source, nil), Ground: ground}, Next: next, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
	return err
}

func prepareTerrainState(input InitialScene) (*cliff.State, *water.GroundDefinition, AssetKey, error) {
	var state *cliff.State
	var ground *water.GroundDefinition
	var err error
	if input.Cliffs != nil {
		// ColdCatalogBytes在R7仍是R6+荒芜的唯一联合目录声明。
		if input.Cliffs.State == nil {
			return nil, nil, AssetKey{}, fmt.Errorf("%w：崖坡State为空", ErrInvalidInput)
		}
		if input.Cliffs.ColdCatalogBytes == 0 || input.Cliffs.ColdCatalogBytes > cliff.CatalogBudgetBytes {
			return nil, nil, AssetKey{}, fmt.Errorf("%w：完整崖坡冷目录/BVH声明预算", ErrUnsupported)
		}
		if err = validateCliffProfile(input.Cliffs.Profile); err != nil {
			return nil, nil, AssetKey{}, err
		}
		state = input.Cliffs.State.Clone()
		ground = input.Cliffs.Ground
		if input.Water != nil {
			waterGround, e := water.CompileGround(input.Water.GroundRules)
			if e != nil {
				return nil, nil, AssetKey{}, e
			}
			bound, minimum, e := groundRuleIdentity(ground)
			if e != nil {
				return nil, nil, AssetKey{}, e
			}
			waterBound, waterMinimum, e := groundRuleIdentity(waterGround)
			if e != nil {
				return nil, nil, AssetKey{}, e
			}
			if bound != waterBound || minimum != waterMinimum {
				return nil, nil, AssetKey{}, fmt.Errorf("%w：地表/崖坡与水不是同一实际ground规则语义", ErrConflict)
			}
		}
	} else {
		if input.Water != nil {
			ground, err = water.CompileGround(input.Water.GroundRules)
			if err != nil {
				return nil, nil, AssetKey{}, err
			}
		}
		layout, e := cliff.CompileLayout(cliff.GridInput{Width: input.Terrain.Width, Height: input.Terrain.Height, AuthorOrigin: cliff.Vec2(input.Terrain.Center)})
		if e != nil {
			return nil, nil, AssetKey{}, e
		}
		sha := legacyGroundSHA(input.Terrain)
		if cp := input.CliffRecovery; cp != nil && cp.state != nil && cp.info.Integrity == cliffRecoveryIntegrity(cp) {
			sha = cp.state.Info().GroundStamp.SourceSHA
		}
		state, err = cliff.CompileSurface(cliff.SurfaceInput{Layout: layout, Snapshot: cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: input.DocID, Revision: input.Revision, SourceSHA: sha}, View: terrainGroundView(input.Terrain, nil), Ground: ground}, GroundIDs: groundIDs(input.Terrain), Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
		if err != nil {
			return nil, nil, AssetKey{}, err
		}
	}
	info := state.Info()
	layout := state.Layout().Info()
	revisionOK := info.GroundStamp.Revision == input.Revision
	if input.CliffRecovery != nil {
		revisionOK = info.GroundStamp.Revision != 0 && info.GroundStamp.Revision <= input.Revision
	}
	if info.GroundStamp.DocumentID != input.DocID || !revisionOK || layout.Width != input.Terrain.Width || layout.Height != input.Terrain.Height || layout.AuthorOrigin != cliff.Vec2(input.Terrain.Center) {
		return nil, nil, AssetKey{}, fmt.Errorf("%w：崖坡State与实际场景身份/布局不同", ErrConflict)
	}
	catalog, err := cliffCatalogKey(input.Cliffs, state, ground)
	if err != nil {
		return nil, nil, AssetKey{}, err
	}
	if err = validateCliffGround(state, input.Terrain, ground); err != nil {
		return nil, nil, AssetKey{}, err
	}
	if _, err = cliffInstanceBytes(state.Cost()); err != nil {
		return nil, nil, AssetKey{}, err
	}
	if input.CliffRecovery != nil {
		state, err = restoreCliffState(input, state, ground, catalog)
		if err != nil {
			return nil, nil, AssetKey{}, err
		}
	}
	if input.CliffRecovery == nil && len(input.PendingCliffChanges) != 0 {
		return nil, nil, AssetKey{}, fmt.Errorf("%w：崖坡tail没有完整base", ErrConflict)
	}
	return state, ground, catalog, nil
}

func actualTerrainKind(points []TerrainPointChange) TerrainChangeMask {
	var kind TerrainChangeMask
	for _, p := range points {
		if binary.LittleEndian.Uint16(p.Before[:2])&0x3fff != binary.LittleEndian.Uint16(p.After[:2])&0x3fff {
			kind |= TerrainChangeHeightLow14
		}
		if p.Before[4] != p.After[4] || p.Before[5] != p.After[5] {
			kind |= TerrainChangeGroundMaterial
		}
	}
	return kind
}

func (t *terrainData) planDerived(delta ChangeSet, patch map[uint32][7]byte) (cliff.HeightPatch, cliff.Cost, error) {
	kind := actualTerrainKind(delta.Terrain)
	if delta.TerrainChanges&^(TerrainChangeHeightLow14|TerrainChangeGroundMaterial) != 0 || delta.TerrainChanges != 0 && delta.TerrainChanges != kind || t.cliffPreview && delta.TerrainChanges != kind {
		return cliff.HeightPatch{}, cliff.Cost{}, fmt.Errorf("%w：TerrainChanges与完整7B净证不同", ErrInvalidInput)
	}
	changes := make([]cliff.PointChange, len(delta.Terrain))
	for i, p := range delta.Terrain {
		changes[i] = cliff.PointChange{Index: cliff.PointID(p.Index), Before: p.Before, After: p.After}
	}
	stamp := t.state.Info().GroundStamp
	next := stamp
	next.Revision = delta.Revision
	input := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, View: terrainGroundView(t.source, patch), Ground: t.groundDefinition}, Next: next, Changes: changes, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
	cost, err := cliff.EstimateHeightUpdate(t.state, input)
	if err != nil {
		return cliff.HeightPatch{}, cost, err
	}
	input.Limits, err = checkedCliffLimits(cost)
	if err != nil {
		return cliff.HeightPatch{}, cost, err
	}
	result, err := cliff.HeightUpdate(t.state, input)
	return result, cost, err
}

// 只在同步owner读取当前已接纳版本；调用方持有的根和页始终只读。
func (r *Renderer) TerrainState() *cliff.State {
	if r.scene == nil || r.scene.terrain == nil || r.scene.terrain.state == nil {
		return nil
	}
	return r.scene.terrain.state.Clone()
}

func nonFiniteTerrain() float32 { return float32(math.NaN()) }

func (t *terrainData) objectCell(x, y float32) (int, int) {
	cell, err := t.layout.ObjectCell(cliff.Vec2{x, y})
	if err != nil {
		return -1, -1
	}
	return int(cell[0]), int(cell[1])
}

func (t *terrainData) surfaceForPatch(patch map[uint32][7]byte) (*cliff.State, error) {
	if t.state == nil {
		state, err := cliff.CompileSurface(cliff.SurfaceInput{Layout: t.layout, Snapshot: cliff.GroundSnapshot{Stamp: t.stamp, View: terrainGroundView(t.source, nil), Ground: t.groundDefinition}, GroundIDs: groundIDs(t.source), Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
		if err != nil {
			return nil, err
		}
		t.state = state
	}
	if len(patch) == 0 {
		return t.state, nil
	}
	ids := make([]int, 0, len(patch))
	for at := range patch {
		ids = append(ids, int(at))
	}
	sort.Ints(ids)
	changes := make([]cliff.PointChange, 0, len(ids))
	for _, at := range ids {
		if at < 0 || at >= len(t.source.Points) {
			return nil, ErrInvalidInput
		}
		changes = append(changes, cliff.PointChange{Index: cliff.PointID(at), Before: t.source.Points[at], After: patch[uint32(at)]})
	}
	stamp := t.state.Info().GroundStamp
	next := stamp
	next.Revision++
	result, err := cliff.HeightUpdate(t.state, cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, View: terrainGroundView(t.source, patch), Ground: t.groundDefinition}, Next: next, Changes: changes, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
	if err != nil {
		return nil, err
	}
	return result.Next, nil
}

func (t *terrainData) configureCliffGround(source *CliffSource) error {
	if source == nil {
		return nil
	}
	if len(source.RuntimeGround) != len(source.RuntimeGroundObjects) {
		return fmt.Errorf("%w：runtime ground目录与对象不同长", ErrInvalidInput)
	}
	t.runtimeGround = append([]GroundTexture(nil), source.RuntimeGround...)
	t.runtimeObjects = append([]cliff.TextureObjectKey(nil), source.RuntimeGroundObjects...)
	t.objectTokens = make(map[cliff.TextureObjectKey]uint32)
	for _, key := range t.runtimeObjects {
		if key == (cliff.TextureObjectKey{}) {
			continue
		}
		if _, ok := t.objectTokens[key]; !ok {
			if uint64(len(t.objectTokens)) >= math.MaxUint32 {
				return ErrUnsupported
			}
			t.objectTokens[key] = uint32(len(t.objectTokens) + 1)
		}
	}
	if source.GroundFallback != nil {
		g := *source.GroundFallback
		t.groundFallback = &g
		if g.ObjectKey == (cliff.TextureObjectKey{}) || g.NativeSamplerFlags != 0xff000001 {
			return fmt.Errorf("%w：stock0对象/完整flags", ErrInvalidInput)
		}
		if _, ok := t.objectTokens[g.ObjectKey]; !ok {
			t.objectTokens[g.ObjectKey] = uint32(len(t.objectTokens) + 1)
		}
	}
	return nil
}

func (t *terrainData) groundBinding(layer cliff.GroundLayer) (GroundTexture, cliff.TextureObjectKey, error) {
	if layer.UsesStock0 {
		if t.groundFallback == nil {
			return GroundTexture{}, cliff.TextureObjectKey{}, fmt.Errorf("%w：实际越界ground consumer缺stock0", ErrInvalidInput)
		}
		if _, ok := t.textures[t.groundFallback.Texture]; !ok {
			return GroundTexture{}, cliff.TextureObjectKey{}, fmt.Errorf("%w：stock0真实纹理未登记", ErrInvalidInput)
		}
		return GroundTexture{Texture: t.groundFallback.Texture, Columns: 4}, t.groundFallback.ObjectKey, nil
	}
	i := layer.RuntimeGroundIndex
	if uint64(i) >= uint64(len(t.runtimeGround)) || uint64(i) >= uint64(len(t.runtimeObjects)) {
		return GroundTexture{}, cliff.TextureObjectKey{}, fmt.Errorf("%w：runtime ground消费者索引%d", ErrInvalidInput, i)
	}
	g, key := t.runtimeGround[i], t.runtimeObjects[i]
	if _, ok := t.textures[g.Texture]; !ok {
		return g, key, fmt.Errorf("%w：ground实际纹理未登记", ErrInvalidInput)
	}
	if t.sampling != nil && t.sampling[g.Texture] != SamplingNativeGroundSingleLevel {
		return g, key, fmt.Errorf("%w：runtime ground必须原级单层采样", ErrInvalidInput)
	}
	if g.Texture == (AssetKey{}) || key == (cliff.TextureObjectKey{}) || (g.Columns != 4 && g.Columns != 8) || binary.LittleEndian.Uint32(layer.GroundID[:]) != g.TileID {
		return g, key, fmt.Errorf("%w：实际ground消费者缺真实对象/图集", ErrInvalidInput)
	}
	return g, key, nil
}

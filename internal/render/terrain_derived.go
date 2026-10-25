package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"sort"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 固定边界封现有队列的实际前缀及作者/执行/覆盖根，不提供可写epoch。
type terrainBoundary struct {
	mode, order                                                                       uint64
	author, palette, universe, schedule, derived, pending, scope, bootstrap, coverage AssetKey
	required, visible                                                                 uint64
}

// TerrainPlanBinding只封装同体计划及现有job.order；不持GPU或可写作者。
type TerrainPlanBinding struct {
	plan                    *editdoc.TerrainPlan
	beforeOrder, afterOrder uint64
	seal                    AssetKey
}

func terrainBindingSeal(p *editdoc.TerrainPlan, before, after uint64) AssetKey {
	return AssetKey(sha256.Sum256([]byte(fmt.Sprintf("v3/terrain-binding/1/%#v/%d/%d", p.Info(), before, after))))
}

func BindTerrainPlan(p *editdoc.TerrainPlan, beforeOrder, afterOrder uint64) (*TerrainPlanBinding, error) {
	if p == nil || afterOrder <= beforeOrder {
		return nil, ErrInvalidInput
	}
	i := p.Info()
	if i.DocID == "" || i.CommandID == "" || i.BaseRevision == 0 || i.Revision == 0 || i.CatalogKey == (cliff.Key{}) || p.AfterSurface() == nil || p.AfterBlight() == nil {
		return nil, ErrInvalidInput
	}
	// 每个真实job只首次签发一次由C的有界队列保证；这里不设永久Plan表。
	return &TerrainPlanBinding{p, beforeOrder, afterOrder, terrainBindingSeal(p, beforeOrder, afterOrder)}, nil
}

func AttachTerrainPlan(delta ChangeSet, binding *TerrainPlanBinding) (ChangeSet, error) {
	if delta.terrainBinding != nil || binding == nil || binding.plan == nil || delta.TerrainPlan != binding.plan || binding.afterOrder <= binding.beforeOrder || binding.seal != terrainBindingSeal(binding.plan, binding.beforeOrder, binding.afterOrder) {
		return ChangeSet{}, ErrConflict
	}
	i := binding.plan.Info()
	if delta.DocID != i.DocID || delta.BaseRevision != i.BaseRevision || delta.Revision != i.Revision {
		return ChangeSet{}, ErrConflict
	}
	delta.terrainBinding = binding
	if i.MaterialUniverseKey != ([32]byte{}) {
		materials := binding.plan.PaletteDelta()
		if delta.TerrainMaterials != nil && !paletteDeltaEqual(*delta.TerrainMaterials, materials) {
			return ChangeSet{}, ErrConflict
		}
		delta.TerrainMaterials = cloneTerrainPaletteDelta(materials)
	}
	return delta, nil
}

func CheckTerrainPlanBudget(p *editdoc.TerrainPlan) error {
	if p == nil || p.AfterSurface() == nil || p.AfterBlight() == nil {
		return ErrInvalidInput
	}
	i := p.Info()
	if p.AfterSurface().Scheduled() {
		before, after := p.BudgetBeforeCosts(), p.BudgetAfterCosts()
		if before.SurfaceOwnedBytes == 0 || before.BlightOwnedBytes == 0 || after.SurfaceOwnedBytes != p.AfterSurface().Cost().OwnedBytes || after.BlightOwnedBytes != p.AfterBlight().Cost().OwnedBytes {
			return fmt.Errorf("%w：计划封存的前后成本不完整", ErrConflict)
		}
		if native := p.AfterSurface().NativePoints(); native != nil && after.NativeOwnedBytes != native.Info().OwnedBytes {
			return fmt.Errorf("%w：计划After Native成本不是同体根", ErrConflict)
		}
		// R已含After新增页；必要下界只从合法Before出发。Doc构造峰值由C另账。
		var held terrainByteBudget
		held.add(before.SurfaceOwnedBytes, 1)
		held.add(before.BlightOwnedBytes, 1)
		held.add(max(before.DocumentOwnedBytes, after.DocumentOwnedBytes), 1)
		held.add(max(before.NativeOwnedBytes, after.NativeOwnedBytes), 1)
		held.add(i.RetainedBytes, 1)
		held.add(i.ExportBytes, 1)
		held.add(72, 1)
		if err := held.check("计划Before及真实新增保留/导出"); err != nil {
			return err
		}
		var root terrainByteBudget
		root.add(after.SurfaceOwnedBytes, 1)
		root.add(after.BlightOwnedBytes, 1)
		root.add(after.DocumentOwnedBytes, 1)
		root.add(after.NativeOwnedBytes, 1)
		return root.check("计划After独立根")
	}
	total, err := jointTerrainInstanceBytes(i.SurfaceCost, i.BlightCost)
	if err != nil {
		return err
	}
	// A额外声明已含TopologyPlan；B只加自己的capsule及delta两个引用。
	for _, n := range []uint64{i.RetainedBytes, i.ExportBytes, 72} {
		if total > math.MaxUint64-n {
			return fmt.Errorf("%w：计划联合账溢出", ErrInvalidInput)
		}
		total += n
	}
	if total > cliff.InstanceBudgetBytes {
		return fmt.Errorf("%w：计划联合实例声明%d超过%d", ErrUnsupported, total, cliff.InstanceBudgetBytes)
	}
	return nil
}

// 逻辑字节账在乘加前核溢出；它不代表Go heap或GPU分配。
type terrainByteBudget struct {
	bytes uint64
	err   error
}

func (b *terrainByteBudget) add(count, size uint64) {
	if b.err != nil {
		return
	}
	if size != 0 && count > math.MaxUint64/size || b.bytes > math.MaxUint64-count*size {
		b.err = fmt.Errorf("%w：地形预算乘加溢出", ErrInvalidInput)
		return
	}
	b.bytes += count * size
}

func (b terrainByteBudget) check(stage string) error {
	if b.err != nil {
		return b.err
	}
	if b.bytes > cliff.InstanceBudgetBytes {
		return fmt.Errorf("%w：%s声明%d超过%d", ErrUnsupported, stage, b.bytes, cliff.InstanceBudgetBytes)
	}
	return nil
}

func validateTerrainBudgetBefore(p *editdoc.TerrainPlan, surface *cliff.State, extra *blight.State) error {
	if p == nil || surface == nil || extra == nil {
		return ErrInvalidInput
	}
	i := p.Info()
	if i.BeforeSurfaceKey != surface.Info().Key || i.BeforeBlightKey != extra.Info().Key {
		return fmt.Errorf("%w：预算不是实际已接纳前驱", ErrConflict)
	}
	if surface.Scheduled() {
		before := p.BudgetBeforeCosts()
		if before.SurfaceOwnedBytes != surface.Cost().OwnedBytes || before.BlightOwnedBytes != extra.Cost().OwnedBytes {
			return fmt.Errorf("%w：预算前驱成本与实际根不符", ErrConflict)
		}
		if native := surface.NativePoints(); native != nil && before.NativeOwnedBytes != native.Info().OwnedBytes {
			return fmt.Errorf("%w：预算Native前驱成本与实际根不符", ErrConflict)
		}
	}
	return CheckTerrainPlanBudget(p)
}

func terrainInputMode(input InitialScene) uint64 {
	if input.TerrainMaterials != nil {
		return 2
	}
	if input.Cliffs != nil && input.Cliffs.State != nil && input.Cliffs.State.TopologyCatalogKey() != (cliff.Key{}) {
		return 1
	}
	return 0
}

func validateTerrainEvent(delta ChangeSet, doc string, rev uint64, before terrainBoundary) (terrainBoundary, error) {
	if delta.DocID != doc || delta.BaseRevision != rev || delta.Revision == 0 {
		return before, ErrConflict
	}
	if before.mode == 0 {
		if before.order != 0 || delta.TerrainPlan != nil || delta.terrainBinding != nil || rev == math.MaxUint64 || delta.Revision != rev+1 {
			return before, ErrConflict
		}
		return before, nil
	}
	b := delta.terrainBinding
	if before.mode != 1 && before.mode != 2 || b == nil || b.plan == nil || b.plan != delta.TerrainPlan || b.beforeOrder != before.order || b.afterOrder <= b.beforeOrder || b.seal != terrainBindingSeal(b.plan, b.beforeOrder, b.afterOrder) {
		return before, ErrConflict
	}
	i := b.plan.Info()
	if i.DocID != doc || i.BaseRevision != rev || i.Revision != delta.Revision {
		return before, ErrConflict
	}
	if delta.Revision == rev {
		if i.AuthorChanged || !i.RuntimeChanged && !i.NativeMaintenance {
			return before, ErrConflict
		}
	} else if rev == math.MaxUint64 || delta.Revision != rev+1 {
		return before, ErrConflict
	}
	if before.mode == 2 {
		if i.BeforeOrder != b.beforeOrder || i.AfterOrder != b.afterOrder || i.MaterialUniverseKey != [32]byte(before.universe) || AssetKey(i.BeforeAuthorKey) != before.author || AssetKey(i.BeforePaletteKey) != before.palette || AssetKey(i.BeforeSchedule.Key) != before.schedule || AssetKey(i.BeforeSchedule.DerivedKey) != before.derived || AssetKey(i.BeforeSchedule.PendingKey) != before.pending || AssetKey(i.BeforeSchedule.ScopeKey) != before.scope || AssetKey(i.BeforeSchedule.BootstrapKey) != before.bootstrap || i.BeforeSchedule.RequiredAuthorOrder != before.required || i.BeforeSchedule.VisibleExecutedThroughOrder != before.visible || AssetKey(i.BeforeSchedule.CoverageKey) != before.coverage || i.AfterSchedule != b.plan.AfterSurface().ScheduleInfo() || i.AfterSchedule.Order != b.afterOrder || i.CommittedScopeKey != i.AfterSchedule.ScopeKey {
			return before, fmt.Errorf("%w：R11完整作者/表/执行调度前驱不同", ErrConflict)
		}
		if i.AfterAuthorKey != b.plan.AfterSurface().AuthorKey() || i.AfterPaletteKey != b.plan.AfterSurface().PaletteKey() {
			return before, fmt.Errorf("%w：R11作者/表终点不是同体State", ErrConflict)
		}
		if i.EventKind != editdoc.TerrainEventAuthor && i.EventKind != editdoc.TerrainEventMaintenance || i.AuthorChanged != (i.Revision != i.BaseRevision) {
			return before, ErrConflict
		}
		return terrainBoundaryFromState(b.plan.AfterSurface(), cliff.Key(i.MaterialUniverseKey)), nil
	}
	return terrainBoundary{mode: 1, order: b.afterOrder}, nil
}

func TerrainCheckpointOrder(shadow *FixedShadowState, model *ModelRecoveryState, surface *CliffRecoveryState) (uint64, error) {
	if shadow == nil || model == nil || surface == nil || surface.state == nil || shadow.DocID != model.info.DocID || shadow.DocID != surface.info.DocID || shadow.Revision != model.info.Revision || shadow.Revision != surface.info.Revision || shadow.Integrity != shadowStateIntegrity(*shadow) || model.info.Integrity != modelRecoveryIntegrity(model) || surface.info.Integrity != cliffRecoveryIntegrity(surface) {
		return 0, ErrConflict
	}
	b := surface.terrainBoundary
	if b.mode > 2 || b.mode == 0 && b.order != 0 || b != shadow.terrainBoundary || b != model.terrainBoundary {
		return 0, ErrConflict
	}
	return b.order, nil
}

func terrainRecoveryBase(input InitialScene) (terrainBoundary, error) {
	b := terrainBoundary{mode: terrainInputMode(input)}
	if b.mode == 2 && input.CliffRecovery == nil {
		if input.TerrainMaterials.Universe == nil || input.Cliffs == nil || input.Cliffs.State == nil || !input.Cliffs.State.Scheduled() {
			return b, ErrConflict
		}
		b = terrainBoundaryFromState(input.Cliffs.State, cliff.Key(input.TerrainMaterials.Universe.Info().Key))
	}
	if b.mode >= 1 && (input.FixedShadowState != nil || input.ModelRecovery != nil || input.CliffRecovery != nil) {
		order, err := TerrainCheckpointOrder(input.FixedShadowState, input.ModelRecovery, input.CliffRecovery)
		if err != nil {
			return b, err
		}
		if input.CliffRecovery.terrainBoundary.mode != b.mode {
			return b, ErrConflict
		}
		b = input.CliffRecovery.terrainBoundary
		if b.order != order {
			return b, ErrConflict
		}
	} else if b.mode == 0 {
		if input.FixedShadowState != nil && input.FixedShadowState.terrainBoundary != b || input.ModelRecovery != nil && input.ModelRecovery.terrainBoundary != b || input.CliffRecovery != nil && input.CliffRecovery.terrainBoundary != b {
			return b, ErrConflict
		}
	}
	if b.mode >= 1 && (len(input.PendingCliffChanges) > 4 || len(input.PendingShadowChanges) > 4) {
		return b, ErrUnsupported
	}
	return b, nil
}

func terrainRecoveryFinal(input InitialScene) (terrainBoundary, error) {
	b, err := terrainRecoveryBase(input)
	if err != nil || b.mode == 0 {
		return b, err
	}
	if len(input.PendingCliffChanges) != len(input.PendingShadowChanges) {
		return b, ErrConflict
	}
	for i := range input.PendingCliffChanges {
		a, c := input.PendingCliffChanges[i], input.PendingShadowChanges[i]
		if a.terrainBinding == nil || a.terrainBinding != c.terrainBinding || a.TerrainPlan != c.TerrainPlan {
			return b, ErrConflict
		}
	}
	rev := input.Revision
	if input.CliffRecovery != nil {
		rev = input.CliffRecovery.info.Revision
	}
	for _, delta := range input.PendingCliffChanges {
		b, err = validateTerrainEvent(delta, input.DocID, rev, b)
		if err != nil {
			return b, err
		}
		rev = delta.Revision
	}
	if rev != input.Revision {
		return b, ErrConflict
	}
	return b, nil
}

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

func terrainGroundView(s TerrainSource, patch map[uint32][7]byte, native ...*water.NativePointView) water.GroundView {
	if len(native) != 0 && native[0] != nil {
		return water.GroundView{Width: s.Width, Height: s.Height, Native: native[0], Deformation: water.GroundDeformationInactive}
	}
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
	base, err := cliffCatalogBase(source, state, ground)
	if err != nil {
		return AssetKey{}, err
	}
	if source != nil && source.ResourceUniverseKey != (AssetKey{}) {
		return cliffPrefixCatalogKey(base, state.TopologyCatalogKey()), nil
	}
	return base, nil
}

func cliffCatalogBase(source *CliffSource, state *cliff.State, ground *water.GroundDefinition) (AssetKey, error) {
	bound, minLayer, err := groundRuleIdentity(ground)
	if err != nil {
		return AssetKey{}, err
	}
	var b bytes.Buffer
	b.WriteString("v3/cliff-catalog/v1\x00")
	info := state.Info()
	b.Write(info.LayoutKey[:])
	topology := state.TopologyCatalogKey()
	if topology != (cliff.Key{}) {
		b.Reset()
		b.WriteString("v3/cliff-catalog/v2\x00")
		b.Write(info.LayoutKey[:])
		if source != nil && source.ResourceUniverseKey != (AssetKey{}) {
			b.Write(source.ResourceUniverseKey[:])
		} else {
			b.Write(topology[:])
		}
	} else {
		b.Write(info.SelectionKey[:])
		b.Write(info.ResourceKey[:])
	}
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
	if source.ResourceUniverseKey != (AssetKey{}) {
		b.Write(source.ResourceUniverseKey[:])
	} else {
		b.Write(source.Key[:])
	}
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
	if topology != (cliff.Key{}) {
		waterWord(&b, uint32(len(source.TopologyGroundPool)))
		for _, binding := range source.TopologyGroundPool {
			g := binding.Ground
			waterWord(&b, g.TileID)
			b.Write(g.Texture[:])
			waterWord(&b, g.Columns)
			waterWord(&b, g.SourceMip)
			b.Write(binding.ObjectKey[:])
			b.Write(binding.SourceKey[:])
		}
	} else {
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
func validateCliffGround(state *cliff.State, source TerrainSource, ground *water.GroundDefinition, native ...*water.NativePointView) error {
	stamp := state.Info().GroundStamp
	next := stamp
	if next.Revision < math.MaxUint64 {
		next.Revision++
	}
	_, err := cliff.EstimateHeightUpdate(state, cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, View: terrainGroundView(source, nil, native...), Ground: ground}, Next: next, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
	return err
}

func prepareTerrainState(input InitialScene) (*cliff.State, *water.GroundDefinition, AssetKey, error) {
	var state *cliff.State
	var ground *water.GroundDefinition
	var err error
	preparedWater, err := terrainWaterResources(input)
	if err != nil {
		return nil, nil, AssetKey{}, err
	}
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
		if preparedWater != nil {
			waterGround := preparedWater.ground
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
		if preparedWater != nil {
			ground = preparedWater.ground
		}
		layout, e := cliff.CompileLayout(cliff.GridInput{Width: input.Terrain.Width, Height: input.Terrain.Height, AuthorOrigin: cliff.Vec2(input.Terrain.Center)})
		if e != nil {
			return nil, nil, AssetKey{}, e
		}
		sha := legacyGroundSHA(input.Terrain)
		if input.NativePoints != nil {
			sha = input.NativePoints.Info().SourceSHA
		}
		if cp := input.CliffRecovery; cp != nil && cp.state != nil && cp.info.Integrity == cliffRecoveryIntegrity(cp) {
			sha = cp.state.Info().GroundStamp.SourceSHA
		}
		state, err = cliff.CompileSurface(cliff.SurfaceInput{Layout: layout, Snapshot: cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: input.DocID, Revision: input.Revision, SourceSHA: sha}, View: terrainGroundView(input.Terrain, nil, input.NativePoints), Ground: ground}, GroundIDs: groundIDs(input.Terrain), Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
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
	if nativePointsKey(state.NativePoints()) != nativePointsKey(input.NativePoints) {
		return nil, nil, AssetKey{}, fmt.Errorf("%w：Surface与场景不是同一Native运行根", ErrConflict)
	}
	catalog, err := cliffCatalogKey(input.Cliffs, state, ground)
	if err != nil {
		return nil, nil, AssetKey{}, err
	}
	if err = validateCliffGround(state, input.Terrain, ground, input.NativePoints); err != nil {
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
		if (p.Before[4]^p.After[4])&0xaf != 0 || p.Before[5]&31 != p.After[5]&31 {
			kind |= TerrainChangeGroundMaterial
		}
		if p.Before[5]&0xe0 != p.After[5]&0xe0 || p.Before[6] != p.After[6] {
			kind |= TerrainChangeTopology
		}
		if (p.Before[4]^p.After[4])&0x10 != 0 {
			kind |= TerrainChangeRamp
		}
		if binary.LittleEndian.Uint16(p.Before[2:4])&0x3fff != binary.LittleEndian.Uint16(p.After[2:4])&0x3fff {
			kind |= TerrainChangeWaterRaw
		}
		if (p.Before[4]^p.After[4])&0x40 != 0 {
			kind |= TerrainChangeWaterFlag
		}
	}
	return kind
}

func (t *terrainData) planDerived(delta ChangeSet, patch map[uint32][7]byte) (cliff.HeightPatch, cliff.Cost, error) {
	kind := actualTerrainKind(delta.Terrain)
	if delta.TerrainChanges&^(TerrainChangeHeightLow14|TerrainChangeGroundMaterial|TerrainChangeTopology|TerrainChangeRamp|TerrainChangeWaterRaw|TerrainChangeWaterFlag) != 0 || delta.TerrainChanges != 0 && delta.TerrainChanges != kind || t.cliffPreview && delta.TerrainChanges != kind {
		return cliff.HeightPatch{}, cliff.Cost{}, fmt.Errorf("%w：TerrainChanges与完整7B净证不同", ErrInvalidInput)
	}
	if kind&(TerrainChangeWaterRaw|TerrainChangeWaterFlag) != 0 && !waterPlanAllowsWrite(delta.TerrainPlan) {
		return cliff.HeightPatch{}, cliff.Cost{}, fmt.Errorf("%w：水净证缺真实作者来源", ErrUnsupported)
	}
	if delta.TerrainPlan != nil {
		p := delta.TerrainPlan
		info := p.Info()
		if t.state.TopologyCatalogKey() == (cliff.Key{}) || !planBeforeCatalogMatches(p, t.state) || info.BeforeSurfaceKey != t.state.Info().Key {
			return cliff.HeightPatch{}, cliff.Cost{}, ErrConflict
		}
		if t.state.Scheduled() && p.BudgetBeforeCosts().SurfaceOwnedBytes != t.state.Cost().OwnedBytes {
			return cliff.HeightPatch{}, cliff.Cost{}, fmt.Errorf("%w：实际地表前驱成本不同", ErrConflict)
		}
		if _, err := validateSpecialTerrainPlan(p, t.state, t.cliffResources); err != nil {
			return cliff.HeightPatch{}, cliff.Cost{}, err
		}
		if err := CheckTerrainPlanBudget(p); err != nil {
			return cliff.HeightPatch{}, cliff.Cost{}, err
		}
		out := p.SurfacePatch()
		if out.Next == nil || out.Next.Info().Key != info.AfterSurfaceKey || out.Next.Info().GroundStamp.Revision != delta.Revision {
			return cliff.HeightPatch{}, cliff.Cost{}, ErrConflict
		}
		return out, info.SurfaceCost, nil
	}
	changes := make([]cliff.PointChange, len(delta.Terrain))
	for i, p := range delta.Terrain {
		changes[i] = cliff.PointChange{Index: cliff.PointID(p.Index), Before: p.Before, After: p.After}
	}
	stamp := t.state.Info().GroundStamp
	next := stamp
	next.Revision = delta.Revision
	native, err := nativeAfterChange(delta, t.native)
	if err != nil {
		return cliff.HeightPatch{}, cliff.Cost{}, err
	}
	input := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, View: terrainGroundView(t.source, patch, native), Ground: t.groundDefinition}, Next: next, Changes: changes, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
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
		state, err := cliff.CompileSurface(cliff.SurfaceInput{Layout: t.layout, Snapshot: cliff.GroundSnapshot{Stamp: t.stamp, View: t.nativeGroundView(nil), Ground: t.groundDefinition}, GroundIDs: groundIDs(t.source), Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
		if err != nil {
			return nil, err
		}
		t.state = state
	}
	if len(patch) == 0 {
		return t.state, nil
	}
	if t.native != nil {
		for at, point := range patch {
			actual, err := t.native.AuthorPoint(at)
			if err != nil {
				return nil, err
			}
			if actual != point {
				return nil, fmt.Errorf("%w：不能以7B map替Native运行候选", ErrConflict)
			}
		}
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
	if source.ResourceUniverseKey != (AssetKey{}) {
		if t.state == nil || t.state.TopologyCatalog() == nil || t.state.TopologyCatalog().Info().UniverseKey != cliff.Key(source.ResourceUniverseKey) {
			return fmt.Errorf("%w：Cliff有限资源universe不是同体目录", ErrConflict)
		}
		base, err := cliffCatalogBase(source, t.state, t.groundDefinition)
		if err != nil {
			return err
		}
		t.cliffUniverse, t.cliffResources = base, source.ResourceUniverseKey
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
	if t.state != nil && t.state.TopologyCatalogKey() != (cliff.Key{}) {
		// 完整冷池的对象序稳定；不能让恢复时已append的运行索引改变材质对象排序。
		t.objectTokens = make(map[cliff.TextureObjectKey]uint32)
		t.topologyGround = make(map[uint32]TopologyGroundBinding, len(source.TopologyGroundPool))
		for poolIndex, item := range source.TopologyGroundPool {
			g := item.Ground
			if _, ok := t.topologyGround[g.TileID]; ok {
				return fmt.Errorf("%w：拓扑地面池第%d项ID=%08x重复", ErrInvalidInput, poolIndex, g.TileID)
			}
			if item.ObjectKey == (cliff.TextureObjectKey{}) {
				return fmt.Errorf("%w：拓扑地面池第%d项ID=%08x对象身份为空", ErrInvalidInput, poolIndex, g.TileID)
			}
			if item.SourceKey == (LogicalSourceKey{}) {
				return fmt.Errorf("%w：拓扑地面池第%d项ID=%08x来源身份为空", ErrInvalidInput, poolIndex, g.TileID)
			}
			if g.Texture == (AssetKey{}) {
				return fmt.Errorf("%w：拓扑地面池第%d项ID=%08x纹理身份为空", ErrInvalidInput, poolIndex, g.TileID)
			}
			if g.Columns != 4 && g.Columns != 8 {
				return fmt.Errorf("%w：拓扑地面池第%d项ID=%08x图集列数%d不是4或8", ErrInvalidInput, poolIndex, g.TileID, g.Columns)
			}
			if _, ok := t.textures[g.Texture]; !ok {
				return fmt.Errorf("%w：拓扑地面池第%d项ID=%08x纹理未登记", ErrInvalidInput, poolIndex, g.TileID)
			}
			if t.sampling != nil && t.sampling[g.Texture] != SamplingNativeGroundSingleLevel {
				return fmt.Errorf("%w：拓扑地面池第%d项ID=%08x采样域%d不是原级单层地表", ErrInvalidInput, poolIndex, g.TileID, t.sampling[g.Texture])
			}
			t.topologyGround[g.TileID] = item
			if _, ok := t.objectTokens[item.ObjectKey]; !ok {
				if uint64(len(t.objectTokens)) >= math.MaxUint32 {
					return ErrUnsupported
				}
				t.objectTokens[item.ObjectKey] = uint32(len(t.objectTokens) + 1)
			}
		}
		for i := uint32(0); i < t.state.RuntimeGroundCount(); i++ {
			entry, err := t.state.RuntimeGround(i)
			if err != nil {
				return err
			}
			if _, ok := t.topologyGround[binary.LittleEndian.Uint32(entry.ID[:])]; !ok {
				return fmt.Errorf("%w：实际运行ground缺完整池", ErrInvalidInput)
			}
		}
		if t.groundFallback != nil {
			key := t.groundFallback.ObjectKey
			if _, ok := t.objectTokens[key]; !ok {
				if uint64(len(t.objectTokens)) >= math.MaxUint32 {
					return ErrUnsupported
				}
				t.objectTokens[key] = uint32(len(t.objectTokens) + 1)
			}
		}
	}
	return nil
}

func (t *terrainData) groundBinding(layer cliff.GroundLayer, prepared ...*cliff.State) (GroundTexture, cliff.TextureObjectKey, error) {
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
	state := t.state
	if len(prepared) != 0 {
		state = prepared[0]
	}
	if state != nil && state.TopologyCatalogKey() != (cliff.Key{}) {
		// 层已封构建时palette；不能按当前表数量把旧stock F偷偷重绑。
		if layer.GroundID == (cliff.FourCC{}) {
			return GroundTexture{}, cliff.TextureObjectKey{}, ErrConflict
		}
		binding, ok := t.topologyGround[binary.LittleEndian.Uint32(layer.GroundID[:])]
		if !ok {
			return GroundTexture{}, cliff.TextureObjectKey{}, fmt.Errorf("%w：拓扑ground未预装", ErrInvalidInput)
		}
		return binding.Ground, binding.ObjectKey, nil
	}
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

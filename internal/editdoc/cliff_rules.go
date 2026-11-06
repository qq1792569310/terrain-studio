package editdoc

import (
	"crypto/sha256"
	"fmt"
	"math"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

type CliffBrushRules struct {
	CatalogKey cliff.Key
	Height     *special.HeightDefinition
	SourceKey  [32]byte
}
type TerrainRuntimeLimits struct{ MaxOwnedBytes, MaxExportBytes, MaxWorkSteps, MaxTraceBytes uint64 }
type TerrainRuntimeBinding struct {
	Water           *TerrainWaterBinding
	DocID           string
	Revision        uint64
	Catalog         *cliff.TopologyCatalog
	Surface         *cliff.State
	Blight          *blight.State
	CliffRules      CliffBrushRules
	Limits          TerrainRuntimeLimits
	Materials       *MaterialUniverse
	ScheduleEnabled bool
}
type TerrainRuntimeSnapshot struct {
	NativePoints *water.NativePointView
	WaterCreated bool
	WaterBinding *TerrainWaterBinding
	DocID        string
	Revision     uint64
	Catalog      *cliff.TopologyCatalog
	Surface      *cliff.State
	Blight       *blight.State
	Materials    *MaterialUniverse
	Schedule     cliff.ScheduleSummary
}
type terrainRuntime struct {
	water        *TerrainWaterBinding
	waterCreated bool
	catalog      *cliff.TopologyCatalog
	surface      *cliff.State
	blight       *blight.State
	rules        CliffBrushRules
	limits       TerrainRuntimeLimits
	// 唯一Doc同步借用基底；提交点更新此数组，任何Plan都不保留它。
	author    [][7]byte
	materials *MaterialUniverse
	order     uint64
}

func terrainLimits(l TerrainRuntimeLimits) error {
	if l.MaxOwnedBytes == 0 || l.MaxExportBytes == 0 || l.MaxOwnedBytes > cliff.InstanceBudgetBytes || l.MaxExportBytes > cliff.InstanceBudgetBytes || l.MaxWorkSteps == 0 || l.MaxWorkSteps > 1<<24 || l.MaxTraceBytes == 0 || l.MaxTraceBytes > cliff.CandidateBudgetBytes {
		return fmt.Errorf("%w：运行分支预算无效", ErrInvalidEdit)
	}
	return nil
}
func (d *Document) BindTerrainRuntime(in TerrainRuntimeBinding) error {
	if e := d.lockWrite(); e != nil {
		return e
	}
	defer d.unlockWrite()
	if in.Water != nil {
		if e := d.validateWaterBinding(in.Water); e != nil {
			return e
		}
	}
	if d.terrainRuntime != nil || d.stroke != nil || d.pathing == nil || d.brushRules == nil || in.DocID != d.id || in.Revision != d.revision || in.Revision == 0 {
		return fmt.Errorf("%w：只允许同版冷准备绑定一次", ErrRevisionConflict)
	}
	if e := terrainLimits(in.Limits); e != nil {
		return e
	}
	if in.Catalog == nil || in.Surface == nil || in.Blight == nil || in.CliffRules.Height == nil || in.CliffRules.SourceKey == ([32]byte{}) || in.CliffRules.CatalogKey == (cliff.Key{}) || in.CliffRules.CatalogKey != in.Catalog.Info().Key || in.Surface.TopologyCatalogKey() != in.CliffRules.CatalogKey {
		return fmt.Errorf("%w：完整目录/真实规则未准备", ErrInvalidEdit)
	}
	i, b := in.Surface.Info(), in.Blight.Info()
	g := in.Surface.Layout().Info()
	n := uint64(d.terrain.Width) * uint64(d.terrain.Height)
	if g.Width != uint32(d.terrain.Width) || g.Height != uint32(d.terrain.Height) || g.AuthorOrigin != (cliff.Vec2{d.terrain.CenterX, d.terrain.CenterY}) || i.GroundStamp.DocumentID != d.id || i.GroundStamp.Revision != d.revision || b.GroundStamp != i.GroundStamp || b.SurfaceKey != i.Key || in.Surface.LayerState() == nil {
		return fmt.Errorf("%w：Surface/Blight/Doc非同一冷准备", ErrInvalidEdit)
	}
	var def special.Key
	if d.pathing.rules.SpecialRuntime != nil {
		def = d.pathing.rules.SpecialRuntime.Info().Key
	}
	if in.Surface.LayerState().Info().DefinitionKey != def {
		return fmt.Errorf("%w：pathing与Surface特殊准入不一致", ErrInvalidEdit)
	}
	if i.GroundStamp.SourceSHA != sha256.Sum256(d.rawTerrain) {
		return fmt.Errorf("%w：真实原W3E正文身份不符", ErrInvalidEdit)
	}
	maxLayer := in.CliffRules.Height.Info().MaxLayer
	if maxLayer < 0 || maxLayer > 15 || in.CliffRules.Height.Info().SourceKey == (special.Key{}) {
		return fmt.Errorf("%w：真实层规则超出已闭域", ErrUnsupported)
	}
	owned := in.Surface.Cost().OwnedBytes + in.Blight.Info().Cost.OwnedBytes + n*7 + uint64(unsafe.Sizeof(terrainRuntime{}))
	if owned > in.Limits.MaxOwnedBytes {
		return ErrHistoryBudget
	}
	// 完整复制和全7B配对仅此冷入口；热路只沿net点更新同步视图。
	native := d.nativePoints
	if native == nil && in.Water != nil {
		native = in.Water.NativePoints
	}
	// Native分支的旧数组只保有界长度目录；所有取值必须经过不可变Known视图。
	author := make([][7]byte, n)
	if native == nil {
		for j := range author {
			author[j] = d.pointValue(j)
		}
	}
	snapshot := cliff.GroundSnapshot{Stamp: i.GroundStamp, Ground: in.CliffRules.Height.Ground(), View: water.GroundView{Width: g.Width, Height: g.Height, Points: author, Native: native, Deformation: water.GroundDeformationInactive}}
	next := i.GroundStamp
	if next.Revision == math.MaxUint64 {
		return ErrInvalidEdit
	}
	next.Revision++
	if _, e := cliff.EstimateHeightUpdate(in.Surface, cliff.UpdateInput{Before: snapshot, Next: next, Limits: cliff.Limits{MaxOwnedBytes: in.Limits.MaxOwnedBytes, MaxExportBytes: in.Limits.MaxExportBytes}}); e != nil {
		return e
	}
	r := in.CliffRules
	copyRules := *d.brushRules
	copyRules.Cliff = &r
	if in.ScheduleEnabled && in.Materials == nil {
		return fmt.Errorf("%w：调度分支缺完整材质Universe", ErrInvalidEdit)
	}
	if in.ScheduleEnabled && !in.Surface.Scheduled() {
		var e error
		in.Surface, e = cliff.ColdSchedule(in.Surface, cliff.Limits{MaxOwnedBytes: in.Limits.MaxOwnedBytes, MaxExportBytes: in.Limits.MaxExportBytes})
		if e != nil {
			return e
		}
		in.Blight = blight.RebindSurface(in.Blight, in.Surface)
	}
	if in.Materials != nil {
		if in.Materials.info.RulesID != copyRules.ID {
			return fmt.Errorf("%w：材质Universe与作者规则不同源", ErrInvalidEdit)
		}
		ids := in.Surface.GroundIDs()
		if len(ids) < len(d.terrain.GroundIDs) {
			return fmt.Errorf("%w：当前同表不能截掉原N", ErrInvalidEdit)
		}
		used := d.groundIndexUsed()
		for j, id := range ids {
			if j < len(d.terrain.GroundIDs) && [4]byte(id) != d.terrain.GroundIDs[j] {
				return fmt.Errorf("%w：同表原序被改写", ErrInvalidEdit)
			}
			// 原表头无点引用的未知行不入材质universe；被引用行与运行追加行仍须有真实材质。
			if _, ok := in.Materials.Rule([4]byte(id)); !ok && (j >= len(d.terrain.GroundIDs) || j < 16 && used[j]) {
				return fmt.Errorf("%w：当前表材质未完整准备", ErrInvalidEdit)
			}
		}
		d.terrain.GroundIDs = make([][4]byte, len(ids))
		for j, id := range ids {
			d.terrain.GroundIDs[j] = [4]byte(id)
		}
	}
	d.brushRules = &copyRules
	if in.Materials != nil {
		for _, row := range in.Materials.rows {
			d.pathing.ground[row.ID] = GroundPathingRule{ID: row.ID, Buildable: row.Buildable, Walkable: row.Walkable, Flyable: row.Flyable}
		}
		d.rebindBlightPalette(in.Materials)
	}
	d.terrainRuntime = &terrainRuntime{catalog: in.Catalog, surface: in.Surface, blight: in.Blight, rules: r, limits: in.Limits, author: author, materials: in.Materials}
	if in.Water != nil {
		q := *in.Water
		d.terrainRuntime.water = &q
		d.terrainRuntime.waterCreated = q.InitiallyCreated
	}
	if d.nativePoints == nil && native != nil {
		d.nativeOriginalAuthorKey = native.AuthorKey()
		d.nativeSavedAuthorKey = d.nativeOriginalAuthorKey
	}
	d.nativePoints = native
	d.publishState()
	return nil
}
func (d *Document) TerrainRuntime(expectedDocID string, expectedRevision uint64) (TerrainRuntimeSnapshot, error) {
	if d.dead.Load() {
		return TerrainRuntimeSnapshot{}, ErrClosed
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return TerrainRuntimeSnapshot{}, ErrClosed
	}
	r := d.terrainRuntime
	if expectedDocID != d.id || expectedRevision == 0 || expectedRevision != d.revision {
		return TerrainRuntimeSnapshot{}, ErrRevisionConflict
	}
	if r == nil {
		return TerrainRuntimeSnapshot{}, ErrUnsupported
	}
	return TerrainRuntimeSnapshot{DocID: d.id, Revision: d.revision, Catalog: r.catalog, Surface: r.surface, Blight: r.blight, Materials: r.materials, Schedule: r.surface.ScheduleInfo(), NativePoints: d.nativePoints, WaterCreated: r.waterCreated, WaterBinding: r.water}, nil
}

// D只计当前Doc地形持有；不把冷Universe、归档、Surface或Blight借页混入。
func (d *Document) TerrainBudgetCosts(docID string, revision uint64) (TerrainBudgetCosts, error) {
	if d.dead.Load() {
		return TerrainBudgetCosts{}, ErrClosed
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return TerrainBudgetCosts{}, ErrClosed
	}
	if docID != d.id || revision == 0 || revision != d.revision {
		return TerrainBudgetCosts{}, ErrRevisionConflict
	}
	return d.terrainBudgetCosts(), nil
}

// 首次InitialScene前只报价：完整原N、7B追加的旧新容量、排序目录与Placement值副本。
func (d *Document) TerrainSeedExportBytes(docID string, revision uint64) (uint64, error) {
	if d.dead.Load() {
		return 0, ErrClosed
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return 0, ErrClosed
	}
	if docID != d.id || revision == 0 || revision != d.revision {
		return 0, ErrRevisionConflict
	}
	var points uint64
	for _, page := range d.pointPages {
		if uint64(len(page)) > math.MaxUint64-points {
			return 0, ErrHistoryBudget
		}
		points += uint64(len(page))
	}
	// append的增长阶段同时有旧、新backing；不把返回len当构造峰值。
	n := uint64(unsafe.Sizeof(SceneSeed{})) + 32768
	add := func(count, unit uint64) bool {
		if unit != 0 && count > (math.MaxUint64-n)/unit {
			return false
		}
		n += count * unit
		return true
	}
	if !add(points, 4) || !add(uint64(len(d.terrain.GroundIDs))+uint64(len(d.terrain.CliffIDs)), 8) || !add(uint64(d.aliveCount), uint64(unsafe.Sizeof(Placement{}))+uint64(unsafe.Sizeof((*placementSlot)(nil)))) {
		return 0, ErrHistoryBudget
	}
	return n, nil
}
func (d *Document) terrainBudgetCosts() TerrainBudgetCosts {
	r := d.terrainRuntime
	var out TerrainBudgetCosts
	var n uint64
	n += d.regions.owned() + d.cameras.owned() + d.units.table.owned()
	// 固定八槽及同体发布头只存小值，不pinSurface、Definition或Native；各收费一次。
	n += uint64(unsafe.Sizeof(d.specialReads)) + uint64(unsafe.Sizeof(specialReadHead{})) + uint64(unsafe.Sizeof(d.specialReadMu))
	if r != nil {
		n += uint64(unsafe.Sizeof(*r)) + uint64(len(r.author))*7 + r.catalog.MetadataBytes()
		out.SurfaceOwnedBytes, out.BlightOwnedBytes = r.surface.Cost().OwnedBytes, r.blight.Cost().OwnedBytes
	}
	n += uint64(len(d.pointPages)) * uint64(unsafe.Sizeof([]byte{}))
	for _, p := range d.pointPages {
		n += uint64(len(p))
	}
	n += uint64(unsafe.Sizeof(*d.terrain)) + uint64(cap(d.terrain.CliffIDs))*4 + uint64(cap(d.savedPoints))*7
	var palettes [3]uintptr
	for i, v := range [][][4]byte{d.terrain.GroundIDs, d.originalGroundIDs, d.savedGroundIDs} {
		if cap(v) == 0 {
			continue
		}
		p := uintptr(unsafe.Pointer(unsafe.SliceData(v)))
		seen := false
		for _, old := range palettes[:i] {
			if old == p {
				seen = true
				break
			}
		}
		palettes[i] = p
		if !seen {
			n += uint64(cap(v)) * 4
		}
	}
	if d.pathing != nil {
		p := d.pathing
		n += uint64(unsafe.Sizeof(*p)) + uint64(len(p.pages))*uint64(unsafe.Sizeof([]pathingCell{})) + uint64(len(p.saved)+len(p.base)+len(p.original)) // 三片共享时按上界计
		for _, v := range p.pages {
			n += uint64(len(v)) * uint64(unsafe.Sizeof(pathingCell{}))
		}
		n += uint64(len(p.profiles))*uint64(unsafe.Sizeof(pathingProfileKey{})+unsafe.Sizeof(PlacementPathingRule{})) + uint64(len(p.ground))*uint64(4+unsafe.Sizeof(GroundPathingRule{})) + uint64(len(p.special))*uint64(2*unsafe.Sizeof(int(0)))
	}
	n += uint64(cap(d.originalCliffIDs)+cap(d.savedCliffIDs)) * 4
	n += uint64(cap(d.specialOriginalTail))
	// 历史正文与End未兑换租约由同锁checked缓存统一拥有，不再叠加quota。
	if extra, e := historyAdd(d.historyBudget.managed, uint64(unsafe.Sizeof(d.historyBudget))); e != nil || extra > math.MaxUint64-n {
		n = math.MaxUint64
	} else {
		n += extra
	}
	out.DocumentOwnedBytes = n
	if d.nativePoints != nil {
		out.NativeOwnedBytes = d.nativePoints.Info().OwnedBytes
	}
	return out
}
func (d *Document) currentPaletteShared() bool {
	p := unsafe.SliceData(d.terrain.GroundIDs)
	return p != nil && (p == unsafe.SliceData(d.originalGroundIDs) || p == unsafe.SliceData(d.savedGroundIDs))
}

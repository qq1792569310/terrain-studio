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
	DocID      string
	Revision   uint64
	Catalog    *cliff.TopologyCatalog
	Surface    *cliff.State
	Blight     *blight.State
	CliffRules CliffBrushRules
	Limits     TerrainRuntimeLimits
}
type TerrainRuntimeSnapshot struct {
	DocID    string
	Revision uint64
	Catalog  *cliff.TopologyCatalog
	Surface  *cliff.State
	Blight   *blight.State
}
type terrainRuntime struct {
	catalog *cliff.TopologyCatalog
	surface *cliff.State
	blight  *blight.State
	rules   CliffBrushRules
	limits  TerrainRuntimeLimits
	// 唯一Doc同步借用基底；提交点更新此数组，任何Plan都不保留它。
	author [][7]byte
}

func terrainLimits(l TerrainRuntimeLimits) error {
	if l.MaxOwnedBytes == 0 || l.MaxExportBytes == 0 || l.MaxOwnedBytes > cliff.InstanceBudgetBytes || l.MaxExportBytes > cliff.InstanceBudgetBytes || l.MaxWorkSteps == 0 || l.MaxWorkSteps > 1<<24 || l.MaxTraceBytes == 0 || l.MaxTraceBytes > 32<<20 {
		return fmt.Errorf("%w：运行分支预算无效", ErrInvalidEdit)
	}
	return nil
}
func (d *Document) BindTerrainRuntime(in TerrainRuntimeBinding) error {
	if e := d.lockWrite(); e != nil {
		return e
	}
	defer d.unlockWrite()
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
	author := make([][7]byte, n)
	for j := range author {
		author[j] = d.pointValue(j)
	}
	snapshot := cliff.GroundSnapshot{Stamp: i.GroundStamp, Ground: in.CliffRules.Height.Ground(), View: water.GroundView{Width: g.Width, Height: g.Height, Points: author, Deformation: water.GroundDeformationInactive}}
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
	d.brushRules = &copyRules
	d.terrainRuntime = &terrainRuntime{catalog: in.Catalog, surface: in.Surface, blight: in.Blight, rules: r, limits: in.Limits, author: author}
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
	return TerrainRuntimeSnapshot{d.id, d.revision, r.catalog, r.surface, r.blight}, nil
}

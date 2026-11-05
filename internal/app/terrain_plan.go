package app

import (
	"encoding/binary"
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 仅小型值摘要；不把Plan、GEOS、完整运行表或借用暴露给HTTP。
type TerrainRuntimeSnapshot struct {
	EventKind                                                                                                  editdoc.TerrainEventKind
	Ramp                                                                                                       bool
	BeforeOrder, AfterOrder                                                                                    uint64
	BeforeAuthorKey, AfterAuthorKey, BeforePaletteKey, AfterPaletteKey, MaterialUniverseKey, CommittedScopeKey cliff.Key
	BeforeSchedule, AfterSchedule                                                                              cliff.ScheduleSummary
	Kind                                                                                                       editdoc.TerrainPlanKind
	CatalogKey                                                                                                 cliff.Key
	AuthorChanged, RuntimeChanged, NativeMaintenance                                                           bool
	BeforeSurfaceKey, AfterSurfaceKey                                                                          cliff.Key
	BeforeBlightKey, AfterBlightKey                                                                            blight.Key
	BeforeLayerKey, AfterLayerKey                                                                              special.Key
	TraceKey                                                                                                   [32]byte
	RandomDraws, RetainedBytes, ExportBytes                                                                    uint64
	StagesKey, BeforeNativeKey, AfterNativeKey                                                                 [32]byte
	StageCount                                                                                                 uint32
	Water                                                                                                      *editdoc.TerrainWaterPlanInfo `json:",omitempty"`
}

func terrainRuntimeSummary(p *editdoc.TerrainPlan) *TerrainRuntimeSnapshot {
	if p == nil {
		return nil
	}
	i := p.Info()
	out := &TerrainRuntimeSnapshot{EventKind: i.EventKind, Ramp: i.Ramp, BeforeOrder: i.BeforeOrder, AfterOrder: i.AfterOrder, BeforeAuthorKey: i.BeforeAuthorKey, AfterAuthorKey: i.AfterAuthorKey, BeforePaletteKey: i.BeforePaletteKey, AfterPaletteKey: i.AfterPaletteKey, MaterialUniverseKey: i.MaterialUniverseKey, CommittedScopeKey: i.CommittedScopeKey, BeforeSchedule: i.BeforeSchedule, AfterSchedule: i.AfterSchedule, Kind: i.Kind, CatalogKey: i.CatalogKey, AuthorChanged: i.AuthorChanged, RuntimeChanged: i.RuntimeChanged, NativeMaintenance: i.NativeMaintenance, BeforeSurfaceKey: i.BeforeSurfaceKey, AfterSurfaceKey: i.AfterSurfaceKey, BeforeBlightKey: i.BeforeBlightKey, AfterBlightKey: i.AfterBlightKey, BeforeLayerKey: i.BeforeLayerKey, AfterLayerKey: i.AfterLayerKey, TraceKey: i.TraceKey, RandomDraws: i.RandomDraws, RetainedBytes: i.RetainedBytes, ExportBytes: i.ExportBytes, StagesKey: i.StagesKey, StageCount: uint32(p.StageCount())}
	if v, ok := p.WaterInfo(); ok {
		out.Water = &v
	}
	if v := p.NativeBefore(); v != nil {
		out.BeforeNativeKey = v.Info().Key
	}
	if v := p.NativeAfter(); v != nil {
		out.AfterNativeKey = v.Info().Key
	}
	return out
}

func terrainNeedsRender(d editdoc.ChangeSet) bool {
	if d.Replayed {
		return false
	}
	if d.MetadataChanges != 0 {
		return true
	}
	if !d.Noop {
		return true
	}
	if d.Terrain == nil {
		return false
	}
	i := d.Terrain.Info()
	return i.RuntimeChanged || i.NativeMaintenance
}

func bindPreparedNative(doc *editdoc.Document, p *sceneimport.Prepared) error {
	if p.Scene.NativePoints != nil {
		bound, err := doc.ReadNativePoints(p.Scene.DocID, p.Scene.Revision)
		if err != nil {
			return err
		}
		if bound != nil {
			if bound.Info().Key != p.Scene.NativePoints.Info().Key {
				return editdoc.ErrRevisionConflict
			}
			return nil
		}
		if err := doc.BindNativePoints(p.Scene.DocID, p.Scene.Revision, p.Scene.NativePoints); err != nil {
			return err
		}
	}
	return nil
}

func bindPreparedTerrain(doc *editdoc.Document, p *sceneimport.Prepared) error {
	if err := bindPreparedNative(doc, p); err != nil {
		return err
	}
	if !p.TopologyReady() {
		return nil
	}
	t := p.Cliffs.Topology
	err := doc.BindTerrainRuntime(editdoc.TerrainRuntimeBinding{DocID: p.Scene.DocID, Revision: p.Scene.Revision, Catalog: t.Catalog, Surface: p.Cliffs.State, Water: preparedAuthorWaterBinding(p), Materials: terrainMaterialUniverse(p), ScheduleEnabled: p.RampReady(), Blight: p.Scene.Blight.State, CliffRules: editdoc.CliffBrushRules{CatalogKey: t.Catalog.Info().Key, Height: t.Height, SourceKey: [32]byte(t.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 16777216, MaxTraceBytes: cliff.CandidateBudgetBytes}})
	if err != nil {
		return err
	}
	if err = bindPreparedSpecial(doc, p); err != nil {
		return err
	}
	actual, err := doc.TerrainRuntime(p.Scene.DocID, p.Scene.Revision)
	if err != nil {
		return err
	}
	p.Cliffs.State = actual.Surface
	p.Scene.Cliffs.State = actual.Surface
	p.Scene.Blight.State = actual.Blight
	if p.Blight != nil {
		p.Blight.State = actual.Blight
	}
	if p.RampReady() {
		snap, err := doc.ReadTerrainPalette(p.Scene.Revision)
		if err != nil {
			return err
		}
		publishPreparedPalette(p, snap.GroundIDs)
	}
	return nil
}

func validateAuthorTerrainPlan(d editdoc.ChangeSet, p *sceneimport.Prepared, revision uint64) error {
	if !p.TopologyReady() {
		if d.Terrain != nil {
			return fmt.Errorf("%w：未安装目录的旧场景携带Plan", editdoc.ErrUnsupported)
		}
		return nil
	}
	plan := d.Terrain
	if plan == nil || p.Scene.Blight == nil || p.Scene.Blight.State == nil {
		return fmt.Errorf("%w：完整作者缺同体Plan/Blight", editdoc.ErrUnsupported)
	}
	i := plan.Info()
	if i.DocID != d.DocID || i.CommandID != d.CommandID || i.BaseRevision != d.BaseRevision || i.Revision != d.Revision || i.CatalogKey != p.Cliffs.Topology.Catalog.Info().Key {
		return editdoc.ErrRevisionConflict
	}
	points := p.Scene.Terrain.Points
	if len(points) != p.Terrain.Width*p.Terrain.Height {
		return editdoc.ErrRevisionConflict
	}
	before := p.Cliffs.State.Info().GroundStamp
	next := before
	next.Revision = d.Revision
	if before.Revision != revision {
		return editdoc.ErrRevisionConflict
	}
	changes := make([]cliff.PointChange, 0, len(d.Points))
	for _, v := range d.Points {
		if v.X < 0 || v.Y < 0 || v.X >= p.Terrain.Width || v.Y >= p.Terrain.Height {
			return editdoc.ErrUnsupported
		}
		changes = append(changes, cliff.PointChange{Index: cliff.PointID(v.Y*p.Terrain.Width + v.X), Before: v.Before, After: v.After})
	}
	patch := make(map[uint32][7]byte, len(changes))
	for _, change := range changes {
		patch[uint32(change.Index)] = change.After
	}
	input := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: before, Ground: p.Cliffs.Ground, View: water.GroundView{Width: uint32(p.Terrain.Width), Height: uint32(p.Terrain.Height), Points: points, Patch: patch, Deformation: water.GroundDeformationInactive}}, Next: next, Changes: changes, Limits: cliff.Limits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20}}
	if native := plan.NativeAfter(); native != nil {
		if p.Scene.NativePoints == nil || plan.NativeBefore() == nil || plan.NativeBefore().Info().Key != p.Scene.NativePoints.Info().Key {
			return editdoc.ErrRevisionConflict
		}
		input.Before.View.Native, input.Before.View.Patch = native, nil
	}
	if e := plan.Validate(p.Cliffs.State, p.Scene.Blight.State, input, p.Cliffs.Topology.Catalog.Info().Key); e != nil {
		return e
	}
	return render.CheckTerrainPlanBudget(plan)
}

func (c *Controller) tailBinding(e event) (*render.TerrainPlanBinding, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if len(c.renderTail) == 0 || c.renderTail[0].job != e.job || c.renderTail[0].delta != e.delta {
		return nil, editdoc.ErrRevisionConflict
	}
	return c.renderTail[0].binding, c.renderTail[0].bindingError
}

func attachQueuedPlan(d render.ChangeSet, b *render.TerrainPlanBinding) (render.ChangeSet, error) {
	if d.TerrainPlan == nil {
		if b != nil {
			return d, editdoc.ErrRevisionConflict
		}
		return d, nil
	}
	return render.AttachTerrainPlan(d, b)
}

func (c *Controller) recoveryCaptureValidLocked(e event) bool {
	j, ok := c.jobs[e.job]
	return ok && e.recoveryCapture && c.loading && e.doc == c.doc && e.generation == c.generation && j.generation == e.generation && j.Action == "recover" && e.recoveryOrder == c.terrainQueuedOrder && c.renderReserved == 0
}

func terrainMaterialUniverse(p *sceneimport.Prepared) *editdoc.MaterialUniverse {
	if p == nil || p.Ramp == nil {
		return nil
	}
	return p.Ramp.Universe
}

// 仅成功绑定初根或B实际接纳后调用；不能用作者超前表覆盖旧渲染镜像。
func publishPreparedPalette(p *sceneimport.Prepared, ids [][4]byte) {
	if p == nil || p.Scene.TerrainMaterials == nil {
		return
	}
	p.Terrain.GroundIDs = append([][4]byte(nil), ids...)
	p.Scene.Terrain.GroundTiles = make([]uint32, len(ids))
	for j, id := range ids {
		p.Scene.Terrain.GroundTiles[j] = binary.LittleEndian.Uint32(id[:])
	}
	v := *p.Scene.TerrainMaterials
	v.GroundIDs = append([][4]byte(nil), ids...)
	v.PaletteKey = editdoc.TerrainPaletteKey(ids)
	p.Scene.TerrainMaterials = &v
}

func trustedRampPlan(p *editdoc.TerrainPlan) bool {
	return p != nil && (p.Info().Kind == editdoc.TerrainPlanRamp || p.Info().Ramp)
}

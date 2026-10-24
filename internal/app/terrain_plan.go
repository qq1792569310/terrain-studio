package app

import (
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
	Kind                                             editdoc.TerrainPlanKind
	CatalogKey                                       cliff.Key
	AuthorChanged, RuntimeChanged, NativeMaintenance bool
	BeforeSurfaceKey, AfterSurfaceKey                cliff.Key
	BeforeBlightKey, AfterBlightKey                  blight.Key
	BeforeLayerKey, AfterLayerKey                    special.Key
	TraceKey                                         [32]byte
	RandomDraws, RetainedBytes, ExportBytes          uint64
}

func terrainRuntimeSummary(p *editdoc.TerrainPlan) *TerrainRuntimeSnapshot {
	if p == nil {
		return nil
	}
	i := p.Info()
	return &TerrainRuntimeSnapshot{Kind: i.Kind, CatalogKey: i.CatalogKey, AuthorChanged: i.AuthorChanged, RuntimeChanged: i.RuntimeChanged, NativeMaintenance: i.NativeMaintenance, BeforeSurfaceKey: i.BeforeSurfaceKey, AfterSurfaceKey: i.AfterSurfaceKey, BeforeBlightKey: i.BeforeBlightKey, AfterBlightKey: i.AfterBlightKey, BeforeLayerKey: i.BeforeLayerKey, AfterLayerKey: i.AfterLayerKey, TraceKey: i.TraceKey, RandomDraws: i.RandomDraws, RetainedBytes: i.RetainedBytes, ExportBytes: i.ExportBytes}
}

func terrainNeedsRender(d editdoc.ChangeSet) bool {
	if d.Replayed {
		return false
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

func bindPreparedTerrain(doc *editdoc.Document, p *sceneimport.Prepared) error {
	if !p.TopologyReady() {
		return nil
	}
	t := p.Cliffs.Topology
	return doc.BindTerrainRuntime(editdoc.TerrainRuntimeBinding{DocID: p.Scene.DocID, Revision: p.Scene.Revision, Catalog: t.Catalog, Surface: p.Cliffs.State, Blight: p.Scene.Blight.State, CliffRules: editdoc.CliffBrushRules{CatalogKey: t.Catalog.Info().Key, Height: t.Height, SourceKey: [32]byte(t.SourceKey)}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 16777216, MaxTraceBytes: 32 << 20}})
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
	return ok && e.recoveryCapture && c.loading && e.doc == c.doc && e.generation == c.generation && j.generation == e.generation && j.Action == "recover" && j.order > e.recoveryOrder && e.recoveryOrder == c.terrainQueuedOrder && c.renderReserved == 0
}

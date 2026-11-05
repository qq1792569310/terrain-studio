package app

import (
	"errors"
	"fmt"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 仅后台冷准备签发此基底；0-slot仍有真实State/目录，不以槽数省略恢复身份。
func prepareColdCliffState(p *sceneimport.Prepared) (*render.CliffRecoveryState, *terrainSurface, error) {
	if p == nil {
		return nil, nil, errors.New("冷崖坡基线没有资源")
	}
	if p.Cliffs == nil {
		return nil, nil, nil
	}
	checkpoint, e := render.NewCliffRecoveryState(p.Scene)
	if e != nil {
		return nil, nil, fmt.Errorf("准备真实冷崖坡基线：%w", e)
	}
	surface, e := newTerrainSurface(p)
	if e != nil {
		return nil, nil, fmt.Errorf("准备真实地表索引：%w", e)
	}
	return checkpoint, surface, nil
}
func coldCliffBaseMatches(e event) bool {
	p := e.prepared
	if p == nil || p.Cliffs == nil {
		return p != nil && e.cliffRecovery == nil && e.surface == nil
	}
	if e.cliffRecovery == nil || e.surface == nil || e.surface.state == nil || p.Scene.Cliffs == nil {
		return false
	}
	info := e.cliffRecovery.Info()
	state := e.surface.state.Info()
	return info.DocID == p.Scene.DocID && info.Revision == p.Scene.Revision && info.CatalogHash != (render.AssetKey{}) && p.Scene.Cliffs.Key == p.Cliffs.CatalogHash && p.Scene.Cliffs.ColdCatalogBytes == p.Cliffs.CatalogBytes && info.StateKey == render.AssetKey(state.Key) && info.LayoutKey == render.AssetKey(state.LayoutKey) && state.GroundStamp == p.Cliffs.State.Info().GroundStamp
}

// 三checkpoint同一base，tail借用已有完整转换结果；不冷编译覆盖checkpoint热法线。
func prepareCliffRecovery(previous, fresh *sceneimport.Prepared, revision uint64, checkpoint *render.CliffRecoveryState, surface *terrainSurface, expectedCatalog render.AssetKey) (terrainSurfacePlan, error) {
	var plan terrainSurfacePlan
	if previous == nil || fresh == nil {
		return plan, errors.New("崖坡恢复没有完整资源")
	}
	if previous.Cliffs == nil && fresh.Cliffs == nil {
		if checkpoint != nil || surface != nil {
			return plan, errors.New("旧场景混入崖坡checkpoint")
		}
		return plan, nil
	}
	if previous.Cliffs == nil || fresh.Cliffs == nil || checkpoint == nil || surface == nil || surface.state == nil || fresh.Scene.Cliffs == nil {
		return plan, errors.New("崖坡恢复缺少同域checkpoint/地表")
	}
	a, b := previous.Cliffs, fresh.Cliffs
	info := checkpoint.Info()
	state := surface.state.Info()
	catalogMatches := a.CatalogHash == b.CatalogHash && a.CatalogBytes == b.CatalogBytes
	if fresh.Scene.Cliffs.ResourceUniverseKey != (render.AssetKey{}) {
		catalogMatches = catalogMatches && previous.Scene.Cliffs != nil && previous.Scene.Cliffs.ResourceUniverseKey == fresh.Scene.Cliffs.ResourceUniverseKey && info.CliffResourceUniverse == fresh.Scene.Cliffs.ResourceUniverseKey && surface.state.TopologyCatalog() != nil && info.CliffCatalogKey == render.AssetKey(surface.state.TopologyCatalogKey()) && info.CliffPaletteKey == render.AssetKey(surface.state.TopologyCatalog().Info().CliffPaletteKey)
		current := surface.state.TopologyCatalog()
		currentState := surface.state
		if d := currentState.SpecialRuntime(); d != nil && (info.SpecialRuntimeKey != render.AssetKey(d.Info().Key) || info.SpecialAuthorKey != render.AssetKey(d.AuthorKey())) {
			return plan, errors.New("special checkpoint运行/规范尾键漂移")
		}
		if current == nil {
			return plan, errors.New("恢复前缀缺少原CP逻辑目录")
		}
		for _, delta := range fresh.Scene.PendingShadowChanges {
			if delta.TerrainPlan == nil || delta.TerrainPlan.BeforeCatalog() == nil || delta.TerrainPlan.BeforeCatalog().Info().Key != current.Info().Key {
				return plan, errors.New("恢复尾部Cliff目录没有同一真实前驱")
			}
			change := delta.TerrainPlan.CliffPaletteDelta()
			if transition := delta.TerrainPlan.SpecialTransition(); transition != nil {
				if err := transition.Validate(currentState, cliff.Key(fresh.Scene.Cliffs.ResourceUniverseKey)); err != nil {
					return plan, err
				}
			}
			if change.Transition != nil {
				// 整表替换/删除过渡核当前目录完整旧头；前缀追加核After前缀。
				beforeIDs := current.CliffIDs()
				if !change.Transition.Rewrite() {
					beforeIDs = make([]cliff.FourCC, int(change.BeforeCount))
					if len(change.AfterCliffIDs) < len(beforeIDs) {
						return plan, errors.New("恢复尾部Cliff前缀头长度无效")
					}
					for i := range beforeIDs {
						beforeIDs[i] = cliff.FourCC(change.AfterCliffIDs[i])
					}
				}
				if err := change.Transition.Validate(current, beforeIDs); err != nil {
					return plan, err
				}
			}
			current = delta.TerrainPlan.AfterCatalog()
			currentState = delta.TerrainPlan.AfterSurface()
			if current == nil {
				return plan, errors.New("恢复尾部缺少真实AfterCatalog")
			}
		}
		catalogMatches = catalogMatches && b.Topology != nil && b.Topology.Catalog != nil && current.Info().Key == b.Topology.Catalog.Info().Key
	}
	if !catalogMatches || info.CatalogHash != expectedCatalog || expectedCatalog == (render.AssetKey{}) || info.DocID != fresh.Scene.DocID || info.Revision != revision || info.StateKey != render.AssetKey(state.Key) || info.LayoutKey != render.AssetKey(state.LayoutKey) || state.GroundStamp.SourceSHA != b.State.Info().GroundStamp.SourceSHA || state.GroundStamp.Revision != revision || fresh.Scene.FixedShadowState == nil || fresh.Scene.FixedShadowState.Revision != revision || fresh.Scene.ModelRecovery == nil || fresh.Scene.ModelRecovery.Info().Revision != revision {
		return plan, errors.New("崖坡目录/空间/三checkpoint基底漂移")
	}
	fresh.Scene.CliffRecovery = checkpoint
	fresh.Scene.PendingCliffChanges = fresh.Scene.PendingShadowChanges
	if fresh.TopologyReady() {
		if _, err := render.TerrainCheckpointOrder(fresh.Scene.FixedShadowState, fresh.Scene.ModelRecovery, checkpoint); err != nil {
			return plan, err
		}
		var cells []cliff.CellID
		seen := map[cliff.CellID]bool{}
		for _, d := range fresh.Scene.PendingCliffChanges {
			if d.TerrainPlan == nil {
				return plan, errors.New("恢复尾部缺同体Plan")
			}
			for _, id := range d.TerrainPlan.SurfacePatch().ChangedSurfaceCells {
				if !seen[id] {
					seen[id] = true
					cells = append(cells, id)
				}
			}
		}
		return surface.planAfter(fresh.Cliffs.State, cells)
	}
	var points []cliff.PointID
	seen := map[cliff.PointID]bool{}
	for _, d := range fresh.Scene.PendingCliffChanges {
		for _, p := range d.Terrain {
			if p.Before[0] != p.After[0] || (p.Before[1]^p.After[1])&63 != 0 {
				id := cliff.PointID(p.Index)
				if !seen[id] {
					seen[id] = true
					points = append(points, id)
				}
			}
		}
	}
	return surface.plan(points, cliff.GroundSnapshot{Stamp: state.GroundStamp, Ground: b.Ground, View: water.GroundView{Width: fresh.Scene.Terrain.Width, Height: fresh.Scene.Terrain.Height, Points: fresh.Scene.Terrain.Points, Native: fresh.Scene.NativePoints, Deformation: water.GroundDeformationInactive}})
}
func planTerrainDelta(surface *terrainSurface, p *sceneimport.Prepared, d render.ChangeSet) (terrainSurfacePlan, error) {
	var plan terrainSurfacePlan
	if p.Cliffs == nil {
		if surface != nil {
			return plan, errors.New("旧场景出现崖坡surface")
		}
		return plan, nil
	}
	if surface == nil || surface.state == nil {
		return plan, errors.New("当前没有成功接纳的崖坡surface")
	}
	if e := surface.checkStamp(d.DocID, d.BaseRevision); e != nil {
		return plan, e
	}
	if d.TerrainPlan != nil {
		return surface.planAfter(d.TerrainPlan.AfterSurface(), d.TerrainPlan.SurfacePatch().ChangedSurfaceCells)
	}
	patch := make(map[uint32][7]byte, len(d.Terrain))
	var points []cliff.PointID
	for _, v := range d.Terrain {
		patch[v.Index] = v.After
		if v.Before[0] != v.After[0] || (v.Before[1]^v.After[1])&63 != 0 {
			points = append(points, cliff.PointID(v.Index))
		}
	}
	native := p.Scene.NativePoints
	if d.NativePoints != nil {
		if err := d.NativePoints.Validate(native); err != nil {
			return plan, err
		}
		native = d.NativePoints.After()
	}
	if native != nil {
		patch = nil
	}
	return surface.plan(points, cliff.GroundSnapshot{Stamp: surface.state.Info().GroundStamp, Ground: p.Cliffs.Ground, View: water.GroundView{Width: p.Scene.Terrain.Width, Height: p.Scene.Terrain.Height, Points: p.Scene.Terrain.Points, Native: native, Patch: patch, Deformation: water.GroundDeformationInactive}})
}

// getter只能来自B成功接纳边界；Prepared的冷State从不冒充应用后的热态。
func publishTerrainMirror(p *sceneimport.Prepared, plan terrainSurfacePlan, accepted *cliff.State) {
	if p == nil || p.Cliffs == nil {
		return
	}
	plan.publish(accepted)
	p.Cliffs.State = accepted
	p.Scene.Cliffs.State = accepted
	publishSpecialCatalog(p, accepted)
	if p.RampReady() && accepted != nil {
		raw := accepted.GroundIDs()
		ids := make([][4]byte, len(raw))
		for j, id := range raw {
			ids[j] = [4]byte(id)
		}
		publishPreparedPalette(p, ids)
	}
}

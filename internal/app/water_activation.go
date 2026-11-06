package app

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

type terrainCatalogIdentity struct {
	pointer uintptr
	key     cliff.Key
}

func catalogIdentity(c *cliff.TopologyCatalog) terrainCatalogIdentity {
	if c == nil {
		return terrainCatalogIdentity{}
	}
	return terrainCatalogIdentity{uintptr(unsafe.Pointer(c)), c.Info().Key}
}

// 当前D与初始冷目录不重复计；其余旧CP/尾/阶段私有目录按真实指针并集延寿。
func (c *Controller) terrainHeldCatalogBytesLocked(roots []editdoc.TerrainBudgetRoot) (uint64, error) {
	var held [128]*cliff.TopologyCatalog
	n := 0
	var total uint64
	add := func(cat *cliff.TopologyCatalog) error {
		if cat == nil || cat == c.terrainBudget.documentCatalog || catalogIdentity(cat) == c.terrainBudget.initialCatalog {
			return nil
		}
		for i := 0; i < n; i++ {
			if held[i] == cat {
				return nil
			}
		}
		if n == len(held) {
			return editdoc.ErrHistoryBudget
		}
		held[n] = cat
		n++
		bytes := cat.MetadataBytes()
		if total > ^uint64(0)-bytes {
			return editdoc.ErrHistoryBudget
		}
		total += bytes
		return nil
	}
	for _, root := range roots {
		if root.Surface != nil {
			if e := add(root.Surface.TopologyCatalog()); e != nil {
				return 0, e
			}
		}
		if root.Blight != nil && root.Blight.SurfaceRoot() != nil {
			if e := add(root.Blight.SurfaceRoot().TopologyCatalog()); e != nil {
				return 0, e
			}
		}
	}
	addPlan := func(p *editdoc.TerrainPlan) error {
		if p == nil {
			return nil
		}
		if e := add(p.BeforeCatalog()); e != nil {
			return e
		}
		if e := add(p.AfterCatalog()); e != nil {
			return e
		}
		for i := 0; i < p.StageCount(); i++ {
			s, e := p.Stage(i)
			if e != nil {
				return e
			}
			if e = add(s.BeforeCatalog()); e != nil {
				return e
			}
			if e = add(s.AfterCatalog()); e != nil {
				return e
			}
		}
		return nil
	}
	for _, entry := range c.renderTail {
		if entry.delta != nil {
			if e := addPlan(entry.delta.Terrain); e != nil {
				return 0, e
			}
		}
	}
	for _, delta := range c.strokePending {
		if e := addPlan(delta.Terrain); e != nil {
			return 0, e
		}
	}
	for _, credit := range c.terrainBudget.work {
		if credit != nil {
			for i := 0; i < credit.retiredN; i++ {
				if d := credit.retired[i].delta; d != nil {
					if e := addPlan(d.Terrain); e != nil {
						return 0, e
					}
				}
			}
		}
	}
	return total, nil
}

// 当前逻辑头来自Document；Prepared只供不可变资源，不以可能落后镜像替代作者CAS。
func prepareWaterBegin(d *editdoc.Document, p *sceneimport.Prepared, begin *editdoc.BrushBegin, revision uint64) error {
	if begin == nil {
		return nil
	}
	var target [4]byte
	switch begin.Tool {
	case editdoc.BrushDeep, editdoc.BrushShallow:
		if begin.Water == nil {
			return nil
		}
		if p == nil || p.Water == nil || p.WaterPreparation.State != "complete" || p.Scene.WaterResources == nil || !p.Shore.RuntimeReady() {
			return fmt.Errorf("%w：深浅水完整水/岸浪资源未准备", editdoc.ErrUnsupported)
		}
		target = begin.Water.CliffID
	case editdoc.BrushCliff:
		if begin.Cliff == nil {
			return nil
		}
		target = begin.Cliff.CliffID
	case editdoc.BrushComposite:
		if err := editdoc.ValidateCompositeBrush(begin.Composite); err != nil {
			return err
		}
		structure := begin.Composite.Structure
		switch structure.Kind {
		case editdoc.CompositeDeep, editdoc.CompositeShallow:
			if p == nil || p.Water == nil || p.WaterPreparation.State != "complete" || p.Scene.WaterResources == nil || !p.Shore.RuntimeReady() {
				return fmt.Errorf("%w：组合深浅水完整水/岸浪资源未准备", editdoc.ErrUnsupported)
			}
		case editdoc.CompositeCliff:
		default:
			return nil
		}
		if structure.CliffID == nil {
			return editdoc.ErrInvalidEdit
		}
		target = *structure.CliffID
	default:
		return nil
	}
	snapshot, err := d.ReadTerrainCliffPalette(revision)
	if err != nil {
		return err
	}
	for _, id := range snapshot.CliffIDs {
		if id == target {
			return nil
		}
	}
	runtime, err := d.TerrainRuntime(snapshot.DocID, revision)
	if err != nil {
		return err
	}
	prefix, err := p.CliffPrefix(runtime.Catalog, snapshot.CliffIDs, target)
	if err != nil {
		return err
	}
	begin.CliffPrefix = prefix
	return nil
}

func quoteWaterBeginWorkspace(d *editdoc.Document, p *sceneimport.Prepared, begin *editdoc.BrushBegin, revision uint64) (uint64, error) {
	if begin == nil {
		return 0, nil
	}
	var target [4]byte
	if begin.Tool == editdoc.BrushDeep || begin.Tool == editdoc.BrushShallow {
		if begin.Water == nil {
			return 0, nil
		}
		target = begin.Water.CliffID
	} else if begin.Tool == editdoc.BrushCliff {
		if begin.Cliff == nil {
			return 0, nil
		}
		target = begin.Cliff.CliffID
	} else if begin.Tool == editdoc.BrushComposite {
		if err := editdoc.ValidateCompositeBrush(begin.Composite); err != nil {
			return 0, err
		}
		structure := begin.Composite.Structure
		if structure.Kind != editdoc.CompositeDeep && structure.Kind != editdoc.CompositeShallow && structure.Kind != editdoc.CompositeCliff {
			return 0, nil
		}
		if structure.CliffID == nil {
			return 0, editdoc.ErrInvalidEdit
		}
		target = *structure.CliffID
	} else {
		return 0, nil
	}
	snapshot, err := d.ReadTerrainCliffPalette(revision)
	if err != nil {
		return 0, err
	}
	for _, id := range snapshot.CliffIDs {
		if id == target {
			return 0, nil
		}
	}
	runtime, err := d.TerrainRuntime(snapshot.DocID, revision)
	if err != nil {
		return 0, err
	}
	quote, err := p.QuoteCliffPrefix(runtime.Catalog, snapshot.CliffIDs, target)
	return quote.AdditionalPeakBytes, err
}

// 混合计划只读同体binding摘要，不把整root伪装成单一水作者来源。
type hostTerrainPlanWaterState struct {
	hasBinding, composite, beforeCreated, afterCreated bool
	catalog, definition                                [32]byte
	ensureCount                                        uint32
	firstEnsureOrder, lastEnsureOrder                  uint64
}

func readHostTerrainPlanWaterState(plan *editdoc.TerrainPlan) (hostTerrainPlanWaterState, error) {
	var state hostTerrainPlanWaterState
	if plan == nil {
		return state, nil
	}
	if plan.Info().Kind == editdoc.TerrainPlanComposite {
		if err := plan.ValidateCompositeSeal(); err != nil {
			return state, err
		}
		i, ok := plan.CompositeInfo()
		if !ok {
			return state, editdoc.ErrInvalidEdit
		}
		state.composite = true
		if !i.HasWaterBinding {
			return state, nil
		}
		state.hasBinding, state.beforeCreated, state.afterCreated = true, i.BeforeCreated, i.AfterCreated
		state.catalog, state.definition = i.WaterCatalogKey, i.WaterDefinitionKey
		state.ensureCount, state.firstEnsureOrder, state.lastEnsureOrder = i.EnsureCount, i.FirstEnsureOrder, i.LastEnsureOrder
	} else if i, ok := plan.WaterInfo(); ok {
		state.hasBinding, state.beforeCreated, state.afterCreated = true, i.BeforeCreated, i.AfterCreated
		state.catalog, state.definition = i.CatalogKey, i.DefinitionKey
	}
	if state.composite && state.hasBinding && (state.catalog == ([32]byte{}) || state.definition == ([32]byte{}) || state.beforeCreated && !state.afterCreated) {
		return hostTerrainPlanWaterState{}, editdoc.ErrInvalidEdit
	}
	if state.composite && state.ensureCount != 0 && (state.firstEnsureOrder <= plan.Info().BeforeOrder || state.lastEnsureOrder < state.firstEnsureOrder || state.lastEnsureOrder > plan.Info().AfterOrder) {
		return hostTerrainPlanWaterState{}, editdoc.ErrInvalidEdit
	}
	return state, nil
}

func preparedAuthorWaterBinding(p *sceneimport.Prepared) *editdoc.TerrainWaterBinding {
	if p == nil || p.Water == nil || p.Scene.WaterResources == nil || p.Scene.NativePoints == nil || p.WaterPreparation.State != "complete" || len(p.Water.Source.Definitions) != 1 {
		return nil
	}
	d := p.Water.Source.Definitions[0]
	native := p.Scene.NativePoints.Info()
	source := sha256.Sum256(append(append([]byte("v3/water-author-source/1"), d.Key[:]...), native.SourceSHA[:]...))
	return &editdoc.TerrainWaterBinding{CatalogKey: [32]byte(p.Scene.WaterResources.Info().CatalogHash), DefinitionKey: [32]byte(d.Key), SourceKey: source, HeightOffset: d.HeightOffset, DeepLevel: d.DeepLevel, InitiallyCreated: p.Scene.Water != nil, NativePoints: p.Scene.NativePoints}
}

func newPreparedWaterClock(p *sceneimport.Prepared) (*waterClock, error) {
	if p == nil {
		return nil, errors.New("水clock缺少准备目录")
	}
	if p.Water == nil || p.Scene.WaterResources == nil && p.Scene.Water == nil {
		return newWaterClock(p.Scene.Water)
	}
	w, err := newWaterClock(&p.Water.Source)
	if err != nil {
		return nil, err
	}
	w.created = p.Scene.Water != nil
	return w, nil
}

// 逻辑ensure只接纳一次；GPU失败后的同尾重试不得重新构造或清phase。
func acceptWaterTransition(clock *playbackClock, p *sceneimport.Prepared, plan *editdoc.TerrainPlan) error {
	if plan == nil {
		return nil
	}
	i, err := readHostTerrainPlanWaterState(plan)
	if err != nil {
		return err
	}
	if !i.hasBinding {
		return nil
	}
	if clock == nil || clock.water == nil || p == nil || p.Scene.WaterResources == nil || i.catalog != [32]byte(p.Scene.WaterResources.Info().CatalogHash) || i.catalog != [32]byte(clock.water.catalog) {
		return errors.New("真实ensure水目录/clock来源不符")
	}
	if i.composite && (p.Water == nil || len(p.Water.Source.Definitions) != 1 || i.definition != [32]byte(p.Water.Source.Definitions[0].Key)) {
		return errors.New("真实ensure水定义与同体准备来源不符")
	}
	w := clock.water
	order := plan.Info().AfterOrder
	if order <= w.acceptedOrder {
		if order != w.acceptedOrder || w.created != i.afterCreated {
			return errors.New("真实ensure旧Order或生命周期重放冲突")
		}
		return nil
	}
	if w.created != i.beforeCreated || i.beforeCreated && !i.afterCreated {
		return errors.New("真实ensure前驱或暖类型生命周期冲突")
	}
	w.created, w.acceptedOrder = i.afterCreated, order
	return nil
}

func publishWaterMirror(p *sceneimport.Prepared, clock *playbackClock, plan *editdoc.TerrainPlan) error {
	if p == nil || plan == nil {
		return nil
	}
	info, err := readHostTerrainPlanWaterState(plan)
	if err != nil {
		return err
	}
	if native := plan.NativeAfter(); native != nil {
		p.Scene.NativePoints = native
	}
	if info.hasBinding && p.Water != nil {
		if info.afterCreated {
			source := p.Water.Source
			if clock != nil && clock.water != nil && clock.water.input() != nil {
				source.Phase = *clock.water.input()
			}
			p.Scene.Water = &source
		}
		if p.Shore != nil {
			copy := *p.Shore
			copy.Rules.TypeCreated = info.afterCreated
			p.Shore = &copy
		}
	}
	delta := plan.CliffPaletteDelta()
	if delta.Transition != nil && p.Cliffs != nil && p.Cliffs.Topology != nil {
		p.Terrain.CliffIDs = append([][4]byte(nil), delta.AfterCliffIDs...)
		p.Cliffs.Topology.Catalog = delta.Transition.AfterCatalog()
	}
	return nil
}

func trustedWaterPlan(plan *editdoc.TerrainPlan) bool {
	if plan == nil {
		return false
	}
	i, ok := plan.WaterInfo()
	return ok && i.CatalogKey != ([32]byte{}) && (i.Origin == editdoc.TerrainWaterOriginDeepShallow || i.Origin == editdoc.TerrainWaterOriginCliffTail)
}

func preparedWaterCatalog(p *sceneimport.Prepared) render.AssetKey {
	if p != nil && p.Scene.WaterResources != nil {
		return p.Scene.WaterResources.Info().CatalogHash
	}
	if p != nil && p.Scene.Water != nil {
		return p.Scene.Water.Phase.CatalogHash
	}
	return render.AssetKey{}
}

package render

import (
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 证明只在同一owner调用窗口内借用；不成为可从协议构造的权限或第二份作者根。
type terrainSpecialProof struct {
	plan                        *editdoc.TerrainPlan
	transition                  *editdoc.SpecialTransition
	beforeSurface, afterSurface AssetKey
	universe                    AssetKey
}

func specialStateKeys(state *cliff.State) (runtime, author AssetKey) {
	if state == nil || state.SpecialRuntime() == nil {
		return
	}
	d := state.SpecialRuntime()
	return AssetKey(d.Info().Key), AssetKey(d.AuthorKey())
}

// 特殊作者权取私有parent/trace证明，不由7B、布尔或两个键的净差反推。
func validateSpecialTerrainPlan(p *editdoc.TerrainPlan, before *cliff.State, expectedUniverse AssetKey) (*terrainSpecialProof, error) {
	if p == nil {
		return nil, nil
	}
	if before == nil || p.AfterSurface() == nil {
		return nil, fmt.Errorf("%w：special转移缺实际地表前后根", ErrConflict)
	}
	after := p.AfterSurface()
	beforeRuntime, beforeAuthor := specialStateKeys(before)
	afterRuntime, afterAuthor := specialStateKeys(after)
	t := p.SpecialTransition()
	if t == nil {
		if p.Info().Kind == editdoc.TerrainPlanSpecial {
			return nil, fmt.Errorf("%w：特殊作者缺原序转移证明", ErrConflict)
		}
		if beforeRuntime != afterRuntime || beforeAuthor != afterAuthor {
			return nil, fmt.Errorf("%w：special根变化缺受信转移", ErrConflict)
		}
		return nil, nil
	}
	i, parent := t.Info(), p.Info()
	catalog := before.TopologyCatalog()
	if expectedUniverse == (AssetKey{}) || catalog == nil || catalog.Info().UniverseKey != cliff.Key(expectedUniverse) || i.UniverseKey != cliff.Key(expectedUniverse) || i.DocID != parent.DocID || i.CommandID != parent.CommandID || i.BaseRevision != parent.BaseRevision || i.Revision != parent.Revision || i.BeforeOrder != parent.BeforeOrder || i.AfterOrder != parent.AfterOrder || i.History != parent.History || AssetKey(i.BeforeRuntimeKey) != beforeRuntime || AssetKey(i.AfterRuntimeKey) != afterRuntime || AssetKey(i.BeforeAuthorKey) != beforeAuthor || AssetKey(i.AfterAuthorKey) != afterAuthor || i.BeforeCatalogKey != before.TopologyCatalogKey() || i.AfterCatalogKey != after.TopologyCatalogKey() || AssetKey(i.BeforeNativeKey) != nativePointsKey(before.NativePoints()) || AssetKey(i.AfterNativeKey) != nativePointsKey(after.NativePoints()) || nativePointsKey(p.NativeBefore()) != nativePointsKey(before.NativePoints()) || nativePointsKey(p.NativeAfter()) != nativePointsKey(after.NativePoints()) || parent.BeforeSurfaceKey != before.Info().Key || parent.AfterSurfaceKey != after.Info().Key {
		return nil, fmt.Errorf("%w：special转移不是同体parent/资源/Native前后根", ErrConflict)
	}
	if after.TopologyCatalog() == nil || after.TopologyCatalog().Info().UniverseKey != cliff.Key(expectedUniverse) {
		return nil, fmt.Errorf("%w：special最终目录越出固定资源域", ErrConflict)
	}
	if err := t.Validate(before, cliff.Key(expectedUniverse)); err != nil {
		return nil, fmt.Errorf("%w：special原序转移证明：%w", ErrConflict, err)
	}
	// 规范化可能只改变Doc有效尾；运行键/canonical键相等仍须保实际作者事件和Order。
	return &terrainSpecialProof{plan: p, transition: t, beforeSurface: AssetKey(before.Info().Key), afterSurface: AssetKey(after.Info().Key), universe: expectedUniverse}, nil
}

func (p *terrainSpecialProof) matches(t *terrainData) bool {
	return p != nil && p.plan != nil && p.transition != nil && p.plan.SpecialTransition() == p.transition && t != nil && t.state != nil && AssetKey(t.state.Info().Key) == p.beforeSurface && p.plan.AfterSurface() != nil && AssetKey(p.plan.AfterSurface().Info().Key) == p.afterSurface && p.universe != (AssetKey{}) && t.cliffResources == p.universe
}

func (p *terrainSpecialProof) allowsRampChange(t *terrainData, point TerrainPointChange) bool {
	if !p.matches(t) {
		return false
	}
	history := p.plan.Info().History && p.transition.Info().History
	if !history && !(point.Before[4]&0x10 != 0 && point.After[4]&0x10 == 0) {
		return false
	}
	// 历史方向只由A的私有原登记/回放槽与完整同parent净证授予，不由History标量推断。
	return p.transition.AllowsRampChange(cliff.PointChange{Index: cliff.PointID(point.Index), Before: point.Before, After: point.After})
}

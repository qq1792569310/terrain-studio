package render

import (
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 只在已封外层的预算门之后遍历；子段没有独立公开Apply资格。
func validateTerrainBatch(p *editdoc.TerrainPlan, surface *cliff.State, extra *blight.State, native *water.NativePointView, universe AssetKey) error {
	if p == nil {
		return nil
	}
	if err := validateTerrainConsumerSeals(p); err != nil {
		return err
	}
	composite, mixed := p.CompositeInfo()
	if p.StageCount() == 0 {
		if mixed {
			return fmt.Errorf("%w：组合缺少真实子阶段", ErrConflict)
		}
		return nil
	}
	if _, err := validateSpecialTerrainPlan(p, surface, universe); err != nil {
		return err
	}
	root := p.Info()
	limit := 3
	if mixed {
		limit = 5
		if composite.ActualStageCount != uint32(p.StageCount()) || composite.StagesKey != root.StagesKey || composite.DocID != root.DocID || composite.BaseRevision != root.BaseRevision || composite.Revision != root.Revision {
			return fmt.Errorf("%w：组合外层身份或实际阶段数不同", ErrConflict)
		}
		if composite.Mode != editdoc.TerrainCompositeForward && (p.StageCount() != 1 || root.RandomDraws != 0) {
			return fmt.Errorf("%w：组合历史必须只有一个真实回放阶段", ErrConflict)
		}
	}
	if !mixed && root.Kind != editdoc.TerrainPlanWater || root.StagesKey == ([32]byte{}) || p.StageCount() > limit || native == nil || nativePointsKey(native) != nativePointsKey(p.NativeBefore()) {
		return fmt.Errorf("%w：水阶段束缺受信外层/真实Native前驱", ErrConflict)
	}
	order := root.BeforeOrder
	created := composite.BeforeCreated
	for ordinal := 0; ordinal < p.StageCount(); ordinal++ {
		stage, err := p.Stage(ordinal)
		if err != nil || stage == nil || stage == p || stage.StageCount() != 0 || stage.AfterSurface() == nil || stage.AfterBlight() == nil {
			return fmt.Errorf("%w：水子阶段目录无效", ErrConflict)
		}
		i := stage.Info()
		if i.DocID != root.DocID || i.Revision != root.Revision || i.BeforeOrder != order || order == ^uint64(0) || i.AfterOrder != order+1 || surface == nil || extra == nil || i.BeforeSurfaceKey != surface.Info().Key || i.BeforeBlightKey != extra.Info().Key || nativePointsKey(stage.NativeBefore()) != nativePointsKey(native) || stage.NativeAfter() == nil {
			return fmt.Errorf("%w：水子阶段%d前驱/Order断开", ErrConflict, ordinal)
		}
		if mixed {
			v, e := p.CompositeStageInfo(ordinal)
			if e != nil {
				return e
			}
			if v.Index != uint32(ordinal) || v.ParentStagesKey != composite.StagesKey || v.DocID != composite.DocID || v.CommandID != composite.CommandID || v.StrokeID != composite.StrokeID || v.BaseRevision != composite.BaseRevision || v.Revision != composite.Revision || v.Sequence != composite.Sequence || v.BeforeOrder != order || v.AfterOrder != i.AfterOrder || v.BeforeNativeKey != [32]byte(nativePointsKey(native)) || v.AfterNativeKey != [32]byte(nativePointsKey(stage.NativeAfter())) || v.BeforeSurfaceKey != surface.Info().Key || v.AfterSurfaceKey != stage.AfterSurface().Info().Key || v.BeforeBlightKey != extra.Info().Key || v.AfterBlightKey != stage.AfterBlight().Info().Key || v.BeforeGroundStamp != surface.Info().GroundStamp || v.AfterGroundStamp != stage.AfterSurface().Info().GroundStamp || v.BeforePaletteKey != surface.PaletteKey() || v.AfterPaletteKey != stage.AfterSurface().PaletteKey() || v.BeforeCreated != created || created && !v.AfterCreated || v.DrawEnd < v.DrawStart || v.DrawEnd > root.RandomDraws {
				return fmt.Errorf("%w：组合子阶段%d真实前缀断开", ErrConflict, ordinal)
			}
			if composite.Mode != editdoc.TerrainCompositeForward && v.Source != editdoc.TerrainCompositeHistoryReplay {
				return fmt.Errorf("%w：历史阶段不是私有回放来源", ErrConflict)
			}
			beforeRuntime, beforeAuthor := specialStateKeys(surface)
			afterRuntime, afterAuthor := specialStateKeys(stage.AfterSurface())
			if v.BeforeCatalogKey != surface.TopologyCatalogKey() || v.AfterCatalogKey != stage.AfterSurface().TopologyCatalogKey() || AssetKey(v.BeforeSpecialRuntimeKey) != beforeRuntime || AssetKey(v.BeforeSpecialAuthorKey) != beforeAuthor || AssetKey(v.AfterSpecialRuntimeKey) != afterRuntime || AssetKey(v.AfterSpecialAuthorKey) != afterAuthor {
				return fmt.Errorf("%w：组合catalog/special真实前缀不同", ErrConflict)
			}
			if e = validateCompositeTileQuery(surface, native, root.DocID); e != nil {
				return e
			}
			if e = validateCompositeTileQuery(stage.AfterSurface(), stage.NativeAfter(), root.DocID); e != nil {
				return e
			}
			if v.BeforeTileQueryKey != surface.NativeTileQueryInfo().StateKey || v.AfterTileQueryKey != stage.AfterSurface().NativeTileQueryInfo().StateKey {
				return fmt.Errorf("%w：组合逻辑query前后根不同", ErrConflict)
			}
			created = v.AfterCreated
		}
		if _, err = validateSpecialTerrainPlan(stage, surface, universe); err != nil {
			return err
		}
		if err = validateCliffPrefixPlan(stage, surface, universe); err != nil {
			return err
		}
		if err = CheckTerrainPlanBudget(stage); err != nil {
			return err
		}
		seen := make(map[cliff.PointID]bool)
		for _, point := range stage.PointChanges() {
			if seen[point.Index] {
				return fmt.Errorf("%w：阶段净证重复点", ErrConflict)
			}
			seen[point.Index] = true
			before, e := native.AuthorPoint(uint32(point.Index))
			if e != nil {
				return e
			}
			after, e := stage.NativeAfter().AuthorPoint(uint32(point.Index))
			if e != nil {
				return e
			}
			if before != point.Before || after != point.After {
				return fmt.Errorf("%w：阶段完整7B不是实际Native正文", ErrConflict)
			}
		}
		for _, action := range stage.SchedulePatch().Actions {
			switch action.Kind {
			case cliff.ScheduleBuild, cliff.ScheduleHeight, cliff.ScheduleWater, cliff.ScheduleShore, cliff.ScheduleDestroy:
				return fmt.Errorf("%w：水作者子阶段伪造后继驻留构造", ErrConflict)
			}
		}
		surface, extra, native, order = stage.AfterSurface(), stage.AfterBlight(), stage.NativeAfter(), i.AfterOrder
	}
	if surface == nil || extra == nil || order != root.AfterOrder || surface.Info().Key != root.AfterSurfaceKey || extra.Info().Key != root.AfterBlightKey || nativePointsKey(native) != nativePointsKey(p.NativeAfter()) {
		return fmt.Errorf("%w：水阶段末根与外层终点不同", ErrConflict)
	}
	if mixed && created != composite.AfterCreated {
		return fmt.Errorf("%w：组合水Created末端不同", ErrConflict)
	}
	return nil
}

// 小值封口在任何bundle或map之前执行；旧合法无trace计划仍沿旧门。
func validateTerrainConsumerSeals(p *editdoc.TerrainPlan) error {
	if p == nil {
		return ErrInvalidInput
	}
	if err := p.ValidateCompositeSeal(); err != nil {
		return err
	}
	return p.ValidateMarkerTraceSeal()
}

func validateCompositeTileQuery(s *cliff.State, native *water.NativePointView, doc string) error {
	if s == nil || native == nil {
		return ErrConflict
	}
	q, n := s.NativeTileQueryInfo(), native.Info()
	if q.DocID != doc || q.SourceSHA != n.SourceSHA || q.LayoutKey != s.Info().LayoutKey || q.EditorTerrainMode != 1 || !q.RulesAbsent || q.Representation != cliff.NativeTileQueryKnownUniform00 || q.TargetValue != 0 || q.QueryValue != 0 || q.ValueBufferBytes != 0 || q.Width+1 != n.Width || q.Height+1 != n.Height || q.RowStride != q.Width || q.Order != s.ScheduleInfo().Order || q.SourceProfileKey == (cliff.Key{}) || q.StateKey == (cliff.Key{}) || q.TargetRoleKey == (cliff.Key{}) || q.QueryRoleKey == (cliff.Key{}) || q.TargetRoleKey == q.QueryRoleKey {
		return fmt.Errorf("%w：组合Mode1逻辑query缺真实来源", ErrConflict)
	}
	return nil
}

func validateNativeNet(points []TerrainPointChange, before, after *water.NativePointView) error {
	if before == nil && after == nil {
		return nil
	}
	if before == nil || after == nil {
		return fmt.Errorf("%w：Native根不能从裸7B增删", ErrConflict)
	}
	for _, point := range points {
		b, err := before.AuthorPoint(point.Index)
		if err != nil {
			return err
		}
		a, err := after.AuthorPoint(point.Index)
		if err != nil {
			return err
		}
		if b != point.Before || a != point.After {
			return fmt.Errorf("%w：作者净7B不是同Native前后值", ErrConflict)
		}
	}
	return nil
}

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
	if p == nil || p.StageCount() == 0 {
		return nil
	}
	if _, err := validateSpecialTerrainPlan(p, surface, universe); err != nil {
		return err
	}
	root := p.Info()
	if root.Kind != editdoc.TerrainPlanWater || root.StagesKey == ([32]byte{}) || p.StageCount() > 3 || native == nil || nativePointsKey(native) != nativePointsKey(p.NativeBefore()) {
		return fmt.Errorf("%w：水阶段束缺受信外层/真实Native前驱", ErrConflict)
	}
	order := root.BeforeOrder
	for ordinal := 0; ordinal < p.StageCount(); ordinal++ {
		stage, err := p.Stage(ordinal)
		if err != nil || stage == nil || stage == p || stage.StageCount() != 0 {
			return fmt.Errorf("%w：水子阶段目录无效", ErrConflict)
		}
		i := stage.Info()
		if i.DocID != root.DocID || i.Revision != root.Revision || i.BeforeOrder != order || order == ^uint64(0) || i.AfterOrder != order+1 || surface == nil || extra == nil || i.BeforeSurfaceKey != surface.Info().Key || i.BeforeBlightKey != extra.Info().Key || nativePointsKey(stage.NativeBefore()) != nativePointsKey(native) || stage.NativeAfter() == nil {
			return fmt.Errorf("%w：水子阶段%d前驱/Order断开", ErrConflict, ordinal)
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

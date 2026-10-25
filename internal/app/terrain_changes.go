package app

import (
	"errors"
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 分类只认完整7B净证；Dirty、工具名和renderer支持均不能授权作者位。
func terrainChangeKinds(points []editdoc.TerrainPointChange, trusted ...bool) (render.TerrainChangeMask, error) {
	ramp := len(trusted) > 0 && trusted[0]
	water := len(trusted) > 1 && trusted[1]
	special := len(trusted) > 2 && trusted[2]
	return terrainChangeKindsChecked(points, ramp, water, func(p editdoc.TerrainPointChange) bool {
		return special && p.Before[4]&0x10 != 0 && p.After[4]&0x10 == 0
	})
}

func terrainChangeKindsFromPlan(points []editdoc.TerrainPointChange, plan *editdoc.TerrainPlan, ramp, water bool) (render.TerrainChangeMask, error) {
	return terrainChangeKindsChecked(points, ramp, water, func(p editdoc.TerrainPointChange) bool { return specialRampAllowed(plan, p) })
}

func specialRampAllowed(plan *editdoc.TerrainPlan, p editdoc.TerrainPointChange) bool {
	if plan == nil || plan.SpecialTransition() == nil || plan.NativeAfter() == nil || p.X < 0 || p.Y < 0 {
		return false
	}
	width := plan.NativeAfter().Info().Width
	return plan.SpecialTransition().AllowsRampChange(cliff.PointChange{Index: cliff.PointID(uint32(p.Y)*width + uint32(p.X)), Before: p.Before, After: p.After})
}

func terrainChangeKindsChecked(points []editdoc.TerrainPointChange, ramp, water bool, allowSpecial func(editdoc.TerrainPointChange) bool) (render.TerrainChangeMask, error) {
	var out render.TerrainChangeMask
	seen := map[[2]int]bool{}
	for _, p := range points {
		id := [2]int{p.X, p.Y}
		if seen[id] {
			return 0, errors.New("地形净证点重复")
		}
		seen[id] = true
		blocked := byte(0xd0)
		if ramp {
			blocked = 0x40
		}
		if water {
			blocked = 0
		}
		if allowSpecial != nil && allowSpecial(p) {
			blocked &^= 0x10
		}
		if (p.Before[1]^p.After[1])&0xc0 != 0 || (p.Before[3]^p.After[3])&0xc0 != 0 || !water && (p.Before[2] != p.After[2] || p.Before[3] != p.After[3]) || (p.Before[4]^p.After[4])&blocked != 0 {
			return 0, errors.New("地形净证改变高度低14位、地表材质或荒芜以外作者位")
		}
		if (p.Before[4]^p.After[4])&0x10 != 0 {
			out |= render.TerrainChangeRamp
		}
		if p.Before[2] != p.After[2] || (p.Before[3]^p.After[3])&63 != 0 {
			out |= render.TerrainChangeWaterRaw
		}
		if (p.Before[4]^p.After[4])&0x40 != 0 {
			out |= render.TerrainChangeWaterFlag
		}
		if (p.Before[5]^p.After[5])&0xe0 != 0 || p.Before[6] != p.After[6] {
			out |= render.TerrainChangeTopology
		}
		if p.Before[0] != p.After[0] || (p.Before[1]^p.After[1])&63 != 0 {
			out |= render.TerrainChangeHeightLow14
		}
		if (p.Before[4]^p.After[4])&0xaf != 0 || (p.Before[5]^p.After[5])&31 != 0 {
			out |= render.TerrainChangeGroundMaterial
		}
	}
	return out, nil
}
func terrainDirty(mask editdoc.DirtyMask, cliffs bool) (render.DirtyMask, error) {
	const known = editdoc.DirtyGeometry | editdoc.DirtyGroundMaterial | editdoc.DirtyCliff | editdoc.DirtyWater | editdoc.DirtyShoreline | editdoc.DirtyBounds | editdoc.DirtyGroundedObjects | editdoc.DirtyPathing
	if mask&^known != 0 {
		return 0, fmt.Errorf("未知作者dirty位%#x", mask&^known)
	}
	if !cliffs && mask&editdoc.DirtyCliff != 0 {
		return 0, errors.New("旧场景没有完整崖坡派生")
	}
	var out render.DirtyMask
	for _, p := range []struct {
		from editdoc.DirtyMask
		to   render.DirtyMask
	}{{editdoc.DirtyGeometry, render.DirtyGeometry | render.DirtyNormals | render.DirtyShadeReceiver}, {editdoc.DirtyGroundMaterial, render.DirtyGroundMaterial}, {editdoc.DirtyCliff, render.DirtyCliff}, {editdoc.DirtyWater, render.DirtyWater}, {editdoc.DirtyShoreline, render.DirtyShoreline}, {editdoc.DirtyBounds, render.DirtyBounds}, {editdoc.DirtyGroundedObjects, render.DirtyGroundedObjects}} {
		if mask&p.from != 0 {
			out |= p.to
		}
	}
	// Pathing仅CPU；Shoreline由同体资格证明真实消费者，按实际潜在范围转交。
	return out, nil
}
func heightPointIDs(points []editdoc.TerrainPointChange, width int) []cliff.PointID {
	var ids []cliff.PointID
	for _, p := range points {
		if p.Before[0] != p.After[0] || (p.Before[1]^p.After[1])&63 != 0 {
			ids = append(ids, cliff.PointID(p.Y*width+p.X))
		}
	}
	return ids
}
func terrainToolAvailable(tool string, prepared, blightReady bool, supported, height int) bool {
	if tool == "blight" {
		return blightReady && supported > 0
	}
	if tool == "texture" {
		return supported > 0
	}
	if brushTool(tool) {
		if prepared {
			return height > 0
		}
		return supported > 0
	}
	return true
}

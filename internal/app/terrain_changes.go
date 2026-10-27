package app

import (
	"errors"
	"fmt"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 两类私有证明先于任何导出；旧工具没有marker trace仍沿合法旧流。
func validateHostTerrainProofs(plan *editdoc.TerrainPlan) error {
	if plan == nil {
		return nil
	}
	if plan.Info().Kind == editdoc.TerrainPlanComposite {
		if err := plan.ValidateCompositeSeal(); err != nil {
			return err
		}
	}
	return plan.ValidateMarkerTraceSeal()
}

type compositeReplayChain struct{ first, last uint32 }

func compositeReplayWorkspace(plan *editdoc.TerrainPlan) (uint64, error) {
	if plan == nil || plan.Info().Kind != editdoc.TerrainPlanComposite {
		return 0, nil
	}
	if err := plan.ValidateCompositeSeal(); err != nil {
		return 0, err
	}
	i, ok := plan.CompositeInfo()
	if !ok {
		return 0, editdoc.ErrInvalidEdit
	}
	if i.Mode == editdoc.TerrainCompositeForward || i.ReplayProofCount == 0 {
		return uint64(unsafe.Sizeof(compositeTerrainAuthorization{})), nil
	}
	// map沿项目声明模型计账，不把该声明冒Go heap实测；next仅存无根ordinal。
	return terrainMemoryBytes(
		terrainMemoryPart{1, uint64(unsafe.Sizeof(compositeTerrainAuthorization{}))},
		terrainMemoryPart{1, uint64(unsafe.Sizeof(map[uint32]compositeReplayChain{}))},
		terrainMemoryPart{uint64(i.ReplayProofCount), 2*(uint64(unsafe.Sizeof(uint32(0)))+uint64(unsafe.Sizeof(compositeReplayChain{}))) + 64 + uint64(unsafe.Sizeof(uint32(0)))},
	)
}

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
	if plan != nil && plan.Info().Kind == editdoc.TerrainPlanComposite {
		authority, err := newCompositeTerrainAuthorization(plan)
		if err != nil {
			return 0, err
		}
		defer authority.clear()
		return compositeTerrainChangeKinds(points, &authority)
	}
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

const compositeReplayEnd = ^uint32(0)

// 只在已持C桥信用的调用期保存纯ordinal索引，绝不把history数组借出Document。
type compositeTerrainAuthorization struct {
	plan       *editdoc.TerrainPlan
	mode       editdoc.TerrainCompositeMode
	stages     [5]*editdoc.TerrainPlan
	stageCount int
	heads      map[uint32]compositeReplayChain
	next       []uint32
}

func (a *compositeTerrainAuthorization) clear() { *a = compositeTerrainAuthorization{} }

func compositeSourceValid(source editdoc.TerrainCompositeSource) bool {
	switch source {
	case editdoc.TerrainCompositeCliff, editdoc.TerrainCompositeWaterWrite, editdoc.TerrainCompositeWaterPlateau,
		editdoc.TerrainCompositeWaterCliffFlatten, editdoc.TerrainCompositeRamp, editdoc.TerrainCompositeGround,
		editdoc.TerrainCompositeBlight, editdoc.TerrainCompositeNothing, editdoc.TerrainCompositeUnnothing,
		editdoc.TerrainCompositeHeight:
		return true
	}
	return false
}

func compositeNativeAuthorMasks() [7]uint32 {
	return [7]uint32{0x3fff, 0xfffc0000, 0x00ffff0f, 0xd6}
}

func newCompositeTerrainAuthorization(plan *editdoc.TerrainPlan) (out compositeTerrainAuthorization, err error) {
	if plan == nil || plan.Info().Kind != editdoc.TerrainPlanComposite {
		return out, editdoc.ErrInvalidEdit
	}
	if err = validateHostTerrainProofs(plan); err != nil {
		return out, err
	}
	info, ok := plan.CompositeInfo()
	if !ok || plan.NativeBefore() == nil || plan.NativeAfter() == nil {
		return out, editdoc.ErrInvalidEdit
	}
	out.plan, out.mode = plan, info.Mode
	defer func() {
		if err != nil {
			out.clear()
		}
	}()
	if info.Mode == editdoc.TerrainCompositeForward {
		out.stageCount = plan.StageCount()
		if out.stageCount < 1 || out.stageCount > len(out.stages) || uint32(out.stageCount) != info.ActualStageCount {
			return out, editdoc.ErrInvalidEdit
		}
		for n := 0; n < out.stageCount; n++ {
			stage, e := plan.Stage(n)
			if e != nil {
				return out, e
			}
			s, e := plan.CompositeStageInfo(n)
			if e != nil {
				return out, e
			}
			if stage == nil || !compositeSourceValid(s.Source) || s.Index != uint32(n) || s.ParentStagesKey != info.StagesKey ||
				s.DocID != info.DocID || s.CommandID != info.CommandID || s.BaseRevision != info.BaseRevision || s.Revision != info.Revision ||
				stage.NativeBefore() == nil || stage.NativeAfter() == nil || s.BeforeNativeKey != stage.NativeBefore().Info().Key || s.AfterNativeKey != stage.NativeAfter().Info().Key {
				return out, editdoc.ErrInvalidEdit
			}
			out.stages[n] = stage
		}
		return out, nil
	}
	if info.Mode != editdoc.TerrainCompositeUndo && info.Mode != editdoc.TerrainCompositeRedo || plan.StageCount() != 1 {
		return out, editdoc.ErrInvalidEdit
	}
	stageInfo, e := plan.CompositeStageInfo(0)
	if e != nil || stageInfo.Source != editdoc.TerrainCompositeHistoryReplay {
		if e != nil {
			return out, e
		}
		return out, editdoc.ErrInvalidEdit
	}
	if info.ReplayProofCount == 0 {
		return out, nil
	}
	out.heads = make(map[uint32]compositeReplayChain, info.ReplayProofCount)
	out.next = make([]uint32, info.ReplayProofCount)
	masks := compositeNativeAuthorMasks()
	for ordinal := uint32(0); ordinal < info.ReplayProofCount; ordinal++ {
		out.next[ordinal] = compositeReplayEnd
		proof, e := plan.CompositeReplayPoint(ordinal)
		if e != nil {
			return out, e
		}
		if !compositeSourceValid(proof.SourceKind) || proof.WriteRole < editdoc.TerrainCompositeDirect || proof.WriteRole > editdoc.TerrainCompositeDerivedDisplay {
			return out, editdoc.ErrInvalidEdit
		}
		for n, bits := range proof.ActualAuthorBits {
			if bits&^masks[n] != 0 {
				return out, editdoc.ErrInvalidEdit
			}
		}
		if _, e = plan.NativeBefore().Record(proof.TargetSlot); e != nil {
			return out, e
		}
		if _, e = plan.NativeAfter().Record(proof.TargetSlot); e != nil {
			return out, e
		}
		chain, exists := out.heads[proof.TargetSlot]
		if !exists {
			out.heads[proof.TargetSlot] = compositeReplayChain{ordinal, ordinal}
		} else {
			out.next[chain.last] = ordinal
			chain.last = ordinal
			out.heads[proof.TargetSlot] = chain
		}
	}
	return out, nil
}

func compositePointAuthorBits(point editdoc.TerrainPointChange) ([7]uint32, error) {
	var bits [7]uint32
	var changed [7]byte
	for n := range changed {
		changed[n] = point.Before[n] ^ point.After[n]
	}
	if changed[1]&0xc0 != 0 || changed[3]&0x80 != 0 {
		return bits, editdoc.ErrUnsupported
	}
	bits[0] = uint32(changed[0]) | uint32(changed[1]&63)<<8
	bits[1] = (uint32(changed[2]) | uint32(changed[3]&63)<<8) << 18
	bits[2] = uint32(changed[4]&15) | uint32(changed[5])<<8 | uint32(changed[6])<<16
	for _, pair := range [4][2]uint32{{0x10, 2}, {0x20, 4}, {0x40, 0x10}, {0x80, 0x40}} {
		if uint32(changed[4])&pair[0] != 0 {
			bits[3] |= pair[1]
		}
	}
	if changed[3]&0x40 != 0 {
		bits[3] |= 0x80
	}
	return bits, nil
}

func (a *compositeTerrainAuthorization) authorize(point editdoc.TerrainPointChange) error {
	if a.plan == nil || point.X < 0 || point.Y < 0 {
		return editdoc.ErrInvalidEdit
	}
	layout := a.plan.NativeBefore().Info()
	if uint64(point.X) >= uint64(layout.Width) || uint64(point.Y) >= uint64(layout.Height) {
		return editdoc.ErrInvalidEdit
	}
	slot := uint32(point.Y)*layout.Width + uint32(point.X)
	before, err := a.plan.NativeBefore().AuthorPoint(slot)
	if err != nil {
		return err
	}
	after, err := a.plan.NativeAfter().AuthorPoint(slot)
	if err != nil {
		return err
	}
	if before != point.Before || after != point.After {
		return editdoc.ErrInvalidEdit
	}
	wanted, err := compositePointAuthorBits(point)
	if err != nil {
		return err
	}
	var granted [7]uint32
	if a.mode == editdoc.TerrainCompositeForward {
		masks := compositeNativeAuthorMasks()
		for n := 0; n < a.stageCount; n++ {
			stage := a.stages[n]
			b, e := stage.NativeBefore().Record(slot)
			if e != nil {
				return e
			}
			z, e := stage.NativeAfter().Record(slot)
			if e != nil {
				return e
			}
			// Source/内部WriteRole由私有seal校真；只取本叶该槽真正改变的作者位。
			for word, mask := range masks {
				granted[word] |= ((b.KnownMask[word] ^ z.KnownMask[word]) | ((b.Words[word] ^ z.Words[word]) & (b.KnownMask[word] | z.KnownMask[word]))) & mask
			}
		}
	} else if chain, ok := a.heads[slot]; ok {
		for ordinal := chain.first; ordinal != compositeReplayEnd; ordinal = a.next[ordinal] {
			if ordinal >= uint32(len(a.next)) {
				return editdoc.ErrInvalidEdit
			}
			proof, e := a.plan.CompositeReplayPoint(ordinal)
			if e != nil {
				return e
			}
			if proof.TargetSlot != slot {
				return editdoc.ErrInvalidEdit
			}
			for word, bits := range proof.ActualAuthorBits {
				granted[word] |= bits
			}
		}
	}
	for word, bits := range wanted {
		if bits&^granted[word] != 0 {
			return fmt.Errorf("%w：组合净证缺少slot=%d word=%d的真实来源位", editdoc.ErrUnsupported, slot, word)
		}
	}
	return nil
}

func compositeTerrainChangeKinds(points []editdoc.TerrainPointChange, authority *compositeTerrainAuthorization) (render.TerrainChangeMask, error) {
	var kinds render.TerrainChangeMask
	seen := make(map[[2]int]bool, len(points))
	for _, point := range points {
		xy := [2]int{point.X, point.Y}
		if seen[xy] {
			return 0, editdoc.ErrInvalidEdit
		}
		seen[xy] = true
		if err := authority.authorize(point); err != nil {
			return 0, err
		}
		kinds |= terrainPointKinds(point)
	}
	return kinds, nil
}

func terrainPointKinds(point editdoc.TerrainPointChange) render.TerrainChangeMask {
	var out render.TerrainChangeMask
	if (point.Before[4]^point.After[4])&0x10 != 0 {
		out |= render.TerrainChangeRamp
	}
	if point.Before[2] != point.After[2] || (point.Before[3]^point.After[3])&63 != 0 {
		out |= render.TerrainChangeWaterRaw
	}
	if (point.Before[4]^point.After[4])&0x40 != 0 {
		out |= render.TerrainChangeWaterFlag
	}
	if (point.Before[5]^point.After[5])&0xe0 != 0 || point.Before[6] != point.After[6] {
		out |= render.TerrainChangeTopology
	}
	if point.Before[0] != point.After[0] || (point.Before[1]^point.After[1])&63 != 0 {
		out |= render.TerrainChangeHeightLow14
	}
	if (point.Before[4]^point.After[4])&0xaf != 0 || (point.Before[5]^point.After[5])&31 != 0 || (point.Before[3]^point.After[3])&0x40 != 0 {
		out |= render.TerrainChangeGroundMaterial
	}
	return out
}

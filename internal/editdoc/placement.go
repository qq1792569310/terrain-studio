package editdoc

import (
	"fmt"
	"math"
	"sort"

	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/water"
)

const bucketWorldSize = 512

func placementValue(handle Handle, entry doo.Entry) Placement {
	return Placement{Handle: handle, TypeID: entry.TypeID, Variation: entry.Variation,
		Position: [3]float32{entry.X, entry.Y, entry.Z}, Angle: entry.Angle,
		Scale: [3]float32{entry.ScaleX, entry.ScaleY, entry.ScaleZ}, Flags: entry.Flags, Life: entry.Life, RuntimeAngle: entry.Angle}
}

func (d *Document) slot(handle Handle) (*placementSlot, bool) {
	if handle.Generation == 0 || uint64(handle.Slot) >= uint64(len(d.slots)) {
		return nil, false
	}
	s := &d.slots[int(handle.Slot)]
	return s, s.placement.Handle == handle
}

func finite(value float32) bool { return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0) }

func bucketFor(position [3]float32) (bucketKey, bool) {
	if !finite(position[0]) || !finite(position[1]) {
		return bucketKey{}, false
	}
	x, y := math.Floor(float64(position[0])/bucketWorldSize), math.Floor(float64(position[1])/bucketWorldSize)
	if x < math.MinInt64 || x >= math.MaxInt64 || y < math.MinInt64 || y >= math.MaxInt64 {
		return bucketKey{}, false
	}
	return bucketKey{int64(x), int64(y)}, true
}

func (d *Document) addBucket(p Placement) {
	key, ok := bucketFor(p.Position)
	if !ok {
		// 源记录原样保存；无法定位的旧记录不冒充可空间查询对象。
		return
	}
	if d.buckets[key] == nil {
		d.buckets[key] = make(map[Handle]struct{})
	}
	d.buckets[key][p.Handle] = struct{}{}
}

func (d *Document) removeBucket(p Placement) {
	key, ok := bucketFor(p.Position)
	if !ok {
		return
	}
	delete(d.buckets[key], p.Handle)
	if len(d.buckets[key]) == 0 {
		delete(d.buckets, key)
	}
}

func (d *Document) Placement(handle Handle) (Placement, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return Placement{}, false
	}
	slot, ok := d.slot(handle)
	if !ok || !slot.alive {
		return Placement{}, false
	}
	return slot.placement, true
}

// QueryPlacements 查询对象原点，结果按作者记录顺序稳定排列，不是模型包围盒拾取。
func (d *Document) QueryPlacements(bounds [4]float32) []Placement {
	for _, value := range bounds {
		if !finite(value) {
			return nil
		}
	}
	if bounds[0] > bounds[2] || bounds[1] > bounds[3] {
		return nil
	}
	lo, okLo := bucketFor([3]float32{bounds[0], bounds[1], 0})
	hi, okHi := bucketFor([3]float32{bounds[2], bounds[3], 0})
	if !okLo || !okHi {
		return nil
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return nil
	}
	out := make([]Placement, 0)
	visit := func(bucket map[Handle]struct{}) {
		for handle := range bucket {
			slot, ok := d.slot(handle)
			if !ok || !slot.alive {
				continue
			}
			p := slot.placement
			if p.Position[0] >= bounds[0] && p.Position[0] <= bounds[2] && p.Position[1] >= bounds[1] && p.Position[1] <= bounds[3] {
				out = append(out, p)
			}
		}
	}
	// 大选区只遍历已有桶，避免巨幅空白坐标区间产生无界循环。
	spanX, spanY := float64(hi.x)-float64(lo.x)+1, float64(hi.y)-float64(lo.y)+1
	if spanX*spanY > float64(len(d.buckets))*2+16 {
		for key, bucket := range d.buckets {
			if key.x >= lo.x && key.x <= hi.x && key.y >= lo.y && key.y <= hi.y {
				visit(bucket)
			}
		}
	} else {
		for y := lo.y; ; y++ {
			for x := lo.x; ; x++ {
				visit(d.buckets[bucketKey{x, y}])
				if x == hi.x {
					break
				}
			}
			if y == hi.y {
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return d.slots[out[i].Handle.Slot].order < d.slots[out[j].Handle.Slot].order })
	return out
}

type placementPlan struct {
	added, removed []Placement
	updated        []PlacementChange
	entries        []doo.Entry
	reused         int
}

func validSpec(spec PlacementSpec) bool {
	if spec.TypeID == ([4]byte{}) || spec.Variation < 0 || !finite(spec.Angle) {
		return false
	}
	for _, value := range spec.Position {
		if !finite(value) {
			return false
		}
	}
	for _, value := range spec.Scale {
		if !finite(value) {
			return false
		}
	}
	_, ok := bucketFor(spec.Position)
	return ok
}

// points为同一事务已规划的高度变化，native为其后的Native视图（无Native为nil）；flags&4==0的对象Z由其后的地面派生。
func (d *Document) planPlacements(edit Edit, points []TerrainPointChange, native *water.NativePointView) (placementPlan, error) {
	var plan placementPlan
	ground := d.groundSampler(points, native)
	seen := make(map[Handle]struct{}, len(edit.Remove))
	for _, handle := range edit.Remove {
		if _, duplicate := seen[handle]; duplicate {
			return plan, fmt.Errorf("%w：同一对象重复移除", ErrInvalidEdit)
		}
		seen[handle] = struct{}{}
		slot, ok := d.slot(handle)
		if !ok || !slot.alive {
			return plan, fmt.Errorf("%w：对象句柄无效或已移除", ErrInvalidEdit)
		}
		plan.removed = append(plan.removed, slot.placement)
	}
	for _, update := range edit.Update {
		if _, duplicate := seen[update.Handle]; duplicate {
			return plan, fmt.Errorf("%w：变换对象重复或同时移除", ErrInvalidEdit)
		}
		seen[update.Handle] = struct{}{}
		slot, ok := d.slot(update.Handle)
		if !ok || !slot.alive {
			return plan, fmt.Errorf("%w：变换对象句柄无效", ErrInvalidEdit)
		}
		next := slot.placement
		next.Position, next.Angle, next.Scale = update.Position, update.Angle, update.Scale
		if update.Variation != nil {
			next.Variation = *update.Variation
		}
		if update.Flags != nil {
			if *update.Flags > 7 {
				return plan, fmt.Errorf("%w：对象Flags必须为0..7", ErrInvalidEdit)
			}
			next.Flags = next.Flags&^7 | *update.Flags
		}
		if update.SetAngle || math.Float32bits(update.Angle) != math.Float32bits(slot.placement.Angle) {
			next.RuntimeAngle = nativePlacementAngle(update.Angle, false)
		}
		if !validSpec(PlacementSpec{TypeID: next.TypeID, Variation: next.Variation, Position: next.Position, Angle: next.Angle, Scale: next.Scale, Flags: next.Flags, Life: next.Life}) {
			return plan, fmt.Errorf("%w：对象变换参数无效", ErrInvalidEdit)
		}
		// 输入先按原值校验，再由地面派生Z；地面高总为有限值。
		z, err := ground.updateZ(slot.placement, next, update)
		if err != nil {
			return plan, err
		}
		next.Position[2] = z
		if !sameRuntimePlacement(slot.placement, next) {
			plan.updated = append(plan.updated, PlacementChange{slot.placement, next})
		}
	}
	count := uint64(len(edit.Add))
	if count > uint64(math.MaxInt32)+1 || count > math.MaxUint64-d.nextStableID || count > math.MaxUint64-d.nextOrder || (count != 0 && d.nextCreation > math.MaxInt32-int64(count)+1) {
		return plan, fmt.Errorf("%w：DOO创建编号或作者身份溢出", ErrInvalidEdit)
	}
	for index, spec := range edit.Add {
		if !validSpec(spec) {
			return plan, fmt.Errorf("%w：新增对象%d参数无效", ErrInvalidEdit, index)
		}
		z, err := ground.addZ(spec)
		if err != nil {
			return plan, err
		}
		spec.Position[2] = z
		var handle Handle
		if plan.reused < len(d.free) {
			slotIndex := d.free[len(d.free)-1-plan.reused]
			previous := d.slots[slotIndex].placement.Handle
			if previous.Generation == math.MaxUint32 {
				return plan, fmt.Errorf("%w：对象槽代次耗尽", ErrInvalidEdit)
			}
			handle = Handle{slotIndex, previous.Generation + 1}
			plan.reused++
		} else {
			next := uint64(len(d.slots)) + uint64(index-plan.reused)
			if next > math.MaxUint32 {
				return plan, fmt.Errorf("%w：对象槽数量溢出", ErrInvalidEdit)
			}
			handle = Handle{uint32(next), 1}
		}
		entry := doo.Entry{TypeID: spec.TypeID, Variation: spec.Variation,
			X: spec.Position[0], Y: spec.Position[1], Z: spec.Position[2], Angle: spec.Angle,
			ScaleX: spec.Scale[0], ScaleY: spec.Scale[1], ScaleZ: spec.Scale[2],
			Flags: spec.Flags, Life: spec.Life, ItemTable: -1, UniqueID: int32(d.nextCreation + int64(index))}
		plan.entries = append(plan.entries, entry)
		value := placementValue(handle, entry)
		value.RuntimeAngle = nativePlacementAngle(entry.Angle, false)
		plan.added = append(plan.added, value)
	}
	return plan, nil
}

func (d *Document) installPlacements(plan placementPlan) {
	d.free = d.free[:len(d.free)-plan.reused]
	for index, p := range plan.added {
		d.nextStableID++
		d.nextOrder++
		slot := placementSlot{entry: plan.entries[index], placement: p, stableID: d.nextStableID, order: d.nextOrder}
		if int(p.Handle.Slot) == len(d.slots) {
			d.slots = append(d.slots, slot)
		} else {
			d.slots[p.Handle.Slot] = slot
		}
	}
	d.nextCreation += int64(len(plan.added))
}

// 作者顺序仅在冷交接和保存时排序。空槽复用不留下随编辑次数增长的旧目录。
func (d *Document) orderedSlots() []*placementSlot {
	out := make([]*placementSlot, 0, d.aliveCount)
	for index := range d.slots {
		if d.slots[index].alive {
			out = append(out, &d.slots[index])
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].order < out[j].order })
	return out
}

func (d *Document) setAlive(handle Handle, alive bool) {
	slot, _ := d.slot(handle)
	if slot.alive == alive {
		return
	}
	beforeDiff := d.savedPlacementDiff(slot)
	if slot.original && slot.alive && !samePlacement(slot.placement, slot.originalValue) {
		d.originalUpdated--
	}
	if alive {
		d.aliveCount++
		d.addBucket(slot.placement)
		if slot.original {
			d.originalRemoved--
		} else {
			d.newAlive++
		}
	} else {
		d.aliveCount--
		d.removeBucket(slot.placement)
		if slot.original {
			d.originalRemoved++
		} else {
			d.newAlive--
		}
	}
	slot.alive = alive
	if slot.original && slot.alive && !samePlacement(slot.placement, slot.originalValue) {
		d.originalUpdated++
	}
	d.placementDiff += d.savedPlacementDiff(slot) - beforeDiff
}

// 持久值比较不能把冷/热兼容导致的运行角差异算作DOO原行修改。
func samePlacement(a, b Placement) bool {
	if a.Handle != b.Handle || a.TypeID != b.TypeID || a.Variation != b.Variation || a.Flags != b.Flags || a.Life != b.Life || math.Float32bits(a.Angle) != math.Float32bits(b.Angle) {
		return false
	}
	for i := range a.Position {
		if math.Float32bits(a.Position[i]) != math.Float32bits(b.Position[i]) || math.Float32bits(a.Scale[i]) != math.Float32bits(b.Scale[i]) {
			return false
		}
	}
	return true
}
func sameRuntimePlacement(a, b Placement) bool {
	return samePlacement(a, b) && math.Float32bits(a.RuntimeAngle) == math.Float32bits(b.RuntimeAngle)
}
func (d *Document) savedPlacementDiff(slot *placementSlot) int {
	saved, exists := d.savedValues[slot.placement.Handle]
	if slot.alive != exists || (slot.alive && !samePlacement(slot.placement, saved)) {
		return 1
	}
	return 0
}
func (d *Document) setPlacement(next Placement) {
	slot, _ := d.slot(next.Handle)
	before := d.savedPlacementDiff(slot)
	if slot.original && slot.alive && !samePlacement(slot.placement, slot.originalValue) {
		d.originalUpdated--
	}
	d.removeBucket(slot.placement)
	// 只改明确变换与属性字段，原创建号、掉落、Life与未知尾部继续由原Entry持有。
	slot.entry.Variation, slot.entry.Flags = next.Variation, next.Flags
	slot.entry.X, slot.entry.Y, slot.entry.Z = next.Position[0], next.Position[1], next.Position[2]
	slot.entry.Angle = next.Angle
	slot.entry.ScaleX, slot.entry.ScaleY, slot.entry.ScaleZ = next.Scale[0], next.Scale[1], next.Scale[2]
	slot.placement = next
	d.addBucket(next)
	if slot.original && slot.alive && !samePlacement(next, slot.originalValue) {
		d.originalUpdated++
	}
	d.placementDiff += d.savedPlacementDiff(slot) - before
}

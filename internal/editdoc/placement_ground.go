package editdoc

import (
	"encoding/binary"
	"math"
	"sort"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/water"
)

// placementFixedZ 是DOO flags的固定Z位；置位条目保持作者原Z，不随地形改变。
const placementFixedZ = 4

// 活动手势每条Z跟随记录的预算：完整前后值加map条目开销。
const groundFollowSlotBytes = uint64(unsafe.Sizeof(PlacementChange{})) + 48

// groundSampler 按作者W3E点（含层与坡道）求格内地面高，与渲染同一对角线插值，不含水面。
// native是本事务之后的Native视图（已含points，即将安装为nativePoints），文档未绑定Native时为nil。
// 绑定Native时r.author只是全零长度目录，所有取值经native；核不允许Native再叠外部Patch，
// 所以points只在无Native的dense分支作覆盖读取（r.author仅在提交点回写）。
type groundSampler struct {
	d      *Document
	w, h   int
	height func(int) (float32, error)
}

func (d *Document) groundSampler(points []TerrainPointChange, native *water.NativePointView) groundSampler {
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	var overlay map[uint32][7]byte
	if native == nil {
		overlay = make(map[uint32][7]byte, len(points))
		for _, c := range points {
			overlay[uint32(c.Y*w+c.X)] = c.After
		}
	}
	g := groundSampler{d: d, w: w, h: h}
	g.height = func(q int) (float32, error) {
		var p [7]byte
		if native != nil {
			var e error
			if p, e = native.AuthorPoint(uint32(q)); e != nil {
				return 0, e
			}
		} else if v, ok := overlay[uint32(q)]; ok {
			p = v
		} else {
			p = d.pointValue(q)
		}
		return float32(int32(binary.LittleEndian.Uint16(p[:2])&0x3fff)-8192+int32(p[6]&15)*512-1024) * 0.25, nil
	}
	if r := d.terrainRuntime; r != nil {
		// 有真实地面规则时与冷建表面同取H7（含坡道偏移）；Native视图来源与terrain_schedule的GroundView相同。
		view := water.GroundView{Width: uint32(w), Height: uint32(h), Points: r.author, Native: native, Patch: overlay, Deformation: water.GroundDeformationInactive}
		rules := r.rules.Height.Ground()
		g.height = func(q int) (float32, error) { return water.GroundSurfaceHeight(view, uint32(q), rules) }
	}
	return g
}

// cell 返回XY所在格及格内偏移；图外XY没有地面，返回false。
func (g groundSampler) cell(x, y float32) (col, row int, fx, fy float64, ok bool) {
	u := (float64(x) - float64(g.d.terrain.CenterX)) / 128
	v := (float64(y) - float64(g.d.terrain.CenterY)) / 128
	if u < 0 || v < 0 || u > float64(g.w-1) || v > float64(g.h-1) {
		return 0, 0, 0, 0, false
	}
	col, row = min(int(u), g.w-2), min(int(v), g.h-2)
	return col, row, u - float64(col), v - float64(row), true
}

func (g groundSampler) ground(col, row int, fx, fy float64) (float32, error) {
	var z [4]float64
	for n, q := range [4]int{row*g.w + col, row*g.w + col + 1, (row+1)*g.w + col, (row+1)*g.w + col + 1} {
		value, err := g.height(q)
		if err != nil {
			return 0, err
		}
		z[n] = float64(value)
	}
	ground := z[3] + (z[2]-z[3])*(1-fx) + (z[1]-z[3])*(1-fy)
	if fx+fy <= 1 {
		ground = z[0] + (z[1]-z[0])*fx + (z[2]-z[0])*fy
	}
	return float32(ground), nil
}

// at 返回XY处地面高；图外返回false。
func (g groundSampler) at(x, y float32) (float32, bool, error) {
	col, row, fx, fy, ok := g.cell(x, y)
	if !ok {
		return 0, false, nil
	}
	z, err := g.ground(col, row, fx, fy)
	return z, true, err
}

// addZ 派生新对象Z：flags&4==0时取XY处地面，调用方Z不用；固定Z对象用给出的Z，未给出时同样取地面。
// 图外XY没有地面，保留输入Z（两元Position为0）。
func (g groundSampler) addZ(spec PlacementSpec) (float32, error) {
	if spec.Flags&placementFixedZ != 0 && !spec.OmitZ {
		return spec.Position[2], nil
	}
	z, ok, err := g.at(spec.Position[0], spec.Position[1])
	if err != nil || ok {
		return z, err
	}
	return spec.Position[2], nil
}

// updateZ 派生变换后Z，只看更新后的Flags（after.Flags）：值4位为1时三元用给出的Z（含0改1，即钉在指定高度），
// 两元Position保持当前Z；值4位为0时取新XY地面（含1改0立即贴地）。
// 图外XY没有地面，按给出的Z，两元Position保持当前Z。
func (g groundSampler) updateZ(before, after Placement, update PlacementTransform) (float32, error) {
	if after.Flags&placementFixedZ != 0 {
		if update.OmitZ {
			return before.Position[2], nil
		}
		return update.Position[2], nil
	}
	z, ok, err := g.at(after.Position[0], after.Position[1])
	if err != nil || ok {
		return z, err
	}
	if update.OmitZ {
		return before.Position[2], nil
	}
	return update.Position[2], nil
}

// planGroundFollow 为本次地形作者净变化派生普通DOO的Z跟随；native同groundSampler。
// 只从受影响格所在的空间桶取对象；flags&4!=0、对象政策不放行及本事务已显式修改/删除的对象保持原值。
func (d *Document) planGroundFollow(points []TerrainPointChange, native *water.NativePointView, explicit *placementPlan) ([]PlacementChange, error) {
	if len(points) == 0 || d.placementPolicy == nil {
		return nil, nil
	}
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	cells := map[[2]int]bool{}
	for _, c := range points {
		// 高度只影响相邻四格；坡道/层位还改变邻点的坡道偏移，按坡道判定邻域放宽。
		r := 0
		if (c.Before[4]^c.After[4])&0x10 != 0 || (c.Before[6]^c.After[6])&15 != 0 {
			r = 3
		} else if binary.LittleEndian.Uint16(c.Before[:2])&0x3fff != binary.LittleEndian.Uint16(c.After[:2])&0x3fff {
			r = 1
		}
		for y := max(0, c.Y-r); y <= min(h-2, c.Y+r-1); y++ {
			for x := max(0, c.X-r); x <= min(w-2, c.X+r-1); x++ {
				cells[[2]int{x, y}] = true
			}
		}
	}
	if len(cells) == 0 {
		return nil, nil
	}
	g := d.groundSampler(points, native)
	skip := map[Handle]bool{}
	if explicit != nil {
		for _, p := range explicit.removed {
			skip[p.Handle] = true
		}
		for _, c := range explicit.updated {
			skip[c.Before.Handle] = true
		}
	}
	keys := map[bucketKey]bool{}
	for c := range cells {
		x0 := float64(d.terrain.CenterX) + float64(c[0])*128
		y0 := float64(d.terrain.CenterY) + float64(c[1])*128
		for bx := int64(math.Floor(x0 / bucketWorldSize)); bx <= int64(math.Floor((x0+128)/bucketWorldSize)); bx++ {
			for by := int64(math.Floor(y0 / bucketWorldSize)); by <= int64(math.Floor((y0+128)/bucketWorldSize)); by++ {
				keys[bucketKey{bx, by}] = true
			}
		}
	}
	var out []PlacementChange
	for key := range keys {
		for handle := range d.buckets[key] {
			slot, ok := d.slot(handle)
			if !ok || !slot.alive || skip[handle] || slot.placement.Flags&placementFixedZ != 0 {
				continue
			}
			p := slot.placement
			col, row, fx, fy, ok := g.cell(p.Position[0], p.Position[1])
			if !ok || !cells[[2]int{col, row}] {
				continue
			}
			ground, err := g.ground(col, row, fx, fy)
			if err != nil {
				return nil, err
			}
			next := p
			next.Position[2] = ground
			if math.Float32bits(next.Position[2]) == math.Float32bits(p.Position[2]) {
				continue
			}
			if d.placementPolicy(PlacementIntent{Before: p, After: next, BeforePresent: true, AfterPresent: true}) != nil {
				continue
			}
			out = append(out, PlacementChange{Before: p, After: next})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return d.slots[out[i].After.Handle.Slot].order < d.slots[out[j].After.Handle.Slot].order
	})
	return out, nil
}

// groundFollowEvents 在显式对象事件之后追加Z跟随的更新事件；两组对象互斥。
func groundFollowEvents(events []PlacementEvent, follow []PlacementChange) []PlacementEvent {
	for _, c := range follow {
		events = append(events, PlacementEvent{PlacementEventUpdate, c.After.Handle})
	}
	return events
}

// appendGroundFollowEvents 补齐历史回放中没有显式事件的变换（即Z跟随）；
// 历史只为显式对象保存事件，寻路据此不为Z跟随重挂footprint。
func appendGroundFollowEvents(events []PlacementEvent, updated []PlacementChange) []PlacementEvent {
	explicit := make(map[Handle]bool, len(events))
	for _, e := range events {
		if e.Kind == PlacementEventUpdate {
			explicit[e.Handle] = true
		}
	}
	for _, c := range updated {
		if !explicit[c.After.Handle] {
			events = append(events, PlacementEvent{PlacementEventUpdate, c.After.Handle})
		}
	}
	return events
}

// groundFollowCount 返回并入本次跟随后手势的净记录数及新增记录数。
func (s *brushSession) groundFollowCount(follow []PlacementChange) (int, uint64) {
	count, added := len(s.follow), uint64(0)
	for _, c := range follow {
		old, ok := s.follow[c.After.Handle]
		if !ok {
			count++
			added++
		} else if sameRuntimePlacement(old.Before, c.After) {
			count--
		}
	}
	return count, added
}

// mergeGroundFollow 保留手势内首个前值与最新后值；回到原值的对象不留记录。
func (s *brushSession) mergeGroundFollow(follow []PlacementChange) {
	if s.follow == nil {
		s.follow = make(map[Handle]PlacementChange, len(follow))
	}
	for _, c := range follow {
		if old, ok := s.follow[c.After.Handle]; ok {
			c.Before = old.Before
		}
		if sameRuntimePlacement(c.Before, c.After) {
			delete(s.follow, c.After.Handle)
		} else {
			s.follow[c.After.Handle] = c
		}
	}
}

// sealGroundFollow 把手势累计的Z跟随按作者顺序封入历史；字节由最后一次Stamp报价的End租约承担。
func (a *historyBudgetAttempt) sealGroundFollow(s *brushSession) ([]PlacementChange, error) {
	if len(s.follow) == 0 {
		return nil, nil
	}
	n, e := historyMul(uint64(len(s.follow)), uint64(unsafe.Sizeof(PlacementChange{})))
	if e != nil {
		return nil, e
	}
	if e = a.hold(n); e != nil {
		return nil, e
	}
	out := make([]PlacementChange, 0, len(s.follow))
	for _, c := range s.follow {
		out = append(out, c)
	}
	slots := a.d.slots
	sort.Slice(out, func(i, j int) bool {
		return slots[out[i].After.Handle.Slot].order < slots[out[j].After.Handle.Slot].order
	})
	return out, nil
}

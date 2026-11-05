package editdoc

import (
	"encoding/binary"
	"fmt"
	"hash"
	"math"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

const MetadataUnits MetadataMask = 1 << 2

// Unit 是单位／物品放置作者条目；Ordinal为当前保存序，Handle只在本Doc内稳定。
type Unit struct {
	Handle Handle
	units.Placement
}

// UnitSpec 只取放置字段；其余实例字段按同类型模板或经典空默认生成，不提供物编属性。
type UnitSpec struct {
	TypeID   [4]byte
	Owner    int32
	Position [2]float32
	Facing   float32
}

type UnitUpdate struct {
	Handle   Handle
	Position *[2]float32 `json:"Position,omitempty"`
	Facing   *float32    `json:"Facing,omitempty"`
	Owner    *int32      `json:"Owner,omitempty"`
}

type UnitEdit struct {
	Add    []UnitSpec
	Update []UnitUpdate
	Remove []Handle
}

// UnitChange 按事务实际顺序给出单位作者变化；Undo时已交换前后态。
type UnitChange struct {
	Handle                      Handle
	Before, After               units.Placement
	BeforePresent, AfterPresent bool
	// 起始位置（sloc）移动时给出W3I与脚本同变回执。
	StartLocation *StartLocationChange `json:",omitempty"`
}

type UnitPage struct {
	DocID    string `json:"docId"`
	Revision uint64 `json:"revision"`
	Offset   int    `json:"offset"`
	Limit    int    `json:"limit"`
	Total    int    `json:"total"`
	Items    []Unit `json:"items"`
	HasMore  bool   `json:"hasMore"`
}

// UnitTable 是冷建／恢复用的当前完整目录；Slots为槽总数（含已删槽），Units只列存活条目。
type UnitTable struct {
	Version, SubVersion int32
	Slots               int
	Units               []Unit
}

type unitDomain struct {
	table               staticTable[units.Record]
	version, subVersion int32
	// 同类型首条原记录，供新增复制变长块；只读共享原Raw。
	templates map[[4]byte]*units.Record
}

func newUnitDomain() unitDomain {
	return unitDomain{table: newStaticTable[units.Record](0), version: 8, subVersion: 11}
}

func startLocation(id [4]byte) bool { return id == [4]byte{'s', 'l', 'o', 'c'} }

// 起始位置（sloc）只能改Position；W3I玩家起点与脚本DefineStartLocation在保存时由当前sloc派生。
func (d *Document) loadUnits() {
	d.units = newUnitDomain()
	raw, readErr := d.reader.read(units.FileName)
	var records []units.Record
	var parseErr error
	if readErr == nil {
		var t *units.Table
		t, parseErr = units.ParseTable(raw)
		if parseErr == nil {
			d.units.version, d.units.subVersion, records = t.Version, t.SubVersion, t.Records
		}
	}
	loadStaticTable(&d.units.table, raw, readErr, 0, records, nil, parseErr)
	d.units.templates = make(map[[4]byte]*units.Record)
	for n := range records {
		if d.units.templates[records[n].TypeID] == nil {
			d.units.templates[records[n].TypeID] = &records[n]
		}
	}
}

func (d *Document) ApplyUnits(meta Meta, edit UnitEdit) (ChangeSet, error) {
	return d.Apply(meta, Edit{Units: &edit})
}

func validUnitPosition(p [2]float32, facing float32) bool {
	return finite(p[0]) && finite(p[1]) && finite(facing)
}

func (d *Document) planUnits(e *UnitEdit, hb *historyBudgetAttempt) (*staticTablePlan[units.Record], error) {
	t := &d.units.table
	plan, err := newStaticPlan(t, len(e.Add), len(e.Add)+len(e.Update)+len(e.Remove), hb)
	if err != nil {
		return nil, err
	}
	for _, h := range e.Remove {
		if s, ok := t.slot(h); ok && startLocation(s.value.TypeID) {
			return nil, fmt.Errorf("%w：起始位置不在单位作者范围", ErrInvalidEdit)
		}
		if err = plan.change(h, nil); err != nil {
			return nil, err
		}
	}
	for _, u := range e.Update {
		s, ok := t.slot(u.Handle)
		if !ok || !s.alive {
			return nil, fmt.Errorf("%w：单位句柄无效", ErrInvalidEdit)
		}
		start := startLocation(s.value.TypeID)
		if start && (u.Facing != nil || u.Owner != nil) {
			return nil, fmt.Errorf("%w：起始位置只能改Position", ErrInvalidEdit)
		}
		value := s.value
		if u.Position != nil {
			if !validUnitPosition(*u.Position, 0) {
				return nil, ErrInvalidEdit
			}
			if start {
				if err := d.checkStartPosition(*u.Position); err != nil {
					return nil, err
				}
			}
			value.X, value.Y = u.Position[0], u.Position[1]
			value.Z = d.unitGroundZ(value.X, value.Y, value.Z)
		}
		if u.Facing != nil {
			if !finite(*u.Facing) {
				return nil, ErrInvalidEdit
			}
			value.Rotation = *u.Facing
		}
		if u.Owner != nil {
			if *u.Owner < 0 || *u.Owner > 15 {
				return nil, fmt.Errorf("%w：单位玩家须为0..15", ErrInvalidEdit)
			}
			value.Owner = *u.Owner
		}
		if err = plan.change(u.Handle, &value); err != nil {
			return nil, err
		}
	}
	for _, spec := range e.Add {
		if spec.TypeID == ([4]byte{}) || startLocation(spec.TypeID) || spec.Owner < 0 || spec.Owner > 15 || !validUnitPosition(spec.Position, spec.Facing) || plan.nextCreation > math.MaxInt32 {
			return nil, fmt.Errorf("%w：新增单位类型、玩家或位置无效", ErrInvalidEdit)
		}
		p := units.Placement{TypeID: spec.TypeID, X: spec.Position[0], Y: spec.Position[1], Rotation: spec.Facing, Scale: [3]float32{1, 1, 1}, Flags: 2, Owner: spec.Owner, CreationNumber: int32(plan.nextCreation)}
		template := d.units.templates[spec.TypeID]
		if template != nil {
			p.Variation, p.Scale, p.Flags = template.Variation, template.Scale, template.Flags
		}
		p.Z = d.unitGroundZ(p.X, p.Y, 0)
		if err = plan.add(units.NewRecord(d.units.subVersion, template, p)); err != nil {
			return nil, err
		}
		plan.nextCreation++
	}
	return plan, nil
}

// 地面Z：已绑定运行surface时取真实三角插值，否则按W3E角点视觉高度插值；图外保留fallback。
// 不叠加水面或飞行高度（显示层另按移动类型派生）。
func (d *Document) unitGroundZ(x, y, fallback float32) float32 {
	width, height := int(d.terrain.Width), int(d.terrain.Height)
	origin := [2]float32{d.terrain.CenterX, d.terrain.CenterY}
	var surface *cliff.State
	if d.terrainRuntime != nil && d.terrainRuntime.surface != nil {
		surface = d.terrainRuntime.surface
		origin = [2]float32(surface.Layout().Info().NativeOrigin)
	}
	u, v := (float64(x)-float64(origin[0]))/128, (float64(y)-float64(origin[1]))/128
	if u < 0 || v < 0 || u > float64(width-1) || v > float64(height-1) {
		return fallback
	}
	col, row := min(int(u), width-2), min(int(v), height-2)
	if surface != nil {
		cell := cliff.CellID(row*(width-1) + col)
		for tri := uint8(0); tri < 2; tri++ {
			t, err := surface.SurfaceTriangle(cell, tri)
			if err != nil {
				continue
			}
			a, b, c := t.Position[0], t.Position[1], t.Position[2]
			den := float64(b[1]-c[1])*float64(a[0]-c[0]) + float64(c[0]-b[0])*float64(a[1]-c[1])
			if den == 0 {
				continue
			}
			l1 := (float64(b[1]-c[1])*(float64(x)-float64(c[0])) + float64(c[0]-b[0])*(float64(y)-float64(c[1]))) / den
			l2 := (float64(c[1]-a[1])*(float64(x)-float64(c[0])) + float64(a[0]-c[0])*(float64(y)-float64(c[1]))) / den
			if l1 >= -1e-6 && l2 >= -1e-6 && l1+l2 <= 1+1e-6 {
				return float32(l1*float64(a[2]) + l2*float64(b[2]) + (1-l1-l2)*float64(c[2]))
			}
		}
	}
	var h [4]float64
	for n, index := range [4]int{row*width + col, row*width + col + 1, (row+1)*width + col, (row+1)*width + col + 1} {
		p, err := d.pointKnown(index)
		if err != nil {
			return fallback
		}
		h[n] = w3e.VisualHeight(p[:])
	}
	fx, fy := u-float64(col), v-float64(row)
	if fx+fy <= 1 {
		return float32(h[0] + (h[1]-h[0])*fx + (h[2]-h[0])*fy)
	}
	return float32(h[3] + (h[2]-h[3])*(1-fx) + (h[1]-h[3])*(1-fy))
}

func unitChanges(p *staticPlan) []UnitChange {
	if p == nil || p.units == nil {
		return nil
	}
	out := make([]UnitChange, len(p.units.changes))
	for n, c := range p.units.changes {
		out[n] = UnitChange{Handle: c.Handle, Before: c.Before.Placement, After: c.After.Placement, BeforePresent: c.BeforePresent, AfterPresent: c.AfterPresent, StartLocation: p.starts[c.Handle]}
	}
	return out
}

func (d *Document) ReadUnits(docID string, revision uint64, offset, limit int) (UnitPage, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	t := &d.units.table
	p := UnitPage{DocID: d.id, Revision: d.revision, Offset: offset, Limit: limit, Total: t.count, Items: []Unit{}}
	if err := d.checkStaticRead(docID, revision); err != nil {
		return p, err
	}
	if t.authorErr != nil {
		return p, t.authorErr
	}
	if offset < 0 || offset > p.Total || limit < 1 || limit > 256 {
		return p, ErrInvalidEdit
	}
	index := 0
	for slot := t.first; slot >= 0 && len(p.Items) < limit; slot = t.slots[slot].next {
		if index >= offset {
			s := t.slots[slot]
			item := Unit{Handle: s.handle, Placement: s.value.Placement}
			item.Ordinal = uint32(index)
			p.Items = append(p.Items, item)
		}
		index++
	}
	p.HasMore = offset+len(p.Items) < p.Total
	return p, nil
}

// ReadUnitTable 给冷建与同Doc恢复一次完整当前目录；坏读／坏布局返回原错误，不降成缺失。
func (d *Document) ReadUnitTable(docID string, revision uint64) (UnitTable, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if err := d.checkStaticRead(docID, revision); err != nil {
		return UnitTable{}, err
	}
	t := &d.units.table
	if t.authorErr != nil {
		return UnitTable{}, t.authorErr
	}
	out := UnitTable{Version: d.units.version, SubVersion: d.units.subVersion, Slots: len(t.slots), Units: make([]Unit, 0, t.count)}
	for slot := t.first; slot >= 0; slot = t.slots[slot].next {
		s := t.slots[slot]
		item := Unit{Handle: s.handle, Placement: s.value.Placement}
		item.Ordinal = uint32(len(out.Units))
		out.Units = append(out.Units, item)
	}
	return out, nil
}

// Unit 读当前作者条目；宿主在提交前据此核类型资源资格。
func (d *Document) Unit(h Handle) (units.Placement, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	s, ok := d.units.table.slot(h)
	if !ok || !s.alive {
		return units.Placement{}, false
	}
	return s.value.Placement, true
}

// 保存时只给新增或改过的记录写当前地面Z；与原值相同的记录保持原字节。
func (d *Document) serializeUnits(out *saveData) error {
	t := &d.units.table
	return staticSaveMember(out, t, units.FileName, func() ([]byte, error) {
		table := units.Table{Version: d.units.version, SubVersion: d.units.subVersion, Records: make([]units.Record, 0, t.count)}
		for slot := t.first; slot >= 0; slot = t.slots[slot].next {
			s := t.slots[slot]
			record := s.value
			if old, ok := t.original[s.handle]; !ok || !staticEqual(old, record) {
				record.Z = d.unitGroundZ(record.X, record.Y, record.Z)
			}
			table.Records = append(table.Records, record)
		}
		return table.Build()
	})
}

func writeUnitFingerprint(h hash.Hash, e *UnitEdit) {
	var raw [8]byte
	put := func(v uint64) { binary.LittleEndian.PutUint64(raw[:], v); _, _ = h.Write(raw[:]) }
	f := func(v float32) { put(uint64(math.Float32bits(v))) }
	if e == nil {
		put(0)
		return
	}
	put(1)
	put(uint64(len(e.Add)))
	for _, v := range e.Add {
		_, _ = h.Write(v.TypeID[:])
		put(uint64(uint32(v.Owner)))
		f(v.Position[0])
		f(v.Position[1])
		f(v.Facing)
	}
	put(uint64(len(e.Remove)))
	for _, v := range e.Remove {
		put(uint64(v.Slot))
		put(uint64(v.Generation))
	}
	put(uint64(len(e.Update)))
	for _, v := range e.Update {
		put(uint64(v.Handle.Slot))
		put(uint64(v.Handle.Generation))
		if v.Position != nil {
			put(1)
			f(v.Position[0])
			f(v.Position[1])
		} else {
			put(0)
		}
		if v.Facing != nil {
			put(1)
			f(*v.Facing)
		} else {
			put(0)
		}
		if v.Owner != nil {
			put(1)
			put(uint64(uint32(*v.Owner)))
		} else {
			put(0)
		}
	}
}

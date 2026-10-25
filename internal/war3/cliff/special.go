package cliff

import (
	"math"
	"terrainstudiokaijuv3/internal/war3/special"
	"unsafe"
)

func (s *Selection) SpecialRuntime() *special.Definition {
	if s == nil || s.plan == nil {
		return nil
	}
	return s.plan.special
}
func (s *Selection) SpecialModelIDs() []ModelID {
	if s == nil {
		return nil
	}
	return append([]ModelID(nil), s.specialModels...)
}
func (s *State) SpecialRuntime() *special.Definition {
	if s == nil {
		return nil
	}
	return s.special
}
func specialModel(ids []ModelID, id ModelID) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

func validateSpecialInput(in SelectionInput, minimum int32) error {
	if in.SpecialRuntime == nil {
		if len(in.SpecialModels) != 0 {
			return fault(InvalidInput, "special", "缺runtime却提供模型字段")
		}
		return nil
	}
	if len(in.Special) != 0 {
		return fault(InvalidInput, "special", "R9与legacy特殊事实不能混用")
	}
	i := in.SpecialRuntime.Info()
	l := in.Layout.info
	if i.Identity.DocumentID != in.Snapshot.Stamp.DocumentID || i.Identity.W3ESHA != special.Key(in.Snapshot.Stamp.SourceSHA) || i.Identity.Width != l.Width || i.Identity.Height != l.Height || i.CapturedRevision > in.Snapshot.Stamp.Revision || i.Height.MaxLayer != minimum {
		return fault(IdentityMismatch, "special", "runtime与真实快照、规则或尺寸不符")
	}
	types := in.SpecialRuntime.ActiveTypes()
	if len(types) != len(in.SpecialModels) {
		return fault(MissingResource, "special", "active类型与模型字段不齐")
	}
	seen := make(map[special.FourCC]bool)
	for _, r := range in.SpecialModels {
		if seen[r.TypeID] {
			return fault(InvalidInput, "special", "重复active模型规则")
		}
		seen[r.TypeID] = true
		if _, e := special.ColdModelPath(r); e != nil {
			return e
		}
	}
	for _, id := range types {
		if !seen[id] {
			return fault(MissingResource, "special", "缺active类型模型规则")
		}
	}
	for n := uint32(0); in.SpecialRuntime.ResourceUniverse() == nil && n < i.RawCount; n++ {
		r, e := in.SpecialRuntime.Raw(n)
		if e != nil {
			return e
		}
		if r.HasOriginLayer {
			q := PointID(uint32(r.Record.Y)*l.Width + uint32(r.Record.X))
			if rawPoint(in.Snapshot, q)[6]&15 != r.OriginLayer {
				return fault(IdentityMismatch, "special", "实际origin层与冷准入不符")
			}
		}
	}
	return nil
}

func (p *SelectionPlan) appendSpecialSlots(in SelectionInput, addReq func(uint32, CliffFieldMask)) error {
	if p.special == nil {
		return nil
	}
	info := p.special.Info()
	// 私有slot、分组及路径正文的复制上界先于实际追加，Definition/RGBA不重复计入实例。
	reserve, err := checkedMul(uint64(info.RuntimeCount), uint64(unsafe.Sizeof(slotPlan{}))*3+512)
	if err != nil {
		return err
	}
	base := uint64(p.layout.info.Width) * uint64(p.layout.info.Height) * 128
	reserve, err = checkedAdd(reserve, base)
	if err != nil {
		return err
	}
	if reserve > in.Limits.MaxOwnedBytes {
		return fault(CapacityExceeded, "special", "选择及特殊slot预留超预算")
	}
	paths := make(map[special.FourCC]string)
	for _, rule := range in.SpecialModels {
		path, e := special.ColdModelPath(rule)
		if e != nil {
			return e
		}
		paths[rule.TypeID] = path
	}
	ordinary := make(map[ChunkID][]slotPlan)
	for _, sp := range p.slots {
		ordinary[sp.chunk] = append(ordinary[sp.chunk], sp)
	}
	additional := make(map[ChunkID][]slotPlan)
	for n := uint32(0); n < info.RuntimeCount; n++ {
		r, e := p.special.Runtime(n)
		if e != nil {
			return e
		}
		cell := CellID(uint32(r.Y)*p.layout.info.CellWidth + uint32(r.X))
		chunk := p.layout.cellChunk(cell)
		origin, e := in.Snapshot.View.Project(uint32(r.Y)*p.layout.info.Width+uint32(r.X), [7]byte{0, 0, 0, 0, 0, 0, 0xf0})
		if e != nil {
			return e
		}
		typ := uint32(origin[6] >> 4)
		if typ == 15 {
			typ = 0
		}
		if int(typ) >= len(p.cliff) {
			return fault(MissingResource, "special", "实际ID11纹理域不在原CliffIDs表")
		}
		minimum := p.minimum
		for x := min(r.Range.X0, r.Range.X1); x <= max(r.Range.X0, r.Range.X1); x++ {
			for y := min(r.Range.Y0, r.Range.Y1); y <= max(r.Range.Y0, r.Range.Y1); y++ {
				for _, d := range [4][2]uint32{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
					v, e := in.Snapshot.View.Project((uint32(y)+d[1])*p.layout.info.Width+uint32(x)+d[0], [7]byte{0, 0, 0, 0, 0, 0, 15})
					if e != nil {
						return e
					}
					minimum = min(minimum, int32(v[6]&15))
				}
			}
		}
		path, ok := paths[r.TypeID]
		if !ok {
			return fault(MissingResource, "special", "active路径缺失")
		}
		sp := slotPlan{cell: cell, chunk: chunk, typ: typ, minimum: minimum, range4: [4]uint32{uint32(r.Range.Y0), uint32(r.Range.X0), uint32(r.Range.Y1), uint32(r.Range.X1)}, special: true, rawOrdinal: r.RawOrdinal, runtimeIndex: r.Index, footprintWidth: r.Width, footprintHeight: r.Height, specialPath: path}
		sp.specialHandle, e = p.special.RuntimeHandle(n)
		if e != nil {
			return e
		}
		additional[chunk] = append(additional[chunk], sp)
		addReq(typ, NeedTexture)
	}
	p.slots = nil
	for _, chunk := range p.layout.ColdChunkOrder() {
		p.slots = append(p.slots, ordinary[chunk]...)
		p.slots = append(p.slots, additional[chunk]...)
	}
	return nil
}

// 57F790把查chunk及查range的两个坐标同时改成首runtime原点。
func specialSlotLookup(l *GridLayout, chunks map[ChunkID]*chunkState, runtime *special.Definition, x, y int) (*slotState, error) {
	if x < 0 || y < 0 || x >= int(l.info.CellWidth) || y >= int(l.info.CellHeight) {
		return nil, nil
	}
	if runtime != nil {
		r, ok, e := runtime.FirstAtCell(int32(x), int32(y))
		if e != nil {
			return nil, e
		}
		if ok {
			x, y = int(r.X), int(r.Y)
		}
	}
	id := l.cellChunk(CellID(y*int(l.info.CellWidth) + x))
	c := chunks[id]
	if c == nil {
		return nil, fault(IdentityMismatch, "seam", "原点chunk缺失")
	}
	for i := range c.slots {
		r := c.slots[i].geometry.Range
		if int64(x) >= int64(min(int32(r[1]), int32(r[3]))) && int64(x) <= int64(max(int32(r[1]), int32(r[3]))) && int64(y) >= int64(min(int32(r[0]), int32(r[2]))) && int64(y) <= int64(max(int32(r[0]), int32(r[2]))) {
			return &c.slots[i], nil
		}
	}
	return nil, nil
}

func specialBase(p Vec3, plan slotPlan) (Vec3, error) {
	if !plan.special {
		return p, nil
	}
	ox := store(mul(ni(int64(plan.footprintHeight)), ni(-16)))
	oy := store(mul(ni(int64(plan.footprintWidth)), ni(16)))
	p[0] = store(add(n32(p[0]), n32(ox)))
	p[1] = store(add(n32(p[1]), n32(oy)))
	for _, v := range p {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return Vec3{}, fault(UnsupportedDomain, "special", "一次实例偏移产生非有限值")
		}
	}
	return p, nil
}

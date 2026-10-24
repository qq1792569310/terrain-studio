package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"sort"
	"unsafe"
)

func resolveDisplay(d DisplayTile, p []RuntimeGround) DisplayTile {
	index := uint32(d.Code)
	if d.Code == 14 {
		index = uint32(d.AuthorGroundIndex)
	}
	d.RuntimeGroundIndex = index
	d.UsesStock0 = int(index) >= len(p)
	d.GroundID = FourCC{}
	if !d.UsesStock0 {
		d.GroundID = p[index].ID
	}
	return d
}
func classes(l *GridLayout, s GroundSnapshot, cell CellID) ([4]byte, error) {
	p, e := l.cellPoints(cell)
	if e != nil {
		return [4]byte{}, e
	}
	var out [4]byte
	any := false
	for _, id := range p {
		any = any || rawPoint(s, id)[4]&0x10 != 0
	}
	if !any {
		return [4]byte{'A', 'A', 'A', 'A'}, nil
	}
	for i, id := range p {
		if s.Ground == nil {
			if rawPoint(s, id)[4]&0x10 != 0 {
				return out, fault(UnsupportedDomain, "class", "坡道缺规则")
			}
			out[i] = 'A'
			continue
		}
		v, e := s.Ground.RampClassAt(s.View, uint32(id)%l.info.Width, uint32(id)/l.info.Width)
		if e != nil {
			return out, e
		}
		out[i] = v
	}
	return out, nil
}
func cellReason(l *GridLayout, s GroundSnapshot, cell CellID, special map[CellID]bool) (GroundSkipReason, error) {
	if special[cell] {
		return GroundSpecialCovered, nil
	}
	p, e := l.cellPoints(cell)
	if e != nil {
		return 0, e
	}
	c, e := classes(l, s, cell)
	if e != nil {
		return 0, e
	}
	any := false
	for _, v := range c {
		any = any || v == 'R' || v == 'S'
	}
	if any {
		if rampPattern(c) >= 0 || rampSecondPattern(c) {
			return GroundRampCovered, nil
		}
		return GroundPublished, nil
	}
	base := rawPoint(s, p[0])[6] & 15
	for _, id := range p[1:] {
		if rawPoint(s, id)[6]&15 != base {
			return GroundCliffCovered, nil
		}
	}
	return GroundPublished, nil
}
func (s *State) GroundCell(id CellID) (GroundCellPublication, error) {
	if s != nil && (s.Scheduled() || s.logicalCold) {
		if p := pageGet(s.groundPublications, uint32(id)); p != nil {
			n := *p
			n.Layers = append([]GroundLayer(nil), p.Layers...)
			return n, nil
		}
		if _, e := s.layout.cellPoints(id); e != nil {
			return GroundCellPublication{}, e
		}
		// 未执行块没有发布面，也不提前按最新作者/表构造primitive。
		return GroundCellPublication{Cell: id}, nil
	}
	return s.currentGroundCell(id)
}
func (s *State) currentGroundCell(id CellID) (GroundCellPublication, error) {
	if s == nil {
		return GroundCellPublication{}, fault(InvalidInput, "ground", "状态为空")
	}
	p, e := s.layout.cellPoints(id)
	if e != nil {
		return GroundCellPublication{}, e
	}
	r := pageGet(s.reasons, uint32(id))
	out := GroundCellPublication{Cell: id, Visible: r == GroundPublished, Reason: r}
	if !out.Visible {
		return out, nil
	}
	var order []int
	for i, q := range p {
		d := pageGet(s.points, uint32(q)).surface.Display
		idx := int(d.RuntimeGroundIndex)
		out.CornerIndices[i] = uint8(idx)
		found := false
		for _, v := range order {
			found = found || v == idx
		}
		if !found {
			order = append(order, idx)
		}
	}
	sort.Ints(order)
	variation := pageGet(s.points, uint32(p[0])).variation
	for j, index := range order {
		mask := uint8(0)
		if j == 0 {
			if variation&1 != 0 {
				mask = 15
			}
		} else {
			for k, bit := range [4]byte{2, 1, 8, 4} {
				if int(out.CornerIndices[k]) == index {
					mask |= bit
				}
			}
		}
		layer := GroundLayer{Ordinal: uint8(j), RuntimeGroundIndex: uint32(index), UsesStock0: uint64(index) >= uint64(s.RuntimeGroundCount()), CornerMask: mask, Variation: variation}
		if !layer.UsesStock0 {
			r, _ := s.RuntimeGround(uint32(index))
			layer.GroundID = r.ID
		}
		layer.PackedMaterialByte = uint8(index<<4) | mask
		if layer.UsesStock0 {
			layer.PackedMaterialByte = 0xff
		}
		out.Layers = append(out.Layers, layer)
	}
	return out, nil
}

func groundPublicationBytes(v *GroundCellPublication) []byte {
	if v == nil {
		return nil
	}
	b := appendU32(nil, uint32(v.Cell))
	b = append(b, byte(v.Reason))
	if v.Visible {
		b = append(b, 1)
	} else {
		b = append(b, 0)
	}
	b = append(b, v.CornerIndices[:]...)
	for _, layer := range v.Layers {
		b = append(b, layer.Ordinal, layer.CornerMask, layer.Variation, layer.PackedMaterialByte)
		b = appendU32(b, layer.RuntimeGroundIndex)
		b = append(b, layer.GroundID[:]...)
		if layer.UsesStock0 {
			b = append(b, 1)
		} else {
			b = append(b, 0)
		}
	}
	h := sha256.Sum256(b)
	return h[:]
}
func (s *State) publishGroundChunk(id ChunkID) error {
	cx, cy, e := s.layout.chunk(id)
	if e != nil {
		return e
	}
	updates := map[uint32]*GroundCellPublication{}
	for x := cx * 4; x < min(cx*4+4, s.layout.info.CellWidth); x++ {
		for y := cy * 4; y < min(cy*4+4, s.layout.info.CellHeight); y++ {
			cell := CellID(y*s.layout.info.CellWidth + x)
			v, e := s.currentGroundCell(cell)
			if e != nil {
				return e
			}
			if old := pageGet(s.groundPublications, uint32(cell)); old != nil {
				s.groundOwned -= uint64(unsafe.Sizeof(*old)) + uint64(len(old.Layers))*uint64(unsafe.Sizeof(GroundLayer{}))
			}
			s.groundOwned += uint64(unsafe.Sizeof(v)) + uint64(len(v.Layers))*uint64(unsafe.Sizeof(GroundLayer{}))
			updates[uint32(cell)] = &v
		}
	}
	s.groundPublications, _ = pageApply(s.groundPublications, updates, groundPublicationBytes)
	return nil
}
func (s *State) groundPublicationKey(id ChunkID) Key {
	h := sha256.New()
	h.Write(binary.LittleEndian.AppendUint32(nil, uint32(id)))
	cx, cy, _ := s.layout.chunk(id)
	for x := cx * 4; x < min(cx*4+4, s.layout.info.CellWidth); x++ {
		for y := cy * 4; y < min(cy*4+4, s.layout.info.CellHeight); y++ {
			h.Write(groundPublicationBytes(pageGet(s.groundPublications, y*s.layout.info.CellWidth+x)))
		}
	}
	var k Key
	copy(k[:], h.Sum(nil))
	return k
}

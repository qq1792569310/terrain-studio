package editdoc

import (
	"bytes"
	"math"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/w3c"
	"terrainstudiokaijuv3/internal/war3/w3r"
)

func staticRegionChanges(h *staticHistory) []staticChange[w3r.Region] {
	if h == nil {
		return nil
	}
	return h.regions
}

func staticCameraChanges(h *staticHistory) []staticChange[w3c.Camera] {
	if h == nil {
		return nil
	}
	return h.cameras
}

func staticUnitChanges(h *staticHistory) []staticChange[units.Record] {
	if h == nil {
		return nil
	}
	return h.units
}

func retainStaticHistory[T staticRecord](t *staticTable[T], changes []staticChange[T], retain bool) {
	for _, c := range changes {
		s, _ := t.slot(c.Handle)
		if retain {
			s.historyRef++
		} else {
			s.historyRef--
			if s.historyRef == 0 && !s.alive && s.handle.Generation < math.MaxUint32 {
				t.free = append(t.free, s.handle.Slot)
			}
		}
	}
}

func replayStaticTable[T staticRecord](t *staticTable[T], changes []staticChange[T], redo bool) (*staticTablePlan[T], error) {
	if len(changes) == 0 {
		return nil, nil
	}
	p, err := newStaticPlan(t, 0, len(changes))
	if err != nil {
		return nil, err
	}
	for i := range changes {
		index := i
		if !redo {
			index = len(changes) - 1 - i
		}
		c := changes[index]
		if !redo {
			c.Before, c.After = c.After, c.Before
			c.BeforePresent, c.AfterPresent = c.AfterPresent, c.BeforePresent
		}
		s, ok := t.slot(c.Handle)
		if !ok || s.alive != c.BeforePresent || s.alive && !staticEqual(s.value, c.Before) {
			return nil, ErrInvalidEdit
		}
		if c.AfterPresent {
			p.valueStrings = p.valueStrings - staticStrings(s.value) + staticStrings(c.After)
		}
		p.changes = append(p.changes, c)
	}
	return p, nil
}

func (d *Document) replayStatic(h *staticHistory, redo bool) (*staticPlan, error) {
	if h == nil {
		return nil, nil
	}
	p := &staticPlan{}
	var err error
	p.regions, err = replayStaticTable(&d.regions, h.regions, redo)
	if err != nil {
		return nil, err
	}
	p.cameras, err = replayStaticTable(&d.cameras, h.cameras, redo)
	if err != nil {
		return nil, err
	}
	p.units, err = replayStaticTable(&d.units.table, h.units, redo)
	if err != nil {
		return nil, err
	}
	if p.units != nil {
		if p.starts, err = d.planStartLocations(p.units.changes); err != nil {
			return nil, err
		}
	}
	if p.regions != nil {
		p.mask |= MetadataRegions
	}
	if p.cameras != nil {
		p.mask |= MetadataCameras
	}
	if p.units != nil {
		p.mask |= MetadataUnits
	}
	return p, nil
}

func (d *Document) staticProjectedBytes(before uint64) (uint64, error) {
	p := d.pendingStatic
	if p == nil {
		return before, nil
	}
	old, next := uint64(0), uint64(0)
	if t := p.regions; t != nil {
		old += t.table.owned()
		next += t.table.ownedFor(t.capacity, max(t.capacity, cap(t.table.free)), t.length, t.valueStrings)
	}
	if t := p.cameras; t != nil {
		old += t.table.owned()
		next += t.table.ownedFor(t.capacity, max(t.capacity, cap(t.table.free)), t.length, t.valueStrings)
	}
	if t := p.units; t != nil {
		old += t.table.owned()
		next += t.table.ownedFor(t.capacity, max(t.capacity, cap(t.table.free)), t.length, t.valueStrings)
	}
	if old > before {
		return 0, ErrHistoryBudget
	}
	return historyAdd(before-old, next)
}

func staticHistoryCost(h *staticHistory) (uint64, error) {
	n := uint64(unsafe.Sizeof(*h)) + uint64(cap(h.regions))*uint64(unsafe.Sizeof(staticChange[w3r.Region]{})) + uint64(cap(h.cameras))*uint64(unsafe.Sizeof(staticChange[w3c.Camera]{})) + uint64(cap(h.units))*uint64(unsafe.Sizeof(staticChange[units.Record]{}))
	for _, c := range h.units {
		var err error
		n, err = historyAdd(n, staticStrings(c.Before)+staticStrings(c.After))
		if err != nil {
			return 0, err
		}
	}
	for _, c := range h.regions {
		var err error
		n, err = historyAdd(n, staticStrings(c.Before)+staticStrings(c.After))
		if err != nil {
			return 0, err
		}
	}
	for _, c := range h.cameras {
		var err error
		n, err = historyAdd(n, staticStrings(c.Before)+staticStrings(c.After))
		if err != nil {
			return 0, err
		}
	}
	return n, nil
}

func staticOriginal[T staticRecord](t *staticTable[T]) ([]byte, error) {
	if t.readErr != nil {
		return nil, t.readErr
	}
	if !t.present {
		return nil, ErrMemberNotFound
	}
	return bytes.Clone(t.raw), nil
}

func staticOriginalSize[T staticRecord](t *staticTable[T]) (uint64, error) {
	if t.readErr != nil {
		return 0, t.readErr
	}
	if !t.present {
		return 0, ErrMemberNotFound
	}
	return uint64(len(t.raw)), nil
}

func (t *staticTable[T]) values() []T {
	values := make([]T, 0, t.count)
	for slot := t.first; slot >= 0; slot = t.slots[slot].next {
		values = append(values, t.slots[slot].value)
	}
	return values
}

func (t *staticTable[T]) checkpoint() {
	t.saved = make(map[Handle]T, t.count)
	t.savedStrings = 0
	for slot := t.first; slot >= 0; slot = t.slots[slot].next {
		s := t.slots[slot]
		t.saved[s.handle] = s.value
		t.savedStrings += staticStrings(s.value)
	}
	t.diff = 0
}

func staticSaveMember[T staticRecord](out *saveData, table *staticTable[T], name string, build func() ([]byte, error)) error {
	if table.originalDiff != 0 {
		body, err := build()
		if err != nil {
			return err
		}
		out.writes[name], out.expected[name] = body, body
	} else if table.present && table.rawKnown {
		out.expected[name] = table.raw
	} else if !table.present {
		out.missing = append(out.missing, name)
	}
	return nil
}

func (d *Document) serializeStatic(out *saveData) error {
	if err := staticSaveMember(out, &d.regions, "war3map.w3r", func() ([]byte, error) {
		return (&w3r.File{Version: d.regions.version, Regions: d.regions.values(), Tail: d.regions.tail}).Build()
	}); err != nil {
		return err
	}
	if err := staticSaveMember(out, &d.cameras, "war3map.w3c", func() ([]byte, error) {
		return (&w3c.File{Version: d.cameras.version, Cameras: d.cameras.values(), Tail: d.cameras.tail}).Build()
	}); err != nil {
		return err
	}
	if err := d.serializeUnits(out); err != nil {
		return err
	}
	return d.serializeStartLocations(out)
}

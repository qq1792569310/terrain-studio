package editdoc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"math"
	"strings"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/w3c"
	"terrainstudiokaijuv3/internal/war3/w3r"
)

type MetadataMask uint8

const (
	MetadataRegions MetadataMask = 1 << iota
	MetadataCameras
)

type Region struct {
	Handle Handle
	w3r.Region
}

type MapCamera struct {
	Handle Handle
	w3c.Camera
}

type RegionSpec struct {
	Rect         [4]float32
	Name         string
	WeatherID    [4]byte
	AmbientSound string
	ColorBGRA    *[4]byte `json:"ColorBGRA,omitempty"`
}

type RegionUpdate struct {
	Handle       Handle
	Rect         *[4]float32 `json:"Rect,omitempty"`
	Name         *string     `json:"Name,omitempty"`
	WeatherID    *[4]byte    `json:"WeatherID,omitempty"`
	AmbientSound *string     `json:"AmbientSound,omitempty"`
	ColorBGRA    *[4]byte    `json:"ColorBGRA,omitempty"`
}

type RegionEdit struct {
	Add    []RegionSpec
	Update []RegionUpdate
	Remove []Handle
}

type MapCameraUpdate struct {
	Handle        Handle
	Target        *[2]float32 `json:"Target,omitempty"`
	ZOffset       *float32    `json:"ZOffset,omitempty"`
	Rotation      *float32    `json:"Rotation,omitempty"`
	AngleOfAttack *float32    `json:"AngleOfAttack,omitempty"`
	Distance      *float32    `json:"Distance,omitempty"`
	Roll          *float32    `json:"Roll,omitempty"`
	FOV           *float32    `json:"FOV,omitempty"`
	FarZ          *float32    `json:"FarZ,omitempty"`
	NearZ         *float32    `json:"NearZ,omitempty"`
	Name          *string     `json:"Name,omitempty"`
}

type MapCameraEdit struct {
	Add    []w3c.Camera
	Update []MapCameraUpdate
	Remove []Handle
}

type RegionPage struct {
	DocID    string   `json:"docId"`
	Revision uint64   `json:"revision"`
	Offset   int      `json:"offset"`
	Limit    int      `json:"limit"`
	Total    int      `json:"total"`
	Items    []Region `json:"items"`
	HasMore  bool     `json:"hasMore"`
}

type MapCameraPage struct {
	DocID    string      `json:"docId"`
	Revision uint64      `json:"revision"`
	Offset   int         `json:"offset"`
	Limit    int         `json:"limit"`
	Total    int         `json:"total"`
	Items    []MapCamera `json:"items"`
	HasMore  bool        `json:"hasMore"`
}

type staticRecord interface {
	w3r.Region | w3c.Camera | units.Record
}

type staticSlot[T staticRecord] struct {
	handle     Handle
	value      T
	order      uint64
	alive      bool
	prev, next int
	historyRef uint32
}

// 两种静态表共用槽与历史规则；正文只在受影响槽更新，完整成员只在保存时生成。
type staticTable[T staticRecord] struct {
	// 尾正文借用不可变raw的末段，不重复分配或计费。
	tail                       []byte
	slots                      []staticSlot[T]
	free                       []uint32
	original, saved            map[Handle]T
	raw                        []byte
	present, rawKnown          bool
	readErr, authorErr         error
	version                    uint32
	first, last                int
	count, originalDiff, diff  int
	nextOrder                  uint64
	nextCreation               int64
	valueStrings, savedStrings uint64
	originalStrings            uint64
}

type staticChange[T staticRecord] struct {
	Handle                      Handle
	Before, After               T
	BeforePresent, AfterPresent bool
	Order                       uint64
}

type staticHistory struct {
	regions []staticChange[w3r.Region]
	cameras []staticChange[w3c.Camera]
	units   []staticChange[units.Record]
}

type staticTablePlan[T staticRecord] struct {
	hb                       *historyBudgetAttempt
	seen                     map[Handle]bool
	table                    *staticTable[T]
	changes                  []staticChange[T]
	grown                    []staticSlot[T]
	grownFree                []uint32
	length, capacity, reused int
	nextSlot                 int
	nextOrder                uint64
	nextCreation             int64
	valueStrings             uint64
}

type staticPlan struct {
	regions *staticTablePlan[w3r.Region]
	cameras *staticTablePlan[w3c.Camera]
	units   *staticTablePlan[units.Record]
	history *staticHistory
	mask    MetadataMask
	// 本次sloc移动的回执；见start_location.go。
	starts map[Handle]*StartLocationChange
}

func staticStrings[T staticRecord](v T) uint64 {
	switch x := any(v).(type) {
	case w3r.Region:
		return uint64(len(x.Name)) + uint64(len(x.AmbientSound))
	case w3c.Camera:
		return uint64(len(x.Name))
	case units.Record:
		return uint64(len(x.Raw))
	}
	return 0
}

func staticFloats(v ...float32) bool {
	for _, x := range v {
		if !finite(x) {
			return false
		}
	}
	return true
}

func validRegion(v w3r.Region) bool {
	return staticFloats(v.Rect[:]...) && v.Rect[0] <= v.Rect[2] && v.Rect[1] <= v.Rect[3] && !strings.ContainsRune(v.Name, 0) && !strings.ContainsRune(v.AmbientSound, 0)
}

func cameraFloats(v w3c.Camera) [10]float32 {
	return [10]float32{v.Target[0], v.Target[1], v.ZOffset, v.Rotation, v.AngleOfAttack, v.Distance, v.Roll, v.FOV, v.FarZ, v.NearZ}
}

func validCamera(v w3c.Camera) bool {
	x := cameraFloats(v)
	return staticFloats(x[:]...) && !strings.ContainsRune(v.Name, 0)
}

func staticEqual[T staticRecord](a, b T) bool {
	switch x := any(a).(type) {
	case w3r.Region:
		y := any(b).(w3r.Region)
		for i := range x.Rect {
			if math.Float32bits(x.Rect[i]) != math.Float32bits(y.Rect[i]) {
				return false
			}
		}
		return x.Name == y.Name && x.CreationNumber == y.CreationNumber && x.WeatherID == y.WeatherID && x.AmbientSound == y.AmbientSound && x.ColorBGRA == y.ColorBGRA && x.BlockCamera == y.BlockCamera && x.MinimapColor == y.MinimapColor
	case w3c.Camera:
		y := any(b).(w3c.Camera)
		xf, yf := cameraFloats(x), cameraFloats(y)
		for i := range xf {
			if math.Float32bits(xf[i]) != math.Float32bits(yf[i]) {
				return false
			}
		}
		return x.Name == y.Name
	case units.Record:
		y := any(b).(units.Record)
		// 派生Z与保存序Ordinal不算作者差异；Raw只在新增时产生。
		for _, v := range [...][2]float32{{x.X, y.X}, {x.Y, y.Y}, {x.Rotation, y.Rotation}, {x.Scale[0], y.Scale[0]}, {x.Scale[1], y.Scale[1]}, {x.Scale[2], y.Scale[2]}} {
			if math.Float32bits(v[0]) != math.Float32bits(v[1]) {
				return false
			}
		}
		return x.TypeID == y.TypeID && x.Variation == y.Variation && x.Flags == y.Flags && x.Owner == y.Owner && x.HitPoints == y.HitPoints && x.CustomColor == y.CustomColor && x.CreationNumber == y.CreationNumber && x.RandomMode == y.RandomMode
	}
	return false
}

func newStaticTable[T staticRecord](version uint32) staticTable[T] {
	return staticTable[T]{version: version, first: -1, last: -1, rawKnown: true, original: make(map[Handle]T), saved: make(map[Handle]T)}
}

func loadStaticTable[T staticRecord](table *staticTable[T], raw []byte, readErr error, version uint32, values []T, tail []byte, parseErr error) {
	*table = newStaticTable[T](version)
	if errors.Is(readErr, ErrMemberNotFound) {
		return
	}
	table.present = true
	table.rawKnown = readErr == nil
	table.readErr = readErr
	table.raw = bytes.Clone(raw)
	if readErr != nil {
		table.authorErr = fmt.Errorf("%w：静态成员读取失败：%v", ErrUnsupported, readErr)
		return
	}
	table.tail = table.raw[len(table.raw)-len(tail):]
	if parseErr != nil {
		table.authorErr = fmt.Errorf("%w：静态成员布局：%v", ErrUnsupported, parseErr)
		return
	}
	table.slots = make([]staticSlot[T], len(values))
	table.free = make([]uint32, 0, len(values))
	for i, value := range values {
		h := Handle{Slot: uint32(i), Generation: 1}
		table.slots[i] = staticSlot[T]{handle: h, value: value, order: uint64(i + 1), alive: true, prev: i - 1, next: i + 1}
		table.original[h], table.saved[h] = value, value
		table.valueStrings += staticStrings(value)
		if region, ok := any(value).(w3r.Region); ok && int64(region.CreationNumber) >= table.nextCreation {
			table.nextCreation = int64(region.CreationNumber) + 1
		}
		if unit, ok := any(value).(units.Record); ok && int64(unit.CreationNumber) >= table.nextCreation {
			table.nextCreation = int64(unit.CreationNumber) + 1
		}
	}
	if len(values) != 0 {
		table.first, table.last = 0, len(values)-1
		table.slots[table.last].next = -1
	}
	table.count, table.nextOrder = len(values), uint64(len(values))
	table.originalStrings, table.savedStrings = table.valueStrings, table.valueStrings
}

// 只在冷Open读取一次；坏读与坏布局分别保留，均不伪装成空成员。
func (d *Document) loadStaticMembers() {
	raw, readErr := d.reader.read("war3map.w3r")
	var regions []w3r.Region
	var tail []byte
	version, parseErr := uint32(5), error(nil)
	if readErr == nil {
		var f *w3r.File
		f, parseErr = w3r.ParseFile(raw)
		if parseErr == nil {
			version, regions, tail = f.Version, f.Regions, f.Tail
			for _, value := range regions {
				if !validRegion(value) {
					parseErr = errors.New("区域表含无效作者字段")
					break
				}
			}
		}
	}
	loadStaticTable(&d.regions, raw, readErr, version, regions, tail, parseErr)
	d.loadRegionSounds()
	d.loadUnits()
	raw, readErr = d.reader.read("war3map.w3c")
	var cameras []w3c.Camera
	tail = nil
	version, parseErr = 0, nil
	if readErr == nil {
		var f *w3c.File
		f, parseErr = w3c.Parse(raw)
		if parseErr == nil {
			version, cameras, tail = f.Version, f.Cameras, f.Tail
			for _, value := range cameras {
				if !validCamera(value) {
					parseErr = errors.New("地图镜头表含无效作者字段")
					break
				}
			}
		}
	}
	loadStaticTable(&d.cameras, raw, readErr, version, cameras, tail, parseErr)
}

func (t *staticTable[T]) slot(h Handle) (*staticSlot[T], bool) {
	if h.Generation == 0 || uint64(h.Slot) >= uint64(len(t.slots)) {
		return nil, false
	}
	s := &t.slots[h.Slot]
	return s, s.handle == h
}

func staticDiff[T staticRecord](values map[Handle]T, h Handle, value T, present bool) int {
	old, exists := values[h]
	if exists != present || present && !staticEqual(old, value) {
		return 1
	}
	return 0
}

func (t *staticTable[T]) apply(c staticChange[T]) {
	s, _ := t.slot(c.Handle)
	t.diff -= staticDiff(t.saved, c.Handle, s.value, s.alive)
	t.originalDiff -= staticDiff(t.original, c.Handle, s.value, s.alive)
	if s.alive && !c.AfterPresent {
		if s.prev < 0 {
			t.first = s.next
		} else {
			t.slots[s.prev].next = s.next
		}
		if s.next < 0 {
			t.last = s.prev
		} else {
			t.slots[s.next].prev = s.prev
		}
		t.count--
	}
	if !s.alive && c.AfterPresent {
		prev := t.last
		for prev >= 0 && t.slots[prev].order > s.order {
			prev = t.slots[prev].prev
		}
		next := t.first
		if prev >= 0 {
			next = t.slots[prev].next
			t.slots[prev].next = int(c.Handle.Slot)
		} else {
			t.first = int(c.Handle.Slot)
		}
		if next >= 0 {
			t.slots[next].prev = int(c.Handle.Slot)
		} else {
			t.last = int(c.Handle.Slot)
		}
		s.prev, s.next = prev, next
		t.count++
	}
	if c.AfterPresent {
		t.valueStrings -= staticStrings(s.value)
		s.value = c.After
		t.valueStrings += staticStrings(s.value)
	}
	s.alive = c.AfterPresent
	t.diff += staticDiff(t.saved, c.Handle, s.value, s.alive)
	t.originalDiff += staticDiff(t.original, c.Handle, s.value, s.alive)
}

func (t *staticTable[T]) owned() uint64 {
	// map报价保守包含桶余量；字符串正文与槽/历史头分开计，不按热命令扫描全表。
	return t.ownedFor(cap(t.slots), cap(t.free), len(t.slots), t.valueStrings)
}

func (t *staticTable[T]) ownedFor(capacity, freeCapacity, length int, values uint64) uint64 {
	// 已预留下一保存检查点的条目和字符串上界，Save成功不突然增加未报价的常驻量。
	return uint64(unsafe.Sizeof(*t)) + uint64(capacity)*uint64(unsafe.Sizeof(staticSlot[T]{})) + uint64(freeCapacity)*4 + uint64(cap(t.raw)) + uint64(len(t.original)+max(len(t.saved), length))*uint64(2*(unsafe.Sizeof(Handle{})+unsafe.Sizeof(*new(T))+16)) + values + t.originalStrings + max(t.savedStrings, values)
}

func newStaticPlan[T staticRecord](table *staticTable[T], additions, operations int, hb *historyBudgetAttempt) (*staticTablePlan[T], error) {
	if table.authorErr != nil {
		return nil, table.authorErr
	}
	length := uint64(len(table.slots)) + uint64(max(0, additions-len(table.free)))
	if length > uint64(math.MaxUint32)+1 || length > uint64(int(^uint(0)>>1)) || uint64(additions) > math.MaxUint64-table.nextOrder {
		return nil, ErrInvalidEdit
	}
	capacity, err := historyCapacity(cap(table.slots), int(length))
	if err != nil {
		return nil, err
	}
	bytes, err := historyMul(uint64(operations), uint64(unsafe.Sizeof(staticChange[T]{}))+64)
	if err != nil {
		return nil, err
	}
	bytes += uint64(unsafe.Sizeof(staticTablePlan[T]{}))
	if capacity != cap(table.slots) {
		bytes += uint64(capacity) * uint64(unsafe.Sizeof(staticSlot[T]{})+4)
	}
	if err = hb.hold(bytes); err != nil {
		return nil, err
	}
	p := &staticTablePlan[T]{table: table, hb: hb, seen: make(map[Handle]bool, operations), length: int(length), capacity: capacity, nextSlot: len(table.slots), nextOrder: table.nextOrder, nextCreation: table.nextCreation, valueStrings: table.valueStrings, changes: make([]staticChange[T], 0, operations)}
	if capacity != cap(table.slots) {
		p.grown = make([]staticSlot[T], int(length), capacity)
		copy(p.grown, table.slots)
		p.grownFree = make([]uint32, len(table.free), capacity)
		copy(p.grownFree, table.free)
	}
	return p, nil
}

func (p *staticTablePlan[T]) add(value T) error {
	var err error
	value, err = ownStaticStrings(value, p.hb)
	if err != nil {
		return err
	}
	var handle Handle
	if p.reused < len(p.table.free) {
		i := p.table.free[len(p.table.free)-1-p.reused]
		old := p.table.slots[i]
		if old.handle.Generation == math.MaxUint32 {
			return ErrInvalidEdit
		}
		handle = Handle{Slot: i, Generation: old.handle.Generation + 1}
		p.valueStrings -= staticStrings(old.value)
		p.reused++
	} else {
		handle = Handle{Slot: uint32(p.nextSlot), Generation: 1}
		p.nextSlot++
	}
	p.nextOrder++
	p.changes = append(p.changes, staticChange[T]{Handle: handle, After: value, AfterPresent: true, Order: p.nextOrder})
	p.valueStrings += staticStrings(value)
	return nil
}

func (p *staticTablePlan[T]) change(handle Handle, after *T) error {
	if p.seen[handle] {
		return fmt.Errorf("%w：静态条目重复或交叉修改", ErrInvalidEdit)
	}
	p.seen[handle] = true
	s, ok := p.table.slot(handle)
	if !ok || !s.alive {
		return fmt.Errorf("%w：静态条目句柄无效", ErrInvalidEdit)
	}
	if s.historyRef == math.MaxUint32 {
		return ErrHistoryBudget
	}
	c := staticChange[T]{Handle: handle, Before: s.value, BeforePresent: true, Order: s.order}
	if after != nil {
		c.After, c.AfterPresent = *after, true
		if staticEqual(c.Before, c.After) {
			return nil
		}
		var err error
		c.After, err = ownStaticStrings(c.After, p.hb)
		if err != nil {
			return err
		}
		p.valueStrings = p.valueStrings - staticStrings(s.value) + staticStrings(*after)
	}
	p.changes = append(p.changes, c)
	return nil
}

func ownStaticStrings[T staticRecord](value T, hb *historyBudgetAttempt) (T, error) {
	if err := hb.hold(staticStrings(value)); err != nil {
		return value, err
	}
	switch v := any(value).(type) {
	case w3r.Region:
		v.Name, v.AmbientSound = strings.Clone(v.Name), strings.Clone(v.AmbientSound)
		return any(v).(T), nil
	case w3c.Camera:
		v.Name = strings.Clone(v.Name)
		return any(v).(T), nil
	}
	return value, nil
}

func (p *staticTablePlan[T]) install() {
	t := p.table
	if p.grown != nil {
		t.slots, t.free = p.grown, p.grownFree
	} else {
		t.slots = t.slots[:p.length]
	}
	t.free = t.free[:len(t.free)-p.reused]
	for _, c := range p.changes {
		if !c.BeforePresent {
			old := t.slots[c.Handle.Slot]
			if old.handle != c.Handle {
				t.valueStrings -= staticStrings(old.value)
				t.slots[c.Handle.Slot] = staticSlot[T]{handle: c.Handle, order: c.Order, prev: -1, next: -1}
			}
		}
		t.apply(c)
	}
	t.nextCreation, t.nextOrder = p.nextCreation, p.nextOrder
}

func (p *staticPlan) changed() bool { return p != nil && p.mask != 0 }

func (p *staticPlan) install() {
	if p == nil {
		return
	}
	if p.regions != nil {
		p.regions.install()
	}
	if p.cameras != nil {
		p.cameras.install()
	}
	if p.units != nil {
		p.units.install()
	}
}

func (d *Document) ApplyRegions(meta Meta, edit RegionEdit) (ChangeSet, error) {
	return d.Apply(meta, Edit{Regions: &edit})
}

func (d *Document) ApplyCameras(meta Meta, edit MapCameraEdit) (ChangeSet, error) {
	return d.Apply(meta, Edit{Cameras: &edit})
}

func (d *Document) planStatic(edit Edit, hb *historyBudgetAttempt) (*staticPlan, error) {
	if edit.Regions == nil && edit.Cameras == nil && edit.Units == nil {
		return nil, nil
	}
	exclusive := 0
	for _, present := range []bool{edit.Regions != nil, edit.Cameras != nil, edit.Units != nil} {
		if present {
			exclusive++
		}
	}
	if exclusive != 1 || len(edit.Add)+len(edit.Remove)+len(edit.Update)+len(edit.Height) != 0 {
		return nil, fmt.Errorf("%w：静态作者正文必须独占事务", ErrInvalidEdit)
	}
	if err := hb.hold(uint64(unsafe.Sizeof(staticPlan{}) + unsafe.Sizeof(staticHistory{}))); err != nil {
		return nil, err
	}
	p := &staticPlan{history: &staticHistory{}}
	if e := edit.Regions; e != nil {
		plan, err := newStaticPlan(&d.regions, len(e.Add), len(e.Add)+len(e.Update)+len(e.Remove), hb)
		if err != nil {
			return nil, err
		}
		p.regions = plan
		for _, h := range e.Remove {
			if err = plan.change(h, nil); err != nil {
				return nil, err
			}
		}
		for _, update := range e.Update {
			s, ok := d.regions.slot(update.Handle)
			if !ok || !s.alive {
				return nil, ErrInvalidEdit
			}
			value := s.value
			if update.Rect != nil {
				value.Rect = *update.Rect
			}
			if update.Name != nil {
				value.Name = *update.Name
			}
			if update.WeatherID != nil {
				value.WeatherID = *update.WeatherID
			}
			if update.AmbientSound != nil {
				// 只校验作者改成的新值；原区域已有的环境音保原字节，不追溯。
				if *update.AmbientSound != value.AmbientSound {
					if err = d.regionSounds.check(*update.AmbientSound); err != nil {
						return nil, err
					}
				}
				value.AmbientSound = *update.AmbientSound
			}
			if update.ColorBGRA != nil {
				value.ColorBGRA = *update.ColorBGRA
			}
			if !validRegion(value) {
				return nil, ErrInvalidEdit
			}
			if err = plan.change(update.Handle, &value); err != nil {
				return nil, err
			}
		}
		for _, spec := range e.Add {
			if plan.nextCreation > math.MaxInt32 {
				return nil, ErrInvalidEdit
			}
			value := w3r.Region{Rect: spec.Rect, Name: spec.Name, CreationNumber: int32(plan.nextCreation), WeatherID: spec.WeatherID, AmbientSound: spec.AmbientSound, ColorBGRA: [4]byte{0, 0, 255, 255}}
			if value.Name == "" {
				value.Name = fmt.Sprintf("Region %03d", plan.nextCreation)
			}
			if spec.ColorBGRA != nil {
				value.ColorBGRA = *spec.ColorBGRA
			}
			if !validRegion(value) {
				return nil, ErrInvalidEdit
			}
			if err = d.regionSounds.check(value.AmbientSound); err != nil {
				return nil, err
			}
			if err = plan.add(value); err != nil {
				return nil, err
			}
			plan.nextCreation++
		}
		p.history.regions = plan.changes
		if len(plan.changes) != 0 {
			p.mask = MetadataRegions
		}
	}
	if e := edit.Cameras; e != nil {
		plan, err := newStaticPlan(&d.cameras, len(e.Add), len(e.Add)+len(e.Update)+len(e.Remove), hb)
		if err != nil {
			return nil, err
		}
		p.cameras = plan
		for _, h := range e.Remove {
			if err = plan.change(h, nil); err != nil {
				return nil, err
			}
		}
		for _, update := range e.Update {
			s, ok := d.cameras.slot(update.Handle)
			if !ok || !s.alive {
				return nil, ErrInvalidEdit
			}
			value := s.value
			if update.Target != nil {
				value.Target = *update.Target
			}
			if update.Name != nil {
				value.Name = *update.Name
			}
			for _, field := range []struct {
				target *float32
				source *float32
			}{{&value.ZOffset, update.ZOffset}, {&value.Rotation, update.Rotation}, {&value.AngleOfAttack, update.AngleOfAttack}, {&value.Distance, update.Distance}, {&value.Roll, update.Roll}, {&value.FOV, update.FOV}, {&value.FarZ, update.FarZ}, {&value.NearZ, update.NearZ}} {
				if field.source != nil {
					*field.target = *field.source
				}
			}
			if !validCamera(value) {
				return nil, ErrInvalidEdit
			}
			if err = plan.change(update.Handle, &value); err != nil {
				return nil, err
			}
		}
		for _, value := range e.Add {
			if value.Name == "" {
				value.Name = fmt.Sprintf("Camera %03d", plan.nextOrder)
			}
			if !validCamera(value) {
				return nil, ErrInvalidEdit
			}
			if err = plan.add(value); err != nil {
				return nil, err
			}
		}
		p.history.cameras = plan.changes
		if len(plan.changes) != 0 {
			p.mask = MetadataCameras
		}
	}
	if e := edit.Units; e != nil {
		plan, err := d.planUnits(e, hb)
		if err != nil {
			return nil, err
		}
		p.units = plan
		p.history.units = plan.changes
		if len(plan.changes) != 0 {
			p.mask = MetadataUnits
		}
		if p.starts, err = d.planStartLocations(plan.changes); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func (d *Document) checkStaticRead(docID string, revision uint64) error {
	if d.dead.Load() {
		return ErrClosed
	}
	if docID != d.id || revision == 0 || revision != d.revision {
		return ErrRevisionConflict
	}
	return nil
}

func (d *Document) ReadRegions(docID string, revision uint64, offset, limit int) (RegionPage, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	p := RegionPage{DocID: d.id, Revision: d.revision, Offset: offset, Limit: limit, Total: d.regions.count, Items: []Region{}}
	if err := d.checkStaticRead(docID, revision); err != nil {
		return p, err
	}
	if d.regions.authorErr != nil {
		return p, d.regions.authorErr
	}
	if offset < 0 || offset > p.Total || limit < 1 || limit > 256 {
		return p, ErrInvalidEdit
	}
	index := 0
	for slot := d.regions.first; slot >= 0 && len(p.Items) < limit; slot = d.regions.slots[slot].next {
		s := d.regions.slots[slot]
		if index >= offset {
			p.Items = append(p.Items, Region{Handle: s.handle, Region: s.value})
		}
		index++
	}
	p.HasMore = offset+len(p.Items) < p.Total
	return p, nil
}

func (d *Document) ReadCameras(docID string, revision uint64, offset, limit int) (MapCameraPage, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	p := MapCameraPage{DocID: d.id, Revision: d.revision, Offset: offset, Limit: limit, Total: d.cameras.count, Items: []MapCamera{}}
	if err := d.checkStaticRead(docID, revision); err != nil {
		return p, err
	}
	if d.cameras.authorErr != nil {
		return p, d.cameras.authorErr
	}
	if offset < 0 || offset > p.Total || limit < 1 || limit > 256 {
		return p, ErrInvalidEdit
	}
	index := 0
	for slot := d.cameras.first; slot >= 0 && len(p.Items) < limit; slot = d.cameras.slots[slot].next {
		s := d.cameras.slots[slot]
		if index >= offset {
			p.Items = append(p.Items, MapCamera{Handle: s.handle, Camera: s.value})
		}
		index++
	}
	p.HasMore = offset+len(p.Items) < p.Total
	return p, nil
}

func (d *Document) ReadRegionTable(docID string, revision uint64) ([]Region, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if err := d.checkStaticRead(docID, revision); err != nil {
		return nil, err
	}
	if d.regions.authorErr != nil {
		return nil, d.regions.authorErr
	}
	values := make([]Region, 0, d.regions.count)
	for slot := d.regions.first; slot >= 0; slot = d.regions.slots[slot].next {
		s := d.regions.slots[slot]
		values = append(values, Region{Handle: s.handle, Region: s.value})
	}
	return values, nil
}

func writeStaticFingerprint(h hash.Hash, edit Edit) {
	var raw [8]byte
	put := func(v uint64) { binary.LittleEndian.PutUint64(raw[:], v); _, _ = h.Write(raw[:]) }
	str := func(v string) { put(uint64(len(v))); _, _ = h.Write([]byte(v)) }
	floats := func(v []float32) {
		for _, x := range v {
			put(uint64(math.Float32bits(x)))
		}
	}
	handle := func(v Handle) { put(uint64(v.Slot)); put(uint64(v.Generation)) }
	optional := func(present bool) bool {
		if present {
			put(1)
		} else {
			put(0)
		}
		return present
	}
	if optional(edit.Regions != nil) {
		e := edit.Regions
		put(uint64(len(e.Add)))
		for _, v := range e.Add {
			floats(v.Rect[:])
			str(v.Name)
			_, _ = h.Write(v.WeatherID[:])
			str(v.AmbientSound)
			if optional(v.ColorBGRA != nil) {
				_, _ = h.Write(v.ColorBGRA[:])
			}
		}
		put(uint64(len(e.Remove)))
		for _, v := range e.Remove {
			handle(v)
		}
		put(uint64(len(e.Update)))
		for _, v := range e.Update {
			handle(v.Handle)
			if optional(v.Rect != nil) {
				floats(v.Rect[:])
			}
			if optional(v.Name != nil) {
				str(*v.Name)
			}
			if optional(v.WeatherID != nil) {
				_, _ = h.Write(v.WeatherID[:])
			}
			if optional(v.AmbientSound != nil) {
				str(*v.AmbientSound)
			}
			if optional(v.ColorBGRA != nil) {
				_, _ = h.Write(v.ColorBGRA[:])
			}
		}
	}
	writeUnitFingerprint(h, edit.Units)
	if optional(edit.Cameras != nil) {
		e := edit.Cameras
		put(uint64(len(e.Add)))
		for _, v := range e.Add {
			f := cameraFloats(v)
			floats(f[:])
			str(v.Name)
		}
		put(uint64(len(e.Remove)))
		for _, v := range e.Remove {
			handle(v)
		}
		put(uint64(len(e.Update)))
		for _, v := range e.Update {
			handle(v.Handle)
			if optional(v.Target != nil) {
				floats(v.Target[:])
			}
			for _, p := range []*float32{v.ZOffset, v.Rotation, v.AngleOfAttack, v.Distance, v.Roll, v.FOV, v.FarZ, v.NearZ} {
				if optional(p != nil) {
					put(uint64(math.Float32bits(*p)))
				}
			}
			if optional(v.Name != nil) {
				str(*v.Name)
			}
		}
	}
}

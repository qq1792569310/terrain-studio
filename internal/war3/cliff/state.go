package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"runtime"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
	"unsafe"
)

// 私有三级页目录只复制命中路径；正文页从不原地写入旧状态。
type pageNode[T any] struct {
	branches map[byte]*pageNode[T]
	page     *[256]T
	key      Key
	owned    uint64
}

func pageGet[T any](r *pageNode[T], id uint32) T {
	var zero T
	if r == nil {
		return zero
	}
	for shift := uint(24); shift >= 8; shift -= 8 {
		r = r.branches[byte(id>>shift)]
		if r == nil {
			return zero
		}
		if shift == 8 {
			break
		}
	}
	if r.page == nil {
		return zero
	}
	return r.page[byte(id)]
}
func pageSet[T any](r *pageNode[T], id uint32, value T, encode func(T) []byte) *pageNode[T] {
	return pageSetAt(r, id, value, 24, encode)
}
func pageSetAt[T any](r *pageNode[T], id uint32, value T, shift uint, encode func(T) []byte) *pageNode[T] {
	n := &pageNode[T]{}
	if r != nil {
		*n = *r
	}
	if shift == 0 {
		n.page = new([256]T)
		if r != nil && r.page != nil {
			*n.page = *r.page
		}
		n.page[byte(id)] = value
		h := sha256.New()
		for _, v := range n.page {
			h.Write(encode(v))
		}
		copy(n.key[:], h.Sum(nil))
		n.owned = uint64(unsafe.Sizeof(*n)) + uint64(unsafe.Sizeof(*n.page))
		return n
	}
	n.branches = make(map[byte]*pageNode[T])
	if r != nil {
		for k, v := range r.branches {
			n.branches[k] = v
		}
	}
	k := byte(id >> shift)
	n.branches[k] = pageSetAt(n.branches[k], id, value, shift-8, encode)
	h := sha256.New()
	for i := 0; i < 256; i++ {
		if p := n.branches[byte(i)]; p != nil {
			h.Write([]byte{byte(i)})
			h.Write(p.key[:])
		}
	}
	copy(n.key[:], h.Sum(nil))
	n.owned = uint64(unsafe.Sizeof(*n)) + uint64(len(n.branches))*16
	for _, c := range n.branches {
		n.owned += c.owned
	}
	return n
}

// pageSetMany 与按序逐个pageSet结果相同（同值覆盖、键与owned一致，未触及子树共享），
// 但每个触及的页与分支只复制并重算一次哈希。
func pageSetMany[T any](r *pageNode[T], values map[uint32]T, shift uint, encode func(T) []byte) *pageNode[T] {
	n := &pageNode[T]{}
	if r != nil {
		*n = *r
	}
	if shift == 0 {
		n.page = new([256]T)
		if r != nil && r.page != nil {
			*n.page = *r.page
		}
		for id, value := range values {
			n.page[byte(id)] = value
		}
		h := sha256.New()
		for _, v := range n.page {
			h.Write(encode(v))
		}
		copy(n.key[:], h.Sum(nil))
		n.owned = uint64(unsafe.Sizeof(*n)) + uint64(unsafe.Sizeof(*n.page))
		return n
	}
	groups := map[byte]map[uint32]T{}
	for id, value := range values {
		k := byte(id >> shift)
		if groups[k] == nil {
			groups[k] = map[uint32]T{}
		}
		groups[k][id] = value
	}
	n.branches = make(map[byte]*pageNode[T])
	if r != nil {
		for k, v := range r.branches {
			n.branches[k] = v
		}
	}
	for k, group := range groups {
		n.branches[k] = pageSetMany(n.branches[k], group, shift-8, encode)
	}
	h := sha256.New()
	for i := 0; i < 256; i++ {
		if p := n.branches[byte(i)]; p != nil {
			h.Write([]byte{byte(i)})
			h.Write(p.key[:])
		}
	}
	copy(n.key[:], h.Sum(nil))
	n.owned = uint64(unsafe.Sizeof(*n)) + uint64(len(n.branches))*16
	for _, c := range n.branches {
		n.owned += c.owned
	}
	return n
}

type pointValue struct {
	surface   SurfacePoint
	variation byte
}
type State struct {
	native                    *water.NativePointView
	logicalCold               bool
	logicalPointKey           Key
	layout                    *GridLayout
	stamp                     GroundStamp
	bound                     bool
	minimum                   int32
	profile                   Profile
	points                    *pageNode[pointValue]
	reasons                   *pageNode[GroundSkipReason]
	chunks                    *pageNode[*chunkState]
	deps                      *HeightDependencies
	runtime                   []RuntimeGround
	selectionKey, resourceKey Key
	line                      TextureObjectKey
	exportLimit               uint64
	cost                      Cost
	slots, nodes, layers      uint64
	derived, key              Key
	special                   *special.Definition
	catalog                   *TopologyCatalog
	layerState                *special.LayerState
	runtimePages              *pageNode[RuntimeGround]
	runtimeLookup             *pageNode[runtimeIndex]
	runtimeCount              uint32
	authorPages               *pageNode[[7]byte]
	topologySelection         *pageNode[Key]
	topologyOwned             uint64
	fallbackPages             [16]*pageNode[bool]
	groundOwned               uint64
	schedule                  *scheduleRoot
	groundPublications        *pageNode[*GroundCellPublication]
	executedWPM               *pageNode[Key]
	memory                    *stateMemory
}

func (s *State) Info() StateInfo {
	if s == nil {
		return StateInfo{}
	}
	return StateInfo{s.key, s.layout.info.Key, s.selectionKey, s.resourceKey, s.derived, s.stamp, s.profile, s.Cost().OwnedBytes, uint64(s.layout.info.ChunkWidth) * uint64(s.layout.info.ChunkHeight), s.slots, s.nodes, s.layers}
}
func (s *State) Clone() *State {
	if s == nil {
		return nil
	}
	n := *s
	return &n
}
func (s *State) Cost() Cost {
	if s == nil {
		return Cost{}
	}
	c := s.cost
	if s.memory != nil {
		c.OwnedBytes = s.memory.owned
	}
	return c
}
func (s *State) Layout() *GridLayout {
	if s == nil {
		return nil
	}
	return s.layout
}
func (s *State) HeightDependencies() *HeightDependencies {
	if s == nil {
		return nil
	}
	return s.deps
}
func (s *State) Point(id PointID) (SurfacePoint, error) {
	if s == nil || !s.layout.validPoint(id) {
		return SurfacePoint{}, fault(InvalidInput, "point", "点越界")
	}
	return pageGet(s.points, uint32(id)).surface, nil
}
func (s *State) SurfaceTriangle(cell CellID, tri uint8) (SurfaceTriangle, error) {
	g, e := s.GroundCell(cell)
	if e != nil {
		return SurfaceTriangle{}, e
	}
	if !g.Visible {
		return SurfaceTriangle{}, fault(NoSurface, "surface", "原发布门省略此格")
	}
	if tri > 1 {
		return SurfaceTriangle{}, fault(InvalidInput, "surface", "三角编号无效")
	}
	p, _ := s.layout.cellPoints(cell)
	order := [2][3]int{{0, 1, 2}, {2, 1, 3}}
	out := SurfaceTriangle{Cell: cell, Triangle: tri}
	for j, c := range order[tri] {
		v := pageGet(s.points, uint32(p[c])).surface
		out.Points[j] = p[c]
		out.Position[j] = v.Position
		out.Normal[j] = v.Normal
	}
	return out, nil
}
func pointBytes(v pointValue) []byte {
	b := make([]byte, 0, 64)
	b = appendU32(b, uint32(v.surface.ID))
	for _, q := range v.surface.Position {
		b = appendU32(b, math.Float32bits(q))
	}
	for _, q := range v.surface.Normal {
		b = appendU32(b, math.Float32bits(q))
	}
	d := v.surface.Display
	b = append(b, v.variation, d.AuthorGroundIndex, d.Code, byte(d.Kind))
	b = appendU32(b, d.RuntimeGroundIndex)
	b = append(b, d.GroundID[:]...)
	b = appendU32(b, d.AllocatedRuntimeGroundIndex)
	b = append(b, d.RequestedGroundID[:]...)
	if d.UsesStock0 {
		b = append(b, 1)
	} else {
		b = append(b, 0)
	}
	if d.HasAllocation {
		b = append(b, 1)
	} else {
		b = append(b, 0)
	}
	return b
}
func reasonBytes(v GroundSkipReason) []byte { return []byte{byte(v)} }
func chunkBytes(c *chunkState) []byte {
	if c == nil {
		return nil
	}
	return c.geometry.Key[:]
}
func appendU32(b []byte, v uint32) []byte { return binary.LittleEndian.AppendUint32(b, v) }
func (s *State) seal() {
	_ = s.sealWithWorkspace(nil)
}

// 上界只用于本次分配前预扣，不替代封存后的真实owned。
func (s *State) sealWithUpper(addedUpper uint64, check func(addedUpper, workspace uint64) error) error {
	if check == nil {
		s.seal()
		return nil
	}
	upper, e := checkedAdd(addedUpper, freezeMemoryUpper(s))
	if e != nil {
		return e
	}
	return s.sealWithWorkspace(func(workspace uint64) error { return check(upper, workspace) })
}

func (s *State) sealWithWorkspace(check func(uint64) error) error {
	if s.catalog != nil {
		if e := s.freezeMemoryWithWorkspace(check); e != nil {
			return e
		}
	}
	s.sealKeys()
	return nil
}

// 仅供正文已冻结、随后只改键值的词法段；不构造新票据或修改owned。
func (s *State) sealKeys() {
	h := sha256.New()
	h.Write([]byte("R6/Derived/1"))
	h.Write(s.layout.info.Key[:])
	h.Write(s.selectionKey[:])
	h.Write(s.resourceKey[:])
	if s.catalog != nil {
		h.Write(s.catalog.info.Key[:])
		if s.schedule == nil && s.layerState != nil {
			i := s.layerState.Info()
			h.Write(i.Key[:])
		}
		keys := []Key{pageKey(s.topologySelection), pageKey(s.groundPublications), pageKey(s.executedWPM)}
		if s.schedule == nil {
			keys = append(keys, pageKey(s.runtimePages), pageKey(s.authorPages))
		}
		for _, k := range keys {
			h.Write(k[:])
		}
	}
	if s.special != nil {
		info := s.special.Info()
		h.Write(info.Key[:])
	}
	if s.points != nil {
		h.Write(s.points.key[:])
	}
	if s.reasons != nil {
		h.Write(s.reasons.key[:])
	}
	if s.chunks != nil {
		h.Write(s.chunks.key[:])
	}
	copy(s.derived[:], h.Sum(nil))
	h = sha256.New()
	h.Write(s.derived[:])
	if s.native != nil {
		k := s.native.Info().Key
		h.Write(k[:])
	}
	if s.schedule != nil {
		a := s.AuthorKey()
		h.Write(a[:])
		h.Write(s.schedule.key[:])
	}
	h.Write([]byte(s.stamp.DocumentID))
	h.Write(s.stamp.SourceSHA[:])
	h.Write(binary.LittleEndian.AppendUint64(nil, s.stamp.Revision))
	copy(s.key[:], h.Sum(nil))
}

func pageApply[T any](root *pageNode[T], values map[uint32]T, encode func(T) []byte) (*pageNode[T], uint64) {
	pages := make(map[uint32]*[256]T)
	for id, v := range values {
		p := id >> 8
		arr := pages[p]
		if arr == nil {
			arr = new([256]T)
			// 同页只查一次旧叶；数组复制保留原浅复制及旧根只读语义。
			leaf := root
			for shift := uint(24); leaf != nil && shift >= 8; shift -= 8 {
				leaf = leaf.branches[byte(id>>shift)]
			}
			if leaf != nil && leaf.page != nil {
				*arr = *leaf.page
			}
			pages[p] = arr
		}
		arr[byte(id)] = v
	}
	var copied uint64
	for id, arr := range pages {
		copied += 256*uint64(unsafe.Sizeof(*new(T))) + pageDirectoryCopied(root, id<<8)
		root = pageInstall(root, id<<8, arr, 24, encode)
	}
	return root, copied
}

// 计自有目录节点和复制的逻辑entry载荷；不冒map桶、分配器或总heap实测。
func pageDirectoryCopied[T any](root *pageNode[T], id uint32) uint64 {
	type entry struct {
		key   byte
		value *pageNode[T]
	}
	n := 4 * uint64(unsafe.Sizeof(pageNode[T]{}))
	for shift := uint(24); shift >= 8; shift -= 8 {
		count := 0
		var child *pageNode[T]
		key := byte(id >> shift)
		if root != nil {
			count = len(root.branches)
			child = root.branches[key]
		}
		if child == nil {
			count++
		}
		n += uint64(count) * uint64(unsafe.Sizeof(entry{}))
		root = child
		if shift == 8 {
			break
		}
	}
	return n
}
func pageInstall[T any](r *pageNode[T], id uint32, arr *[256]T, shift uint, encode func(T) []byte) *pageNode[T] {
	n := &pageNode[T]{}
	if shift == 0 {
		n.page = arr
		h := sha256.New()
		for _, v := range arr {
			h.Write(encode(v))
		}
		copy(n.key[:], h.Sum(nil))
		n.owned = uint64(unsafe.Sizeof(*n)) + uint64(unsafe.Sizeof(*n.page))
		return n
	}
	n.branches = make(map[byte]*pageNode[T])
	if r != nil {
		for k, v := range r.branches {
			n.branches[k] = v
		}
	}
	k := byte(id >> shift)
	n.branches[k] = pageInstall(n.branches[k], id, arr, shift-8, encode)
	h := sha256.New()
	for i := 0; i < 256; i++ {
		if p := n.branches[byte(i)]; p != nil {
			h.Write([]byte{byte(i)})
			h.Write(p.key[:])
		}
	}
	copy(n.key[:], h.Sum(nil))
	n.owned = uint64(unsafe.Sizeof(*n)) + uint64(len(n.branches))*16
	for _, c := range n.branches {
		n.owned += c.owned
	}
	return n
}

func pageKey[T any](n *pageNode[T]) Key {
	if n == nil {
		return Key{}
	}
	return n.key
}
func pageOwned[T any](n *pageNode[T]) uint64 {
	if n == nil {
		return 0
	}
	return n.owned
}

// 作者身份不借用显示cache；完整表和7B页即使没有点差也参与根身份。
func (s *State) AuthorKey() Key {
	if s == nil {
		return Key{}
	}
	h := sha256.New()
	h.Write([]byte("R11/Author/1"))
	if s.native != nil {
		k := s.native.AuthorKey()
		h.Write(k[:])
	}
	p := pageKey(s.authorPages)
	h.Write(p[:])
	p = s.PaletteKey()
	h.Write(p[:])
	h.Write([]byte(s.stamp.DocumentID))
	h.Write(s.stamp.SourceSHA[:])
	h.Write(binary.LittleEndian.AppendUint64(nil, s.stamp.Revision))
	if s.layerState != nil {
		v := s.layerState.Info()
		h.Write(v.Key[:])
	}
	if s.special != nil && s.special.ResourceUniverse() != nil {
		v := s.special.AuthorKey()
		h.Write(v[:])
	}
	var out Key
	copy(out[:], h.Sum(nil))
	return out
}

// 只保存分配身份和长度的不可变票据，不以票据强持已经结束的正文版本。
type memoryAllocation struct {
	address uintptr
	bytes   uint64
}
type memoryReceipt struct {
	allocations       []memoryAllocation
	children          []*memoryReceipt
	exported, entries uint64
	references        uint64
}
type memoryPage struct {
	source   uintptr
	version  Key
	receipt  *memoryReceipt
	branches map[byte]*memoryPage
	bodies   map[uintptr]*memoryReceipt
}
type stateMemory struct {
	pages                  []*memoryPage
	receipt                *memoryReceipt
	owned                  uint64
	layerIdentity          [4]uintptr
	layerIndex, layerPages *memoryReceipt
}

func allocationOf[T any](p *T) memoryAllocation {
	if p == nil {
		return memoryAllocation{}
	}
	return memoryAllocation{uintptr(unsafe.Pointer(p)), uint64(unsafe.Sizeof(*p))}
}
func sliceAllocation[T any](v []T) memoryAllocation {
	if cap(v) == 0 {
		return memoryAllocation{}
	}
	return memoryAllocation{uintptr(unsafe.Pointer(unsafe.SliceData(v))), uint64(cap(v)) * uint64(unsafe.Sizeof(*new(T)))}
}
func (r *memoryReceipt) add(v memoryAllocation) {
	if v.address != 0 && v.bytes != 0 {
		r.allocations = append(r.allocations, v)
	}
}
func (r *memoryReceipt) finish() {
	r.add(allocationOf(r))
	r.add(sliceAllocation(r.children))
	// 最终append可能扩容，先留自身entry再写其最终backing身份。
	r.allocations = append(r.allocations, memoryAllocation{})
	r.allocations[len(r.allocations)-1] = sliceAllocation(r.allocations)
	r.entries = uint64(len(r.allocations)) + 1
	for _, c := range r.children {
		r.entries += c.entries
	}
}
func (r *memoryReceipt) child(v *memoryReceipt) {
	if v != nil {
		r.children = append(r.children, v)
	}
}

func pageMemory[T any](n *pageNode[T], old *memoryPage, body func(T) *memoryReceipt) *memoryPage {
	if n == nil {
		return nil
	}
	address := uintptr(unsafe.Pointer(n))
	if old != nil && old.source == address && old.version == n.key {
		return old
	}
	m := &memoryPage{source: address, version: n.key, receipt: &memoryReceipt{}}
	r := m.receipt
	r.add(allocationOf(n))
	r.add(allocationOf(n.page))
	r.add(allocationOf(m))
	if n.page != nil && body != nil {
		m.bodies = make(map[uintptr]*memoryReceipt)
		for _, v := range n.page {
			// body的首项是正文头身份；只在新页上读固定256项头，旧GEOS票据直接复用。
			var key uintptr
			switch x := any(v).(type) {
			case *chunkState:
				key = uintptr(unsafe.Pointer(x))
			case *GroundCellPublication:
				key = uintptr(unsafe.Pointer(x))
			case []ChunkID:
				if len(x) > 0 {
					key = uintptr(unsafe.Pointer(unsafe.SliceData(x)))
				}
			case []PointID:
				if len(x) > 0 {
					key = uintptr(unsafe.Pointer(unsafe.SliceData(x)))
				}
			}
			if key == 0 {
				continue
			}
			q := m.bodies[key]
			if q != nil {
				continue
			}
			if old != nil {
				q = old.bodies[key]
			}
			if q == nil {
				q = body(v)
			}
			if q != nil {
				m.bodies[key] = q
				r.child(q)
			}
		}
	}
	if len(n.branches) > 0 {
		m.branches = make(map[byte]*memoryPage, len(n.branches))
		for k, v := range n.branches {
			var prev *memoryPage
			if old != nil {
				prev = old.branches[k]
			}
			q := pageMemory(v, prev, body)
			m.branches[k] = q
			r.child(q.receipt)
		}
	}
	// map只按当前逻辑entry载荷计，沿用原目录账域，不冒分配器桶实测。
	if len(n.branches) > 0 {
		r.add(memoryAllocation{uintptr(unsafe.Pointer(n)) + 1, uint64(len(n.branches)) * 16})
	}
	if len(m.branches) > 0 {
		r.add(memoryAllocation{uintptr(unsafe.Pointer(m)) + 1, uint64(len(m.branches)) * 16})
	}
	if len(m.bodies) > 0 {
		r.add(memoryAllocation{uintptr(unsafe.Pointer(m)) + 2, uint64(len(m.bodies)) * 16})
	}
	r.finish()
	return m
}
func chunkMemory(c *chunkState) *memoryReceipt {
	if c == nil {
		return nil
	}
	r := &memoryReceipt{}
	r.add(allocationOf(c))
	r.add(sliceAllocation(c.slots))
	r.add(sliceAllocation(c.geometry.Slots))
	for _, s := range c.slots {
		r.add(sliceAllocation(s.base))
		r.add(sliceAllocation(s.cold))
		r.add(sliceAllocation(s.hot))
		r.add(sliceAllocation(s.geometry.Nodes))
		if len(s.plan.specialPath) > 0 {
			r.add(memoryAllocation{uintptr(unsafe.Pointer(unsafe.StringData(s.plan.specialPath))), uint64(len(s.plan.specialPath))})
		}
		for _, b := range s.base {
			r.add(sliceAllocation(b))
		}
		for _, b := range s.cold {
			r.add(sliceAllocation(b))
		}
		for _, b := range s.hot {
			r.add(sliceAllocation(b))
		}
		for _, n := range s.geometry.Nodes {
			r.add(sliceAllocation(n.Position))
			r.add(sliceAllocation(n.Normal))
			r.add(sliceAllocation(n.ShadeUV))
			r.add(sliceAllocation(n.Primitives))
			r.add(sliceAllocation(n.Materials))
			for _, p := range n.Primitives {
				r.add(sliceAllocation(p.Indices))
			}
			for _, m := range n.Materials {
				r.add(sliceAllocation(m.UV))
				r.add(sliceAllocation(m.Primitives))
				for _, p := range m.Primitives {
					r.add(sliceAllocation(p.Indices))
				}
			}
			if n.NormalLines != nil {
				r.add(allocationOf(n.NormalLines))
				r.add(sliceAllocation(n.NormalLines.Position))
				r.add(sliceAllocation(n.NormalLines.Indices))
			}
		}
	}
	r.exported = geometryCost(c).ExportBytes
	r.references = chunkReferences(c)
	r.finish()
	return r
}
func publicationMemory(p *GroundCellPublication) *memoryReceipt {
	if p == nil {
		return nil
	}
	r := &memoryReceipt{}
	r.add(allocationOf(p))
	r.add(sliceAllocation(p.Layers))
	r.finish()
	return r
}
func chunkListMemory(v []ChunkID) *memoryReceipt {
	r := &memoryReceipt{}
	r.add(sliceAllocation(v))
	r.finish()
	return r
}
func pointListMemory(v []PointID) *memoryReceipt {
	r := &memoryReceipt{}
	r.add(sliceAllocation(v))
	r.finish()
	return r
}

func addMemoryPage[T any](m *stateMemory, old *stateMemory, n *pageNode[T], body func(T) *memoryReceipt) {
	i := len(m.pages)
	var prev *memoryPage
	if old != nil && i < len(old.pages) {
		prev = old.pages[i]
	}
	p := pageMemory(n, prev, body)
	m.pages = append(m.pages, p)
	if p != nil {
		m.receipt.child(p.receipt)
	}
}
func (s *State) freezeMemory() {
	_ = s.freezeMemoryWithWorkspace(nil)
}

// M先付现页窗口及票据小头；新几何正文仍由原stage upper负责。
func freezeMemoryUpper(s *State) uint64 {
	head := uint64(unsafe.Sizeof(stateMemory{})) + uint64(unsafe.Sizeof(memoryReceipt{}))
	if m := s.memory; m != nil {
		head += 2 * uint64(cap(m.pages)) * uint64(unsafe.Sizeof((*memoryPage)(nil)))
		if r := m.receipt; r != nil {
			head += 2 * uint64(cap(r.allocations)+2) * uint64(unsafe.Sizeof(memoryAllocation{}))
			head += 2 * uint64(cap(r.children)+len(m.pages)+2) * uint64(unsafe.Sizeof((*memoryReceipt)(nil)))
		}
	}
	pages := (uint64(s.layout.info.ChunkWidth)*uint64(s.layout.info.ChunkHeight) + 255) / 256
	return max(uint64(8192), head) + (pages*8+8)*512
}

func (s *State) rebuildMemory() {
	if s.schedule != nil && s.schedule.writer != nil {
		// 私有schedule页键延到读前补算；票据以页键作版本。
		s.schedule.writer.flush()
	}
	old := s.memory
	m := &stateMemory{receipt: &memoryReceipt{}}
	r := m.receipt
	addMemoryPage(m, old, s.points, nil)
	addMemoryPage(m, old, s.reasons, nil)
	addMemoryPage(m, old, s.chunks, chunkMemory)
	addMemoryPage(m, old, s.runtimePages, nil)
	addMemoryPage(m, old, s.runtimeLookup, nil)
	addMemoryPage(m, old, s.authorPages, nil)
	addMemoryPage(m, old, s.topologySelection, nil)
	addMemoryPage(m, old, s.groundPublications, publicationMemory)
	addMemoryPage(m, old, s.executedWPM, nil)
	for _, p := range s.fallbackPages {
		addMemoryPage(m, old, p, nil)
	}
	if s.schedule != nil {
		addMemoryPage(m, old, s.schedule.chunks, nil)
		addMemoryPage(m, old, s.schedule.pendingPages, nil)
		r.add(allocationOf(s.schedule))
		r.add(sliceAllocation(s.schedule.resident))
		r.add(sliceAllocation(s.schedule.heightSources))
	} else {
		addMemoryPage[ChunkSchedule](m, old, nil, nil)
		addMemoryPage[Key](m, old, nil, nil)
	}
	if s.deps != nil {
		d := s.deps
		r.add(allocationOf(d))
		addMemoryPage(m, old, d.rawPages, chunkListMemory)
		addMemoryPage(m, old, d.normalPages, chunkListMemory)
		addMemoryPage(m, old, d.readPages, pointListMemory)
		if !d.paged {
			r.add(memoryAllocation{uintptr(unsafe.Pointer(d)) + 1, d.bytes})
		}
	}
	if s.layerState != nil {
		m.layerIdentity = s.layerState.OwnershipIdentity()
		r.add(allocationOf(s.layerState))
		if old != nil && m.layerIdentity[2] == old.layerIdentity[2] && m.layerIdentity[3] == old.layerIdentity[3] {
			m.layerIndex = old.layerIndex
		} else {
			m.layerIndex = layerMemory(s.layerState, special.LayerOwnedIndex)
		}
		if old != nil && m.layerIdentity[1] == old.layerIdentity[1] {
			m.layerPages = old.layerPages
		} else {
			m.layerPages = layerMemory(s.layerState, special.LayerOwnedPages)
		}
		r.child(m.layerIndex)
		r.child(m.layerPages)
	}
	if s.special != nil && s.special.ResourceUniverse() != nil {
		_ = s.special.VisitOwnedAllocations(func(p special.LayerAllocation) error { r.add(memoryAllocation{p.Identity, p.Bytes}); return nil })
	}
	r.add(sliceAllocation(s.runtime))
	r.add(allocationOf(m))
	r.add(sliceAllocation(m.pages))
	r.finish()
	s.memory = m
}

func (s *State) freezeMemoryWithWorkspace(check func(uint64) error) error {
	if check != nil {
		if e := check(0); e != nil {
			return e
		}
	}
	old := s.memory
	s.rebuildMemory()
	m := s.memory
	if check == nil {
		m.owned = memoryUnion([]*State{s}, nil)
		return nil
	}
	states := []*State{s}
	receipts, entries := memoryUnionReceipts(states, nil)
	workspace := memoryUnionQuote(entries, uint64(len(receipts.slots)))
	if e := check(workspace); e != nil {
		s.memory = old
		return e
	}
	owned := memoryUnionWithReceipts(states, nil, receipts, entries, workspace)
	if owned == math.MaxUint64 {
		s.memory = old
		return fault(CapacityExceeded, "state-freeze", "单根票据并集计量失败")
	}
	m.owned = owned
	return nil
}

// 仅用于checkPeak后、writer冻结前的Stage小头复制；页和正文仍是同一冻结根。
func (s *State) freezeScheduleStageMemory(before *State) {
	old := before.memory
	m := *old
	r := *old.receipt
	r.allocations = make([]memoryAllocation, len(old.receipt.allocations), cap(old.receipt.allocations))
	copy(r.allocations, old.receipt.allocations)
	oldResident := sliceAllocation(before.schedule.resident)
	newResident := sliceAllocation(s.schedule.resident)
	for i, a := range r.allocations {
		switch a {
		case allocationOf(before.schedule):
			r.allocations[i] = allocationOf(s.schedule)
		case oldResident:
			r.allocations[i] = newResident
		case allocationOf(old):
			r.allocations[i] = allocationOf(&m)
		case allocationOf(old.receipt):
			r.allocations[i] = allocationOf(&r)
		case sliceAllocation(old.receipt.allocations):
			r.allocations[i] = sliceAllocation(r.allocations)
		}
	}
	m.receipt = &r
	m.owned = old.owned - oldResident.bytes + newResident.bytes
	s.memory = &m
	s.sealKeys()
}

func layerMemory(s *special.LayerState, mask uint8) *memoryReceipt {
	r := &memoryReceipt{}
	_ = s.VisitOwnedAllocations(mask, func(p special.LayerAllocation) error { r.add(memoryAllocation{p.Identity, p.Bytes}); return nil })
	r.finish()
	return r
}

// 并集只遍历冻结的分配票据/目录，不重新导出模型或扫描作者7B。
func memoryUnion(states []*State, exclude []*State) uint64 {
	return memoryUnionWithWorkspace(states, exclude, OwnedUnionWorkspaceBytes)
}

func memoryUnionWithWorkspace(states []*State, exclude []*State, grant uint64) uint64 {
	receipts, entries := memoryUnionReceipts(states, exclude)
	return memoryUnionWithReceipts(states, exclude, receipts, entries, grant)
}

// 同次冻结根的census先报价，获付后直接用于字节遍历；不跨正文写入保存。
func memoryUnionWithReceipts(states, exclude []*State, receipts *receiptSet, entries, grant uint64) uint64 {
	slots := uint64(len(receipts.slots))
	if memoryUnionQuote(entries, slots) > grant {
		return ^uint64(0)
	}
	// 字节遍历沿用计数阶段的票据去重集：已访问记在按槽号的位图里；分配身份进定长开放寻址集，不再建两个动态map。
	// 身份数上界：每张不同票据的allocations与每个非空State各计入entries；无票据的State另至多一个身份。
	visited := make([]uint64, (len(receipts.slots)+63)/64)
	seen := newAllocationSet(entries + uint64(len(states)))
	var total uint64
	var walk func(*memoryReceipt, bool)
	walk = func(r *memoryReceipt, count bool) {
		if r == nil {
			return
		}
		i := receipts.find(r)
		if visited[i/64]&(1<<(i%64)) != 0 {
			return
		}
		visited[i/64] |= 1 << (i % 64)
		for _, a := range r.allocations {
			if _, added := seen.insert(a); added && count {
				total += a.bytes
			}
		}
		for _, c := range r.children {
			walk(c, count)
		}
	}
	for _, s := range exclude {
		if s != nil && s.memory != nil {
			seen.insert(allocationOf(s))
			walk(s.memory.receipt, false)
		}
	}
	for _, s := range states {
		if s == nil {
			continue
		}
		a := allocationOf(s)
		if _, added := seen.insert(a); added {
			total += a.bytes
		}
		if s.memory != nil {
			walk(s.memory.receipt, true)
		} else {
			total += s.cost.OwnedBytes - uint64(unsafe.Sizeof(*s))
		}
	}
	runtime.KeepAlive(states)
	runtime.KeepAlive(exclude)
	return total
}

// 同次维护先排除旧根，再同时量当前单根和实际held并集。
func scheduleMemoryUnionWithReceipts(states []*State, before *State, receipts *receiptSet, entries, grant uint64) (uint64, uint64) {
	if scheduleMemoryUnionQuote(entries, uint64(len(receipts.slots)), len(states)) > grant {
		return ^uint64(0), ^uint64(0)
	}
	visited := make([]uint64, (len(receipts.slots)+63)/64)
	ownedReceipts := make([]uint64, (len(receipts.slots)+63)/64)
	seen := newAllocationSet(entries + uint64(len(states)))
	ownedAllocations := make([]uint64, (len(seen.slots)+63)/64)
	var owned, live uint64
	var walk func(*memoryReceipt, bool)
	walk = func(r *memoryReceipt, count bool) {
		if r == nil {
			return
		}
		i := receipts.find(r)
		if visited[i/64]&(1<<(i%64)) != 0 {
			return
		}
		visited[i/64] |= 1 << (i % 64)
		for _, a := range r.allocations {
			if _, added := seen.insert(a); added && count {
				live += a.bytes
			}
		}
		for _, child := range r.children {
			walk(child, count)
		}
	}
	seen.insert(allocationOf(before))
	walk(before.memory.receipt, false)
	addOwned := func(a memoryAllocation) {
		i, added := seen.insert(a)
		if ownedAllocations[i/64]&(1<<(i%64)) == 0 {
			ownedAllocations[i/64] |= 1 << (i % 64)
			owned += a.bytes
		}
		if added {
			live += a.bytes
		}
	}
	var walkOwned func(*memoryReceipt)
	walkOwned = func(r *memoryReceipt) {
		if r == nil {
			return
		}
		i := receipts.find(r)
		if ownedReceipts[i/64]&(1<<(i%64)) != 0 {
			return
		}
		ownedReceipts[i/64] |= 1 << (i % 64)
		visited[i/64] |= 1 << (i % 64)
		for _, a := range r.allocations {
			addOwned(a)
		}
		for _, child := range r.children {
			walkOwned(child)
		}
	}
	addOwned(allocationOf(states[0]))
	walkOwned(states[0].memory.receipt)
	for _, s := range states[1:] {
		if _, added := seen.insert(allocationOf(s)); added {
			live += uint64(unsafe.Sizeof(*s))
		}
		walk(s.memory.receipt, true)
	}
	runtime.KeepAlive(states)
	runtime.KeepAlive(before)
	return owned, live
}

// 仅在一次M内保留活跃票据；三个引用域分别是旧根、当前根和真实held根。
// 共享子树仅在各域的0↔1边界遍历，分配仍按地址与长度精确去重。
const (
	scheduleMemoryBefore = iota
	scheduleMemoryCurrent
	scheduleMemoryHeld
)

type scheduleMemoryRoot struct {
	state  *State
	memory *stateMemory
}

func scheduleMemoryRootOf(s *State) scheduleMemoryRoot {
	if s == nil {
		return scheduleMemoryRoot{}
	}
	return scheduleMemoryRoot{s, s.memory}
}

type scheduleReceiptSlot struct {
	receipt *memoryReceipt
	refs    [3]uint64
}

type scheduleAllocationSlot struct {
	allocation memoryAllocation
	refs       [3]uint64
}

type scheduleMemoryTally struct {
	receipts                      []scheduleReceiptSlot
	allocations                   []scheduleAllocationSlot
	receiptShift, allocationShift uint
	receiptCount, allocationCount int
	entries, roots, owned, live   uint64
	before, current               scheduleMemoryRoot
}

func (t *scheduleMemoryTally) workspace() uint64 {
	return uint64(unsafe.Sizeof(*t)) + uint64(len(t.receipts))*uint64(unsafe.Sizeof(scheduleReceiptSlot{})) + uint64(len(t.allocations))*uint64(unsafe.Sizeof(scheduleAllocationSlot{}))
}

// 最终返回集合是当前活根集合的子集；只报旧独立union的目录上界，不重走正文。
func (t *scheduleMemoryTally) finalWorkspace() uint64 {
	slots := uint64(receiptSetMinSlots)
	for 8*uint64(t.receiptCount) > 7*slots {
		slots *= 2
	}
	return memoryUnionQuote(t.entries+t.roots, slots)
}

// 沿已有槽表量返回根；流式消费的临时Held只属峰值，不进入返回差集。
// rootEntries包含返回根与Before的实际引用数，保持旧census对重复State的计数。
func (t *scheduleMemoryTally) returnedMemory(includeHeld bool, rootEntries uint64) (retained, workspace uint64) {
	entries := rootEntries
	var receiptCount uint64
	for _, slot := range t.receipts {
		if slot.receipt == nil || slot.refs[scheduleMemoryBefore] == 0 && slot.refs[scheduleMemoryCurrent] == 0 && (!includeHeld || slot.refs[scheduleMemoryHeld] == 0) {
			continue
		}
		receiptCount++
		entries += uint64(len(slot.receipt.allocations)) + 1
	}
	slots := uint64(receiptSetMinSlots)
	for 8*receiptCount > 7*slots {
		slots *= 2
	}
	for _, slot := range t.allocations {
		if slot.refs[scheduleMemoryBefore] == 0 && (slot.refs[scheduleMemoryCurrent] != 0 || includeHeld && slot.refs[scheduleMemoryHeld] != 0) {
			retained += slot.allocation.bytes
		}
	}
	return retained, memoryUnionQuote(entries, slots)
}

func (t *scheduleMemoryTally) receiptIndex(r *memoryReceipt) int {
	mask := len(t.receipts) - 1
	i := int(uint64(uintptr(unsafe.Pointer(r))) * 11400714819323198485 >> t.receiptShift)
	for t.receipts[i].receipt != nil && t.receipts[i].receipt != r {
		i = (i + 1) & mask
	}
	return i
}

func (t *scheduleMemoryTally) allocationIndex(a memoryAllocation) int {
	mask := len(t.allocations) - 1
	i := int((uint64(a.address)*11400714819323198485 ^ a.bytes*14029467366897019727) >> t.allocationShift)
	for t.allocations[i].allocation != (memoryAllocation{}) && t.allocations[i].allocation != a {
		i = (i + 1) & mask
	}
	return i
}

func (t *scheduleMemoryTally) growReceipts(check func(uint64) error) error {
	n, shift := 16, uint(60)
	if len(t.receipts) != 0 {
		n, shift = 2*len(t.receipts), t.receiptShift-1
	}
	peak, e := checkedAdd(t.workspace(), uint64(n)*uint64(unsafe.Sizeof(scheduleReceiptSlot{})))
	if e != nil {
		return e
	}
	if e = check(peak); e != nil {
		return e
	}
	old := t.receipts
	t.receipts, t.receiptShift = make([]scheduleReceiptSlot, n), shift
	for _, s := range old {
		if s.receipt != nil {
			t.receipts[t.receiptIndex(s.receipt)] = s
		}
	}
	return nil
}

func (t *scheduleMemoryTally) growAllocations(check func(uint64) error) error {
	n, shift := 16, uint(60)
	if len(t.allocations) != 0 {
		n, shift = 2*len(t.allocations), t.allocationShift-1
	}
	peak, e := checkedAdd(t.workspace(), uint64(n)*uint64(unsafe.Sizeof(scheduleAllocationSlot{})))
	if e != nil {
		return e
	}
	if e = check(peak); e != nil {
		return e
	}
	old := t.allocations
	t.allocations, t.allocationShift = make([]scheduleAllocationSlot, n), shift
	for _, s := range old {
		if s.allocation != (memoryAllocation{}) {
			t.allocations[t.allocationIndex(s.allocation)] = s
		}
	}
	return nil
}

// 删除后回移探测簇，清空最后的指针槽；不留钉住旧版本的墓碑。
func (t *scheduleMemoryTally) deleteReceipt(i int) {
	mask := len(t.receipts) - 1
	for j := (i + 1) & mask; t.receipts[j].receipt != nil; j = (j + 1) & mask {
		home := int(uint64(uintptr(unsafe.Pointer(t.receipts[j].receipt))) * 11400714819323198485 >> t.receiptShift)
		if (j-home)&mask >= (j-i)&mask {
			t.receipts[i] = t.receipts[j]
			i = j
		}
	}
	t.receipts[i] = scheduleReceiptSlot{}
	t.receiptCount--
}

func (t *scheduleMemoryTally) deleteAllocation(i int) {
	mask := len(t.allocations) - 1
	for j := (i + 1) & mask; t.allocations[j].allocation != (memoryAllocation{}); j = (j + 1) & mask {
		a := t.allocations[j].allocation
		home := int((uint64(a.address)*11400714819323198485 ^ a.bytes*14029467366897019727) >> t.allocationShift)
		if (j-home)&mask >= (j-i)&mask {
			t.allocations[i] = t.allocations[j]
			i = j
		}
	}
	t.allocations[i] = scheduleAllocationSlot{}
	t.allocationCount--
}

func (t *scheduleMemoryTally) retainAllocation(a memoryAllocation, domain int, check func(uint64) error) error {
	if len(t.allocations) == 0 {
		if e := t.growAllocations(check); e != nil {
			return e
		}
	}
	i := t.allocationIndex(a)
	if t.allocations[i].allocation == (memoryAllocation{}) {
		if 8*(t.allocationCount+1) > 7*len(t.allocations) {
			if e := t.growAllocations(check); e != nil {
				return e
			}
			i = t.allocationIndex(a)
		}
		t.allocations[i].allocation = a
		t.allocationCount++
	}
	s := &t.allocations[i]
	wasOwned := s.refs[scheduleMemoryCurrent] != 0
	wasLive := s.refs[scheduleMemoryBefore] == 0 && (wasOwned || s.refs[scheduleMemoryHeld] != 0)
	s.refs[domain]++
	if !wasOwned && s.refs[scheduleMemoryCurrent] != 0 {
		t.owned += a.bytes
	}
	isLive := s.refs[scheduleMemoryBefore] == 0 && (s.refs[scheduleMemoryCurrent] != 0 || s.refs[scheduleMemoryHeld] != 0)
	if !wasLive && isLive {
		t.live += a.bytes
	} else if wasLive && !isLive {
		t.live -= a.bytes
	}
	return nil
}

func (t *scheduleMemoryTally) releaseAllocation(a memoryAllocation, domain int) {
	i := t.allocationIndex(a)
	s := &t.allocations[i]
	wasOwned := s.refs[scheduleMemoryCurrent] != 0
	wasLive := s.refs[scheduleMemoryBefore] == 0 && (wasOwned || s.refs[scheduleMemoryHeld] != 0)
	s.refs[domain]--
	if wasOwned && s.refs[scheduleMemoryCurrent] == 0 {
		t.owned -= a.bytes
	}
	isLive := s.refs[scheduleMemoryBefore] == 0 && (s.refs[scheduleMemoryCurrent] != 0 || s.refs[scheduleMemoryHeld] != 0)
	if wasLive && !isLive {
		t.live -= a.bytes
	} else if !wasLive && isLive {
		t.live += a.bytes
	}
	if s.refs == ([3]uint64{}) {
		t.deleteAllocation(i)
	}
}

func (t *scheduleMemoryTally) retainReceipt(r *memoryReceipt, domain int, check func(uint64) error) error {
	if r == nil {
		return nil
	}
	if len(t.receipts) == 0 {
		if e := t.growReceipts(check); e != nil {
			return e
		}
	}
	i := t.receiptIndex(r)
	if t.receipts[i].receipt == nil {
		if 8*(t.receiptCount+1) > 7*len(t.receipts) {
			if e := t.growReceipts(check); e != nil {
				return e
			}
			i = t.receiptIndex(r)
		}
		t.receipts[i].receipt = r
		t.receiptCount++
		t.entries += uint64(len(r.allocations)) + 1
	}
	old := t.receipts[i].refs[domain]
	t.receipts[i].refs[domain]++
	if old != 0 {
		return nil
	}
	for _, a := range r.allocations {
		if e := t.retainAllocation(a, domain, check); e != nil {
			return e
		}
	}
	for _, c := range r.children {
		if e := t.retainReceipt(c, domain, check); e != nil {
			return e
		}
	}
	return nil
}

func (t *scheduleMemoryTally) releaseReceipt(r *memoryReceipt, domain int) {
	if r == nil {
		return
	}
	i := t.receiptIndex(r)
	t.receipts[i].refs[domain]--
	if t.receipts[i].refs[domain] != 0 {
		return
	}
	if t.receipts[i].refs == ([3]uint64{}) {
		t.entries -= uint64(len(r.allocations)) + 1
		t.deleteReceipt(i)
	}
	for _, a := range r.allocations {
		t.releaseAllocation(a, domain)
	}
	for _, c := range r.children {
		t.releaseReceipt(c, domain)
	}
}

func (t *scheduleMemoryTally) retainRoot(r scheduleMemoryRoot, domain int, check func(uint64) error) error {
	if r.state == nil {
		return nil
	}
	if e := t.retainAllocation(allocationOf(r.state), domain, check); e != nil {
		return e
	}
	if e := t.retainReceipt(r.memory.receipt, domain, check); e != nil {
		return e
	}
	t.roots++
	runtime.KeepAlive(r)
	return nil
}

func (t *scheduleMemoryTally) releaseRoot(r scheduleMemoryRoot, domain int) {
	if r.state == nil {
		return
	}
	t.releaseAllocation(allocationOf(r.state), domain)
	t.releaseReceipt(r.memory.receipt, domain)
	t.roots--
	runtime.KeepAlive(r)
}

func (t *scheduleMemoryTally) setCurrent(s *State, check func(uint64) error) error {
	r := scheduleMemoryRootOf(s)
	if r == t.current {
		return nil
	}
	// 先接新根再退旧根，共享分支始终非零，不反复遍历整张图。
	if e := t.retainRoot(r, scheduleMemoryCurrent, check); e != nil {
		return e
	}
	t.releaseRoot(t.current, scheduleMemoryCurrent)
	t.current = r
	return nil
}

// 首次计量只完整遍历旧根一次：Before收齐后把同一引用数顺序复制给Current与Held，
// 相当于两域各持一个旧根（Held的这份到M结束不释放，不计roots）。旧根分配都在Before域，
// 故live与retained不变；之后切当前根和借/钉Stage只在与旧根不同的票据上越过0↔1边界。
// 仅在三域均空时调用。
func (t *scheduleMemoryTally) seedRoot(r scheduleMemoryRoot, check func(uint64) error) error {
	if e := t.retainRoot(r, scheduleMemoryBefore, check); e != nil {
		return e
	}
	for i := range t.receipts {
		s := &t.receipts[i]
		s.refs[scheduleMemoryCurrent], s.refs[scheduleMemoryHeld] = s.refs[scheduleMemoryBefore], s.refs[scheduleMemoryBefore]
	}
	for i := range t.allocations {
		s := &t.allocations[i]
		if s.refs[scheduleMemoryBefore] != 0 {
			s.refs[scheduleMemoryCurrent], s.refs[scheduleMemoryHeld] = s.refs[scheduleMemoryBefore], s.refs[scheduleMemoryBefore]
			t.owned += s.allocation.bytes
		}
	}
	t.roots++
	t.before, t.current = r, r
	return nil
}

const OwnedUnionWorkspaceBytes uint64 = 8 << 20

// 票据去重集：线性探测，装载超过7/8即翻倍，容量只由实际不同票据数决定，没有表满出口。
// 初始32768槽与原固定表同大；不超过28672张票据的并集分配与报价不变（DotA全图构造约2.6万张）。
const receiptSetMinSlots = 32768

type receiptSet struct {
	slots []*memoryReceipt
	shift uint
	count int
}

func newReceiptSet() *receiptSet {
	return &receiptSet{slots: make([]*memoryReceipt, receiptSetMinSlots), shift: 64 - 15}
}

// 取乘积高位作槽号，地址各位都参与；乘积低位只由地址低位决定。
func (t *receiptSet) find(r *memoryReceipt) int {
	mask := len(t.slots) - 1
	i := int(uint64(uintptr(unsafe.Pointer(r))) * 11400714819323198485 >> t.shift)
	for t.slots[i] != nil && t.slots[i] != r {
		i = (i + 1) & mask
	}
	return i
}

// 已在集内返回false；新票据才计入，必要时先翻倍再落槽。
func (t *receiptSet) insert(r *memoryReceipt) bool {
	i := t.find(r)
	if t.slots[i] == r {
		return false
	}
	if 8*(t.count+1) > 7*len(t.slots) {
		old := t.slots
		t.slots = make([]*memoryReceipt, 2*len(old))
		t.shift--
		for _, v := range old {
			if v != nil {
				t.slots[t.find(v)] = v
			}
		}
		i = t.find(r)
	}
	t.slots[i] = r
	t.count++
	return true
}

// 分配身份集：开放寻址线性探测，按调用方给的身份数上界一次定长（装载不超过7/8），不扩容。
// 零值即空槽：票据只收地址与长度均非0的身份（add），State身份亦非0。
type allocationSet struct {
	slots []memoryAllocation
	shift uint
}

func allocationSetShape(bound uint64) (uint64, uint) {
	n, shift := uint64(16), uint(60)
	for 7*n < 8*bound {
		n *= 2
		shift--
	}
	return n, shift
}

func newAllocationSet(bound uint64) *allocationSet {
	n, shift := allocationSetShape(bound)
	return &allocationSet{slots: make([]memoryAllocation, n), shift: shift}
}

// 返回固定槽号；新身份才落槽并返回true。
func (t *allocationSet) insert(a memoryAllocation) (int, bool) {
	mask := len(t.slots) - 1
	i := int((uint64(a.address)*11400714819323198485 ^ a.bytes*14029467366897019727) >> t.shift)
	for {
		switch t.slots[i] {
		case a:
			return i, false
		case memoryAllocation{}:
			t.slots[i] = a
			return i, true
		}
		i = (i + 1) & mask
	}
}

func memoryUnionEntries(states, exclude []*State) uint64 {
	entries, _ := memoryUnionCount(states, exclude)
	return entries
}

// 返回entry数与去重集终槽数。
func memoryUnionCount(states, exclude []*State) (uint64, uint64) {
	seen, count := memoryUnionReceipts(states, exclude)
	return count, uint64(len(seen.slots))
}

// 去重集先于字节遍历；不因同一页被多个CP借用而重复估目录。返回票据去重集与entry数。
func memoryUnionReceipts(states, exclude []*State) (*receiptSet, uint64) {
	seen := newReceiptSet()
	var count uint64
	var walk func(*memoryReceipt)
	walk = func(r *memoryReceipt) {
		if r == nil || !seen.insert(r) {
			return
		}
		count += uint64(len(r.allocations)) + 1
		for _, c := range r.children {
			walk(c)
		}
	}
	for _, list := range [][]*State{states, exclude} {
		for _, s := range list {
			if s != nil && s.memory != nil {
				count++
				walk(s.memory.receipt)
			}
		}
	}
	return seen, count
}

// 1<<19含初始32768槽去重集；翻倍后各代旧表与终表同时计，超出初始的槽每槽16B。
// 字节遍历的已访问位图与分配身份集每entry仍按64B报价（实际约18–37B），报价不变。
func memoryUnionQuote(entries, slots uint64) uint64 {
	return 1<<19 + 16*(slots-receiptSetMinSlots) + 64*entries
}

func scheduleMemoryUnionQuote(entries, receiptSlots uint64, states int) uint64 {
	allocationSlots, _ := allocationSetShape(entries + uint64(states))
	return memoryUnionQuote(entries, receiptSlots) + 8*((receiptSlots+63)/64) + 8*((allocationSlots+63)/64)
}
func memoryUnionWorkspace(states, exclude []*State) uint64 {
	return memoryUnionQuote(memoryUnionCount(states, exclude))
}
func OwnedUnionBytes(states []*State) (uint64, error) {
	return OwnedUnionBytesWithWorkspace(states, OwnedUnionWorkspaceBytes)
}

// 仅沿冻结票据报价；只建票据去重集，不建字节遍历的位图与分配身份集。
func OwnedUnionWorkspace(states []*State) (uint64, error) {
	if e := ownedUnionInputs(states); e != nil {
		return 0, e
	}
	return memoryUnionWorkspace(states, nil), nil
}

// 调用方先付实际quote与全部持有量；本入口只量测，不另授信用。
func OwnedUnionBytesWithWorkspace(states []*State, workspaceLimit uint64) (uint64, error) {
	if e := ownedUnionInputs(states); e != nil {
		return 0, e
	}
	n := memoryUnionWithWorkspace(states, nil, workspaceLimit)
	if n == math.MaxUint64 {
		return 0, fault(CapacityExceeded, "owned-union", "并集有限目录工作区超过预留")
	}
	return n, nil
}

func ownedUnionInputs(states []*State) error {
	if len(states) > 32 {
		return fault(CapacityExceeded, "owned-union", "held根超有界集合")
	}
	for _, s := range states {
		if s == nil || s.memory == nil {
			return fault(IdentityMismatch, "owned-union", "缺冻结的分配票据")
		}
	}
	return nil
}
func NewOwnedBytes(before, after *State) uint64 {
	if after == nil {
		return 0
	}
	return memoryUnion([]*State{after}, []*State{before})
}

// 只报价冻结票据并集的临时目录；去重集随票据数增长，报价随终槽数计入。
func NewOwnedWorkspaceBytes(before, after *State) uint64 {
	if after == nil {
		return 0
	}
	return memoryUnionWorkspace([]*State{after}, []*State{before})
}

// 调用方须先将实际quote和全部同时持有量纳入预算，本入口不授予额度。
func NewOwnedBytesWithWorkspace(before, after *State, workspaceLimit uint64) uint64 {
	if after == nil {
		return 0
	}
	return memoryUnionWithWorkspace([]*State{after}, []*State{before}, workspaceLimit)
}

// 同一组冻结根的票据census：报价与随后的字节遍历共用一次去重集，不再各做一遍。
// 只在同一量测栈内使用；根在报价与遍历之间不改变（冻结票据只读），结果与分开调用逐字节相同。
type OwnedCensus struct {
	states, exclude []*State
	receipts        *receiptSet
	entries         uint64
}

func newOwnedCensus(states, exclude []*State) *OwnedCensus {
	receipts, entries := memoryUnionReceipts(states, exclude)
	return &OwnedCensus{states: states, exclude: exclude, receipts: receipts, entries: entries}
}

// 与OwnedUnionWorkspace同校验、同报价。
func NewOwnedUnionCensus(states []*State) (*OwnedCensus, error) {
	if e := ownedUnionInputs(states); e != nil {
		return nil, e
	}
	return newOwnedCensus(states, nil), nil
}

// after为nil时返回nil，对应NewOwnedWorkspaceBytes与NewOwnedBytes*的0。
func NewOwnedDeltaCensus(before, after *State) *OwnedCensus {
	if after == nil {
		return nil
	}
	return newOwnedCensus([]*State{after}, []*State{before})
}

// 与OwnedUnionWorkspace/NewOwnedWorkspaceBytes同值。
func (c *OwnedCensus) Workspace() uint64 {
	if c == nil {
		return 0
	}
	return memoryUnionQuote(c.entries, uint64(len(c.receipts.slots)))
}

// 与NewOwnedBytes（grant=OwnedUnionWorkspaceBytes）/NewOwnedBytesWithWorkspace同值，超grant同样返回^0。
func (c *OwnedCensus) DeltaBytes(grant uint64) uint64 {
	if c == nil {
		return 0
	}
	return memoryUnionWithReceipts(c.states, c.exclude, c.receipts, c.entries, grant)
}

// 与OwnedUnionBytes（grant=OwnedUnionWorkspaceBytes）/OwnedUnionBytesWithWorkspace同值同错。
func (c *OwnedCensus) UnionBytes(grant uint64) (uint64, error) {
	n := memoryUnionWithReceipts(c.states, nil, c.receipts, c.entries, grant)
	if n == math.MaxUint64 {
		return 0, fault(CapacityExceeded, "owned-union", "并集有限目录工作区超过预留")
	}
	return n, nil
}

// 冻结时已缓存每块导出长度，报价不遍历GEOS节点、更不复制正文。
func (s *State) SelectedExportBytes(ids []ChunkID) uint64 {
	if s == nil {
		return 0
	}
	var total uint64
	for _, id := range ids {
		c := pageGet(s.chunks, uint32(id))
		if c == nil {
			total += uint64(unsafe.Sizeof(ChunkGeometry{}))
			continue
		}
		if s.memory != nil && len(s.memory.pages) > 2 {
			m := s.memory.pages[2]
			for shift := uint(24); shift >= 8 && m != nil; shift -= 8 {
				m = m.branches[byte(uint32(id)>>shift)]
				if shift == 8 {
					break
				}
			}
			if m != nil {
				if r := m.bodies[uintptr(unsafe.Pointer(c))]; r != nil {
					total += r.exported
					continue
				}
			}
		}
		total += geometryCost(c).ExportBytes
	}
	return total
}

func (s *State) ChunkExportBytes(id ChunkID) (uint64, error) {
	if s == nil || s.layout == nil || uint64(id) >= uint64(s.layout.info.ChunkWidth)*uint64(s.layout.info.ChunkHeight) {
		return 0, fault(InvalidInput, "chunk-export-cost", "块越界")
	}
	c := pageGet(s.chunks, uint32(id))
	if c != nil && c.geometry.Chunk != id {
		return 0, fault(IdentityMismatch, "chunk-export-cost", "块正文身份错位")
	}
	if s.Scheduled() && pageGet(s.schedule.chunks, uint32(id)).Flags&2 != 0 && c == nil {
		return 0, fault(IdentityMismatch, "chunk-export-cost", "已built块缺正文")
	}
	return s.SelectedExportBytes([]ChunkID{id}), nil
}
func chunkReferences(c *chunkState) uint64 {
	var n uint64
	if c != nil {
		for _, s := range c.slots {
			for _, v := range s.geometry.Nodes {
				n += uint64(len(v.Primitives))
				for _, m := range v.Materials {
					n += uint64(len(m.Primitives))
				}
				if v.NormalLines != nil {
					n++
				}
			}
		}
	}
	return n
}
func (s *State) ChunkRetireReferences(id ChunkID) (uint64, error) {
	if _, e := s.ChunkExportBytes(id); e != nil {
		return 0, e
	}
	c := pageGet(s.chunks, uint32(id))
	if c == nil {
		return 0, nil
	}
	if s.memory != nil && len(s.memory.pages) > 2 {
		m := s.memory.pages[2]
		for shift := uint(24); shift >= 8 && m != nil; shift -= 8 {
			m = m.branches[byte(uint32(id)>>shift)]
			if shift == 8 {
				break
			}
		}
		if m != nil {
			if r := m.bodies[uintptr(unsafe.Pointer(c))]; r != nil {
				return r.references, nil
			}
		}
	}
	return chunkReferences(c), nil
}

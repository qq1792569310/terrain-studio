package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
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
	return s.cost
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

// 封存只补齐私有页键，正文由State的实际引用保活。
func (s *State) sealWithUpper(_ uint64, _ func(uint64, uint64) error) error {
	return s.sealWithWorkspace(nil)
}

func (s *State) sealWithWorkspace(_ func(uint64) error) error {
	if s.schedule != nil && s.schedule.writer != nil {
		s.schedule.writer.flush()
	}
	s.sealKeys()
	return nil
}

// 封装正文与运行根身份；不复制正文。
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

// 这些旧报价入口只用于并行分支的短期编译兼容，不再建立内存账；调用方收口后删除。
const OwnedUnionWorkspaceBytes uint64 = 8 << 20

type OwnedCensus struct{}

func OwnedUnionBytes(states []*State) (uint64, error)     { return 0, ownedUnionInputs(states) }
func OwnedUnionWorkspace(states []*State) (uint64, error) { return 0, ownedUnionInputs(states) }
func OwnedUnionBytesWithWorkspace(states []*State, _ uint64) (uint64, error) {
	return 0, ownedUnionInputs(states)
}
func ownedUnionInputs(states []*State) error {
	for _, s := range states {
		if s == nil || s.layout == nil {
			return fault(IdentityMismatch, "owned-union", "缺状态根")
		}
	}
	return nil
}
func NewOwnedBytes(_, _ *State) uint64                        { return 0 }
func NewOwnedWorkspaceBytes(_, _ *State) uint64               { return 0 }
func NewOwnedBytesWithWorkspace(_, _ *State, _ uint64) uint64 { return 0 }
func NewOwnedUnionCensus(states []*State) (*OwnedCensus, error) {
	return &OwnedCensus{}, ownedUnionInputs(states)
}
func NewOwnedDeltaCensus(_, _ *State) *OwnedCensus     { return &OwnedCensus{} }
func (*OwnedCensus) Workspace() uint64                 { return 0 }
func (*OwnedCensus) DeltaBytes(uint64) uint64          { return 0 }
func (*OwnedCensus) UnionBytes(uint64) (uint64, error) { return 0, nil }
func (s *State) SelectedExportBytes([]ChunkID) uint64  { return 0 }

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
	return chunkReferences(c), nil
}

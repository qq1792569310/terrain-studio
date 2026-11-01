package special

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime"
	"sort"
	"unsafe"
)

const WouldDeleteSpecial ErrorCode = CapacityExceeded + 1

type LayerDeletionError struct {
	FailedRawOrdinal, DeletedRawOrdinal uint32
	cause                               *Error
}

func (e *LayerDeletionError) Error() string {
	return fmt.Sprintf("%s；实际首删原序%d", e.cause, e.DeletedRawOrdinal)
}
func (e *LayerDeletionError) Unwrap() error { return e.cause }

type LayerLimits struct{ MaxValidationPoints, MaxOwnedBytes uint64 }
type LayerInput struct {
	Definition    *Definition
	Width, Height uint32
	Point         func(uint32) ([7]byte, error)
	Limits        LayerLimits
}
type LayerInfo struct {
	Key, DefinitionKey              Key
	RuntimeCount, InconsistentCount uint32
	OwnedBytes, ValidationPoints    uint64
}
type LayerChange struct {
	Index         uint32
	Before, After [7]byte
}
type LayerUpdate struct {
	Changes []LayerChange
	Point   func(uint32) ([7]byte, error)
	Limits  LayerLimits
}
type LayerPatch struct {
	Next           *LayerState
	CheckedRuntime []uint32
	CopiedBytes    uint64
}
type layerValue struct {
	origin uint8
	bad    bool
}
type layerNode struct {
	children map[byte]*layerNode
	page     *[256]layerValue
	key      Key
	bad      uint32
	owned    uint64
}
type LayerState struct {
	info          LayerInfo
	definition    *Definition
	width, height uint32
	root          *layerNode
	reverse       map[uint32][]uint32
	first         map[[2]int32]uint32
	indexBytes    uint64
}

// 只读票据不泄漏可写指针，也不以相同内容键冒充共享分配。
type LayerAllocation struct {
	Identity uintptr
	Bytes    uint64
}

const (
	LayerOwnedHeader uint8 = 1
	LayerOwnedIndex  uint8 = 2
	LayerOwnedPages  uint8 = 4
)

func (s *LayerState) OwnershipIdentity() [4]uintptr {
	if s == nil {
		return [4]uintptr{}
	}
	// Go map值的只读header身份仅用于本进程票据比较，不解引用或持有正文。
	return [4]uintptr{uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(s.root)), *(*uintptr)(unsafe.Pointer(&s.reverse)), *(*uintptr)(unsafe.Pointer(&s.first))}
}
func (s *LayerState) VisitOwnedAllocations(mask uint8, yield func(LayerAllocation) error) error {
	if s == nil || yield == nil {
		return fail(InvalidInput, "layer-owned", 0, "缺层根或只读接收器")
	}
	put := func(id uintptr, n uint64) error {
		if id == 0 || n == 0 {
			return nil
		}
		return yield(LayerAllocation{id, n})
	}
	if mask&LayerOwnedHeader != 0 {
		if e := put(uintptr(unsafe.Pointer(s)), uint64(unsafe.Sizeof(*s))); e != nil {
			return e
		}
	}
	ids := s.OwnershipIdentity()
	if mask&LayerOwnedIndex != 0 {
		if e := put(ids[2], uint64(len(s.reverse))*48); e != nil {
			return e
		}
		if e := put(ids[3], uint64(len(s.first))*24); e != nil {
			return e
		}
		for _, v := range s.reverse {
			if cap(v) > 0 {
				if e := put(uintptr(unsafe.Pointer(unsafe.SliceData(v))), uint64(cap(v))*4); e != nil {
					return e
				}
			}
		}
	}
	var walk func(*layerNode) error
	walk = func(n *layerNode) error {
		if n == nil {
			return nil
		}
		if e := put(uintptr(unsafe.Pointer(n)), uint64(unsafe.Sizeof(*n))); e != nil {
			return e
		}
		if n.page != nil {
			if e := put(uintptr(unsafe.Pointer(n.page)), uint64(unsafe.Sizeof(*n.page))); e != nil {
				return e
			}
		}
		if e := put(*(*uintptr)(unsafe.Pointer(&n.children)), uint64(len(n.children))*16); e != nil {
			return e
		}
		for _, c := range n.children {
			if e := walk(c); e != nil {
				return e
			}
		}
		return nil
	}
	var e error
	if mask&LayerOwnedPages != 0 {
		e = walk(s.root)
	}
	runtime.KeepAlive(s)
	return e
}

func layerGet(n *layerNode, id uint32) layerValue {
	for shift := uint(24); shift >= 8; shift -= 8 {
		if n == nil {
			return layerValue{}
		}
		n = n.children[byte(id>>shift)]
		if shift == 8 {
			break
		}
	}
	if n == nil || n.page == nil {
		return layerValue{}
	}
	return n.page[byte(id)]
}
func layerSet(old *layerNode, id uint32, v layerValue, shift uint) (*layerNode, uint64) {
	n := &layerNode{}
	copied := uint64(unsafe.Sizeof(*n))
	h := sha256.New()
	if shift == 0 {
		n.page = new([256]layerValue)
		if old != nil && old.page != nil {
			*n.page = *old.page
		}
		n.page[byte(id)] = v
		copied += uint64(unsafe.Sizeof(*n.page))
		n.owned = copied
		for _, x := range n.page {
			b := byte(0)
			if x.bad {
				b = 1
				n.bad++
			}
			h.Write([]byte{x.origin, b})
		}
	} else {
		n.children = map[byte]*layerNode{}
		if old != nil {
			for k, c := range old.children {
				n.children[k] = c
			}
		}
		child, bytes := layerSet(n.children[byte(id>>shift)], id, v, shift-8)
		n.children[byte(id>>shift)] = child
		copied += bytes + uint64(len(n.children))*16
		n.owned = uint64(unsafe.Sizeof(*n)) + uint64(len(n.children))*16
		for i := 0; i < 256; i++ {
			if c := n.children[byte(i)]; c != nil {
				n.bad += c.bad
				n.owned += c.owned
				h.Write([]byte{byte(i)})
				h.Write(c.key[:])
			}
		}
	}
	copy(n.key[:], h.Sum(nil))
	return n, copied
}
func firstBad(n *layerNode, prefix uint32, shift uint) uint32 {
	if shift == 0 {
		for i, v := range n.page {
			if v.bad {
				return prefix | uint32(i)
			}
		}
		return prefix
	}
	for i := 0; i < 256; i++ {
		if c := n.children[byte(i)]; c != nil && c.bad != 0 {
			return firstBad(c, prefix|uint32(i)<<shift, shift-8)
		}
	}
	return prefix
}
func (s *LayerState) Info() LayerInfo {
	if s == nil {
		return LayerInfo{}
	}
	return s.info
}
func (s *LayerState) Runtime(index uint32) (RuntimeInfo, error) {
	if s == nil || s.definition == nil {
		return RuntimeInfo{}, fail(InvalidInput, "layer-runtime", index, "没有活动运行体")
	}
	r, e := s.definition.Runtime(index)
	if e != nil {
		return r, e
	}
	r.OriginLayer = layerGet(s.root, index).origin
	return r, nil
}
func (s *LayerState) seal() {
	h := sha256.New()
	h.Write([]byte("R10/SpecialLayer/1"))
	h.Write(s.info.DefinitionKey[:])
	h.Write(binary.LittleEndian.AppendUint32(nil, s.width))
	h.Write(binary.LittleEndian.AppendUint32(nil, s.height))
	if s.root != nil {
		h.Write(s.root.key[:])
		s.info.InconsistentCount = s.root.bad
	}
	copy(s.info.Key[:], h.Sum(nil))
	s.info.OwnedBytes = uint64(unsafe.Sizeof(*s)) + s.indexBytes
	if s.root != nil {
		s.info.OwnedBytes += s.root.owned
	}
}

// 上限与cliff.InstanceBudgetBytes同为2GiB（R86）；冷拓扑把该实例预算原样传入。
func layerLimits(l LayerLimits) error {
	if l.MaxOwnedBytes == 0 || l.MaxOwnedBytes > 2<<30 || l.MaxValidationPoints == 0 {
		return fail(InvalidInput, "layer-limits", 0, "必须提供正实例/访问预算")
	}
	return nil
}
func (s *LayerState) delta(r RuntimeInfo, x, y int64) (int32, error) {
	image := s.definition.images[s.definition.runtimeImage[r.Index]]
	ix, iy := max((x-int64(r.X))*4-1, 0), int64(r.Height)-1-max((y-int64(r.Y))*4-1, 0)
	if ix < 0 || iy < 0 || ix >= int64(r.Width) || iy >= int64(r.Height) {
		return 0, fail(MalformedResource, "layer-alpha", r.RawOrdinal, "原alpha访问越界")
	}
	a := image.rgba[(iy*int64(r.Width)+ix)*4+3]
	switch {
	case a <= 10:
		return 0, nil
	case a >= 120 && a <= 130:
		return 1, nil
	case a >= 250:
		return 2, nil
	default:
		return -1, nil
	}
}
func (s *LayerState) check(r RuntimeInfo, point func(uint32) ([7]byte, error)) (layerValue, error) {
	q, e := point(uint32(r.Y)*s.width + uint32(r.X))
	if e != nil {
		return layerValue{}, e
	}
	v := layerValue{origin: q[6] & 15}
	d, e := s.delta(r, int64(r.X), int64(r.Y))
	if e != nil {
		return v, e
	}
	base := int32(v.origin) - d
	for x := int64(r.Range.X0); x <= int64(r.Range.X1)+1; x++ {
		for y := int64(r.Range.Y0); y <= int64(r.Range.Y1)+1; y++ {
			if x < 0 || y < 0 || x >= int64(s.width) || y >= int64(s.height) {
				return v, fail(MalformedResource, "layer-range", r.RawOrdinal, "原层检访问越界")
			}
			p, e := point(uint32(y)*s.width + uint32(x))
			if e != nil {
				return v, e
			}
			d, e := s.delta(r, x, y)
			if e != nil {
				return v, e
			}
			if int32(p[6]&15) != base+d {
				v.bad = true
				return v, nil
			}
		}
	}
	return v, nil
}
func CompileLayerState(in LayerInput) (*LayerState, error) {
	if e := layerLimits(in.Limits); e != nil {
		return nil, e
	}
	if in.Width < 2 || in.Height < 2 || uint64(in.Width)*uint64(in.Height) > uint64(^uint32(0)) || in.Point == nil {
		return nil, fail(InvalidInput, "layer-input", 0, "形状或借用无效")
	}
	s := &LayerState{definition: in.Definition, width: in.Width, height: in.Height, reverse: map[uint32][]uint32{}, first: map[[2]int32]uint32{}}
	if in.Definition != nil {
		i := in.Definition.Info()
		if i.Identity.Width != in.Width || i.Identity.Height != in.Height {
			return nil, fail(IdentityMismatch, "layer-input", 0, "Definition尺寸不符")
		}
		s.info.DefinitionKey = i.Key
		s.info.RuntimeCount = i.RuntimeCount
		// 全访问与最坏反向索引、页/诊断成本先检，之后才读取点或分配正文。
		var work uint64
		for _, r := range in.Definition.runtime {
			n, e := multiply(uint64(int64(r.Range.X1)-int64(r.Range.X0)+2), uint64(int64(r.Range.Y1)-int64(r.Range.Y0)+2))
			if e != nil {
				return nil, e
			}
			work, e = add(work, n+1)
			if e != nil {
				return nil, e
			}
		}
		upper, e := multiply(work, 64)
		if e != nil {
			return nil, e
		}
		pages := uint64((i.RuntimeCount+255)/256)*4096 + uint64(i.RuntimeCount)*256 + 256
		upper, e = add(upper, pages)
		if e != nil {
			return nil, e
		}
		if work > in.Limits.MaxValidationPoints || upper > in.Limits.MaxOwnedBytes {
			return nil, fail(CapacityExceeded, "layer-preflight", 0, "完整层检/反向页预算不足")
		}
		s.info.ValidationPoints = work
		for _, r := range in.Definition.runtime {
			xy := [2]int32{r.X, r.Y}
			if _, ok := s.first[xy]; !ok {
				s.first[xy] = r.Index
			}
			origin := uint32(r.Y)*in.Width + uint32(r.X)
			s.reverse[origin] = append(s.reverse[origin], r.Index)
			for x := int64(r.Range.X0); x <= int64(r.Range.X1)+1; x++ {
				for y := int64(r.Range.Y0); y <= int64(r.Range.Y1)+1; y++ {
					id := uint32(y)*in.Width + uint32(x)
					if id != origin {
						s.reverse[id] = append(s.reverse[id], r.Index)
					}
				}
			}
			v, e := s.check(r, in.Point)
			if e != nil {
				return nil, e
			}
			s.root, _ = layerSet(s.root, r.Index, v, 24)
		}
	}
	s.indexBytes = uint64(len(s.first)) * 24
	for _, v := range s.reverse {
		s.indexBytes += 48 + uint64(len(v))*4
	}
	s.seal()
	if s.info.OwnedBytes > in.Limits.MaxOwnedBytes {
		return nil, fail(CapacityExceeded, "layer-owned", 0, "层页实际预算不足")
	}
	return s, nil
}
func PreserveLayers(before *LayerState, in LayerUpdate) (LayerPatch, error) {
	if before == nil || in.Point == nil {
		return LayerPatch{}, fail(InvalidInput, "layer-update", 0, "缺旧态或after借用")
	}
	if e := layerLimits(in.Limits); e != nil {
		return LayerPatch{}, e
	}
	if before.info.OwnedBytes > in.Limits.MaxOwnedBytes {
		return LayerPatch{}, fail(CapacityExceeded, "layer-update", 0, "完整旧层态预算不足")
	}
	ids := map[uint32]bool{}
	seen := map[uint32]bool{}
	for _, c := range in.Changes {
		if uint64(c.Index) >= uint64(before.width)*uint64(before.height) || seen[c.Index] {
			return LayerPatch{}, fail(InvalidInput, "layer-net", 0, "重复/越界点")
		}
		seen[c.Index] = true
		p, e := in.Point(c.Index)
		if e != nil {
			return LayerPatch{}, e
		}
		if p != c.After {
			return LayerPatch{}, fail(IdentityMismatch, "layer-net", 0, "after借用不符")
		}
		if c.Before[6]&15 != c.After[6]&15 {
			for _, id := range before.reverse[c.Index] {
				ids[id] = true
			}
		}
	}
	var order []uint32
	var work uint64
	for id := range ids {
		r := before.definition.runtime[id]
		n, e := multiply(uint64(int64(r.Range.X1)-int64(r.Range.X0)+2), uint64(int64(r.Range.Y1)-int64(r.Range.Y0)+2))
		if e != nil {
			return LayerPatch{}, e
		}
		work, e = add(work, n+1)
		if e != nil {
			return LayerPatch{}, e
		}
		order = append(order, id)
	}
	if work > in.Limits.MaxValidationPoints || uint64(len(order))*16384 > in.Limits.MaxOwnedBytes {
		return LayerPatch{}, fail(CapacityExceeded, "layer-preflight", 0, "本笔访问/复制上限不足")
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	next := *before
	var copied uint64
	for _, id := range order {
		r := before.definition.runtime[id]
		v, e := before.check(r, in.Point)
		if e != nil {
			return LayerPatch{}, e
		}
		if v != layerGet(next.root, id) {
			var b uint64
			next.root, b = layerSet(next.root, id, v, 24)
			copied += b
		}
	}
	next.seal()
	if next.info.InconsistentCount != 0 {
		n := firstBad(next.root, 0, 24)
		r := next.definition.runtime[n]
		first := next.definition.runtime[next.first[[2]int32{r.X, r.Y}]]
		return LayerPatch{}, &LayerDeletionError{r.RawOrdinal, first.RawOrdinal, &Error{Code: WouldDeleteSpecial, Stage: "layer-preserve", RawOrdinal: r.RawOrdinal, Cause: fmt.Errorf("原5F3560将删除运行体")}}
	}
	if next.info.OwnedBytes > in.Limits.MaxOwnedBytes {
		return LayerPatch{}, fail(CapacityExceeded, "layer-owned", 0, "完整候选预算不足")
	}
	return LayerPatch{&next, order, copied}, nil
}

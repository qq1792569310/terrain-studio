package blight

import (
	"crypto/sha256"
	"encoding/binary"
	"hash"
	"sort"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

type pointMeta struct{ blight, variation uint8 }
type chunkData struct {
	geometry ChunkGeometry
	// 0表示无记录，非零值为x-major记录下标加一；索引自身是row-major。
	tile     [16]uint8
	identity Key
}

// 固定256项正文页与二叉目录均不可变；暖写只复制命中路径并更新摘要。
type tableNode[T any] struct {
	left, right *tableNode[T]
	page        *[256]T
	key         Key
	bytes       uint64
}
type table[T any] struct {
	root  *tableNode[T]
	level uint8
}

func (t table[T]) get(id uint32) T {
	n := t.root
	for level := t.level; level > 0 && n != nil; level-- {
		if (id>>8)&(1<<uint(level-1)) == 0 {
			n = n.left
		} else {
			n = n.right
		}
	}
	var zero T
	if n == nil || n.page == nil {
		return zero
	}
	return n.page[byte(id)]
}
func newTable[T any](count uint64, get func(uint32) T, encode func(hash.Hash, T)) table[T] {
	pages := (count + 255) / 256
	var level uint8
	for uint64(1)<<level < pages {
		level++
	}
	var build func(uint64, uint8) *tableNode[T]
	build = func(first uint64, lev uint8) *tableNode[T] {
		if first >= pages {
			return nil
		}
		n := &tableNode[T]{}
		if lev == 0 {
			n.page = new([256]T)
			for j := uint64(0); j < 256 && first*256+j < count; j++ {
				n.page[j] = get(uint32(first*256 + j))
			}
		} else {
			n.left = build(first, lev-1)
			n.right = build(first+(uint64(1)<<(lev-1)), lev-1)
		}
		sealNode(n, lev, encode)
		return n
	}
	return table[T]{root: build(0, level), level: level}
}
func sealNode[T any](n *tableNode[T], level uint8, encode func(hash.Hash, T)) {
	h := sha256.New()
	h.Write([]byte{'R', 7, level})
	n.bytes = uint64(unsafe.Sizeof(*n))
	if level == 0 {
		n.bytes += uint64(unsafe.Sizeof(*n.page))
		for _, v := range n.page {
			encode(h, v)
		}
	} else {
		for _, child := range []*tableNode[T]{n.left, n.right} {
			if child == nil {
				h.Write([]byte{0})
			} else {
				h.Write([]byte{1})
				h.Write(child.key[:])
				n.bytes += child.bytes
			}
		}
	}
	copy(n.key[:], h.Sum(nil))
}
func (t table[T]) apply(values map[uint32]T, encode func(hash.Hash, T)) (table[T], uint64) {
	if len(values) == 0 {
		return t, 0
	}
	pages := make(map[uint32]*[256]T)
	for id, v := range values {
		p := id >> 8
		page := pages[p]
		if page == nil {
			page = new([256]T)
			for i := range page {
				page[i] = t.get(p<<8 | uint32(i))
			}
			pages[p] = page
		}
		page[byte(id)] = v
	}
	ids := make([]uint32, 0, len(pages))
	for id := range pages {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	var copied uint64
	var walk func(*tableNode[T], uint8, []uint32) *tableNode[T]
	walk = func(old *tableNode[T], lev uint8, selected []uint32) *tableNode[T] {
		if len(selected) == 0 {
			return old
		}
		n := new(tableNode[T])
		if old != nil {
			*n = *old
		}
		copied += uint64(unsafe.Sizeof(*n))
		if lev == 0 {
			n.page = pages[selected[0]]
			copied += uint64(unsafe.Sizeof(*n.page))
		} else {
			cut := sort.Search(len(selected), func(i int) bool { return selected[i]&(1<<uint(lev-1)) != 0 })
			n.left = walk(n.left, lev-1, selected[:cut])
			n.right = walk(n.right, lev-1, selected[cut:])
		}
		sealNode(n, lev, encode)
		return n
	}
	t.root = walk(t.root, t.level, ids)
	return t, copied
}
func encodeMeta(h hash.Hash, v pointMeta) { h.Write([]byte{v.blight, v.variation}) }
func encodeChunk(h hash.Hash, v *chunkData) {
	if v == nil {
		h.Write([]byte{0})
		return
	}
	h.Write([]byte{1})
	h.Write(v.identity[:])
}

// Surface/Definition/Layout正文共享；本态只拥有紧凑源、目录页和荒芜派生正文。
type State struct {
	definition   *Definition
	surface      *cliff.State
	layout       cliff.GridInfo
	stamp        cliff.GroundStamp
	meta         table[pointMeta]
	chunks       table[*chunkData]
	derived, key Key
	cost         Cost
	exportLimit  uint64
}

func (s *State) Info() StateInfo {
	if s == nil || !validDefinition(s.definition) || s.surface == nil {
		return StateInfo{}
	}
	return StateInfo{Key: s.key, DefinitionKey: s.definition.info.Key, DerivedKey: s.derived, SurfaceKey: s.surface.Info().Key, LayoutKey: s.layout.Key, GroundStamp: s.stamp, Cost: s.cost, ChunkCount: s.chunkCount()}
}
func (s *State) Cost() Cost {
	if s == nil {
		return Cost{}
	}
	return s.cost
}
func (s *State) Clone() *State {
	if s == nil {
		return nil
	}
	n := *s
	return &n
}
func (s *State) chunkCount() uint64 {
	return uint64(s.layout.ChunkWidth) * uint64(s.layout.ChunkHeight)
}
func (s *State) pointCount() uint64 { return uint64(s.layout.Width) * uint64(s.layout.Height) }
func (s *State) seal() {
	h := sha256.New()
	h.Write([]byte("R7/BlightDerived/1"))
	h.Write(s.layout.Key[:])
	h.Write(s.definition.info.Key[:])
	h.Write(s.meta.root.key[:])
	h.Write(s.chunks.root.key[:])
	copy(s.derived[:], h.Sum(nil))
	h = sha256.New()
	h.Write([]byte("R7/BlightState/1"))
	h.Write(s.derived[:])
	si := s.surface.Info()
	h.Write(si.Key[:])
	h.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(s.stamp.DocumentID))))
	h.Write([]byte(s.stamp.DocumentID))
	h.Write(s.stamp.SourceSHA[:])
	h.Write(binary.LittleEndian.AppendUint64(nil, s.stamp.Revision))
	copy(s.key[:], h.Sum(nil))
}

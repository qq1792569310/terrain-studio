package editdoc

import (
	"errors"
	"sync"
	"terrainstudiokaijuv3/internal/war3/water"
)

var ErrPolicyView = errors.New("editdoc: 调用期地形政策视图无效或已失效")

type TerrainPolicyInfo struct {
	DocID         string
	BaseRevision  uint64
	Width, Height int
}

// TerrainPolicyView借用持写锁的本笔作者基底；不公开全图，不在Point内重入文档锁。
type TerrainPolicyView struct {
	mu                        sync.RWMutex
	active                    bool
	info                      TerrainPolicyInfo
	point                     func(int) [7]byte
	overlay                   map[int][7]byte
	nativeBefore, nativeAfter *water.NativePointView
}

func (v *TerrainPolicyView) Info() (TerrainPolicyInfo, error) {
	if v == nil {
		return TerrainPolicyInfo{}, ErrPolicyView
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	if !v.active {
		return TerrainPolicyInfo{}, ErrPolicyView
	}
	return v.info, nil
}

func (v *TerrainPolicyView) Point(x, y int) (before, after [7]byte, err error) {
	return v.Project(x, y, [7]byte{255, 255, 255, 255, 255, 255, 255})
}

// Project只借用本消费者真正读取的位；完整作者Before仍由Point证明。
func (v *TerrainPolicyView) Project(x, y int, mask [7]byte) (before, after [7]byte, err error) {
	if v == nil {
		return before, after, ErrPolicyView
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	if !v.active {
		return before, after, ErrPolicyView
	}
	if x < 0 || y < 0 || x >= v.info.Width || y >= v.info.Height {
		return before, after, ErrInvalidEdit
	}
	index := y*v.info.Width + x
	if v.nativeBefore != nil {
		before, err = v.nativeBefore.ProjectAuthor(uint32(index), mask)
		if err != nil {
			return
		}
		after, err = v.nativeAfter.ProjectAuthor(uint32(index), mask)
		return
	}
	before = v.point(index)
	after, ok := v.overlay[index]
	if !ok {
		after = before
	}
	for i := range before {
		before[i] &= mask[i]
		after[i] &= mask[i]
	}
	return before, after, nil
}

func (v *TerrainPolicyView) NativeBefore() *water.NativePointView {
	if v == nil {
		return nil
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	if !v.active {
		return nil
	}
	return v.nativeBefore
}
func (v *TerrainPolicyView) NativeAfter() *water.NativePointView {
	if v == nil {
		return nil
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	if !v.active {
		return nil
	}
	return v.nativeAfter
}

// 先关闭借用并等待已开始的读取结束，再准许作者页安装；连失败和panic也失效。
func (v *TerrainPolicyView) expire() {
	v.mu.Lock()
	v.active, v.point, v.overlay = false, nil, nil
	v.nativeBefore, v.nativeAfter = nil, nil
	v.mu.Unlock()
}

func (d *Document) checkTerrainPolicy(points []TerrainPointChange, dirty []DirtyChunk) error {
	overlay := make(map[int][7]byte, len(points))
	for _, p := range points {
		overlay[p.Y*int(d.terrain.Width)+p.X] = p.After
	}
	v := &TerrainPolicyView{active: true,
		info:  TerrainPolicyInfo{DocID: d.id, BaseRevision: d.revision, Width: int(d.terrain.Width), Height: int(d.terrain.Height)},
		point: d.pointValue, overlay: overlay}
	if d.nativePoints != nil {
		delta, e := d.nativeDelta(points)
		if e != nil {
			return e
		}
		v.nativeBefore, v.nativeAfter = delta.before, delta.after
	}
	defer v.expire()
	return d.terrainPolicy(TerrainIntent{Points: points, DirtyChunks: dirty, View: v})
}

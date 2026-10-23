package editdoc

import (
	"errors"
	"sync"
)

var ErrPolicyView = errors.New("editdoc: 调用期地形政策视图无效或已失效")

type TerrainPolicyInfo struct {
	DocID         string
	BaseRevision  uint64
	Width, Height int
}

// TerrainPolicyView借用持写锁的本笔作者基底；不公开全图，不在Point内重入文档锁。
type TerrainPolicyView struct {
	mu      sync.RWMutex
	active  bool
	info    TerrainPolicyInfo
	point   func(int) [7]byte
	overlay map[int][7]byte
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
	before = v.point(index)
	after, ok := v.overlay[index]
	if !ok {
		after = before
	}
	return before, after, nil
}

// 先关闭借用并等待已开始的读取结束，再准许作者页安装；连失败和panic也失效。
func (v *TerrainPolicyView) expire() {
	v.mu.Lock()
	v.active, v.point, v.overlay = false, nil, nil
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
	defer v.expire()
	return d.terrainPolicy(TerrainIntent{Points: points, DirtyChunks: dirty, View: v})
}

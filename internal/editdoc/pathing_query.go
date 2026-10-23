package editdoc

import "fmt"

// ReadPathing返回独占的小矩形selector3副本；不借用live页，也不提供整图计数导出。
func (d *Document) ReadPathing(expectedRevision uint64, rect [4]int) (PathingView, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return PathingView{}, ErrClosed
	}
	if expectedRevision != d.revision {
		return PathingView{}, ErrRevisionConflict
	}
	p := d.pathing
	if p == nil {
		return PathingView{}, fmt.Errorf("%w：完整寻路规则未就绪", ErrUnsupported)
	}
	if rect[0] < 0 || rect[1] < 0 || rect[2] < rect[0] || rect[3] < rect[1] || rect[2] >= p.width || rect[3] >= p.height || int64(rect[2]-rect[0]+1)*int64(rect[3]-rect[1]+1) > 4096 {
		return PathingView{}, fmt.Errorf("%w：寻路读取超过4096格或越界", ErrInvalidEdit)
	}
	out := PathingView{DocID: d.id, Revision: d.revision, Width: p.width, Height: p.height, Rect: rect, Cells: make([]byte, 0, (rect[2]-rect[0]+1)*(rect[3]-rect[1]+1))}
	for y := rect[1]; y <= rect[3]; y++ {
		for x := rect[0]; x <= rect[2]; x++ {
			out.Cells = append(out.Cells, pathingDisk(p.cell(y*p.width+x).layers, 3))
		}
	}
	return out, nil
}

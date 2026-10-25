package editdoc

import "fmt"

// ReadTerrain返回闭区间、自有点副本。查询只持短读锁，不等待保存I/O。
func (d *Document) ReadTerrain(expected uint64, rect [4]int) (TerrainView, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return TerrainView{}, ErrClosed
	}
	if expected != d.revision {
		return TerrainView{}, ErrRevisionConflict
	}
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	if rect[0] < 0 || rect[1] < 0 || rect[2] < rect[0] || rect[3] < rect[1] || rect[2] >= w || rect[3] >= h || int64(rect[2]-rect[0]+1)*int64(rect[3]-rect[1]+1) > 4096 {
		return TerrainView{}, fmt.Errorf("%w：读取矩形无效或超过4096点", ErrInvalidEdit)
	}
	v := TerrainView{DocID: d.id, Revision: d.revision, Width: w, Height: h, CenterX: d.terrain.CenterX, CenterY: d.terrain.CenterY, Rect: rect, Points: make([][7]byte, 0, (rect[2]-rect[0]+1)*(rect[3]-rect[1]+1))}
	for y := rect[1]; y <= rect[3]; y++ {
		for x := rect[0]; x <= rect[2]; x++ {
			p, e := d.pointKnown(y*w + x)
			if e != nil {
				return TerrainView{}, e
			}
			v.Points = append(v.Points, p)
		}
	}
	return v, nil
}

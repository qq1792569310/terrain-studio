package editdoc

import (
	"encoding/binary"
	"fmt"
	"sort"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

// 原格式包严格拒绝尾部；文档只向解析器传已证明的 v11 前缀，另保留尾部。
func parseTerrainEnvelope(raw []byte) (*w3e.Terrain, int, error) {
	if len(raw) < 21 || string(raw[:4]) != "W3E!" {
		return nil, 0, fmt.Errorf("%w：地形头部无效", ErrUnsupported)
	}
	if binary.LittleEndian.Uint32(raw[4:]) != 11 {
		return nil, 0, fmt.Errorf("%w：高度编辑仅支持 W3E v11", ErrUnsupported)
	}
	ground := int64(int32(binary.LittleEndian.Uint32(raw[13:])))
	if ground < 0 || ground > int64((len(raw)-21)/4) {
		return nil, 0, fmt.Errorf("%w：地面调色板长度无效", ErrUnsupported)
	}
	offset := 17 + int(ground)*4
	cliff := int64(int32(binary.LittleEndian.Uint32(raw[offset:])))
	offset += 4
	if cliff < 0 || len(raw)-offset < 16 || cliff > int64((len(raw)-offset-16)/4) {
		return nil, 0, fmt.Errorf("%w：悬崖调色板长度无效", ErrUnsupported)
	}
	offset += int(cliff) * 4
	width := int64(int32(binary.LittleEndian.Uint32(raw[offset:])))
	height := int64(int32(binary.LittleEndian.Uint32(raw[offset+4:])))
	offset += 16
	if width <= 0 || height <= 0 || width*height > int64((len(raw)-offset)/w3e.TPBytes) {
		return nil, 0, fmt.Errorf("%w：地形点数组长度无效", ErrUnsupported)
	}
	end := offset + int(width*height)*w3e.TPBytes
	terrain, err := w3e.Parse(raw[:end])
	if err != nil {
		return nil, 0, err
	}
	return terrain, offset, nil
}

func (d *Document) point(index int) []byte {
	page := index / heightPagePoints
	start := (index % heightPagePoints) * w3e.TPBytes
	return d.pointPages[page][start : start+w3e.TPBytes]
}

type heightValue struct{ before, after uint16 }

func (d *Document) planHeights(edits []HeightEdit) ([]TerrainPointChange, error) {
	changes := make(map[int]heightValue)
	width, height := int(d.terrain.Width), int(d.terrain.Height)
	for _, edit := range edits {
		r := edit.Rect
		if r[0] < 0 || r[1] < 0 || r[2] < r[0] || r[3] < r[1] || r[2] >= width || r[3] >= height {
			return nil, fmt.Errorf("%w：高度矩形超出地形", ErrInvalidEdit)
		}
		if edit.DeltaRaw == 0 {
			continue
		}
		for y := r[1]; y <= r[3]; y++ {
			for x := r[0]; x <= r[2]; x++ {
				index := y*width + x
				value, exists := changes[index]
				if !exists {
					// 限制临时归一化目录；不让超预算整图笔刷先分配巨大哈希表。
					if int64(len(changes)) >= d.historyLimit/24 {
						return nil, ErrHistoryBudget
					}
					known, e := d.pointKnown(index)
					if e != nil {
						return nil, e
					}
					old := w3e.GroundHeight(known[:])
					value = heightValue{old, old}
				}
				next := int64(value.after) + int64(edit.DeltaRaw)
				if next < 0 || next > int64(w3e.GroundHeightMask) {
					return nil, fmt.Errorf("%w：高度点(%d,%d)超出0..16383", ErrInvalidEdit, x, y)
				}
				value.after = uint16(next)
				changes[index] = value
			}
		}
	}
	indices := make([]int, 0, len(changes))
	for index, value := range changes {
		if value.before != value.after {
			indices = append(indices, index)
		}
	}
	sort.Ints(indices)
	out := make([]TerrainPointChange, 0, len(indices))
	for _, index := range indices {
		value := changes[index]
		before, e := d.pointKnown(index)
		if e != nil {
			return nil, e
		}
		after := before
		w3e.SetGroundHeight(after[:], value.after)
		out = append(out, TerrainPointChange{index % width, index / width, before, after})
	}
	return out, nil
}

func (d *Document) setPoint(change TerrainPointChange) {
	index := change.Y*int(d.terrain.Width) + change.X
	current := d.pointValue(index)
	saved := d.savedPoints[index]
	var original [7]byte
	copy(original[:], d.rawTerrain[d.pointOffset+index*w3e.TPBytes:])
	d.heightDiff += pointDifference(change.After, saved) - pointDifference(current, saved)
	d.originalDiff += pointDifference(change.After, original) - pointDifference(current, original)
	copy(d.point(index), change.After[:])
}

func pointDifference(a, b [7]byte) int {
	if a != b {
		return 1
	}
	return 0
}

func (d *Document) dirtyChunks(changes []TerrainPointChange) []DirtyChunk {
	chunks := make(map[[2]int]DirtyMask)
	width, height := int(d.terrain.Width), int(d.terrain.Height)
	for _, p := range changes {
		mask := DirtyPathing
		if p.Before[0] != p.After[0] || p.Before[1] != p.After[1] {
			mask |= DirtyGeometry | DirtyBounds | DirtyGroundedObjects | DirtyShoreline
		}
		if p.Before[4] != p.After[4] || p.Before[5] != p.After[5] {
			mask |= DirtyGroundMaterial | DirtyGroundedObjects
		}
		if p.Before[6] != p.After[6] || (p.Before[5]^p.After[5])&0xe0 != 0 {
			mask |= DirtyGeometry | DirtyCliff | DirtyGroundMaterial | DirtyBounds | DirtyShoreline | DirtyGroundedObjects
		}
		// 一个点影响邻接单元，法线再向外一层；边界格点须同时覆盖两侧块。
		for y := max(0, p.Y-2); y <= min(height-2, p.Y+1); y++ {
			for x := max(0, p.X-2); x <= min(width-2, p.X+1); x++ {
				chunks[[2]int{x / 4, y / 4}] |= mask
			}
		}
	}
	out := make([]DirtyChunk, 0, len(chunks))
	for chunk, mask := range chunks {
		out = append(out, DirtyChunk{X: chunk[0], Y: chunk[1], Mask: mask})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Y < out[j].Y || out[i].Y == out[j].Y && out[i].X < out[j].X
	})
	return out
}

// 原中间8000写即使最终回原仍保几何维护；由作者实际Work产生，不从工具名猜。
func (d *Document) dirtyWithWork(v []DirtyChunk, w cliff.TopologyWork) []DirtyChunk {
	cw := (int(d.terrain.Width) + 2) / 4
	m := map[[2]int]DirtyMask{}
	for _, c := range v {
		m[[2]int{c.X, c.Y}] |= c.Mask
	}
	for _, id := range w.DirtyRebuildChunks {
		m[[2]int{int(id) % cw, int(id) / cw}] |= DirtyGeometry | DirtyCliff | DirtyGroundMaterial | DirtyBounds | DirtyGroundedObjects | DirtyPathing | DirtyShoreline
	}
	for _, id := range w.HeightChunks {
		m[[2]int{int(id) % cw, int(id) / cw}] |= DirtyGeometry | DirtyBounds | DirtyGroundedObjects | DirtyPathing
	}
	for _, id := range w.PrimaryDisplayChunks {
		m[[2]int{int(id) % cw, int(id) / cw}] |= DirtyGroundMaterial | DirtyPathing
	}
	out := make([]DirtyChunk, 0, len(m))
	for c, mask := range m {
		out = append(out, DirtyChunk{c[0], c[1], mask})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Y < out[j].Y || out[i].Y == out[j].Y && out[i].X < out[j].X })
	return out
}

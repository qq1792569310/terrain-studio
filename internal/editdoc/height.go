package editdoc

import (
	"encoding/binary"
	"fmt"
	"sort"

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

func (d *Document) planHeights(edits []HeightEdit) ([]HeightChange, error) {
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
					old := w3e.GroundHeight(d.point(index))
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
	out := make([]HeightChange, 0, len(indices))
	for _, index := range indices {
		value := changes[index]
		out = append(out, HeightChange{index % width, index / width, value.before, value.after})
	}
	return out, nil
}

func (d *Document) setHeight(change HeightChange) {
	index := change.Y*int(d.terrain.Width) + change.X
	current := w3e.GroundHeight(d.point(index))
	saved := d.savedHeights[index]
	original := w3e.GroundHeight(d.rawTerrain[d.pointOffset+index*w3e.TPBytes:])
	d.heightDiff += difference(change.After, saved) - difference(current, saved)
	d.originalDiff += difference(change.After, original) - difference(current, original)
	w3e.SetGroundHeight(d.point(index), change.After)
}

func difference(a, b uint16) int {
	if a != b {
		return 1
	}
	return 0
}

func (d *Document) dirtyChunks(changes []HeightChange) [][2]int {
	chunks := make(map[[2]int]struct{})
	width, height := int(d.terrain.Width), int(d.terrain.Height)
	for _, p := range changes {
		// 一个点影响邻接单元，法线再向外一层；边界格点须同时覆盖两侧块。
		for y := max(0, p.Y-2); y <= min(height-2, p.Y+1); y++ {
			for x := max(0, p.X-2); x <= min(width-2, p.X+1); x++ {
				chunks[[2]int{x / 4, y / 4}] = struct{}{}
			}
		}
	}
	out := make([][2]int, 0, len(chunks))
	for chunk := range chunks {
		out = append(out, chunk)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i][1] < out[j][1] || out[i][1] == out[j][1] && out[i][0] < out[j][0]
	})
	return out
}

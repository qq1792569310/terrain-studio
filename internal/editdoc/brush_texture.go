package editdoc

import (
	"crypto/sha256"
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/water"
)

func (d *Document) textureIndex(brush *TextureBrush) (int, error) {
	if d.compositeGroundIndex != nil {
		return *d.compositeGroundIndex, nil
	}
	if brush == nil || brush.GroundID == ([4]byte{}) || brush.Variation < -1 || brush.Variation > 31 {
		return 0, ErrInvalidEdit
	}
	for i, id := range d.terrain.GroundIDs {
		if id == brush.GroundID {
			if i >= 16 {
				return 0, fmt.Errorf("%w：原palette该行不能由低4位寻址", ErrUnsupported)
			}
			return i, nil
		}
	}
	// 表外真实地面：未满16行时由本笔画追加到表尾（索引=当前表长），满16明确拒绝。
	r := d.terrainRuntime
	if r == nil || r.materials == nil || !r.surface.Scheduled() {
		return 0, fmt.Errorf("%w：本场景不热新增地面palette", ErrUnsupported)
	}
	if _, ok := r.materials.Rule(brush.GroundID); !ok || RampGroundReserved(brush.GroundID) {
		return 0, fmt.Errorf("%w：%s不是Terrain.slk/材质universe内的真实地面", ErrUnsupported, brush.GroundID)
	}
	if len(d.terrain.GroundIDs) >= 16 {
		return 0, fmt.Errorf("%w：地面表已满16项，%s无法自动追加；请先用terrain.palette替换或删除", ErrUnsupported, brush.GroundID)
	}
	return len(d.terrain.GroundIDs), nil
}

// 原4D7050以4D6150(1,sum)的半开区间抽权重，4D09B0用GetTickCount启动进程共享rand。
// 与荒芜共用进程候选；失败Abort，Undo/Redo重放已存点而不重抽。
// 尚未实现的FX消费者仍限制完整原进程绝对相位等效。
func textureVariation(weights [18]int32, random *kkwerand.Transaction) (int32, error) {
	var sum int64
	for _, v := range weights {
		if v < 0 {
			return 0, fmt.Errorf("%w：纹理权重不能为负", ErrInvalidEdit)
		}
		sum += int64(v)
	}
	if sum > math.MaxInt32 {
		return 0, fmt.Errorf("%w：纹理权重总数溢出", ErrInvalidEdit)
	}
	value := int64(1)
	if sum > 1 {
		roll, err := random.Range(1, int32(sum))
		if err != nil {
			return 0, err
		}
		value = int64(roll)
	}
	var cumulative int64
	for i, v := range weights {
		cumulative += int64(v)
		if value <= cumulative {
			return int32(i), nil
		}
	}
	// 原4D7050无命中时返回调用方传入的0。
	return 0, nil
}

func (d *Document) planTexture(s *brushSession, request BrushStamp, random *kkwerand.Transaction) ([]TerrainPointChange, error) {
	points, _, err := d.planTextureWork(s, request, random)
	return points, err
}

// planTextureWork在表外地面未满16时返回同笔追加work；Plan沿既有palette追加/Grant机制发布新行。
func (d *Document) planTextureWork(s *brushSession, request BrushStamp, random *kkwerand.Transaction) ([]TerrainPointChange, *cliff.TopologyWork, error) {
	if d.pathing == nil {
		return nil, nil, fmt.Errorf("%w：纹理需要完整冷寻路规则", ErrUnsupported)
	}
	idx, err := d.textureIndex(s.begin.Texture)
	if err != nil {
		return nil, nil, err
	}
	var palette [][4]byte
	var work *cliff.TopologyWork
	if d.compositeGroundIndex == nil && idx == len(d.terrain.GroundIDs) {
		palette = append(append([][4]byte(nil), d.terrain.GroundIDs...), s.begin.Texture.GroundID)
		work = &cliff.TopologyWork{Material: true, AuthorAppendCount: 1, GroundIDs: make([]cliff.FourCC, len(palette))}
		for i, id := range palette {
			work.GroundIDs[i] = cliff.FourCC(id)
		}
		k := sha256.Sum256(append([]byte("V3/TextureAppend/1"), s.begin.Texture.GroundID[:]...))
		work.TraceKey = cliff.Key(k)
	}
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	cx, validX := brushPointIndex(request.World[0], d.terrain.CenterX, w)
	cy, validY := brushPointIndex(request.World[1], d.terrain.CenterY, h)
	if !validX || !validY {
		return nil, nil, ErrInvalidEdit
	}
	size := int(s.begin.Size)
	p := pointPlan{d: d, values: make(map[int][7]byte)}
	var touch *cliffAuthor
	if d.compositeGroundIndex != nil {
		if e := d.preflightDocWorkspace(0, uint64((size*2-1)*(size*2-1))*256+8192); e != nil {
			return nil, nil, e
		}
		touch = d.newCliffAuthor(nil, -1, nil)
	}
	selected := make([]TerrainPointChange, 0, (size*2-1)*(size*2-1))
	for x := max(0, cx-size+1); x <= min(w-1, cx+size-1); x++ {
		for y := max(0, cy-size+1); y <= min(h-1, cy+size-1); y++ {
			if s.begin.Shape == BrushCircle {
				distance := math.Sqrt(float64((x-cx)*(x-cx) + (y-cy)*(y-cy)))
				if size > 1 {
					distance /= float64(size - 1)
				}
				if distance > 1 {
					continue
				}
			}
			index := y*w + x
			if d.compositeGroundIndex != nil {
				r, e := p.record(index)
				if e != nil {
					return nil, nil, e
				}
				if r.KnownMask[3]&1 == 0 {
					return nil, nil, &water.NativePointUnknownError{Slot: uint32(index), Required: [7]uint32{0, 0, 0, 1}, KnownMask: r.KnownMask}
				}
				if r.Words[3]&1 != 0 {
					continue
				}
			}
			before := p.point(index)
			after := before
			variation := s.begin.Texture.Variation
			if variation == -1 {
				variation, err = textureVariation(d.brushRules.TextureWeights, random)
				if err != nil {
					return nil, nil, err
				}
			}
			after[4] = after[4]&0xf0 | byte(idx)&15
			after[5] = after[5]&0xe0 | byte(variation)
			after[4] &^= 0x20
			if err := p.setValue(index, after); err != nil {
				return nil, nil, err
			}
			if touch != nil {
				touch.p = p
				record, e := p.record(index)
				if e != nil {
					return nil, nil, e
				}
				target := int(record.Words[1] & 0x3ffff)
				touch.primaryAt(target%w, target/w)
				if touch.err != nil {
					return nil, nil, touch.err
				}
			}
			selected = append(selected, TerrainPointChange{X: x, Y: y, Before: before, After: after})
		}
	}
	// 原5EE2A0对所有被笔刷触及的chunk取完整5×5；不能只对净变化点清blight。
	k := newTerrainPathingKernelPalette(&p, d.pathing, palette)
	if c := d.compositeCapture; c != nil {
		old := c.role
		c.role = TerrainCompositeBlightCleanup
		defer func() { c.role = old }()
	}
	chunks := pointChunks(selected, w, h)
	if touch != nil {
		chunks = nil
		for _, id := range touch.primary {
			chunks = append(chunks, [2]int{int(id) % ((w + 2) / 4), int(id) / ((w + 2) / 4)})
		}
		if d.compositeCapture != nil {
			d.compositeCapture.touchChunks = append([]cliff.ChunkID(nil), touch.primary...)
		}
	}
	for _, chunk := range chunks {
		for x := chunk[0] * 4; x <= min(w-1, chunk[0]*4+4); x++ {
			for y := chunk[1] * 4; y <= min(h-1, chunk[1]*4+4); y++ {
				index := y*w + x
				value := p.point(index)
				if value[4]&0x20 != 0 && !k.canBlight(x, y) {
					value[4] &^= 0x20
					if err := p.setValue(index, value); err != nil {
						return nil, nil, err
					}
				}
			}
		}
	}
	return p.changes(), work, nil
}

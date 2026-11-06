package editdoc

import (
	"encoding/binary"
	"fmt"
	"sort"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

const pathingPageCells = 1024

// 四个字节分别由 selector1/2/4/8 选择；后两层不在公开 Save3 查询里。
// 两个计数字分别服务 selector2、selector4，每类六个五位槽。
type pathingCell struct {
	layers uint32
	counts [2]uint32
}

type pathingState struct {
	rules         PathingRules
	profiles      map[pathingProfileKey]PlacementPathingRule
	ground        map[[4]byte]GroundPathingRule
	special       map[int]int // 仅legacy；R9直接查询同一不可变Definition。
	width, height int
	pages         [][]pathingCell
	// base是打开时各格派生值，original是同时的原WPM格字节（无可保留原图时即base）。
	// 保存时派生偏离base的格写派生，其余格写original：原图派生不出的旧带不改动就原样保留。
	base, original []byte
	saved          []byte // 最近检查点（或打开时）的格字节，dirty按写出值与它比较。
	// headerDiff：原WPM缺失、无效或整图重排，首次保存整份重写。
	headerDiff bool
	diff       int // 写出值与saved不同的格数。
	touched    bool
}

func (s *pathingState) terrainSpecial(x, y int) (int, bool) {
	if s.rules.SpecialRuntime != nil {
		r, ok, err := s.rules.SpecialRuntime.FirstAtCell(int32(x), int32(y))
		if err != nil {
			return -1, true
		}
		return int(r.Index), ok
	}
	i, ok := s.special[y*((s.width/4)+1)+x]
	return i, ok
}

type pathingPlan struct {
	source  *pathingState
	palette [][4]byte
	pages   map[int][]pathingCell
	// 维护候选不建逐格原值表；旧值由仍持有的source页提供。
	before  map[int]byte
	touched bool
	cold    bool
}

func (p *pathingState) cell(index int) pathingCell {
	return p.pages[index/pathingPageCells][index%pathingPageCells]
}
func (p *pathingPlan) cell(index int) pathingCell {
	if page := p.pages[index/pathingPageCells]; page != nil {
		return page[index%pathingPageCells]
	}
	return p.source.cell(index)
}

func newPathingPlan(s *pathingState) *pathingPlan {
	return &pathingPlan{source: s, pages: make(map[int][]pathingCell), before: make(map[int]byte)}
}

func (p *pathingPlan) set(index int, next pathingCell) error {
	if p.cell(index) == next {
		return nil
	}
	if p.cold {
		p.source.pages[index/pathingPageCells][index%pathingPageCells] = next
		return nil
	}
	if p.before != nil {
		if _, ok := p.before[index]; !ok {
			p.before[index] = pathingDisk(p.source.cell(index).layers, 3)
		}
	}
	pi := index / pathingPageCells
	page := p.pages[pi]
	if page == nil {
		page = append([]pathingCell(nil), p.source.pages[pi]...)
		p.pages[pi] = page
	}
	page[index%pathingPageCells] = next
	return nil
}

// 5E7F50 只折叠被 selector 选择的层；任一选中层带40即跳过地形层。
func pathingMerged(layers uint32, selector byte) byte {
	skipGround := false
	for i := 0; i < 4; i++ {
		if selector&(1<<i) != 0 && byte(layers>>uint(i*8))&0x40 != 0 {
			skipGround = true
		}
	}
	var out byte
	for i := 0; i < 4; i++ {
		if selector&(1<<i) != 0 && !(i == 0 && skipGround) {
			out |= byte(layers >> uint(i*8))
		}
	}
	return out
}

// 5E91C0 的六位磁盘投影，控制位40/辅助位80不直接写入 WPM。
func pathingDisk(layers uint32, selector byte) byte {
	v := pathingMerged(layers, selector)
	var out byte
	for i, bit := range [...]byte{2, 4, 8, 32, 64, 128} {
		if v&(1<<i) != 0 {
			out |= bit
		}
	}
	return out
}

func (p *pathingPlan) replaceLayer(index, layer int, value byte) error {
	c := p.cell(index)
	shift := uint(layer * 8)
	c.layers = c.layers&^(uint32(255)<<shift) | uint32(value)<<shift
	return p.set(index, c)
}

// 5E8140 到31后加减都保持31。这是原暖态历史，不能恢复旧计数快照来伪造可逆。
func (p *pathingPlan) count(index, layer int, mask byte, add bool) error {
	c := p.cell(index)
	ci := 0
	if layer != 1 {
		ci = 1
	}
	word := c.counts[ci]
	for i, flag := range [...]byte{1, 4, 2, 0x10, 0x20, 0x40} {
		if mask&flag == 0 {
			continue
		}
		shift := uint(i * 5)
		value := (word >> shift) & 31
		if value < 31 {
			if add {
				value++
			} else if value != 0 {
				value--
			}
		}
		word = word&^(uint32(31)<<shift) | value<<shift
	}
	c.counts[ci] = word
	flags := byte(c.layers>>uint(layer*8)) & 0x88
	for i, flag := range [...]byte{1, 4, 2, 0x10, 0x20, 0x40} {
		if (word>>uint(i*5))&31 != 0 {
			flags |= flag
		}
	}
	c.layers = c.layers&^(uint32(255)<<uint(layer*8)) | uint32(flags)<<uint(layer*8)
	return p.set(index, c)
}

func (p *pathingPlan) forEachBefore(visit func(int, byte)) {
	if p.before != nil {
		for index, before := range p.before {
			visit(index, before)
		}
		return
	}
	for pi, page := range p.pages {
		old := p.source.pages[pi]
		for i, cell := range page {
			if cell != old[i] {
				visit(pi*pathingPageCells+i, pathingDisk(old[i].layers, 3))
			}
		}
	}
}

func (p *pathingPlan) changes() []PathingChange {
	indices := make([]int, 0, len(p.before))
	p.forEachBefore(func(index int, before byte) {
		if pathingDisk(p.cell(index).layers, 3) != before {
			indices = append(indices, index)
		}
	})
	sort.Ints(indices)
	out := make([]PathingChange, 0, len(indices))
	for _, index := range indices {
		before := p.before[index]
		if p.before == nil {
			before = pathingDisk(p.source.cell(index).layers, 3)
		}
		out = append(out, PathingChange{index % p.source.width, index / p.source.width, before, pathingDisk(p.cell(index).layers, 3)})
	}
	return out
}

func (d *Document) derivedDirty() bool {
	p := d.pathing
	return p != nil && p.touched && (p.headerDiff || p.diff != 0)
}

func (d *Document) installPathing(p *pathingPlan) {
	if p == nil {
		return
	}
	s := p.source
	p.forEachBefore(func(index int, before byte) {
		if s.diskCell(index, before) != s.saved[index] {
			s.diff--
		}
		if s.diskCell(index, pathingDisk(p.cell(index).layers, 3)) != s.saved[index] {
			s.diff++
		}
	})
	for index, page := range p.pages {
		s.pages[index] = page
	}
	s.touched = s.touched || p.touched
}

// diskCell：派生值v偏离打开基线才写派生，否则写原字节。
func (p *pathingState) diskCell(index int, v byte) byte {
	if v == p.base[index] {
		return p.original[index]
	}
	return v
}

// diskBody按格增量生成保存正文。
func (p *pathingState) diskBody() []byte {
	body := p.serialize()
	for i, v := range body[16:] {
		body[16+i] = p.diskCell(i, v)
	}
	return body
}

func (p *pathingState) serialize() []byte {
	out := make([]byte, 16+p.width*p.height)
	copy(out, "MP3W")
	binary.LittleEndian.PutUint32(out[4:], 0)
	binary.LittleEndian.PutUint32(out[8:], uint32(p.width))
	binary.LittleEndian.PutUint32(out[12:], uint32(p.height))
	for i := range out[16:] {
		out[16+i] = pathingDisk(p.cell(i).layers, 3)
	}
	return out
}

// 完整作者结果和对象事件顺序都已固定后才建立局部COW计划；失败不发布任何页。
func (d *Document) planPathing(points []TerrainPointChange, added, removed []Placement, updated []PlacementChange, events []PlacementEvent) (*pathingPlan, error) {
	return d.planPathingMode(points, added, removed, updated, events, nil, false)
}
func (d *Document) planPathingMode(points []TerrainPointChange, added, removed []Placement, updated []PlacementChange, events []PlacementEvent, palette [][4]byte, skipTerrain bool) (*pathingPlan, error) {
	if len(points)+len(events) == 0 {
		return nil, nil
	}
	if d.pathing == nil {
		return nil, fmt.Errorf("%w：完整寻路冷规则未就绪", ErrUnsupported)
	}
	p := newPathingPlan(d.pathing)
	p.palette = palette
	if len(points) != 0 && !skipTerrain {
		p.touched = true
		view := pointPlan{d: d, native: d.pendingNative, values: make(map[int][7]byte, len(points))}
		for _, c := range points {
			view.values[c.Y*int(d.terrain.Width)+c.X] = c.After
		}
		if err := p.rebuildTerrain(&view, points); err != nil {
			return nil, err
		}
	}
	adds := make(map[Handle]Placement, len(added))
	removes := make(map[Handle]Placement, len(removed))
	updates := make(map[Handle]PlacementChange, len(updated))
	for _, v := range added {
		adds[v.Handle] = v
	}
	for _, v := range removed {
		removes[v.Handle] = v
	}
	for _, v := range updated {
		updates[v.After.Handle] = v
	}
	for _, event := range events {
		switch event.Kind {
		case PlacementEventRemove:
			v := removes[event.Handle]
			if err := p.footprint(d, v, false); err != nil {
				return nil, err
			}
		case PlacementEventAdd:
			v := adds[event.Handle]
			if err := p.footprint(d, v, true); err != nil {
				return nil, err
			}
		case PlacementEventUpdate:
			v := updates[event.Handle]
			// 原565BA0/565C60仅位置、角度、定义变化拆挂footprint；缩放不缩放此贴图。
			if footprintTransformChanged(v.Before, v.After) {
				if err := p.footprint(d, v.Before, false); err != nil {
					return nil, err
				}
				if err := p.footprint(d, v.After, true); err != nil {
					return nil, err
				}
			}
		default:
			return nil, fmt.Errorf("%w：对象事件种类无效", ErrInvalidEdit)
		}
	}
	return p, nil
}

// 原十三尾可在净7B为空时重建地形层；物化资格不由最终公开Save3 delta决定。
func (d *Document) planPathingWork(points []TerrainPointChange, added, removed []Placement, updated []PlacementChange, events []PlacementEvent, work *cliff.TopologyWork) (*pathingPlan, error) {
	return d.planPathingWorkWithHeightAuthor(points, added, removed, updated, events, work, false)
}

// 只省略正向高度额外的地形刷新；对象和真实其它作者尾仍执行各自更新。
func (d *Document) planPathingWorkWithHeightAuthor(points []TerrainPointChange, added, removed []Placement, updated []PlacementChange, events []PlacementEvent, work *cliff.TopologyWork, heightAuthor bool) (*pathingPlan, error) {
	var palette [][4]byte
	skip := heightAuthor
	if work != nil {
		for _, id := range work.GroundIDs {
			palette = append(palette, [4]byte(id))
		}
		skip = skip || work.Ramp || work.History || work.Water || work.CliffPalette
		if d.specialPending != nil && d.specialPending.explicit {
			skip = true
		}
	}
	p, e := d.planPathingMode(points, added, removed, updated, events, palette, skip)
	// 特殊依赖变化物化当前selector贡献是V3缓存/保存策略，不冒原5804E0或即时WPM调用。
	if e == nil && work != nil && d.specialPending != nil && d.specialPending.structural {
		if p == nil {
			p = newPathingPlan(d.pathing)
		}
		p.palette = palette
		p.touched = true
		view := pointPlan{d: d, native: d.pendingNative, values: map[int][7]byte{}}
		for _, c := range points {
			view.values[c.Y*int(d.terrain.Width)+c.X] = c.After
		}
		set := map[cliff.ChunkID]bool{}
		w, h := int(d.terrain.Width), int(d.terrain.Height)
		cw := (w + 2) / 4
		for _, id := range work.PathingPoints {
			x, y := int(id)%w, int(id)/w
			for nx := max(0, x-1); nx <= min(w-2, x); nx++ {
				for ny := max(0, y-1); ny <= min(h-2, y); ny++ {
					set[cliff.ChunkID((ny/4)*cw+nx/4)] = true
				}
			}
		}
		if e = p.rebuildTerrainChunks(&view, sortedCliffChunks(set)); e != nil {
			return nil, e
		}
	}
	if e == nil && work != nil && work.PaletteRewrite && d.pathing != nil {
		p, e = d.palettePathing(p, points, palette)
	}
	if e != nil || work == nil || work.RampFailure || work.History || len(work.PrimaryDisplayChunks) == 0 {
		return p, e
	}
	if d.pathing == nil {
		return nil, ErrUnsupported
	}
	if p == nil {
		p = newPathingPlan(d.pathing)
	}
	p.palette = palette
	p.touched = true
	view := pointPlan{d: d, native: d.pendingNative, values: map[int][7]byte{}}
	for _, c := range points {
		view.values[c.Y*int(d.terrain.Width)+c.X] = c.After
	}
	if e := p.rebuildTerrainChunks(&view, work.PrimaryDisplayChunks); e != nil {
		return nil, e
	}
	return p, nil
}

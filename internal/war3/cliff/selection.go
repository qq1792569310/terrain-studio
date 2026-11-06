package cliff

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"sort"
	"strings"
	"terrainstudiokaijuv3/internal/war3/special"
)

type rampEntry struct {
	key, path    string
	x, y, dc, dr int32
}

var rampEntries = [16]rampEntry{
	{"HRAA", "RLAA", 0, 0, 1, 0}, {"RHAA", "LRAA", -1, 0, -1, 0}, {"AARH", "AALR", 0, 0, 1, 0}, {"AAHR", "AARL", -1, 0, -1, 0},
	{"AHRA", "ARLA", 0, -1, 0, -1}, {"ARHA", "ALRA", 0, 0, 0, 1}, {"HAAR", "RAAL", 0, -1, 0, -1}, {"RAAH", "LAAR", 0, 0, 0, 1},
	{"HRAB", "RLAA", 0, 0, 1, 0}, {"RHBA", "LRAA", -1, 0, -1, 0}, {"BARH", "AALR", 0, 0, 1, 0}, {"ABHR", "AARL", -1, 0, -1, 0},
	{"BHRA", "ARLA", 0, -1, 0, -1}, {"ARHB", "ALRA", 0, 0, 0, 1}, {"HBAR", "RAAL", 0, -1, 0, -1}, {"RABH", "LAAR", 0, 0, 0, 1},
}

func quadKey(c [4]byte) string { return string([]byte{c[2], c[3], c[1], c[0]}) }
func rampPattern(c [4]byte) int {
	k := quadKey(c)
	for i, p := range rampEntries {
		if p.key == k {
			return i
		}
	}
	return -1
}

func rampSecondPattern(c [4]byte) bool {
	k := quadKey(c)
	for _, entry := range rampEntries {
		if entry.path == k {
			return true
		}
	}
	return false
}
func hasRamp(c [4]byte) bool {
	for _, v := range c {
		if v == 'R' || v == 'S' {
			return true
		}
	}
	return false
}
func rampScore(c [4]byte) int {
	score := 0
	for _, v := range c {
		if v == 'R' {
			score++
		}
		if v == 'S' {
			score += 2
		}
	}
	return score
}

type slotPlan struct {
	cell                            CellID
	chunk                           ChunkID
	typ                             uint32
	ramp                            bool
	pattern                         int
	key                             string
	variation                       uint8
	minimum                         int32
	range4                          [4]uint32
	model                           ModelID
	anchor                          Vec3
	special                         bool
	rawOrdinal, runtimeIndex        uint32
	footprintWidth, footprintHeight uint32
	specialPath                     string
	specialHandle                   special.Handle
}
type displayPlan struct {
	typ   int32
	upper bool
}
type SelectionPlan struct {
	logical       bool
	layout        *GridLayout
	stamp         GroundStamp
	bound         bool
	minimum       int32
	ground, cliff []FourCC
	slots         []slotPlan
	display       []displayPlan
	low           []uint8
	reasons       []GroundSkipReason
	required      []CliffTypeRequirement
	profile       Profile
	limits        Limits
	key           Key
	special       *special.Definition
}
type probeGroup struct {
	typ   uint32
	key   string
	count uint8
}
type SelectionCursor struct {
	plan    *SelectionPlan
	rows    map[uint32]CliffTypeRow
	groups  []probeGroup
	at      int
	variant uint8
	mdx     bool
	serial  uint32
}
type Selection struct {
	plan          *SelectionPlan
	key           Key
	slots         []slotPlan
	models        []ModelRequest
	runtime       []RuntimeGround
	display       []DisplayTile
	specialModels []ModelID
}

func (p Profile) MergeSingleLayer() (bool, error) {
	if p.EditorTerrainMode != 0 {
		return false, nil
	}
	if !p.MergeFlag5.Known {
		return false, fault(UnsupportedDomain, "merge", "Mode0缺实际flag5输入")
	}
	return p.MergeFlag5.Value, nil
}
func KKWEEditorPreviewProfile() Profile {
	return Profile{ColdSeam: true, EditorTerrainMode: 1, CliffReceiverSpan: Vec2{512, 512}}
}
func (p *SelectionPlan) RequiredCliffTypes() []CliffTypeRequirement {
	if p == nil {
		return nil
	}
	return append([]CliffTypeRequirement(nil), p.required...)
}
func (s *Selection) Key() Key {
	if s == nil {
		return Key{}
	}
	return s.key
}
func (s *Selection) ModelRequests() []ModelRequest {
	if s == nil {
		return nil
	}
	return append([]ModelRequest(nil), s.models...)
}

// LogicalCold只声明无实例冷选择；请求目录仍完整，未执行display不扩运行表。
func (s *Selection) LogicalCold() bool { return s != nil && s.plan != nil && s.plan.logical }

func (s *Selection) RuntimeGrounds() []RuntimeGround {
	if s == nil {
		return nil
	}
	return append([]RuntimeGround(nil), s.runtime...)
}
func (s *Selection) DisplayTiles() []DisplayTile {
	if s == nil {
		return nil
	}
	return append([]DisplayTile(nil), s.display...)
}
func ordinaryType(l *GridLayout, s GroundSnapshot, cell CellID) (uint32, uint8) {
	p, _ := l.cellPoints(cell)
	pick := func(id PointID) (uint32, uint8, bool) {
		v := rawPoint(s, id)
		return uint32(v[6] >> 4), v[5] >> 5, v[6]>>4 != 15
	}
	for _, id := range p {
		t, v, ok := pick(id)
		if ok {
			return t, v
		}
	}
	x, y := int(uint32(cell)%l.info.CellWidth), int(uint32(cell)/l.info.CellWidth)
	for nx := x - 2; nx <= x+2; nx++ {
		for ny := y - 2; ny <= y+2; ny++ {
			if nx < 0 || ny < 0 || nx >= int(l.info.Width) || ny >= int(l.info.Height) {
				continue
			}
			t, v, ok := pick(PointID(ny*int(l.info.Width) + nx))
			if ok {
				return t, v
			}
		}
	}
	return 0, 0
}
func rampType(l *GridLayout, s GroundSnapshot, cell CellID) (uint32, error) {
	x, y := int(uint32(cell)%l.info.CellWidth), int(uint32(cell)/l.info.CellWidth)
	best := -1
	typ := uint32(15)
	for _, d := range [5][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= int(l.info.CellWidth) || ny >= int(l.info.CellHeight) {
			continue
		}
		id := CellID(ny*int(l.info.CellWidth) + nx)
		c, e := classes(l, s, id)
		if e != nil {
			return 0, e
		}
		if !hasRamp(c) {
			continue
		}
		p, _ := l.cellPoints(id)
		for _, q := range p {
			v := rawPoint(s, q)
			if int(v[6]&15) > best {
				best = int(v[6] & 15)
				typ = uint32(v[6] >> 4)
			}
		}
	}
	return typ, nil
}
func planSelectionNative(in SelectionInput) (*SelectionPlan, error) {
	if e := validateSnapshot(in.Layout, in.Snapshot); e != nil {
		return nil, e
	}
	if e := checkLimits(in.Limits); e != nil {
		return nil, e
	}
	if _, e := in.Profile.MergeSingleLayer(); e != nil {
		return nil, e
	}
	bound, m, e := ruleIdentity(in.Snapshot.Ground)
	if e != nil {
		return nil, e
	}
	if !bound {
		return nil, fault(UnsupportedDomain, "selection", "专用冷选择缺真实GroundRules")
	}
	l := in.Layout
	n := uint64(l.info.Width) * uint64(l.info.Height)
	if n > in.Limits.MaxOwnedBytes/128 {
		return nil, fault(CapacityExceeded, "selection", "选择事实预算不足")
	}
	p := &SelectionPlan{layout: l, stamp: in.Snapshot.Stamp, bound: bound, minimum: m, ground: append([]FourCC(nil), in.GroundIDs...), cliff: append([]FourCC(nil), in.CliffIDs...), profile: in.Profile, limits: in.Limits, display: make([]displayPlan, n), low: make([]uint8, n), reasons: make([]GroundSkipReason, uint64(l.info.CellWidth)*uint64(l.info.CellHeight))}
	if e := validateSpecialInput(in, m); e != nil {
		return nil, e
	}
	p.special = in.SpecialRuntime
	for i := range p.display {
		p.display[i].typ = -1
		p.low[i] = rawPoint(in.Snapshot, PointID(i))[4] & 15
	}
	special := make(map[CellID]bool)
	specialPoints := make(map[PointID]bool)
	for _, v := range in.Special {
		if v.KnownNone {
			continue
		}
		if v.FootprintWidth == 0 || v.FootprintHeight == 0 {
			return nil, fault(MalformedResource, "special", "特殊地形footprint未知")
		}
		for y := max(int64(0), int64(v.Y)); y < min(int64(l.info.Height), int64(v.Y)+int64(v.FootprintHeight/4)); y++ {
			for x := max(int64(0), int64(v.X)); x < min(int64(l.info.Width), int64(v.X)+int64(v.FootprintWidth/4)); x++ {
				specialPoints[PointID(y*int64(l.info.Width)+x)] = true
				if x < int64(l.info.CellWidth) && y < int64(l.info.CellHeight) {
					special[CellID(y*int64(l.info.CellWidth)+x)] = true
				}
			}
		}
	}
	if p.special != nil {
		for y := uint32(0); y < l.info.CellHeight; y++ {
			for x := uint32(0); x < l.info.CellWidth; x++ {
				_, ok, e := p.special.FirstAtCell(int32(x), int32(y))
				if e != nil {
					return nil, e
				}
				if ok {
					special[CellID(y*l.info.CellWidth+x)] = true
				}
			}
		}
		for y := uint32(0); y < l.info.Height; y++ {
			for x := uint32(0); x < l.info.Width; x++ {
				ok, e := p.special.TouchesPoint(int32(x), int32(y))
				if e != nil {
					return nil, e
				}
				if ok {
					specialPoints[PointID(y*l.info.Width+x)] = true
				}
			}
		}
	}
	req := map[uint32]CliffFieldMask{}
	addReq := func(t uint32, mask CliffFieldMask) {
		if int(t) < len(p.cliff) {
			req[t] |= mask
		}
	}
	// 按chunk行有界并行：chunk序即原ColdChunkOrder，各段slot与需求按段序合并，与串行逐格相同。
	chunks := l.ColdChunkOrder()
	cw := int(l.info.ChunkWidth)
	bands, e := runSelectionBands(int(l.info.ChunkHeight), func(b *selectionBand, r0, r1 int) error {
		for _, chunk := range chunks[r0*cw : r1*cw] {
			cx, cy, _ := l.chunk(chunk)
			for x := cx * 4; x < min(cx*4+4, l.info.CellWidth); x++ {
				for y := cy * 4; y < min(cy*4+4, l.info.CellHeight); y++ {
					cell := CellID(y*l.info.CellWidth + x)
					r, e := cellReason(l, in.Snapshot, cell, special)
					if e != nil {
						return e
					}
					p.reasons[cell] = r
					if special[cell] {
						continue
					}
					c, e := classes(l, in.Snapshot, cell)
					if e != nil {
						return e
					}
					points, _ := l.cellPoints(cell)
					minimum, maximum := int32(m), int32(0)
					var layers [4]int32
					for i, q := range points {
						layers[i] = int32(rawPoint(in.Snapshot, q)[6] & 15)
						minimum = min(minimum, layers[i])
						maximum = max(maximum, layers[i])
					}
					t, v := ordinaryType(l, in.Snapshot, cell)
					sp := slotPlan{cell: cell, chunk: chunk, typ: t, variation: v, minimum: minimum, range4: [4]uint32{y, x, y, x}}
					if hasRamp(c) {
						t, e = rampType(l, in.Snapshot, cell)
						if e != nil {
							return e
						}
						sp.typ = t
						if sp.typ == 15 {
							sp.typ = 0
						}
						sp.ramp = true
						sp.minimum = layers[0]
						for _, v := range layers[1:] {
							sp.minimum = min(sp.minimum, v)
						}
						sp.pattern = rampPattern(c)
						sp.key = strings.ReplaceAll(quadKey(c), "R", "L")
						sp.variation = 0
						if sp.pattern >= 0 && rampScore(c) <= 1 {
							re := rampEntries[sp.pattern]
							r2, c2 := int64(y)+int64(re.dr), int64(x)+int64(re.dc)
							if r2 < 0 || c2 < 0 || r2 >= int64(l.info.CellHeight) || c2 >= int64(l.info.CellWidth) {
								return fault(UnsupportedDomain, "ramp", "原slot范围越界")
							}
							sp.range4 = [4]uint32{y, x, uint32(r2), uint32(c2)}
							b.addReq(sp.typ, NeedRampStem)
							if int(sp.typ) < len(p.cliff) {
								b.slots = append(b.slots, sp)
							}
						}
					} else if maximum != minimum && min(maximum, minimum+2) <= m {
						var k [4]byte
						for i, v := range layers {
							k[i] = byte('A' + min(v-minimum, 2))
						}
						sp.key = quadKey(k)
						b.addReq(t, NeedModelStem)
						if int(t) < len(p.cliff) {
							b.slots = append(b.slots, sp)
						}
					}
				}
			}
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	for _, b := range bands {
		// 逐个追加保原slots容量增长。
		for _, sp := range b.slots {
			p.slots = append(p.slots, sp)
		}
		for t, mask := range b.req {
			addReq(t, mask)
		}
	}
	if e := p.appendSpecialSlots(in, addReq); e != nil {
		return nil, e
	}
	// 5804E0按点选择周边真实cliff/ramp格；首命中和upper门不读取raw高度。
	// 按原外层x分段有界并行；display逐点不相交，段内需求位OR后再并入。
	bands, e = runSelectionBands(int(l.info.Width), func(b *selectionBand, x0, x1 int) error {
		for x := uint32(x0); x < uint32(x1); x++ {
			for y := uint32(0); y < l.info.Height; y++ {
				idx := y*l.info.Width + x
				chosen := -1
				upper := false
				var around []CellID
				for _, d := range [4][2]int{{0, 0}, {-1, 0}, {0, -1}, {-1, -1}} {
					nx, ny := int(x)+d[0], int(y)+d[1]
					if nx < 0 || ny < 0 || nx >= int(l.info.CellWidth) || ny >= int(l.info.CellHeight) {
						continue
					}
					cell := CellID(ny*int(l.info.CellWidth) + nx)
					around = append(around, cell)
				}
				anyRamp := false
				for _, cell := range around {
					c, e := classes(l, in.Snapshot, cell)
					if e != nil {
						return e
					}
					if hasRamp(c) {
						anyRamp = true
						if rampScore(c) > 1 {
							continue
						}
						t, e := rampType(l, in.Snapshot, cell)
						if e != nil {
							return e
						}
						chosen = int(t)
						upper = false
						break
					}
				}
				if !anyRamp {
					for _, cell := range around {
						pts, _ := l.cellPoints(cell)
						lo := m
						firstLayer := rawPoint(in.Snapshot, pts[0])[6] & 15
						different := false
						for _, q := range pts {
							v := rawPoint(in.Snapshot, q)[6] & 15
							lo = min(lo, int32(v))
							different = different || v != firstLayer
						}
						if different {
							t, _ := ordinaryType(l, in.Snapshot, cell)
							chosen = int(t)
							upper = int32(rawPoint(in.Snapshot, PointID(idx))[6]&15) != lo
							break
						}
					}
				}
				if !anyRamp && chosen < 0 && specialPoints[PointID(idx)] {
					chosen = int(rawPoint(in.Snapshot, PointID(idx))[6] >> 4)
				}
				if chosen >= 0 && chosen < len(p.cliff) {
					p.display[idx] = displayPlan{int32(chosen), upper}
					mask := NeedGroundTile
					if upper {
						mask = NeedUpperTile
					}
					b.addReq(uint32(chosen), mask)
				}
			}
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	for _, b := range bands {
		for t, mask := range b.req {
			addReq(t, mask)
		}
	}
	var order []int
	for t := range req {
		order = append(order, int(t))
	}
	sort.Ints(order)
	for _, t := range order {
		p.required = append(p.required, CliffTypeRequirement{uint32(t), p.cliff[t], req[uint32(t)]})
	}
	h := sha256.New()
	h.Write(l.info.Key[:])
	if p.special != nil {
		info := p.special.Info()
		h.Write(info.Key[:])
		for _, rule := range in.SpecialModels {
			h.Write(rule.TypeID[:])
			h.Write(rule.FileSourceKey[:])
			h.Write(rule.NumVarSourceKey[:])
		}
	}
	h.Write([]byte(fmt.Sprint(p.profile, p.minimum)))
	for _, v := range p.ground {
		h.Write(v[:])
	}
	for _, v := range p.cliff {
		h.Write(v[:])
	}
	for _, sp := range p.slots {
		h.Write([]byte(fmt.Sprint(sp)))
	}
	copy(p.key[:], h.Sum(nil))
	return p, nil
}

// 资源选择可以检查完整可达字段，但实际display/PN/实例留给首个维护。
func planLogicalSelectionNative(in SelectionInput) (*SelectionPlan, error) {
	p, e := PlanSelection(in)
	if e != nil {
		return nil, e
	}
	p.logical = true
	h := sha256.New()
	h.Write([]byte("R11/LogicalSelection/1"))
	h.Write(p.key[:])
	copy(p.key[:], h.Sum(nil))
	return p, nil
}

func BeginSelection(p *SelectionPlan, rows []CliffTypeRow) (SelectionStep, error) {
	if p == nil {
		return SelectionStep{}, fault(InvalidInput, "selection", "计划为空")
	}
	rowMap, e := validatedCliffRows(p.required, rows)
	if e != nil {
		return SelectionStep{}, e
	}
	c := &SelectionCursor{plan: p, rows: rowMap}
	for _, sp := range p.slots {
		if sp.ramp || sp.special {
			continue
		}
		found := false
		for _, g := range c.groups {
			found = found || (g.typ == sp.typ && g.key == sp.key)
		}
		if !found {
			c.groups = append(c.groups, probeGroup{typ: sp.typ, key: sp.key})
		}
	}
	return selectionStep(c)
}
func (c *SelectionCursor) probe() ModelProbe {
	g := c.groups[c.at]
	ext := ".mdl"
	if c.mdx {
		ext = ".mdx"
	}
	return ModelProbe{c.serial, fmt.Sprintf("Doodads\\Terrain\\%s%s%d%s", c.rows[g.typ].ModelStem, g.key, c.variant, ext)}
}
func selectionStep(c *SelectionCursor) (SelectionStep, error) {
	if c.at < len(c.groups) {
		return SelectionStep{Cursor: c, Probes: []ModelProbe{c.probe()}}, nil
	}
	s, e := finishSelection(c)
	return SelectionStep{Selection: s}, e
}
func AdvanceSelection(c *SelectionCursor, answers []ModelPresence) (SelectionStep, error) {
	if c == nil || c.at >= len(c.groups) || len(answers) != 1 {
		return SelectionStep{}, fault(InvalidInput, "probe", "探针回执数量无效")
	}
	p := c.probe()
	a := answers[0]
	if a.ProbeID != p.ID || a.Path != p.Path {
		return SelectionStep{}, fault(IdentityMismatch, "probe", "回执身份不符")
	}
	n := *c
	n.groups = append([]probeGroup(nil), c.groups...)
	n.serial++
	if a.Present {
		n.groups[n.at].count++
		n.variant++
		n.mdx = false
		if n.variant == 4 {
			n.at++
			n.variant = 0
		}
	} else if !n.mdx {
		n.mdx = true
	} else {
		n.at++
		n.variant = 0
		n.mdx = false
	}
	return selectionStep(&n)
}
func finishSelection(c *SelectionCursor) (*Selection, error) {
	p := c.plan
	s := &Selection{plan: p}
	for i, id := range p.ground {
		s.runtime = append(s.runtime, RuntimeGround{uint32(i), id})
	}
	for _, sp := range p.slots {
		if sp.special {
			found := -1
			for i, m := range s.models {
				if m.CliffTypeIndex == sp.typ && m.RequestedPath == sp.specialPath && specialModel(s.specialModels, m.ID) {
					found = i
					break
				}
			}
			if found < 0 {
				sp.model = ModelID(len(s.models))
				s.models = append(s.models, ModelRequest{sp.model, sp.specialPath, sp.typ, false, 0})
				s.specialModels = append(s.specialModels, sp.model)
			} else {
				sp.model = s.models[found].ID
			}
			s.slots = append(s.slots, sp)
			continue
		}
		row := c.rows[sp.typ]
		stem := row.ModelStem
		if sp.ramp {
			stem = row.RampStem
		} else {
			count := uint8(0)
			for _, g := range c.groups {
				if g.typ == sp.typ && g.key == sp.key {
					count = g.count
					break
				}
			}
			if count == 0 {
				continue
			}
			sp.variation %= count
		}
		path := fmt.Sprintf("Doodads\\Terrain\\%s%s%d.mdl", stem, sp.key, sp.variation)
		found := -1
		for i, m := range s.models {
			if m.CliffTypeIndex == sp.typ && m.RequestedPath == path && m.Ramp == sp.ramp && !specialModel(s.specialModels, m.ID) {
				found = i
				break
			}
		}
		if found < 0 {
			sp.model = ModelID(len(s.models))
			s.models = append(s.models, ModelRequest{sp.model, path, sp.typ, sp.ramp, sp.variation})
		} else {
			sp.model = s.models[found].ID
		}
		s.slots = append(s.slots, sp)
	}
	s.display = make([]DisplayTile, len(p.display))
	for x := uint32(0); x < p.layout.info.Width; x++ {
		for y := uint32(0); y < p.layout.info.Height; y++ {
			i := y*p.layout.info.Width + x
			pd := p.display[i]
			d := DisplayTile{Point: PointID(i), AuthorGroundIndex: p.low[i], Code: 14, Kind: DisplayInvalid}
			if pd.typ >= 0 && !p.logical {
				row := c.rows[uint32(pd.typ)]
				tile := row.GroundTile
				if pd.upper {
					tile = row.UpperTile
				}
				if tile.Kind == CliffTileNothing {
					d.Code = 15
					d.Kind = DisplayNothing
				} else if tile.Kind == CliffTileID && tile.ID == (FourCC{}) {
					// 原55EDC0(0)直接返回-1；F投影不代表NOTH，也不分配零地材。
					d.Code = 15
					d.Kind = DisplayRuntimeGround
				} else {
					index := -1
					for j, v := range s.runtime {
						if v.ID == tile.ID {
							index = j
							break
						}
					}
					if index < 0 {
						index = len(s.runtime)
						s.runtime = append(s.runtime, RuntimeGround{uint32(index), tile.ID})
					}
					d.Code = uint8(index) & 15
					d.Kind = DisplayRuntimeGround
					d.HasAllocation = true
					d.AllocatedRuntimeGroundIndex = uint32(index)
					d.RequestedGroundID = tile.ID
				}
			}
			s.display[i] = d
		}
	}
	for i := range s.display {
		s.display[i] = resolveDisplay(s.display[i], s.runtime)
	}
	h := sha256.New()
	h.Write(p.key[:])
	for _, r := range s.models {
		h.Write([]byte(r.RequestedPath))
		h.Write(binary.LittleEndian.AppendUint32(nil, r.CliffTypeIndex))
	}
	for _, r := range s.runtime {
		h.Write(r.ID[:])
	}
	copy(s.key[:], h.Sum(nil))
	return s, nil
}

// 冷选择与完整可达目录消费同一字段校验，不复制或放宽资源门。
func validatedCliffRows(required []CliffTypeRequirement, rows []CliffTypeRow) (map[uint32]CliffTypeRow, error) {
	result := map[uint32]CliffTypeRow{}
	for _, r := range rows {
		if _, ok := result[r.PaletteIndex]; ok {
			return nil, fault(InvalidInput, "rows", "重复类型行")
		}
		result[r.PaletteIndex] = r
	}
	for _, req := range required {
		r, ok := result[req.PaletteIndex]
		if !ok || r.ID != req.ID {
			return nil, fault(MissingResource, "rows", "实际消费类型行缺失或身份错")
		}
		if req.Fields&NeedModelStem != 0 && r.ModelStem == "" || req.Fields&NeedRampStem != 0 && r.RampStem == "" {
			return nil, fault(MalformedResource, "rows", "实际模型stem为空")
		}
		for _, v := range []struct {
			mask  CliffFieldMask
			field CliffTileField
		}{{NeedGroundTile, r.GroundTile}, {NeedUpperTile, r.UpperTile}} {
			if req.Fields&v.mask != 0 && v.field.Kind != CliffTileID && v.field.Kind != CliffTileNothing {
				return nil, fault(MalformedResource, "rows", "实际tile字段无效")
			}
		}
	}
	return result, nil
}

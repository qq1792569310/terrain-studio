package editdoc

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"unsafe"
)

// 显式影子烘焙（R100）：按当前地形与DOO重算整张war3map.shd，一条命令一条历史；普通编辑不自动bake。
// 光向取自原WE所存SHD的拟合（LostTemple、IceCrown等七图），自西南（方位225°）入射、仰角正切0.58；
// 地形按角点双线性高度沿光向做对角地平线扫描，dshd装饰物按bind pose三角沿光向剪切投到所在地面。
const (
	shadowRise = 0.58
	// 每个SHD像素沿光向一步走过一个对角像素（32√2世界单位）。
	shadowStep = 32 * math.Sqrt2
)

// ShadowCaster是一类dshd装饰物的投影网格：War3 XYZ模型空间（Z向上）的顶点与三角索引，
// 由宿主从已准备模型的bind pose取得；DefinitionScale是定义缩放，与摆放Scale相乘。
type ShadowCaster struct {
	Vertices        []float32
	Triangles       []uint32
	DefinitionScale float32
}

// ShadowCasterLookup按类型/变体返回投影网格；eligible表示该类型按定义投dshd影子，
// caster为nil而eligible为true表示模型未就绪，本次烘焙跳过并计入Skipped。
type ShadowCasterLookup func(typeID [4]byte, variation int32) (caster *ShadowCaster, eligible bool)

// ShadowBakeReceipt报告一次烘焙的实际结果；重放只回身份。
type ShadowBakeReceipt struct {
	Width, Height int
	// 投影的dshd摆放数与因模型未就绪跳过的摆放数。
	Casters, Skipped int
	// 烘焙后有影子的像素：合计、地形遮挡、只由装饰物投影得到。
	Shadowed, Terrain, Doodad int
	// 与烘焙前SHD逐字节不同的像素数。
	Changed int
}

// ShadowCell是war3map.shd的一个像素净变化；序号为行主序（行0在南）。
type ShadowCell struct {
	Index         uint32
	Before, After byte
}

// shadowState只在首次烘焙后存在：current为当前作者SHD，saved为最近一次保存（或原包）内容。
type shadowState struct {
	current, saved []byte
	diff           int
}

func (d *Document) shadowSize() (int, int) {
	return int(d.terrain.Width-1) * 4, int(d.terrain.Height-1) * 4
}

// shadowBase返回当前作者SHD的独占副本：已烘焙取current，否则取原包（含重排替换）成员，缺失时为全零。
func (d *Document) shadowBase() ([]byte, error) {
	if d.shadow != nil {
		return bytes.Clone(d.shadow.current), nil
	}
	w, h := d.shadowSize()
	raw, err := d.ReadOriginalMember("war3map.shd")
	if errors.Is(err, ErrMemberNotFound) {
		return make([]byte, w*h), nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) != w*h {
		return nil, fmt.Errorf("%w：原SHD尺寸%d与地形%d×%d不符", ErrUnsupported, len(raw), w, h)
	}
	return raw, nil
}

// bakeShadow只读当前作者正文，返回新SHD（0x00/0xFF）与回执，不改文档。
func (d *Document) bakeShadow(lookup ShadowCasterLookup) ([]byte, ShadowBakeReceipt, error) {
	gw, gh := int(d.terrain.Width), int(d.terrain.Height)
	w, h := d.shadowSize()
	r := ShadowBakeReceipt{Width: w, Height: h}
	z := make([]float64, gw*gh)
	for i := range z {
		p, err := d.pointKnown(i)
		if err != nil {
			return nil, r, err
		}
		// 与w3e.VisualHeight同式：(低14位-0x2000+(层-2)*0x200)/4。
		z[i] = float64(int(uint16(p[0])|uint16(p[1])<<8)&0x3fff-0x2000+(int(p[6]&15)-2)*512) / 4
	}
	// x、y为SHD像素坐标（每格4像素），越界钳到边缘格。
	ground := func(x, y float64) float64 {
		fx, fy := x/4, y/4
		ix, iy := min(max(int(math.Floor(fx)), 0), gw-2), min(max(int(math.Floor(fy)), 0), gh-2)
		tx, ty := fx-float64(ix), fy-float64(iy)
		i := iy*gw + ix
		return z[i]*(1-tx)*(1-ty) + z[i+1]*tx*(1-ty) + z[i+gw]*(1-tx)*ty + z[i+gw+1]*tx*ty
	}
	out := make([]byte, w*h)
	// 光自西南来：每像素的地平线高度由西南邻像素递推，并补本段内两点，等价于逐像素向光步进求遮挡。
	prev, horizon := make([]float64, w), make([]float64, w)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := math.Inf(-1)
			if x > 0 && y > 0 {
				v = max(prev[x-1]-shadowRise*shadowStep,
					ground(float64(x)-0.5, float64(y)-0.5)-shadowRise*shadowStep/2,
					ground(float64(x)-1, float64(y)-1)-shadowRise*shadowStep)
			}
			horizon[x] = v
			if v > ground(float64(x), float64(y))+1 {
				out[y*w+x] = 0xff
				r.Terrain++
			}
		}
		prev, horizon = horizon, prev
	}
	// 装饰物：高度H的点沿光向向东北移H/tan，投到摆放处地面；三角覆盖像素中心即有影子。
	// 不设离地高度下限、不排除半透明/叠加geoset：二者在七张原图与DotA上都降低与WE所存SHD的一致率。
	shift := 1 / shadowRise / math.Sqrt2
	type casterKey struct {
		id        [4]byte
		variation int32
	}
	type casterValue struct {
		caster   *ShadowCaster
		eligible bool
	}
	cache := map[casterKey]casterValue{}
	var pts [][2]float64
	cx, cy := float64(d.terrain.CenterX), float64(d.terrain.CenterY)
	for _, slot := range d.orderedSlots() {
		p := slot.placement
		k := casterKey{p.TypeID, p.Variation}
		v, ok := cache[k]
		if !ok {
			v.caster, v.eligible = lookup(p.TypeID, p.Variation)
			cache[k] = v
		}
		if !v.eligible {
			continue
		}
		if v.caster == nil {
			r.Skipped++
			continue
		}
		r.Casters++
		c := v.caster
		sn, cs := math.Sincos(float64(p.RuntimeAngle))
		ds := float64(c.DefinitionScale)
		sx, sy, sz := float64(p.Scale[0])*ds, float64(p.Scale[1])*ds, float64(p.Scale[2])*ds
		px, py := float64(p.Position[0]), float64(p.Position[1])
		// 固定Z（flags&4）对象按文件Z离地，其余贴地。
		lift := 0.0
		if p.Flags&4 != 0 {
			lift = float64(p.Position[2]) - ground((px-cx)/32, (py-cy)/32)
		}
		pts = pts[:0]
		for i := 0; i+2 < len(c.Vertices); i += 3 {
			mx, my, mz := float64(c.Vertices[i]), float64(c.Vertices[i+1]), float64(c.Vertices[i+2])
			// 与ObjectFor同序：先绕Z转，再沿世界轴缩放。
			wx, wy := sx*(cs*mx-sn*my)+px, sy*(sn*mx+cs*my)+py
			o := max(0, sz*mz+lift) * shift
			pts = append(pts, [2]float64{(wx+o-cx)/32 - 0.5, (wy+o-cy)/32 - 0.5})
		}
		for i := 0; i+2 < len(c.Triangles); i += 3 {
			a, b, e := pts[c.Triangles[i]], pts[c.Triangles[i+1]], pts[c.Triangles[i+2]]
			area := (b[0]-a[0])*(e[1]-a[1]) - (b[1]-a[1])*(e[0]-a[0])
			if area == 0 {
				continue
			}
			x0, x1 := max(0, int(math.Ceil(min(a[0], b[0], e[0])))), min(w-1, int(math.Floor(max(a[0], b[0], e[0]))))
			y0, y1 := max(0, int(math.Ceil(min(a[1], b[1], e[1])))), min(h-1, int(math.Floor(max(a[1], b[1], e[1]))))
			for y := y0; y <= y1; y++ {
				qy := float64(y)
				for x := x0; x <= x1; x++ {
					qx := float64(x)
					e0 := (b[0]-a[0])*(qy-a[1]) - (b[1]-a[1])*(qx-a[0])
					e1 := (e[0]-b[0])*(qy-b[1]) - (e[1]-b[1])*(qx-b[0])
					e2 := (a[0]-e[0])*(qy-e[1]) - (a[1]-e[1])*(qx-e[0])
					if area < 0 {
						e0, e1, e2 = -e0, -e1, -e2
					}
					if e0 >= 0 && e1 >= 0 && e2 >= 0 && out[y*w+x] == 0 {
						out[y*w+x] = 0xff
						r.Doodad++
					}
				}
			}
		}
	}
	r.Shadowed = r.Terrain + r.Doodad
	return out, r, nil
}

// ApplyShadowBake按当前地形与全部DOO重算整张SHD；逐字节相同则Noop，否则一条历史、Dirty，保存写war3map.shd。
// lookup由宿主按已准备模型提供，烘焙在文档写锁内只读当前作者正文。
func (d *Document) ApplyShadowBake(meta Meta, lookup ShadowCasterLookup) (result ChangeSet, receipt ShadowBakeReceipt, err error) {
	if err = d.lockWrite(); err != nil {
		return ChangeSet{}, ShadowBakeReceipt{}, err
	}
	defer d.unlockWrite()
	d.resetNativeCandidate()
	defer d.resetNativeCandidate()
	f, err := brushFingerprint(meta, 'w', nil)
	if err != nil {
		return ChangeSet{}, ShadowBakeReceipt{}, err
	}
	result, f, replayed, err := d.beginFingerprint(meta, f)
	if err != nil || replayed {
		return result, ShadowBakeReceipt{}, err
	}
	if d.stroke != nil {
		return ChangeSet{}, ShadowBakeReceipt{}, ErrStrokeActive
	}
	before, err := d.shadowBase()
	if err != nil {
		return ChangeSet{}, ShadowBakeReceipt{}, err
	}
	after, receipt, err := d.bakeShadow(lookup)
	if err != nil {
		return ChangeSet{}, ShadowBakeReceipt{}, err
	}
	var cells []ShadowCell
	for i := range after {
		if after[i] != before[i] {
			cells = append(cells, ShadowCell{Index: uint32(i), Before: before[i], After: after[i]})
		}
	}
	receipt.Changed = len(cells)
	hb, err := d.beginHistoryBudget(meta, HistoryBudgetApply, "", 0)
	if err != nil {
		return ChangeSet{}, ShadowBakeReceipt{}, err
	}
	defer hb.close()
	if len(cells) == 0 {
		if err = hb.projectUnchanged(nil); err != nil {
			return ChangeSet{}, ShadowBakeReceipt{}, err
		}
		if err = hb.admitFinal(); err != nil {
			return ChangeSet{}, ShadowBakeReceipt{}, err
		}
		hb.commit()
		result.Noop = true
		d.remember(result, f)
		return result, receipt, nil
	}
	if d.revision == math.MaxUint64 {
		return ChangeSet{}, ShadowBakeReceipt{}, fmt.Errorf("%w：文档版本耗尽", ErrInvalidEdit)
	}
	terrain, err := d.planTerrain(meta, nil, true, nil, 0)
	if err != nil {
		return ChangeSet{}, ShadowBakeReceipt{}, err
	}
	stored, err := historyClone(hb, cells)
	if err != nil {
		return ChangeSet{}, ShadowBakeReceipt{}, err
	}
	entry := historyEntry{shadow: stored, cost: historyEntryBaseCost + int64(len(stored))*int64(unsafe.Sizeof(ShadowCell{}))}
	retained := d.historyUsed
	for _, old := range d.history[d.cursor:] {
		retained -= old.cost
	}
	if entry.cost > d.historyLimit-retained {
		return ChangeSet{}, ShadowBakeReceipt{}, fmt.Errorf("%w：影子烘焙改%d像素需%d字节，历史上限%d、已用%d", ErrHistoryBudget, len(cells), entry.cost, d.historyLimit, retained)
	}
	historyPlan, err := hb.appendPlan(entry)
	if err != nil {
		return ChangeSet{}, ShadowBakeReceipt{}, err
	}
	if err = hb.project(historyPlan.view(d), terrain, true); err != nil {
		return ChangeSet{}, ShadowBakeReceipt{}, err
	}
	if err = d.checkPoliciesTerrain(nil, nil, nil, nil, nil, terrain); err != nil {
		return ChangeSet{}, ShadowBakeReceipt{}, err
	}
	if err = hb.admitFinal(); err != nil {
		return ChangeSet{}, ShadowBakeReceipt{}, err
	}
	// 从这里起没有可失败步骤；首次烘焙时saved即烘焙前内容（原包或重排替换成员）。
	if d.shadow == nil {
		d.shadow = &shadowState{current: before, saved: bytes.Clone(before)}
	}
	d.dropRedo()
	d.retainHistory(entry)
	result.Shadow = d.setShadowCells(stored, true)
	d.installTerrain(terrain)
	historyPlan.install(d)
	d.cursor++
	d.historyUsed += entry.cost
	d.revision++
	hb.commit()
	result.Revision, result.Terrain = d.revision, terrain
	d.remember(result, f)
	d.publishState()
	return result, receipt, nil
}

// setShadowCells按方向写入净变化并维护与saved的差异计数，返回调用方独占的目标方向副本。
func (d *Document) setShadowCells(cells []ShadowCell, redo bool) []ShadowCell {
	s := d.shadow
	out := make([]ShadowCell, len(cells))
	for i, c := range cells {
		if !redo {
			c.Before, c.After = c.After, c.Before
		}
		saved := s.saved[c.Index]
		if s.current[c.Index] != saved {
			s.diff--
		}
		if c.After != saved {
			s.diff++
		}
		s.current[c.Index] = c.After
		out[i] = c
	}
	return out
}

func (d *Document) shadowDirty() bool { return d.shadow != nil && d.shadow.diff != 0 }

// serializeShadow在当前SHD与原包（含重排替换）成员不同时写war3map.shd；原缺失按全零比较。
func (d *Document) serializeShadow(out *saveData) error {
	if d.shadow == nil {
		return nil
	}
	body := bytes.Clone(d.shadow.current)
	out.savedShadow = body
	raw, err := d.ReadOriginalMember("war3map.shd")
	if errors.Is(err, ErrMemberNotFound) {
		raw = make([]byte, len(body))
	} else if err != nil {
		return err
	}
	if !bytes.Equal(body, raw) {
		out.writes["war3map.shd"], out.expected["war3map.shd"] = body, body
	}
	return nil
}

// BakedShadow返回本文档显式烘焙后的当前SHD副本；从未烘焙返回false，调用方沿原包成员。
func (d *Document) BakedShadow() ([]byte, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.shadow == nil {
		return nil, false
	}
	return bytes.Clone(d.shadow.current), true
}

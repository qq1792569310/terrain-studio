package editdoc

import (
	"errors"
	"fmt"
	"math"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

// TerrainGlobalOp 是全图／矩形高度工具（R90 E24）；只改高度低14位，层、坡道、水、荒芜与纹理不动。
type TerrainGlobalOp string

const (
	TerrainGlobalSmooth    TerrainGlobalOp = "smooth"
	TerrainGlobalRandomize TerrainGlobalOp = "randomize"
	TerrainGlobalOffset    TerrainGlobalOp = "offset"
)

// TerrainGlobalEdit 一条命令作用于整图或闭矩形点域，一条历史。
// Rect为点坐标[x0,y0,x1,y1]，省略为整图；Passes仅smooth（1..64，省略为1），Shift选反向平滑权；
// Amplitude仅randomize（世界高度，0..1024，省略为64即原Noise幅度）；Offset仅offset（世界高度，非零，|v|<=4096）。
type TerrainGlobalEdit struct {
	Op        TerrainGlobalOp
	Rect      *[4]int `json:"Rect,omitempty"`
	Passes    int     `json:"Passes,omitempty"`
	Amplitude float32 `json:"Amplitude,omitempty"`
	Offset    float32 `json:"Offset,omitempty"`
	Shift     bool    `json:"Shift,omitempty"`
}

// TerrainGlobalReceipt 报告实际作用域；Skipped为笔刷门不放行而保持原值的点数，重放时只回身份。
type TerrainGlobalReceipt struct {
	Op                         TerrainGlobalOp
	Rect                       [4]int
	Passes                     int
	Selected, Changed, Skipped int
}

// TerrainHeightGate 由宿主按笔刷同一静态高度资格逐点放行；返回与输入等长的放行表。
type TerrainHeightGate func([]cliff.PointID) ([]bool, error)

func (d *Document) terrainGlobalRect(e TerrainGlobalEdit) ([4]int, error) {
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	r := [4]int{0, 0, w - 1, h - 1}
	if e.Rect != nil {
		r = *e.Rect
	}
	if r[0] < 0 || r[1] < 0 || r[2] < r[0] || r[3] < r[1] || r[2] >= w || r[3] >= h {
		return r, fmt.Errorf("%w：全图工具矩形超出地形", ErrInvalidEdit)
	}
	valid := false
	switch e.Op {
	case TerrainGlobalSmooth:
		valid = e.Passes >= 0 && e.Passes <= 64 && e.Amplitude == 0 && e.Offset == 0
	case TerrainGlobalRandomize:
		valid = e.Passes == 0 && e.Amplitude >= 0 && e.Amplitude <= 1024 && e.Offset == 0 && !e.Shift
	case TerrainGlobalOffset:
		valid = e.Passes == 0 && e.Amplitude == 0 && e.Offset != 0 && e.Offset >= -4096 && e.Offset <= 4096 && !e.Shift
	}
	if !valid {
		return r, fmt.Errorf("%w：全图工具Op或参数无效", ErrInvalidEdit)
	}
	return r, nil
}

// planTerrainGlobal 按笔刷一次stamp的语义处理整块：先冻结整轮输入再统一写回，
// 然后对矩形覆盖的块做同一松弛（坡度、高度上下界与水限）；frozen点保持原值。
func (d *Document) planTerrainGlobal(e TerrainGlobalEdit, r [4]int, noise []float64, frozen map[int]bool) ([]TerrainPointChange, error) {
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	p := pointPlan{d: d, values: make(map[int][7]byte), frozen: frozen}
	// 笔刷松弛入口取每点±1探针所在块；矩形连续，块域即两端探针块之间。
	var chunks [][2]int
	for cx := min(max(0, (r[0]-1)/4), (w-2)/4); cx <= min(r[2]/4, (w-2)/4); cx++ {
		for cy := min(max(0, (r[1]-1)/4), (h-2)/4); cy <= min(r[3]/4, (h-2)/4); cy++ {
			chunks = append(chunks, [2]int{cx, cy})
		}
	}
	weights := d.brushRules.SmoothNormal
	if e.Shift {
		weights = d.brushRules.SmoothReverse
	}
	passes := 1
	if e.Op == TerrainGlobalSmooth && e.Passes > 0 {
		passes = e.Passes
	}
	next := make([]float64, 0, (r[2]-r[0]+1)*(r[3]-r[1]+1))
	for pass := 0; pass < passes; pass++ {
		next = next[:0]
		for x := r[0]; x <= r[2]; x++ {
			for y := r[1]; y <= r[3]; y++ {
				switch e.Op {
				case TerrainGlobalSmooth:
					v, err := p.smoothHeight(x, y, weights)
					if err != nil {
						return nil, err
					}
					next = append(next, float64(v))
				case TerrainGlobalRandomize:
					next = append(next, rawHeight(p.point(y*w+x))+noise[len(next)])
				case TerrainGlobalOffset:
					next = append(next, rawHeight(p.point(y*w+x))+float64(e.Offset))
				}
			}
		}
		i := 0
		for x := r[0]; x <= r[2]; x++ {
			for y := r[1]; y <= r[3]; y++ {
				// 只钳到可表示的低14位；规则高度上下界由松弛按层处理。
				if _, err := p.setHeight(y*w+x, min(max(next[i], -2048), 2047.75)); err != nil {
					return nil, err
				}
				i++
			}
		}
		if err := p.relax(chunks); err != nil {
			return nil, err
		}
	}
	changes := p.changes()
	return changes, p.err
}

// ApplyTerrainGlobal 以一条命令一条历史执行全图／矩形高度工具。gate不放行的净变化点冻结为原值并计入Skipped，
// 冻结后整笔重算（松弛波及点同样过门），直至净变化全部放行；其余作者门、预算与政策沿笔刷高度链。
func (d *Document) ApplyTerrainGlobal(meta Meta, edit TerrainGlobalEdit, gate TerrainHeightGate) (result ChangeSet, receipt TerrainGlobalReceipt, err error) {
	if err = d.lockWrite(); err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	defer d.unlockWrite()
	d.resetNativeCandidate()
	defer d.resetNativeCandidate()
	selected, changed := 0, 0
	defer func() {
		if errors.Is(err, ErrHistoryBudget) {
			err = fmt.Errorf("%w：全图工具作用%d点、净变化%d点，超出历史或地形工作区预算，可用Rect分块", err, selected, changed)
		}
	}()
	f, err := brushFingerprint(meta, 'g', edit)
	if err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	result, f, replayed, err := d.beginFingerprint(meta, f)
	if err != nil || replayed {
		return result, TerrainGlobalReceipt{Op: edit.Op}, err
	}
	if d.stroke != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, ErrStrokeActive
	}
	if d.brushRules == nil || d.terrainPolicy == nil || d.terrain.Width < 2 || d.terrain.Height < 2 {
		return ChangeSet{}, TerrainGlobalReceipt{}, fmt.Errorf("%w：笔刷配置或能力清单未就绪", ErrUnsupported)
	}
	r, err := d.terrainGlobalRect(edit)
	if err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	hb, err := d.beginHistoryBudget(meta, HistoryBudgetApply, "", 0)
	if err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	defer hb.close()
	receipt = TerrainGlobalReceipt{Op: edit.Op, Rect: r, Selected: (r[2] - r[0] + 1) * (r[3] - r[1] + 1)}
	selected = receipt.Selected
	if edit.Op == TerrainGlobalSmooth {
		receipt.Passes = max(1, edit.Passes)
	}
	var random *kkwerand.Transaction
	var noise []float64
	if edit.Op == TerrainGlobalRandomize {
		if random, err = d.random.Begin(); err != nil {
			return ChangeSet{}, TerrainGlobalReceipt{}, fmt.Errorf("%w：%w", ErrUnsupported, err)
		}
		defer random.Abort()
		amplitude := float64(edit.Amplitude)
		if amplitude == 0 {
			amplitude = 64
		}
		// 每点先按X外Y内抽一次原Noise档位；冻结重算复用同一组抽样，不因跳过点改变其余点的随机值。
		noise = make([]float64, 0, receipt.Selected)
		for x := r[0]; x <= r[2]; x++ {
			for y := r[1]; y <= r[3]; y++ {
				v, e := noiseHeight(random, 0)
				if e != nil {
					return ChangeSet{}, TerrainGlobalReceipt{}, e
				}
				noise = append(noise, v*amplitude/64)
			}
		}
	}
	frozen := map[int]bool{}
	var points []TerrainPointChange
	for {
		d.resetNativeCandidate()
		if points, err = d.planTerrainGlobal(edit, r, noise, frozen); err != nil {
			return ChangeSet{}, TerrainGlobalReceipt{}, err
		}
		if gate == nil || len(points) == 0 {
			break
		}
		ids := make([]cliff.PointID, len(points))
		for i, c := range points {
			ids[i] = cliff.PointID(c.Y*int(d.terrain.Width) + c.X)
		}
		allowed, e := gate(ids)
		if e != nil {
			return ChangeSet{}, TerrainGlobalReceipt{}, e
		}
		added := false
		for i, ok := range allowed {
			if !ok && !frozen[int(ids[i])] {
				frozen[int(ids[i])] = true
				added = true
			}
		}
		if !added {
			// 已冻结点仍出现在净变化里（Native别名目标）时不再收敛，交最终政策给出原因。
			break
		}
	}
	changed = len(points)
	receipt.Changed, receipt.Skipped = len(points), len(frozen)
	if len(points) == 0 {
		if err = hb.projectUnchanged(nil); err != nil {
			return ChangeSet{}, TerrainGlobalReceipt{}, err
		}
		if err = hb.admitFinal(); err != nil {
			return ChangeSet{}, TerrainGlobalReceipt{}, err
		}
		hb.commit()
		random.Commit()
		result.Noop = true
		d.remember(result, f)
		return result, receipt, nil
	}
	native, err := d.nativeDelta(points)
	if err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	follow, err := d.planGroundFollow(points, native.After(), nil)
	if err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	dirty := d.dirtyChunks(points)
	// 全图预算独立于笔刷/Edit：仅本次planTerrain按GlobalChangeUpperBytes报价（R97）。
	d.terrainGlobal = true
	terrain, err := d.planTerrain(meta, points, true, nil, random.Draws())
	d.terrainGlobal = false
	if err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	// 与正向高度笔刷相同：不主动刷新地形寻路；Z跟随不重挂footprint，不进寻路事件。
	pathing, err := d.planPathingWorkWithHeightAuthor(points, nil, nil, nil, nil, nil, true)
	if err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	if err = d.bindTerrainPathing(terrain, pathing, nil); err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	if d.revision == math.MaxUint64 {
		return ChangeSet{}, TerrainGlobalReceipt{}, fmt.Errorf("%w：文档版本耗尽", ErrInvalidEdit)
	}
	n, err := historyMul(uint64(cap(points)), uint64(unsafe.Sizeof(TerrainPointChange{})))
	if err == nil {
		err = hb.hold(n)
	}
	if err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	updated, err := historyClone(hb, follow)
	if err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	entry := historyEntry{points: points, updated: updated, terrainSource: TerrainHistoryHeightMaterial, global: true}
	if native != nil {
		if entry.native, err = historyClone(hb, native.writes); err != nil {
			return ChangeSet{}, TerrainGlobalReceipt{}, err
		}
	}
	if entry.cost, err = historyQuotaCost(len(points), 0, len(follow), 0, len(entry.native)); err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	retained := d.historyUsed
	for _, old := range d.history[d.cursor:] {
		retained -= old.cost
	}
	if entry.cost > d.historyLimit-retained {
		return ChangeSet{}, TerrainGlobalReceipt{}, fmt.Errorf("%w：本项需%d字节，历史上限%d、已用%d", ErrHistoryBudget, entry.cost, d.historyLimit, retained)
	}
	historyPlan, err := hb.appendPlan(entry)
	if err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	if err = hb.project(historyPlan.view(d), terrain, true); err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	if err = d.checkPoliciesTerrain(points, dirty, nil, nil, nil, terrain); err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	if err = hb.admitFinal(); err != nil {
		return ChangeSet{}, TerrainGlobalReceipt{}, err
	}
	// 从这里起没有可失败步骤。
	events := groundFollowEvents(nil, follow)
	d.dropRedo()
	d.retainHistory(entry)
	d.applyPlacementEvents(events, follow)
	for _, change := range points {
		d.setPoint(change)
	}
	d.installPathing(pathing)
	d.installTerrain(terrain)
	if native != nil {
		d.nativePoints = native.after
		result.Native = native
	}
	historyPlan.install(d)
	d.cursor++
	d.historyUsed += entry.cost
	d.revision++
	hb.commit()
	random.Commit()
	result.Revision = d.revision
	result.Points = append([]TerrainPointChange(nil), points...)
	result.Updated, result.PlacementEvents = follow, events
	result.DirtyChunks, result.Terrain = dirty, terrain
	if pathing != nil {
		result.Pathing = pathing.changes()
	}
	d.remember(result, f)
	d.publishState()
	return result, receipt, nil
}

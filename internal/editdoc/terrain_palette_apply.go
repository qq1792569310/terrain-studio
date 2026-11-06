package editdoc

import (
	"crypto/sha256"
	"fmt"
	"math"
	"slices"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

// ApplyTerrainPalette执行一条地面/崖表操作并封一项历史；点重映射走既有局部作者patch。
func (d *Document) ApplyTerrainPalette(meta Meta, edit TerrainPaletteEdit) (ChangeSet, error) {
	if err := d.lockWrite(); err != nil {
		return ChangeSet{}, err
	}
	defer d.unlockWrite()
	d.resetNativeCandidate()
	d.pendingCliff = TerrainCliffPaletteDelta{}
	defer func() { d.resetNativeCandidate(); d.pendingCliff = TerrainCliffPaletteDelta{}; d.specialPending = nil }()
	f, err := brushFingerprint(meta, 'p', edit)
	if err != nil {
		return ChangeSet{}, err
	}
	result, f, replayed, err := d.beginFingerprint(meta, f)
	if err != nil || replayed {
		return result, err
	}
	if d.stroke != nil {
		return ChangeSet{}, ErrStrokeActive
	}
	if err = ValidateTerrainPaletteEdit(&edit); err != nil {
		return ChangeSet{}, err
	}
	r := d.terrainRuntime
	if r == nil || r.materials == nil || !r.surface.Scheduled() || d.pathing == nil {
		return ChangeSet{}, fmt.Errorf("%w：修改地形设置需要完整材质universe与调度地形", ErrUnsupported)
	}
	if edit.Cliff != nil {
		return d.applyCliffPalette(meta, result, f, edit)
	}
	op := edit.Ground
	var id [4]byte
	if op.GroundID != nil {
		id = *op.GroundID
	}
	before := append([][4]byte(nil), d.terrain.GroundIDs...)
	if op.Op != "remove" {
		if _, ok := r.materials.Rule(id); !ok || RampGroundReserved(id) {
			return ChangeSet{}, fmt.Errorf("%w：%s不是Terrain.slk/材质universe内的真实地面", ErrUnsupported, id)
		}
	}
	after, remap, err := paletteRewrite(before, op, id, 16)
	if err != nil {
		return ChangeSet{}, err
	}
	if op.Op == "remove" {
		// universe外的保留行无点引用，不能成为删除行引用的去处。
		if _, ok := r.materials.Rule(before[*op.Replacement]); !ok {
			return ChangeSet{}, fmt.Errorf("%w：Replacement第%d项%s不是材质universe内的真实地面", ErrUnsupported, *op.Replacement, before[*op.Replacement])
		}
	}
	if op.Op != "add" {
		if locked := r.surface.TopologyCatalog().CliffGroundTiles(); locked[cliff.FourCC(before[*op.Index])] {
			return ChangeSet{}, fmt.Errorf("%w：%s是当前崖型的GroundTile/UpperTile，不能替换或删除", ErrUnsupported, before[*op.Index])
		}
	}
	points, err := d.remapPalettePoints(func(v [7]byte) [7]byte { v[4] = v[4]&0xf0 | remap(v[4]&15); return v })
	if err != nil {
		return ChangeSet{}, err
	}
	h := &terrainPaletteHistory{beforeGround: before, afterGround: after}
	return d.commitTerrainPalette(meta, result, f, points, d.paletteWork(after, points), h, TerrainHistoryHeightMaterial)
}

// remapPalettePoints按当前作者点逐点重映射，只返回净变化。
func (d *Document) remapPalettePoints(fn func([7]byte) [7]byte) ([]TerrainPointChange, error) {
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	var out []TerrainPointChange
	for i := 0; i < w*h; i++ {
		v, e := d.pointKnown(i)
		if e != nil {
			return nil, e
		}
		if n := fn(v); n != v {
			out = append(out, TerrainPointChange{X: i % w, Y: i / w, Before: v, After: n})
		}
	}
	return out, nil
}

// paletteWork：整表改写只标display/pathing待办，不在作者事务内重算全图display。
func (d *Document) paletteWork(ids [][4]byte, points []TerrainPointChange) *cliff.TopologyWork {
	w := &cliff.TopologyWork{PaletteRewrite: true, Material: true, GroundIDs: make([]cliff.FourCC, len(ids))}
	for i, id := range ids {
		w.GroundIDs[i] = cliff.FourCC(id)
	}
	h := sha256.New()
	h.Write([]byte("V3/TerrainPalette/1"))
	for _, id := range ids {
		h.Write(id[:])
	}
	k := terrainTrace(toCliffChanges(points, int(d.terrain.Width)), TerrainPlanHeightMaterial)
	h.Write(k[:])
	copy(w.TraceKey[:], h.Sum(nil))
	return w
}

// commitTerrainPalette沿Apply的预算/政策/安装次序；表头、点和派生同一事务提交。
func (d *Document) commitTerrainPalette(meta Meta, result ChangeSet, f [32]byte, points []TerrainPointChange, work *cliff.TopologyWork, h *terrainPaletteHistory, source TerrainHistorySource) (ChangeSet, error) {
	hb, err := d.beginHistoryBudget(meta, HistoryBudgetApply, "", 0)
	if err != nil {
		return ChangeSet{}, err
	}
	defer hb.close()
	terrain, err := d.planTerrain(meta, points, true, work, 0)
	if err != nil {
		return ChangeSet{}, err
	}
	if h.afterCliff != nil && len(terrain.palette.Appended) != 0 {
		// 崖表操作并入的display地面行追加与本命令同一历史项；Undo时地面表一并恢复。
		h.beforeGround, h.afterGround = append([][4]byte(nil), d.terrain.GroundIDs...), append([][4]byte(nil), terrain.palette.AfterGroundIDs...)
	}
	pathing, err := d.planPathingWork(points, nil, nil, nil, nil, work)
	if err != nil {
		return ChangeSet{}, err
	}
	if err = d.bindTerrainPathing(terrain, pathing, work); err != nil {
		return ChangeSet{}, err
	}
	if d.revision == math.MaxUint64 {
		return ChangeSet{}, fmt.Errorf("%w：文档版本耗尽", ErrInvalidEdit)
	}
	stored, err := historyClone(hb, points)
	if err != nil {
		return ChangeSet{}, err
	}
	if err = hb.hold(paletteHistoryBytes(h)); err != nil {
		return ChangeSet{}, err
	}
	quota, err := historyQuotaCost(len(points), 0, 0, 0, 0)
	if err != nil {
		return ChangeSet{}, err
	}
	entry := historyEntry{points: stored, palette: h, cost: quota + int64(paletteHistoryBytes(h)), terrainSource: source}
	retained := d.historyUsed
	for _, old := range d.history[d.cursor:] {
		retained -= old.cost
	}
	if entry.cost > d.historyLimit-retained {
		return ChangeSet{}, ErrHistoryBudget
	}
	dirty := d.dirtyChunks(points)
	plan, err := hb.appendPlan(entry)
	if err != nil {
		return ChangeSet{}, err
	}
	if err = hb.project(plan.view(d), terrain, true); err != nil {
		return ChangeSet{}, err
	}
	if err = d.checkPoliciesTerrain(points, dirty, nil, nil, nil, terrain); err != nil {
		return ChangeSet{}, err
	}
	if err = hb.admitFinal(); err != nil {
		return ChangeSet{}, err
	}
	// 从这里起没有可失败步骤。
	d.dropRedo()
	d.retainHistory(entry)
	for _, change := range points {
		d.setPoint(change)
	}
	d.installPathing(pathing)
	d.installTerrain(terrain)
	plan.install(d)
	d.cursor++
	d.historyUsed += entry.cost
	d.revision++
	hb.commit()
	result.Revision = d.revision
	result.Points, result.DirtyChunks, result.Terrain = points, dirty, terrain
	if pathing != nil {
		result.Pathing = pathing.changes()
	}
	d.remember(result, f)
	d.publishState()
	return result, nil
}

func paletteHistoryBytes(h *terrainPaletteHistory) uint64 {
	if h == nil {
		return 0
	}
	return uint64(unsafe.Sizeof(*h)) + 4*uint64(cap(h.beforeGround)+cap(h.afterGround)+cap(h.beforeCliff)+cap(h.afterCliff)) + h.catalogBytes
}

// texturePaletteCost是纹理笔画自动追加在EndBrush封存的表头历史配额；n为追加前表长。
func texturePaletteCost(n int) int64 {
	return int64(unsafe.Sizeof(terrainPaletteHistory{})) + 4*int64(2*n+1)
}

func (v *historyInventory) palette(h *terrainPaletteHistory) error {
	if h == nil {
		return nil
	}
	if e := v.region(unsafe.Pointer(h), 1, uint64(unsafe.Sizeof(*h)), 15); e != nil {
		return e
	}
	for _, s := range [][][4]byte{h.beforeGround, h.afterGround, h.beforeCliff, h.afterCliff} {
		if e := historySlice(v, s, 16); e != nil {
			return e
		}
	}
	return nil
}

// paletteHistoryWork把地面表恢复为历史目标表；维护期间由display追加、目标未含的尾项保留在后。
func (d *Document) paletteHistoryWork(h *terrainPaletteHistory, redo bool, points []TerrainPointChange) (*cliff.TopologyWork, error) {
	if h.afterCliff != nil {
		return d.cliffHistoryWork(h, redo, points)
	}
	target, err := d.groundHistoryTarget(h, redo)
	if err != nil {
		return nil, err
	}
	return d.paletteWork(target, points), nil
}

// groundHistoryTarget：当前表须以历史另一侧为前缀；目标为历史目标表加其后display追加、目标未含的尾项。
func (d *Document) groundHistoryTarget(h *terrainPaletteHistory, redo bool) ([][4]byte, error) {
	from, to := h.afterGround, h.beforeGround
	if redo {
		from, to = h.beforeGround, h.afterGround
	}
	current := d.terrain.GroundIDs
	if len(current) < len(from) || !sameGroundIDs(current[:len(from)], from) {
		return nil, fmt.Errorf("%w：历史地面表状态不匹配", ErrInvalidEdit)
	}
	target := append([][4]byte(nil), to...)
	for _, id := range current[len(from):] {
		found := false
		for _, v := range target {
			found = found || v == id
		}
		if !found {
			target = append(target, id)
		}
	}
	return target, nil
}

// palettePathing补建只因表行规则变化（点字节未变）而改变寻路的块；点净变化块已由常规路径重建。
func (d *Document) palettePathing(p *pathingPlan, points []TerrainPointChange, palette [][4]byte) (*pathingPlan, error) {
	type rule struct{ valid, walk, fly, build bool }
	at := func(ids [][4]byte, n byte) rule {
		if int(n) >= len(ids) {
			return rule{}
		}
		g := d.pathing.ground[ids[n]]
		return rule{true, g.Walkable != 0, g.Flyable != 0, g.Buildable != 0}
	}
	var diff [16]bool
	differs := false
	for n := byte(0); n < 16; n++ {
		diff[n] = at(d.terrain.GroundIDs, n) != at(palette, n)
		differs = differs || diff[n]
	}
	if !differs {
		return p, nil
	}
	w, h := int(d.terrain.Width), int(d.terrain.Height)
	changed := make(map[int]bool, len(points))
	for _, c := range points {
		changed[c.Y*w+c.X] = true
	}
	var targets []TerrainPointChange
	for i := 0; i < w*h; i++ {
		if changed[i] {
			continue
		}
		v, e := d.pointKnown(i)
		if e != nil {
			return nil, e
		}
		if diff[v[4]&15] {
			targets = append(targets, TerrainPointChange{X: i % w, Y: i / w, Before: v, After: v})
		}
	}
	if len(targets) == 0 {
		return p, nil
	}
	if p == nil {
		p = newPathingPlan(d.pathing, max(1, int(min(d.historyLimit/16, 1<<20))))
	}
	p.palette, p.touched = palette, true
	view := pointPlan{d: d, native: d.pendingNative, values: make(map[int][7]byte, len(points))}
	for _, c := range points {
		view.values[c.Y*w+c.X] = c.After
	}
	return p, p.rebuildTerrain(&view, targets)
}

// paletteRewriteDelta证明整表改写后的每行都是同universe真实材质；不冒前缀追加或Grant。
// 改写前表里已有的universe外ID（原图无点引用的未知行）原样保留，不参与材质校验。
func (d *Document) paletteRewriteDelta(before, after *cliff.State) (TerrainPaletteDelta, error) {
	u := d.terrainRuntime.materials
	ids := after.GroundIDs()
	kept := before.GroundIDs()
	delta := TerrainPaletteDelta{UniverseKey: u.info.Key, BeforePaletteKey: before.PaletteKey(), AfterPaletteKey: after.PaletteKey(), BeforeCount: before.RuntimeGroundCount(), AfterGroundIDs: make([][4]byte, len(ids)), Rewrite: true}
	for i, id := range ids {
		if _, ok := u.Rule([4]byte(id)); !ok && !slices.Contains(kept, id) {
			return delta, ErrInvalidEdit
		}
		delta.AfterGroundIDs[i] = [4]byte(id)
	}
	return delta, nil
}

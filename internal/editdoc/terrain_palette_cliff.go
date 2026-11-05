package editdoc

import (
	"crypto/sha256"
	"fmt"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 崖型下标为raw[6]高4位，15为哨兵；表最多15项。
const cliffPaletteLimit = 15

// TerrainCliffPaletteTarget按崖表操作给出新头；worker据此预编目录，Doc按同一规则复核。
func TerrainCliffPaletteTarget(current [][4]byte, op *TerrainPaletteOp) ([][4]byte, error) {
	if op == nil {
		return nil, ErrInvalidEdit
	}
	var id [4]byte
	if op.CliffID != nil {
		id = *op.CliffID
	}
	after, _, err := paletteRewrite(current, op, id, cliffPaletteLimit)
	return after, err
}

func cliffFourCCs(ids [][4]byte) []cliff.FourCC {
	out := make([]cliff.FourCC, len(ids))
	for i, id := range ids {
		out[i] = cliff.FourCC(id)
	}
	return out
}

func cliffIDBytes(ids []cliff.FourCC) [][4]byte {
	out := make([][4]byte, len(ids))
	for i, id := range ids {
		out[i] = [4]byte(id)
	}
	return out
}

// applyCliffPalette替换／新增／删除崖表行：删除时点崖型（raw[6]高4位）改指替换行、高于删除行的前移，
// 层级低4位不动。目录过渡由worker在真实universe内预编，Doc只核前驱与目标头。
func (d *Document) applyCliffPalette(meta Meta, result ChangeSet, f [32]byte, edit TerrainPaletteEdit) (ChangeSet, error) {
	op := edit.Cliff
	var id [4]byte
	if op.CliffID != nil {
		id = *op.CliffID
	}
	r := d.terrainRuntime
	before := append([][4]byte(nil), d.terrain.CliffIDs...)
	after, remap, err := paletteRewrite(before, op, id, cliffPaletteLimit)
	if err != nil {
		return ChangeSet{}, err
	}
	t := edit.CliffTransition
	if t == nil {
		return ChangeSet{}, fmt.Errorf("%w：崖表操作缺少真实CliffTypes目录过渡", ErrUnsupported)
	}
	if e := t.Validate(r.catalog, cliffFourCCs(before)); e != nil {
		return ChangeSet{}, e
	}
	if !sameGroundIDs(cliffIDBytes(t.CliffIDs()), after) {
		return ChangeSet{}, fmt.Errorf("%w：崖表目录过渡与操作目标头不符", ErrInvalidEdit)
	}
	delta := cliffRewriteDelta(t, after)
	if op.Op == "add" {
		if _, delta, err = d.cliffCandidate(id, t); err != nil {
			return ChangeSet{}, err
		}
	}
	points, err := d.remapPalettePoints(func(v [7]byte) [7]byte { v[6] = remap(v[6]>>4)<<4 | v[6]&15; return v })
	if err != nil {
		return ChangeSet{}, err
	}
	d.pendingCliff = delta
	h := &terrainPaletteHistory{beforeCliff: before, afterCliff: after, beforeCatalog: r.catalog, afterCatalog: t.AfterCatalog(), catalogBytes: r.catalog.MetadataBytes() + t.RetainedMetadataBytes()}
	return d.commitTerrainPalette(meta, result, f, points, d.cliffPaletteWork(after, points), h, TerrainHistoryHeightMaterial)
}

// cliffRewriteDelta把整表／前缀过渡登记为本Plan的崖表增量；整表过渡没有前缀追加项。
func cliffRewriteDelta(t *cliff.CliffPrefixTransition, after [][4]byte) TerrainCliffPaletteDelta {
	i := t.Info()
	return TerrainCliffPaletteDelta{UniverseKey: i.UniverseKey, BeforePaletteKey: i.BeforePaletteKey, AfterPaletteKey: i.AfterPaletteKey, BeforeCatalogKey: i.BeforeCatalogKey, AfterCatalogKey: i.AfterCatalogKey, BeforeCount: i.BeforeCount, AfterCliffIDs: append([][4]byte(nil), after...), Transition: t}
}

// cliffPaletteWork：纯表头/崖型下标作者；按材质类别准入，维护时重建崖型含义改变的块，不改寻路。
func (d *Document) cliffPaletteWork(ids [][4]byte, points []TerrainPointChange) *cliff.TopologyWork {
	w := &cliff.TopologyWork{Material: true, CliffPalette: true}
	h := sha256.New()
	h.Write([]byte("V3/TerrainCliffPalette/1"))
	for _, id := range ids {
		h.Write(id[:])
	}
	k := terrainTrace(toCliffChanges(points, int(d.terrain.Width)), TerrainPlanHeightMaterial)
	h.Write(k[:])
	copy(w.TraceKey[:], h.Sum(nil))
	return w
}

// cliffHistoryWork用历史保存的两版目录直接重编整表过渡，Undo/Redo不再解析资源；
// 当前目录须仍是该项另一侧（其后的sticky崖表追加使其不再可逆时明确拒绝）。
func (d *Document) cliffHistoryWork(h *terrainPaletteHistory, redo bool, points []TerrainPointChange) (*cliff.TopologyWork, error) {
	from, to, fromCat, toCat := h.afterCliff, h.beforeCliff, h.afterCatalog, h.beforeCatalog
	if redo {
		from, to, fromCat, toCat = h.beforeCliff, h.afterCliff, h.beforeCatalog, h.afterCatalog
	}
	r := d.terrainRuntime
	if r == nil || r.catalog != fromCat || !sameGroundIDs(d.terrain.CliffIDs, from) {
		return nil, fmt.Errorf("%w：历史崖表状态不匹配", ErrInvalidEdit)
	}
	t, err := cliff.CompileCliffRewrite(cliff.CliffPrefixInput{UniverseKey: fromCat.Info().UniverseKey, Before: fromCat, After: toCat, BeforeIDs: cliffFourCCs(from), AfterIDs: cliffFourCCs(to), MaxOwnedBytes: cliff.CatalogBudgetBytes, MaxExportBytes: cliff.CatalogBudgetBytes})
	if err != nil {
		return nil, err
	}
	w := d.cliffPaletteWork(to, points)
	if h.afterGround != nil {
		// 正向并入了display地面行：同一Plan按历史目标整表改写地面表。
		ground, err := d.groundHistoryTarget(h, redo)
		if err != nil {
			return nil, err
		}
		w.PaletteRewrite, w.GroundIDs = true, cliffFourCCs(ground)
	}
	d.pendingCliff = cliffRewriteDelta(t, to)
	return w, nil
}

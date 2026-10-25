package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

type TerrainCliffPaletteAppend struct {
	FullIndex         uint32
	CliffID           [4]byte
	StoredType        uint8
	ConsumedTypeID    [4]byte
	HasConsumedType   bool
	SourceKey, RowKey [32]byte
}
type TerrainCliffPaletteDelta struct {
	UniverseKey                       [32]byte
	BeforePaletteKey, AfterPaletteKey [32]byte
	BeforeCatalogKey, AfterCatalogKey cliff.Key
	BeforeCount                       uint32
	AfterCliffIDs                     [][4]byte
	Appended                          []TerrainCliffPaletteAppend
	Transition                        *cliff.CliffPrefixTransition
}
type TerrainCliffPaletteSnapshot struct {
	DocID                               string
	Revision                            uint64
	UniverseKey, CurrentCliffPaletteKey [32]byte
	CliffIDs                            [][4]byte
}

func TerrainCliffPaletteKey(ids [][4]byte) cliff.Key {
	h := sha256.New()
	h.Write([]byte("R14/CliffPalette/1"))
	var count [4]byte
	binary.LittleEndian.PutUint32(count[:], uint32(len(ids)))
	h.Write(count[:])
	for _, id := range ids {
		h.Write(id[:])
	}
	var key cliff.Key
	copy(key[:], h.Sum(nil))
	return key
}

func (p *TerrainPlan) CliffPaletteDelta() TerrainCliffPaletteDelta {
	if p == nil {
		return TerrainCliffPaletteDelta{}
	}
	v := p.cliffPalette
	v.AfterCliffIDs = append([][4]byte(nil), v.AfterCliffIDs...)
	v.Appended = append([]TerrainCliffPaletteAppend(nil), v.Appended...)
	return v
}
func (d *Document) ReadTerrainCliffPalette(revision uint64) (TerrainCliffPaletteSnapshot, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.dead.Load() {
		return TerrainCliffPaletteSnapshot{}, ErrClosed
	}
	if revision != d.revision {
		return TerrainCliffPaletteSnapshot{}, ErrRevisionConflict
	}
	limit := uint64(d.historyLimit)
	if d.terrainRuntime != nil {
		limit = d.terrainRuntime.limits.MaxExportBytes
	}
	if uint64(len(d.terrain.CliffIDs))*4 > limit {
		return TerrainCliffPaletteSnapshot{}, ErrHistoryBudget
	}
	var u [32]byte
	if d.terrainRuntime != nil {
		u = d.terrainRuntime.catalog.Info().UniverseKey
	}
	return TerrainCliffPaletteSnapshot{d.id, d.revision, u, TerrainCliffPaletteKey(d.terrain.CliffIDs), append([][4]byte(nil), d.terrain.CliffIDs...)}, nil
}
func (d *Document) cliffCandidate(id [4]byte, prefix *cliff.CliffPrefixTransition) (int, TerrainCliffPaletteDelta, error) {
	for i, q := range d.terrain.CliffIDs {
		if q == id {
			return i, TerrainCliffPaletteDelta{}, nil
		}
	}
	if prefix == nil || d.terrainRuntime == nil {
		return -1, TerrainCliffPaletteDelta{}, ErrUnsupported
	}
	ids := make([]cliff.FourCC, len(d.terrain.CliffIDs))
	for i, q := range d.terrain.CliffIDs {
		ids[i] = cliff.FourCC(q)
	}
	if e := prefix.Validate(d.terrainRuntime.catalog, ids); e != nil {
		return -1, TerrainCliffPaletteDelta{}, e
	}
	after := prefix.CliffIDs()
	if len(after) != len(ids)+1 || [4]byte(after[len(ids)]) != id {
		return -1, TerrainCliffPaletteDelta{}, ErrInvalidEdit
	}
	info := prefix.Info()
	delta := TerrainCliffPaletteDelta{UniverseKey: info.UniverseKey, BeforePaletteKey: info.BeforePaletteKey, AfterPaletteKey: info.AfterPaletteKey, BeforeCatalogKey: info.BeforeCatalogKey, AfterCatalogKey: info.AfterCatalogKey, BeforeCount: info.BeforeCount, Transition: prefix, AfterCliffIDs: make([][4]byte, len(after))}
	for i, q := range after {
		delta.AfterCliffIDs[i] = [4]byte(q)
	}
	typ := uint8(len(ids)) & 15
	a := TerrainCliffPaletteAppend{FullIndex: uint32(len(ids)), CliffID: id, StoredType: typ, SourceKey: info.UniverseKey, RowKey: info.AfterCatalogKey}
	if typ != 15 && int(typ) < len(after) {
		a.HasConsumedType = true
		a.ConsumedTypeID = [4]byte(after[typ])
	}
	delta.Appended = []TerrainCliffPaletteAppend{a}
	return len(ids), delta, nil
}

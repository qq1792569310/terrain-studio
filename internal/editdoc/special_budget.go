package editdoc

import (
	"terrainstudiokaijuv3/internal/war3/cliff"
	"unsafe"
)

func specialHistoryBytes(g *specialHistoryGroup) uint64 {
	if g == nil {
		return 0
	}
	n := uint64(unsafe.Sizeof(*g)) + uint64(cap(g.actions))*uint64(unsafe.Sizeof(specialHistoryAction{}))
	for _, a := range g.actions {
		n += uint64(cap(a.writes)) * uint64(nativeHistoryRecordBytes)
		if a.child != nil {
			n += specialHistoryBytes(a.child)
		}
	}
	return n
}
func (d *Document) quoteSpecial(maximum uint32) (SpecialCatalogQuote, error) {
	if d.specialCatalogs == nil || d.terrainRuntime == nil {
		return SpecialCatalogQuote{}, ErrUnsupported
	}
	r := d.terrainRuntime
	ids := make([]cliff.FourCC, len(d.terrain.CliffIDs))
	for i, v := range d.terrain.CliffIDs {
		ids[i] = cliff.FourCC(v)
	}
	q, e := d.specialCatalogs.QuoteSpecialCatalog(SpecialCatalogQuoteInput{Before: r.catalog, CliffIDs: ids, MaxRuntimeCount: maximum, MaxOwnedBytes: r.limits.MaxTraceBytes})
	if e != nil {
		return q, e
	}
	if q.ResourceUniverseKey != r.catalog.Info().UniverseKey || q.BeforeCatalogKey != r.catalog.Info().Key || q.MaxRuntimeCount < maximum || q.WorkspacePeakUpper > r.limits.MaxTraceBytes || q.MetadataOwnedUpper > r.limits.MaxTraceBytes-q.WorkspacePeakUpper {
		return q, ErrHistoryBudget
	}
	if e = d.preflightDocWorkspace(0, q.WorkspacePeakUpper+q.MetadataOwnedUpper); e != nil {
		return q, e
	}
	return q, nil
}

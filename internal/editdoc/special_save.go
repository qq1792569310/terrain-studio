package editdoc

import "terrainstudiokaijuv3/internal/war3/doo"

func (d *Document) effectiveSpecialTailKey(canonical bool, defKey [32]byte) [32]byte {
	if canonical {
		return defKey
	}
	return d.specialOriginalTailKey
}
func (d *Document) specialPersistenceInfo() SpecialPersistenceInfo {
	i := SpecialPersistenceInfo{Canonical: d.specialCanonical, OriginalTailKey: d.specialOriginalTailKey, SavedTailKey: d.specialSavedTailKey}
	def := d.currentSpecial()
	var k [32]byte
	if def != nil {
		k = [32]byte(def.AuthorKey())
		i.OriginalRawCount = def.Info().RawCount
		i.OriginalInactiveCount = def.InactiveRawCount()
	}
	i.CurrentTailKey = d.effectiveSpecialTailKey(d.specialCanonical, k)
	return i
}
func (d *Document) specialDirty() bool {
	return d.specialPersistenceInfo().CurrentTailKey != d.specialSavedTailKey
}
func (d *Document) encodeCurrentSpecial() ([]byte, error) {
	if !d.specialCanonical {
		return d.dooSpecial, nil
	}
	def := d.currentSpecial()
	if def == nil {
		return nil, ErrUnsupported
	}
	budget := uint64(256 << 20)
	if d.terrainRuntime != nil {
		budget = d.terrainRuntime.limits.MaxExportBytes
	}
	return doo.EncodeSpecialProjection(def.Info().RuntimeCount, def.ProjectionRecord, budget)
}

package editdoc

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

type SpecialHandle struct{ Slot, Generation uint32 }
type SpecialPlace struct {
	TypeID [4]byte
	World  [2]float32
}
type SpecialRemove struct{ Handle SpecialHandle }
type SpecialReset struct {
	Handle       SpecialHandle
	TargetTypeID [4]byte
	World        [2]float32
}
type SpecialStep struct {
	Place  *SpecialPlace  `json:"Place,omitempty"`
	Remove *SpecialRemove `json:"Remove,omitempty"`
	Reset  *SpecialReset  `json:"Reset,omitempty"`
}
type SpecialEdit struct{ Steps []SpecialStep }

const MaxSpecialSteps = 256

var ErrSpecialNotFirstAtOrigin = errors.New("editdoc: 特殊句柄不是当前原生首origin")
var ErrSpecialResetTargetRejected = errors.New("editdoc: 特殊Reset目标未实际加入")

type SpecialCatalogQuoteInput struct {
	Before          *cliff.TopologyCatalog
	CliffIDs        []cliff.FourCC
	MaxRuntimeCount uint32
	MaxOwnedBytes   uint64
}
type SpecialCatalogQuote struct {
	Key, ResourceUniverseKey, BeforeCatalogKey, CliffPaletteKey cliff.Key
	MaxRuntimeCount                                             uint32
	MetadataOwnedUpper, WorkspacePeakUpper                      uint64
}
type SpecialCatalogInput struct {
	Before, Base        *cliff.TopologyCatalog
	After               *special.Definition
	Native              *water.NativePointView
	Stamp               cliff.GroundStamp
	GroundIDs, CliffIDs []cliff.FourCC
	Quote               SpecialCatalogQuote
	Limits              cliff.Limits
}
type SpecialCatalogProvider interface {
	ResourceUniverseKey() cliff.Key
	QuoteSpecialCatalog(SpecialCatalogQuoteInput) (SpecialCatalogQuote, error)
	CompileSpecialCatalog(SpecialCatalogInput) (*cliff.TopologyCatalog, error)
}
type SpecialQuery struct {
	DocID                                  string
	ExpectedRevision, ExpectedTerrainOrder uint64
	Offset, Limit                          uint32
}
type SpecialChoiceQuery = SpecialQuery
type SpecialCoverageInfo struct {
	NativeKey                                     [32]byte
	CoverageKey                                   special.Key
	PointCount, KnownFlagSlots, KnownCoveredSlots uint32
}
type SpecialPersistenceInfo struct {
	Canonical                                     bool
	OriginalTailKey, CurrentTailKey, SavedTailKey [32]byte
	OriginalRawCount, OriginalInactiveCount       uint32
}
type SpecialViewInfo struct {
	DocID                  string
	Revision, TerrainOrder uint64
	UniverseKey            cliff.Key
	AuthorKey, RuntimeKey  special.Key
	RuntimeCount           uint32
	Coverage               SpecialCoverageInfo
	Persistence            SpecialPersistenceInfo
}
type SpecialRow struct {
	Handle                                    SpecialHandle
	TypeID                                    [4]byte
	RuntimeIndex, RuntimeValue                uint32
	Origin                                    [2]int32
	Footprint                                 [2]uint32
	Range                                     special.Range
	CurrentOriginLayer                        uint8
	OriginLayerKnown                          bool
	HasSourceOrdinal                          bool
	SourceOrdinal, OriginalDiskValue          uint32
	NativeFirstAtOrigin, PublicHandleOperable bool
	BlockReason                               string
}
type SpecialView struct {
	Info          SpecialViewInfo
	Offset, Total uint32
	Rows          []SpecialRow
}
type SpecialChoice struct {
	TypeID                                        [4]byte
	ChoiceKey, CategorySourceKey, ClassCSourceKey special.Key
	FootprintSourceKey, ModelSourceKey            special.Key
	FootprintKind                                 special.FootprintKind
	Width, Height                                 uint32
	AuthorEligible, ResourceReady, KnownNoRuntime bool
	ReasonCode, Reason                            string
}
type SpecialChoicePage struct {
	Info          SpecialViewInfo
	Offset, Total uint32
	Choices       []SpecialChoice
}

func (d *Document) currentSpecial() *special.Definition {
	if d.specialPending != nil {
		return d.specialPending.after
	}
	if d.terrainRuntime != nil {
		return d.terrainRuntime.surface.SpecialRuntime()
	}
	if d.pathing != nil {
		return d.pathing.rules.SpecialRuntime
	}
	return nil
}
func (d *Document) BindSpecialUniverse(docID string, revision uint64, u *special.ResourceUniverse, catalogs SpecialCatalogProvider) error {
	if e := d.lockWrite(); e != nil {
		return e
	}
	defer d.unlockWrite()
	if d.id != docID || d.revision != revision || d.specialUniverse != nil || d.stroke != nil {
		return ErrRevisionConflict
	}
	if u == nil || catalogs == nil || d.terrainRuntime == nil || d.pathing == nil || d.nativePoints == nil {
		return ErrUnsupported
	}
	def := d.currentSpecial()
	ui := u.Info()
	if def == nil || def.ResourceUniverse() != u || ui.Identity.DocumentID != d.id || [32]byte(ui.Identity.W3ESHA) != sha256.Sum256(d.rawTerrain) || ui.ResourceUniverseKey != (special.Key(catalogs.ResourceUniverseKey())) || catalogs.ResourceUniverseKey() != d.terrainRuntime.catalog.Info().UniverseKey {
		return ErrInvalidEdit
	}
	d.specialUniverse = u
	d.specialCatalogs = catalogs
	d.publishState()
	return nil
}
func (d *Document) specialInfoLocked(q SpecialQuery) (SpecialViewInfo, error) {
	var out SpecialViewInfo
	if d.dead.Load() {
		return out, ErrClosed
	}
	if q.Limit < 1 || q.Limit > 256 {
		return out, ErrInvalidEdit
	}
	order := uint64(0)
	if d.terrainRuntime != nil {
		order = d.terrainRuntime.surface.ScheduleInfo().Order
	}
	if q.DocID != d.id || q.ExpectedRevision != d.revision || q.ExpectedTerrainOrder != order {
		return out, ErrRevisionConflict
	}
	out.DocID = d.id
	out.Revision = d.revision
	out.TerrainOrder = order
	if d.specialUniverse != nil {
		out.UniverseKey = cliff.Key(d.specialUniverse.Info().ResourceUniverseKey)
	}
	def := d.currentSpecial()
	if def != nil {
		out.RuntimeCount = def.Info().RuntimeCount
		out.RuntimeKey = def.Info().Key
		out.AuthorKey = def.AuthorKey()
	}
	if d.nativePoints != nil {
		n := d.nativePoints.SpecialCoverageInfo()
		out.Coverage = SpecialCoverageInfo{n.NativeKey, special.Key(n.CoverageKey), n.PointCount, n.KnownFlagSlots, n.KnownCoveredSlots}
	}
	out.Persistence = d.specialPersistenceInfo()
	return out, nil
}
func (d *Document) ReadSpecialInfo(q SpecialQuery) (SpecialViewInfo, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.specialInfoLocked(q)
}
func (d *Document) ReadSpecial(q SpecialQuery) (SpecialView, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	i, e := d.specialInfoLocked(q)
	if e != nil {
		return SpecialView{}, e
	}
	out := SpecialView{Info: i, Offset: q.Offset, Total: i.RuntimeCount, Rows: []SpecialRow{}}
	def := d.currentSpecial()
	if def == nil || q.Offset >= i.RuntimeCount {
		return out, nil
	}
	for n := q.Offset; n < uint32(min(uint64(i.RuntimeCount), uint64(q.Offset)+uint64(q.Limit))); n++ {
		r, _ := def.Runtime(n)
		h, _ := def.RuntimeHandle(n)
		first, _ := def.FirstAtOrigin(r.X, r.Y)
		row := SpecialRow{Handle: SpecialHandle{h.Slot, h.Generation}, TypeID: [4]byte(r.TypeID), RuntimeIndex: n, RuntimeValue: r.Variation, Origin: [2]int32{r.X, r.Y}, Footprint: [2]uint32{r.Width, r.Height}, Range: r.Range, NativeFirstAtOrigin: first == n, PublicHandleOperable: first == n}
		if first != n {
			row.BlockReason = "duplicate_origin_non_first"
		}
		if r.RawOrdinal < def.Info().RawCount {
			raw, _ := def.Raw(r.RawOrdinal)
			row.HasSourceOrdinal = true
			row.SourceOrdinal = r.RawOrdinal
			row.OriginalDiskValue = raw.Record.DiskValue
		}
		if d.nativePoints != nil {
			p, err := d.nativePoints.ProjectAuthor(uint32(r.Y)*uint32(d.terrain.Width)+uint32(r.X), [7]byte{0, 0, 0, 0, 0, 0, 15})
			if err == nil {
				row.CurrentOriginLayer = p[6] & 15
				row.OriginLayerKnown = true
			} else if !errors.Is(err, water.ErrNativePointUnknown) {
				return SpecialView{}, err
			}
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}
func validateSpecialEdit(edit SpecialEdit) error {
	if len(edit.Steps) == 0 || len(edit.Steps) > MaxSpecialSteps {
		return ErrInvalidEdit
	}
	for _, s := range edit.Steps {
		n := 0
		if s.Place != nil {
			n++
			if s.Place.TypeID == ([4]byte{}) || !specialFiniteWorld(s.Place.World) {
				return ErrInvalidEdit
			}
		}
		if s.Remove != nil {
			n++
			if s.Remove.Handle.Generation == 0 {
				return ErrInvalidEdit
			}
		}
		if s.Reset != nil {
			n++
			if s.Reset.Handle.Generation == 0 || s.Reset.TargetTypeID == ([4]byte{}) || !specialFiniteWorld(s.Reset.World) {
				return ErrInvalidEdit
			}
		}
		if n != 1 {
			return ErrInvalidEdit
		}
	}
	return nil
}
func specialFiniteWorld(w [2]float32) bool {
	return !math.IsNaN(float64(w[0])) && !math.IsNaN(float64(w[1])) && !math.IsInf(float64(w[0]), 0) && !math.IsInf(float64(w[1]), 0)
}
func specialFingerprint(meta Meta, edit SpecialEdit) ([32]byte, error) {
	body, e := json.Marshal(struct {
		Revision uint64
		Edit     SpecialEdit
	}{meta.ExpectedRevision, edit})
	if e != nil {
		return [32]byte{}, fmt.Errorf("%w：特殊指纹", ErrInvalidEdit)
	}
	return sha256.Sum256(append([]byte("special.edit/1"), body...)), nil
}

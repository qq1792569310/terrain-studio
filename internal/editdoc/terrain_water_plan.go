package editdoc

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

type TerrainWaterOrigin uint8

const (
	TerrainWaterOriginDeepShallow TerrainWaterOrigin = iota + 1
	TerrainWaterOriginCliffTail
)

type TerrainWaterEnsureSite uint8

const (
	TerrainWaterEnsureMain TerrainWaterEnsureSite = iota + 1
	TerrainWaterEnsureRepair
)

type TerrainWaterPlanInfo struct {
	Origin                                                     TerrainWaterOrigin
	CatalogKey, DefinitionKey, BeforeNativeKey, AfterNativeKey [32]byte
	BeforeCreated, AfterCreated                                bool
	CliffID                                                    [4]byte
	FullCliffIndex                                             int32
	StoredCliffType                                            uint8
}
type TerrainWaterEnsure struct {
	Stage                       uint32
	Ordinal                     uint64
	Site                        TerrainWaterEnsureSite
	SourceSlot                  uint32
	HasSourceSlot               bool
	BeforeCreated, AfterCreated bool
}
type TerrainWaterBinding struct {
	CatalogKey, DefinitionKey, SourceKey [32]byte
	HeightOffset, DeepLevel              float32
	InitiallyCreated                     bool
	NativePoints                         *water.NativePointView
}

func (d *Document) validateWaterBinding(b *TerrainWaterBinding) error {
	if b == nil || b.CatalogKey == ([32]byte{}) || b.DefinitionKey == ([32]byte{}) || b.SourceKey == ([32]byte{}) || !finite(b.HeightOffset) || !finite(b.DeepLevel) || b.DeepLevel < 0 || b.NativePoints == nil {
		return fmt.Errorf("%w：水作者受信定义未准备", ErrInvalidEdit)
	}
	v := b.NativePoints.Info()
	if v.SourceSHA != sha256.Sum256(d.rawTerrain) || v.Width != uint32(d.terrain.Width) || v.Height != uint32(d.terrain.Height) || d.nativePoints != nil && d.nativePoints.Info().Key != v.Key {
		return ErrInvalidEdit
	}
	created, e := b.NativePoints.HasWaterFlag()
	if e != nil {
		return e
	}
	if created != b.InitiallyCreated {
		return ErrInvalidEdit
	}
	return nil
}
func (p *TerrainPlan) StageCount() int {
	if p == nil {
		return 0
	}
	return len(p.stages)
}
func (p *TerrainPlan) Stage(index int) (*TerrainPlan, error) {
	if p == nil || index < 0 || index >= len(p.stages) {
		return nil, ErrInvalidEdit
	}
	return p.stages[index], nil
}
func (p *TerrainPlan) PointChanges() []cliff.PointChange {
	if p == nil {
		return nil
	}
	return append([]cliff.PointChange(nil), p.changes...)
}
func (p *TerrainPlan) NativeBefore() *water.NativePointView {
	if p == nil {
		return nil
	}
	return p.nativeBefore
}
func (p *TerrainPlan) NativeAfter() *water.NativePointView {
	if p == nil {
		return nil
	}
	return p.nativeAfter
}
func (p *TerrainPlan) WaterInfo() (TerrainWaterPlanInfo, bool) {
	if p == nil || p.waterInfo == nil {
		return TerrainWaterPlanInfo{}, false
	}
	return *p.waterInfo, true
}
func (p *TerrainPlan) WaterEnsures() []TerrainWaterEnsure {
	if p == nil {
		return nil
	}
	return append([]TerrainWaterEnsure(nil), p.ensures...)
}
func (p *TerrainPlan) BeforeCatalog() *cliff.TopologyCatalog {
	if p == nil {
		return nil
	}
	return p.catalogBefore
}
func (p *TerrainPlan) AfterCatalog() *cliff.TopologyCatalog {
	if p == nil {
		return nil
	}
	return p.catalogAfter
}
func (d *Document) bindPlanNative(p *TerrainPlan, delta *NativePointDelta) {
	if p == nil {
		return
	}
	p.catalogBefore = d.terrainRuntime.catalog
	p.catalogAfter = p.surface.Next.TopologyCatalog()
	if delta != nil {
		p.nativeBefore, p.nativeAfter = delta.before, delta.after
		p.info.RuntimeChanged = p.info.RuntimeChanged || delta.before.Info().Key != delta.after.Info().Key
	}
	r := d.terrainRuntime
	if r.water != nil {
		i := TerrainWaterPlanInfo{CatalogKey: r.water.CatalogKey, DefinitionKey: r.water.DefinitionKey, BeforeCreated: r.waterCreated, AfterCreated: r.waterCreated}
		if p.nativeBefore != nil {
			i.BeforeNativeKey = p.nativeBefore.Info().Key
			i.AfterNativeKey = p.nativeAfter.Info().Key
		}
		p.waterInfo = &i
	}
}
func sealTerrainStages(p *TerrainPlan) {
	h := sha256.New()
	h.Write([]byte("R14/WaterStages/1"))
	for i, s := range p.stages {
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(i)))
		h.Write(s.info.TraceKey[:])
		h.Write(s.info.BeforeSurfaceKey[:])
		h.Write(s.info.AfterSurfaceKey[:])
		h.Write(binary.LittleEndian.AppendUint64(nil, s.info.BeforeOrder))
		h.Write(binary.LittleEndian.AppendUint64(nil, s.info.AfterOrder))
		if s.nativeBefore != nil {
			k := s.nativeBefore.Info().Key
			h.Write(k[:])
			k = s.nativeAfter.Info().Key
			h.Write(k[:])
		}
	}
	for _, e := range p.ensures {
		h.Write(binary.LittleEndian.AppendUint64(nil, e.Ordinal))
		h.Write([]byte{byte(e.Site), byte(e.Stage)})
		if e.BeforeCreated {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
		if e.AfterCreated {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
	}
	copy(p.info.StagesKey[:], h.Sum(nil))
}

func (p *TerrainPlan) validateStages(before *cliff.State, beforeBlight *blight.State) error {
	if p.composite != nil {
		return p.validateCompositeStages(before, beforeBlight)
	}
	if p.info.Kind != TerrainPlanWater || len(p.stages) > 3 || p.waterInfo == nil || p.waterInfo.Origin != TerrainWaterOriginDeepShallow {
		return ErrInvalidEdit
	}
	copyPlan := *p
	sealTerrainStages(&copyPlan)
	if copyPlan.info.StagesKey != p.info.StagesKey {
		return ErrInvalidEdit
	}
	s, b := before, beforeBlight
	for _, stage := range p.stages {
		if stage == nil || len(stage.stages) != 0 || stage.info.BeforeOrder != s.ScheduleInfo().Order || stage.info.AfterOrder <= stage.info.BeforeOrder {
			return ErrInvalidEdit
		}
		view := water.GroundView{Width: s.Layout().Info().Width, Height: s.Layout().Info().Height, Native: stage.nativeAfter, Deformation: water.GroundDeformationInactive}
		in := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stage.before, Ground: stage.ground, View: view}, Next: stage.next, Changes: stage.PointChanges(), Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
		if e := stage.Validate(s, b, in, s.TopologyCatalogKey()); e != nil {
			return e
		}
		s, b = stage.surface.Next, stage.blight.Next
	}
	if s.Info().Key != p.surface.Next.Info().Key || b.Info().Key != p.blight.Next.Info().Key {
		return ErrInvalidEdit
	}
	return nil
}

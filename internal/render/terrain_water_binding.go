package render

import (
	"bytes"
	"fmt"
	"unsafe"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 仅持同次准备的不可变资源；有目录不代表原首类型已经创建。
type TerrainWaterBinding struct {
	source WaterSource
	info   TerrainWaterBindingInfo
	depth  []*water.DepthDefinition
	ground *water.GroundDefinition
}

type TerrainWaterBindingInfo struct {
	CatalogHash   AssetKey
	RetainedBytes uint64
	TypeCount     uint32
}

func (b *TerrainWaterBinding) Info() TerrainWaterBindingInfo {
	if b == nil {
		return TerrainWaterBindingInfo{}
	}
	return b.info
}

// 冷资源验证不执行ensure、相位推进或随机；暖Source的phase由实际clock另行保留。
func NewTerrainWaterBinding(source WaterSource) (*TerrainWaterBinding, error) {
	if len(source.Definitions) != 1 {
		return nil, fmt.Errorf("%w：原水作者只创建primarySha首类型", ErrUnsupported)
	}
	catalog, err := WaterCatalogHash(source)
	if err != nil {
		return nil, err
	}
	if source.Phase.CatalogHash != (AssetKey{}) && source.Phase.CatalogHash != catalog {
		return nil, fmt.Errorf("%w：准备水目录与相位身份不同", ErrConflict)
	}
	var size terrainByteBudget
	size.add(1, uint64(unsafe.Sizeof(TerrainWaterBinding{})))
	size.add(1, uint64(unsafe.Sizeof(WaterDefinition{}))+uint64(unsafe.Sizeof(WaterPhaseState{}))+uint64(unsafe.Sizeof(water.DepthDefinition{}))+uint64(unsafe.Sizeof(water.GroundDefinition{}))+8)
	size.add(uint64(len(source.Definitions[0].Frames)), uint64(unsafe.Sizeof(WaterTextureSlot{})))
	if err = size.check("潜在水目录"); err != nil {
		return nil, err
	}
	out := &TerrainWaterBinding{source: source, info: TerrainWaterBindingInfo{CatalogHash: catalog, RetainedBytes: size.bytes, TypeCount: 1}}
	out.ground, err = water.CompileGround(source.GroundRules)
	if err != nil {
		return nil, err
	}
	out.source.Definitions = append([]WaterDefinition(nil), source.Definitions...)
	out.source.Phase = WaterFrameInput{CatalogHash: catalog}
	for i, def := range out.source.Definitions {
		out.source.Definitions[i].Frames = append([]WaterTextureSlot(nil), def.Frames...)
		phase, e := water.CompilePhase(water.PhaseRules{Cells: int32(def.Cells), Min: def.Motion.Min, Max: def.Motion.Max, Rate: def.Motion.Rate, Reverse: def.Motion.ReverseUV, TextureCount: int32(len(def.Frames)), TextureOffset: def.TextureOffset, TextureRate: def.TextureRate})
		if e != nil {
			return nil, e
		}
		p := phase.InitialState()
		out.source.Phase.Types = append(out.source.Phase.Types, WaterPhaseState{Definition: def.Key, Offset: p.Offset, Direction: p.Direction, TextureTime: p.TextureTime, TextureIndex: p.TextureIndex})
		depth, e := water.CompileDepth(waterDepthRules(def))
		if e != nil {
			return nil, e
		}
		out.depth = append(out.depth, depth)
	}
	return out, nil
}

func (b *TerrainWaterBinding) validateAssets(assets []TextureAsset) error {
	if b == nil {
		return nil
	}
	for _, slot := range b.source.Definitions[0].Frames {
		found := false
		for _, asset := range assets {
			if asset.Key != slot.Texture {
				continue
			}
			flags := uint32(14)
			if slot.Profile == WaterSlotNullFallbackV2 {
				flags = 1
			}
			if asset.Sampling != SamplingNativeWater || asset.ModelSampler || asset.NativeSamplerFlags != flags {
				return fmt.Errorf("%w：潜在水纹理的实际采样身份不同", ErrConflict)
			}
			if slot.Profile == WaterSlotNullFallbackV2 {
				if len(asset.Levels) != 1 || asset.Levels[0].Width != 8 || asset.Levels[0].Height != 8 || len(asset.Levels[0].Pixels) != 256 {
					return fmt.Errorf("%w：NULL水槽正文尺寸错误", ErrInvalidInput)
				}
				for at := 0; at < len(asset.Levels[0].Pixels); at += 4 {
					if !bytes.Equal(asset.Levels[0].Pixels[at:at+4], []byte{0, 0, 192, 64}) {
						return fmt.Errorf("%w：NULL水槽常量正文不同", ErrConflict)
					}
				}
			}
			found = true
			break
		}
		if !found {
			return fmt.Errorf("%w：潜在水目录缺实际帧资产", ErrInvalidInput)
		}
	}
	return nil
}

// ensure只安装空类型目录，真正quad等后继原dirty/resident维护，不提前构造shore。
func (b *TerrainWaterBinding) activate(s *sceneData) (*waterData, error) {
	if b == nil || s == nil || s.terrain == nil || b.info.TypeCount != 1 {
		return nil, ErrConflict
	}
	w := &waterData{source: b.source, catalog: b.info.CatalogHash, ground: b.ground, resources: b}
	w.source.Phase.Types = append([]WaterPhaseState(nil), b.source.Phase.Types...)
	w.lastPhase = append([]WaterPhaseState(nil), b.source.Phase.Types...)
	w.types = []waterType{{definition: b.source.Definitions[0], depth: b.depth[0]}}
	w.chunks = make([]*waterChunk, len(s.chunks))
	for i := range w.chunks {
		c := &waterChunk{index: i, geometry: make([]waterGeometry, 1)}
		if s.cliffs != nil && i < len(s.cliffs.chunks) && s.cliffs.chunks[i] != nil {
			bounds := s.cliffs.chunks[i].active
			c.min, c.max, c.center = bounds.min, bounds.max, bounds.center
		}
		w.chunks[i] = c
	}
	return w, nil
}

func terrainWaterResources(input InitialScene) (*TerrainWaterBinding, error) {
	b := input.WaterResources
	if b == nil && input.Water != nil {
		var err error
		b, err = NewTerrainWaterBinding(*input.Water)
		if err != nil {
			return nil, err
		}
	}
	if b == nil {
		return nil, nil
	}
	if b.info.CatalogHash == (AssetKey{}) || b.info.TypeCount != 1 || len(b.source.Definitions) != 1 {
		return nil, ErrConflict
	}
	if input.Water != nil {
		hash, err := WaterCatalogHash(*input.Water)
		if err != nil || hash != b.info.CatalogHash {
			return nil, fmt.Errorf("%w：准备水与已创建水不属同目录", ErrConflict)
		}
	}
	return b, nil
}

func planWaterCreated(p *editdoc.TerrainPlan, current bool) (bool, error) {
	if p == nil {
		return current, nil
	}
	i, ok := p.WaterInfo()
	if !ok {
		return current, nil
	}
	if i.BeforeCreated != current || current && !i.AfterCreated {
		return false, fmt.Errorf("%w：水ensure前驱或暖类型寿命不同", ErrConflict)
	}
	if i.Origin == 0 {
		if i.AfterCreated != current || len(p.WaterEnsures()) != 0 {
			return false, fmt.Errorf("%w：普通Plan不能制造ensure", ErrConflict)
		}
		return current, nil
	}
	if i.Origin != editdoc.TerrainWaterOriginDeepShallow && i.Origin != editdoc.TerrainWaterOriginCliffTail {
		return false, fmt.Errorf("%w：水作者来源未授信", ErrUnsupported)
	}
	created := current
	for _, e := range p.WaterEnsures() {
		if e.BeforeCreated != created || created && !e.AfterCreated {
			return false, fmt.Errorf("%w：水ensure事件链断开", ErrConflict)
		}
		created = e.AfterCreated
	}
	if created != i.AfterCreated {
		return false, fmt.Errorf("%w：水创建结果缺原ensure事件", ErrConflict)
	}
	return created, nil
}

func (r *Renderer) candidateWaterCreated(p *editdoc.TerrainPlan) (bool, error) {
	created, err := planWaterCreated(p, r.scene.water != nil)
	if err != nil {
		return false, err
	}
	if p != nil {
		if info, ok := p.WaterInfo(); ok {
			binding := r.scene.waterResources
			if binding == nil || info.CatalogKey != [32]byte(binding.info.CatalogHash) || info.DefinitionKey != [32]byte(binding.source.Definitions[0].Key) {
				return false, fmt.Errorf("%w：水作者没有同体潜在目录", ErrConflict)
			}
		}
	}
	return created, nil
}

func waterActivationBytes(p *editdoc.TerrainPlan, types uint32) (uint64, error) {
	if types > 1 {
		return 0, ErrUnsupported
	}
	if p == nil {
		return 0, nil
	}
	i, ok := p.WaterInfo()
	if !ok || i.BeforeCreated || !i.AfterCreated {
		return 0, nil
	}
	var b terrainByteBudget
	b.add(1, uint64(unsafe.Sizeof(waterData{}))+uint64(unsafe.Sizeof(waterType{}))+uint64(unsafe.Sizeof(WaterPhaseState{}))+2048)
	b.add(uint64(p.AfterSurface().ScheduleInfo().PhysicalCount), uint64(unsafe.Sizeof(waterChunk{}))+uint64(unsafe.Sizeof(waterGeometry{}))+8)
	return b.bytes, b.check("首水类型与空执行目录激活")
}

func waterPlanAllowsWrite(p *editdoc.TerrainPlan) bool {
	if p == nil {
		return false
	}
	i, ok := p.WaterInfo()
	if !ok || i.CatalogKey == ([32]byte{}) || p.NativeBefore() == nil || p.NativeAfter() == nil {
		return false
	}
	info := p.Info()
	if i.Origin == editdoc.TerrainWaterOriginDeepShallow {
		return info.Kind == editdoc.TerrainPlanWater && !info.History || info.Kind == editdoc.TerrainPlanTopology && info.History && info.HistorySource == editdoc.TerrainHistoryWater
	}
	return i.Origin == editdoc.TerrainWaterOriginCliffTail && info.Kind == editdoc.TerrainPlanTopology && (!info.History || info.HistorySource == editdoc.TerrainHistoryTopology)
}

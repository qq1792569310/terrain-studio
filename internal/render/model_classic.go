package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"unsafe"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type modelSourceID struct {
	asset  AssetKey
	source LogicalSourceKey
}
type classicPrimitiveGPU struct {
	first, count uint32
	topology     mdx.PrimitiveTopology
}
type classicGeometryGPU struct {
	geometry, uv, defaultUV rendering.SceneResourceRef
	draws                   []classicPrimitiveGPU
	normalMax               [3]float64
	uvMax                   [][2]float64
}

// Game材质域仅派生完整逻辑声明，不合并不同请求、替换或实际来源。
func GameClassicMaterialSourceKey(legacy LogicalSourceKey) LogicalSourceKey {
	h := sha256.New()
	h.Write([]byte("game-geos-material-source-v3\x00\x01"))
	h.Write(legacy[:])
	var out LogicalSourceKey
	copy(out[:], h.Sum(nil))
	return out
}

// 标量策略只包装已确定的材质逻辑声明，物理FX来源保持原身份。
func GameClassicScalarSourceKey(material LogicalSourceKey) LogicalSourceKey {
	h := sha256.New()
	h.Write([]byte("game-geos-scalar-source-v1\x00\x01"))
	h.Write(material[:])
	var out LogicalSourceKey
	copy(out[:], h.Sum(nil))
	return out
}

// 节点策略包装逻辑视图，物理FX来源和原型继续共享原身份。
func GameClassicNodeSourceKey(base LogicalSourceKey) LogicalSourceKey {
	h := sha256.New()
	h.Write([]byte("game-model-node-arithmetic-source-v7\x00\x01"))
	h.Write(base[:])
	var out LogicalSourceKey
	copy(out[:], h.Sum(nil))
	return out
}

// 可见性只包装既有逻辑来源一次，物理FX来源保持原身份。
func GamePRE2VisibilitySourceKey(base LogicalSourceKey) LogicalSourceKey {
	h := sha256.New()
	h.Write([]byte("game-pre2-visibility-source-v1\x00\x01"))
	h.Write(base[:])
	var out LogicalSourceKey
	copy(out[:], h.Sum(nil))
	return out
}

// 带状可见性只在既有完整逻辑来源外包装一次，物理FX来源保持。
func GameRIBBVisibilitySourceKey(base LogicalSourceKey) LogicalSourceKey {
	h := sha256.New()
	h.Write([]byte("game-ribb-visibility-source-v1\x00\x01"))
	h.Write(base[:])
	var out LogicalSourceKey
	copy(out[:], h.Sum(nil))
	return out
}

// 三标量、KRAL转换及KRCO局部选键只在受信的完整来源最外包装一次，物理定义和原型保持。
func GameRIBBScalarSourceKey(base LogicalSourceKey) LogicalSourceKey {
	h := sha256.New()
	h.Write([]byte("game-ribb-scalars-source-v3\x00\x01"))
	h.Write(base[:])
	var out LogicalSourceKey
	copy(out[:], h.Sum(nil))
	return out
}

// 图集槽策略只在已确定的完整逻辑来源最外包装一次。
func GameRIBBTextureSlotSourceKey(base LogicalSourceKey) LogicalSourceKey {
	h := sha256.New()
	h.Write([]byte("game-ribb-texture-slot-source-v1\x00\x01"))
	h.Write(base[:])
	var out LogicalSourceKey
	copy(out[:], h.Sum(nil))
	return out
}

func validateModelVisibilityDomain(a ModelAsset) error {
	if a.VisibilityDomain != mdx.PRE2VisibilityLegacy && a.VisibilityDomain != mdx.PRE2VisibilityGame || a.VisibilityDomain != mdx.PRE2VisibilityLegacy && a.PRE2 == nil {
		return fmt.Errorf("%w：模型PRE2可见性域无效或没有实际PRE2", ErrConflict)
	}
	return nil
}

// 仅识别已授具名源边；登记顺序可交换，不反演哈希或扩大传递授信。
func pairedClassicSourceKeys(a, b ModelAsset) bool {
	if a.RibbonTextureSlotDomain == mdx.RIBBTextureSlotLegacy && b.RibbonTextureSlotDomain == mdx.RIBBTextureSlotLegacy {
		return pairedClassicSourceKeysRT0(a, b)
	}
	if a.RibbonTextureSlotDomain == mdx.RIBBTextureSlotLegacy && b.RibbonTextureSlotDomain == mdx.RIBBTextureSlotGame {
		return pairedClassicSourceKeys(b, a)
	}
	if a.RibbonTextureSlotDomain != mdx.RIBBTextureSlotGame || b.RibbonTextureSlotDomain != mdx.RIBBTextureSlotLegacy || a.Ribbon == nil || b.Ribbon == nil || a.Ribbon.Info().Key != b.Ribbon.Info().Key || a.RuntimeSourceKey == (LogicalSourceKey{}) || a.RuntimeSourceKey != b.RuntimeSourceKey || a.Definition == nil || b.Definition == nil || (a.PRE2 == nil) != (b.PRE2 == nil) {
		return false
	}
	if a.PRE2 != nil && a.PRE2.Info().Key != b.PRE2.Info().Key {
		return false
	}
	if a.VisibilityDomain == mdx.PRE2VisibilityGame && a.PRE2 == nil || b.VisibilityDomain == mdx.PRE2VisibilityGame && b.PRE2 == nil {
		return false
	}
	ai, bi := a.Definition.Info(), b.Definition.Info()
	if ai.SharedKey != bi.SharedKey || a.NodeDomain != ai.NodeDomain || b.NodeDomain != bi.NodeDomain ||
		(a.VisibilityDomain != mdx.PRE2VisibilityLegacy && a.VisibilityDomain != mdx.PRE2VisibilityGame) ||
		(b.VisibilityDomain != mdx.PRE2VisibilityLegacy && b.VisibilityDomain != mdx.PRE2VisibilityGame) ||
		(a.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy && a.RibbonVisibilityDomain != mdx.RIBBVisibilityGame) ||
		(b.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy && b.RibbonVisibilityDomain != mdx.RIBBVisibilityGame) ||
		(a.RibbonScalarDomain != mdx.RIBBScalarLegacy && a.RibbonScalarDomain != mdx.RIBBScalarGame) ||
		(b.RibbonScalarDomain != mdx.RIBBScalarLegacy && b.RibbonScalarDomain != mdx.RIBBScalarGame) {
		return false
	}
	base := b.SourceKey
	if ai == bi {
		// 已包外层的来源不能再向内部插入策略，只从已知base依序向外构造。
		if a.VisibilityDomain != b.VisibilityDomain {
			if a.VisibilityDomain != mdx.PRE2VisibilityGame || b.VisibilityDomain != mdx.PRE2VisibilityLegacy || a.PRE2 == nil || b.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy || b.RibbonScalarDomain != mdx.RIBBScalarLegacy {
				return false
			}
			base = GamePRE2VisibilitySourceKey(base)
		}
		if a.RibbonVisibilityDomain != b.RibbonVisibilityDomain {
			if a.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || b.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy || b.RibbonScalarDomain != mdx.RIBBScalarLegacy {
				return false
			}
			base = GameRIBBVisibilitySourceKey(base)
		}
		if a.RibbonScalarDomain != b.RibbonScalarDomain {
			if a.RibbonScalarDomain != mdx.RIBBScalarGame || b.RibbonScalarDomain != mdx.RIBBScalarLegacy {
				return false
			}
			base = GameRIBBScalarSourceKey(base)
		}
		return a.SourceKey == GameRIBBTextureSlotSourceKey(base)
	}
	if ai.NodeDomain != mdx.ClassicNodeGameArithmetic || ai.MaterialDomain != mdx.ClassicMaterialGameD3D9 || ai.ScalarDomain != mdx.ClassicScalarGame || bi.NodeDomain != mdx.ClassicNodeLegacy || b.VisibilityDomain != mdx.PRE2VisibilityLegacy || b.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy || b.RibbonScalarDomain != mdx.RIBBScalarLegacy {
		return false
	}
	switch {
	case bi.MaterialDomain == mdx.ClassicMaterialLegacy && bi.ScalarDomain == mdx.ClassicScalarLegacy:
		base = GameClassicScalarSourceKey(GameClassicMaterialSourceKey(base))
	case bi.MaterialDomain == mdx.ClassicMaterialGameD3D9 && bi.ScalarDomain == mdx.ClassicScalarLegacy:
		base = GameClassicScalarSourceKey(base)
	case bi.MaterialDomain == mdx.ClassicMaterialGameD3D9 && bi.ScalarDomain == mdx.ClassicScalarGame:
	default:
		return false
	}
	base = GameClassicNodeSourceKey(base)
	if a.VisibilityDomain == mdx.PRE2VisibilityGame && a.PRE2 != nil {
		base = GamePRE2VisibilitySourceKey(base)
	} else if a.VisibilityDomain != mdx.PRE2VisibilityLegacy {
		return false
	}
	if a.RibbonVisibilityDomain == mdx.RIBBVisibilityGame {
		base = GameRIBBVisibilitySourceKey(base)
	} else if a.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy {
		return false
	}
	if a.RibbonScalarDomain == mdx.RIBBScalarGame {
		base = GameRIBBScalarSourceKey(base)
	} else if a.RibbonScalarDomain != mdx.RIBBScalarLegacy {
		return false
	}
	return a.SourceKey == GameRIBBTextureSlotSourceKey(base)
}

// 零图集槽策略完整保留原RS/RV/PV及材质节点的具名边。
func pairedClassicSourceKeysRT0(a, b ModelAsset) bool {
	if a.RibbonScalarDomain == mdx.RIBBScalarLegacy && b.RibbonScalarDomain == mdx.RIBBScalarLegacy {
		return pairedClassicSourceKeysRS0(a, b)
	}
	if a.RibbonScalarDomain == mdx.RIBBScalarLegacy && b.RibbonScalarDomain == mdx.RIBBScalarGame {
		return pairedClassicSourceKeysRT0(b, a)
	}
	if a.RibbonScalarDomain != mdx.RIBBScalarGame || b.RibbonScalarDomain != mdx.RIBBScalarLegacy || a.Ribbon == nil || b.Ribbon == nil || a.Ribbon.Info().Key != b.Ribbon.Info().Key || a.RuntimeSourceKey == (LogicalSourceKey{}) || a.RuntimeSourceKey != b.RuntimeSourceKey || a.Definition == nil || b.Definition == nil || (a.PRE2 == nil) != (b.PRE2 == nil) {
		return false
	}
	if a.PRE2 != nil && a.PRE2.Info().Key != b.PRE2.Info().Key {
		return false
	}
	ai, bi := a.Definition.Info(), b.Definition.Info()
	if ai.SharedKey != bi.SharedKey || a.NodeDomain != ai.NodeDomain || b.NodeDomain != bi.NodeDomain ||
		(a.VisibilityDomain != mdx.PRE2VisibilityLegacy && a.VisibilityDomain != mdx.PRE2VisibilityGame) ||
		(b.VisibilityDomain != mdx.PRE2VisibilityLegacy && b.VisibilityDomain != mdx.PRE2VisibilityGame) ||
		(a.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy && a.RibbonVisibilityDomain != mdx.RIBBVisibilityGame) ||
		(b.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy && b.RibbonVisibilityDomain != mdx.RIBBVisibilityGame) {
		return false
	}
	base := b.SourceKey
	if ai == bi {
		if a.VisibilityDomain != b.VisibilityDomain {
			// 已包RV的来源不能插入PV；只能从已知的未包base向外构造。
			if a.VisibilityDomain != mdx.PRE2VisibilityGame || b.VisibilityDomain != mdx.PRE2VisibilityLegacy || a.PRE2 == nil || b.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy {
				return false
			}
			base = GamePRE2VisibilitySourceKey(base)
		}
		if a.RibbonVisibilityDomain != b.RibbonVisibilityDomain {
			if a.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || b.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy {
				return false
			}
			base = GameRIBBVisibilitySourceKey(base)
		}
		return a.SourceKey == GameRIBBScalarSourceKey(base)
	}
	if ai.NodeDomain != mdx.ClassicNodeGameArithmetic || ai.MaterialDomain != mdx.ClassicMaterialGameD3D9 || ai.ScalarDomain != mdx.ClassicScalarGame || bi.NodeDomain != mdx.ClassicNodeLegacy || b.VisibilityDomain != mdx.PRE2VisibilityLegacy || b.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy {
		return false
	}
	switch {
	case bi.MaterialDomain == mdx.ClassicMaterialLegacy && bi.ScalarDomain == mdx.ClassicScalarLegacy:
		base = GameClassicScalarSourceKey(GameClassicMaterialSourceKey(base))
	case bi.MaterialDomain == mdx.ClassicMaterialGameD3D9 && bi.ScalarDomain == mdx.ClassicScalarLegacy:
		base = GameClassicScalarSourceKey(base)
	case bi.MaterialDomain == mdx.ClassicMaterialGameD3D9 && bi.ScalarDomain == mdx.ClassicScalarGame:
	default:
		return false
	}
	base = GameClassicNodeSourceKey(base)
	if a.VisibilityDomain == mdx.PRE2VisibilityGame && a.PRE2 != nil {
		base = GamePRE2VisibilitySourceKey(base)
	} else if a.VisibilityDomain != mdx.PRE2VisibilityLegacy {
		return false
	}
	if a.RibbonVisibilityDomain == mdx.RIBBVisibilityGame {
		base = GameRIBBVisibilitySourceKey(base)
	} else if a.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy {
		return false
	}
	return a.SourceKey == GameRIBBScalarSourceKey(base)
}

// 零三标量策略保持原RV/PV/M/S/N具名边及其接受范围。
func pairedClassicSourceKeysRS0(a, b ModelAsset) bool {
	if a.RibbonVisibilityDomain == mdx.RIBBVisibilityLegacy && b.RibbonVisibilityDomain == mdx.RIBBVisibilityLegacy {
		return pairedClassicSourceKeysRV0(a, b)
	}
	if a.RibbonVisibilityDomain == mdx.RIBBVisibilityLegacy && b.RibbonVisibilityDomain == mdx.RIBBVisibilityGame {
		return pairedClassicSourceKeysRS0(b, a)
	}
	if a.RibbonVisibilityDomain != mdx.RIBBVisibilityGame || b.RibbonVisibilityDomain != mdx.RIBBVisibilityLegacy || a.Ribbon == nil || b.Ribbon == nil || a.Ribbon.Info().Key != b.Ribbon.Info().Key || a.RuntimeSourceKey == (LogicalSourceKey{}) || a.RuntimeSourceKey != b.RuntimeSourceKey || a.Definition == nil || b.Definition == nil || (a.PRE2 == nil) != (b.PRE2 == nil) {
		return false
	}
	if a.PRE2 != nil && a.PRE2.Info().Key != b.PRE2.Info().Key {
		return false
	}
	ai, bi := a.Definition.Info(), b.Definition.Info()
	base := b.SourceKey
	if ai == bi {
		if a.VisibilityDomain != b.VisibilityDomain {
			if a.VisibilityDomain != mdx.PRE2VisibilityGame || b.VisibilityDomain != mdx.PRE2VisibilityLegacy || a.PRE2 == nil {
				return false
			}
			base = GamePRE2VisibilitySourceKey(base)
		}
		return a.SourceKey == GameRIBBVisibilitySourceKey(base)
	}
	if ai.NodeDomain != mdx.ClassicNodeGameArithmetic || ai.MaterialDomain != mdx.ClassicMaterialGameD3D9 || ai.ScalarDomain != mdx.ClassicScalarGame || bi.NodeDomain != mdx.ClassicNodeLegacy || b.VisibilityDomain != mdx.PRE2VisibilityLegacy {
		return false
	}
	switch {
	case bi.MaterialDomain == mdx.ClassicMaterialLegacy && bi.ScalarDomain == mdx.ClassicScalarLegacy:
		base = GameClassicScalarSourceKey(GameClassicMaterialSourceKey(base))
	case bi.MaterialDomain == mdx.ClassicMaterialGameD3D9 && bi.ScalarDomain == mdx.ClassicScalarLegacy:
		base = GameClassicScalarSourceKey(base)
	case bi.MaterialDomain == mdx.ClassicMaterialGameD3D9 && bi.ScalarDomain == mdx.ClassicScalarGame:
	default:
		return false
	}
	base = GameClassicNodeSourceKey(base)
	if a.VisibilityDomain == mdx.PRE2VisibilityGame && a.PRE2 != nil {
		base = GamePRE2VisibilitySourceKey(base)
	} else if a.VisibilityDomain != mdx.PRE2VisibilityLegacy {
		return false
	}
	return a.SourceKey == GameRIBBVisibilitySourceKey(base)
}

// 无带状策略时保持原PRE2和M/S/N具名边，不反演已包装来源。
func pairedClassicSourceKeysRV0(a, b ModelAsset) bool {
	if a.VisibilityDomain == mdx.PRE2VisibilityLegacy && b.VisibilityDomain == mdx.PRE2VisibilityLegacy {
		return pairedClassicSourceKeysPV0(a, b)
	}
	if a.VisibilityDomain == mdx.PRE2VisibilityLegacy && b.VisibilityDomain == mdx.PRE2VisibilityGame {
		return pairedClassicSourceKeysRV0(b, a)
	}
	if a.VisibilityDomain != mdx.PRE2VisibilityGame || b.VisibilityDomain != mdx.PRE2VisibilityLegacy || a.PRE2 == nil || b.PRE2 == nil || a.RuntimeSourceKey == (LogicalSourceKey{}) || a.RuntimeSourceKey != b.RuntimeSourceKey || a.PRE2.Info().Key != b.PRE2.Info().Key || a.Definition == nil || b.Definition == nil {
		return false
	}
	ai, bi := a.Definition.Info(), b.Definition.Info()
	if ai == bi {
		return a.SourceKey == GamePRE2VisibilitySourceKey(b.SourceKey)
	}
	if ai.NodeDomain != mdx.ClassicNodeGameArithmetic || ai.MaterialDomain != mdx.ClassicMaterialGameD3D9 || ai.ScalarDomain != mdx.ClassicScalarGame || bi.NodeDomain != mdx.ClassicNodeLegacy {
		return false
	}
	base := b.SourceKey
	switch {
	case bi.MaterialDomain == mdx.ClassicMaterialLegacy && bi.ScalarDomain == mdx.ClassicScalarLegacy:
		base = GameClassicScalarSourceKey(GameClassicMaterialSourceKey(base))
	case bi.MaterialDomain == mdx.ClassicMaterialGameD3D9 && bi.ScalarDomain == mdx.ClassicScalarLegacy:
		base = GameClassicScalarSourceKey(base)
	case bi.MaterialDomain == mdx.ClassicMaterialGameD3D9 && bi.ScalarDomain == mdx.ClassicScalarGame:
	default:
		return false
	}
	return a.SourceKey == GamePRE2VisibilitySourceKey(GameClassicNodeSourceKey(base))
}

// 零策略保持原M/S/N具名配对；不增加新的别名边。
func pairedClassicSourceKeysPV0(a, b ModelAsset) bool {
	ai, bi := a.Definition.Info(), b.Definition.Info()
	if ai.NodeDomain == mdx.ClassicNodeGameArithmetic || bi.NodeDomain == mdx.ClassicNodeGameArithmetic {
		if bi.NodeDomain == mdx.ClassicNodeGameArithmetic && ai.NodeDomain == mdx.ClassicNodeLegacy {
			return pairedClassicSourceKeysPV0(b, a)
		}
		if ai.NodeDomain != mdx.ClassicNodeGameArithmetic || bi.NodeDomain != mdx.ClassicNodeLegacy || ai.MaterialDomain != mdx.ClassicMaterialGameD3D9 || ai.ScalarDomain != mdx.ClassicScalarGame {
			return false
		}
		base := b.SourceKey
		switch {
		case bi.MaterialDomain == mdx.ClassicMaterialLegacy && bi.ScalarDomain == mdx.ClassicScalarLegacy:
			base = GameClassicScalarSourceKey(GameClassicMaterialSourceKey(base))
		case bi.MaterialDomain == mdx.ClassicMaterialGameD3D9 && bi.ScalarDomain == mdx.ClassicScalarLegacy:
			base = GameClassicScalarSourceKey(base)
		case bi.MaterialDomain == mdx.ClassicMaterialGameD3D9 && bi.ScalarDomain == mdx.ClassicScalarGame:
		default:
			return false
		}
		return a.SourceKey == GameClassicNodeSourceKey(base)
	}
	if ai.ScalarDomain == mdx.ClassicScalarGame {
		if ai.MaterialDomain != mdx.ClassicMaterialGameD3D9 || bi.ScalarDomain != mdx.ClassicScalarLegacy {
			return false
		}
		material := b.SourceKey
		if bi.MaterialDomain == mdx.ClassicMaterialLegacy {
			material = GameClassicMaterialSourceKey(material)
		} else if bi.MaterialDomain != mdx.ClassicMaterialGameD3D9 {
			return false
		}
		return a.SourceKey == GameClassicScalarSourceKey(material)
	}
	if bi.ScalarDomain == mdx.ClassicScalarGame {
		return pairedClassicSourceKeysPV0(b, a)
	}
	if ai.ScalarDomain != mdx.ClassicScalarLegacy || bi.ScalarDomain != mdx.ClassicScalarLegacy || ai.MaterialDomain == bi.MaterialDomain {
		return false
	}
	if ai.MaterialDomain == mdx.ClassicMaterialLegacy && bi.MaterialDomain == mdx.ClassicMaterialGameD3D9 {
		return b.SourceKey == GameClassicMaterialSourceKey(a.SourceKey)
	}
	return bi.MaterialDomain == mdx.ClassicMaterialLegacy && ai.MaterialDomain == mdx.ClassicMaterialGameD3D9 && a.SourceKey == GameClassicMaterialSourceKey(b.SourceKey)
}

type modelSourceGPU struct {
	asset           ModelAsset
	gpu             *modelGPU
	textures        map[uint32]ModelTextureBinding
	pre2Textures    map[uint32]ModelTextureBinding
	pre2Definitions []mdx.PRE2EmitterDefinition
	ribbonTextures  map[ribbonLayerKey]RibbonTextureBinding
}

// 仅在完整冷目录核子来源；同一内容身份不得指向不同有序绑定。
func validateAttachmentCatalog(assets []ModelAsset) error {
	if err := validatePREMCatalog(assets); err != nil {
		return err
	}
	hasAttachments := false
	for _, a := range assets {
		if a.Attachments != nil || len(a.AttachmentModels) != 0 {
			hasAttachments = true
			break
		}
	}
	if !hasAttachments {
		return nil
	}
	bySource := make(map[modelSourceID]bool, len(assets))
	byAsset := make(map[AssetKey][]AttachmentModelBinding, len(assets))
	for _, a := range assets {
		if err := validateAttachmentAsset(a); err != nil {
			return err
		}
		bySource[modelSourceID{a.Key, a.SourceKey}] = true
		if old, ok := byAsset[a.Key]; ok {
			if len(old) != len(a.AttachmentModels) {
				return fmt.Errorf("%w：同模型内容的附件绑定数量不同", ErrConflict)
			}
			for i := range old {
				if old[i] != a.AttachmentModels[i] {
					return fmt.Errorf("%w：同模型内容的附件有序绑定不同", ErrConflict)
				}
			}
		} else {
			byAsset[a.Key] = a.AttachmentModels
		}
	}
	for _, a := range assets {
		for _, binding := range a.AttachmentModels {
			if !bySource[modelSourceID{binding.Asset, binding.SourceKey}] {
				return fmt.Errorf("%w：附件引用未登记子模型来源", ErrConflict)
			}
		}
	}
	return nil
}

func validateModelSamplers(assets []ModelAsset, textures []TextureAsset) error {
	if err := validateAttachmentCatalog(assets); err != nil {
		return err
	}
	actual := make(map[AssetKey]TextureAsset, len(textures))
	models := make(map[LogicalSourceKey]AssetKey)
	runtimes := make(map[LogicalSourceKey]mdx.ClassicDefinitionKey)
	type textureSource struct {
		key   AssetKey
		flags uint32
	}
	sources := make(map[LogicalSourceKey]textureSource)
	for _, t := range textures {
		actual[t.Key] = t
	}
	for _, a := range assets {
		if err := validateModelVisibilityDomain(a); err != nil {
			return err
		}
		if err := validateModelNodeDomain(a); err != nil {
			return err
		}
		if a.NodeDomain == mdx.ClassicNodeGameArithmetic {
			var definition *mdx.NodePoseDefinition
			switch {
			case a.Ribbon != nil:
				definition = a.Ribbon.NodePoseDefinition()
			case a.Definition != nil:
				definition = a.Definition.NodePoseDefinition()
			case a.PRE2 != nil:
				definition = a.PRE2.NodePoseDefinition()
			case a.Attachments != nil:
				definition = a.Attachments.NodePoseDefinition()
			case a.PREM != nil:
				definition = a.PREM.NodePoseDefinition()
			case a.Events != nil && a.Events.Info().VisualCount != 0:
				definition = a.Events.NodePoseDefinition()
			case a.Lights != nil && a.Lights.Info().LightCount != 0:
				definition = a.Lights.NodePoseDefinition()
			}
			if a.NodePose == nil || definition == nil || a.NodePose.Info().Key != definition.Info().Key {
				return fmt.Errorf("%w：Game模型缺少同源节点姿态定义", ErrConflict)
			}
		}
		if a.PRE2 != nil {
			key := a.PRE2.Info().Key
			if a.RuntimeSourceKey == (LogicalSourceKey{}) {
				return fmt.Errorf("%w：PRE2 runtime源为空", ErrInvalidInput)
			}
			if old, ok := runtimes[a.RuntimeSourceKey]; ok && old != key {
				return fmt.Errorf("%w：同runtime来源绑定不同PRE2定义", ErrConflict)
			}
			runtimes[a.RuntimeSourceKey] = key
		}
		if key, ok := models[a.SourceKey]; ok && key != a.Key {
			return fmt.Errorf("%w：同一模型逻辑来源对应不同内容", ErrConflict)
		}
		models[a.SourceKey] = a.Key
		for _, binding := range a.Textures {
			t, ok := actual[binding.Texture]
			if !ok || !t.ModelSampler || t.NativeSamplerFlags != binding.NativeSamplerFlags || t.Sampling != SamplingExistingModel {
				return fmt.Errorf("%w：模型TextureID%d绑定的实际Gx采样身份不同", ErrConflict, binding.TextureID)
			}
			source := textureSource{binding.Texture, binding.NativeSamplerFlags}
			if old, ok := sources[binding.SourceKey]; ok && old != source {
				return fmt.Errorf("%w：同一贴图逻辑来源对应不同内容或采样", ErrConflict)
			}
			sources[binding.SourceKey] = source
		}
		for _, p := range a.PRE2Textures {
			binding := p.Binding
			t, ok := actual[binding.Texture]
			if !ok || !t.ModelSampler || t.NativeSamplerFlags != binding.NativeSamplerFlags || t.Sampling != SamplingExistingModel || binding.SourceKey == (LogicalSourceKey{}) {
				return fmt.Errorf("%w：PRE2源%d实际Gx采样身份", ErrConflict, p.SourceOrdinal)
			}
			source := textureSource{binding.Texture, binding.NativeSamplerFlags}
			if old, ok := sources[binding.SourceKey]; ok && old != source {
				return fmt.Errorf("%w：PRE2同纹理来源身份冲突", ErrConflict)
			}
			sources[binding.SourceKey] = source
		}
	}
	return validateRibbonSamplers(assets, textures)
}

// token仅依owner登记序分配；GPU内容去重不改变来源等价类。
type modelTokens struct {
	next              uint32
	models, textures  map[LogicalSourceKey]uint32
	geos, descriptors map[LogicalSourceKey][]uint32
}

func newModelTokens() modelTokens {
	return modelTokens{models: make(map[LogicalSourceKey]uint32), textures: make(map[LogicalSourceKey]uint32), geos: make(map[LogicalSourceKey][]uint32), descriptors: make(map[LogicalSourceKey][]uint32)}
}
func (t *modelTokens) alloc() (uint32, error) {
	if t.next == math.MaxUint32 {
		return 0, fmt.Errorf("%w：模型逻辑token耗尽", ErrInvalidInput)
	}
	t.next++
	return t.next, nil
}
func (t modelTokens) clone() modelTokens {
	out := newModelTokens()
	out.next = t.next
	for k, v := range t.models {
		out.models[k] = v
	}
	for k, v := range t.textures {
		out.textures[k] = v
	}
	for k, v := range t.geos {
		out.geos[k] = v
	}
	for k, v := range t.descriptors {
		out.descriptors[k] = v
	}
	return out
}
func (t *modelTokens) source(s *modelSourceGPU, sources map[modelSourceID]*modelSourceGPU) error {
	if _, ok := t.models[s.asset.SourceKey]; ok {
		return nil
	}
	n, e := t.alloc()
	if e != nil {
		return e
	}
	t.models[s.asset.SourceKey] = n
	// 原TEXS序，不按GPU内容Key或并发解析完成序。
	for _, textureID := range modelTextureIDs(s.asset) {
		b, ok := s.textures[textureID]
		if !ok {
			return fmt.Errorf("%w：原TextureID %d缺少绑定", ErrInvalidInput, textureID)
		}
		if _, ok = t.textures[b.SourceKey]; !ok {
			n, e = t.alloc()
			if e != nil {
				return e
			}
			t.textures[b.SourceKey] = n
		}
	}
	if s.asset.PRE2 != nil {
		for i := range s.pre2Definitions {
			d := &s.pre2Definitions[i]
			b, ok := s.pre2Textures[d.SourceOrdinal]
			if !ok {
				return fmt.Errorf("%w：PRE2原源绑定缺失", ErrInvalidInput)
			}
			if _, ok = t.textures[b.SourceKey]; !ok {
				n, e = t.alloc()
				if e != nil {
					return e
				}
				t.textures[b.SourceKey] = n
			}
		}
	}
	if err := t.ribbonSource(s); err != nil {
		return err
	}
	geos, e := t.pairedSourceGeos(s, sources)
	if e != nil {
		return e
	}
	if geos == nil {
		geos = make([]uint32, len(s.gpu.data.Geosets))
		for i := range geos {
			geos[i], e = t.alloc()
			if e != nil {
				return e
			}
		}
	}
	t.geos[s.asset.SourceKey] = geos
	descriptors := make([]uint32, modelLayerCount(s.asset))
	for i := range descriptors {
		descriptors[i], e = t.alloc()
		if e != nil {
			return e
		}
	}
	t.descriptors[s.asset.SourceKey] = descriptors
	return nil
}

// 仅跨域的有向派生声明保留同一物理GEOS等价类；材质、descriptor和快照仍独立。
func (t *modelTokens) pairedSourceGeos(s *modelSourceGPU, sources map[modelSourceID]*modelSourceGPU) ([]uint32, error) {
	if s.asset.Definition == nil || s.asset.RuntimeSourceKey == (LogicalSourceKey{}) {
		return nil, nil
	}
	i := s.asset.Definition.Info()
	var matched []uint32
	for _, p := range sources {
		if p == s || p.asset.Definition == nil || p.asset.RuntimeSourceKey != s.asset.RuntimeSourceKey {
			continue
		}
		pi := p.asset.Definition.Info()
		if pi.SharedKey != i.SharedKey || !pairedClassicSourceKeys(s.asset, p.asset) {
			continue
		}
		values, registered := t.geos[p.asset.SourceKey]
		if !registered {
			continue
		}
		if len(values) != len(s.gpu.data.Geosets) || len(p.gpu.data.Geosets) != len(values) {
			return nil, fmt.Errorf("%w：跨材质域GEOS目录规模不同", ErrConflict)
		}
		for n, geo := range s.gpu.data.Geosets {
			if geo.ID != p.gpu.data.Geosets[n].ID || values[n] == 0 || values[n] > t.next {
				return nil, fmt.Errorf("%w：跨材质域GEOS序号/身份不同", ErrConflict)
			}
			if matched != nil && matched[n] != values[n] {
				return nil, fmt.Errorf("%w：已授来源配对的GEOS token不一致", ErrConflict)
			}
		}
		if matched != nil {
			// L与M(L)均已登记时必须已经是同一值，不再分配第二份几何身份。
			continue
		}
		// 每声明仍独立持有定长切片，沿用原token目录的逐项计费和恢复格式。
		matched = make([]uint32, len(values))
		copy(matched, values)
	}
	return matched, nil
}
func sourceID(o Object) modelSourceID { return modelSourceID{o.Asset, o.ModelSourceKey} }

func ownClassicSource(a ModelAsset, gpu *modelGPU, textures map[AssetKey]rendering.SceneResourceRef) (*modelSourceGPU, error) {
	if err := validateModelVisibilityDomain(a); err != nil {
		return nil, err
	}
	if _, err := validateModel(a, textures); err != nil {
		return nil, err
	}
	out := &modelSourceGPU{asset: a, gpu: gpu, textures: make(map[uint32]ModelTextureBinding), pre2Textures: make(map[uint32]ModelTextureBinding)}
	out.asset.Textures = append([]ModelTextureBinding(nil), a.Textures...)
	out.asset.PRE2Textures = append([]PRE2TextureBinding(nil), a.PRE2Textures...)
	out.asset.AttachmentModels = append([]AttachmentModelBinding(nil), a.AttachmentModels...)
	out.asset.PREMModels = append([]PREMModelBinding(nil), a.PREMModels...)
	out.asset.EventResources = append([]EventResourceBinding(nil), a.EventResources...)
	out.asset.Unsupported = append([]UnsupportedFeature(nil), a.Unsupported...)
	for _, b := range a.Textures {
		if _, ok := out.textures[b.TextureID]; ok {
			return nil, fmt.Errorf("%w：重复原TextureID", ErrInvalidInput)
		}
		out.textures[b.TextureID] = b
	}
	for _, textureID := range modelTextureIDs(a) {
		if _, ok := out.textures[textureID]; !ok {
			return nil, fmt.Errorf("%w：原TextureID %d缺失", ErrInvalidInput, textureID)
		}
	}
	for _, p := range a.PRE2Textures {
		if _, ok := out.pre2Textures[p.SourceOrdinal]; ok {
			return nil, fmt.Errorf("%w：重复PRE2源绑定", ErrInvalidInput)
		}
		if _, ok := textures[p.Binding.Texture]; !ok || p.Binding.SourceKey == (LogicalSourceKey{}) || p.Binding.NativeSamplerFlags > 63 {
			return nil, fmt.Errorf("%w：PRE2纹理未登记或采样无效", ErrInvalidInput)
		}
		out.pre2Textures[p.SourceOrdinal] = p.Binding
	}
	if a.PRE2 != nil {
		// 源登记时取得独立定义正文并冻结，后续帧与token目录只读借用。
		out.pre2Definitions = a.PRE2.PRE2Emitters()
		if len(out.pre2Definitions) != len(out.pre2Textures) {
			return nil, fmt.Errorf("%w：PRE2逐源绑定数量", ErrInvalidInput)
		}
		for i := range out.pre2Definitions {
			d := &out.pre2Definitions[i]
			p, ok := out.pre2Textures[d.SourceOrdinal]
			if !ok || d.TextureID < 0 || p.TextureID != uint32(d.TextureID) {
				return nil, fmt.Errorf("%w：PRE2原TextureID/源索引绑定", ErrConflict)
			}
		}
	} else if len(out.pre2Textures) != 0 {
		return nil, fmt.Errorf("%w：无PRE2定义却带绑定", ErrInvalidInput)
	}
	if err := ownRibbonSource(out, textures); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Renderer) registerClassicModels(s *sceneData, assets []ModelAsset, refs *[]rendering.SceneResourceRef) error {
	s.modelSources = make(map[modelSourceID]*modelSourceGPU, len(assets))
	s.modelTokens = newModelTokens()
	for _, a := range assets {
		id := modelSourceID{a.Key, a.SourceKey}
		if _, ok := s.modelSources[id]; ok {
			return fmt.Errorf("%w：重复模型来源", ErrInvalidInput)
		}
		gpu := s.models[a.Key]
		if gpu != nil && !sameModelDefinitions(gpu, a) {
			return fmt.Errorf("%w：相同模型内容Key对应不同定义", ErrConflict)
		}
		if gpu == nil {
			var err error
			gpu, err = r.registerClassicGeometry(a, s.textures, refs)
			if err != nil {
				return err
			}
			s.models[a.Key] = gpu
		}
		source, err := ownClassicSource(a, gpu, s.textures)
		if err != nil {
			return err
		}
		s.modelSources[id] = source
	}
	return nil
}

func (r *Renderer) registerClassicGeometry(a ModelAsset, textures map[AssetKey]rendering.SceneResourceRef, refs *[]rendering.SceneResourceRef) (*modelGPU, error) {
	b, err := validateModel(a, textures)
	if err != nil {
		return nil, err
	}
	g := modelGeometry(a)
	for _, material := range g.Materials {
		// Game父材质字原样保留且不改变层状态；Legacy维持原有准入。
		if !gameClassicMaterial(a) && material.RenderMode&^uint32(1) != 0 {
			return nil, fmt.Errorf("%w：模型RenderMode %#x含未批准/未闭合位", ErrUnsupported, material.RenderMode)
		}
		for _, layer := range material.Layers {
			if layer.Shading&2 != 0 && !gameClassicMaterial(a) {
				return nil, fmt.Errorf("%w：模型sphere层%d", ErrUnsupported, layer.ID)
			}
		}
	}
	out := &modelGPU{definition: a.Definition, pre2: a.PRE2, ribbon: a.Ribbon, attachments: a.Attachments, prem: a.PREM, data: g, box: b}
	for _, geo := range g.Geosets {
		if len(geo.Vertices) == 0 || len(geo.Vertices)%3 != 0 || len(geo.Normals) != len(geo.Vertices) {
			return nil, fmt.Errorf("%w：GEOS %d顶点/normal正文", ErrInvalidInput, geo.ID)
		}
		count := len(geo.Vertices) / 3
		var normalMax [3]float64
		for i, n := range geo.Normals {
			normalMax[i%3] = max(normalMax[i%3], math.Abs(float64(n)))
		}
		if len(geo.GNDX) != 0 && len(geo.GNDX) != count {
			return nil, fmt.Errorf("%w：GNDX正文", ErrInvalidInput)
		}
		var uv []byte
		uvMax := make([][2]float64, len(geo.UVSets))
		for setIndex, set := range geo.UVSets {
			if len(set) != 2*count {
				return nil, fmt.Errorf("%w：原UV套正文", ErrInvalidInput)
			}
			for j, v := range set {
				if !finite(v) {
					return nil, ErrInvalidInput
				}
				var word [4]byte
				binary.LittleEndian.PutUint32(word[:], math.Float32bits(v))
				uv = append(uv, word[:]...)
				uvMax[setIndex][j%2] = max(uvMax[setIndex][j%2], math.Abs(float64(v)))
			}
		}
		if len(uv) == 0 {
			uv = make([]byte, 4)
		}
		draws, e := classicDrawMetadata(geo, count)
		if e != nil {
			return nil, e
		}
		uvRef, e := r.resources.CreateBufferInitialized(rendering.SceneBufferDesc{Bytes: uint64(len(uv)), Usage: rendering.SceneBufferStorage | rendering.SceneBufferTransferTarget}, uv)
		if e != nil {
			return nil, e
		}
		*refs = append(*refs, uvRef)
		var defaultUV rendering.SceneResourceRef
		if gameClassicMaterial(a) {
			for _, material := range g.Materials {
				if material.ID != geo.MaterialID {
					continue
				}
				for _, layer := range material.Layers {
					if !defaultClassicUV(a, layer) {
						continue
					}
					// Game D3D9的缺坐标输入为零；私有完整套不读取作者UV，也不按当前alpha裁剪。
					n := uint64(count) * 8
					if n > uint64(math.MaxInt) {
						return nil, ErrInvalidInput
					}
					if caps, ok := r.resources.(interface {
						Capabilities() rendering.SceneDeviceCapabilities
					}); ok {
						limit := caps.Capabilities().MaxStorageBufferRange
						if limit != 0 && n > uint64(limit) {
							return nil, fmt.Errorf("%w：默认UV超出storage范围", ErrUnsupported)
						}
					}
					defaultUV, e = r.resources.CreateBufferInitialized(rendering.SceneBufferDesc{Bytes: n, Usage: rendering.SceneBufferStorage | rendering.SceneBufferTransferTarget}, make([]byte, int(n)))
					if e != nil {
						return nil, e
					}
					*refs = append(*refs, defaultUV)
					break
				}
				break
			}
		}
		out.geosets = append(out.geosets, classicGeometryGPU{uv: uvRef, defaultUV: defaultUV, draws: draws, normalMax: normalMax, uvMax: uvMax})
	}
	return out, nil
}

func classicDrawMetadata(geo mdx.ClassicGeoset, vertexCount int) ([]classicPrimitiveGPU, error) {
	indexCount := 0
	draws := make([]classicPrimitiveGPU, 0, len(geo.Draws))
	for _, draw := range geo.Draws {
		first := uint32(indexCount)
		for _, i := range draw.Indices {
			if int(i) >= vertexCount {
				return nil, fmt.Errorf("%w：原GEOS索引", ErrInvalidInput)
			}
		}
		indexCount += len(draw.Indices)
		draws = append(draws, classicPrimitiveGPU{first, uint32(len(draw.Indices)), draw.Topology})
	}
	if indexCount == 0 {
		return nil, fmt.Errorf("场景冷几何名称或数据为空")
	}
	return draws, nil
}

// 几何正文在冷阶段已校验并由定义持有；只有实际draw才构造FW所需格式。
func (r *Renderer) ensureClassicGeometry(source *modelSourceGPU, index int) (rendering.SceneResourceRef, error) {
	gpu := source.gpu
	entry := &gpu.geosets[index]
	if entry.geometry.Valid() {
		return entry.geometry, nil
	}
	geo := &gpu.data.Geosets[index]
	vertices := make([]rendering.Vertex, len(geo.Vertices)/3)
	for i := range vertices {
		vertices[i].Position = matrix.Vec3{geo.Vertices[3*i], geo.Vertices[3*i+1], geo.Vertices[3*i+2]}
		vertices[i].Normal = matrix.Vec3{geo.Normals[3*i], geo.Normals[3*i+1], geo.Normals[3*i+2]}
		if len(geo.GNDX) != 0 {
			vertices[i].JointIds[0] = int32(geo.GNDX[i])
		}
	}
	indexCount := 0
	for _, draw := range geo.Draws {
		indexCount += len(draw.Indices)
	}
	indices := make([]uint32, 0, indexCount)
	for _, draw := range geo.Draws {
		first := len(indices)
		for _, i := range draw.Indices {
			indices = append(indices, uint32(i))
		}
		if draw.Topology == mdx.PrimitiveTriangles {
			for at := first; at+2 < len(indices); at += 3 {
				indices[at+1], indices[at+2] = indices[at+2], indices[at+1]
			}
		}
	}
	ref, err := r.resources.CreateGeometry(fmt.Sprintf("v3/classic/%x/geo/%d", source.asset.Key, geo.ID), vertices, indices)
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	entry.geometry = ref
	if index == 0 {
		gpu.geometry = ref
	}
	return ref, nil
}

// 报价只读冻结定义的数量；每次仅一个GEOS的转换切片同时存活。
func QuoteClassicGeometryWorkspace(scene InitialScene) (uint64, error) {
	var largest uint64
	quote := func(asset ModelAsset) error {
		if asset.Definition == nil {
			return nil
		}
		for i := uint32(0); i < asset.Definition.Info().GeosetCount; i++ {
			vertices, indices := asset.Definition.GeosetGeometryCounts(i)
			var cost terrainByteBudget
			cost.add(vertices, uint64(unsafe.Sizeof(rendering.Vertex{})))
			cost.add(indices, 4)
			if cost.err != nil {
				return cost.err
			}
			largest = max(largest, cost.bytes)
		}
		return nil
	}
	for _, asset := range scene.Models {
		if err := quote(asset); err != nil {
			return 0, err
		}
	}
	if scene.Sky != nil {
		if err := quote(scene.Sky.Model); err != nil {
			return 0, err
		}
	}
	return largest, nil
}

func (s *sceneData) stageModelInstances(events []plannedObjectEvent) (modelTokens, error) {
	tokens := s.modelTokens
	cloned := false
	for _, event := range events {
		if event.after == nil || event.after.object.ShadowOnly {
			continue
		}
		next := event.after
		source := s.modelSources[sourceID(next.object)]
		if source == nil {
			return modelTokens{}, fmt.Errorf("%w：对象来源未登记", ErrUnsupported)
		}
		if event.before != nil && sourceID(event.before.object) == sourceID(next.object) && !event.before.object.ShadowOnly {
			next.sampler, next.token = event.before.sampler, event.before.token
			next.geoTokens = event.before.geoTokens
			next.descTokens = event.before.descTokens
			if next.object.Appearance.Opacity != event.before.object.Appearance.Opacity {
				next.descTokens = append([]uint32(nil), tokens.descriptors[source.asset.SourceKey]...)
				if next.object.Appearance.Opacity > 0 && next.object.Appearance.Opacity < 255 {
					for i := range next.descTokens {
						var e error
						next.descTokens[i], e = tokens.alloc()
						if e != nil {
							return modelTokens{}, e
						}
					}
				}
			}
			continue
		}
		// 新来源连空模型也会写登记标记；首次写前隔离四图，其余路径只改本地next。
		if _, ok := tokens.models[source.asset.SourceKey]; !ok && !cloned {
			tokens = tokens.clone()
			cloned = true
		}
		if err := tokens.source(source, s.modelSources); err != nil {
			return modelTokens{}, err
		}
		var err error
		next.token, err = tokens.alloc()
		if err != nil {
			return modelTokens{}, err
		}
		next.geoTokens = make([]uint32, len(source.gpu.data.Geosets))
		for i := range next.geoTokens {
			next.geoTokens[i], err = tokens.alloc()
			if err != nil {
				return modelTokens{}, err
			}
		}
		if source.asset.Definition != nil {
			next.sampler = source.asset.Definition.NewSampler()
		}
		next.descTokens = append([]uint32(nil), tokens.descriptors[source.asset.SourceKey]...)
		if next.object.Appearance.Opacity > 0 && next.object.Appearance.Opacity < 255 {
			for i := range next.descTokens {
				next.descTokens[i], err = tokens.alloc()
				if err != nil {
					return modelTokens{}, err
				}
			}
		}
	}
	return tokens, nil
}

func sameSourceDefinition(a, b ModelAsset) bool {
	return sameModelDefinitions(&modelGPU{definition: a.Definition, pre2: a.PRE2, ribbon: a.Ribbon, attachments: a.Attachments, prem: a.PREM}, b) && bytes.Equal(a.Key[:], b.Key[:]) && a.HasRootExtent == b.HasRootExtent && (!a.HasRootExtent || rootExtentWords(a.RootExtent) == rootExtentWords(b.RootExtent))
}

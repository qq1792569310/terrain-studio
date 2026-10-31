package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 源层身份、原TEXS与实际选中纹理分域；不借PRE2的emitter own替换规则。
func (i *importer) ribbonTextures(definition *mdx.RibbonDefinition, profile *Profile, canonical *bytes.Buffer, mark func(feature, detail string)) ([]render.RibbonTextureBinding, error) {
	info := definition.Info()
	n, e := modelMul(uint64(info.LayerCount), uint64(unsafe.Sizeof(mdx.RibbonTextureRequirement{}))+uint64(unsafe.Sizeof(render.RibbonTextureBinding{}))+256)
	if e != nil {
		return nil, e
	}
	if e = i.modelStage.add(n + 512); e != nil {
		return nil, e
	}
	requirements := definition.TextureRequirements()
	if uint64(len(requirements)) != uint64(info.LayerCount) {
		return nil, fmt.Errorf("RIBB纹理声明目录长度与全层计数不符")
	}
	out := make([]render.RibbonTextureBinding, 0, len(requirements))
	var previousOrdinal, previousLayer uint32
	var currentLayers []mdx.RibbonLayerDefinition
	var layerOrdinal uint32
	haveLayers := false
	for index, requirement := range requirements {
		if index != 0 && (requirement.SourceOrdinal < previousOrdinal || requirement.SourceOrdinal == previousOrdinal && requirement.SourceLayer <= previousLayer) {
			return nil, fmt.Errorf("RIBB层目录重复/重排")
		}
		previousOrdinal, previousLayer = requirement.SourceOrdinal, requirement.SourceLayer
		if requirement.TextureID < 0 || requirement.SourceOrdinal >= info.EmitterCount {
			return nil, fmt.Errorf("RIBB层源序号/纹理索引非法")
		}
		if !haveLayers || layerOrdinal != requirement.SourceOrdinal {
			currentLayers, e = definition.MaterialLayers(requirement.SourceOrdinal)
			if e != nil {
				return nil, e
			}
			layerOrdinal = requirement.SourceOrdinal
			haveLayers = true
		}
		if int(requirement.SourceLayer) >= len(currentLayers) {
			return nil, fmt.Errorf("RIBB原MaterialID层缺失")
		}
		layer := currentLayers[requirement.SourceLayer]
		if layer.SourceLayer != requirement.SourceLayer || layer.Layer.TextureID != requirement.TextureID || layer.ReplaceableID != requirement.ReplaceableID || layer.RawSamplerFlags != requirement.RawSamplerFlags {
			return nil, fmt.Errorf("RIBB源层与纹理需求不符")
		}
		if layer.Layer.FilterMode > 6 || layer.Layer.Shading&2 != 0 || layer.Layer.Shading&^uint32(0xf3) != 0 {
			return nil, fmt.Errorf("RIBB源层filter=%d/shading=%#x没有完整消费者", layer.Layer.FilterMode, layer.Layer.Shading)
		}
		tex := requirement.Source
		name := tex.Path
		if tex.ReplaceableID != requirement.ReplaceableID || tex.Flags != requirement.RawSamplerFlags {
			return nil, fmt.Errorf("RIBB层TEXS来源漂移")
		}
		if modelTextureOverride(profile) && profile.TextureID == requirement.ReplaceableID {
			name = profile.TextureFile
		} else if profile != nil && profile.teamColorKnown && (requirement.ReplaceableID == 1 || requirement.ReplaceableID == 2) {
			name = modelTeamTexture(profile, requirement.ReplaceableID)
		}
		if name == "" {
			switch tex.ReplaceableID {
			case 1:
				name = modelTeamTexture(profile, 1)
			case 2:
				name = modelTeamTexture(profile, 2)
			default:
				return nil, fmt.Errorf("RIBB源层%d/%d TEXS%d没有实际路径/已证替换", requirement.SourceOrdinal, requirement.SourceLayer, requirement.TextureID)
			}
		}
		flags, e := classicSamplerFlags(requirement.RawSamplerFlags)
		if e != nil {
			return nil, e
		}
		texture, source, substitution, e := i.classicTexture(name, requirement.RawSamplerFlags, flags, requirement.ReplaceableID)
		if e != nil {
			return nil, e
		}
		if substitution.Feature != "" {
			mark(substitution.Feature, "RIBB "+substitution.Detail)
		}
		var identity bytes.Buffer
		identity.WriteString("R16-ribbon-source-layer-texture-v1\x00")
		identity.Write(source[:])
		for _, v := range []uint32{requirement.SourceOrdinal, requirement.SourceLayer, uint32(requirement.TextureID), requirement.ReplaceableID, requirement.RawSamplerFlags} {
			binary.Write(&identity, binary.LittleEndian, v)
		}
		sourceKey := render.LogicalSourceKey(sha256.Sum256(identity.Bytes()))
		binding := render.RibbonTextureBinding{SourceOrdinal: requirement.SourceOrdinal, LayerOrdinal: requirement.SourceLayer, ReplaceableID: requirement.ReplaceableID, Binding: render.ModelTextureBinding{TextureID: uint32(requirement.TextureID), Texture: texture, NativeSamplerFlags: flags, SourceKey: sourceKey}}
		out = append(out, binding)
		for _, v := range []uint32{binding.SourceOrdinal, binding.LayerOrdinal, binding.ReplaceableID, binding.Binding.TextureID, binding.Binding.NativeSamplerFlags} {
			binary.Write(canonical, binary.LittleEndian, v)
		}
		canonical.Write(binding.Binding.Texture[:])
		canonical.Write(binding.Binding.SourceKey[:])
	}
	return out, nil
}

package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"sort"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 每源emitter独立绑定；own ReplaceableID不改写TEXS声明或借主网格目录。
func (i *importer) pre2Textures(definition *mdx.PRE2Definition, profile *Profile, canonical *bytes.Buffer) ([]render.PRE2TextureBinding, error) {
	bindings := make(map[uint32]render.ModelTextureBinding)
	for _, requirement := range definition.PRE2TextureRequirements() {
		tex := requirement.Source
		name := tex.Path
		if modelTextureOverride(profile) && profile.TextureID == requirement.ReplaceableID {
			name = profile.TextureFile
		}
		if name == "" {
			switch tex.ReplaceableID {
			case 1:
				name = `ReplaceableTextures\TeamColor\TeamColor00.blp`
			case 2:
				name = `ReplaceableTextures\TeamGlow\TeamGlow15.blp`
			default:
				return nil, fmt.Errorf("TEXS%d缺少实际路径/可达替换，声明replace=%d emitter own=%d", requirement.TextureID, tex.ReplaceableID, requirement.ReplaceableID)
			}
		}
		flags, err := classicSamplerFlags(requirement.RawSamplerFlags)
		if err != nil {
			return nil, err
		}
		texture, source, err := i.classicTexture(name, requirement.RawSamplerFlags, flags, tex.ReplaceableID)
		if err != nil {
			return nil, err
		}
		for _, ordinal := range requirement.ReferencedBy {
			var identity bytes.Buffer
			identity.WriteString("R13-pre2-emitter-texture-v1\x00")
			identity.Write(source[:])
			binary.Write(&identity, binary.LittleEndian, ordinal)
			binary.Write(&identity, binary.LittleEndian, requirement.TextureID)
			binary.Write(&identity, binary.LittleEndian, requirement.ReplaceableID)
			binary.Write(&identity, binary.LittleEndian, tex.ReplaceableID)
			key := sha256.Sum256(identity.Bytes())
			binding := render.ModelTextureBinding{TextureID: requirement.TextureID, Texture: texture, NativeSamplerFlags: flags, SourceKey: render.LogicalSourceKey(key)}
			if old, present := bindings[ordinal]; present && old != binding {
				return nil, fmt.Errorf("PRE2源emitter%d出现冲突绑定", ordinal)
			}
			bindings[ordinal] = binding
		}
	}
	var out []render.PRE2TextureBinding
	for _, emitter := range definition.PRE2Emitters() {
		binding, ok := bindings[emitter.SourceOrdinal]
		if !ok {
			return nil, fmt.Errorf("PRE2源emitter%d没有完整可信纹理绑定", emitter.SourceOrdinal)
		}
		out = append(out, render.PRE2TextureBinding{SourceOrdinal: emitter.SourceOrdinal, Binding: binding})
	}
	sort.Slice(out, func(a, b int) bool { return out[a].SourceOrdinal < out[b].SourceOrdinal })
	for _, binding := range out {
		binary.Write(canonical, binary.LittleEndian, binding.SourceOrdinal)
		binary.Write(canonical, binary.LittleEndian, binding.Binding.TextureID)
		canonical.Write(binding.Binding.Texture[:])
		canonical.Write(binding.Binding.SourceKey[:])
		binary.Write(canonical, binary.LittleEndian, binding.Binding.NativeSamplerFlags)
	}
	return out, nil
}

// 同KKWE 54A1B0/605920公共门；实际替换不要求源TEXS.Path为空，不改变采样标志。
func modelTextureOverride(profile *Profile) bool {
	return profile != nil && profile.TextureID != 0 && profile.TextureFile != "" && profile.TextureFile[0] != '_'
}

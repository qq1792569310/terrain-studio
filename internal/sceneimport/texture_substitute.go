package sceneimport

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// textureSubstitution非空表示已换替代纹理；Feature区分未绑定源值、缺失与坏读，调用者按原分类记诊断。
type textureSubstitution struct{ Feature, Detail string }

// 原贴图回调197ED0/197F80解码失败时换默认纹理并记“replaced with default”；默认像素未取证，
// V3以1×1不透明白作明确替代（V3政策，待原生证）。用于未绑定、正文不可解、TEXS索引坏值与明确缺失；坏读I/O不走此处。
func (i *importer) substituteTexture(flags uint32) (render.AssetKey, error) {
	pixels := []byte{255, 255, 255, 255}
	if i.modelStage != nil {
		if err := i.modelStage.add(uint64(cap(pixels))); err != nil {
			return render.AssetKey{}, err
		}
	}
	levels := []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: pixels}}
	key := classicTextureIdentity(levels, flags)
	if old, exists := i.textures[key]; exists {
		if i.modelStage != nil {
			i.modelStage.release(uint64(cap(pixels)))
		}
		levels = old.Levels
	}
	i.textures[key] = render.TextureAsset{Key: key, Levels: levels, RepeatU: flags&4 != 0, RepeatV: flags&8 != 0, Sampling: render.SamplingExistingModel, ModelSampler: true, NativeSamplerFlags: flags}
	return key, nil
}

// 空绑定没有实际资源名，不做路径I/O，也不记成文件缺失；原ID与采样声明只区分逻辑来源。
func (i *importer) unboundReplaceableTexture(rawFlags, flags, replaceable uint32) (render.AssetKey, render.LogicalSourceKey, textureSubstitution, error) {
	key, err := i.substituteTexture(flags)
	if err != nil {
		return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, err
	}
	source := i.logicalSource("classic-texture", "", "", fmt.Sprintf("raw=%d/gx=%d/replace=%d/unbound-substitute=white-1x1-v1", rawFlags, flags, replaceable))
	return key, source, textureSubstitution{"模型源值替代", fmt.Sprintf("replaceable %d未绑定且无默认资源，按V3政策以1×1白替代", replaceable)}, nil
}

// 层TextureID超出TEXS：原6F13CA00不校验即按索引取句柄，未取到纹理的stage按D3D固定管线读作白；
// 这里绑定同一替代纹理并以模型自身来源区分逻辑身份，不冒任何TEXS路径。
func (i *importer) outsideTEXSBinding(actual string, requirement mdx.ClassicTextureRequirement, canonical *bytes.Buffer) (render.ModelTextureBinding, error) {
	flags, err := classicSamplerFlags(0)
	if err != nil {
		return render.ModelTextureBinding{}, err
	}
	key, err := i.substituteTexture(flags)
	if err != nil {
		return render.ModelTextureBinding{}, err
	}
	source := i.logicalSource("classic-texture", fmt.Sprintf("%s#TEXS%d", actual, requirement.TextureID), actual, fmt.Sprintf("outside-texs=%d/gx=%d/substitute=white-1x1-v1", requirement.TextureID, flags))
	binding := render.ModelTextureBinding{TextureID: requirement.TextureID, Texture: key, NativeSamplerFlags: flags, SourceKey: source}
	binary.Write(canonical, binary.LittleEndian, requirement.TextureID)
	canonical.Write(key[:])
	binary.Write(canonical, binary.LittleEndian, flags)
	return binding, nil
}

// TGA与BLP两候选在地图与客户端都明确缺失：原生缺图同样换默认纹理（打开失败分支待原生证），
// 绑定同一替代并按“缺失”记诊断，不降格为坏读；逻辑来源以请求名和缺失声明区分。
func (i *importer) missingTexture(request, base string, rawFlags, flags, replaceable uint32) (render.AssetKey, render.LogicalSourceKey, textureSubstitution, error) {
	key, err := i.substituteTexture(flags)
	if err != nil {
		return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, err
	}
	source := i.logicalSource("classic-texture", request, base+".blp", fmt.Sprintf("raw=%d/gx=%d/replace=%d/missing-substitute=white-1x1-v1", rawFlags, flags, replaceable))
	return key, source, textureSubstitution{"模型贴图缺失替代", fmt.Sprintf("贴图%s明确缺失（地图与客户端均无TGA/BLP），按V3政策以1×1白替代", request)}, nil
}

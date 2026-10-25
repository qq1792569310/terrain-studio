package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type modelIdentity struct {
	Asset  render.AssetKey
	Source render.LogicalSourceKey
}

func normalizedResource(name string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), "/", `\`))
}

// 源身份保请求、实际来源和声明；GPU内容共享不能改变逻辑排序等价类。
func (i *importer) logicalSource(kind, request, actual, declaration string) render.LogicalSourceKey {
	source := i.sources[normalizedResource(actual)]
	origin := source.Source
	if origin == "map" {
		if d, ok := i.doc.(interface{ State() editdoc.State }); ok {
			state := d.State()
			origin += "\x00" + normalizedResource(state.SourcePath) + "\x00" + state.BaseSHA256
		}
	}
	h := sha256.New()
	for _, value := range []string{kind, normalizedResource(request), normalizedResource(actual), origin, source.SHA256, declaration} {
		binary.Write(h, binary.LittleEndian, uint64(len(value)))
		h.Write([]byte(value))
	}
	var key render.LogicalSourceKey
	copy(key[:], h.Sum(nil))
	return key
}

func (i *importer) registerModel(model render.ModelAsset) {
	if i.models == nil {
		i.models = map[modelIdentity]render.ModelAsset{}
	}
	id := modelIdentity{model.Key, model.SourceKey}
	if _, present := i.models[id]; !present {
		i.models[id] = model
		i.modelOrder = append(i.modelOrder, id)
	}
}

func (i *importer) model(profile *Profile) (render.ModelAsset, error) {
	return i.modelRequest(profile, false)
}

func (i *importer) modelRequest(profile *Profile, exact bool) (render.ModelAsset, error) {
	request := strings.ReplaceAll(strings.TrimSpace(profile.Path), `\`, "/")
	base := modelBasename(request)
	candidates := []string{base + strconv.Itoa(int(profile.Variation)) + ".mdx", base + ".mdx", base + strconv.Itoa(int(profile.Variation)) + ".mdl", base + ".mdl"}
	if exact {
		candidates = []string{base + ".mdx", base + ".mdl"}
	}
	var data []byte
	var err error
	actual := ""
	for _, candidate := range candidates {
		data, err = i.read(candidate)
		if err == nil {
			actual = candidate
			break
		}
		if !errors.Is(err, ErrMissing) {
			return render.ModelAsset{}, err
		}
	}
	if actual == "" {
		return render.ModelAsset{}, fmt.Errorf("模型缺失%s：%w", request, err)
	}
	profile.Path = actual
	consumerKey := modelConsumerKey(*profile)
	cacheKey := consumerKey + "|request=" + normalizedResource(request)
	if model, ok := i.modelCache[cacheKey]; ok {
		return model, nil
	}
	format := mdx.ClassicBinaryMDX
	if strings.EqualFold(path.Ext(actual), ".mdl") {
		format = mdx.ClassicTextMDL
	}
	options := mdx.ClassicCompileOptions{Format: format, Target: mdx.ClassicKKWEEditorD3D8}
	definition, err := mdx.CompileClassic(data, options)
	if err != nil && !errors.Is(err, mdx.ErrNoGeometry) {
		return render.ModelAsset{}, fmt.Errorf("模型%s完整定义：%w", actual, err)
	}
	var particle *mdx.PRE2Definition
	var dependencies mdx.ClassicDependencies
	var definitionKey mdx.ClassicDefinitionKey
	var compilerABI uint32
	if definition != nil {
		info := definition.Info()
		dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
	}
	if definition == nil || dependencies.PRE2 {
		particle, err = mdx.CompilePRE2(data, options)
		if err != nil {
			return render.ModelAsset{}, fmt.Errorf("模型%s完整PRE2定义：%w", actual, err)
		}
		info := particle.Info()
		if definition == nil {
			if info.EmitterCount == 0 {
				return render.ModelAsset{}, errors.New("模型既无主网格也无合格PRE2消费者")
			}
			dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
		}
	}
	result := render.ModelAsset{Definition: definition, PRE2: particle, RuntimeSourceKey: i.logicalSource("runtime-model-source-v1", actual, actual, "selected-source-only")}
	result.SourceKey = i.logicalSource("classic-model", request, actual, fmt.Sprintf("format=%d/target=%d/abi=%d/replace=%d/%s", format, mdx.ClassicKKWEEditorD3D8, compilerABI, profile.TextureID, normalizedResource(profile.TextureFile)))
	mark := func(feature, detail string) {
		result.Unsupported = append(result.Unsupported, render.UnsupportedFeature{Feature: feature, Detail: actual + "：" + detail})
	}
	d := dependencies
	if d.PREM || d.RIBB || d.Attachments || d.LocalLights || d.Events || d.Sounds {
		mark("附带消费者未实现", fmt.Sprintf("PREM=%t RIBB=%t 附件=%t 局部灯=%t 事件=%t 声音=%t；保独立消费者资格", d.PREM, d.RIBB, d.Attachments, d.LocalLights, d.Events, d.Sounds))
	}
	// 仅冷检查实际材质消费者，不以初始可见性删除源层。
	var geometry mdx.ClassicGeometry
	if definition != nil {
		geometry = definition.ExportGeometry()
	}
	for _, material := range geometry.Materials {
		if material.RenderMode != 0 {
			return render.ModelAsset{}, fmt.Errorf("模型%s material=%d的RenderMode=%d尚未支持", actual, material.ID, material.RenderMode)
		}
		for _, layer := range material.Layers {
			if layer.FilterMode > 6 || layer.Shading&2 != 0 || layer.Shading&^uint32(0xf3) != 0 {
				return render.ModelAsset{}, fmt.Errorf("模型%s layer=%d的filter=%d/shading=%#x尚未支持", actual, layer.ID, layer.FilterMode, layer.Shading)
			}
		}
	}
	// 所有编译local/GLBS的KMTF可达集均冷载；不按Stand当前TextureID取子集。
	var canonical bytes.Buffer
	canonical.Write(definitionKey[:])
	binary.Write(&canonical, binary.LittleEndian, compilerABI)
	var requirements []mdx.ClassicTextureRequirement
	if definition != nil {
		requirements = definition.TextureRequirements()
	}
	if particle != nil {
		info := particle.Info()
		canonical.Write(info.Key[:])
		binary.Write(&canonical, binary.LittleEndian, info.CompilerABI)
	}
	preparedTextures := map[uint32]render.ModelTextureBinding{}
	for _, requirement := range requirements {
		tex := requirement.Source
		name := tex.Path
		if modelTextureOverride(profile) && profile.TextureID == tex.ReplaceableID {
			name = profile.TextureFile
		}
		if name == "" {
			switch tex.ReplaceableID {
			case 1:
				name = `ReplaceableTextures\TeamColor\TeamColor00.blp`
			case 2:
				name = `ReplaceableTextures\TeamGlow\TeamGlow15.blp`
			default:
				return render.ModelAsset{}, fmt.Errorf("模型%s可达贴图%d的replaceable %d没有明确资源", actual, requirement.TextureID, tex.ReplaceableID)
			}
		}
		flags, err := classicSamplerFlags(tex.Flags)
		if err != nil {
			return render.ModelAsset{}, fmt.Errorf("模型%s贴图%d：%w", actual, requirement.TextureID, err)
		}
		key, sourceKey, err := i.classicTexture(name, tex.Flags, flags, tex.ReplaceableID)
		if err != nil {
			return render.ModelAsset{}, fmt.Errorf("模型%s可达贴图%d：%w", actual, requirement.TextureID, err)
		}
		binding := render.ModelTextureBinding{TextureID: requirement.TextureID, Texture: key, NativeSamplerFlags: flags, SourceKey: sourceKey}
		if previous, exists := preparedTextures[requirement.TextureID]; exists {
			if previous != binding {
				return render.ModelAsset{}, fmt.Errorf("模型%s纹理%d的主网格/PRE2实际绑定冲突", actual, requirement.TextureID)
			}
			continue
		}
		preparedTextures[requirement.TextureID] = binding
		result.Textures = append(result.Textures, binding)
		binary.Write(&canonical, binary.LittleEndian, requirement.TextureID)
		canonical.Write(key[:])
		binary.Write(&canonical, binary.LittleEndian, flags)
	}
	if particle != nil {
		result.PRE2Textures, err = i.pre2Textures(particle, profile, &canonical)
		if err != nil {
			return render.ModelAsset{}, fmt.Errorf("模型%s PRE2纹理：%w", actual, err)
		}
	}
	result.Key = render.AssetKey(sha256.Sum256(canonical.Bytes()))
	for n := range result.Unsupported {
		result.Unsupported[n].Asset = result.Key
	}
	if i.modelConsumer == nil {
		i.modelConsumer = map[string]string{}
	}
	if len(result.Unsupported) > 0 {
		i.modelConsumer[consumerKey] = "主网格已准备，但存在尚未支持的实际模型消费者"
	}
	if i.modelCache == nil {
		i.modelCache = map[string]render.ModelAsset{}
	}
	i.modelCache[cacheKey] = result
	return result, nil
}

// V2 model_texture_policy.go的明确TEXS映射作为补充来源：filter=2，
// 原wrap声明分别移到Gx bit2/3；不是把raw低两位直接当Gx filter。
func classicSamplerFlags(raw uint32) (uint32, error) {
	if raw&^uint32(3) != 0 {
		return 0, fmt.Errorf("TEXS包含未支持采样声明%#x", raw)
	}
	return 2 | (raw&1)<<2 | (raw&2)<<2, nil
}

func (i *importer) classicTexture(name string, rawFlags, flags, replaceable uint32) (render.AssetKey, render.LogicalSourceKey, error) {
	request := strings.ReplaceAll(strings.TrimSpace(name), `\`, "/")
	base := request
	if ext := path.Ext(base); strings.EqualFold(ext, ".tga") || strings.EqualFold(ext, ".blp") {
		base = base[:len(base)-len(ext)]
	}
	var data []byte
	var err error
	actual := ""
	for _, candidate := range []string{base + ".tga", base + ".blp"} {
		data, err = i.read(candidate)
		if err == nil {
			actual = candidate
			break
		}
		if !errors.Is(err, ErrMissing) {
			return render.AssetKey{}, render.LogicalSourceKey{}, err
		}
	}
	if actual == "" {
		return render.AssetKey{}, render.LogicalSourceKey{}, err
	}
	levels, err := textureLevels(actual, data)
	if err != nil {
		return render.AssetKey{}, render.LogicalSourceKey{}, fmt.Errorf("贴图%s：%w", actual, err)
	}
	key := classicTextureIdentity(levels, flags)
	i.textures[key] = render.TextureAsset{Key: key, Levels: levels, RepeatU: flags&4 != 0, RepeatV: flags&8 != 0, Sampling: render.SamplingExistingModel, ModelSampler: true, NativeSamplerFlags: flags}
	source := i.logicalSource("classic-texture", request, actual, fmt.Sprintf("raw=%d/gx=%d/replace=%d/model-quality=2", rawFlags, flags, replaceable))
	return key, source, nil
}

// 模型专用身份覆盖完整最终采样标志，不能沿用旧路径的raw wrap低两位掩码。
func classicTextureIdentity(levels []rendering.TextureMipRGBA, flags uint32) render.AssetKey {
	h := sha256.New()
	h.Write([]byte("classic-model-sampler-v1\x00"))
	h.Write([]byte{1})
	binary.Write(h, binary.LittleEndian, flags)
	content := textureIdentity(levels, 0)
	h.Write(content[:])
	var key render.AssetKey
	copy(key[:], h.Sum(nil))
	return key
}

// 同Doc恢复保原逻辑源序，即使原首实例已删除；内容/来源漂移不能悄悄重分token。
func retainModelSourceOrder(previous, fresh *Prepared) error {
	if previous == nil || fresh == nil {
		return errors.New("恢复缺少原模型目录")
	}
	byID := map[modelIdentity]render.ModelAsset{}
	for _, m := range fresh.Scene.Models {
		key := modelIdentity{m.Key, m.SourceKey}
		if _, ok := byID[key]; ok {
			return errors.New("恢复模型目录重复")
		}
		byID[key] = m
	}
	ordered := make([]render.ModelAsset, 0, len(previous.Scene.Models))
	for _, old := range previous.Scene.Models {
		key := modelIdentity{old.Key, old.SourceKey}
		m, ok := byID[key]
		if !ok {
			return errors.New("同文档恢复模型内容/来源目录改变")
		}
		ordered = append(ordered, m)
		delete(byID, key)
	}
	if len(byID) != 0 {
		return errors.New("同文档恢复引入未审定模型来源")
	}
	fresh.Scene.Models = ordered
	return nil
}

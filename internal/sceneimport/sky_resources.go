package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// R85b：原Sky槽只由JASS SetSkyModel写（work37 docs/334），w3i／tileset不带默认天空。
// V3不执行JASS：静态取war3map.j中首个字符串字面量实参（V3政策，待原生证）；
// null与变量实参不算，没有字面量即与原生“未设天空”同样不画。
var skyModelCall = regexp.MustCompile(`(?i)\bSetSkyModel\s*\(\s*"((?:[^"\\\n]|\\.)*)"\s*\)`)

func scriptSkyModel(script []byte) string {
	m := skyModelCall.FindSubmatch(script)
	if m == nil {
		return ""
	}
	// JASS字符串里路径分隔写作\\。
	return strings.TrimSpace(strings.ReplaceAll(string(m[1]), `\\`, `\`))
}

// 天空失败不阻断开图：原生加载失败也只是不画天空；原因进Unsupported供/v1/state核对。
func (i *importer) prepareSky(p *Prepared) {
	name, err := i.scriptSkyModelName()
	if err == nil && name == "" {
		return
	}
	var sky *render.SkySource
	if err == nil {
		sky, err = i.skySource(name, p)
	}
	if err != nil {
		p.Unsupported = append(p.Unsupported, Unsupported{TypeID: "Sky", Count: 1, Reason: fmt.Sprintf("天空模型%s未画：%v", name, err)})
		return
	}
	p.Scene.Sky = sky
}

func (i *importer) scriptSkyModelName() (string, error) {
	for _, member := range []string{"war3map.j", `scripts\war3map.j`} {
		data, err := i.doc.ReadOriginalMember(member)
		if errors.Is(err, editdoc.ErrMemberNotFound) {
			continue
		}
		if err != nil {
			return "", &ResourceReadError{Path: member, Source: "map", Cause: err}
		}
		return scriptSkyModel(data), nil
	}
	return "", nil
}

func (i *importer) skySource(name string, p *Prepared) (*render.SkySource, error) {
	if p.DNC == nil || p.DNC.Sources[0].Definition == nil {
		return nil, errors.New("天空缺DNC日时节律")
	}
	clock := p.DNC.Sources[0].Definition.Info().Config
	base := modelBasename(strings.ReplaceAll(name, `\`, "/"))
	var data []byte
	actual := ""
	for _, candidate := range []string{base + ".mdx", base + ".mdl"} {
		var err error
		data, err = i.read(candidate)
		if errors.Is(err, ErrMissing) {
			continue
		}
		if err != nil {
			return nil, err
		}
		actual = candidate
		break
	}
	if actual == "" {
		return nil, fmt.Errorf("%w：地图与客户端均无%s.mdx/.mdl", ErrMissing, base)
	}
	format := mdx.ClassicBinaryMDX
	if strings.EqualFold(path.Ext(actual), ".mdl") {
		format = mdx.ClassicTextMDL
	}
	options := mdx.ClassicCompileOptions{Format: format, Target: mdx.ClassicKKWEEditorD3D8}
	// Game材质字保天空作者的NoDepthTest/NoDepthSet/Unfogged/TwoSided原位；单实例不需实时节点姿态。
	definition, err := mdx.CompileClassicGame(data, options, mdx.ClassicMaterialGameD3D9)
	if err != nil {
		return nil, fmt.Errorf("天空网格：%w", err)
	}
	info := definition.Info()
	sky := &render.SkySource{Path: actual, Clock: clock}
	sky.Model = render.ModelAsset{Definition: definition, SourceKey: i.logicalSource("sky-model", name, actual, fmt.Sprintf("format=%d/abi=%d", format, info.CompilerABI))}
	var canonical bytes.Buffer
	canonical.WriteString("v3/sky/1\x00")
	canonical.Write(info.Key[:])
	for _, requirement := range definition.TextureRequirements() {
		// 天空贴图只按TEXS路径取；越界层或replaceable无路径按1×1白（与模型同V3政策）。
		texture := requirement.Source.Path
		if requirement.OutsideTEXS {
			texture = ""
		}
		flags, err := classicSamplerFlags(requirement.Source.Flags)
		if err != nil {
			return nil, fmt.Errorf("天空贴图%d：%w", requirement.TextureID, err)
		}
		key, sourceKey, err := i.skyTexture(texture, requirement.Source.Flags, flags)
		if err != nil {
			return nil, fmt.Errorf("天空贴图%d：%w", requirement.TextureID, err)
		}
		sky.Model.Textures = append(sky.Model.Textures, render.ModelTextureBinding{TextureID: requirement.TextureID, Texture: key, NativeSamplerFlags: flags, SourceKey: sourceKey})
		binary.Write(&canonical, binary.LittleEndian, requirement.TextureID)
		canonical.Write(key[:])
	}
	sky.Model.Key = render.AssetKey(sha256.Sum256(canonical.Bytes()))
	// 天空自身LITE与DNC两槽同族同节律（docs/334）：编为DNC灯定义，逐帧按日时取灯。
	var model *mdx.Model
	if format == mdx.ClassicTextMDL {
		model, err = mdx.ParseMDLSource(data)
	} else {
		model, err = mdx.ParseSource(data)
	}
	if err == nil && len(model.Lights) != 0 {
		if light, e := mdx.CompileDNCGame(model, mdx.ClassicDefinitionKey(sha256.Sum256(data)), options, clock); e == nil {
			sky.Light = light
		} else {
			p.Unsupported = append(p.Unsupported, Unsupported{TypeID: "Sky", Count: 1, Reason: fmt.Sprintf("天空%s自身灯未编（%v），按V3政策不受光", actual, e), MainMeshDisplayed: true})
		}
	}
	return sky, nil
}

// 天空贴图沿模型采样标志；缺失或正文坏按1×1白替代，坏读照常失败。
func (i *importer) skyTexture(name string, rawFlags, flags uint32) (render.AssetKey, render.LogicalSourceKey, error) {
	if name == "" {
		key, err := i.substituteTexture(flags)
		return key, i.logicalSource("sky-texture", "", "", fmt.Sprintf("raw=%d/gx=%d/substitute=white-1x1-v1", rawFlags, flags)), err
	}
	levels, err := i.groundImageLevels(name)
	var content textureContentError
	if errors.Is(err, ErrMissing) || errors.As(err, &content) {
		key, e := i.substituteTexture(flags)
		return key, i.logicalSource("sky-texture", name, name, fmt.Sprintf("raw=%d/gx=%d/substitute=white-1x1-v1", rawFlags, flags)), e
	}
	if err != nil {
		return render.AssetKey{}, render.LogicalSourceKey{}, err
	}
	key := classicTextureIdentity(levels, flags)
	if old, exists := i.textures[key]; exists {
		levels = old.Levels
	}
	i.textures[key] = render.TextureAsset{Key: key, Levels: levels, RepeatU: flags&4 != 0, RepeatV: flags&8 != 0, Sampling: render.SamplingExistingModel, ModelSampler: true, NativeSamplerFlags: flags}
	return key, i.logicalSource("sky-texture", name, name, fmt.Sprintf("raw=%d/gx=%d/model-quality=2", rawFlags, flags)), nil
}

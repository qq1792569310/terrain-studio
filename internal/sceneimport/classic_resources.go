package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const modelSoundFeature = "模型声音未播放"

// 已处理或非视觉诊断保留可见说明，不单独构成缺消费者；其它未支持项仍沿原门。
func modelHandledDiagnostic(feature string) bool {
	switch feature {
	case modelSoundFeature, "模型源法线修复", "模型静态轴心修复", "模型源值替代", "模型贴图坏读替代", "模型贴图缺失替代":
		return true
	}
	return false
}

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

type modelDispatch uint8

const (
	modelDispatchSelectedExtension modelDispatch = iota
	modelDispatchGameShoreMDL
)

type modelRequestEvidence struct {
	Requested, Selected string
	Format              mdx.ClassicFormat
	Source              ResourceSource
}

var errShoreBothMissing = errors.New("岸浪模型的两个候选均明确缺失")
var errShoreCandidateMissing = errors.New("岸浪模型候选已确认缺失")

// 只在原模型的Game岸浪报价点形成，避免后续资源错误被当成原生拒绝。
type shoreNativeBinaryError struct{ cause error }

func (e *shoreNativeBinaryError) Error() string { return e.cause.Error() }
func (e *shoreNativeBinaryError) Unwrap() error { return e.cause }

func (i *importer) model(profile *Profile) (render.ModelAsset, error) {
	model, _, err := i.modelRequestDomain(profile, false, mdx.ClassicMaterialGameD3D9, true, modelDispatchSelectedExtension)
	return model, err
}

func (i *importer) modelRequest(profile *Profile, exact bool) (render.ModelAsset, error) {
	model, _, err := i.modelRequestDomain(profile, exact, mdx.ClassicMaterialLegacy, false, modelDispatchSelectedExtension)
	return model, err
}

func (i *importer) modelGameShore(profile *Profile) (render.ModelAsset, modelRequestEvidence, error) {
	return i.modelRequestDomain(profile, true, mdx.ClassicMaterialGameD3D9, true, modelDispatchGameShoreMDL)
}

// 纯FX缓存只持canonical物理正文；正式Game请求返回独立节点及实际效果策略view。
func gameNodeFXView(model render.ModelAsset) render.ModelAsset {
	model.RootExtent, model.HasRootExtent = modelNodePoseDefinition(model).RootExtent()
	if model.NodeDomain == mdx.ClassicNodeGameArithmetic {
		return model
	}
	model.NodeDomain = mdx.ClassicNodeGameArithmetic
	model.NodePose = modelNodePoseDefinition(model)
	model.SourceKey = render.GameClassicNodeSourceKey(model.SourceKey)
	if model.PRE2 != nil {
		model.VisibilityDomain = mdx.PRE2VisibilityGame
		model.SourceKey = render.GamePRE2VisibilitySourceKey(model.SourceKey)
	}
	if model.Ribbon != nil {
		model.RibbonVisibilityDomain = mdx.RIBBVisibilityGame
		model.SourceKey = render.GameRIBBVisibilitySourceKey(model.SourceKey)
		model.RibbonScalarDomain = mdx.RIBBScalarGame
		model.SourceKey = render.GameRIBBScalarSourceKey(model.SourceKey)
		model.RibbonTextureSlotDomain = mdx.RIBBTextureSlotGame
		model.SourceKey = render.GameRIBBTextureSlotSourceKey(model.SourceKey)
	}
	return model
}

// 别名只借现有定义的共同节点正文，不另编译或取得第四份冷所有权。
func modelNodePoseDefinition(model render.ModelAsset) *mdx.NodePoseDefinition {
	if model.Ribbon != nil {
		return model.Ribbon.NodePoseDefinition()
	}
	if model.Definition != nil {
		return model.Definition.NodePoseDefinition()
	}
	if model.PRE2 != nil {
		return model.PRE2.NodePoseDefinition()
	}
	if model.Attachments != nil {
		return model.Attachments.NodePoseDefinition()
	}
	if model.PREM != nil {
		return model.PREM.NodePoseDefinition()
	}
	if model.Events != nil {
		return model.Events.NodePoseDefinition()
	}
	if model.Lights != nil {
		return model.Lights.NodePoseDefinition()
	}
	return nil
}

func (i *importer) modelRequestDomain(profile *Profile, exact bool, domain mdx.ClassicMaterialDomain, gameSource bool, dispatch modelDispatch) (render.ModelAsset, modelRequestEvidence, error) {
	if profile == nil || domain != mdx.ClassicMaterialLegacy && domain != mdx.ClassicMaterialGameD3D9 {
		return render.ModelAsset{}, modelRequestEvidence{}, errors.New("模型请求或材质域无效")
	}
	if dispatch != modelDispatchSelectedExtension && dispatch != modelDispatchGameShoreMDL ||
		dispatch == modelDispatchGameShoreMDL && (!exact || !gameSource || domain != mdx.ClassicMaterialGameD3D9 || !strings.EqualFold(path.Ext(profile.Path), ".mdl")) {
		return render.ModelAsset{}, modelRequestEvidence{}, errors.New("模型请求分派域无效")
	}
	candidate, err := i.resourceFork()
	if err != nil {
		return render.ModelAsset{}, modelRequestEvidence{}, err
	}
	defer candidate.discardResourceFork()
	candidate.modelStage = &modelPreparationStage{bank: candidate.modelBank()}
	copied := *profile
	model, evidence, err := candidate.loadModelRequest(&copied, exact, domain, gameSource, dispatch)
	if err != nil {
		return render.ModelAsset{}, evidence, err
	}
	// 已登记的同内容／来源正文继续共享；新解析候选由原stage释放，不能为合并目录重复保留。
	if existing, ok := candidate.models[modelIdentity{model.Key, model.SourceKey}]; ok {
		if model.Definition != existing.Definition || model.PRE2 != existing.PRE2 || model.Ribbon != existing.Ribbon || model.Attachments != existing.Attachments || model.PREM != existing.PREM || model.Events != existing.Events || model.Lights != existing.Lights {
			// 新编译正文不进入常驻收据，临时请求缓存也不能继续持有；原暖命中无需清缓存。
			candidate.modelCache = map[string]render.ModelAsset{}
		}
		model = existing
	}
	if err = candidate.billModel(model, exact); err != nil {
		return render.ModelAsset{}, evidence, err
	}
	i.acceptResourceFork(candidate)
	*profile = copied
	return model, evidence, nil
}

func (i *importer) loadModelRequest(profile *Profile, exact bool, domain mdx.ClassicMaterialDomain, gameSource bool, dispatch modelDispatch) (render.ModelAsset, modelRequestEvidence, error) {
	var evidence modelRequestEvidence
	request := strings.ReplaceAll(strings.TrimSpace(profile.Path), `\`, "/")
	evidence.Requested = request
	base := modelBasename(request)
	candidates := []string{base + strconv.Itoa(int(profile.Variation)) + ".mdx", base + ".mdx", base + strconv.Itoa(int(profile.Variation)) + ".mdl", base + ".mdl"}
	if exact {
		candidates = []string{base + ".mdx", base + ".mdl"}
	}
	var data []byte
	var releaseSource func()
	var err error
	actual := ""
	for _, candidate := range candidates {
		if dispatch == modelDispatchGameShoreMDL {
			data, releaseSource, err = i.modelReadShore(candidate)
		} else {
			data, releaseSource, err = i.modelRead(candidate)
		}
		if err == nil {
			actual = candidate
			break
		}
		missing := errors.Is(err, ErrMissing)
		if dispatch == modelDispatchGameShoreMDL {
			missing = errors.Is(err, errShoreCandidateMissing)
		}
		if !missing {
			return render.ModelAsset{}, evidence, err
		}
	}
	if actual == "" {
		if dispatch == modelDispatchGameShoreMDL {
			return render.ModelAsset{}, evidence, fmt.Errorf("%w：%s", errShoreBothMissing, request)
		}
		return render.ModelAsset{}, evidence, fmt.Errorf("模型缺失%s：%w", request, err)
	}
	defer releaseSource()
	profile.Path = actual
	consumerKey := modelConsumerKey(*profile)
	format := mdx.ClassicBinaryMDX
	if dispatch != modelDispatchGameShoreMDL && strings.EqualFold(path.Ext(actual), ".mdl") {
		format = mdx.ClassicTextMDL
	}
	evidence.Selected, evidence.Format, evidence.Source = actual, format, i.source(actual)
	options := mdx.ClassicCompileOptions{Format: format, Target: mdx.ClassicKKWEEditorD3D8}
	var compileQuote mdx.RibbonCompileQuote
	if gameSource {
		if dispatch == modelDispatchGameShoreMDL {
			compileQuote, err = mdx.QuoteGameShoreCompile(data, options, ModelCompileMaxWorkSteps)
		} else {
			compileQuote, err = mdx.QuoteGameNativeKRTX8Compile(data, options, ModelCompileMaxWorkSteps)
		}
		if err != nil {
			if dispatch == modelDispatchGameShoreMDL && errors.Is(err, mdx.ErrNativeBinaryRejected) {
				err = &shoreNativeBinaryError{cause: err}
			}
			return render.ModelAsset{}, evidence, fmt.Errorf("模型%s编译前报价：%w", actual, err)
		}
		if !compileQuote.GameVersionAdmissible {
			return render.ModelAsset{}, evidence, fmt.Errorf("模型%s的Game源缺有效VERS或在首版本前包含非空LITE", actual)
		}
	}
	// 已读源的真实身份入缓存键；同路径新正文不得复用旧定义掩盖坏值。
	source := i.source(actual)
	legacyCacheKey := fmt.Sprintf("%s|request=%s|source=%q/%s/%d|format=%d", consumerKey, normalizedResource(request), source.Source, source.SHA256, source.Bytes, format)
	canonicalCacheKey := legacyCacheKey
	if gameSource && compileQuote.NativeKRTX8Layout {
		// 只有真实RIBB属性可能按两种stride解释时才分开纯效果正文。
		canonicalCacheKey += "|ribb-krtx-native8-v1"
	}
	gameOnlyCacheKey := canonicalCacheKey + "|source=game-only"
	cacheKey := canonicalCacheKey
	if domain == mdx.ClassicMaterialGameD3D9 {
		cacheKey += "|material=game-d3d9-v3"
	}
	if gameSource {
		cacheKey += "|scalar=game|node=game-arithmetic-v7"
	}
	bodyKey := fmt.Sprintf("unit-compiled-body|%s|source=%q/%s/%d|format=%d/material=%d/game=%t/native8=%t", normalizedResource(actual), source.Source, source.SHA256, source.Bytes, format, domain, gameSource, compileQuote.NativeKRTX8Layout)
	if profile.teamColorKnown {
		cacheKey += fmt.Sprintf("|team-color=%d", profile.teamColor)
	}
	if model, ok := i.modelCache[cacheKey]; ok {
		model.RootExtent, model.HasRootExtent = modelNodePoseDefinition(model).RootExtent()
		if gameSource && model.Definition == nil {
			return gameNodeFXView(model), evidence, nil
		}
		return model, evidence, nil
	}
	// Game源先核自己的版本资格；无主网格时才借用对应纯效果槽。
	if gameSource && !profile.teamColorKnown {
		if model, ok := i.modelCache[gameOnlyCacheKey]; ok && model.Definition == nil {
			return gameNodeFXView(model), evidence, nil
		}
		if model, ok := i.modelCache[canonicalCacheKey]; ok && model.Definition == nil {
			return gameNodeFXView(model), evidence, nil
		}
	}
	body, bodyKnown := i.modelCache[bodyKey]
	bodyKnown = bodyKnown && (profile.teamColorKnown || gameSource && (body.Attachments != nil || body.PREM != nil || body.Events != nil || body.Lights != nil))
	var definition *mdx.ClassicDefinition
	var particle *mdx.PRE2Definition
	var ribbon *mdx.RibbonDefinition
	var attachments *mdx.AttachmentDefinition
	var lights *mdx.LocalLightDefinition
	var prem *mdx.PREMDefinition
	var events *mdx.EventDefinition
	var dependencies mdx.ClassicDependencies
	var definitionKey mdx.ClassicDefinitionKey
	var compilerABI uint32
	actualTyped := uint64(0)
	if !bodyKnown {
		if !gameSource {
			compileQuote, err = mdx.QuoteRibbonCompile(data, options, ModelCompileMaxWorkSteps)
			if err != nil {
				return render.ModelAsset{}, evidence, fmt.Errorf("模型%s编译前报价：%w", actual, err)
			}
		}
		if err = i.modelStage.add(compileQuote.WorkspacePeakUpper); err != nil {
			return render.ModelAsset{}, evidence, err
		}
		if gameSource {
			var compiled mdx.GameModelDefinitions
			compiled, err = mdx.CompileGameModelNativeKRTX8(data, options, mdx.RibbonCompileBudget{MaxWorkspaceBytes: compileQuote.WorkspacePeakUpper, MaxRetainedBytes: compileQuote.RetainedUpper, MaxWorkSteps: ModelCompileMaxWorkSteps})
			definition, particle, ribbon, attachments, lights, prem, events = compiled.Classic, compiled.PRE2, compiled.Ribbon, compiled.Attachments, compiled.Lights, compiled.PREM, compiled.Events
		} else {
			definition, err = mdx.CompileClassic(data, options, domain)
		}
		if err != nil && !errors.Is(err, mdx.ErrNoGeometry) {
			return render.ModelAsset{}, evidence, fmt.Errorf("模型%s完整定义：%w", actual, err)
		}
		if definition != nil {
			info := definition.Info()
			dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
		}
		if !gameSource && (dependencies.RIBB || definition == nil && compileQuote.EmitterUpper != 0) {
			budget := mdx.RibbonCompileBudget{MaxWorkspaceBytes: compileQuote.WorkspacePeakUpper, MaxRetainedBytes: compileQuote.RetainedUpper, MaxWorkSteps: ModelCompileMaxWorkSteps}
			if gameSource {
				ribbon, err = mdx.CompileRibbonGameNativeKRTX8(data, options, budget)
			} else {
				ribbon, err = mdx.CompileRibbon(data, options, budget)
			}
			if err != nil {
				return render.ModelAsset{}, evidence, fmt.Errorf("模型%s完整RIBB定义：%w", actual, err)
			}
			if definition == nil {
				info := ribbon.Info()
				dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
			}
		}
		if !gameSource && (dependencies.PRE2 || definition == nil && ribbon == nil) {
			if gameSource {
				particle, err = mdx.CompilePRE2GameNativeKRTX8(data, options)
			} else {
				particle, err = mdx.CompilePRE2(data, options)
			}
			if err != nil {
				return render.ModelAsset{}, evidence, fmt.Errorf("模型%s完整PRE2定义：%w", actual, err)
			}
			if definition == nil && ribbon == nil {
				info := particle.Info()
				dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
			}
		}
		if particle != nil && particle.Info().EmitterCount == 0 {
			particle = nil
			dependencies.PRE2 = false
		}
		if definition == nil && particle == nil && ribbon == nil && attachments == nil && prem == nil && (events == nil || events.Info().VisualCount == 0) && (lights == nil || lights.Info().LightCount == 0) {
			return render.ModelAsset{}, evidence, errors.New("模型没有合格GEOS/PRE2/RIBB/ATCH/PREM、可视EVTS或LITE消费者")
		}
		if definition != nil {
			actualTyped += definition.Info().RetainedBytes
		}
		if particle != nil {
			actualTyped += particle.Info().RetainedBytes
		}
		if ribbon != nil {
			actualTyped += ribbon.Info().RetainedBytes
		}
		if attachments != nil {
			actualTyped += attachments.Info().RetainedBytes
		}
		if lights != nil {
			actualTyped += lights.Info().RetainedBytes
		}
		if prem != nil {
			actualTyped += prem.Info().RetainedBytes
		}
		if events != nil {
			actualTyped += events.Info().RetainedBytes
		}
		if actualTyped > compileQuote.WorkspacePeakUpper {
			return render.ModelAsset{}, evidence, errors.New("模型typed正文超过编译前峰值报价")
		}
		i.modelStage.release(compileQuote.WorkspacePeakUpper - actualTyped)
	} else {
		definition, particle, ribbon, attachments, lights, prem, events = body.Definition, body.PRE2, body.Ribbon, body.Attachments, body.Lights, body.PREM, body.Events
		if definition != nil {
			info := definition.Info()
			dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
		} else if ribbon != nil {
			info := ribbon.Info()
			dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
		} else if particle != nil {
			info := particle.Info()
			dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
		}
		if definition != nil {
			actualTyped += definition.Info().RetainedBytes
		}
		if particle != nil {
			actualTyped += particle.Info().RetainedBytes
		}
		if ribbon != nil {
			actualTyped += ribbon.Info().RetainedBytes
		}
		if attachments != nil {
			actualTyped += attachments.Info().RetainedBytes
		}
		if lights != nil {
			actualTyped += lights.Info().RetainedBytes
		}
		if prem != nil {
			actualTyped += prem.Info().RetainedBytes
		}
		if events != nil {
			actualTyped += events.Info().RetainedBytes
		}
	}
	if definition != nil {
		info := definition.Info()
		dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
	} else if ribbon != nil {
		info := ribbon.Info()
		dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
	} else if particle != nil {
		info := particle.Info()
		dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
	} else if attachments != nil {
		info := attachments.Info()
		dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
	} else if prem != nil {
		info := prem.Info()
		dependencies, definitionKey, compilerABI = info.Dependencies, info.Key, info.CompilerABI
	} else if events != nil {
		info := events.Info()
		definitionKey, compilerABI = info.Key, info.CompilerABI
		dependencies.Events, dependencies.LocalLights = info.VisualCount != 0, lights != nil
	} else if lights != nil {
		info := lights.Info()
		definitionKey, compilerABI = info.Key, info.CompilerABI
		dependencies.LocalLights = true
	}
	// 材质只读借用冻结几何；需求getter仍有自有副本，保原联合临时上界。
	exportUpper, quoteErr := modelMul(actualTyped, 2)
	if quoteErr != nil {
		return render.ModelAsset{}, evidence, quoteErr
	}
	if err = i.modelStage.add(exportUpper); err != nil {
		return render.ModelAsset{}, evidence, err
	}
	defer i.modelStage.release(exportUpper)

	result := render.ModelAsset{Definition: definition, PRE2: particle, Ribbon: ribbon, Attachments: attachments, Lights: lights, PREM: prem, Events: events, RuntimeSourceKey: i.logicalSource("runtime-model-source-v1", actual, actual, "selected-source-only")}
	// 共同节点已在同次解析保存原MODL头；纯FX与缓存命中都不另编译或借缺失Classic。
	result.RootExtent, result.HasRootExtent = modelNodePoseDefinition(result).RootExtent()
	declaration := fmt.Sprintf("format=%d/target=%d/abi=%d/replace=%d/%s", format, mdx.ClassicKKWEEditorD3D8, compilerABI, profile.TextureID, normalizedResource(profile.TextureFile))
	if profile.teamColorKnown {
		declaration += fmt.Sprintf("/team-color=%d", profile.teamColor)
	}
	result.SourceKey = i.logicalSource("classic-model", request, actual, declaration)
	if definition != nil && domain == mdx.ClassicMaterialGameD3D9 {
		result.SourceKey = render.GameClassicMaterialSourceKey(result.SourceKey)
	}
	if definition != nil && definition.Info().ScalarDomain == mdx.ClassicScalarGame {
		result.SourceKey = render.GameClassicScalarSourceKey(result.SourceKey)
	}
	if definition != nil {
		result.NodeDomain = definition.Info().NodeDomain
		if result.NodeDomain == mdx.ClassicNodeGameArithmetic {
			result.SourceKey = render.GameClassicNodeSourceKey(result.SourceKey)
		}
	}
	if definition != nil && gameSource && particle != nil {
		result.VisibilityDomain = mdx.PRE2VisibilityGame
		result.SourceKey = render.GamePRE2VisibilitySourceKey(result.SourceKey)
	}
	if definition != nil && gameSource && ribbon != nil {
		result.RibbonVisibilityDomain = mdx.RIBBVisibilityGame
		result.SourceKey = render.GameRIBBVisibilitySourceKey(result.SourceKey)
		result.RibbonScalarDomain = mdx.RIBBScalarGame
		result.SourceKey = render.GameRIBBScalarSourceKey(result.SourceKey)
		result.RibbonTextureSlotDomain = mdx.RIBBTextureSlotGame
		result.SourceKey = render.GameRIBBTextureSlotSourceKey(result.SourceKey)
	}
	if result.NodeDomain == mdx.ClassicNodeGameArithmetic {
		result.NodePose = modelNodePoseDefinition(result)
		if result.NodePose == nil {
			return render.ModelAsset{}, evidence, errors.New("Game模型缺少同源共同节点定义")
		}
		poseKey := result.NodePose.Info().Key
		var poses [7]*mdx.NodePoseDefinition
		if definition != nil {
			poses[0] = definition.NodePoseDefinition()
		}
		if particle != nil {
			poses[1] = particle.NodePoseDefinition()
		}
		if ribbon != nil {
			poses[2] = ribbon.NodePoseDefinition()
		}
		if attachments != nil {
			poses[3] = attachments.NodePoseDefinition()
		}
		if prem != nil {
			poses[4] = prem.NodePoseDefinition()
		}
		if events != nil {
			poses[5] = events.NodePoseDefinition()
		}
		if lights != nil {
			poses[6] = lights.NodePoseDefinition()
		}
		for _, pose := range poses {
			if pose != nil && pose.Info().Key != poseKey {
				return render.ModelAsset{}, evidence, errors.New("同源消费者的共同节点计划不符")
			}
		}
	}
	mark := func(feature, detail string) {
		result.Unsupported = append(result.Unsupported, render.UnsupportedFeature{Feature: feature, Detail: actual + "：" + detail})
	}
	d := dependencies
	// R80／R79／R84：Game聚合已编LITE、PREM或EVTS时对应项有实际消费者；Legacy入口仍无。
	// 事件只指无消费者的可视EVTS；MRF/MRD等其它类单列，声音另记非视觉诊断。
	localLights := d.LocalLights && lights == nil
	visualEvents, otherEvents, sounds := d.Events && events == nil, uint32(0), d.Sounds
	if events != nil {
		info := events.Info()
		otherEvents, sounds = info.UnsupportedCount, sounds || info.SoundCount != 0
	}
	if d.PREM && prem == nil || d.Attachments && attachments == nil || localLights || visualEvents || otherEvents != 0 {
		mark("附带消费者未实现", fmt.Sprintf("PREM=%t 附件=%t 局部灯=%t 事件=%t 其它事件=%d；保独立消费者资格", d.PREM && prem == nil, d.Attachments && attachments == nil, localLights, visualEvents, otherEvents))
	}
	if sounds {
		mark(modelSoundFeature, "声音=true；非视觉声音描述当前不播放，不影响模型编辑资格")
	}
	// 仅冷检查实际材质消费者，不以初始可见性删除源层。
	var geometry mdx.ClassicGeometry
	if definition != nil {
		geometry = definition.BorrowGeometry()
	}
	for _, material := range geometry.Materials {
		// Game普通CModel保父原字交现层消费者；Legacy仍只准0/1。
		if domain == mdx.ClassicMaterialLegacy && material.RenderMode&^uint32(1) != 0 {
			return render.ModelAsset{}, evidence, fmt.Errorf("模型%s material=%d的RenderMode=%d尚未支持", actual, material.ID, material.RenderMode)
		}
		for _, layer := range material.Layers {
			// Game保原字交既有default／实际位消费者；Legacy保持原资格。
			if domain == mdx.ClassicMaterialLegacy && (layer.FilterMode > 6 || layer.Shading&2 != 0 || layer.Shading&^uint32(0xf3) != 0) {
				return render.ModelAsset{}, evidence, fmt.Errorf("模型%s layer=%d的filter=%d/shading=%#x尚未支持", actual, layer.ID, layer.FilterMode, layer.Shading)
			}
		}
	}
	// 所有编译local/GLBS的KMTF可达集均冷载；不按Stand当前TextureID取子集。
	var canonical bytes.Buffer
	canonical.Write(definitionKey[:])
	binary.Write(&canonical, binary.LittleEndian, compilerABI)
	if result.HasRootExtent {
		canonical.WriteString("declared-root-extent/1\x00")
		for _, value := range [7]float32{result.RootExtent.Radius, result.RootExtent.Minimum[0], result.RootExtent.Minimum[1], result.RootExtent.Minimum[2], result.RootExtent.Maximum[0], result.RootExtent.Maximum[1], result.RootExtent.Maximum[2]} {
			_ = binary.Write(&canonical, binary.LittleEndian, math.Float32bits(value))
		}
	}
	var requirements []mdx.ClassicTextureRequirement
	if definition != nil {
		requirements = definition.TextureRequirements()
	}
	if particle != nil {
		info := particle.Info()
		canonical.Write(info.Key[:])
		binary.Write(&canonical, binary.LittleEndian, info.CompilerABI)
	}
	if ribbon != nil {
		info := ribbon.Info()
		canonical.Write(info.Key[:])
		binary.Write(&canonical, binary.LittleEndian, info.CompilerABI)
	}
	if attachments != nil {
		info := attachments.Info()
		canonical.Write(info.Key[:])
		binary.Write(&canonical, binary.LittleEndian, info.CompilerABI)
		result.AttachmentModels, err = i.attachmentModels(actual, profile, attachments, &canonical, &result.Unsupported)
		if err != nil {
			return render.ModelAsset{}, evidence, err
		}
	}
	if lights != nil {
		info := lights.Info()
		canonical.Write(info.Key[:])
		binary.Write(&canonical, binary.LittleEndian, info.CompilerABI)
	}
	if prem != nil {
		info := prem.Info()
		canonical.Write(info.Key[:])
		binary.Write(&canonical, binary.LittleEndian, info.CompilerABI)
		result.PREMModels, err = i.premModels(actual, profile, prem, &canonical, &result.Unsupported)
		if err != nil {
			return render.ModelAsset{}, evidence, err
		}
	}
	if events != nil {
		info := events.Info()
		canonical.Write(info.Key[:])
		binary.Write(&canonical, binary.LittleEndian, info.CompilerABI)
		result.EventResources, err = i.eventResources(actual, profile, events, &canonical, &result.Unsupported)
		if err != nil {
			return render.ModelAsset{}, evidence, err
		}
	}
	if definition != nil && definition.Info().SourceNormalsRepaired {
		mark("模型源法线修复", "GEOS源法线缺失或含非有限值，按V3政策由三角形重建后照画")
	}
	if definition != nil && definition.Info().SourcePivotsRepaired {
		mark("模型静态轴心修复", "静态Game源PIVT非有限分量已在冷加载时置0后照画，原资源不变")
	}
	preparedTextures := map[uint32]render.ModelTextureBinding{}
	for _, requirement := range requirements {
		if requirement.OutsideTEXS {
			binding, err := i.outsideTEXSBinding(actual, requirement, &canonical)
			if err != nil {
				return render.ModelAsset{}, evidence, err
			}
			mark("模型源值替代", fmt.Sprintf("层TextureID %d超出TEXS（坏值），按V3政策绑定1×1白替代", requirement.TextureID))
			preparedTextures[requirement.TextureID] = binding
			result.Textures = append(result.Textures, binding)
			continue
		}
		tex := requirement.Source
		name := tex.Path
		if modelTextureOverride(profile) && profile.TextureID == tex.ReplaceableID {
			name = profile.TextureFile
		} else if profile.teamColorKnown && (tex.ReplaceableID == 1 || tex.ReplaceableID == 2) {
			name = modelTeamTexture(profile, tex.ReplaceableID)
		}
		if name == "" {
			switch tex.ReplaceableID {
			case 1:
				name = modelTeamTexture(profile, 1)
			case 2:
				name = modelTeamTexture(profile, 2)
			}
		}
		flags, err := classicSamplerFlags(tex.Flags)
		if err != nil {
			return render.ModelAsset{}, evidence, fmt.Errorf("模型%s贴图%d：%w", actual, requirement.TextureID, err)
		}
		key, sourceKey, substitution, err := i.classicTexture(name, tex.Flags, flags, tex.ReplaceableID)
		if err != nil {
			return render.ModelAsset{}, evidence, fmt.Errorf("模型%s可达贴图%d：%w", actual, requirement.TextureID, err)
		}
		if substitution.Feature != "" {
			mark(substitution.Feature, substitution.Detail)
		}
		binding := render.ModelTextureBinding{TextureID: requirement.TextureID, Texture: key, NativeSamplerFlags: flags, SourceKey: sourceKey}
		if previous, exists := preparedTextures[requirement.TextureID]; exists {
			if previous != binding {
				return render.ModelAsset{}, evidence, fmt.Errorf("模型%s纹理%d的主网格/PRE2实际绑定冲突", actual, requirement.TextureID)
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
		result.PRE2Textures, err = i.pre2Textures(particle, profile, &canonical, mark)
		if err != nil {
			return render.ModelAsset{}, evidence, fmt.Errorf("模型%s PRE2纹理：%w", actual, err)
		}
	}
	if ribbon != nil {
		result.RibbonTextures, err = i.ribbonTextures(ribbon, profile, &canonical, mark)
		if err != nil {
			return render.ModelAsset{}, evidence, fmt.Errorf("模型%s RIBB全层纹理：%w", actual, err)
		}
	}
	result.Key = render.AssetKey(sha256.Sum256(canonical.Bytes()))
	for n := range result.Unsupported {
		result.Unsupported[n].Asset = result.Key
	}
	if i.modelConsumer == nil {
		i.modelConsumer = map[string]string{}
	}
	for _, feature := range result.Unsupported {
		if !modelHandledDiagnostic(feature.Feature) {
			i.modelConsumer[consumerKey] = "主网格已准备，但存在尚未支持的实际模型消费者"
			break
		}
	}
	if i.modelCache == nil {
		i.modelCache = map[string]render.ModelAsset{}
	}
	if definition == nil && attachments == nil && prem == nil && !profile.teamColorKnown {
		legacyEligible := !gameSource || format == mdx.ClassicTextMDL
		// 新无五类provider只有Game编译／运行消费者，MDL也不能占Legacy共享槽。
		if particle == nil && ribbon == nil {
			legacyEligible = false
		}
		if !legacyEligible && particle != nil {
			legacyEligible = particle.Info().SourceVersion == 800
		} else if !legacyEligible && ribbon != nil {
			legacyEligible = ribbon.Info().SourceVersion == 800
		}
		if legacyEligible {
			cacheKey = canonicalCacheKey
		} else {
			cacheKey = gameOnlyCacheKey
		}
	}
	i.modelCache[cacheKey] = result
	if profile.teamColorKnown || attachments != nil || prem != nil || events != nil || lights != nil {
		i.modelCache[bodyKey] = render.ModelAsset{Definition: definition, PRE2: particle, Ribbon: ribbon, Attachments: attachments, Lights: lights, PREM: prem, Events: events, NodePose: modelNodePoseDefinition(result), HasRootExtent: result.HasRootExtent, RootExtent: result.RootExtent}
	}
	if gameSource && definition == nil {
		return gameNodeFXView(result), evidence, nil
	}
	return result, evidence, nil
}

// V2 model_texture_policy.go的明确TEXS映射作为补充来源：filter=2，
// 原wrap声明分别移到Gx bit2/3；不是把raw低两位直接当Gx filter。
func classicSamplerFlags(raw uint32) (uint32, error) {
	if raw&^uint32(3) != 0 {
		return 0, fmt.Errorf("TEXS包含未支持采样声明%#x", raw)
	}
	return 2 | (raw&1)<<2 | (raw&2)<<2, nil
}

type classicTextureRequest struct {
	base  string
	flags uint32
}

type classicTextureCached struct {
	key       render.AssetKey
	extension string
	source    ResourceSource
}

// 第三返回值非空表示已换替代纹理（未绑定、明确缺失或正文不可解），调用者按其Feature记诊断。
func (i *importer) classicTexture(name string, rawFlags, flags, replaceable uint32) (render.AssetKey, render.LogicalSourceKey, textureSubstitution, error) {
	if i.ctx != nil {
		if err := i.ctx.Err(); err != nil {
			return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, err
		}
	}
	request := strings.ReplaceAll(strings.TrimSpace(name), `\`, "/")
	if request == "" {
		request = modelReplaceablePath(replaceable)
		if request == "" {
			return i.unboundReplaceableTexture(rawFlags, flags, replaceable)
		}
	}
	base := request
	if ext := path.Ext(base); strings.EqualFold(ext, ".tga") || strings.EqualFold(ext, ".blp") {
		base = base[:len(base)-len(ext)]
	}
	cacheKey := classicTextureRequest{base: normalizedResource(base), flags: flags}
	if cached, ok := i.classicTextureCache[cacheKey]; ok {
		actual := base + cached.extension
		if i.modelStage != nil {
			quote := uint64(unsafe.Sizeof(ResourceSource{})) + uint64(len(actual)+len(cached.source.Source))*2 + 320
			if err := i.modelStage.add(quote); err != nil {
				return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, err
			}
			if i.modelStage.sources == nil {
				i.modelStage.sources = map[string]ResourceSource{}
			}
			i.modelStage.sources[cached.source.Path] = cached.source
		}
		i.sources[normalizedResource(actual)] = cached.source
		source := i.logicalSource("classic-texture", request, actual, fmt.Sprintf("raw=%d/gx=%d/replace=%d/model-quality=2", rawFlags, flags, replaceable))
		return cached.key, source, textureSubstitution{}, nil
	}
	var data []byte
	var sourceLease *modelEncodedLease
	var err error
	actual := ""
	selectedExtension := ""
	for _, extension := range []string{".tga", ".blp"} {
		candidate := base + extension
		data, sourceLease, err = i.modelReadClassicTextureLease(candidate)
		if err == nil {
			actual = candidate
			selectedExtension = extension
			break
		}
		if !errors.Is(err, ErrMissing) {
			return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, err
		}
	}
	if actual == "" {
		return i.missingTexture(request, base, rawFlags, flags, replaceable)
	}
	defer sourceLease.close()
	validateJPEG := economicModelJPEG(actual, data)
	levels, err := textureLevelsWithJPEGValidation(actual, data, validateJPEG, i.modelStage)
	var content textureContentError
	if errors.As(err, &content) {
		key, substituteErr := i.substituteTexture(flags)
		if substituteErr != nil {
			return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, substituteErr
		}
		source := i.logicalSource("classic-texture", request, actual, fmt.Sprintf("raw=%d/gx=%d/replace=%d/bad-read-substitute=white-1x1-v1", rawFlags, flags, replaceable))
		return key, source, textureSubstitution{"模型贴图坏读替代", fmt.Sprintf("贴图%s坏读（%v），按V3政策以1×1白替代", actual, err)}, nil
	}
	if err != nil {
		return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, fmt.Errorf("贴图%s：%w", actual, err)
	}
	var key render.AssetKey
	if validateJPEG {
		key = classicEncodedJPEGTextureIdentity(data, levels, flags)
	} else {
		key = classicTextureIdentity(levels, flags)
	}
	if i.modelStage != nil {
		quote, e := modelSum(uint64(unsafe.Sizeof(cacheKey)), uint64(unsafe.Sizeof(classicTextureCached{})), uint64(len(cacheKey.base)), 320)
		if e != nil {
			return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, e
		}
		if e = i.modelStage.add(quote); e != nil {
			return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, e
		}
	}
	var rgbaBytes, rgbaCapacity uint64
	for _, level := range levels {
		if validateJPEG {
			// 对应逐级暂留的RGBA准入额度，不是实际像素容量。
			rgbaBytes += uint64(level.Width) * uint64(level.Height) * 4
		} else {
			rgbaBytes += uint64(len(level.Pixels))
			rgbaCapacity += uint64(cap(level.Pixels))
		}
	}
	if _, exists := i.textures[key]; exists {
		if i.modelStage != nil {
			if validateJPEG {
				i.modelStage.release(rgbaBytes)
			} else {
				for _, level := range levels {
					i.modelStage.release(uint64(cap(level.Pixels)))
				}
			}
		}
	} else {
		asset := render.TextureAsset{Key: key, Levels: levels, RepeatU: flags&4 != 0, RepeatV: flags&8 != 0, Sampling: render.SamplingExistingModel, ModelSampler: true, NativeSamplerFlags: flags}
		if strings.EqualFold(path.Ext(actual), ".blp") && string(data[:4]) == "BLP1" {
			descriptors, e := modelMul(uint64(len(levels)), uint64(unsafe.Sizeof(rendering.TextureMipRGBA{})))
			if e != nil {
				return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, e
			}
			sourceQuote, e := modelSum(uint64(cap(data)), descriptors, 256)
			if e != nil {
				return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, e
			}
			economic := uint64(len(data)) < rgbaBytes
			if binary.LittleEndian.Uint32(data[4:8]) == 1 {
				economic = sourceQuote < rgbaCapacity
			}
			if economic {
				workspace, e := modelBLP1Workspace(actual, data, levels, flags)
				if e != nil {
					return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, fmt.Errorf("贴图%s：%w", actual, e)
				}
				if i.modelStage != nil {
					if e = sourceLease.transfer(i.modelStage, sourceQuote); e != nil {
						return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, e
					}
				}
				asset = render.TakeModelBLP1Texture(asset, data, workspace)
				if i.modelStage != nil {
					_, sourceBytes := asset.ModelBLP1Allocation()
					descriptors := uint64(cap(asset.Levels)) * uint64(unsafe.Sizeof(rendering.TextureMipRGBA{}))
					actualBytes, e := modelSum(sourceBytes, descriptors)
					if e != nil {
						return render.AssetKey{}, render.LogicalSourceKey{}, textureSubstitution{}, e
					}
					i.modelStage.release(sourceQuote - actualBytes)
					if validateJPEG {
						i.modelStage.release(rgbaBytes)
					} else {
						for _, level := range levels {
							i.modelStage.release(uint64(cap(level.Pixels)))
						}
					}
				}
			}
		}
		i.textures[key] = asset
	}
	if i.classicTextureCache == nil {
		i.classicTextureCache = map[classicTextureRequest]classicTextureCached{}
	}
	i.classicTextureCache[cacheKey] = classicTextureCached{key: key, extension: selectedExtension, source: i.source(actual)}
	source := i.logicalSource("classic-texture", request, actual, fmt.Sprintf("raw=%d/gx=%d/replace=%d/model-quality=2", rawFlags, flags, replaceable))
	return key, source, textureSubstitution{}, nil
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

// 独立编码域保完整raw（含未读尾）；语义版本绑定原native解码像素，不冒旧RGBA等价。
func classicEncodedJPEGTextureIdentity(raw []byte, levels []rendering.TextureMipRGBA, flags uint32) render.AssetKey {
	h := sha256.New()
	h.Write([]byte("classic-model-blp1-jpeg-encoded-v1\x00"))
	binary.Write(h, binary.LittleEndian, uint32(1))
	binary.Write(h, binary.LittleEndian, flags)
	binary.Write(h, binary.LittleEndian, uint32(len(levels)))
	for _, level := range levels {
		binary.Write(h, binary.LittleEndian, level.Width)
		binary.Write(h, binary.LittleEndian, level.Height)
	}
	binary.Write(h, binary.LittleEndian, uint64(len(raw)))
	h.Write(raw)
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
		if old.NodeDomain != m.NodeDomain || old.VisibilityDomain != m.VisibilityDomain || old.RibbonVisibilityDomain != m.RibbonVisibilityDomain || old.RibbonScalarDomain != m.RibbonScalarDomain || old.RibbonTextureSlotDomain != m.RibbonTextureSlotDomain || old.RuntimeSourceKey != m.RuntimeSourceKey || old.Definition == nil != (m.Definition == nil) || old.PRE2 == nil != (m.PRE2 == nil) || old.Ribbon == nil != (m.Ribbon == nil) {
			return errors.New("同文档恢复实际消费者目录改变")
		}
		if old.NodePose == nil != (m.NodePose == nil) || old.NodePose != nil && old.NodePose.Info() != m.NodePose.Info() {
			return errors.New("同文档恢复共同节点定义改变")
		}
		if old.Definition != nil && old.Definition.Info() != m.Definition.Info() {
			return errors.New("同文档恢复Classic定义改变")
		}
		if old.PRE2 != nil && old.PRE2.Info() != m.PRE2.Info() {
			return errors.New("同文档恢复PRE2定义改变")
		}
		if old.Ribbon != nil && old.Ribbon.Info() != m.Ribbon.Info() {
			return errors.New("同文档恢复Ribbon定义改变")
		}
		if old.Attachments == nil != (m.Attachments == nil) || old.Attachments != nil && old.Attachments.Info() != m.Attachments.Info() {
			return errors.New("同文档恢复附件定义改变")
		}
		if old.PREM == nil != (m.PREM == nil) || old.PREM != nil && old.PREM.Info() != m.PREM.Info() || !slices.Equal(old.PREMModels, m.PREMModels) {
			return errors.New("同文档恢复PREM定义或粒子子来源改变")
		}
		if old.Events == nil != (m.Events == nil) || old.Events != nil && old.Events.Info().Key != m.Events.Info().Key || !slices.Equal(old.EventResources, m.EventResources) {
			return errors.New("同文档恢复事件定义或事件资源改变")
		}
		if len(old.AttachmentModels) != len(m.AttachmentModels) {
			return errors.New("同文档恢复附件绑定数改变")
		}
		for n, binding := range old.AttachmentModels {
			if binding != m.AttachmentModels[n] {
				return errors.New("同文档恢复附件实际子来源改变")
			}
		}
		if len(old.Textures) != len(m.Textures) || len(old.PRE2Textures) != len(m.PRE2Textures) || len(old.RibbonTextures) != len(m.RibbonTextures) {
			return errors.New("同文档恢复完整源层绑定数改变")
		}
		for n, v := range old.Textures {
			if v != m.Textures[n] {
				return errors.New("同文档恢复Classic绑定改变")
			}
		}
		for n, v := range old.PRE2Textures {
			if v != m.PRE2Textures[n] {
				return errors.New("同文档恢复PRE2绑定改变")
			}
		}
		for n, v := range old.RibbonTextures {
			if v != m.RibbonTextures[n] {
				return errors.New("同文档恢复Ribbon全层绑定改变")
			}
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

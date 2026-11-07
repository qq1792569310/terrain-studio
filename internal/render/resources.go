package render

import (
	"embed"
	"errors"
	"fmt"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
)

//go:embed assets/*.spv
var shaders embed.FS

// 仅把实际使用的资源边界抽出，便于失败注入；生产直接使用 FW owner。
type resourceOwner interface {
	Capabilities() rendering.SceneDeviceCapabilities
	CreateGeometry(string, []rendering.Vertex, []uint32) (rendering.SceneResourceRef, error)
	CreateTexture(string, []rendering.TextureMipRGBA, rendering.TextureSamplerOptions) (rendering.SceneResourceRef, error)
	CreateBuffer(rendering.SceneBufferDesc) (rendering.SceneResourceRef, error)
	CreateBufferInitialized(rendering.SceneBufferDesc, []byte) (rendering.SceneResourceRef, error)
	CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc) (rendering.SceneResourceRef, error)
	CreateBindings(rendering.SceneBindingsDesc) (rendering.SceneResourceRef, error)
	CreateTarget(rendering.SceneTargetDesc) (rendering.SceneResourceRef, error)
	TargetColor(rendering.SceneResourceRef, uint32) (rendering.SceneResourceRef, error)
	TargetDepth(rendering.SceneResourceRef) (rendering.SceneResourceRef, error)
	Retire(rendering.SceneResourceRef, uint64) error
	Destroy() error
}

type pipelineKey struct {
	terrain  bool
	shade    bool
	blend    BlendMode
	twoSided bool
	mirrored bool
}
type bindingKey struct {
	pipeline rendering.SceneResourceRef
	textures [4]AssetKey
}
type viewGPU struct {
	target, color         rendering.SceneResourceRef
	epoch                 uint64
	pipelines             map[pipelineKey]rendering.SceneResourceRef
	bindings              map[bindingKey]rendering.SceneResourceRef
	textureBindings       map[AssetKey]map[bindingKey]bool
	refs                  []rendering.SceneResourceRef
	nativePipelines       map[nativePipelineKey]rendering.SceneResourceRef
	pre2Pipelines         map[nativePipelineKey]rendering.SceneResourceRef
	pre2ResidentPipelines map[nativePipelineKey]rendering.SceneResourceRef
	weatherPipelines      map[nativePipelineKey]rendering.SceneResourceRef
	ribbonPipelines       map[nativePipelineKey]rendering.SceneResourceRef
	waterPipelines        map[uint32]rendering.SceneResourceRef
	cliffPipelines        map[cliffPipelineKey]rendering.SceneResourceRef
	blightPipeline        rendering.SceneResourceRef
	// [0]alpha、[1]加性；均登记在refs，随view退休。
	groundImagePipelines [2]rendering.SceneResourceRef
}

func shader(name string) ([]byte, error) { return shaders.ReadFile("assets/" + name + ".spv") }

func pipelineSettings(k pipelineKey) rendering.ShaderPipelineDataCompiled {
	s := rendering.ShaderPipelineDataCompiled{}
	s.InputAssembly.Topology = gpu_enums.PrimitiveTopologyTriangleList
	s.Rasterization.PolygonMode = gpu_enums.PolygonModeFill
	// 宿主在标准RH look-at后翻right基补偿XZY反射；其PV再翻一次屏幕绕序。
	s.Rasterization.FrontFace = gpu_enums.FrontFaceClockwise
	s.Rasterization.CullMode = gpu_enums.CullModeBackBit
	if k.twoSided {
		s.Rasterization.CullMode = gpu_enums.CullModeNone
	}
	s.Rasterization.LineWidth = 1
	s.DepthStencil.DepthTestEnable = true
	s.DepthStencil.DepthWriteEnable = k.terrain || k.shade || k.blend < BlendAlpha
	s.DepthStencil.DepthCompareOp = gpu_enums.CompareOpLessOrEqual
	b := rendering.ShaderPipelineColorBlendAttachmentsCompiled{SrcColorBlendFactor: gpu_enums.BlendFactorOne, DstColorBlendFactor: gpu_enums.BlendFactorZero, SrcAlphaBlendFactor: gpu_enums.BlendFactorOne, DstAlphaBlendFactor: gpu_enums.BlendFactorZero, ColorBlendOp: gpu_enums.BlendOpAdd, AlphaBlendOp: gpu_enums.BlendOpAdd, ColorWriteMask: gpu_enums.ColorComponentRBit | gpu_enums.ColorComponentGBit | gpu_enums.ColorComponentBBit | gpu_enums.ColorComponentABit}
	if k.shade || k.blend >= BlendAlpha {
		b.BlendEnable = true
		b.SrcColorBlendFactor = gpu_enums.BlendFactorSrcAlpha
		b.SrcAlphaBlendFactor = gpu_enums.BlendFactorSrcAlpha
		b.DstColorBlendFactor = gpu_enums.BlendFactorOneMinusSrcAlpha
		b.DstAlphaBlendFactor = gpu_enums.BlendFactorOneMinusSrcAlpha
		if !k.terrain && k.blend == BlendAdditive {
			b.DstColorBlendFactor = gpu_enums.BlendFactorOne
			b.DstAlphaBlendFactor = gpu_enums.BlendFactorOne
		}
	}
	s.ColorBlendAttachments = []rendering.ShaderPipelineColorBlendAttachmentsCompiled{b}
	return s
}

func (r *Renderer) buildView(v ViewState, epoch uint64) (out *viewGPU, err error) {
	out = &viewGPU{epoch: epoch, pipelines: make(map[pipelineKey]rendering.SceneResourceRef), bindings: make(map[bindingKey]rendering.SceneResourceRef), textureBindings: make(map[AssetKey]map[bindingKey]bool)}
	candidate := out
	defer func() {
		if err != nil {
			err = errors.Join(err, r.retire(candidate.refs))
		}
	}()
	// Game 1.27 D3D9的0x6F0EC6B0创建与Reset申请D16；V3为自有透视机位选择D32，不推定原驱动物理精度。
	depth := rendering.SceneAttachmentDesc{Format: gpu_types.FormatD32Sfloat, LoadOp: gpu_types.AttachmentLoadOpClear, StoreOp: gpu_types.AttachmentStoreOpStore, InitialLayout: gpu_types.ImageLayoutUndefined, FinalLayout: gpu_types.ImageLayoutDepthStencilAttachmentOptimal, ClearDepth: 1}
	out.target, err = r.resources.CreateTarget(rendering.SceneTargetDesc{Width: v.Width, Height: v.Height, Epoch: epoch, PerFlight: true, Colors: []rendering.SceneAttachmentDesc{{Format: gpu_types.FormatR8g8b8a8Unorm, LoadOp: gpu_types.AttachmentLoadOpClear, StoreOp: gpu_types.AttachmentStoreOpStore, InitialLayout: gpu_types.ImageLayoutUndefined, FinalLayout: gpu_types.ImageLayoutColorAttachmentOptimal, Sampled: true, Blend: true, Clear: v.Clear}}, Depth: &depth})
	if err != nil {
		return nil, err
	}
	out.refs = append(out.refs, out.target)
	out.color, err = r.resources.TargetColor(out.target, 0)
	if err != nil {
		return nil, err
	}
	out.refs = append(out.refs, out.color)
	depthRef, e := r.resources.TargetDepth(out.target)
	if e != nil {
		return nil, e
	}
	out.refs = append(out.refs, depthRef)
	for _, terrain := range []bool{true} {
		for b := BlendOpaque; b <= BlendAdditive; b++ {
			if terrain && b != BlendOpaque && b != BlendAlpha {
				continue
			}
			for _, two := range []bool{false, true} {
				for _, mirror := range []bool{false, true} {
					if terrain && two {
						continue
					}
					if terrain && mirror {
						continue
					}
					k := pipelineKey{terrain: terrain, blend: b, twoSided: two, mirrored: mirror}
					name := "model"
					if terrain {
						name = "terrain"
					}
					vs, e := shader(name + ".vert")
					if e != nil {
						return nil, e
					}
					fs, e := shader(name + ".frag")
					if e != nil {
						return nil, e
					}
					// 四个固定采样器各占普通单binding，不进入可选descriptor indexing表路径。
					ref, e := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, PushBytes: 96, StandardVertex: true, Target: out.target, Bindings: []rendering.SceneBindingLayout{
						{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment},
						{Binding: 1, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment},
						{Binding: 2, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment},
						{Binding: 3, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment},
						{Binding: 4, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment},
						{Binding: 7, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex},
					}, Pipeline: pipelineSettings(k)})
					if e != nil {
						return nil, e
					}
					out.refs = append(out.refs, ref)
					out.pipelines[k] = ref
				}
			}
		}
	}
	// shade沿同一target独立运行段，保已有深度，不再Clear，也不受地表基材质alpha门控。
	vs, e := shader("terrain.vert")
	if e != nil {
		return nil, e
	}
	fs, e := shader("shade.frag")
	if e != nil {
		return nil, e
	}
	layout := []rendering.SceneBindingLayout{{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment}}
	for i := uint32(1); i <= 4; i++ {
		layout = append(layout, rendering.SceneBindingLayout{Binding: i, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment})
	}
	// binding7为terrain.vert的帧级局部灯表（与模型同号）；shade/荒芜共用同一vertex及布局。
	layout = append(layout, rendering.SceneBindingLayout{Binding: 7, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex})
	k := pipelineKey{shade: true, blend: BlendAlpha}
	ref, e := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, PushBytes: 96, StandardVertex: true, Target: out.target, Bindings: layout, Pipeline: pipelineSettings(k)})
	if e != nil {
		return nil, e
	}
	out.refs = append(out.refs, ref)
	out.pipelines[k] = ref
	// 荒芜复用原地表vertex，独立fragment与固定四槽布局。
	fs, e = shader("blight.frag")
	if e != nil {
		return nil, e
	}
	ref, e = r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, PushBytes: 96, StandardVertex: true, Target: out.target, Bindings: layout, Pipeline: blightPipelineSettings()})
	if e != nil {
		return nil, e
	}
	out.refs = append(out.refs, ref)
	out.blightPipeline = ref
	if err = r.buildGroundImagePipelines(out, vs, layout); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Renderer) binding(v *viewGPU, pipeline rendering.SceneResourceRef, keys [4]AssetKey, textures map[AssetKey]rendering.SceneResourceRef) (rendering.SceneResourceRef, error) {
	k := bindingKey{pipeline, keys}
	if ref, ok := v.bindings[k]; ok {
		return ref, nil
	}
	for _, key := range keys {
		if ref, ok := textures[key]; ok && !ref.Valid() {
			if _, err := r.sceneTexture(key); err != nil {
				return rendering.SceneResourceRef{}, err
			}
		}
	}
	ref, err := r.createBinding(pipeline, keys, func(key AssetKey) (rendering.SceneResourceRef, bool) { ref, ok := textures[key]; return ref, ok })
	if err == nil {
		v.rememberBinding(k, ref)
	}
	return ref, err
}

func (r *Renderer) createBinding(pipeline rendering.SceneResourceRef, keys [4]AssetKey, texture func(AssetKey) (rendering.SceneResourceRef, bool)) (rendering.SceneResourceRef, error) {
	images := make([]rendering.SceneImageBinding, 4)
	for i, key := range keys {
		ref, ok := texture(key)
		if !ok || !ref.Valid() {
			return rendering.SceneResourceRef{}, fmt.Errorf("%w：绑定纹理不存在", ErrInvalidInput)
		}
		images[i] = rendering.SceneImageBinding{Binding: uint32(i + 1), Element: 0, Image: ref, Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}
	}
	if err := r.ensureLocalLights(); err != nil {
		return rendering.SceneResourceRef{}, err
	}
	return r.resources.CreateBindings(rendering.SceneBindingsDesc{Pipeline: pipeline, Buffers: []rendering.SceneBufferBinding{{Binding: 0, Range: rendering.SceneBufferRange{Resource: r.camera, Bytes: frameUniformBytes}}, {Binding: 7, Range: r.localLightBinding()}}, Images: images})
}

// 只对目录中已有的可信模型、水和地表JPEG延迟登记；成功后保键并释放本renderer的正文引用。
func (r *Renderer) sceneTexture(key AssetKey) (rendering.SceneResourceRef, error) {
	ref, ok := r.scene.textures[key]
	if !ok {
		return rendering.SceneResourceRef{}, fmt.Errorf("%w：绑定纹理不存在", ErrInvalidInput)
	}
	if ref.Valid() {
		return ref, nil
	}
	asset, ok := r.scene.sourceTextures[key]
	if !ok || asset.Key != key {
		return rendering.SceneResourceRef{}, fmt.Errorf("%w：纹理正文不存在", ErrInvalidInput)
	}
	levels := asset.Levels
	var options rendering.TextureSamplerOptions
	var err error
	if asset.ModelSampler {
		levels, options, err = modelTextureOptions(asset)
	} else {
		options, err = textureSampler(asset)
	}
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	levels, err = decodeModelBLP1Levels(asset, levels)
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	ref, err = r.resources.CreateTexture(fmt.Sprintf("v3/texture/%x", key), levels, options)
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	r.scene.textures[key] = ref
	r.scene.sourceTextures[key] = TextureAsset{}
	return ref, nil
}

func (v *viewGPU) rememberBinding(k bindingKey, ref rendering.SceneResourceRef) {
	if v.textureBindings == nil {
		v.textureBindings = make(map[AssetKey]map[bindingKey]bool)
	}
	v.bindings[k] = ref
	for _, key := range k.textures {
		if v.textureBindings[key] == nil {
			v.textureBindings[key] = make(map[bindingKey]bool)
		}
		v.textureBindings[key][k] = true
	}
}

func (v *viewGPU) allRefs() []rendering.SceneResourceRef {
	out := append([]rendering.SceneResourceRef(nil), v.refs...)
	for _, ref := range v.bindings {
		out = append(out, ref)
	}
	for _, ref := range v.nativePipelines {
		out = append(out, ref)
	}
	for _, ref := range v.pre2Pipelines {
		out = append(out, ref)
	}
	for _, ref := range v.pre2ResidentPipelines {
		out = append(out, ref)
	}
	for _, ref := range v.weatherPipelines {
		out = append(out, ref)
	}
	for _, ref := range v.ribbonPipelines {
		out = append(out, ref)
	}
	for _, ref := range v.waterPipelines {
		out = append(out, ref)
	}
	for _, ref := range v.cliffPipelines {
		out = append(out, ref)
	}
	return out
}

// 反向目录仅访问此shade key的绑定；不为每个移动扫描或复制整view的历史refs。
func (v *viewGPU) detachTextureBindings(key AssetKey) []rendering.SceneResourceRef {
	var refs []rendering.SceneResourceRef
	for k := range v.textureBindings[key] {
		refs = append(refs, v.bindings[k])
		delete(v.bindings, k)
		for _, image := range k.textures {
			delete(v.textureBindings[image], k)
			if len(v.textureBindings[image]) == 0 {
				delete(v.textureBindings, image)
			}
		}
	}
	return refs
}

func (p *shadowPatch) stageBinding(r *Renderer, keys [4]AssetKey, pipeline rendering.SceneResourceRef, refs *[]rendering.SceneResourceRef) error {
	k := bindingKey{pipeline, keys}
	if _, ok := r.target.bindings[k]; ok {
		return nil
	}
	if _, ok := p.bindings[k]; ok {
		return nil
	}
	// 候选地表的真实纹理仍待draw时，保持目录未发布；其它候选仍按原绑定规则校验。
	if keys[0] == keys[1] && keys[0] == keys[2] && keys[0] == keys[3] {
		if _, covered := p.textures[keys[0]]; !covered {
			ref, exists := r.scene.textures[keys[0]]
			asset, found := r.scene.sourceTextures[keys[0]]
			if exists && !ref.Valid() && found && asset.Key == keys[0] && asset.Sampling == SamplingNativeGroundSingleLevel && !asset.ModelSampler && asset.modelBLP1 != nil && asset.modelBLP1.ground {
				return nil
			}
		}
	}
	ref, err := r.createBinding(pipeline, keys, func(key AssetKey) (rendering.SceneResourceRef, bool) {
		if ref, ok := p.textures[key]; ok {
			return ref, true
		}
		ref, ok := r.scene.textures[key]
		return ref, ok
	})
	if err != nil {
		return err
	}
	p.bindings[k] = ref
	*refs = append(*refs, ref)
	return nil
}

func (r *Renderer) retire(refs []rendering.SceneResourceRef) error {
	r.mu.Lock()
	serial := r.lastSubmission
	r.mu.Unlock()
	var err error
	for i := len(refs) - 1; i >= 0; i-- {
		err = errors.Join(err, r.resources.Retire(refs[i], serial))
	}
	return err
}

func (r *Renderer) registerChunk(index int, chunk *terrainChunk, refs *[]rendering.SceneResourceRef, shade bool) error {
	if chunk.err != nil {
		return chunk.err
	}
	for i := range chunk.groups {
		g := &chunk.groups[i]
		ref, err := r.resources.CreateGeometry(fmt.Sprintf("v3/%d/chunk/%d/%d/%d", r.sceneID, index, r.nextGeometry, i), g.vertices, g.indices)
		if err != nil {
			return err
		}
		r.nextGeometry++
		g.geometry = ref
		g.indexCount = uint32(len(g.indices))
		*refs = append(*refs, ref)
		// 登记时 FW 已自有复制，CPU不再保留一份顶点和索引正文。
		g.vertices = nil
		g.indices = nil
	}
	if shade && len(chunk.shadeIndices) != 0 {
		ref, err := r.resources.CreateGeometry(fmt.Sprintf("v3/%d/shade-geometry/%d/%d", r.sceneID, index, r.nextGeometry), chunk.shadeVertices, chunk.shadeIndices)
		if err != nil {
			return err
		}
		r.nextGeometry++
		chunk.shadeGeometry = ref
		chunk.shadeCount = uint32(len(chunk.shadeIndices))
		*refs = append(*refs, ref)
	}
	chunk.shadeVertices = nil
	chunk.shadeIndices = nil
	return nil
}

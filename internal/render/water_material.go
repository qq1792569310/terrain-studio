package render

import (
	"encoding/binary"
	"fmt"
	"math"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
)

type waterBindingKey struct{ pipeline, image rendering.SceneResourceRef }

func waterPipelineSettings(mode uint32) rendering.ShaderPipelineDataCompiled {
	s := pipelineSettings(pipelineKey{})
	s.DepthStencil.DepthWriteEnable = false
	s.DepthStencil.DepthTestEnable = true
	s.DepthStencil.DepthCompareOp = gpu_enums.CompareOpLessOrEqual
	b := s.ColorBlendAttachments[0]
	b.BlendEnable = mode >= 2
	b.SrcColorBlendFactor = gpu_enums.BlendFactorOne
	b.DstColorBlendFactor = gpu_enums.BlendFactorZero
	switch mode {
	case 2:
		b.SrcColorBlendFactor = gpu_enums.BlendFactorSrcAlpha
		b.DstColorBlendFactor = gpu_enums.BlendFactorOneMinusSrcAlpha
	case 3:
		b.SrcColorBlendFactor = gpu_enums.BlendFactorSrcAlpha
		b.DstColorBlendFactor = gpu_enums.BlendFactorOne
	case 4:
		b.SrcColorBlendFactor = gpu_enums.BlendFactorDstColor
	case 5:
		b.SrcColorBlendFactor = gpu_enums.BlendFactorDstColor
		b.DstColorBlendFactor = gpu_enums.BlendFactorSrcColor
	}
	b.SrcAlphaBlendFactor = b.SrcColorBlendFactor
	b.DstAlphaBlendFactor = b.DstColorBlendFactor
	s.ColorBlendAttachments[0] = b
	return s
}
func (r *Renderer) waterPipeline(mode uint32) (rendering.SceneResourceRef, error) {
	if mode > 5 {
		return rendering.SceneResourceRef{}, fmt.Errorf("%w：水材质mode", ErrInvalidInput)
	}
	if r.target.waterPipelines == nil {
		r.target.waterPipelines = make(map[uint32]rendering.SceneResourceRef)
	}
	if p, ok := r.target.waterPipelines[mode]; ok {
		return p, nil
	}
	vs, err := shader("water.vert")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	fs, err := shader("water.frag")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	// binding7为帧级局部灯表与chunk灯序行，与地表、崖坡同号（R89d：水面随chunk受局部灯）。
	p, err := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, PushBytes: 32, StandardVertex: true, Target: r.target.target, Bindings: []rendering.SceneBindingLayout{{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment}, {Binding: 1, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment}, {Binding: 7, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex}}, Pipeline: waterPipelineSettings(mode)})
	if err == nil {
		r.target.waterPipelines[mode] = p
	}
	return p, err
}
func (r *Renderer) appendWaterRun(pass *rendering.ScenePassPacket, page *modelPacketPage, d *waterDraw) error {
	g := d.chunk.geometry[d.typ.definition.TypeIndex]
	// 空chunk在收集/截前缀/排序后才跳，不申请无用geometry或绑定。
	if g.count == 0 {
		return nil
	}
	pipeline, err := r.waterPipeline(d.typ.definition.FilterMode)
	if err != nil {
		return err
	}
	image, ok := r.scene.textures[d.texture]
	if !ok {
		return fmt.Errorf("%w：冻结水槽无GPU目录", ErrInvalidInput)
	}
	if page.waterBindings == nil {
		page.waterBindings = make(map[waterBindingKey]rendering.SceneResourceRef)
	}
	k := waterBindingKey{pipeline, image}
	binding, ok := page.waterBindings[k]
	if !ok {
		if err = r.ensureLocalLights(); err != nil {
			return err
		}
		binding, err = r.resources.CreateBindings(rendering.SceneBindingsDesc{Pipeline: pipeline, Buffers: []rendering.SceneBufferBinding{{Binding: 0, Range: rendering.SceneBufferRange{Resource: page.uniform, Bytes: frameUniformBytes}}, {Binding: 7, Range: r.localLightBinding()}}, Images: []rendering.SceneImageBinding{{Binding: 1, Image: image, Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}}})
		if err != nil {
			return err
		}
		page.waterBindings[k] = binding
	}
	offset := uint32(len(pass.Push))
	pass.Push = append(pass.Push, make([]byte, 32)...)
	push := pass.Push[offset:]
	for a, n := range d.phase.Offset {
		binary.LittleEndian.PutUint32(push[a*4:], math.Float32bits(n))
	}
	ref := uint32(4)
	if d.typ.definition.FilterMode == 0 {
		ref = 256
	} else if d.typ.definition.FilterMode == 1 {
		ref = 192
	}
	binary.LittleEndian.PutUint32(push[16:], ref)
	if d.typ.definition.Lighting {
		binary.LittleEndian.PutUint32(push[20:], 1)
		// 原sub_6F737960绘制前按chunk设灯（docs/496:263-271）；选灯与衰减同地表，DNC仍用Unit组（M39待证）。
		binary.LittleEndian.PutUint32(push[28:], r.chunkLightWord(d.chunk.index))
	}
	binary.LittleEndian.PutUint32(push[24:], d.typ.definition.FilterMode)
	pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: g.ref, IndexCount: g.count, InstanceCount: 1, PushOffset: offset, PushBytes: 32})
	return nil
}

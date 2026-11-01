package render

import (
	"encoding/binary"
	"fmt"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
)

type cliffPipelineKey struct{ flags, topology uint32 }
type cliffBindingKey struct{ pipeline, texture rendering.SceneResourceRef }

func validateCliffProfile(p CliffProfile) error {
	if p.Target != CliffKKWEEditorD3D8 || p.Lighting != CliffLightingDNCPreview || p.BaseFlags&^uint32(0x7f) != 0 {
		return fmt.Errorf("%w：专用崖坡渲染或光输入域", ErrUnsupported)
	}
	return nil
}

func cliffPipelineSettings(k cliffPipelineKey) (rendering.ShaderPipelineDataCompiled, error) {
	s := pipelineSettings(pipelineKey{terrain: true, blend: BlendAlpha})
	// 专用raw索引保原序；一次XZY反射后与已交换索引的ground/Classic管线相反。
	s.Rasterization.FrontFace = gpu_enums.FrontFaceCounterClockwise
	s.DepthStencil.DepthWriteEnable = k.flags&8 != 0
	s.DepthStencil.DepthCompareOp = gpu_enums.CompareOpAlways
	if k.flags&4 != 0 {
		s.DepthStencil.DepthCompareOp = gpu_enums.CompareOpLessOrEqual
	}
	if k.flags&16 == 0 {
		s.Rasterization.CullMode = gpu_enums.CullModeNone
	}
	switch k.topology {
	case 0:
		s.InputAssembly.Topology = gpu_enums.PrimitiveTopologyPointList
	case 1:
		s.InputAssembly.Topology = gpu_enums.PrimitiveTopologyLineList
	case 3:
		s.InputAssembly.Topology = gpu_enums.PrimitiveTopologyTriangleList
	case 4:
		s.InputAssembly.Topology = gpu_enums.PrimitiveTopologyTriangleStrip
	default:
		return s, fmt.Errorf("%w：专用崖坡native topology %d", ErrUnsupported, k.topology)
	}
	return s, nil
}

func (r *Renderer) cliffPipeline(k cliffPipelineKey) (rendering.SceneResourceRef, error) {
	if ref, ok := r.target.cliffPipelines[k]; ok {
		return ref, nil
	}
	s, err := cliffPipelineSettings(k)
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	vs, err := shader("cliff.vert")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	fs, err := shader("cliff.frag")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	ref, err := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{
		VertexSPV: vs, FragmentSPV: fs, StandardVertex: true, PushBytes: 32, Target: r.target.target, Pipeline: s,
		Bindings: []rendering.SceneBindingLayout{
			{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment},
			{Binding: 1, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment},
			// binding7为帧级局部灯表与chunk灯序行，与地表／模型同号（崖坡随chunk受局部灯）。
			{Binding: 7, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex},
		},
	})
	if err == nil {
		if r.target.cliffPipelines == nil {
			r.target.cliffPipelines = make(map[cliffPipelineKey]rendering.SceneResourceRef)
		}
		r.target.cliffPipelines[k] = ref
	}
	return ref, err
}

func (r *Renderer) cliffBinding(page *modelPacketPage, k cliffBindingKey) (rendering.SceneResourceRef, error) {
	if !k.texture.Valid() {
		return rendering.SceneResourceRef{}, fmt.Errorf("%w：崖坡绑定纹理未登记", ErrInvalidInput)
	}
	if ref, ok := page.cliffBindings[k]; ok {
		return ref, nil
	}
	if err := r.ensureLocalLights(); err != nil {
		return rendering.SceneResourceRef{}, err
	}
	ref, err := r.resources.CreateBindings(rendering.SceneBindingsDesc{Pipeline: k.pipeline,
		Buffers: []rendering.SceneBufferBinding{{Binding: 0, Range: rendering.SceneBufferRange{Resource: page.uniform, Bytes: frameUniformBytes}}, {Binding: 7, Range: r.localLightBinding()}},
		Images:  []rendering.SceneImageBinding{{Binding: 1, Image: k.texture, Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}},
	})
	if err == nil {
		if page.cliffBindings == nil {
			page.cliffBindings = make(map[cliffBindingKey]rendering.SceneResourceRef)
		}
		page.cliffBindings[k] = ref
	}
	return ref, err
}

// 相同page可经历多次对象影子更新，历史receiver image不能被缓存binding永久保活。
func (r *Renderer) detachCliffTextureBindings(texture rendering.SceneResourceRef) []rendering.SceneResourceRef {
	var refs []rendering.SceneResourceRef
	for _, page := range r.modelPages {
		for key, ref := range page.cliffBindings {
			if key.texture == texture {
				refs = append(refs, ref)
				delete(page.cliffBindings, key)
			}
		}
	}
	return refs
}

func cliffPush(profile CliffProfile, lighting, normal bool) [8]uint32 {
	flags := profile.BaseFlags
	if !lighting {
		flags &^= 1
	}
	out := [8]uint32{flags, profile.MaterialARGB, 1, 0, 2, 4, 0, 0}
	if normal {
		out[6] = 1
	}
	return out
}

func (r *Renderer) appendCliffRun(pass *rendering.ScenePassPacket, page *modelPacketPage, d cliffDraw) error {
	if d.count == 0 {
		return nil
	}
	profile := r.scene.cliffs.profile
	words := cliffPush(profile, r.scene.environment.LightingEnabled, d.normal)
	// state.w原恒0，这里放所在chunk灯序行的word（与地表同8盏，R89d）；无灯仍为0，material.w保0。
	words[3] = r.chunkLightWord(int(d.chunk))
	pipeline, err := r.cliffPipeline(cliffPipelineKey{words[0], d.topology})
	if err != nil {
		return err
	}
	binding, err := r.cliffBinding(page, cliffBindingKey{pipeline, r.scene.textures[d.texture]})
	if err != nil {
		return err
	}
	offset := uint32(len(pass.Push))
	pass.Push = append(pass.Push, make([]byte, 32)...)
	for i, w := range words {
		binary.LittleEndian.PutUint32(pass.Push[int(offset)+4*i:], w)
	}
	pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: d.geometry, FirstIndex: d.first, IndexCount: d.count, InstanceCount: 1, PushOffset: offset, PushBytes: 32})
	return nil
}

package render

import (
	"encoding/binary"
	"fmt"
	"math"
	"unsafe"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type pre2GeometryRef struct {
	ref   rendering.SceneResourceRef
	bytes uint64
	count uint32
}

// 页只在CPU归还且真实GPU完成后复用；每个旧packet的quad与绑定均保独立引用。
func (r *Renderer) preparePRE2Page(page *modelPacketPage, f *classicFrame) error {
	needed := make(map[AssetKey]*pre2Draw)
	var newBytes uint64
	for _, q := range f.q24 {
		d := q.pre2
		if d == nil || len(d.indices) == 0 {
			continue
		}
		if _, ok := needed[d.hash]; ok {
			continue
		}
		needed[d.hash] = d
		if _, ok := page.pre2Geometry[d.hash]; !ok {
			n := uint64(len(d.vertices))*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(len(d.indices))*4
			if n > pre2RenderByteLimit || newBytes > pre2RenderByteLimit-n {
				return ErrCaptureLimit
			}
			newBytes += n
		}
	}
	if held := r.pre2HeldBytes(); held > pre2RenderByteLimit || newBytes > pre2RenderByteLimit-held {
		return fmt.Errorf("%w：PRE2旧flight与完整GPU资源峰值", ErrUnsupported)
	}
	if page.pre2Geometry == nil {
		page.pre2Geometry = make(map[AssetKey]pre2GeometryRef)
	}
	images := make(map[rendering.SceneResourceRef]bool)
	for _, d := range needed {
		images[r.scene.textures[d.binding.Texture]] = true
	}
	for key, ref := range page.pre2Bindings {
		if !images[key.image] {
			if err := r.retire([]rendering.SceneResourceRef{ref}); err != nil {
				return err
			}
			delete(page.pre2Bindings, key)
		}
	}
	for key, g := range page.pre2Geometry {
		if _, ok := needed[key]; !ok {
			if err := r.retire([]rendering.SceneResourceRef{g.ref}); err != nil {
				return err
			}
			page.pre2Bytes -= g.bytes
			delete(page.pre2Geometry, key)
		}
	}
	// 按已冻结q24顺序分配；不受map遍历顺序影响。
	for _, q := range f.q24 {
		d := q.pre2
		if d == nil || len(d.indices) == 0 {
			continue
		}
		if _, ok := page.pre2Geometry[d.hash]; ok {
			continue
		}
		ref, err := r.resources.CreateGeometry(fmt.Sprintf("v3/pre2/%x", d.hash), d.vertices, d.indices)
		if err != nil {
			return err
		}
		n := uint64(len(d.vertices))*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(len(d.indices))*4
		page.pre2Geometry[d.hash] = pre2GeometryRef{ref, n, uint32(len(d.indices))}
		page.pre2Bytes += n
	}
	return nil
}

func (r *Renderer) pre2Pipeline(k nativePipelineKey) (rendering.SceneResourceRef, error) {
	if k.blend > 5 || k.topology != mdx.PrimitiveTriangles {
		return rendering.SceneResourceRef{}, ErrInvalidInput
	}
	if r.target.pre2Pipelines == nil {
		r.target.pre2Pipelines = make(map[nativePipelineKey]rendering.SceneResourceRef)
	}
	if ref, ok := r.target.pre2Pipelines[k]; ok {
		return ref, nil
	}
	vs, err := shader("pre2.vert")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	fs, err := shader("pre2.frag")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	settings := nativePipelineSettings(k)
	// 原VIEW quad和WORD索引均保原序，没有Classic登记时的索引交换，故专用正面与其相反。
	settings.Rasterization.FrontFace = gpu_enums.FrontFaceCounterClockwise
	ref, err := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, PushBytes: 96, StandardVertex: true, Target: r.target.target, Bindings: []rendering.SceneBindingLayout{{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment}, {Binding: 1, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment}}, Pipeline: settings})
	if err == nil {
		r.target.pre2Pipelines[k] = ref
	}
	return ref, err
}

func (r *Renderer) appendPRE2Run(pass *rendering.ScenePassPacket, page *modelPacketPage, d *pre2Draw, f *pre2Frame) error {
	if len(d.indices) == 0 {
		return nil
	}
	if f == nil {
		return ErrConflict
	}
	flags := uint32(30)
	if r.scene.environment.LightingEnabled {
		flags |= 1
	}
	flags &^= d.descriptor[0]
	pipeline, err := r.pre2Pipeline(nativePipelineKey{flags, d.descriptor[5], mdx.PrimitiveTriangles})
	if err != nil {
		return err
	}
	image, ok := r.scene.textures[d.binding.Texture]
	if !ok {
		return fmt.Errorf("%w：PRE2实际纹理未驻留", ErrInvalidInput)
	}
	if page.pre2Bindings == nil {
		page.pre2Bindings = make(map[waterBindingKey]rendering.SceneResourceRef)
	}
	k := waterBindingKey{pipeline, image}
	binding, ok := page.pre2Bindings[k]
	if !ok {
		binding, err = r.resources.CreateBindings(rendering.SceneBindingsDesc{Pipeline: pipeline, Buffers: []rendering.SceneBufferBinding{{Binding: 0, Range: rendering.SceneBufferRange{Resource: page.uniform, Bytes: frameUniformBytes}}}, Images: []rendering.SceneImageBinding{{Binding: 1, Image: image, Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}}})
		if err != nil {
			return err
		}
		page.pre2Bindings[k] = binding
	}
	g, ok := page.pre2Geometry[d.hash]
	if !ok {
		return ErrConflict
	}
	offset := uint32(len(pass.Push))
	pass.Push = append(pass.Push, make([]byte, 96)...)
	push := pass.Push[offset:]
	for i, v := range f.projection {
		binary.LittleEndian.PutUint32(push[i*4:], math.Float32bits(v))
	}
	ref := uint32(4)
	switch d.descriptor[5] {
	case 0:
		// 不透明模式同经典层：不做alpha测试。
		ref = 0
	case 1:
		ref = 192
	}
	binary.LittleEndian.PutUint32(push[64:], ref)
	binary.LittleEndian.PutUint32(push[68:], flags)
	for i, v := range f.normalWorld {
		binary.LittleEndian.PutUint32(push[80+i*4:], math.Float32bits(v))
	}
	pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: g.ref, IndexCount: g.count, InstanceCount: 1, PushOffset: offset, PushBytes: 96})
	return nil
}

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
	first uint32 // R86b：PRE2整页合并几何内本draw的首索引；其它族单独几何恒为0。
}

// 页只在CPU归还且真实GPU完成后复用；每个旧packet的quad与绑定均保独立引用。
// R86b：粒子每帧运动使draw hash几乎全换，逐draw登记每帧上千次vkAllocateMemory；
// 改为本页全部draw合成一份几何（索引按页内顶点基址改写，pre2.vert不读gl_VertexIndex），
// 同一draw集合原样复用，否则整页换新。
func (r *Renderer) preparePRE2Page(page *modelPacketPage, f *classicFrame) error {
	needed := make(map[AssetKey]*pre2Draw)
	var order []*pre2Draw
	var newBytes uint64
	var vertexCount, indexCount int
	for _, q := range f.q24 {
		d := q.pre2
		if d == nil || len(d.indices) == 0 {
			continue
		}
		if _, ok := needed[d.hash]; ok {
			continue
		}
		needed[d.hash] = d
		order = append(order, d)
		n := uint64(len(d.vertices))*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(len(d.indices))*4
		if n > pre2PayloadByteLimit || newBytes > pre2PayloadByteLimit-n {
			return ErrCaptureLimit
		}
		newBytes += n
		vertexCount += len(d.vertices)
		indexCount += len(d.indices)
	}
	reuse := len(needed) == len(page.pre2Geometry)
	for key := range needed {
		if _, ok := page.pre2Geometry[key]; !ok {
			reuse = false
			break
		}
	}
	if reuse {
		newBytes = 0
	}
	var growBytes uint64
	var vertexCapacity, indexCapacity int
	if !reuse {
		if cap(r.pre2VertexScratch) < vertexCount {
			vertexCapacity = pre2GrowthCapacity(cap(r.pre2VertexScratch), vertexCount)
			growBytes = pre2StorageBytes(vertexCapacity, 0, 0, 0)
		}
		if cap(r.pre2IndexScratch) < indexCount {
			indexCapacity = pre2GrowthCapacity(cap(r.pre2IndexScratch), indexCount)
			bytes := pre2StorageBytes(0, indexCapacity, 0, 0)
			if growBytes > pre2PayloadByteLimit-bytes {
				return ErrCaptureLimit
			}
			growBytes += bytes
		}
	}
	// 旧cap已在held；增长时新数组全量与新FW副本同时计峰值，不只计容量差。
	if held := r.pre2HeldBytes(); held > pre2PayloadByteLimit || newBytes > pre2PayloadByteLimit-held || growBytes > pre2PayloadByteLimit-held-newBytes {
		return fmt.Errorf("%w：PRE2旧flight与完整GPU资源峰值", ErrUnsupported)
	}
	if page.pre2Geometry == nil {
		page.pre2Geometry = make(map[AssetKey]pre2GeometryRef)
	}
	images := make(map[rendering.SceneResourceRef]bool)
	for _, d := range order {
		image, err := r.sceneTexture(d.binding.Texture)
		if err != nil {
			return err
		}
		images[image] = true
	}
	for key, ref := range page.pre2Bindings {
		if !images[key.image] {
			if err := r.retire([]rendering.SceneResourceRef{ref}); err != nil {
				return err
			}
			delete(page.pre2Bindings, key)
		}
	}
	if reuse {
		return nil
	}
	// 整页几何共用一个Ref，任取一项退休即退休整页。
	for _, g := range page.pre2Geometry {
		if err := r.retire([]rendering.SceneResourceRef{g.ref}); err != nil {
			return err
		}
		break
	}
	clear(page.pre2Geometry)
	page.pre2Bytes = 0
	if len(order) == 0 {
		return nil
	}
	// 按已冻结q24顺序拼接；不受map遍历顺序影响。
	if cap(r.pre2VertexScratch) < vertexCount {
		r.pre2VertexScratch = make([]rendering.Vertex, 0, vertexCapacity)
	}
	if cap(r.pre2IndexScratch) < indexCount {
		r.pre2IndexScratch = make([]uint32, 0, indexCapacity)
	}
	vertices := r.pre2VertexScratch[:0]
	indices := r.pre2IndexScratch[:0]
	firsts := make([]uint32, len(order))
	for i, d := range order {
		base := uint32(len(vertices))
		firsts[i] = uint32(len(indices))
		vertices = append(vertices, d.vertices...)
		for _, at := range d.indices {
			indices = append(indices, base+at)
		}
	}
	// FW冷登记同步复制正文；返回后工作区可再写，旧packet只持独立资源Ref。
	ref, err := r.resources.CreateGeometry(fmt.Sprintf("v3/pre2-page/%x", order[0].hash), vertices, indices)
	if err != nil {
		return err
	}
	for i, d := range order {
		n := uint64(len(d.vertices))*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(len(d.indices))*4
		page.pre2Geometry[d.hash] = pre2GeometryRef{ref: ref, bytes: n, count: uint32(len(d.indices)), first: firsts[i]}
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
	ref, err := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, PushBytes: 112, StandardVertex: true, Target: r.target.target, Bindings: []rendering.SceneBindingLayout{{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment}, {Binding: 1, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment}, {Binding: 7, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex}, {Binding: 8, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex}}, Pipeline: settings})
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
	image, err := r.sceneTexture(d.binding.Texture)
	if err != nil {
		return err
	}
	if page.pre2Bindings == nil {
		page.pre2Bindings = make(map[waterBindingKey]rendering.SceneResourceRef)
	}
	k := waterBindingKey{pipeline, image}
	binding, ok := page.pre2Bindings[k]
	if !ok {
		if err = r.ensureLocalLights(); err != nil {
			return err
		}
		if err = r.ensureFXView(page); err != nil {
			return err
		}
		binding, err = r.resources.CreateBindings(rendering.SceneBindingsDesc{Pipeline: pipeline, Buffers: []rendering.SceneBufferBinding{{Binding: 0, Range: rendering.SceneBufferRange{Resource: page.uniform, Bytes: frameUniformBytes}}, {Binding: 7, Range: r.localLightBinding()}, {Binding: 8, Range: rendering.SceneBufferRange{Resource: page.fxView, Bytes: fxViewUniformBytes}}}, Images: []rendering.SceneImageBinding{{Binding: 1, Image: image, Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}}})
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
	pass.Push = append(pass.Push, make([]byte, 112)...)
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
	slots := d.lightSlots
	if flags&1 == 0 {
		slots = localLightSlots{}
	}
	binary.LittleEndian.PutUint32(push[72:], slots.count)
	for i, v := range f.normalWorld {
		binary.LittleEndian.PutUint32(push[80+i*4:], math.Float32bits(v))
	}
	for i, word := range slots.packed {
		binary.LittleEndian.PutUint32(push[96+i*4:], word)
	}
	pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: g.ref, FirstIndex: g.first, IndexCount: g.count, InstanceCount: 1, PushOffset: offset, PushBytes: 112})
	return nil
}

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

type ribbonGeometryRef struct {
	ref   rendering.SceneResourceRef
	bytes uint64
	count uint32
	first uint32 // R86c：整页合并几何内本strip的首索引。
}

// 只改已双边释放的page；旧packet从不借当前frame的可写几何。
// R86c：条带每帧随节点运动重算，逐strip登记每帧最多上百次vkAllocateMemory；同PRE2改为本页全部strip
// 合成一份几何（索引按页内顶点基址改写，ribbon.vert不读gl_VertexIndex；每strip仍单独DrawIndexed，
// 条带不跨draw相连），同一strip集合原样复用，否则整页换新。
func (r *Renderer) prepareRibbonPage(page *modelPacketPage, f *classicFrame) (err error) {
	needed := map[AssetKey]*ribbonDraw{}
	var order []*ribbonDraw
	var extra uint64
	for _, q := range f.q24 {
		d := q.ribbon
		if d == nil || len(d.indices) == 0 || len(d.layers) == 0 {
			continue
		}
		if _, ok := needed[d.hash]; ok {
			continue
		}
		needed[d.hash] = d
		order = append(order, d)
		n := uint64(len(d.vertices))*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(len(d.indices))*4
		if err = ribbonAdd(&extra, n); err != nil {
			return err
		}
	}
	reuse := len(needed) == len(page.ribbonGeometry)
	for key := range needed {
		if _, ok := page.ribbonGeometry[key]; !ok {
			reuse = false
			break
		}
	}
	if reuse {
		extra = 0
	}
	held := r.ribbonHeldBytes()
	if held > ribbonRenderByteLimit || extra > ribbonRenderByteLimit-held {
		return fmt.Errorf("%w：RIBB实际旧页/新geometry同时峰值", ErrUnsupported)
	}
	if page.ribbonGeometry == nil {
		page.ribbonGeometry = map[AssetKey]ribbonGeometryRef{}
	}
	if !reuse {
		// 整页几何共用一个Ref，任取一项退休即退休整页。
		for _, g := range page.ribbonGeometry {
			if err = r.retire([]rendering.SceneResourceRef{g.ref}); err != nil {
				return err
			}
			break
		}
		clear(page.ribbonGeometry)
		page.ribbonBytes = 0
	}
	images := map[rendering.SceneResourceRef]bool{}
	for _, d := range order {
		for _, l := range d.layers {
			image, e := r.sceneTexture(l.binding.Binding.Texture)
			if e != nil {
				return e
			}
			images[image] = true
		}
	}
	for k, ref := range page.ribbonBindings {
		if !images[k.image] {
			if err = r.retire([]rendering.SceneResourceRef{ref}); err != nil {
				return err
			}
			delete(page.ribbonBindings, k)
		}
	}
	if reuse || len(order) == 0 {
		return nil
	}
	// 按已冻结q24顺序拼接；不受map遍历顺序影响。
	var vertices []rendering.Vertex
	var indices []uint32
	firsts := make([]uint32, len(order))
	for i, d := range order {
		base := uint32(len(vertices))
		firsts[i] = uint32(len(indices))
		vertices = append(vertices, d.vertices...)
		for _, at := range d.indices {
			indices = append(indices, base+at)
		}
	}
	ref, err := r.resources.CreateGeometry(fmt.Sprintf("v3/ribbon-page/word16-u32/%x", order[0].hash), vertices, indices)
	if err != nil {
		return err
	}
	for i, d := range order {
		n := uint64(len(d.vertices))*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(len(d.indices))*4
		page.ribbonGeometry[d.hash] = ribbonGeometryRef{ref: ref, bytes: n, count: uint32(len(d.indices)), first: firsts[i]}
		page.ribbonBytes += n
	}
	return nil
}

func ribbonPipelineSettings(k nativePipelineKey) (rendering.ShaderPipelineDataCompiled, error) {
	if k.blend > 5 {
		return rendering.ShaderPipelineDataCompiled{}, ErrInvalidInput
	}
	s := nativePipelineSettings(k)
	// 原WORD无Classic注册时的交换；一次XZY与宿主VP后使用此正面。
	s.Rasterization.FrontFace = gpu_enums.FrontFaceCounterClockwise
	s.InputAssembly.Topology = gpu_enums.PrimitiveTopologyTriangleStrip
	s.InputAssembly.PrimitiveRestart = false
	return s, nil
}
func (r *Renderer) ribbonPipeline(k nativePipelineKey) (rendering.SceneResourceRef, error) {
	if ref, ok := r.target.ribbonPipelines[k]; ok {
		return ref, nil
	}
	s, err := ribbonPipelineSettings(k)
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	vs, err := shader("ribbon.vert")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	fs, err := shader("ribbon.frag")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	ref, err := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, PushBytes: 48, StandardVertex: true, Target: r.target.target, Pipeline: s, Bindings: []rendering.SceneBindingLayout{{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment}, {Binding: 1, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment}, {Binding: 7, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex}}})
	if err == nil {
		if r.target.ribbonPipelines == nil {
			r.target.ribbonPipelines = map[nativePipelineKey]rendering.SceneResourceRef{}
		}
		r.target.ribbonPipelines[k] = ref
	}
	return ref, err
}

func (r *Renderer) appendRibbonRuns(pass *rendering.ScenePassPacket, page *modelPacketPage, d *ribbonDraw) error {
	if len(d.indices) == 0 || len(d.layers) == 0 {
		return nil
	}
	g, ok := page.ribbonGeometry[d.hash]
	if !ok {
		return ErrConflict
	}
	if page.ribbonBindings == nil {
		page.ribbonBindings = map[waterBindingKey]rendering.SceneResourceRef{}
	}
	for _, l := range d.layers {
		flags := uint32(30)
		if r.scene.environment.LightingEnabled {
			flags |= 1
		}
		flags &^= l.descriptor[0]
		pipeline, err := r.ribbonPipeline(nativePipelineKey{flags, l.descriptor[5], mdx.PrimitiveTriangles})
		if err != nil {
			return err
		}
		image, err := r.sceneTexture(l.binding.Binding.Texture)
		if err != nil {
			return err
		}
		key := waterBindingKey{pipeline, image}
		binding, ok := page.ribbonBindings[key]
		if !ok {
			if err = r.ensureLocalLights(); err != nil {
				return err
			}
			binding, err = r.resources.CreateBindings(rendering.SceneBindingsDesc{Pipeline: pipeline, Buffers: []rendering.SceneBufferBinding{{Binding: 0, Range: rendering.SceneBufferRange{Resource: page.uniform, Bytes: frameUniformBytes}}, {Binding: 7, Range: r.localLightBinding()}}, Images: []rendering.SceneImageBinding{{Binding: 1, Image: image, Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}}})
			if err != nil {
				return err
			}
			page.ribbonBindings[key] = binding
		}
		// 原constant diffuse是packedARGB；不将主网格LUT/opacity重复乘入。
		ref := uint32(4)
		if l.descriptor[5] == 0 {
			ref = 256
		} else if l.descriptor[5] == 1 {
			ref = 192
		}
		slots := d.lightSlots
		if flags&1 == 0 || l.source.Layer.Shading&1 != 0 {
			slots = localLightSlots{}
		}
		words := [12]uint32{d.emitter.PackedARGB, ref, flags, l.source.Layer.Shading & 1, l.descriptor[1], l.descriptor[2], slots.count, 0, slots.packed[0], slots.packed[1], slots.packed[2], slots.packed[3]}
		offset := uint32(len(pass.Push))
		for _, v := range words {
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], v)
			pass.Push = append(pass.Push, b[:]...)
		}
		pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: g.ref, FirstIndex: g.first, IndexCount: g.count, InstanceCount: 1, PushOffset: offset, PushBytes: 48})
	}
	return nil
}

// 固定冷定义由C Prepared信用计一次；B这里只给自有小目录/校核getter报价。
func ribbonSourceWorkspace(a ModelAsset) uint64 {
	if a.Ribbon == nil {
		return 0
	}
	i := a.Ribbon.Info()
	n := uint64(i.EmitterCount)*(uint64(unsafe.Sizeof(mdx.RibbonEmitterDefinition{}))+256) + uint64(i.LayerCount)*(uint64(unsafe.Sizeof(mdx.RibbonLayerDefinition{}))+256) + uint64(len(a.RibbonTextures))*(uint64(unsafe.Sizeof(RibbonTextureBinding{}))+128)
	if n > math.MaxInt64 {
		return math.MaxUint64
	}
	return n
}

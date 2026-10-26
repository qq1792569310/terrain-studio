package render

import (
	"encoding/binary"
	"errors"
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
}

// 只改已双边释放的page；旧packet从不借当前frame的可写几何。
func (r *Renderer) prepareRibbonPage(page *modelPacketPage, f *classicFrame) (err error) {
	needed := map[AssetKey]*ribbonDraw{}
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
		if _, ok := page.ribbonGeometry[d.hash]; !ok {
			n := uint64(len(d.vertices))*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(len(d.indices))*4
			if err = ribbonAdd(&extra, n); err != nil {
				return err
			}
		}
	}
	held := r.ribbonHeldBytes()
	if held > ribbonRenderByteLimit || extra > ribbonRenderByteLimit-held {
		return fmt.Errorf("%w：RIBB实际旧页/新geometry同时峰值", ErrUnsupported)
	}
	if page.ribbonGeometry == nil {
		page.ribbonGeometry = map[AssetKey]ribbonGeometryRef{}
	}
	for key, g := range page.ribbonGeometry {
		if _, ok := needed[key]; !ok {
			if err = r.retire([]rendering.SceneResourceRef{g.ref}); err != nil {
				return err
			}
			delete(page.ribbonGeometry, key)
			page.ribbonBytes -= g.bytes
		}
	}
	images := map[rendering.SceneResourceRef]bool{}
	for _, d := range needed {
		for _, l := range d.layers {
			images[r.scene.textures[l.binding.Binding.Texture]] = true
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
	var created []AssetKey
	defer func() {
		if err != nil {
			var refs []rendering.SceneResourceRef
			for _, key := range created {
				g := page.ribbonGeometry[key]
				refs = append(refs, g.ref)
				page.ribbonBytes -= g.bytes
				delete(page.ribbonGeometry, key)
			}
			err = errors.Join(err, r.retire(refs))
		}
	}()
	for _, q := range f.q24 {
		d := q.ribbon
		if d == nil || len(d.indices) == 0 || len(d.layers) == 0 {
			continue
		}
		if _, ok := page.ribbonGeometry[d.hash]; ok {
			continue
		}
		ref, e := r.resources.CreateGeometry(fmt.Sprintf("v3/ribbon/word16-u32/%x", d.hash), d.vertices, d.indices)
		if e != nil {
			return e
		}
		n := uint64(len(d.vertices))*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(len(d.indices))*4
		page.ribbonGeometry[d.hash] = ribbonGeometryRef{ref, n, uint32(len(d.indices))}
		page.ribbonBytes += n
		created = append(created, d.hash)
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
	ref, err := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, PushBytes: 32, StandardVertex: true, Target: r.target.target, Pipeline: s, Bindings: []rendering.SceneBindingLayout{{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment}, {Binding: 1, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment}}})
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
		image, ok := r.scene.textures[l.binding.Binding.Texture]
		if !ok {
			return ErrConflict
		}
		key := waterBindingKey{pipeline, image}
		binding, ok := page.ribbonBindings[key]
		if !ok {
			binding, err = r.resources.CreateBindings(rendering.SceneBindingsDesc{Pipeline: pipeline, Buffers: []rendering.SceneBufferBinding{{Binding: 0, Range: rendering.SceneBufferRange{Resource: page.uniform, Bytes: frameUniformBytes}}}, Images: []rendering.SceneImageBinding{{Binding: 1, Image: image, Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}}})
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
		words := [8]uint32{d.emitter.PackedARGB, ref, flags, l.source.Layer.Shading & 1, l.descriptor[1], l.descriptor[2], 0, 0}
		offset := uint32(len(pass.Push))
		for _, v := range words {
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], v)
			pass.Push = append(pass.Push, b[:]...)
		}
		pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: g.ref, IndexCount: g.count, InstanceCount: 1, PushOffset: offset, PushBytes: 32})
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

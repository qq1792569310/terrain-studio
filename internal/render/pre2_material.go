package render

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type pre2GeometryRef struct {
	ref   rendering.SceneResourceRef
	bytes uint64
	count uint32
	first uint32 // PRE2为stream索引段内首项；天气/贴图仍为原Geometry首索引。
}

type pre2StreamRange struct {
	pre2GeometryRef
	stream int
}
type pre2DrawRanges struct {
	pre2StreamRange
	more []pre2StreamRange
}
type pre2StreamPage struct {
	modelStoragePage
	source    []byte
	indexBase uint32
}
type pre2StreamPiece struct {
	draw                 *pre2Draw
	begin, end, vertices int
	vertexBase, first    uint32
}
type pre2StreamPlan struct {
	pieces            []pre2StreamPiece
	vertices, indices int
}

// CPU冻结正文、FW作者mirror和全部flight后备容量一起记账，driver对齐及资源头另计。
func pre2StreamBytes(bytes uint64) uint64 {
	copies := uint64(2 + rendering.SceneMaxFramesInFlight)
	if bytes > math.MaxUint64/copies {
		return math.MaxUint64
	}
	return bytes * copies
}
func (r *Renderer) pre2StreamLimit() uint64 {
	return uint64(r.resources.Capabilities().MaxStorageBufferRange) &^ 3
}
func planPRE2Streams(order []*pre2Draw, limit uint64) ([]pre2StreamPlan, error) {
	words := int(limit / 4)
	var plans []pre2StreamPlan
	add := func(d *pre2Draw, begin, end, vertices int, fresh bool) {
		if len(plans) == 0 || fresh || plans[len(plans)-1].vertices*9+plans[len(plans)-1].indices+vertices*9+end-begin > words {
			plans = append(plans, pre2StreamPlan{})
		}
		p := &plans[len(plans)-1]
		p.pieces = append(p.pieces, pre2StreamPiece{d, begin, end, vertices, uint32(p.vertices), uint32(p.indices)})
		p.vertices += vertices
		p.indices += end - begin
	}
	for _, d := range order {
		// 原索引逐项取WORD；超出此前缀的CPU顶点原本就不被GPU引用，原arena/hash仍完整保留。
		vertices := min(len(d.vertices), 1<<16)
		if vertices*9+len(d.indices) <= words {
			add(d, 0, len(d.indices), vertices, false)
			continue
		}
		batch := (words - vertices*9) / 3 * 3
		if batch <= 0 {
			return nil, fmt.Errorf("%w：PRE2单triangle与WORD顶点前缀超过storage范围", ErrUnsupported)
		}
		for begin := 0; begin < len(d.indices); {
			end := min(len(d.indices), begin+batch)
			add(d, begin, end, vertices, true)
			begin = end
		}
	}
	return plans, nil
}
func encodePRE2Stream(dst []byte, p pre2StreamPlan) {
	clear(dst)
	indexBase := p.vertices * 9 * 4
	for _, part := range p.pieces {
		for i, v := range part.draw.vertices[:part.vertices] {
			at := (int(part.vertexBase) + i) * 36
			for j, x := range [9]float32{v.Position[0], v.Position[1], v.Position[2], v.UV0[0], v.UV0[1], v.Color[0], v.Color[1], v.Color[2], v.Color[3]} {
				binary.LittleEndian.PutUint32(dst[at+j*4:], math.Float32bits(x))
			}
		}
		for i, at := range part.draw.indices[part.begin:part.end] {
			binary.LittleEndian.PutUint32(dst[indexBase+(int(part.first)+i)*4:], part.vertexBase+at)
		}
	}
}
func pre2Flags(r *Renderer, d *pre2Draw) uint32 {
	flags := uint32(30)
	if r.scene.environment.LightingEnabled {
		flags |= 1
	}
	return flags &^ d.descriptor[0]
}

type pre2BindingKey struct {
	pipeline, image, stream rendering.SceneResourceRef
	bytes                   uint64
}

func (r *Renderer) createPRE2Binding(page *modelPacketPage, k pre2BindingKey) (rendering.SceneResourceRef, error) {
	return r.resources.CreateBindings(rendering.SceneBindingsDesc{
		Pipeline: k.pipeline,
		Buffers: []rendering.SceneBufferBinding{
			{Binding: 0, Range: rendering.SceneBufferRange{Resource: page.uniform, Bytes: frameUniformBytes}},
			{Binding: 7, Range: r.localLightBinding()},
			{Binding: 8, Range: rendering.SceneBufferRange{Resource: page.fxView, Bytes: fxViewUniformBytes}},
			{Binding: 9, Range: rendering.SceneBufferRange{Resource: k.stream, Bytes: k.bytes}},
		},
		Images: []rendering.SceneImageBinding{{Binding: 1, Image: k.image, Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}},
	})
}

// 每页独占作者Ref；仅CPU归还且GPU完成后重写。PerFlight不替代不同旧packet的独立资源。
func (r *Renderer) preparePRE2Page(page *modelPacketPage, f *classicFrame) (err error) {
	needed := make(map[AssetKey]*pre2Draw)
	var order []*pre2Draw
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
	}
	reuse := len(needed) == len(page.pre2Geometry)
	for key := range needed {
		if _, ok := page.pre2Geometry[key]; !ok {
			reuse = false
			break
		}
	}
	streams := append([]pre2StreamPage(nil), page.pre2Streams...)
	geometry := page.pre2Geometry
	active := page.pre2Active
	var plans []pre2StreamPlan
	var created []rendering.SceneResourceRef
	committed := false
	defer func() {
		if !committed && len(created) > 0 {
			err = errors.Join(err, r.retire(created))
		}
	}()
	if !reuse {
		plans, err = planPRE2Streams(order, r.pre2StreamLimit())
		if err != nil {
			return err
		}
		active = len(plans)
		for len(streams) < active {
			streams = append(streams, pre2StreamPage{})
		}
		var growth uint64
		for i, p := range plans {
			need := uint64(p.vertices*36 + p.indices*4)
			if streams[i].bytes >= need {
				continue
			}
			capacity := min(uint64(pre2GrowthCapacity(int(streams[i].bytes/4), int(need/4)))*4, r.pre2StreamLimit())
			bytes := pre2StreamBytes(capacity)
			if bytes > pre2PayloadByteLimit-growth {
				return ErrUnsupported
			}
			growth += bytes
			streams[i] = pre2StreamPage{modelStoragePage: modelStoragePage{bytes: capacity}}
		}
		if held := r.pre2HeldBytes(); growth > pre2PayloadByteLimit-held {
			return fmt.Errorf("%w：PRE2 stream旧页与完整增长峰值", ErrUnsupported)
		}
		for i := range plans {
			if streams[i].ref.Valid() {
				continue
			}
			ref, e := r.resources.CreateBuffer(rendering.SceneBufferDesc{Bytes: streams[i].bytes, Usage: rendering.SceneBufferStorage, HostVisible: true, PerFlight: true})
			if e != nil {
				return e
			}
			created = append(created, ref)
			streams[i].ref = ref
			streams[i].source = make([]byte, int(streams[i].bytes))
		}
		geometry = make(map[AssetKey]pre2DrawRanges, len(needed))
		for i, p := range plans {
			for _, part := range p.pieces {
				next := pre2StreamRange{pre2GeometryRef{ref: streams[i].ref, bytes: uint64(part.vertices*36 + (part.end-part.begin)*4), count: uint32(part.end - part.begin), first: part.first}, i}
				ranges, ok := geometry[part.draw.hash]
				if !ok {
					ranges.pre2StreamRange = next
				} else {
					ranges.more = append(ranges.more, next)
				}
				geometry[part.draw.hash] = ranges
			}
		}
	}
	bindings := make(map[pre2BindingKey]rendering.SceneResourceRef)
	if len(order) > 0 {
		if err = r.ensureLocalLights(); err != nil {
			return err
		}
		if err = r.ensureFXView(page); err != nil {
			return err
		}
	}
	for _, d := range order {
		pipeline, e := r.pre2Pipeline(nativePipelineKey{pre2Flags(r, d), d.descriptor[5], mdx.PrimitiveTriangles})
		if e != nil {
			return e
		}
		image, e := r.sceneTexture(d.binding.Texture)
		if e != nil {
			return e
		}
		ranges := geometry[d.hash]
		for i := -1; i < len(ranges.more); i++ {
			g := ranges.pre2StreamRange
			if i >= 0 {
				g = ranges.more[i]
			}
			s := streams[g.stream]
			k := pre2BindingKey{pipeline, image, s.ref, s.bytes}
			if _, ok := bindings[k]; ok {
				continue
			}
			binding, ok := page.pre2Bindings[k]
			if !ok {
				binding, e = r.createPRE2Binding(page, k)
				if e != nil {
					return e
				}
				created = append(created, binding)
			}
			bindings[k] = binding
		}
	}
	var retired []rendering.SceneResourceRef
	for k, ref := range page.pre2Bindings {
		if _, ok := bindings[k]; !ok {
			retired = append(retired, ref)
		}
	}
	for i, s := range page.pre2Streams {
		if s.ref != streams[i].ref {
			retired = append(retired, s.ref)
		}
	}
	if err = r.retire(retired); err != nil {
		return err
	}
	if !reuse {
		// 所有可失败的资源步骤完成才覆盖空闲页正文；旧busy页及旧frame数值体均不借用。
		for i, p := range plans {
			encodePRE2Stream(streams[i].source, p)
			streams[i].indexBase = uint32(p.vertices * 9)
		}
		page.pre2Revision++
	}
	page.pre2Streams, page.pre2Geometry, page.pre2Bindings = streams, geometry, bindings
	page.pre2Active = active
	page.pre2Bytes = 0
	for _, s := range streams {
		page.pre2Bytes += uint64(cap(s.source)) + (1+rendering.SceneMaxFramesInFlight)*s.bytes
	}
	committed = true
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
	vs, err := shader("pre2_stream.vert")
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
	ref, err := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, PushBytes: 112, StandardVertex: false, Target: r.target.target, Bindings: []rendering.SceneBindingLayout{{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment}, {Binding: 1, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment}, {Binding: 7, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex}, {Binding: 8, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex}, {Binding: 9, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex}}, Pipeline: settings})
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
	flags := pre2Flags(r, d)
	pipeline, err := r.pre2Pipeline(nativePipelineKey{flags, d.descriptor[5], mdx.PrimitiveTriangles})
	if err != nil {
		return err
	}
	image, err := r.sceneTexture(d.binding.Texture)
	if err != nil {
		return err
	}
	ranges, ok := page.pre2Geometry[d.hash]
	if !ok {
		return ErrConflict
	}
	for i := -1; i < len(ranges.more); i++ {
		g := ranges.pre2StreamRange
		if i >= 0 {
			g = ranges.more[i]
		}
		stream := page.pre2Streams[g.stream]
		binding, ok := page.pre2Bindings[pre2BindingKey{pipeline, image, stream.ref, stream.bytes}]
		if !ok {
			return ErrConflict
		}
		offset := uint32(len(pass.Push))
		pass.Push = append(pass.Push, make([]byte, 112)...)
		push := pass.Push[offset:]
		for j, v := range f.projection {
			binary.LittleEndian.PutUint32(push[j*4:], math.Float32bits(v))
		}
		alpha := uint32(4)
		switch d.descriptor[5] {
		case 0:
			alpha = 0
		case 1:
			alpha = 192
		}
		binary.LittleEndian.PutUint32(push[64:], alpha)
		binary.LittleEndian.PutUint32(push[68:], flags)
		slots := d.lightSlots
		if flags&1 == 0 {
			slots = localLightSlots{}
		}
		binary.LittleEndian.PutUint32(push[72:], slots.count)
		binary.LittleEndian.PutUint32(push[76:], stream.indexBase)
		for j, v := range f.normalWorld {
			binary.LittleEndian.PutUint32(push[80+j*4:], math.Float32bits(v))
		}
		for j, word := range slots.packed {
			binary.LittleEndian.PutUint32(push[96+j*4:], word)
		}
		pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, VertexCount: g.count, FirstVertex: g.first, InstanceCount: 1, PushOffset: offset, PushBytes: 112})
	}
	return nil
}

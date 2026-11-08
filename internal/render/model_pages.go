package render

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sync"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const modelPageBytes = 1 << 20
const modelPacketByteLimit = 64 << 20
const fxViewUniformBytes = 64

type nativePipelineKey struct {
	flags, blend uint32
	topology     mdx.PrimitiveTopology
}
type nativeBindingKey struct {
	pipeline, uv rendering.SceneResourceRef
	data         rendering.SceneBufferRange
	textures     [2]rendering.SceneResourceRef
}
type modelStoragePage struct {
	ref   rendering.SceneResourceRef
	bytes uint64
}
type modelPacketPage struct {
	busy            bool
	epoch           uint64
	uniform         rendering.SceneResourceRef
	fxView          rendering.SceneResourceRef
	storage         []modelStoragePage
	bindings        map[nativeBindingKey]rendering.SceneResourceRef
	waterBindings   map[waterBindingKey]rendering.SceneResourceRef
	cliffBindings   map[cliffBindingKey]rendering.SceneResourceRef
	pre2Bindings    map[pre2BindingKey]rendering.SceneResourceRef
	pre2Geometry    map[AssetKey]pre2DrawRanges
	pre2Bytes       uint64
	pre2Streams     []pre2StreamPage
	pre2Active      int
	pre2Revision    uint64
	resident        *pre2ResidentPage
	ribbonBindings  map[waterBindingKey]rendering.SceneResourceRef
	ribbonGeometry  map[AssetKey]ribbonGeometryRef
	ribbonBytes     uint64
	weatherBindings map[waterBindingKey]rendering.SceneResourceRef
	weatherGeometry map[AssetKey]pre2GeometryRef
	splatGeometry   map[AssetKey]pre2GeometryRef
}
type modelPageLease struct {
	once               sync.Once
	renderer           *Renderer
	page               *modelPacketPage
	gpu                rendering.SceneFrameLease
	identity           FrameIdentity
	resident           *pre2ResidentSubmission
	released, finished bool
}

func (l *modelPageLease) RecordSubmission(n uint64) {
	if s, ok := l.gpu.(rendering.SceneSubmissionLease); ok {
		s.RecordSubmission(n)
	}
	l.resident.record(n)
}
func (l *modelPageLease) Release() {
	l.once.Do(func() {
		if l.gpu != nil {
			l.gpu.Release()
		}
		l.renderer.mu.Lock()
		l.released = true
		l.releasePageLocked()
		l.renderer.mu.Unlock()
	})
}

// CPU借用归还与真实GPU完成分开；取消/录制失败只在已知未提交时可归还。
// 暂停可以撤销呈现progress，独立lease目录仍等待原fence。
func (l *modelPageLease) releasePageLocked() {
	if l.released && (l.finished || l.gpu == nil) {
		l.page.busy = false
		delete(l.renderer.modelLeases, l.identity.Token)
	}
}

func (r *Renderer) acquireModelPage() (*modelPacketPage, error) {
	r.mu.Lock()
	var page *modelPacketPage
	for _, p := range r.modelPages {
		if !p.busy {
			page = p
			break
		}
	}
	if page == nil {
		if len(r.modelPages) >= 64 {
			r.mu.Unlock()
			return nil, ErrCaptureLimit
		}
		page = &modelPacketPage{bindings: make(map[nativeBindingKey]rendering.SceneResourceRef)}
		r.modelPages = append(r.modelPages, page)
	}
	page.busy = true
	r.mu.Unlock()
	if page.epoch != r.target.epoch {
		if err := r.clearPRE2ResidentBindings(page); err != nil {
			r.releaseModelPage(page)
			return nil, err
		}
		refs := make([]rendering.SceneResourceRef, 0, len(page.bindings))
		for _, ref := range page.bindings {
			refs = append(refs, ref)
		}
		for _, ref := range page.waterBindings {
			refs = append(refs, ref)
		}
		for _, ref := range page.cliffBindings {
			refs = append(refs, ref)
		}
		for _, ref := range page.pre2Bindings {
			refs = append(refs, ref)
		}
		for _, ref := range page.ribbonBindings {
			refs = append(refs, ref)
		}
		for _, ref := range page.weatherBindings {
			refs = append(refs, ref)
		}
		if err := r.retire(refs); err != nil {
			r.releaseModelPage(page)
			return nil, err
		}
		clear(page.bindings)
		clear(page.waterBindings)
		clear(page.cliffBindings)
		clear(page.pre2Bindings)
		clear(page.ribbonBindings)
		clear(page.weatherBindings)
		page.epoch = r.target.epoch
	}
	if !page.uniform.Valid() {
		ref, err := r.resources.CreateBuffer(rendering.SceneBufferDesc{Bytes: frameUniformBytes, Usage: rendering.SceneBufferUniform | rendering.SceneBufferTransferTarget | rendering.SceneBufferTransferSource, PerFlight: true})
		if err != nil {
			r.releaseModelPage(page)
			return nil, err
		}
		page.uniform = ref
	}
	return page, nil
}
func (r *Renderer) releaseModelPage(p *modelPacketPage) { r.mu.Lock(); p.busy = false; r.mu.Unlock() }

// 每页至多一份64B逆View，与原uniform一样只在双边释放后更新；最多64页为4KiB逻辑payload。
// PerFlight复制、对齐与资源头沿owner计量，不把逻辑正文当成GPU物理内存上界。
func (r *Renderer) ensureFXView(page *modelPacketPage) error {
	if page.fxView.Valid() {
		return nil
	}
	ref, err := r.resources.CreateBufferInitialized(rendering.SceneBufferDesc{Bytes: fxViewUniformBytes, Usage: rendering.SceneBufferUniform | rendering.SceneBufferTransferTarget, PerFlight: true}, encodeFXView(identity()))
	if err == nil {
		page.fxView = ref
	}
	return err
}

func encodeFXView(view [16]float32) []byte {
	body := make([]byte, fxViewUniformBytes)
	for i, value := range view {
		binary.LittleEndian.PutUint32(body[i*4:], math.Float32bits(value))
	}
	return body
}
func (r *Renderer) modelStorageLimit() uint64 {
	limit := uint64(modelPageBytes)
	if c, ok := r.resources.(interface {
		Capabilities() rendering.SceneDeviceCapabilities
	}); ok {
		caps := c.Capabilities()
		if caps.MaxStorageBufferRange != 0 {
			limit = min(limit, uint64(caps.MaxStorageBufferRange))
		}
	}
	return limit &^ 3
}
func (r *Renderer) ensureModelStorage(page *modelPacketPage, index int, bytes uint64) (modelStoragePage, error) {
	if bytes == 0 || bytes > r.modelStorageLimit() {
		return modelStoragePage{}, fmt.Errorf("%w：模型storage完整范围超过设备能力", ErrUnsupported)
	}
	if index < len(page.storage) && page.storage[index].bytes >= bytes {
		return page.storage[index], nil
	}
	capacity := uint64(4096)
	for capacity < bytes {
		capacity *= 2
	}
	capacity = min(capacity, r.modelStorageLimit())
	ref, err := r.resources.CreateBuffer(rendering.SceneBufferDesc{Bytes: capacity, Usage: rendering.SceneBufferStorage | rendering.SceneBufferTransferTarget | rendering.SceneBufferTransferSource, PerFlight: true})
	if err != nil {
		return modelStoragePage{}, err
	}
	next := modelStoragePage{ref, capacity}
	if index < len(page.storage) {
		old := page.storage[index]
		var refs []rendering.SceneResourceRef
		for k, b := range page.bindings {
			if k.data.Resource == old.ref {
				refs = append(refs, b)
				delete(page.bindings, k)
			}
		}
		refs = append(refs, old.ref)
		if err := r.retire(refs); err != nil {
			return modelStoragePage{}, errors.Join(err, r.retire([]rendering.SceneResourceRef{ref}))
		}
		page.storage[index] = next
	} else {
		page.storage = append(page.storage, next)
	}
	return next, nil
}
func nativePipelineSettings(k nativePipelineKey) rendering.ShaderPipelineDataCompiled {
	s := pipelineSettings(pipelineKey{})
	s.Rasterization.FrontFace = gpu_enums.FrontFaceClockwise
	if k.flags&16 == 0 {
		s.Rasterization.CullMode = gpu_enums.CullModeNone
	}
	s.DepthStencil.DepthWriteEnable = k.flags&8 != 0
	s.DepthStencil.DepthCompareOp = gpu_enums.CompareOpAlways
	if k.flags&4 != 0 {
		s.DepthStencil.DepthCompareOp = gpu_enums.CompareOpLessOrEqual
	}
	switch k.topology {
	case mdx.PrimitivePoints:
		s.InputAssembly.Topology = gpu_enums.PrimitiveTopologyPointList
	case mdx.PrimitiveLines:
		s.InputAssembly.Topology = gpu_enums.PrimitiveTopologyLineList
	case mdx.PrimitiveLineStrip:
		s.InputAssembly.Topology = gpu_enums.PrimitiveTopologyLineStrip
	default:
		s.InputAssembly.Topology = gpu_enums.PrimitiveTopologyTriangleList
	}
	b := s.ColorBlendAttachments[0]
	b.BlendEnable = k.blend != 0
	b.SrcColorBlendFactor = gpu_enums.BlendFactorOne
	b.DstColorBlendFactor = gpu_enums.BlendFactorZero
	switch k.blend {
	case 1, 2:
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
func (r *Renderer) nativePipeline(k nativePipelineKey) (rendering.SceneResourceRef, error) {
	if r.target.nativePipelines == nil {
		r.target.nativePipelines = make(map[nativePipelineKey]rendering.SceneResourceRef)
	}
	if ref, ok := r.target.nativePipelines[k]; ok {
		return ref, nil
	}
	vs, err := shader("model.vert")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	fs, err := shader("model.frag")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	layout := []rendering.SceneBindingLayout{{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment}}
	for i := uint32(1); i <= 4; i++ {
		layout = append(layout, rendering.SceneBindingLayout{Binding: i, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment})
	}
	// 7为帧级局部灯表，只由vertex顶点光照读取。
	for i := uint32(5); i <= 7; i++ {
		layout = append(layout, rendering.SceneBindingLayout{Binding: i, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex})
	}
	ref, err := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, Bindings: layout, PushBytes: 96, StandardVertex: true, Target: r.target.target, Pipeline: nativePipelineSettings(k)})
	if err == nil {
		r.target.nativePipelines[k] = ref
	}
	return ref, err
}
func (r *Renderer) nativeBinding(page *modelPacketPage, k nativeBindingKey, uvBytes uint64) (rendering.SceneResourceRef, error) {
	if ref, ok := page.bindings[k]; ok {
		return ref, nil
	}
	if err := r.ensureLocalLights(); err != nil {
		return rendering.SceneResourceRef{}, err
	}
	ref, err := r.resources.CreateBindings(rendering.SceneBindingsDesc{Pipeline: k.pipeline, Buffers: []rendering.SceneBufferBinding{{Binding: 0, Range: rendering.SceneBufferRange{Resource: page.uniform, Bytes: frameUniformBytes}}, {Binding: 5, Range: k.data}, {Binding: 6, Range: rendering.SceneBufferRange{Resource: k.uv, Bytes: uvBytes}}, {Binding: 7, Range: r.localLightBinding()}}, Images: []rendering.SceneImageBinding{{Binding: 1, Image: k.textures[0], Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}, {Binding: 2, Image: k.textures[1], Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}, {Binding: 3, Image: k.textures[0], Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}, {Binding: 4, Image: k.textures[1], Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}}})
	if err == nil {
		page.bindings[k] = ref
	}
	return ref, err
}

type modelExecutable struct {
	geo       *sampledGeoset
	layer     classicLayerDraw
	primitive classicPrimitiveGPU
	water     *waterDraw
	pre2      *pre2Draw
	ribbon    *ribbonDraw
}

func sharedLayerInputs(g *sampledGeoset) bool {
	var first *sampledLayer
	for i := range g.layers {
		l := &g.layers[i]
		if l.visibility == 0 {
			continue
		}
		if first == nil {
			first = l
			continue
		}
		if l.visibility != first.visibility || l.draw.coord != first.draw.coord {
			return false
		}
	}
	return true
}
func nativeExecutables(f *classicFrame) []modelExecutable {
	return nativeExecutablesInto(nil, f)
}

func nativeExecutablesInto(out []modelExecutable, f *classicFrame) []modelExecutable {
	out = out[:0]
	emit := func(g *sampledGeoset, index int, p classicPrimitiveGPU, shared bool, first int, state *[2]mdx.ClassicMatrix48) {
		d := g.layers[index].draw
		if shared {
			d.matrix = g.layers[first].draw.matrix
			d.coord = g.layers[first].draw.coord
			if d.descriptor[5] == 4 {
				d.packed = d.packed&0xff000000 | 0xffffff
			}
		}
		if gameClassicMaterial(g.source.asset) {
			input := g.layers[index].draw
			if shared {
				input = g.layers[first].draw
			}
			// Game AC00有效UV数为零时不写矩阵；状态只活在本次原生entry内。
			if input.coord[0] != math.MaxUint32 {
				*state = input.matrix
			}
			d.matrix = *state
		}
		out = append(out, modelExecutable{geo: g, layer: d, primitive: p})
	}
	whole := func(g *sampledGeoset, queue24 bool) {
		state := [2]mdx.ClassicMatrix48{matrixIdentity48(), matrixIdentity48()}
		first := -1
		for i, l := range g.layers {
			if l.visibility != 0 {
				first = i
				break
			}
		}
		if first < 0 {
			return
		}
		draws := g.source.gpu.geosets[g.index].draws
		if sharedLayerInputs(g) {
			// 仅24B A390共享路径在AC00前拒最终alpha0；20B A4A0没有该门。
			if queue24 && gameClassicMaterial(g.source.asset) && g.layers[first].draw.packed>>24 == 0 {
				return
			}
			for _, p := range draws {
				for i, l := range g.layers {
					if l.visibility != 0 {
						emit(g, i, p, true, first, &state)
					}
				}
			}
		} else {
			for i, l := range g.layers {
				if l.visibility == 0 {
					continue
				}
				for _, p := range draws {
					emit(g, i, p, false, first, &state)
				}
			}
		}
	}
	for _, record := range f.q20 {
		if record.words[1]&3 == 3 {
			whole(record.geo, false)
		} else {
			state := [2]mdx.ClassicMatrix48{matrixIdentity48(), matrixIdentity48()}
			for _, p := range record.geo.source.gpu.geosets[record.geo.index].draws {
				emit(record.geo, record.layer, p, false, record.layer, &state)
			}
		}
	}
	for _, record := range f.q24 {
		if record.water != nil {
			out = append(out, modelExecutable{water: record.water})
		} else if record.pre2 != nil {
			out = append(out, modelExecutable{pre2: record.pre2})
		} else if record.ribbon != nil {
			out = append(out, modelExecutable{ribbon: record.ribbon})
		} else {
			whole(record.geo, true)
		}
	}
	return out
}
func appendMatrix48(dst []byte, m mdx.ClassicMatrix48) []byte {
	var words [48]byte
	for i, v := range m {
		binary.LittleEndian.PutUint32(words[i*4:], math.Float32bits(v))
	}
	return append(dst, words[:]...)
}

func (r *Renderer) appendNativeModels(pass *rendering.ScenePassPacket, page *modelPacketPage) ([]rendering.SceneUpload, error) {
	f := r.modelFrame
	if err := r.preparePRE2Page(page, f); err != nil {
		return nil, err
	}
	if err := r.prepareRibbonPage(page, f); err != nil {
		return nil, err
	}
	draws := nativeExecutablesInto(r.nativeExecutionScratch, f)
	r.nativeExecutionScratch = draws[:0]
	// 参数冻结cull前完整范围；所有出口都清引用，不能只清后来压缩的可见前缀。
	defer func(all []modelExecutable) { clear(all) }(draws)
	limit := r.modelStorageLimit()
	// 使用该帧冻结的视图投影，只在实际提交主网格时剔除屏外盒。
	var vp [16]float32
	for i := range vp {
		vp[i] = math.Float32frombits(binary.LittleEndian.Uint32(f.uniform[i*4:]))
	}
	// 原序保留效果与可见网格，并预得每片完整大小；越界仍在原消费位置报错。
	var blobSizes []uint64
	var plannedTotal, blobUsed uint64
	var textureBatch modelTextureBatch
	// 两遍共用同一短命目录；只在原逻辑分片内复用同一冻结GEOS的palette和normal。
	paletteOffsets := make(map[*sampledGeoset][2]uint32)
	kept := 0
	for i, draw := range draws {
		mesh := draw.ribbon == nil && draw.pre2 == nil && draw.water == nil
		if mesh && !visible(draw.geo.box, vp) {
			continue
		}
		if kept != i {
			draws[kept] = draw
		}
		kept++
		if !mesh {
			continue
		}
		bytes := uint64(len(draw.geo.groups))*48 + 144
		if bytes > limit || plannedTotal > modelPacketByteLimit-bytes {
			break
		}
		textureBatch.add(r.scene, draw.layer.texture)
		if len(blobSizes) == 0 || blobUsed+bytes > limit {
			blobSizes = append(blobSizes, 0)
			blobUsed = 0
			clear(paletteOffsets)
		}
		actual := uint64(96)
		if _, known := paletteOffsets[draw.geo]; !known {
			actual += uint64(len(draw.geo.groups))*48 + 48
			paletteOffsets[draw.geo] = [2]uint32{}
		}
		blobSizes[len(blobSizes)-1] += actual
		blobUsed += bytes
		plannedTotal += bytes
	}
	draws = draws[:kept]
	if len(textureBatch.jobs) != 0 {
		if err := textureBatch.decode(r.scene); err != nil {
			return nil, err
		}
		defer textureBatch.restorePending(r.scene)
	}
	clear(paletteOffsets)
	var blobs [][]byte
	var total uint64
	blobUsed = 0
	for _, draw := range draws {
		if draw.ribbon != nil {
			if err := r.appendRibbonRuns(pass, page, draw.ribbon); err != nil {
				return nil, err
			}
			continue
		}
		if draw.pre2 != nil {
			if err := r.appendPRE2Run(pass, page, draw.pre2, f.pre2); err != nil {
				return nil, err
			}
			continue
		}
		if draw.water != nil {
			if err := r.appendWaterRun(pass, page, draw.water); err != nil {
				return nil, err
			}
			continue
		}
		g, d := draw.geo, draw.layer
		bytes := uint64(len(g.groups))*48 + 144
		if bytes > limit || total > modelPacketByteLimit-bytes {
			return nil, fmt.Errorf("%w：模型完整冻结页超过有界容量", ErrUnsupported)
		}
		if len(blobs) == 0 || blobUsed+bytes > limit {
			blobs = append(blobs, make([]byte, 0, int(blobSizes[len(blobs)])))
			blobUsed = 0
			clear(paletteOffsets)
		}
		index := len(blobs) - 1
		blob := blobs[index]
		offsets, known := paletteOffsets[g]
		if !known {
			offsets[0] = uint32(len(blob) / 4)
			for _, m := range g.groups {
				blob = appendMatrix48(blob, m)
			}
			offsets[1] = uint32(len(blob) / 4)
			blob = appendMatrix48(blob, g.normal)
			paletteOffsets[g] = offsets
		}
		start, normal := offsets[0], offsets[1]
		tex0 := uint32(len(blob) / 4)
		blob = appendMatrix48(blob, d.matrix[0])
		tex1 := uint32(len(blob) / 4)
		blob = appendMatrix48(blob, d.matrix[1])
		blobs[index] = blob
		total += bytes
		blobUsed += bytes
		storage, err := r.ensureModelStorage(page, index, blobSizes[index])
		if err != nil {
			return nil, err
		}
		flags := uint32(30)
		if r.scene.environment.LightingEnabled {
			flags |= 1
		}
		flags &= ^d.descriptor[0]
		pipeline, err := r.nativePipeline(nativePipelineKey{flags, d.descriptor[5], draw.primitive.topology})
		if err != nil {
			return nil, err
		}
		geo := g.source.gpu.geosets[g.index]
		// 只读已校验源目录，O(1)恢复原N和S；不扩作者UV，也不把4B占位当默认输入。
		vertices := uint32(len(g.source.gpu.data.Geosets[g.index].Vertices) / 3)
		uvRef := geo.uv
		uvBytes := max(uint64(4), uint64(len(geo.uvMax))*uint64(vertices)*8)
		uvOffsets := [2]uint32{d.coord[0] * vertices * 2, d.coord[1] * vertices * 2}
		if gameClassicMaterial(g.source.asset) && d.coord[0] == math.MaxUint32 {
			uvRef, uvBytes = geo.defaultUV, uint64(vertices)*8
			uvOffsets = [2]uint32{}
			if uvRef == (rendering.SceneResourceRef{}) || uvBytes == 0 {
				return nil, fmt.Errorf("%w：默认UV资源未完整冷登记", ErrConflict)
			}
		}
		var images [2]rendering.SceneResourceRef
		for i, key := range d.texture {
			images[i], err = r.sceneTexture(key)
			if err != nil {
				return nil, err
			}
		}
		geometry, err := r.ensureClassicGeometry(g.source, g.index)
		if err != nil {
			return nil, err
		}
		binding, err := r.nativeBinding(page, nativeBindingKey{pipeline: pipeline, uv: uvRef, data: rendering.SceneBufferRange{Resource: storage.ref, Bytes: storage.bytes}, textures: images}, uvBytes)
		if err != nil {
			return nil, err
		}
		offset := uint32(len(pass.Push))
		pass.Push = append(pass.Push, make([]byte, 96)...)
		push := pass.Push[offset:]
		words := [24]uint32{start, normal, tex0, tex1, d.packed, 0, d.descriptor[1], d.descriptor[2], uint32(g.state.SkinMode), uint32(len(g.groups)), 0, flags, uvOffsets[0], uvOffsets[1], vertices, 0, d.source.Shading & 1, d.descriptor[5], 0, 0}
		if g.normalize {
			words[10] = 1
		}
		// source.w=本实例局部灯数，reserved=8个16位灯表索引；无灯保0。
		if lights := f.lights.object(g.object); lights.count != 0 {
			words[19] = lights.count
			copy(words[20:], lights.packed[:])
		}
		if d.descriptor[5] != 0 {
			words[5] = 4
			if d.descriptor[5] == 1 {
				words[5] = 192
			}
		} else {
			words[5] = 256
		}
		for i, w := range words {
			binary.LittleEndian.PutUint32(push[i*4:], w)
		}
		pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: geometry, IndexCount: draw.primitive.count, FirstIndex: draw.primitive.first, InstanceCount: 1, PushOffset: offset, PushBytes: 96})
	}
	uploads := []rendering.SceneUpload{{Target: rendering.SceneBufferRange{Resource: page.uniform, Bytes: frameUniformBytes}, Source: append([]byte(nil), f.uniform...), Revision: f.sample}}
	for _, stream := range page.pre2Streams[:page.pre2Active] {
		// 固定完整span与页内容版本；同sample的新正文也不能命中旧mirror版本。
		uploads = append(uploads, rendering.SceneUpload{Target: rendering.SceneBufferRange{Resource: stream.ref, Bytes: stream.bytes}, Source: stream.source, Revision: page.pre2Revision})
		pass.Barriers = append(pass.Barriers, rendering.SceneBarrier{Resource: stream.ref, Bytes: stream.bytes, SourceStage: rendering.SceneStageHost, TargetStage: rendering.SceneStageVertex, SourceAccess: rendering.SceneAccessHostWrite, TargetAccess: rendering.SceneAccessShaderRead})
	}
	if page.fxView.Valid() && f.pre2 != nil {
		uploads = append(uploads, rendering.SceneUpload{Target: rendering.SceneBufferRange{Resource: page.fxView, Bytes: fxViewUniformBytes}, Source: encodeFXView(f.pre2.inverseView), Revision: f.sample})
		pass.Barriers = append(pass.Barriers, rendering.SceneBarrier{Resource: page.fxView, Bytes: fxViewUniformBytes, SourceStage: rendering.SceneStageTransfer, TargetStage: rendering.SceneStageVertex, SourceAccess: rendering.SceneAccessTransferWrite, TargetAccess: rendering.SceneAccessUniformRead})
	}
	for i, blob := range blobs {
		storage := page.storage[i]
		uploads = append(uploads, rendering.SceneUpload{Target: rendering.SceneBufferRange{Resource: storage.ref, Bytes: uint64(len(blob))}, Source: blob, Revision: f.sample})
		pass.Barriers = append(pass.Barriers, rendering.SceneBarrier{Resource: storage.ref, Bytes: storage.bytes, SourceStage: rendering.SceneStageTransfer, TargetStage: rendering.SceneStageVertex, SourceAccess: rendering.SceneAccessTransferWrite, TargetAccess: rendering.SceneAccessShaderRead})
	}
	pass.Barriers = append(pass.Barriers, rendering.SceneBarrier{Resource: page.uniform, Bytes: frameUniformBytes, SourceStage: rendering.SceneStageTransfer, TargetStage: rendering.SceneStageVertex | rendering.SceneStageFragment, SourceAccess: rendering.SceneAccessTransferWrite, TargetAccess: rendering.SceneAccessUniformRead})
	return r.appendLocalLightUpload(pass, uploads), nil
}

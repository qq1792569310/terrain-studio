package render

import (
	"encoding/binary"
	"fmt"
	"sort"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type pre2ResidentBindingKey struct{ pipeline, image rendering.SceneResourceRef }
type pre2ResidentPage struct {
	input, output modelStoragePage
	layout        *pre2ResidentLayout
	computes      [3]rendering.SceneResourceRef
	bindings      map[pre2ResidentBindingKey]rendering.SceneResourceRef
	visible       map[uint64]uint32
	source        []byte
}
type pre2ResidentPacket struct {
	passes     []rendering.ScenePassPacket
	uploads    []rendering.SceneUpload
	readbacks  []rendering.SceneReadback
	submission *pre2ResidentSubmission
	summary    rendering.SceneBufferRange
}

func (r *Renderer) clearPRE2ResidentBindings(page *modelPacketPage) error {
	if page.resident == nil {
		return nil
	}
	p := page.resident
	refs := make([]rendering.SceneResourceRef, 0, len(p.bindings)+3)
	for _, ref := range p.computes {
		if ref.Valid() {
			refs = append(refs, ref)
		}
	}
	for _, ref := range p.bindings {
		refs = append(refs, ref)
	}
	if err := r.retire(refs); err != nil {
		return err
	}
	p.computes = [3]rendering.SceneResourceRef{}
	p.bindings = make(map[pre2ResidentBindingKey]rendering.SceneResourceRef)
	p.layout = nil
	return nil
}

func pre2ResidentBarrier(target rendering.SceneStage, access rendering.SceneAccess) rendering.SceneBarrier {
	return rendering.SceneBarrier{SourceStage: rendering.SceneStageAll, TargetStage: target, SourceAccess: rendering.SceneAccessShaderWrite | rendering.SceneAccessShaderRead | rendering.SceneAccessIndirectRead | rendering.SceneAccessTransferWrite | rendering.SceneAccessTransferRead, TargetAccess: access}
}

func (r *Renderer) preparePRE2ResidentPacket(page *modelPacketPage, token uint64) (packet *pre2ResidentPacket, err error) {
	s := r.pre2Resident
	if s == nil {
		return nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.doc != r.scene.docID || s.device != r.device || s.epoch != r.camera.Epoch {
		return nil, fmt.Errorf("%w：PRE2驻留包设备/Doc身份", ErrConflict)
	}
	if err = s.retireLayouts(); err != nil {
		return nil, err
	}
	if err = s.ensureLayout(); err != nil {
		return nil, err
	}
	layout := s.layout
	// 旧包已保存值型Ref并持FW lease；闲置页的旧绑定不能永久钉住整张旧布局。
	for _, oldPage := range r.modelPages {
		if oldPage != page && oldPage.resident != nil && oldPage.resident.layout != nil && oldPage.resident.layout != layout {
			if err = r.clearPRE2ResidentBindings(oldPage); err != nil {
				return nil, err
			}
		}
	}
	if page.resident == nil {
		page.resident = &pre2ResidentPage{bindings: make(map[pre2ResidentBindingKey]rendering.SceneResourceRef)}
	}
	p := page.resident
	var jobs []uint64
	commands := 0
	for id, updates := range s.pending {
		if len(updates) > 0 {
			jobs = append(jobs, id)
			commands += len(updates)
		}
	}
	sort.Slice(jobs, func(i, j int) bool { return s.indices[jobs[i]] < s.indices[jobs[j]] })
	var draws []*pre2Draw
	for _, q := range r.modelFrame.q24 {
		if q.pre2 != nil && q.pre2.emitter.Resident {
			draws = append(draws, q.pre2)
		}
	}
	commandStart := 16 + len(jobs)*4
	visibleStart := commandStart + commands*pre2ResidentCommandWords
	words := uint64(visibleStart) + uint64(len(draws))*16
	outputWords := uint64(16+len(layout.entries)*5) + uint64(layout.slots)
	limit := uint64(r.resources.Capabilities().MaxStorageBufferRange)
	if words*4 > limit || outputWords*4 > limit {
		return nil, fmt.Errorf("%w：PRE2驻留参数或输出超过storage范围", ErrUnsupported)
	}
	changed := p.layout != layout
	ensure := func(buffer *modelStoragePage, bytes uint64, input bool) error {
		bytes = max(bytes, 64)
		if buffer.bytes >= bytes {
			return nil
		}
		usage := rendering.SceneBufferStorage | rendering.SceneBufferTransferSource
		if input {
			usage |= rendering.SceneBufferTransferTarget
		} else {
			usage |= rendering.SceneBufferIndirect
		}
		ref, e := r.resources.CreateBuffer(rendering.SceneBufferDesc{Bytes: bytes, Usage: usage, HostVisible: input, PerFlight: input})
		if e != nil {
			return e
		}
		if buffer.ref.Valid() {
			if e = r.retire([]rendering.SceneResourceRef{buffer.ref}); e != nil {
				return e
			}
		}
		*buffer = modelStoragePage{ref: ref, bytes: bytes}
		changed = true
		return nil
	}
	if err = ensure(&p.input, words*4, true); err != nil {
		return nil, err
	}
	if err = ensure(&p.output, outputWords*4, false); err != nil {
		return nil, err
	}
	if changed {
		if err = r.clearPRE2ResidentBindings(page); err != nil {
			return nil, err
		}
		p.layout = layout
	}
	source := make([]byte, int(words)*4)
	pre2PutWord(source, 0, uint32(len(jobs)))
	pre2PutWord(source, 2, uint32(len(draws)))
	pre2PutWord(source, 3, uint32(visibleStart))
	pre2PutWord(source, 4, uint32(token))
	pre2PutWord(source, 5, uint32(token>>32))
	pre2PutWord(source, 6, uint32(len(layout.entries)))
	pre2PutWord(source, 7, uint32(16+len(layout.entries)*5))
	// 这是本完成帧所引用的持续布局与排序/间接输出申请字节，不冒驱动物理显存。
	storageBytes := layout.catalogBytes + layout.stateBytes + layout.particleBytes + p.output.bytes
	pre2PutWord(source, 8, uint32(storageBytes))
	pre2PutWord(source, 9, uint32(storageBytes>>32))
	submission := &pre2ResidentSubmission{store: s, layout: layout, through: make(map[uint64]uint64, len(jobs))}
	at := commandStart
	for i, id := range jobs {
		updates := s.pending[id]
		pre2PutWord(source, 16+i*4, uint32(s.indices[id]))
		pre2PutWord(source, 17+i*4, uint32(at))
		pre2PutWord(source, 18+i*4, uint32(len(updates)))
		for _, u := range updates {
			encodePRE2ResidentCommand(source, at, u)
			at += pre2ResidentCommandWords
		}
		submission.through[id] = updates[len(updates)-1].Serial
	}
	p.visible = make(map[uint64]uint32, len(draws))
	view := pre2View(r.view.View)
	for i, d := range draws {
		identity := d.emitter.EmitterInstanceID
		index, ok := layout.indices[identity]
		if !ok || layout.entries[index].identity.Generation != d.emitter.Generation {
			return nil, fmt.Errorf("%w：驻留draw不属于当前布局", ErrConflict)
		}
		at := visibleStart + i*16
		pre2PutWord(source, at, uint32(index))
		pre2PutWord(source, at+1, d.emitter.RuntimeFlags)
		matrix := view
		if d.emitter.RuntimeFlags&0x200 != 0 {
			matrix = pre2Multiply(view, d.emitter.NodeWorld)
		}
		for j, v := range matrix {
			pre2PutFloat(source, at+4+j, v)
		}
		p.visible[identity] = uint32(at)
	}
	p.source = source
	buffers := []rendering.SceneBufferBinding{
		{Binding: 0, Range: rendering.SceneBufferRange{Resource: layout.catalog, Bytes: layout.catalogBytes}},
		{Binding: 1, Range: rendering.SceneBufferRange{Resource: layout.states, Bytes: layout.stateBytes}},
		{Binding: 2, Range: rendering.SceneBufferRange{Resource: layout.particles, Bytes: layout.particleBytes}},
		{Binding: 3, Range: rendering.SceneBufferRange{Resource: p.input.ref, Bytes: p.input.bytes}},
		{Binding: 4, Range: rendering.SceneBufferRange{Resource: p.output.ref, Bytes: p.output.bytes}},
	}
	for i := range p.computes {
		if !p.computes[i].Valid() {
			p.computes[i], err = r.resources.CreateBindings(rendering.SceneBindingsDesc{Pipeline: s.pipelines[i+1], Buffers: buffers})
			if err != nil {
				return nil, err
			}
		}
	}
	packet = &pre2ResidentPacket{submission: submission, summary: rendering.SceneBufferRange{Resource: p.output.ref, Bytes: pre2ResidentSummaryBytes}}
	packet.uploads = []rendering.SceneUpload{{Target: rendering.SceneBufferRange{Resource: p.input.ref, Bytes: uint64(len(source))}, Source: source, Revision: token}}
	packet.readbacks = []rendering.SceneReadback{{Source: packet.summary, Tag: pre2ResidentSummaryTag, Mode: rendering.SceneReadbackSummary}}
	var migrations []*pre2ResidentLayout
	for next := layout; next != nil && next.submitted == 0; next = next.parent {
		migrations = append(migrations, next)
	}
	groups := r.resources.Capabilities().MaxComputeGroups[0]
	dispatch := func(stage string, pipeline, binding rendering.SceneResourceRef, count, local uint32, push []byte) error {
		if count == 0 {
			return nil
		}
		total := (count + local - 1) / local
		if total > groups {
			return fmt.Errorf("%w：PRE2驻留dispatch超过设备组数", ErrUnsupported)
		}
		packet.passes = append(packet.passes, rendering.ScenePassPacket{Profile: rendering.ScenePassProfile{Module: "pre2-resident", Stage: stage}, Barriers: []rendering.SceneBarrier{pre2ResidentBarrier(rendering.SceneStageCompute, rendering.SceneAccessShaderRead|rendering.SceneAccessShaderWrite)}, Computes: []rendering.SceneDispatch{{Pipeline: pipeline, Bindings: binding, Groups: [3]uint32{total, 1, 1}, PushBytes: uint32(len(push))}}, Push: push})
		return nil
	}
	for i := len(migrations) - 1; i >= 0; i-- {
		next := migrations[i]
		push := make([]byte, 4)
		binary.LittleEndian.PutUint32(push, uint32(len(next.entries)))
		if err = dispatch("迁移", s.pipelines[0], next.migration, uint32(len(next.entries)), 64, push); err != nil {
			return nil, err
		}
	}
	if err = dispatch("模拟", s.pipelines[1], p.computes[0], uint32(len(jobs)), 64, nil); err != nil {
		return nil, err
	}
	if err = dispatch("统计", s.pipelines[2], p.computes[1], 64, 64, nil); err != nil {
		return nil, err
	}
	if err = dispatch("活动排序", s.pipelines[3], p.computes[2], uint32(len(draws)), 64, nil); err != nil {
		return nil, err
	}
	if len(draws) > 0 {
		if !r.pre2ResidentQuad.Valid() {
			// 固定FW只提供indexed indirect；全帧共用四点六索引，粒子和quad仍由GPU实例编号展开。
			r.pre2ResidentQuad, err = r.resources.CreateGeometry(fmt.Sprintf("v3/%d/pre2-resident-quad/0", r.sceneID), make([]rendering.Vertex, 4), []uint32{0, 1, 2, 3, 2, 1})
			if err != nil {
				return nil, err
			}
		}
		if err = r.ensureLocalLights(); err != nil {
			return nil, err
		}
		if err = r.ensureFXView(page); err != nil {
			return nil, err
		}
	}
	return packet, nil
}

func (r *Renderer) pre2ResidentPipeline(k nativePipelineKey) (rendering.SceneResourceRef, error) {
	if r.target.pre2ResidentPipelines == nil {
		r.target.pre2ResidentPipelines = make(map[nativePipelineKey]rendering.SceneResourceRef)
	}
	if ref, ok := r.target.pre2ResidentPipelines[k]; ok {
		return ref, nil
	}
	vs, err := shader("pre2_resident.vert")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	fs, err := shader("pre2.frag")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	layouts := []rendering.SceneBindingLayout{
		{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment},
		{Binding: 1, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment},
		{Binding: 7, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex},
		{Binding: 8, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex},
	}
	for binding := uint32(9); binding <= 12; binding++ {
		layouts = append(layouts, rendering.SceneBindingLayout{Binding: binding, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex})
	}
	settings := nativePipelineSettings(k)
	settings.Rasterization.FrontFace = gpu_enums.FrontFaceCounterClockwise
	ref, err := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, PushBytes: 112, Target: r.target.target, Bindings: layouts, Pipeline: settings})
	if err == nil {
		r.target.pre2ResidentPipelines[k] = ref
	}
	return ref, err
}

func (r *Renderer) appendPRE2ResidentRun(pass *rendering.ScenePassPacket, page *modelPacketPage, d *pre2Draw, f *pre2Frame) error {
	p := page.resident
	if p == nil || f == nil {
		return ErrConflict
	}
	visible, ok := p.visible[d.emitter.EmitterInstanceID]
	if !ok {
		return ErrConflict
	}
	flags := pre2Flags(r, d)
	pipeline, err := r.pre2ResidentPipeline(nativePipelineKey{flags, d.descriptor[5], mdx.PrimitiveTriangles})
	if err != nil {
		return err
	}
	texture, err := r.sceneTexture(d.binding.Texture)
	if err != nil {
		return err
	}
	key := pre2ResidentBindingKey{pipeline, texture}
	binding, ok := p.bindings[key]
	if !ok {
		layout := p.layout
		binding, err = r.resources.CreateBindings(rendering.SceneBindingsDesc{Pipeline: pipeline, Buffers: []rendering.SceneBufferBinding{
			{Binding: 0, Range: rendering.SceneBufferRange{Resource: page.uniform, Bytes: frameUniformBytes}},
			{Binding: 7, Range: r.localLightBinding()},
			{Binding: 8, Range: rendering.SceneBufferRange{Resource: page.fxView, Bytes: fxViewUniformBytes}},
			{Binding: 9, Range: rendering.SceneBufferRange{Resource: layout.catalog, Bytes: layout.catalogBytes}},
			{Binding: 10, Range: rendering.SceneBufferRange{Resource: layout.particles, Bytes: layout.particleBytes}},
			{Binding: 11, Range: rendering.SceneBufferRange{Resource: p.input.ref, Bytes: p.input.bytes}},
			{Binding: 12, Range: rendering.SceneBufferRange{Resource: p.output.ref, Bytes: p.output.bytes}},
		}, Images: []rendering.SceneImageBinding{{Binding: 1, Image: texture, Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}}})
		if err != nil {
			return err
		}
		p.bindings[key] = binding
	}
	offset := uint32(len(pass.Push))
	pass.Push = append(pass.Push, make([]byte, 112)...)
	push := pass.Push[offset:]
	for i, v := range f.projection {
		pre2PutFloat(push, i, v)
	}
	alpha := uint32(4)
	if d.descriptor[5] == 0 {
		alpha = 0
	}
	if d.descriptor[5] == 1 {
		alpha = 192
	}
	slots := d.lightSlots
	if flags&1 == 0 {
		slots = localLightSlots{}
	}
	pre2PutWord(push, 16, alpha)
	pre2PutWord(push, 17, flags)
	pre2PutWord(push, 18, slots.count)
	pre2PutWord(push, 19, visible)
	for i, v := range f.normalWorld {
		pre2PutFloat(push, 20+i, v)
	}
	for i, v := range slots.packed {
		pre2PutWord(push, 24+i, v)
	}
	index := p.layout.indices[d.emitter.EmitterInstanceID]
	pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: r.pre2ResidentQuad, Indirect: rendering.SceneBufferRange{Resource: p.output.ref, Offset: uint64(64 + index*20), Bytes: 20}, CommandCount: 1, Stride: 20, PushOffset: offset, PushBytes: 112})
	return nil
}

func decodePRE2ResidentSummary(bytes []byte, token uint64) (PRE2ResidentStats, error) {
	if len(bytes) != pre2ResidentSummaryBytes {
		return PRE2ResidentStats{}, fmt.Errorf("PRE2驻留Summary长度无效")
	}
	word := func(i int) uint64 { return uint64(binary.LittleEndian.Uint32(bytes[i*4:])) }
	if word(0)|word(1)<<32 != token {
		return PRE2ResidentStats{}, fmt.Errorf("PRE2驻留Summary Token不符")
	}
	return PRE2ResidentStats{CompletedToken: token, Emitters: word(2), LiveParticles: word(3), Capacity: word(4), Draws: word(5), Vertices: word(6), Indices: word(7), StorageBytes: word(8) | word(9)<<32, VisibleParticles: word(10)}, nil
}

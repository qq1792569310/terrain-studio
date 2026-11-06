package render

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

const pre2RenderByteLimit uint64 = 64 << 20

// PRE2负载继续统计新旧quad、定义getter和GPU页，只检查字节数可表示范围，不设固定内存配额。
const pre2PayloadByteLimit uint64 = math.MaxUint64

type pre2Draw struct {
	emitter    mdx.PRE2EmitterSnapshot
	definition mdx.PRE2EmitterDefinition
	source     *modelSourceGPU
	binding    ModelTextureBinding
	descriptor nativeDescriptor
	vertices   []pre2Vertex
	indices    []uint32
	hash       AssetKey
	collected  bool
	accepted   bool
	visible    bool
	token      uint32
	lightSlots localLightSlots
}
type pre2Frame struct {
	info        mdx.PRE2SnapshotInfo
	draws       []*pre2Draw
	byModel     map[uint64][]*pre2Draw
	stats       PRE2FrameStats
	hash        AssetKey
	projection  [16]float32
	normalWorld [3]float32
	inverseView [16]float32
	eligible    map[derivedModelKey]bool
	storage     *pre2GeometryStorage
	// R86f：目录字节（帧头与逐发射器draw、map、切片开销）只随发射器数定，按布局单列，
	// 不进负载池；stats.OwnedBytes仍是目录＋负载，供B辅助账。
	directory uint64
}
type derivedModelKey struct{ id, generation uint64 }

func (p *pre2Frame) detachStorage() *pre2GeometryStorage {
	if p == nil || p.storage == nil {
		return nil
	}
	s := p.storage
	p.storage = nil
	for _, d := range p.draws {
		d.vertices, d.indices = nil, nil
	}
	s.reset()
	return s
}

func (r *Renderer) returnPRE2Storage(p *pre2Frame) {
	if s := p.detachStorage(); s != nil {
		r.pre2Spare = s
	}
}

func (r *Renderer) commitPRE2Storage(previous *classicFrame) {
	if r.modelFrame.pre2 == nil || r.modelFrame.pre2.storage == nil {
		if previous != nil {
			previous.pre2.detachStorage()
		}
		r.pre2Spare = nil
		return
	}
	if previous != nil {
		r.returnPRE2Storage(previous.pre2)
	}
}

func (r *Renderer) dropModelFrame() {
	if r.modelFrame != nil {
		r.modelFrame.pre2.detachStorage()
	}
	r.modelFrame, r.pre2Spare = nil, nil
}

// 负载池计粒子quad、定义getter、GPU页几何与合页工作区；上一帧目录和native目录不占池。
func (r *Renderer) pre2HeldBytes() uint64 {
	var n uint64
	if r.modelFrame != nil && r.modelFrame.pre2 != nil {
		n = r.modelFrame.pre2.stats.OwnedBytes - r.modelFrame.pre2.directory
	}
	for _, p := range r.modelPages {
		if p.pre2Bytes > math.MaxUint64-n {
			return math.MaxUint64
		}
		n += p.pre2Bytes
	}
	for _, bytes := range [1]uint64{r.pre2Spare.bytes()} {
		if bytes > math.MaxUint64-n {
			return math.MaxUint64
		}
		n += bytes
	}
	return n
}
func (r *Renderer) preparePRE2Frame(input ModelFrameInput, f *classicFrame) (err error) {
	if input.PRE2 == nil {
		if len(input.DerivedModels) != 0 {
			for _, d := range input.DerivedModels {
				if s := r.scene.modelSources[modelSourceID{d.Asset, d.SourceKey}]; s != nil && s.asset.PRE2 != nil {
					return fmt.Errorf("%w：派生PRE2模型缺少快照", ErrConflict)
				}
			}
		}
		for _, id := range r.scene.order {
			o := r.scene.objects[id]
			if o.object.ShadowOnly {
				continue
			}
			if s := r.scene.modelSources[sourceID(o.object)]; s != nil && s.asset.PRE2 != nil {
				return fmt.Errorf("%w：对象PRE2缺少逻辑快照", ErrConflict)
			}
		}
		return nil
	}
	info := input.PRE2.Info()
	if info.DocID != input.DocID || info.Revision != r.scene.revision || info.TerrainOrder != r.scene.terrainBoundary.order {
		return ErrTerrainScopePending
	}
	if info.SimulationRevision != input.SimulationRevision || info.SampleSerial != input.SampleSerial || info.CameraRevision != r.view.Revision || input.PRE2Bindings == nil || input.PRE2DrawModels == nil || !r.view.NativeCamera.Present {
		return fmt.Errorf("%w：PRE2采样/相机/绑定/提交目录身份", ErrConflict)
	}
	n := input.PRE2.EmitterCount()
	if n < 0 || uint64(n) > pre2RenderByteLimit/uint64(unsafe.Sizeof(pre2Draw{})) {
		return fmt.Errorf("%w：PRE2发射器目录预算", ErrUnsupported)
	}
	// R86f：新帧发布前旧帧仍保回退，同布局两份目录同时存在；原把两份目录一起计入64MiB，
	// 发射器超过约20970即拒。目录改按本帧发射器数单列报价，上限只是上面的发射器数门。
	directory := uint64(unsafe.Sizeof(pre2Frame{})) + 1024 + uint64(n)*(uint64(unsafe.Sizeof(pre2Draw{}))+1024)
	var owned uint64
	held := r.pre2HeldBytes()
	if held > pre2PayloadByteLimit || len(input.PRE2DrawModels) > n {
		return fmt.Errorf("%w：PRE2旧flight负载已满或提交目录多于发射器", ErrUnsupported)
	}
	p := &pre2Frame{info: info, byModel: make(map[uint64][]*pre2Draw), draws: make([]*pre2Draw, 0, n), projection: r.view.Projection, normalWorld: [3]float32{r.view.View[2], r.view.View[6], r.view.View[10]}, inverseView: fxInverseView(r.view.View), eligible: make(map[derivedModelKey]bool)}
	for _, id := range input.PRE2DrawModels {
		k := derivedModelKey{id.ModelInstanceID, id.Generation}
		if k.id == 0 || k.generation == 0 || p.eligible[k] {
			return fmt.Errorf("%w：PRE2提交目录重复/空代", ErrConflict)
		}
		p.eligible[k] = true
	}
	seen := make(map[uint64]bool, n)
	var vertexCount, indexCount int
	textureTokens := make(map[LogicalSourceKey]uint32)
	definitions := make(map[*modelSourceGPU][]mdx.PRE2EmitterDefinition)
	var definitionWork uint64
	for i := 0; i < n; i++ {
		e, err := input.PRE2.BorrowEmitter(i)
		if err != nil {
			return err
		}
		if e.ModelInstanceID == 0 || e.EmitterInstanceID == 0 || e.Generation == 0 || seen[e.EmitterInstanceID] {
			return fmt.Errorf("%w：PRE2实例身份重复或为空", ErrConflict)
		}
		seen[e.EmitterInstanceID] = true
		a, k, err := input.PRE2Bindings.ResolvePRE2Binding(e.ModelInstanceID)
		if err != nil {
			return err
		}
		s := r.scene.modelSources[modelSourceID{a, k}]
		if s == nil || s.asset.PRE2 == nil || s.asset.PRE2.Info().Key != e.DefinitionKey {
			return fmt.Errorf("%w：PRE2定义或实际来源不匹配", ErrConflict)
		}
		if e.NodeDomain != s.asset.NodeDomain {
			return fmt.Errorf("%w：PRE2实际节点域与逻辑来源不同", ErrConflict)
		}
		if e.VisibilityDomain != s.asset.VisibilityDomain {
			return fmt.Errorf("%w：PRE2实际可见性域与逻辑来源不同", ErrConflict)
		}
		internalIEEE := e.NodeDomain == mdx.ClassicNodeGameArithmetic
		defs, knownDefinition := definitions[s]
		if !knownDefinition {
			bytes := uint64(s.asset.PRE2.Info().EmitterCount) * uint64(unsafe.Sizeof(mdx.PRE2EmitterDefinition{}))
			if bytes > pre2RenderByteLimit || definitionWork > pre2RenderByteLimit-bytes {
				return fmt.Errorf("%w：PRE2定义getter完整工作区", ErrUnsupported)
			}
			definitionWork += bytes
			if held > pre2PayloadByteLimit || owned > pre2PayloadByteLimit-held || definitionWork > pre2PayloadByteLimit-held-owned {
				return fmt.Errorf("%w：PRE2getter与旧flight同时峰值", ErrUnsupported)
			}
			defs = s.asset.PRE2.PRE2Emitters()
			definitions[s] = defs
		}
		var d *mdx.PRE2EmitterDefinition
		for j := range defs {
			if defs[j].SourceOrdinal == e.SourceOrdinal {
				d = &defs[j]
				break
			}
		}
		b, ok := s.pre2Textures[e.SourceOrdinal]
		// Gx模式0是原13E0F0对FilterMode>4保留的清零材质（不透明），与经典层同一混合表。
		if d == nil || !ok || d.TextureID < 0 || b.TextureID != uint32(d.TextureID) || d.Material.GXBlendMode > 5 {
			return fmt.Errorf("%w：PRE2源/材质/纹理身份", ErrInvalidInput)
		}
		for _, v := range e.NodeWorld {
			if !finite(v) && !internalIEEE {
				return ErrInvalidInput
			}
		}
		for _, v := range e.SortCenter {
			if !finite(v) && !internalIEEE {
				return ErrInvalidInput
			}
		}
		count := uint64(0)
		if e.RuntimeFlags&4 != 0 {
			count++
		}
		if e.RuntimeFlags&8 != 0 {
			count++
		}
		bytes := uint64(len(e.Live)) * uint64(unsafe.Sizeof(mdx.PRE2LiveParticle{}))
		if bytes > pre2PayloadByteLimit || owned > pre2PayloadByteLimit-bytes {
			return fmt.Errorf("%w：PRE2完整quad超过预算", ErrUnsupported)
		}
		owned += bytes
		if held > pre2PayloadByteLimit || owned > pre2PayloadByteLimit-held || definitionWork > pre2PayloadByteLimit-held-owned {
			return fmt.Errorf("%w：PRE2候选与旧flight同时峰值 held=%d owned=%d getter=%d limit=%d", ErrUnsupported, held, owned, definitionWork, pre2PayloadByteLimit)
		}
		// 已核来源与代的系统快照可含运动产生的IEEE值；节点矩阵仍受上方节点域门约束。
		for _, l := range e.Live {
			if !finite(l.Particle.Age) {
				return ErrInvalidInput
			}
		}
		textureToken, known := textureTokens[b.SourceKey]
		if !known {
			textureToken = uint32(len(textureTokens) + 1)
			textureTokens[b.SourceKey] = textureToken
		}
		draw := &pre2Draw{emitter: e, definition: *d, source: s, binding: b, visible: true, token: uint32(i + 1), descriptor: nativeDescriptor{d.Material.DisableFlags, 1, 0, textureToken, 0, d.Material.GXBlendMode}}
		p.stats.Emitters++
		p.stats.LiveParticles += uint64(len(e.Live))
		if e.Retired {
			// 706330仅养尾与回收；46DBC0/46F100只遍历当前模型数组，没有系统退休目录提交。
			p.stats.RetiredEmitters++
		} else {
			quads := uint64(len(e.Live)) * count
			maxInt := uint64(^uint(0) >> 1)
			if quads > maxInt/6 || uint64(vertexCount) > maxInt-quads*4 || uint64(indexCount) > maxInt-quads*6 {
				return fmt.Errorf("%w：PRE2整帧几何长度溢出", ErrUnsupported)
			}
			vertexCount += int(quads * 4)
			indexCount += int(quads * 6)
			if e.RuntimeFlags&0x10 != 0 && len(e.Live) != 0 {
				if uint64(len(e.Live)) == maxInt {
					return fmt.Errorf("%w：PRE2深度工作区长度溢出", ErrUnsupported)
				}
			}
			p.byModel[e.ModelInstanceID] = append(p.byModel[e.ModelInstanceID], draw)
		}
		p.draws = append(p.draws, draw)
	}
	for _, list := range p.byModel {
		sort.Slice(list, func(i, j int) bool { return list[i].emitter.SourceOrdinal < list[j].emitter.SourceOrdinal })
		for i := 1; i < len(list); i++ {
			if list[i-1].emitter.SourceOrdinal == list[i].emitter.SourceOrdinal {
				return fmt.Errorf("%w：同模型重复PRE2源", ErrConflict)
			}
		}
	}
	for k := range p.eligible {
		list := p.byModel[k.id]
		if len(list) == 0 || list[0].emitter.Generation != k.generation {
			return fmt.Errorf("%w：PRE2提交目录没有同代活动快照", ErrConflict)
		}
	}
	// 全目录先验后仍按原draw序检查可失败条件，不为拒绘绕过坏输入。
	view := pre2View(r.view.View)
	for _, draw := range p.draws {
		if !draw.emitter.Retired {
			if err = validatePRE2QuadInput(draw.definition, draw.emitter, view, held, owned+definitionWork); err != nil {
				return err
			}
		}
	}
	p.stats.OwnedBytes = directory + owned
	p.directory = directory
	f.pre2 = p
	return nil
}

// 最终前缀、声明门和排序均已确定，只有真正提交者拥有quad；不回填原队列空位。
func (r *Renderer) materializePRE2Frame(f *classicFrame) (err error) {
	p := f.pre2
	if p == nil {
		return nil
	}
	var vertexCount, indexCount, orderCount, depthCount int
	for _, q := range f.q24 {
		d := q.pre2
		if d == nil || d.accepted {
			continue
		}
		d.accepted = true
		count := 0
		if d.emitter.RuntimeFlags&4 != 0 {
			count++
		}
		if d.emitter.RuntimeFlags&8 != 0 {
			count++
		}
		vertexCount += len(d.emitter.Live) * count * 4
		indexCount += len(d.emitter.Live) * count * 6
		orderCount = max(orderCount, len(d.emitter.Live))
		if d.emitter.RuntimeFlags&0x10 != 0 && len(d.emitter.Live) != 0 {
			depthCount = max(depthCount, len(d.emitter.Live)+1)
		}
	}
	if vertexCount == 0 {
		return nil
	}
	storage := r.pre2Spare
	r.pre2Spare = nil
	if storage == nil {
		storage = &pre2GeometryStorage{}
	}
	p.storage = storage
	defer func() {
		if err != nil {
			r.returnPRE2Storage(p)
		}
	}()
	// getter工作区已在前段消亡；此时只报价实际存活的逻辑Live、旧held及全部新旧arena cap。
	if err = storage.reserve(vertexCount, indexCount, orderCount, depthCount, r.pre2HeldBytes(), p.stats.OwnedBytes-p.directory); err != nil {
		return err
	}
	view := pre2View(r.view.View)
	vStart, iStart := 0, 0
	for _, d := range p.draws {
		if !d.accepted {
			continue
		}
		count := 0
		if d.emitter.RuntimeFlags&4 != 0 {
			count++
		}
		if d.emitter.RuntimeFlags&8 != 0 {
			count++
		}
		vn, in := len(d.emitter.Live)*count*4, len(d.emitter.Live)*count*6
		d.vertices, d.indices, err = pre2QuadGeometryInto(d.definition, d.emitter, view, storage.vertices[vStart:vStart:vStart+vn], storage.indices[iStart:iStart:iStart+in], storage.order, storage.depth)
		if err != nil {
			return err
		}
		vStart, iStart = vStart+vn, iStart+in
		if len(d.indices) != 0 {
			d.hash = pre2DrawHash(d)
		}
	}
	p.stats.OwnedBytes += storage.bytes()
	return nil
}

func pre2DrawHash(d *pre2Draw) AssetKey {
	h := sha256.New()
	h.Write([]byte("v3/pre2-draw/v1\x00"))
	w := &snapshotDigestWriter{hash: h}
	e := d.emitter
	w.bytes(e.DefinitionKey[:])
	if e.NodeDomain != mdx.ClassicNodeLegacy {
		w.bytes([]byte("node-arithmetic/1"))
		w.u32(uint32(e.NodeDomain))
	}
	if e.VisibilityDomain != mdx.PRE2VisibilityLegacy {
		w.bytes([]byte("pre2-visibility/1\x00"))
		w.u32(uint32(e.VisibilityDomain))
	}
	w.u64(e.ModelInstanceID)
	w.u64(e.EmitterInstanceID)
	w.u64(e.Generation)
	w.u32(e.SourceOrdinal)
	w.u32(e.RuntimeFlags)
	w.flag(e.Retired)
	w.matrix(e.NodeWorld)
	for _, n := range e.SortCenter {
		w.f32(n)
	}
	w.bytes(d.source.asset.Key[:])
	w.bytes(d.source.asset.SourceKey[:])
	w.bytes(d.source.asset.RuntimeSourceKey[:])
	w.bytes(d.binding.Texture[:])
	w.bytes(d.binding.SourceKey[:])
	w.u32(d.binding.TextureID)
	w.u32(d.binding.NativeSamplerFlags)
	b := d.descriptor.bytes()
	w.bytes(b[:])
	w.u64(uint64(len(e.Live)))
	// 固定块只合并Write，段间先写余数；所有原字段、长度和位型顺序保持。
	var block [2304]byte
	used := 0
	for _, l := range e.Live {
		record := block[used : used+36]
		binary.LittleEndian.PutUint32(record[0:4], l.PoolSlot)
		for i, n := range l.Particle.Position {
			binary.LittleEndian.PutUint32(record[4+i*4:], math.Float32bits(n))
		}
		binary.LittleEndian.PutUint32(record[16:20], l.Particle.Stage)
		for i, n := range l.Particle.Velocity {
			binary.LittleEndian.PutUint32(record[20+i*4:], math.Float32bits(n))
		}
		binary.LittleEndian.PutUint32(record[32:36], math.Float32bits(l.Particle.Age))
		used += 36
		if used == len(block) {
			h.Write(block[:])
			used = 0
		}
	}
	if used != 0 {
		h.Write(block[:used])
	}
	w.u64(uint64(len(d.vertices)))
	used = 0
	for _, v := range d.vertices {
		record := block[used : used+48]
		for i, n := range v.Position {
			binary.LittleEndian.PutUint32(record[i*4:], math.Float32bits(n))
		}
		// 生产quad的原Normal恒为(+0,+0,1)，紧凑存储不改变v1的48B顶点字节流。
		binary.LittleEndian.PutUint32(record[12:16], 0)
		binary.LittleEndian.PutUint32(record[16:20], 0)
		binary.LittleEndian.PutUint32(record[20:24], 0x3f800000)
		for i, n := range v.UV0 {
			binary.LittleEndian.PutUint32(record[24+i*4:], math.Float32bits(n))
		}
		for i, n := range v.Color {
			binary.LittleEndian.PutUint32(record[32+i*4:], math.Float32bits(n))
		}
		used += 48
		if used == len(block) {
			h.Write(block[:])
			used = 0
		}
	}
	if used != 0 {
		h.Write(block[:used])
	}
	w.u64(uint64(len(d.indices)))
	used = 0
	for _, n := range d.indices {
		binary.LittleEndian.PutUint32(block[used:], n)
		used += 4
		if used == len(block) {
			h.Write(block[:])
			used = 0
		}
	}
	if used != 0 {
		h.Write(block[:used])
	}
	var out AssetKey
	h.Sum(out[:0])
	return out
}

func (r *Renderer) appendPRE2Model(f *classicFrame, model, generation uint64, source modelSourceID) error {
	if f.pre2 == nil {
		return nil
	}
	if !f.pre2.eligible[derivedModelKey{model, generation}] {
		return fmt.Errorf("%w：实际PRE2模型未在本帧可信提交目录", ErrConflict)
	}
	for _, d := range f.pre2.byModel[model] {
		if d.emitter.Generation != generation || (modelSourceID{d.source.asset.Key, d.source.asset.SourceKey}) != source || d.collected {
			return fmt.Errorf("%w：PRE2模型/代/收集身份", ErrConflict)
		}
		d.collected = true
		c, eye := d.emitter.SortCenter, r.view.NativeCamera.Eye
		distance := pre2Distance(c, eye)
		f.stats.Queue24Collected++
		f.pre2.stats.Collected++
		if !f.culled && len(f.q24) < nativeQueueLimit {
			f.q24 = append(f.q24, modelRecord24{words: [6]uint32{2, uint32(d.definition.PriorityPlane), math.Float32bits(distance), d.token, 0, 0}, pre2: d})
			f.pre2.stats.Accepted++
		}
	}
	return nil
}

func (r *Renderer) finishPRE2Frame(f *classicFrame) error {
	if f.pre2 == nil {
		return nil
	}
	w := newSnapshotDigest("v3/pre2-completed-packet/v2\x00")
	i := f.pre2.info
	w.bytes([]byte(i.DocID))
	w.u64(i.Revision)
	w.u64(i.TerrainOrder)
	w.u64(i.SimulationRevision)
	w.u64(i.SampleSerial)
	w.u64(i.StepSerial)
	w.u64(i.PosePublishSerial)
	w.u64(i.CameraRevision)
	w.bytes(i.Digest[:])
	w.bytes(f.uniform)
	for _, v := range r.view.Projection {
		w.f32(v)
	}
	w.u64(uint64(len(f.pre2.draws)))
	for _, d := range f.pre2.draws {
		e := d.emitter
		eligible := f.pre2.eligible[derivedModelKey{e.ModelInstanceID, e.Generation}]
		if !e.Retired && eligible && !d.collected {
			return fmt.Errorf("%w：PRE2提交目录内没有实际模型消费者", ErrConflict)
		}
		// 全量逻辑正文由info.Digest担保；本层补实际来源、绑定和消费资格，不伪造拒绘几何hash。
		w.bytes(e.DefinitionKey[:])
		w.u64(e.ModelInstanceID)
		w.u64(e.EmitterInstanceID)
		w.u64(e.Generation)
		w.u32(e.SourceOrdinal)
		w.u32(e.RuntimeFlags)
		w.u32(uint32(e.NodeDomain))
		w.u32(uint32(e.VisibilityDomain))
		w.bytes(d.source.asset.Key[:])
		w.bytes(d.source.asset.SourceKey[:])
		w.bytes(d.source.asset.RuntimeSourceKey[:])
		w.bytes(d.binding.Texture[:])
		w.bytes(d.binding.SourceKey[:])
		w.u32(d.binding.TextureID)
		w.u32(d.binding.NativeSamplerFlags)
		b := d.descriptor.bytes()
		w.bytes(b[:])
		w.flag(e.Retired)
		w.flag(eligible)
		w.flag(d.collected)
		w.flag(d.visible)
		w.flag(d.accepted)
	}

	// 完整共同24B接受顺序参与绑定；被前缀截掉的FX不能冒作实际draw。
	for _, q := range f.q24 {
		b := q.bytes()
		w.bytes(b[:])
		if q.pre2 != nil {
			w.flag(len(q.pre2.indices) != 0)
			if len(q.pre2.indices) != 0 {
				w.bytes(q.pre2.hash[:])
				f.pre2.stats.Draws++
				f.pre2.stats.Vertices += uint64(len(q.pre2.vertices))
				f.pre2.stats.Indices += uint64(len(q.pre2.indices))
			}
		}
	}
	f.pre2.stats.Truncated = f.pre2.stats.Collected - f.pre2.stats.Accepted
	w.hash.Sum(f.pre2.hash[:0])
	return nil
}

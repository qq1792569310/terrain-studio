package render

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sync"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const (
	pre2ResidentCatalogWords        = 64
	pre2ResidentStateWords          = 8
	pre2ResidentCommandWords        = 32
	pre2ResidentSummaryBytes        = 64
	pre2ResidentSummaryTag   uint64 = 0x505245325253554d
)

type pre2ResidentEntry struct {
	identity   mdx.PRE2ResidentEmitter
	definition mdx.PRE2EmitterDefinition
	capacity   uint32
}

type pre2ResidentPrepared struct {
	frame   *mdx.PRE2ResidentFrame
	catalog *mdx.PRE2ResidentCatalog
	entries []pre2ResidentEntry
	indices map[uint64]int
	updates []mdx.PRE2ResidentUpdate
}

type pre2ResidentLayout struct {
	catalog, states, particles              rendering.SceneResourceRef
	catalogBytes, stateBytes, particleBytes uint64
	entries                                 []pre2ResidentEntry
	offsets                                 []uint32
	indices                                 map[uint64]int
	slots                                   uint32
	parent                                  *pre2ResidentLayout
	migration                               rendering.SceneResourceRef
	submitted                               uint64
}

// CPU目录和待提交命令随同Doc共享；粒子正文只由独立GPU owner拥有。
type pre2ResidentStore struct {
	mu                sync.Mutex
	doc               string
	device            *rendering.GPUDevice
	epoch             uint64
	references        int
	owner             *rendering.SceneResourceOwner
	catalog           *mdx.PRE2ResidentCatalog
	entries           []pre2ResidentEntry
	indices           map[uint64]int
	pending           map[uint64][]mdx.PRE2ResidentUpdate
	accepted          map[uint64]uint64
	layout            *pre2ResidentLayout
	dirty             bool
	requestedCapacity uint64
	pipelines         [4]rendering.SceneResourceRef
}

func newPRE2ResidentStore(doc string, device *rendering.GPUDevice, epoch uint64) *pre2ResidentStore {
	return &pre2ResidentStore{doc: doc, device: device, epoch: epoch, references: 1, indices: make(map[uint64]int), pending: make(map[uint64][]mdx.PRE2ResidentUpdate), accepted: make(map[uint64]uint64)}
}

func (r *Renderer) PRE2ResidentAvailable() bool {
	if r == nil || r.closed || r.device == nil || r.resources == nil {
		return false
	}
	c := r.resources.Capabilities()
	return c.Compute && c.DrawIndirectFirstInstance && c.MaxComputeLocalSize[0] >= 64 && c.MaxComputeInvocations >= 64 && c.MaxStorageBuffersPerStage >= 5 && c.MaxStorageBuffersPerSet >= 5 && c.MaxPushBytes >= 112
}

func (r *Renderer) SharePRE2ResidentState(previous *Renderer) error {
	if r == nil || previous == nil || r == previous || r.closed || previous.closed || r.scene == nil || previous.scene == nil || r.scene.docID != previous.scene.docID {
		return fmt.Errorf("%w：PRE2驻留续态的Doc/renderer身份无效", ErrConflict)
	}
	if r.device == nil || r.device != previous.device || r.camera.Epoch != previous.camera.Epoch {
		return fmt.Errorf("%w：PRE2驻留续态不能跨设备代", ErrConflict)
	}
	if r.pre2Resident != nil {
		return fmt.Errorf("%w：新renderer已经拥有PRE2驻留状态", ErrConflict)
	}
	s := previous.pre2Resident
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.references <= 0 || s.doc != r.scene.docID || s.device != r.device || s.epoch != r.camera.Epoch {
		return fmt.Errorf("%w：PRE2驻留store已释放或身份不符", ErrConflict)
	}
	s.references++
	r.pre2Resident = s
	return nil
}

func (s *pre2ResidentStore) release() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.references--
	if s.references != 0 {
		return nil
	}
	s.pending = nil
	s.accepted = nil
	s.entries = nil
	s.indices = nil
	s.catalog = nil
	s.layout = nil
	if s.owner != nil {
		err := s.owner.Destroy()
		s.owner = nil
		return err
	}
	return nil
}

func (r *Renderer) preparePRE2ResidentFrame(input ModelFrameInput, f *classicFrame) error {
	frame := input.PRE2Resident
	if frame == nil {
		return nil
	}
	if !r.PRE2ResidentAvailable() {
		return fmt.Errorf("%w：PRE2驻留输入缺少实际compute设备", ErrUnsupported)
	}
	info := frame.Info()
	if info.DocID != input.DocID || info.Revision != r.scene.revision || info.TerrainOrder != r.scene.terrainBoundary.order {
		return ErrTerrainScopePending
	}
	if input.PRE2 == nil || input.PRE2Bindings == nil {
		return fmt.Errorf("%w：PRE2驻留缺少同候选投影/来源", ErrConflict)
	}
	cpu := input.PRE2.Info()
	if info.DocID != cpu.DocID || info.Revision != cpu.Revision || info.TerrainOrder != cpu.TerrainOrder || info.SimulationRevision != cpu.SimulationRevision || info.SampleSerial != cpu.SampleSerial || info.StepSerial != cpu.StepSerial || info.PosePublishSerial != cpu.PosePublishSerial || info.CameraRevision != cpu.CameraRevision {
		return fmt.Errorf("%w：PRE2驻留与投影完整stamp不同", ErrConflict)
	}
	p := &pre2ResidentPrepared{frame: frame, catalog: frame.Catalog()}
	s := r.pre2Resident
	if s != nil && s.catalog == p.catalog {
		p.entries, p.indices = s.entries, s.indices
	} else {
		p.entries = make([]pre2ResidentEntry, frame.EmitterCount())
		p.indices = make(map[uint64]int, len(p.entries))
		for i := range p.entries {
			identity, err := frame.BorrowEmitter(i)
			if err != nil {
				return err
			}
			if identity.EmitterInstanceID == 0 || identity.ModelInstanceID == 0 || identity.Generation == 0 {
				return ErrConflict
			}
			if _, ok := p.indices[identity.EmitterInstanceID]; ok {
				return fmt.Errorf("%w：PRE2驻留目录重复", ErrConflict)
			}
			asset, key, err := input.PRE2Bindings.ResolvePRE2Binding(identity.ModelInstanceID)
			if err != nil {
				return err
			}
			source := r.scene.modelSources[modelSourceID{asset, key}]
			if source == nil || source.asset.PRE2 == nil || source.asset.PRE2.Info().Key != identity.DefinitionKey {
				return fmt.Errorf("%w：PRE2驻留实际定义不符", ErrConflict)
			}
			var definition *mdx.PRE2EmitterDefinition
			for j := range source.pre2Definitions {
				if source.pre2Definitions[j].SourceOrdinal == identity.SourceOrdinal {
					definition = &source.pre2Definitions[j]
					break
				}
			}
			if definition == nil {
				return fmt.Errorf("%w：PRE2驻留发射器来源不存在", ErrConflict)
			}
			entry := pre2ResidentEntry{identity: identity, definition: *definition}
			if s != nil {
				if old, ok := s.indices[identity.EmitterInstanceID]; ok {
					if s.entries[old].identity != identity {
						return fmt.Errorf("%w：PRE2驻留实例身份复用", ErrConflict)
					}
					entry.capacity = s.entries[old].capacity
				}
			}
			p.entries[i] = entry
			p.indices[identity.EmitterInstanceID] = i
		}
	}
	p.updates = make([]mdx.PRE2ResidentUpdate, frame.UpdateCount())
	for i := range p.updates {
		update, err := frame.BorrowUpdate(i)
		if err != nil {
			return err
		}
		if _, ok := p.indices[update.EmitterInstanceID]; !ok || update.Serial == 0 {
			return fmt.Errorf("%w：PRE2驻留命令不属于冻结目录", ErrConflict)
		}
		p.updates[i] = update
	}
	f.resident = p
	return nil
}

func (r *Renderer) commitPRE2ResidentFrame(f *classicFrame) {
	p := f.resident
	if p == nil && r.pre2Resident == nil {
		return
	}
	if r.pre2Resident == nil {
		r.pre2Resident = newPRE2ResidentStore(r.scene.docID, r.device, r.camera.Epoch)
	}
	s := r.pre2Resident
	s.mu.Lock()
	defer s.mu.Unlock()
	if p == nil {
		if len(s.entries) > 0 {
			s.dirty = true
		}
		s.catalog = nil
		s.entries = nil
		s.requestedCapacity = 0
		s.indices = make(map[uint64]int)
		clear(s.pending)
		clear(s.accepted)
		return
	}
	if s.catalog != p.catalog {
		s.catalog = p.catalog
		s.entries = p.entries
		s.indices = p.indices
		s.dirty = true
		s.requestedCapacity = 0
		for _, entry := range s.entries {
			s.requestedCapacity += uint64(entry.capacity)
		}
		for id := range s.pending {
			if _, ok := s.indices[id]; !ok {
				delete(s.pending, id)
			}
		}
		for id := range s.accepted {
			if _, ok := s.indices[id]; !ok {
				delete(s.accepted, id)
			}
		}
	}
	detached := false
	for _, u := range p.updates {
		if u.Serial <= s.accepted[u.EmitterInstanceID] {
			continue
		}
		s.pending[u.EmitterInstanceID] = append(s.pending[u.EmitterInstanceID], u)
		s.accepted[u.EmitterInstanceID] = u.Serial
		i := s.indices[u.EmitterInstanceID]
		if u.Capacity > s.entries[i].capacity {
			if !detached {
				s.entries = append([]pre2ResidentEntry(nil), s.entries...)
				detached = true
			}
			s.requestedCapacity += uint64(u.Capacity - s.entries[i].capacity)
			s.entries[i].capacity = u.Capacity
			s.dirty = true
		}
	}
}

func (s *pre2ResidentStore) ensureOwner() error {
	if s.owner != nil {
		return nil
	}
	owner, err := rendering.NewSceneResourceOwner(s.device)
	if err != nil {
		return err
	}
	var pipelines [4]rendering.SceneResourceRef
	names := [4]string{"pre2_resident_migrate.comp", "pre2_resident_step.comp", "pre2_resident_summary.comp", "pre2_resident_sort.comp"}
	layouts := make([]rendering.SceneBindingLayout, 5)
	for i := range layouts {
		layouts[i] = rendering.SceneBindingLayout{Binding: uint32(i), Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageCompute}
	}
	for i, name := range names {
		code, e := shader(name)
		if e != nil {
			err = e
			break
		}
		local := [3]uint32{64, 1, 1}
		push := uint32(0)
		if i == 0 {
			push = 4
		}
		if i == 2 {
			local[0] = 1
		}
		pipelines[i], err = owner.CreateComputePipeline(rendering.SceneComputePipelineDesc{SPV: code, Bindings: layouts, PushBytes: push, LocalSize: local})
		if err != nil {
			break
		}
	}
	if err != nil {
		return errors.Join(err, owner.Destroy())
	}
	s.owner, s.pipelines = owner, pipelines
	return nil
}

func pre2PutWord(dst []byte, word int, value uint32) {
	binary.LittleEndian.PutUint32(dst[word*4:], value)
}
func pre2PutFloat(dst []byte, word int, value float32) {
	pre2PutWord(dst, word, math.Float32bits(value))
}

func (s *pre2ResidentStore) ensureLayout() (err error) {
	if s.layout != nil && !s.dirty {
		return nil
	}
	if err = s.ensureOwner(); err != nil {
		return err
	}
	layout := &pre2ResidentLayout{entries: append([]pre2ResidentEntry(nil), s.entries...), offsets: make([]uint32, len(s.entries)), indices: make(map[uint64]int, len(s.entries)), parent: s.layout}
	var slots uint64
	meta := make([]byte, max(1, len(s.entries))*pre2ResidentCatalogWords*4)
	for i, e := range s.entries {
		if slots+uint64(e.capacity) > math.MaxUint32 {
			return fmt.Errorf("%w：PRE2驻留槽数溢出", ErrUnsupported)
		}
		layout.offsets[i] = uint32(slots)
		layout.indices[e.identity.EmitterInstanceID] = i
		at := i * pre2ResidentCatalogWords
		oldIndex, oldOffset := uint32(math.MaxUint32), uint32(0)
		if old := layout.parent; old != nil {
			if j, ok := old.indices[e.identity.EmitterInstanceID]; ok && old.entries[j].identity == e.identity {
				oldIndex, oldOffset = uint32(j), old.offsets[j]
			}
		}
		for j, v := range []uint32{uint32(slots), e.capacity, oldIndex, oldOffset, e.identity.InitialSeed, e.definition.Rows, e.definition.Columns, math.Float32bits(e.definition.TailLength)} {
			pre2PutWord(meta, at+j, v)
		}
		for stage := 0; stage < 2; stage++ {
			for j, v := range e.definition.Stages[stage].Words {
				pre2PutWord(meta, at+8+stage*21+j, v)
			}
		}
		slots += uint64(e.capacity)
	}
	layout.slots = uint32(slots)
	layout.catalogBytes = uint64(len(meta))
	layout.stateBytes = uint64(max(1, len(s.entries)) * pre2ResidentStateWords * 4)
	layout.particleBytes = max(uint64(32), slots*32)
	limit := uint64(s.owner.Capabilities().MaxStorageBufferRange)
	if max(layout.catalogBytes, layout.stateBytes, layout.particleBytes) > limit {
		return fmt.Errorf("%w：PRE2驻留打包缓冲超过设备storage范围", ErrUnsupported)
	}
	var made []rendering.SceneResourceRef
	defer func() {
		if err != nil {
			for _, ref := range made {
				err = errors.Join(err, s.owner.Retire(ref, 0))
			}
		}
	}()
	create := func(bytes uint64, initial []byte) (rendering.SceneResourceRef, error) {
		desc := rendering.SceneBufferDesc{Bytes: bytes, Usage: rendering.SceneBufferStorage | rendering.SceneBufferTransferTarget | rendering.SceneBufferTransferSource}
		var ref rendering.SceneResourceRef
		var e error
		if initial != nil {
			ref, e = s.owner.CreateBufferInitialized(desc, initial)
		} else {
			ref, e = s.owner.CreateBuffer(desc)
		}
		if e == nil {
			made = append(made, ref)
		}
		return ref, e
	}
	if layout.catalog, err = create(layout.catalogBytes, meta); err != nil {
		return err
	}
	if layout.states, err = create(layout.stateBytes, make([]byte, int(layout.stateBytes))); err != nil {
		return err
	}
	if layout.particles, err = create(layout.particleBytes, nil); err != nil {
		return err
	}
	old := layout.parent
	if old == nil {
		old = layout
	}
	buffers := []rendering.SceneBufferBinding{
		{Binding: 0, Range: rendering.SceneBufferRange{Resource: layout.catalog, Bytes: layout.catalogBytes}},
		{Binding: 1, Range: rendering.SceneBufferRange{Resource: layout.states, Bytes: layout.stateBytes}},
		{Binding: 2, Range: rendering.SceneBufferRange{Resource: layout.particles, Bytes: layout.particleBytes}},
		{Binding: 3, Range: rendering.SceneBufferRange{Resource: old.states, Bytes: old.stateBytes}},
		{Binding: 4, Range: rendering.SceneBufferRange{Resource: old.particles, Bytes: old.particleBytes}},
	}
	layout.migration, err = s.owner.CreateBindings(rendering.SceneBindingsDesc{Pipeline: s.pipelines[0], Buffers: buffers})
	if err != nil {
		return err
	}
	made = append(made, layout.migration)
	s.layout = layout
	s.dirty = false
	return nil
}

// 已提交的新布局才可脱开旧布局；Retire由owner入口执行，FW仍保真实旧packet引用。
func (s *pre2ResidentStore) retireLayouts() error {
	layout := s.layout
	if layout == nil || layout.submitted == 0 {
		return nil
	}
	var err error
	if layout.migration.Valid() {
		err = errors.Join(err, s.owner.Retire(layout.migration, layout.submitted))
		layout.migration = rendering.SceneResourceRef{}
	}
	for old := layout.parent; old != nil; old = old.parent {
		for _, ref := range []rendering.SceneResourceRef{old.migration, old.catalog, old.states, old.particles} {
			if ref.Valid() {
				err = errors.Join(err, s.owner.Retire(ref, layout.submitted))
			}
		}
	}
	if err == nil {
		layout.parent = nil
	}
	return err
}

type pre2ResidentSubmission struct {
	store   *pre2ResidentStore
	layout  *pre2ResidentLayout
	through map[uint64]uint64
}

func (submission *pre2ResidentSubmission) record(serial uint64) {
	if submission == nil || serial == 0 {
		return
	}
	s := submission.store
	s.mu.Lock()
	defer s.mu.Unlock()
	for layout := submission.layout; layout != nil; layout = layout.parent {
		layout.submitted = max(layout.submitted, serial)
	}
	for id, through := range submission.through {
		pending := s.pending[id]
		n := 0
		for n < len(pending) && pending[n].Serial <= through {
			n++
		}
		if n == len(pending) {
			delete(s.pending, id)
		} else if n > 0 {
			s.pending[id] = append([]mdx.PRE2ResidentUpdate(nil), pending[n:]...)
		}
	}
}

func encodePRE2ResidentCommand(dst []byte, word int, u mdx.PRE2ResidentUpdate) {
	pre2PutWord(dst, word, uint32(u.Serial))
	pre2PutWord(dst, word+1, uint32(u.Serial>>32))
	pre2PutWord(dst, word+2, u.RuntimeFlags)
	pre2PutWord(dst, word+3, u.Capacity)
	for i, v := range u.NodeWorld {
		pre2PutFloat(dst, word+4+i, v)
	}
	for i, v := range []float32{u.Seconds, u.Speed, u.Variation, u.Latitude, u.Longitude, u.Gravity, u.Rate, u.Life, u.Width, u.Length, u.Density} {
		pre2PutFloat(dst, word+16+i, v)
	}
}

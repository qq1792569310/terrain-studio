package render

import (
	"errors"
	"fmt"
	"sync"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
)

type sceneData struct {
	docID       string
	revision    uint64
	terrain     *terrainData
	chunks      []terrainChunk
	textures    map[AssetKey]rendering.SceneResourceRef
	sampling    map[AssetKey]TextureSampling
	shade       *shadeData
	environment EnvironmentState
	models      map[AssetKey]*modelGPU
	objects     map[ObjectID]*objectGPU
	slots       map[uint32]ObjectID
	order       []ObjectID
	indices     map[ObjectID]int
}

type Renderer struct {
	device              *rendering.GPUDevice
	resources           resourceOwner
	sceneID             uint64
	camera              rendering.SceneResourceRef
	scene               *sceneData
	view                ViewState
	target              *viewGPU
	nextGeometry, token uint64
	mu                  sync.Mutex
	status              Status
	lastSubmission      uint64
	progress            map[uint64]*frameProgress
	captures            map[string]*captureEntry
	captureSeen         map[string]bool
	requestOrder        []string
	closed              bool
	pendingRetire       []rendering.SceneResourceRef
	suspended           bool
}

// New/Open/Apply/SetView/Close 只由 GPU 宿主 owner 线程调用。
func New(device *rendering.GPUDevice, sceneID uint64) (*Renderer, error) {
	if device == nil || device.LogicalDevice.Handle == nil || sceneID == 0 {
		return nil, fmt.Errorf("%w：逻辑设备未初始化、已关闭或场景代为空", ErrInvalidInput)
	}
	ready, err := presentationDeviceReady(device)
	if err != nil {
		return nil, err
	}
	owner, err := rendering.NewSceneResourceOwner(device)
	if err != nil {
		return nil, err
	}
	r := newRenderer(owner, sceneID)
	r.device = device
	r.status.PresentationPending = !ready
	// 非 mapped 上传保持同 Ref 的不同冻结包在命令时间线上的相机值，避免捕获先后互相覆写。
	r.camera, err = owner.CreateBuffer(rendering.SceneBufferDesc{Bytes: frameUniformBytes, Usage: rendering.SceneBufferUniform | rendering.SceneBufferTransferTarget, PerFlight: true})
	if err != nil {
		return nil, errors.Join(err, owner.Destroy())
	}
	return r, nil
}

func newRenderer(owner resourceOwner, sceneID uint64) *Renderer {
	return &Renderer{resources: owner, sceneID: sceneID, status: Status{Scene: sceneID}, progress: make(map[uint64]*frameProgress), captures: make(map[string]*captureEntry), captureSeen: make(map[string]bool)}
}

func (r *Renderer) ownerReady() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	if r.status.LastError != nil && r.status.LastError.RecoverRequired {
		return fmt.Errorf("渲染器需要冷恢复：%s", r.status.LastError.Message)
	}
	return nil
}

func (r *Renderer) setError(stage string, id FrameIdentity, serial uint64, err error, recover bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status.LastError = &FrameError{Stage: stage, Identity: id, Submission: serial, Message: err.Error(), RecoverRequired: recover}
}

func validateView(v ViewState) error {
	if v.Revision == 0 || v.Width == 0 || v.Height == 0 {
		return fmt.Errorf("%w：视角版本或尺寸", ErrInvalidInput)
	}
	for _, m := range [][16]float32{v.View, v.Projection} {
		for _, n := range m {
			if !finite(n) {
				return fmt.Errorf("%w：视角矩阵", ErrInvalidInput)
			}
		}
	}
	for _, n := range v.Clear {
		if !finite(n) || n < 0 || n > 1 {
			return fmt.Errorf("%w：清屏颜色", ErrInvalidInput)
		}
	}
	for _, n := range multiply(v.Projection, v.View) {
		if !finite(n) {
			return fmt.Errorf("%w：视投影乘积越界", ErrInvalidInput)
		}
	}
	return nil
}

func (r *Renderer) SetView(v ViewState) error {
	if err := r.ownerReady(); err != nil {
		return err
	}
	if err := validateView(v); err != nil {
		return err
	}
	if r.view.Revision > v.Revision || r.view.Revision == v.Revision && r.view != v {
		return fmt.Errorf("%w：相机版本必须单调", ErrConflict)
	}
	if r.view == v {
		return nil
	}
	if r.target == nil || v.Width != r.view.Width || v.Height != r.view.Height || v.Clear != r.view.Clear {
		epoch := uint64(1)
		if r.target != nil {
			epoch = r.target.epoch + 1
		}
		next, err := r.buildView(v, epoch)
		if err != nil {
			r.setError("apply", FrameIdentity{Scene: r.sceneID}, 0, err, false)
			return err
		}
		old := r.target
		r.target = next
		if old != nil {
			r.pendingRetire = append(r.pendingRetire, old.refs...)
		}
	}
	r.view = v
	r.mu.Lock()
	r.status.View = v
	r.expireCapturesLocked()
	r.mu.Unlock()
	return nil
}

func (r *Renderer) Open(input InitialScene) (err error) {
	if err = r.ownerReady(); err != nil {
		return err
	}
	if r.scene != nil {
		return fmt.Errorf("%w：Open只允许一次", ErrConflict)
	}
	if r.target == nil || input.DocID == "" || input.Revision == 0 {
		return fmt.Errorf("%w：请先设置视角并提供文档身份", ErrInvalidInput)
	}
	if err = validateGroundProfile(input.GroundProfile); err != nil {
		return err
	}
	environment, e := ownEnvironment(input.Environment)
	if e != nil {
		return e
	}
	s := &sceneData{docID: input.DocID, revision: input.Revision, environment: environment, sampling: make(map[AssetKey]TextureSampling), textures: make(map[AssetKey]rendering.SceneResourceRef), models: make(map[AssetKey]*modelGPU), objects: make(map[ObjectID]*objectGPU), slots: make(map[uint32]ObjectID), indices: make(map[ObjectID]int)}
	var refs []rendering.SceneResourceRef
	defer func() {
		if err != nil {
			err = errors.Join(err, r.retire(refs))
			r.setError("apply", FrameIdentity{DocID: input.DocID, Scene: r.sceneID, Revision: input.Revision}, 0, err, false)
		}
	}()
	for _, t := range input.Textures {
		if t.Key == (AssetKey{}) {
			return fmt.Errorf("%w：纹理内容身份为空", ErrInvalidInput)
		}
		if _, ok := s.textures[t.Key]; ok {
			return fmt.Errorf("%w：重复纹理身份", ErrInvalidInput)
		}
		opts, e := textureSampler(t)
		if e != nil {
			return e
		}
		ref, e := r.resources.CreateTexture(fmt.Sprintf("v3/texture/%x", t.Key), t.Levels, opts)
		if e != nil {
			return e
		}
		s.textures[t.Key] = ref
		s.sampling[t.Key] = t.Sampling
		refs = append(refs, ref)
	}
	s.terrain, err = newTerrain(input.Terrain, input.Ground, s.textures)
	if err != nil {
		return err
	}
	s.terrain.profile = input.GroundProfile
	for _, g := range input.Ground {
		if s.sampling[g.Texture] != SamplingNativeGroundSingleLevel {
			return fmt.Errorf("%w：地表纹理未显式采用原级单层合同", ErrInvalidInput)
		}
	}
	s.shade, err = newShade(s.terrain, input.Shade)
	if err != nil {
		return err
	}
	if err = r.registerShade(s, &refs); err != nil {
		return err
	}
	s.chunks = make([]terrainChunk, s.terrain.columns*s.terrain.rows)
	for i := range s.chunks {
		s.chunks[i] = s.terrain.buildChunk(i, nil)
		if err = r.registerChunk(i, &s.chunks[i], &refs, s.shade.source.ShadowEnabled); err != nil {
			return err
		}
	}
	unsupported := append([]UnsupportedFeature(nil), input.Unsupported...)
	for _, m := range input.Models {
		if _, ok := s.models[m.Key]; ok {
			return fmt.Errorf("%w：重复模型身份", ErrInvalidInput)
		}
		b, e := validateModel(m, s.textures)
		if e != nil {
			return e
		}
		ref, e := r.resources.CreateGeometry(fmt.Sprintf("v3/model/%x", m.Key), m.Vertices, m.Indices)
		if e != nil {
			return e
		}
		refs = append(refs, ref)
		s.models[m.Key] = &modelGPU{geometry: ref, parts: append([]ModelPart(nil), m.Parts...), box: b}
		unsupported = append(unsupported, m.Unsupported...)
	}
	for _, o := range input.Objects {
		if _, ok := s.slots[o.ID.Slot]; ok {
			return fmt.Errorf("%w：初始对象slot重复", ErrInvalidInput)
		}
		v, e := validateObject(o, s.models)
		if e != nil {
			return e
		}
		s.objects[o.ID] = v
		v.shade = s.shade.objectRGB(s.terrain, o)
		s.slots[o.ID.Slot] = o.ID
		s.indices[o.ID] = len(s.order)
		s.order = append(s.order, o.ID)
	}
	r.scene = s
	r.mu.Lock()
	r.status.DocID = s.docID
	r.status.AppliedRevision = s.revision
	r.status.EnvironmentRevision = s.environment.Revision
	r.status.Unsupported = unsupported
	r.status.LastError = nil
	r.status.Stats = ResourceStats{TerrainChunks: uint64(len(s.chunks)), Objects: uint64(len(s.objects)), ModelAssets: uint64(len(s.models)), TextureAssets: uint64(len(s.textures)), GeometryCreated: uint64(len(refs) - len(s.textures))}
	r.mu.Unlock()
	return nil
}

func (r *Renderer) Apply(delta ChangeSet) (err error) {
	if err = r.ownerReady(); err != nil {
		return err
	}
	s := r.scene
	if s == nil {
		return ErrNotOpen
	}
	id := FrameIdentity{DocID: s.docID, Scene: r.sceneID, Revision: delta.Revision}
	defer func() {
		if err != nil {
			r.setError("apply", id, 0, err, false)
		}
	}()
	if delta.DocID != s.docID || delta.BaseRevision != s.revision || delta.Revision != delta.BaseRevision+1 || delta.Revision == 0 {
		return ErrConflict
	}
	if err = s.terrain.validateDirty(delta.Dirty); err != nil {
		return err
	}
	patch, dirty, err := s.terrain.planHeight(delta.Terrain)
	if err != nil {
		return err
	}
	objects, err := planObjects(delta, s.objects, s.slots, s.models)
	if err != nil {
		return err
	}
	chunks := make([]terrainChunk, len(dirty))
	var refs []rendering.SceneResourceRef
	for i, index := range dirty {
		chunks[i] = s.terrain.buildChunk(index, patch)
		if err = r.registerChunk(index, &chunks[i], &refs, s.shade.source.ShadowEnabled); err != nil {
			return errors.Join(err, r.retire(refs))
		}
	}
	// 以上均为私有候选；从此处起只做不失败的CPU目录发布。
	var old []rendering.SceneResourceRef
	for i, index := range dirty {
		for _, g := range s.chunks[index].groups {
			old = append(old, g.geometry)
		}
		if s.chunks[index].shadeGeometry != (rendering.SceneResourceRef{}) {
			old = append(old, s.chunks[index].shadeGeometry)
		}
		s.chunks[index] = chunks[i]
	}
	for index, p := range patch {
		s.terrain.source.Points[index] = p
	}
	// 先删后加允许同slot换generation，且不会误删新对象的slot映射。
	for id, v := range objects {
		if v != nil {
			continue
		}
		i := s.indices[id]
		last := s.order[len(s.order)-1]
		s.order[i] = last
		s.indices[last] = i
		s.order = s.order[:len(s.order)-1]
		delete(s.indices, id)
		delete(s.objects, id)
		delete(s.slots, id.Slot)
	}
	for id, v := range objects {
		if v == nil {
			continue
		}
		if _, ok := s.objects[id]; !ok {
			s.indices[id] = len(s.order)
			s.order = append(s.order, id)
		}
		s.objects[id] = v
		v.shade = s.shade.objectRGB(s.terrain, v.object)
		s.slots[id.Slot] = id
	}
	s.revision = delta.Revision
	r.mu.Lock()
	r.status.AppliedRevision = s.revision
	r.status.LastError = nil
	r.status.Stats.Objects = uint64(len(s.objects))
	r.status.Stats.GeometryCreated += uint64(len(refs))
	r.status.Stats.GeometryRetired += uint64(len(old))
	r.status.Stats.ChangedChunks = uint64(len(dirty))
	r.expireCapturesLocked()
	r.mu.Unlock()
	// 退休清理在下次捕获前监督，避免已发布后把清理故障伪装成可回滚的Apply失败。
	r.pendingRetire = append(r.pendingRetire, old...)
	return nil
}

// 最小化不产生冻结包；旧完成回调不可在恢复后重新发布为当前画面。
// 已提交GPU工作和lease仍交FW自然完成，清除的是本renderer的呈现票据目录。
func (r *Renderer) SetSuspended(value bool) error {
	if err := r.ownerReady(); err != nil {
		return err
	}
	if r.suspended == value {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.suspended = value
	r.status.Suspended = value
	r.status.PresentationPending = false
	r.status.LastPresented = nil
	for token := range r.progress {
		r.failFrameLocked(token, "suspended", 0, fmt.Errorf("视口暂停，原冻结帧不再作为恢复后的呈现证据"), false)
	}
	for _, c := range r.captures {
		if c.result.State == CapturePending {
			c.result.State = CaptureFailed
			c.result.Error = &FrameError{Stage: "suspended", Message: "视口暂停，截图未完成"}
		}
	}
	r.status.LastError = nil
	return nil
}

func numericPresentationFormat(format gpu_types.Format) bool {
	return format == gpu_types.FormatR8g8b8a8Unorm || format == gpu_types.FormatB8g8r8a8Unorm
}

// 原颜色是gamma编码的数值；UNORM→UNORM blit只作格式通道转换，不额外sRGB编码。
// Surface的SRGB_NONLINEAR标签本身不等于image是sRGB格式，不能单凭该标签拒绝。
// 逻辑设备存在即可登记资源；交换链重建期间不冻结帧，也不伪造占位packet。
// 宿主在正drawable的owner帧中重建真实交换链后，才验证新图像的数值格式。
func presentationDeviceReady(device *rendering.GPUDevice) (bool, error) {
	if device == nil {
		// 仅newRenderer的CPU假资源入口；公开New始终要求真实逻辑设备。
		return true, nil
	}
	if device.LogicalDevice.Handle == nil {
		return false, fmt.Errorf("%w：逻辑设备未初始化或已关闭", ErrInvalidInput)
	}
	swapChain := &device.LogicalDevice.SwapChain
	if !swapChain.IsValid() || len(swapChain.Images) == 0 {
		return false, nil
	}
	for _, image := range swapChain.Images {
		if !numericPresentationFormat(image.Format) {
			return false, fmt.Errorf("%w：原数值显示要求UNORM交换链，实际image格式%d", ErrUnsupported, image.Format)
		}
	}
	return true, nil
}

func (r *Renderer) setPresentationPending(value bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if value && !r.status.PresentationPending {
		r.status.LastPresented = nil
		// 只撤销旧呈现资格；FW仍拥有已提交GPU工作和lease的完成/退休责任。
		// 未绑定token的新截图继续等待，不把旧frame回调重标为恢复后的新revision。
		previousError := r.status.LastError
		for token := range r.progress {
			r.failFrameLocked(token, "presentation", 0, fmt.Errorf("交换链或drawable暂未就绪，原冻结帧不再作为恢复后的呈现证据"), false)
		}
		// 暂待本身不是渲染失败，也不可清除已经收到的真实设备/录制错误。
		r.status.LastError = previousError
	}
	r.status.PresentationPending = value
}

func (r *Renderer) Status() Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.status
	if s.LastPresented != nil {
		v := *s.LastPresented
		s.LastPresented = &v
	}
	if s.LastError != nil {
		v := *s.LastError
		s.LastError = &v
	}
	s.Unsupported = append([]UnsupportedFeature(nil), s.Unsupported...)
	return s
}

func (r *Renderer) Close() error {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil
	}
	r.closed = true
	r.status.Closed = true
	r.status.PresentationPending = false
	for _, c := range r.captures {
		if c.result.State == CapturePending {
			c.result.State = CaptureFailed
			c.result.Error = &FrameError{Stage: "closed", Message: ErrClosed.Error()}
		}
	}
	// 关闭后迟到的GPU回调只由FW归还资源，不再发布新的成功或覆盖关闭截图失败。
	clear(r.progress)
	r.mu.Unlock()
	if r.device != nil {
		r.device.WaitForSceneTeardown()
	}
	err := r.resources.Destroy()
	r.scene = nil
	r.target = nil
	return err
}

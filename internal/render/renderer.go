package render

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type sceneData struct {
	docID                                    string
	revision                                 uint64
	terrain                                  *terrainData
	chunks                                   []terrainChunk
	textures                                 map[AssetKey]rendering.SceneResourceRef
	sourceTextures                           map[AssetKey]TextureAsset
	sampling                                 map[AssetKey]TextureSampling
	shade                                    *shadeData
	water                                    *waterData
	waterResources                           *TerrainWaterBinding
	weather                                  weatherCatalog
	cliffs                                   *cliffData
	blight                                   *blightData
	environment                              EnvironmentState
	dncBindings                              [2]DNCBinding
	models                                   map[AssetKey]*modelGPU
	modelSources                             map[modelSourceID]*modelSourceGPU
	modelTokens                              modelTokens
	modelCatalog                             AssetKey
	derived                                  map[derivedModelKey]*objectGPU
	objects                                  map[ObjectID]*objectGPU
	slots                                    map[uint32]ObjectID
	order                                    []ObjectID
	indices                                  map[ObjectID]int
	modelWorkset                             *modelSceneWorkset
	shadowRestoreRevision, shadowReplayCount uint64
	terrainBoundary                          terrainBoundary
	terrainMaterials                         *terrainMaterialData
	groundImages                             *groundImageData
	sky                                      *skyData
}

type Renderer struct {
	device              *rendering.GPUDevice
	resources           resourceOwner
	packer              *geometryPacker
	sceneID             uint64
	camera              rendering.SceneResourceRef
	localLights         rendering.SceneResourceRef
	scene               *sceneData
	view                ViewState
	doodadView          mdx.DoodadCullView
	target              *viewGPU
	nextGeometry, token uint64
	mu                  sync.Mutex
	status              Status
	// 单调时钟与固定累计基数只在mu内更新，查询不推进采样。
	presentSampleAt   time.Time
	presentSampleBase uint64
	lastPresentAt     time.Time
	lastSubmission    uint64
	progress          map[uint64]*frameProgress
	captures          map[string]*captureEntry
	captureSeen       map[string]bool
	requestOrder      []string
	closed            bool
	pendingRetire     []rendering.SceneResourceRef
	suspended         bool
	modelState        ModelState
	modelFrame        *classicFrame
	modelSnapshots    *modelSnapshotCache
	lastSampleSerial  uint64
	// mu保护请求接受边界；正在进行的Sample不能在接受请求后冒作新Sample。
	sampleBoundary uint64
	modelPages     []*modelPacketPage
	modelLeases    map[uint64]*modelPageLease
	// 仅owner同步Capture使用的CPU工作区，不挂到page、draw或旧packet。
	nativeExecutionScratch []modelExecutable
	pre2Spare              *pre2GeometryStorage
	pre2Resident           *pre2ResidentStore
	pre2ResidentQuad       rendering.SceneResourceRef
	terrainDesired         cliff.Key
	terrainCamera          cliff.ScheduleCamera
	terrainCycle           uint64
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
	// R86：地表族小网格经共享页登记，避免逐网格vkAllocateMemory按64KiB取整耗尽heap。
	packer := newGeometryPacker(owner)
	r := newRenderer(packer, sceneID)
	r.packer = packer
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
	return &Renderer{resources: owner, sceneID: sceneID, status: Status{Scene: sceneID}, progress: make(map[uint64]*frameProgress), captures: make(map[string]*captureEntry), captureSeen: make(map[string]bool), modelLeases: make(map[uint64]*modelPageLease), modelSnapshots: newModelSnapshotCache()}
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
	// 完成回调可晚于owner入口检查；首个冷恢复原因须保留到旧renderer关闭。
	if r.status.LastError == nil || !r.status.LastError.RecoverRequired {
		r.status.LastError = &FrameError{Stage: stage, Identity: id, Submission: serial, Message: err.Error(), RecoverRequired: recover}
	}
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
	if v.NativeCamera.Present {
		for _, vector := range [][3]float32{v.NativeCamera.Eye, v.NativeCamera.Target, v.NativeCamera.Direction} {
			for _, n := range vector {
				if !finite(n) {
					return fmt.Errorf("%w：原相机输入非有限", ErrInvalidInput)
				}
			}
		}
		// 单组world域inverse-transpose与camera域等价只限正交View；反射基仍可正交。
		for a := 0; a < 3; a++ {
			for b := 0; b < 3; b++ {
				dot := float64(0)
				for row := 0; row < 3; row++ {
					dot += float64(v.View[a*4+row]) * float64(v.View[b*4+row])
				}
				want := float64(0)
				if a == b {
					want = 1
				}
				if math.Abs(dot-want) > 1e-4 {
					return fmt.Errorf("%w：经典normal映射要求正交View", ErrUnsupported)
				}
			}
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
	doodadView, err := freezeDoodadCullView(v)
	if err != nil {
		return err
	}
	nextEpoch := uint64(1)
	if r.target != nil {
		nextEpoch = r.target.epoch
		if v.Width != r.view.Width || v.Height != r.view.Height || v.Clear != r.view.Clear {
			nextEpoch++
		}
	}
	desiredCamera, desired, scopeErr := r.desiredTerrainScope(v, nextEpoch)
	if scopeErr != nil {
		return scopeErr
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
			r.pendingRetire = append(r.pendingRetire, old.allRefs()...)
		}
	}
	r.view = v
	r.doodadView = doodadView
	if r.scene != nil {
		r.scene.modelWorkset = nil
	}
	r.terrainDesired = desired
	r.terrainCamera = desiredCamera
	r.mu.Lock()
	r.status.View = v
	r.status.TerrainScope = r.terrainScopeStatus()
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
	if err = validateModelSamplers(input.Models, input.Textures); err != nil {
		return err
	}
	environment, e := ownEnvironment(input.Environment)
	if e != nil {
		return e
	}
	if input.DNCBindings != ([2]DNCBinding{}) {
		for _, binding := range input.DNCBindings {
			if binding.DefinitionKey == (mdx.ClassicDefinitionKey{}) || binding.SourceSHA == (mdx.ClassicDefinitionKey{}) {
				return fmt.Errorf("%w：DNC双槽来源不完整", ErrInvalidInput)
			}
		}
	}
	derived, ground, catalog, e := prepareTerrainState(input)
	if e != nil {
		return e
	}
	preparedBlight, e := prepareBlightState(input, derived, ground)
	if e != nil {
		return e
	}
	boundary, e := terrainRecoveryFinal(input)
	if e != nil {
		return e
	}
	materials, e := prepareTerrainMaterials(input, derived)
	if e != nil {
		return e
	}
	var desired cliff.Key
	var desiredCamera cliff.ScheduleCamera
	if materials != nil {
		desiredCamera, e = scheduleCamera(r.view, r.target.epoch)
		if e != nil {
			return e
		}
		desired, e = cliff.ScheduleScopeKey(desiredCamera, schedulePolicy(materials.summary.BootstrapKey))
		if e != nil {
			return e
		}
	}
	s := &sceneData{docID: input.DocID, revision: input.Revision, environment: environment, dncBindings: input.DNCBindings, sampling: make(map[AssetKey]TextureSampling), textures: make(map[AssetKey]rendering.SceneResourceRef), sourceTextures: make(map[AssetKey]TextureAsset), models: make(map[AssetKey]*modelGPU), objects: make(map[ObjectID]*objectGPU), slots: make(map[uint32]ObjectID), indices: make(map[ObjectID]int)}
	s.terrainBoundary = boundary
	s.terrainMaterials = materials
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
		levels := t.Levels
		opts, e := textureSampler(t)
		if t.ModelSampler {
			levels, opts, e = modelTextureOptions(t)
		}
		if t.Sampling == SamplingNativeCliff && e == nil && (t.NativeSamplerFlags&3 <= 1 || t.NativeSamplerFlags&16 != 0) {
			levels = levels[:1]
		}
		if e != nil {
			return e
		}
		groundJPEG := t.Sampling == SamplingNativeGroundSingleLevel && !t.ModelSampler && t.modelBLP1 != nil && t.modelBLP1.ground
		if input.modelTexturesTaken && groundJPEG && (len(levels) != 1 || len(levels[0].Pixels) != 0 || levels[0].Width != t.modelBLP1.groundWidth || levels[0].Height != t.modelBLP1.groundHeight) {
			return fmt.Errorf("%w：地表JPEG冻结描述符不符", ErrInvalidInput)
		}
		if input.modelTexturesTaken && (t.Sampling == SamplingExistingModel && t.ModelSampler || t.Sampling == SamplingNativeWater && !t.ModelSampler || groundJPEG) {
			if e = validateModelTextureLevels(levels, opts, t.modelBLP1 != nil); e != nil {
				return e
			}
			s.textures[t.Key] = rendering.SceneResourceRef{}
			s.sourceTextures[t.Key] = t
			s.sampling[t.Key] = t.Sampling
			continue
		}
		levels, e = decodeModelBLP1Levels(t, levels)
		if e != nil {
			return e
		}
		ref, e := r.resources.CreateTexture(fmt.Sprintf("v3/texture/%x", t.Key), levels, opts)
		if e != nil {
			return e
		}
		s.textures[t.Key] = ref
		s.sourceTextures[t.Key] = TextureAsset{}
		s.sampling[t.Key] = t.Sampling
		refs = append(refs, ref)
	}
	s.waterResources, err = terrainWaterResources(input)
	if err != nil {
		return err
	}
	if err = s.waterResources.validateAssets(input.Textures); err != nil {
		return err
	}
	s.terrain, err = newTerrainWithNative(input.Terrain, input.Ground, s.textures, input.NativePoints, derived)
	if err != nil {
		return err
	}
	s.terrain.profile = input.GroundProfile
	s.terrain.groundDefinition = ground
	s.terrain.catalog = catalog
	s.terrain.sampling = s.sampling
	s.terrain.cliffPreview = input.Cliffs != nil
	s.terrain.waterPreview = input.Water != nil
	if err = s.terrain.configureCliffGround(input.Cliffs); err != nil {
		return err
	}
	if materials != nil {
		materials.installPalette(s.terrain)
		if err = materials.bindTerrain(s.terrain); err != nil {
			return err
		}
	}
	for _, g := range input.Ground {
		if s.sampling[g.Texture] != SamplingNativeGroundSingleLevel {
			return fmt.Errorf("%w：地表纹理未显式采用原级单层合同", ErrInvalidInput)
		}
	}
	s.shade, err = newShade(s.terrain, input.Shade)
	if err != nil {
		return err
	}
	s.shade.masks, err = ownShadowMasks(input.ShadowMasks)
	if err != nil {
		return err
	}
	s.shade.definitionHash = shadowDefinitionHash(s.shade.masks)
	s.chunks = make([]terrainChunk, s.terrain.columns*s.terrain.rows)
	for i := range s.chunks {
		if materials != nil && !materials.cache[i] {
			continue
		}
		s.chunks[i] = s.terrain.buildChunk(i, nil)
		if err = r.registerChunk(i, &s.chunks[i], &refs, s.shade.source.ShadowEnabled); err != nil {
			return err
		}
	}
	s.cliffs, err = newCliffs(input.Cliffs, s, input.Textures)
	if err != nil {
		return err
	}
	var initialCache []cliff.ChunkID
	if materials != nil {
		initialCache = make([]cliff.ChunkID, 0)
		for i, present := range materials.cache {
			if present {
				initialCache = append(initialCache, cliff.ChunkID(i))
			}
		}
	}
	cliffCandidate, e := r.prepareCliffChunks(s.cliffs, derived, initialCache, derived.Cost(), &refs, s.shade.source.ShadowEnabled)
	if e != nil {
		return e
	}
	cliffCandidate.commit(s.cliffs)
	s.blight = newBlights(input.Blight, preparedBlight, len(s.chunks))
	if s.blight != nil {
		candidate, e := r.prepareBlightChunks(s.blight, preparedBlight, initialCache, derived.Cost(), preparedBlight.Cost(), &refs)
		if e != nil {
			return e
		}
		candidate.commit(s.blight)
	}
	if input.CliffRecovery != nil {
		s.cliffs.lastUpdate.RestoreRevision = input.CliffRecovery.Info().Revision
		s.cliffs.lastUpdate.ReplayCount = uint64(len(input.PendingCliffChanges))
	}
	unsupported := append([]UnsupportedFeature(nil), input.Unsupported...)
	if err = r.registerClassicModels(s, input.Models, &refs); err != nil {
		return err
	}
	if err = r.openSky(s, input.Sky, &refs); err != nil {
		return err
	}
	for _, m := range input.Models {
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
		v.shade, err = s.shade.objectRGBChecked(s.terrain, o)
		if err != nil {
			return err
		}
		s.slots[o.ID.Slot] = o.ID
		s.indices[o.ID] = len(s.order)
		s.order = append(s.order, o.ID)
	}
	if err = s.restoreFixedShadow(input); err != nil {
		return err
	}
	lastSample, e := s.restoreModels(input)
	if e != nil {
		return e
	}
	if err = r.registerShade(s, &refs); err != nil {
		return err
	}
	s.water, err = newWater(input.Water, s, input.Textures, input)
	if err != nil {
		return err
	}
	// R89：贴地图在水系统之后建，水面第二张影子取水皮与水面alpha。
	if err = r.openGroundImages(s, input.GroundImages, &refs); err != nil {
		return err
	}
	if s.water != nil {
		s.terrain.waterPreview = true
		var stats WaterFrameStats
		for _, chunk := range s.water.chunks {
			if materials != nil && !materials.cache[chunk.index] {
				continue
			}
			if err = r.registerWaterChunk(chunk, nil, &refs, &stats, materials != nil); err != nil {
				return err
			}
		}
		s.water.lastUpdate = stats
	}
	r.scene = s
	r.terrainDesired = desired
	r.terrainCamera = desiredCamera
	r.modelSnapshots = newModelSnapshotCache()
	r.modelState = input.ModelState
	r.lastSampleSerial = lastSample
	r.sampleBoundary = lastSample
	r.mu.Lock()
	r.status.DocID = s.docID
	r.status.AppliedRevision = s.revision
	r.status.EnvironmentRevision = s.environment.Revision
	r.status.DesiredSimulationRevision = input.ModelState.SimulationRevision
	r.status.ShadowRestoreRevision, r.status.ShadowReplayCount = s.shadowRestoreRevision, s.shadowReplayCount
	r.status.Unsupported = unsupported
	r.status.LastError = nil
	geometryCount := uint64(0)
	for _, chunk := range s.chunks {
		geometryCount += uint64(len(chunk.groups))
		if chunk.shadeGeometry.Valid() {
			geometryCount++
		}
	}
	for _, model := range s.models {
		geometryCount += uint64(len(model.geosets))
	}
	if s.water != nil {
		geometryCount += s.water.lastUpdate.GeometryCreated
	}
	geometryCount += s.cliffs.geometryCount()
	if s.blight != nil {
		geometryCount += s.blight.lastUpdate.GeometryCreated
		r.status.BlightUpdate = s.blight.lastUpdate
	}
	geometryCount += s.groundImages.statistics().Meshes
	r.status.GroundImages = s.groundImages.statistics()
	r.status.CliffUpdate = s.cliffs.lastUpdate
	r.status.TerrainScope = r.terrainScopeStatus()
	r.status.Stats = ResourceStats{TerrainChunks: uint64(len(s.chunks)), Objects: uint64(len(s.objects)), ModelAssets: uint64(len(s.models)), TextureAssets: uint64(len(s.textures)), GeometryCreated: geometryCount}
	r.mu.Unlock()
	return nil
}

// 材质publication也会列入ChangedSurfaceCells；receiver只消费同一A三角的实际几何。
func groundReceiverGeometryChanged(before, next *cliff.State, cell cliff.CellID) (bool, error) {
	changed := false
	for tri := uint8(0); tri < 2; tri++ {
		old, oldErr := before.SurfaceTriangle(cell, tri)
		after, nextErr := next.SurfaceTriangle(cell, tri)
		var oldFault, nextFault *cliff.Error
		oldAbsent := errors.As(oldErr, &oldFault) && oldFault.Code == cliff.NoSurface
		nextAbsent := errors.As(nextErr, &nextFault) && nextFault.Code == cliff.NoSurface
		if oldErr != nil && !oldAbsent {
			return false, fmt.Errorf("旧receiver三角读取失败：%w", oldErr)
		}
		if nextErr != nil && !nextAbsent {
			return false, fmt.Errorf("候选receiver三角读取失败：%w", nextErr)
		}
		if oldAbsent || nextAbsent {
			changed = changed || oldAbsent != nextAbsent
			continue
		}
		changed = changed || old.Points != after.Points
		for vertex := range old.Position {
			for axis := range old.Position[vertex] {
				if math.Float32bits(old.Position[vertex][axis]) != math.Float32bits(after.Position[vertex][axis]) || math.Float32bits(old.Normal[vertex][axis]) != math.Float32bits(after.Normal[vertex][axis]) {
					changed = true
				}
			}
		}
	}
	return changed, nil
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
	if s.terrainMaterials != nil {
		return r.applyScheduledTerrain(delta)
	}
	nextBoundary, eventErr := validateTerrainEvent(delta, s.docID, s.revision, s.terrainBoundary)
	if eventErr != nil {
		return eventErr
	}
	if err = s.terrain.validateDirty(delta.Dirty); err != nil {
		return err
	}
	afterNative, err := nativeAfterChange(delta, s.terrain.native)
	if err != nil {
		return err
	}
	if err = validateNativeNet(delta.Terrain, s.terrain.native, afterNative); err != nil {
		return err
	}
	if err = validateCliffPrefixPlan(delta.TerrainPlan, s.terrain.state, s.terrain.cliffResources); err != nil {
		return err
	}
	specialProof, err := validateSpecialTerrainPlan(delta.TerrainPlan, s.terrain.state, s.terrain.cliffResources)
	if err != nil {
		return err
	}
	ramp := delta.TerrainPlan != nil && delta.TerrainPlan.Info().Ramp
	terrain, err := s.terrain.planPatchWithSpecial(delta.Terrain, specialProof, delta.TerrainPlan != nil, ramp, waterPlanAllowsWrite(delta.TerrainPlan))
	if err != nil {
		return err
	}
	derived, cost, err := s.terrain.planDerived(delta, terrain.points)
	if err != nil {
		return err
	}
	blightMath, err := planBlightUpdate(s, delta, terrain.points, derived, cost, afterNative)
	if err != nil {
		return err
	}
	groundChunks := make(map[int]bool, len(terrain.chunks))
	for _, i := range terrain.chunks {
		groundChunks[i] = true
	}
	for _, cell := range derived.ChangedSurfaceCells {
		x, y := int(cell)%int(s.terrain.source.Width-1), int(cell)/int(s.terrain.source.Width-1)
		i := (y/chunkTiles)*s.terrain.columns + x/chunkTiles
		groundChunks[i] = true
		geometryChanged, e := groundReceiverGeometryChanged(s.terrain.state, derived.Next, cell)
		if e != nil {
			return e
		}
		if geometryChanged {
			terrain.receiver[i] = true
		}
	}
	terrain.chunks = terrain.chunks[:0]
	for i := range groundChunks {
		terrain.chunks = append(terrain.chunks, i)
	}
	sort.Ints(terrain.chunks)
	objects, err := planObjects(delta, s.objects, s.slots, s.models)
	if err != nil {
		return err
	}
	events, err := planObjectEvents(delta, s.objects, objects)
	if err != nil {
		return err
	}
	tokens, err := s.stageModelInstances(events)
	if err != nil {
		return err
	}
	shadow, err := s.shade.planFixed(s.terrain, events)
	if err != nil {
		return err
	}
	if err = shadow.planSaved(s.shade, delta.SavedShadow, s.terrain.columns); err != nil {
		return err
	}
	chunks := make([]terrainChunk, len(terrain.chunks))
	nextTerrain := *s.terrain
	nextTerrain.state, nextTerrain.native = derived.Next, afterNative
	nextTerrain.catalog = s.terrain.afterCliffCatalog(delta.TerrainPlan)
	if err = prepareObjectShades(events, &nextTerrain, s.shade); err != nil {
		return err
	}
	var refs []rendering.SceneResourceRef
	for i, index := range terrain.chunks {
		chunks[i] = nextTerrain.buildDerivedChunk(index, derived.Next)
		receiver := s.shade.source.ShadowEnabled && terrain.receiver[index]
		if !receiver {
			chunks[i].shadeGeometry, chunks[i].shadeCount = s.chunks[index].shadeGeometry, s.chunks[index].shadeCount
		}
		if err = r.registerChunk(index, &chunks[i], &refs, receiver); err != nil {
			return errors.Join(err, r.retire(refs))
		}
	}
	ids := make([]cliff.ChunkID, len(derived.Touched))
	copy(ids, derived.Touched)
	cliffCandidate, err := r.prepareCliffChunks(s.cliffs, derived.Next, ids, cost, &refs, s.shade.source.ShadowEnabled)
	if err != nil {
		return errors.Join(err, r.retire(refs))
	}
	cliffCandidate.stats.NativeVisits = uint64(len(derived.NativeVisits))
	cliffCandidate.stats.ReverseVisits = uint64(len(derived.ReverseVisits))
	cliffCandidate.stats.CopiedBytes = derived.CopiedBytes
	var blightCandidate *blightPatch
	if s.blight != nil {
		blightCandidate, err = r.prepareBlightChunks(s.blight, blightMath.Next, blightChangedIDs(blightMath), cost, blightMath.Cost, &refs)
		if err != nil {
			return errors.Join(err, r.retire(refs))
		}
		blightCandidate.stats.CopiedBytes = blightMath.CopiedBytes
	}
	groundImages, err := r.planGroundImages(s, derived.Next, groundImageDirty(s.terrain, derived, delta.Terrain), &refs, newGroundWater(s.water, &nextTerrain, terrain.points), delta)
	if err != nil {
		return errors.Join(err, r.retire(refs))
	}
	createdGeometry := len(refs)
	if err = shadow.stageTextures(r, &refs); err != nil {
		return errors.Join(err, r.retire(refs))
	}
	var waterCandidate *waterPatch
	if s.water != nil {
		candidateScene := *s
		candidateScene.terrain = &nextTerrain
		waterCandidate, err = s.water.planPatch(r, &candidateScene, terrain.points, &refs)
		if err != nil {
			return errors.Join(err, r.retire(refs))
		}
	}
	for _, chunk := range chunks {
		for _, g := range chunk.groups {
			key := g.texture
			if err = shadow.stageBinding(r, [4]AssetKey{key, key, key, key}, r.target.pipelines[pipelineKey{terrain: true, blend: g.blend}], &refs); err != nil {
				return errors.Join(err, r.retire(refs))
			}
		}
	}
	if blightCandidate != nil && blightMath.Next.Cost().QuadCount > 0 {
		key := s.blight.source.Texture.Texture
		if err = shadow.stageBinding(r, [4]AssetKey{key, key, key, key}, r.target.blightPipeline, &refs); err != nil {
			return errors.Join(err, r.retire(refs))
		}
	}
	// 以上均为私有候选；从此处起只做不失败的CPU目录发布。
	var old []rendering.SceneResourceRef
	for i, index := range terrain.chunks {
		for _, g := range s.chunks[index].groups {
			old = append(old, g.geometry)
		}
		if s.chunks[index].shadeGeometry != (rendering.SceneResourceRef{}) && s.chunks[index].shadeGeometry != chunks[i].shadeGeometry {
			old = append(old, s.chunks[index].shadeGeometry)
		}
		s.chunks[index] = chunks[i]
	}
	oldGeometry := len(old)
	old = append(old, cliffCandidate.retire...)
	oldGeometry += len(cliffCandidate.retire)
	cliffCandidate.commit(s.cliffs)
	if blightCandidate != nil {
		old = append(old, blightCandidate.retire...)
		oldGeometry += len(blightCandidate.retire)
		blightCandidate.commit(s.blight)
	}
	if waterCandidate != nil {
		old = append(old, waterCandidate.retire...)
		oldGeometry += len(waterCandidate.retire)
		createdGeometry += int(waterCandidate.stats.GeometryCreated)
		waterCandidate.commit(s.water)
	}
	groundRetired := s.groundImages.commit(groundImages)
	old = append(old, groundRetired...)
	oldGeometry += len(groundRetired)
	old = append(old, shadow.commit(r)...)
	for index, p := range terrain.points {
		if s.terrain.native == nil {
			s.terrain.source.Points[index] = p
		}
	}
	s.terrain.state = derived.Next
	s.terrain.native, s.terrain.catalog = afterNative, nextTerrain.catalog
	s.terrain.stamp = derived.Next.Info().GroundStamp
	s.publishObjectEvents(events)
	// 只在Apply成功后撤销相关活体；旧冻结正文仍由原持有者只读拥有。
	r.modelSnapshots.discard(events)
	s.modelTokens = tokens
	s.revision = delta.Revision
	s.terrainBoundary = nextBoundary
	r.mu.Lock()
	r.status.AppliedRevision = s.revision
	if r.status.LastError != nil && !r.status.LastError.RecoverRequired {
		r.status.LastError = nil
	}
	r.status.Stats.Objects = uint64(len(s.objects))
	r.status.Stats.GeometryCreated += uint64(createdGeometry)
	r.status.Stats.GeometryRetired += uint64(oldGeometry)
	r.status.Stats.ChangedChunks = uint64(len(terrain.chunks))
	r.status.Stats.TextureAssets = uint64(len(s.textures) + len(s.weather.images))
	r.status.ShadowUpdate = shadow.stats
	r.status.GroundImages = s.groundImages.statistics()
	r.status.CliffUpdate = cliffCandidate.stats
	if blightCandidate != nil {
		r.status.BlightUpdate = blightCandidate.stats
	}
	r.expireCapturesLocked()
	r.mu.Unlock()
	// 退休清理在下次捕获前监督，避免已发布后把清理故障伪装成可回滚的Apply失败。
	r.pendingRetire = append(r.pendingRetire, old...)
	return nil
}

func (s *sceneData) publishObjectEvents(events []plannedObjectEvent) {
	if len(events) != 0 {
		s.modelWorkset = nil
	}
	for _, event := range events {
		if event.kind == ObjectEventRemove {
			id := event.before.object.ID
			i := s.indices[id]
			// 活目录保源遇见序；交换末项会改变Native10000的producer前缀。
			copy(s.order[i:], s.order[i+1:])
			s.order = s.order[:len(s.order)-1]
			for j := i; j < len(s.order); j++ {
				s.indices[s.order[j]] = j
			}
			delete(s.indices, id)
			delete(s.objects, id)
			if s.slots[id.Slot] == id {
				delete(s.slots, id.Slot)
			}
			continue
		}
		v := event.after
		id := v.object.ID
		if _, ok := s.objects[id]; !ok {
			s.indices[id] = len(s.order)
			s.order = append(s.order, id)
		}
		s.objects[id] = v
		s.slots[id.Slot] = id
	}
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
	r.dropModelFrame()
	r.status.Suspended = value
	r.status.PresentationPending = false
	r.status.RenderFPS = 0
	r.presentSampleAt = time.Time{}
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
	if r.status.LastError != nil && !r.status.LastError.RecoverRequired {
		r.status.LastError = nil
	}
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
	if value {
		r.dropModelFrame()
		r.status.RenderFPS = 0
		r.presentSampleAt = time.Time{}
	}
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
	return r.statusSnapshot(true)
}

// FrameStatus供owner逐帧判断；省略未消费的诊断目录，回执与错误仍为独占副本。
func (r *Renderer) FrameStatus() Status {
	return r.statusSnapshot(false)
}

func (r *Renderer) statusSnapshot(includeUnsupported bool) Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.status
	// 空闲无回调也会过期；只清返回副本，累计与窗口不受查询频率影响。
	if s.DocID == "" || s.Closed || s.Suspended || s.PresentationPending || r.lastPresentAt.IsZero() || time.Since(r.lastPresentAt) > time.Second {
		s.RenderFPS = 0
	}
	if s.LastPresented != nil {
		v := *s.LastPresented
		s.LastPresented = &v
	}
	if s.LastError != nil {
		v := *s.LastError
		s.LastError = &v
	}
	if includeUnsupported {
		s.Unsupported = append([]UnsupportedFeature(nil), s.Unsupported...)
	} else {
		s.Unsupported = nil
	}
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
	r.mu.Lock()
	for _, lease := range r.modelLeases {
		lease.finished = true
		lease.releasePageLocked()
	}
	r.mu.Unlock()
	err := errors.Join(r.resources.Destroy(), r.pre2Resident.release())
	r.pre2Resident = nil
	r.scene = nil
	r.dropModelFrame()
	r.modelSnapshots = nil
	r.target = nil
	r.nativeExecutionScratch = nil
	for _, page := range r.modelPages {
		page.pre2Streams, page.pre2Geometry, page.pre2Bindings = nil, nil, nil
		page.pre2Bytes, page.pre2Active = 0, 0
	}
	return err
}

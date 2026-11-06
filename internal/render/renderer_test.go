package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"reflect"
	"sync"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
)

// CPU假资源只核目录发布/冻结合同，不把它记成GPU上传或画面通过。
type fakeGeometry struct {
	vertices []rendering.Vertex
	indices  []uint32
}
type fakeResources struct {
	next                    uint32
	initial                 map[rendering.SceneResourceRef][]byte
	geometry                map[rendering.SceneResourceRef]fakeGeometry
	colors                  map[rendering.SceneResourceRef]rendering.SceneResourceRef
	retired                 map[rendering.SceneResourceRef]uint64
	pipelines               []rendering.SceneGraphicsPipelineDesc
	bindings                []rendering.SceneBindingsDesc
	failGeometry            int
	geometryCalls           int
	buffers                 map[rendering.SceneResourceRef]rendering.SceneBufferDesc
	bufferCalls, failBuffer int
	storageLimit            uint32
	failPipeline            int
	destroyed               bool
}

func newFakeResources() *fakeResources {
	return &fakeResources{geometry: make(map[rendering.SceneResourceRef]fakeGeometry), colors: make(map[rendering.SceneResourceRef]rendering.SceneResourceRef), retired: make(map[rendering.SceneResourceRef]uint64)}
}
func (f *fakeResources) ref() rendering.SceneResourceRef {
	f.next++
	return rendering.SceneResourceRef{Slot: f.next, Generation: 1, Epoch: 77}
}
func (f *fakeResources) CreateGeometry(_ string, v []rendering.Vertex, i []uint32) (rendering.SceneResourceRef, error) {
	f.geometryCalls++
	if f.failGeometry != 0 && f.geometryCalls == f.failGeometry {
		return rendering.SceneResourceRef{}, errors.New("定向几何失败")
	}
	r := f.ref()
	f.geometry[r] = fakeGeometry{append([]rendering.Vertex(nil), v...), append([]uint32(nil), i...)}
	return r, nil
}
func (f *fakeResources) CreateTexture(string, []rendering.TextureMipRGBA, rendering.TextureSamplerOptions) (rendering.SceneResourceRef, error) {
	return f.ref(), nil
}
func (f *fakeResources) CreateBuffer(d rendering.SceneBufferDesc) (rendering.SceneResourceRef, error) {
	f.bufferCalls++
	if f.failBuffer != 0 && f.bufferCalls == f.failBuffer {
		return rendering.SceneResourceRef{}, errors.New("定向缓冲失败")
	}
	ref := f.ref()
	if f.buffers == nil {
		f.buffers = make(map[rendering.SceneResourceRef]rendering.SceneBufferDesc)
	}
	f.buffers[ref] = d
	return ref, nil
}
func (f *fakeResources) Capabilities() rendering.SceneDeviceCapabilities {
	limit := f.storageLimit
	if limit == 0 {
		limit = 128 << 20
	}
	return rendering.SceneDeviceCapabilities{MaxStorageBufferRange: limit, MaxUniformBufferRange: 65536, MaxPushBytes: 128}
}
func (f *fakeResources) CreateBufferInitialized(d rendering.SceneBufferDesc, data []byte) (rendering.SceneResourceRef, error) {
	r, e := f.CreateBuffer(d)
	if e == nil {
		if f.initial == nil {
			f.initial = make(map[rendering.SceneResourceRef][]byte)
		}
		f.initial[r] = append([]byte(nil), data...)
	}
	return r, e
}
func (f *fakeResources) CreateGraphicsPipeline(d rendering.SceneGraphicsPipelineDesc) (rendering.SceneResourceRef, error) {
	if f.failPipeline != 0 && len(f.pipelines)+1 == f.failPipeline {
		return rendering.SceneResourceRef{}, errors.New("定向管线失败")
	}
	f.pipelines = append(f.pipelines, d)
	return f.ref(), nil
}
func (f *fakeResources) CreateBindings(d rendering.SceneBindingsDesc) (rendering.SceneResourceRef, error) {
	f.bindings = append(f.bindings, d)
	return f.ref(), nil
}
func (f *fakeResources) CreateTarget(rendering.SceneTargetDesc) (rendering.SceneResourceRef, error) {
	r := f.ref()
	f.colors[r] = f.ref()
	return r, nil
}
func (f *fakeResources) TargetColor(r rendering.SceneResourceRef, _ uint32) (rendering.SceneResourceRef, error) {
	return f.colors[r], nil
}
func (f *fakeResources) TargetDepth(rendering.SceneResourceRef) (rendering.SceneResourceRef, error) {
	return f.ref(), nil
}
func (f *fakeResources) Retire(r rendering.SceneResourceRef, s uint64) error {
	f.retired[r] = s
	return nil
}
func (f *fakeResources) Destroy() error { f.destroyed = true; return nil }

func testView() ViewState {
	v := ViewState{NativeCamera: classicFixtureCamera(), Revision: 1, Width: 64, Height: 64, Clear: [4]float32{.1, .1, .1, 1}}
	// 正交俯视后同宿主翻right基；正Y为高度，投影已做Vulkan Y翻转和Z[0,1]。
	v.View = [16]float32{0: -1, 6: 1, 9: -1, 14: -1000, 15: 1}
	v.Projection = [16]float32{0: 1.0 / 512, 5: -1.0 / 512, 10: -1.0 / 2000, 15: 1}
	return v
}
func testScene(size int) InitialScene {
	ground, texture, model := AssetKey{1}, AssetKey{2}, AssetKey{3}
	s := InitialScene{DocID: "文档一", Revision: 1, Terrain: TerrainSource{Width: uint32(size), Height: uint32(size), Center: [2]float32{-float32(size-1) * 64, -float32(size-1) * 64}, GroundTiles: []uint32{0x4c647274}}}
	s.GroundProfile = DefaultGroundProfile()
	s.Environment = EnvironmentState{Revision: 1, TimeOfDayHours: 12, LightingEnabled: true, Terrain: LightingState{Ambient: [3]float32{1, 1, 1}}, Unit: LightingState{Ambient: [3]float32{1, 1, 1}}}
	for row := 2; row < 4; row++ {
		for i := 0; i < 256; i++ {
			s.Shade.LUT[row][i] = [4]byte{255, 255, 255, 255}
		}
	}
	s.Terrain.Points = make([][7]byte, size*size)
	for i := range s.Terrain.Points {
		binary.LittleEndian.PutUint16(s.Terrain.Points[i][:2], 8192)
		s.Terrain.Points[i][6] = 2
	}
	s.Ground = []GroundTexture{{TileID: 0x4c647274, Texture: ground, Columns: 4}}
	s.Textures = []TextureAsset{{Key: ground, Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{20, 180, 30, 255}}}}, {Key: texture, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{220, 20, 30, 255}}}}}
	s.ModelState = ModelState{DocID: s.DocID, SimulationRevision: 1}
	s.Models = []ModelAsset{classicFixtureAsset(model, texture, 48, 1, 0, false)}
	s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: model, ModelSourceKey: LogicalSourceKey{3}, World: identity(), Appearance: classicFixtureAppearance()}}
	return s
}
func testRenderer(t *testing.T, size int) (*Renderer, *fakeResources) {
	t.Helper()
	f := newFakeResources()
	r := newRenderer(f, 11)
	r.camera = f.ref()
	if err := r.SetView(testView()); err != nil {
		t.Fatal(err)
	}
	if err := r.Open(testScene(size)); err != nil {
		t.Fatal(err)
	}
	return r, f
}
func testFrame(t *testing.T, r *Renderer) rendering.SceneFramePacket {
	t.Helper()
	prepareTestModel(t, r)
	p, err := r.CaptureSceneFrame(engine.RenderFrame{Width: int32(r.view.Width), Height: int32(r.view.Height)})
	if err != nil || len(p) != 1 {
		t.Fatal("冻结失败", err, len(p))
	}
	return p[0]
}
func completeTestFrame(r *Renderer, p rendering.SceneFramePacket) {
	r.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: p.Identity, Status: rendering.SceneCompletionCompleted, Submission: p.Identity.Token, Flight: rendering.SceneFlightIdentity{DeviceEpoch: 77, Count: 3, Slot: uint32(p.Identity.Token % 3), Submission: p.Identity.Token}})
}
func presentTestFrame(r *Renderer, p rendering.SceneFramePacket) {
	r.SceneFramePresented(engine.RenderFrame{ScenePackets: []rendering.SceneFramePacket{p}}, true)
}

func TestRendererSingleSamplerBindings(t *testing.T) {
	r, f := testRenderer(t, 5)
	wantLayout := []rendering.SceneBindingLayout{
		{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment},
		{Binding: 1, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment},
		{Binding: 2, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment},
		{Binding: 3, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment},
		{Binding: 4, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment},
		{Binding: 7, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex},
	}
	if len(f.pipelines) == 0 {
		t.Fatal("没有登记真实管线布局")
	}
	for i, pipeline := range f.pipelines {
		if !reflect.DeepEqual(pipeline.Bindings, wantLayout) {
			t.Fatal("固定采样被错误登记为需要可选能力的数组表", i, pipeline.Bindings)
		}
	}
	packet := testFrame(t, r)
	if len(packet.Passes) == 0 || len(packet.Passes[0].Runs) == 0 || len(f.bindings) == 0 {
		t.Fatal("没有消费地表/模型的实际绑定入口")
	}
	// 四个独立资源防止只检查binding编号而漏掉纹理顺序或数组element。
	keys := [4]AssetKey{{10}, {11}, {12}, {13}}
	textures := make(map[AssetKey]rendering.SceneResourceRef)
	for _, key := range keys {
		textures[key] = f.ref()
	}
	pipeline := packet.Passes[0].Runs[0].Pipeline
	ref, err := r.binding(r.target, pipeline, keys, textures)
	if err != nil {
		t.Fatal(err)
	}
	desc := f.bindings[len(f.bindings)-1]
	// R80起地表vertex另读binding7帧级局部灯表；相机与四纹理槽保持。
	if desc.Pipeline != pipeline || len(desc.Buffers) != 2 || desc.Buffers[0].Binding != 0 ||
		desc.Buffers[0].Range != (rendering.SceneBufferRange{Resource: r.camera, Bytes: frameUniformBytes}) ||
		desc.Buffers[1].Binding != 7 || desc.Buffers[1].Range != r.localLightBinding() || len(desc.Images) != 4 {
		t.Fatal("固定布局改变了相机、局部灯表或纹理绑定数", desc)
	}
	for i, image := range desc.Images {
		want := rendering.SceneImageBinding{Binding: uint32(i + 1), Element: 0, Image: textures[keys[i]], Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}
		if image != want {
			t.Fatal("四个普通采样binding没有按原纹理槽位绑定", i, image, want)
		}
	}
	before := len(f.bindings)
	if cached, err := r.binding(r.target, pipeline, keys, textures); err != nil || cached != ref || len(f.bindings) != before {
		t.Fatal("相同暖纹理组合重复登记绑定或丢失身份", cached, ref, err)
	}
}

func TestRendererApplyAtomicLocalAndWarmAssets(t *testing.T) {
	r, f := testRenderer(t, 17)
	oldTextures := r.scene.textures[AssetKey{1}]
	beforeChunks := append([]terrainChunk(nil), r.scene.chunks...)
	oldFrozen := testFrame(t, r)
	// R86v起经典几何在首帧实际可见时才登记；暖资产取首帧后的几何。
	oldModels := r.scene.models[AssetKey{3}].geometry
	oldPush := append([]byte(nil), oldFrozen.Passes[0].Push...)
	oldRuns := append([]rendering.SceneDrawRun(nil), oldFrozen.Passes[0].Runs...)
	before := r.scene.terrain.source.Points[8*17+8]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 8704)
	delta := ChangeSet{DocID: r.scene.docID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{Index: 8*17 + 8, Before: before, After: after}}, Upsert: []Object{{ID: ObjectID{2, 1}, Asset: AssetKey{3}, World: identity(), ModelSourceKey: LogicalSourceKey{3}, Appearance: classicFixtureAppearance()}}}
	f.failGeometry = f.geometryCalls + 2
	if err := r.Apply(delta); err == nil {
		t.Fatal("未命中候选中途失败")
	}
	if r.scene.revision != 1 || len(r.scene.objects) != 1 || r.scene.terrain.source.Points[8*17+8] != before || !reflect.DeepEqual(r.scene.chunks, beforeChunks) {
		t.Fatal("失败部分发布了点/目录/块")
	}
	f.failGeometry = 0
	if err := r.Apply(delta); err != nil {
		t.Fatal(err)
	}
	changed := map[int]bool{5: true, 6: true, 9: true, 10: true}
	for i, old := range beforeChunks {
		same := old.groups[0].geometry == r.scene.chunks[i].groups[0].geometry
		if same == changed[i] {
			t.Fatal("局部dirty集合错误", i, same)
		}
	}
	if r.scene.models[AssetKey{3}].geometry != oldModels || r.scene.textures[AssetKey{1}] != oldTextures || r.Status().Stats.ChangedChunks != 4 {
		t.Fatal("局部编辑替换了暖资产或脏块计数错误")
	}
	if !bytes.Equal(oldFrozen.Passes[0].Push, oldPush) || !reflect.DeepEqual(oldFrozen.Passes[0].Runs, oldRuns) {
		t.Fatal("旧冻结包被后续发布改写")
	}
	if err := r.Apply(ChangeSet{DocID: r.scene.docID, BaseRevision: 2, Revision: 3, Remove: []ObjectID{{2, 1}}}); err != nil {
		t.Fatal(err)
	}
	if err := r.Apply(ChangeSet{DocID: r.scene.docID, BaseRevision: 3, Revision: 4, Upsert: delta.Upsert}); err != nil {
		t.Fatal(err)
	}
	if r.scene.models[AssetKey{3}].geometry != oldModels || r.scene.textures[AssetKey{1}] != oldTextures {
		t.Fatal("Undo/Redo重建了共享资产")
	}
}

func TestRendererObjectIdentityAndRejectedDelta(t *testing.T) {
	r, _ := testRenderer(t, 9)
	bad := []ChangeSet{{DocID: "另一图", BaseRevision: 1, Revision: 2}, {DocID: "文档一", BaseRevision: 0, Revision: 1}, {DocID: "文档一", BaseRevision: 1, Revision: 3}, {DocID: "文档一", BaseRevision: 1, Revision: 2, Remove: []ObjectID{{1, 2}}}, {DocID: "文档一", BaseRevision: 1, Revision: 2, Upsert: []Object{{ID: ObjectID{1, 2}, Asset: AssetKey{3}, World: identity(), ModelSourceKey: LogicalSourceKey{3}, Appearance: classicFixtureAppearance()}}}}
	for i, d := range bad {
		if err := r.Apply(d); err == nil {
			t.Fatal("错误输入被接受", i)
		}
		if r.Status().AppliedRevision != 1 || len(r.scene.objects) != 1 {
			t.Fatal("拒绝的delta改写目录")
		}
	}
	o := r.scene.objects[ObjectID{1, 1}].object
	o.ID.Generation = 2
	if err := r.Apply(ChangeSet{DocID: "文档一", BaseRevision: 1, Revision: 2, Remove: []ObjectID{{1, 1}}, Upsert: []Object{o}}); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.scene.objects[ObjectID{1, 1}]; ok || r.scene.slots[1] != o.ID {
		t.Fatal("同slot换代目录错误")
	}
}

func TestRendererCompletionPresentationAndRevisionIdentity(t *testing.T) {
	for _, completeFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "先呈现", true: "先完成"}[completeFirst], func(t *testing.T) {
			r, _ := testRenderer(t, 9)
			old := testFrame(t, r)
			if err := r.Apply(ChangeSet{DocID: "文档一", BaseRevision: 1, Revision: 2}); err != nil {
				t.Fatal(err)
			}
			completeTestFrame(r, old)
			presentTestFrame(r, old)
			if s := r.Status(); s.LastPresented == nil || s.LastPresented.Identity.Revision != 1 || s.AppliedRevision != 2 {
				t.Fatal("旧帧被重标为新revision")
			}
			p := testFrame(t, r)
			if completeFirst {
				completeTestFrame(r, p)
			} else {
				presentTestFrame(r, p)
			}
			if r.Status().LastPresented.Identity.Revision != 1 {
				t.Fatal("单门提前发布")
			}
			if completeFirst {
				presentTestFrame(r, p)
			} else {
				completeTestFrame(r, p)
			}
			s := r.Status()
			if s.LastPresented.Identity.Revision != 2 || s.LastPresented.Submission != p.Identity.Token || s.LastPresented.CompletedUTC.IsZero() || s.LastPresented.PresentedUTC.IsZero() {
				t.Fatal("双门未保真实身份", s)
			}
			completeTestFrame(r, old)
			presentTestFrame(r, old)
			if r.Status().LastPresented.Identity.Revision != 2 {
				t.Fatal("迟到旧回执倒退成功身份")
			}
		})
	}
	r, _ := testRenderer(t, 9)
	p := testFrame(t, r)
	r.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: p.Identity, Status: rendering.SceneCompletionRecordingFailed, Err: errors.New("真实录制错误")})
	presentTestFrame(r, p)
	if s := r.Status(); s.LastPresented != nil || s.LastError == nil || !s.LastError.RecoverRequired {
		t.Fatal("录制失败伪装成功")
	}
}

func TestRendererCaptureDocumentBindingAndOwnedResult(t *testing.T) {
	r, _ := testRenderer(t, 9)
	if err := r.RequestCapture(CaptureRequest{DocID: "另一图", ID: "旧图截图", Revision: 1, CameraRevision: 1, EnvironmentRevision: 1, SimulationRevision: 1}); !errors.Is(err, ErrConflict) {
		t.Fatal("跨图同rev截图未拒", err)
	}
	if err := r.RequestCapture(CaptureRequest{DocID: "文档一", ID: "截图", Revision: 1, CameraRevision: 1, EnvironmentRevision: 1, SimulationRevision: 1}); err != nil {
		t.Fatal(err)
	}
	p := testFrame(t, r)
	presentTestFrame(r, p)
	pixels := make([]byte, 64*64*4)
	pixels[0] = 123
	r.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: p.Identity, Submission: 9, Flight: rendering.SceneFlightIdentity{DeviceEpoch: 77, Count: 3, Slot: 0, Submission: 9}, Results: []rendering.SceneReadbackResult{{Image: r.target.color, Width: 64, Height: 64, Tag: captureTag, Format: gpu_types.FormatR8g8b8a8Unorm, Bytes: pixels}}})
	c, _ := r.CaptureResult("截图")
	if c.State != CaptureCompleted || c.RGBA[0] != 123 || c.Receipt.Identity.DocID != "文档一" {
		t.Fatal("双门截图未完成", c.State)
	}
	pixels[0] = 7
	c.RGBA[0] = 8
	c.Receipt.Identity.Revision = 99
	again, _ := r.CaptureResult("截图")
	if again.RGBA[0] != 123 || again.Receipt.Identity.Revision != 1 {
		t.Fatal("截图结果与源/调用者副本互相别名")
	}
	r.ReleaseCapture("截图")
	if err := r.RequestCapture(CaptureRequest{DocID: "文档一", ID: "截图", Revision: 1, CameraRevision: 1, EnvironmentRevision: 1, SimulationRevision: 1}); err == nil {
		t.Fatal("已释放ID被重用")
	}
	if err := r.RequestCapture(CaptureRequest{DocID: "文档一", ID: "等候", Revision: 1, CameraRevision: 1, EnvironmentRevision: 1, SimulationRevision: 1}); err != nil {
		t.Fatal(err)
	}
	v := r.view
	v.Revision++
	if err := r.SetView(v); err != nil {
		t.Fatal(err)
	}
	c, _ = r.CaptureResult("等候")
	if c.State != CaptureFailed {
		t.Fatal("未捕获的旧camera请求未失效")
	}
	r2, _ := testRenderer(t, 9)
	if err := r2.RequestCapture(CaptureRequest{DocID: "文档一", ID: "错误格式", Revision: 1, CameraRevision: 1, EnvironmentRevision: 1, SimulationRevision: 1}); err != nil {
		t.Fatal(err)
	}
	p2 := testFrame(t, r2)
	presentTestFrame(r2, p2)
	r2.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: p2.Identity, Submission: 1, Flight: rendering.SceneFlightIdentity{DeviceEpoch: 77, Count: 3, Submission: 1}, Results: []rendering.SceneReadbackResult{{Image: r2.target.color, Width: 64, Height: 64, Tag: captureTag, Bytes: pixels}}})
	c, _ = r2.CaptureResult("错误格式")
	if c.State != CaptureFailed {
		t.Fatal("未验证GPU读回格式")
	}
}

func TestRendererQueriesConcurrentAndClose(t *testing.T) {
	r, f := testRenderer(t, 9)
	var wg sync.WaitGroup
	for n := 0; n < 4; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				s := r.Status()
				if s.LastError != nil {
					s.LastError.Message = "副本"
				}
				r.CaptureResult("不存在")
			}
		}()
	}
	for i := uint64(1); i < 20; i++ {
		if err := r.Apply(ChangeSet{DocID: "文档一", BaseRevision: i, Revision: i + 1}); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if !f.destroyed || !r.Status().Closed {
		t.Fatal("关闭未释放owner")
	}
	if err := r.Apply(ChangeSet{}); !errors.Is(err, ErrClosed) {
		t.Fatal(err)
	}
}

func TestRendererPipelineFaceAndBlendContract(t *testing.T) {
	for _, mirror := range []bool{false, true} {
		for _, two := range []bool{false, true} {
			s := pipelineSettings(pipelineKey{twoSided: two, mirrored: mirror})
			want := gpu_enums.CullModeBackBit
			if two {
				want = gpu_enums.CullModeNone
			}
			if s.Rasterization.CullMode != want {
				t.Fatal("单/双面未实际消费")
			}
			face := gpu_enums.FrontFaceClockwise

			if s.Rasterization.FrontFace != face {
				t.Fatal("作者镜像不应改原固定cull")
			}
		}
	}
	for _, blend := range []BlendMode{BlendOpaque, BlendCutout, BlendAlpha, BlendAdditive} {
		s := pipelineSettings(pipelineKey{blend: blend})
		if s.DepthStencil.DepthWriteEnable != (blend < BlendAlpha) || s.ColorBlendAttachments[0].BlendEnable != (blend >= BlendAlpha) {
			t.Fatal("基本混合/深度合同", blend)
		}
	}
}

func TestRendererViewFailureRetirementAndClose(t *testing.T) {
	r, f := testRenderer(t, 9)
	old := r.target
	p := testFrame(t, r)
	oldBytes := append([]byte(nil), p.Uploads[0].Source...)
	v := r.view
	v.Revision++
	v.Clear[0] = .2
	v.View[12] = 15
	f.failPipeline = len(f.pipelines) + 2
	if err := r.SetView(v); err == nil {
		t.Fatal("未注入管线候选失败")
	}
	if r.target != old || r.Status().View.Revision != 1 {
		t.Fatal("视角候选失败部分发布")
	}
	for _, ref := range old.refs {
		if _, ok := f.retired[ref]; ok {
			t.Fatal("失败候选退休了仍活跃的旧资源")
		}
	}
	f.failPipeline = 0
	if err := r.SetView(v); err != nil {
		t.Fatal(err)
	}
	testFrame(t, r)
	for _, ref := range old.refs {
		if _, ok := f.retired[ref]; !ok {
			t.Fatal("旧目标/附件/绑定未进入退休监督", ref)
		}
	}
	if !bytes.Equal(p.Uploads[0].Source, oldBytes) {
		t.Fatal("后续相机改写旧冻结上传")
	}
	if err := r.RequestCapture(CaptureRequest{DocID: "文档一", ID: "关闭", Revision: 1, CameraRevision: 2, EnvironmentRevision: 1, SimulationRevision: 1}); err != nil {
		t.Fatal(err)
	}
	late := testFrame(t, r)
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	completeTestFrame(r, late)
	presentTestFrame(r, late)
	c, _ := r.CaptureResult("关闭")
	if c.State != CaptureFailed || r.Status().LastPresented != nil {
		t.Fatal("关闭后的迟到回调覆盖失败或发布新成功")
	}
}

func TestRendererCaptureBoundedAndCancellation(t *testing.T) {
	r, _ := testRenderer(t, 9)
	for _, id := range []string{"a", "b", "c", "d"} {
		if err := r.RequestCapture(CaptureRequest{DocID: "文档一", ID: id, Revision: 1, CameraRevision: 1, EnvironmentRevision: 1, SimulationRevision: 1}); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.RequestCapture(CaptureRequest{DocID: "文档一", ID: "超过上限", Revision: 1, CameraRevision: 1, EnvironmentRevision: 1, SimulationRevision: 1}); !errors.Is(err, ErrCaptureLimit) {
		t.Fatal("pending截图没有有界")
	}
	p := testFrame(t, r)
	r.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: p.Identity, Status: rendering.SceneCompletionCancelled})
	presentTestFrame(r, p)
	for _, id := range []string{"a", "b", "c", "d"} {
		c, _ := r.CaptureResult(id)
		if c.State != CaptureFailed {
			t.Fatal("取消帧发布了截图成功")
		}
		r.ReleaseCapture(id)
	}
	if r.Status().LastPresented != nil {
		t.Fatal("取消帧发布了成功票据")
	}
	if err := r.RequestCapture(CaptureRequest{DocID: "文档一", ID: "新请求", Revision: 1, CameraRevision: 1, EnvironmentRevision: 1, SimulationRevision: 1}); err != nil {
		t.Fatal("取消后合法重试被错误阻止", err)
	}
}

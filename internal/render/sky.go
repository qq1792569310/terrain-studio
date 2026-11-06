package render

import (
	"encoding/binary"
	"fmt"
	"math"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// SkySource是地图脚本SetSkyModel选定的天空模型（R85b）。
// 原生Sky槽只由JASS SetSkyModel写（work37 docs/334：0x6F1F6650→0x6F36D620→this[213]），
// w3i与tileset都不带默认天空；未调用的图原生不画天空，V3同样不画。
type SkySource struct {
	Path string
	// Model只用其Classic定义与纹理绑定：Game材质字＋Legacy标量／节点，单实例无实时节点姿态。
	Model ModelAsset
	// Light为天空自身LITE按DNC同节律编出的定义；nil表示模型无可用灯，按V3政策不受光。
	Light *mdx.DNCDefinition
	Clock mdx.DNCCompileConfig
}

// SkyStats只记本帧天空采样与提交，供/v1/state核对；不是性能计数。
type SkyStats struct {
	Path                    string
	Geosets, Layers         uint64
	Sequence                int32
	FrameMS                 int32
	Hour                    float32
	Lit                     bool
	Draws, PacketToken      uint64
	Eye                     [3]float32
	StorageBytes, BlobBytes uint64
	// R85c：经terrain.view ShowSky=false关闭；此时本帧不采样、不提交。
	Hidden bool
}

type skyData struct {
	source   SkySource
	gpu      *modelSourceGPU
	sampler  *mdx.ClassicSampler
	object   objectGPU
	tokens   modelTokens
	sequence mdx.ClassicSequenceInfo
	light    *mdx.DNCState
	uniform  rendering.SceneResourceRef
	storage  modelStoragePage
	bindings map[nativeBindingKey]rendering.SceneResourceRef
	epoch    uint64
	stats    SkyStats
}

type skyFrame struct {
	draws   []modelExecutable
	uniform []byte
	stats   SkyStats
}

// 天空单实例仅登记一次几何与私有token；与普通模型目录、排序前缀互不相干。
func (r *Renderer) openSky(s *sceneData, input *SkySource, refs *[]rendering.SceneResourceRef) error {
	if input == nil {
		return nil
	}
	a := input.Model
	if a.Definition == nil || a.Definition.Info().NodeDomain != mdx.ClassicNodeLegacy || a.Definition.Info().ScalarDomain != mdx.ClassicScalarLegacy || a.PRE2 != nil || a.Ribbon != nil || a.Attachments != nil || a.PREM != nil || a.Lights != nil || a.Events != nil {
		return fmt.Errorf("%w：天空只接受单个Legacy节点／标量的Classic网格", ErrInvalidInput)
	}
	gpu, err := r.registerClassicGeometry(a, s.textures, refs)
	if err != nil {
		return err
	}
	source, err := ownClassicSource(a, gpu, s.textures)
	if err != nil {
		return err
	}
	sky := &skyData{source: *input, gpu: source, sampler: a.Definition.NewSampler(), tokens: newModelTokens(), bindings: make(map[nativeBindingKey]rendering.SceneResourceRef)}
	if err = sky.tokens.source(source, map[modelSourceID]*modelSourceGPU{{a.Key, a.SourceKey}: source}); err != nil {
		return err
	}
	sky.object = objectGPU{object: Object{ID: ObjectID{Slot: math.MaxUint32, Generation: 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}, Appearance: ModelAppearance{DefinitionRGB: [3]byte{255, 255, 255}, Opacity: 255, EffectiveScale: [3]float32{1, 1, 1}}}}
	if sky.object.token, err = sky.tokens.alloc(); err != nil {
		return err
	}
	sky.object.geoTokens = make([]uint32, len(gpu.data.Geosets))
	for i := range sky.object.geoTokens {
		if sky.object.geoTokens[i], err = sky.tokens.alloc(); err != nil {
			return err
		}
	}
	sky.object.descTokens = append([]uint32(nil), sky.tokens.descriptors[a.SourceKey]...)
	info := a.Definition.Info()
	sky.sequence = mdx.ClassicSequenceInfo{Index: math.MaxUint32}
	if info.CompiledSequenceCount != 0 {
		sky.sequence = a.Definition.Sequences()[info.DefaultSequence]
	}
	if input.Light != nil {
		if sky.light, err = input.Light.NewState(); err != nil {
			return err
		}
	}
	// 每层每图元一次冻结：组矩阵＋normal＋两张纹理矩阵，冷求上界后建自有页。
	bytes := uint64(0)
	layers := uint64(0)
	for _, m := range gpu.data.Materials {
		layers = max(layers, uint64(len(m.Layers)))
	}
	for _, geo := range gpu.data.Geosets {
		bytes += (uint64(len(geo.GroupBindBounds))*48 + 144) * layers * uint64(max(1, len(geo.Draws)))
	}
	if bytes == 0 || bytes > r.modelStorageLimit() {
		return fmt.Errorf("%w：天空冻结页超出storage能力", ErrUnsupported)
	}
	if sky.uniform, err = r.resources.CreateBuffer(rendering.SceneBufferDesc{Bytes: frameUniformBytes, Usage: rendering.SceneBufferUniform | rendering.SceneBufferTransferTarget, PerFlight: true}); err != nil {
		return err
	}
	*refs = append(*refs, sky.uniform)
	capacity := (bytes + 255) &^ 255
	ref, err := r.resources.CreateBuffer(rendering.SceneBufferDesc{Bytes: capacity, Usage: rendering.SceneBufferStorage | rendering.SceneBufferTransferTarget, PerFlight: true})
	if err != nil {
		return err
	}
	*refs = append(*refs, ref)
	sky.storage = modelStoragePage{ref, capacity}
	sky.stats = SkyStats{Path: input.Path, Geosets: uint64(len(gpu.data.Geosets)), Layers: uint64(info.LayerCount), StorageBytes: capacity}
	s.sky = sky
	return nil
}

// 天空单实例：中心取当前原相机Eye（V3政策，原Sky vec3=对象+0x18C直拷，语义待原生证），
// 序列帧按DNC同节律取日时；global随帧推进，只驱动GLBS轨。
func (r *Renderer) prepareSkyFrame(f *classicFrame, base EnvironmentState) error {
	sky := r.scene.sky
	if sky == nil {
		return nil
	}
	if base.HideSky {
		// 关闭天空：状态改写为本帧无draw，不留上一帧计数。
		f.sky = &skyFrame{stats: sky.stats}
		f.sky.stats.Hidden, f.sky.stats.Hour = true, base.TimeOfDayHours
		return nil
	}
	if !r.view.NativeCamera.Present {
		return fmt.Errorf("%w：天空缺少同版原相机", ErrInvalidInput)
	}
	time := mdx.ClassicTime{Sequence: -1, GlobalElapsedMS: f.global}
	if sky.sequence.Index != math.MaxUint32 {
		time.Sequence = int32(sky.sequence.Index)
		time.FrameMS = mdx.DNCStandFrame(sky.sequence, base.TimeOfDayHours, sky.source.Clock)
	}
	eye := r.view.NativeCamera.Eye
	sky.object.object.World = [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, eye[0], eye[2], eye[1], 1}
	input := mdx.ClassicSampleInput{Time: time, InstanceWorld: war3World(sky.object.object.World), Camera: r.view.NativeCamera, Opacity: 255}
	key, err := sky.gpu.asset.Definition.PrepareSampleKey(input)
	if err != nil {
		return fmt.Errorf("天空采样键：%w", err)
	}
	sample, err := sky.sampler.Sample(input)
	if err != nil {
		return fmt.Errorf("天空采样：%w", err)
	}
	body, err := prepareModelSnapshot(&sky.object, sky.gpu, sky.tokens, [3]byte{255, 255, 255}, key, sample)
	if err != nil {
		return fmt.Errorf("天空快照：%w", err)
	}
	// 原pass0只挂Sky根（visGroup0），DNC两根已detach：天空只受自身LITE，不借地形／单位灯。
	environment := base
	environment.Terrain, environment.Unit = LightingState{}, LightingState{}
	environment.LightingEnabled = false
	if sky.light != nil {
		stamp := mdx.RibbonFrameStamp{DocID: r.scene.docID, Revision: f.author, TerrainOrder: f.terrain.order, SimulationRevision: f.simulation, SampleSerial: f.sample, CameraRevision: f.camera}
		_, snapshot, e := sky.source.Light.Prepare(sky.light, mdx.DNCPrepareInput{Stamp: stamp, EnvironmentRevision: base.Revision, Hour: base.TimeOfDayHours, GlobalElapsedMS: f.global})
		if e != nil {
			return fmt.Errorf("天空灯：%w", e)
		}
		light := snapshot.Lighting()
		state := LightingState{Ambient: light.Ambient, Directional: make([]DirectionalLight, len(light.Directional))}
		for j, d := range light.Directional {
			state.Directional[j] = DirectionalLight{Direction: [3]float32{d.Direction[0], d.Direction[2], d.Direction[1]}, Diffuse: d.Diffuse}
		}
		environment.Terrain, environment.Unit, environment.LightingEnabled = state, state, base.LightingEnabled
	}
	environment, err = ownEnvironment(environment)
	if err != nil {
		return fmt.Errorf("天空环境：%w", err)
	}
	// 原Sky根走同一20B/24B比较器；只在天空自身集合内排序，不与世界模型共队列。
	sub := &classicFrame{}
	var stats ModelFrameStats
	for _, g := range body.geos {
		if g.state.Visible {
			appendNativeRecords(g, &sub.q20, &sub.q24, &stats, eye, false)
		}
	}
	sub.q20, sub.q24 = sorted20(sub.q20), sorted24(sub.q24)
	f.sky = &skyFrame{draws: nativeExecutables(sub), uniform: r.encodeEnvironmentUniform(environment)}
	f.sky.stats = sky.stats
	f.sky.stats.Sequence, f.sky.stats.FrameMS, f.sky.stats.Hour, f.sky.stats.Eye = time.Sequence, time.FrameMS, base.TimeOfDayHours, eye
	f.sky.stats.Lit = environment.LightingEnabled && sky.light != nil
	return nil
}

func (r *Renderer) skyBinding(sky *skyData, k nativeBindingKey, uvBytes uint64) (rendering.SceneResourceRef, error) {
	if ref, ok := sky.bindings[k]; ok {
		return ref, nil
	}
	if err := r.ensureLocalLights(); err != nil {
		return rendering.SceneResourceRef{}, err
	}
	ref, err := r.resources.CreateBindings(rendering.SceneBindingsDesc{Pipeline: k.pipeline, Buffers: []rendering.SceneBufferBinding{{Binding: 0, Range: rendering.SceneBufferRange{Resource: sky.uniform, Bytes: frameUniformBytes}}, {Binding: 5, Range: k.data}, {Binding: 6, Range: rendering.SceneBufferRange{Resource: k.uv, Bytes: uvBytes}}, {Binding: 7, Range: r.localLightBinding()}}, Images: []rendering.SceneImageBinding{{Binding: 1, Image: k.textures[0], Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}, {Binding: 2, Image: k.textures[1], Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}, {Binding: 3, Image: k.textures[0], Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}, {Binding: 4, Image: k.textures[1], Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}}})
	if err == nil {
		sky.bindings[k] = ref
	}
	return ref, err
}

// 原pass0（Sky根）在地表pass1之前画：天空runs移到本pass最前，自有uniform与冻结页。
// 模型批之外独立提交，不占模型页storage序号，也不改模型队列前缀。
func (r *Renderer) appendSkyRuns(pass *rendering.ScenePassPacket) ([]rendering.SceneUpload, error) {
	sky, f := r.scene.sky, r.modelFrame
	if sky == nil || f == nil || f.sky == nil {
		return nil, nil
	}
	if f.sky.stats.Hidden {
		r.mu.Lock()
		r.status.Sky = f.sky.stats
		r.mu.Unlock()
		return nil, nil
	}
	if sky.epoch != r.target.epoch {
		refs := make([]rendering.SceneResourceRef, 0, len(sky.bindings))
		for _, ref := range sky.bindings {
			refs = append(refs, ref)
		}
		if err := r.retire(refs); err != nil {
			return nil, err
		}
		clear(sky.bindings)
		sky.epoch = r.target.epoch
	}
	first := len(pass.Runs)
	var blob []byte
	for _, draw := range f.sky.draws {
		g, d := draw.geo, draw.layer
		if uint64(len(blob))+uint64(len(g.groups))*48+144 > sky.storage.bytes {
			return nil, fmt.Errorf("%w：天空冻结页超过冷登记容量", ErrUnsupported)
		}
		start := uint32(len(blob) / 4)
		for _, m := range g.groups {
			blob = appendMatrix48(blob, m)
		}
		normal := uint32(len(blob) / 4)
		blob = appendMatrix48(blob, g.normal)
		tex0 := uint32(len(blob) / 4)
		blob = appendMatrix48(blob, d.matrix[0])
		tex1 := uint32(len(blob) / 4)
		blob = appendMatrix48(blob, d.matrix[1])
		flags := uint32(30)
		if f.sky.stats.Lit {
			flags |= 1
		}
		flags &= ^d.descriptor[0]
		pipeline, err := r.nativePipeline(nativePipelineKey{flags, d.descriptor[5], draw.primitive.topology})
		if err != nil {
			return nil, err
		}
		geo := g.source.gpu.geosets[g.index]
		vertices := uint32(len(g.source.gpu.data.Geosets[g.index].Vertices) / 3)
		uvRef := geo.uv
		uvBytes := max(uint64(4), uint64(len(geo.uvMax))*uint64(vertices)*8)
		uvOffsets := [2]uint32{d.coord[0] * vertices * 2, d.coord[1] * vertices * 2}
		if d.coord[0] == math.MaxUint32 {
			uvRef, uvBytes, uvOffsets = geo.defaultUV, uint64(vertices)*8, [2]uint32{}
			if !uvRef.Valid() {
				return nil, fmt.Errorf("%w：天空默认UV未冷登记", ErrConflict)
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
		binding, err := r.skyBinding(sky, nativeBindingKey{pipeline: pipeline, uv: uvRef, data: rendering.SceneBufferRange{Resource: sky.storage.ref, Bytes: sky.storage.bytes}, textures: images}, uvBytes)
		if err != nil {
			return nil, err
		}
		offset := uint32(len(pass.Push))
		pass.Push = append(pass.Push, make([]byte, 96)...)
		push := pass.Push[offset:]
		// 与appendNativeModels同一96B布局；天空无局部灯，source.w恒0。
		words := [24]uint32{start, normal, tex0, tex1, d.packed, 256, d.descriptor[1], d.descriptor[2], uint32(g.state.SkinMode), uint32(len(g.groups)), 0, flags, uvOffsets[0], uvOffsets[1], vertices, 0, d.source.Shading & 1, d.descriptor[5]}
		if g.normalize {
			words[10] = 1
		}
		if d.descriptor[5] != 0 {
			words[5] = 4
			if d.descriptor[5] == 1 {
				words[5] = 192
			}
		}
		for i, w := range words {
			binary.LittleEndian.PutUint32(push[i*4:], w)
		}
		pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: geometry, IndexCount: draw.primitive.count, FirstIndex: draw.primitive.first, InstanceCount: 1, PushOffset: offset, PushBytes: 96})
	}
	runs := append(append([]rendering.SceneDrawRun(nil), pass.Runs[first:]...), pass.Runs[:first]...)
	pass.Runs = runs
	uploads := []rendering.SceneUpload{{Target: rendering.SceneBufferRange{Resource: sky.uniform, Bytes: frameUniformBytes}, Source: append([]byte(nil), f.sky.uniform...), Revision: f.sample}}
	pass.Barriers = append(pass.Barriers, rendering.SceneBarrier{Resource: sky.uniform, Bytes: frameUniformBytes, SourceStage: rendering.SceneStageTransfer, TargetStage: rendering.SceneStageVertex | rendering.SceneStageFragment, SourceAccess: rendering.SceneAccessTransferWrite, TargetAccess: rendering.SceneAccessUniformRead})
	if len(blob) != 0 {
		uploads = append(uploads, rendering.SceneUpload{Target: rendering.SceneBufferRange{Resource: sky.storage.ref, Bytes: uint64(len(blob))}, Source: blob, Revision: f.sample})
		pass.Barriers = append(pass.Barriers, rendering.SceneBarrier{Resource: sky.storage.ref, Bytes: sky.storage.bytes, SourceStage: rendering.SceneStageTransfer, TargetStage: rendering.SceneStageVertex, SourceAccess: rendering.SceneAccessTransferWrite, TargetAccess: rendering.SceneAccessShaderRead})
	}
	r.mu.Lock()
	r.status.Sky = f.sky.stats
	r.status.Sky.Draws, r.status.Sky.BlobBytes = uint64(len(f.sky.draws)), uint64(len(blob))
	r.status.Sky.PacketToken = r.token + 1
	r.mu.Unlock()
	return uploads, nil
}

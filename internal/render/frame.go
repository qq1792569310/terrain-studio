package render

import (
	"encoding/binary"
	"fmt"
	"math"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
)

const captureTag uint64 = 0x563343415054

func putFloat(out []byte, at int, n float32) {
	binary.LittleEndian.PutUint32(out[at:], math.Float32bits(n))
}
func encodeMatrix(m [16]float32) []byte {
	b := make([]byte, 64)
	for i, n := range m {
		putFloat(b, i*4, n)
	}
	return b
}

func appendPush(out []byte, world [16]float32, tint [4]float32, alpha, cutoff float32, unlit, twoSided bool) ([]byte, uint32) {
	offset := uint32(len(out))
	out = append(out, make([]byte, 96)...)
	b := out[offset:]
	for i, n := range world {
		putFloat(b, i*4, n)
	}
	for i, n := range tint {
		putFloat(b, 64+i*4, n)
	}
	putFloat(b, 80, alpha)
	putFloat(b, 84, cutoff)
	if unlit {
		putFloat(b, 88, 1)
	}
	if twoSided {
		putFloat(b, 92, 1)
	}
	return out, offset
}

func (r *Renderer) buildPass(pages ...*modelPacketPage) (rendering.ScenePassPacket, ResourceStats, error) {
	s, v := r.scene, r.target
	pass := rendering.ScenePassPacket{Target: v.target, Profile: rendering.ScenePassProfile{Module: "v3", Stage: "main"}}
	pass.Barriers = []rendering.SceneBarrier{{Resource: r.camera, Bytes: frameUniformBytes, SourceStage: rendering.SceneStageTransfer, TargetStage: rendering.SceneStageVertex | rendering.SceneStageFragment, SourceAccess: rendering.SceneAccessTransferWrite, TargetAccess: rendering.SceneAccessUniformRead}}
	var stats ResourceStats
	vp := multiply(r.view.Projection, r.view.View)
	for index, chunk := range s.chunks {
		isVisible := visible(chunk.box, vp)
		if s.terrainMaterials != nil {
			isVisible = r.terrainResident(index)
		} else if r.modelFrame != nil && r.modelFrame.blight != nil {
			isVisible = r.modelFrame.blight.visible[index]
		}
		if !isVisible {
			stats.CulledChunks++
			continue
		}
		stats.VisibleChunks++
		for _, g := range chunk.groups {
			pipeline := v.pipelines[pipelineKey{terrain: true, blend: g.blend}]
			keys := [4]AssetKey{g.texture, g.texture, g.texture, g.texture}
			binding, err := r.binding(v, pipeline, keys, s.textures)
			if err != nil {
				return pass, stats, err
			}
			var offset uint32
			cutoff := float32(-1)
			if g.blend == BlendAlpha {
				cutoff = 4.0 / 255
			}
			pass.Push, offset = appendPush(pass.Push, r.terrainLightWorld(index), [4]float32{1, 1, 1, 1}, 1, cutoff, false, false)
			pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: g.geometry, IndexCount: g.indexCount, InstanceCount: 1, PushOffset: offset, PushBytes: 96})
		}
		// 必须在该chunk普通组之后；普通组为空也保独立荒芜提交。
		if err := r.appendBlightRun(&pass, index); err != nil {
			return pass, stats, err
		}
	}
	var page *modelPacketPage
	if len(pages) > 0 {
		page = pages[0]
	}
	if r.modelFrame != nil && r.modelFrame.cliff != nil && len(r.modelFrame.cliff.entities) > 0 {
		if page == nil {
			return pass, stats, fmt.Errorf("%w：专用cliff缺冻结uniform页", ErrInvalidInput)
		}
		if err := r.appendCliffEntities(&pass, page); err != nil {
			return pass, stats, err
		}
	}
	// 建筑ubersplat贴在地表／崖坡之上、固定shade之下。
	if err := r.appendGroundImages(&pass, GroundImageSplat, vp); err != nil {
		return pass, stats, err
	}
	// R84：模型事件动态UBR与SPL/FPT紧随静态ubersplat，仍在shade之下。
	if err := r.appendGroundSplats(&pass, page, vp); err != nil {
		return pass, stats, err
	}
	if s.shade.source.ShadowEnabled {
		for i, chunk := range s.chunks {
			if s.terrainMaterials != nil && !r.terrainResident(i) || s.terrainMaterials == nil && !visible(chunk.box, vp) {
				continue
			}
			if chunk.shadeCount == 0 {
				continue
			}
			pipeline := v.pipelines[pipelineKey{shade: true, blend: BlendAlpha}]
			key := s.shade.keys[i]
			binding, err := r.binding(v, pipeline, [4]AssetKey{key, key, key, key}, s.textures)
			if err != nil {
				return pass, stats, err
			}
			var offset uint32
			pass.Push, offset = appendPush(pass.Push, r.terrainLightWorld(i), [4]float32{1, 1, 1, 1}, 1, 4.0/255, false, false)
			pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: chunk.shadeGeometry, IndexCount: chunk.shadeCount, InstanceCount: 1, PushOffset: offset, PushBytes: 96})
		}
	}
	if r.modelFrame != nil && r.modelFrame.cliff != nil && len(r.modelFrame.cliff.receivers) > 0 {
		if page == nil {
			return pass, stats, fmt.Errorf("%w：专用receiver缺冻结uniform页", ErrInvalidInput)
		}
		if err := r.appendCliffReceivers(&pass, page); err != nil {
			return pass, stats, err
		}
	}
	// type0对象影子在地表各层之后、模型／水队列之前（work63 §5）。
	if err := r.appendGroundImages(&pass, GroundImageShadow, vp); err != nil {
		return pass, stats, err
	}
	stats.VisibleObjects = r.modelFrame.visibleObjects
	stats.CulledObjects = r.modelFrame.culledObjects
	return pass, stats, nil
}

func (r *Renderer) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	if err := r.ownerReady(); err != nil {
		return nil, err
	}
	if r.scene == nil {
		return nil, nil
	}
	if r.suspended {
		return nil, nil
	}
	if !r.TerrainScopeReady() {
		return nil, nil
	}
	ready, err := presentationDeviceReady(r.device)
	if err != nil {
		r.setPresentationPending(false)
		r.setError("capture", FrameIdentity{DocID: r.scene.docID, Scene: r.sceneID, Revision: r.scene.revision, EnvironmentRevision: r.scene.environment.Revision}, 0, err, true)
		return nil, err
	}
	if !ready || frame.Width <= 0 || frame.Height <= 0 {
		r.setPresentationPending(true)
		return nil, nil
	}
	r.setPresentationPending(false)
	if r.target == nil || frame.Width != int32(r.view.Width) || frame.Height != int32(r.view.Height) {
		err := fmt.Errorf("%w：宿主drawable与视口不同", ErrConflict)
		r.setError("capture", FrameIdentity{DocID: r.scene.docID, Scene: r.sceneID, Revision: r.scene.revision}, 0, err, false)
		return nil, err
	}
	// desired头不能把上次样本的正文重标；尚未完整Prepare时等下一owner轮。
	if !r.modelFrame.matches(r) {
		return nil, nil
	}
	if len(r.pendingRetire) > 0 {
		if err := r.retire(r.pendingRetire); err != nil {
			r.setError("capture", FrameIdentity{Scene: r.sceneID}, 0, err, true)
			return nil, err
		}
		r.pendingRetire = nil
	}
	page, err := r.acquireModelPage()
	if err != nil {
		return nil, err
	}
	ownedPage := true
	defer func() {
		if ownedPage {
			r.releaseModelPage(page)
		}
	}()
	if r.token == math.MaxUint64 {
		return nil, fmt.Errorf("帧token耗尽")
	}
	resident, err := r.preparePRE2ResidentPacket(page, r.token+1)
	if err != nil {
		r.setError("capture", FrameIdentity{DocID: r.scene.docID, Scene: r.sceneID, Revision: r.scene.revision}, 0, err, true)
		return nil, err
	}
	pass, stats, err := r.buildPass(page)
	if err != nil {
		r.setError("capture", FrameIdentity{DocID: r.scene.docID, Scene: r.sceneID, Revision: r.scene.revision}, 0, err, true)
		return nil, err
	}
	modelUploads, err := r.appendNativeModels(&pass, page)
	if err != nil {
		r.setError("capture", FrameIdentity{DocID: r.scene.docID, Scene: r.sceneID, Revision: r.scene.revision}, 0, err, true)
		return nil, err
	}
	// R89：原pass4在模型批之后画带0x200的type0（水面第二张影子）；水上动态splat同此pass（V3政策）。
	if err = r.appendWaterGroundImages(&pass); err == nil {
		err = r.appendWaterGroundSplats(&pass, page)
	}
	if err != nil {
		r.setError("capture", FrameIdentity{DocID: r.scene.docID, Scene: r.sceneID, Revision: r.scene.revision}, 0, err, true)
		return nil, err
	}
	if err = r.appendWeatherRuns(&pass, page, r.modelFrame.weather); err != nil {
		r.setError("capture", FrameIdentity{DocID: r.scene.docID, Scene: r.sceneID, Revision: r.scene.revision}, 0, err, true)
		return nil, err
	}
	// R85b：天空runs移到pass最前（原pass0在地表之前）。
	skyUploads, err := r.appendSkyRuns(&pass)
	if err != nil {
		r.setError("capture", FrameIdentity{DocID: r.scene.docID, Scene: r.sceneID, Revision: r.scene.revision}, 0, err, true)
		return nil, err
	}
	r.token++
	sample := r.modelFrame
	id := FrameIdentity{DocID: r.scene.docID, Scene: r.sceneID, Token: r.token, Revision: sample.author, View: 1, ViewEpoch: sample.viewEpoch, CameraRevision: sample.camera, EnvironmentRevision: sample.environment, SimulationRevision: sample.simulation, SampleSerial: sample.sample}
	if sample.terrain.mode == 2 {
		b := sample.terrain
		id.Order = b.order
		id.AuthorKey = b.author
		id.PaletteKey = b.palette
		id.MaterialUniverseKey = b.universe
		id.DerivedKey = b.derived
		id.ScheduleKey = b.schedule
		id.ScopeKey = b.scope
		id.CoverageKey = b.coverage
		id.RequiredAuthorOrder = b.required
		id.VisibleExecutedThroughOrder = b.visible
	}
	uploads := []rendering.SceneUpload{{Target: rendering.SceneBufferRange{Resource: r.camera, Bytes: frameUniformBytes}, Source: append([]byte(nil), sample.uniform...), Revision: id.Token}}
	uploads = append(uploads, modelUploads...)
	uploads = append(uploads, skyUploads...)
	p := rendering.SceneFramePacket{Profile: rendering.ScenePacketProfile{Domain: "v3"}, Identity: rendering.SceneFrameIdentity{Scene: id.Scene, Token: id.Token, Revision: id.Revision, View: 1, ViewEpoch: id.ViewEpoch}, Uploads: uploads, Passes: []rendering.ScenePassPacket{pass}, PresentTarget: r.target.target, Completion: r}
	if resident != nil {
		pass.Barriers = append([]rendering.SceneBarrier{pre2ResidentBarrier(rendering.SceneStageIndirect|rendering.SceneStageVertex, rendering.SceneAccessIndirectRead|rendering.SceneAccessShaderRead)}, pass.Barriers...)
		pass.AfterBarriers = append(pass.AfterBarriers, pre2ResidentBarrier(rendering.SceneStageTransfer, rendering.SceneAccessTransferRead))
		p.Passes = append(resident.passes, pass)
		p.Uploads = append(p.Uploads, resident.uploads...)
		p.Readbacks = resident.readbacks
	}
	if len(frame.Views) > 0 {
		p.View = frame.Views[0]
	}
	r.mu.Lock()
	if len(r.progress) >= 64 {
		r.mu.Unlock()
		err := fmt.Errorf("未完成冻结帧超过有界窗口")
		r.setError("capture", id, 0, err, true)
		return nil, err
	}
	f := &frameProgress{identity: id, width: r.view.Width, height: r.view.Height, image: r.target.color, receipt: Receipt{TimelineMS: sample.timeline, GlobalElapsedMS: sample.global, ModelSampleHash: sample.hash}}
	if resident != nil {
		f.residentSummary = resident.summary
	}
	if sample.pre2 != nil {
		f.receipt.PRE2SampleHash = sample.pre2.hash
	}
	if sample.ribbon != nil {
		f.receipt.RibbonSampleHash = sample.ribbon.hash
	}
	if sample.water != nil {
		f.receipt.WaterSampleHash = sample.water.hash
	}
	if sample.cliff != nil {
		f.receipt.CliffSampleHash = sample.cliff.hash
		f.receipt.TerrainDerivedHash = sample.cliff.derived
	}
	if sample.blight != nil {
		f.receipt.BlightSampleHash = sample.blight.hash
	}
	if sample.weather != nil {
		f.receipt.WeatherSampleHash = sample.weather.hash
		r.status.Weather = sample.weather.stats
		r.status.Weather.PacketToken = id.Token
		r.status.Weather.Runs = uint64(len(sample.weather.draws))
	}
	for _, name := range r.requestOrder {
		c := r.captures[name]
		if c != nil && c.result.State == CapturePending && c.token == 0 && c.request.Revision == id.Revision && c.request.CameraRevision == id.CameraRevision && c.request.EnvironmentRevision == id.EnvironmentRevision && c.request.SimulationRevision == id.SimulationRevision && id.SampleSerial > c.minimumSampleSerial {
			c.token = id.Token
			f.captures = append(f.captures, name)
		}
	}
	if len(f.captures) > 0 {
		p.ImageReadbacks = []rendering.SceneImageReadback{{Source: r.target.color, Tag: captureTag, OutputFormat: gpu_types.FormatR8g8b8a8Unorm}}
	}
	r.progress[id.Token] = f
	r.status.LastToken = id.Token
	r.status.Stats.VisibleChunks = stats.VisibleChunks
	r.status.Stats.CulledChunks = stats.CulledChunks
	r.status.Stats.VisibleObjects = stats.VisibleObjects
	r.status.Stats.CulledObjects = stats.CulledObjects
	r.mu.Unlock()
	// 捕获时先固定资源，局部编辑/resize才可退休旧Ref；无需借用可写作者正文。
	lease := &modelPageLease{renderer: r, page: page, identity: id}
	if resident != nil {
		lease.resident = resident.submission
	}
	if r.packer != nil {
		// R86：地表族小网格的虚Ref在此换成共享页几何与页内索引起点。
		if e := r.packer.translate(&p); e != nil {
			r.failFrame(id.Token, "capture", 0, e, true)
			return nil, e
		}
	}
	if r.device != nil {
		gpu, e := r.device.RetainSceneFrame(&p)
		if e != nil {
			r.failFrame(id.Token, "capture", 0, e, true)
			return nil, e
		}
		lease.gpu = gpu
	}
	r.mu.Lock()
	r.modelLeases[id.Token] = lease
	r.mu.Unlock()
	p.Lease = lease
	ownedPage = false
	return []rendering.SceneFramePacket{p}, nil
}

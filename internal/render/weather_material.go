package render

import (
	"encoding/binary"
	"fmt"
	"math"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/weather"
)

type weatherImage struct {
	ref      rendering.SceneResourceRef
	profiles uint64
}
type weatherProfile struct {
	binding  WeatherTextureBinding
	imageKey AssetKey
	image    rendering.SceneResourceRef
	count    uint64
}
type weatherCatalog struct {
	profiles map[uint64]*weatherProfile
	images   map[AssetKey]*weatherImage
	emitters map[weather.EmitterRef]bool
}

// 先登记候选纹理；调用方在同一owner中提交原运行态后使用commit交换目录。
func (r *Renderer) PrepareWeatherBindings(bindings []WeatherTextureBinding) (func([]weather.EmitterRef, []weather.EmitterRef), func(), error) {
	if err := r.ownerReady(); err != nil {
		return nil, nil, err
	}
	if r.scene == nil {
		return nil, nil, ErrNotOpen
	}
	catalog := &r.scene.weather
	if catalog.profiles == nil {
		catalog.profiles = make(map[uint64]*weatherProfile)
		catalog.images = make(map[AssetKey]*weatherImage)
		catalog.emitters = make(map[weather.EmitterRef]bool)
	}
	staged := make(map[uint64]*weatherProfile)
	images := make(map[AssetKey]*weatherImage)
	var createdRefs []rendering.SceneResourceRef
	cleanup := func() { r.pendingRetire = append(r.pendingRetire, createdRefs...); createdRefs = nil }
	limit := uint32(math.MaxUint32)
	if r.device != nil {
		limit = r.device.PhysicalDevice.Properties.Limits.MaxImageDimension2D
	}
	for _, binding := range bindings {
		if binding.ProfileID == 0 || binding.Profile == nil || binding.Profile.Info().ProfileID != binding.ProfileID || len(binding.Texture.Levels) == 0 {
			cleanup()
			return nil, nil, fmt.Errorf("%w：天气profile或原级不同", ErrInvalidInput)
		}
		if _, exists := catalog.profiles[binding.ProfileID]; exists {
			continue
		}
		if _, exists := staged[binding.ProfileID]; exists {
			cleanup()
			return nil, nil, fmt.Errorf("%w：天气profile重复", ErrConflict)
		}
		maxDimension := limit
		if binding.IsBLP {
			maxDimension = min(maxDimension, 512)
		}
		levels := binding.Texture.Levels
		base := 0
		for levels[base].Width > maxDimension || levels[base].Height > maxDimension {
			base++
			if base >= len(levels) || binding.IsBLP && !binding.HasMips {
				cleanup()
				return nil, nil, fmt.Errorf("%w：天气纹理缺设备所需原级", ErrUnsupported)
			}
		}
		for q := uint32(0); q < binding.RelativeQuality && (levels[base].Width > 1 || levels[base].Height > 1); q++ {
			if base+1 >= len(levels) || binding.IsBLP && !binding.HasMips {
				cleanup()
				return nil, nil, fmt.Errorf("%w：天气纹理缺质量所需原级", ErrUnsupported)
			}
			base++
		}
		levels = levels[base:]
		if binding.IsBLP && !binding.HasMips {
			levels = levels[:1]
		}
		w := newSnapshotDigest("v3/weather-texture/v1\x00")
		w.bytes(binding.Texture.Key[:])
		w.u32(binding.SourceMip + uint32(base))
		w.u32(14)
		for _, level := range levels {
			w.u32(level.Width)
			w.u32(level.Height)
			w.bytes(level.Pixels)
		}
		key := w.finish()
		image := catalog.images[key]
		if image == nil {
			image = images[key]
		}
		if image == nil {
			asset := binding.Texture
			asset.ModelSampler = true
			asset.NativeSamplerFlags = 14
			asset.Levels = levels
			actual, sampler, err := modelTextureOptions(asset)
			if err != nil {
				cleanup()
				return nil, nil, err
			}
			ref, err := r.resources.CreateTexture(fmt.Sprintf("v3/weather/%x", key), actual, sampler)
			if err != nil {
				cleanup()
				return nil, nil, err
			}
			image = &weatherImage{ref: ref}
			images[key] = image
			createdRefs = append(createdRefs, ref)
		}
		binding.SourceMip += uint32(base)
		binding.Texture.Levels = levels
		binding.Texture.ModelSampler = true
		binding.Texture.NativeSamplerFlags = 14
		staged[binding.ProfileID] = &weatherProfile{binding: binding, imageKey: key, image: image.ref}
	}
	finished := false
	abort := func() {
		if !finished {
			finished = true
			cleanup()
		}
	}
	commit := func(created, retired []weather.EmitterRef) {
		if finished {
			return
		}
		finished = true
		for _, ref := range created {
			p := catalog.profiles[ref.ProfileID]
			if p == nil {
				p = staged[ref.ProfileID]
				catalog.profiles[ref.ProfileID] = p
				image := catalog.images[p.imageKey]
				if image == nil {
					image = images[p.imageKey]
					catalog.images[p.imageKey] = image
				}
				image.profiles++
			}
			catalog.emitters[ref] = true
			p.count++
		}
		for _, ref := range retired {
			if !catalog.emitters[ref] {
				continue
			}
			delete(catalog.emitters, ref)
			p := catalog.profiles[ref.ProfileID]
			p.count--
			if p.count == 0 {
				delete(catalog.profiles, ref.ProfileID)
				image := catalog.images[p.imageKey]
				image.profiles--
				if image.profiles == 0 {
					delete(catalog.images, p.imageKey)
					r.pendingRetire = append(r.pendingRetire, image.ref)
				}
			}
		}
		for key, image := range images {
			if catalog.images[key] == nil {
				r.pendingRetire = append(r.pendingRetire, image.ref)
			}
		}
		r.mu.Lock()
		r.status.Stats.TextureAssets = uint64(len(r.scene.textures) + len(catalog.images))
		r.mu.Unlock()
		createdRefs = nil
	}
	return commit, abort, nil
}

func (r *Renderer) weatherPipeline(flags, filter uint32) (rendering.SceneResourceRef, error) {
	key := nativePipelineKey{flags, filter, mdx.PrimitiveTriangles}
	if r.target.weatherPipelines == nil {
		r.target.weatherPipelines = make(map[nativePipelineKey]rendering.SceneResourceRef)
	}
	if ref, ok := r.target.weatherPipelines[key]; ok {
		return ref, nil
	}
	vs, err := shader("pre2.vert")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	fs, err := shader("pre2.frag")
	if err != nil {
		return rendering.SceneResourceRef{}, err
	}
	settings := nativePipelineSettings(key)
	settings.Rasterization.FrontFace = gpu_enums.FrontFaceCounterClockwise
	ref, err := r.resources.CreateGraphicsPipeline(rendering.SceneGraphicsPipelineDesc{VertexSPV: vs, FragmentSPV: fs, PushBytes: 112, StandardVertex: true, Target: r.target.target, Bindings: []rendering.SceneBindingLayout{{Binding: 0, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex | rendering.SceneStageFragment}, {Binding: 1, Count: 1, Type: rendering.SceneDescriptorSampledImage, Stages: rendering.SceneStageFragment}, {Binding: 7, Count: 1, Type: rendering.SceneDescriptorStorageBuffer, Stages: rendering.SceneStageVertex}, {Binding: 8, Count: 1, Type: rendering.SceneDescriptorUniformBuffer, Stages: rendering.SceneStageVertex}}, Pipeline: settings})
	if err == nil {
		r.target.weatherPipelines[key] = ref
	}
	return ref, err
}

func (r *Renderer) appendWeatherRuns(pass *rendering.ScenePassPacket, page *modelPacketPage, frame *weatherFrame) error {
	if frame == nil {
		return nil
	}
	needed := make(map[AssetKey]bool, len(frame.draws))
	images := make(map[rendering.SceneResourceRef]bool, len(frame.draws))
	for _, draw := range frame.draws {
		needed[draw.hash] = true
		images[draw.image] = true
	}
	for key, binding := range page.weatherBindings {
		if !images[key.image] {
			if err := r.retire([]rendering.SceneResourceRef{binding}); err != nil {
				return err
			}
			delete(page.weatherBindings, key)
		}
	}
	// R86c：天气粒子每帧位置变化使draw hash全换；同PRE2按本页全部draw合成一份几何（pre2.vert不读
	// gl_VertexIndex），同一draw集合原样复用，否则整页换新。
	if err := r.packWeatherPage(page, frame, needed); err != nil {
		return err
	}
	if page.weatherBindings == nil {
		page.weatherBindings = make(map[waterBindingKey]rendering.SceneResourceRef)
	}
	for _, draw := range frame.draws {
		geometry, ok := page.weatherGeometry[draw.hash]
		if !ok {
			return ErrConflict
		}
		pipeline, err := r.weatherPipeline(draw.flags, draw.filter)
		if err != nil {
			return err
		}
		key := waterBindingKey{pipeline, draw.image}
		binding, ok := page.weatherBindings[key]
		if !ok {
			if err = r.ensureLocalLights(); err != nil {
				return err
			}
			if err = r.ensureFXView(page); err != nil {
				return err
			}
			binding, err = r.resources.CreateBindings(rendering.SceneBindingsDesc{Pipeline: pipeline, Buffers: []rendering.SceneBufferBinding{{Binding: 0, Range: rendering.SceneBufferRange{Resource: page.uniform, Bytes: frameUniformBytes}}, {Binding: 7, Range: r.localLightBinding()}, {Binding: 8, Range: rendering.SceneBufferRange{Resource: page.fxView, Bytes: fxViewUniformBytes}}}, Images: []rendering.SceneImageBinding{{Binding: 1, Image: draw.image, Layout: gpu_types.ImageLayoutShaderReadOnlyOptimal}}})
			if err != nil {
				return err
			}
			page.weatherBindings[key] = binding
		}
		offset := uint32(len(pass.Push))
		// 天气共享shader布局，但保持原cfg0=9的不受光语义；新增count/slots始终为零。
		pass.Push = append(pass.Push, make([]byte, 112)...)
		push := pass.Push[offset:]
		for i, v := range frame.projection {
			binary.LittleEndian.PutUint32(push[4*i:], math.Float32bits(v))
		}
		alpha := uint32(4)
		if draw.filter == 0 {
			alpha = 0
		} else if draw.filter == 1 {
			alpha = 192
		}
		binary.LittleEndian.PutUint32(push[64:], alpha)
		binary.LittleEndian.PutUint32(push[68:], draw.flags)
		pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: pipeline, Bindings: binding, Geometry: geometry.ref, FirstIndex: geometry.first, IndexCount: geometry.count, InstanceCount: 1, PushOffset: offset, PushBytes: 112})
	}
	return nil
}

// 整页几何共用一个Ref：集合相同即复用，否则任取一项退休整页，再按冻结draw序拼接（同hash只收一次）。
func (r *Renderer) packWeatherPage(page *modelPacketPage, frame *weatherFrame, needed map[AssetKey]bool) error {
	reuse := len(needed) == len(page.weatherGeometry)
	for key := range needed {
		if _, ok := page.weatherGeometry[key]; !ok {
			reuse = false
			break
		}
	}
	if reuse {
		return nil
	}
	for _, g := range page.weatherGeometry {
		if err := r.retire([]rendering.SceneResourceRef{g.ref}); err != nil {
			return err
		}
		break
	}
	if page.weatherGeometry == nil {
		page.weatherGeometry = make(map[AssetKey]pre2GeometryRef, len(needed))
	}
	clear(page.weatherGeometry)
	if len(needed) == 0 {
		return nil
	}
	var vertices []rendering.Vertex
	var indices []uint32
	placed := make(map[AssetKey]pre2GeometryRef, len(needed))
	for _, draw := range frame.draws {
		if _, ok := placed[draw.hash]; ok {
			continue
		}
		base := uint32(len(vertices))
		placed[draw.hash] = pre2GeometryRef{first: uint32(len(indices)), count: uint32(len(draw.indices))}
		vertices = append(vertices, draw.vertices...)
		for _, at := range draw.indices {
			indices = append(indices, base+at)
		}
	}
	ref, err := r.resources.CreateGeometry(fmt.Sprintf("v3/weather-page/%x", frame.draws[0].hash), vertices, indices)
	if err != nil {
		return err
	}
	for key, g := range placed {
		g.ref = ref
		page.weatherGeometry[key] = g
	}
	return nil
}

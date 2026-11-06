package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 独立冻结自cfb61165的model_sample.go，原字节SHA256为
// 367d5b349b4987a2640667de9dabc691af1698d868cfe9c4b6bc3bd8196b8113。
// 保原完整准备、v1摘要与发布；不调用R4 key、缓存、正文构造或v2摘要函数。
// R26仅将入队移出额外相机门；上列SHA仍指历史原件，不是适配后的文件身份。
func prepareR4ReferenceModelFrame(r *Renderer, input ModelFrameInput) (err error) {
	if err = r.ownerReady(); err != nil {
		return err
	}
	if r.scene == nil {
		return ErrNotOpen
	}
	if r.target == nil || input.DocID != r.scene.docID || input.SimulationRevision != r.modelState.SimulationRevision || input.SampleSerial == 0 || input.SampleSerial <= r.lastSampleSerial || input.Times == nil {
		return fmt.Errorf("%w：模型准备状态/采样序号/时基", ErrConflict)
	}
	// 尝试即占号，失败也不允许复用；未发布body保原身份。
	r.lastSampleSerial = input.SampleSerial
	r.mu.Lock()
	r.sampleBoundary = input.SampleSerial
	r.mu.Unlock()
	defer func() {
		if err != nil {
			r.setError("model-sample", FrameIdentity{DocID: input.DocID, Scene: r.sceneID, Revision: r.scene.revision, SimulationRevision: input.SimulationRevision, SampleSerial: input.SampleSerial}, 0, err, false)
		}
	}()
	f := &classicFrame{author: r.scene.revision, camera: r.view.Revision, environment: r.scene.environment.Revision, simulation: input.SimulationRevision, sample: input.SampleSerial, viewEpoch: r.target.epoch, timeline: input.TimelineMS, global: input.GlobalElapsedMS, uniform: r.encodeFrameUniform()}
	hash := sha256.New()
	var word [8]byte
	put := func(v uint64) { binary.LittleEndian.PutUint64(word[:], v); hash.Write(word[:]) }
	put(uint64(input.TimelineMS))
	put(uint64(input.GlobalElapsedMS))
	put(input.SimulationRevision)
	put(input.SampleSerial)
	hash.Write(f.uniform)
	vp := multiply(r.view.Projection, r.view.View)
	for _, id := range r.scene.order {
		o := r.scene.objects[id]
		if o.object.ShadowOnly {
			continue
		}
		source := r.scene.modelSources[sourceID(o.object)]
		if source == nil || o.sampler == nil {
			return fmt.Errorf("%w：实例未接入经典运行体", ErrInvalidInput)
		}
		if !r.view.NativeCamera.Present {
			return fmt.Errorf("%w：可画模型缺少同版原相机", ErrInvalidInput)
		}
		time, e := input.Times.ResolveClassicTime(id, o.object.Asset)
		if e != nil {
			return e
		}
		if time.GlobalElapsedMS != input.GlobalElapsedMS {
			return fmt.Errorf("%w：实例global域与本轮冻结输入不同", ErrConflict)
		}
		sample, e := o.sampler.Sample(mdx.ClassicSampleInput{Time: time, InstanceWorld: war3World(o.object.World), Camera: r.view.NativeCamera, Opacity: o.object.Appearance.Opacity})
		if e != nil {
			return fmt.Errorf("模型%v：%w", id, e)
		}
		if sample.Definition != source.asset.Definition.Info().Key || sample.Time != time || len(sample.Geosets) != len(source.gpu.data.Geosets) {
			return fmt.Errorf("%w：采样定义/时间/GEOS身份", ErrInvalidInput)
		}
		groups := append([]mdx.ClassicMatrix48(nil), sample.Groups...)
		for _, m := range groups {
			for _, v := range m {
				if !finite(v) {
					return fmt.Errorf("%w：采样矩阵非有限", ErrInvalidInput)
				}
			}
		}
		f.stats.SampledInstances++
		f.stats.PaletteBytes += uint64(len(groups)) * 48
		put(uint64(id.Slot))
		put(uint64(id.Generation))
		hash.Write(o.object.Asset[:])
		hash.Write(o.object.ModelSourceKey[:])
		put(uint64(uint32(time.Sequence)))
		put(uint64(uint32(time.FrameMS)))
		for _, m := range groups {
			for _, v := range m {
				put(uint64(math.Float32bits(v)))
			}
		}
		frozen := *o
		frozen.sampler = nil
		frozen.geoTokens = append([]uint32(nil), o.geoTokens...)
		frozen.descTokens = append([]uint32(nil), o.descTokens...)
		lut := r.scene.shade.objectRGB(r.scene.terrain, o.object)
		anyVisible := false
		var textureState nativeTextureState
		for i, state := range sample.Geosets {
			geo := source.gpu.data.Geosets[i]
			if state.GeosetID != geo.ID || state.GroupCount == 0 || uint64(state.FirstGroup)+uint64(state.GroupCount) > uint64(len(groups)) {
				return fmt.Errorf("%w：GEOS矩阵范围/身份", ErrInvalidInput)
			}
			box, e := classicBounds(geo, state, groups)
			if e != nil {
				return e
			}
			var material *mdx.ClassicMaterial
			for j := range source.gpu.data.Materials {
				if source.gpu.data.Materials[j].ID == geo.MaterialID {
					material = &source.gpu.data.Materials[j]
					break
				}
			}
			if material == nil {
				return fmt.Errorf("%w：原材质ID未找到", ErrInvalidInput)
			}
			g := &sampledGeoset{object: &frozen, source: source, index: i, state: state, material: *material, groups: groups[state.FirstGroup : state.FirstGroup+state.GroupCount], normalize: normalizedHint(o.object.Appearance.EffectiveScale), box: box, sourceGeo: r.scene.modelTokens.geos[source.asset.SourceKey][i]}
			if state.SkinMode != mdx.ClassicVertexGroups {
				var fallback bool
				g.normal, fallback = singleNormalMatrix(g.groups[0])
				if fallback {
					f.stats.NormalFallbackMatrices++
				}
			}
			gpuGeo := source.gpu.geosets[i]
			matrices := g.groups
			if state.SkinMode != mdx.ClassicVertexGroups {
				matrices = []mdx.ClassicMatrix48{g.normal}
			}
			for _, matrix := range matrices {
				for axis := 0; axis < 3; axis++ {
					bound := float64(0)
					for c := 0; c < 3; c++ {
						bound += math.Abs(float64(matrix[c*3+axis])) * gpuGeo.normalMax[c]
					}
					if bound > math.MaxFloat32/4 {
						return fmt.Errorf("%w：GEOS%d normal乘加超出有限f32域", ErrInvalidInput, geo.ID)
					}
				}
			}
			for _, layer := range material.Layers {
				if uint64(layer.ID) >= uint64(len(sample.Layers)) {
					return fmt.Errorf("%w：层采样范围", ErrInvalidInput)
				}
				ls := sample.Layers[layer.ID]
				if ls.LayerID != layer.ID {
					return fmt.Errorf("%w：层身份", ErrInvalidInput)
				}
				if int(layer.CoordID) >= len(geo.UVSets) {
					return fmt.Errorf("%w：UV套%d越界", ErrUnsupported, layer.CoordID)
				}
				d, e := nativeLayerDraw(source, layer, ls, state.PackedBGRA, o.object, lut, r.scene.modelTokens, &textureState, sample)
				if e != nil {
					return e
				}
				for stage, matrix := range d.matrix {
					uv := gpuGeo.uvMax[d.coord[stage]]
					for axis := 0; axis < 3; axis++ {
						bound := math.Abs(float64(matrix[axis]))*uv[0] + math.Abs(float64(matrix[3+axis]))*uv[1] + math.Abs(float64(matrix[9+axis]))
						if bound > math.MaxFloat32/4 {
							return fmt.Errorf("%w：GEOS%d TXAN乘加超出有限f32域", ErrInvalidInput, geo.ID)
						}
					}
				}
				g.layers = append(g.layers, sampledLayer{draw: d, visibility: ls.Visibility})
				put(uint64(ls.LayerID))
				put(uint64(uint32(ls.TextureID)))
				put(uint64(ls.Visibility))
				put(uint64(d.packed))
				for _, m := range d.matrix {
					for _, v := range m {
						put(uint64(math.Float32bits(v)))
					}
				}
			}
			f.geos = append(f.geos, g)
			if len(g.layers) > 0 {
				for _, layer := range g.layers {
					if layer.visibility != 0 {
						if layer.draw.descriptor[5] >= 2 && !geo.HasSortCenter {
							return fmt.Errorf("%w：透明GEOS%d缺少有限作者排序中心", ErrInvalidInput, geo.ID)
						}
						break
					}
				}
			}
			if state.Visible {
				appendNativeRecords(g, &f.q20, &f.q24, &f.stats, r.view.NativeCamera.Eye, false)
				if visible(box, vp) {
					anyVisible = true
					f.stats.VisibleGeosets++
				}
			}
		}
		if anyVisible {
			f.visibleObjects++
		} else {
			f.culledObjects++
		}
	}
	f.q20 = sorted20(f.q20)
	f.q24 = sorted24(f.q24)
	f.stats.Queue20Accepted = uint64(len(f.q20))
	f.stats.Queue24Accepted = uint64(len(f.q24))
	f.stats.Queue20Truncated = f.stats.Queue20Collected - f.stats.Queue20Accepted
	f.stats.Queue24Truncated = f.stats.Queue24Collected - f.stats.Queue24Accepted
	copy(f.hash[:], hash.Sum(nil))
	r.modelFrame = f
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status.ReadySimulationRevision = f.simulation
	r.status.ReadySampleSerial = f.sample
	r.status.Models = f.stats
	if r.status.LastError != nil && r.status.LastError.Stage == "model-sample" {
		r.status.LastError = nil
	}
	return nil
}

// 仅测试包可见的导出桥让外部真实GPU夹具明确选择未缓存旧路径，不增加产品开关。
func PrepareR4ReferenceModelFrame(r *Renderer, input ModelFrameInput) error {
	return prepareR4ReferenceModelFrame(r, input)
}

// 仅测试向当前owner注入按值Object LUT，不增加作者setter，也不撤缓存或改版本、时间。
// 外部GPU夹具必须在同一owner线程调用，并保留相同冷输入供后续恢复使用。
func SetR4TestObjectLUT(r *Renderer, docID string, revision uint64, rows [2][256][4]byte) error {
	if r == nil {
		return ErrInvalidInput
	}
	if err := r.ownerReady(); err != nil {
		return err
	}
	if r.scene == nil || r.scene.shade == nil {
		return ErrNotOpen
	}
	if docID != r.scene.docID || revision != r.scene.revision {
		return ErrConflict
	}
	r.scene.shade.source.LUT[2], r.scene.shade.source.LUT[3] = rows[0], rows[1]
	return nil
}

// 独立规范编码使用标准binary.Write，不调用产品快照/摘要编码或命中函数。
// 同时可编码冻结旧路径的正文，因此不会把新缓存的自洽误当旧语义相同。
func r4ReferenceBodyBytes(r *Renderer, geos []*sampledGeoset) []byte {
	var b bytes.Buffer
	b.WriteString("v3/instance-body/v2\x00")
	write := func(v any) {
		if e := binary.Write(&b, binary.LittleEndian, v); e != nil {
			panic(e)
		}
	}
	flag := func(v bool) {
		n := uint32(0)
		if v {
			n = 1
		}
		write(n)
	}
	list := func(v []uint32) {
		write(uint64(len(v)))
		for _, n := range v {
			write(n)
		}
	}
	g0 := geos[0]
	source := g0.source
	info := source.asset.Definition.Info()
	b.Write(info.Key[:])
	write(info.CompilerABI)
	o := g0.object.object
	b.Write(o.Asset[:])
	b.Write(o.ModelSourceKey[:])
	write(o.ID.Slot)
	write(o.ID.Generation)
	flag(o.ShadowOnly)
	b.Write(o.ShadowMask[:])
	write(o.World)
	b.Write(o.Appearance.DefinitionRGB[:])
	write(uint32(o.Appearance.Opacity))
	write(o.Appearance.EffectiveScale)
	lut := r.scene.shade.objectRGB(r.scene.terrain, o)
	b.Write(lut[:])
	write(g0.object.token)
	write(r.scene.modelTokens.models[source.asset.SourceKey])
	list(g0.object.geoTokens)
	list(g0.object.descTokens)
	list(r.scene.modelTokens.geos[source.asset.SourceKey])
	list(r.scene.modelTokens.descriptors[source.asset.SourceKey])
	write(uint64(len(source.asset.Textures)))
	for _, t := range source.asset.Textures {
		write(t.TextureID)
		b.Write(t.Texture[:])
		write(t.NativeSamplerFlags)
		b.Write(t.SourceKey[:])
		write(r.scene.modelTokens.textures[t.SourceKey])
	}
	total := 0
	for _, g := range geos {
		total += len(g.groups)
	}
	write(uint64(total))
	for _, g := range geos {
		for _, matrix := range g.groups {
			write(matrix)
		}
	}
	write(uint64(len(geos)))
	for _, g := range geos {
		write(uint32(g.index))
		write(g.state.GeosetID)
		write(uint32(g.state.SkinMode))
		write(g.state.FirstGroup)
		write(g.state.GroupCount)
		write(g.state.PackedBGRA)
		write(g.state.RawAlpha)
		flag(g.state.Visible)
		write(g.material.ID)
		write(uint32(g.material.PriorityPlane))
		write(g.material.RenderMode)
		write(g.normal)
		flag(g.normalize)
		write(g.sourceGeo)
		flag(g.box.valid)
		write(g.box.min)
		write(g.box.max)
		write(uint64(len(g.layers)))
		for _, l := range g.layers {
			d := l.draw
			write(uint32(l.visibility))
			write(d.source.ID)
			write(d.source.MaterialID)
			write(d.source.SourceLayer)
			write(d.source.FilterMode)
			write(d.source.Shading)
			write(d.source.CoordID)
			write(uint32(d.source.TextureID))
			write(uint32(d.source.TextureAnimationID))
			write(d.source.StaticAlpha)
			write(d.descriptor)
			write(d.packed)
			for _, t := range d.texture {
				b.Write(t[:])
			}
			write(d.coord)
			write(d.matrix)
		}
	}
	return b.Bytes()
}

func r4ReferenceFrameHash(r *Renderer, f *classicFrame, input ModelFrameInput) AssetKey {
	var b bytes.Buffer
	b.WriteString("v3/model-frame/v2\x00")
	write := func(v any) {
		if e := binary.Write(&b, binary.LittleEndian, v); e != nil {
			panic(e)
		}
	}
	write(uint64(len(r.scene.docID)))
	b.WriteString(r.scene.docID)
	for _, n := range [...]uint64{r.sceneID, f.author, f.camera, f.environment, f.viewEpoch, f.simulation, f.sample, uint64(f.timeline), uint64(f.global)} {
		write(n)
	}
	write(uint64(len(f.uniform)))
	b.Write(f.uniform)
	byObject := make(map[ObjectID][]*sampledGeoset)
	for _, g := range f.geos {
		byObject[g.object.object.ID] = append(byObject[g.object.object.ID], g)
	}
	count := uint64(0)
	for _, id := range r.scene.order {
		o := r.scene.objects[id]
		if o.object.ShadowOnly {
			continue
		}
		time, e := input.Times.ResolveClassicTime(id, o.object.Asset)
		if e != nil {
			panic(e)
		}
		body := sha256.Sum256(r4ReferenceBodyBytes(r, byObject[id]))
		// 无时间轨道实例只以实际正文和作者状态参与实例摘要。
		if r.scene.modelSources[sourceID(o.object)].asset.Definition.StaticPose() {
			time = mdx.ClassicTime{}
		}
		write(id.Slot)
		write(id.Generation)
		write(uint32(time.Sequence))
		write(uint32(time.FrameMS))
		write(time.GlobalElapsedMS)
		b.Write(body[:])
		count++
	}
	write(count)
	return AssetKey(sha256.Sum256(b.Bytes()))
}

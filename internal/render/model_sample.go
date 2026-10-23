package render

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

type sampledLayer struct {
	draw       classicLayerDraw
	visibility uint8
}
type sampledGeoset struct {
	object    *objectGPU
	source    *modelSourceGPU
	index     int
	state     mdx.ClassicGeosetSample
	material  mdx.ClassicMaterial
	groups    []mdx.ClassicMatrix48
	normal    mdx.ClassicMatrix48
	normalize bool
	sourceGeo uint32
	layers    []sampledLayer
	box       bounds
}
type classicFrame struct {
	author, camera, environment, simulation, sample, viewEpoch uint64
	timeline                                                   int64
	global                                                     uint32
	uniform                                                    []byte
	hash                                                       AssetKey
	geos                                                       []*sampledGeoset
	q20                                                        []modelRecord20
	q24                                                        []modelRecord24
	stats                                                      ModelFrameStats
	visibleObjects, culledObjects                              uint64
}

func (f *classicFrame) matches(r *Renderer) bool {
	return f != nil && r.scene != nil && r.target != nil && f.author == r.scene.revision && f.camera == r.view.Revision && f.environment == r.scene.environment.Revision && f.simulation == r.modelState.SimulationRevision && f.viewEpoch == r.target.epoch
}

func (r *Renderer) SetModelState(next ModelState) error {
	if err := r.ownerReady(); err != nil {
		return err
	}
	if r.scene == nil {
		return ErrNotOpen
	}
	if next.DocID != r.scene.docID || next.SimulationRevision == 0 || next.SimulationRevision < r.modelState.SimulationRevision {
		return ErrConflict
	}
	r.modelState = next
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status.DesiredSimulationRevision = next.SimulationRevision
	r.expireCapturesLocked()
	return nil
}

func (r *Renderer) PrepareModelFrame(input ModelFrameInput) (err error) {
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
			if state.Visible && visible(box, vp) {
				anyVisible = true
				f.stats.VisibleGeosets++
				appendNativeRecords(g, &f.q20, &f.q24, &f.stats, r.view.NativeCamera.Eye)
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

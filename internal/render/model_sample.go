package render

import (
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
	water                                                      *waterFrame
	cliff                                                      *cliffFrame
	blight                                                     *blightFrame
	terrain                                                    terrainBoundary
	pre2                                                       *pre2Frame
	ribbon                                                     *ribbonFrame
	weather                                                    *weatherFrame
	lights                                                     *localLightFrame
	splats                                                     *groundSplatFrame
	sky                                                        *skyFrame
}

func (f *classicFrame) matches(r *Renderer) bool {
	return f != nil && r.scene != nil && r.target != nil && f.author == r.scene.revision && f.camera == r.view.Revision && f.environment == r.scene.environment.Revision && f.simulation == r.modelState.SimulationRevision && f.viewEpoch == r.target.epoch && f.terrain == r.scene.terrainBoundary && r.TerrainScopeReady()
}

// 共同姿态已由逻辑事件接纳；这里只核当前实例和帧，再同步借用正文。
func (r *Renderer) nodePoseInput(pose *mdx.NodePoseResult, f *classicFrame, source *modelSourceGPU, key derivedModelKey, ordinary bool, world [16]float32, opacity uint8, poseSerial uint64) (mdx.ClassicSampleInput, error) {
	if pose == nil || source.asset.NodePose == nil || poseSerial == 0 {
		return mdx.ClassicSampleInput{}, fmt.Errorf("%w：Game模型缺少已接纳节点姿态", ErrConflict)
	}
	i, definition := pose.Info(), source.asset.NodePose.Info()
	if !i.Published || i.Ordinary != ordinary || i.Key.DocID != r.scene.docID || i.Key.ModelInstanceID != key.id || i.Key.Generation != key.generation ||
		i.DocID != r.scene.docID || i.Revision != f.author || i.TerrainOrder != f.terrain.order || i.SimulationRevision != f.simulation || i.SampleSerial != f.sample || i.PosePublishSerial != poseSerial || i.CameraRevision != f.camera ||
		i.DefinitionKey != definition.Key || i.SourceSHA != definition.SourceSHA || i.Format != definition.Format || i.Target != definition.Target || i.NodeDomain != source.asset.NodeDomain {
		return mdx.ClassicSampleInput{}, fmt.Errorf("%w：节点姿态不是同源同实例同事件", ErrConflict)
	}
	in := pose.ClassicInput(opacity)
	expected := war3World(world)
	if !ribbonFloatBitsEqual(i.InstanceWorld[:], expected[:]) {
		return mdx.ClassicSampleInput{}, ErrTerrainScopePending
	}
	dependent := source.asset.Definition != nil && source.asset.Definition.Info().CameraDependent || source.asset.PRE2 != nil && source.asset.PRE2.Info().CameraDependent || source.asset.Ribbon != nil && source.asset.Ribbon.Info().CameraDependent
	if dependent && (i.LastPoseStamp.CameraRevision != r.view.Revision || i.Camera != r.view.NativeCamera) {
		return mdx.ClassicSampleInput{}, ErrTerrainScopePending
	}
	return in, nil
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
	if !r.TerrainScopeReady() {
		return ErrTerrainScopePending
	}
	if r.target == nil || input.DocID != r.scene.docID || input.SimulationRevision != r.modelState.SimulationRevision || input.SampleSerial == 0 || input.SampleSerial <= r.lastSampleSerial {
		return fmt.Errorf("%w：模型准备状态/采样序号/时基", ErrConflict)
	}
	// 尝试即占号；正文命中也必须是本次真实Prepare，不借旧Time或票据。
	r.lastSampleSerial = input.SampleSerial
	r.mu.Lock()
	r.sampleBoundary = input.SampleSerial
	r.mu.Unlock()
	defer func() {
		if err != nil {
			r.setError("model-sample", FrameIdentity{DocID: input.DocID, Scene: r.sceneID, Revision: r.scene.revision, SimulationRevision: input.SimulationRevision, SampleSerial: input.SampleSerial}, 0, err, false)
		}
	}()
	environment := r.scene.environment
	if r.scene.dncBindings == ([2]DNCBinding{}) {
		if input.DNC != ([2]*mdx.DNCSnapshot{}) {
			return fmt.Errorf("%w：场景未绑定DNC来源", ErrConflict)
		}
	} else {
		stamp := mdx.RibbonFrameStamp{DocID: input.DocID, Revision: r.scene.revision, TerrainOrder: r.scene.terrainBoundary.order, SimulationRevision: input.SimulationRevision, SampleSerial: input.SampleSerial, PosePublishSerial: input.PosePublishSerial, CameraRevision: r.view.Revision}
		for i, snapshot := range input.DNC {
			if snapshot == nil {
				return fmt.Errorf("%w：DNC双槽快照不完整", ErrConflict)
			}
			info := snapshot.Info()
			binding := r.scene.dncBindings[i]
			if info.DefinitionKey != binding.DefinitionKey || info.SourceSHA != binding.SourceSHA || info.Stamp != stamp || info.Time.GlobalElapsedMS != input.GlobalElapsedMS || info.EnvironmentRevision != environment.Revision || math.Float32bits(info.Hour) != math.Float32bits(environment.TimeOfDayHours) {
				return fmt.Errorf("%w：DNC槽%d不是同源同事件", ErrConflict, i)
			}
		}
		environment, err = DNCEnvironment(environment, input.DNC)
		if err != nil {
			return err
		}
		environment, err = ownEnvironment(environment)
		if err != nil {
			return err
		}
	}
	f := &classicFrame{author: r.scene.revision, camera: r.view.Revision, environment: environment.Revision, simulation: input.SimulationRevision, sample: input.SampleSerial, viewEpoch: r.target.epoch, timeline: input.TimelineMS, global: input.GlobalElapsedMS, uniform: r.encodeEnvironmentUniform(environment), terrain: r.scene.terrainBoundary}
	defer func() {
		if err != nil {
			r.returnPRE2Storage(f.pre2)
		}
	}()
	digest := newModelFrameDigest(r, f)
	vp := multiply(r.view.Projection, r.view.View)
	var pending []modelSnapshotUpdate
	// 原调用序先收水，空chunk仍占共同24B前缀；最终同一CRT排序。
	if err = r.prepareWaterFrame(input.Water, f); err != nil {
		return err
	}
	if err = r.filterScheduledWaterFrame(f); err != nil {
		return err
	}
	if err = r.prepareCliffFrame(f); err != nil {
		return err
	}
	if err = r.prepareBlightFrame(f); err != nil {
		return err
	}
	r.filterScheduledBlightFrame(f)
	if err = r.preparePRE2Frame(input, f); err != nil {
		return err
	}
	if err = r.prepareRibbonFrame(input, f); err != nil {
		return err
	}
	if err = r.prepareWeatherFrame(input.Weather, f); err != nil {
		return err
	}
	derived, tokens, err := r.prepareDerivedModels(input, f, digest)
	if err != nil {
		return err
	}
	for _, id := range r.scene.order {
		o := r.scene.objects[id]
		if o.object.ShadowOnly {
			continue
		}
		source := r.scene.modelSources[sourceID(o.object)]
		if source == nil {
			return fmt.Errorf("%w：实例未接入经典运行体", ErrInvalidInput)
		}
		var published mdx.ClassicSampleInput
		if source.asset.Ribbon != nil {
			published, err = r.objectRibbonInput(input, f, id, source)
			if err != nil {
				return err
			}
		}
		if source.asset.Definition == nil {
			if err = r.appendObjectPRE2(input, f, id, source); err != nil {
				return err
			}
			if source.asset.Ribbon != nil {
				if err = r.appendRibbonModel(f, derivedModelKey{input.RibbonObjectInstances[id], uint64(id.Generation)}, sourceID(o.object)); err != nil {
					return err
				}
			}
			continue
		}
		if o.sampler == nil || input.Times == nil && source.asset.Ribbon == nil {
			return fmt.Errorf("%w：主网格缺少经典运行体或时基", ErrInvalidInput)
		}
		if !r.view.NativeCamera.Present {
			return fmt.Errorf("%w：可画模型缺少同版原相机", ErrInvalidInput)
		}
		var time mdx.ClassicTime
		if source.asset.Ribbon != nil {
			time = published.Time
		} else {
			var e error
			time, e = input.Times.ResolveClassicTime(id, o.object.Asset)
			if e != nil {
				return e
			}
		}
		if source.asset.Ribbon == nil && time.GlobalElapsedMS != input.GlobalElapsedMS {
			return fmt.Errorf("%w：实例global域与本轮冻结输入不同", ErrConflict)
		}
		sampleInput := mdx.ClassicSampleInput{Time: time, InstanceWorld: war3World(o.object.World), Camera: r.view.NativeCamera, Opacity: o.object.Appearance.Opacity}
		if source.asset.Ribbon != nil {
			sampleInput = published
		} else if source.asset.NodeDomain == mdx.ClassicNodeGameArithmetic {
			if input.NodePoses == nil {
				return fmt.Errorf("%w：普通模型缺少节点姿态目录", ErrConflict)
			}
			pose, e := input.NodePoses.ResolveNodePoseResult(id, o.object.Asset, o.object.ModelSourceKey)
			if e != nil {
				return fmt.Errorf("模型%v节点姿态来源：%w", id, e)
			}
			sampleInput, e = r.nodePoseInput(pose, f, source, derivedModelKey{uint64(id.Slot) + 1, uint64(id.Generation)}, true, o.object.World, o.object.Appearance.Opacity, input.PosePublishSerial)
			if e != nil {
				return e
			}
			if sampleInput.Time != time {
				return fmt.Errorf("%w：普通节点姿态与冻结时基不同", ErrConflict)
			}
		}
		if source.asset.Definition.Info().ScalarDomain == mdx.ClassicScalarGame {
			if input.ScalarResults == nil {
				return fmt.Errorf("%w：普通模型缺少冻结Game标量结果", ErrConflict)
			}
			sampleInput.Scalar, err = input.ScalarResults.ResolveClassicScalarResult(id, o.object.Asset, o.object.ModelSourceKey)
			if err != nil {
				return fmt.Errorf("模型%v标量来源：%w", id, err)
			}
		}
		f.stats.SnapshotProbeCount++
		key, e := source.asset.Definition.PrepareSampleKey(sampleInput)
		if e != nil {
			return fmt.Errorf("模型%v：%w", id, e)
		}
		// 实际角点/LUT输入每次查询；别的对象或地形变化也可能改变当前源色。
		lut, e := r.scene.shade.objectRGBChecked(r.scene.terrain, o.object)
		if e != nil {
			return fmt.Errorf("模型%v：%w", id, e)
		}
		body := r.modelSnapshots.lookup(o, source, r.scene.modelTokens, lut, key)
		if body != nil {
			f.stats.ReusedSnapshots++
		} else {
			f.stats.SamplerCalls++
			sample, e := o.sampler.Sample(sampleInput)
			if e != nil {
				return fmt.Errorf("模型%v：%w", id, e)
			}
			if sample.Definition != source.asset.Definition.Info().Key || sample.Time != time || len(sample.Geosets) != len(source.gpu.data.Geosets) {
				return fmt.Errorf("%w：采样定义/时间/GEOS身份", ErrInvalidInput)
			}
			body, e = prepareModelSnapshot(o, source, r.scene.modelTokens, lut, key, sample)
			if e != nil {
				return e
			}
			f.stats.PaletteCopiedBytes += body.paletteBytes
			pending = append(pending, modelSnapshotUpdate{id: id, body: body})
		}
		f.stats.SampledInstances++
		f.stats.PaletteBytes += body.paletteBytes
		f.stats.NormalFallbackMatrices += body.normalFallbacks
		digest.instance(id, time, body.digest)
		anyVisible := false
		for _, g := range body.geos {
			f.geos = append(f.geos, g)
			if g.state.Visible {
				// 屏外GEOS仍占原队列前缀；AABB只保相机诊断，不决定入队资格。
				appendNativeRecords(g, &f.q20, &f.q24, &f.stats, r.view.NativeCamera.Eye)
				if visible(g.box, vp) {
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
		if err = r.appendObjectPRE2(input, f, id, source); err != nil {
			return err
		}
		if source.asset.Ribbon != nil {
			if err = r.appendRibbonModel(f, derivedModelKey{input.RibbonObjectInstances[id], uint64(id.Generation)}, sourceID(o.object)); err != nil {
				return err
			}
		}
	}
	// 完整光源表仍冻结；接收槽等晚资格确定后再选，不撤任何光源生产者。
	if f.lights = newLocalLightFrame(environment, input.LocalLights); f.lights != nil {
		digest.bytes([]byte("local-lights/1"))
		digest.bytes(f.lights.bytes)
	}
	if err = r.prepareGroundSplats(input.GroundSplats, f, digest); err != nil {
		return err
	}
	if err = r.prepareSkyFrame(f, environment); err != nil {
		return err
	}
	denied := r.filterDoodadDraws(input, f, digest)
	f.q20 = sorted20(f.q20)
	f.q24 = sorted24(f.q24)
	if err = r.materializePRE2Frame(f); err != nil {
		return err
	}
	if f.lights != nil {
		for _, g := range f.geos {
			if !g.object.object.DoodadVisibility || !denied[g.object.object.ID] {
				f.lights.object(g.object)
			}
		}
	}
	r.freezeFXLightSlots(input, f, derived, digest, denied)
	if err = r.finishPRE2Frame(f); err != nil {
		return err
	}
	if err = r.finishRibbonFrame(f, tokens); err != nil {
		return err
	}
	f.stats.Queue20Accepted = uint64(len(f.q20))
	f.stats.Queue24Accepted = uint64(len(f.q24))
	f.stats.Queue20Truncated = f.stats.Queue20Collected - f.stats.Queue20Accepted
	f.stats.Queue24Truncated = f.stats.Queue24Collected - f.stats.Queue24Accepted
	f.hash = digest.finish()
	r.finishWaterFrame(f)
	// 之前任何实例失败都不触缓存；现在只有无错目录操作，与整frame一起发布。
	r.modelSnapshots.commit(pending, &f.stats)
	r.scene.derived, r.scene.modelTokens = derived, tokens
	if f.water != nil {
		r.scene.water.lastPhase = append([]WaterPhaseState(nil), f.water.phase...)
	}
	previous := r.modelFrame
	r.modelFrame = f
	r.commitPRE2Storage(previous)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status.ReadySimulationRevision = f.simulation
	r.status.ReadySampleSerial = f.sample
	r.status.Models = f.stats
	r.status.PRE2 = PRE2FrameStats{}
	r.status.Ribbon = RibbonFrameStats{}
	r.status.Weather = WeatherFrameStats{}
	if f.weather != nil {
		r.status.Weather = f.weather.stats
	}
	if f.ribbon != nil {
		r.status.Ribbon = f.ribbon.stats
	}
	if f.pre2 != nil {
		r.status.PRE2 = f.pre2.stats
	}
	r.status.Water = WaterFrameStats{}
	r.status.Cliffs = f.cliff.stats
	r.status.Blight = BlightFrameStats{}
	if f.blight != nil {
		r.status.Blight = f.blight.stats
	}
	if f.water != nil {
		r.status.Water = f.water.stats
	}
	if r.status.LastError != nil && r.status.LastError.Stage == "model-sample" {
		r.status.LastError = nil
	}
	return nil
}

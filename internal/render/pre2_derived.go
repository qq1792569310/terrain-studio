package render

import (
	"fmt"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

func (r *Renderer) appendObjectPRE2(input ModelFrameInput, f *classicFrame, id ObjectID, s *modelSourceGPU) error {
	if s.asset.PRE2 == nil {
		return nil
	}
	model, ok := input.PRE2ObjectInstances[id]
	if !ok || model == 0 {
		return fmt.Errorf("%w：普通模型缺少PRE2稳定实例关联", ErrConflict)
	}
	return r.appendPRE2Model(f, model, uint64(id.Generation), sourceID(r.scene.objects[id].object))
}

// 派生模型保独立目录，不写作者对象/slot；仅借现网格采样和原队列实现。
func (r *Renderer) prepareDerivedModels(input ModelFrameInput, f *classicFrame, digest *modelFrameDigest) (map[derivedModelKey]*objectGPU, modelTokens, error) {
	if uint64(len(input.DerivedModels)) > pre2RenderByteLimit/(uint64(unsafe.Sizeof(objectGPU{}))+1024) {
		return nil, modelTokens{}, fmt.Errorf("%w：派生模型完整目录超过预算", ErrUnsupported)
	}
	next := make(map[derivedModelKey]*objectGPU, len(input.DerivedModels))
	tokens := r.scene.modelTokens.clone()
	var previous uint32
	for i, d := range input.DerivedModels {
		key := derivedModelKey{d.ModelInstanceID, d.Generation}
		if key.id == 0 || key.generation == 0 || (i > 0 && d.DrawOrdinal <= previous) {
			return nil, modelTokens{}, fmt.Errorf("%w：派生模型身份/原提交序", ErrConflict)
		}
		previous = d.DrawOrdinal
		if _, ok := next[key]; ok {
			return nil, modelTokens{}, fmt.Errorf("%w：重复派生模型", ErrConflict)
		}
		source := r.scene.modelSources[modelSourceID{d.Asset, d.SourceKey}]
		if source == nil {
			return nil, modelTokens{}, fmt.Errorf("%w：派生模型资源未驻留", ErrInvalidInput)
		}
		// 此私有Object只供已有mesh内核用，不登记DOO；完整身份始终由derivedModelKey携带。
		o, err := validateObject(Object{ID: ObjectID{Generation: 1}, Asset: d.Asset, ModelSourceKey: d.SourceKey, World: d.World, Appearance: d.Appearance}, r.scene.models)
		if err != nil {
			return nil, modelTokens{}, err
		}
		old := r.scene.derived[key]
		work := &sceneData{modelSources: r.scene.modelSources, modelTokens: tokens}
		if old != nil && sourceID(old.object) != sourceID(o.object) {
			return nil, modelTokens{}, fmt.Errorf("%w：同代派生模型改变来源", ErrConflict)
		}
		tokens, err = work.stageModelInstances([]plannedObjectEvent{{kind: ObjectEventAdd, before: old, after: o}})
		if err != nil {
			return nil, modelTokens{}, err
		}
		next[key] = o
		var published mdx.ClassicSampleInput
		if source.asset.Ribbon != nil {
			published, err = r.ribbonInput(d.Publication, f, key, source, d.World, d.Appearance.Opacity, input.PosePublishSerial)
			if err != nil {
				return nil, modelTokens{}, err
			}
		}
		if source.asset.Definition != nil {
			if !r.view.NativeCamera.Present {
				return nil, modelTokens{}, fmt.Errorf("%w：派生mesh时基/相机", ErrConflict)
			}
			in := mdx.ClassicSampleInput{Time: d.Time, InstanceWorld: war3World(d.World), Camera: r.view.NativeCamera, Opacity: d.Appearance.Opacity}
			if source.asset.Ribbon != nil {
				in = published
			} else if source.asset.NodeDomain == mdx.ClassicNodeGameArithmetic {
				in, err = r.nodePoseInput(d.NodePose, f, source, key, false, d.World, d.Appearance.Opacity, input.PosePublishSerial)
				if err != nil {
					return nil, modelTokens{}, err
				}
				if in.Time != d.Time {
					return nil, modelTokens{}, fmt.Errorf("%w：派生节点姿态与冻结时基不同", ErrConflict)
				}
			}
			if source.asset.Definition.Info().ScalarDomain == mdx.ClassicScalarGame {
				in.Scalar = d.ScalarResult
			}
			proof, err := source.asset.Definition.PrepareSampleKey(in)
			if err != nil {
				return nil, modelTokens{}, err
			}
			sample, err := o.sampler.Sample(in)
			if err != nil {
				return nil, modelTokens{}, err
			}
			lut, err := r.scene.shade.objectRGBChecked(r.scene.terrain, o.object)
			if err != nil {
				return nil, modelTokens{}, err
			}
			body, err := prepareModelSnapshot(o, source, tokens, lut, proof, sample)
			if err != nil {
				return nil, modelTokens{}, err
			}
			f.stats.SampledInstances++
			f.stats.SamplerCalls++
			f.stats.SnapshotProbeCount++
			f.stats.PaletteCopiedBytes += body.paletteBytes
			f.stats.PaletteBytes += body.paletteBytes
			f.stats.NormalFallbackMatrices += body.normalFallbacks
			digest.bytes([]byte("derived-model/1"))
			digest.u64(key.id)
			digest.u64(key.generation)
			digest.u32(d.DrawOrdinal)
			digest.bytes(body.digest[:])
			vp := multiply(r.view.Projection, r.view.View)
			for _, g := range body.geos {
				f.geos = append(f.geos, g)
				if g.state.Visible {
					// 派生主网格与普通GEOS共用先收集后截断；相机只更新诊断计数。
					appendNativeRecords(g, &f.q20, &f.q24, &f.stats, r.view.NativeCamera.Eye)
					if visible(g.box, vp) {
						f.stats.VisibleGeosets++
					}
				}
			}
		}
		if source.asset.PRE2 != nil {
			if err = r.appendPRE2Model(f, key.id, key.generation, modelSourceID{d.Asset, d.SourceKey}); err != nil {
				return nil, modelTokens{}, err
			}
		}
		if source.asset.Ribbon != nil {
			if err = r.appendRibbonModel(f, key, modelSourceID{d.Asset, d.SourceKey}); err != nil {
				return nil, modelTokens{}, err
			}
		}
	}
	return next, tokens, nil
}

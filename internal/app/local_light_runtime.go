package app

import (
	"sort"
	"unsafe"

	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 普通对象按slot序，随后按派生原提交序；只采样本帧可见实例，隐藏或opacity零的光源不发布。
func (d *effectDocument) sampleLocalLights(states map[render.ObjectID]scalarObjectState, derived []render.DerivedModelFrame) ([]render.LocalLight, error) {
	var out []render.LocalLight
	add := func(definition *mdx.LocalLightDefinition, pose *mdx.NodePoseResult) error {
		samples, err := definition.Sample(pose)
		if err != nil {
			return err
		}
		for _, s := range samples {
			// War3 XYZ→Kaiju XZY，与DNCEnvironment的唯一换轴同式。
			out = append(out, render.LocalLight{Point: s.Point, Vector: [3]float32{s.Vector[0], s.Vector[2], s.Vector[1]}, Diffuse: s.Diffuse, Ambient: s.Ambient, Intensity: s.Intensity, AmbientIntensity: s.AmbientIntensity})
		}
		return nil
	}
	ids := make([]render.ObjectID, 0, len(states))
	for id, state := range states {
		if d.assets[state.asset].Lights != nil && state.opacity != 0 {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool {
		if ids[i].Slot != ids[j].Slot {
			return ids[i].Slot < ids[j].Slot
		}
		return ids[i].Generation < ids[j].Generation
	})
	// prepareOrdinaryScalars已把带RIBB对象的nodeResult换成本帧publication pose。
	for _, id := range ids {
		state := states[id]
		if err := add(d.assets[state.asset].Lights, state.nodeResult); err != nil {
			return nil, err
		}
	}
	for _, model := range derived {
		asset := d.assets[playbackAsset{model.Asset, model.SourceKey}]
		if asset.Lights != nil && model.Appearance.Opacity != 0 {
			if err := add(asset.Lights, model.NodePose); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// 结果按全部可能光源上界报价；采样串行，不另持scratch。
func (d *effectDocument) localLightSampleQuote() (uint64, uint64, error) {
	var count, work uint64
	add := func(asset render.ModelAsset) error {
		if asset.Lights == nil {
			return nil
		}
		_, steps, err := asset.Lights.SampleQuote()
		if err == nil {
			count += uint64(asset.Lights.Info().LightCount)
			work, err = terrainMemoryBytes(terrainMemoryPart{1, work}, terrainMemoryPart{1, steps})
		}
		return err
	}
	for _, state := range d.scalarObjects {
		if err := add(d.assets[state.asset]); err != nil {
			return 0, 0, err
		}
	}
	for _, models := range d.chunks {
		for _, model := range models {
			if err := add(d.assets[model.asset]); err != nil {
				return 0, 0, err
			}
		}
	}
	for _, instance := range d.attachments {
		if err := add(d.assets[instance.model.asset]); err != nil {
			return 0, 0, err
		}
	}
	// R79／R84：带LITE的PREM活粒子子模型与SPN子实例同为派生光源。
	if err := d.visitDerivedChildren(true, func(m effectModel) error { return add(d.assets[m.asset]) }); err != nil {
		return 0, 0, err
	}
	bytes, err := terrainMemoryBytes(terrainMemoryPart{count, uint64(unsafe.Sizeof(mdx.LocalLightSample{})) + uint64(unsafe.Sizeof(render.LocalLight{}))})
	return bytes, work, err
}

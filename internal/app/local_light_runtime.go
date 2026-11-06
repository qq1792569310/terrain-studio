package app

import (
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 普通对象按slot序，随后按派生原提交序；只采样本帧可见实例，隐藏或opacity零的光源不发布。
func (d *effectDocument) sampleLocalLights(table scalarObjectTable, derived []render.DerivedModelFrame) ([]render.LocalLight, error) {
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
	// prepareOrdinaryScalars已把带RIBB对象的nodeResult换成本帧publication pose。
	for at, state := range table.states {
		definition := table.index.sources[table.index.slots[at].source].lights
		if definition != nil && state.opacity != 0 {
			if err := add(definition, state.nodeResult); err != nil {
				return nil, err
			}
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

// 按实际可能采样的光源累计既有工作量策略。
func (d *effectDocument) localLightSampleWork() (uint64, error) {
	var work uint64
	add := func(definition *mdx.LocalLightDefinition) error {
		if definition == nil {
			return nil
		}
		_, steps, err := definition.SampleQuote()
		if err == nil {
			work, err = modelWork(modelWorkPart{1, work}, modelWorkPart{1, steps})
		}
		return err
	}
	for at := range d.scalarObjects.states {
		index := d.scalarObjects.index
		if err := add(index.sources[index.slots[at].source].lights); err != nil {
			return 0, err
		}
	}
	for _, models := range d.chunks {
		for _, model := range models {
			if err := add(d.assets[model.asset].Lights); err != nil {
				return 0, err
			}
		}
	}
	for _, instance := range d.attachments {
		if err := add(d.assets[instance.model.asset].Lights); err != nil {
			return 0, err
		}
	}
	// R79／R84：带LITE的PREM活粒子子模型与SPN子实例同为派生光源。
	if err := d.visitDerivedChildren(true, func(m effectModel) error { return add(d.assets[m.asset].Lights) }); err != nil {
		return 0, err
	}
	return work, nil
}

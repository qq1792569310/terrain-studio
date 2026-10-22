package mdx

import "fmt"

// HasSceneLights不要求宿主GEOS，声明损坏LITE也保留可见诊断入口。
func (m *Model) HasSceneLights() bool {
	return m != nil && (m.lightDeclared || len(m.Lights) > 0)
}

// BuildSceneLightRig只验证实际灯及祖先；坏灯不撤销有效宿主网格或其它效果。
func (m *Model) BuildSceneLightRig() (*ParticleRig, error) {
	if m.lightError != nil {
		return nil, m.lightError
	}
	if m.nodeParseError != nil {
		return nil, m.nodeParseError
	}
	if len(m.Nodes) > MaxAnimationNodes {
		return nil, fmt.Errorf("LITE节点数量超出int32索引表示")
	}
	needed := make([]bool, len(m.Nodes))
	budget := animationTrackBudget{globals: m.GlobalSequences}
	rig := &ParticleRig{Nodes: m.AnimationNodes()}
	for _, light := range m.Lights {
		if light.NodeIndex < 0 || light.NodeIndex >= len(needed) {
			return nil, fmt.Errorf("LITE节点索引%d越界", light.NodeIndex)
		}
		needed[light.NodeIndex] = true
		rig.EmitterGroups = append(rig.EmitterGroups, []uint32{uint32(light.NodeIndex)})
		for _, track := range light.Tracks() {
			if err := budget.check(track); err != nil {
				return nil, err
			}
		}
	}
	indices, camera, err := m.validateNodeHierarchy(needed)
	if err != nil {
		return nil, err
	}
	rig.CameraDependent = camera
	for _, index := range indices {
		node := m.Nodes[index]
		for _, track := range []*Track{node.Translation, node.Rotation, node.Scaling} {
			if err := budget.check(track); err != nil {
				return nil, err
			}
		}
	}
	return rig, nil
}

func (light Light) Tracks() []*Track {
	return []*Track{light.ColorTrack, light.IntensityTrack, light.AmbientColorTrack, light.AmbientIntensityTrack,
		light.VisibilityTrack, light.AttenuationStartTrack, light.AttenuationEndTrack}
}

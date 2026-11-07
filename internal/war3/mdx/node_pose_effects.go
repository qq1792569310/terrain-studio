package mdx

func (d *NodePoseDefinition) compileEffectNodes(m *Model, attachmentRoots, premRoots, lightRoots, eventRoots []uint32) {
	if len(m.ParticleEmitters2)+len(attachmentRoots)+len(premRoots)+len(lightRoots)+len(eventRoots) == 0 {
		return
	}
	slots := make([]int, len(m.Nodes))
	for _, emitter := range m.ParticleEmitters2 {
		slots[emitter.NodeIndex] = 1
	}
	for _, roots := range [...][]uint32{attachmentRoots, premRoots, lightRoots, eventRoots} {
		for _, root := range roots {
			slots[root] = 1
		}
	}
	// 原拓扑顺序已验证父链，倒序一次即可将效果根的标记传给全部祖先。
	count := 0
	for i := len(d.order) - 1; i >= 0; i-- {
		node := d.order[i]
		if slots[node] == 0 {
			continue
		}
		count++
		if parent := m.Nodes[node].ParentID; parent >= 0 {
			slots[parent] = 1
		}
	}
	d.effectOrder = make([]int, 0, count)
	for _, node := range d.order {
		if slots[node] != 0 {
			d.effectOrder = append(d.effectOrder, node)
			// 映射零值表示未发布，其余为紧凑槽加一。
			slots[node] = len(d.effectOrder)
		}
	}
	d.effectSlots = slots
}

func (r *NodePoseResult) nodeSlot(node uint32) int {
	if r == nil || r.definition == nil || uint64(node) >= uint64(len(r.definition.needed)) {
		return -1
	}
	if r.info.EffectsOnly {
		if r.definition.effectSlots == nil {
			return -1
		}
		return r.definition.effectSlots[node] - 1
	}
	if !r.definition.needed[node] {
		return -1
	}
	return int(node)
}

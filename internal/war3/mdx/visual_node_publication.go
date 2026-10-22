package mdx

import "fmt"

// 原774C20的视觉总数包含HELP/LITE/ATCH/BONE/CLID/PREM/PRE2/RIBB/EVTS，不发布SNEM。
// flags1映射保持source ObjectID；MATS和PIVT原数组不按文件节点顺序重新排列。
func (m *Model) publishVisualNodes() {
	m.SourceNodes = append([]Node(nil), m.Nodes...)
	count := 0
	for _, node := range m.SourceNodes {
		if visualNodeKind(node.Kind) {
			count++
		}
	}
	if count == 0 {
		m.Nodes = nil
		return
	}
	nodes := make([]Node, count)
	published := make([]bool, count)
	indices := make([]int, len(m.SourceNodes))
	for index := range indices {
		indices[index] = -1
	}
	reject := func(reason string) {
		err := fmt.Errorf("mdx: 原视觉节点注册不可用：%s；源PIVT/MATS保留，独立GEOS使用静态几何", reason)
		if m.nodeParseError == nil {
			m.nodeParseError = err
		}
		if m.skinError == nil {
			m.skinError = err
		}
		m.Warnings = append(m.Warnings, err.Error())
	}
	for encounter, node := range m.SourceNodes {
		if !visualNodeKind(node.Kind) {
			continue
		}
		id := int(node.ObjectID)
		if id < 0 || id >= count {
			reject(fmt.Sprintf("%s ObjectID%d超出原%d个视觉槽", node.Name, id, count))
			continue
		}
		if published[id] {
			reject(fmt.Sprintf("ObjectID%d重复发布", id))
			continue
		}
		nodes[id] = node
		published[id] = true
		indices[encounter] = id
	}
	for index, valid := range published {
		if !valid {
			reject(fmt.Sprintf("视觉槽%d未发布（可能引用非视觉SNEM或稀疏文本ID）", index))
		}
	}
	remap := func(index int) int {
		if index >= 0 && index < len(indices) {
			return indices[index]
		}
		return -1
	}
	for i := range m.ParticleEmitters2 {
		m.ParticleEmitters2[i].NodeIndex = remap(m.ParticleEmitters2[i].NodeIndex)
	}
	for i := range m.ParticleEmitters {
		m.ParticleEmitters[i].NodeIndex = remap(m.ParticleEmitters[i].NodeIndex)
	}
	for i := range m.RibbonEmitters {
		m.RibbonEmitters[i].NodeIndex = remap(m.RibbonEmitters[i].NodeIndex)
	}
	for i := range m.Attachments {
		m.Attachments[i].NodeIndex = remap(m.Attachments[i].NodeIndex)
	}
	for i := range m.Lights {
		m.Lights[i].NodeIndex = remap(m.Lights[i].NodeIndex)
	}
	for i := range m.Events {
		m.Events[i].NodeIndex = remap(m.Events[i].NodeIndex)
	}
	m.Nodes = nodes
}

func visualNodeKind(kind string) bool {
	switch kind {
	case "HELP", "LITE", "ATCH", "BONE", "CLID", "PREM", "PRE2", "RIBB", "EVTS":
		return true
	}
	return false
}

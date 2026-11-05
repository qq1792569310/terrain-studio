package mdx

import "fmt"

// 只在Game原生二进制源完整解析后调用；结构错误保留，不把失败的FX记录降成静态源。
func (m *Model) finishNativePivots() {
	if m.nodeParseError != nil || m.skinError != nil {
		return
	}
	staticGeoset := len(m.Geosets) != 0 && len(m.ParticleEmitters2)+len(m.RibbonEmitters)+len(m.Attachments)+len(m.ParticleEmitters)+len(m.Lights)+len(m.Events) == 0
	for _, node := range m.Nodes {
		if !visualNodeKind(node.Kind) {
			continue
		}
		if (node.Kind != "BONE" && node.Kind != "HELP") || node.Flags&0xff != 0 || node.Translation != nil || node.Rotation != nil || node.Scaling != nil {
			staticGeoset = false
			break
		}
	}
	for i := range m.Pivots {
		for axis, value := range m.Pivots[i] {
			if nativeNodeFinite(value) {
				continue
			}
			if !staticGeoset {
				m.skinError = fmt.Errorf("mdx: PIVT: 第 %d 个浮点值非有限数", i*3+axis)
				m.nodeParseError = m.skinError
				return
			}
			m.Pivots[i][axis] = 0
			m.sourcePivotsRepaired = true
		}
	}
}

package mdx

import "fmt"

// EventObject保留原名、源顺序和整数帧。文本0键与二进制0键的读取资格不同。
type EventObject struct {
	NodeIndex      int     `json:"nodeIndex"`
	SourceIndex    int     `json:"sourceIndex"`
	Name           string  `json:"name"`
	GlobalSequence int32   `json:"globalSequence"`
	Frames         []int32 `json:"frames"`
}

func (m *Model) HasEventObjects() bool { return len(m.Events) > 0 }

// ValidateEventObjects只验证共享视觉节点和全局引用；原帧顺序、重复和零文本键原样保留。
func (m *Model) ValidateEventObjects() error {
	needed := make([]bool, len(m.Nodes))
	for _, event := range m.Events {
		if event.NodeIndex < 0 || event.NodeIndex >= len(m.Nodes) {
			return fmt.Errorf("EVTS源%d节点没有可用视觉槽", event.SourceIndex)
		}
		if event.GlobalSequence < -1 || int64(event.GlobalSequence) >= int64(len(m.GlobalSequences)) {
			return fmt.Errorf("EVTS源%d全局序列%d越界", event.SourceIndex, event.GlobalSequence)
		}
		needed[event.NodeIndex] = true
	}
	_, _, err := m.validateNodeHierarchy(needed)
	return err
}

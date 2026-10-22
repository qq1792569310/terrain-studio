package mdx

import (
	"encoding/binary"
	"fmt"
	"math"
	"unsafe"
)

const (
	// 只约束实际索引位宽与数组字节的int表示，不设置查看器内容预算。
	MaxAnimationNodes        = math.MaxInt32
	MaxAnimationGroups       = math.MaxUint32
	MaxAnimationKeys         = math.MaxInt / int(unsafe.Sizeof(TrackKey{}))
	MaxAnimationGroupMembers = math.MaxInt / 4
	UnboundSkinGroup         = uint32(0xffffffff)
)

// SampleRotation exposes the shared classic quaternion sampler for live-model
// and environment-light consumers. A nil/missing track returns identity.
func (track *Track) SampleRotation(pose PreviewPose, globals []uint32) [4]float64 {
	return [4]float64(track.sampleRotation(pose, globals))
}

// AnimationNode按经典visual ObjectID注册槽派生，PIVT取原数组对应compiled槽，坐标为WC3 XYZ。
// SourceNodes/FileObjectID另保源读取事实；此数组不把SNEM补成视觉节点或重排原MATS。
type AnimationNode struct {
	ParentID    int32      `json:"parentId"`
	Flags       uint32     `json:"flags"`
	Pivot       [3]float32 `json:"pivot"`
	Translation *Track     `json:"translation,omitempty"`
	Rotation    *Track     `json:"rotation,omitempty"`
	Scaling     *Track     `json:"scaling,omitempty"`
}

type AnimationSequence struct {
	Name       string  `json:"name"`
	Start      int32   `json:"start"`
	End        int32   `json:"end"`
	NonLooping bool    `json:"nonLooping"`
	Flags      uint32  `json:"flags"`
	Rarity     float32 `json:"rarity"`
}

func (m *Model) AnimationSequences() []AnimationSequence {
	out := make([]AnimationSequence, len(m.Sequences))
	for i, sequence := range m.Sequences {
		out[i] = AnimationSequence{Name: sequence.Name, Start: int32(sequence.Start), End: int32(sequence.End), NonLooping: sequence.NonLooping, Flags: sequence.Flags, Rarity: sequence.Rarity}
	}
	return out
}

func (m *Model) AnimationNodes() []AnimationNode {
	m.bindNativeTrackWindows()
	out := make([]AnimationNode, len(m.Nodes))
	for i, node := range m.Nodes {
		out[i] = AnimationNode{ParentID: node.ParentID, Flags: node.Flags, Translation: node.Translation, Rotation: node.Rotation, Scaling: node.Scaling}
		if i < len(m.Pivots) {
			out[i].Pivot = m.Pivots[i]
		}
	}
	return out
}

// AnimationRig保留完整CPU矩阵及不可变顶点组身份；等权成员只受真实索引/数组字节表示约束。
// 不把4/8骨或旧查看器总成员预算当作作者容量。
type AnimationRig struct {
	Nodes           []AnimationNode
	Groups          [][]uint32
	VertexGroups    map[int][]uint32 // Geoset ID -> one group index per bind vertex.
	CameraDependent bool             // Needed billboard node or ancestor requires per-instance world palettes.
}

type animationTrackBudget struct {
	globals []uint32
	keys    int
}

func (b *animationTrackBudget) check(track *Track) error {
	if track == nil {
		return nil
	}
	if len(track.Keys) > MaxAnimationKeys-b.keys {
		return fmt.Errorf("动画键帧总字节无法由int安全表示")
	}
	b.keys += len(track.Keys)
	if track.GlobalSequence < -1 || int64(track.GlobalSequence) >= int64(len(b.globals)) {
		return fmt.Errorf("动画全局序列 %d 越界", track.GlobalSequence)
	}
	return nil
}

// BuildAnimationRig validates the live skin independently of static preview
// fallbacks. Only nodes referenced by a vertex group (and their ancestors) are
// required; unrelated camera-facing particle nodes do not disable mesh motion.
func (m *Model) BuildAnimationRig() (*AnimationRig, error) {
	if m.skinError != nil {
		return nil, m.skinError
	}
	if len(m.Nodes) > MaxAnimationNodes {
		return nil, fmt.Errorf("节点数量 %d 超出int32索引表示", len(m.Nodes))
	}
	budget := animationTrackBudget{globals: m.GlobalSequences}
	checkTrack := budget.check
	for _, node := range m.Nodes {
		for _, track := range []*Track{node.Translation, node.Rotation, node.Scaling} {
			if err := checkTrack(track); err != nil {
				return nil, err
			}
		}
	}
	usedTextureAnimations := map[int32]bool{}
	for _, material := range m.Materials {
		for _, layer := range material.Layers {
			animation, err := m.TextureAnimationAt(layer.TextureAnimationID)
			if err != nil {
				return nil, err
			}
			if animation != nil && !usedTextureAnimations[layer.TextureAnimationID] {
				usedTextureAnimations[layer.TextureAnimationID] = true
				for _, track := range []*Track{animation.Translation, animation.Rotation, animation.Scaling} {
					if err := checkTrack(track); err != nil {
						return nil, err
					}
				}
			}
			for _, track := range []*Track{layer.AlphaTrack, layer.TextureTrack} {
				if err := checkTrack(track); err != nil {
					return nil, err
				}
			}
		}
	}
	for _, geo := range m.GeosetAnimations {
		for _, track := range []*Track{geo.AlphaTrack, geo.ColorTrack} {
			if err := checkTrack(track); err != nil {
				return nil, err
			}
		}
	}
	rig := &AnimationRig{Nodes: m.AnimationNodes(), VertexGroups: map[int][]uint32{}}
	groupsByMembers := map[string]uint32{}
	needed := make([]bool, len(m.Nodes))
	members := 0
	for _, geo := range m.Geosets {
		indices := make([]uint32, geo.VertexCount)
		for i := range indices {
			indices[i] = UnboundSkinGroup
		}
		if len(m.Nodes) > 0 && len(geo.VertexGroups) > 0 && len(geo.MatrixGroups) > 0 {
			mapped := map[byte]uint32{}
			if len(geo.VertexGroups) != geo.VertexCount {
				return nil, fmt.Errorf("几何体 %d 的 GNDX 数量与顶点不符", geo.ID)
			}
			for i, groupID := range geo.VertexGroups {
				if groupID == 255 || int(groupID) >= len(geo.MatrixGroups) || len(geo.MatrixGroups[groupID]) == 0 {
					continue
				}
				if index, exists := mapped[groupID]; exists {
					indices[i] = index
					continue
				}
				group := geo.MatrixGroups[groupID]
				if len(group) > MaxAnimationGroupMembers {
					return nil, fmt.Errorf("单个矩阵组成员字节无法由int安全表示")
				}
				key := make([]byte, len(group)*4)
				for n, nodeID := range group {
					if uint64(nodeID) >= uint64(len(m.Nodes)) {
						return nil, fmt.Errorf("几何体 %d 的矩阵节点 %d 越界", geo.ID, nodeID)
					}
					binary.LittleEndian.PutUint32(key[n*4:], nodeID)
					needed[nodeID] = true
				}
				index, exists := groupsByMembers[string(key)]
				if !exists {
					if len(rig.Groups) >= MaxAnimationGroups {
						return nil, fmt.Errorf("矩阵组数量超出uint32索引表示")
					}
					if len(group) > MaxAnimationGroupMembers-members {
						return nil, fmt.Errorf("矩阵组总成员字节无法由int安全表示")
					}
					members += len(group)
					index = uint32(len(rig.Groups))
					groupsByMembers[string(key)] = index
					rig.Groups = append(rig.Groups, append([]uint32(nil), group...))
				}
				indices[i] = index
				mapped[groupID] = index
			}
		}
		rig.VertexGroups[geo.ID] = indices
	}
	_, camera, err := m.validateNodeHierarchy(needed)
	if err != nil {
		return nil, err
	}
	rig.CameraDependent = camera
	return rig, nil
}

// Shared dependency validation preserves file indices while ignoring unrelated
// unsupported nodes. Callers decide which nodes' tracks count toward a rig.
func (m *Model) validateNodeHierarchy(needed []bool) ([]int, bool, error) {
	state := make([]byte, len(m.Nodes))
	cameraBranches := make([]bool, len(m.Nodes))
	var requiredNodes []int
	var cameraDependent bool
	for start, required := range needed {
		if !required {
			continue
		}
		var chain []int
		for index := start; index >= 0 && state[index] != 2; {
			if state[index] == 1 {
				return nil, false, fmt.Errorf("节点 %d 的父链成环", index)
			}
			state[index] = 1
			chain = append(chain, index)
			node := m.Nodes[index]
			if node.ParentID < -1 || int64(node.ParentID) >= int64(len(m.Nodes)) {
				return nil, false, fmt.Errorf("节点 %d 的父节点 %d 越界", index, node.ParentID)
			}
			if index >= len(m.Pivots) {
				return nil, false, fmt.Errorf("参与动画的节点 %d 缺少 PIVT", index)
			}
			if err := validateCameraFlags(node.Flags, index); err != nil {
				return nil, false, err
			}
			index = int(node.ParentID)
		}
		for k := len(chain) - 1; k >= 0; k-- {
			index := chain[k]
			node := m.Nodes[index]
			ancestorCamera := node.ParentID >= 0 && cameraBranches[node.ParentID]
			// 旧CameraDependent协议字段承载world palette资格：DNI也依赖完整实例列基。
			cameraBranches[index] = ancestorCamera || node.Flags&0xff != 0
			cameraDependent = cameraDependent || cameraBranches[index]
			state[index] = 2
			requiredNodes = append(requiredNodes, index)
		}
	}
	return requiredNodes, cameraDependent, nil
}

func (m *Model) HasAnimatedTracks() bool {
	m.bindNativeTrackWindows()
	if m.hasCameraDependentSkin() {
		return true
	}
	changes := func(track *Track) bool { return nativeCompiledKeyCount(track) > 1 }
	for _, node := range m.Nodes {
		if changes(node.Translation) || changes(node.Rotation) || changes(node.Scaling) {
			return true
		}
	}
	for _, material := range m.Materials {
		for _, layer := range material.Layers {
			if changes(layer.AlphaTrack) || changes(layer.TextureTrack) {
				return true
			}
			if animation, err := m.TextureAnimationAt(layer.TextureAnimationID); err == nil && animation != nil {
				if changes(animation.Translation) || changes(animation.Rotation) || changes(animation.Scaling) {
					return true
				}
			}
		}
	}
	for _, geo := range m.GeosetAnimations {
		if changes(geo.AlphaTrack) || changes(geo.ColorTrack) {
			return true
		}
	}
	return false
}

// 实际参与蒙皮的祖先若含Camera/DNI即需world palette；无关效果节点不会打开几何播放。
func (m *Model) hasCameraDependentSkin() bool {
	seen := make([]bool, len(m.Nodes))
	for _, geo := range m.Geosets {
		var visitedGroups [256]bool
		for _, groupID := range geo.VertexGroups {
			if groupID == 255 || int(groupID) >= len(geo.MatrixGroups) || visitedGroups[groupID] {
				continue
			}
			// Every vertex may reuse a large group. Its ancestry only needs to
			// be inspected once, rather than once per vertex/member pair.
			visitedGroups[groupID] = true
			for _, first := range geo.MatrixGroups[groupID] {
				for index := int64(first); index >= 0 && index < int64(len(m.Nodes)) && !seen[index]; index = int64(m.Nodes[index].ParentID) {
					seen[index] = true
					if m.Nodes[index].Flags&0xff != 0 {
						return true
					}
				}
			}
		}
	}
	return false
}

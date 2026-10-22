package mdx

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Node is the shared transform header, including headers of non-bone objects:
// MATS and parent IDs address the complete node table, not only BONE.
type Node struct {
	Kind                           string
	GeosetID, GeosetAnimationID    int32
	Name                           string
	ObjectID, ParentID             int32
	FileObjectID                   int32
	Flags                          uint32
	Translation, Rotation, Scaling *Track
}

// SoundEmitter保留源父链和整数轨道；经典视觉compiler不发布SNEM变换槽，也不播放音频。
type SoundEmitter struct {
	NodeIndex int
	Track     *SoundTrack
}

func parseNodes(model *Model, tag string, body []byte) error {
	for off := 0; off < len(body); {
		start, end := off, len(body)
		wrapped := tag != "BONE" && tag != "HELP" && tag != "EVTS" && tag != "CLID" && tag != "SNEM"
		if wrapped {
			if len(body)-off < 4 {
				return fmt.Errorf("mdx: %s 记录头截断", tag)
			}
			size := uint64(binary.LittleEndian.Uint32(body[off:]))
			if size < 100 || size > uint64(len(body)-off) {
				return fmt.Errorf("mdx: %s 记录长度 %d 越界", tag, size)
			}
			end = off + int(size)
			start += 4
		}
		if end-start < 96 {
			return fmt.Errorf("mdx: %s 节点头截断", tag)
		}
		size := uint64(binary.LittleEndian.Uint32(body[start:]))
		if size < 96 || size > uint64(end-start) {
			return fmt.Errorf("mdx: %s 节点长度 %d 越界", tag, size)
		}
		nodeEnd := start + int(size)
		tracks, err := parseTracks(body[start+96:nodeEnd], map[string]int{"KGTR": 3, "KGRT": 4, "KGSC": 3})
		if err != nil {
			return fmt.Errorf("mdx: %s 节点: %w", tag, err)
		}
		node := Node{Name: cString(body[start+4 : start+84]), ObjectID: int32(binary.LittleEndian.Uint32(body[start+84:])), ParentID: int32(binary.LittleEndian.Uint32(body[start+88:])), Flags: binary.LittleEndian.Uint32(body[start+92:]), Translation: tracks["KGTR"], Rotation: tracks["KGRT"], Scaling: tracks["KGSC"]}
		node.FileObjectID = node.ObjectID
		if !model.preserveObjectIDs {
			node.ObjectID = int32(len(model.Nodes))
		}
		node.Kind = tag
		node.GeosetID = -1
		node.GeosetAnimationID = -1
		if tag == "BONE" {
			if len(body)-nodeEnd < 8 {
				return fmt.Errorf("mdx: BONE 关联几何字段截断")
			}
			node.GeosetID = int32(binary.LittleEndian.Uint32(body[nodeEnd:]))
			node.GeosetAnimationID = int32(binary.LittleEndian.Uint32(body[nodeEnd+4:]))
		}
		// 81D900二进制读取覆盖文件ObjectId；文本81DC90保显式值，最终视觉注册另处理。
		model.Nodes = append(model.Nodes, node)
		off = nodeEnd
		if wrapped {
			off = end
			continue
		}
		switch tag {
		case "SNEM":
			emitter := SoundEmitter{NodeIndex: len(model.Nodes) - 1}
			if len(body)-off >= 4 && string(body[off:off+4]) == "KSEK" {
				var consumed int
				emitter.Track, consumed, err = ParseSoundTrackBytes(body[off:])
				if err != nil {
					return fmt.Errorf("mdx: SNEM节点%d: %w", emitter.NodeIndex, err)
				}
				off += consumed
			}
			model.SoundEmitters = append(model.SoundEmitters, emitter)
		case "BONE":
			off += 8
		case "EVTS":
			if len(body)-off < 12 || string(body[off:off+4]) != "KEVT" {
				return fmt.Errorf("mdx: EVTS 缺少 KEVT")
			}
			count := uint64(binary.LittleEndian.Uint32(body[off+4:]))
			// 原838740零count读入失败；文本838910允许EventTrack0{}，规范桥保留输入模式。
			if count == 0 && model.sourceReaderMode != canonicalTextSourceReader {
				return fmt.Errorf("mdx: 二进制KEVT零键被原读取器拒绝")
			}
			if count > uint64((len(body)-off-12)/4) {
				return fmt.Errorf("mdx: KEVT 数量 %d 越界", count)
			}
			event := EventObject{NodeIndex: len(model.Nodes) - 1, SourceIndex: len(model.Events), Name: node.Name,
				GlobalSequence: int32(binary.LittleEndian.Uint32(body[off+8:])), Frames: make([]int32, int(count))}
			for index := range event.Frames {
				event.Frames[index] = int32(binary.LittleEndian.Uint32(body[off+12+index*4:]))
			}
			model.Events = append(model.Events, event)
			off += 12 + int(count)*4
		case "CLID":
			if len(body)-off < 4 {
				return fmt.Errorf("mdx: CLID 类型截断")
			}
			kind := binary.LittleEndian.Uint32(body[off:])
			off += 4
			// 1.27 engine layouts; type 3 is an 8-byte plane, not a cylinder.
			if kind < 4 {
				off += [4]int{24, 20, 16, 8}[kind]
			}
		}
		if off > len(body) {
			return fmt.Errorf("mdx: %s 节点尾部截断", tag)
		}
	}
	return nil
}

type matrix [16]float64 // Column major, Warcraft XYZ (Z up).
type quaternion [4]float64

var identityMatrix = matrix{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}

func sourceQuaternion(v [4]float32) quaternion {
	// Preserve authored components, as the reference renderers do. Normalizing
	// approximate source keys/tangents visibly deforms real imported models.
	return quaternion{float64(v[0]), float64(v[1]), float64(v[2]), float64(v[3])}
}
func multiplyQuaternion(a, b quaternion) quaternion {
	return quaternion{a[3]*b[0] + a[0]*b[3] + a[1]*b[2] - a[2]*b[1], a[3]*b[1] - a[0]*b[2] + a[1]*b[3] + a[2]*b[0], a[3]*b[2] + a[0]*b[1] - a[1]*b[0] + a[2]*b[3], a[3]*b[3] - a[0]*b[0] - a[1]*b[1] - a[2]*b[2]}
}
func slerp(a, b quaternion, t float64) quaternion {
	dot := a[0]*b[0] + a[1]*b[1] + a[2]*b[2] + a[3]*b[3]
	if dot < 0 {
		for i := range b {
			b[i] = -b[i]
		}
		dot = -dot
	}
	u, v := 1-t, t
	if dot < 1-1e-6 {
		angle := math.Acos(math.Min(1, dot))
		sn := math.Sin(angle)
		u = math.Sin((1-t)*angle) / sn
		v = math.Sin(t*angle) / sn
	}
	var out quaternion
	for i := range out {
		out[i] = a[i]*u + b[i]*v
	}
	return out
}
func (track *Track) sampleRotation(pose PreviewPose, globals []uint32) quaternion {
	if track == nil {
		return quaternion{0, 0, 0, 1}
	}
	a, b, t := track.keyPair(pose, globals)
	if a == nil {
		return quaternion{0, 0, 0, 1}
	}
	qa := sourceQuaternion(a.Value)
	if b == nil || track.Interpolation == 0 {
		return qa
	}
	qb := sourceQuaternion(b.Value)
	if track.Interpolation == 1 {
		return slerp(qa, qb, t)
	}
	// Warcraft uses spherical cubic interpolation for both Hermite and Bezier
	// quaternion tracks (gl-matrix sqlerp), never component-wise cubic values.
	return slerp(slerp(qa, qb, t), slerp(sourceQuaternion(a.OutTan), sourceQuaternion(b.InTan), t), 2*t*(1-t))
}
func compose(pivot, t [3]float32, s [3]float64, q quaternion) matrix {
	x, y, z, w := q[0], q[1], q[2], q[3]
	m := identityMatrix
	m[0] = (1 - 2*y*y - 2*z*z) * float64(s[0])
	m[1] = (2*x*y + 2*w*z) * float64(s[0])
	m[2] = (2*x*z - 2*w*y) * float64(s[0])
	m[4] = (2*x*y - 2*w*z) * float64(s[1])
	m[5] = (1 - 2*x*x - 2*z*z) * float64(s[1])
	m[6] = (2*y*z + 2*w*x) * float64(s[1])
	m[8] = (2*x*z + 2*w*y) * float64(s[2])
	m[9] = (2*y*z - 2*w*x) * float64(s[2])
	m[10] = (1 - 2*x*x - 2*y*y) * float64(s[2])
	for i := 0; i < 3; i++ {
		m[12+i] = float64(t[i]) + float64(pivot[i]) - m[i]*float64(pivot[0]) - m[4+i]*float64(pivot[1]) - m[8+i]*float64(pivot[2])
	}
	return m
}
func multiplyMatrix(a, b matrix) matrix {
	var out matrix
	for c := 0; c < 4; c++ {
		for r := 0; r < 4; r++ {
			for k := 0; k < 4; k++ {
				out[c*4+r] += a[k*4+r] * b[c*4+k]
			}
		}
	}
	return out
}

// SkinGeometry samples a classic equal-weight skin without modifying bind-pose
// geometry. Camera-facing nodes retain their sampled local orientation; that
// limitation is reported, rather than pretending a static bake can billboard.
func (m *Model) SkinGeometry(pose PreviewPose) ([]Geoset, []string, error) {
	m.bindNativeTrackWindows()
	if m.skinError != nil {
		return nil, nil, m.skinError
	}
	if len(m.Nodes) == 0 {
		return m.Geosets, nil, nil
	}
	worlds, stacks := make([]matrix, len(m.Nodes)), make([][16]float64, len(m.Nodes))
	state := make([]uint8, len(m.Nodes))
	warnings := []string{}
	cameraNodes, missingPivots := 0, 0
	root, err := NativeNodeRoot([16]float64(identityMatrix))
	if err != nil {
		return nil, nil, err
	}
	context := NativeNodeContext{Root: root}
	// 静态兼容产物明确省略相机朝向，保原DNI列基运算；真实world palette由实时调用方消费。
	resolve := func(index int) error {
		chain := []int{}
		for index >= 0 && state[index] != 2 {
			if state[index] == 1 {
				return fmt.Errorf("节点 %d 的父链成环", index)
			}
			state[index] = 1
			chain = append(chain, index)
			parent := m.Nodes[index].ParentID
			if parent < -1 || int64(parent) >= int64(len(m.Nodes)) {
				return fmt.Errorf("节点 %d 的父节点 %d 越界", index, parent)
			}
			index = int(parent)
		}
		for k := len(chain) - 1; k >= 0; k-- {
			i, n := chain[k], m.Nodes[chain[k]]
			t, s, pivot := [3]float32{}, [3]float32{1, 1, 1}, [3]float32{}
			if i < len(m.Pivots) {
				pivot = m.Pivots[i]
			} else {
				missingPivots++
			}
			for _, track := range []*Track{n.Translation, n.Rotation, n.Scaling} {
				if track != nil && (track.GlobalSequence < -1 || int64(track.GlobalSequence) >= int64(len(m.GlobalSequences))) {
					return fmt.Errorf("节点 %d 的全局序列 %d 越界", i, track.GlobalSequence)
				}
			}
			if n.Translation != nil {
				t = n.Translation.Sample(pose, m.GlobalSequences, t)
			}
			if n.Scaling != nil {
				s = n.Scaling.Sample(pose, m.GlobalSequences, s)
			}
			r := n.Rotation.sampleRotation(pose, m.GlobalSequences)
			q := [4]float32{float32(r[0]), float32(r[1]), float32(r[2]), float32(r[3])}
			parent, parentPivot := [16]float64(identityMatrix), [3]float32{}
			if n.ParentID >= 0 {
				parent = stacks[n.ParentID]
				if int(n.ParentID) < len(m.Pivots) {
					parentPivot = m.Pivots[n.ParentID]
				}
			}
			stack, world, err := NativeNodeTransform(parent, pivot, parentPivot, t, s, q, n.Flags&^uint32(0xf8), context)
			if err != nil {
				return fmt.Errorf("节点 %d: %w", i, err)
			}
			stacks[i], worlds[i] = stack, matrix(world)
			if n.Flags&0xf8 != 0 {
				cameraNodes++
			}
			state[i] = 2
		}
		return nil
	}
	out := make([]Geoset, len(m.Geosets))
	copy(out, m.Geosets)
	for gi, g := range m.Geosets {
		if len(g.MatrixGroups) == 0 || len(g.VertexGroups) == 0 {
			continue
		}
		if len(g.VertexGroups) != g.VertexCount {
			return nil, nil, fmt.Errorf("几何体 %d 的 GNDX 数量与顶点不一致", g.ID)
		}
		groupMatrices := make(map[byte]matrix)
		for _, groupID := range g.VertexGroups {
			if groupID == 255 || int(groupID) >= len(g.MatrixGroups) || len(g.MatrixGroups[groupID]) == 0 {
				continue
			}
			if _, done := groupMatrices[groupID]; done {
				continue
			}
			group := g.MatrixGroups[groupID]
			var sum matrix
			for _, id := range group {
				if uint64(id) >= uint64(len(m.Nodes)) {
					return nil, nil, fmt.Errorf("几何体 %d 的节点 %d 越界", g.ID, id)
				}
				if err := resolve(int(id)); err != nil {
					return nil, nil, err
				}
				for k, v := range worlds[id] {
					sum[k] += v / float64(len(group))
				}
			}
			groupMatrices[groupID] = sum
		}
		if len(groupMatrices) == 0 {
			continue
		}
		out[gi].Vertices = append([]float32(nil), g.Vertices...)
		out[gi].Normals = append([]float32(nil), g.Normals...)
		for vi, groupID := range g.VertexGroups {
			mat, bound := groupMatrices[groupID]
			if !bound {
				continue
			}
			p := vi * 3
			x, y, z := float64(g.Vertices[p]), float64(g.Vertices[p+1]), float64(g.Vertices[p+2])
			for k := 0; k < 3; k++ {
				value := float32(mat[k]*x + mat[4+k]*y + mat[8+k]*z + mat[12+k])
				if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
					return nil, nil, fmt.Errorf("几何体 %d 蒙皮顶点超出 float32 范围", g.ID)
				}
				out[gi].Vertices[p+k] = value
			}
			n := skinNormal(mat, [3]float32{g.Normals[p], g.Normals[p+1], g.Normals[p+2]})
			copy(out[gi].Normals[p:p+3], n[:])
		}
	}
	if cameraNodes > 0 {
		warnings = append(warnings, fmt.Sprintf("%d 个参与蒙皮的公告板/相机节点保留采样方向，尚未随相机转向", cameraNodes))
	}
	if missingPivots > 0 {
		warnings = append(warnings, fmt.Sprintf("%d 个参与蒙皮的节点缺少 PIVT，使用零轴心", missingPivots))
	}
	return out, warnings, nil
}

func skinNormal(m matrix, n [3]float32) [3]float32 {
	// Inverse transpose of the blended linear transform. Cofactors also allow
	// finite normals for a flattened skin (zero scale), where inversion fails.
	a, b, c, d, e, f, g, h, i := m[0], m[4], m[8], m[1], m[5], m[9], m[2], m[6], m[10]
	// Uniform rescaling cancels during normal normalization, while avoiding
	// overflow of cofactors for finite but extreme imported transforms.
	maxComponent := 0.0
	for _, value := range []float64{a, b, c, d, e, f, g, h, i} {
		maxComponent = math.Max(maxComponent, math.Abs(value))
	}
	if maxComponent == 0 {
		return n
	}
	a /= maxComponent
	b /= maxComponent
	c /= maxComponent
	d /= maxComponent
	e /= maxComponent
	f /= maxComponent
	g /= maxComponent
	h /= maxComponent
	i /= maxComponent
	x, y, z := float64(n[0]), float64(n[1]), float64(n[2])
	v := [3]float64{(e*i-f*h)*x + (f*g-d*i)*y + (d*h-e*g)*z, (c*h-b*i)*x + (a*i-c*g)*y + (b*g-a*h)*z, (b*f-c*e)*x + (c*d-a*f)*y + (a*e-b*d)*z}
	det := a*(e*i-f*h) + b*(f*g-d*i) + c*(d*h-e*g)
	if det < 0 {
		for k := range v {
			v[k] = -v[k]
		}
	}
	length := math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
	if length < 1e-15 {
		return n
	}
	return [3]float32{float32(v[0] / length), float32(v[1] / length), float32(v[2] / length)}
}

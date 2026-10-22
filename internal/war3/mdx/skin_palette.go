package mdx

import (
	"fmt"
	"math"
)

// SkinContext保留WC3世界XYZ完整矩阵与真实Eye/Target；方向、位置都不经实例逆变换。
type SkinContext struct {
	InstanceWorld   [16]float64
	CameraDirection [3]float64
	CameraPosition  *[3]float64
	CameraTarget    *[3]float64
}

func validateCameraFlags(flags uint32, index int) error {
	// 组合资格交给原float32矩阵消费者；实际相机缺失/退化在具体节点求值时报明原因。
	return nil
}

// Original 1.27 sub_6F775D10 is an if/else chain, not independent lock bits.
func billboardKind(flags uint32) uint32 {
	for _, kind := range []uint32{8, 0x10, 0x20, 0x40} {
		if flags&kind != 0 {
			return kind
		}
	}
	return 0
}

// SampleSkinPalette按原float32节点stack/world求值并输出完整WORLD矩阵；空矩阵组保实例矩阵。
// Camera/DNI组合共享原列基消费者，不分解剪切或在发布world之后再乘InstanceWorld。
func SampleSkinPalette(nodes []AnimationNode, groups [][]uint32, pose PreviewPose, globals []uint32, context SkinContext) ([][16]float32, error) {
	if len(nodes) > MaxAnimationNodes || len(groups) > MaxAnimationGroups {
		return nil, fmt.Errorf("骨骼节点或矩阵组超出索引表示")
	}
	instance := matrix(context.InstanceWorld)
	if err := finiteSkinMatrix(instance); err != nil {
		return nil, fmt.Errorf("摆放矩阵无效: %w", err)
	}
	if instance[3] != 0 || instance[7] != 0 || instance[11] != 0 || instance[15] != 1 {
		return nil, fmt.Errorf("摆放矩阵不是仿射矩阵")
	}
	state := make([]byte, len(nodes))
	order := make([]int, 0, len(nodes))
	members := 0
	for _, group := range groups {
		if len(group) > MaxAnimationGroupMembers-members {
			return nil, fmt.Errorf("矩阵组成员总字节无法由int安全表示")
		}
		members += len(group)
		for _, first := range group {
			chain := []int{}
			for index := int64(first); index != -1; {
				if index < 0 || index >= int64(len(nodes)) {
					return nil, fmt.Errorf("采样节点/父节点 %d 越界", index)
				}
				if state[index] == 2 {
					break
				}
				if state[index] == 1 {
					return nil, fmt.Errorf("采样节点 %d 的父链成环", index)
				}
				state[index] = 1
				chain = append(chain, int(index))
				index = int64(nodes[index].ParentID)
			}
			for k := len(chain) - 1; k >= 0; k-- {
				state[chain[k]] = 2
				order = append(order, chain[k])
			}
		}
	}
	root, err := NativeNodeRoot(context.InstanceWorld)
	if err != nil {
		return nil, err
	}
	nativeContext := NativeNodeContext{Root: root, CameraDirection: context.CameraDirection, CameraPosition: context.CameraPosition, CameraTarget: context.CameraTarget}
	worlds, stacks := make([]matrix, len(nodes)), make([][16]float64, len(nodes))
	for _, index := range order {
		n := nodes[index]
		for _, track := range []*Track{n.Translation, n.Rotation, n.Scaling} {
			if track != nil && (track.GlobalSequence < -1 || int64(track.GlobalSequence) >= int64(len(globals))) {
				return nil, fmt.Errorf("节点 %d 的全局序列 %d 越界", index, track.GlobalSequence)
			}
		}
		t, s := [3]float32{}, [3]float32{1, 1, 1}
		if n.Translation != nil {
			t = n.Translation.Sample(pose, globals, t)
		}
		if n.Scaling != nil {
			s = n.Scaling.Sample(pose, globals, s)
		}
		rotation := n.Rotation.sampleRotation(pose, globals)
		q := [4]float32{float32(rotation[0]), float32(rotation[1]), float32(rotation[2]), float32(rotation[3])}
		parent, parentPivot := context.InstanceWorld, [3]float32{}
		if n.ParentID >= 0 {
			parent, parentPivot = stacks[n.ParentID], nodes[n.ParentID].Pivot
		}
		stack, world, err := NativeNodeTransform(parent, n.Pivot, parentPivot, t, s, q, n.Flags, nativeContext)
		if err != nil {
			return nil, fmt.Errorf("节点 %d: %w", index, err)
		}
		stacks[index], worlds[index] = stack, matrix(world)
	}
	palette := make([][16]float32, len(groups))
	for index, group := range groups {
		blend := matrix{}
		if len(group) == 0 {
			blend = instance
		} else {
			for _, node := range group {
				for i, v := range worlds[node] {
					blend[i] += v / float64(len(group))
				}
			}
		}
		if err := finiteSkinMatrix(blend); err != nil {
			return nil, fmt.Errorf("矩阵组 %d: %w", index, err)
		}
		for i, v := range blend {
			palette[index][i] = float32(v)
		}
	}
	return palette, nil
}

func finiteSkinMatrix(m matrix) error {
	for _, value := range m {
		if math.IsNaN(value) || math.IsInf(value, 0) || math.Abs(value) > math.MaxFloat32 {
			return fmt.Errorf("骨骼矩阵超出有限 float32 范围")
		}
	}
	return nil
}

func fullBillboardBasis(direction [3]float64) (matrix, error) {
	x, err := normalizeSkinVector([3]float64{-direction[0], -direction[1], -direction[2]}, "公告板相机方向")
	if err != nil {
		return matrix{}, err
	}
	horizontal := math.Hypot(x[0], x[1])
	if horizontal == 0 {
		return matrix{}, fmt.Errorf("公告板相机方向与世界 Z 轴平行，朝向基退化")
	}
	y := [3]float64{-x[1] / horizontal, x[0] / horizontal, 0}
	z := [3]float64{-x[2] * y[1], x[2] * y[0], x[0]*y[1] - x[1]*y[0]}
	return matrix{x[0], x[1], x[2], 0, y[0], y[1], y[2], 0, z[0], z[1], z[2], 0, 0, 0, 0, 1}, nil
}

func positiveColumnScale(m matrix) matrix {
	d := identityMatrix
	for axis := 0; axis < 3; axis++ {
		d[axis*5] = math.Hypot(math.Hypot(m[axis*4], m[axis*4+1]), m[axis*4+2])
	}
	return d
}

func normalizeSkinVector(v [3]float64, label string) ([3]float64, error) {
	for _, component := range v {
		if math.IsNaN(component) || math.IsInf(component, 0) {
			return [3]float64{}, fmt.Errorf("%s非有限", label)
		}
	}
	length := math.Hypot(math.Hypot(v[0], v[1]), v[2])
	if length == 0 || math.IsInf(length, 0) {
		return [3]float64{}, fmt.Errorf("%s退化", label)
	}
	return [3]float64{v[0] / length, v[1] / length, v[2] / length}, nil
}

func crossSkinVector(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// Original LockZ uses WORLD Z, whereas X/Y select the respective column of
// parent * localRotation. LockX intentionally has determinant -1. Retail
// divides by zero for an empty axis or parallel view; return a fallback error.
func lockedBillboardBasis(rotated matrix, direction [3]float64, kind uint32) (matrix, error) {
	camera, err := normalizeSkinVector([3]float64{-direction[0], -direction[1], -direction[2]}, "锁轴公告板相机方向")
	if err != nil {
		return matrix{}, err
	}
	var x, y, z [3]float64
	if kind == 0x40 {
		x, err = normalizeSkinVector([3]float64{camera[0], camera[1], 0}, "LockZ 相机水平投影")
		if err != nil {
			return matrix{}, err
		}
		y, z = [3]float64{-x[1], x[0], 0}, [3]float64{0, 0, 1}
	} else {
		offset := 0
		if kind == 0x20 {
			offset = 4
		}
		axis, err := normalizeSkinVector([3]float64{rotated[offset], rotated[offset+1], rotated[offset+2]}, "锁定轴")
		if err != nil {
			return matrix{}, err
		}
		cross, err := normalizeSkinVector(crossSkinVector(camera, axis), "相机与锁定轴的叉积")
		if err != nil {
			return matrix{}, err
		}
		projected := crossSkinVector(axis, cross)
		if kind == 0x10 {
			x, y, z = axis, projected, cross
		} else {
			x, y, z = projected, axis, cross
		}
	}
	return matrix{x[0], x[1], x[2], 0, y[0], y[1], y[2], 0, z[0], z[1], z[2], 0, 0, 0, 0, 1}, nil
}

// TransformSkinNormal preserves rank-two cofactors and mirrored orientation,
// matching the existing software skin path without requiring matrix inversion.
func TransformSkinNormal(world [16]float32, normal [3]float32) [3]float32 {
	var m matrix
	for i, v := range world {
		m[i] = float64(v)
	}
	return skinNormal(m, normal)
}

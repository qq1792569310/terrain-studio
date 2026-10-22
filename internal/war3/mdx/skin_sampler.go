package mdx

import "fmt"

type skinLocalPose struct {
	translation    [3]float32
	scaling        [3]float32
	rotation       [4]float32
	rotationMatrix nativeNodeMatrix
}

// SkinSampler借用不可变节点、矩阵组和全局周期，构造时只整理一次所需父先序。
// 单个采样器不能并发使用；返回palette借用到下一次Sample，错误后的工作区不可消费。
type SkinSampler struct {
	*SkinSamplingPlan
	locals  []skinLocalPose
	worlds  []nativeNodeMatrix
	stacks  []nativeNodeMatrix
	palette [][16]float32
	pose    PreviewPose
	posed   bool
}

// 编译计划只验证实际矩阵组引用的节点及祖先，固定原父先序/成员顺序，不让无关分支阻挡几何。
func NewSkinSamplingPlan(nodes []AnimationNode, groups [][]uint32, globals []uint32) (*SkinSamplingPlan, error) {
	if len(nodes) > MaxAnimationNodes || len(groups) > MaxAnimationGroups {
		return nil, fmt.Errorf("骨骼节点或矩阵组超出索引表示")
	}
	state := make([]byte, len(nodes))
	order := make([]int, 0, len(nodes))
	chain := make([]int, 0, len(nodes))
	members := 0
	for _, group := range groups {
		if len(group) > MaxAnimationGroupMembers-members {
			return nil, fmt.Errorf("矩阵组成员总字节无法由int安全表示")
		}
		members += len(group)
		for _, first := range group {
			chain = chain[:0]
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
	for _, index := range order {
		n := nodes[index]
		for _, track := range []*Track{n.Translation, n.Rotation, n.Scaling} {
			if track != nil && (track.GlobalSequence < -1 || int64(track.GlobalSequence) >= int64(len(globals))) {
				return nil, fmt.Errorf("节点 %d 的全局序列 %d 越界", index, track.GlobalSequence)
			}
		}
	}
	indices := make([]int, len(nodes))
	for i := range indices {
		indices[i] = -1
	}
	for i, index := range order {
		indices[index] = i
	}
	plan := &SkinSamplingPlan{nodes: make([]skinPlanNode, len(order)), groups: make([][]int, len(groups)), globals: append([]uint32(nil), globals...), order: order}
	for i, index := range order {
		n := nodes[index]
		entry := skinPlanNode{index: index, parent: -1, pivot: n.Pivot, flags: n.Flags, translation: n.Translation, scaling: n.Scaling, rotation: n.Rotation}
		if n.ParentID >= 0 {
			entry.parent = indices[n.ParentID]
			entry.parentPivot = nodes[n.ParentID].Pivot
		}
		plan.nodes[i] = entry
	}
	for i, group := range groups {
		plan.groups[i] = make([]int, len(group))
		for j, node := range group {
			plan.groups[i][j] = indices[node]
		}
	}
	return plan, nil
}

// Sample按原完整WORLD列基计算；同姿态局部TRS仅采一次，实例/相机变化不重读轨道。
// 调用方不能再把实例矩阵乘到返回的WORLD palette上，也不能修改借用的输出或输入。
func (sampler *SkinSampler) Sample(pose PreviewPose, context SkinContext) ([][16]float32, error) {
	instance := matrix(context.InstanceWorld)
	if err := finiteSkinMatrix(instance); err != nil {
		return nil, fmt.Errorf("摆放矩阵无效: %w", err)
	}
	if instance[3] != 0 || instance[7] != 0 || instance[11] != 0 || instance[15] != 1 {
		return nil, fmt.Errorf("摆放矩阵不是仿射矩阵")
	}
	root, err := nativeNodePrepareRoot(context.InstanceWorld)
	if err != nil {
		return nil, err
	}
	if !sampler.posed || sampler.pose != pose {
		for index := range sampler.nodes {
			n := sampler.nodes[index]
			local := &sampler.locals[index]
			local.translation = [3]float32{}
			local.scaling = [3]float32{1, 1, 1}
			if n.translation != nil {
				local.translation = n.translation.Sample(pose, sampler.globals, local.translation)
			}
			if n.scaling != nil {
				local.scaling = n.scaling.Sample(pose, sampler.globals, local.scaling)
			}
			rotation := n.rotation.sampleRotation(pose, sampler.globals)
			local.rotation = [4]float32{float32(rotation[0]), float32(rotation[1]), float32(rotation[2]), float32(rotation[3])}
			// 原四元数表达式仅随pose求一次，逐节点的输入诊断仍在原执行位置。
			local.rotationMatrix = nativeNodeQuaternion(local.rotation)
		}
		sampler.pose, sampler.posed = pose, true
	}
	nativeContext := NativeNodeContext{Root: NativeNodeRootState{Scale: root.scale, Translation: root.translation}, CameraDirection: context.CameraDirection, CameraPosition: context.CameraPosition, CameraTarget: context.CameraTarget}
	for index := range sampler.nodes {
		n, local := sampler.nodes[index], sampler.locals[index]
		parent, parentPivot := root.world, [3]float32{}
		if n.parent >= 0 {
			parent, parentPivot = sampler.stacks[n.parent], n.parentPivot
		}
		stack, world, err := nativeNodeTransformPrepared(parent, n.pivot, parentPivot, local.translation, local.scaling, local.rotation, n.flags, nativeContext, &root.basis, &local.rotationMatrix)
		if err != nil {
			return nil, fmt.Errorf("节点 %d: %w", n.index, err)
		}
		sampler.stacks[index], sampler.worlds[index] = stack, world
	}
	for index, group := range sampler.groups {
		blend := matrix{}
		if len(group) == 0 {
			blend = instance
		} else {
			// 保原成员顺序及逐成员先除后累加，不把重复成员折叠或限制为四/八骨。
			for _, node := range group {
				for i, value := range sampler.worlds[node] {
					blend[i] += float64(value) / float64(len(group))
				}
			}
		}
		if err := finiteSkinMatrix(blend); err != nil {
			return nil, fmt.Errorf("矩阵组 %d: %w", index, err)
		}
		for i, value := range blend {
			sampler.palette[index][i] = float32(value)
		}
	}
	return sampler.palette, nil
}

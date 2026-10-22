package mdx

// 计划只存实际被消费的父先序和矩阵组映射；并行时源轨道须已绑定且只读，兼容serial仍保冷绑定。
type SkinSamplingPlan struct {
	nodes   []skinPlanNode
	groups  [][]int
	globals []uint32
	order   []int
}

type skinPlanNode struct {
	index, parent                  int
	pivot, parentPivot             [3]float32
	flags                          uint32
	translation, scaling, rotation *Track
}

// 每worker或独占实例持有自己的TRS缓存、WORLD/stack与palette；不共享任何可写采样状态。
func (plan *SkinSamplingPlan) NewSampler() *SkinSampler {
	return &SkinSampler{SkinSamplingPlan: plan, locals: make([]skinLocalPose, len(plan.nodes)), worlds: make([]nativeNodeMatrix, len(plan.nodes)), stacks: make([]nativeNodeMatrix, len(plan.nodes)), palette: make([][16]float32, len(plan.groups))}
}

func NewSkinSampler(nodes []AnimationNode, groups [][]uint32, globals []uint32) (*SkinSampler, error) {
	plan, err := NewSkinSamplingPlan(nodes, groups, globals)
	if err != nil {
		return nil, err
	}
	return plan.NewSampler(), nil
}

// 未绑定global轨道的首次采样会编译并写源，只有冷阶段完成绑定后才可进入并行帧准备。
func (plan *SkinSamplingPlan) ConcurrentReadSafe() bool {
	for _, node := range plan.nodes {
		if !ConcurrentTrackReadSafe(node.translation, node.scaling, node.rotation) {
			return false
		}
	}
	return true
}

func ConcurrentTrackReadSafe(tracks ...*Track) bool {
	for _, track := range tracks {
		if track != nil && track.GlobalSequence >= 0 && !track.nativeBound {
			return false
		}
	}
	return true
}

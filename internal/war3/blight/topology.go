package blight

import "terrainstudiokaijuv3/internal/war3/cliff"

type TopologyUpdateInput struct {
	Before  cliff.GroundSnapshot
	Changes []cliff.PointChange
	Surface *cliff.TopologyPlan
	Limits  Limits
}

func topologyUpdate(s *State, in TopologyUpdateInput) (UpdateInput, updatePlan, error) {
	if s == nil || s.surface == nil || in.Surface == nil {
		return UpdateInput{}, updatePlan{}, fault(InvalidInput, "topology", "缺旧态或同笔真实表面计划")
	}
	i := in.Surface.Info()
	catalog := s.surface.TopologyCatalogKey()
	if catalog == (cliff.Key{}) || catalog != i.CatalogKey {
		return UpdateInput{}, updatePlan{}, fault(IdentityMismatch, "topology", "完整稳定目录不符")
	}
	u := cliff.UpdateInput{Before: in.Before, Next: i.Next, Changes: in.Changes, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
	if e := in.Surface.Validate(s.surface, u, catalog); e != nil {
		return UpdateInput{}, updatePlan{}, e
	}
	input := UpdateInput{Before: in.Before, Changes: in.Changes, Surface: in.Surface.Patch(), Limits: in.Limits}
	plan, e := planUpdateMode(s, input, true)
	return input, plan, e
}
func EstimateTopology(s *State, in TopologyUpdateInput) (Cost, error) {
	_, p, e := topologyUpdate(s, in)
	return p.cost, e
}
func PrepareTopology(s *State, in TopologyUpdateInput) (Patch, error) {
	u, p, e := topologyUpdate(s, in)
	if e != nil {
		return Patch{}, e
	}
	// 普通GroundCell隐藏不筛除R7原四邻mask；只消费真实完整Point和原UV核。
	return applyUpdatePlan(s, u, p, true)
}

// 冷绑定或维护最终根只换同体Surface，不重算暖WPM，也不另造Blight正文。
func RebindSurface(s *State, surface *cliff.State) *State {
	if s == nil || surface == nil {
		return nil
	}
	n := s.Clone()
	n.surface = surface.Clone()
	n.stamp = surface.Info().GroundStamp
	n.seal()
	return n
}
func DeferTopology(s *State, in UpdateInput) (Patch, error) {
	meta, e := validateUpdateMode(s, in, true)
	if e != nil {
		return Patch{}, e
	}
	n := s.Clone()
	n.surface = in.Surface.Next.Clone()
	n.stamp = in.Surface.Next.Info().GroundStamp
	var copied uint64
	n.meta, copied = n.meta.apply(meta, encodeMeta)
	n.seal()
	cost := n.cost
	cost.ExportBytes = 0
	return Patch{Next: n, Cost: cost, CopiedBytes: copied}, nil
}

// 已延期的紧凑作者页是最新值；这里只运行实际选中的resident派生块。
func Scheduled(s *State, in UpdateInput, chunks []cliff.ChunkID) (Patch, error) {
	in.Surface.Touched = append([]cliff.ChunkID(nil), chunks...)
	in.Surface.NativeVisits = append([]cliff.ChunkID(nil), chunks...)
	in.Surface.ReverseVisits = nil
	in.Surface.ChangedSurfaceCells = nil
	in.Changes = nil
	in.Before.View.Patch = nil
	plan, e := planUpdateMode(s, in, true)
	if e != nil {
		return Patch{}, e
	}
	return applyUpdatePlan(s, in, plan, true)
}

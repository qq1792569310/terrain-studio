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

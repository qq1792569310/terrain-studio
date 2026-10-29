package mdx

import (
	"math"
	"unsafe"
)

func ribAdd(a, b uint64) (uint64, bool) {
	if b > math.MaxUint64-a {
		return 0, false
	}
	return a + b, true
}
func ribMul(a, b uint64) (uint64, bool) {
	if a != 0 && b > math.MaxUint64/a {
		return 0, false
	}
	return a * b, true
}
func ribCheckBudget(b RibbonBudget, runtime, frozen, work, emitters, points uint64) error {
	if b.MaxRuntimeBytes == 0 || b.MaxSnapshotBytes == 0 || b.MaxWorkSteps == 0 || runtime > b.MaxRuntimeBytes || frozen > b.MaxSnapshotBytes || work > b.MaxWorkSteps {
		return ErrRibbonBudget
	}
	if b.MaxModels != 0 && b.MaxModels < 1 || b.MaxEmitters != 0 && emitters > b.MaxEmitters || b.MaxPointCapacity != 0 && points > b.MaxPointCapacity {
		return ErrRibbonBudget
	}
	return nil
}

// 普通节点hint与共同冻结正文随实例报价；不借属性缓存的零化合同。
func QuoteNewRibbonModel(d *RibbonDefinition) (RibbonModelQuote, error) {
	if d == nil {
		return RibbonModelQuote{}, riberr("定义为空")
	}
	q := RibbonModelQuote{DefinitionKey: d.info.Key}
	node, err := d.nodePose.Quote()
	if err != nil {
		return q, err
	}
	bytes := uint64(unsafe.Sizeof(RibbonModelState{})) + uint64(len(d.emitters))*uint64(unsafe.Sizeof((*ribbonRing)(nil))) + uint64(len(d.globals))*4 + 512
	bytes += node.StateBytes
	for _, e := range d.emitters {
		q.PointCapacity += uint64(e.public.Capacity)
		v, ok := ribMul(uint64(e.public.Capacity), uint64(unsafe.Sizeof(RibbonVertex{}))*2+4+8)
		if !ok {
			return q, ErrRibbonBudget
		}
		bytes, ok = ribAdd(bytes, v+uint64(unsafe.Sizeof(ribbonRing{})))
		if !ok {
			return q, ErrRibbonBudget
		}
	}
	q.RetainedUpper = bytes
	q.RuntimePeakUpper = bytes
	q.FrozenPeakUpper = uint64(unsafe.Sizeof(ModelPublication{})) + node.ResultBytes + 1024
	q.WorkspacePeakUpper = uint64(len(d.nodes))*128 + (24+uint64(len(d.emitters))*6)*128 + 4096 + node.StateBytes + node.WorkspacePeakUpper
	q.RuntimePeakUpper += q.WorkspacePeakUpper
	q.AdditionalPeakUpper = q.RuntimePeakUpper + q.FrozenPeakUpper + q.WorkspacePeakUpper
	q.WorkStepsUpper = q.PointCapacity*4 + uint64(len(d.nodes))*8 + 1024
	var ok bool
	q.WorkStepsUpper, ok = ribAdd(q.WorkStepsUpper, node.WorkStepsUpper)
	if !ok {
		return q, ErrRibbonBudget
	}
	return q, nil
}
func (s *RibbonModelState) QuoteNativeClone() (RibbonModelQuote, error) {
	if s == nil {
		return RibbonModelQuote{}, riberr("源模型为空")
	}
	q, err := QuoteNewRibbonModel(s.definition)
	if err != nil {
		return q, err
	}
	q.BeforeDigest = s.digest
	c := s.Cost()
	q.RuntimePeakUpper += c.OwnedBytes - s.publication.bytes()
	q.FrozenPeakUpper += s.publication.bytes()
	q.RetainedUpper = c.OwnedBytes
	q.AdditionalPeakUpper = q.RetainedUpper + q.WorkspacePeakUpper
	return q, nil
}
func (s *RibbonModelState) QuoteUpdate(maxPoseCalls uint32) (RibbonUpdateQuote, error) {
	if s == nil {
		return RibbonUpdateQuote{}, riberr("模型为空")
	}
	newq, err := QuoteNewRibbonModel(s.definition)
	if err != nil {
		return RibbonUpdateQuote{}, err
	}
	sum := func(parts ...uint64) (uint64, bool) {
		v := uint64(0)
		for _, part := range parts {
			var ok bool
			v, ok = ribAdd(v, part)
			if !ok {
				return 0, false
			}
		}
		return v, true
	}
	c := s.Cost()
	meta := ribStateMetadata(s)
	modelBytes := c.OwnedBytes - s.publication.bytes()
	copyRuntime := meta
	if maxPoseCalls > 0 {
		copyRuntime = modelBytes
	}
	work, ok := ribMul(uint64(maxPoseCalls), newq.WorkStepsUpper)
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	work, ok = sum(work, uint64(len(s.controller.globals)), 64)
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	headers, bodies := uint64(1), uint64(0)
	if maxPoseCalls > 0 {
		// 一次pose在Freeze复制header时并存两个header；第二次起另有上次pose正文。
		headers, bodies = 2, 1
		if maxPoseCalls > 1 {
			bodies = 2
		}
	}
	headerBytes, ok := ribMul(headers, uint64(unsafe.Sizeof(ModelPublication{}))+uint64(unsafe.Sizeof(NodePoseResult{})))
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	matrixBytes, ok := ribMul(uint64(len(s.definition.nodes)), uint64(unsafe.Sizeof(nativeNodeMatrix{}))*2)
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	// 当前Publish从nil append独立GLBS正文，容量按最多两倍元素数预扣。
	globalBytes, ok := ribMul(uint64(len(s.definition.globals)), uint64(unsafe.Sizeof(uint32(0)))*2)
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	poseBytes, ok := sum(matrixBytes, globalBytes, uint64(unsafe.Sizeof(nodePoseBody{})))
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	bodyBytes, ok := ribMul(bodies, poseBytes)
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	// before旧根全程保活；512沿用原元数据裕量，不用它代替并存的header或pose正文。
	pub, ok := sum(s.publication.bytes(), headerBytes, bodyBytes, 512)
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	runtime, ok := sum(modelBytes, copyRuntime, newq.WorkspacePeakUpper)
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	retained, ok := sum(copyRuntime, pub)
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	additional, ok := sum(retained, newq.WorkspacePeakUpper)
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	return RibbonUpdateQuote{BeforeDigest: s.digest, MaxPoseCalls: maxPoseCalls, RetainedUpper: retained, WorkspacePeakUpper: newq.WorkspacePeakUpper, AdditionalPeakUpper: additional, WorkStepsUpper: work, RuntimePeakUpper: runtime, FrozenPeakUpper: pub}, nil
}

// 图访问先以真实目录数界定有限workspace；物理分配按创建域登记，遍历顺序不搬账。
func RibbonRootsOwnedBytes(roots []RibbonBudgetRoot) (RibbonOwnedCost, error) {
	var cost RibbonOwnedCost
	// 宿主先按refs*128+4096预扣工作区；一次定容，不在逐点循环或途中grow。
	refs := uint64(0)
	for _, r := range roots {
		n := uint64(0)
		if r.Model != nil {
			n += 24 + uint64(len(r.Model.rings))*6
		}
		if r.Publication != nil {
			n += 12
		}
		if r.Snapshot != nil {
			n += 2 + uint64(r.Snapshot.ModelCount())*24 + uint64(r.Snapshot.EmitterCount())*6
		}
		var ok bool
		refs, ok = ribAdd(refs, n)
		if !ok || refs > uint64(math.MaxInt)/128 {
			return cost, ErrRibbonBudget
		}
	}
	seen := make(map[any]bool, int(refs))
	add := func(key any, bytes uint64, bank *uint64) error {
		if seen[key] {
			return nil
		}
		seen[key] = true
		v, ok := ribAdd(*bank, bytes)
		if !ok {
			return ErrRibbonBudget
		}
		*bank = v
		return nil
	}
	// DocID正文借同一不可变字符串时只保活一次；无论从哪个根抵达都归模型身份域。
	identity := func(value string) error {
		if len(value) == 0 {
			return nil
		}
		return add(unsafe.StringData(value), uint64(len(value)), &cost.ModelBytes)
	}
	var pub func(*ModelPublication) error
	pub = func(p *ModelPublication) error {
		if p == nil || seen[p] {
			return nil
		}
		if err := add(p, uint64(unsafe.Sizeof(*p)), &cost.PublicationBytes); err != nil {
			return err
		}
		for _, value := range []string{p.info.DocID, p.info.Key.DocID, p.info.LastPoseStamp.DocID} {
			if err := identity(value); err != nil {
				return err
			}
		}
		if cap(p.globals) > 0 {
			if err := add(unsafe.SliceData(p.globals), uint64(cap(p.globals))*4, &cost.PublicationBytes); err != nil {
				return err
			}
		}
		for _, a := range [][]nativeNodeMatrix{p.stacks, p.worlds} {
			if cap(a) > 0 {
				if err := add(unsafe.SliceData(a), uint64(cap(a))*64, &cost.PublicationBytes); err != nil {
					return err
				}
			}
		}
		if err := VisitNodePoseAllocations([]NodePoseBudgetRoot{{Result: p.nodePose}}, func(identity any, bytes uint64) error { return add(identity, bytes, &cost.PublicationBytes) }); err != nil {
			return err
		}
		return nil
	}
	var model func(*RibbonModelState) error
	model = func(s *RibbonModelState) error {
		if s == nil || seen[s] {
			return nil
		}
		if err := add(s, uint64(unsafe.Sizeof(*s)), &cost.ModelBytes); err != nil {
			return err
		}
		if err := identity(s.key.DocID); err != nil {
			return err
		}
		if err := identity(s.stamp.DocID); err != nil {
			return err
		}
		if cap(s.rings) > 0 {
			if err := add(unsafe.SliceData(s.rings), uint64(cap(s.rings))*uint64(unsafe.Sizeof((*ribbonRing)(nil))), &cost.ModelBytes); err != nil {
				return err
			}
		}
		if cap(s.controller.globals) > 0 {
			if err := add(unsafe.SliceData(s.controller.globals), uint64(cap(s.controller.globals))*4, &cost.ModelBytes); err != nil {
				return err
			}
		}
		if err := VisitNodePoseAllocations([]NodePoseBudgetRoot{{State: s.nodeHints}}, func(identity any, bytes uint64) error { return add(identity, bytes, &cost.ModelBytes) }); err != nil {
			return err
		}
		for _, r := range s.rings {
			if r == nil || seen[r] {
				continue
			}
			if err := add(r, uint64(unsafe.Sizeof(*r)), &cost.ModelBytes); err != nil {
				return err
			}
			if len(r.vertices) > 0 {
				if err := add(unsafe.SliceData(r.vertices), uint64(cap(r.vertices))*uint64(unsafe.Sizeof(RibbonVertex{})), &cost.ModelBytes); err != nil {
					return err
				}
			}
			if len(r.ages) > 0 {
				if err := add(unsafe.SliceData(r.ages), uint64(cap(r.ages))*4, &cost.ModelBytes); err != nil {
					return err
				}
			}
			if len(r.words) > 0 {
				if err := add(unsafe.SliceData(r.words), uint64(cap(r.words))*2, &cost.ModelBytes); err != nil {
					return err
				}
			}
		}
		return pub(s.publication)
	}
	for _, r := range roots {
		if err := model(r.Model); err != nil {
			return cost, err
		}
		if err := pub(r.Publication); err != nil {
			return cost, err
		}
		v := r.Snapshot
		if v == nil || seen[v] {
			continue
		}
		if err := add(v, uint64(unsafe.Sizeof(*v)), &cost.SnapshotBytes); err != nil {
			return cost, err
		}
		if err := identity(v.info.DocID); err != nil {
			return cost, err
		}
		if cap(v.models) > 0 {
			if err := add(unsafe.SliceData(v.models), uint64(cap(v.models))*uint64(unsafe.Sizeof((*RibbonModelState)(nil))), &cost.SnapshotBytes); err != nil {
				return cost, err
			}
		}
		for _, s := range v.models {
			if err := model(s); err != nil {
				return cost, err
			}
		}
	}
	var ok bool
	cost.TotalBytes, ok = ribAdd(cost.ModelBytes, cost.PublicationBytes)
	if !ok {
		return cost, ErrRibbonBudget
	}
	cost.TotalBytes, ok = ribAdd(cost.TotalBytes, cost.SnapshotBytes)
	if !ok {
		return cost, ErrRibbonBudget
	}
	return cost, nil
}

package mdx

import (
	"math"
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
func ribCheckBudget(b RibbonBudget, work, emitters, points uint64) error {
	if b.MaxWorkSteps == 0 || work > b.MaxWorkSteps {
		return ErrRibbonBudget
	}
	if b.MaxModels != 0 && b.MaxModels < 1 || b.MaxEmitters != 0 && emitters > b.MaxEmitters || b.MaxPointCapacity != 0 && points > b.MaxPointCapacity {
		return ErrRibbonBudget
	}
	return nil
}

// 保留现有条数及工作量策略，不对运行正文和冻结结果计字节。
func QuoteNewRibbonModel(d *RibbonDefinition) (RibbonModelQuote, error) {
	if d == nil {
		return RibbonModelQuote{}, riberr("定义为空")
	}
	q := RibbonModelQuote{DefinitionKey: d.info.Key}
	node, err := d.nodePose.Quote()
	if err != nil {
		return q, err
	}
	for _, e := range d.emitters {
		q.PointCapacity += uint64(e.public.Capacity)
	}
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
	work, ok := ribMul(uint64(maxPoseCalls), newq.WorkStepsUpper)
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	work, ok = ribAdd(work, uint64(len(s.controller.globals))+64)
	if !ok {
		return RibbonUpdateQuote{}, ErrRibbonBudget
	}
	return RibbonUpdateQuote{BeforeDigest: s.digest, MaxPoseCalls: maxPoseCalls, WorkStepsUpper: work}, nil
}

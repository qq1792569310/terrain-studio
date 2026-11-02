package sceneimport

import (
	"errors"
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

// CliffBudgetError只描述逻辑声明预算，绝不冒总heap或旧flight峰值上限。
type CliffBudgetError struct {
	Stage, Path         string
	Required, Remaining uint64
}

func (e *CliffBudgetError) Error() string {
	return fmt.Sprintf("崖坡预算前置拒绝：%s %s需%d，剩%d；步骤未开始", e.Stage, e.Path, e.Required, e.Remaining)
}

type cliffBudget struct {
	limit, remaining uint64
	// 冷构造期间保Native的并存信用；发布后正文归Document D/旧根并集，不再冒冷资源目录。
	nativeRootBytes  uint64
	specialRootBytes uint64
	fixedInputs      bool
	started          func(string)
	// 仅单模型冷候选借父来源表核同名漂移；接纳前断开，不进入已发布目录。
	sourceBase map[string]ResourceSource
}

func (b *cliffBudget) catalogBytes(temporary uint64) uint64 {
	return b.limit - b.remaining - b.nativeRootBytes - b.specialRootBytes - temporary
}

func newCliffBudget(limit uint64) *cliffBudget { return &cliffBudget{limit: limit, remaining: limit} }
func (b *cliffBudget) reserve(stage, path string, n uint64) error {
	if b == nil || n > b.remaining {
		var left uint64
		if b != nil {
			left = b.remaining
		}
		return &CliffBudgetError{stage, path, n, left}
	}
	b.remaining -= n
	return nil
}
func (b *cliffBudget) step(stage string) {
	if b.started != nil {
		b.started(stage)
	}
}
func (b *cliffBudget) refund(n uint64) { b.remaining += n }
func cliffAdd(a, b uint64) (uint64, error) {
	if a > math.MaxUint64-b {
		return 0, errors.New("崖坡声明加法溢出")
	}
	return a + b, nil
}
func cliffMul(a, b uint64) (uint64, error) {
	if b != 0 && a > math.MaxUint64/b {
		return 0, errors.New("崖坡声明乘法溢出")
	}
	return a * b, nil
}
func cliffArrayBytes(count, stride uint64) (uint64, error) {
	n, e := cliffMul(count, stride)
	if e == nil && n > uint64(^uint(0)>>1) {
		e = errors.New("崖坡声明不能由本机int索引")
	}
	return n, e
}
func cliffInstanceBytes(c cliff.Cost) (uint64, error) {
	n, e := cliffAdd(c.OwnedBytes, c.ExportBytes)
	if e != nil {
		return 0, e
	}
	v, e := cliffAdd(c.LayerVertexCount, c.ReceiverVertexCount)
	if e != nil {
		return 0, e
	}
	v, e = cliffAdd(v, c.NormalLineVertexCount)
	if e != nil {
		return 0, e
	}
	i, e := cliffAdd(c.IndexCount, c.ReceiverIndexCount)
	if e != nil {
		return 0, e
	}
	i, e = cliffAdd(i, c.NormalLineIndexCount)
	if e != nil {
		return 0, e
	}
	v, e = cliffMul(v, 108)
	if e != nil {
		return 0, e
	}
	i, e = cliffMul(i, 4)
	if e != nil {
		return 0, e
	}
	n, e = cliffAdd(n, v)
	if e != nil {
		return 0, e
	}
	return cliffAdd(n, i)
}
func checkCliffInstance(c cliff.Cost) error {
	n, e := cliffInstanceBytes(c)
	if e != nil {
		return e
	}
	if n > cliff.InstanceBudgetBytes {
		return &CliffBudgetError{"instance-export-gpu", "", n, cliff.InstanceBudgetBytes}
	}
	return nil
}

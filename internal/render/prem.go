package render

import (
	"fmt"
	"slices"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// PREM仅接受共享节点根的Game定义；粒子子实例由逻辑owner经DerivedModels提交。
func validatePREMAsset(a ModelAsset) error {
	if a.PREM == nil {
		if len(a.PREMModels) != 0 {
			return fmt.Errorf("%w：没有PREM定义却带粒子子模型绑定", ErrInvalidInput)
		}
		return nil
	}
	if a.NodeDomain != mdx.ClassicNodeGameArithmetic || a.NodePose == nil {
		return fmt.Errorf("%w：PREM缺少Game共同节点姿态", ErrConflict)
	}
	info, pose := a.PREM.Info(), a.NodePose.Info()
	root := a.PREM.NodePoseDefinition()
	if info.EmitterCount == 0 || info.SourceSHA != pose.SourceSHA || info.Format != pose.Format || info.Target != pose.Target || root == nil || root.Info().Key != pose.Key {
		return fmt.Errorf("%w：PREM定义与共同节点源或目标不同", ErrConflict)
	}
	for i, binding := range a.PREMModels {
		if binding.Asset == (AssetKey{}) || binding.SourceKey == (LogicalSourceKey{}) || binding.SourceOrdinal >= info.EmitterCount || i > 0 && a.PREMModels[i-1].SourceOrdinal >= binding.SourceOrdinal {
			return fmt.Errorf("%w：PREM粒子子模型绑定为空、重复或错序", ErrInvalidInput)
		}
	}
	return nil
}

// 完整冷目录核粒子子来源；同一内容身份不得指向不同有序绑定。
func validatePREMCatalog(assets []ModelAsset) error {
	if !slices.ContainsFunc(assets, func(a ModelAsset) bool { return a.PREM != nil || len(a.PREMModels) != 0 }) {
		return nil
	}
	bySource := make(map[modelSourceID]bool, len(assets))
	byAsset := make(map[AssetKey][]PREMModelBinding, len(assets))
	for _, a := range assets {
		if err := validatePREMAsset(a); err != nil {
			return err
		}
		bySource[modelSourceID{a.Key, a.SourceKey}] = true
		if old, ok := byAsset[a.Key]; ok {
			if !slices.Equal(old, a.PREMModels) {
				return fmt.Errorf("%w：同模型内容的PREM有序绑定不同", ErrConflict)
			}
		} else {
			byAsset[a.Key] = a.PREMModels
		}
	}
	for _, a := range assets {
		for _, binding := range a.PREMModels {
			if !bySource[modelSourceID{binding.Asset, binding.SourceKey}] {
				return fmt.Errorf("%w：PREM引用未登记粒子子模型来源", ErrConflict)
			}
		}
	}
	return nil
}

package mdx

import "fmt"

// ClassicTextureMatrixAction只记录调用方已经核定的stage动作，不推断GEOS/层/phase边界。
type ClassicTextureMatrixAction struct {
	Reset              bool
	Write              bool
	TextureAnimationID int32
}

// ResolveClassicTextureMatrixSources按原setter/reset顺序返回每个动作后的实际矩阵来源，-1表示单位阵。
// 未Write的层不消费自己的TXAN ID；Sphere的无效或未使用字段不能清除前层已发布的矩阵。
func ResolveClassicTextureMatrixSources(actions []ClassicTextureMatrixAction, initialSource int32) ([]int32, error) {
	if initialSource < -1 {
		return nil, fmt.Errorf("经典纹理矩阵初始来源%d无效", initialSource)
	}
	for index, action := range actions {
		if action.Write && action.TextureAnimationID < -1 {
			return nil, fmt.Errorf("经典纹理矩阵动作%d写入来源%d无效", index, action.TextureAnimationID)
		}
	}
	source := initialSource
	result := make([]int32, len(actions))
	for index, action := range actions {
		if action.Reset {
			source = -1
		}
		if action.Write {
			source = action.TextureAnimationID
		}
		result[index] = source
	}
	return result, nil
}

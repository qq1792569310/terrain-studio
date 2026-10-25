package editdoc

import (
	"fmt"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

// 原5A4EC0把128×float32(0.05)落为40CCCCCD；不是地图配置或公网强度。
const nativeNoiseStep = 6.400000095367431640625

// 原5A51F0(100)先把负半区间偏移落float32为-64，再返回扩展的j*k-64。
// 这20档与合法低14高度的后续加法均可由float64精确表示；不能先落float32。
func noiseHeight(random *kkwerand.Transaction, height float64) (float64, error) {
	value, err := random.Range(0, 20)
	if err != nil {
		return 0, fmt.Errorf("%w：Noise随机事务：%w", ErrUnsupported, err)
	}
	delta := float64(value)*nativeNoiseStep - 64
	return height + delta, nil
}

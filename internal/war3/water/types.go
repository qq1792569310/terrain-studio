// Package water 实现KKWE普通水的不可变规则和只读数学核。
// 运算环境固定为RNE、64位有效数的x87参考模型；不声称所有原机FPCW状态等效。
package water

import "errors"

var (
	ErrInvalidInput = errors.New("普通水数学输入无效")
	ErrUnsupported  = errors.New("普通水数学输入超出当前支持域")
)

// PhaseRules 保留真实资源字段；只有XY在冷编译时按cells×128归一。
type PhaseRules struct {
	Cells                       int32
	Min, Max, Rate              [3]float32
	Reverse                     [2]bool
	TextureCount, TextureOffset int32
	TextureRate                 float32
}

// PhaseState 是单个水类型自有的按值相位；身份与更新serial由调用层维护。
type PhaseState struct {
	Offset       [3]float32
	Direction    [3]int32
	TextureTime  float32
	TextureIndex int32
}

// PhaseDefinition 冷编译后只读，Advance不持有或改写任何调用方状态。
type PhaseDefinition struct {
	min, max, rate [3]float32
	reverse        [2]bool
	count, offset  int32
	textureRate    float32
}

// DepthRules 是实际配置和Water.slk四色，通道顺序为RGBA。
type DepthRules struct {
	MinDepth, MaxDepth, DeepLevel float32
	SMin, SMax, DMin, DMax        [4]uint8
}

// DepthDefinition 持有完整不可变256项表，不在查询时懒写缓存。
type DepthDefinition struct {
	min, max float32
	lut      [256][4]uint8
}

// GroundRules 的MaxHeight必须来自当前文档真实的Terrain配置。
type GroundRules struct{ MaxHeight float32 }

type GroundDeformation uint8

const (
	GroundDeformationUnknown GroundDeformation = iota
	GroundDeformationInactive
	GroundDeformationActive
)

// GroundView 只在同步调用期间借用完整原7B格点；核不保留或写入Points。
// 当前没有运行形变producer时仍须显式传Inactive，零值不代表已知无贡献。
type GroundView struct {
	Width, Height uint32
	Points        [][7]byte
	// Native非nil时是唯一运行记录来源；旧Points仅保明确dense独立调用。
	Native *NativePointView
	// Patch由调用方一次预检所有键域；核只同步借用，原点及邻点均先读overlay。
	Patch       map[uint32][7]byte
	Deformation GroundDeformation
}

func (v GroundView) PointCount() uint64 {
	if v.Native != nil {
		return uint64(v.Native.Info().PointCount)
	}
	return uint64(len(v.Points))
}
func (v GroundView) Point(index uint32) ([7]byte, error) {
	return v.Project(index, [7]byte{255, 255, 255, 255, 255, 255, 255})
}
func (v GroundView) Project(index uint32, mask [7]byte) ([7]byte, error) {
	if uint64(index) >= uint64(v.Width)*uint64(v.Height) {
		return [7]byte{}, invalid("ground点越界")
	}
	if v.Native != nil {
		i := v.Native.Info()
		if i.Width != v.Width || i.Height != v.Height || len(v.Patch) != 0 {
			return [7]byte{}, invalid("Native维度或外部overlay无效")
		}
		return v.Native.ProjectAuthor(index, mask)
	}
	if uint64(index) >= uint64(len(v.Points)) {
		return [7]byte{}, invalid("ground正文不全")
	}
	p, ok := v.Patch[index]
	if !ok {
		p = v.Points[index]
	}
	for i := range p {
		p[i] &= mask[i]
	}
	return p, nil
}

// GroundDefinition 仅持规则，不借用网格或共享可变邻域memo。
type GroundDefinition struct {
	initialMinLayer int32
	compiled        bool
}

// CornerSample 将原bounds、湿谓词和深度各自的舍入域分别发布。
type CornerSample struct {
	GroundZ, StaticZ, Depth float32
	Wet                     bool
}

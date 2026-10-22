package mdx

import (
	"fmt"
	"math"
	"strings"
)

// DNC固定采样复用已审原标量运算及倒数表，不引入V2场景/服务/运行时。
// 输入是实际配置和显式日时；全局序列仍是独立初值0，不借局部帧推进。
func (m *Model) FixedDNCPose(hour, scaled, day float32) (PreviewPose, error) {
	if m == nil || !dncFinite(hour) || !dncFinite(scaled) || !dncFinite(day) || day <= 0 || scaled < 0 {
		return PreviewPose{}, fmt.Errorf("DNC固定日时或配置无效")
	}
	numerator := dncMultiply(scaled, hour)
	seconds := float32(1)
	if math.Float32bits(numerator) != math.Float32bits(day) {
		seconds = dncMultiply(numerator, dncInverse(day))
	}
	ms := float32(seconds * 1000)
	if !dncFinite(ms) || ms < 0 || ms >= 0x80000000 {
		return PreviewPose{}, fmt.Errorf("DNC绝对seek超出int32")
	}
	pose := m.PreviewPose()
	if pose.Sequence < 0 || !strings.HasPrefix(strings.ToLower(pose.Name), "stand") || pose.End < pose.Start {
		return PreviewPose{}, fmt.Errorf("DNC缺少有效Stand动作")
	}
	seq := m.Sequences[pose.Sequence]
	duration := pose.End - pose.Start
	local := int64(int32(ms))
	if seq.NonLooping {
		local = min(local, duration)
	} else if duration > 0 {
		local %= duration
	} else {
		local = 0
	}
	pose.Frame = pose.Start + local
	pose.Elapsed = 0
	return pose, nil
}
func dncFinite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
func dncMultiply(left, right float32) float32 {
	a, b := math.Float32bits(left), math.Float32bits(right)
	sign, ea, eb, ma, mb := (a^b)&0x80000000, a&0x7f800000, b&0x7f800000, a&0x7fffff, b&0x7fffff
	var result uint32
	if ma != 0 && mb != 0 {
		hi := uint32(uint64((ma|0xff800000)<<8) * uint64((mb|0xff800000)<<8) >> 32)
		normalize, exponent := hi>>31, int32(ea+eb-0x3f800000)
		result = (sign | (uint32(exponent) + normalize<<23) | ((hi >> normalize >> 7) & 0x7fffff)) & ^uint32((exponent-0x800000)>>31)
	} else if ea != 0 && eb != 0 {
		exponent := int32(ea + eb - 0x3f800000)
		result = (sign | ma | mb | uint32(exponent)) & ^uint32((exponent-0x800000)>>31)
	}
	return math.Float32frombits(result)
}
func dncInverse(value float32) float32 {
	source := math.Float32bits(value)
	index := (source & 0x7fffff) >> 13
	start, next := dncReciprocal[index], dncReciprocal[index+1]
	fraction := source<<19 | ((source<<19 | source<<6&0x7ffff) >> 13)
	correction := uint32(uint64(fraction) * uint64(start-next) >> 32)
	base := int32(start - correction - (source & 0x7f800000) + 0x7e800000)
	guard := ^uint32(int32(start-correction-(source&0x7f800000)+0x7e000000) >> 31)
	return math.Float32frombits((uint32(base) | source&0x80000000) & guard)
}

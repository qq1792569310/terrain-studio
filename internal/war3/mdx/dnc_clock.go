package mdx

import "math"

// 对应77A370的16B槽；通知函数不作为外部DNC输入开放。
type dncClockSlot struct {
	frame int32
	state uint32
}

// CVTTSS2SI的整数indefinite也保留，不能把原转换替换为round或饱和。
func dncTruncateMS(value float32) int32 {
	if math.IsNaN(float64(value)) || value >= 0x1p31 || value < -0x1p31 {
		return math.MinInt32
	}
	return int32(value)
}

func dncPhaseMS(hour float32, config DNCCompileConfig) int32 {
	numerator := dncMultiply(config.ScaledAnimTime, hour)
	seconds := float32(1)
	if math.Float32bits(numerator) != math.Float32bits(config.DayHours) {
		seconds = dncMultiply(numerator, dncInverse(config.DayHours))
	}
	return dncTruncateMS(float32(seconds * float32(1000)))
}

// 77BE00使用signed IDIV；负整周期落到duration，不改成双模零。
func dncClockWrap(value, duration int32) int32 {
	if duration == 0 {
		return 0
	}
	if value >= 0 {
		return value % duration
	}
	return duration - (-value)%duration
}

// 77BA30先写frame再通知。false是原通知返回值，不是撤销已写frame的错误。
func dncSetClock(slot *dncClockSlot, sequence ClassicSequenceInfo, speed float32, value int32, controller, notify func() bool) bool {
	magnitude := slot.state & 0x7fffffff
	if magnitude == 0 {
		return true
	}
	duration := int32(uint32(sequence.End) - uint32(sequence.Start))
	outside := value >= duration
	if float32(speed*float32(1)) < 0 {
		outside = value < 0
	}
	signal := false
	if outside {
		signal = slot.state>>31 == 0
		if sequence.Flags&1 != 0 {
			slot.state |= 0x80000000
		}
	} else {
		slot.state = magnitude
	}
	relative := value
	if sequence.Flags&1 == 0 {
		relative = dncClockWrap(value, duration)
	} else if value > duration {
		relative = duration
	} else if value < 0 {
		relative = 0
	}
	slot.frame = int32(uint32(sequence.Start) + uint32(relative))
	if signal {
		if controller != nil && !controller() {
			return false
		}
		if notify != nil && !notify() {
			return false
		}
	}
	return true
}

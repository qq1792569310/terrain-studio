package mdx

import "math"

// SampleLightColor publishes LIGHT color as native packed-color lighting RGB.
// Static defaults are RGB; selected KLAC/KLBC keys (including tangents) are BGR.
// Other color tracks and the source arrays are intentionally left unchanged.
func SampleLightColor(track *Track, pose PreviewPose, globals []uint32, fallback [3]float32, intensity float32) [3]float32 {
	return sampleLightColorPublication(track, pose, globals, fallback, intensity, false)
}

// SampleLightColorGame仅为Game动画颜色选择逐f32量化，静态色、强度和发布顺序保持。
func SampleLightColorGame(track *Track, pose PreviewPose, globals []uint32, fallback [3]float32, intensity float32) [3]float32 {
	return sampleLightColorPublication(track, pose, globals, fallback, intensity, true)
}

func sampleLightColorPublication(track *Track, pose PreviewPose, globals []uint32, fallback [3]float32, intensity float32, gameColor bool) [3]float32 {
	values, animated := sampleLightColor(track, pose, globals, fallback)
	packAnimated := animatedLightColorByte
	if gameColor {
		packAnimated = animatedGameLightColorByte
	}
	coefficient := float32(float64(intensity) * float64(math.Float32frombits(0x3b808081)))
	var out [3]float32
	for c := range out {
		var packed byte
		if animated {
			packed = packAnimated(values[2-c])
		} else {
			packed = staticLightColorByte(values[c])
		}
		out[c] = float32(float64(packed) * float64(coefficient))
	}
	return out
}

func staticLightColorByte(value float32) byte {
	// CRT _ftol truncates and the constructor stores the low byte, unclamped.
	// Invalid/out-of-int64 values produce integer indefinite (zero low byte).
	scaled := float64(value) * 255
	if math.IsNaN(scaled) || scaled >= 0x1p63 || scaled < -0x1p63 {
		return 0
	}
	return byte(int64(scaled))
}

func animatedLightColorByte(value float32) byte {
	v := min(1, max(0, float64(value)))
	// There is one f32 store after both x87 operations, not after the multiply.
	biased := float32(v*255 + 512)
	return byte(math.Float32bits(biased) >> 14)
}

func animatedGameLightColorByte(value float32) byte {
	v := value
	// 原比较先下界再上界；unordered保源值，不另加NaN替身或有限门。
	if 0 > v {
		v = 0
	} else if v > 1 {
		v = 1
	}
	// 77EFE0六通道的MULSS与ADDSS分别落f32，不合成double乘加。
	product := float32(v * float32(255))
	biased := float32(product + float32(512))
	return byte(math.Float32bits(biased) >> 14)
}

func sampleLightColor(track *Track, pose PreviewPose, globals []uint32, fallback [3]float32) ([3]float32, bool) {
	if track == nil || track.Integer || track.Dimensions != 3 {
		return fallback, false
	}
	a, b, ratio := track.keyPair(pose, globals)
	if a == nil {
		return fallback, false
	}
	if b == nil || track.Interpolation == 0 {
		return [3]float32{a.Value[0], a.Value[1], a.Value[2]}, true
	}
	t := float64(float32(ratio))
	var out [3]float32
	if track.Interpolation == 1 {
		for c := range out {
			left, right := (1-t)*float64(a.Value[c]), t*float64(b.Value[c])
			if c > 0 {
				left = float64(float32(left))
			}
			if c == 2 {
				right = float64(float32(right))
			}
			out[c] = float32(left + right)
		}
		return out, true
	}
	var polynomials [4][4]float64
	switch track.Interpolation {
	case 2:
		polynomials = [4][4]float64{{2, -3, 0, 1}, {1, -2, 1, 0}, {1, -1, 0, 0}, {-2, 3, 0, 0}}
	case 3:
		polynomials = [4][4]float64{{-1, 3, -3, 1}, {3, -6, 3, 0}, {-3, 3, 0, 0}, {1, 0, 0, 0}}
	default:
		return fallback, false
	}
	var weights [4]float64
	for i, p := range polynomials {
		v := float64(p[0]*t + p[1])
		v = float64(v*t + p[2])
		weights[i] = float64(float32(v*t + p[3]))
	}
	for c := range out {
		left := weights[0] * float64(a.Value[c])
		leftTangent := weights[1] * float64(a.OutTan[c])
		rightTangent := weights[2] * float64(b.InTan[c])
		right := weights[3] * float64(b.Value[c])
		// Native vec3 helpers spill each component differently. Keep these f32
		// stores separate from the generic, double-precision track sampler.
		switch c {
		case 0:
			sum := float32(left + leftTangent)
			sum = float32(float64(sum) + rightTangent)
			out[c] = float32(float64(sum) + right)
		case 1:
			sum := float64(float32(left)) + leftTangent
			sum = float64(sum + rightTangent)
			out[c] = float32(sum + right)
		case 2:
			sum := float32(float64(float32(left)) + float64(float32(leftTangent)))
			sum = float32(float64(sum) + float64(float32(rightTangent)))
			out[c] = float32(float64(sum) + float64(float32(right)))
		}
	}
	return out, true
}

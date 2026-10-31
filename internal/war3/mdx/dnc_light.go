package mdx

import "math"

// 顺序对应KLAV、KLAC、KLBC、KLAI、KLBI五个实际LIGHT caller。
type dncLightDefinition struct {
	initial DNCRecord
	tracks  [5]*classicTrack
}
type dncLightState struct {
	record DNCRecord
	left   [5]uint32
}

func compileDNCLight(light Light, sequences []Sequence, globals []uint32) (dncLightDefinition, error) {
	d := dncLightDefinition{initial: DNCRecord{NodeIndex: uint32(light.NodeIndex), SourceType: light.Type, Vector: [3]float32{0, 0, 1}, DiffuseIntensity: light.Intensity, AmbientIntensity: light.AmbientIntensity}}
	for c := range d.initial.DiffuseRGB {
		d.initial.DiffuseRGB[c] = staticLightColorByte(light.Color[c])
		d.initial.AmbientRGB[c] = staticLightColorByte(light.AmbientColor[c])
	}
	tracks := [5]*Track{light.VisibilityTrack, light.ColorTrack, light.AmbientColorTrack, light.IntensityTrack, light.AmbientIntensityTrack}
	for i, t := range tracks {
		dim := 1
		if i == 1 || i == 2 {
			dim = 3
		}
		var err error
		d.tracks[i], err = compileClassicTrack(t, sequences, globals, dim, false)
		if err != nil {
			return dncLightDefinition{}, err
		}
	}
	return d, nil
}

// 77D350先默认1，单键不受77A940的F no-write门影响；空窗返回false。
func dncVisibility(t *classicTrack, time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, preF bool, left *uint32) (float32, bool) {
	if t == nil || t.compiledCount == 0 {
		return 1, false
	}
	a, b, x, count, step := t.hintPair(time, sequences, globals, preF, left)
	if count == 0 {
		return 1, false
	}
	if count == 1 {
		return a.Value[0], true
	}
	return classicGameScalarValue(t.interpolation, a, b, x, step), true
}

// 77A940的默认值由LIGHT强度caller给0；无数据和F no-write保record旧值。
func dncIntensity(t *classicTrack, time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, preF bool, left *uint32) (float32, bool) {
	if t == nil || t.compiledCount == 0 {
		return 0, false
	}
	a, b, x, count, step := t.hintPair(time, sequences, globals, preF, left)
	if count <= 1 {
		if preF {
			return 0, false
		}
		if count == 0 {
			return 0, true
		}
		return a.Value[0], true
	}
	return classicGameScalarValue(t.interpolation, a, b, x, step), true
}

// LIGHT颜色沿已审vec3各分量落点；只在其caller成功时量化，不改KGTR算术域。
func dncColor(t *classicTrack, time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, preF bool, left *uint32) ([3]float32, bool) {
	if t == nil || t.compiledCount == 0 {
		return [3]float32{}, false
	}
	a, b, x, count, step := t.hintPair(time, sequences, globals, preF, left)
	if count <= 1 && preF {
		return [3]float32{}, false
	}
	if count == 0 {
		return [3]float32{}, true
	}
	if count == 1 || step || t.interpolation == 0 {
		return [3]float32{a.Value[0], a.Value[1], a.Value[2]}, true
	}
	if t.interpolation != 1 {
		return ribbonCubic(a, b, x, t.interpolation, 3), true
	}
	var out [3]float32
	for c := range out {
		l := p2mul(p2sub(p2f(1), p2f(x)), p2f(a.Value[c]))
		r := p2mul(p2f(x), p2f(b.Value[c]))
		if c > 0 {
			l = p2f(p2store(l))
		}
		if c == 2 {
			r = p2f(p2store(r))
		}
		out[c] = p2store(p2add(l, r))
	}
	return out, true
}

func (d dncLightDefinition) prepare(state *dncLightState, time ClassicTime, sequences []ClassicSequenceInfo, globals []uint32, preF bool, world ClassicMatrix48) {
	visible, write := dncVisibility(d.tracks[0], time, sequences, globals, preF, &state.left[0])
	hasVisibility := d.tracks[0] != nil && d.tracks[0].compiledCount != 0
	if write || !hasVisibility {
		state.record.Enabled = visible > 0
	}
	// 77F2D0在采样失败且源有可见轨时仍更新其余参数；成功隐藏才跳过writer。
	if write && !(visible > 0) {
		return
	}
	for i := 1; i <= 2; i++ {
		if value, ok := dncColor(d.tracks[i], time, sequences, globals, preF, &state.left[i]); ok {
			packed := &state.record.DiffuseRGB
			if i == 2 {
				packed = &state.record.AmbientRGB
			}
			for c := range packed {
				packed[c] = animatedGameLightColorByte(value[2-c])
			}
		}
	}
	if value, ok := dncIntensity(d.tracks[3], time, sequences, globals, preF, &state.left[3]); ok {
		state.record.DiffuseIntensity = value
	}
	if value, ok := dncIntensity(d.tracks[4], time, sequences, globals, preF, &state.left[4]); ok {
		state.record.AmbientIntensity = value
	}
	if state.record.DiffuseIntensity < 0 {
		state.record.DiffuseIntensity = 0
	}
	if state.record.AmbientIntensity < 0 {
		state.record.AmbientIntensity = 0
	}
	if !state.record.Positioned {
		state.record.Vector = dncLightPoint(world)
	}
	state.record.Diffuse = dncPublishedRGB(state.record.DiffuseRGB, state.record.DiffuseIntensity)
	state.record.Ambient = dncPublishedRGB(state.record.AmbientRGB, state.record.AmbientIntensity)
}

// 77F1D0/1AAAF0按点变换，保MULSS/ADDSS分离；WORLD已含case1的负pivot。
func dncLightPoint(m ClassicMatrix48) [3]float32 {
	p := [3]float32{0, 0, -1}
	x := float32(float32(m[3]*p[1]) + float32(m[0]*p[0]))
	x = float32(x + float32(m[6]*p[2]))
	x = float32(x + m[9])
	y := float32(float32(m[1]*p[0]) + float32(m[4]*p[1]))
	y = float32(y + float32(m[7]*p[2]))
	y = float32(y + m[10])
	z := float32(float32(m[2]*p[0]) + float32(m[5]*p[1]))
	z = float32(z + float32(m[8]*p[2]))
	z = float32(z + m[11])
	return [3]float32{x, y, z}
}
func dncPublishedRGB(packed [3]byte, intensity float32) (out [3]float32) {
	coefficient := float32(float64(intensity) * float64(math.Float32frombits(0x3b808081)))
	for c, v := range packed {
		out[c] = float32(float64(v) * float64(coefficient))
	}
	return out
}

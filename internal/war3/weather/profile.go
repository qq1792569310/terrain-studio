package weather

import (
	"math"
	"terrainstudiokaijuv3/internal/gamedata"
)

func category(id EffectID) int32 {
	switch id[0] {
	case 'R':
		return 0
	case 'S':
		return 1
	case 'F', 'W':
		return 2
	}
	return -1
}

// Compile复用已解析WeatherDefinition，不重复源域校验；受控纯核夹具按同一合法源构造。
func Compile(profileID uint64, src gamedata.WeatherDefinition) (*Profile, error) {
	if profileID == 0 {
		return nil, inputError("天气profile身份无效")
	}
	p := &Profile{info: ProfileInfo{ProfileID: profileID, Category: category(EffectID([]byte(src.ID))), Definition: src, MaterialConfig: 9, FilterMode: src.FilterMode, SamplerFlags: 0xE, UseFog: src.UseFog, Head: src.Head, Tail: src.Tail, Rows: src.Rows, Columns: src.Columns}, angles: [2]float32{radians(src.Angles[0]), radians(src.Angles[1])}, latitude: radians(src.Latitude), longitude: radians(src.Longitude)}
	copy(p.info.EffectID[:], src.ID)
	if !src.UseFog {
		p.info.MaterialConfig |= 2
	}
	var colors [3]uint32
	for i := range colors {
		colors[i] = uint32(src.Alpha[i])<<24 | uint32(src.Colors[i][0])<<16 | uint32(src.Colors[i][1])<<8 | uint32(src.Colors[i][2])
	}
	cut := float32(src.LifeSpan * src.MidTime)
	for i := range p.stages {
		w := &p.stages[i].Words
		start, end := float32(0), cut
		if i == 1 {
			start, end = cut, src.LifeSpan
		}
		w[9] = math.Float32bits(float32(1) / float32(end-start))
		w[10] = math.Float32bits(start)
		w[11] = math.Float32bits(end)
		w[12], w[13] = colors[i], colors[i+1]
		for c := 0; c < 4; c++ {
			shift := uint(24 - c*8)
			w[c] = uint32(int32(uint8(colors[i+1]>>shift)) - int32(uint8(colors[i]>>shift)))
		}
		w[8] = math.Float32bits(float32(src.Scale[i+1] - src.Scale[i]))
		w[18] = math.Float32bits(src.Scale[i])
		w[19] = math.Float32bits(src.Scale[i+1])
		w[20] = math.Float32bits(1)
		for kind, frames := range [2][3]uint32{src.HeadFrames, src.TailFrames} {
			first, last := frames[i], frames[i+1]
			if first > src.Rows*src.Columns || last > src.Rows*src.Columns {
				first, last = 0, 0
			}
			at, source := 4+kind*2, 14+kind*2
			w[source], w[source+1] = first, last
			if int32(last) >= int32(first) {
				w[at], w[at+1] = first, last-first+1
			} else {
				w[at], w[at+1] = first+1, last-first-1
			}
		}
	}
	return p, nil
}

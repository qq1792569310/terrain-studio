// Package w3i reads the classic map-info environment prefix without interpreting
// player, force or random-table records that follow it.
package w3i

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

const (
	ShowWavesOnCliffShores   = uint32(1 << 11)
	ShowWavesOnRollingShores = uint32(1 << 12)
	HasTerrainFog            = uint32(1 << 13)
	UseDarkMaskedAreas       = uint32(1 << 4)
	HasCustomWaterColor      = uint32(1 << 16)
)

type Environment struct {
	Version int32
	// 原始相机四点、补边和可玩尺寸只读暴露；编辑器最终边界由调用方按目标规则构造。
	CameraBounds                 [4][2]float32
	CameraBoundsComplements      [4]int32
	PlayableSize                 [2]int32
	Flags                        uint32
	Tileset, LightTileset        byte
	HasEnvironment               bool
	FogStyle                     int32 // W3I/JASS: 0 linear, 1 exp, 2 exp2; -1 unspecified.
	FogStart, FogEnd, FogDensity float32
	FogBGRA                      [4]byte
	WaterBGRA                    [4]byte
	WeatherID                    [4]byte // 经典TFT全图天气原始四字节，零表示未声明。
	weatherOffset                int
	boundsOffset                 int
	flagsOffset                  int
	fogOffset                    int
	lightOffset                  int
	waterOffset                  int
	playersOffset                int // 环境段之后玩家记录（计数起）的位置
}

// ParseEnvironment supports the RoC v18 and classic TFT v25 layouts. Later
// revisions are rejected explicitly instead of guessing their moving offsets.
func ParseEnvironment(data []byte) (*Environment, error) {
	r := reader{data: data}
	e := &Environment{Version: int32(r.u32()), WaterBGRA: [4]byte{255, 255, 255, 255}}
	if r.err != nil {
		return nil, r.err
	}
	if e.Version != 18 && e.Version != 25 {
		return nil, fmt.Errorf("w3i: 环境版本 %d 尚未支持（支持 18/25）", e.Version)
	}
	r.take(8) // save count, editor version
	for i := 0; i < 4; i++ {
		r.str()
	}
	e.boundsOffset = r.off
	for n := range e.CameraBounds {
		for axis := range e.CameraBounds[n] {
			e.CameraBounds[n][axis] = r.f32()
		}
	}
	for n := range e.CameraBoundsComplements {
		e.CameraBoundsComplements[n] = int32(r.u32())
	}
	for n := range e.PlayableSize {
		e.PlayableSize[n] = int32(r.u32())
	}
	e.flagsOffset = r.off
	e.Flags = r.u32()
	e.Tileset = r.u8()
	r.take(4) // campaign/loading screen index
	if e.Version == 25 {
		r.str()
	}
	for i := 0; i < 3; i++ {
		r.str()
	}
	r.take(4) // loading screen index / game data set
	if e.Version == 25 {
		r.str()
	}
	for i := 0; i < 3; i++ {
		r.str()
	}
	if e.Version == 25 {
		e.HasEnvironment = true
		e.fogOffset = r.off
		e.FogStyle = int32(r.u32())
		e.FogStart = r.f32()
		e.FogEnd = r.f32()
		e.FogDensity = r.f32()
		copy(e.FogBGRA[:], r.take(4))
		e.weatherOffset = r.off
		copy(e.WeatherID[:], r.take(4))
		r.str() // 声音环境；与前面的四字节天气编号分开保留。
		e.lightOffset = r.off
		e.LightTileset = r.u8()
		e.waterOffset = r.off
		copy(e.WaterBGRA[:], r.take(4))
	}
	if r.err != nil {
		return nil, r.err
	}
	e.playersOffset = r.off
	return e, nil
}

// PatchWeatherID 只替换经典TFT已存在的天气字段，保留后续玩家/触发器信息及未知尾部。
func PatchWeatherID(data []byte, id [4]byte) ([]byte, error) {
	env, err := ParseEnvironment(data)
	if err != nil {
		return nil, err
	}
	if !env.HasEnvironment {
		return nil, fmt.Errorf("w3i: 版本%d没有全图天气字段", env.Version)
	}
	out := bytes.Clone(data)
	copy(out[env.weatherOffset:env.weatherOffset+4], id[:])
	return out, nil
}

type reader struct {
	data []byte
	off  int
	err  error
}

func (r *reader) take(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || n > len(r.data)-r.off {
		r.err = fmt.Errorf("w3i: 环境字段在 %d 截断", r.off)
		return nil
	}
	v := r.data[r.off : r.off+n]
	r.off += n
	return v
}
func (r *reader) u32() uint32 {
	b := r.take(4)
	if len(b) < 4 {
		return 0
	}
	return binary.LittleEndian.Uint32(b)
}
func (r *reader) f32() float32 { return math.Float32frombits(r.u32()) }
func (r *reader) u8() byte {
	b := r.take(1)
	if len(b) == 0 {
		return 0
	}
	return b[0]
}
func (r *reader) str() {
	if r.err != nil {
		return
	}
	n := bytes.IndexByte(r.data[r.off:], 0)
	if n < 0 {
		r.err = fmt.Errorf("w3i: 字符串在 %d 未终止", r.off)
		return
	}
	r.take(n + 1)
}

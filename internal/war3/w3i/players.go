package w3i

import (
	"bytes"
	"encoding/binary"
	"math"
)

// Start 是W3I玩家记录里的玩家号与起始位置（WE按Units.doo的sloc写入，脚本DefineStartLocation按记录序号引用）。
type Start struct {
	Player int32
	X, Y   float32
}

// StartLocations 读环境段之后的玩家记录（RoC v18与TFT v25同布局），按盘序返回。
func StartLocations(data []byte) ([]Start, error) {
	starts, _, err := startRecords(data)
	return starts, err
}

// PatchStartLocation 只替换第index条玩家记录的起点X、Y，其余字节原样保留。
func PatchStartLocation(data []byte, index int, x, y float32) ([]byte, error) {
	_, offsets, err := startRecords(data)
	if err != nil {
		return nil, err
	}
	out := bytes.Clone(data)
	binary.LittleEndian.PutUint32(out[offsets[index]:], math.Float32bits(x))
	binary.LittleEndian.PutUint32(out[offsets[index]+4:], math.Float32bits(y))
	return out, nil
}

// startRecords 同时给出每条记录起点X所在偏移。
func startRecords(data []byte) ([]Start, []int, error) {
	env, err := ParseEnvironment(data)
	if err != nil {
		return nil, nil, err
	}
	r := reader{data: data, off: env.playersOffset}
	var out []Start
	var offsets []int
	for n := r.u32(); n > 0 && r.err == nil; n-- {
		s := Start{Player: int32(r.u32())}
		r.take(12) // 类型、种族、固定起点
		r.str()    // 名称
		offsets = append(offsets, r.off)
		s.X, s.Y = r.f32(), r.f32()
		r.take(8) // 盟友低／高优先位
		out = append(out, s)
	}
	return out, offsets, r.err
}

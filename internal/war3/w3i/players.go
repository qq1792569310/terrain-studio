package w3i

// Start 是W3I玩家记录里的玩家号与起始位置（WE按Units.doo的sloc写入，脚本DefineStartLocation按记录序号引用）。
type Start struct {
	Player int32
	X, Y   float32
}

// StartLocations 读环境段之后的玩家记录（RoC v18与TFT v25同布局），按盘序返回。
func StartLocations(data []byte) ([]Start, error) {
	env, err := ParseEnvironment(data)
	if err != nil {
		return nil, err
	}
	r := reader{data: data, off: env.playersOffset}
	var out []Start
	for n := r.u32(); n > 0 && r.err == nil; n-- {
		s := Start{Player: int32(r.u32())}
		r.take(12) // 类型、种族、固定起点
		r.str()    // 名称
		s.X, s.Y = r.f32(), r.f32()
		r.take(8) // 盟友低／高优先位
		out = append(out, s)
	}
	return out, r.err
}

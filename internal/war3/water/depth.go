package water

// CompileDepth 按KKWE 5EEFE0/572BC0生成两段inclusive原表；后段覆盖split。
func CompileDepth(r DepthRules) (*DepthDefinition, error) {
	if !finite(r.MinDepth) || !finite(r.MaxDepth) || !finite(r.DeepLevel) || r.MinDepth >= r.MaxDepth {
		return nil, invalid("深度配置无效")
	}
	split, err := nativeTruncate(nativeMul(nativeDiv(nativeSub(native32(r.DeepLevel), native32(r.MinDepth)), nativeSub(native32(r.MaxDepth), native32(r.MinDepth))), nativeInt(255)))
	if err != nil {
		return nil, err
	}
	if split < 1 || split > 254 {
		return nil, invalid("深度分段越界或为原零长段")
	}
	d := &DepthDefinition{min: r.MinDepth, max: r.MaxDepth}
	for _, segment := range [...]struct {
		start, end  int
		first, last [4]uint8
	}{
		{0, int(split), r.SMin, r.SMax}, {int(split), 255, r.DMin, r.DMax},
	} {
		inverse := nativeDiv(nativeInt(1), nativeInt(int64(segment.end-segment.start)))
		for index := segment.start; index <= segment.end; index++ {
			fraction := nativeMul(nativeInt(int64(index-segment.start)), inverse)
			for _, channel := range [...]int{3, 0, 1, 2} {
				delta := int64(segment.last[channel]) - int64(segment.first[channel])
				value, err := nativeTruncate(nativeAdd(nativeMul(nativeInt(delta), fraction), nativeInt(int64(segment.first[channel]))))
				if err != nil {
					return nil, err
				}
				d.lut[index][channel] = uint8(value)
			}
		}
	}
	return d, nil
}

// LUT 返回冷值副本，调用方不能改写定义的表正文。
func (d *DepthDefinition) LUT() [256][4]uint8 {
	if d == nil {
		return [256][4]uint8{}
	}
	return d.lut
}

// Color 保5EFC00先除范围再乘255的顺序，没有中间f32暂存。
func (d *DepthDefinition) Color(depth float32) ([4]uint8, error) {
	if d == nil || !(d.min < d.max) || !finite(depth) {
		return [4]uint8{}, invalid("深度查询或定义无效")
	}
	if depth <= d.min {
		return d.lut[0], nil
	}
	if depth >= d.max {
		return d.lut[255], nil
	}
	index, err := nativeTruncate(nativeMul(nativeDiv(nativeSub(native32(depth), native32(d.min)), nativeSub(native32(d.max), native32(d.min))), nativeInt(255)))
	if err != nil {
		return [4]uint8{}, err
	}
	if index < 0 || index > 255 {
		return [4]uint8{}, invalid("深度查表越界")
	}
	return d.lut[index], nil
}

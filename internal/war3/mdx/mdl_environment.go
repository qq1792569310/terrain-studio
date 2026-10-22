package mdx

func mdlEncodeLight(e *mdlEntry) ([]byte, error) {
	if err := mdlAllowedNode(e, "Omnidirectional", "Directional", "Ambient", "AttenuationStart", "AttenuationEnd", "Color", "Intensity", "AmbColor", "AmbIntensity", "Visibility"); err != nil {
		return nil, err
	}
	node, err := mdlEncodeNode(e)
	if err != nil {
		return nil, err
	}
	b := mdlBinary(node)
	kind := -1
	for i, name := range []string{"Omnidirectional", "Directional", "Ambient"} {
		p, err := e.unique(name)
		if err != nil {
			return nil, err
		}
		if p != nil {
			if kind != -1 || p.block || len(p.head) != 0 {
				return nil, p.errorf("灯光类型重复或非法")
			}
			kind = i
		}
	}
	if kind < 0 {
		kind = 0
	}
	b.u32(uint32(kind))
	for _, name := range []string{"AttenuationStart", "AttenuationEnd"} {
		v, err := e.scalarProp(name, 0)
		if err != nil {
			return nil, err
		}
		b.f32(v)
	}
	for _, pair := range [][2]string{{"Color", "Intensity"}, {"AmbColor", "AmbIntensity"}} {
		v, err := e.vectorProp(pair[0], []float32{1, 1, 1})
		if err != nil {
			return nil, err
		}
		v[0], v[2] = v[2], v[0]
		b.vec(v)
		value, err := e.scalarProp(pair[1], 0)
		if err != nil {
			return nil, err
		}
		b.f32(value)
	}
	if err = mdlAppendTracks(&b, e, []struct {
		name, tag      string
		dim            int
		integer, color bool
	}{{"AttenuationStart", "KLAS", 1, false, false}, {"AttenuationEnd", "KLAE", 1, false, false}, {"Color", "KLAC", 3, false, false}, {"Intensity", "KLAI", 1, false, false}, {"AmbColor", "KLBC", 3, false, false}, {"AmbIntensity", "KLBI", 1, false, false}, {"Visibility", "KLAV", 1, false, false}}); err != nil {
		return nil, err
	}
	return mdlRecord(b), nil
}
func mdlEncodeCamera(e *mdlEntry) ([]byte, error) {
	if err := e.allowed("FieldOfView", "FarClip", "NearClip", "Position", "Translation", "Rotation", "Target", "Visibility"); err != nil {
		return nil, err
	}
	if len(e.head) != 1 || e.head[0].kind != 's' {
		return nil, e.errorf("Camera需要名称")
	}
	var b mdlBinary
	if err := b.str(e.head[0].text, 80); err != nil {
		return nil, e.errorf("%v", err)
	}
	position, err := e.vectorProp("Position", []float32{0, 0, 0})
	if err != nil {
		return nil, err
	}
	b.vec(position)
	for _, field := range []struct {
		name string
		def  float32
	}{{"FieldOfView", 0}, {"FarClip", 1000}, {"NearClip", 8}} {
		v, err := e.scalarProp(field.name, field.def)
		if err != nil {
			return nil, err
		}
		b.f32(v)
	}
	target, err := e.unique("Target")
	if err != nil {
		return nil, err
	}
	if target == nil {
		target = &mdlEntry{token: e.token, block: true}
	}
	if err = target.allowed("Position", "Translation"); err != nil {
		return nil, err
	}
	position, err = target.vectorProp("Position", []float32{0, 0, 0})
	if err != nil {
		return nil, err
	}
	b.vec(position)
	if err = mdlAppendTracks(&b, e, []struct {
		name, tag      string
		dim            int
		integer, color bool
	}{{"Translation", "KCTR", 3, false, false}, {"Rotation", "KCRL", 1, false, false}, {"Visibility", "KCVS", 1, false, false}}); err != nil {
		return nil, err
	}
	if err = mdlAppendTracks(&b, target, []struct {
		name, tag      string
		dim            int
		integer, color bool
	}{{"Translation", "KTTR", 3, false, false}}); err != nil {
		return nil, err
	}
	return mdlRecord(b), nil
}
func mdlEncodeSounds(e *mdlEntry) ([]byte, error) {
	if err := e.allowed("SoundFile"); err != nil {
		return nil, err
	}
	var b mdlBinary
	for _, p := range e.children {
		if err := p.allowed("Path", "MaximumDistance", "MinimumDistance"); err != nil {
			return nil, err
		}
		path, err := p.stringProp("Path", "")
		if err != nil {
			return nil, err
		}
		if err = b.str(path, 260); err != nil {
			return nil, p.errorf("%v", err)
		}
		for _, field := range []struct {
			name string
			def  float32
		}{{"MaximumDistance", 10000}, {"MinimumDistance", 1}} {
			v, err := p.scalarProp(field.name, field.def)
			if err != nil {
				return nil, err
			}
			b.f32(v)
		}
		b.u32(0)
	}
	return b, nil
}
func mdlEncodeSoundEmitter(e *mdlEntry) ([]byte, error) {
	if err := mdlAllowedNode(e, "SoundTrack"); err != nil {
		return nil, err
	}
	node, err := mdlEncodeNode(e)
	if err != nil {
		return nil, err
	}
	b := mdlBinary(node)
	track, err := e.unique("SoundTrack")
	if err != nil {
		return nil, err
	}
	raw, err := mdlEncodeSoundTrack(track)
	if err != nil {
		return nil, err
	}
	b = append(b, raw...)
	return b, nil
}

// 原SoundTrack独立读取器只收time:value整数键；KSEK永久8B/键，不带三次切线。
func mdlEncodeSoundTrack(e *mdlEntry) ([]byte, error) {
	if e == nil || len(e.children) == 0 {
		return nil, nil
	}
	if err := mdlCount(e, len(e.children)); err != nil {
		return nil, err
	}
	var b mdlBinary
	b = append(b, "KSEK"...)
	b.u32(uint32(len(e.children)))
	b.u32(4)
	b.u32(0xffffffff)
	for _, key := range e.children {
		if !key.key || key.token.kind != 'n' || key.block || len(key.head) != 2 {
			return nil, key.errorf("SoundTrack只接受time:integer键，原不接插值或全局序列关键字")
		}
		for i, token := range key.head {
			value, err := mdlInteger(token)
			if err != nil {
				return nil, err
			}
			if i == 0 && (value < -2147483648 || value > 2147483647) || i == 1 && (value < -2147483648 || value > 4294967295) {
				return nil, key.errorf("SoundTrack整数超出原键范围")
			}
			b.u32(uint32(value))
		}
	}
	return b, nil
}

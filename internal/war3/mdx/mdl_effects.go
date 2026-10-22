package mdx

func mdlEncodeParticleEmitter(e *mdlEntry) ([]byte, error) {
	if err := mdlAllowedNode(e, "EmitterUsesMDL", "EmitterUsesTGA", "EmissionRate", "Gravity", "Longitude", "Latitude", "Visibility", "Particle"); err != nil {
		return nil, err
	}
	node, err := mdlEncodeNode(e)
	if err != nil {
		return nil, err
	}
	b := mdlBinary(node)
	for _, name := range []string{"EmissionRate", "Gravity", "Longitude", "Latitude"} {
		v, err := e.scalarProp(name, 0)
		if err != nil {
			return nil, err
		}
		b.f32(v)
	}
	particle, err := e.unique("Particle")
	if err != nil {
		return nil, err
	}
	if particle == nil {
		particle = &mdlEntry{token: e.token, block: true}
	}
	if err = particle.allowed("Path", "LifeSpan", "InitVelocity"); err != nil {
		return nil, err
	}
	path, err := particle.stringProp("Path", "")
	if err != nil {
		return nil, err
	}
	if err = b.str(path, 260); err != nil {
		return nil, e.errorf("%v", err)
	}
	for _, name := range []string{"LifeSpan", "InitVelocity"} {
		v, err := particle.scalarProp(name, 0)
		if err != nil {
			return nil, err
		}
		b.f32(v)
	}
	fields := []struct {
		name, tag      string
		dim            int
		integer, color bool
	}{{"EmissionRate", "KPEE", 1, false, false}, {"Gravity", "KPEG", 1, false, false}, {"Longitude", "KPLN", 1, false, false}, {"Latitude", "KPLT", 1, false, false}, {"Visibility", "KPEV", 1, false, false}}
	if err = mdlAppendTracks(&b, e, fields); err != nil {
		return nil, err
	}
	if err = mdlAppendTracks(&b, particle, []struct {
		name, tag      string
		dim            int
		integer, color bool
	}{{"LifeSpan", "KPEL", 1, false, false}, {"InitVelocity", "KPES", 1, false, false}}); err != nil {
		return nil, err
	}
	return mdlRecord(b), nil
}
func mdlEncodeRibbon(e *mdlEntry) ([]byte, error) {
	if err := mdlAllowedNode(e, "HeightAbove", "HeightBelow", "Alpha", "Color", "TextureSlot", "Visibility", "EmissionRate", "LifeSpan", "Gravity", "Rows", "Columns", "MaterialID"); err != nil {
		return nil, err
	}
	node, err := mdlEncodeNode(e)
	if err != nil {
		return nil, err
	}
	b := mdlBinary(node)
	for _, field := range []struct {
		name string
		def  float32
	}{{"HeightAbove", 0}, {"HeightBelow", 0}, {"Alpha", 1}} {
		v, err := e.scalarProp(field.name, field.def)
		if err != nil {
			return nil, err
		}
		b.f32(v)
	}
	color, err := e.vectorProp("Color", []float32{1, 1, 1})
	if err != nil {
		return nil, err
	}
	color[0], color[2] = color[2], color[0]
	b.vec(color)
	life, err := e.scalarProp("LifeSpan", 0)
	if err != nil {
		return nil, err
	}
	b.f32(life)
	for _, field := range []struct {
		name string
		def  int32
	}{{"TextureSlot", 0}, {"EmissionRate", 0}, {"Rows", 0}, {"Columns", 0}, {"MaterialID", -1}} {
		p, err := e.unique(field.name)
		if err != nil {
			return nil, err
		}
		v := field.def
		if !mdlIsTrack(p) {
			v, err = mdlIntValue(p, v)
			if err != nil {
				return nil, err
			}
		}
		b.u32(uint32(v))
	}
	gravity, err := e.scalarProp("Gravity", 0)
	if err != nil {
		return nil, err
	}
	b.f32(gravity)
	if err = mdlAppendTracks(&b, e, []struct {
		name, tag      string
		dim            int
		integer, color bool
	}{{"HeightAbove", "KRHA", 1, false, false}, {"HeightBelow", "KRHB", 1, false, false}, {"Alpha", "KRAL", 1, false, false}, {"Color", "KRCO", 3, false, false}, {"Visibility", "KRVS", 1, false, false}, {"TextureSlot", "KRTX", 1, true, false}}); err != nil {
		return nil, err
	}
	return mdlRecord(b), nil
}
func mdlEncodeParticleEmitter2(e *mdlEntry) ([]byte, error) {
	if err := mdlAllowedNode(e, "Speed", "Variation", "Latitude", "Gravity", "LifeSpan", "EmissionRate", "Length", "Width", "Blend", "Additive", "Modulate", "Modulate2x", "AlphaKey", "Rows", "Columns", "Head", "Tail", "Both", "TailLength", "Time", "SegmentColor", "Alpha", "ParticleScaling", "LifeSpanUVAnim", "DecayUVAnim", "TailUVAnim", "TailDecayUVAnim", "TextureID", "Squirt", "PriorityPlane", "ReplaceableId", "Unshaded", "SortPrimsFarZ", "LineEmitter", "Unfogged", "ModelSpace", "XYQuad", "Visibility"); err != nil {
		return nil, err
	}
	node, err := mdlEncodeNode(e)
	if err != nil {
		return nil, err
	}
	b := mdlBinary(node)
	for _, name := range []string{"Speed", "Variation", "Latitude", "Gravity", "LifeSpan", "EmissionRate", "Length", "Width"} {
		v, err := e.scalarProp(name, 0)
		if err != nil {
			return nil, err
		}
		b.f32(v)
	}
	mode := int(-1)
	for i, name := range []string{"Blend", "Additive", "Modulate", "Modulate2x", "AlphaKey"} {
		p, err := e.unique(name)
		if err != nil {
			return nil, err
		}
		if p != nil {
			if mode != -1 || p.block || len(p.head) != 0 {
				return nil, p.errorf("粒子过滤模式重复或非法")
			}
			mode = i
		}
	}
	if mode < 0 {
		mode = 0
	}
	b.u32(uint32(mode))
	for _, name := range []string{"Rows", "Columns"} {
		v, err := e.intProp(name, 1)
		if err != nil {
			return nil, err
		}
		b.u32(uint32(v))
	}
	head := int(-1)
	for i, name := range []string{"Head", "Tail", "Both"} {
		p, err := e.unique(name)
		if err != nil {
			return nil, err
		}
		if p != nil {
			if head != -1 || p.block || len(p.head) != 0 {
				return nil, p.errorf("粒子Head/Tail类型重复或非法")
			}
			head = i
		}
	}
	if head < 0 {
		head = 0
	}
	b.u32(uint32(head))
	for _, field := range []struct {
		name string
		def  float32
	}{{"TailLength", 0}, {"Time", .5}} {
		v, err := e.scalarProp(field.name, field.def)
		if err != nil {
			return nil, err
		}
		b.f32(v)
	}
	segment, err := e.unique("SegmentColor")
	if err != nil {
		return nil, err
	}
	if segment != nil && len(segment.children) != 3 {
		return nil, e.errorf("SegmentColor需要三个颜色")
	}
	if segment != nil {
		if err = segment.allowed("Color"); err != nil {
			return nil, err
		}
	}
	for i := 0; i < 3; i++ {
		v := []float32{255, 255, 255}
		if segment != nil {
			p := segment.children[i]
			v, err := mdlVec(p, 3)
			if err != nil {
				return nil, err
			}
			v[0], v[2] = v[2], v[0]
			b.vec(v)
		} else {
			b.vec(v)
		}
	}
	alpha, err := e.unique("Alpha")
	if err != nil {
		return nil, err
	}
	values := []uint32{0, 0, 0}
	if alpha != nil {
		values, err = mdlU32Values(alpha)
		if err != nil {
			return nil, err
		}
	}
	if len(values) != 3 {
		return nil, alpha.errorf("Alpha需要三项")
	}
	for _, v := range values {
		if v > 255 {
			return nil, alpha.errorf("Alpha超出byte范围")
		}
		b = append(b, byte(v))
	}
	scale, err := e.vectorProp("ParticleScaling", []float32{1, 1, 1})
	if err != nil {
		return nil, err
	}
	b.vec(scale)
	for _, name := range []string{"LifeSpanUVAnim", "DecayUVAnim", "TailUVAnim", "TailDecayUVAnim"} {
		p, err := e.unique(name)
		if err != nil {
			return nil, err
		}
		values := []uint32{0, 0, 0}
		if p != nil {
			values, err = mdlU32Values(p)
			if err != nil {
				return nil, err
			}
			if len(values) != 3 {
				return nil, p.errorf("UVAnim需要三项")
			}
		}
		for _, v := range values {
			b.u32(v)
		}
	}
	texture, err := e.intProp("TextureID", 0)
	if err != nil {
		return nil, err
	}
	b.u32(uint32(texture))
	squirt, err := e.flags(map[string]uint32{"Squirt": 1})
	if err != nil {
		return nil, err
	}
	b.u32(squirt)
	for _, name := range []string{"PriorityPlane", "ReplaceableId"} {
		v, err := e.intProp(name, 0)
		if err != nil {
			return nil, err
		}
		b.u32(uint32(v))
	}
	if err = mdlAppendTracks(&b, e, []struct {
		name, tag      string
		dim            int
		integer, color bool
	}{{"Speed", "KP2S", 1, false, false}, {"Variation", "KP2R", 1, false, false}, {"Latitude", "KP2L", 1, false, false}, {"Gravity", "KP2G", 1, false, false}, {"EmissionRate", "KP2E", 1, false, false}, {"Length", "KP2N", 1, false, false}, {"Width", "KP2W", 1, false, false}, {"Visibility", "KP2V", 1, false, false}}); err != nil {
		return nil, err
	}
	return mdlRecord(b), nil
}

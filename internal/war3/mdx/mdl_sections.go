package mdx

import "fmt"

func mdlEncodeModel(e *mdlEntry) ([]byte, error) {
	if len(e.head) != 1 || e.head[0].kind != 's' {
		return nil, e.errorf("Model需要名称字符串")
	}
	if err := e.allowed("NumGeosets", "NumGeosetAnims", "NumHelpers", "NumBones", "NumLights", "NumAttachments", "NumEvents", "NumParticleEmitters", "NumParticleEmitters2", "NumRibbonEmitters", "NumSoundEmitters", "NumMeshes", "BlendTime", "MinimumExtent", "MaximumExtent", "BoundsRadius", "AnimationFile"); err != nil {
		return nil, err
	}
	for _, name := range []string{"NumGeosets", "NumGeosetAnims", "NumHelpers", "NumBones", "NumLights", "NumAttachments", "NumEvents", "NumParticleEmitters", "NumParticleEmitters2", "NumRibbonEmitters", "NumSoundEmitters", "NumMeshes"} {
		if _, err := e.intProp(name, 0); err != nil {
			return nil, err
		}
	}
	var b mdlBinary
	if err := b.str(e.head[0].text, 80); err != nil {
		return nil, e.errorf("%v", err)
	}
	path, err := e.stringProp("AnimationFile", "")
	if err != nil {
		return nil, err
	}
	if err = b.str(path, 260); err != nil {
		return nil, e.errorf("%v", err)
	}
	extent, err := mdlExtent(e)
	if err != nil {
		return nil, err
	}
	b = append(b, extent...)
	blend, err := e.intProp("BlendTime", 150)
	if err != nil {
		return nil, err
	}
	b.u32(uint32(blend))
	return b, nil
}
func mdlEncodeSequences(e *mdlEntry) ([]byte, error) {
	if err := e.allowed("Anim"); err != nil {
		return nil, err
	}
	var b mdlBinary
	for _, s := range e.children {
		if len(s.head) != 1 || s.head[0].kind != 's' {
			return nil, s.errorf("Anim需要名称字符串")
		}
		if err := s.allowed("Interval", "MoveSpeed", "NonLooping", "Rarity", "SyncPoint", "MinimumExtent", "MaximumExtent", "BoundsRadius"); err != nil {
			return nil, err
		}
		if err := b.str(s.head[0].text, 80); err != nil {
			return nil, s.errorf("%v", err)
		}
		interval, err := s.unique("Interval")
		if err != nil {
			return nil, err
		}
		if interval == nil {
			return nil, s.errorf("缺少动作Interval")
		}
		values, err := mdlNumbers(interval)
		if err != nil || len(values) != 2 {
			return nil, s.errorf("Interval需要两个整数")
		}
		for _, v := range values {
			if v < float64(-2147483648) || v > float64(4294967295) || v != float64(int64(v)) {
				return nil, interval.errorf("Interval越界")
			}
			b.u32(uint32(int64(v)))
		}
		speed, err := s.scalarProp("MoveSpeed", 0)
		if err != nil {
			return nil, err
		}
		b.f32(speed)
		flags, err := s.flags(map[string]uint32{"NonLooping": 1})
		if err != nil {
			return nil, err
		}
		b.u32(flags)
		rarity, err := s.scalarProp("Rarity", 0)
		if err != nil {
			return nil, err
		}
		b.f32(rarity)
		sync, err := s.intProp("SyncPoint", 0)
		if err != nil {
			return nil, err
		}
		b.u32(uint32(sync))
		extent, err := mdlExtent(s)
		if err != nil {
			return nil, err
		}
		b = append(b, extent...)
	}
	return b, nil
}
func mdlEncodeGlobals(e *mdlEntry) ([]byte, error) {
	if err := e.allowed("Duration"); err != nil {
		return nil, err
	}
	var b mdlBinary
	for _, p := range e.children {
		v, err := mdlIntValue(p, 0)
		if err != nil {
			return nil, err
		}
		b.u32(uint32(v))
	}
	return b, nil
}
func mdlEncodeTextures(e *mdlEntry) ([]byte, error) {
	if err := e.allowed("Bitmap"); err != nil {
		return nil, err
	}
	var b mdlBinary
	for _, p := range e.children {
		if err := p.allowed("Image", "ReplaceableId", "WrapWidth", "WrapHeight"); err != nil {
			return nil, err
		}
		id, err := p.intProp("ReplaceableId", 0)
		if err != nil {
			return nil, err
		}
		b.u32(uint32(id))
		path, err := p.stringProp("Image", "")
		if err != nil {
			return nil, err
		}
		if err = b.str(path, 260); err != nil {
			return nil, p.errorf("%v", err)
		}
		flags, err := p.flags(map[string]uint32{"WrapWidth": 1, "WrapHeight": 2})
		if err != nil {
			return nil, err
		}
		b.u32(flags)
	}
	return b, nil
}

var mdlFilterModes = map[string]uint32{"None": 0, "Transparent": 1, "Blend": 2, "Additive": 3, "AddAlpha": 4, "Modulate": 5, "Modulate2x": 6}

func mdlEncodeMaterials(e *mdlEntry) ([]byte, error) {
	if err := e.allowed("Material"); err != nil {
		return nil, err
	}
	var all mdlBinary
	for _, m := range e.children {
		if err := m.allowed("PriorityPlane", "ConstantColor", "TwoSided", "Unfogged", "SortPrimsNearZ", "SortPrimsFarZ", "FullResolution", "Layer"); err != nil {
			return nil, err
		}
		priority, err := m.intProp("PriorityPlane", 0)
		if err != nil {
			return nil, err
		}
		var b mdlBinary
		b.u32(uint32(priority))
		flags, err := m.flags(map[string]uint32{"ConstantColor": 1, "TwoSided": 2, "Unfogged": 4, "SortPrimsNearZ": 8, "SortPrimsFarZ": 16, "FullResolution": 32})
		if err != nil {
			return nil, err
		}
		b.u32(flags)
		layers := m.named("Layer")
		b = append(b, "LAYS"...)
		b.u32(uint32(len(layers)))
		for _, l := range layers {
			if err := l.allowed("FilterMode", "Alpha", "TextureID", "TVertexAnimId", "CoordId", "TwoSided", "Unshaded", "Unfogged", "SphereEnvMap", "WrapWidth", "WrapHeight", "NoDepthTest", "NoDepthSet"); err != nil {
				return nil, err
			}
			var layer mdlBinary
			mode := uint32(0)
			p, err := l.unique("FilterMode")
			if err != nil {
				return nil, err
			}
			if p != nil {
				if len(p.head) != 1 {
					return nil, p.errorf("FilterMode需要一个枚举")
				}
				var ok bool
				mode, ok = mdlFilterModes[p.head[0].text]
				if !ok {
					return nil, p.errorf("未知FilterMode")
				}
			}
			layer.u32(mode)
			flags, err := l.flags(map[string]uint32{"Unshaded": 1, "SphereEnvMap": 2, "WrapWidth": 4, "WrapHeight": 8, "TwoSided": 16, "Unfogged": 32, "NoDepthTest": 64, "NoDepthSet": 128})
			if err != nil {
				return nil, err
			}
			layer.u32(flags)
			texture, err := l.unique("TextureID")
			if err != nil {
				return nil, err
			}
			value := int32(0)
			if !mdlIsTrack(texture) {
				value, err = mdlIntValue(texture, 0)
				if err != nil {
					return nil, err
				}
			}
			layer.u32(uint32(value))
			anim, err := l.intProp("TVertexAnimId", -1)
			if err != nil {
				return nil, err
			}
			layer.u32(uint32(anim))
			coord, err := l.intProp("CoordId", 0)
			if err != nil {
				return nil, err
			}
			layer.u32(uint32(coord))
			alpha, err := l.scalarProp("Alpha", 1)
			if err != nil {
				return nil, err
			}
			layer.f32(alpha)
			for _, t := range []struct {
				name, tag string
				integer   bool
			}{{"Alpha", "KMTA", false}, {"TextureID", "KMTF", true}} {
				entry, err := l.unique(t.name)
				if err != nil {
					return nil, err
				}
				track, err := mdlEncodeTrack(entry, t.tag, 1, t.integer, false)
				if err != nil {
					return nil, err
				}
				layer = append(layer, track...)
			}
			b = append(b, mdlRecord(layer)...)
		}
		all = append(all, mdlRecord(b)...)
	}
	return all, nil
}
func mdlEncodeTextureAnimations(e *mdlEntry) ([]byte, error) {
	if err := e.allowed("TVertexAnim"); err != nil {
		return nil, err
	}
	var all mdlBinary
	for _, p := range e.children {
		if err := p.allowed("Translation", "Rotation", "Scaling"); err != nil {
			return nil, err
		}
		var b mdlBinary
		for _, t := range []struct {
			name, tag string
			dim       int
		}{{"Translation", "KTAT", 3}, {"Rotation", "KTAR", 4}, {"Scaling", "KTAS", 3}} {
			entry, err := p.unique(t.name)
			if err != nil {
				return nil, err
			}
			if entry != nil && !mdlIsTrack(entry) {
				return nil, entry.errorf("贴图变换必须为动画轨道")
			}
			track, err := mdlEncodeTrack(entry, t.tag, t.dim, false, false)
			if err != nil {
				return nil, err
			}
			b = append(b, track...)
		}
		all = append(all, mdlRecord(b)...)
	}
	return all, nil
}
func mdlEncodeGeosetAnimation(e *mdlEntry) ([]byte, error) {
	if err := e.allowed("GeosetId", "Alpha", "Color", "DropShadow"); err != nil {
		return nil, err
	}
	var b mdlBinary
	alpha, err := e.scalarProp("Alpha", 1)
	if err != nil {
		return nil, err
	}
	b.f32(alpha)
	flags, err := e.flags(map[string]uint32{"DropShadow": 1})
	if err != nil {
		return nil, err
	}
	colorEntry, err := e.unique("Color")
	if err != nil {
		return nil, err
	}
	if colorEntry != nil {
		flags |= 2
	}
	b.u32(flags)
	color, err := e.vectorProp("Color", []float32{1, 1, 1})
	if err != nil {
		return nil, err
	}
	color[0], color[2] = color[2], color[0]
	b.vec(color)
	geo, err := e.intProp("GeosetId", -1)
	if err != nil {
		return nil, err
	}
	b.u32(uint32(geo))
	for _, t := range []struct {
		name, tag string
		dim       int
		color     bool
	}{{"Alpha", "KGAO", 1, false}, {"Color", "KGAC", 3, false}} {
		p, err := e.unique(t.name)
		if err != nil {
			return nil, err
		}
		track, err := mdlEncodeTrack(p, t.tag, t.dim, false, t.color)
		if err != nil {
			return nil, err
		}
		b = append(b, track...)
	}
	return mdlRecord(b), nil
}
func mdlEncodePivots(e *mdlEntry) ([]byte, error) {
	var b mdlBinary
	for _, p := range e.children {
		if p.token.kind != 0 {
			return nil, p.errorf("PivotPoints需要向量数组")
		}
		v, err := mdlVec(p, 3)
		if err != nil {
			return nil, err
		}
		b.vec(v)
	}
	if len(e.head) != 1 {
		return nil, e.errorf("PivotPoints需要数量")
	}
	count, err := mdlInteger(e.head[0])
	if err != nil || count != int64(len(e.children)) {
		return nil, e.errorf("PivotPoints计数不一致")
	}
	return b, nil
}
func mdlSectionUnsupported(e *mdlEntry) error {
	return fmt.Errorf("mdl: 第%d行第%d列：经典块%s尚未编码（隔离施工中）", e.token.line, e.token.column, e.token.text)
}

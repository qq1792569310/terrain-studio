package weather

func (s *System) accepts(stamp Stamp) error {
	if s == nil || s.closed || stamp.DocID == "" || stamp.DocID != s.scope.Stamp.DocID {
		return inputError("天气实例／文档身份无效")
	}
	return nil
}
func (s *System) covered(rect RectNative) (RectNative, []GridID, error) {
	if s == nil || s.closed || !validRect(rect) {
		return RectNative{}, nil, inputError("天气区域无效")
	}
	for i := 0; i < 4; i++ {
		axis := i & 1
		if rect[i] < s.scope.Bounds[axis] {
			rect[i] = s.scope.Bounds[axis]
		}
		if rect[i] > s.scope.Bounds[axis+2] {
			rect[i] = s.scope.Bounds[axis+2]
		}
	}
	lo0 := uint32(float32(float32(rect[0]-s.scope.Bounds[0]) / 512))
	lo1 := uint32(float32(float32(rect[1]-s.scope.Bounds[1]) / 512))
	hi0 := uint32(float32(float32(rect[2]-s.scope.Bounds[0]) / 512))
	hi1 := uint32(float32(float32(rect[3]-s.scope.Bounds[1]) / 512))
	ids := make([]GridID, 0, uint64(hi0-lo0+1)*uint64(hi1-lo1+1))
	for a := lo0; a <= hi0; a++ {
		for b := lo1; b <= hi1; b++ {
			ids = append(ids, GridID(a*s.n1+b))
		}
	}
	return rect, ids, nil
}
func (g *grid) byCategory(c int32) *emitter {
	for _, e := range g.emitters {
		if e.profile.info.Category == c {
			return e
		}
	}
	return nil
}
func (g *grid) byEffect(id EffectID) (int, *emitter) {
	for i, e := range g.emitters {
		if e.profile.info.EffectID == id {
			return i, e
		}
	}
	return -1, nil
}
func (s *System) DescribeAdd(rect RectNative, id EffectID) ([]CreationNeed, error) {
	_, ids, err := s.covered(rect)
	if err != nil {
		return nil, err
	}
	return s.creationNeeds(ids, id), nil
}

// 复用本次已裁剪的覆盖格，仍在当前owner态核真正新增项。
func (s *System) creationNeeds(ids []GridID, id EffectID) []CreationNeed {
	var out []CreationNeed
	c := category(id)
	for _, gridID := range ids {
		if s.grids[gridID].byCategory(c) == nil {
			out = append(out, CreationNeed{gridID, id})
		}
	}
	return out
}
func (g *grid) normalize() {
	n := 0
	for _, e := range g.emitters {
		if e.flags&2 != 0 {
			n++
		}
	}
	if n == 0 {
		return
	}
	share := float32(1) / float32(n)
	for _, e := range g.emitters {
		if e.flags&2 != 0 {
			e.rate = float32(e.profile.info.Definition.EmissionRate * share)
		}
	}
}
func (s *System) ApplyCall(stamp Stamp, call NativeCall, prepared []CreationBinding) (CallResult, error) {
	var out CallResult
	if err := s.accepts(stamp); err != nil {
		return out, err
	}
	if call.Kind < Add || call.Kind > Remove {
		return out, inputError("未知原生天气调用")
	}
	if call.Kind == Add {
		rect, ids, err := s.covered(call.Rect)
		if err != nil {
			return out, err
		}
		needs := s.creationNeeds(ids, call.Effect)
		if len(needs) != len(prepared) {
			return out, inputError("真正新增天气种子／资源数不符")
		}
		made := make([]*emitter, len(needs))
		for i, n := range needs {
			b := prepared[i]
			if b.Need != n || b.Profile == nil || b.Profile.info.EffectID != call.Effect {
				return out, inputError("天气创建绑定不符当前需要")
			}
			m, w, l := emitterTransform(s.grids[n.Grid].rect, s.grids[n.Grid].mean, b.Profile)
			flags := uint32(0)
			if b.Profile.info.Head {
				flags |= 4
			}
			if b.Profile.info.Tail {
				flags |= 8
			}
			made[i] = &emitter{ref: EmitterRef{n.Grid, s.nextEmitter + EmitterID(i), b.Profile.info.ProfileID}, profile: b.Profile, flags: flags, random: newRandom(b.PrivateSeed), rate: b.Profile.info.Definition.EmissionRate, transform: m, published: identity(), width: w, length: l}
		}
		// 此后无可失败的外部资源步骤；只修改当前owner目录，保期间的oldAlive。
		handle := s.nextRegion
		next := 0
		out.Created = make([]EmitterRef, 0, len(made))
		for _, id := range ids {
			g := &s.grids[id]
			e := g.byCategory(category(call.Effect))
			if e == nil {
				e = made[next]
				next++
				g.emitters = append(g.emitters, e)
				out.Created = append(out.Created, e.ref)
				e.references++
				g.normalize()
			} else {
				e.references++
			}
		}
		s.regions = append(s.regions, region{handle: handle, effect: call.Effect, rect: rect, grids: ids})
		s.nextRegion++
		s.nextEmitter += EmitterID(len(made))
		out.Handle = handle
		out.Changed = true
	} else {
		if len(prepared) != 0 {
			return out, inputError("非Add调用不能携创建绑定")
		}
		index := -1
		for i, r := range s.regions {
			if r.handle == call.Handle {
				index = i
				break
			}
		}
		out.Handle = call.Handle
		if index < 0 {
			out.Diagnostics = append(out.Diagnostics, Diagnostic{Code: "region_handle_not_found", Handle: call.Handle})
		} else {
			r := &s.regions[index]
			if call.Kind == Enable {
				if r.enabled != call.Enabled {
					r.enabled = call.Enabled
					out.Changed = true
					for _, id := range r.grids {
						g := &s.grids[id]
						_, e := g.byEffect(r.effect)
						if e == nil {
							out.Diagnostics = append(out.Diagnostics, Diagnostic{Code: "effect_id_not_found", Handle: r.handle, Grid: id, Effect: r.effect})
							continue
						}
						if call.Enabled {
							e.flags |= 2
						} else {
							e.flags &^= 2
						}
						if !g.presented {
							e.reset()
						}
						g.normalize()
					}
				}
			} else {
				for _, id := range r.grids {
					g := &s.grids[id]
					at, e := g.byEffect(r.effect)
					if e == nil {
						out.Diagnostics = append(out.Diagnostics, Diagnostic{Code: "effect_id_not_found", Handle: r.handle, Grid: id, Effect: r.effect})
						continue
					}
					if e.references > 0 {
						e.references--
					}
					if e.references == 0 {
						out.Retired = append(out.Retired, e.ref)
						last := len(g.emitters) - 1
						g.emitters[at] = g.emitters[last]
						g.emitters[last] = nil
						g.emitters = g.emitters[:last]
						g.normalize()
					}
				}
				last := len(s.regions) - 1
				s.regions[index] = s.regions[last]
				s.regions[last] = region{}
				s.regions = s.regions[:last]
				out.Changed = true
			}
		}
	}
	if !s.manager {
		out.Changed = true
	}
	s.manager = true
	s.stamp = stamp
	return out, nil
}

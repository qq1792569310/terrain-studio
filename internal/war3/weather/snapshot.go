package weather

func (s *System) Info() SystemInfo {
	if s == nil {
		return SystemInfo{}
	}
	out := SystemInfo{Stamp: s.stamp, ManagerCreated: s.manager, ManagerGate: s.gate, Bounds: s.scope.Bounds, GridCount: uint32(len(s.grids)), GridQ0Count: s.n0, GridQ1Count: s.n1, PresentedCount: uint32(len(s.presented)), RegionCount: uint64(len(s.regions)), EmissionQuality: s.quality}
	for i := range s.grids {
		out.EmitterCount += uint64(len(s.grids[i].emitters))
		for _, e := range s.grids[i].emitters {
			out.AliveCount += uint64(len(e.alive))
		}
	}
	return out
}

// EmitterRefs是完整生命周期目录副本，包含未呈现及错ID退出后仍存续的实例。
func (s *System) EmitterRefs() []EmitterRef {
	if s == nil {
		return nil
	}
	var out []EmitterRef
	for i := range s.grids {
		for _, e := range s.grids[i].emitters {
			out = append(out, e.ref)
		}
	}
	return out
}

// 暖态保nil／非nil空slice及原len/cap，未用槽正文也随同独立复制。
func cloneBuffer[T any](source []T) []T {
	if source == nil {
		return nil
	}
	out := make([]T, len(source), cap(source))
	copy(out[:cap(out)], source[:cap(source)])
	return out
}

func (s *System) Clone() *System {
	if s == nil {
		return nil
	}
	out := *s
	out.presented = cloneBuffer(s.presented)
	out.regions = cloneBuffer(s.regions)
	for i, r := range s.regions {
		out.regions[i] = r
		out.regions[i].grids = cloneBuffer(r.grids)
	}
	out.grids = cloneBuffer(s.grids)
	for i, g := range s.grids {
		out.grids[i] = g
		out.grids[i].emitters = cloneBuffer(g.emitters)
		for j, e := range g.emitters {
			v := *e
			v.particles = cloneBuffer(e.particles)
			v.alive = cloneBuffer(e.alive)
			v.free = cloneBuffer(e.free)
			out.grids[i].emitters[j] = &v
		}
	}
	// 高度依赖轴表与Profile只在构造时写入，之后和可信HeightView一起共享。
	return &out
}
func (s *System) Freeze(stamp Stamp) *RenderSnapshot {
	if s == nil || s.closed {
		return nil
	}
	out := &RenderSnapshot{info: s.Info(), presented: append([]GridID(nil), s.presented...)}
	out.info.Stamp = stamp
	if !s.manager || !s.gate {
		return out
	}
	for _, id := range s.presented {
		for _, e := range s.grids[id].emitters {
			v := EmitterView{ref: e.ref, profile: e.profile, flags: e.flags, transform: e.published, angular: e.angular, live: make([]LiveParticle, len(e.alive))}
			for i, slot := range e.alive {
				v.live[i] = LiveParticle{slot, e.particles[slot]}
			}
			out.emitters = append(out.emitters, v)
		}
	}
	return out
}
func (s *System) Close() {
	if s == nil {
		return
	}
	s.closed = true
	s.manager = false
	s.gate = false
	s.regions = nil
	s.grids = nil
	s.presented = nil
	s.uColumns = nil
	s.vRows = nil
	s.scope.Heights = nil
}

package cliff

import (
	"math"
	"terrainstudiokaijuv3/internal/war3/water"
)

type vertexRead struct {
	points         [4]PointID
	origin         PointID
	u, v           float32
	inside, normal bool
}
type slotState struct {
	plan             slotPlan
	geometry         SlotGeometry
	base             [][]Vec3
	cold, hot        [][]vertexRead
	anchor           Vec3
	matrix, rotation matrix16
}
type chunkState struct {
	geometry ChunkGeometry
	slots    []slotState
}

func slotAnchor(l *GridLayout, p slotPlan) (Vec3, error) {
	id := PointID(p.range4[0]*l.info.Width + p.range4[1])
	xy, e := l.PointXY(id)
	if e != nil {
		return Vec3{}, e
	}
	if p.ramp {
		v := rampEntries[p.pattern]
		xy[0] = store(add(n32(xy[0]), ni(int64(v.x)*128)))
		xy[1] = store(add(n32(xy[1]), ni(int64(v.y)*128)))
	}
	return Vec3{xy[0], xy[1], store(add(ni(int64(p.minimum)*128), ni(-256)))}, nil
}
func planVertex(l *GridLayout, pos Vec3) (vertexRead, error) {
	cell, e := l.NativeCell(Vec2{pos[0], pos[1]})
	if e != nil {
		return vertexRead{}, e
	}
	var r vertexRead
	r.origin = cell.AliasOriginPoint
	for i, d := range [4][2]uint32{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		x, y := min(cell.AliasColumn+d[0], l.info.Width-1), min(cell.AliasRow+d[1], l.info.Height-1)
		r.points[i] = PointID(y*l.info.Width + x)
	}
	dx, dy := store(sub(n32(pos[0]), n32(cell.AliasOriginXY[0]))), store(sub(n32(pos[1]), n32(cell.AliasOriginXY[1])))
	r.u = store(div(n32(dx), ni(128)))
	r.v = store(div(n32(dy), ni(128)))
	lo, hi := math.Float32frombits(0xba83126f), math.Float32frombits(0x3f8020c5)
	r.inside = r.u >= lo && r.u <= hi && r.v >= lo && r.v <= hi
	r.normal = math.Min(math.Abs(float64(dx)), math.Abs(float64(store(sub(n32(dx), ni(128)))))) < 4 && math.Min(math.Abs(float64(dy)), math.Abs(float64(store(sub(n32(dy), ni(128)))))) < 4
	return r, nil
}
func applyVertex(pos *Vec3, normal *Vec3, r vertexRead, s GroundSnapshot, state *State) error {
	var z [4]float32
	var normals [4]Vec3
	for i, q := range r.points {
		h, e := water.GroundBaseHeight(s.View, uint32(q))
		if e != nil {
			return e
		}
		z[i] = h
		normals[i] = pageGet(state.points, uint32(q)).surface.Normal
	}
	if !r.inside {
		return nil
	}
	minimum := z[0]
	for _, v := range z[1:] {
		minimum = min(minimum, v)
	}
	iu, iv := store(sub(ni(1), n32(r.u))), store(sub(ni(1), n32(r.v)))
	value := n32(minimum)
	weights := [4][2]float32{{iu, iv}, {iv, r.u}, {iu, r.v}, {r.v, r.u}}
	for i, w := range weights {
		value = add(value, mul(mul(sub(n32(z[i]), n32(minimum)), n32(w[0])), n32(w[1])))
	}
	value = add(value, n32(pos[2]))
	next := store(value)
	if number().Abs(sub(n32(next), n32(pos[2]))).Cmp(n32(0x1p-22)) >= 0 {
		pos[2] = next
	}
	if r.normal {
		var v Vec3
		for c := 0; c < 3; c++ {
			a := mul(n32(store(mul(n32(normals[0][c]), n32(iv)))), n32(iu))
			b := mul(n32(normals[1][c]), n32(iv))
			if c != 0 {
				b = n32(store(b))
			}
			b = mul(b, n32(r.u))
			if c == 0 {
				a = n32(store(a))
			} else if c == 2 {
				a = n32(store(a))
				b = n32(store(b))
			}
			sum := store(add(a, b))
			c2 := store(mul(mul(n32(normals[2][c]), n32(r.v)), n32(iu)))
			sum = store(add(n32(c2), n32(sum)))
			d := store(mul(n32(store(mul(n32(normals[3][c]), n32(r.v)))), n32(r.u)))
			v[c] = store(add(n32(d), n32(sum)))
		}
		n, e := norm(v)
		if e != nil {
			return e
		}
		*normal = n
	}
	return nil
}
func deformSlot(slot *slotState, state *State, snapshot GroundSnapshot, cold bool) error {
	if cold {
		m, r, e := worldMatrix(slot.anchor)
		if e != nil {
			return e
		}
		slot.matrix, slot.rotation = m, r
	}
	m, rotation := slot.matrix, slot.rotation
	if cold {
		slot.cold = make([][]vertexRead, len(slot.geometry.Nodes))
	}
	for ni := range slot.geometry.Nodes {
		node := &slot.geometry.Nodes[ni]
		node.Position = make([]Vec3, len(slot.base[ni]))
		if cold {
			slot.cold[ni] = make([]vertexRead, len(node.Position))
		}
		for vi, p := range slot.base[ni] {
			pos, e := transform(m, p)
			if e != nil {
				return e
			}
			node.Position[vi] = pos
			if cold {
				n, e := transform(rotation, node.Normal[vi])
				if e != nil {
					return e
				}
				node.Normal[vi] = n
			}
			var r vertexRead
			if cold {
				r, e = planVertex(state.layout, pos)
				if e != nil {
					return e
				}
			} else {
				r = slot.hot[ni][vi]
			}
			if cold {
				slot.cold[ni][vi] = r
			}
			if e := applyVertex(&node.Position[vi], &node.Normal[vi], r, snapshot, state); e != nil {
				return e
			}
		}
		if e := nodeReceiver(state.layout, slot.plan.chunk, node, state.profile); e != nil {
			return e
		}
		if e := normalLines(node, state.profile.DebugNormals, stateLineKey(state)); e != nil {
			return e
		}
	}
	return nil
}

// line对象由资源目录给出，单独存源身份，不从TEXS猜stock12。
func stateLineKey(s *State) TextureObjectKey { return s.line }
func CompileCold(in ColdInput) (*State, error) {
	if in.Selection == nil || in.Layout == nil || in.Selection.plan.layout.info.Key != in.Layout.info.Key || in.Selection.plan.stamp != in.Snapshot.Stamp {
		return nil, fault(IdentityMismatch, "cold", "选择与快照身份不符")
	}
	bound, minimum, ruleErr := ruleIdentity(in.Snapshot.Ground)
	if ruleErr != nil {
		return nil, ruleErr
	}
	if bound != in.Selection.plan.bound || minimum != in.Selection.plan.minimum {
		return nil, fault(IdentityMismatch, "cold", "选择与实际规则语义漂移")
	}
	_, e := EstimateCold(in)
	if e != nil {
		return nil, e
	}
	sources, e := prepareSources(in)
	if e != nil {
		return nil, e
	}
	s, e := compileSurface(SurfaceInput{in.Layout, in.Snapshot, in.Selection.plan.ground, in.Limits})
	if e != nil {
		return nil, e
	}
	s.selectionKey = in.Selection.key
	s.resourceKey = sources.key
	s.profile = in.Selection.plan.profile
	s.line = sources.line
	s.runtime = append([]RuntimeGround(nil), in.Selection.runtime...)
	s.special = in.Selection.plan.special
	updates := map[uint32]pointValue{}
	for i, d := range in.Selection.display {
		v := pageGet(s.points, uint32(i))
		v.surface.Display = d
		updates[uint32(i)] = v
	}
	s.points, _ = pageApply(s.points, updates, pointBytes)
	reasons := map[uint32]GroundSkipReason{}
	for i, r := range in.Selection.plan.reasons {
		reasons[uint32(i)] = r
	}
	s.reasons, _ = pageApply(s.reasons, reasons, reasonBytes)
	chunks := make(map[ChunkID]*chunkState)
	for _, id := range in.Layout.ColdChunkOrder() {
		base, _ := in.Layout.NativeChunkBase(id)
		chunks[id] = &chunkState{geometry: ChunkGeometry{Chunk: id, NativeBase: base}}
	}
	for _, chunkID := range in.Layout.ColdChunkOrder() {
		for _, plan := range in.Selection.slots {
			if plan.chunk != chunkID {
				continue
			}
			nodes, base, e := instanceNodes(plan, sources)
			if e != nil {
				return nil, e
			}
			anchor, e := slotAnchor(in.Layout, plan)
			if e != nil {
				return nil, e
			}
			c := chunks[plan.chunk]
			slot := slotState{plan: plan, anchor: anchor, base: base, geometry: SlotGeometry{SlotID: uint32(len(c.slots)), Range: plan.range4, Ramp: plan.ramp, Nodes: nodes}}
			if e := deformSlot(&slot, s, in.Snapshot, true); e != nil {
				return nil, e
			}
			c.slots = append(c.slots, slot)
		}
		if s.profile.ColdSeam {
			c := chunks[chunkID]
			for i := range c.slots {
				a := &c.slots[i]
				r := a.geometry.Range
				for _, xy := range [2][2]int{{int(r[1]) - 1, int(r[0])}, {int(r[1]), int(r[0]) - 1}} {
					b, e := specialSlotLookup(s.layout, chunks, s.special, xy[0], xy[1])
					if e != nil {
						return nil, e
					}
					if b != nil && b != a {
						if e := seamPair(a, b); e != nil {
							return nil, e
						}
					}
				}
			}
		}
	}

	merge, e := s.profile.MergeSingleLayer()
	if e != nil {
		return nil, e
	}
	if merge {
		for _, id := range in.Layout.ColdChunkOrder() {
			if e := mergeChunk(chunks[id], s.layout); e != nil {
				return nil, e
			}
		}
	}
	var owned uint64
	var exact Cost
	chunkPages := make(map[uint32]*[256]*chunkState)
	for _, id := range in.Layout.ColdChunkOrder() {
		c := chunks[id]
		for si := range c.slots {
			slot := &c.slots[si]
			slot.hot = make([][]vertexRead, len(slot.geometry.Nodes))
			m, r, e := worldMatrix(slot.anchor)
			if e != nil {
				return nil, e
			}
			slot.matrix, slot.rotation = m, r
			for n := range slot.geometry.Nodes {
				if e := nodeReceiver(s.layout, id, &slot.geometry.Nodes[n], s.profile); e != nil {
					return nil, e
				}
				if e := normalLines(&slot.geometry.Nodes[n], s.profile.DebugNormals, s.line); e != nil {
					return nil, e
				}
				slot.hot[n] = make([]vertexRead, len(slot.base[n]))
				for v, p := range slot.base[n] {
					xy, e := transform(m, p)
					if e != nil {
						return nil, e
					}
					read, e := planVertex(s.layout, xy)
					if e != nil {
						return nil, e
					}
					slot.hot[n][v] = read
				}
			}
			s.slots++
			s.nodes += uint64(len(slot.geometry.Nodes))
			for _, n := range slot.geometry.Nodes {
				s.layers += uint64(len(n.Materials))
			}
		}
		refreshChunk(c, s)
		owned += chunkOwned(c)
		v := geometryCost(c)
		exact.ExportBytes += v.ExportBytes
		exact.LayerVertexCount += v.LayerVertexCount
		exact.IndexCount += v.IndexCount
		exact.ReceiverVertexCount += v.ReceiverVertexCount
		exact.ReceiverIndexCount += v.ReceiverIndexCount
		exact.NormalLineVertexCount += v.NormalLineVertexCount
		exact.NormalLineIndexCount += v.NormalLineIndexCount
		page := chunkPages[uint32(id)>>8]
		if page == nil {
			page = new([256]*chunkState)
			chunkPages[uint32(id)>>8] = page
		}
		page[byte(id)] = c
	}
	for id, page := range chunkPages {
		s.chunks = pageInstall(s.chunks, id<<8, page, 24, chunkBytes)
	}
	s.deps = buildDependencies(s)
	s.cost = exact
	s.cost.OwnedBytes = owned + uint64(s.layout.info.Width)*uint64(s.layout.info.Height)*256 + s.deps.bytes
	if e := costWithin(s.cost, in.Limits); e != nil {
		return nil, e
	}
	s.seal()
	return s, nil
}

// 原cold=1构造与以后height读plan分开；拓扑局部重造复用同一个采样入口。
func prepareHotReads(slot *slotState, l *GridLayout) error {
	m, r, e := worldMatrix(slot.anchor)
	if e != nil {
		return e
	}
	slot.matrix, slot.rotation = m, r
	slot.hot = make([][]vertexRead, len(slot.base))
	for n, verts := range slot.base {
		slot.hot[n] = make([]vertexRead, len(verts))
		for j, v := range verts {
			pos, e := transform(m, v)
			if e != nil {
				return e
			}
			slot.hot[n][j], e = planVertex(l, pos)
			if e != nil {
				return e
			}
		}
	}
	return nil
}

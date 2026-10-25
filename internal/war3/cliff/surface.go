package cliff

import (
	"math/big"
	"terrainstudiokaijuv3/internal/war3/water"
)

func validateSnapshot(l *GridLayout, s GroundSnapshot) error {
	if l == nil || s.View.Width != l.info.Width || s.View.Height != l.info.Height || s.View.PointCount() != uint64(l.info.Width)*uint64(l.info.Height) {
		return fault(InvalidInput, "snapshot", "形状不一致")
	}
	if s.View.Deformation != water.GroundDeformationInactive {
		return fault(UnsupportedDomain, "snapshot", "形变未接入")
	}
	for i := range s.View.Patch {
		if !l.validPoint(PointID(i)) {
			return fault(InvalidInput, "snapshot", "overlay索引越界")
		}
	}
	return nil
}
func rawPoint(s GroundSnapshot, id PointID) [7]byte {
	if p, ok := s.View.Patch[uint32(id)]; ok {
		return p
	}
	return snapshotFields(s, id, [7]byte{0, 0, 0, 0, 255, 255, 255})
}
func ruleIdentity(d *water.GroundDefinition) (bool, int32, error) {
	if d == nil {
		return false, 0, nil
	}
	m, e := d.InitialMinLayer()
	return true, m, e
}
func PointSurface(l *GridLayout, s GroundSnapshot, id PointID) (Vec3, error) {
	if l == nil || !l.validPoint(id) || s.View.Width != l.info.Width || s.View.Height != l.info.Height || s.View.PointCount() != uint64(l.info.Width)*uint64(l.info.Height) {
		return Vec3{}, fault(InvalidInput, "surface", "点形状不一致")
	}
	xy, e := l.PointXY(id)
	if s.View.Native != nil {
		p, err := s.View.Native.PackedXY(uint32(id))
		xy, e = Vec2(p), err
	}
	if e != nil {
		return Vec3{}, e
	}
	z, e := water.GroundSurfaceHeight(s.View, uint32(id), s.Ground)
	if e != nil {
		return Vec3{}, e
	}
	return Vec3{xy[0], xy[1], z}, nil
}
func pointNormalNative(l *GridLayout, s GroundSnapshot, id PointID) (Vec3, error) {
	if l == nil || !l.validPoint(id) || s.View.Width != l.info.Width || s.View.Height != l.info.Height || s.View.PointCount() != uint64(l.info.Width)*uint64(l.info.Height) || s.View.Deformation != water.GroundDeformationInactive {
		return Vec3{}, fault(InvalidInput, "normal", "形状或索引不一致")
	}
	x, y := uint32(id)%l.info.Width, uint32(id)/l.info.Width
	ramp := snapshotFields(s, id, [7]byte{0, 0, 0, 0, 0x10})[4]&0x10 != 0
	height := func(p PointID) (*big.Float, error) {
		r, e := water.GroundBaseHeight(s.View, uint32(p))
		if e != nil {
			return nil, e
		}
		v := n32(r)
		if ramp {
			q := id
			if snapshotFields(s, p, [7]byte{0, 0, 0, 0, 0x10})[4]&0x10 != 0 {
				q = p
			}
			z, e := water.GroundSurfaceHeight(s.View, uint32(q), s.Ground)
			if e != nil {
				return nil, e
			}
			v = add(v, n32(z))
		}
		return v, nil
	}
	axis := func(a, b PointID, valid bool, coordinate int) (float32, float32, error) {
		if !valid {
			return 1, 0, nil
		}
		pa, e := l.PointXY(a)
		if s.View.Native != nil {
			q, err := s.View.Native.PackedXY(uint32(a))
			pa, e = Vec2(q), err
		}
		if e != nil {
			return 0, 0, e
		}
		pb, e := l.PointXY(b)
		if s.View.Native != nil {
			q, err := s.View.Native.PackedXY(uint32(b))
			pb, e = Vec2(q), err
		}
		if e != nil {
			return 0, 0, e
		}
		ha, e := height(a)
		if e != nil {
			return 0, 0, e
		}
		hb, e := height(b)
		if e != nil {
			return 0, 0, e
		}
		plus := store(hb)
		return store(sub(n32(pb[coordinate]), n32(pa[coordinate]))), store(sub(n32(plus), ha)), nil
	}
	dx, hx, e := axis(id-1, id+1, x > 0 && x+1 < l.info.Width, 0)
	if e != nil {
		return Vec3{}, e
	}
	dy, hy, e := axis(id-PointID(l.info.Width), id+PointID(l.info.Width), y > 0 && y+1 < l.info.Height, 1)
	if e != nil {
		return Vec3{}, e
	}
	nx := sub(mul(n32(hy), n32(0)), mul(n32(dy), n32(hx)))
	ny := sub(mul(n32(hx), n32(0)), mul(n32(hy), n32(dx)))
	nz := mul(n32(dy), n32(dx))
	zs := store(nz)
	length := add(add(mul(nz, n32(zs)), mul(ny, ny)), mul(nx, nx))
	if length.Sign() <= 0 {
		return Vec3{}, fault(UnsupportedDomain, "normal", "原点法线零长度")
	}
	inv := div(ni(1), sqr(length))
	is := store(inv)
	out := Vec3{store(mul(nx, inv)), store(mul(ny, n32(is))), store(mul(n32(zs), n32(is)))}
	for _, v := range out {
		if !finite(v) {
			return Vec3{}, fault(UnsupportedDomain, "normal", "原点法线非有限")
		}
	}
	return out, nil
}
func compileSurface(in SurfaceInput) (*State, error) {
	if e := validateSnapshot(in.Layout, in.Snapshot); e != nil {
		return nil, e
	}
	if e := checkLimits(in.Limits); e != nil {
		return nil, e
	}
	n := uint64(in.Layout.info.Width) * uint64(in.Layout.info.Height)
	if n > in.Limits.MaxOwnedBytes/256 {
		return nil, fault(CapacityExceeded, "surface", "派生页预留超过预算")
	}
	bound, m, e := ruleIdentity(in.Snapshot.Ground)
	if e != nil {
		return nil, e
	}
	s := &State{layout: in.Layout, stamp: in.Snapshot.Stamp, bound: bound, minimum: m, profile: KKWEEditorPreviewProfile(), exportLimit: in.Limits.MaxExportBytes, native: in.Snapshot.View.Native}
	for i, g := range in.GroundIDs {
		s.runtime = append(s.runtime, RuntimeGround{uint32(i), g})
	}
	pointPages := make(map[uint32]*[256]pointValue)
	for i := uint64(0); i < n; i++ {
		id := PointID(i)
		p, e := PointSurface(in.Layout, in.Snapshot, id)
		if e != nil {
			return nil, e
		}
		normal, e := PointNormal(in.Layout, in.Snapshot, id)
		if e != nil {
			return nil, e
		}
		raw := rawPoint(in.Snapshot, id)
		d := resolveDisplay(DisplayTile{Point: id, AuthorGroundIndex: raw[4] & 15, Code: 14, Kind: DisplayInvalid}, s.runtime)
		page := pointPages[uint32(id)>>8]
		if page == nil {
			page = new([256]pointValue)
			pointPages[uint32(id)>>8] = page
		}
		page[byte(id)] = pointValue{SurfacePoint{id, p, normal, d}, raw[5] & 31}
	}
	for id, page := range pointPages {
		s.points = pageInstall(s.points, id<<8, page, 24, pointBytes)
	}
	reasonPages := make(map[uint32]*[256]GroundSkipReason)
	for i := uint32(0); i < in.Layout.info.CellWidth*in.Layout.info.CellHeight; i++ {
		r, e := cellReason(in.Layout, in.Snapshot, CellID(i), nil)
		if e != nil {
			return nil, e
		}
		page := reasonPages[i>>8]
		if page == nil {
			page = new([256]GroundSkipReason)
			reasonPages[i>>8] = page
		}
		page[byte(i)] = r
	}
	for id, page := range reasonPages {
		s.reasons = pageInstall(s.reasons, id<<8, page, 24, reasonBytes)
	}
	s.cost.OwnedBytes = n * 256
	s.deps = buildDependencies(s)
	s.cost.OwnedBytes += s.deps.bytes
	s.seal()
	return s, nil
}
func compileSurfaceNative(in SurfaceInput) (*State, error) { return compileSurface(in) }

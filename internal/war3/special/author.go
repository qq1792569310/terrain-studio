package special

import (
	"math"
	"terrainstudiokaijuv3/internal/war3/water"
)

// NativePointReader只借当前候选；调用方负责同一写事务，不允许退回盘字节。
type NativePointReader func(uint32) (water.NativePointRecord, error)
type PlacementInput struct {
	TypeID        FourCC
	World, Center [2]float32
	Native        *water.NativePointView
}

func specialSnap(world, center float32, count uint32) (uint32, bool) {
	v := float32((float64(world)-float64(center))/128 + .5)
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= -1 || float64(v) >= float64(count) {
		return 0, false
	}
	sign := int32(math.Float32bits(v) >> 31)
	biased := math.Float32bits(float32(math.Abs(float64(v)) + 65536))
	n := int32(int16((sign ^ int32((biased>>7)&0x7fff)) - sign))
	return uint32(n), n >= 0 && uint32(n) < count
}

// PlacementOrigin保留两次5724D0及真实低18writer身份，再执行原有偶数footprint校正。
func (u *ResourceUniverse) PlacementOrigin(in PlacementInput) (RawRecord, bool, error) {
	r := RawRecord{TypeID: in.TypeID}
	if u == nil || in.Native == nil || !u.AuthorEligible(in.TypeID) {
		return r, false, fail(IdentityMismatch, "place", 0, "未绑定真实热C类型或Native")
	}
	f := u.entries[in.TypeID].Footprint
	if f.Kind == PathTexNone {
		return r, false, nil
	}
	id := u.info.Identity
	snap := func(w [2]float32) (uint32, bool, error) {
		x, ok := specialSnap(w[0], in.Center[0], id.Width)
		y, okY := specialSnap(w[1], in.Center[1], id.Height)
		if !ok || !okY {
			return 0, false, nil
		}
		n, e := in.Native.WriterID(y*id.Width + x)
		return n, e == nil, e
	}
	minus := [2]float32{float32(float64(in.World[0]) - 64), float32(float64(in.World[1]) - 64)}
	a, ok, e := snap(minus)
	if e != nil || !ok {
		return r, false, e
	}
	b, ok, e := snap(in.World)
	if e != nil || !ok {
		return r, false, e
	}
	ax, ay, bx, by := int32(a%id.Width), int32(a/id.Width), int32(b%id.Width), int32(b/id.Width)
	w, h := int32(f.Width)/4, int32(f.Height)/4
	r.X = ax - w/2
	r.Y = ay - h/2
	if w%2 == 0 {
		r.X += bx - ax
	}
	if h%2 == 0 {
		r.Y += by - ay
	}
	return r, true, nil
}
func (d *Definition) alpha(r RuntimeInfo, x, y int32) (int32, error) {
	if int(r.Index) >= len(d.runtimeImage) {
		return 0, fail(InvalidInput, "alpha", r.RawOrdinal, "运行索引不符")
	}
	image := d.images[d.runtimeImage[r.Index]]
	ix := max((int64(x)-int64(r.X))*4-1, 0)
	iy := int64(r.Height) - 1 - max((int64(y)-int64(r.Y))*4-1, 0)
	if ix < 0 || iy < 0 || ix >= int64(r.Width) || iy >= int64(r.Height) {
		return 0, fail(MalformedResource, "alpha", r.RawOrdinal, "原采样越界")
	}
	a := image.rgba[(iy*int64(r.Width)+ix)*4+3]
	switch {
	case a <= 10:
		return 0, nil
	case a >= 120 && a <= 130:
		return 1, nil
	case a >= 250:
		return 2, nil
	default:
		return -1, nil
	}
}

// VisitFlatten原X外Y内；alpha=-1仍有直接+B写，但不执行candidate setter。
func (d *Definition) VisitFlatten(n uint32, yield func(x, y int32, delta int32) error) error {
	r, e := d.Runtime(n)
	if e != nil {
		return e
	}
	if yield == nil {
		return fail(InvalidInput, "flatten", n, "缺接收器")
	}
	for x := r.Range.X0; x <= r.Range.X1+1; x++ {
		for y := r.Range.Y0; y <= r.Range.Y1+1; y++ {
			a, e := d.alpha(r, x, y)
			if e != nil {
				return e
			}
			if e = yield(x, y, a); e != nil {
				return e
			}
		}
	}
	return nil
}
func currentLayer(read NativePointReader, width uint32, x, y int32) (int32, error) {
	r, e := read(uint32(y)*width + uint32(x))
	if e != nil {
		return 0, e
	}
	p, e := water.ProjectNativeAuthor(r, [7]byte{0, 0, 0, 0, 0, 0, 15})
	return int32(p[6] & 15), e
}

// ConflictingOrigins先采当时origin层，保原运行序；真正删除仍须再次首origin查找。
func (d *Definition) ConflictingOrigins(candidate *Definition, read NativePointReader) ([][2]int32, error) {
	if d == nil || candidate == nil || candidate.Info().RuntimeCount != 1 || read == nil {
		return nil, fail(InvalidInput, "conflict", 0, "缺真实单候选或当前点读")
	}
	b := candidate.runtime[0]
	bl, e := currentLayer(read, d.info.Identity.Width, b.X, b.Y)
	if e != nil {
		return nil, e
	}
	out := make([][2]int32, 0)
	for _, a := range d.runtime {
		overlap := max(a.Range.X0, b.Range.X0) <= min(a.Range.X1, b.Range.X1) && max(a.Range.Y0, b.Range.Y0) <= min(a.Range.Y1, b.Range.Y1)
		bad := overlap
		if !bad {
			al, e := currentLayer(read, d.info.Identity.Width, a.X, a.Y)
			if e != nil {
				return nil, e
			}
			for x := max(a.Range.X0, b.Range.X0); x <= min(a.Range.X1+1, b.Range.X1+1) && !bad; x++ {
				for y := max(a.Range.Y0, b.Range.Y0); y <= min(a.Range.Y1+1, b.Range.Y1+1); y++ {
					da, e := d.alpha(a, x, y)
					if e != nil {
						return nil, e
					}
					db, e := candidate.alpha(b, x, y)
					if e != nil {
						return nil, e
					}
					if al+da != bl+db {
						bad = true
						break
					}
				}
			}
		}
		if bad {
			out = append(out, [2]int32{a.X, a.Y})
		}
	}
	return out, nil
}

// Candidate只运行原准入，不追加、清覆盖或抽随机；真正Append仍独立核准入。
func (d *Definition) Candidate(record RawRecord, native *water.NativePointView) (*Definition, bool, error) {
	if d == nil || d.universe == nil {
		return nil, false, fail(MissingResource, "candidate", 0, "缺universe")
	}
	f, ok := d.universe.entries[record.TypeID]
	if !ok {
		return nil, false, fail(MissingResource, "candidate", 0, "类型未准备")
	}
	q, e := compile(Input{Identity: d.info.Identity, CapturedRevision: max(d.info.CapturedRevision, 1), Native: native, Height: d.height, Records: []RawRecord{record}, Footprints: []FootprintInput{f.Footprint}, Limits: d.universe.limits}, false)
	if e != nil {
		return nil, false, e
	}
	q.candidateUniverse = d.universe
	return q, len(q.runtime) > 0, nil
}
func (d *Definition) InconsistentOrigins(read NativePointReader) ([][2]int32, error) {
	if d == nil || read == nil {
		return nil, fail(InvalidInput, "clear", 0, "缺运行根或当前Native")
	}
	out := make([][2]int32, 0)
	work := uint64(0)
	for _, r := range d.runtime {
		base, e := currentLayer(read, d.info.Identity.Width, r.X, r.Y)
		if e != nil {
			return nil, e
		}
		originDelta, e := d.alpha(r, r.X, r.Y)
		if e != nil {
			return nil, e
		}
		base -= originDelta
		bad := false
		e = d.VisitFlatten(r.Index, func(x, y int32, delta int32) error {
			if bad {
				return nil
			}
			work++
			if d.universe != nil && d.universe.limits.MaxValidationPoints != 0 && work > d.universe.limits.MaxValidationPoints {
				return fail(CapacityExceeded, "clear", r.RawOrdinal, "真实层检查超预算")
			}
			v, e := currentLayer(read, d.info.Identity.Width, x, y)
			if e != nil {
				return e
			}
			if v != base+delta {
				bad = true
			}
			return nil
		})
		if e != nil {
			return nil, e
		}
		if bad {
			out = append(out, [2]int32{r.X, r.Y})
		}
	}
	return out, nil
}

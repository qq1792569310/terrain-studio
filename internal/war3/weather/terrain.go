package weather

import (
	"math"
	"sort"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func New(scope Scope, emptyPoolSeed uint32) (*System, error) {
	if scope.Stamp.DocID == "" || !validRect(scope.Bounds) || scope.Heights == nil || !finite(scope.NativeOrigin[0]) || !finite(scope.NativeOrigin[1]) {
		return nil, inputError("天气作用域无效")
	}
	n0 := float32(float32(scope.Bounds[2]-scope.Bounds[0]) / 512)
	n1 := float32(float32(scope.Bounds[3]-scope.Bounds[1]) / 512)
	if n0 >= math.MaxInt32 || n1 >= math.MaxInt32 || uint64(uint32(n0)+1)*uint64(uint32(n1)+1) > math.MaxUint32 {
		return nil, inputError("天气格目录超过原DWORD域")
	}
	s := &System{scope: scope, stamp: scope.Stamp, n0: uint32(n0) + 1, n1: uint32(n1) + 1, quality: 1, emptyRandom: newRandom(emptyPoolSeed), nextRegion: 1, nextEmitter: 1}
	s.grids = make([]grid, uint64(s.n0)*uint64(s.n1))
	s.uColumns = make([][]uint32, uint64(scope.MaxU)+1)
	s.vRows = make([][]uint32, uint64(scope.MaxV)+1)
	for q0 := uint32(0); q0 < s.n0; q0++ {
		for q1 := uint32(0); q1 < s.n1; q1++ {
			r := RectNative{float32(float32(q0)*512) + scope.Bounds[0], float32(float32(q1)*512) + scope.Bounds[1], 0, 0}
			r[2] = float32(r[0] + 512)
			r[3] = float32(r[1] + 512)
			u0, u1, v0, v1 := heightRange(scope, r)
			mean, err := meanHeight(scope.Heights, u0, u1, v0, v1)
			if err != nil {
				return nil, err
			}
			s.grids[q0*s.n1+q1] = grid{rect: r, mean: mean, u0: u0, u1: u1, v0: v0, v1: v1}
			if q0 == 0 {
				for u := uint64(u0); u <= uint64(u1); u++ {
					s.uColumns[u] = append(s.uColumns[u], q1)
				}
			}
			if q1 == 0 {
				for v := uint64(v0); v <= uint64(v1); v++ {
					s.vRows[v] = append(s.vRows[v], q0)
				}
			}
		}
	}
	return s, nil
}
func heightIndex(q, origin float32, maxIndex uint32) uint32 {
	value := float32(float32(q-origin) * float32(1.0/128))
	// 原CVTTSS2SI的越界哨兵为MinInt32，随后无符号界检查把它夹到0。
	if !finite(value) || value < -0x1p31 || value >= 0x1p31 {
		return 0
	}
	v := int32(value)
	if v < 0 {
		return 0
	}
	if uint32(v) > maxIndex {
		return maxIndex
	}
	return uint32(v)
}
func heightRange(scope Scope, r RectNative) (u0, u1, v0, v1 uint32) {
	return heightIndex(r[1], scope.NativeOrigin[1], scope.MaxU), heightIndex(r[3], scope.NativeOrigin[1], scope.MaxU), heightIndex(r[0], scope.NativeOrigin[0], scope.MaxV), heightIndex(r[2], scope.NativeOrigin[0], scope.MaxV)
}
func meanHeight(view HeightView, u0, u1, v0, v1 uint32) (float32, error) {
	// C交付同版可信视觉高度；只传播真实读取错误，按原次序累计，不重复核源值。
	var sum float32
	var count uint64
	for v := uint64(v0); v <= uint64(v1); v++ {
		for u := uint64(u0); u <= uint64(u1); u++ {
			z, err := view.HeightAt(uint32(u), uint32(v))
			if err != nil {
				return 0, err
			}
			sum = float32(sum + z)
			count++
		}
	}
	if count == 0 {
		return 0, nil
	}
	return float32(sum / float32(count)), nil
}
func emitterTransform(r RectNative, mean float32, p *Profile) ([12]float32, float32, float32) {
	m := identity()
	m[9] = float32(float32(r[1]+r[3]) * .5)
	m[10] = float32(float32(r[0]+r[2]) * .5)
	m[11] = float32(mean + p.info.Definition.Height)
	// 7476C0依次后乘原X轴、Y轴矩阵；平移不随旋转重算。
	for axis, angle := range p.angles {
		sn, cs := float32(math.Sin(float64(angle))), float32(math.Cos(float64(angle)))
		// 仍走1AAE50的Rodrigues逐f32表达式；单位轴上的(1-cos)+cos不能直接写死1。
		unit := [3]float32{}
		unit[axis] = 1
		x, y, z := unit[0], unit[1], unit[2]
		t := float32(1 - cs)
		xs, ys, zs := float32(x*sn), float32(y*sn), float32(z*sn)
		yx, zx, zy := float32(t*float32(y*x)), float32(t*float32(z*x)), float32(t*float32(z*y))
		rot := [12]float32{float32(float32(float32(x*x)*t) + cs), float32(yx + zs), float32(zx - ys), float32(yx - zs), float32(float32(float32(y*y)*t) + cs), float32(zy + xs), float32(zx + ys), float32(zy - xs), float32(float32(float32(z*z)*t) + cs)}
		m = [12]float32(mdx.PRE2MultiplyMatrices(mdx.ClassicMatrix48(m), mdx.ClassicMatrix48(rot)))
	}
	return m, float32(r[3] - r[1]), float32(r[2] - r[0])
}
func (s *System) RebaseTerrain(stamp Stamp, view HeightView, changedVisualPointIDs []uint32) (RebaseResult, error) {
	if err := s.accepts(stamp); err != nil {
		return RebaseResult{}, err
	}
	if view == nil {
		return RebaseResult{}, inputError("缺少新视觉高度视图")
	}
	affected := map[GridID]bool{}
	stride := uint64(s.scope.MaxU) + 1
	for _, point := range changedVisualPointIDs {
		u, v := uint64(point)%stride, uint64(point)/stride
		if v > uint64(s.scope.MaxV) {
			return RebaseResult{}, inputError("变化点超出视觉网格")
		}
		for _, q0 := range s.vRows[v] {
			for _, q1 := range s.uColumns[u] {
				affected[GridID(q0*s.n1+q1)] = true
			}
		}
	}
	// 候选只读求完再提交；HeightAt失败不留下半次重基。
	ids := make([]GridID, 0, len(affected))
	means := make([]float32, 0, len(affected))
	for id := range affected {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		g := &s.grids[id]
		z, err := meanHeight(view, g.u0, g.u1, g.v0, g.v1)
		if err != nil {
			return RebaseResult{}, err
		}
		means = append(means, z)
	}
	out := RebaseResult{}
	for i, id := range ids {
		g := &s.grids[id]
		if math.Float32bits(g.mean) == math.Float32bits(means[i]) {
			continue
		}
		g.mean = means[i]
		out.Grids = append(out.Grids, id)
		for _, e := range g.emitters {
			e.transform, e.width, e.length = emitterTransform(g.rect, g.mean, e.profile)
			out.Changed = append(out.Changed, e.ref)
		}
	}
	s.scope.Heights = view
	s.stamp = stamp
	return out, nil
}

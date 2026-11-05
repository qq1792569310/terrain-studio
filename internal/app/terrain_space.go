package app

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 正文44B、候选32B、标记4B对应C冷账本；索引只持实际发布ground三角。
type terrainSurfaceNode struct {
	bounds              cliff.AABB
	left, right, parent int32
	cell                cliff.CellID
	triangle            uint8
	padding             [3]byte
}
type terrainSurfaceUpdate struct {
	node    int32
	bounds  cliff.AABB
	padding uint32
}
type terrainSurface struct {
	state       *cliff.State
	nodes       []terrainSurfaceNode
	cells       [][2]int32
	scratch     []terrainSurfaceUpdate
	marks       []uint32
	used, count int
	root        int32
}
type terrainSurfacePlan struct {
	surface *terrainSurface
	count   int
}
type terrainSurfaceHit struct {
	world    [3]float64
	author   [2]float64
	hit      cliff.SurfaceHit
	distance float64
	visited  int
}

func surfaceTriangleBounds(t cliff.SurfaceTriangle) cliff.AABB {
	b := cliff.AABB{Min: t.Position[0], Max: t.Position[0]}
	for _, p := range t.Position[1:] {
		for n := 0; n < 3; n++ {
			b.Min[n] = min(b.Min[n], p[n])
			b.Max[n] = max(b.Max[n], p[n])
		}
	}
	return b
}
func surfaceUnion(a, b cliff.AABB) cliff.AABB {
	for n := 0; n < 3; n++ {
		a.Min[n] = min(a.Min[n], b.Min[n])
		a.Max[n] = max(a.Max[n], b.Max[n])
	}
	return a
}
func noGroundSurface(e error) bool {
	var f *cliff.Error
	return errors.As(e, &f) && f.Code == cliff.NoSurface
}
func newTerrainSurface(p *sceneimport.Prepared) (*terrainSurface, error) {
	if p == nil || p.Cliffs == nil {
		return nil, nil
	}
	state := p.Cliffs.State
	if state == nil {
		return nil, errors.New("surface没有完整冷state")
	}
	i := state.Layout().Info()
	cells := uint64(i.CellWidth) * uint64(i.CellHeight)
	capacity := uint64(p.Cliffs.SurfaceNodeCapacity)
	if cells == 0 || capacity != cells*4-1 || capacity > uint64(math.MaxInt32) || p.Cliffs.SurfaceIndexBytes != capacity*80+cells*8+128 {
		return nil, errors.New("surface目录预留/布局不一致")
	}
	// scratch只装本笔计划实际触及的节点，按需增长；SurfaceIndexBytes仍按满容量预留。
	s := &terrainSurface{state: state, nodes: make([]terrainSurfaceNode, int(capacity)), cells: make([][2]int32, int(cells)), marks: make([]uint32, int(capacity)), root: -1}
	for cell := range s.cells {
		s.cells[cell] = [2]int32{-1, -1}
		for tri := uint8(0); tri < 2; tri++ {
			t, e := state.SurfaceTriangle(cliff.CellID(cell), tri)
			if e != nil && !noGroundSurface(e) {
				return nil, e
			}
			node := terrainSurfaceNode{left: -1, right: -1, parent: -1, cell: cliff.CellID(cell), triangle: tri}
			if e == nil {
				node.bounds = surfaceTriangleBounds(t)
				node.padding[0] = 1
			}
			s.nodes[s.used] = node
			s.cells[cell][tri] = int32(s.used)
			s.used++
		}
	}
	leaves := s.used
	var build func(int, int) int32
	build = func(lo, hi int) int32 {
		if hi-lo == 1 {
			return int32(lo)
		}
		mid := lo + (hi-lo)/2
		left, right := build(lo, mid), build(mid, hi)
		id := int32(s.used)
		s.used++
		bounds, active := surfaceActiveUnion(s.nodes[left].bounds, s.nodes[left].padding[0], s.nodes[right].bounds, s.nodes[right].padding[0])
		s.nodes[id] = terrainSurfaceNode{bounds: bounds, left: left, right: right, parent: -1, padding: [3]byte{active}}
		s.nodes[left].parent = id
		s.nodes[right].parent = id
		return id
	}
	if leaves > 0 {
		s.root = build(0, leaves)
	}
	return s, nil
}
func (s *terrainSurface) clearPlan() {
	for n := 0; n < s.count; n++ {
		s.marks[s.scratch[n].node] = 0
	}
	s.scratch = s.scratch[:0]
	s.count = 0
}
func (s *terrainSurface) mark(id int32) int {
	if v := s.marks[id]; v != 0 {
		return int(v - 1)
	}
	n := s.count
	s.count++
	s.scratch = append(s.scratch, terrainSurfaceUpdate{node: id, bounds: s.nodes[id].bounds, padding: uint32(s.nodes[id].padding[0])})
	s.marks[id] = uint32(n + 1)
	return n
}
func (s *terrainSurface) candidateBounds(id int32) cliff.AABB {
	if v := s.marks[id]; v != 0 {
		return s.scratch[v-1].bounds
	}
	return s.nodes[id].bounds
}

func surfaceActiveUnion(a cliff.AABB, aa byte, b cliff.AABB, ba byte) (cliff.AABB, byte) {
	if aa == 0 {
		return b, ba
	}
	if ba == 0 {
		return a, aa
	}
	return surfaceUnion(a, b), 1
}
func (s *terrainSurface) candidateActive(id int32) byte {
	if v := s.marks[id]; v != 0 {
		return byte(s.scratch[v-1].padding)
	}
	return s.nodes[id].padding[0]
}

// 所有cell预留固定leaf，热路仅改本笔真实发布域及祖先；NoSurface可以出现或消失。
func (s *terrainSurface) planAfter(after *cliff.State, cells []cliff.CellID) (plan terrainSurfacePlan, err error) {
	if s == nil || after == nil || s.state == nil || after.Layout().Info().Key != s.state.Layout().Info().Key {
		return plan, errors.New("局部surface候选没有同布局实际After")
	}
	s.clearPlan()
	plan.surface = s
	defer func() {
		if err != nil {
			s.clearPlan()
		}
	}()
	for _, cell := range cells {
		if uint64(cell) >= uint64(len(s.cells)) {
			return plan, errors.New("局部surface cell越界")
		}
		for tri, leaf := range s.cells[cell] {
			if leaf < 0 {
				return plan, errors.New("预留surface leaf缺失")
			}
			t, e := after.SurfaceTriangle(cell, uint8(tri))
			if e != nil && !noGroundSurface(e) {
				return plan, e
			}
			n := s.mark(leaf)
			s.scratch[n].padding = 0
			s.scratch[n].bounds = cliff.AABB{}
			if e == nil {
				s.scratch[n].bounds = surfaceTriangleBounds(t)
				s.scratch[n].padding = 1
			}
			for p := s.nodes[leaf].parent; p >= 0; p = s.nodes[p].parent {
				s.mark(p)
			}
		}
	}
	sort.Slice(s.scratch[:s.count], func(a, b int) bool { return s.scratch[a].node < s.scratch[b].node })
	for n := 0; n < s.count; n++ {
		s.marks[s.scratch[n].node] = uint32(n + 1)
	}
	for n := 0; n < s.count; n++ {
		node := s.nodes[s.scratch[n].node]
		if node.left >= 0 {
			b, a := surfaceActiveUnion(s.candidateBounds(node.left), s.candidateActive(node.left), s.candidateBounds(node.right), s.candidateActive(node.right))
			s.scratch[n].bounds, s.scratch[n].padding = b, uint32(a)
		}
	}
	plan.count = s.count
	return plan, nil
}

// 在Apply前完成全部可失败查询/预留；只向A询问唯一H7，不复制变形或alias数学。
func (s *terrainSurface) plan(points []cliff.PointID, snapshot cliff.GroundSnapshot) (plan terrainSurfacePlan, err error) {
	if s == nil {
		return plan, nil
	}
	s.clearPlan()
	plan.surface = s
	defer func() {
		if err != nil {
			s.clearPlan()
		}
	}()
	if len(points) == 0 {
		return plan, nil
	}
	closure, e := s.state.HeightDependencies().Query(points)
	if e != nil {
		return plan, e
	}
	for _, cell := range closure.SurfaceCells {
		if uint64(cell) >= uint64(len(s.cells)) {
			return plan, errors.New("surface热cell越界")
		}
		for _, leaf := range s.cells[cell] {
			if leaf < 0 {
				continue
			}
			t, e := s.state.SurfaceTriangle(cell, s.nodes[leaf].triangle)
			if noGroundSurface(e) {
				continue
			}
			if e != nil {
				return plan, e
			}
			for n, id := range t.Points {
				position, e := cliff.PointSurface(s.state.Layout(), snapshot, id)
				if e != nil {
					return plan, e
				}
				t.Position[n] = position
			}
			index := s.mark(leaf)
			s.scratch[index].bounds = surfaceTriangleBounds(t)
			for parent := s.nodes[leaf].parent; parent >= 0; parent = s.nodes[parent].parent {
				s.mark(parent)
			}
		}
	}
	// build在子节点后分配父节点；按ID升序就是候选的后序更新。
	sort.Slice(s.scratch[:s.count], func(a, b int) bool { return s.scratch[a].node < s.scratch[b].node })
	for n := 0; n < s.count; n++ {
		s.marks[s.scratch[n].node] = uint32(n + 1)
	}
	for n := 0; n < s.count; n++ {
		node := s.nodes[s.scratch[n].node]
		if node.left >= 0 {
			bounds, active := surfaceActiveUnion(s.candidateBounds(node.left), s.candidateActive(node.left), s.candidateBounds(node.right), s.candidateActive(node.right))
			s.scratch[n].bounds, s.scratch[n].padding = bounds, uint32(active)
		}
	}
	plan.count = s.count
	return plan, nil
}
func (p terrainSurfacePlan) abort() {
	if p.surface != nil {
		p.surface.clearPlan()
	}
}
func (p terrainSurfacePlan) publish(state *cliff.State) {
	if p.surface == nil {
		return
	}
	s := p.surface
	for n := 0; n < p.count; n++ {
		u := s.scratch[n]
		s.nodes[u.node].bounds = u.bounds
		s.nodes[u.node].padding[0] = byte(u.padding)
	}
	s.state = state
	s.clearPlan()
}

func raySurfaceBox(origin, direction [3]float64, b cliff.AABB, far float64) bool {
	lo, hi := float64(0), far
	for n := 0; n < 3; n++ {
		if direction[n] == 0 {
			if origin[n] < float64(b.Min[n]) || origin[n] > float64(b.Max[n]) {
				return false
			}
			continue
		}
		a, c := (float64(b.Min[n])-origin[n])/direction[n], (float64(b.Max[n])-origin[n])/direction[n]
		if a > c {
			a, c = c, a
		}
		lo = max(lo, a)
		hi = min(hi, c)
		if hi < lo {
			return false
		}
	}
	return true
}
func surfaceVec64(v cliff.Vec3) [3]float64 {
	return [3]float64{float64(v[0]), float64(v[1]), float64(v[2])}
}
func raySurfaceTriangle(origin, direction [3]float64, t cliff.SurfaceTriangle) (float64, [3]float32, bool) {
	a, b, c := surfaceVec64(t.Position[0]), surfaceVec64(t.Position[1]), surfaceVec64(t.Position[2])
	e1, e2 := sub(b, a), sub(c, a)
	p := cross(direction, e2)
	det := dot(e1, p)
	if math.Abs(det) < 1e-12 {
		return 0, [3]float32{}, false
	}
	inv := 1 / det
	v := sub(origin, a)
	u := dot(v, p) * inv
	if u < 0 || u > 1 {
		return 0, [3]float32{}, false
	}
	q := cross(v, e1)
	w := dot(direction, q) * inv
	if w < 0 || u+w > 1 {
		return 0, [3]float32{}, false
	}
	d := dot(e2, q) * inv
	if d < 0 || math.IsNaN(d) || math.IsInf(d, 0) {
		return 0, [3]float32{}, false
	}
	return d, [3]float32{float32(1 - u - w), float32(u), float32(w)}, true
}

// 同一平面在极长折返三角上的float64求交可差数个ULP；仅该舍入邻域按实际ID稳定选面。
func surfaceDistanceTolerance(a, b float64) float64 {
	return 8 * (math.Abs(math.Nextafter(a, math.Inf(1))-a) + math.Abs(math.Nextafter(b, math.Inf(1))-b))
}
func (s *terrainSurface) ray(origin, direction [3]float64, far float64) (terrainSurfaceHit, bool) {
	var hit terrainSurfaceHit
	if s == nil || s.state == nil || s.root < 0 || far <= 0 {
		return hit, false
	}
	stack := [64]int32{}
	stack[0] = s.root
	count := 1
	found := false
	best := far
	for count > 0 {
		count--
		id := stack[count]
		node := s.nodes[id]
		hit.visited++
		if node.padding[0] == 0 || !raySurfaceBox(origin, direction, node.bounds, best+surfaceDistanceTolerance(best, best)) {
			continue
		}
		if node.left >= 0 {
			if count+2 > len(stack) {
				return terrainSurfaceHit{}, false
			}
			stack[count], stack[count+1] = node.right, node.left
			count += 2
			continue
		}
		t, e := s.state.SurfaceTriangle(node.cell, node.triangle)
		if e != nil {
			continue
		}
		d, bary, ok := raySurfaceTriangle(origin, direction, t)
		if !ok || d > best+surfaceDistanceTolerance(d, best) {
			continue
		}
		if found && math.Abs(d-best) <= surfaceDistanceTolerance(d, best) && (node.cell > hit.hit.Cell || node.cell == hit.hit.Cell && node.triangle >= hit.hit.Triangle) {
			continue
		}
		candidate := cliff.SurfaceHit{Cell: node.cell, Triangle: node.triangle, Barycentric: bary}
		author, e := s.state.Layout().AuthorBrushPoint(candidate)
		if e != nil {
			continue
		}
		found, best = true, d
		hit.hit, hit.author, hit.distance = candidate, author, d
		for n := 0; n < 3; n++ {
			hit.world[n] = origin[n] + direction[n]*d
		}
	}
	return hit, found
}
func (s *terrainSurface) checkStamp(doc string, revision uint64) error {
	if s == nil || s.state == nil {
		return errors.New("没有已接纳surface")
	}
	info := s.state.Info()
	if info.GroundStamp.DocumentID != doc || info.GroundStamp.Revision != revision {
		return fmt.Errorf("surface不是当前已接纳作者版本%d", revision)
	}
	return nil
}

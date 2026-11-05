package render

import (
	"fmt"
	"math"
	"math/bits"
	"unsafe"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 70A240输出在原VIEW域，Gx随后用单位WORLD/VIEW画；保留此域避免逆矩阵二次舍入。
// 宿主View吃Kaiju XZY，输入粒子仍是War3 XYZ，故这里只重排输入列一次。
func pre2View(v [16]float32) (out mdx.ClassicMatrix48) {
	for c, src := range [4]int{0, 2, 1, 3} {
		for a := 0; a < 3; a++ {
			out[c*3+a] = v[src*4+a]
		}
	}
	return
}

func pre2Multiply(a, b mdx.ClassicMatrix48) (out mdx.ClassicMatrix48) {
	return mdx.PRE2MultiplyMatrices(a, b)
}
func pre2Vector(m mdx.ClassicMatrix48, v [3]float32) (out [3]float32) {
	return mdx.PRE2TransformDirection(m, v)
}

func pre2Atlas(cell, rows, cols uint32) (uv [4][2]float32, err error) {
	if rows == 0 || cols == 0 {
		return uv, fmt.Errorf("%w：PRE2 atlas零维", ErrInvalidInput)
	}
	du, dv := float32(1/float64(cols)), float32(1/float64(rows))
	// 70AC60/70A492：列取mask、行取有符号SAR，非二幂列也不能改成整除。
	u := float32(float64(cell&(cols-1)) * float64(du))
	v := float32(float64(int32(cell)>>uint(bits.Len32(cols)-1)) * float64(dv))
	for i, p := range [4][2]float32{{0, 0}, {0, 1}, {1, 0}, {1, 1}} {
		uv[i] = [2]float32{float32(float64(u) + float64(p[0]*du)), float32(float64(v) + float64(p[1]*dv))}
	}
	return
}

type pre2Depth struct {
	index int
	depth float32
}

// PRE2只保shader实际消费的9个数值；固定VIEW法线由push和旧摘要正文分别承接。
type pre2Vertex struct {
	Position matrix.Vec3
	UV0      matrix.Vec2
	Color    matrix.Color
}

// 一份只含数值的整帧正文；当前frame与renderer唯一spare各自独占，不挂到GPU页。
type pre2GeometryStorage struct {
	vertices []pre2Vertex
	indices  []uint32
	order    []int
	depth    []pre2Depth
}

func pre2StorageBytes(vertices, indices, order, depth int) uint64 {
	var n uint64
	for _, part := range [4]struct {
		count int
		size  uint64
	}{
		{vertices, uint64(unsafe.Sizeof(pre2Vertex{}))}, {indices, 4},
		{order, uint64(unsafe.Sizeof(int(0)))}, {depth, uint64(unsafe.Sizeof(pre2Depth{}))},
	} {
		if uint64(part.count) > (math.MaxUint64-n)/part.size {
			return math.MaxUint64
		}
		n += uint64(part.count) * part.size
	}
	return n
}

func (s *pre2GeometryStorage) bytes() uint64 {
	if s == nil {
		return 0
	}
	return pre2StorageBytes(cap(s.vertices), cap(s.indices), cap(s.order), cap(s.depth))
}

func (s *pre2GeometryStorage) reset() {
	s.vertices, s.indices, s.order, s.depth = s.vertices[:0], s.indices[:0], s.order[:0], s.depth[:0]
}

// 首申和大跳只付必要容量；小幅增长保留约25%余量，长度及draw分段仍取真实需求。
func pre2GrowthCapacity(current, needed int) int {
	if needed <= current || current == 0 {
		return max(current, needed)
	}
	extra := max(current/4, 1)
	if current > int(^uint(0)>>1)-extra {
		return needed
	}
	return max(needed, current+extra)
}

func (s *pre2GeometryStorage) reserve(vertices, indices, order, depth int, held, work uint64) error {
	var grow [4]int
	for i, sizes := range [4][2]int{{cap(s.vertices), vertices}, {cap(s.indices), indices}, {cap(s.order), order}, {cap(s.depth), depth}} {
		if sizes[0] < sizes[1] {
			grow[i] = pre2GrowthCapacity(sizes[0], sizes[1])
		}
	}
	// candidate旧cap仍在场；所有增长数组付全量，同时保旧current、页、R104工作区及getter。
	for _, n := range [3]uint64{work, s.bytes(), pre2StorageBytes(grow[0], grow[1], grow[2], grow[3])} {
		if n > pre2PayloadByteLimit-held {
			return fmt.Errorf("%w：PRE2整帧存储完整增长峰值", ErrUnsupported)
		}
		held += n
	}
	if cap(s.vertices) < vertices {
		s.vertices = make([]pre2Vertex, vertices, grow[0])
	} else {
		s.vertices = s.vertices[:vertices]
	}
	if cap(s.indices) < indices {
		s.indices = make([]uint32, indices, grow[1])
	} else {
		s.indices = s.indices[:indices]
	}
	if cap(s.order) < order {
		s.order = make([]int, order, grow[2])
	} else {
		s.order = s.order[:order]
	}
	if cap(s.depth) < depth {
		s.depth = make([]pre2Depth, depth, grow[3])
	} else {
		s.depth = s.depth[:depth]
	}
	return nil
}

// 70BB10/70BBA0的1基最大堆：相等插入上浮、相等子节点选右，不能用稳定sort替换。
func pre2ParticleOrder(live []mdx.PRE2LiveParticle, m mdx.ClassicMatrix48, sortDepth bool) []int {
	out := make([]int, len(live))
	var h []pre2Depth
	if sortDepth {
		h = make([]pre2Depth, len(live)+1)
	}
	return pre2ParticleOrderInto(live, m, sortDepth, out, h)
}

func pre2ParticleOrderInto(live []mdx.PRE2LiveParticle, m mdx.ClassicMatrix48, sortDepth bool, out []int, h []pre2Depth) []int {
	out = out[:len(live)]
	if !sortDepth {
		for i := range out {
			out[i] = i
		}
		return out
	}
	if len(live) == 0 {
		return out
	}
	h = h[:1]
	for i, l := range live {
		p := l.Particle.Position
		e := pre2Depth{i, pre2DepthValue(m, p)}
		h = append(h, e)
		at := len(h) - 1
		for at > 1 && e.depth >= h[at/2].depth {
			h[at] = h[at/2]
			at /= 2
		}
		h[at] = e
	}
	for i := range out {
		out[i] = h[1].index
		last := h[len(h)-1]
		h = h[:len(h)-1]
		if len(h) <= 1 {
			continue
		}
		at, n := 1, len(h)-1
		for child := 2; child <= n; child = at * 2 {
			if child < n && h[child+1].depth >= h[child].depth {
				child++
			}
			if last.depth >= h[child].depth {
				break
			}
			h[at] = h[child]
			at = child
		}
		h[at] = last
	}
	return out
}

func pre2QuadGeometry(d mdx.PRE2EmitterDefinition, e mdx.PRE2EmitterSnapshot, view mdx.ClassicMatrix48) ([]rendering.Vertex, []uint32, error) {
	count := 0
	if e.RuntimeFlags&4 != 0 {
		count++
	}
	if e.RuntimeFlags&8 != 0 {
		count++
	}
	if count == 0 {
		return nil, nil, fmt.Errorf("%w：PRE2无head/tail", ErrInvalidInput)
	}
	vertices := make([]pre2Vertex, 0, len(e.Live)*count*4)
	indices := make([]uint32, 0, len(e.Live)*count*6)
	order := make([]int, len(e.Live))
	var depth []pre2Depth
	if e.RuntimeFlags&0x10 != 0 {
		depth = make([]pre2Depth, len(e.Live)+1)
	}
	vertices, indices, err := pre2QuadGeometryInto(d, e, view, vertices, indices, order, depth)
	if err != nil {
		return nil, nil, err
	}
	// 旧参考入口仅供测试展开；生产materialize直接写紧凑arena，不保留108B镜像。
	expanded := make([]rendering.Vertex, len(vertices))
	for i, v := range vertices {
		expanded[i] = rendering.Vertex{Position: v.Position, Normal: matrix.Vec3{0, 0, 1}, UV0: v.UV0, Color: v.Color}
	}
	return expanded, indices, nil
}

// 全目录已检查Age有限；Stage采样除此之外没有错误。这里只保留原quad的实际错误条件。
func validatePRE2QuadInput(d mdx.PRE2EmitterDefinition, e mdx.PRE2EmitterSnapshot, view mdx.ClassicMatrix48, held, work uint64) error {
	if e.RuntimeFlags&12 == 0 {
		return fmt.Errorf("%w：PRE2无head/tail", ErrInvalidInput)
	}
	if len(e.Live) != 0 && (d.Rows == 0 || d.Columns == 0) {
		first := 0
		if e.RuntimeFlags&0x10 != 0 {
			// 仅坏Atlas需要原堆首项来区分Stage/Atlas首错，不让正常接受者重复排序。
			bytes := pre2StorageBytes(0, 0, len(e.Live), len(e.Live)+1)
			if work > pre2PayloadByteLimit-held || bytes > pre2PayloadByteLimit-held-work {
				return fmt.Errorf("%w：PRE2零图集校验完整工作区峰值", ErrUnsupported)
			}
			m := view
			if e.RuntimeFlags&0x200 != 0 {
				m = pre2Multiply(view, e.NodeWorld)
			}
			first = pre2ParticleOrder(e.Live, m, true)[0]
		}
		if e.Live[first].Particle.Stage >= 2 {
			return fmt.Errorf("%w：PRE2 stage越界", ErrInvalidInput)
		}
		_, err := pre2Atlas(0, d.Rows, d.Columns)
		return err
	}
	for _, l := range e.Live {
		if l.Particle.Stage >= 2 {
			return fmt.Errorf("%w：PRE2 stage越界", ErrInvalidInput)
		}
	}
	return nil
}

func pre2QuadGeometryInto(d mdx.PRE2EmitterDefinition, e mdx.PRE2EmitterSnapshot, view mdx.ClassicMatrix48, vertices []pre2Vertex, indices []uint32, order []int, depth []pre2Depth) ([]pre2Vertex, []uint32, error) {
	m := view
	if e.RuntimeFlags&0x200 != 0 {
		m = pre2Multiply(view, e.NodeWorld)
	}
	if e.RuntimeFlags&12 == 0 {
		return nil, nil, fmt.Errorf("%w：PRE2无head/tail", ErrInvalidInput)
	}
	vertices, indices = vertices[:0], indices[:0]
	for _, at := range pre2ParticleOrderInto(e.Live, m, e.RuntimeFlags&0x10 != 0, order, depth) {
		p := e.Live[at].Particle
		if p.Stage >= 2 {
			return nil, nil, fmt.Errorf("%w：PRE2 stage越界", ErrInvalidInput)
		}
		s, err := mdx.SamplePRE2Stage(d.Stages[p.Stage], p.Age)
		if err != nil {
			return nil, nil, err
		}
		center := mdx.PRE2TransformDrawPoint(m, p.Position)
		color := matrix.Color{float32((s.PackedARGB>>16)&255) * math.Float32frombits(0x3b808081), float32((s.PackedARGB>>8)&255) * math.Float32frombits(0x3b808081), float32(s.PackedARGB&255) * math.Float32frombits(0x3b808081), float32(s.PackedARGB>>24) * math.Float32frombits(0x3b808081)}
		appendQuad := func(pos [4][3]float32, uv [4][2]float32) error {
			base := uint32(len(vertices))
			for i, q := range pos {
				vertices = append(vertices, pre2Vertex{Position: matrix.Vec3(q), UV0: matrix.Vec2(uv[i]), Color: color})
			}
			// 原0x84索引是WORD，完整保留原溢出取低16位，不截粒子或扩成另一数学。
			for _, i := range [6]uint32{0, 1, 2, 3, 2, 1} {
				indices = append(indices, uint32(uint16(base+i)))
			}
			return nil
		}
		if e.RuntimeFlags&4 != 0 {
			uv, err := pre2Atlas(s.HeadCell, d.Rows, d.Columns)
			if err != nil {
				return nil, nil, err
			}
			var q [4][3]float32
			if e.RuntimeFlags&0x400 == 0 {
				// MDX路径原+148由构造置0，初始化/轨道发布均不写，不造angular可写入口。
				for i, corner := range [4][2]float32{{-1, 1}, {-1, -1}, {1, 1}, {1, -1}} {
					q[i] = [3]float32{float32(float64(center[0]) + float64(s.Scale)*float64(corner[0])), float32(float64(center[1]) + float64(s.Scale)*float64(corner[1])), center[2]}
				}
			} else {
				y := pre2Vector(m, [3]float32{p.Velocity[0], p.Velocity[1], 0})
				x := pre2Vector(m, [3]float32{p.Velocity[1], -p.Velocity[0], 0})
				if !pre2Finite3(y) || pre2Square(y, [3]int{0, 2, 1}) >= float64(math.Float32frombits(0x34800000)) {
					y = pre2Normalize(y, [3]int{0, 2, 1})
					x = pre2Normalize(x, [3]int{0, 2, 1})
				}
				for i, c := range [4][2]float32{{-1, 1}, {-1, -1}, {1, 1}, {1, -1}} {
					q[i] = pre2XYCorner(center, x, y, s.Scale, c[0], c[1])
				}
			}
			if err = appendQuad(q, uv); err != nil {
				return nil, nil, err
			}
		}
		if e.RuntimeFlags&8 != 0 {
			uv, err := pre2Atlas(s.TailCell, d.Rows, d.Columns)
			if err != nil {
				return nil, nil, err
			}
			v := pre2Vector(m, [3]float32{-p.Velocity[0], -p.Velocity[1], -p.Velocity[2]})
			var delta [3]float32
			for a := range v {
				delta[a] = float32(float64(v[a]) * float64(d.TailLength))
			}
			// 70A852先vx*r，70A859再vy*r；宽向量为(-vy,+vx)。
			q := pre2TailCorners(center, delta, s.Scale)
			if err = appendQuad(q, uv); err != nil {
				return nil, nil, err
			}
		}
	}
	return vertices, indices, nil
}

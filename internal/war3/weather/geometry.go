package weather

import (
	"math"
	"math/bits"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func atlas(cell, rows, cols uint32) (out [4][2]float32) {
	du, dv := float32(1)/float32(cols), float32(1)/float32(rows)
	u := float32(float32(cell&(cols-1)) * du)
	v := float32(float32(int32(cell)>>uint(bits.Len32(cols)-1)) * dv)
	for i, p := range [4][2]float32{{0, 0}, {0, 1}, {1, 0}, {1, 1}} {
		out[i] = [2]float32{float32(u + float32(p[0]*du)), float32(v + float32(p[1]*dv))}
	}
	return
}
func square(v [3]float32) float32 {
	return float32(float32(float32(v[1]*v[1])+float32(v[0]*v[0])) + float32(v[2]*v[2]))
}
func normalized(v [3]float32) [3]float32 {
	root := float32(math.Sqrt(float64(square(v))))
	inv := float32(1) / root
	for i := range v {
		v[i] = float32(v[i] * inv)
	}
	return v
}

// 原默认天气不置0x10；受控纯核仍保CPriorityQ的相等上浮／右子优先。
func geometryOrder(e EmitterView, m mdx.ClassicMatrix48) []int {
	out := make([]int, len(e.live))
	if e.flags&0x10 == 0 {
		for i := range out {
			out[i] = i
		}
		return out
	}
	type record struct {
		index int
		depth float32
	}
	heap := make([]record, 1, len(e.live)+1)
	for i, l := range e.live {
		p := l.Particle.Position
		depth := float32(float32(float32(float32(p[1]*m[5])+float32(p[0]*m[2]))+float32(p[2]*m[8])) + m[11])
		item := record{i, depth}
		heap = append(heap, item)
		at := len(heap) - 1
		for at > 1 && item.depth >= heap[at/2].depth {
			heap[at] = heap[at/2]
			at /= 2
		}
		heap[at] = item
	}
	for i := range out {
		out[i] = heap[1].index
		last := heap[len(heap)-1]
		heap = heap[:len(heap)-1]
		if len(heap) <= 1 {
			continue
		}
		at, n := 1, len(heap)-1
		for child := 2; child <= n; child = at * 2 {
			if child < n && heap[child+1].depth >= heap[child].depth {
				child++
			}
			if last.depth >= heap[child].depth {
				break
			}
			heap[at] = heap[child]
			at = child
		}
		heap[at] = last
	}
	return out
}
func BuildGeometry(snap *RenderSnapshot, input GeometryInput) (Geometry, error) {
	out := Geometry{Input: input}
	if snap == nil {
		return out, nil
	}
	out.Stamp = snap.info.Stamp
	// 同版相机已由B的SetView校验；本核只消费冻结矩阵，不重复设拒门。
	if !snap.info.ManagerCreated || !snap.info.ManagerGate {
		return out, nil
	}
	for _, e := range snap.emitters {
		m := mdx.ClassicMatrix48(input.WorldToNativeView)
		if e.flags&0x200 != 0 {
			m = mdx.PRE2MultiplyMatrices(m, mdx.ClassicMatrix48(e.transform))
		}
		first := uint64(len(out.Quads))
		d := e.profile.info.Definition
		for _, at := range geometryOrder(e, m) {
			l := e.live[at]
			p := l.Particle
			// opaque快照来自本System；step已淘汰寿终及Phase>=2的粒子。
			sample, err := mdx.SamplePRE2Stage(e.profile.stages[p.Phase], p.Age)
			if err != nil {
				return Geometry{}, err
			}
			center := mdx.PRE2TransformDrawPoint(m, p.Position)
			appendQuad := func(positions [4][3]float32, cell uint32) {
				uv := atlas(cell, d.Rows, d.Columns)
				var q Quad
				for i, pos := range positions {
					q.Vertices[i] = Vertex{Position: pos, Normal: [3]float32{0, 0, 1}, PackedARGB: sample.PackedARGB, UV: uv[i]}
				}
				out.Quads = append(out.Quads, q)
			}
			if e.flags&4 != 0 {
				var pos [4][3]float32
				if e.angular != 0 {
					angle := float32(e.angular * p.Age)
					sn, cs := float32(math.Sin(float64(angle))), float32(math.Cos(float64(angle)))
					for i, c := range [4][2]float32{{-1, 1}, {-1, -1}, {1, 1}, {1, -1}} {
						x, y := float32(c[0]*sample.Scale), float32(c[1]*sample.Scale)
						pos[i] = [3]float32{float32(float32(float32(x*cs)-float32(y*sn)) + center[0]), float32(float32(float32(y*cs)+float32(x*sn)) + center[1]), center[2]}
					}
				} else if e.flags&0x400 != 0 {
					y := mdx.PRE2TransformDirection(m, [3]float32{p.Velocity[0], p.Velocity[1], 0})
					x := mdx.PRE2TransformDirection(m, [3]float32{p.Velocity[1], -p.Velocity[0], 0})
					if !(float32(math.Abs(float64(square(y)))) < 0x1p-22) {
						y = normalized(y)
						x = normalized(x)
					}
					for i, c := range [4][2]float32{{-1, 1}, {-1, -1}, {1, 1}, {1, -1}} {
						for axis := 0; axis < 3; axis++ {
							a := float32(float32(c[1]*y[axis]) * sample.Scale)
							b := float32(float32(c[0]*x[axis]) * sample.Scale)
							pos[i][axis] = float32(float32(a+center[axis]) + b)
						}
					}
				} else {
					for i, c := range [4][2]float32{{-1, 1}, {-1, -1}, {1, 1}, {1, -1}} {
						pos[i] = [3]float32{float32(float32(c[0]*sample.Scale) + center[0]), float32(float32(c[1]*sample.Scale) + center[1]), center[2]}
					}
				}
				appendQuad(pos, sample.HeadCell)
			}
			if e.flags&8 != 0 {
				v := mdx.PRE2TransformDirection(m, [3]float32{-p.Velocity[0], -p.Velocity[1], -p.Velocity[2]})
				var delta, tip [3]float32
				for axis := range v {
					delta[axis] = float32(v[axis] * d.TailLength)
					tip[axis] = float32(center[axis] + delta[axis])
				}
				squared := float32(float32(float32(delta[0]*delta[0])+float32(delta[1]*delta[1])) + 0)
				if math.Float32bits(squared) < math.Float32bits(1) {
					squared = 1
				}
				root := float32(math.Sqrt(float64(squared)))
				factor := float32(sample.Scale / root)
				dx, dy := float32(factor*delta[0]), float32(factor*delta[1])
				pos := [4][3]float32{{float32(center[0] - dy), float32(center[1] + dx), center[2]}, {float32(center[0] + dy), float32(center[1] - dx), center[2]}, {float32(tip[0] - dy), float32(tip[1] + dx), tip[2]}, {float32(tip[0] + dy), float32(tip[1] - dx), tip[2]}}
				appendQuad(pos, sample.TailCell)
			}
		}
		if n := uint64(len(out.Quads)) - first; n != 0 {
			out.Runs = append(out.Runs, DrawRun{e.ref, first, n})
		}
	}
	return out, nil
}

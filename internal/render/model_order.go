package render

import (
	"encoding/binary"
	"math"
	"math/bits"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

const nativeQueueLimit = 10000

type modelRecord20 struct {
	words      [5]uint32
	sourceGeo  uint32
	descriptor nativeDescriptor
	geo        *sampledGeoset
	layer      int
}
type modelRecord24 struct {
	words  [6]uint32
	geo    *sampledGeoset
	water  *waterDraw
	pre2   *pre2Draw
	ribbon *ribbonDraw
}

func (r modelRecord20) bytes() (b [20]byte) {
	for i, w := range r.words {
		binary.LittleEndian.PutUint32(b[i*4:], w)
	}
	return
}
func (r modelRecord24) bytes() (b [24]byte) {
	for i, w := range r.words {
		binary.LittleEndian.PutUint32(b[i*4:], w)
	}
	return
}

func compare20(a, b modelRecord20) int {
	return compare20Records(&a, &b)
}

// 同原24B的LE逐字节序；只取需要比较的word，不编码临时descriptor。
func compareNativeDescriptor(a, b *nativeDescriptor) int {
	for i := range a {
		av, bv := bits.ReverseBytes32(a[i]), bits.ReverseBytes32(b[i])
		if av < bv {
			return -1
		}
		if av > bv {
			return 1
		}
	}
	return 0
}

// 排序闭包借原记录只读比较，避免每个CRT比较复制完整记录。
func compare20Records(a, b *modelRecord20) int {
	less := false
	a3, b3 := a.words[1]&3 == 3, b.words[1]&3 == 3
	if a3 != b3 {
		less = a3
	} else if a.words[1]&2 != 0 {
		if b.words[1]&2 == 0 {
			return -1
		}
		if a.sourceGeo != b.sourceGeo {
			less = a.sourceGeo < b.sourceGeo
		} else if a.words[3] != b.words[3] {
			less = a.words[3] < b.words[3]
		} else if a.descriptor[3] != b.descriptor[3] {
			less = a.descriptor[3] < b.descriptor[3]
		} else {
			less = compareNativeDescriptor(&a.descriptor, &b.descriptor) <= 0
		}
	} else {
		if b.words[1]&2 != 0 {
			return 1
		}
		if a.descriptor[3] != b.descriptor[3] {
			less = a.descriptor[3] < b.descriptor[3]
		} else {
			c := compareNativeDescriptor(&a.descriptor, &b.descriptor)
			if c != 0 {
				less = c < 0
			} else {
				less = a.sourceGeo <= b.sourceGeo
			}
		}
	}
	if less {
		return -1
	}
	return 1
}
func compare24(a, b modelRecord24) int {
	ap, bp := int32(a.words[1]), int32(b.words[1])
	if ap != bp {
		if ap < bp {
			return -1
		}
		return 1
	}
	if math.Float32frombits(a.words[2]) >= math.Float32frombits(b.words[2]) {
		return -1
	}
	return 1
}

// Game 1AA530逐f32写三轴，137AF0再按(y²+x²)+z²落距离；内部IEEE原样消费。
func gameGEOSSortKey(w [16]float32, c, eye [3]float32) (p [3]float32, distance float32) {
	p[0] = float32(float32(float32(float32(w[4]*c[1])+float32(w[0]*c[0]))+float32(w[8]*c[2])) + w[12])
	p[1] = float32(float32(float32(float32(w[1]*c[0])+float32(w[5]*c[1]))+float32(w[9]*c[2])) + w[13])
	p[2] = float32(float32(float32(float32(w[2]*c[0])+float32(w[6]*c[1]))+float32(w[10]*c[2])) + w[14])
	x, y, z := float32(p[0]-eye[0]), float32(p[1]-eye[1]), float32(p[2]-eye[2])
	distance = float32(float32(float32(y*y)+float32(x*x)) + float32(z*z))
	return
}

// culled：所属对象已被声明盒剔除，记录只计Collected、不入队，不占上限。
func appendNativeRecords(g *sampledGeoset, q20 *[]modelRecord20, q24 *[]modelRecord24, stats *ModelFrameStats, eye [3]float32, culled bool) {
	var indices []int
	for i, l := range g.layers {
		if l.visibility != 0 {
			indices = append(indices, i)
		}
	}
	if len(indices) == 0 || !g.state.Visible {
		return
	}
	if g.layers[indices[0]].draw.descriptor[5] >= 2 {
		// 两域都取主extent作者中心；Game沿1AA530/137AF0，Legacy保原double核。
		w := war3World(g.object.object.World)
		c := g.source.gpu.data.Geosets[g.index].SortCenter
		var distance float32
		if gameClassicMaterial(g.source.asset) {
			_, distance = gameGEOSSortKey(w, c, eye)
		} else {
			var p [3]float32
			for a := 0; a < 3; a++ {
				p[a] = float32(float64(w[a])*float64(c[0]) + float64(w[4+a])*float64(c[1]) + float64(w[8+a])*float64(c[2]) + float64(w[12+a]))
			}
			x, y, z := float64(p[0])-float64(eye[0]), float64(p[1])-float64(eye[1]), float64(p[2])-float64(eye[2])
			distance = float32(z*z + x*x + y*y)
		}
		stats.Queue24Collected++
		if !culled && len(*q24) < nativeQueueLimit {
			*q24 = append(*q24, modelRecord24{words: [6]uint32{0, uint32(g.material.PriorityPlane), math.Float32bits(distance), g.object.geoTokens[g.index], 0, 0}, geo: g})
		}
		return
	}
	for visibleOrdinal, index := range indices {
		flags := uint32(0)
		if g.state.SkinMode == mdx.ClassicVertexGroups {
			flags = 1
		}
		if len(indices) > 1 {
			flags |= 2
		}
		layer := g.layers[index]
		stats.Queue20Collected++
		if !culled && len(*q20) < nativeQueueLimit {
			*q20 = append(*q20, modelRecord20{words: [5]uint32{g.object.geoTokens[g.index], flags, layer.draw.source.SourceLayer, uint32(visibleOrdinal), g.object.descTokens[layer.draw.source.ID]}, sourceGeo: g.sourceGeo, descriptor: layer.draw.descriptor, geo: g, layer: index})
		}
		if flags&1 != 0 {
			break
		}
	}
}
func sorted20(q []modelRecord20) []modelRecord20 {
	idx := make([]int, len(q))
	for i := range idx {
		idx[i] = i
	}
	nativeCRT(idx, func(a, b int) int { return compare20Records(&q[a], &q[b]) })
	out := make([]modelRecord20, len(q))
	for i, j := range idx {
		out[i] = q[j]
	}
	return out
}
func sorted24(q []modelRecord24) []modelRecord24 {
	idx := make([]int, len(q))
	for i := range idx {
		idx[i] = i
	}
	nativeCRT(idx, func(a, b int) int { return compare24(q[a], q[b]) })
	out := make([]modelRecord24, len(q))
	for i, j := range idx {
		out[i] = q[j]
	}
	return out
}

package render

import (
	"fmt"
	"math"
	"unsafe"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

const ribbonRenderByteLimit uint64 = 64 << 20

// 保原完整slot地址域。WORD先截断再零扩，绝不压紧live环或恢复未截断索引。
func ribbonGeometry(s *mdx.RibbonRenderSnapshot, index int, e mdx.RibbonEmitterSnapshot) ([]rendering.Vertex, []uint32, error) {
	return ribbonGeometryForNodeDomain(s, index, e, mdx.ClassicNodeLegacy)
}

func ribbonGeometryForNodeDomain(s *mdx.RibbonRenderSnapshot, index int, e mdx.RibbonEmitterSnapshot, domain mdx.ClassicNodeDomain) ([]rendering.Vertex, []uint32, error) {
	if e.Capacity < 2 || uint64(e.VertexCount) != 2*uint64(e.Capacity) || e.Head >= e.Capacity || e.Tail >= e.Capacity {
		return nil, nil, fmt.Errorf("%w：RIBB原slot域", ErrInvalidInput)
	}
	distance := (uint64(e.Head) + uint64(e.Capacity) - uint64(e.Tail)) % uint64(e.Capacity)
	want := uint64(0)
	if distance != 0 {
		want = 2*distance + 2
	}
	if uint64(e.IndexCount) != want {
		return nil, nil, fmt.Errorf("%w：RIBB原WORD片段长度", ErrConflict)
	}
	bytes := uint64(e.VertexCount)*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(e.IndexCount)*4
	if bytes > ribbonRenderByteLimit {
		return nil, nil, ErrCaptureLimit
	}
	if e.IndexCount == 0 {
		return nil, nil, nil
	}
	vertices := make([]rendering.Vertex, int(e.VertexCount))
	for slot := range vertices {
		v, err := s.Vertex(index, uint32(slot))
		if err != nil {
			return nil, nil, err
		}
		for _, x := range v.Position {
			if !finite(x) && domain != mdx.ClassicNodeGameArithmetic {
				return nil, nil, ErrInvalidInput
			}
		}
		for _, x := range v.UV {
			if !finite(x) {
				return nil, nil, ErrInvalidInput
			}
		}
		vertices[slot].Position = matrix.Vec3{v.Position[0], v.Position[2], v.Position[1]}
		vertices[slot].Normal = matrix.Vec3{0, 0, 1}
		vertices[slot].UV0 = matrix.Vec2{v.UV[0], v.UV[1]}
	}
	indices := make([]uint32, int(e.IndexCount))
	for i := range indices {
		word, err := s.Index(index, uint32(i))
		if err != nil {
			return nil, nil, err
		}
		indices[i] = uint32(word)
		if indices[i] >= e.VertexCount {
			return nil, nil, fmt.Errorf("%w：RIBB已截断WORD越原vertex域", ErrInvalidInput)
		}
	}
	return vertices, indices, nil
}

func ribbonFloatBitsEqual(a, b []float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if math.Float32bits(a[i]) != math.Float32bits(b[i]) {
			return false
		}
	}
	return true
}

func ribbonAdd(total *uint64, n uint64) error {
	if n > ribbonRenderByteLimit || *total > ribbonRenderByteLimit-n {
		return fmt.Errorf("%w：RIBB完整候选与旧flight预算", ErrUnsupported)
	}
	*total += n
	return nil
}

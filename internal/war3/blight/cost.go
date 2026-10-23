package blight

import (
	"math"
	"unsafe"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

func checkedAdd(a, b uint64) (uint64, error) {
	if a > math.MaxUint64-b {
		return 0, fault(CapacityExceeded, "cost", "声明字节加法溢出")
	}
	return a + b, nil
}
func checkedMul(a, b uint64) (uint64, error) {
	if b != 0 && a > math.MaxUint64/b {
		return 0, fault(CapacityExceeded, "cost", "声明字节乘法溢出")
	}
	return a * b, nil
}
func tableBytes[T any](count uint64) (uint64, error) {
	pages := (count + 255) / 256
	var nodes uint64
	for level := pages; level > 0; level = (level + 1) / 2 {
		var e error
		nodes, e = checkedAdd(nodes, level)
		if e != nil {
			return 0, e
		}
		if level == 1 {
			break
		}
	}
	n, e := checkedMul(nodes, uint64(unsafe.Sizeof(tableNode[T]{})))
	if e != nil {
		return 0, e
	}
	p, e := checkedMul(pages, uint64(unsafe.Sizeof([256]T{})))
	if e != nil {
		return 0, e
	}
	return checkedAdd(n, p)
}
func quadPayloadBytes() uint64 {
	return uint64(unsafe.Sizeof(CellRecord{})) + 8*uint64(unsafe.Sizeof(cliff.Vec3{})) + 4*uint64(unsafe.Sizeof(cliff.Vec2{})) + 6*uint64(unsafe.Sizeof(uint16(0)))
}
func chunkExportBytes(quads uint64) (uint64, error) {
	p, e := checkedMul(quads, quadPayloadBytes())
	if e != nil {
		return 0, e
	}
	return checkedAdd(uint64(unsafe.Sizeof(ChunkGeometry{})), p)
}
func fullCost(layout cliff.GridInfo, quads uint64, documentBytes uint64) (Cost, error) {
	points := uint64(layout.Width) * uint64(layout.Height)
	chunks := uint64(layout.ChunkWidth) * uint64(layout.ChunkHeight)
	meta, e := tableBytes[pointMeta](points)
	if e != nil {
		return Cost{}, e
	}
	directory, e := tableBytes[*chunkData](chunks)
	if e != nil {
		return Cost{}, e
	}
	heads, e := checkedMul(chunks, uint64(unsafe.Sizeof(chunkData{})))
	if e != nil {
		return Cost{}, e
	}
	payload, e := checkedMul(quads, quadPayloadBytes())
	if e != nil {
		return Cost{}, e
	}
	owned := uint64(unsafe.Sizeof(State{}))
	for _, n := range []uint64{documentBytes, meta, directory, heads, payload} {
		owned, e = checkedAdd(owned, n)
		if e != nil {
			return Cost{}, e
		}
	}
	exported, e := checkedMul(chunks, uint64(unsafe.Sizeof(ChunkGeometry{})))
	if e != nil {
		return Cost{}, e
	}
	exported, e = checkedAdd(exported, payload)
	if e != nil {
		return Cost{}, e
	}
	vertices, e := checkedMul(quads, 4)
	if e != nil {
		return Cost{}, e
	}
	indices, e := checkedMul(quads, 6)
	if e != nil {
		return Cost{}, e
	}
	return Cost{OwnedBytes: owned, ExportBytes: exported, QuadCount: quads, VertexCount: vertices, IndexCount: indices}, nil
}
func within(c Cost, points uint64, l Limits) error {
	if points > l.MaxPoints || c.QuadCount > l.MaxQuads || c.OwnedBytes > l.MaxOwnedBytes || c.ExportBytes > l.MaxExportBytes {
		return fault(CapacityExceeded, "cost", "候选数量或完整自有/本次导出超过显式预算")
	}
	if c.OwnedBytes > uint64(^uint(0)>>1) || c.ExportBytes > uint64(^uint(0)>>1) {
		return fault(CapacityExceeded, "cost", "逻辑分配超出本机整数域")
	}
	return nil
}

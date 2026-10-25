package special

import (
	"runtime"
	"unsafe"
)

// VisitOwnedAllocations仅给动态正文票据；固定universe图像/GEOS由冷资源账强持。
func (d *Definition) VisitOwnedAllocations(yield func(LayerAllocation) error) error {
	if d == nil || yield == nil {
		return fail(InvalidInput, "owned", 0, "缺运行根或票据接收器")
	}
	var seen [20]LayerAllocation
	count := 0
	put := func(id uintptr, n uint64) error {
		if id == 0 || n == 0 {
			return nil
		}
		for _, q := range seen[:count] {
			if q.Identity == id && q.Bytes == n {
				return nil
			}
		}
		if count >= len(seen) {
			return fail(CapacityExceeded, "owned", 0, "当前/唯一cold票据超固定目录")
		}
		seen[count] = LayerAllocation{id, n}
		count++
		return yield(LayerAllocation{id, n})
	}
	for _, root := range [2]*Definition{d, d.provenance} {
		if root == nil {
			continue
		}
		if e := put(uintptr(unsafe.Pointer(root)), uint64(unsafe.Sizeof(*root))); e != nil {
			return e
		}
		items := [...]LayerAllocation{
			{uintptr(unsafe.Pointer(unsafe.SliceData(root.raw))), uint64(cap(root.raw)) * uint64(unsafe.Sizeof(RawInfo{}))},
			{uintptr(unsafe.Pointer(unsafe.SliceData(root.runtime))), uint64(cap(root.runtime)) * uint64(unsafe.Sizeof(RuntimeInfo{}))},
			{uintptr(unsafe.Pointer(unsafe.SliceData(root.handles))), uint64(cap(root.handles)) * uint64(unsafe.Sizeof(Handle{}))},
			{uintptr(unsafe.Pointer(unsafe.SliceData(root.runtimeImage))), uint64(cap(root.runtimeImage)) * 4},
			{uintptr(unsafe.Pointer(unsafe.SliceData(root.types))), uint64(cap(root.types)) * 4},
			{uintptr(unsafe.Pointer(unsafe.SliceData(root.images))), uint64(cap(root.images)) * uint64(unsafe.Sizeof(imagePage{}))},
			{uintptr(unsafe.Pointer(unsafe.SliceData(root.diagnostics))), uint64(cap(root.diagnostics)) * uint64(unsafe.Sizeof(Diagnostic{}))},
			{*(*uintptr)(unsafe.Pointer(&root.coverage)), uint64(len(root.coverage)) * coverageEntryBytes},
		}
		for _, q := range items {
			if e := put(q.Identity, q.Bytes); e != nil {
				return e
			}
		}
	}
	runtime.KeepAlive(d)
	return nil
}
func (d *Definition) DynamicOwnedBytes() uint64 {
	var n uint64
	if d != nil {
		_ = d.VisitOwnedAllocations(func(a LayerAllocation) error { n += a.Bytes; return nil })
	}
	return n
}
func (d *Definition) MutationUpper() uint64 {
	if d == nil {
		return 0
	}
	n := uint64(len(d.runtime) + 1)
	return d.DynamicOwnedBytes() + n*(uint64(unsafe.Sizeof(RuntimeInfo{}))+uint64(unsafe.Sizeof(Handle{}))+64) + uint64(len(d.coverage))*coverageEntryBytes + 4096
}
func (d *Definition) checkMutation() error {
	if d == nil || d.universe == nil {
		return fail(MissingResource, "mutation", 0, "缺运行universe")
	}
	if d.DynamicOwnedBytes()+d.MutationUpper() > d.universe.limits.MaxOwnedBytes {
		return fail(CapacityExceeded, "mutation", 0, "旧根/候选/临时目录峰值不足")
	}
	return nil
}

package water

import (
	"fmt"
	"math"
	"unsafe"
)

// Changes只扫描真实COW页；记录携带已知位，历史不得用7B重新制造28B正文。
func (v *NativePointView) Changes(before *NativePointView, limits NativePointLimits) ([]NativePointWrite, error) {
	if v == nil || before == nil || !validNativeLimits(limits) || v.info.SourceSHA != before.info.SourceSHA || v.info.Width != before.info.Width || v.info.Height != before.info.Height {
		return nil, invalid("原生记录差分源不符")
	}
	var count, work uint64
	for i, p := range v.pages {
		if p == before.pages[i] && v.specialCoverage == before.specialCoverage {
			continue
		}
		for j := range p.records {
			slot := uint32(i*256 + j)
			if slot >= v.info.PointCount {
				break
			}
			work++
			if work > limits.MaxWorkSteps {
				return nil, fmt.Errorf("%w：原生记录差分工作超限", ErrUnsupported)
			}
			r, _ := v.Record(slot)
			old, _ := before.Record(slot)
			if r != old {
				count++
			}
		}
	}
	bytes := count * uint64(unsafe.Sizeof(NativePointWrite{}))
	owned, e := NativePointsOwnedBytes([]*NativePointView{before, v})
	if e != nil {
		return nil, e
	}
	if owned > limits.MaxOwnedBytes || bytes > limits.MaxOwnedBytes-owned {
		return nil, fmt.Errorf("%w：原生记录差分峰值超限", ErrUnsupported)
	}
	out := make([]NativePointWrite, 0, count)
	for i, p := range v.pages {
		if p == before.pages[i] && v.specialCoverage == before.specialCoverage {
			continue
		}
		for j := range p.records {
			slot := uint32(i*256 + j)
			if slot >= v.info.PointCount {
				break
			}
			r, _ := v.Record(slot)
			old, _ := before.Record(slot)
			if r != old {
				out = append(out, NativePointWrite{SourceSlot: slot, TargetSlot: slot, Before: old, After: r})
			}
		}
	}
	return out, nil
}

func (v *NativePointView) Apply(writes []NativePointWrite, limits NativePointLimits) (NativePointPatch, error) {
	if v == nil || !validNativeLimits(limits) || uint64(len(writes)) > limits.MaxWorkSteps {
		return NativePointPatch{}, invalid("原生点候选或工作预算无效")
	}
	if len(writes) == 0 {
		return NativePointPatch{Next: v, OwnedBytes: v.info.OwnedBytes}, nil
	}
	// 页集合上界与整段trace在任何make前预扣；旧页与新整页同时存活。
	upper := uint64(len(writes))
	if upper > uint64(len(v.pages)) {
		upper = uint64(len(v.pages))
	}
	workspace := uint64(len(v.pages))*8 + upper*(uint64(unsafe.Sizeof(nativePointPage{}))+64) + uint64(len(writes))*uint64(unsafe.Sizeof(NativePointWrite{})) + uint64(unsafe.Sizeof(NativePointView{}))
	if v.info.OwnedBytes > limits.MaxOwnedBytes || workspace > limits.MaxOwnedBytes-v.info.OwnedBytes {
		return NativePointPatch{}, fmt.Errorf("%w：原生点旧根与候选峰值超预算", ErrUnsupported)
	}
	n := *v
	n.pages = append([]*nativePointPage(nil), v.pages...)
	changed := map[uint32]bool{}
	for _, w := range writes {
		if w.SourceSlot >= v.info.PointCount || w.TargetSlot >= v.info.PointCount {
			return NativePointPatch{}, invalid("原生写源或目标越界")
		}
		before, e := n.Record(w.TargetSlot)
		if e != nil || before != w.Before {
			return NativePointPatch{}, invalid("原生写Before与实际前驱不符")
		}
		if w.DirtyMask != 0 && w.After.Words[1]&0x3ffff != w.TargetSlot {
			return NativePointPatch{}, invalid("原生writer目标不是record低18")
		}
		page := w.TargetSlot >> 8
		if !changed[page] {
			p := new(nativePointPage)
			*p = *n.pages[page]
			n.pages[page] = p
			changed[page] = true
		}
		after := w.After
		after.Slot = w.TargetSlot
		if w.DirtyMask != 0 {
			after.Words[2] = after.Words[2]&0x00ffffff | before.Words[2]&0xff000000
			after.KnownMask[2] = after.KnownMask[2]&0x00ffffff | before.KnownMask[2]&0xff000000
		}
		if before.KnownMask[3]&0x08 != 0 {
			n.specialKnown--
			if before.Words[3]&0x08 != 0 {
				n.specialCovered--
			}
		}
		if after.KnownMask[3]&0x08 != 0 {
			n.specialKnown++
			if after.Words[3]&0x08 != 0 {
				n.specialCovered++
			}
		}
		if n.specialCoverage != nil {
			p := n.pages[page]
			if p.coverageGeneration != n.specialGeneration {
				p.coverageGeneration = n.specialGeneration
				p.coverageOverride = [4]uint64{}
			}
			p.coverageOverride[byte(w.TargetSlot)>>6] |= uint64(1) << (w.TargetSlot & 63)
		}
		n.pages[page].records[byte(w.TargetSlot)] = after
	}
	for page := range changed {
		sealNativePage(n.pages[page])
	}
	n.seal()
	return NativePointPatch{Next: &n, Writes: append([]NativePointWrite(nil), writes...), OwnedBytes: n.info.OwnedBytes, ExportBytes: uint64(len(writes)) * uint64(unsafe.Sizeof(NativePointWrite{}))}, nil
}

// 有界根目录与物理页并集，不复制record正文，也不按阶段重复计共享页。
func NativePointsOwnedBytes(roots []*NativePointView) (uint64, error) {
	if len(roots) > 64 {
		return 0, invalid("原生点根并集超有界目录")
	}
	var bytes uint64
	for i, r := range roots {
		if r == nil {
			continue
		}
		duplicate := false
		for _, q := range roots[:i] {
			duplicate = duplicate || q == r
		}
		if duplicate {
			continue
		}
		bytes += uint64(unsafe.Sizeof(*r)) + uint64(cap(r.pages))*8
		if r.specialCoverage != nil {
			seen := false
			for _, q := range roots[:i] {
				if q != nil && q.specialCoverage == r.specialCoverage {
					seen = true
					break
				}
			}
			if !seen {
				bytes += nativeSpecialCoverageBytes(r.specialCoverage)
			}
		}
		// 私有Compile/Apply只在固定下标共享页，不会跨下标重排同一物理页。
		for j, p := range r.pages {
			seen := false
			for _, q := range roots[:i] {
				if q != nil && j < len(q.pages) && q.pages[j] == p {
					seen = true
					break
				}
			}
			if !seen {
				bytes += uint64(unsafe.Sizeof(*p))
			}
		}
		if bytes > 512<<20 {
			return 0, fmt.Errorf("%w：原生点并集超上限", ErrUnsupported)
		}
	}
	return bytes, nil
}

// 目录使用一个可复用的开地址指针表；按页下标逐轮去重，工作量随实际访问数增长。
// 返回目录首次分配上界，调用者须先合入命令候选信用。
func NativePointsOwnedManyWorkspace(roots []*NativePointView, limits NativePointLimits) (uint64, error) {
	if !validNativeLimits(limits) || uint64(len(roots)) > limits.MaxWorkSteps {
		return 0, invalid("多前缀目录或工作界无效")
	}
	count := uint64(len(roots))
	capacity := uint64(1)
	if count > math.MaxUint64/2 {
		return 0, invalid("多前缀目录溢出")
	}
	for capacity < 2*count {
		if capacity > math.MaxUint64/2 {
			return 0, invalid("多前缀目录溢出")
		}
		capacity *= 2
	}
	if capacity > uint64(int(^uint(0)>>1))/uint64(unsafe.Sizeof(unsafe.Pointer(nil))) {
		return 0, invalid("多前缀目录超地址域")
	}
	maxPages := uint64(0)
	for _, r := range roots {
		if r != nil {
			maxPages = max(maxPages, uint64(len(r.pages)))
		}
	}
	if maxPages > math.MaxUint64-2 || count != 0 && maxPages+2 > limits.MaxWorkSteps/count {
		return 0, invalid("多前缀扫描超工作界")
	}
	visits := count * (maxPages + 2)
	if maxPages == math.MaxUint64 || maxPages+1 > math.MaxUint64/capacity || capacity*(maxPages+1) > limits.MaxWorkSteps-visits {
		return 0, invalid("多前缀清目录超工作界")
	}
	bytes := capacity * uint64(unsafe.Sizeof(unsafe.Pointer(nil)))
	if bytes > limits.MaxOwnedBytes {
		return 0, invalid("多前缀目录分配超预算")
	}
	return bytes, nil
}

func NativePointsOwnedManyBytes(roots []*NativePointView, limits NativePointLimits) (uint64, error) {
	workspace, e := NativePointsOwnedManyWorkspace(roots, limits)
	if e != nil {
		return 0, e
	}
	table := make([]unsafe.Pointer, int(workspace/uint64(unsafe.Sizeof(unsafe.Pointer(nil)))))
	var owned, work uint64
	insert := func(p unsafe.Pointer) (bool, error) {
		if p == nil {
			return false, nil
		}
		slot := (uint64(uintptr(p)>>3) * 0x9e3779b97f4a7c15) & uint64(len(table)-1)
		for {
			work++
			if work > limits.MaxWorkSteps {
				return false, invalid("多前缀指针表超工作界")
			}
			if table[slot] == p {
				return false, nil
			}
			if table[slot] == nil {
				table[slot] = p
				return true, nil
			}
			slot = (slot + 1) & uint64(len(table)-1)
		}
	}
	add := func(n uint64) error {
		if n > math.MaxUint64-owned || n > limits.MaxOwnedBytes-workspace-owned {
			return invalid("多前缀实际页并集超预算")
		}
		owned += n
		return nil
	}
	maxPages := 0
	for _, r := range roots {
		if r == nil {
			continue
		}
		fresh, e := insert(unsafe.Pointer(r))
		if e != nil {
			return 0, e
		}
		if fresh {
			if uint64(cap(r.pages)) > math.MaxUint64/8 {
				return 0, invalid("多前缀页目录溢出")
			}
			if e = add(uint64(unsafe.Sizeof(*r)) + uint64(cap(r.pages))*8); e != nil {
				return 0, e
			}
		}
		maxPages = max(maxPages, len(r.pages))
	}
	clearRound := func() error {
		if uint64(len(table)) > limits.MaxWorkSteps-work {
			return invalid("多前缀清目录超工作界")
		}
		work += uint64(len(table))
		clear(table)
		return nil
	}
	if e = clearRound(); e != nil {
		return 0, e
	}
	for _, r := range roots {
		if r == nil || r.specialCoverage == nil {
			continue
		}
		fresh, e := insert(unsafe.Pointer(r.specialCoverage))
		if e != nil {
			return 0, e
		}
		if fresh {
			if e = add(nativeSpecialCoverageBytes(r.specialCoverage)); e != nil {
				return 0, e
			}
		}
	}
	for page := 0; page < maxPages; page++ {
		if e = clearRound(); e != nil {
			return 0, e
		}
		for _, r := range roots {
			if r == nil || page >= len(r.pages) {
				continue
			}
			fresh, e := insert(unsafe.Pointer(r.pages[page]))
			if e != nil {
				return 0, e
			}
			if fresh {
				if e = add(uint64(unsafe.Sizeof(*r.pages[page]))); e != nil {
					return 0, e
				}
			}
		}
	}
	return owned, nil
}

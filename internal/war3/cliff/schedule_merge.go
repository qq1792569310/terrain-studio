package cliff

// scheduleSurfaceMerge 把逐块维护的HeightPatch并入整笔Surface：结果与原逐项appendUnique相同
// （首次出现序、去重），成员判断改用集合。整图bootstrap的ChangedSurfaceCells可达数十万，线性查重是平方级。
// 集合只随本笔prepareSchedule存活，dst的四个列表只经merge追加。
type scheduleSurfaceMerge struct {
	native, reverse, touched, cells map[uint32]struct{}
}

func (m *scheduleSurfaceMerge) merge(dst *HeightPatch, src HeightPatch) {
	dst.CopiedBytes += src.CopiedBytes
	dst.NativeVisits = appendUniqueSet(dst.NativeVisits, src.NativeVisits, &m.native)
	dst.ReverseVisits = appendUniqueSet(dst.ReverseVisits, src.ReverseVisits, &m.reverse)
	dst.Touched = appendUniqueSet(dst.Touched, src.Touched, &m.touched)
	dst.ChangedSurfaceCells = appendUniqueSet(dst.ChangedSurfaceCells, src.ChangedSurfaceCells, &m.cells)
	dst.PointNormals = append(dst.PointNormals, src.PointNormals...)
	dst.DisplayDelta = append(dst.DisplayDelta, src.DisplayDelta...)
}

func appendUniqueSet[T ~uint32](dst, src []T, seen *map[uint32]struct{}) []T {
	if *seen == nil {
		*seen = make(map[uint32]struct{}, len(dst)+len(src))
		for _, id := range dst {
			(*seen)[uint32(id)] = struct{}{}
		}
	}
	for _, id := range src {
		if _, ok := (*seen)[uint32(id)]; !ok {
			(*seen)[uint32(id)] = struct{}{}
			dst = append(dst, id)
		}
	}
	return dst
}

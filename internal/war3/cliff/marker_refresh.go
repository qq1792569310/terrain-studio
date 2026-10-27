package cliff

import "math"

// MarkerRefreshRect把560280的row/col输入换成规范半开矩形；不持有marker正文。
type MarkerRefreshRect struct{ ClearRawRect, SetSourceCellRect [4]uint32 }

func NormalizeMarkerRefresh(width, height uint32, rowsCols [4]int64) (MarkerRefreshRect, error) {
	var out MarkerRefreshRect
	if width == 0 || height == 0 || width > math.MaxUint32/4 || height > math.MaxUint32/4 || rowsCols[0] > rowsCols[2] || rowsCols[1] > rowsCols[3] {
		return out, fault(InvalidInput, "marker-rect", "刷新输入或尺寸无效")
	}
	for _, v := range rowsCols {
		if v == math.MinInt64 || v == math.MaxInt64 {
			return out, fault(InvalidInput, "marker-rect", "扩边溢出")
		}
	}
	r0, c0 := max(int64(0), rowsCols[0]-1), max(int64(0), rowsCols[1]-1)
	r1, c1 := min(int64(height), rowsCols[2]+1), min(int64(width), rowsCols[3]+1)
	if r0 > int64(height) || c0 > int64(width) || r1 < 0 || c1 < 0 || r0 > r1 || c0 > c1 {
		return out, fault(InvalidInput, "marker-rect", "刷新域不在地图内")
	}
	out.SetSourceCellRect = [4]uint32{uint32(c0), uint32(r0), uint32(c1), uint32(r1)}
	x0, y0, x1, y1 := 4*c0+3, 4*r0+3, 4*c1-3, 4*r1-3
	if x0 < x1 && y0 < y1 {
		out.ClearRawRect = [4]uint32{uint32(x0), uint32(y0), uint32(x1), uint32(y1)}
	}
	return out, nil
}

// MarkerSetHalo只向本次Set矩形内部扩展；清域为空仍可有真实置位。
func MarkerSetHalo(set [4]uint32, x, y uint32) ([4]uint32, error) {
	if set[0] > set[2] || set[1] > set[3] || set[2] > math.MaxUint32/4 || set[3] > math.MaxUint32/4 || x < set[0] || x >= set[2] || y < set[1] || y >= set[3] {
		return [4]uint32{}, fault(InvalidInput, "marker-halo", "源格不在Set域")
	}
	return [4]uint32{uint32(max(int64(4*set[0]), int64(4*x)-1)), uint32(max(int64(4*set[1]), int64(4*y)-1)), min(4*set[2], 4*x+5), min(4*set[3], 4*y+5)}, nil
}

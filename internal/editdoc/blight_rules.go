package editdoc

import "fmt"

// BlightGroundRule逐项对应完整原palette，缺行与存在但非法的资源由冷入口分型。
type BlightGroundRule struct {
	ID       [4]byte
	Present  bool
	Priority int32
}

type BlightBrushRules struct {
	Ground []BlightGroundRule
	DCT    [25]int32
}

// BuildBlightDCT为原5ED2B0唯一25项布局，保完整signed原值，不裁概率。
func BuildBlightDCT(s1, s2, sd, d1, d2 int32) [25]int32 {
	return [25]int32{
		d2, sd, s2, sd, d2,
		sd, d1, s1, d1, sd,
		s2, s1, 100, s1, s2,
		sd, d1, s1, d1, sd,
		d2, sd, s2, sd, d2,
	}
}

func cloneBlightRules(r *BlightBrushRules) (*BlightBrushRules, error) {
	if r == nil {
		return nil, nil
	}
	dct := r.DCT
	if dct != BuildBlightDCT(dct[7], dct[2], dct[1], dct[6], dct[0]) {
		return nil, fmt.Errorf("%w：荒芜DCT布局不是原25项", ErrInvalidEdit)
	}
	return &BlightBrushRules{Ground: append([]BlightGroundRule(nil), r.Ground...), DCT: dct}, nil
}

// 冷Open扫描完整N项，保原1000初值、strict小于、byte截断再由写点取low4。
func blightPalette(r *BrushRules, ids [][4]byte) (byte, error) {
	if r == nil || r.Blight == nil {
		return 0, nil
	}
	if len(r.Blight.Ground) != len(ids) {
		return 0, fmt.Errorf("%w：荒芜规则与完整地面palette长度不同", ErrInvalidEdit)
	}
	best, selected := int32(1000), 0
	for index, row := range r.Blight.Ground {
		if row.ID != ids[index] {
			return 0, fmt.Errorf("%w：荒芜规则第%d项与原palette错位", ErrInvalidEdit, index)
		}
		if row.Present && row.Priority < best {
			best, selected = row.Priority, index
		}
	}
	return byte(selected), nil
}

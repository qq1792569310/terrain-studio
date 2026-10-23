package sceneimport

import (
	"encoding/hex"
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// R2已按原DOO尾表原序准备，直接适配不二次读包、不按普通模型可绘资格过滤。
func cliffSpecial(rules []editdoc.TerrainDoodadPathingRule) ([]cliff.SpecialTerrain, error) {
	out := make([]cliff.SpecialTerrain, len(rules))
	for n, r := range rules {
		v := cliff.SpecialTerrain{Ordinal: uint32(n), TypeID: cliff.FourCC(r.TypeID), Variation: r.Variation, X: r.X, Y: r.Y}
		image := r.Image
		if image.Width == 0 && image.Height == 0 && len(image.RGBA) == 0 && image.SourceSHA256 == "" {
			v.KnownNone = true
			out[n] = v
			continue
		}
		if image.Width <= 0 || image.Height <= 0 || uint64(image.Width)*uint64(image.Height) > uint64(^uint(0)>>1)/4 || uint64(len(image.RGBA)) != uint64(image.Width)*uint64(image.Height)*4 {
			return nil, fmt.Errorf("特殊terrain %s/%d footprint尺寸/正文未知", r.TypeID, n)
		}
		sha, e := hex.DecodeString(image.SourceSHA256)
		if e != nil || len(sha) != 32 {
			return nil, fmt.Errorf("特殊terrain %s/%d footprint没有真实SHA", r.TypeID, n)
		}
		v.FootprintWidth, v.FootprintHeight = uint32(image.Width), uint32(image.Height)
		copy(v.FootprintSHA[:], sha)
		out[n] = v
	}
	return out, nil
}

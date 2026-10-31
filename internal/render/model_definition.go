package render

import (
	"sort"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

func modelLayerCount(a ModelAsset) uint32 {
	if a.Definition == nil {
		return 0
	}
	return a.Definition.Info().LayerCount
}

// 两类消费者共享同一源TEXS；原索引顺序与纹理内容去重无关。
func modelTextureIDs(a ModelAsset) []uint32 {
	ids := make(map[uint32]bool)
	if a.Definition != nil {
		for _, r := range a.Definition.TextureRequirements() {
			ids[r.TextureID] = true
		}
	}
	out := make([]uint32, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func modelGeometry(a ModelAsset) mdx.ClassicGeometry {
	if a.Definition == nil {
		return mdx.ClassicGeometry{}
	}
	return a.Definition.ExportGeometry()
}

func sameModelDefinitions(g *modelGPU, a ModelAsset) bool {
	if (g.definition == nil) != (a.Definition == nil) || (g.pre2 == nil) != (a.PRE2 == nil) {
		return false
	}
	if (g.ribbon == nil) != (a.Ribbon == nil) || a.Ribbon != nil && g.ribbon.Info().Key != a.Ribbon.Info().Key {
		return false
	}
	if (g.attachments == nil) != (a.Attachments == nil) || a.Attachments != nil && g.attachments.Info().Key != a.Attachments.Info().Key {
		return false
	}
	if (g.prem == nil) != (a.PREM == nil) || a.PREM != nil && g.prem.Info().Key != a.PREM.Info().Key {
		return false
	}
	return (a.Definition == nil || g.definition.Info().Key == a.Definition.Info().Key) && (a.PRE2 == nil || g.pre2.Info().Key == a.PRE2.Info().Key)
}

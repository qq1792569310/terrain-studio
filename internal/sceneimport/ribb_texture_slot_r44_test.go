package sceneimport

import (
	"terrainstudiokaijuv3/internal/render"
)

func r44SceneRibbonTextureSlotSource(base render.LogicalSourceKey, hasRibbon bool) render.LogicalSourceKey {
	if !hasRibbon {
		return base
	}
	return render.LogicalSourceKey(r38SceneProtocol("game-ribb-texture-slot-source-v1", base))
}

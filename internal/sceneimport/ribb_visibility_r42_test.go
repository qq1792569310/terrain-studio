package sceneimport

import (
	"terrainstudiokaijuv3/internal/render"
)

func r42SceneRibbonSource(base render.LogicalSourceKey, hasRibbon bool) render.LogicalSourceKey {
	if !hasRibbon {
		return base
	}
	return render.LogicalSourceKey(r38SceneProtocol("game-ribb-visibility-source-v1", base))
}

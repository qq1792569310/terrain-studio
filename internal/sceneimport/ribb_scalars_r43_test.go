package sceneimport

import (
	"terrainstudiokaijuv3/internal/render"
)

func r43SceneRibbonScalarSource(base render.LogicalSourceKey, hasRibbon bool) render.LogicalSourceKey {
	if !hasRibbon {
		return base
	}
	return render.LogicalSourceKey(r38SceneProtocol("game-ribb-scalars-source-v3", base))
}

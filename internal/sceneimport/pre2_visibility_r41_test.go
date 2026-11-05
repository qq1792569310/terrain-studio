package sceneimport

import (
	"terrainstudiokaijuv3/internal/render"
)

func r41SceneVisibilitySource(base render.LogicalSourceKey, hasPRE2 bool) render.LogicalSourceKey {
	if !hasPRE2 {
		return base
	}
	return render.LogicalSourceKey(r38SceneProtocol("game-pre2-visibility-source-v1", base))
}

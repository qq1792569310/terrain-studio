package app

import (
	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
)

// 帧资源仍由Renderer的Completion和Lease持有，安装前暂不捕获旧场景。
type historyFrameSource struct {
	*render.Renderer
	controller *Controller
}

func (s *historyFrameSource) CaptureSceneFrame(frame engine.RenderFrame) ([]rendering.SceneFramePacket, error) {
	s.controller.mu.RLock()
	waiting := s.controller.loadingBeforeInstallLocked()
	s.controller.mu.RUnlock()
	if waiting {
		return nil, nil
	}
	return s.Renderer.CaptureSceneFrame(frame)
}

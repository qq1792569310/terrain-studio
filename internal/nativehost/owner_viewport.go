package nativehost

import "terrainstudiokaijuv3/internal/app"

// owner帧是唯一的尺寸发布者，始终使用与renderer相同的drawable来源。
// 原生客户区查询只决定暂停/调整状态，不能与drawable交替回写相机尺寸。
func ownerViewport(state app.HostLifecycle, width, height int32) (app.HostLifecycle, int, int) {
	if width <= 0 || height <= 0 {
		state = app.HostSuspended
	}
	return state, int(width), int(height)
}

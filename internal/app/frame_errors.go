package app

import "terrainstudiokaijuv3/internal/render"

// currentRenderError不修改renderer的原始失败记录；只判定高层是否仍须显示为当前失败。
func currentRenderError(status render.Status) *render.FrameError {
	err := status.LastError
	if err == nil || err.RecoverRequired || status.Closed {
		return err
	}
	if status.Suspended && err.Stage == "presentation" {
		return nil
	}
	switch err.Stage {
	case "capture", "recording", "submission", "readback", "presentation":
	default:
		return err
	}
	receipt := status.LastPresented
	if receipt == nil || err.Identity.DocID == "" || err.Identity.Scene == 0 || err.Identity.Token == 0 {
		return err
	}
	id := receipt.Identity
	if id.DocID != status.DocID || id.Scene != status.Scene || id.Revision != status.AppliedRevision || id.CameraRevision != status.View.Revision || id.EnvironmentRevision != status.EnvironmentRevision || id.SimulationRevision == 0 || id.SimulationRevision != status.DesiredSimulationRevision || id.SampleSerial == 0 ||
		id.DocID != err.Identity.DocID || id.Scene != err.Identity.Scene || id.Token <= err.Identity.Token || id.Token > status.LastToken || id.View == 0 || id.ViewEpoch == 0 ||
		receipt.Width != status.View.Width || receipt.Height != status.View.Height || receipt.Submission == 0 || receipt.DeviceEpoch == 0 || receipt.CompletedUTC.IsZero() || receipt.PresentedUTC.IsZero() {
		return err
	}
	if err.Submission != 0 && receipt.Submission <= err.Submission {
		return err
	}
	// 后续匹配帧已真实完成并呈现，只把该非致命帧失败降为历史；原Status仍可查询。
	return nil
}

func snapshotError(authorError string, status render.Status) string {
	err := currentRenderError(status)
	if err == nil {
		return authorError
	}
	message := "画面更新失败：" + err.Message
	if err.RecoverRequired {
		message = "画面需要冷恢复：" + err.Message
	}
	if authorError != "" {
		message += "；作者/加载操作：" + authorError
	}
	return message
}

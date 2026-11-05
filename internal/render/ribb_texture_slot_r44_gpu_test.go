package render_test

import (
	"testing"

	v3 "terrainstudiokaijuv3/internal/render"
)

// 仅FX共同头重封；三次真实pose在capture前已发布，有界等待不得再出生。
func r44GPUCapture(t *testing.T, h *gpuHarness, rt *v3.R42VisibilityRuntime) v3.CaptureResult {
	t.Helper()
	const id = "R44唯一图集槽读回"
	status := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: status.DocID, ID: id, Revision: status.AppliedRevision, CameraRevision: status.View.Revision, EnvironmentRevision: status.EnvironmentRevision, SimulationRevision: status.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		if err := h.renderer.PrepareModelFrame(v3.R44TestInput(t, rt, h.renderer)); err != nil {
			t.Fatal("R44重封实际FX失败", err)
		}
		h.host.Render()
		if err := h.host.SceneFrameError(); err != nil {
			t.Fatal(err)
		}
		if err := h.device.PollSceneCompletions(); err != nil {
			t.Fatal(err)
		}
		c, ok := h.renderer.CaptureResult(id)
		if !ok || c.State == v3.CaptureFailed {
			t.Fatal("R44唯一capture失败", c.Error)
		}
		if c.State == v3.CaptureCompleted {
			r := c.Receipt
			if r == nil || r.Identity.DocID != status.DocID || r.Identity.Revision != status.AppliedRevision || r.Identity.CameraRevision != status.View.Revision || r.Identity.EnvironmentRevision != status.EnvironmentRevision || r.Identity.SimulationRevision != status.DesiredSimulationRevision || r.Submission == 0 || r.DeviceEpoch == 0 || r.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || r.FlightSlot >= r.FlightCount || c.Width != 512 || c.Height != 512 || len(c.RGBA) != 512*512*4 {
				t.Fatal("R44实际fence/present/flight身份不符", r)
			}
			h.renderer.ReleaseCapture(id)
			return c
		}
	}
	t.Fatal("R44唯一capture等待超界")
	return v3.CaptureResult{}
}

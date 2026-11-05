package render_test

import (
	"testing"

	v3 "terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func r37GPUCapture(t *testing.T, h *gpuHarness, assets map[v3.ObjectID]v3.ModelAsset, times map[v3.ObjectID]mdx.ClassicTime, rt *v3.R16TestRuntime) v3.CaptureResult {
	t.Helper()
	const id = "R37唯一节点算术读回"
	s := h.renderer.Status()
	if err := h.renderer.RequestCapture(v3.CaptureRequest{DocID: s.DocID, ID: id, Revision: s.AppliedRevision, CameraRevision: s.View.Revision, EnvironmentRevision: s.EnvironmentRevision, SimulationRevision: s.DesiredSimulationRevision}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64; i++ {
		if err := h.renderer.PrepareModelFrame(v3.R37TestFrozenInput(t, h.renderer, assets, times, rt)); err != nil {
			t.Fatal(err)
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
			t.Fatal("R37唯一capture失败", c.Error)
		}
		if c.State == v3.CaptureCompleted {
			if c.Receipt == nil || c.Receipt.Identity.DocID != s.DocID || c.Receipt.Identity.Revision != s.AppliedRevision || c.Receipt.Identity.CameraRevision != s.View.Revision || c.Receipt.Identity.EnvironmentRevision != s.EnvironmentRevision || c.Receipt.Identity.SimulationRevision != s.DesiredSimulationRevision || c.Receipt.Submission == 0 || c.Receipt.DeviceEpoch == 0 || c.Receipt.FlightCount != uint32(len(h.device.LogicalDevice.SwapChain.Images)) || c.Receipt.FlightSlot >= c.Receipt.FlightCount || len(c.RGBA) != 512*512*4 {
				t.Fatal("R37完成/呈现/flight强门错误", c.Receipt)
			}
			h.renderer.ReleaseCapture(id)
			return c
		}
	}
	t.Fatal("R37有界capture未完成", h.renderer.Status())
	return v3.CaptureResult{}
}

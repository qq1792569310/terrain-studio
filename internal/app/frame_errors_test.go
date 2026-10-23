package app

import (
	"strings"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
)

func recoveredFrameFixture() render.Status {
	return render.Status{DocID: "doc", Scene: 7, AppliedRevision: 3, DesiredSimulationRevision: 1, LastToken: 22, View: render.ViewState{Revision: 4, Width: 800, Height: 600},
		LastError:     &render.FrameError{Stage: "presentation", Identity: render.FrameIdentity{DocID: "doc", Scene: 7, Token: 1, Revision: 1, View: 1, ViewEpoch: 1, CameraRevision: 1}, Submission: 1, Message: "宿主未成功呈现此帧"},
		LastPresented: &render.Receipt{Identity: render.FrameIdentity{DocID: "doc", Scene: 7, Token: 20, Revision: 3, View: 1, ViewEpoch: 2, CameraRevision: 4, SimulationRevision: 1, SampleSerial: 5}, Submission: 20, DeviceEpoch: 1, Width: 800, Height: 600, CompletedUTC: time.Unix(1, 0).UTC(), PresentedUTC: time.Unix(2, 0).UTC()}}
}

func TestControllerFrameErrorNeedsCurrentSuccessfulReceipt(t *testing.T) {
	if currentRenderError(recoveredFrameFixture()) != nil {
		t.Fatal("后续真实匹配帧未将旧非致命错误降为历史")
	}
	for _, tc := range []struct {
		name  string
		alter func(*render.Status)
	}{
		{"未成功呈现", func(s *render.Status) { s.LastPresented = nil }},
		{"错文档", func(s *render.Status) { s.LastPresented.Identity.DocID = "other" }},
		{"错场景", func(s *render.Status) { s.LastPresented.Identity.Scene++ }},
		{"旧作者代", func(s *render.Status) { s.LastPresented.Identity.Revision-- }},
		{"旧相机", func(s *render.Status) { s.LastPresented.Identity.CameraRevision-- }},
		{"同token", func(s *render.Status) { s.LastPresented.Identity.Token = 1 }},
		{"未完成fence", func(s *render.Status) { s.LastPresented.CompletedUTC = time.Time{} }},
		{"旧尺寸", func(s *render.Status) { s.LastPresented.Width-- }},
		{"需要冷恢复", func(s *render.Status) { s.LastError.RecoverRequired = true }},
		{"未知阶段", func(s *render.Status) { s.LastError.Stage = "unknown" }},
		{"未知错误身份", func(s *render.Status) { s.LastError.Identity.Token = 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := recoveredFrameFixture()
			tc.alter(&s)
			if currentRenderError(s) == nil {
				t.Fatal("证据不足却清除了当前失败")
			}
		})
	}
}

func TestControllerFrameRecoveryPreservesAuthorFailureAndRawHistory(t *testing.T) {
	s := recoveredFrameFixture()
	original := *s.LastError
	if got := snapshotError("作者CAS失败", s); got != "作者CAS失败" {
		t.Fatalf("成功帧掩盖作者错误：%s", got)
	}
	if *s.LastError != original {
		t.Fatal("原始renderer失败记录被改写")
	}
	s.LastError.RecoverRequired = true
	got := snapshotError("保存失败", s)
	if !strings.Contains(got, "画面需要冷恢复") || !strings.Contains(got, "保存失败") {
		t.Fatalf("当前GPU错误或作者失败被覆盖：%s", got)
	}
}

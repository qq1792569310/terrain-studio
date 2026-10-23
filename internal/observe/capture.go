package observe

import (
	"fmt"
	"net/http"
	"strings"

	"terrainstudiokaijuv3/internal/render"
)

type captureEntry struct {
	request           render.CaptureRequest
	result            render.CaptureResult
	png               *PNGReceipt
	terminal          bool
	released          bool
	borrowed          int
	deleted           bool
	afterSampleSerial uint64
}

func (s *Server) requestCapture(w http.ResponseWriter, r *http.Request) {
	var request render.CaptureRequest
	if !s.decode(w, r, &request) {
		return
	}
	if !safeID(request.ID) || request.DocID == "" || len(request.DocID) > 128 || request.Revision == 0 || request.CameraRevision == 0 || request.EnvironmentRevision == 0 || request.SimulationRevision == 0 || strings.Contains(request.ID, s.token) || strings.Contains(request.DocID, s.token) {
		s.fail(w, http.StatusBadRequest, "截图身份或版本无效")
		return
	}
	state := s.controller.State()
	if state.Document.DocID != request.DocID || state.Document.Revision != request.Revision || state.Camera.Revision != request.CameraRevision || state.Render.EnvironmentRevision != request.EnvironmentRevision || state.Playback.DocID != request.DocID || state.Playback.SimulationRevision != request.SimulationRevision {
		s.fail(w, http.StatusConflict, "截图文档、作者、相机、环境或运行态版本已变化")
		return
	}
	s.captureMu.Lock()
	defer s.captureMu.Unlock()
	if _, exists := s.usedCaptures[request.ID]; exists {
		s.fail(w, http.StatusConflict, "截图标识在本观察会话内不能复用")
		return
	}
	if len(s.captures) >= limits.CaptureRequests || len(s.usedCaptures) >= limits.CaptureIDs {
		s.fail(w, http.StatusTooManyRequests, "截图请求或标识保留达到上限")
		return
	}
	if err := s.controller.RequestCapture(request); err != nil {
		s.controllerError(w, err)
		return
	}
	entry := &captureEntry{request: request, result: render.CaptureResult{ID: request.ID, State: render.CapturePending}, afterSampleSerial: max(state.Playback.LastSampleSerial, state.Render.ReadySampleSerial)}
	s.captures[request.ID] = entry
	s.usedCaptures[request.ID] = struct{}{}
	s.writeJSON(w, http.StatusAccepted, captureMetadata(entry))
}

func (s *Server) captureRoute(w http.ResponseWriter, r *http.Request) {
	if !s.query(w, r) {
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/captures/"), "/")
	if len(parts) < 1 || len(parts) > 2 || !safeID(parts[0]) {
		s.fail(w, http.StatusNotFound, "截图路径无效")
		return
	}
	id := parts[0]
	if len(parts) == 2 {
		if parts[1] != "png" {
			s.fail(w, http.StatusNotFound, "没有该截图端点")
			return
		}
		switch r.Method {
		case http.MethodGet:
			s.pngHTTP(w, r, id)
		case http.MethodPost:
			s.pngFile(w, r, id)
		default:
			w.Header().Set("Allow", "GET, POST")
			s.fail(w, http.StatusMethodNotAllowed, "PNG端点只接受GET或POST")
		}
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.captureMu.Lock()
		entry := s.captures[id]
		if entry == nil {
			s.captureMu.Unlock()
			s.fail(w, http.StatusNotFound, "截图不在保留窗口")
			return
		}
		s.refreshCaptureLocked(entry)
		metadata := captureMetadata(entry)
		s.captureMu.Unlock()
		s.writeJSON(w, http.StatusOK, metadata)
	case http.MethodDelete:
		s.captureMu.Lock()
		entry := s.captures[id]
		if entry != nil {
			s.discardCaptureLocked(id, entry)
		}
		s.captureMu.Unlock()
		if entry == nil {
			s.fail(w, http.StatusNotFound, "截图不在保留窗口")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, DELETE")
		s.fail(w, http.StatusMethodNotAllowed, "截图端点只接受GET或DELETE")
	}
}

func captureMetadata(entry *captureEntry) captureResponse {
	result := captureResponse{Request: entry.request, ID: entry.result.ID, State: entry.result.State, Width: entry.result.Width, Height: entry.result.Height}
	if entry.result.Receipt != nil {
		receipt := *entry.result.Receipt
		result.Receipt = &receipt
	}
	if entry.result.Error != nil {
		value := *entry.result.Error
		result.Error = &value
	}
	if entry.png != nil {
		value := *entry.png
		result.PNG = &value
	}
	return result
}

func (s *Server) releaseUpstreamLocked(entry *captureEntry) {
	if !entry.released {
		s.controller.ReleaseCapture(entry.request.ID)
		entry.released = true
	}
}

func (s *Server) failCaptureLocked(entry *captureEntry, message string) {
	entry.result = render.CaptureResult{ID: entry.request.ID, State: render.CaptureFailed, Error: &render.FrameError{Stage: "observation", Message: message}}
	entry.terminal = true
	s.releaseUpstreamLocked(entry)
}

// 首次取得终态后即释放 renderer 的结果，服务只保留预算内的自有像素。
func (s *Server) refreshCaptureLocked(entry *captureEntry) {
	if entry.terminal {
		return
	}
	result, ok := s.controller.CaptureResult(entry.request.ID)
	if !ok {
		s.failCaptureLocked(entry, "截图已不属于当前渲染器，需重新请求")
		return
	}
	if result.ID != entry.request.ID {
		s.failCaptureLocked(entry, "截图结果标识不匹配")
		return
	}
	if result.State == render.CapturePending {
		return
	}
	if result.State == render.CaptureFailed {
		result.RGBA = nil
		entry.result = result
		entry.terminal = true
		s.releaseUpstreamLocked(entry)
		return
	}
	if result.State != render.CaptureCompleted || result.Receipt == nil {
		s.failCaptureLocked(entry, "截图没有成功呈现回执")
		return
	}
	receipt := result.Receipt
	identity := receipt.Identity
	if identity.DocID != entry.request.DocID || identity.Revision != entry.request.Revision || identity.CameraRevision != entry.request.CameraRevision || identity.EnvironmentRevision != entry.request.EnvironmentRevision || identity.SimulationRevision != entry.request.SimulationRevision || identity.SampleSerial <= entry.afterSampleSerial || identity.Scene == 0 || identity.Token == 0 || identity.View == 0 || identity.ViewEpoch == 0 || receipt.Submission == 0 || receipt.DeviceEpoch == 0 || receipt.CompletedUTC.IsZero() || receipt.PresentedUTC.IsZero() {
		s.failCaptureLocked(entry, "截图成功回执与请求身份或完成边沿不匹配")
		return
	}
	pixels := uint64(result.Width) * uint64(result.Height)
	if result.Width == 0 || result.Height == 0 || result.Width != receipt.Width || result.Height != receipt.Height || pixels > uint64(limits.CaptureBytes)/4 || pixels*4 != uint64(len(result.RGBA)) {
		s.failCaptureLocked(entry, "截图尺寸、像素正文或单张预算无效")
		return
	}
	if len(result.RGBA) > limits.CaptureMemory-s.pixelBytes {
		s.failCaptureLocked(entry, "观察截图像素内存预算已满，请释放旧结果")
		return
	}
	entry.result = result
	entry.terminal = true
	s.pixelBytes += len(result.RGBA)
	s.releaseUpstreamLocked(entry)
}

func (s *Server) discardCaptureLocked(id string, entry *captureEntry) {
	delete(s.captures, id)
	entry.deleted = true
	s.releaseUpstreamLocked(entry)
	if entry.borrowed == 0 {
		s.pixelBytes -= len(entry.result.RGBA)
		entry.result.RGBA = nil
	}
}

func (s *Server) borrowPixels(id string) (*captureEntry, render.CaptureResult, error) {
	s.captureMu.Lock()
	defer s.captureMu.Unlock()
	entry := s.captures[id]
	if entry == nil {
		return nil, render.CaptureResult{}, fmt.Errorf("截图不在保留窗口")
	}
	s.refreshCaptureLocked(entry)
	if entry.result.State != render.CaptureCompleted {
		return nil, render.CaptureResult{}, fmt.Errorf("截图尚未成功完成")
	}
	entry.borrowed++
	return entry, entry.result, nil
}

func (s *Server) returnPixels(entry *captureEntry) {
	s.captureMu.Lock()
	defer s.captureMu.Unlock()
	entry.borrowed--
	if entry.deleted && entry.borrowed == 0 {
		s.pixelBytes -= len(entry.result.RGBA)
		entry.result.RGBA = nil
	}
}

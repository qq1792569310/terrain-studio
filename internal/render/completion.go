package render

import (
	"fmt"
	"time"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
)

type frameProgress struct {
	identity             FrameIdentity
	width, height        uint32
	image                rendering.SceneResourceRef
	completed, presented bool
	receipt              Receipt
	pixels               []byte
	captures             []string
	residentSummary      rendering.SceneBufferRange
}
type captureEntry struct {
	request             CaptureRequest
	token               uint64
	minimumSampleSerial uint64
	result              CaptureResult
}

func sameIdentity(a FrameIdentity, b rendering.SceneFrameIdentity) bool {
	return a.Scene == b.Scene && a.Token == b.Token && a.Revision == b.Revision && a.View == b.View && a.ViewEpoch == b.ViewEpoch
}

func (r *Renderer) failFrame(token uint64, stage string, serial uint64, err error, recover bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failFrameLocked(token, stage, serial, err, recover)
}
func (r *Renderer) failFrameLocked(token uint64, stage string, serial uint64, err error, recover bool) {
	f := r.progress[token]
	if f == nil {
		return
	}
	e := &FrameError{Stage: stage, Identity: f.identity, Submission: serial, Message: err.Error(), RecoverRequired: recover}
	if r.status.LastError == nil || !r.status.LastError.RecoverRequired {
		r.status.LastError = e
	}
	for _, id := range f.captures {
		if c := r.captures[id]; c != nil {
			// 全局保留首个冷恢复原因，每个截图仍记录自己这次完成的错误。
			v := *e
			c.result.State = CaptureFailed
			c.result.Error = &v
		}
	}
	delete(r.progress, token)
}

func (r *Renderer) CompleteSceneFrame(value rendering.SceneFrameCompletion) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if lease := r.modelLeases[value.Identity.Token]; lease != nil && sameIdentity(lease.identity, value.Identity) {
		// FW读回失败只在真实fence完成后产生；未知提交失败仍等待关闭的teardown边界。
		if value.Status == rendering.SceneCompletionCompleted || value.Status == rendering.SceneCompletionCancelled || value.Status == rendering.SceneCompletionRecordingFailed || value.Status == rendering.SceneCompletionReadbackFailed {
			lease.finished = true
			lease.releasePageLocked()
		}
	}
	f := r.progress[value.Identity.Token]
	if f == nil || !sameIdentity(f.identity, value.Identity) {
		return
	}
	if value.Status != rendering.SceneCompletionCompleted || value.Err != nil {
		stage := "submission"
		recover := true
		if value.Status == rendering.SceneCompletionCancelled {
			stage = "capture"
			recover = false
		}
		if value.Status == rendering.SceneCompletionRecordingFailed {
			stage = "recording"
		}
		if value.Status == rendering.SceneCompletionReadbackFailed {
			stage = "readback"
		}
		err := value.Err
		if err == nil {
			err = fmt.Errorf("场景完成状态%d", value.Status)
		}
		r.failFrameLocked(f.identity.Token, stage, value.Submission, err, recover)
		return
	}
	if value.Submission == 0 || value.Flight.DeviceEpoch == 0 || value.Flight.Count == 0 || value.Flight.Slot >= value.Flight.Count || value.Flight.Submission != value.Submission {
		r.failFrameLocked(f.identity.Token, "submission", value.Submission, fmt.Errorf("真实提交或flight身份无效"), true)
		return
	}
	r.lastSubmission = max(r.lastSubmission, value.Submission)
	if f.residentSummary.Resource.Valid() {
		found := false
		for _, result := range value.Results {
			if result.Tag != pre2ResidentSummaryTag {
				continue
			}
			if found || result.Source != f.residentSummary {
				r.failFrameLocked(f.identity.Token, "readback", value.Submission, fmt.Errorf("PRE2驻留Summary来源不符或重复"), true)
				return
			}
			found = true
			stats, err := decodePRE2ResidentSummary(result.Bytes, f.identity.Token)
			if err != nil {
				r.failFrameLocked(f.identity.Token, "readback", value.Submission, err, true)
				return
			}
			if stats.CompletedToken > r.status.PRE2GPU.CompletedToken {
				stats.PreparedEmitters, stats.PreparedUpdates, stats.RequestedCapacity = r.status.PRE2GPU.PreparedEmitters, r.status.PRE2GPU.PreparedUpdates, r.status.PRE2GPU.RequestedCapacity
				stats.CompletedSubmission, stats.DeviceEpoch = value.Submission, value.Flight.DeviceEpoch
				r.status.PRE2GPU = stats
			}
		}
		if !found {
			r.failFrameLocked(f.identity.Token, "readback", value.Submission, fmt.Errorf("PRE2驻留缺少GPU完成Summary"), true)
			return
		}
	}
	if len(f.captures) > 0 {
		found := false
		for _, image := range value.Results {
			if image.Tag != captureTag {
				continue
			}
			if found || image.Image != f.image || image.Width != f.width || image.Height != f.height || uint64(len(image.Bytes)) != uint64(f.width)*uint64(f.height)*4 {
				r.failFrameLocked(f.identity.Token, "readback", value.Submission, fmt.Errorf("截图图像身份、尺寸或字节不符"), true)
				return
			}
			found = true
			f.pixels = append([]byte(nil), image.Bytes...)
			switch image.Format {
			case gpu_types.FormatR8g8b8a8Unorm:
			case gpu_types.FormatB8g8r8a8Unorm:
				for i := 0; i < len(f.pixels); i += 4 {
					f.pixels[i], f.pixels[i+2] = f.pixels[i+2], f.pixels[i]
				}
			default:
				r.failFrameLocked(f.identity.Token, "readback", value.Submission, fmt.Errorf("未支持截图格式%d", image.Format), true)
				return
			}
		}
		if !found {
			r.failFrameLocked(f.identity.Token, "readback", value.Submission, fmt.Errorf("截图请求没有对应GPU读回"), true)
			return
		}
	}
	f.completed = true
	f.receipt.Identity = f.identity
	// Model/Water hash均来自捕获时的完整冻结样本；完成时绝不读取latest phase重标。
	f.receipt.Submission = value.Submission
	f.receipt.DeviceEpoch = value.Flight.DeviceEpoch
	f.receipt.FlightSlot = value.Flight.Slot
	f.receipt.FlightCount = value.Flight.Count
	f.receipt.Width = f.width
	f.receipt.Height = f.height
	f.receipt.CompletedUTC = time.Now().UTC()
	r.finishFrameLocked(f)
}

func (r *Renderer) SceneFramePresented(frame engine.RenderFrame, presented bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// FW每次宿主Swap后回调一次；统计独立于可能已消费的逐packet回执目录。
	if !r.closed && presented && frame.SceneError == nil {
		for _, p := range frame.ScenePackets {
			if p.Identity.Scene != r.sceneID {
				continue
			}
			now := time.Now()
			r.status.PresentedFrames++
			if r.presentSampleAt.IsZero() {
				r.presentSampleAt = now
				r.presentSampleBase = r.status.PresentedFrames
				r.status.RenderFPS = 0
			} else if elapsed := now.Sub(r.presentSampleAt); elapsed >= time.Second {
				r.status.RenderFPS = float64(r.status.PresentedFrames-r.presentSampleBase) / elapsed.Seconds()
				r.presentSampleAt = now
				r.presentSampleBase = r.status.PresentedFrames
			}
			r.lastPresentAt = now
			break
		}
	}
	for _, p := range frame.ScenePackets {
		f := r.progress[p.Identity.Token]
		if f == nil || !sameIdentity(f.identity, p.Identity) {
			continue
		}
		if !presented || frame.SceneError != nil {
			err := frame.SceneError
			if err == nil {
				err = fmt.Errorf("宿主未成功呈现此帧")
			}
			r.failFrameLocked(f.identity.Token, "presentation", 0, err, frame.SceneError != nil)
			continue
		}
		f.presented = true
		f.receipt.PresentedUTC = time.Now().UTC()
		r.finishFrameLocked(f)
	}
}

func (r *Renderer) finishFrameLocked(f *frameProgress) {
	if !f.completed || !f.presented {
		return
	}
	if r.status.LastPresented == nil || r.status.LastPresented.Identity.Token < f.identity.Token {
		v := f.receipt
		r.status.LastPresented = &v
	}
	// 宿主未呈现只说明那一帧；同Doc同Scene更晚的帧已真实完成并呈现，这条非致命记录随之失效。
	// 冷恢复原因不受影响。
	if e := r.status.LastError; e != nil && !e.RecoverRequired && e.Stage == "presentation" && e.Identity.DocID == f.identity.DocID && e.Identity.Scene == f.identity.Scene && e.Identity.Token < f.identity.Token {
		r.status.LastError = nil
	}
	for _, id := range f.captures {
		if c := r.captures[id]; c != nil {
			v := f.receipt
			c.result = CaptureResult{ID: id, State: CaptureCompleted, Receipt: &v, Width: f.width, Height: f.height, RGBA: f.pixels}
		}
	}
	delete(r.progress, f.identity.Token)
}

// 查询只复制固定状态；大像素只在显式CaptureResult调用中复制。
func (r *Renderer) RequestCapture(req CaptureRequest) error {
	return r.RequestCaptureAfter(req, 0)
}

// R86c：after是调用方在请求时已对外发布的采样序号。控制器先发布序号（State可见），renderer在
// PrepareModelFrame入口才推进sampleBoundary；两者之间（DNC准备、地形scope待定时的同序号重送）请求截图，
// 原只按sampleBoundary绑定会把已发布序号的帧绑上，观察层按已发布序号核回执即判“完成边沿不匹配”。
// 绑定下限取二者较大值，绑定帧必晚于请求时任何已发布采样。
func (r *Renderer) RequestCaptureAfter(req CaptureRequest, after uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	if r.status.Suspended {
		return fmt.Errorf("%w：视口暂停时不能请求截图", ErrConflict)
	}
	if r.status.DocID == "" {
		return ErrNotOpen
	}
	if r.status.LastError != nil && r.status.LastError.RecoverRequired {
		return fmt.Errorf("渲染器需要冷恢复：%s", r.status.LastError.Message)
	}
	if req.ID == "" || len(req.ID) > 128 {
		return fmt.Errorf("%w：截图ID", ErrInvalidInput)
	}
	if r.captureSeen[req.ID] {
		return fmt.Errorf("%w：截图ID已经使用", ErrConflict)
	}
	if req.DocID == "" || req.DocID != r.status.DocID || req.Revision != r.status.AppliedRevision || req.CameraRevision != r.status.View.Revision || req.EnvironmentRevision != r.status.EnvironmentRevision || req.SimulationRevision == 0 || req.SimulationRevision != r.status.DesiredSimulationRevision {
		return fmt.Errorf("%w：截图版本已经过期或尚未应用", ErrConflict)
	}
	pending, completed := 0, 0
	for _, c := range r.captures {
		if c.result.State == CapturePending {
			pending++
		} else {
			completed++
		}
	}
	// ID墓碑也有会话上限，避免长期截图把小字符串索引无限累积。
	if pending >= 4 || completed+pending >= 8 || len(r.captureSeen) >= 4096 {
		return ErrCaptureLimit
	}
	r.captureSeen[req.ID] = true
	r.captures[req.ID] = &captureEntry{request: req, minimumSampleSerial: max(r.sampleBoundary, after), result: CaptureResult{ID: req.ID, State: CapturePending}}
	r.requestOrder = append(r.requestOrder, req.ID)
	return nil
}

func (r *Renderer) expireCapturesLocked() {
	for _, c := range r.captures {
		if c.result.State == CapturePending && c.token == 0 && (c.request.DocID != r.status.DocID || c.request.Revision != r.status.AppliedRevision || c.request.CameraRevision != r.status.View.Revision || c.request.EnvironmentRevision != r.status.EnvironmentRevision || c.request.SimulationRevision != r.status.DesiredSimulationRevision) {
			c.result.State = CaptureFailed
			c.result.Error = &FrameError{Stage: "capture", Message: "截图尚未捕获时文档、作者、相机、环境或播放状态已改变"}
		}
	}
}
func (r *Renderer) CaptureResult(id string) (CaptureResult, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.captures[id]
	if !ok {
		return CaptureResult{}, false
	}
	v := c.result
	if v.Receipt != nil {
		copy := *v.Receipt
		v.Receipt = &copy
	}
	if v.Error != nil {
		copy := *v.Error
		v.Error = &copy
	}
	v.RGBA = append([]byte(nil), v.RGBA...)
	return v, true
}
func (r *Renderer) ReleaseCapture(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := r.captures[id]
	if c == nil || c.result.State == CapturePending {
		return
	}
	delete(r.captures, id)
	order := r.requestOrder[:0]
	for _, name := range r.requestOrder {
		if _, ok := r.captures[name]; ok {
			order = append(order, name)
		}
	}
	r.requestOrder = order
}

package render

import (
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
)

// R86c：控制器已发布采样N（观察层State.LastSampleSerial=N）而renderer尚未进入Prepare(N)时请求截图。
// 只按sampleBoundary绑定会把采样N的帧绑上，回执SampleSerial=N不大于观察层边沿N而被判失败；
// 带after=N的请求跳过该帧，绑定下一采样，回执严格晚于请求时已发布的采样。
func TestR86cCaptureAfterPublishedSample(t *testing.T) {
	r, _ := testRenderer(t, 9)
	prepareTestModel(t, r)
	published := r.lastSampleSerial + 1
	plain, guarded := recoveryRequest(r, "仅按renderer边界"), recoveryRequest(r, "按已发布序号")
	if err := r.RequestCapture(plain); err != nil {
		t.Fatal(err)
	}
	if err := r.RequestCaptureAfter(guarded, published); err != nil {
		t.Fatal(err)
	}
	frame := func() rendering.SceneFramePacket {
		prepareTestModel(t, r)
		p, err := r.CaptureSceneFrame(engine.RenderFrame{Width: int32(r.view.Width), Height: int32(r.view.Height)})
		if err != nil || len(p) != 1 {
			t.Fatal("冻结失败", err, len(p))
		}
		return p[0]
	}
	finish := func(p rendering.SceneFramePacket) {
		pixels := make([]byte, 64*64*4)
		r.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: p.Identity, Submission: p.Identity.Token, Flight: rendering.SceneFlightIdentity{DeviceEpoch: 77, Count: 3, Slot: uint32(p.Identity.Token % 3), Submission: p.Identity.Token}, Results: []rendering.SceneReadbackResult{{Image: r.target.color, Width: 64, Height: 64, Tag: captureTag, Format: gpu_types.FormatR8g8b8a8Unorm, Bytes: pixels}}})
		presentTestFrame(r, p)
		p.Lease.Release()
	}
	first := frame()
	if r.progress[first.Identity.Token].identity.SampleSerial != published || r.captures[plain.ID].token != first.Identity.Token || r.captures[guarded.ID].token != 0 {
		t.Fatal("已发布采样的帧绑定关系不符", r.captures[plain.ID].token, r.captures[guarded.ID].token)
	}
	finish(first)
	if got, _ := r.CaptureResult(plain.ID); got.State != CaptureCompleted || got.Receipt.Identity.SampleSerial > published {
		t.Fatal("对照：仅按renderer边界的回执应落在已发布采样上", got.State)
	}
	second := frame()
	if r.captures[guarded.ID].token != second.Identity.Token {
		t.Fatal("带已发布序号的请求未绑定下一采样")
	}
	finish(second)
	got, ok := r.CaptureResult(guarded.ID)
	if !ok || got.State != CaptureCompleted || got.Receipt == nil || got.Receipt.Identity.SampleSerial <= published {
		t.Fatal("回执未严格晚于请求时已发布的采样", got.State)
	}
}

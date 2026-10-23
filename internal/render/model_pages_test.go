package render

import (
	"bytes"
	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"reflect"
	"testing"
)

type limitedModelResources struct {
	*fakeResources
	limit uint64
}

func (f *limitedModelResources) Capabilities() rendering.SceneDeviceCapabilities {
	return rendering.SceneDeviceCapabilities{MaxStorageBufferRange: uint32(f.limit)}
}

func TestR3RendererPagesOwnedUniformAndLeaseReuse(t *testing.T) {
	r, f := testRenderer(t, 9)
	old := testFrame(t, r)
	source := make([][]byte, len(old.Uploads))
	for i, u := range old.Uploads {
		source[i] = append([]byte(nil), u.Source...)
	}
	oldPage := r.modelPages[0]
	e := r.scene.environment
	e.Revision++
	e.Unit.Ambient = [3]float32{.2, .3, .4}
	if err := r.SetEnvironment(e); err != nil {
		t.Fatal(err)
	}
	v := r.view
	v.Revision++
	v.Width = 80
	v.Height = 48
	if err := r.SetView(v); err != nil {
		t.Fatal(err)
	}
	fresh := testFrame(t, r)
	if len(r.modelPages) != 2 || oldPage.uniform == r.modelPages[1].uniform || !oldPage.busy {
		t.Fatal("旧lease尚活却复用相机/矩阵页")
	}
	for i, b := range source {
		if !bytes.Equal(b, old.Uploads[i].Source) {
			t.Fatal("相机/环境/矩阵旧页被下一冻结改写", i)
		}
	}
	old.Lease.Release()
	old.Lease.Release()
	if oldPage.busy {
		t.Fatal("幂等释放没有归还页")
	}
	third := testFrame(t, r)
	if len(r.modelPages) != 2 || r.modelPages[0].epoch != r.target.epoch || len(f.retired) == 0 {
		t.Fatal("合法归还后的页未复用或旧view绑定未退休")
	}
	fresh.Lease.Release()
	third.Lease.Release()
}
func TestR3RendererPagesRangesLimitsAndFailedPreparation(t *testing.T) {
	f := &limitedModelResources{fakeResources: newFakeResources(), limit: 256}
	r := newRenderer(f, 18)
	r.camera = f.ref()
	if e := r.SetView(testView()); e != nil {
		t.Fatal(e)
	}
	input := testScene(9)
	input.Models[0] = classicFixtureAsset(AssetKey{3}, AssetKey{2}, 48, 2, 0, false)
	if e := r.Open(input); e != nil {
		t.Fatal(e)
	}
	p := testFrame(t, r)
	defer p.Lease.Release()
	page := r.modelPages[0]
	if len(page.storage) != 2 {
		t.Fatal("有界storage未按完整draw分片", len(page.storage))
	}
	for _, binding := range f.bindings {
		for _, b := range binding.Buffers {
			if b.Binding == 5 && b.Range.Bytes != 256 {
				t.Fatal("GPU绑定没有覆盖实际分片完整range", b.Range)
			}
		}
	}
	for _, upload := range p.Uploads {
		if upload.Target.Resource == r.camera || upload.Target.Resource == page.uniform {
			continue
		}
		if upload.Target.Bytes > 256 || uint64(len(upload.Source)) != upload.Target.Bytes {
			t.Fatal("上传越分片界")
		}
	}
	before := r.modelFrame
	push := append([]byte(nil), p.Passes[0].Push...)
	runs := append([]rendering.SceneDrawRun(nil), p.Passes[0].Runs...)
	f.limit = 64
	prepareTestModel(t, r)
	if _, e := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64}); e == nil {
		t.Fatal("设备不足仍拆开单个完整draw")
	}
	if !bytes.Equal(push, p.Passes[0].Push) || !reflect.DeepEqual(runs, p.Passes[0].Runs) || before.sample == r.modelFrame.sample && r.modelFrame != before {
		t.Fatal("错误改写旧包")
	}
	for _, page := range r.modelPages[1:] {
		if page.busy {
			t.Fatal("失败候选泄漏冻结页占用")
		}
	}
}

func TestR3RendererPagesCaptureReservationAndCompleteState(t *testing.T) {
	r, _ := testRenderer(t, 9)
	prepareTestModel(t, r)
	req := recoveryRequest(r, "预订")
	if e := r.RequestCapture(req); e != nil {
		t.Fatal(e)
	}
	// 请求之前已经准备的Sample不能绑定；capture也不推进时钟或SampleSerial。
	packets, e := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64})
	if e != nil || len(packets) != 1 {
		t.Fatal(e)
	}
	old := packets[0]
	if len(old.ImageReadbacks) != 0 || r.captures[req.ID].token != 0 {
		t.Fatal("截图追用接受之前的Sample")
	}
	old.Lease.Release()
	r.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: old.Identity, Status: rendering.SceneCompletionCancelled})
	p := testFrame(t, r)
	bound := r.progress[p.Identity.Token].identity
	if bound.SampleSerial <= 1 || bound.SimulationRevision != 1 || len(p.ImageReadbacks) != 1 {
		t.Fatal("新样本未绑定")
	}
	if e := r.SetModelState(ModelState{DocID: r.scene.docID, SimulationRevision: 2}); e != nil {
		t.Fatal(e)
	}
	prepareTestModel(t, r)
	if r.progress[p.Identity.Token].identity != bound || r.captures[req.ID].token != p.Identity.Token {
		t.Fatal("已绑定截图随播放控制追latest")
	}
	presentTestFrame(r, p)
	pixels := make([]byte, 64*64*4)
	r.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: p.Identity, Submission: 3, Flight: rendering.SceneFlightIdentity{DeviceEpoch: 77, Count: 3, Slot: 0, Submission: 3}, Results: []rendering.SceneReadbackResult{{Tag: captureTag, Image: r.progress[p.Identity.Token].image, Width: 64, Height: 64, Format: 37, Bytes: pixels}}})
	c, _ := r.CaptureResult(req.ID)
	if c.State != CaptureCompleted || c.Receipt.Identity != bound || c.Receipt.ModelSampleHash == (AssetKey{}) || c.Receipt.CompletedUTC.IsZero() || c.Receipt.PresentedUTC.IsZero() {
		t.Fatal("冻结sample完整身份/双门丢失", c)
	}
	p.Lease.Release()
}

package render

import (
	"bytes"
	"errors"
	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"reflect"
	"strings"
	"testing"
)

type limitedModelResources struct {
	*fakeResources
	limit   uint64
	buffers map[rendering.SceneResourceRef]rendering.SceneBufferDesc
}

func (f *limitedModelResources) Capabilities() rendering.SceneDeviceCapabilities {
	return rendering.SceneDeviceCapabilities{MaxStorageBufferRange: uint32(f.limit)}
}

func (f *limitedModelResources) CreateBuffer(desc rendering.SceneBufferDesc) (rendering.SceneResourceRef, error) {
	ref, err := f.fakeResources.CreateBuffer(desc)
	if err == nil {
		if f.buffers == nil {
			f.buffers = make(map[rendering.SceneResourceRef]rendering.SceneBufferDesc)
		}
		f.buffers[ref] = desc
	}
	return ref, err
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

	t.Run("完整 blob 预留、旧包与高水位增长", func(t *testing.T) {
		input := testScene(9)
		var moved []Object
		var removed []ObjectID
		for slot := uint32(2); slot <= 23; slot++ {
			object := input.Objects[0]
			object.ID = ObjectID{slot, 1}
			object.World[12] = 10000
			input.Objects = append(input.Objects, object)
			object.World[12] = 0
			moved = append(moved, object)
			removed = append(removed, object.ID)
		}
		r, owner := r4Open(t, input)
		defer r.Close()
		old := testFrame(t, r)
		oldPage := old.Lease.(*modelPageLease).page
		if len(oldPage.storage) != 1 || oldPage.storage[0].bytes != 4096 {
			t.Fatal("单个可见网格没有使用 4KiB 容量", oldPage.storage)
		}
		oldRef := oldPage.storage[0].ref
		var oldUpload []byte
		for _, upload := range old.Uploads {
			if upload.Target.Resource == oldRef {
				oldUpload = append([]byte(nil), upload.Source...)
			}
		}
		if len(oldUpload) != 192 {
			t.Fatal("单个网格的实际上传不是 192 字节", len(oldUpload))
		}
		oldRuns := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
		oldPush := append([]byte(nil), old.Passes[0].Push...)
		if err := r.Apply(ChangeSet{DocID: input.DocID, BaseRevision: 1, Revision: 2, Upsert: moved}); err != nil {
			t.Fatal(err)
		}
		fresh := testFrame(t, r)
		freshPage := fresh.Lease.(*modelPageLease).page
		if freshPage == oldPage || !oldPage.busy || len(freshPage.storage) != 1 || freshPage.storage[0].bytes != 8192 {
			t.Fatal("旧包仍持页时未为 23 个网格预留 8KiB", oldPage.busy, freshPage.storage)
		}
		freshRef := freshPage.storage[0].ref
		uploads := 0
		for _, upload := range fresh.Uploads {
			if upload.Target.Resource == freshRef {
				uploads++
				if upload.Target.Bytes != 4416 || len(upload.Source) != 4416 {
					t.Fatal("23 个网格没有合成完整 4416 字节", upload.Target.Bytes, len(upload.Source))
				}
			}
		}
		if uploads != 1 {
			t.Fatal("完整 blob 的上传数量不符", uploads)
		}
		modelRuns := 0
		for _, run := range fresh.Passes[0].Runs {
			for key, ref := range freshPage.bindings {
				if run.Bindings == ref {
					if key.data.Resource != freshRef || key.data.Bytes != 8192 {
						t.Fatal("同一 packet 的网格绑定引用了中途替换的页", key.data)
					}
					modelRuns++
				}
			}
		}
		if modelRuns != 23 {
			t.Fatal("可见网格的实际 run 数不符", modelRuns)
		}
		if _, retired := owner.retired[oldRef]; retired {
			t.Fatal("旧包仍持有时退休了原 storage")
		}
		old.Lease.Release()
		grown := testFrame(t, r)
		if grown.Lease.(*modelPageLease).page != oldPage || oldPage.storage[0].bytes != 8192 || oldPage.storage[0].ref == oldRef {
			t.Fatal("归还页未在下一包按完整 blob 增长", oldPage.storage)
		}
		if _, retired := owner.retired[oldRef]; !retired {
			t.Fatal("增长后未退休原 storage")
		}
		if _, retired := owner.retired[freshRef]; retired {
			t.Fatal("另一未归还 packet 的 storage 被退休")
		}
		grownRef := oldPage.storage[0].ref
		grown.Lease.Release()
		if err := r.Apply(ChangeSet{DocID: input.DocID, BaseRevision: 2, Revision: 3, Remove: removed}); err != nil {
			t.Fatal(err)
		}
		small := testFrame(t, r)
		if small.Lease.(*modelPageLease).page != oldPage || oldPage.storage[0].ref != grownRef || oldPage.storage[0].bytes != 8192 {
			t.Fatal("后续小 blob 没有保留已增长页的高水位")
		}
		if _, retired := owner.retired[freshRef]; retired {
			t.Fatal("场景变化后，仍被旧 packet 持有的 storage 被退休")
		}
		if !reflect.DeepEqual(old.Passes[0].Runs, oldRuns) || !bytes.Equal(old.Passes[0].Push, oldPush) {
			t.Fatal("后续页增长改写了旧 packet")
		}
		for _, upload := range old.Uploads {
			if upload.Target.Resource == oldRef && !bytes.Equal(upload.Source, oldUpload) {
				t.Fatal("后续页增长改写了旧上传正文")
			}
		}
		fresh.Lease.Release()
		small.Lease.Release()
	})
}
func TestR3RendererPagesRangesLimitsAndFailedPreparation(t *testing.T) {
	t.Run("设备受限分片与末页", func(t *testing.T) {
		owner := &limitedModelResources{fakeResources: newFakeResources(), limit: 5000}
		r := newRenderer(owner, 19)
		r.camera = owner.ref()
		if err := r.SetView(testView()); err != nil {
			t.Fatal(err)
		}
		input := testScene(9)
		for slot := uint32(2); slot <= 27; slot++ {
			object := input.Objects[0]
			object.ID = ObjectID{slot, 1}
			input.Objects = append(input.Objects, object)
		}
		if err := r.Open(input); err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		packet := testFrame(t, r)
		defer packet.Lease.Release()
		page := packet.Lease.(*modelPageLease).page
		if len(page.storage) != 2 || page.storage[0].bytes != 5000 || page.storage[1].bytes != 4096 || page.storage[0].ref == page.storage[1].ref {
			t.Fatal("设备限额或末页容量不符", page.storage)
		}
		for i, storage := range page.storage {
			desc, ok := owner.buffers[storage.ref]
			if !ok || desc.Bytes != storage.bytes || !desc.PerFlight || desc.HostVisible || desc.Usage != rendering.SceneBufferStorage|rendering.SceneBufferTransferTarget|rendering.SceneBufferTransferSource {
				t.Fatal("storage 描述与容量或 flight 合同不同", i, desc)
			}
			if _, retired := owner.retired[storage.ref]; retired {
				t.Fatal("同一 packet 中途退休了 storage", i)
			}
		}
		var uploaded [2]uint64
		for _, upload := range packet.Uploads {
			for i, storage := range page.storage {
				if upload.Target.Resource == storage.ref {
					if uploaded[i] != 0 || uint64(len(upload.Source)) != upload.Target.Bytes {
						t.Fatal("storage 上传重复或字节不符", i)
					}
					uploaded[i] = upload.Target.Bytes
				}
			}
		}
		if uploaded != ([2]uint64{4992, 192}) {
			t.Fatal("两个 blob 的实际上传不是 4992 和 192 字节", uploaded)
		}
		var runs [2]int
		for _, run := range packet.Passes[0].Runs {
			for key, ref := range page.bindings {
				if run.Bindings != ref {
					continue
				}
				for i, storage := range page.storage {
					if key.data.Resource == storage.ref {
						if key.data.Bytes != storage.bytes {
							t.Fatal("绑定没有使用真实容量", key.data)
						}
						runs[i]++
					}
				}
			}
		}
		if runs != ([2]int{26, 1}) {
			t.Fatal("分片内的网格顺序或绑定数量不同", runs)
		}
	})

	t.Run("前序资源错误优先于后续超限", func(t *testing.T) {
		owner := &limitedModelResources{fakeResources: newFakeResources(), limit: 256}
		r := newRenderer(owner, 20)
		r.camera = owner.ref()
		if err := r.SetView(testView()); err != nil {
			t.Fatal(err)
		}
		if err := r.Open(testScene(9)); err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		prepareTestModel(t, r)
		if len(r.modelFrame.q20) != 1 || len(r.modelFrame.q20[0].geo.groups) != 1 {
			t.Fatal("夹具没有一个单组网格")
		}
		// 在真实前序 draw 后附加独立超限组，验证预扫不抢先返回。
		late := r.modelFrame.q20[0]
		geo := *late.geo
		group := geo.groups[0]
		geo.groups = append(geo.groups[:0:0], group, group, group)
		late.geo = &geo
		r.modelFrame.q20 = append(r.modelFrame.q20, late)
		owner.failPipeline = len(owner.pipelines) + 1
		_, err := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64})
		if err == nil || !strings.Contains(err.Error(), "定向管线失败") {
			t.Fatal("后续容量错误抢过了前序管线错误", err)
		}
		if len(r.modelPages) != 1 || r.modelPages[0].busy {
			t.Fatal("失败后没有归还候选页")
		}
	})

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
	if _, e := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64}); !errors.Is(e, ErrUnsupported) {
		t.Fatal("设备不足没有返回原完整 draw 上限错误", e)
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

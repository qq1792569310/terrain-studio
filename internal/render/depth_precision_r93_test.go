package render

import (
	"testing"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
)

// 只记录真实buildView的目标请求，不把CPU目录检查表述为GPU精度或画面通过。
type r93DepthResources struct {
	*fakeResources
	targets []rendering.SceneTargetDesc
}

func (f *r93DepthResources) CreateTarget(desc rendering.SceneTargetDesc) (rendering.SceneResourceRef, error) {
	f.targets = append(f.targets, desc)
	return f.fakeResources.CreateTarget(desc)
}

func TestR93SceneDepthTargetLifecycle(t *testing.T) {
	f := &r93DepthResources{fakeResources: newFakeResources()}
	r := newRenderer(f, 9301)
	r.camera = f.ref()
	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	checkTarget := func(index int, width, height uint32, epoch uint64) {
		t.Helper()
		if len(f.targets) != index+1 {
			t.Fatal("目标创建次数不同", index, len(f.targets))
		}
		desc := f.targets[index]
		if desc.Width != width || desc.Height != height || desc.Epoch != epoch || !desc.PerFlight || desc.Depth == nil || desc.Depth.Format != gpu_types.FormatD32Sfloat || desc.Depth.ClearDepth != 1 || desc.Depth.LoadOp != gpu_types.AttachmentLoadOpClear || desc.Depth.StoreOp != gpu_types.AttachmentStoreOpStore || len(desc.Colors) != 1 || desc.Colors[0].Format != gpu_types.FormatR8g8b8a8Unorm {
			t.Fatal("共同Scene目标没有保D32及原附件合同", desc)
		}
	}
	view := testView()
	if err := r.SetView(view); err != nil {
		t.Fatal(err)
	}
	checkTarget(0, 64, 64, 1)
	if err := r.Open(testScene(9)); err != nil {
		t.Fatal(err)
	}
	initial := r.target
	view.Revision++
	view.Width, view.Height = 80, 48
	if err := r.SetView(view); err != nil {
		t.Fatal(err)
	}
	checkTarget(1, 80, 48, 2)
	if r.target == initial || r.target.epoch != initial.epoch+1 {
		t.Fatal("resize没有发布新的D32目标代")
	}
	current := r.target
	failed := view
	failed.Revision++
	failed.Width, failed.Height = 96, 64
	f.failPipeline = len(f.pipelines) + 2
	if err := r.SetView(failed); err == nil {
		t.Fatal("目标候选没有触发定向管线失败")
	}
	checkTarget(2, 96, 64, 3)
	if r.target != current || r.view != view || r.Status().View != view {
		t.Fatal("D32候选失败覆盖仍有效的旧目标或视角")
	}
	for _, ref := range current.allRefs() {
		if _, retired := f.retired[ref]; retired {
			t.Fatal("D32候选失败退休了当前目标资源", ref)
		}
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if !f.destroyed || r.target != nil || r.scene != nil || !r.Status().Closed {
		t.Fatal("关闭后仍持D32目标或场景")
	}
}

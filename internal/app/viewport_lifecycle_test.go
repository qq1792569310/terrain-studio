package app

import (
	"math"
	"testing"
)

func viewportController() *Controller {
	return &Controller{
		camera: Camera{Revision: 2, Eye: [3]float64{128, -512, 512}, Target: [3]float64{128, 0, 32}, FOV: math.Pi / 4, Near: 1, Far: 12000},
		width:  1280, height: 780, lifecycle: HostActive,
		jobs: map[string]Job{"pending": {Status: "author_committed", Revision: 7}},
	}
}

func TestControllerViewportResizePublishesProjectionVersion(t *testing.T) {
	c := viewportController()
	pose := c.camera
	originalView, err := pose.View(c.width, c.height)
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{1920, 1060}, {1280, 780}} {
		previous := c.camera.Revision
		if err := c.HostState(HostActive, size[0], size[1]); err != nil {
			t.Fatal(err)
		}
		if c.camera.Revision != previous+1 || !c.cameraPending {
			t.Fatal("真实正尺寸变化没有发布新的投影版本")
		}
		currentPose := c.camera
		currentPose.Revision = pose.Revision
		if currentPose != pose {
			t.Fatal("改变视口尺寸同时改动了相机姿态")
		}
		view, err := c.camera.View(c.width, c.height)
		if err != nil {
			t.Fatal(err)
		}
		wantX := 1 / math.Tan(pose.FOV/2) * float64(size[1]) / float64(size[0])
		if view.Revision != previous+1 || view.Width != uint32(size[0]) || view.Height != uint32(size[1]) || view.View != originalView.View || math.Abs(float64(view.Projection[0])-wantX) > 1e-6 {
			t.Fatalf("相机身份、实际尺寸与投影不一致：%+v", view)
		}
		if c.jobs["pending"].Status != "author_committed" || c.jobs["pending"].Receipt != nil {
			t.Fatal("视口发布冒充了等待作业的真实呈现")
		}
		c.cameraPending = false
	}
	view, err := c.camera.View(c.width, c.height)
	if err != nil || view.Projection != originalView.Projection || view.Revision <= originalView.Revision {
		t.Fatal("还原原尺寸未恢复原投影，或倒退复用了原版本")
	}
}

func TestControllerViewportMinimizeAndDuplicateDoNotConsumeRevision(t *testing.T) {
	c := viewportController()
	original := c.camera
	steps := []struct {
		name          string
		state         HostLifecycle
		width, height int
		wantState     HostLifecycle
		pending       bool
	}{
		{"重复正尺寸", HostActive, 1280, 780, HostActive, false},
		{"只开始调整", HostResizing, 1280, 780, HostResizing, true},
		{"重复调整状态", HostResizing, 1280, 780, HostResizing, false},
		{"零尺寸最小化", HostSuspended, 0, 0, HostSuspended, true},
		{"重复零尺寸", HostSuspended, 0, 0, HostSuspended, false},
		{"单轴零尺寸", HostActive, 0, 900, HostSuspended, false},
		{"原尺寸恢复", HostActive, 1280, 780, HostActive, true},
		{"重复恢复通知", HostActive, 1280, 780, HostActive, false},
	}
	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			c.cameraPending = false
			if err := c.HostState(step.state, step.width, step.height); err != nil {
				t.Fatal(err)
			}
			if c.camera != original || c.width != 1280 || c.height != 780 || c.lifecycle != step.wantState || c.cameraPending != step.pending {
				t.Fatal("重复或暂停通知消耗版本、丢失合法尺寸或错误发布状态")
			}
		})
	}
	if err := c.HostState(HostResizing, 1440, 900); err != nil || c.camera.Revision != original.Revision+1 || !c.cameraPending {
		t.Fatal("调整期间的真实正尺寸变化没有进入同一版本序列")
	}
	if err := c.HostState(HostActive, 1440, 900); err != nil || c.camera.Revision != original.Revision+1 {
		t.Fatal("结束调整时对同一尺寸又消耗了一代")
	}
}

func TestControllerViewportSetCameraSharesMonotonicSequence(t *testing.T) {
	for _, resizeFirst := range []bool{true, false} {
		name := "相机后改尺寸"
		if resizeFirst {
			name = "尺寸后改相机"
		}
		t.Run(name, func(t *testing.T) {
			c := viewportController()
			candidate := c.camera
			candidate.Revision = ^uint64(0)
			candidate.Eye[0] += 32
			resize := func() error { return c.HostState(HostActive, 1600, 900) }
			setCamera := func() error { return c.SetCamera(candidate) }
			first, second := resize, setCamera
			if !resizeFirst {
				first, second = second, first
			}
			if err := first(); err != nil || c.camera.Revision != 3 {
				t.Fatalf("首个状态没有接续版本：%v", err)
			}
			if err := second(); err != nil || c.camera.Revision != 4 {
				t.Fatalf("交错状态重用版本或相信了请求中的版本：%v", err)
			}
			if c.camera.Eye != candidate.Eye || c.width != 1600 || c.height != 900 || !c.cameraPending {
				t.Fatal("交错发布丢失姿态或实际尺寸")
			}
			view, err := c.camera.View(c.width, c.height)
			if err != nil || view.Revision != 4 || view.Width != 1600 || view.Height != 900 {
				t.Fatal("交错状态不能形成同一身份的投影")
			}
			if err := resize(); err != nil || c.camera.Revision != 4 {
				t.Fatal("重复尺寸覆盖或消耗了外部相机版本")
			}
		})
	}
}

func TestControllerViewportConcurrentCameraUpdatesDoNotLoseRevision(t *testing.T) {
	c := viewportController()
	initial := c.camera
	const updates = 64
	start := make(chan struct{})
	finished := make(chan error, 2)
	go func() {
		<-start
		for n := 1; n <= updates; n++ {
			if err := c.HostState(HostActive, 1280+n, 780+n); err != nil {
				finished <- err
				return
			}
		}
		finished <- nil
	}()
	go func() {
		<-start
		for n := 1; n <= updates; n++ {
			camera := initial
			camera.Eye[0] += float64(n)
			if err := c.SetCamera(camera); err != nil {
				finished <- err
				return
			}
		}
		finished <- nil
	}()
	close(start)
	for n := 0; n < 2; n++ {
		if err := <-finished; err != nil {
			t.Fatal(err)
		}
	}
	if c.camera.Revision != initial.Revision+2*updates || c.camera.Eye[0] != initial.Eye[0]+updates || c.width != 1280+updates || c.height != 780+updates {
		t.Fatal("宿主尺寸与观察相机并发发布丢失版本或正文")
	}
}

func TestControllerViewportRevisionSaturationIsAtomic(t *testing.T) {
	for _, resizeFirst := range []bool{true, false} {
		name := "相机先到上限"
		if resizeFirst {
			name = "尺寸先到上限"
		}
		t.Run(name, func(t *testing.T) {
			c := viewportController()
			c.camera.Revision = ^uint64(0) - 1
			candidate := c.camera
			candidate.Target[0] += 32
			resize := func() error { return c.HostState(HostResizing, 1600, 900) }
			setCamera := func() error { return c.SetCamera(candidate) }
			first, second := resize, setCamera
			if !resizeFirst {
				first, second = second, first
			}
			if err := first(); err != nil || c.camera.Revision != ^uint64(0) {
				t.Fatalf("最后一个合法版本没有被接纳：%v", err)
			}
			c.cameraPending = false
			beforeCamera, beforeWidth, beforeHeight, beforeState := c.camera, c.width, c.height, c.lifecycle
			if err := second(); err == nil {
				t.Fatal("相机版本上限被允许回绕")
			}
			if c.camera != beforeCamera || c.width != beforeWidth || c.height != beforeHeight || c.lifecycle != beforeState || c.cameraPending {
				t.Fatal("拒绝版本溢出后发布了部分姿态、尺寸或生命周期")
			}
			if err := c.HostState(HostActive, beforeWidth, beforeHeight); err != nil || c.camera.Revision != ^uint64(0) {
				t.Fatal("饱和后同尺寸合法通知也被拒绝")
			}
			if err := c.HostState(HostSuspended, 0, 0); err != nil || c.camera != beforeCamera || c.width != beforeWidth || c.height != beforeHeight {
				t.Fatal("饱和后最小化不能保留合法视口")
			}
			if err := c.HostState(HostActive, beforeWidth, beforeHeight); err != nil || c.camera.Revision != ^uint64(0) {
				t.Fatal("饱和后原尺寸恢复错误消耗相机版本")
			}
		})
	}
}

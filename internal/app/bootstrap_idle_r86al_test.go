package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"terrainstudiokaijuv3/internal/render"
)

func TestR86alBootstrapIdleQualificationAndWake(t *testing.T) {
	newController := func(ctx context.Context) *Controller {
		return &Controller{
			ctx: ctx, loading: true, renderer: &render.Renderer{}, generation: 31,
			bootstrapJob: "bootstrap", jobs: map[string]Job{"bootstrap": {Action: "open", generation: 31}},
			events: make(chan event, 1),
		}
	}
	wait := func(t *testing.T, ch <-chan struct{}, message string) {
		t.Helper()
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Fatal(message)
		}
	}
	assertOpen := func(t *testing.T, ch <-chan struct{}, message string) {
		t.Helper()
		select {
		case <-ch:
			t.Fatal(message)
		default:
		}
	}

	// 字段来源为Controller现有bootstrap、generation和events；冻结scope bool只核资格组合。
	// app的CPU夹具无公开的未Ready renderer构造路径；真实scope接线由getter和根GPU诊断另证。
	t.Run("qualification", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			change     func(*Controller)
			scopeReady bool
			want       bool
		}{
			{name: "installed-open", want: true},
			{name: "installed-recover", change: func(c *Controller) { c.jobs[c.bootstrapJob] = Job{Action: "recover", generation: 31} }, want: true},
			{name: "scope-ready", scopeReady: true},
			{name: "before-install", change: func(c *Controller) { c.bootstrapJob = "" }},
			{name: "old-generation", change: func(c *Controller) { c.generation++ }},
			{name: "missing-job", change: func(c *Controller) { delete(c.jobs, c.bootstrapJob) }},
			{name: "ordinary-frame", change: func(c *Controller) { c.loading = false }},
			{name: "ordinary-edit", change: func(c *Controller) { c.jobs[c.bootstrapJob] = Job{Action: "edit", generation: 31} }},
			{name: "queued-event", change: func(c *Controller) { c.events <- event{generation: 31} }},
			{name: "closed", change: func(c *Controller) { c.closed = true }},
			{name: "blocked", change: func(c *Controller) { c.renderBlocked = true }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				c := newController(context.Background())
				if tc.change != nil {
					tc.change(c)
				}
				c.mu.Lock()
				got := c.bootstrapIdlePendingLocked(tc.scopeReady)
				c.mu.Unlock()
				if got != tc.want {
					t.Fatalf("首维护资格=%v，期望%v", got, tc.want)
				}
			})
		}
	})
	t.Run("public-scope-ready", func(t *testing.T) {
		c := newController(context.Background())
		if !c.renderer.TerrainScopeReady() {
			t.Fatal("零renderer的公开scope前提已改变")
		}
		if wake, pending := c.BootstrapIdleWake(); wake != nil || pending || c.renderWake != nil {
			t.Fatal("scope已Ready仍建立新增等待")
		}
		c.renderer = nil
		if wake, pending := c.BootstrapIdleWake(); wake != nil || pending {
			t.Fatal("无renderer进入首维护等待")
		}
	})
	t.Run("send-after-snapshot", func(t *testing.T) {
		c := newController(context.Background())
		c.renderWake = make(chan struct{})
		c.mu.Lock()
		eligible, captured := c.bootstrapIdlePendingLocked(false), c.renderWake
		c.mu.Unlock()
		if !eligible {
			t.Fatal("队列为空的同代首维护前提未成立")
		}
		failure := errors.New("原事件错误")
		c.send(event{job: "current", generation: 31, err: failure})
		wait(t, captured, "成功入队未关闭已捕获广播")
		assertOpen(t, c.renderWake, "入队后未建立下一轮广播")
		c.mu.Lock()
		queued := c.bootstrapIdlePendingLocked(false)
		c.mu.Unlock()
		if queued {
			t.Fatal("实际events已有项仍可等待")
		}
		got := <-c.events
		if got.job != "current" || got.generation != 31 || got.err != failure {
			t.Fatal("广播改写或消费了原事件")
		}
		next := c.renderWake
		c.mu.Lock()
		c.generation++
		c.mu.Unlock()
		c.send(event{job: "old", generation: 31})
		assertOpen(t, next, "旧代入队错误唤醒了当前代")
		if got := <-c.events; got.job != "old" || got.generation != 31 {
			t.Fatal("旧代事件绕开了原owner核验入口")
		}
	})
	t.Run("send-blocked-and-canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		c := newController(ctx)
		c.events, c.renderWake = make(chan event), make(chan struct{})
		captured, done := c.renderWake, make(chan struct{})
		go func() { c.send(event{generation: 31}); close(done) }()
		select {
		case <-done:
			t.Fatal("无接收者时发送提前返回")
		case <-time.After(5 * time.Millisecond):
		}
		assertOpen(t, captured, "事件尚未入队就发布了广播")
		locked := make(chan struct{})
		go func() { c.mu.Lock(); c.mu.Unlock(); close(locked) }()
		wait(t, locked, "阻塞入队持有了控制器锁")
		cancel()
		wait(t, done, "取消未结束阻塞发送")
		assertOpen(t, captured, "取消发送伪造了成功广播")
	})
	t.Run("ordinary-send-keeps-wake", func(t *testing.T) {
		for _, initialized := range []bool{false, true} {
			name := "uninitialized"
			if initialized {
				name = "existing"
			}
			t.Run(name, func(t *testing.T) {
				c := newController(context.Background())
				c.loading = false
				if initialized {
					c.renderWake = make(chan struct{})
				}
				captured := c.renderWake
				c.send(event{job: "ordinary", generation: 31})
				if c.renderWake != captured {
					t.Fatal("普通事件新建或替换了首维护广播")
				}
				assertOpen(t, captured, "普通事件关闭了既有广播")
				if got := <-c.events; got.job != "ordinary" || got.generation != 31 {
					t.Fatal("排除广播改变了实际事件接纳")
				}
			})
		}
	})
	for _, stale := range []bool{false, true} {
		name := "installation-current"
		if stale {
			name = "installation-old"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			c := newController(ctx)
			c.renderWake = make(chan struct{})
			captured, done := c.renderWake, make(chan struct{})
			generation := c.generation
			if stale {
				generation--
			}
			go func() {
				c.sendInstallation(event{job: "install", generation: generation, recoveryOrder: 9})
				close(done)
			}()
			var got event
			select {
			case got = <-c.events:
			case <-time.After(time.Second):
				t.Fatal("安装未进入原events队列")
			}
			if got.job != "install" || got.generation != generation || got.recoveryOrder != 9 || got.reply == nil {
				t.Fatal("安装身份或原reply丢失")
			}
			if !stale {
				wait(t, captured, "安装成功入队未广播")
			}
			locked := make(chan struct{})
			go func() { c.mu.Lock(); c.mu.Unlock(); close(locked) }()
			wait(t, locked, "安装等待reply仍持有控制器锁")
			select {
			case <-done:
				t.Fatal("安装未等原owner reply")
			default:
			}
			c.finishInstallationEvent(&got, errors.New("原owner安装失败"))
			wait(t, done, "原失败reply未结束安装发送")
			if stale {
				assertOpen(t, captured, "旧代安装广播到了当前代")
			}
		})
	}
	t.Run("installation-canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		c := newController(ctx)
		c.events, c.renderWake = make(chan event), make(chan struct{})
		captured := c.renderWake
		c.sendInstallation(event{job: "canceled", generation: 31})
		assertOpen(t, captured, "取消安装伪造了成功入队广播")
	})
}

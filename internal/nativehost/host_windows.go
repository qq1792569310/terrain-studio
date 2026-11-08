package nativehost

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"time"

	"golang.org/x/sys/windows"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/host_container"
	"kaijuengine.com/engine/systems/logging"
	"kaijuengine.com/platform/hid"
	"terrainstudiokaijuv3/internal/app"
)

type Options struct {
	Title, ProjectDir, GameDir, MapPath string
	MCPAddress                          string
	Width, Height                       int
	BeforeClose                         func() error
	Logf                                func(string, ...any)
}

// Run将所有GPU操作约束在框架窗口线程；磁盘解析、保存和HTTP不在这里执行。
func Run(ctx context.Context, controller *app.Controller, options Options) (result error) {
	if controller == nil {
		return errors.New("缺少作者控制器")
	}
	if err := PrepareRuntime(); err != nil {
		return err
	}
	// 在进入Container之前固定窗口线程；首个回调也须核此身份，不能把
	// 错误worker的首次调用反过来认作owner。Container的同线程锁独立配对。
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ownerThread := windows.GetCurrentThreadId()
	if options.Title == "" {
		options.Title = "地形工作室 V3 " + app.Version
	}
	if options.Width <= 0 {
		options.Width = 1280
	}
	if options.Height <= 0 {
		options.Height = 800
	}
	database := NewAssetDatabase()
	container := host_container.New(options.Title, &logging.LogStream{}, database)
	host := container.Host
	engine.LaunchParams.RenderThread = false
	host.DeferWindowEventCallbacks()
	var ui *windowUI
	var attached, closed bool
	ownerFailures := make(chan error, 1)
	closeAll := func() {
		if closed {
			return
		}
		closed = true
		select {
		case err := <-ownerFailures:
			result = errors.Join(result, err)
		default:
		}
		// HTTP退出可能等待FX票；必须先解除候选，不能留到后面的Controller.Close。
		result = errors.Join(result, controller.FinishModelFrameWork(false))
		if options.BeforeClose != nil {
			result = errors.Join(result, options.BeforeClose())
		}
		if ui != nil {
			ui.close()
		}
		result = errors.Join(result, controller.Close())
	}
	host.OnClose.Add(closeAll)
	defer func() {
		if !closed {
			closeAll()
			if host.Window != nil {
				host.Teardown()
			} else {
				database.Close()
			}
		}
	}()
	if err := host.RequestSceneOnlyRendering(); err != nil {
		return fmt.Errorf("请求仅场景初始化：%w", err)
	}
	stop := func(err error) {
		if err != nil {
			result = errors.Join(result, err)
		}
		host.Close()
	}
	type input struct {
		x, y, wheel                            float64
		pan, orbit, cancel, undo, redo, remove bool
	}
	var pending []input
	var lastX, lastY float64
	var dragging bool
	var swapchain swapchainBootstrap
	frame := func() {
		if ctx.Err() != nil || host.Closing {
			host.Close()
			return
		}
		if !attached {
			controller.Attach(host)
			var err error
			ui, err = newWindowUI(controller, options, host.Close)
			if err != nil {
				stop(err)
				return
			}
			attached = true
			if options.MapPath != "" {
				if _, err := controller.Submit(app.Command{Action: "open", Path: options.MapPath, GameDir: options.GameDir}); err != nil {
					ui.showError(err)
				}
			}
		}
		// Host.Update在Window.Poll后执行本回调。FW的Updater是并发worker，
		// Win32/UI/renderer owner操作绝不能从其中调用。
		w := host.Window
		m := &w.Mouse
		p := m.ScreenPosition()
		k := &w.Keyboard
		undo, redo := historyShortcuts(k)
		pending = append(pending, input{x: float64(p.X()), y: float64(p.Y()), wheel: float64(m.ScrollY), pan: m.Held(hid.MouseButtonRight) || m.Pressed(hid.MouseButtonRight) || m.Held(hid.MouseButtonMiddle) || m.Pressed(hid.MouseButtonMiddle), orbit: m.Held(hid.MouseButtonLeft) || m.Pressed(hid.MouseButtonLeft), cancel: k.KeyPressed(hid.KeyboardKeyEscape), undo: undo, redo: redo, remove: k.KeyPressed(hid.KeyboardKeyDelete)})
		pickerWasOpen := ui.picker != 0
		// 先核本轮真实窗口状态，再决定旧候选；UI泵及交换链重建均不能带着FIFO候选进入。
		state, _, _ := ui.lifecycle()
		drawWidth, drawHeight := host.Window.GetDrawableSize()
		state, width, height := ownerViewport(state, drawWidth, drawHeight)
		if err := controller.HostState(state, width, height); err != nil {
			ui.showError(err)
		}
		inputPending := pickerWasOpen || ui.inputBarrier || ui.modal || ui.input.down || len(ui.input.queue) != 0 || dragging
		for _, v := range pending {
			inputPending = inputPending || v.pan || v.orbit || v.wheel != 0 || v.cancel || v.undo || v.redo || v.remove
		}
		finishErr := controller.FinishModelFrameWork(!inputPending && state == app.HostActive && !swapchain.Pending)
		ui.pump()
		if pickerWasOpen || ui.inputBarrier {
			pending = pending[:0]
			dragging = false
		}
		if host.Closing {
			return
		}
		state, _, _ = ui.lifecycle()
		drawWidth, drawHeight = host.Window.GetDrawableSize()
		state, width, height = ownerViewport(state, drawWidth, drawHeight)
		if err := bootstrapOwnerSwapchain(host, state, &swapchain, time.Now()); err != nil {
			ui.showIssue(uiSwapchainError, err)
		} else if !swapchain.Pending {
			ui.clearIssue(uiSwapchainError)
		}
		if err := controller.HostState(state, width, height); err != nil {
			ui.showError(err)
		}
		if state != app.HostActive {
			ui.cancelPointer()
			pending = pending[:0]
			dragging = false
		}
		// 指针先于导航派发，本轮相机输入交给下面同次Tick的SetView和模型准备。
		ui.processPointers(time.Now())
		if host.Closing {
			return
		}
		for _, v := range pending {
			if ui.blocksInput(v.x, v.y) {
				dragging = false
				continue
			}
			if v.cancel {
				ui.endNativePointer(true, "Escape结束手势", 0x100, 0)
				ui.dispatchPointers(ui.input.take())
				controller.SetTool("browse")
			}
			if v.undo {
				ui.author("undo")
			}
			if v.redo {
				ui.author("redo")
			}
			if v.remove {
				ui.endNativePointer(false, "Delete结束手势", 0x100, 0)
				ui.dispatchPointers(ui.input.take())
				if _, err := controller.DeleteSelected(); err != nil {
					ui.showError(err)
				}
			}
			tool := controller.Tool()
			orbit := tool == "browse" && v.orbit
			if dragging && (v.pan || orbit) && (v.x != lastX || v.y != lastY) {
				if err := controller.Navigate(v.x-lastX, v.y-lastY, 0, orbit); err != nil {
					ui.showError(err)
				}
			}
			if v.wheel != 0 {
				if err := controller.Navigate(0, 0, v.wheel, false); err != nil {
					ui.showError(err)
				}
			}
			dragging = v.pan || orbit
			lastX, lastY = v.x, v.y
		}
		pending = pending[:0]
		// 先交付已完成的 GPU 回执，让本次 Tick 在准备新帧前消费。
		frameErr := errors.Join(finishErr, host.Window.GpuInstance.PrimaryDevice().PollSceneCompletions())
		tickErr := controller.Tick()
		if frameErr == nil {
			frameErr = tickErr
		}
		if frameErr != nil {
			ui.showIssue(uiFrameError, frameErr)
		} else {
			ui.clearIssue(uiFrameError)
		}
		ui.refresh(time.Now())
		if state == app.HostActive && !swapchain.Pending && !inputPending && !dragging && ui.picker == 0 && !pickerWasOpen && !ui.inputBarrier && !ui.modal && !ui.input.down && len(ui.input.queue) == 0 {
			if err := controller.StartModelFrameWork(); err != nil {
				ui.showIssue(uiFrameError, err)
			}
		}
		if delay := ownerIdleDelay(state, swapchain.Pending || controller.OwnerFramePending()); delay > 0 {
			time.Sleep(delay)
		} else {
			waitBootstrapIdle(ctx, host.Drawings.HasDrawings(), controller.BootstrapIdleWake)
		}
	}
	startOwnerFrames(host.RunNextFrame, ownerThread, windows.GetCurrentThreadId, func() bool { return closed || host.Closing }, frame, func(err error) {
		// 错误线程只报告，不碰窗口或GPU；正常退出时归并该有界错误。
		select {
		case ownerFailures <- err:
		default:
		}
		if options.Logf != nil {
			options.Logf("宿主调度失败：%v", err)
		}
	})
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-container.PrepLock:
		case <-done:
		}
	}()
	if err := container.Run(options.Width, options.Height, -1, -1, nil); err != nil {
		result = errors.Join(result, fmt.Errorf("创建原生窗口：%w", err))
	}
	return result
}

// 首维护未Ready且没有有效FW绘制时才等待；事件广播和关闭均可在16ms前早醒。
func waitBootstrapIdle(ctx context.Context, hasDrawings bool, state func() (<-chan struct{}, bool)) {
	if hasDrawings {
		return
	}
	wake, pending := state()
	if !pending {
		return
	}
	timer := time.NewTimer(ownerIdleDelay(app.HostActive, true))
	defer timer.Stop()
	select {
	case <-wake:
	case <-ctx.Done():
	case <-timer.C:
	}
}

func bootstrapOwnerSwapchain(host *engine.Host, state app.HostLifecycle, gate *swapchainBootstrap, now time.Time) error {
	if state != app.HostActive || host.Closing || host.Window == nil || host.Window.GpuInstance == nil {
		return nil
	}
	width, height := host.Window.GetDrawableSize()
	instance := host.Window.GpuInstance
	if width <= 0 || height <= 0 || len(instance.Devices) == 0 {
		return nil
	}
	device := instance.PrimaryDevice()
	if device == nil || device.LogicalDevice.Handle == nil {
		return nil
	}
	return gate.step(now, true, func() bool {
		return device.LogicalDevice.SwapChain.IsValid() && len(device.LogicalDevice.SwapChain.Images) != 0
	}, func() error {
		return device.LogicalDevice.RemakeSwapChain(host.Window, instance, device)
	})
}

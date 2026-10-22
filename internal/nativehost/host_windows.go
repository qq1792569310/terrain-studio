package nativehost

import (
	"context"
	"errors"
	"fmt"
	"time"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/host_container"
	"kaijuengine.com/engine/systems/logging"
	"kaijuengine.com/platform/hid"
	"terrainstudiokaijuv3/internal/app"
)

type Options struct {
	Title, ProjectDir, GameDir, MapPath string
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
	closeAll := func() {
		if closed {
			return
		}
		closed = true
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
	var before func()
	before = func() {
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
			host.Updater.AddUpdate(func(float64) {
				w := host.Window
				m := &w.Mouse
				p := m.ScreenPosition()
				k := &w.Keyboard
				undo, redo := historyShortcuts(k)
				v := input{x: float64(p.X()), y: float64(p.Y()), wheel: float64(m.ScrollY), pan: m.Held(hid.MouseButtonRight) || m.Pressed(hid.MouseButtonRight) || m.Held(hid.MouseButtonMiddle) || m.Pressed(hid.MouseButtonMiddle), orbit: m.Held(hid.MouseButtonLeft) || m.Pressed(hid.MouseButtonLeft), cancel: k.KeyPressed(hid.KeyboardKeyEscape), undo: undo, redo: redo, remove: k.KeyPressed(hid.KeyboardKeyDelete)}
				if len(pending) >= 64 {
					pending = pending[:0]
					dragging = false
				}
				pending = append(pending, v)
				// owner更新不依赖一次绘制成功；最小化/资源错误期间仍处理队列与恢复。
				before()
			})
			if options.MapPath != "" {
				if _, err := controller.Submit(app.Command{Action: "open", Path: options.MapPath, GameDir: options.GameDir}); err != nil {
					ui.showError(err)
				}
			}
		}
		pickerWasOpen := ui.picker != 0
		ui.pump()
		if pickerWasOpen || ui.inputBarrier {
			pending = pending[:0]
			dragging = false
			ui.inputBarrier = false
			ui.pointers = nil
			ui.pointerDown = false
		}
		if host.Closing {
			return
		}
		state, width, height := ui.lifecycle()
		if err := controller.HostState(state, width, height); err != nil {
			ui.showError(err)
		}
		if state != app.HostActive {
			ui.cancelPointer()
			pending = pending[:0]
			dragging = false
		}
		if err := controller.Tick(); err != nil {
			ui.showError(err)
		}
		ui.processPointers(time.Now())
		for _, v := range pending {
			if ui.blocksInput(v.x, v.y) {
				dragging = false
				continue
			}
			if v.cancel {
				controller.EndPointer(true)
				controller.SetTool("browse")
			}
			if v.undo {
				ui.author("undo")
			}
			if v.redo {
				ui.author("redo")
			}
			if v.remove {
				if _, err := controller.DeleteSelected(); err != nil {
					ui.showError(err)
				}
			}
			tool := controller.Tool()
			orbit := tool == "browse" && v.orbit
			if dragging && (v.pan || orbit) {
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
		ui.refresh(time.Now())
	}
	host.RunBeforeRender(before)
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

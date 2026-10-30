package app

import (
	"context"
	"errors"
	"math"
	"syscall"
	"terrainstudiokaijuv3/internal/war3/water"
	"time"
)

type ribbonTickSource struct{ read func() (uint32, error) }

var ribbonKernel = syscall.NewLazyDLL("kernel32.dll")
var ribbonGetTickCount = ribbonKernel.NewProc("GetTickCount")
var processRibbonTicks = &ribbonTickSource{read: func() (uint32, error) {
	if err := ribbonGetTickCount.Find(); err != nil {
		return 0, err
	}
	value, _, _ := ribbonGetTickCount.Call()
	// DWORD零合法；该API不以LastError报告失败，不能读陈旧错误码。
	return uint32(value), nil
}}

func (r *ProcessRuntime) readRibbonTick() (uint32, error) {
	if r == nil || r.ticks == nil || r.ticks.read == nil {
		return 0, errors.New("RIBB缺少进程受信DWORD来源")
	}
	return r.ticks.read()
}
func (r *ProcessRuntime) animationMS() (uint32, error) {
	if r.animationCached {
		return r.animationNow, nil
	}
	value, err := r.readRibbonTick()
	if err != nil {
		return 0, err
	}
	r.animationNow, r.animationCached = value, true
	return value, nil
}

// 每个实际宿主轮入口只刷新一次缓存；各RIBB节点仍独立直接读DWORD。
// shore取本轮未乘speed/未套pause的实际host delta，经原f32秒×1000/ftol桥。
// 这是V3有限外层政策；没有pose的host轮仍更新轮基点，不按每model累积补时。
func (r *ProcessRuntime) beginHostRound(ctx context.Context, now time.Time) error {
	if r == nil {
		return nil
	}
	return r.run(ctx, func() error {
		increment := int32(0)
		seconds := float32(0)
		hasDelta := !r.hostWall.IsZero()
		if !r.hostWall.IsZero() {
			if now.Before(r.hostWall) {
				return errors.New("宿主shore增量时基倒退")
			}
			seconds = float32(float64(now.Sub(r.hostWall)) / float64(time.Second))
			ms := now.Sub(r.hostWall) / time.Millisecond
			if ms > math.MaxUint32 {
				return errors.New("宿主shore增量超过DWORD域")
			}
			value := float64(water.SecondsFromMilliseconds(uint32(ms))) * 1000
			if value > math.MaxInt32 {
				return errors.New("宿主shore增量超过原signed域")
			}
			increment = int32(math.Trunc(value))
		}
		r.animationCached = false
		if _, err := r.animationMS(); err != nil {
			return err
		}
		r.hostWall, r.hostIncrementMS = now, increment
		r.weatherDelta, r.weatherDeltaPresent = seconds, hasDelta
		return nil
	})
}

package nativehost

import (
	"context"
	"testing"
	"time"
)

func TestR86alOwnerWaitKeepsEffectiveDrawings(t *testing.T) {
	t.Run("effective-drawings", func(t *testing.T) {
		waitBootstrapIdle(context.Background(), true, func() (<-chan struct{}, bool) {
			t.Fatal("有效FW绘制仍查询首维护等待")
			return nil, true
		})
	})
	t.Run("scope-ready", func(t *testing.T) {
		calls := 0
		waitBootstrapIdle(context.Background(), false, func() (<-chan struct{}, bool) {
			calls++
			return nil, false
		})
		if calls != 1 {
			t.Fatal("未核当前首维护资格")
		}
	})
	for _, mode := range []string{"broadcast-before-wait", "broadcast-during-wait", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			wake, entered, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
			if mode == "broadcast-before-wait" {
				close(wake)
			}
			go func() {
				waitBootstrapIdle(ctx, false, func() (<-chan struct{}, bool) {
					close(entered)
					return wake, true
				})
				close(done)
			}()
			<-entered
			if mode == "broadcast-during-wait" {
				close(wake)
			} else if mode == "cancel" {
				cancel()
			}
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("广播或取消未结束首维护等待")
			}
		})
	}
	t.Run("bounded-idle", func(t *testing.T) {
		began := time.Now()
		waitBootstrapIdle(context.Background(), false, func() (<-chan struct{}, bool) {
			return make(chan struct{}), true
		})
		if elapsed := time.Since(began); elapsed < 10*time.Millisecond || elapsed > time.Second {
			t.Fatalf("首维护等待未保持有界idle：%v", elapsed)
		}
	})
}

package app

import (
	"context"
	"testing"

	"terrainstudiokaijuv3/internal/render"
)

// 整图重排冷安装后与Open/恢复共用首帧完成链；普通作者命令不进此链。
func TestMapResizeJoinsBootstrapCompletion(t *testing.T) {
	for action, want := range map[string]bool{"open": true, "recover": true, "map.resize": true, "map.bounds": true, "edit": false, "unit.edit": false, "save": false} {
		if bootstrapAction(action) != want {
			t.Fatalf("%s首帧完成链资格=%v", action, !want)
		}
		c := &Controller{ctx: context.Background(), loading: true, renderer: &render.Renderer{}, generation: 7,
			bootstrapJob: "bootstrap", jobs: map[string]Job{"bootstrap": {Action: action, generation: 7}}, events: make(chan event, 1)}
		c.mu.Lock()
		got := c.bootstrapIdlePendingLocked(false)
		c.mu.Unlock()
		if got != want {
			t.Fatalf("%s首维护资格=%v，期望%v", action, got, want)
		}
	}
}

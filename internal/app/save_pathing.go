package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
)

// 保存等待寻路维护的上限；不死武夫整湖一笔的分笔维护实测约十余秒收敛。
const savePathingLimit = 2 * time.Minute

// drainSavePathing在序列化前把分笔寻路维护做完，使写出的wpm对应当前作者状态。
// 维护与save同在worker：这里代替主循环消费owner每帧的维护机会，直到无0x0100块。
// 渲染已阻断、ctx结束或超时则拒绝保存，作者状态不动。
func (c *Controller) drainSavePathing(ctx context.Context, doc *editdoc.Document) error {
	ctx, cancel := context.WithTimeout(ctx, savePathingLimit)
	defer cancel()
	started := time.Now()
	passes := 0
	for {
		state := doc.State()
		snapshot, err := doc.TerrainRuntime(state.DocID, state.Revision)
		if errors.Is(err, editdoc.ErrUnsupported) {
			// 未就绪地形拓扑的文档没有分笔维护。
			return nil
		}
		if err != nil {
			return fmt.Errorf("保存前读取地形维护状态：%w", err)
		}
		if !snapshot.Surface.PathingPending() {
			if passes > 0 {
				c.log("保存前补做寻路维护%d笔，耗时%s", passes, time.Since(started).Round(time.Millisecond))
			}
			return nil
		}
		c.mu.RLock()
		blocked, wake := c.renderBlocked, c.scheduleWake
		c.mu.RUnlock()
		if blocked {
			return errors.New("保存前寻路维护未完成：渲染已阻断，请先恢复再保存")
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("保存前寻路维护未完成（已等%s）：%w", time.Since(started).Round(time.Second), ctx.Err())
		case <-wake:
		}
		w := c.takeTerrainSchedule()
		if w == nil {
			continue
		}
		if err := c.maintainTerrain(ctx, w); err != nil {
			if ctx.Err() != nil {
				return fmt.Errorf("保存前寻路维护未完成（已等%s）：%w", time.Since(started).Round(time.Second), err)
			}
			c.scheduleWorkFailure(w, err)
			return fmt.Errorf("保存前寻路维护失败：%w", err)
		}
		passes++
	}
}

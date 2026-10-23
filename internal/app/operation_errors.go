package app

import "fmt"

// 失败原件仍在Job内；只让同代、后续真实成功的操作替换当前错误显示。
// 作者已经提交而呈现失败时，Noop/Begin不能当作画面已经修复。
func (c *Controller) operationSucceededLocked(j Job) {
	if j.Status != "completed" || j.generation != c.generation {
		return
	}
	if j.order > c.lastSuccess {
		c.lastSuccess = j.order
	}
	r := j.Receipt
	presented := r != nil && r.Submission != 0 && r.DeviceEpoch != 0 && r.Identity.Scene == c.scene && r.Identity.DocID == j.DocID && r.Identity.Revision == j.Revision && !r.CompletedUTC.IsZero() && !r.PresentedUTC.IsZero()
	if presented && j.order > c.lastPresentedSuccess {
		c.lastPresentedSuccess = j.order
	}
	if c.lastError == "" || j.order < c.errorOrder || c.errorNeedsPresentation && !presented {
		return
	}
	c.lastError, c.errorJob, c.errorOrder, c.errorNeedsPresentation = "", "", 0, false
}

// UIErrorScope只取小身份，不克隆资产/Unsupported，也不等待保存I/O。
func (c *Controller) UIErrorScope() (string, uint64, uint64) {
	c.mu.RLock()
	doc, generation, scene, camera, revision, order, success := c.doc, c.generation, c.scene, c.camera.Revision, c.mirrorRevision, c.nextJob, c.lastSuccess
	environment, simulation := uint64(0), uint64(0)
	if c.playback != nil {
		simulation = c.playback.revision
	}
	if c.prepared != nil {
		environment = c.prepared.Scene.Environment.Revision
	}
	c.mu.RUnlock()
	docID := ""
	if doc != nil {
		docID = doc.State().DocID
	}
	return fmt.Sprintf("%d/%s/%d/%d/%d/%d/%d", generation, docID, scene, revision, camera, environment, simulation), order, success
}

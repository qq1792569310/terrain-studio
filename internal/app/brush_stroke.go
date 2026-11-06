package app

import (
	"errors"
	"sort"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
)

// brush.stroke只携BrushStroke；笔刷参数沿brush.begin同一份深拷贝与互斥校验。
func cloneBrushStrokeCommand(cmd *Command) error {
	if cmd.Action != "brush.stroke" {
		if cmd.BrushStroke != nil {
			return errors.New("非brush.stroke命令携带BrushStroke正文")
		}
		return nil
	}
	if cmd.BrushStroke == nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 {
		return errors.New("brush.stroke需要唯一BrushStroke正文，不混入其他作者写入")
	}
	v := *cmd.BrushStroke
	if len(v.Points) == 0 || len(v.Points) > editdoc.BrushStrokeMaxPoints {
		return errors.New("brush.stroke点列需要1..256个点")
	}
	begin := v.Begin("")
	probe := Command{Action: "brush.begin", BrushBegin: &begin}
	if err := cloneBrushCommand(&probe); err != nil {
		return err
	}
	b := probe.BrushBegin
	v.Composite, v.Water, v.Texture, v.Cliff, v.Ramp = b.Composite, b.Water, b.Texture, b.Cliff, b.Ramp
	v.Points = append([]editdoc.BrushStrokePoint(nil), v.Points...)
	cmd.BrushStroke = &v
	return nil
}

// brushStrokeStep按原worker同一历史准入/重试执行一个内部begin/stamp/end；
// committed表示文档调用已成功，之后只剩归账错误。
func (c *Controller) brushStrokeStep(item work, sub Command, doc *editdoc.Document, prepared *sceneimport.Prepared) (editdoc.BrushReceipt, bool, error) {
	meta := editdoc.Meta{CommandID: sub.ID, ExpectedRevision: sub.ExpectedRevision}
	var receipt editdoc.BrushReceipt
	var err error
	admissionStart := time.Now()
	for attempt := 0; ; attempt++ {
		item.command = sub
		if err = cloneBrushCommand(&item.command); err != nil {
			return receipt, false, err
		}
		var prefixCredit *terrainWorkspaceCredit
		scope, prepareErr := c.beginHistoryAttempt(item, doc, prepared)
		if prepareErr != nil {
			err = prepareErr
		} else {
			err = c.runtime.run(item.ctx, func() error {
				switch sub.Action {
				case "brush.begin":
					if e := c.prepareStrokeBegin(doc, prepared, item.command.BrushBegin, sub.ExpectedRevision, &prefixCredit); e != nil {
						return e
					}
					if e := c.sealHistoryAttempt(scope); e != nil {
						return e
					}
					v, e := doc.BeginBrush(meta, *item.command.BrushBegin)
					receipt = v
					return e
				case "brush.stamp":
					if e := c.sealHistoryAttempt(scope); e != nil {
						return e
					}
					v, e := doc.StampBrush(meta, *item.command.BrushStamp)
					receipt = v
					return e
				default:
					if e := c.sealHistoryAttempt(scope); e != nil {
						return e
					}
					v, e := doc.EndBrush(meta, *item.command.BrushEnd)
					receipt = v
					return e
				}
			})
		}
		cleanupErr := c.finishHistoryAttempt(scope, doc)
		prefixCredit.release()
		if err == nil {
			return receipt, true, cleanupErr
		}
		err = historyAttemptError(err, cleanupErr)
		if cleanupErr == nil && errors.Is(err, editdoc.ErrHistoryAdmissionBusy) && time.Since(admissionStart) < historyAdmissionWait {
			if err = waitHistoryRetry(item.ctx, attempt); err != nil {
				return receipt, false, err
			}
			continue
		}
		return receipt, false, err
	}
}

// 同原brush.begin：借短锁下的不可变资源视图做水/坡道前缀准备。
func (c *Controller) prepareStrokeBegin(doc *editdoc.Document, prepared *sceneimport.Prepared, begin *editdoc.BrushBegin, revision uint64, credit **terrainWorkspaceCredit) error {
	c.mu.RLock()
	view := *prepared
	if prepared.Cliffs != nil {
		cliffs := *prepared.Cliffs
		view.Cliffs = &cliffs
		if cliffs.Topology != nil {
			topology := *cliffs.Topology
			cliffs.Topology = &topology
		}
	}
	c.mu.RUnlock()
	quote, err := quoteWaterBeginWorkspace(doc, &view, begin, revision)
	if err != nil {
		return err
	}
	if quote != 0 {
		if *credit, err = c.acquireTerrainWorkspace(quote); err != nil {
			return err
		}
	}
	if err = prepareWaterBegin(doc, &view, begin, revision); err != nil {
		return err
	}
	return prepareRampBegin(doc, &view, begin, revision)
}

// runBrushStroke在唯一worker内一次完成begin+有序stamp+end：文档侧作为一笔事务，任一步失败整笔回到笔前；
// 成功后才把各stamp的同体delta按序交给渲染尾，作业到最终revision的新帧呈现才completed。
func (c *Controller) runBrushStroke(item work, doc *editdoc.Document, prepared *sceneimport.Prepared, state editdoc.State) {
	stroke := *item.command.BrushStroke
	id := item.command.ID
	if err := c.reserveRenderSlot(item.ctx, state.DocID, item.generation); err != nil {
		c.fail(item.job, err)
		return
	}
	meta := editdoc.Meta{CommandID: id, ExpectedRevision: item.command.ExpectedRevision}
	replay, replayed, err := doc.BeginBrushStroke(meta, stroke)
	if err != nil || replayed {
		c.releaseRenderReservation()
		if err != nil {
			c.fail(item.job, err)
			return
		}
		c.updateJob(item.job, func(j *Job) {
			b := replay
			b.Change = editdoc.ChangeSet{}
			j.DocID, j.Revision, j.Replayed, j.Noop, j.Brush = replay.Change.DocID, replay.Change.Revision, true, replay.Change.Noop, &b
			j.AuthorCommittedUTC = time.Now().UTC()
			j.Status, j.CompletedUTC = "completed", time.Now().UTC()
		})
		return
	}
	dropPending := func() {
		c.mu.Lock()
		c.strokePending = nil
		c.mu.Unlock()
	}
	abort := func(err error) {
		err = errors.Join(err, doc.AbortBrushStroke())
		dropPending()
		c.releaseRenderReservation()
		c.fail(item.job, err)
	}
	revision := item.command.ExpectedRevision
	step := func(sub Command) (editdoc.BrushReceipt, bool, error) {
		sub.ID, sub.DocID, sub.ExpectedRevision = id, state.DocID, revision
		v, committed, err := c.brushStrokeStep(item, sub, doc, prepared)
		if committed {
			revision = v.Change.Revision
		}
		return v, committed, err
	}
	begin := stroke.Begin(id)
	if _, _, err := step(Command{Action: "brush.begin", BrushBegin: &begin}); err != nil {
		abort(err)
		return
	}
	// 预分配保证各delta地址稳定：待交项登记后即计入地形实例预算，后续stamp准入照此基线。
	deltas := make([]editdoc.ChangeSet, 0, len(stroke.Points))
	var pending []int
	for n, point := range stroke.Points {
		v, _, err := step(Command{Action: "brush.stamp", BrushStamp: &editdoc.BrushStamp{StrokeID: id, Sequence: uint64(n + 1), World: point.World, Shift: point.Shift}})
		if err != nil {
			abort(err)
			return
		}
		deltas = append(deltas, v.Change)
		if terrainNeedsRender(v.Change) {
			pending = append(pending, n)
			c.mu.Lock()
			c.strokePending = append(c.strokePending, &deltas[n])
			c.mu.Unlock()
		}
	}
	end, committed, err := step(Command{Action: "brush.end", BrushEnd: &editdoc.BrushEnd{StrokeID: id, LastSequence: uint64(len(stroke.Points))}})
	if !committed {
		abort(err)
		return
	}
	postCommitErr := err
	receipt, err := doc.CommitBrushStroke(meta, end)
	if err != nil {
		dropPending()
		c.releaseRenderReservation()
		c.fail(item.job, err)
		return
	}
	merged := mergeStrokeDeltas(receipt.Change, deltas)
	var jobCredit *terrainWorkspaceCredit
	copyDelta := deltaSize(merged) <= 256
	if copyDelta && deltaSize(merged) != 0 && prepared.RampReady() {
		copyBytes, quoteErr := terrainDeltaOwned(&merged)
		if quoteErr == nil {
			jobCredit, quoteErr = c.acquireTerrainWorkspace(copyBytes)
		}
		copyDelta = quoteErr == nil
	}
	c.updateJob(item.job, func(j *Job) {
		if postCommitErr != nil {
			j.Error = postCommitErr.Error()
		}
		j.DocID, j.Revision, j.Noop = merged.DocID, merged.Revision, merged.Noop
		j.AuthorCommittedUTC = time.Now().UTC()
		j.Status = "author_committed"
		if copyDelta {
			j.Delta = &merged
		} else {
			j.DeltaTruncated = true
		}
		b := receipt
		b.Change = editdoc.ChangeSet{}
		j.Brush = &b
		if len(pending) == 0 {
			j.Status, j.CompletedUTC = "completed", time.Now().UTC()
		}
	})
	jobCredit.release()
	if len(pending) == 0 {
		c.releaseRenderReservation()
		return
	}
	// 文档已在最终revision而渲染尾逐项追上；期间跳过“文档根=尾末After”的刷新检查。
	c.mu.Lock()
	c.strokeFeeding = true
	c.mu.Unlock()
	for k, n := range pending {
		if k > 0 {
			if err = c.reserveRenderSlot(item.ctx, state.DocID, item.generation); err != nil {
				c.fail(item.job, err)
				break
			}
		}
		delta := &deltas[n]
		c.queueRenderDelta(item.job, item.generation, delta, true)
		c.send(event{job: item.job, generation: item.generation, delta: delta})
	}
	c.mu.Lock()
	c.strokeFeeding = false
	// 补交中断时未入尾的delta随本函数返回而释放，不再留账。
	c.strokePending = nil
	if err := c.refreshTerrainDocumentLocked(); err != nil {
		c.renderBlocked = true
	}
	c.wakeRenderLocked()
	c.mu.Unlock()
}

// mergeStrokeDeltas把各stamp的公开delta折成整笔净变化：点/寻路保首前值与末后值、回到原值者不留，
// 脏块按位并，Z跟随保首前末后；供回执Delta（超过256项按原规则截断）。
func mergeStrokeDeltas(base editdoc.ChangeSet, deltas []editdoc.ChangeSet) editdoc.ChangeSet {
	type key struct{ x, y int }
	points := map[key]editdoc.TerrainPointChange{}
	chunks := map[key]editdoc.DirtyMask{}
	pathing := map[key]editdoc.PathingChange{}
	updated := map[editdoc.Handle]editdoc.PlacementChange{}
	for _, d := range deltas {
		for _, p := range d.Points {
			if old, ok := points[key{p.X, p.Y}]; ok {
				p.Before = old.Before
			}
			points[key{p.X, p.Y}] = p
		}
		for _, c := range d.DirtyChunks {
			chunks[key{c.X, c.Y}] |= c.Mask
		}
		for _, p := range d.Pathing {
			if old, ok := pathing[key{p.X, p.Y}]; ok {
				p.Before = old.Before
			}
			pathing[key{p.X, p.Y}] = p
		}
		for _, u := range d.Updated {
			if old, ok := updated[u.After.Handle]; ok {
				u.Before = old.Before
			}
			updated[u.After.Handle] = u
		}
	}
	for k, p := range points {
		if p.Before != p.After {
			base.Points = append(base.Points, editdoc.TerrainPointChange{X: k.x, Y: k.y, Before: p.Before, After: p.After})
		}
	}
	sort.Slice(base.Points, func(i, j int) bool {
		a, b := base.Points[i], base.Points[j]
		return a.Y < b.Y || a.Y == b.Y && a.X < b.X
	})
	for k, m := range chunks {
		base.DirtyChunks = append(base.DirtyChunks, editdoc.DirtyChunk{X: k.x, Y: k.y, Mask: m})
	}
	sort.Slice(base.DirtyChunks, func(i, j int) bool {
		a, b := base.DirtyChunks[i], base.DirtyChunks[j]
		return a.Y < b.Y || a.Y == b.Y && a.X < b.X
	})
	for _, p := range pathing {
		if p.Before != p.After {
			base.Pathing = append(base.Pathing, p)
		}
	}
	sort.Slice(base.Pathing, func(i, j int) bool {
		a, b := base.Pathing[i], base.Pathing[j]
		return a.Y < b.Y || a.Y == b.Y && a.X < b.X
	})
	for _, u := range updated {
		if u.Before != u.After {
			base.Updated = append(base.Updated, u)
		}
	}
	sort.Slice(base.Updated, func(i, j int) bool {
		a, b := base.Updated[i].After.Handle, base.Updated[j].After.Handle
		return a.Slot < b.Slot || a.Slot == b.Slot && a.Generation < b.Generation
	})
	for _, u := range base.Updated {
		base.PlacementEvents = append(base.PlacementEvents, editdoc.PlacementEvent{Kind: editdoc.PlacementEventUpdate, Handle: u.After.Handle})
	}
	return base
}

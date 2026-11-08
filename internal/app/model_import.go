package app

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func cloneModelImportCommand(cmd *Command) error {
	if cmd.Action != "model.import" {
		if cmd.ModelImport != nil {
			return errors.New("只有model.import接受ModelImport正文")
		}
		return nil
	}
	v := cmd.ModelImport
	if v == nil || cmd.ExpectedRevision == 0 || cmd.DocID == "" || cmd.Special != nil || cmd.Region != nil || cmd.MapCamera != nil || cmd.Unit != nil || cmd.TerrainPalette != nil || cmd.TerrainGlobal != nil || cmd.MapResize != nil || cmd.MapBounds != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.BrushStroke != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Weather != nil || cmd.ProfilePrepare != nil || cmd.Path != "" || cmd.GameDir != "" || cmd.EditorProfileID != "" || len(cmd.Edit.Add)+len(cmd.Edit.Update)+len(cmd.Edit.Remove)+len(cmd.Edit.Height) != 0 {
		return errors.New("model.import需要唯一ModelImport正文及DocID/ExpectedRevision")
	}
	if (strings.TrimSpace(v.SourcePath) == "") == (strings.TrimSpace(v.ModelPath) == "") {
		return errors.New("SourcePath与ModelPath必须二选一")
	}
	if v.ModelPath != "" && v.DependencyRoot != "" {
		return errors.New("DependencyRoot只用于外部SourcePath模型")
	}
	if v.Kind != "" && v.Kind != "doodad" && v.Kind != "destructible" {
		return errors.New("模型导入仅支持doodad/destructible，不接受unit/item")
	}
	for _, value := range []string{v.SourcePath, v.ModelPath, v.DependencyRoot, v.Name} {
		if len(value) > 4096 || strings.ContainsRune(value, 0) {
			return errors.New("模型导入字符串超过4096字节或含NUL")
		}
	}
	x := *v
	cmd.ModelImport = &x
	return nil
}

func modelImportFingerprint(cmd Command) ([32]byte, error) {
	data, err := json.Marshal(struct {
		DocID    string
		Revision uint64
		Request  *sceneimport.ModelImportRequest
	}{cmd.DocID, cmd.ExpectedRevision, cmd.ModelImport})
	return sha256.Sum256(data), err
}

// 命令重放先于文件冻结及类型分配；已提交但尚未呈现的重放共享原帧目标。
func (c *Controller) replayModelImport(item work, fingerprint [32]byte) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	memo, ok := c.modelImportMemos[item.command.ID]
	if !ok {
		return false, nil
	}
	if memo.fingerprint != fingerprint {
		return true, editdoc.ErrCommandConflict
	}
	old, ok := c.jobs[memo.job]
	if !ok {
		return true, errors.New("模型导入原作业已退出保留窗口")
	}
	j := c.jobs[item.job]
	old.ID, old.order, old.generation, old.Replayed = j.ID, j.order, j.generation, true
	c.jobs[item.job] = old
	if goal, exists := c.goals[memo.job]; exists {
		c.goals[item.job] = goal
	}
	c.operationSucceededLocked(old)
	return true, nil
}

func (c *Controller) queueModelImport(item work) {
	fingerprint, err := modelImportFingerprint(item.command)
	if err == nil {
		var replay bool
		replay, err = c.replayModelImport(item, fingerprint)
		if replay && err == nil {
			return
		}
	}
	if err != nil {
		c.fail(item.job, err)
		return
	}
	c.mu.RLock()
	doc, previous := c.doc, c.prepared
	var snapshot *sceneimport.Prepared
	if previous != nil {
		value := *previous
		snapshot = &value
	}
	c.mu.RUnlock()
	if doc == nil || snapshot == nil {
		c.fail(item.job, errors.New("模型导入所需文档未安装"))
		return
	}
	state := doc.State()
	if state.DocID != item.command.DocID || state.Revision != item.command.ExpectedRevision {
		c.fail(item.job, editdoc.ErrRevisionConflict)
		return
	}
	if state.ActiveStrokeID != "" {
		c.fail(item.job, editdoc.ErrStrokeActive)
		return
	}
	if err = c.renderWriteAllowed(state.DocID, item.generation); err != nil {
		c.fail(item.job, err)
		return
	}
	candidate, members, result, err := sceneimport.PrepareModelImport(item.ctx, doc, snapshot, *item.command.ModelImport)
	if err != nil {
		c.fail(item.job, err)
		return
	}
	if err = c.reserveRenderSlot(item.ctx, state.DocID, item.generation); err != nil {
		c.fail(item.job, err)
		return
	}
	reserved := true
	defer func() {
		if reserved {
			c.releaseRenderReservation()
		}
	}()
	var delta editdoc.ChangeSet
	err = c.runtime.runAuthor(item.ctx, func() error {
		c.mu.RLock()
		defer c.mu.RUnlock()
		if c.doc != doc || c.prepared != previous {
			return editdoc.ErrRevisionConflict
		}
		if err := c.renderWriteAllowedLocked(state.DocID, item.generation); err != nil {
			return err
		}
		var err error
		delta, err = doc.ImportResources(editdoc.Meta{CommandID: item.command.ID, ExpectedRevision: item.command.ExpectedRevision}, members)
		return err
	})
	if err != nil {
		c.fail(item.job, err)
		return
	}
	c.mu.Lock()
	if c.modelImportMemos == nil {
		c.modelImportMemos = map[string]profilePrepareMemo{}
	}
	for len(c.modelImportMemoOrder) >= 1024 {
		delete(c.modelImportMemos, c.modelImportMemoOrder[0])
		c.modelImportMemoOrder = c.modelImportMemoOrder[1:]
	}
	c.modelImportMemos[item.command.ID] = profilePrepareMemo{fingerprint, item.job}
	c.modelImportMemoOrder = append(c.modelImportMemoOrder, item.command.ID)
	if delta.ResourcesChanged && !delta.Replayed {
		c.resourceRecovery = candidate
	}
	c.mu.Unlock()
	c.updateJob(item.job, func(j *Job) {
		j.DocID, j.Revision, j.Replayed, j.Noop = delta.DocID, delta.Revision, delta.Replayed, delta.Noop
		j.Status, j.AuthorCommittedUTC = "author_committed", time.Now().UTC()
		j.TerrainRuntime = terrainRuntimeSummary(delta.Terrain)
		result.Members = append([]string(nil), result.Members...)
		j.ModelImport = &result
		if deltaSize(delta) <= 256 {
			copy := cloneDelta(delta)
			j.Delta = &copy
		} else {
			j.DeltaTruncated = true
		}
		if !terrainNeedsRender(delta) {
			j.Status, j.CompletedUTC = "completed", time.Now().UTC()
		}
	})
	if !terrainNeedsRender(delta) {
		return
	}
	c.queueRenderDelta(item.job, item.generation, &delta, true)
	reserved = false
	reply := make(chan error, 1)
	c.send(event{job: item.job, generation: item.generation, delta: &delta, resourceProfiles: &resourceProfilesWork{item: item, doc: doc, previous: previous, candidate: candidate}, reply: reply})
	select {
	case <-reply:
	case <-item.ctx.Done():
		c.fail(item.job, item.ctx.Err())
	}
}

func (c *Controller) prepareResourceHistory(item work, doc *editdoc.Document) (*resourceProfilesWork, error) {
	c.mu.RLock()
	previous := c.prepared
	var snapshot *sceneimport.Prepared
	if previous != nil {
		value := *previous
		snapshot = &value
	}
	c.mu.RUnlock()
	candidate, err := sceneimport.RefreshImportedProfiles(item.ctx, doc, snapshot)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.resourceRecovery = candidate
	c.mu.Unlock()
	return &resourceProfilesWork{item: item, doc: doc, previous: previous, candidate: candidate}, nil
}

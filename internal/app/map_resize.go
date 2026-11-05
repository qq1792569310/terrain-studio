package app

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func mapResizeAction(action string) bool { return action == "map.resize" || action == "map.bounds" }

// bootstrapAction 为冷安装后由首帧／首次调度链完成的作业：Open、恢复与整图重排共用同一完成链。
func bootstrapAction(action string) bool {
	return action == "open" || action == "recover" || mapResizeAction(action)
}

func cloneMapResizeCommand(cmd *Command) error {
	if !mapResizeAction(cmd.Action) {
		if cmd.MapResize != nil || cmd.MapBounds != nil {
			return errors.New("地图尺寸正文与Action不符")
		}
		return nil
	}
	if cmd.Action == "map.resize" && (cmd.MapResize == nil || cmd.MapBounds != nil) || cmd.Action == "map.bounds" && (cmd.MapBounds == nil || cmd.MapResize != nil) {
		return errors.New("map.resize需要MapResize正文，map.bounds需要MapBounds正文")
	}
	if cmd.Special != nil || cmd.Region != nil || cmd.MapCamera != nil || cmd.Unit != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Weather != nil || cmd.ProfilePrepare != nil || cmd.Path != "" || cmd.GameDir != "" || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 {
		return errors.New("地图尺寸命令需要唯一正文")
	}
	if cmd.MapResize != nil {
		value := *cmd.MapResize
		value.Playable = cloneStaticValue(value.Playable)
		cmd.MapResize = &value
	} else {
		value := *cmd.MapBounds
		cmd.MapBounds = &value
	}
	return nil
}

// resizeDocument 由当前作者正文整图重排出新文档，走与Open相同的整场景冷准备与owner安装；
// 失败时只关闭候选，原文档、场景与历史保持。占有唯一worker直到安装回执。
func (c *Controller) resizeDocument(item work, doc *editdoc.Document, prepared *sceneimport.Prepared) {
	fail := func(stage string, err error) {
		c.mu.Lock()
		if c.generation == item.generation {
			c.loading = false
			c.stage = stage
		}
		c.mu.Unlock()
		if err != nil {
			c.fail(item.job, err)
		}
	}
	spec := editdoc.MapResize{Playable: item.command.MapBounds}
	if item.command.MapResize != nil {
		spec = *item.command.MapResize
	}
	gameDir, profile := prepared.GameDir, prepared.EditorProfile
	paths, err := gamedata.Discover(gameDir)
	if err != nil {
		fail("整图重排未完成，原文档保持", err)
		return
	}
	private := filepath.Join(c.opts.WorkDir, "documents", NewID())
	if err = os.MkdirAll(private, 0700); err != nil {
		fail("整图重排未完成，原文档保持", err)
		return
	}
	var rulesID string
	base := sceneimport.ResizeRulesWithProfile(item.ctx, gameDir, profile)
	rules := func(read func(string) ([]byte, error)) (editdoc.BrushRules, error) {
		value, err := base(read)
		rulesID = value.ID
		return value, err
	}
	policy := &sceneimport.PolicyHolder{}
	meta := editdoc.Meta{CommandID: item.command.ID, ExpectedRevision: item.command.ExpectedRevision}
	next, receipt, err := doc.Resize(meta, spec, c.authorOpenOptions(private, paths, nil, policy), rules)
	if err != nil {
		fail("整图重排未完成，原文档保持", err)
		return
	}
	c.updateJob(item.job, func(j *Job) {
		value := receipt
		value.RewrittenMembers = append([]string(nil), receipt.RewrittenMembers...)
		value.CameraScripts = append([]string(nil), receipt.CameraScripts...)
		j.Resize = &value
		j.DocID, j.Revision = receipt.DocID, receipt.BaseRevision
		if next == nil {
			j.Noop, j.Status, j.CompletedUTC = true, "completed", time.Now().UTC()
		}
	})
	if next == nil {
		fail("已打开：整图重排无变化", nil)
		return
	}
	c.log("整图重排：原文档=%s 新文档=%s %v→%v格 不可玩%+v 删除DOO=%d 特殊=%d 单位=%d 区域=%d（裁剪%d） 镜头=%d 改写=%v 脚本镜头边界=%v%s",
		receipt.DocID, receipt.NewDocID, receipt.Before.Tiles, receipt.After.Tiles, receipt.After.Unplayable, receipt.RemovedDoodads, receipt.RemovedSpecial, receipt.RemovedUnits, receipt.RemovedRegions, receipt.ClippedRegions, receipt.RemovedCameras, receipt.RewrittenMembers, receipt.CameraScripts, receipt.ScriptNote)
	item.reuse = prepared
	c.installOpened(item, next, gameDir, profile, rulesID, policy)
}

package app

import (
	"bytes"
	"errors"
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func cloneBrushCommand(cmd *Command) error {
	n := 0
	if cmd.BrushBegin != nil {
		v := *cmd.BrushBegin
		cmd.BrushBegin = &v
		n++
	}
	if cmd.BrushStamp != nil {
		v := *cmd.BrushStamp
		cmd.BrushStamp = &v
		n++
	}
	if cmd.BrushEnd != nil {
		v := *cmd.BrushEnd
		cmd.BrushEnd = &v
		n++
	}
	expected := false
	switch cmd.Action {
	case "brush.begin":
		expected = cmd.BrushBegin != nil
	case "brush.stamp":
		expected = cmd.BrushStamp != nil
	case "brush.end":
		expected = cmd.BrushEnd != nil
	default:
		if n != 0 {
			return errors.New("非笔刷命令携带笔刷正文")
		}
		return nil
	}
	if n != 1 || !expected || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 {
		return errors.New("笔刷命令需要唯一对应正文，不混入其他作者写入")
	}
	return nil
}

// 原生事件在单worker绑定当前前态；外部请求没有gui标记，原CAS一字不改。
func bindWorkerCommand(cmd Command, state editdoc.State, cameraRevision uint64) (Command, error) {
	if err := commandDocument(Command{Action: cmd.Action, DocID: cmd.DocID, ExpectedRevision: state.Revision}, state); err != nil {
		return cmd, err
	}
	if !cmd.gui {
		return cmd, nil
	}
	if cmd.cameraRevision != 0 && cmd.Action != "brush.end" && cmd.cameraRevision != cameraRevision {
		return cmd, errors.New("输入相机已改变，拒绝旧指针事件")
	}
	cmd.ExpectedRevision = state.Revision
	if cmd.BrushEnd != nil {
		v := *cmd.BrushEnd
		v.LastSequence = state.StrokeSequence
		cmd.BrushEnd = &v
	}
	return cmd, nil
}
func eventStillCurrent(e event, generation uint64, docID string) bool {
	// 后台新Open尚未成功，旧文档已经提交的局部事件仍属于现有作者，不能静默丢弃。
	return e.generation == generation || (e.delta != nil && docID != "" && e.delta.DocID == docID)
}
func deltaSize(d editdoc.ChangeSet) int {
	return len(d.Added) + len(d.Removed) + len(d.Updated) + len(d.Points) + len(d.DirtyChunks)
}
func cloneDelta(d editdoc.ChangeSet) editdoc.ChangeSet {
	d.Added = append([]editdoc.Placement(nil), d.Added...)
	d.Removed = append([]editdoc.Placement(nil), d.Removed...)
	d.Updated = append([]editdoc.PlacementChange(nil), d.Updated...)
	d.Points = append([]editdoc.TerrainPointChange(nil), d.Points...)
	d.DirtyChunks = append([]editdoc.DirtyChunk(nil), d.DirtyChunks...)
	return d
}
func bridgeDelta(d editdoc.ChangeSet, p *sceneimport.Prepared, mirrorRevision uint64) (render.ChangeSet, error) {
	out := render.ChangeSet{DocID: d.DocID, BaseRevision: d.BaseRevision, Revision: d.Revision}
	if p == nil || d.DocID != p.Scene.DocID || d.BaseRevision != mirrorRevision || d.Revision != d.BaseRevision+1 {
		return out, errors.New("作者delta与当前拾取/渲染基底不一致")
	}
	for _, v := range d.Points {
		if v.X < 0 || v.Y < 0 || v.X >= p.Terrain.Width || v.Y >= p.Terrain.Height {
			return out, errors.New("作者点索引越界")
		}
		index := v.Y*p.Terrain.Width + v.X
		if !bytes.Equal(p.GroundBytes[index*7:index*7+7], v.Before[:]) {
			return out, errors.New("作者完整7B净证与镜像不一致")
		}
		if (v.Before[1]^v.After[1])&0xc0 != 0 || !bytes.Equal(v.Before[2:], v.After[2:]) {
			return out, errors.New("高度delta改变了未支持的作者位")
		}
		out.Terrain = append(out.Terrain, render.TerrainPointChange{Index: uint32(index), Before: v.Before, After: v.After})
	}
	for _, v := range d.DirtyChunks {
		if v.X < 0 || v.Y < 0 {
			return out, errors.New("派生块越界")
		}
		// 真实水/岸线已由作者提交前的不可变policy拒绝；潜在Shoreline位不冒已存在消费者。
		mask := render.DirtyMask(v.Mask &^ editdoc.DirtyShoreline)
		if v.Mask&editdoc.DirtyGeometry != 0 {
			mask |= render.DirtyNormals | render.DirtyShadeReceiver
		}
		out.Dirty = append(out.Dirty, render.DirtyChunk{X: uint32(v.X), Y: uint32(v.Y), Mask: mask})
	}
	object := func(v editdoc.Placement) (render.Object, error) {
		profile, ok := p.FindProfile(v.TypeID, v.Variation)
		if !ok || !profile.Editable || v.Life == 0 {
			return render.Object{}, fmt.Errorf("对象%s/%d未通过不可变能力清单", v.TypeID, v.Variation)
		}
		return sceneimport.ObjectFor(v, profile), nil
	}
	for _, v := range d.Removed {
		old, exists := p.Placements[v.Handle]
		if !exists || old != v {
			return out, errors.New("删除对象镜像身份/正文不符")
		}
		o, err := object(v)
		if err != nil {
			return out, err
		}
		out.Remove = append(out.Remove, o.ID)
	}
	for _, v := range d.Added {
		if _, exists := p.Placements[v.Handle]; exists {
			return out, errors.New("新增对象身份已存在")
		}
		o, err := object(v)
		if err != nil {
			return out, err
		}
		out.Upsert = append(out.Upsert, o)
	}
	for _, v := range d.Updated {
		old, exists := p.Placements[v.Before.Handle]
		if !exists || old != v.Before || v.After.Handle != v.Before.Handle {
			return out, errors.New("变换对象镜像或身份不符")
		}
		before, err := object(v.Before)
		if err != nil {
			return out, err
		}
		after, err := object(v.After)
		if err != nil {
			return out, err
		}
		out.Updated = append(out.Updated, render.ObjectUpdate{Before: before, After: after})
	}
	return out, nil
}
func (c *Controller) apply(e event) error {
	c.mu.RLock()
	r, p, revision := c.renderer, c.prepared, c.mirrorRevision
	c.mu.RUnlock()
	if r == nil || p == nil {
		return errors.New("作者已提交，但渲染器未就绪")
	}
	d := *e.delta
	delta, err := bridgeDelta(d, p, revision)
	if err != nil {
		return fmt.Errorf("作者版本%d已保留，桥接失败：%w", d.Revision, err)
	}
	status := r.Status()
	if err = r.Apply(delta); err != nil {
		return fmt.Errorf("作者版本%d已保留，局部呈现失败：%w", d.Revision, err)
	}
	c.mu.Lock()
	for _, v := range delta.Terrain {
		copy(p.GroundBytes[int(v.Index)*7:int(v.Index)*7+7], v.After[:])
	}
	for _, v := range d.Removed {
		delete(p.Placements, v.Handle)
	}
	for _, v := range d.Added {
		p.Placements[v.Handle] = v
	}
	for _, v := range d.Updated {
		p.Placements[v.After.Handle] = v.After
	}
	c.mirrorRevision = d.Revision
	if c.selectedObject != nil {
		if _, exists := p.Placements[*c.selectedObject]; !exists {
			c.selectedObject = nil
		}
	}
	c.mu.Unlock()
	c.markFrameGoal(e.job, status)
	c.updateJob(e.job, func(j *Job) { j.ApplyAcceptedUTC = utcNow() })
	c.log("局部编辑已接纳：文档=%s 作者代=%d 点=%d 新增=%d 删除=%d 变换=%d", d.DocID, d.Revision, len(delta.Terrain), len(delta.Upsert), len(delta.Remove), len(delta.Updated))
	return nil
}
func (c *Controller) ReadTerrain(docID string, expected uint64, rect [4]int) (editdoc.TerrainView, error) {
	c.mu.RLock()
	d := c.doc
	c.mu.RUnlock()
	if d == nil {
		return editdoc.TerrainView{}, errors.New("尚未打开文档")
	}
	if docID == "" || d.State().DocID != docID {
		return editdoc.TerrainView{}, editdoc.ErrRevisionConflict
	}
	return d.ReadTerrain(expected, rect)
}

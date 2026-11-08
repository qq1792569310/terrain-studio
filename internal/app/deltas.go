package app

import (
	"bytes"
	"errors"
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func cloneBrushCommand(cmd *Command) error {
	n := 0
	if cmd.BrushBegin != nil {
		v := *cmd.BrushBegin
		if v.Tool == editdoc.BrushComposite {
			if v.Texture != nil || v.Cliff != nil || v.Water != nil || v.Ramp != nil {
				return editdoc.ErrInvalidEdit
			}
			if err := editdoc.ValidateCompositeBrush(v.Composite); err != nil {
				return err
			}
		} else if v.Composite != nil {
			return editdoc.ErrInvalidEdit
		}
		v.Composite = editdoc.CloneCompositeBrush(v.Composite)
		if v.Texture != nil {
			texture := *v.Texture
			v.Texture = &texture
		}
		if v.Cliff != nil {
			value := *v.Cliff
			v.Cliff = &value
		}
		if v.Water != nil {
			value := *v.Water
			v.Water = &value
		}
		v.CliffPrefix = nil
		if v.Ramp != nil {
			r := *v.Ramp
			if r.Material != nil {
				m := *r.Material
				if m.GroundID != nil {
					id := *m.GroundID
					m.GroundID = &id
				}
				if m.Variation != nil {
					value := *m.Variation
					m.Variation = &value
				}
				r.Material = &m
			}
			v.Ramp = &r
		}
		v.MaterialGrant = nil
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
	metadata := 0
	if d.MetadataChanges != 0 || d.ResourcesChanged {
		metadata = 1
	}
	return len(d.Added) + len(d.Removed) + len(d.Updated) + len(d.Points) + len(d.DirtyChunks) + len(d.Pathing) + len(d.PlacementEvents) + len(d.Units) + len(d.Shadow) + len(d.ResourceMembers) + metadata
}
func cloneDelta(d editdoc.ChangeSet) editdoc.ChangeSet {
	d.Terrain = nil
	d.Native = nil
	d.Added = append([]editdoc.Placement(nil), d.Added...)
	d.Removed = append([]editdoc.Placement(nil), d.Removed...)
	d.Updated = append([]editdoc.PlacementChange(nil), d.Updated...)
	d.Points = append([]editdoc.TerrainPointChange(nil), d.Points...)
	d.DirtyChunks = append([]editdoc.DirtyChunk(nil), d.DirtyChunks...)
	d.Pathing = append([]editdoc.PathingChange(nil), d.Pathing...)
	d.PlacementEvents = append([]editdoc.PlacementEvent(nil), d.PlacementEvents...)
	d.Units = append([]editdoc.UnitChange(nil), d.Units...)
	d.Shadow = append([]editdoc.ShadowCell(nil), d.Shadow...)
	d.ResourceMembers = append([]string(nil), d.ResourceMembers...)
	return d
}
func bridgeDelta(d editdoc.ChangeSet, p *sceneimport.Prepared, mirrorRevision uint64) (render.ChangeSet, error) {
	out := render.ChangeSet{DocID: d.DocID, BaseRevision: d.BaseRevision, Revision: d.Revision}
	if p == nil || d.DocID != p.Scene.DocID || d.BaseRevision != mirrorRevision || (d.Revision != d.BaseRevision+1 && !(d.Terrain != nil && d.Revision == d.BaseRevision && terrainNeedsRender(d))) {
		return out, errors.New("作者delta与当前拾取/渲染基底不一致")
	}
	if d.Native != nil {
		if err := d.Native.Validate(p.Scene.NativePoints); err != nil {
			return out, err
		}
	}
	if err := validateHostTerrainProofs(d.Terrain); err != nil {
		return out, err
	}
	if err := validateAuthorTerrainPlan(d, p, mirrorRevision); err != nil {
		return out, err
	}
	out.TerrainPlan = d.Terrain
	out.NativePoints = d.Native
	if d.Terrain != nil && p.RampReady() {
		palette := d.Terrain.PaletteDelta()
		out.TerrainMaterials = &palette
	}
	ramp := trustedRampPlan(d.Terrain)
	water := trustedWaterPlan(d.Terrain)
	composite := d.Terrain != nil && d.Terrain.Info().Kind == editdoc.TerrainPlanComposite
	var authority compositeTerrainAuthorization
	var special bool
	var err error
	var kinds render.TerrainChangeMask
	if composite {
		authority, err = newCompositeTerrainAuthorization(d.Terrain)
		if err == nil {
			defer authority.clear()
			kinds, err = compositeTerrainChangeKinds(d.Points, &authority)
		}
	} else {
		special, err = trustedSpecialPlan(d.Terrain, p)
		if err == nil {
			kinds, err = terrainChangeKinds(d.Points, ramp, water)
			if special {
				kinds, err = terrainChangeKindsFromPlan(d.Points, d.Terrain, ramp, water)
			}
		}
	}
	if err != nil {
		return out, err
	}
	out.TerrainChanges = kinds
	groundLimit := terrainGroundLimit(d, p)
	for _, v := range d.Points {
		if v.X < 0 || v.Y < 0 || v.X >= p.Terrain.Width || v.Y >= p.Terrain.Height {
			return out, errors.New("作者点索引越界")
		}
		index := v.Y*p.Terrain.Width + v.X
		before := p.GroundBytes[index*7 : index*7+7]
		if p.Scene.NativePoints != nil {
			point, e := p.Scene.NativePoints.AuthorPoint(uint32(index))
			if e != nil {
				return out, e
			}
			before = point[:]
		}
		if !bytes.Equal(before, v.Before[:]) {
			return out, errors.New("作者完整7B净证与镜像不一致")
		}
		blocked := byte(0xd0)
		if ramp {
			blocked = 0x40
		}
		if water {
			blocked = 0
		}
		if special && specialRampAllowed(d.Terrain, v) {
			blocked &^= 0x10
		}
		if composite {
			if err := authority.authorize(v); err != nil {
				return out, err
			}
		} else if (v.Before[1]^v.After[1])&0xc0 != 0 || (v.Before[3]^v.After[3])&0xc0 != 0 || !water && (v.Before[2] != v.After[2] || v.Before[3] != v.After[3]) || (v.Before[4]^v.After[4])&blocked != 0 || (d.Terrain == nil && ((v.Before[5]^v.After[5])&0xe0 != 0 || v.Before[6] != v.After[6])) {
			return out, errors.New("高度、纹理或荒芜delta改变了未支持的作者位")
		}
		if (v.Before[4]^v.After[4])&0x20 != 0 && !p.BlightAuthorReady() {
			return out, errors.New("荒芜作者delta缺少同文档完整准备资源")
		}
		if !composite && !ramp && !water && (v.Before[4]^v.After[4])&15 != 0 && int(v.After[4]&15) >= groundLimit {
			return out, errors.New("纹理净证不在原已驻留palette内")
		}
		out.Terrain = append(out.Terrain, render.TerrainPointChange{Index: uint32(index), Before: v.Before, After: v.After})
	}
	for _, v := range d.DirtyChunks {
		if v.X < 0 || v.Y < 0 {
			return out, errors.New("派生块越界")
		}
		mask, err := terrainDirty(v.Mask, p.Cliffs != nil)
		if err != nil {
			return out, err
		}
		if mask != 0 {
			out.Dirty = append(out.Dirty, render.DirtyChunk{X: uint32(v.X), Y: uint32(v.Y), Mask: mask})
		}
	}
	orderedShadow := false
	beforeGround, afterGround := ordinaryGroundEndpoints(p, d, out.Terrain)
	object := func(v editdoc.Placement, ground sceneimport.OrdinaryGround) (render.Object, error) {
		profile, ok := p.FindProfile(v.TypeID, v.Variation)
		if !ok || !profile.Editable || v.Life == 0 {
			return render.Object{}, fmt.Errorf("对象%s/%d未通过不可变能力清单", v.TypeID, v.Variation)
		}
		object, err := ground.ObjectFor(v, profile)
		if err != nil {
			return render.Object{}, err
		}
		orderedShadow = orderedShadow || object.ShadowMask != (render.AssetKey{})
		return object, nil
	}
	for _, v := range d.Removed {
		old, exists := p.Placements[v.Handle]
		if !exists || old != v {
			return out, errors.New("删除对象镜像身份/正文不符")
		}
		o, err := object(v, beforeGround)
		if err != nil {
			return out, err
		}
		out.Remove = append(out.Remove, o.ID)
	}
	for _, v := range d.Added {
		if _, exists := p.Placements[v.Handle]; exists {
			return out, errors.New("新增对象身份已存在")
		}
		o, err := object(v, afterGround)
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
		before, err := object(v.Before, beforeGround)
		if err != nil {
			return out, err
		}
		after, err := object(v.After, afterGround)
		if err != nil {
			return out, err
		}
		out.Updated = append(out.Updated, render.ObjectUpdate{Before: before, After: after, ChangeMask: objectChangeMask(v, before, after)})
	}
	if err := bridgeObjectEvents(d, &out, orderedShadow); err != nil {
		return out, err
	}
	if err := appendOrdinaryTiltUpdates(p, d, &out, beforeGround, afterGround); err != nil {
		return out, err
	}
	if err := appendUnitItemUpdates(p, d, &out); err != nil {
		return out, err
	}
	if err := appendUnitItemEdits(p, d, &out); err != nil {
		return out, err
	}
	out.SavedShadow = d.Shadow
	return out, nil
}

func objectChangeMask(v editdoc.PlacementChange, before, after render.Object) render.ObjectChangeMask {
	var mask render.ObjectChangeMask
	for n := 0; n < 3; n++ {
		if math.Float32bits(v.Before.Position[n]) != math.Float32bits(v.After.Position[n]) {
			mask |= render.ObjectChangePosition
		}
		if math.Float32bits(v.Before.Scale[n]) != math.Float32bits(v.After.Scale[n]) {
			mask |= render.ObjectChangeScale
		}
	}
	if math.Float32bits(v.Before.RuntimeAngle) != math.Float32bits(v.After.RuntimeAngle) ||
		before.Appearance.EffectiveScale == after.Appearance.EffectiveScale && [12]float32(before.World[:12]) != [12]float32(after.World[:12]) {
		mask |= render.ObjectChangeRotation
	}
	if v.Before.TypeID != v.After.TypeID || v.Before.Variation != v.After.Variation || v.Before.Flags != v.After.Flags || v.Before.Life != v.After.Life || before.Asset != after.Asset || before.ModelSourceKey != after.ModelSourceKey || before.Appearance.DefinitionRGB != after.Appearance.DefinitionRGB || before.Appearance.Opacity != after.Appearance.Opacity || before.ShadowMask != after.ShadowMask || before.ShadowOnly != after.ShadowOnly {
		mask |= render.ObjectChangeDefinition
	}
	return mask
}

func bridgeObjectEvents(d editdoc.ChangeSet, out *render.ChangeSet, shadow bool) error {
	wanted := map[editdoc.Handle]editdoc.PlacementEventKind{}
	add := func(h editdoc.Handle, kind editdoc.PlacementEventKind) error {
		if _, exists := wanted[h]; exists {
			return errors.New("对象delta身份重复或跨组交叉")
		}
		wanted[h] = kind
		return nil
	}
	for n, v := range d.Added {
		if err := add(v.Handle, editdoc.PlacementEventAdd); err != nil {
			return err
		}
		shadow = shadow || out.Upsert[n].ShadowMask != (render.AssetKey{})
	}
	for _, v := range d.Removed {
		if err := add(v.Handle, editdoc.PlacementEventRemove); err != nil {
			return err
		}
	}
	for _, v := range d.Updated {
		if err := add(v.Before.Handle, editdoc.PlacementEventUpdate); err != nil {
			return err
		}
	}
	for _, v := range out.Updated {
		shadow = shadow || v.Before.ShadowMask != (render.AssetKey{}) || v.After.ShadowMask != (render.AssetKey{})
	}
	// 旧无固定影子调用仍按原缺省顺序；写全事件后可追加地形派生变换。
	if len(d.PlacementEvents) == 0 && !shadow {
		for _, id := range out.Remove {
			out.ObjectEvents = append(out.ObjectEvents, render.ObjectEvent{Kind: render.ObjectEventRemove, ID: id})
		}
		for _, o := range out.Upsert {
			out.ObjectEvents = append(out.ObjectEvents, render.ObjectEvent{Kind: render.ObjectEventAdd, ID: o.ID})
		}
		for _, u := range out.Updated {
			out.ObjectEvents = append(out.ObjectEvents, render.ObjectEvent{Kind: render.ObjectEventUpdate, ID: u.After.ID})
		}
		return nil
	}
	if len(d.PlacementEvents) != len(wanted) {
		return errors.New("对象事务事件未完整覆盖正文")
	}
	seen := map[editdoc.Handle]bool{}
	for _, event := range d.PlacementEvents {
		kind, exists := wanted[event.Handle]
		if !exists || seen[event.Handle] || kind != event.Kind {
			return errors.New("对象事务事件重复或类型不符")
		}
		seen[event.Handle] = true
		out.ObjectEvents = append(out.ObjectEvents, render.ObjectEvent{Kind: render.ObjectEventKind(event.Kind), ID: render.ObjectID{Slot: event.Handle.Slot, Generation: event.Handle.Generation}})
	}
	return nil
}
func (c *Controller) apply(e event) (err error) {
	defer func() {
		if err != nil {
			c.blockRender()
		}
	}()
	if e.err != nil {
		return fmt.Errorf("作者版本%d已保留，资源准备失败：%w", e.delta.Revision, e.err)
	}
	if err = c.renderApplyOrder(e); err != nil {
		return err
	}
	if e.delta.ResourcesChanged {
		if err = c.acceptResourceProfiles(e); err != nil {
			return fmt.Errorf("作者版本%d已保留，导入资源接纳失败：%w", e.delta.Revision, err)
		}
	}
	c.mu.RLock()
	r, p, revision, clock, surface := c.renderer, c.prepared, c.mirrorRevision, c.playback, c.surface
	fx := c.fx
	c.mu.RUnlock()
	if r == nil || p == nil {
		return errors.New("作者已提交，但渲染器未就绪")
	}
	d := *e.delta
	var ownerQuote render.TerrainRuntimeIdentity
	if p.RampReady() {
		ownerQuote, err = r.TerrainIdentity()
		if err != nil {
			return err
		}
		if err = c.validateTerrainOwnerIdentity(r, ownerQuote); err != nil {
			return err
		}
	}
	if p.RampReady() {
		if err = validateHostTerrainProofs(d.Terrain); err != nil {
			return err
		}
	}
	delta, err := bridgeDelta(d, p, revision)
	if err != nil {
		return fmt.Errorf("作者版本%d已保留，桥接失败：%w", d.Revision, err)
	}
	binding, err := c.tailBinding(e)
	if err != nil {
		return err
	}
	delta, err = attachQueuedPlan(delta, binding)
	if err != nil {
		return err
	}
	if clock == nil {
		return errors.New("作者已提交，但模型时钟未就绪")
	}
	clockPatch, err := clock.plan(delta)
	if err != nil {
		return fmt.Errorf("作者版本%d已保留，模型运行体规划失败：%w", d.Revision, err)
	}
	surfacePlan, err := planTerrainDelta(surface, p, delta)
	if err != nil {
		return fmt.Errorf("作者版本%d已保留，地表索引候选失败：%w", d.Revision, err)
	}
	defer surfacePlan.abort()
	status := r.Status()
	if p.RampReady() {
		quote, quoteErr := r.TerrainApplyIdentity(delta)
		if quoteErr != nil {
			return quoteErr
		}
		if quote.Identity != ownerQuote || quote.CommandID != d.CommandID || quote.AfterRevision != d.Revision || quote.AfterOrder != d.Terrain.Info().AfterOrder {
			return errors.New("局部Apply报价不在同owner/原Plan终点")
		}
	}
	if err = acceptWaterTransition(clock, p, d.Terrain); err != nil {
		return fmt.Errorf("作者版本%d已保留，真实ensure待恢复：%w", d.Revision, err)
	}
	if c.runtime != nil && fx != nil {
		if err = c.runtime.maintainEffects(c.ctx, fx, delta); err != nil {
			return fmt.Errorf("作者版本%d已保留，真实岸浪维护待恢复：%w", d.Revision, err)
		}
	}
	if err = c.applyRegionWeather(e, p, r, fx, clock); err != nil {
		return fmt.Errorf("作者版本%d已保留，区域天气刷新待恢复：%w", d.Revision, err)
	}
	if err = r.Apply(delta); err != nil {
		return fmt.Errorf("作者版本%d已保留，局部呈现失败：%w", d.Revision, err)
	}
	accepted := r.TerrainState()
	if d.Terrain != nil && (accepted == nil || accepted.Info().Key != d.Terrain.AfterSurface().Info().Key) {
		return errors.New("实际Apply接纳State与原同体Plan不符")
	}
	if p.RampReady() {
		ownerQuote, err = r.TerrainIdentity()
		if err != nil {
			return err
		}
		i := d.Terrain.Info()
		if ownerQuote.DocID != d.DocID || ownerQuote.Revision != d.Revision || ownerQuote.Order != i.AfterOrder || ownerQuote.SurfaceKey != render.AssetKey(i.AfterSurfaceKey) || ownerQuote.BlightKey != render.AssetKey(i.AfterBlightKey) || ownerQuote.PaletteKey != render.AssetKey(i.AfterPaletteKey) {
			return errors.New("成功Apply的实际owner报价与After边界不符")
		}
	}
	c.mu.Lock()
	if err = publishWaterMirror(p, clock, d.Terrain); err != nil {
		c.mu.Unlock()
		return err
	}
	clock.commit(clockPatch)
	publishOrdinaryTiltMirror(p, d, delta)
	publishUnitItemMirror(p, delta)
	publishUnitItemEdits(p, d, delta)
	publishTerrainMirror(p, surfacePlan, accepted)
	if d.Terrain != nil {
		p.Scene.Blight.State = d.Terrain.AfterBlight()
		p.Blight.State = p.Scene.Blight.State
	}
	updatePreparedMirror(p, d)
	if e.mapWeather != nil {
		p.MapWeather = e.mapWeather.prepared.MapWeather
	}
	for _, point := range d.Points {
		index := point.Y*p.Terrain.Width + point.X
		if index < len(p.Scene.Terrain.Points) {
			p.Scene.Terrain.Points[index] = point.After
		}
	}
	c.mirrorRevision = d.Revision
	c.renderAppliedLocked(d)
	if d.ResourcesChanged {
		c.resourceRecovery = nil
	}
	if c.selectedObject != nil {
		if _, exists := p.Placements[*c.selectedObject]; !exists {
			c.selectedObject = nil
		}
	}
	c.mu.Unlock()
	if !e.maintenance {
		c.markFrameGoal(e.job, status)
	} else {
		c.armBootstrapGoal(e, status)
	}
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

func (c *Controller) ReadPathing(docID string, expected uint64, rect [4]int) (editdoc.PathingView, error) {
	c.mu.RLock()
	d := c.doc
	c.mu.RUnlock()
	if d == nil {
		return editdoc.PathingView{}, errors.New("尚未打开文档")
	}
	if docID == "" || d.State().DocID != docID {
		return editdoc.PathingView{}, editdoc.ErrRevisionConflict
	}
	return d.ReadPathing(expected, rect)
}

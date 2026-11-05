package app

import (
	"errors"
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/water"
)

// UnitView 是GET /v1/units的条目；Kind/Ready按当前已准备类型资源判定，Position[2]取当前显示地面Z。
type UnitView struct {
	Handle   editdoc.Handle
	Ordinal  uint32
	TypeID   [4]byte
	Kind     string
	Owner    int32
	Position [3]float32
	Facing   float32
	Ready    bool
	Reason   string `json:"Reason,omitempty"`
}

type UnitPage struct {
	DocID    string     `json:"docId"`
	Revision uint64     `json:"revision"`
	Offset   int        `json:"offset"`
	Limit    int        `json:"limit"`
	Total    int        `json:"total"`
	Items    []UnitView `json:"items"`
	HasMore  bool       `json:"hasMore"`
}

func cloneUnitCommand(cmd *Command) error {
	if cmd.Edit.Units != nil {
		return errors.New("单位编辑必须使用独立typed命令")
	}
	if cmd.Action != "unit.edit" {
		if cmd.Unit != nil {
			return errors.New("只有unit.edit接受Unit正文")
		}
		return nil
	}
	if cmd.Unit == nil || cmd.Region != nil || cmd.MapCamera != nil || cmd.Special != nil || cmd.BrushBegin != nil || cmd.BrushStamp != nil || cmd.BrushEnd != nil || cmd.Playback != nil || cmd.TerrainView != nil || cmd.Weather != nil || cmd.ProfilePrepare != nil || cmd.Path != "" || cmd.GameDir != "" || len(cmd.Edit.Add)+len(cmd.Edit.Remove)+len(cmd.Edit.Update)+len(cmd.Edit.Height) != 0 {
		return errors.New("unit.edit需要唯一typed Unit正文")
	}
	value := *cmd.Unit
	value.Add = append([]editdoc.UnitSpec(nil), value.Add...)
	value.Update = append([]editdoc.UnitUpdate(nil), value.Update...)
	for index := range value.Update {
		update := &value.Update[index]
		update.Position = cloneStaticValue(update.Position)
		update.Facing = cloneStaticValue(update.Facing)
		update.Owner = cloneStaticValue(update.Owner)
	}
	value.Remove = append([]editdoc.Handle(nil), value.Remove...)
	cmd.Unit = &value
	return nil
}

// 作者门：新增与改玩家须已准备该类型的有效队色模型；未就绪类型只允许不改显示资格的移动／删除。
func resolveUnitEdit(edit editdoc.UnitEdit, doc *editdoc.Document, prepared *sceneimport.Prepared) error {
	for _, spec := range edit.Add {
		v := units.Placement{TypeID: spec.TypeID, Owner: spec.Owner, CustomColor: -1, HitPoints: -1}
		if e, ok := sceneimport.UnitItemTypeReady(prepared, v); !ok {
			return fmt.Errorf("%w：新增单位%s：%s", editdoc.ErrUnsupported, spec.TypeID, e.Reason)
		}
	}
	for _, update := range edit.Update {
		if update.Owner == nil {
			continue
		}
		v, ok := doc.Unit(update.Handle)
		if !ok {
			return fmt.Errorf("%w：单位句柄无效", editdoc.ErrInvalidEdit)
		}
		if _, ready := sceneimport.UnitItemTypeReady(prepared, v); !ready {
			continue
		}
		v.Owner = *update.Owner
		if e, ok := sceneimport.UnitItemTypeReady(prepared, v); !ok {
			return fmt.Errorf("%w：单位%s改玩家：%s", editdoc.ErrUnsupported, v.TypeID, e.Reason)
		}
	}
	return nil
}

// 单位作者变化桥接为同Scene局部对象增删改及owner贴地图整组替换；Z沿R75规则从当前地形派生。
func appendUnitItemEdits(p *sceneimport.Prepared, d editdoc.ChangeSet, out *render.ChangeSet) error {
	if len(d.Units) == 0 {
		return nil
	}
	view := water.GroundView{Width: p.Scene.Terrain.Width, Height: p.Scene.Terrain.Height, Points: p.Scene.Terrain.Points, Native: p.Scene.NativePoints, Deformation: water.GroundDeformationInactive}
	var surface *cliff.State
	if p.Cliffs != nil {
		surface = p.Cliffs.State
	}
	if d.Terrain != nil {
		surface = d.Terrain.AfterSurface()
	}
	for _, c := range d.Units {
		id := sceneimport.UnitRenderID(c.Handle)
		var before *render.Object
		if slot := int(c.Handle.Slot); c.BeforePresent && slot < len(p.UnitItems.Handles) && p.UnitItems.Handles[slot] == (editdoc.Handle{Slot: id.Slot, Generation: id.Generation}) && p.UnitItems.Entries[slot].Ready {
			before = &p.UnitItemObjects[slot]
		}
		var after render.Object
		var images []render.GroundImage
		ready := false
		if c.AfterPresent {
			object, entry, records, err := sceneimport.UnitItemEditObject(p, c.Handle, c.After, surface, view)
			if err != nil {
				return err
			}
			after, images, ready = object, records, entry.Ready
		}
		switch {
		case before == nil && ready:
			out.Upsert = append(out.Upsert, after)
			out.ObjectEvents = append(out.ObjectEvents, render.ObjectEvent{Kind: render.ObjectEventAdd, ID: id})
		case before != nil && !ready:
			out.Remove = append(out.Remove, id)
			out.ObjectEvents = append(out.ObjectEvents, render.ObjectEvent{Kind: render.ObjectEventRemove, ID: id})
		case before != nil && *before != after:
			var mask render.ObjectChangeMask
			if before.World[12] != after.World[12] || before.World[13] != after.World[13] || before.World[14] != after.World[14] {
				mask |= render.ObjectChangePosition
			}
			if before.World != after.World {
				mask |= render.ObjectChangeRotation
			}
			if before.Asset != after.Asset || before.ModelSourceKey != after.ModelSourceKey || before.DeathAppearance != after.DeathAppearance {
				mask |= render.ObjectChangeDefinition
			}
			out.Updated = append(out.Updated, render.ObjectUpdate{Before: *before, After: after, ChangeMask: mask})
			out.ObjectEvents = append(out.ObjectEvents, render.ObjectEvent{Kind: render.ObjectEventUpdate, ID: id})
		}
		if before != nil || ready {
			out.GroundImageOwners = append(out.GroundImageOwners, id)
			out.GroundImages = append(out.GroundImages, images...)
		}
	}
	return nil
}

// owner成功Apply后发布单位作者镜像；显示正文取本次已接纳delta，不重算。
func publishUnitItemEdits(p *sceneimport.Prepared, d editdoc.ChangeSet, delta render.ChangeSet) {
	if len(d.Units) == 0 {
		return
	}
	objects := make(map[render.ObjectID]render.Object, len(delta.Upsert)+len(delta.Updated))
	for _, o := range delta.Upsert {
		objects[o.ID] = o
	}
	for _, u := range delta.Updated {
		objects[u.After.ID] = u.After
	}
	for _, c := range d.Units {
		object, ok := objects[sceneimport.UnitRenderID(c.Handle)]
		if !ok && c.AfterPresent && int(c.Handle.Slot) < len(p.UnitItemObjects) {
			object = p.UnitItemObjects[c.Handle.Slot]
		}
		sceneimport.PublishUnitItem(p, c.Handle, c.After, c.AfterPresent, object)
	}
}

func (c *Controller) ReadUnits(docID string, revision uint64, offset, limit int) (UnitPage, error) {
	c.mu.RLock()
	doc, prepared := c.doc, c.prepared
	c.mu.RUnlock()
	if doc == nil {
		return UnitPage{}, errors.New("尚未打开文档")
	}
	page, err := doc.ReadUnits(docID, revision, offset, limit)
	out := UnitPage{DocID: page.DocID, Revision: page.Revision, Offset: page.Offset, Limit: page.Limit, Total: page.Total, Items: make([]UnitView, 0, len(page.Items)), HasMore: page.HasMore}
	if err != nil {
		return out, err
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, u := range page.Items {
		view := UnitView{Handle: u.Handle, Ordinal: u.Ordinal, TypeID: u.TypeID, Kind: "unknown", Owner: u.Owner, Position: [3]float32{u.X, u.Y, u.Z}, Facing: u.Rotation}
		entry, ready := sceneimport.UnitItemTypeReady(prepared, u.Placement)
		view.Ready, view.Reason = ready, entry.Reason
		switch {
		case u.TypeID == [4]byte{'s', 'l', 'o', 'c'}:
			view.Kind = "startloc"
		case entry.Kind == sceneimport.UnitItemUnit || u.TypeID == [4]byte{'u', 'D', 'N', 'R'} || u.TypeID == [4]byte{'b', 'D', 'N', 'R'}:
			view.Kind = "unit"
		case entry.Kind == sceneimport.UnitItemGroundItem || u.TypeID == [4]byte{'i', 'D', 'N', 'R'}:
			view.Kind = "item"
		}
		if slot := int(u.Handle.Slot); ready && slot < len(prepared.UnitItemObjects) && prepared.UnitItems.Handles[slot].Generation == u.Handle.Generation {
			view.Position[2] = prepared.UnitItemObjects[slot].World[13]
		}
		out.Items = append(out.Items, view)
	}
	return out, nil
}

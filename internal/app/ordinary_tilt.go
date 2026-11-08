package app

import (
	"fmt"
	"sort"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func ordinaryGroundEndpoints(p *sceneimport.Prepared, d editdoc.ChangeSet, points []render.TerrainPointChange) (sceneimport.OrdinaryGround, sceneimport.OrdinaryGround) {
	before := p.OrdinaryGround()
	after := before
	if d.Native != nil {
		after.View.Native = d.Native.After()
	}
	if d.Terrain != nil {
		after.Surface = d.Terrain.AfterSurface()
	} else if len(points) != 0 && (!p.OrdinaryTilt.Empty() || len(d.Added)+len(d.Updated) != 0) {
		// 旧预览路径没有同体After Surface，从After Native或原格点覆盖取高。
		after.Surface = nil
		if after.View.Native == nil {
			after.View.Patch = make(map[uint32][7]byte, len(points))
			for _, point := range points {
				after.View.Patch[point.Index] = point.After
			}
		}
	}
	return before, after
}

func appendOrdinaryTiltUpdates(p *sceneimport.Prepared, d editdoc.ChangeSet, out *render.ChangeSet, before, after sceneimport.OrdinaryGround) error {
	if p.OrdinaryTilt.Empty() || len(out.Terrain) == 0 && d.Terrain == nil {
		return nil
	}
	visited := map[uint32]struct{}{}
	affected := map[editdoc.Handle]struct{}{}
	visit := func(point uint32) error {
		handles := p.OrdinaryTilt.At(point)
		if len(handles) == 0 {
			return nil
		}
		if _, seen := visited[point]; seen {
			return nil
		}
		visited[point] = struct{}{}
		old, err := before.Height(point)
		if err != nil {
			return err
		}
		next, err := after.Height(point)
		if err != nil {
			return err
		}
		if old != next {
			for h := range handles {
				affected[h] = struct{}{}
			}
		}
		return nil
	}
	for _, point := range out.Terrain {
		if err := visit(point.Index); err != nil {
			return err
		}
	}
	if d.Terrain != nil {
		width := before.View.Width
		for _, cell := range d.Terrain.SurfacePatch().ChangedSurfaceCells {
			x, y := uint32(cell)%(width-1), uint32(cell)/(width-1)
			a := y*width + x
			for _, point := range [4]uint32{a, a + 1, a + width, a + width + 1} {
				if err := visit(point); err != nil {
					return err
				}
			}
		}
	}
	// 显式对象事件及作者Z跟随已在同一个Before/After入口转换，不重复发出。
	for _, v := range d.Removed {
		delete(affected, v.Handle)
	}
	for _, v := range d.Updated {
		delete(affected, v.After.Handle)
	}
	if len(affected) == 0 {
		return nil
	}
	handles := make([]editdoc.Handle, 0, len(affected))
	for h := range affected {
		handles = append(handles, h)
	}
	sort.Slice(handles, func(a, b int) bool {
		x, y := handles[a], handles[b]
		return x.Slot < y.Slot || x.Slot == y.Slot && x.Generation < y.Generation
	})
	for _, h := range handles {
		old, ok := p.OrdinaryTilt.Object(h)
		v := p.Placements[h]
		profile, ready := p.FindProfile(v.TypeID, v.Variation)
		if !ok || !ready {
			return fmt.Errorf("普通倾斜镜像缺少对象%d/%d", h.Slot, h.Generation)
		}
		next, err := after.ObjectFor(v, profile)
		if err != nil {
			return err
		}
		if old == next {
			continue
		}
		out.Updated = append(out.Updated, render.ObjectUpdate{Before: old, After: next, ChangeMask: render.ObjectChangeRotation})
		out.ObjectEvents = append(out.ObjectEvents, render.ObjectEvent{Kind: render.ObjectEventUpdate, ID: old.ID})
	}
	return nil
}

// 只在成功接纳后更新活索引；恢复重放调用时持有独立克隆。
func publishOrdinaryTiltMirror(p *sceneimport.Prepared, d editdoc.ChangeSet, delta render.ChangeSet) {
	for _, v := range d.Removed {
		p.OrdinaryTilt.Remove(v.Handle)
	}
	ground := p.OrdinaryGround()
	for n, v := range d.Added {
		profile, _ := p.FindProfile(v.TypeID, v.Variation)
		p.OrdinaryTilt.Set(ground, v, profile, delta.Upsert[n])
	}
	for n, v := range d.Updated {
		before, after := v.Before, v.After
		object := delta.Updated[n].After
		if before.Position[0] == after.Position[0] && before.Position[1] == after.Position[1] &&
			before.RuntimeAngle == after.RuntimeAngle && before.TypeID == after.TypeID && before.Variation == after.Variation {
			p.OrdinaryTilt.UpdateObject(object)
			continue
		}
		profile, _ := p.FindProfile(after.TypeID, after.Variation)
		p.OrdinaryTilt.Set(ground, after, profile, object)
	}
	for _, v := range delta.Updated[len(d.Updated):] {
		p.OrdinaryTilt.UpdateObject(v.After)
	}
}

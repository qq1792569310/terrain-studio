package app

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func unitItemOrdinal(p *sceneimport.Prepared, id render.ObjectID) (uint32, bool) {
	if p == nil || p.UnitItems == nil || len(p.UnitItems.Handles) == 0 {
		return 0, false
	}
	handles := p.UnitItems.Handles
	if id.Slot < handles[0].Slot {
		return 0, false
	}
	n := id.Slot - handles[0].Slot
	if uint64(n) >= uint64(len(handles)) || handles[n].Slot != id.Slot || handles[n].Generation != id.Generation {
		return 0, false
	}
	return n, true
}

// 单位XY固定，按冷目录的cell范围命中；不遍历或重建整场景对象。
func appendUnitItemUpdates(p *sceneimport.Prepared, d editdoc.ChangeSet, out *render.ChangeSet) error {
	if p.UnitItems == nil || len(p.UnitItems.Cells) == 0 || len(d.Points) == 0 && d.Terrain == nil {
		return nil
	}
	cells := map[cliff.CellID]bool{}
	if d.Terrain != nil {
		for _, cell := range d.Terrain.SurfacePatch().ChangedSurfaceCells {
			cells[cell] = true
		}
	}
	width, height := p.Terrain.Width-1, p.Terrain.Height-1
	for _, point := range d.Points {
		if point.Before == point.After {
			continue
		}
		for y := point.Y - 1; y <= point.Y; y++ {
			for x := point.X - 1; x <= point.X; x++ {
				if x >= 0 && y >= 0 && x < width && y < height {
					cells[cliff.CellID(y*width+x)] = true
				}
			}
		}
	}
	ordinals := []uint32{}
	for cell := range cells {
		start := sort.Search(len(p.UnitItems.Cells), func(n int) bool { return p.UnitItems.Cells[n].Cell >= cell })
		for n := start; n < len(p.UnitItems.Cells) && p.UnitItems.Cells[n].Cell == cell; n++ {
			ordinals = append(ordinals, p.UnitItems.Cells[n].Ordinal)
		}
	}
	sort.Slice(ordinals, func(a, b int) bool { return ordinals[a] < ordinals[b] })
	view := water.GroundView{Width: p.Scene.Terrain.Width, Height: p.Scene.Terrain.Height, Points: p.Scene.Terrain.Points, Native: p.Scene.NativePoints, Deformation: water.GroundDeformationInactive}
	if d.Native != nil {
		view.Native = d.Native.After()
	}
	if view.Native == nil {
		view.Patch = map[uint32][7]byte{}
		for _, point := range d.Points {
			view.Patch[uint32(point.Y*p.Terrain.Width+point.X)] = point.After
		}
	}
	var surface *cliff.State
	if p.Cliffs != nil {
		surface = p.Cliffs.State
	}
	if d.Terrain != nil {
		surface = d.Terrain.AfterSurface()
	}
	for _, ordinal := range ordinals {
		if int(ordinal) >= len(p.UnitItemObjects) {
			return errors.New("单位World镜像缺少原ordinal")
		}
		before := p.UnitItemObjects[ordinal]
		after, _, err := sceneimport.UnitItemObjectFor(p, ordinal, surface, view)
		if err != nil {
			return err
		}
		if before == after {
			continue
		}
		out.Updated = append(out.Updated, render.ObjectUpdate{Before: before, After: after, ChangeMask: render.ObjectChangePosition})
		out.ObjectEvents = append(out.ObjectEvents, render.ObjectEvent{Kind: render.ObjectEventUpdate, ID: after.ID})
	}
	return nil
}

func publishUnitItemMirror(p *sceneimport.Prepared, delta render.ChangeSet) {
	for _, update := range delta.Updated {
		if ordinal, ok := unitItemOrdinal(p, update.After.ID); ok {
			p.UnitItemObjects[ordinal] = update.After
		}
	}
}

// 冷建只种一次主动作；同Doc恢复沿原clock和完整tail，不重选或清时钟。
func seedUnitItemPlayback(clock *playbackClock, p *sceneimport.Prepared) error {
	if p.UnitItems == nil {
		return nil
	}
	for ordinal, entry := range p.UnitItems.Entries {
		if !entry.Ready {
			continue
		}
		object := p.UnitItemObjects[ordinal]
		anchor, ok := clock.objects[object.ID]
		if !ok {
			return errors.New("单位冷动作缺少实例时钟")
		}
		// HP0且有Death类序列：时钟add已按R82锁在Death末帧，不再按animProps改选或回到起点。
		if object.DeathAppearance {
			continue
		}
		definition := clock.assets[anchor.asset]
		main := "stand"
		if p.UnitItems.File.Placements[ordinal].HitPoints == 0 {
			main = "death"
		}
		props := strings.FieldsFunc(strings.ToLower(entry.AnimProps), func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
		chosen := int32(-2)
		for _, sequence := range definition.sequences {
			if !sequence.Compiled {
				continue
			}
			tokens := strings.Fields(strings.ToLower(strings.TrimSpace(sequence.Name)))
			if len(tokens) == 0 || tokens[0] != main {
				continue
			}
			matches := true
			for _, prop := range props {
				found := false
				for _, token := range tokens[1:] {
					found = found || token == prop
				}
				matches = matches && found
			}
			if !matches {
				continue
			}
			if len(props) == 0 && len(tokens) != 1 {
				continue
			}
			chosen = int32(sequence.Index)
			break
		}
		if chosen == -2 {
			if main != "stand" || len(props) != 0 {
				p.Scene.Unsupported = append(p.Scene.Unsupported, render.UnsupportedFeature{Asset: entry.Asset, Feature: "单位动作兼容政策", Detail: fmt.Sprintf("ordinal=%d未找到%s %s，采用模型默认动作", ordinal, main, entry.AnimProps)})
			}
			continue
		}
		sequence, err := sequenceByID(definition, chosen)
		if err != nil {
			return err
		}
		anchor.sequence, anchor.frame, anchor.timeline = chosen, sequence.Start, clock.timelineMS()
		clock.objects[object.ID] = anchor
	}
	return nil
}

func unitItemPlayback(p *sceneimport.Prepared, id render.ObjectID) *UnitItemPlaybackInfo {
	ordinal, ok := unitItemOrdinal(p, id)
	if !ok {
		return nil
	}
	entry := p.UnitItems.Entries[ordinal]
	placement := p.UnitItems.File.Placements[ordinal]
	kind := "unit"
	if entry.Kind == sceneimport.UnitItemGroundItem {
		kind = "item"
	}
	return &UnitItemPlaybackInfo{Ordinal: ordinal, TypeID: string(placement.TypeID[:]), Kind: kind, Owner: placement.Owner, EffectiveColor: entry.TeamColor, OriginalZ: placement.Z, World: p.UnitItemObjects[ordinal].World}
}

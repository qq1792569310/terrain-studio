package editdoc

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/w3i"
)

// StartLocationChange 是一次起始位置（sloc）移动的回执：Units.doo、W3I该玩家记录与脚本DefineStartLocation同变。
// Index为W3I玩家记录序号（DefineStartLocation的第一个参数）；Scripts为含该调用、保存时改写坐标的脚本，
// 为空时Note说明脚本为何不改（此时只改Units.doo与W3I）。Undo时Before/After已交换。
type StartLocationChange struct {
	Player        int32
	Index         int
	Before, After [2]float32
	Scripts       []string
	Note          string `json:",omitempty"`
}

// playableRect 是可玩区世界范围 x0,y0,x1,y1（含边界）。
func playableRect(info MapInfo) [4]float32 {
	u := info.Unplayable
	return [4]float32{info.Center[0] + float32(u.Left)*128, info.Center[1] + float32(u.Bottom)*128,
		info.Center[0] + float32(info.Tiles[0]-u.Right)*128, info.Center[1] + float32(info.Tiles[1]-u.Top)*128}
}

// checkStartPosition 拒绝落在可玩区外的起点新位置；W3I边界未知时起点不可移动。
func (d *Document) checkStartPosition(p [2]float32) error {
	if !d.mapInfo.BoundsKnown {
		return fmt.Errorf("%w：W3I缺失或布局未支持，起始位置不能移动", ErrUnsupported)
	}
	r := playableRect(d.mapInfo)
	if !(p[0] >= r[0] && p[0] <= r[2] && p[1] >= r[1] && p[1] <= r[3]) {
		return fmt.Errorf("%w：起始位置(%g,%g)不在可玩区x[%g,%g] y[%g,%g]内", ErrInvalidEdit, p[0], p[1], r[0], r[2], r[1], r[3])
	}
	return nil
}

// planStartLocations 为本次单位变化里的sloc移动生成回执（Apply与Undo／Redo共用）。
// W3I须有该玩家记录；脚本只核是否含该序号的DefineStartLocation调用，坐标在保存时由当前sloc派生。
func (d *Document) planStartLocations(changes []staticChange[units.Record]) (map[Handle]*StartLocationChange, error) {
	var out map[Handle]*StartLocationChange
	var starts []w3i.Start
	scripts := map[string][]byte{}
	for _, c := range changes {
		if !startLocation(c.After.TypeID) || !c.AfterPresent || !c.BeforePresent {
			continue
		}
		if out == nil {
			raw, err := d.ReadOriginalMember("war3map.w3i")
			if err != nil {
				return nil, fmt.Errorf("%w：起始位置需要W3I玩家记录：%v", ErrUnsupported, err)
			}
			if starts, err = w3i.StartLocations(raw); err != nil {
				return nil, fmt.Errorf("%w：W3I玩家记录：%v", ErrUnsupported, err)
			}
			for _, name := range cameraScriptMembers {
				body, err := d.ReadOriginalMember(name)
				if errors.Is(err, ErrMemberNotFound) {
					continue
				}
				if err != nil {
					return nil, err
				}
				scripts[name] = body
			}
			out = map[Handle]*StartLocationChange{}
		}
		s := &StartLocationChange{Player: c.After.Owner, Index: -1, Before: [2]float32{c.Before.X, c.Before.Y}, After: [2]float32{c.After.X, c.After.Y}}
		for n, w := range starts {
			if w.Player == s.Player {
				s.Index = n
				break
			}
		}
		if s.Index < 0 {
			return nil, fmt.Errorf("%w：W3I没有玩家%d的记录，起始位置不能移动", ErrUnsupported, s.Player+1)
		}
		var missing []string
		for _, name := range cameraScriptMembers {
			body, ok := scripts[name]
			if !ok {
				continue
			}
			if _, found := patchStartLocation(body, s.Index, 0, 0); found {
				s.Scripts = append(s.Scripts, name)
			} else {
				missing = append(missing, name)
			}
		}
		switch {
		case len(scripts) == 0:
			s.Note = `地图没有war3map.j（含scripts\war3map.j），只改Units.doo与W3I`
		case len(s.Scripts) == 0:
			s.Note = fmt.Sprintf("%s的config里找不到DefineStartLocation(%d, …)调用，只改Units.doo与W3I", strings.Join(missing, "、"), s.Index)
		}
		out[c.Handle] = s
	}
	return out, nil
}

// serializeStartLocations 由当前sloc派生W3I玩家起点与脚本DefineStartLocation：
// 只改相对原包移动过的起点，实际变化的成员进写集；原W3I／脚本经重排覆盖层读取。
func (d *Document) serializeStartLocations(out *saveData) error {
	t := &d.units.table
	type move struct {
		owner int32
		x, y  float32
	}
	var moves []move
	for slot := t.first; slot >= 0; slot = t.slots[slot].next {
		s := t.slots[slot]
		if old, ok := t.original[s.handle]; ok && startLocation(s.value.TypeID) && (old.X != s.value.X || old.Y != s.value.Y) {
			moves = append(moves, move{s.value.Owner, s.value.X, s.value.Y})
		}
	}
	if len(moves) == 0 {
		return nil
	}
	raw, err := d.ReadOriginalMember("war3map.w3i")
	if err != nil {
		return err
	}
	starts, err := w3i.StartLocations(raw)
	if err != nil {
		return err
	}
	index := map[int32]int{}
	for n, s := range starts {
		if _, ok := index[s.Player]; !ok {
			index[s.Player] = n
		}
	}
	info := raw
	for _, m := range moves {
		if info, err = w3i.PatchStartLocation(info, index[m.owner], m.x, m.y); err != nil {
			return err
		}
	}
	if !bytes.Equal(info, raw) {
		out.writes["war3map.w3i"], out.expected["war3map.w3i"] = info, info
	}
	for _, name := range cameraScriptMembers {
		raw, err := d.ReadOriginalMember(name)
		if errors.Is(err, ErrMemberNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		body := raw
		for _, m := range moves {
			if patched, ok := patchStartLocation(body, index[m.owner], m.x, m.y); ok {
				body = patched
			}
		}
		if !bytes.Equal(body, raw) {
			out.writes[name], out.expected[name] = body, body
		}
	}
	return nil
}

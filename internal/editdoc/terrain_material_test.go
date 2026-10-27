package editdoc

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"testing"
)

func TestR11RampPaletteAppendStickyHistoryAndFullHeader(t *testing.T) {
	var refs struct {
		Cases []struct {
			ID, BeforeW3EHex, AfterW3EHex, UndoW3EHex  string
			FullIndex, RawNibble, PointNetCount, Draws int
			AfterGroundIDs                             []string
		}
	}
	if e := json.Unmarshal(r11Reference(t)["save"], &refs); e != nil {
		t.Fatal(e)
	}
	if len(refs.Cases) != 3 {
		t.Fatal("N1/15/16完整头参考缺失")
	}
	for _, c := range refs.Cases {
		t.Run(c.ID, func(t *testing.T) {
			src, e := w3e.Parse(r11Hex(t, c.BeforeW3EHex))
			if e != nil {
				t.Fatal(e)
			}
			d := r11Open(t, src.Points, src.GroundIDs, false)
			id := [4]byte{}
			copy(id[:], c.AfterGroundIDs[len(c.AfterGroundIDs)-1])
			r11Begin(t, d, "append", r11Ground(id, 7))
			v := r11Stamp(t, d, "append", 1, [2]float64{544, 544}, false)
			endOK(t, d, "append", 1, false)
			if len(v.Change.Points) != c.PointNetCount || v.Change.Terrain.Info().RandomDraws != 0 || !v.Change.Terrain.Info().AuthorChanged {
				t.Fatal("fullN/纯palette作者边界错误")
			}
			delta := v.Change.Terrain.PaletteDelta()
			if len(delta.Appended) != 1 || int(delta.Appended[0].FullIndex) != c.FullIndex || delta.Appended[0].Reason != PaletteAppendAuthor {
				t.Fatal("追加证据错误", delta)
			}
			data, e := d.serialize()
			if e != nil || !bytes.Equal(data.expected["war3map.w3e"], r11Hex(t, c.AfterW3EHex)) {
				t.Fatal("完整头/点offset不符", e)
			}
			snapshot, e := d.ReadTerrainPalette(d.revision)
			if e != nil {
				t.Fatal(e)
			}
			snapshot.GroundIDs[0] = [4]byte{}
			if d.terrain.GroundIDs[0] == ([4]byte{}) {
				t.Fatal("发现页别名")
			}
			if _, e = d.Undo(command(d, "undo")); e != nil {
				t.Fatal(e)
			}
			undo, e := d.serialize()
			if e != nil || !bytes.Equal(undo.expected["war3map.w3e"], r11Hex(t, c.UndoW3EHex)) {
				t.Fatal("Undo删除sticky表或头不符", e)
			}
		})
	}
	t.Run("连续Sequence重绑当前表且拒陈旧授信", func(t *testing.T) {
		src, e := w3e.Parse(r11Hex(t, refs.Cases[0].BeforeW3EHex))
		if e != nil {
			t.Fatal(e)
		}
		d := r11Open(t, src.Points, src.GroundIDs, false)
		id := [4]byte{'L', 'd', 'r', 'o'}
		r11Begin(t, d, "continuous", r11Ground(id, 7))
		initial := d.stroke.begin.MaterialGrant
		first := r11Stamp(t, d, "continuous", 1, [2]float64{544, 544}, false)
		bound := d.stroke.begin.MaterialGrant
		if len(first.Change.Terrain.PaletteDelta().Appended) != 1 || bound == nil || bound == initial || bound.Info().BeforePaletteKey != d.terrainRuntime.surface.PaletteKey() || bound.Info().BeforePaletteKey == initial.Info().BeforePaletteKey {
			t.Fatal("首笔append未给活动手势重绑新当前表")
		}
		if e := d.validateRampGrant(d.stroke.begin.Ramp, initial); e == nil {
			t.Fatal("旧表授信直接绕过当前前驱门")
		}
		before, root := d.State(), d.terrainRuntime.surface
		d.stroke.begin.MaterialGrant = initial
		if _, e := d.StampBrush(command(d, "stale-sequence"), BrushStamp{StrokeID: "continuous", Sequence: 2, World: [2]float64{544, 544}}); e == nil || d.State() != before || d.terrainRuntime.surface != root || d.stroke.sequence != 1 {
			t.Fatal("陈旧授信被接纳或纯拒绝消耗序号/根")
		}
		d.stroke.begin.MaterialGrant = bound
		second := r11Stamp(t, d, "continuous", 2, [2]float64{544, 544}, false)
		if second.NextSequence != 3 || len(second.Change.Terrain.PaletteDelta().Appended) != 0 || second.Change.Terrain.Info().RandomDraws != 0 {
			t.Fatal("首笔append后同StrokeID后续Sequence被拒或重复append")
		}
		r11Maintain(t, d)
		if e := d.validateRampGrant(d.stroke.begin.Ramp, d.stroke.begin.MaterialGrant); e != nil {
			t.Fatal("维护发布后活动手势失去当前授信", e)
		}
		third := r11Stamp(t, d, "continuous", 3, [2]float64{544, 544}, true)
		if third.NextSequence != 4 || third.Change.Terrain.Info().RandomDraws != 0 {
			t.Fatal("维护穿插后连续序号/无随机合同错误")
		}
		endOK(t, d, "continuous", 3, false)
	})
	t.Run("完整来源和预算", func(t *testing.T) {
		row := GroundMaterialRule{ID: [4]byte{'A', 'B', 'C', 'D'}, SourceKey: [32]byte{1}, ObjectKey: [32]byte{2}, TextureKey: [32]byte{3}, ProfileKey: [32]byte{4}}
		input := MaterialUniverseInput{RulesID: "rules", SourceKey: [32]byte{8}, Rows: []GroundMaterialRule{row}, MaxOwnedBytes: 1}
		if _, e := NewMaterialUniverse(input); !errors.Is(e, ErrHistoryBudget) {
			t.Fatal("目录分配前预算门", e)
		}
		input.MaxOwnedBytes = cliff.CatalogBudgetBytes + 1
		if _, e := NewMaterialUniverse(input); !errors.Is(e, ErrInvalidEdit) {
			t.Fatal("完整Master超过256MiB上限未拒", e)
		}
		input.MaxOwnedBytes = cliff.CatalogBudgetBytes
		if _, e := NewMaterialUniverse(input); e != nil {
			t.Fatal("既有256MiB上限被误收紧", e)
		}
		input.MaxOwnedBytes = 1 << 20
		u, e := NewMaterialUniverse(input)
		if e != nil {
			t.Fatal(e)
		}
		copyRows := u.Rows()
		copyRows[0].ID = [4]byte{}
		if reflect.DeepEqual(u.Rows(), copyRows) {
			t.Fatal("Universe共享可写行")
		}
		input.Rows[0].SourceKey = [32]byte{}
		if _, e = NewMaterialUniverse(input); e == nil {
			t.Fatal("缺真实四键")
		}
	})
}
func TestR11RampPaletteOnlyEndCancelPreservesHistory(t *testing.T) {
	var ref struct {
		Before struct {
			PointsHex string
			GroundIDs []string
		}
	}
	json.Unmarshal(r11Reference(t)["remote"], &ref)
	ids := make([][4]byte, len(ref.Before.GroundIDs))
	for i, id := range ref.Before.GroundIDs {
		copy(ids[i][:], id)
	}
	for _, cancelled := range []bool{false, true} {
		t.Run(map[bool]string{false: "End", true: "Cancelled"}[cancelled], func(t *testing.T) {
			d := r11Open(t, r11Hex(t, ref.Before.PointsHex), ids, false)
			applyOK(t, d, "old-height", Edit{Height: []HeightEdit{{Rect: [4]int{14, 14, 14, 14}, DeltaRaw: 1}}})
			if _, e := d.Undo(command(d, "old-undo")); e != nil {
				t.Fatal(e)
			}
			history, cursor := len(d.history), d.cursor
			before := r8Points(t, d)
			r11Begin(t, d, "palette", r11Ground([4]byte{'B', 'd', 'r', 't'}, 7))
			v := r11Stamp(t, d, "palette", 1, [2]float64{544, 544}, false)
			if v.Change.Noop || len(v.Change.Points) != 0 || d.revision != 4 || len(d.history) != history || d.cursor != cursor || !bytes.Equal(before, r8Points(t, d)) {
				t.Fatal("纯palette错误写点/截Redo/未推进版本")
			}
			endOK(t, d, "palette", 1, cancelled)
			if len(d.history) != history || !d.State().CanRedo || d.State().CanUndo {
				t.Fatal("空stroke建了历史或dropRedo")
			}
			u, e := d.Undo(command(d, "empty-undo"))
			if e != nil || !u.Noop || len(d.terrain.GroundIDs) != 16 {
				t.Fatal("空Undo消费了伪动作或删N", e)
			}
		})
	}
}

func TestR25CompositeAuthorityPrefixAndFold(t *testing.T) {
	d := waterDoc(t)
	id := [4]byte{'L', 'd', 'r', 'o'}
	variation := int32(7)
	b := CompositeBrush{Structure: CompositeStructure{Kind: CompositeNone}, Material: RampMaterial{Kind: RampGround, GroundID: &id, Variation: &variation}, Height: &CompositeHeight{Tool: BrushRaise}}
	request := r25Begin(t, d, "grant", b, 1)
	id[0] = 'X'
	variation = 31
	if d.stroke.begin.Composite.Material.GroundID[0] != 'L' || *d.stroke.begin.Composite.Material.Variation != 7 {
		t.Fatal("Begin设置未深clone")
	}
	p := r25Stamp(t, d, "grant", 1, pointWorld(d, 8, 8), false).Change.Terrain
	if len(p.palette.Grants) != 0 || len(p.palette.Appended) != 1 {
		t.Fatal("根持有叶授位或丢fullN追加")
	}
	first, e := p.Stage(0)
	if e != nil || len(first.palette.Grants) != 1 || first.palette.Grants[0].Info().BeforePaletteKey != first.info.BeforePaletteKey {
		t.Fatal("leaf未绑定真实before palette", e)
	}
	if d.stroke.begin.MaterialGrant == request.MaterialGrant || d.stroke.begin.MaterialGrant.Info().BeforePaletteKey != p.info.AfterPaletteKey {
		t.Fatal("Final后活动grant没有预封当前表")
	}
	q := *p
	q.palette = p.palette
	q.palette.Grants = first.palette.Grants
	if q.ValidateCompositeSeal() == nil {
		t.Fatal("root grant泛授权被接纳")
	}
}

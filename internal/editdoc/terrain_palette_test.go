package editdoc

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

var (
	tpLdrt = [4]byte{'L', 'd', 'r', 't'}
	tpBdrt = [4]byte{'B', 'd', 'r', 't'}
	tpLrok = [4]byte{'L', 'r', 'o', 'k'}
	tpLdro = [4]byte{'L', 'd', 'r', 'o'}
	tpNEW1 = [4]byte{'N', 'E', 'W', '1'}
	tpBdrh = [4]byte{'B', 'd', 'r', 'h'}
)

// tpDoc：17×17调度文档，表[Ldrt,Bdrt,Lrok]；右上象限引用1、左下引用2、右下引用1，其余0。Ldrt是崖型GroundTile。
func tpDoc(t *testing.T) *Document {
	t.Helper()
	raw := make([]byte, 289*7)
	for y := 0; y < 17; y++ {
		for x := 0; x < 17; x++ {
			n := byte(0)
			if x > 8 && y < 8 || x > 8 && y > 8 {
				n = 1
			} else if x < 8 && y > 8 {
				n = 2
			}
			copy(raw[(y*17+x)*7:], []byte{0, 32, 0, 32, n, 0, 2})
		}
	}
	d := r11Open(t, raw, [][4]byte{tpLdrt, tpBdrt, tpLrok}, false)
	r11Maintain(t, d)
	return d
}

func tpNibble(d *Document, x, y int) byte { return d.pointValue(y*17 + x)[4] & 15 }

func tpInt(v int) *int { return &v }

func tpApply(t *testing.T, d *Document, id string, op TerrainPaletteOp) ChangeSet {
	t.Helper()
	v, e := d.ApplyTerrainPalette(command(d, id), TerrainPaletteEdit{Ground: &op})
	if e != nil {
		t.Fatal(id, e)
	}
	return v
}

func tpDisplay(t *testing.T, d *Document, x, y int) [4]byte {
	t.Helper()
	p, e := d.terrainRuntime.surface.Point(cliff.PointID(y*17 + x))
	if e != nil {
		t.Fatal(e)
	}
	return [4]byte(p.Display.GroundID)
}

func TestTerrainPaletteGroundOpsRemapPoints(t *testing.T) {
	d := tpDoc(t)
	if _, e := d.ApplyTerrainPalette(command(d, "locked"), TerrainPaletteEdit{Ground: &TerrainPaletteOp{Op: "replace", Index: tpInt(0), GroundID: &tpLdro}}); !errors.Is(e, ErrUnsupported) {
		t.Fatal("崖型GroundTile被替换", e)
	}
	bogus := [4]byte{'Z', 'Z', 'Z', 'Z'}
	if _, e := d.ApplyTerrainPalette(command(d, "bogus"), TerrainPaletteEdit{Ground: &TerrainPaletteOp{Op: "add", GroundID: &bogus}}); !errors.Is(e, ErrUnsupported) {
		t.Fatal("非Terrain.slk地面被接纳", e)
	}
	// Replace：点索引不动；NEW1不可建造，引用该行的块按WPM规则重派生。
	d.pathing.ground[tpNEW1] = GroundPathingRule{ID: tpNEW1, Walkable: 1, Flyable: 1}
	before := r8Points(t, d)
	v := tpApply(t, d, "replace", TerrainPaletteOp{Op: "replace", Index: tpInt(1), GroundID: &tpNEW1})
	if !slices.Equal(d.terrain.GroundIDs, [][4]byte{tpLdrt, tpNEW1, tpLrok}) || len(v.Points) != 0 || !bytes.Equal(r8Points(t, d), before) || len(v.Pathing) == 0 || !v.Terrain.PaletteDelta().Rewrite {
		t.Fatal("replace表/点/寻路错误", d.terrain.GroundIDs, len(v.Points), len(v.Pathing))
	}
	r11Maintain(t, d)
	if tpDisplay(t, d, 12, 4) != tpNEW1 || tpDisplay(t, d, 4, 12) != tpLrok || tpDisplay(t, d, 2, 2) != tpLdrt {
		t.Fatal("受影响块地面材质未重绑", tpDisplay(t, d, 12, 4))
	}
	// Add：未满16只追加，点不动。
	if v = tpApply(t, d, "add", TerrainPaletteOp{Op: "add", GroundID: &tpLdro}); !slices.Equal(d.terrain.GroundIDs, [][4]byte{tpLdrt, tpNEW1, tpLrok, tpLdro}) || len(v.Points) != 0 {
		t.Fatal("add错误", d.terrain.GroundIDs)
	}
	// Remove(1→2)：引用1改指Lrok（新表仍为1，字节不变），引用2前移为1，表收缩；只有后者是点净变化。
	v = tpApply(t, d, "remove", TerrainPaletteOp{Op: "remove", Index: tpInt(1), Replacement: tpInt(2)})
	if !slices.Equal(d.terrain.GroundIDs, [][4]byte{tpLdrt, tpLrok, tpLdro}) || len(v.Points) != 64 || tpNibble(d, 12, 4) != 1 || tpNibble(d, 4, 12) != 1 || tpNibble(d, 12, 12) != 1 || tpNibble(d, 2, 2) != 0 || len(v.Pathing) == 0 {
		t.Fatal("remove重映射错误", d.terrain.GroundIDs, len(v.Points), len(v.Pathing))
	}
	r11Maintain(t, d)
	if tpDisplay(t, d, 12, 4) != tpLrok || tpDisplay(t, d, 4, 12) != tpLrok || tpDisplay(t, d, 2, 2) != tpLdrt {
		t.Fatal("remove后display未按新表", tpDisplay(t, d, 12, 4))
	}
	if _, e := d.ApplyTerrainPalette(command(d, "self"), TerrainPaletteEdit{Ground: &TerrainPaletteOp{Op: "remove", Index: tpInt(1), Replacement: tpInt(1)}}); !errors.Is(e, ErrInvalidEdit) {
		t.Fatal("同项remove被接纳", e)
	}
}

func TestTerrainPaletteTextureAutoAppend(t *testing.T) {
	d := tpDoc(t)
	before, points := append([][4]byte(nil), d.terrain.GroundIDs...), r8Points(t, d)
	if _, e := d.BeginBrush(command(d, "tex-begin"), BrushBegin{StrokeID: "tex", Tool: BrushTexture, Size: 1, Shape: BrushSquare, RulesID: d.brushRules.ID, Texture: &TextureBrush{GroundID: tpLdro, Variation: 1}}); e != nil {
		t.Fatal(e)
	}
	v := stampOK(t, d, "tex", 1, 2, 2)
	p := v.Change.Terrain.PaletteDelta()
	if !slices.Equal(d.terrain.GroundIDs, append(append([][4]byte(nil), before...), tpLdro)) || tpNibble(d, 2, 2) != 3 || len(p.Appended) != 1 || p.Appended[0].Reason != PaletteAppendAuthor || p.Appended[0].GroundID != tpLdro {
		t.Fatal("表外地面未追加并照常绘制", d.terrain.GroundIDs, p.Appended)
	}
	stampOK(t, d, "tex", 2, 3, 2)
	if len(d.terrain.GroundIDs) != 4 || tpNibble(d, 3, 2) != 3 {
		t.Fatal("同笔第二stamp重复追加", d.terrain.GroundIDs)
	}
	endOK(t, d, "tex", 2, false)
	if _, e := d.Undo(command(d, "tex-undo")); e != nil {
		t.Fatal(e)
	}
	if !slices.Equal(d.terrain.GroundIDs, before) || !bytes.Equal(r8Points(t, d), points) {
		t.Fatal("Undo未恢复原表与点", d.terrain.GroundIDs)
	}
	if _, e := d.Redo(command(d, "tex-redo")); e != nil {
		t.Fatal(e)
	}
	if !slices.Equal(d.terrain.GroundIDs, append(append([][4]byte(nil), before...), tpLdro)) || tpNibble(d, 2, 2) != 3 {
		t.Fatal("Redo未恢复追加", d.terrain.GroundIDs)
	}
	for len(d.terrain.GroundIDs) < 16 {
		d.terrain.GroundIDs = append(d.terrain.GroundIDs, [4]byte{'F', 'x', byte(len(d.terrain.GroundIDs)), 0})
	}
	if _, e := d.BeginBrush(command(d, "full-begin"), BrushBegin{StrokeID: "full", Tool: BrushTexture, Size: 1, Shape: BrushSquare, RulesID: d.brushRules.ID, Texture: &TextureBrush{GroundID: tpBdrh, Variation: 1}}); !errors.Is(e, ErrUnsupported) {
		t.Fatal("满16未明确拒绝", e)
	}
}

func TestTerrainPaletteUndoRedo(t *testing.T) {
	d := tpDoc(t)
	type snap struct {
		ids    [][4]byte
		points []byte
	}
	take := func() snap { return snap{append([][4]byte(nil), d.terrain.GroundIDs...), r8Points(t, d)} }
	states := []snap{take()}
	tpApply(t, d, "r", TerrainPaletteOp{Op: "replace", Index: tpInt(2), GroundID: &tpNEW1})
	states = append(states, take())
	tpApply(t, d, "a", TerrainPaletteOp{Op: "add", GroundID: &tpLdro})
	states = append(states, take())
	tpApply(t, d, "d", TerrainPaletteOp{Op: "remove", Index: tpInt(1), Replacement: tpInt(0)})
	states = append(states, take())
	check := func(i int, why string) {
		t.Helper()
		if !slices.Equal(d.terrain.GroundIDs, states[i].ids) || !bytes.Equal(r8Points(t, d), states[i].points) {
			t.Fatal(why, i, d.terrain.GroundIDs)
		}
	}
	for i := 2; i >= 0; i-- {
		if _, e := d.Undo(command(d, "u"+string(rune('0'+i)))); e != nil {
			t.Fatal(e)
		}
		check(i, "Undo未恢复表与重映射点")
	}
	r11Maintain(t, d)
	if tpDisplay(t, d, 12, 4) != tpBdrt || tpDisplay(t, d, 4, 12) != tpLrok {
		t.Fatal("Undo后display未回原表")
	}
	for i := 1; i <= 3; i++ {
		if _, e := d.Redo(command(d, "r"+string(rune('0'+i)))); e != nil {
			t.Fatal(e)
		}
		check(i, "Redo未恢复表与重映射点")
	}
}

func TestTerrainPaletteSaveRoundTrip(t *testing.T) {
	d := tpDoc(t)
	tpApply(t, d, "d", TerrainPaletteOp{Op: "remove", Index: tpInt(1), Replacement: tpInt(0)})
	data, e := d.serialize()
	if e != nil {
		t.Fatal(e)
	}
	if _, ok := data.writes["war3map.w3e"]; !ok || data.writes[doo.FileName] != nil {
		t.Fatal("写集不是W3E(+WPM)", len(data.writes))
	}
	for name := range data.writes {
		if name != "war3map.w3e" && name != "war3map.wpm" {
			t.Fatal("写集超出W3E/WPM", name)
		}
	}
	parsed, e := w3e.Parse(data.writes["war3map.w3e"])
	if e != nil || !slices.Equal(parsed.GroundIDs, [][4]byte{tpLdrt, tpLrok}) {
		t.Fatal("W3E头表错误", parsed.GroundIDs, e)
	}
	for i := 0; i < 289; i++ {
		if n := int(parsed.Points[i*7+4] & 15); n >= len(parsed.GroundIDs) {
			t.Fatal("点索引越出W3E头表", i, n)
		}
	}
	cold, e := newFromMembers(data.writes["war3map.w3e"], data.expected[doo.FileName], true, OpenOptions{DocumentID: "R90冷开"})
	if e != nil {
		t.Fatal(e)
	}
	defer cold.Close()
	if !slices.Equal(cold.terrain.GroundIDs, [][4]byte{tpLdrt, tpLrok}) || tpNibble(cold, 12, 4) != 0 || tpNibble(cold, 4, 12) != 1 || tpNibble(cold, 2, 2) != 0 {
		t.Fatal("冷开读回表/点错误", cold.terrain.GroundIDs)
	}
}

// 原图表头无点引用的未知行（如CAc2）不在材质universe：replace/remove其它行时原样保留、可Undo；
// remove的Replacement不能指向它。
func TestTerrainPaletteKeepsUnreferencedUnknownRow(t *testing.T) {
	zzzz := [4]byte{'Z', 'Z', 'Z', 'Z'}
	d := tpDoc(t)
	raw := r8Points(t, d)
	d = r11Open(t, raw, [][4]byte{tpLdrt, tpBdrt, tpLrok, zzzz}, false)
	r11Maintain(t, d)
	var rows []GroundMaterialRule
	for _, row := range d.terrainRuntime.materials.rows {
		if row.ID != zzzz {
			rows = append(rows, row)
		}
	}
	u, e := NewMaterialUniverse(MaterialUniverseInput{RulesID: d.brushRules.ID, SourceKey: [32]byte{9}, Rows: rows, MaxOwnedBytes: 16 << 20})
	if e != nil {
		t.Fatal(e)
	}
	d.terrainRuntime.materials = u
	before := append([][4]byte(nil), d.terrain.GroundIDs...)
	tpApply(t, d, "replace", TerrainPaletteOp{Op: "replace", Index: tpInt(1), GroundID: &tpNEW1})
	if !slices.Equal(d.terrain.GroundIDs, [][4]byte{tpLdrt, tpNEW1, tpLrok, zzzz}) {
		t.Fatal("replace未保留未知行", d.terrain.GroundIDs)
	}
	if _, e = d.Undo(command(d, "replace-undo")); e != nil || !slices.Equal(d.terrain.GroundIDs, before) || !bytes.Equal(r8Points(t, d), raw) {
		t.Fatal("replace Undo未回原", e, d.terrain.GroundIDs)
	}
	if _, e = d.ApplyTerrainPalette(command(d, "to-unknown"), TerrainPaletteEdit{Ground: &TerrainPaletteOp{Op: "remove", Index: tpInt(1), Replacement: tpInt(3)}}); !errors.Is(e, ErrUnsupported) {
		t.Fatal("删除行引用改指universe外行被接纳", e)
	}
	tpApply(t, d, "remove", TerrainPaletteOp{Op: "remove", Index: tpInt(2), Replacement: tpInt(0)})
	if !slices.Equal(d.terrain.GroundIDs, [][4]byte{tpLdrt, tpBdrt, zzzz}) || tpNibble(d, 4, 12) != 0 || tpNibble(d, 12, 4) != 1 {
		t.Fatal("remove未保留未知行或重映射错", d.terrain.GroundIDs, tpNibble(d, 4, 12))
	}
	if _, e = d.Undo(command(d, "remove-undo")); e != nil || !slices.Equal(d.terrain.GroundIDs, before) || !bytes.Equal(r8Points(t, d), raw) {
		t.Fatal("remove Undo未回原", e, d.terrain.GroundIDs)
	}
}

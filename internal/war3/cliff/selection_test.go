package cliff

import (
	"reflect"
	"strings"
	"testing"
)

func TestR6CliffSelectionReference(t *testing.T) {
	l, s := rsnapshot(t, 5, 5, Vec2{})
	for y := 0; y < 5; y++ {
		s.View.Points[y*5+2][5] = 7 << 5
		for x := 3; x < 5; x++ {
			s.View.Points[y*5+x][6] = 3
			s.View.Points[y*5+x][5] = 7 << 5
		}
	}
	profile := KKWEEditorPreviewProfile()
	sel, probes := rselection(t, l, s, profile, []FourCC{{'L', 'd', 'r', 't'}, {'L', 'd', 'r', 't'}})
	if len(probes) != 3 || !strings.HasSuffix(probes[0].Path, "CliffsABBA0.mdl") || !strings.HasSuffix(probes[1].Path, "CliffsABBA1.mdl") || !strings.HasSuffix(probes[2].Path, "CliffsABBA1.mdx") {
		t.Fatal(probes)
	}
	if len(sel.ModelRequests()) != 1 || sel.ModelRequests()[0].Variation != 0 {
		t.Fatal(sel.ModelRequests())
	}
	if len(sel.RuntimeGrounds()) != 2 {
		t.Fatal("原重复palette被删")
	}
	for y := 0; y < 4; y++ {
		sp := sel.slots[y]
		if sp.cell != CellID(y*4+2) || sp.range4 != ([4]uint32{uint32(y), 2, uint32(y), 2}) || sp.key != "ABBA" || sp.minimum != 2 {
			t.Fatal(sp)
		}
	}
	// 原variation7在两个连续变体时取1，不能固定选0或跳过首孔。
	pVar, e := PlanSelection(SelectionInput{Layout: l, Snapshot: s, CliffIDs: []FourCC{{'C', 'L', 'F', 'F'}}, Profile: profile, Limits: rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	stepVar, e := BeginSelection(pVar, []CliffTypeRow{{ID: FourCC{'C', 'L', 'F', 'F'}, ModelStem: "Cliffs\\Cliffs", GroundTile: CliffTileField{Kind: CliffTileNothing}, UpperTile: CliffTileField{Kind: CliffTileNothing}}})
	if e != nil {
		t.Fatal(e)
	}
	for stepVar.Selection == nil {
		q := stepVar.Probes[0]
		stepVar, e = AdvanceSelection(stepVar.Cursor, []ModelPresence{{q.ID, q.Path, strings.HasSuffix(q.Path, "0.mdl") || strings.HasSuffix(q.Path, "1.mdl")}})
		if e != nil {
			t.Fatal(e)
		}
	}
	if len(stepVar.Selection.ModelRequests()) != 1 || stepVar.Selection.ModelRequests()[0].Variation != 1 {
		t.Fatal("variation取模", stepVar.Selection.ModelRequests())
	}
	// 16条手写原表与方向字段分别核，不由生产表枚举自己的期望。
	keys := []string{"HRAA", "RHAA", "AARH", "AAHR", "AHRA", "ARHA", "HAAR", "RAAH", "HRAB", "RHBA", "BARH", "ABHR", "BHRA", "ARHB", "HBAR", "RABH"}
	for i, k := range keys {
		c := [4]byte{k[3], k[2], k[0], k[1]}
		if got := rampPattern(c); got != i {
			t.Fatalf("模式%s %d", k, got)
		}
	}
	// 实际7B生成H/R：一行三个ramp点2,2,3，中心R，右端H。
	l, r := rsnapshot(t, 6, 5, Vec2{})
	for x := 1; x <= 3; x++ {
		r.View.Points[2*6+x][4] |= 16
	}
	r.View.Points[2*6+3][6] = 3
	p, e := PlanSelection(SelectionInput{Layout: l, Snapshot: r, GroundIDs: []FourCC{{'L', 'd', 'r', 't'}}, CliffIDs: []FourCC{{'C', 'L', 'F', 'F'}, {'U', 'N', 'U', 'S'}}, Profile: profile, Limits: rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, sp := range p.slots {
		if sp.cell == CellID(1*5+2) {
			found = true
			if !sp.ramp || sp.key != "LHAA" || sp.range4 != ([4]uint32{1, 2, 1, 1}) {
				t.Fatalf("7B ramp %+v", sp)
			}
		}
	}
	if !found {
		t.Fatal("7B RHAA未产生ramp")
	}
	for _, q := range p.RequiredCliffTypes() {
		if q.PaletteIndex != 0 {
			t.Fatal("未用尾项被消费", q)
		}
	}
	// 已知特殊矩形阻止对应普通producer；未消费stem不要求物化。
	p2, e := PlanSelection(SelectionInput{Layout: l, Snapshot: r, GroundIDs: []FourCC{{'L', 'd', 'r', 't'}}, CliffIDs: []FourCC{{'C', 'L', 'F', 'F'}}, Special: []SpecialTerrain{{X: 2, Y: 1, FootprintWidth: 4, FootprintHeight: 4}}, Profile: profile, Limits: rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	for _, sp := range p2.slots {
		if sp.cell == 7 {
			t.Fatal("special被普通槽替代")
		}
	}
	if p2.reasons[7] != GroundSpecialCovered {
		t.Fatal(p2.reasons[7])
	}
}
func TestR6CliffSelectionPresenceMachine(t *testing.T) {
	l, s := rsnapshot(t, 3, 2, Vec2{})
	s.View.Points[1][6] = 3
	s.View.Points[4][6] = 3
	p, e := PlanSelection(SelectionInput{Layout: l, Snapshot: s, CliffIDs: []FourCC{{'C', 'L', 'F', 'F'}}, Profile: KKWEEditorPreviewProfile(), Limits: rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	row := CliffTypeRow{ID: FourCC{'C', 'L', 'F', 'F'}, ModelStem: "X\\X", GroundTile: CliffTileField{Kind: CliffTileNothing}, UpperTile: CliffTileField{Kind: CliffTileNothing}}
	step, e := BeginSelection(p, []CliffTypeRow{row})
	if e != nil {
		t.Fatal(e)
	}
	q := step.Probes[0]
	if _, e = AdvanceSelection(step.Cursor, []ModelPresence{{q.ID + 1, q.Path, true}}); e == nil {
		t.Fatal("错receipt未拒")
	}
	if _, e = AdvanceSelection(step.Cursor, nil); e == nil {
		t.Fatal("漏receipt未拒")
	}
	var paths []string
	for step.Selection == nil {
		q = step.Probes[0]
		paths = append(paths, q.Path)
		present := strings.HasSuffix(q.Path, "0.mdx") || strings.HasSuffix(q.Path, "1.mdl")
		step, e = AdvanceSelection(step.Cursor, []ModelPresence{{q.ID, q.Path, present}})
		if e != nil {
			t.Fatal(e)
		}
	}
	want := []string{"Doodads\\Terrain\\X\\XABBA0.mdl", "Doodads\\Terrain\\X\\XABBA0.mdx", "Doodads\\Terrain\\X\\XABBA1.mdl", "Doodads\\Terrain\\X\\XABBA2.mdl", "Doodads\\Terrain\\X\\XABBA2.mdx", "Doodads\\Terrain\\X\\XBAAB0.mdl", "Doodads\\Terrain\\X\\XBAAB0.mdx", "Doodads\\Terrain\\X\\XBAAB1.mdl", "Doodads\\Terrain\\X\\XBAAB2.mdl", "Doodads\\Terrain\\X\\XBAAB2.mdx"}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("probe序 got=%q want=%q", paths, want)
	}
	// 每组即使全部存在也只探0..3，且不因旧cursor错回执改变先前结果。
	step, e = BeginSelection(p, []CliffTypeRow{row})
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	for step.Selection == nil {
		q = step.Probes[0]
		if strings.Contains(q.Path, "4.mdl") {
			t.Fatal("越4")
		}
		n++
		step, e = AdvanceSelection(step.Cursor, []ModelPresence{{q.ID, q.Path, true}})
		if e != nil {
			t.Fatal(e)
		}
	}
	if n != 8 {
		t.Fatal(n)
	}
}

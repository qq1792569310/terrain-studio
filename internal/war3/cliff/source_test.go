package cliff

import "testing"

func TestR6CliffSourceBindingIdentity(t *testing.T) {
	l, s := rsnapshot(t, 9, 3, Vec2{})
	for y := 0; y < 3; y++ {
		s.View.Points[y*9+1][6] = 3
		s.View.Points[y*9+6][6] = 3
		for x := 5; x < 9; x++ {
			s.View.Points[y*9+x][6] |= 0x10
		}
	}
	p, e := PlanSelection(SelectionInput{Layout: l, Snapshot: s, CliffIDs: []FourCC{{'C', 'L', 'F', '0'}, {'C', 'L', 'F', '1'}}, Profile: KKWEEditorPreviewProfile(), Limits: rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	rows := []CliffTypeRow{{ID: FourCC{'C', 'L', 'F', '0'}, ModelStem: "Same\\Same", GroundTile: CliffTileField{Kind: CliffTileNothing}, UpperTile: CliffTileField{Kind: CliffTileNothing}}, {PaletteIndex: 1, ID: FourCC{'C', 'L', 'F', '1'}, ModelStem: "Same\\Same", GroundTile: CliffTileField{Kind: CliffTileNothing}, UpperTile: CliffTileField{Kind: CliffTileNothing}}}
	st, e := BeginSelection(p, rows)
	if e != nil {
		t.Fatal(e)
	}
	for st.Selection == nil {
		q := st.Probes[0]
		st, e = AdvanceSelection(st.Cursor, []ModelPresence{{q.ID, q.Path, q.Path[len(q.Path)-5] == '0'}})
		if e != nil {
			t.Fatal(e)
		}
	}
	models := st.Selection.ModelRequests()
	same := false
	for i, a := range models {
		for _, b := range models[i+1:] {
			if a.RequestedPath == b.RequestedPath && a.CliffTypeIndex != b.CliffTypeIndex {
				same = true
				if a.ID == b.ID {
					t.Fatal("同path不同替代域误并")
				}
			}
		}
	}
	if !same {
		t.Fatal("夹具未构成同路径双type")
	}
	src := rsource(t, []Vec3{{-16, 16, 0}}, []Vec3{{0, 0, 1}}, 1, 4)
	res := Resources{}
	for _, m := range models {
		res.Models = append(res.Models, ModelResource{m.ID, src})
		res.Textures = append(res.Textures, TextureBinding{m.ID, 0, TextureObjectKey{byte(m.CliffTypeIndex + 1)}})
	}
	state, e := CompileCold(ColdInput{l, s, st.Selection, res, rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	g, e := state.ExportChunks(nil)
	if e != nil {
		t.Fatal(e)
	}
	var first *NodeGeometry
	seen := map[TextureObjectKey]bool{}
	for ci := range g {
		for si := range g[ci].Slots {
			for ni := range g[ci].Slots[si].Nodes {
				n := &g[ci].Slots[si].Nodes[ni]
				seen[n.Materials[0].TextureObject] = true
				if first == nil {
					first = n
				} else {
					n.Normal[0][0] = 99
					if first.Normal[0][0] == 99 {
						t.Fatal("实例normal共享")
					}
				}
			}
		}
	}
	if len(seen) != 2 {
		t.Fatal(seen)
	}
	if state.Info().ResourceKey == (Key{}) {
		t.Fatal("资源身份为空")
	}
}

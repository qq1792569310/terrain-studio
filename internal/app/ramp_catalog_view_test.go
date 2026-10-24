package app

import (
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

func TestR11ControllerRampDiscoveryIsBoundedAndOwned(t *testing.T) {
	p, d := r11Fixture(t)
	c := &Controller{doc: d, prepared: p}
	page, err := c.ReadTerrainChoices("doc", 1, "ramp_materials", 0, 256)
	if err != nil || !page.Ready || page.Total != 2 || len(page.Choices) != 2 || page.MaterialUniverseKey != cliff.Key(p.Ramp.Universe.Info().Key) {
		t.Fatal(page, err)
	}
	if page.Choices[1].ExpectedAppendIndex == nil || *page.Choices[1].ExpectedAppendIndex != 1 || page.Choices[1].FullIndex != 1 || page.Choices[1].RawNibble != 1 || *page.Choices[1].EffectiveGroundID != ([4]byte{'L', 'd', 'r', 'o'}) {
		t.Fatal("虚拟append不是原寻址", page.Choices[1])
	}
	page.Choices[0].GroundID[0] = 'X'
	again, err := c.ReadTerrainChoices("doc", 1, "ramp_materials", 0, 1)
	if err != nil || again.Choices[0].GroundID[0] == 'X' {
		t.Fatal("返回页借用")
	}
	if _, err = c.ReadTerrainChoices("doc", 2, "ramp_entries", 0, 1); !errors.Is(err, editdoc.ErrRevisionConflict) {
		t.Fatal("旧CAS被发现绕过", err)
	}
	entries, err := c.ReadTerrainChoices("doc", 1, "ramp_entries", 0, 2)
	if err != nil || len(entries.Choices) != 2 || len(entries.Choices[1].MaterialKinds) != 5 {
		t.Fatal("完整两入口/五模式缺失", err)
	}
	entries.Choices[1].MaterialKinds[0] = "bad"
	entries, err = c.ReadTerrainChoices("doc", 1, "ramp_entries", 1, 1)
	if err != nil || entries.Choices[0].MaterialKinds[0] != editdoc.RampKeep {
		t.Fatal("入口页共享")
	}
	c.loading = true
	if _, err = c.ReadTerrainChoices("doc", 1, "ramp_entries", 0, 1); !errors.Is(err, editdoc.ErrBusy) {
		t.Fatal(err)
	}
	c.loading = false
	// 四个小端哨兵保留原行；ASCII BLIG是另一精确ID，不按文字反转误杀。
	ids := [][4]byte{{'B', 'A', 'S', 'E'}, {'N', 'E', 'W', '1'}, {71, 73, 76, 66}, {72, 84, 79, 78}, {82, 84, 79, 78}, {239, 190, 173, 222}, {'B', 'L', 'I', 'G'}}
	rows := make([]editdoc.GroundMaterialRule, len(ids))
	for j, id := range ids {
		rows[j] = editdoc.GroundMaterialRule{ID: id, SourceKey: [32]byte{1}, ObjectKey: [32]byte{2}, TextureKey: [32]byte{3}, ProfileKey: [32]byte{4}}
	}
	u, err := editdoc.NewMaterialUniverse(editdoc.MaterialUniverseInput{RulesID: "r", SourceKey: [32]byte{5}, Rows: rows, MaxOwnedBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	palette := make([][4]byte, 16)
	for j := range palette {
		palette[j] = ids[0]
	}
	snap := editdoc.TerrainPaletteSnapshot{DocID: "literal", Revision: 7, RulesID: "r", UniverseKey: u.Info().Key, CurrentPaletteKey: editdoc.TerrainPaletteKey(palette), GroundIDs: palette}
	all, err := terrainChoicesPage(snap, u, "ramp_materials", 0, 256)
	if err != nil || all.Total != 22 {
		t.Fatal("完整N/重复或Master被折叠", all.Total, err)
	}
	if *all.Choices[15].ListedPaletteIndex != 15 || *all.Choices[15].FirstMatchIndex != 0 || all.Choices[15].FullIndex != 0 || all.Choices[16].FullIndex != 16 || all.Choices[16].RawNibble != 0 || *all.Choices[16].EffectiveGroundID != ids[0] {
		t.Fatal("full index/首匹配/raw低4位错误")
	}
	for _, choice := range all.Choices[17:21] {
		if choice.GroundSelectable {
			t.Fatal("哨兵被ordinary选择", choice)
		}
	}
	if !all.Choices[21].GroundSelectable {
		t.Fatal("ASCII BLIG被误当小端原常量")
	}
	empty, err := terrainChoicesPage(snap, u, "ramp_materials", 22, 1)
	if err != nil || len(empty.Choices) != 0 {
		t.Fatal(err)
	}
	if _, err = terrainChoicesPage(snap, u, "ramp_materials", 23, 1); err == nil {
		t.Fatal("越总量分页未拒")
	}
	snap.GroundIDs = make([][4]byte, (32<<20)/68+1)
	if _, err = terrainChoicesPage(snap, u, "ramp_materials", 0, 1); !errors.Is(err, editdoc.ErrHistoryBudget) {
		t.Fatal("完整索引在预扣前分配", err)
	}
}

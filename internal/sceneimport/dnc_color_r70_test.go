package sceneimport

import (
	"context"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

func r70SceneOpen(t *testing.T, mapPath, gameDir string) (*editdoc.Document, *Prepared, *PolicyHolder) {
	t.Helper()
	rules, err := ReadOpenRules(context.Background(), mapPath, gameDir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	holder := &PolicyHolder{}
	doc, err := editdoc.Open(mapPath, editdoc.OpenOptions{WorkDir: t.TempDir(), BrushRules: &rules, Random: random, TerrainPolicy: holder.Terrain, PlacementPolicy: holder.Placement})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = doc.Close() })
	prepared, err := Prepare(context.Background(), doc, gameDir, nil)
	if err != nil {
		t.Fatal("R70真实公开Prepare：", err)
	}
	return doc, prepared, holder
}

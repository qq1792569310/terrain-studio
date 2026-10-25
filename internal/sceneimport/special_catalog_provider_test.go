package sceneimport

import (
	"errors"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

func TestR15SceneImportSpecialProviderPrefixAndStableModels(t *testing.T) {
	p, i, b, _ := r15ClassifiedCold(t, nil)
	u := p.SpecialUniverse
	before := p.Cliffs.Topology.Catalog
	ids := []cliff.FourCC{cliff.FourCC(p.Terrain.CliffIDs[0])}
	left, sourceCount, reads := b.budget.remaining, len(i.sources), len(i.doc.(*r6CliffMap).reads)
	quote, err := u.QuoteSpecialCatalog(editdoc.SpecialCatalogQuoteInput{Before: before, CliffIDs: ids, MaxRuntimeCount: 8, MaxOwnedBytes: 64 << 20})
	if err != nil || quote.MetadataOwnedUpper == 0 || quote.WorkspacePeakUpper == 0 || quote.ResourceUniverseKey != before.Info().UniverseKey {
		t.Fatal(quote, err)
	}
	if _, err = u.QuoteSpecialCatalog(editdoc.SpecialCatalogQuoteInput{Before: before, CliffIDs: ids, MaxRuntimeCount: 8, MaxOwnedBytes: quote.MetadataOwnedUpper + quote.WorkspacePeakUpper - 1}); err == nil {
		t.Fatal("目录峰值差一未拒")
	}
	after, ok, err := p.Special.Definition.Append(special.RawRecord{TypeID: special.FourCC(r15OtherType), X: 3, Y: 3}, special.Handle{Slot: 99, Generation: 1}, p.Scene.NativePoints, true)
	if err != nil || !ok {
		t.Fatal("独立合法新footprint未准入", err)
	}
	native, err := p.Scene.NativePoints.WithSpecialCoverage(after.CoverageRanges(), water.NativePointLimits{MaxOwnedBytes: 64 << 20, MaxWorkSteps: 10000})
	if err != nil {
		t.Fatal(err)
	}
	stamp := p.Cliffs.State.Info().GroundStamp
	stamp.Revision++
	input := editdoc.SpecialCatalogInput{Before: before, Base: before, After: after, Native: native, Stamp: stamp, GroundIDs: []cliff.FourCC{cliff.FourCC(p.Terrain.GroundIDs[0])}, CliffIDs: ids, Quote: quote, Limits: cliff.Limits{MaxOwnedBytes: quote.MetadataOwnedUpper, MaxExportBytes: 64 << 20}}
	compiled, err := u.CompileSpecialCatalog(input)
	if err != nil {
		t.Fatal(err)
	}
	if compiled.Info().Key == before.Info().Key || compiled.Info().UniverseKey != before.Info().UniverseKey || !before.PrefixCompatible(compiled) {
		t.Fatal("后继目录丢祖先")
	}
	old, err := before.PrefixInput(ids)
	if err != nil {
		t.Fatal(err)
	}
	newInput, err := compiled.PrefixInput(ids)
	if err != nil {
		t.Fatal(err)
	}
	if old.Initial.SpecialRuntime != p.Special.Definition || newInput.Initial.SpecialRuntime != after || b.budget.remaining != left || len(i.sources) != sourceCount || len(i.doc.(*r6CliffMap).reads) != reads {
		t.Fatal("热provider读资源、改冷账或污染旧根")
	}
	if !before.SpecialCompatible(compiled) {
		t.Fatal("旧ModelID/源/纹理目录改义")
	}
	bad := input
	bad.Quote.BeforeCatalogKey[0] ^= 1
	if _, err = u.CompileSpecialCatalog(bad); !errors.Is(err, editdoc.ErrRevisionConflict) {
		t.Fatal("伪报价接纳", err)
	}
	if !reflect.DeepEqual(p.Terrain.CliffIDs, [][4]byte{{'C', 'L', 'I', 'F'}}) {
		t.Fatal("provider提前改作者头")
	}
}

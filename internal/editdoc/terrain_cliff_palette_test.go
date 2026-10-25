package editdoc

import (
	"strconv"
	"strings"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"testing"
)

func r14Prefix(t testing.TB, d *Document, id [4]byte) *cliff.CliffPrefixTransition {
	t.Helper()
	before := d.terrainRuntime.catalog
	ids := make([]cliff.FourCC, len(d.terrain.CliffIDs)+1)
	for i, q := range d.terrain.CliffIDs {
		ids[i] = q
	}
	ids[len(ids)-1] = id
	in, e := before.PrefixInput(ids)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := cliff.PlanTopologyCatalog(in)
	if e != nil {
		t.Fatal(e)
	}
	var rows []cliff.CliffTypeRow
	for _, q := range plan.RequiredCliffTypes() {
		rows = append(rows, cliff.CliffTypeRow{PaletteIndex: q.PaletteIndex, ID: q.ID, ModelStem: "Cliffs\\Cliff0", RampStem: "CliffTrans\\CliffTrans", GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: in.Initial.GroundIDs[0]}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileNothing, Raw: "_"}})
	}
	step, e := cliff.BeginTopologyCatalog(plan, rows)
	if e != nil {
		t.Fatal(e)
	}
	for step.Selection == nil {
		p := step.Probes[0]
		n, _ := strconv.Atoi(p.Path[len(p.Path)-5 : len(p.Path)-4])
		step, e = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: p.ID, Path: p.Path, Present: strings.HasSuffix(p.Path, ".mdl") && n < 3})
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := mdx.CompileTerrainSource([]byte(r10SourceText), mdx.TerrainSourceOptions{Format: mdx.ClassicTextMDL, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	r := cliff.Resources{NormalLineTexture: cliff.TextureObjectKey{0x11}}
	for _, m := range step.Selection.ModelRequests() {
		r.Models = append(r.Models, cliff.ModelResource{ID: m.ID, Source: src})
		r.Textures = append(r.Textures, cliff.TextureBinding{Model: m.ID, TextureID: 0, Object: cliff.TextureObjectKey{1}})
	}
	var ground []cliff.FourCC
	for _, q := range d.terrainRuntime.materials.rows {
		ground = append(ground, q.ID)
	}
	after, e := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{UniverseKey: before.Info().UniverseKey, Resources: r, GroundIDs: ground, SourceKey: cliff.Key{0x10, 3}, OwnedBytes: 8 << 20})
	if e != nil {
		t.Fatal(e)
	}
	p, e := cliff.CompileCliffPrefix(cliff.CliffPrefixInput{UniverseKey: before.Info().UniverseKey, Before: before, After: after, BeforeIDs: ids[:len(ids)-1], AfterIDs: ids, MaxOwnedBytes: 32 << 20, MaxExportBytes: 32 << 20})
	if e != nil {
		t.Fatal(e)
	}
	return p
}

func TestR14CliffAppendStickyHistoryHeaderAndCandidateBudget(t *testing.T) {
	d := waterDoc(t)
	newID := [4]byte{'C', 'L', 'g', 'r'}
	prefix := r14Prefix(t, d, newID)
	beforeD := d.terrainBudgetCosts()
	req := BrushBegin{StrokeID: "append-water", Tool: BrushShallow, Size: 2, Shape: BrushSquare, RulesID: d.brushRules.ID, Water: &WaterBrush{CliffID: newID}, CliffPrefix: prefix}
	if _, e := d.BeginBrush(command(d, "append-begin"), req); e != nil {
		t.Fatal(e)
	}
	if d.terrainBudgetCosts().DocumentOwnedBytes < beforeD.DocumentOwnedBytes+prefix.RetainedMetadataBytes() {
		t.Fatal("Begin后候选目录不在Doc存活信用")
	}
	r := stampOK(t, d, "append-water", 1, 8, 8)
	delta := r.Change.Terrain.CliffPaletteDelta()
	if len(delta.Appended) != 1 || delta.Appended[0].FullIndex != 1 || delta.Appended[0].StoredType != 1 || len(d.terrain.CliffIDs) != 2 || d.stroke.begin.CliffPrefix != nil {
		t.Fatal("真实fullN首缺append/安装释放错误", delta)
	}
	endOK(t, d, "append-water", 1, false)
	if _, e := d.Undo(command(d, "append-undo")); e != nil {
		t.Fatal(e)
	}
	if len(d.terrain.CliffIDs) != 2 || d.terrain.CliffIDs[1] != newID {
		t.Fatal("点历史回滚sticky原头")
	}
	if _, e := d.Redo(command(d, "append-redo")); e != nil {
		t.Fatal(e)
	}
	out, e := d.serialize()
	if e != nil {
		t.Fatal(e)
	}
	w, _, e := parseTerrainEnvelope(out.writes["war3map.w3e"])
	if e != nil || len(w.CliffIDs) != 2 || w.CliffIDs[1] != newID {
		t.Fatal("完整Cliff头未保存", e)
	}
	snap, e := d.ReadTerrainCliffPalette(d.revision)
	if e != nil || snap.UniverseKey != [32]byte(prefix.Info().UniverseKey) || snap.CurrentCliffPaletteKey != [32]byte(TerrainCliffPaletteKey(w.CliffIDs)) {
		t.Fatal("当前头读取不属同体", e)
	}
}

func TestR14CliffHeaderOnlyInvalidLayerPreservesHistory(t *testing.T) {
	d := waterDoc(t)
	waterBegin(t, d, "basin", BrushDeep)
	stampOK(t, d, "basin", 1, 8, 8)
	endOK(t, d, "basin", 1, false)
	prefix := r14Prefix(t, d, [4]byte{'C', 'L', 'g', 'r'})
	cursor, history, rev := d.cursor, len(d.history), d.revision
	req := BrushBegin{StrokeID: "header", Tool: BrushCliff, Size: 1, Shape: BrushSquare, RulesID: d.brushRules.ID, Cliff: &CliffBrush{CliffID: [4]byte{'C', 'L', 'g', 'r'}, Operation: CliffLowerTwo}, CliffPrefix: prefix}
	if _, e := d.BeginBrush(command(d, "header-begin"), req); e != nil {
		t.Fatal(e)
	}
	beforeNative := d.nativePoints
	meta := command(d, "header-stamp")
	stamp := BrushStamp{StrokeID: "header", Sequence: 1, World: pointWorld(d, 8, 8)}
	r, e := d.StampBrush(meta, stamp)
	if e != nil {
		t.Fatal(e)
	}
	if r.Change.Terrain == nil || !r.Change.Terrain.Info().AuthorChanged || r.Change.Terrain.Info().RandomDraws != 0 || len(r.Change.Terrain.CliffPaletteDelta().Appended) != 1 || r.Change.Terrain.NativeBefore() != beforeNative || r.Change.Terrain.NativeAfter().Info().Key != beforeNative.Info().Key {
		t.Fatal("空点纯头候选未保留为一次作者提交，或伪造点/随机变化")
	}
	replayed, e := d.StampBrush(meta, stamp)
	if e != nil || !replayed.Change.Replayed || replayed.Change.Terrain != nil || replayed.Change.Native != nil || replayed.NextSequence != 2 || d.revision != rev+1 || len(d.terrain.CliffIDs) != 2 {
		t.Fatal("纯头memo重放再次追加、推进版本或转发Plan", e)
	}
	endOK(t, d, "header", 1, true)
	if r.Change.Noop || len(r.Change.Points) != 0 || d.revision != rev+1 || d.cursor != cursor || len(d.history) != history || len(d.terrain.CliffIDs) != 2 || r.Change.Terrain.AfterCatalog().Info().Key != prefix.Info().AfterCatalogKey {
		t.Fatal("首append不能被后段无效target丢弃或造空历史")
	}
}

package cliff

import (
	"strconv"
	"strings"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
)

func r15Cliff(t *testing.T) (*State, GroundSnapshot, *TopologyCatalog, *special.Definition, *mdx.TerrainSourceDefinition) {
	t.Helper()
	l, s := rsnapshot(t, 17, 17, Vec2{-1024, -1024})
	for i := range s.View.Points {
		s.View.Points[i] = [7]byte{0, 32, 0, 32, 0, 7, 2}
	}
	height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{1}})
	if e != nil {
		t.Fatal(e)
	}
	s.Ground = height.Ground()
	n, e := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: s.Stamp.SourceSHA, Width: 17, Height: 17, GroundCount: 1, CenterX: -1024, CenterY: -1024, DiskPoints: s.View.Points, Limits: water.NativePointLimits{512 << 20, 1 << 24}})
	if e != nil {
		t.Fatal(e)
	}
	id := special.Identity{DocumentID: s.Stamp.DocumentID, W3ESHA: special.Key(s.Stamp.SourceSHA), DOOTailSHA: special.Key{2}, Width: 17, Height: 17}
	rgba := make([]byte, 8*8*4)
	u, e := special.CompileResourceUniverse(special.ResourceUniverseInput{Identity: id, ResourceUniverseKey: special.Key{0x15}, SourceKey: special.Key{3}, Height: height, Entries: []special.ResourceEntryInput{{TypeID: special.FourCC{'C', '0', '0', '1'}, Footprint: special.FootprintInput{Kind: special.PathTexImage, FieldSourceKey: special.Key{4}, ImageSourceKey: special.Key{5}, EncodedSHA: special.Key{6}, Width: 8, Height: 8, RGBA: rgba}, Model: special.ModelRule{TypeID: special.FourCC{'C', '0', '0', '1'}, File: "fixture", NumVar: 1, FileSourceKey: special.Key{7}, NumVarSourceKey: special.Key{8}}}}, AuthorTypes: []special.AuthorTypeInput{{TypeID: special.FourCC{'C', '0', '0', '1'}, EffectiveCategory: 'C', CategorySourceKey: special.Key{9}, ClassCSourceKey: special.Key{10}}}, Limits: special.Limits{256, 1 << 20, 1 << 20, 128 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	probe, e := special.ProbeColdAdmission(special.ColdAdmissionInput{Identity: id, Native: n, Height: height, Limits: special.Limits{256, 1 << 20, 1 << 20, 128 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	def, n, e := special.CompileCold(special.ColdInput{Identity: id, CapturedRevision: 1, AdmissionKey: probe.Info().Key, Native: n, Universe: u, Limits: special.Limits{256, 1 << 20, 1 << 20, 128 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	s.View.Native = n
	row := CliffTypeRow{PaletteIndex: 0, ID: FourCC{'C', 'L', 'd', 'i'}, ModelStem: "Cliffs\\Cliff0", RampStem: "CliffTrans\\CliffTrans", GroundTile: CliffTileField{Kind: CliffTileID, ID: FourCC{'L', 'd', 'r', 't'}}, UpperTile: CliffTileField{Kind: CliffTileID, ID: FourCC{'L', 'd', 'r', 't'}}}
	in := SelectionInput{Layout: l, Snapshot: s, GroundIDs: []FourCC{{'L', 'd', 'r', 't'}}, CliffIDs: []FourCC{row.ID}, Profile: KKWEEditorPreviewProfile(), Limits: rlimits(), SpecialRuntime: def}
	p, e := PlanLogicalSelection(in)
	if e != nil {
		t.Fatal(e)
	}
	step, e := BeginSelection(p, []CliffTypeRow{row})
	if e != nil {
		t.Fatal(e)
	}
	for step.Selection == nil {
		q := step.Probes[0]
		step, e = AdvanceSelection(step.Cursor, []ModelPresence{{ProbeID: q.ID, Path: q.Path, Present: false}})
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := mdx.CompileTerrainSource([]byte(r10WallSource), mdx.TerrainSourceOptions{Format: mdx.ClassicTextMDL, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	resources := Resources{NormalLineTexture: TextureObjectKey{12}}
	cold, e := CompileCold(ColdInput{Layout: l, Snapshot: s, Selection: step.Selection, Resources: resources, Limits: rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	cp, e := PlanTopologyCatalog(TopologyCatalogInput{UniverseKey: Key{0x15}, Initial: in, InitialSelection: step.Selection, Height: height, SourceKey: Key{0x15, 2}})
	if e != nil {
		t.Fatal(e)
	}
	cs, e := BeginTopologyCatalog(cp, []CliffTypeRow{row})
	if e != nil {
		t.Fatal(e)
	}
	for cs.Selection == nil {
		q := cs.Probes[0]
		v, _ := strconv.Atoi(q.Path[len(q.Path)-5 : len(q.Path)-4])
		cs, e = AdvanceTopologyCatalog(cs.Cursor, ModelPresence{ProbeID: q.ID, Path: q.Path, Present: strings.HasSuffix(q.Path, ".mdl") && v < 1})
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, r := range cs.Selection.ModelRequests() {
		resources.Models = append(resources.Models, ModelResource{ID: r.ID, Source: source})
		resources.Textures = append(resources.Textures, TextureBinding{Model: r.ID, TextureID: 0, Object: TextureObjectKey{1}})
	}
	cat, e := CompileTopologyCatalog(cs.Selection, TopologyCatalogResources{UniverseKey: Key{0x15}, Resources: resources, GroundIDs: in.GroundIDs, SourceKey: Key{0x15, 3}, OwnedBytes: 8 << 20})
	if e != nil {
		t.Fatal(e)
	}
	layer, e := special.CompileLayerState(special.LayerInput{Definition: def, Width: 17, Height: 17, Point: func(q uint32) ([7]byte, error) { return n.ProjectAuthor(q, [7]byte{0, 0, 0, 0, 0, 0, 15}) }, Limits: special.LayerLimits{MaxValidationPoints: 1 << 20, MaxOwnedBytes: 64 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	cold, e = BindTopology(cold, TopologyBindInput{Catalog: cat, Layers: layer, Snapshot: s, Limits: rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	cold, e = ColdSchedule(cold, rlimits())
	if e != nil {
		t.Fatal(e)
	}
	return cold, s, cat, def, source
}
func r15CatalogAfter(t *testing.T, b *State, s GroundSnapshot, def *special.Definition, source *mdx.TerrainSourceDefinition) (*TopologyCatalog, *special.LayerState, GroundSnapshot) {
	t.Helper()
	n, e := s.View.Native.WithSpecialCoverage(def.CoverageRanges(), water.NativePointLimits{512 << 20, 1 << 24})
	if e != nil {
		t.Fatal(e)
	}
	s.View.Native = n
	cat, e := b.TopologyCatalog().CompileSpecialCatalog(SpecialCatalogCompileInput{After: def, Snapshot: s, GroundIDs: b.GroundIDs(), CliffIDs: b.TopologyCatalog().cliff, Limits: rlimits(), ResolveModel: func(r ModelRequest, _ FourCC) (ModelResource, []TextureBinding, error) {
		return ModelResource{ID: r.ID, Source: source}, []TextureBinding{{Model: r.ID, TextureID: 0, Object: TextureObjectKey{1}}}, nil
	}})
	if e != nil {
		t.Fatal(e)
	}
	layers, e := special.CompileLayerState(special.LayerInput{Definition: def, Width: 17, Height: 17, Point: func(q uint32) ([7]byte, error) { return n.ProjectAuthor(q, [7]byte{0, 0, 0, 0, 0, 0, 15}) }, Limits: special.LayerLimits{1 << 20, 64 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	return cat, layers, s
}
func TestR15SpecialCatalogTransitionPrefixAndDeferredBuild(t *testing.T) {
	b, s, old, def, src := r15Cliff(t)
	ids := append(append([]FourCC(nil), old.cliff...), FourCC{'C', 'L', 'g', 'r'})
	input, e := old.PrefixInput(ids)
	if e != nil {
		t.Fatal(e)
	}
	intermediate := r14PrefixCatalogFixture(t, input, old)
	prefix, e := CompileCliffPrefix(CliffPrefixInput{UniverseKey: old.Info().UniverseKey, Before: old, After: intermediate, BeforeIDs: old.cliff, AfterIDs: ids, MaxOwnedBytes: 1 << 20, MaxExportBytes: 1 << 20})
	if e != nil {
		t.Fatal(e)
	}
	prefixState, e := b.RebindCliffPrefix(prefix)
	if e != nil {
		t.Fatal(e)
	}
	a, ok, e := def.Append(special.RawRecord{TypeID: special.FourCC{'C', '0', '0', '1'}, X: 2, Y: 2}, special.Handle{}, s.View.Native, true)
	if e != nil || !ok {
		t.Fatal(e)
	}
	cat, layers, s := r15CatalogAfter(t, prefixState, s, a, src)
	if e = old.ValidateSpecialSuccessor(cat, prefix); e != nil {
		t.Fatal("原prefix中间到special最终组合被拒", e)
	}
	if e = old.ValidateSpecialSuccessor(cat, nil); e == nil {
		t.Fatal("首尾兼容代替了真实prefix")
	}
	brokenPrefix := *prefix
	brokenPrefix.info.BeforePaletteKey = Key{0xff}
	if e = old.ValidateSpecialSuccessor(cat, &brokenPrefix); e == nil {
		t.Fatal("组合没有再次走原prefix.Validate")
	}
	if e = intermediate.ValidateSpecialSuccessor(cat, nil); e != nil {
		t.Fatal(e)
	}
	if !old.PrefixCompatible(cat) || !cat.PrefixCompatible(old) {
		t.Fatal("动态同universe目录不能与旧CP并集")
	}
	in := TopologyInput{Prefix: prefix, UpdateInput: UpdateInput{Before: s, Next: s.Stamp, Limits: rlimits()}, Catalog: cat, Layers: layers, Work: TopologyWork{TraceKey: Key{15}, DirtyRebuildChunks: []ChunkID{0}, PrimaryDisplayChunks: []ChunkID{0}}}
	in.Next.Revision++
	p, sp, e := PrepareAuthor(b, in, b.ScheduleInfo().Order+1)
	if e != nil {
		t.Fatal(e)
	}
	if p.After().SpecialRuntime() != a || p.After().NativePoints().Info().Key != s.View.Native.Info().Key || p.After().TopologyCatalogKey() != cat.Info().Key {
		t.Fatal("动态根未入同体State")
	}
	for _, action := range sp.Actions {
		if action.Kind == ScheduleBuild || action.Kind == ScheduleWater {
			t.Fatal("作者提前构造cache")
		}
	}
	if e = p.Validate(b, in.UpdateInput, old.Info().Key); e != nil {
		t.Fatal(e)
	}
	if old.special != def || b.SpecialRuntime() != def {
		t.Fatal("旧目录被原地覆盖")
	}
}
func TestR15SpecialSlotsDependenciesAndRecoveryUnion(t *testing.T) {
	b, s, _, d, src := r15Cliff(t)
	a, _, e := d.Append(special.RawRecord{TypeID: special.FourCC{'C', '0', '0', '1'}, X: 3, Y: 3}, special.Handle{}, s.View.Native, true)
	if e != nil {
		t.Fatal(e)
	}
	cat, layers, s := r15CatalogAfter(t, b, s, a, src)
	after, e := b.RebindSpecialCatalog(cat, layers)
	if e != nil {
		t.Fatal(e)
	}
	owned, e := OwnedUnionBytes([]*State{b, after, b})
	if e != nil || owned == 0 {
		t.Fatal(owned, e)
	}
	oldkey := b.Info().Key
	for _, sp := range cat.specialPlans[0] {
		if !sp.special || sp.runtimeIndex != 0 || sp.range4 != ([4]uint32{3, 3, 4, 4}) {
			t.Fatal(sp)
		}
	}
	if len(cat.specialPlans[0]) != 1 {
		t.Fatal("真实origin唯一slot未封")
	}
	for id, m := range b.catalog.models {
		if cat.models[id].Source.Info().Key != m.Source.Info().Key {
			t.Fatal("旧源改义")
		}
	}
	if b.Info().Key != oldkey {
		t.Fatal("旧CP根污染")
	}
}

package editdoc

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
	"time"
	"unsafe"
)

type r15Provider struct {
	u      cliff.Key
	source *mdx.TerrainSourceDefinition
	height *special.HeightDefinition
	deny   bool
}

func (p *r15Provider) ResourceUniverseKey() cliff.Key { return p.u }
func (p *r15Provider) QuoteSpecialCatalog(in SpecialCatalogQuoteInput) (SpecialCatalogQuote, error) {
	if p.deny {
		return SpecialCatalogQuote{}, ErrHistoryBudget
	}
	return SpecialCatalogQuote{Key: cliff.Key{0x15, 4}, ResourceUniverseKey: p.u, BeforeCatalogKey: in.Before.Info().Key, CliffPaletteKey: cliff.CliffPaletteKey(in.CliffIDs), MaxRuntimeCount: in.MaxRuntimeCount, MetadataOwnedUpper: 4 << 20, WorkspacePeakUpper: 1 << 20}, nil
}
func (p *r15Provider) CompileSpecialCatalog(in SpecialCatalogInput) (*cliff.TopologyCatalog, error) {
	return in.Base.CompileSpecialCatalog(cliff.SpecialCatalogCompileInput{After: in.After, Snapshot: cliff.GroundSnapshot{Stamp: in.Stamp, Ground: p.height.Ground(), View: water.GroundView{Width: in.Native.Info().Width, Height: in.Native.Info().Height, Native: in.Native, Deformation: water.GroundDeformationInactive}}, GroundIDs: in.GroundIDs, CliffIDs: in.CliffIDs, Limits: in.Limits, ResolveModel: func(r cliff.ModelRequest, _ cliff.FourCC) (cliff.ModelResource, []cliff.TextureBinding, error) {
		return cliff.ModelResource{ID: r.ID, Source: p.source}, []cliff.TextureBinding{{Model: r.ID, TextureID: 0, Object: cliff.TextureObjectKey{1}}}, nil
	}})
}

// r15Doc仅构造独立格式和已备固定池；所有作者走公开Document入口。
func r15Doc(t *testing.T, raw []doo.SpecialDoodad, initial ...map[int][7]byte) (*Document, *r15Provider) {
	t.Helper()
	terrain, rules, path := r8Input(17, 17, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.CenterX, terrain.CenterY = -1024, -1024
	terrain.CliffIDs = [][4]byte{{'C', 'L', 'd', 'i'}}
	for i := 0; i < 289; i++ {
		copy(terrain.Points[i*7:], []byte{0, 32, 0, 32, 0, 7, 2})
	}
	for _, patch := range initial {
		for index, value := range patch {
			copy(terrain.Points[index*7:], value[:])
		}
	}
	tail, e := doo.BuildSpecial(raw)
	if e != nil {
		t.Fatal(e)
	}
	body, e := (&doo.File{Version: 8, SubVersion: 11, Special: tail, Entries: []doo.Entry{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, X: -768, Y: -768, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Life: 255, ItemTable: -1, UniqueID: 7}}}).Build()
	if e != nil {
		t.Fatal(e)
	}
	d, e := newFromMembers(terrain.Build(), body, true, testOptions(OpenOptions{DocumentID: "R15-special-literal", Random: r8Process(t, 1), BrushRules: rules}))
	if e != nil {
		t.Fatal(e)
	}
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": r2WPM(64, 64, bytes.Repeat([]byte{0x40}, 4096))}}
	t.Cleanup(func() { _ = d.Close() })
	points := make([][7]byte, 289)
	for i := range points {
		copy(points[i][:], terrain.Points[i*7:])
	}
	native, e := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: sha256.Sum256(d.rawTerrain), Width: 17, Height: 17, GroundCount: uint32(len(terrain.GroundIDs)), CenterX: -1024, CenterY: -1024, DiskPoints: points, Limits: water.NativePointLimits{512 << 20, 1 << 24}})
	if e != nil {
		t.Fatal(e)
	}
	height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{0x10, 1}})
	if e != nil {
		t.Fatal(e)
	}
	identity := special.Identity{DocumentID: d.id, W3ESHA: special.Key(sha256.Sum256(d.rawTerrain)), DOOTailSHA: special.Key(sha256.Sum256(tail)), Width: 17, Height: 17}
	rgba := make([]byte, 8*8*4)
	for i := 0; i < 64; i++ {
		rgba[i*4] = 255
	}
	foot := special.FootprintInput{Kind: special.PathTexImage, FieldSourceKey: special.Key{3}, ImageSourceKey: special.Key{4}, EncodedSHA: special.Key{5}, Width: 8, Height: 8, RGBA: rgba}
	lim := special.Limits{256, 1 << 20, 1 << 20, 128 << 20}
	records := make([]special.RawRecord, len(raw))
	feet := make([]special.FootprintInput, len(raw))
	path.TerrainDoodads = nil
	for i, r := range raw {
		records[i] = special.RawRecord{TypeID: special.FourCC(r.TypeID), DiskValue: r.Variation, X: r.X, Y: r.Y}
		feet[i] = foot
		path.TerrainDoodads = append(path.TerrainDoodads, TerrainDoodadPathingRule{TypeID: r.TypeID, Variation: r.Variation, X: r.X, Y: r.Y})
	}
	probe, e := special.ProbeColdAdmission(special.ColdAdmissionInput{Identity: identity, Native: native, Records: records, Footprints: feet, Height: height, Limits: lim})
	if e != nil {
		t.Fatal(e)
	}
	var entries []special.ResourceEntryInput
	var authors []special.AuthorTypeInput
	for _, id := range []special.FourCC{{'C', '0', '0', '1'}, {'C', '0', '0', '2'}, {'C', '0', '0', '3'}, {'L', '0', '0', '1'}} {
		entries = append(entries, special.ResourceEntryInput{TypeID: id, Footprint: foot, Model: special.ModelRule{TypeID: id, File: "fixture", NumVar: 1, FileSourceKey: special.Key{1}, NumVarSourceKey: special.Key{2}}})
		if id[0] == 'C' {
			authors = append(authors, special.AuthorTypeInput{TypeID: id, EffectiveCategory: 'C', CategorySourceKey: special.Key{9}, ClassCSourceKey: special.Key{10}})
		}
	}
	none := special.FourCC{'C', 'N', 'O', 'N'}
	entries = append(entries, special.ResourceEntryInput{TypeID: none, Footprint: special.FootprintInput{Kind: special.PathTexNone, FieldSourceKey: special.Key{11}}})
	authors = append(authors, special.AuthorTypeInput{TypeID: none, EffectiveCategory: 'C', CategorySourceKey: special.Key{9}, ClassCSourceKey: special.Key{10}})
	u, e := special.CompileResourceUniverse(special.ResourceUniverseInput{Identity: identity, ResourceUniverseKey: special.Key{0x14, 1}, SourceKey: special.Key{15, 1}, Height: height, Entries: entries, AuthorTypes: authors, Limits: lim})
	if e != nil {
		t.Fatal(e)
	}
	def, native, e := special.CompileCold(special.ColdInput{Identity: identity, CapturedRevision: 1, AdmissionKey: probe.Info().Key, Native: native, Records: records, Universe: u, Limits: lim})
	if e != nil {
		t.Fatal(e)
	}
	if e = d.BindNativePoints(d.id, d.revision, native); e != nil {
		t.Fatal(e)
	}
	path.DocID, path.Revision = d.id, d.revision
	path.Bounds = [4][2]float32{{-1024, -1024}, {1024, -1024}, {-1024, 1024}, {1024, 1024}}
	path.Placements = []PlacementPathingRule{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, Kind: "doodad"}}
	path.SpecialRuntime = def
	if e = d.BindPathingRules(path); e != nil {
		t.Fatal(e)
	}
	r14BindWaterDoc(t, d, 3)
	source, e := mdx.CompileTerrainSource([]byte(r10SourceText), mdx.TerrainSourceOptions{Format: mdx.ClassicTextMDL, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	p := &r15Provider{u: cliff.Key{0x14, 1}, source: source, height: height}
	if e = d.BindSpecialUniverse(d.id, d.revision, u, p); e != nil {
		t.Fatal(e)
	}
	return d, p
}
func r15Place(id [4]byte, x, y int) SpecialStep {
	return SpecialStep{Place: &SpecialPlace{TypeID: id, World: [2]float32{-1024 + float32(x)*128, -1024 + float32(y)*128}}}
}
func r15Apply(t *testing.T, d *Document, id string, steps ...SpecialStep) ChangeSet {
	t.Helper()
	c, e := d.ApplySpecial(command(d, id), SpecialEdit{Steps: steps})
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func r15Types(d *Document) [][4]byte {
	out := make([][4]byte, 0)
	r := d.currentSpecial()
	for i := uint32(0); i < r.Info().RuntimeCount; i++ {
		q, _ := r.Runtime(i)
		out = append(out, [4]byte(q.TypeID))
	}
	return out
}
func r15Query(d *Document) SpecialQuery {
	return SpecialQuery{DocID: d.id, ExpectedRevision: d.revision, ExpectedTerrainOrder: d.State().TerrainOrder, Limit: 256}
}

func TestR15SpecialOrderedStepsAtomicityAndPublicOrigin(t *testing.T) {
	a, b, c := [4]byte{'C', '0', '0', '1'}, [4]byte{'C', '0', '0', '2'}, [4]byte{'C', '0', '0', '3'}
	d, _ := r15Doc(t, []doo.SpecialDoodad{{TypeID: a, Variation: 91, X: 1, Y: 1}, {TypeID: b, Variation: 9, X: 1, Y: 1}, {TypeID: c, X: 9, Y: 1}})
	page, e := d.ReadSpecial(r15Query(d))
	if e != nil {
		t.Fatal(e)
	}
	if page.Rows[0].Handle.Slot != 0 || !page.Rows[0].NativeFirstAtOrigin || page.Rows[1].NativeFirstAtOrigin {
		t.Fatal(page.Rows)
	}
	before := d.currentSpecial().Info().Key
	meta := command(d, "non-first")
	if _, e = d.ApplySpecial(meta, SpecialEdit{Steps: []SpecialStep{{Remove: &SpecialRemove{Handle: page.Rows[1].Handle}}}}); !errors.Is(e, ErrSpecialNotFirstAtOrigin) || d.currentSpecial().Info().Key != before {
		t.Fatal("非首origin被暗删", e)
	}
	same := r15Apply(t, d, "ordered", SpecialStep{Remove: &SpecialRemove{Handle: page.Rows[0].Handle}}, r15Place(a, 8, 8))
	if same.Revision != 2 || same.Terrain.SpecialTransition() == nil || same.Terrain.StageCount() != 0 {
		t.Fatal(same)
	}
	got := r15Types(d)
	if !reflect.DeepEqual(got, [][4]byte{c, b, a}) {
		t.Fatal("Step原序/swap丢失", got)
	}
	page, _ = d.ReadSpecial(r15Query(d))
	h := page.Rows[2].Handle
	state := d.State()
	key := d.nativePoints.Info().Key
	nextRandom := r8PeekRandom(t, d.random)
	_, e = d.ApplySpecial(command(d, "reset-none"), SpecialEdit{Steps: []SpecialStep{{Reset: &SpecialReset{Handle: h, TargetTypeID: [4]byte{'C', 'N', 'O', 'N'}, World: [2]float32{0, 0}}}}})
	if !errors.Is(e, ErrSpecialResetTargetRejected) || !reflect.DeepEqual(d.State(), state) || d.nativePoints.Info().Key != key || r8PeekRandom(t, d.random) != nextRandom {
		t.Fatal("Reset失败未整笔回滚", e)
	}
	r := r15Apply(t, d, "reset-ok", SpecialStep{Reset: &SpecialReset{Handle: h, TargetTypeID: c, World: [2]float32{512, 0}}})
	row, _ := d.ReadSpecial(r15Query(d))
	if row.Rows[len(row.Rows)-1].Handle != h || r.Revision != 3 {
		t.Fatal("Reset未保逻辑handle")
	}
}
func TestR15SpecialPrimitiveHistoryAndStickyCanonical(t *testing.T) {
	t.Run("hot-conflict-parent-point-child-order", func(t *testing.T) {
		a, b, c, target := [4]byte{'C', '0', '0', '1'}, [4]byte{'C', '0', '0', '2'}, [4]byte{'L', '0', '0', '1'}, [4]byte{'C', '0', '0', '3'}
		d, _ := r15Doc(t, []doo.SpecialDoodad{{TypeID: a, X: 7, Y: 7}, {TypeID: b, X: 1, Y: 1}, {TypeID: c, X: 11, Y: 1}}, map[int][7]byte{8*17 + 8: {0, 32, 0, 32, 0, 7, 3}})
		check := func(want [][4]byte, layer byte) {
			t.Helper()
			if !reflect.DeepEqual(r15Types(d), want) {
				t.Fatal("父组遍历误用执行log", r15Types(d), want)
			}
			p, e := d.nativePoints.AuthorPoint(7*17 + 7)
			if e != nil || p[6]&15 != layer {
				t.Fatal("Point占位子组时序不符", p, layer, e)
			}
			for _, xy := range [][2]uint32{{7, 7}, {8, 8}, {1, 1}, {11, 1}} {
				r, e := d.nativePoints.Record(xy[1]*17 + xy[0])
				if e != nil || r.Words[3]&0x08 == 0 {
					t.Fatal("每次原语clear/set后覆盖丢失", xy, r, e)
				}
			}
			outside, e := d.nativePoints.Record(10*17 + 10)
			if e != nil || outside.Words[3]&0x08 != 0 {
				t.Fatal("覆盖扩到了原域外", outside, e)
			}
		}
		r15Apply(t, d, "replace-conflict", r15Place(target, 8, 8))
		check([][4]byte{c, b, target}, 3)
		g := d.history[d.cursor-1].special
		if len(g.actions) != 3 || !g.actions[0].add || g.actions[1].child == nil || len(g.actions[1].child.actions) == 0 || g.actions[2].add || g.actions[2].record.TypeID != special.FourCC(a) {
			t.Fatal("原父组不是Add/PointChild/Delete", g)
		}
		if _, e := d.Undo(command(d, "conflict-undo")); e != nil {
			t.Fatal(e)
		}
		check([][4]byte{c, b, a}, 2)
		if _, e := d.Redo(command(d, "conflict-redo")); e != nil {
			t.Fatal(e)
		}
		check([][4]byte{c, b, target}, 3)
	})
	t.Run("post-B-and-ramp-history", func(t *testing.T) {
		d, _ := r15Doc(t, nil)
		slot := uint32(7*17 + 7)
		before, _ := d.nativePoints.Record(slot)
		raw, _ := d.nativePoints.AuthorPoint(slot)
		raw[4] |= 0x10
		set := water.EncodeNativeAuthor(before, raw)
		np, e := d.nativePoints.Apply([]water.NativePointWrite{{SourceSlot: slot, TargetSlot: slot, Before: before, After: set}}, d.nativeLimits())
		if e != nil {
			t.Fatal(e)
		}
		d.nativePoints = np.Next
		tr, e := d.beginSpecialCandidate(1)
		if e != nil {
			t.Fatal(e)
		}
		defer func() { d.specialPending = nil }()
		a := d.newCliffAuthor(nil, 0, d.nativePoints)
		a.p.before = d.nativePoints
		a.p.setStamp(int(slot), 1)
		raw[4] &^= 0x10
		if e = a.p.setValue(int(slot), raw); e != nil {
			t.Fatal(e)
		}
		writes := tr.group.actions[0].child.actions[0].writes
		w := writes[0]
		if w.Before.Words[2]>>24 != 1 || w.Before.Words[3]&0x02 == 0 || w.After.Words[3]&0x02 != 0 || w.SourceSlot != slot || w.TargetSlot != slot {
			t.Fatal("真实登记不是post+B整28B", w)
		}
		v, e := a.p.nativeAfter()
		if e != nil {
			t.Fatal(e)
		}
		d.nativePoints = v
		clear := cliff.PointChange{Index: cliff.PointID(slot), Before: [7]byte{0, 32, 0, 32, 0x10, 7, 2}, After: [7]byte{0, 32, 0, 32, 0, 7, 2}}
		p := &TerrainPlan{changes: []cliff.PointChange{clear}}
		proof := &SpecialTransition{parent: p, rampSlots: tr.rampSlots}
		if !proof.AllowsRampChange(clear) {
			t.Fatal("实际即时clear被拒")
		}
		wrong := clear
		wrong.Index++
		if proof.AllowsRampChange(wrong) {
			t.Fatal("错点获授权")
		}
		tr.history = true
		undo := d.newCliffAuthor(nil, 0, v)
		if e = d.replaySpecial(tr.group, false, undo); e != nil {
			t.Fatal(e)
		}
		back, e := undo.p.nativeAfter()
		if e != nil {
			t.Fatal(e)
		}
		restored, _ := back.Record(slot)
		if restored.Words[3]&0x02 == 0 || restored.Words[2]>>24 != 1 {
			t.Fatal("28B Undo未恢复ramp1/post+B", restored)
		}
		restore := clear
		restore.Before, restore.After = restore.After, restore.Before
		p.changes = []cliff.PointChange{restore}
		proof.info.History = true
		info := proof.Info()
		info.History = false
		_ = info
		if proof.AllowsRampChange(restore) {
			t.Fatal("仅Transition History放开setting")
		}
		p.info.History = true
		p.info.HistorySource = TerrainHistorySpecial
		if !proof.AllowsRampChange(restore) {
			t.Fatal("真实历史setting拒绝")
		}
		d.nativePoints = back
		redo := d.newCliffAuthor(nil, 0, back)
		if e = d.replaySpecial(tr.group, true, redo); e != nil {
			t.Fatal(e)
		}
		forward, e := redo.p.nativeAfter()
		if e != nil {
			t.Fatal(e)
		}
		end, _ := forward.Record(slot)
		if end.Words[3]&0x02 != 0 {
			t.Fatal("Redo未恢复clear")
		}
	})
	t.Run("centre-is-current-not-origin", func(t *testing.T) {
		d, _ := r15Doc(t, nil, map[int][7]byte{8*17 + 8: {0, 32, 0, 32, 0, 7, 3}})
		r := r15Apply(t, d, "different-centre", r15Place([4]byte{'C', '0', '0', '1'}, 8, 8))
		if r.Terrain == nil {
			t.Fatal("无实际计划")
		}
		for x := 7; x <= 9; x++ {
			for y := 7; y <= 9; y++ {
				p, e := d.nativePoints.AuthorPoint(uint32(y*17 + x))
				if e != nil || p[6]&15 != 3 {
					t.Fatal("整地误用了origin冷层2", x, y, p, e)
				}
			}
		}
		if _, e := d.Undo(command(d, "centre-undo")); e != nil {
			t.Fatal(e)
		}
		for x := 7; x <= 9; x++ {
			for y := 7; y <= 9; y++ {
				p, e := d.nativePoints.AuthorPoint(uint32(y*17 + x))
				want := byte(2)
				if x == 8 && y == 8 {
					want = 3
				}
				if e != nil || p[6]&15 != want {
					t.Fatal(x, y, p, e)
				}
			}
		}
	})
	a, b, c := [4]byte{'C', '0', '0', '1'}, [4]byte{'C', '0', '0', '2'}, [4]byte{'L', '0', '0', '1'}
	d, _ := r15Doc(t, []doo.SpecialDoodad{{TypeID: a, Variation: 91, X: 1, Y: 1}, {TypeID: b, Variation: 92, X: 5, Y: 1}, {TypeID: c, Variation: 93, X: 9, Y: 1}, {TypeID: a, Variation: 94, X: -2, Y: 1}})
	before := append([]byte(nil), d.rawDoodads...)
	page, _ := d.ReadSpecial(r15Query(d))
	r15Apply(t, d, "delete-first", SpecialStep{Remove: &SpecialRemove{Handle: page.Rows[0].Handle}})
	if !reflect.DeepEqual(r15Types(d), [][4]byte{c, b}) {
		t.Fatal(r15Types(d))
	}
	if _, e := d.Undo(command(d, "undo")); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(r15Types(d), [][4]byte{c, b, a}) || !d.specialCanonical || !d.State().Dirty {
		t.Fatal("Undo整根回旧序/退latch", r15Types(d), d.State())
	}
	out, e := d.serialize()
	if e != nil {
		t.Fatal(e)
	}
	f, e := doo.Parse(out.expected[doo.FileName])
	if e != nil {
		t.Fatal(e)
	}
	rows, e := doo.ParseSpecial(f.Special)
	if e != nil || len(rows) != 3 || rows[0].TypeID != c || rows[2].Variation != 0 {
		t.Fatal(rows, e)
	}
	prefix := len(before) - len(d.dooSpecial)
	if !bytes.Equal(before[:prefix], out.expected[doo.FileName][:prefix]) {
		t.Fatal("特殊保存改了普通DOO前缀")
	}
	// 本例只隔离保存checkpoint语义；真正MPQ写出/新PID由集中HTTP另验。
	dir := testDirectory(t)
	source := filepath.Join(dir, "special-save-source.bin")
	if e = os.WriteFile(source, []byte("R15稳定原包身份"), 0600); e != nil {
		t.Fatal(e)
	}
	d.sourcePath, d.basePath = source, source
	d.baseSHA, e = fileDigest(source)
	if e != nil {
		t.Fatal(e)
	}
	d.publishState()
	failedState, savedKey := d.State(), d.specialSavedTailKey
	failure := errors.New("R15保存失败独立注入")
	d.saver = func(_, _ string, _ map[string][]byte, _ mpq.SaveChecks, _ mpq.Logf) error { return failure }
	if _, e = d.SaveAs(filepath.Join(dir, "failed.w3x")); !errors.Is(e, failure) || d.State() != failedState || d.specialSavedTailKey != savedKey || !d.specialCanonical {
		t.Fatal("失败保存翻Saved/latch或改作者", e)
	}
	d.saver = func(_, _ string, writes map[string][]byte, checks mpq.SaveChecks, _ mpq.Logf) error {
		if !bytes.Equal(writes[doo.FileName], out.expected[doo.FileName]) {
			t.Fatal("保存未读取实际canonical顺序")
		}
		if e := checks.BeforePublish(); e != nil {
			return e
		}
		*checks.PublishedSHA256 = strings.Repeat("1", 64)
		return nil
	}
	if _, e = d.SaveAs(filepath.Join(dir, "accepted.w3x")); e != nil || d.specialSavedTailKey != out.savedSpecialTailKey || d.State().SavedRevision != d.State().Revision {
		t.Fatal("成功保存未封当前effective键", e)
	}
	if d.specialDirty() {
		t.Fatal("保存基线未按effective键")
	}
	if _, e = d.Redo(command(d, "redo")); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(r15Types(d), [][4]byte{c, b}) || !d.specialDirty() {
		t.Fatal("Redo未走原语或Saved键被改")
	}
}
func TestR15SpecialLayerCleanupCliffWaterAndStrokeHistory(t *testing.T) {
	id := [4]byte{'C', '0', '0', '1'}
	t.Run("uniform-layer-still-preserves", func(t *testing.T) {
		d, _ := r15Doc(t, []doo.SpecialDoodad{{TypeID: id, X: 7, Y: 7}})
		req := BrushBegin{StrokeID: "uniform", Tool: BrushCliff, Size: 2, Shape: BrushSquare, RulesID: d.brushRules.ID, Cliff: &CliffBrush{CliffID: [4]byte{'C', 'L', 'd', 'i'}, Operation: CliffLowerOne}}
		if _, e := d.BeginBrush(command(d, "uniform-begin"), req); e != nil {
			t.Fatal(e)
		}
		stampOK(t, d, "uniform", 1, 8, 8)
		if d.currentSpecial().Info().RuntimeCount != 1 {
			t.Fatal("全顶点同步层变化被错误清退")
		}
		endOK(t, d, "uniform", 1, false)
	})
	for _, tool := range []BrushTool{BrushCliff, BrushShallow} {
		t.Run(string(tool), func(t *testing.T) {
			d, _ := r15Doc(t, []doo.SpecialDoodad{{TypeID: id, Variation: 7, X: 8, Y: 8}})
			before := d.terrainRuntime.surface
			newID := [4]byte{'C', 'L', 'g', 'r'}
			prefix := r14Prefix(t, d, newID)
			req := BrushBegin{StrokeID: "clear", Tool: tool, Size: 2, Shape: BrushSquare, RulesID: d.brushRules.ID}
			req.CliffPrefix = prefix
			if tool == BrushCliff {
				req.Cliff = &CliffBrush{CliffID: newID, Operation: CliffLowerOne}
			} else {
				req.Water = &WaterBrush{CliffID: newID}
			}
			if _, e := d.BeginBrush(command(d, "begin"), req); e != nil {
				t.Fatal(e)
			}
			r := stampOK(t, d, "clear", 1, 8, 8)
			if d.currentSpecial().Info().RuntimeCount != 0 || r.Change.Terrain.SpecialTransition() == nil {
				t.Fatal("原层尾未实际清退")
			}
			plan := r.Change.Terrain
			universe := before.TopologyCatalog().Info().UniverseKey
			if e := plan.SpecialTransition().Validate(before, universe); e != nil {
				t.Fatal("真实完整前缀+special证明", e)
			}
			reject := func(label string, alter func(*TerrainPlan)) {
				t.Helper()
				bad := *plan
				proof := *plan.specialTransition
				bad.specialTransition = &proof
				proof.parent = &bad
				alter(&bad)
				if e := proof.Validate(before, universe); e == nil {
					t.Fatal("组合准入漏拒", label)
				}
			}
			reject("丢真实Transition", func(p *TerrainPlan) { p.cliffPalette.Transition = nil })
			reject("完整头改义", func(p *TerrainPlan) {
				p.cliffPalette.AfterCliffIDs = append([][4]byte(nil), p.cliffPalette.AfterCliffIDs...)
				p.cliffPalette.AfterCliffIDs[0] = [4]byte{'X'}
			})
			reject("fullN投影错", func(p *TerrainPlan) {
				p.cliffPalette.Appended = append([]TerrainCliffPaletteAppend(nil), p.cliffPalette.Appended...)
				p.cliffPalette.Appended[0].FullIndex++
			})
			if tool == BrushShallow {
				if r.Change.Terrain.StageCount() != 3 {
					t.Fatal("丢水三段")
				}
				child, _ := r.Change.Terrain.Stage(2)
				if child.SpecialTransition() == nil {
					t.Fatal("水cliff child缺真实transition")
				}
				groups := d.stroke.specialBuffered.actions[0].child.actions
				if len(groups) != 4 || groups[0].child == nil || groups[1].child == nil || groups[2].child == nil || groups[3].child != nil {
					t.Fatal("水三作者未分别注册Point子组/外层删除", groups)
				}
				reject("水中间leaf重排", func(p *TerrainPlan) {
					p.stages = append([]*TerrainPlan(nil), p.stages...)
					p.stages[1], p.stages[2] = p.stages[2], p.stages[1]
				})
				reject("根前缀冒leaf前缀", func(p *TerrainPlan) {
					p.stages = append([]*TerrainPlan(nil), p.stages...)
					first := *p.stages[0]
					first.cliffPalette.Transition = nil
					p.stages[0] = &first
				})
			}
			endOK(t, d, "clear", 1, false)
			if _, e := d.Undo(command(d, "undo")); e != nil {
				t.Fatal(e)
			}
			if d.currentSpecial().Info().RuntimeCount != 1 || before.SpecialRuntime().Info().RuntimeCount != 1 {
				t.Fatal("历史未hot0恢复或旧CP污染")
			}
			if _, e := d.Redo(command(d, "redo")); e != nil {
				t.Fatal(e)
			}
			if d.currentSpecial().Info().RuntimeCount != 0 {
				t.Fatal("Redo原序清退丢失")
			}
		})
	}
}
func TestR15SpecialFirstRuntimeNoopAndBudgets(t *testing.T) {
	t.Run("真实M未发布时外部状态沿同体读头返回", func(t *testing.T) {
		d, _ := r15Doc(t, []doo.SpecialDoodad{{TypeID: [4]byte{'C', '0', '0', '1'}, X: 2, Y: 2}})
		r11Maintain(t, d)
		base := d.State()
		head := d.view.Load().special
		q := SpecialQuery{DocID: base.DocID, ExpectedRevision: base.Revision, ExpectedTerrainOrder: base.TerrainOrder, Limit: 256}
		first, err := d.ReadSpecial(q)
		if err != nil || first.Info.ReadFrozen {
			t.Fatal("夹具应先有未发的真实当前头", first, err)
		}
		surface := d.terrainRuntime.surface
		summary := surface.ScheduleInfo()
		in := cliff.ScheduleInput{DocID: base.DocID, AuthorRevision: base.Revision, BeforeOrder: summary.Order, AfterOrder: summary.Order + 1, Tick: summary.Tick, BeforeSurfaceKey: surface.Info().Key, BeforeScheduleKey: summary.Key, CurrentPaletteKey: surface.PaletteKey(), LayoutKey: surface.Layout().Info().Key, Camera: r11AllCamera(d), Policy: cliff.SchedulePolicy{Key: cliff.Key{3}, BootstrapKey: summary.BootstrapKey, EditorPathingEnabled: true, EvictInactiveEnabled: true}}
		entered, resume := make(chan struct{}), make(chan struct{})
		var once sync.Once
		release := func() { once.Do(func() { close(resume) }) }
		defer release()
		priorPolicy := d.terrainPolicy
		d.terrainPolicy = func(intent TerrainIntent) error {
			if intent.Terrain != nil && intent.Terrain.Info().EventKind == TerrainEventMaintenance {
				close(entered)
				<-resume
			}
			if priorPolicy != nil {
				return priorPolicy(intent)
			}
			return nil
		}
		type maintenanceResult struct {
			change ChangeSet
			err    error
		}
		done := make(chan maintenanceResult, 1)
		meta := command(d, "读头真实M-barrier")
		go func() {
			change, err := d.PlanMaintenance(meta, in)
			done <- maintenanceResult{change, err}
		}()
		select {
		case <-entered:
		case result := <-done:
			t.Fatal("真实M未到发布前政策窗口", result.err)
		case <-time.After(5 * time.Second):
			t.Fatal("真实M未进入政策窗口")
		}
		read := make(chan State, 1)
		go func() { read <- d.StateForRead() }()
		select {
		case state := <-read:
			if state != base {
				t.Fatal("外部状态混入未发布M候选", state, base)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("外部状态仍等待真实M持有的文档写锁")
		}
		d.specialReadMu.Lock()
		window := d.specialReads
		d.specialReadMu.Unlock()
		found := false
		for _, issued := range window.heads {
			found = found || issued == head
		}
		if !found {
			t.Fatal("状态返回却跳过配套已发布读头捕获")
		}
		for n := 0; n < 32; n++ {
			_ = d.State()
		}
		d.specialReadMu.Lock()
		unchanged := d.specialReads == window
		d.specialReadMu.Unlock()
		if !unchanged {
			t.Fatal("内部状态挤占外部读窗")
		}
		release()
		select {
		case result := <-done:
			if result.err != nil || result.change.Terrain == nil || d.State().TerrainOrder <= base.TerrainOrder {
				t.Fatal("真实M未完整发布", result.err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("真实M释放后未退出")
		}
		d.terrainPolicy = priorPolicy
		got, err := d.ReadSpecial(q)
		expected := first.Info
		expected.ReadFrozen = true
		if err != nil || got.Info != expected || !reflect.DeepEqual(got.Rows, first.Rows) {
			t.Fatal("M后不能按已发配对头分页", got, err)
		}
	})
	t.Run("frozen-read-heads-actual-maintenance", func(t *testing.T) {
		d, _ := r15Doc(t, []doo.SpecialDoodad{{TypeID: [4]byte{'C', '0', '0', '1'}, X: 2, Y: 2}})
		r11Maintain(t, d)
		base := d.StateForRead()
		q := SpecialQuery{DocID: base.DocID, ExpectedRevision: base.Revision, ExpectedTerrainOrder: base.TerrainOrder, Limit: 256}
		first, err := d.ReadSpecial(q)
		if err != nil || !first.Info.ReadFrozen || len(first.Rows) != 1 {
			t.Fatal("未捕获真实读头", first, err)
		}
		window, credit := d.specialReads, d.terrainBudgetCosts().DocumentOwnedBytes
		for i := 0; i < 32; i++ {
			_ = d.State()
		}
		if d.specialReads != window || uint64(unsafe.Sizeof(d.specialReads)) == 0 {
			t.Fatal("内部State改写或遗漏固定读头")
		}
		r11Maintain(t, d)
		unissued := d.State().TerrainOrder
		r11Maintain(t, d)
		got, err := d.ReadSpecial(q)
		if err != nil || !got.Info.ReadFrozen || got.Info != first.Info || !reflect.DeepEqual(got.Rows, first.Rows) || d.State().TerrainOrder <= base.TerrainOrder {
			t.Fatal("真实M后丢失捕获读版本", got, err)
		}
		got.Rows[0].RuntimeValue ^= 1
		got.Info.Coverage.NativeKey[0] ^= 1
		again, err := d.ReadSpecial(q)
		if err != nil || again.Info != first.Info || !reflect.DeepEqual(again.Rows, first.Rows) {
			t.Fatal("出参副本污染读头", err)
		}
		for _, order := range []uint64{0, unissued, d.State().TerrainOrder + 1} {
			bad := q
			bad.ExpectedTerrainOrder = order
			if _, err := d.ReadSpecialInfo(bad); !errors.Is(err, ErrRevisionConflict) {
				t.Fatal("0/未发/未来头未拒", order, err)
			}
		}
		_ = d.StateForRead()
		next := d.specialReads.next
		_ = d.StateForRead()
		if d.specialReads.next != next || d.terrainBudgetCosts().DocumentOwnedBytes != credit {
			t.Fatal("去重捕获增长信用或挤槽")
		}
		for i := 0; i < specialReadSlots; i++ {
			r11Maintain(t, d)
			_ = d.StateForRead()
		}
		if _, err := d.ReadSpecial(q); !errors.Is(err, ErrRevisionConflict) {
			t.Fatal("八槽驱逐后仍借旧头", err)
		}
	})
	t.Run("frozen-head-same-revision-author-and-memo", func(t *testing.T) {
		d, _ := r15Doc(t, nil)
		r11Maintain(t, d)
		base := d.StateForRead()
		q := SpecialQuery{DocID: base.DocID, ExpectedRevision: base.Revision, ExpectedTerrainOrder: base.TerrainOrder, Limit: 1}
		oldRequired := d.terrainRuntime.surface.ScheduleInfo().RequiredAuthorOrder
		meta := command(d, "读头-noop作者")
		edit := SpecialEdit{Steps: []SpecialStep{r15Place([4]byte{'C', '0', '0', '1'}, 8, 8), {Remove: &SpecialRemove{Handle: SpecialHandle{Slot: 0, Generation: 1}}}}}
		r, err := d.ApplySpecial(meta, edit)
		if err != nil || !r.Noop || r.Terrain == nil || d.revision != base.Revision || d.terrainRuntime.surface.ScheduleInfo().RequiredAuthorOrder <= oldRequired {
			t.Fatal("真实同版作者未推进required", err)
		}
		if _, err := d.ReadSpecial(q); !errors.Is(err, ErrRevisionConflict) {
			t.Fatal("同revision作者误沿旧读头", err)
		}
		current := d.specialReadHeadLocked()
		fake := current
		fake.requiredOrder = oldRequired
		if sameSpecialReadDomain(fake, current) {
			t.Fatal("仅required变化没有严格失效")
		}
		now := d.StateForRead()
		q.ExpectedTerrainOrder = now.TerrainOrder
		replayed, err := d.ApplySpecial(meta, edit)
		if err != nil || !replayed.Replayed || replayed.Terrain != nil || d.State().TerrainOrder != now.TerrainOrder {
			t.Fatal("memo推进读代次", err)
		}
		if v, err := d.ReadSpecial(q); err != nil || !v.Info.ReadFrozen {
			t.Fatal("memo错误驱逐合法读头", err)
		}
	})
	t.Run("net-zero-still-has-runtime-plan", func(t *testing.T) {
		d, _ := r15Doc(t, nil)
		before := d.State()
		meta := command(d, "place-remove")
		edit := SpecialEdit{Steps: []SpecialStep{r15Place([4]byte{'C', '0', '0', '1'}, 8, 8), {Remove: &SpecialRemove{Handle: SpecialHandle{Slot: 0, Generation: 1}}}}}
		r, e := d.ApplySpecial(meta, edit)
		if e != nil || !r.Noop || r.Terrain == nil || !r.Terrain.Info().RuntimeChanged || r.Revision != before.Revision || d.State().CanUndo || !d.specialCanonical || d.currentSpecial().Info().RuntimeCount != 0 || d.State().TerrainOrder <= before.TerrainOrder {
			t.Fatal("净归原丢真实运行事件或伪造作者历史", r, d.State(), e)
		}
		order := d.State().TerrainOrder
		replayed, e := d.ApplySpecial(meta, edit)
		if e != nil || !replayed.Replayed || replayed.Terrain != nil || replayed.Native != nil || d.State().TerrainOrder != order {
			t.Fatal("memo把运行事件再执行了一次", replayed, e)
		}
	})
	d, p := r15Doc(t, nil)
	before := d.State()
	m := command(d, "none")
	c, e := d.ApplySpecial(m, SpecialEdit{Steps: []SpecialStep{r15Place([4]byte{'C', 'N', 'O', 'N'}, 8, 8)}})
	if e != nil || !c.Noop || !reflect.DeepEqual(d.State(), before) || d.specialCanonical {
		t.Fatal("None错误翻latch", e)
	}
	p.deny = true
	key := d.nativePoints.Info().Key
	if _, e = d.ApplySpecial(command(d, "budget"), SpecialEdit{Steps: []SpecialStep{r15Place([4]byte{'C', '0', '0', '1'}, 8, 8)}}); !errors.Is(e, ErrHistoryBudget) || d.nativePoints.Info().Key != key {
		t.Fatal("Quote失败已分配发布", e)
	}
	p.deny = false
	meta := command(d, "first")
	edit := SpecialEdit{Steps: []SpecialStep{r15Place([4]byte{'C', '0', '0', '1'}, 8, 8)}}
	r, e := d.ApplySpecial(meta, edit)
	if e != nil || r.Terrain == nil || !d.specialCanonical || d.currentSpecial().Info().RuntimeCount != 1 {
		t.Fatal(e)
	}
	replay, e := d.ApplySpecial(meta, edit)
	if e != nil || !replay.Replayed || replay.Terrain != nil || replay.Native != nil || d.revision != 2 {
		t.Fatal("memo重演真实原语", e)
	}
	for i := uint32(0); i < 289; i++ {
		record, _ := d.nativePoints.Record(i)
		want := i%17 >= 7 && i%17 <= 8 && i/17 >= 7 && i/17 <= 8
		if (record.Words[3]&8 != 0) != want {
			t.Fatal(i, record)
		}
	}
}

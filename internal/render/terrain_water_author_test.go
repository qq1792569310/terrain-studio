package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"kaijuengine.com/rendering"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
)

func r14CPUWork(t testing.TB) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("R14源码位置不可得")
	}
	base := filepath.Join(filepath.Dir(file), "..", "..", "tmp", "r14-20261025", "b-cpu-work")
	if err := os.MkdirAll(base, 0755); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(base, "case-")
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// 受控模型正文复用旧地形格式夹具；Native冷根、水目录与作者绑定均在本阶段重新构造。
func R14TestFixture(t *testing.T) (*editdoc.Document, InitialScene, *kkwerand.Process) {
	t.Helper()
	paletteCount, size, withSpecial := 1, 17, false
	override := bytes.Repeat([]byte{0, 32, 0, 32, 0, 7, 2}, 17*17)
	maintenance := false
	present := r11ModelPresent
	w, h := size, size
	ids := []string{"CLdi"}
	raw := r11TerrainBytes(t, paletteCount, override)
	header := len(raw) - 7*17*17
	binary.LittleEndian.PutUint32(raw[header-8:], math.Float32bits(-1024))
	binary.LittleEndian.PutUint32(raw[header-4:], math.Float32bits(-1024))
	if size != 17 {
		if size != 33 || override != nil {
			t.Fatal("规模合同只允许独立33点平面")
		}
		raw = append([]byte(nil), raw[:header]...)
		binary.LittleEndian.PutUint32(raw[header-16:], uint32(w))
		binary.LittleEndian.PutUint32(raw[header-12:], uint32(h))
		for i := 0; i < w*h; i++ {
			var p [7]byte
			binary.LittleEndian.PutUint16(p[:], 8192)
			binary.LittleEndian.PutUint16(p[2:], 8192)
			p[6] = 0xf2
			raw = append(raw, p[:]...)
		}
	}
	if header < 37 {
		t.Fatal("固定W3E头无效")
	}
	points := make([][7]byte, w*h)
	for i := range points {
		copy(points[i][:], raw[header+7*i:header+7*(i+1)])
	}
	origin := [2]float32{math.Float32frombits(binary.LittleEndian.Uint32(raw[header-8:])), math.Float32frombits(binary.LittleEndian.Uint32(raw[header-4:]))}
	dir := r14CPUWork(t)
	mapPath := filepath.Join(dir, "r14-water-author.w3x")
	archive, e := mpq.Create(mapPath, 4096)
	if e != nil {
		t.Fatal(e)
	}
	doo := r11Hex(t, r11Members.DOO)
	if !withSpecial {
		// 方向专用归档保原DOO普通头和terrain版本，只将special记录数改为零。
		if len(doo) != 40 || string(doo[:4]) != "W3do" || binary.LittleEndian.Uint32(doo[4:]) != 8 || binary.LittleEndian.Uint32(doo[8:]) != 11 || binary.LittleEndian.Uint32(doo[12:]) != 0 || binary.LittleEndian.Uint32(doo[16:]) != 0 || binary.LittleEndian.Uint32(doo[20:]) != 1 {
			t.Fatal("方向专用DOO原模板不符")
		}
		doo = append([]byte(nil), doo[:24]...)
		binary.LittleEndian.PutUint32(doo[20:], 0)
	}
	for _, m := range []struct {
		name string
		data []byte
	}{{"war3map.w3e", raw}, {"war3map.doo", doo}} {
		if e = archive.Upsert(m.name, m.data); e != nil {
			t.Fatal(e)
		}
	}
	if e = archive.Close(); e != nil {
		t.Fatal(e)
	}
	archive, e = mpq.Open(mapPath)
	if e != nil {
		t.Fatal(e)
	}
	for _, m := range []struct {
		name string
		data []byte
	}{{"war3map.w3e", raw}, {"war3map.doo", doo}} {
		got, e := archive.Read(m.name)
		if e != nil || !bytes.Equal(got, m.data) {
			t.Fatal("完整原成员前置读回", m.name, e)
		}
	}
	if e = archive.Close(); e != nil {
		t.Fatal(e)
	}
	process, e := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if e != nil {
		t.Fatal(e)
	}
	id := "R14完整水作者受控合同"
	if maintenance {
		id = "R10真实零净维护"
	}
	rules := editdoc.BrushRules{ID: id + "规则", MinHeight: -1024, MaxHeight: 1024, MaxSlope: 85, SmoothNormal: [2]float32{1, 1}, SmoothReverse: [2]float32{1, 1}, EnforceWaterLimits: true}
	rules.TextureWeights[0] = 1
	rules.TextureWeights[1] = 2
	doc, e := editdoc.Open(mapPath, editdoc.OpenOptions{DocumentID: id, WorkDir: dir, Random: process, BrushRules: &rules, TerrainPolicy: func(in editdoc.TerrainIntent) error {
		if in.View == nil {
			if len(in.Points) == 0 && len(in.DirtyChunks) == 0 && in.Terrain == nil {
				return nil
			}
			return errors.New("缺完整政策View")
		}
		for _, p := range in.Points {
			b, a, e := in.View.Point(p.X, p.Y)
			if e != nil || b != p.Before || a != p.After {
				return errors.New("View与完整净证不符")
			}
		}
		return nil
	}})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := doc.Close(); e != nil {
			t.Error(e)
		}
	})
	height, e := special.CompileHeight(special.HeightInput{Value: 1024, SourceKey: special.Key{10, 1}})
	if e != nil {
		t.Fatal(e)
	}
	image := bytes.Repeat([]byte{0, 0, 255, 0}, 64)
	record := special.RawRecord{TypeID: special.FourCC{'Y', 'C', 'x', '1'}, DiskValue: 0xdeadbeef, X: 2, Y: 3}
	records := []special.RawRecord{record}
	footprints := []special.FootprintInput{{Kind: special.PathTexImage, FieldSourceKey: special.Key{11, 92}, ImageSourceKey: special.Key{11, 93}, EncodedSHA: special.Key(sha256.Sum256(image)), Width: 8, Height: 8, RGBA: image}}
	if !withSpecial {
		records, footprints = nil, nil
	}
	def, e := special.Compile(special.Input{Identity: special.Identity{DocumentID: id, W3ESHA: special.Key(sha256.Sum256(raw)), DOOTailSHA: special.Key(sha256.Sum256(doo[16:])), Width: uint32(w), Height: uint32(h)}, CapturedRevision: 1, Points: points, Height: height, Records: records, Footprints: footprints, Limits: special.Limits{MaxRecords: 1, MaxImagePixels: 64, MaxValidationPoints: 1 << 20, MaxOwnedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	if !withSpecial && (len(doo) != 24 || def.Info().RawCount != 0 || def.Info().RuntimeCount != 0 || len(def.ActiveTypes()) != 0) {
		t.Fatal("方向专用空DOO与special定义不同体")
	}
	palette := r11Palette(paletteCount)
	pr := editdoc.PathingRules{DocID: id, Revision: 1, ID: id + "路径", Bounds: [4][2]float32{{origin[0], origin[1]}, {origin[0] + float32(w-1)*128, origin[1]}, {origin[0], origin[1] + float32(h-1)*128}, {origin[0] + float32(w-1)*128, origin[1] + float32(h-1)*128}}, SpecialRuntime: def}
	// 完整原N逐项提供受控规则；X填充ID不冒真实SLK来源。
	for _, tile := range palette {
		pr.Ground = append(pr.Ground, editdoc.GroundPathingRule{ID: [4]byte(tile), Buildable: 1, Walkable: 1, Flyable: 1})
	}
	pr.Water = editdoc.WaterPathingRule{Present: true, Height: 0, DeepLevelPathing: 16}
	if withSpecial {
		pr.TerrainDoodads = []editdoc.TerrainDoodadPathingRule{{TypeID: [4]byte(record.TypeID), Variation: record.DiskValue, X: record.X, Y: record.Y}}
	}
	nativePoints, e := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: sha256.Sum256(raw), Width: uint32(w), Height: uint32(h), GroundCount: uint32(paletteCount), CenterX: origin[0], CenterY: origin[1], DiskPoints: points, Limits: water.NativePointLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24}})
	if e != nil {
		t.Fatal(e)
	}
	if e = doc.BindNativePoints(id, 1, nativePoints); e != nil {
		t.Fatal(e)
	}
	if e = doc.BindPathingRules(pr); e != nil {
		t.Fatal(e)
	}
	layout, e := cliff.CompileLayout(cliff.GridInput{Width: uint32(w), Height: uint32(h), AuthorOrigin: cliff.Vec2(origin)})
	if e != nil {
		t.Fatal(e)
	}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: id, Revision: 1, SourceSHA: sha256.Sum256(raw)}, View: water.GroundView{Width: uint32(w), Height: uint32(h), Points: points, Native: nativePoints, Deformation: water.GroundDeformationInactive}, Ground: height.Ground()}
	limits := cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
	var cliffIDs []cliff.FourCC
	for _, s := range ids {
		if len(s) != 4 {
			t.Fatal("固定CliffID无效")
		}
		var v cliff.FourCC
		copy(v[:], s)
		cliffIDs = append(cliffIDs, v)
	}
	var specialModels []special.ModelRule
	if len(def.ActiveTypes()) != 0 {
		specialModels = []special.ModelRule{{TypeID: record.TypeID, File: "models/floor", NumVar: 1, FileSourceKey: special.Key{11, 95}, NumVarSourceKey: special.Key{11, 96}}}
	}
	initial := cliff.SelectionInput{Layout: layout, Snapshot: snapshot, GroundIDs: palette, CliffIDs: cliffIDs, Profile: cliff.KKWEEditorPreviewProfile(), SpecialRuntime: def, SpecialModels: specialModels, Limits: limits}
	plan, e := cliff.PlanLogicalSelection(initial)
	if e != nil {
		t.Fatal(e)
	}
	row := func(req []cliff.CliffTypeRequirement) []cliff.CliffTypeRow {
		var rows []cliff.CliffTypeRow
		for _, r := range req {
			stem := "R11\\Wall"
			if maintenance {
				stem = "Same\\Same"
			}
			rows = append(rows, cliff.CliffTypeRow{PaletteIndex: r.PaletteIndex, ID: r.ID, ModelStem: stem, RampStem: "R11\\Ramp", GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: palette[0]}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileNothing}, TexturePath: "fixture.blp"})
		}
		return rows
	}
	selection, e := cliff.BeginSelection(plan, row(plan.RequiredCliffTypes()))
	if e != nil {
		t.Fatal(e)
	}
	for selection.Selection == nil {
		if len(selection.Probes) != 1 {
			t.Fatal("初始探测形状")
		}
		p := selection.Probes[0]
		selection, e = cliff.AdvanceSelection(selection.Cursor, []cliff.ModelPresence{{ProbeID: p.ID, Path: p.Path, Present: present(p.Path)}})
		if e != nil {
			t.Fatal(e)
		}
	}
	state, e := cliff.CompileLogicalCold(cliff.ColdInput{Layout: layout, Snapshot: snapshot, Selection: selection.Selection, Resources: r12Resources(t, selection.Selection.ModelRequests()), Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	cp, e := cliff.PlanTopologyCatalog(cliff.TopologyCatalogInput{UniverseKey: cliff.Key{14, 3}, Initial: initial, InitialSelection: selection.Selection, Height: height, SourceKey: cliff.Key{10, 2}})
	if e != nil {
		t.Fatal(e)
	}
	step, e := cliff.BeginTopologyCatalog(cp, row(cp.RequiredCliffTypes()))
	if e != nil {
		t.Fatal(e)
	}
	count := 1
	if maintenance {
		count = 1
	}
	for n := 0; step.Selection == nil; n++ {
		if n > 40000 || len(step.Probes) != 1 {
			t.Fatal("有限目录未闭合")
		}
		p := step.Probes[0]
		base := strings.TrimSuffix(strings.TrimSuffix(p.Path, ".mdl"), ".mdx")
		variant, e := strconv.Atoi(base[len(base)-1:])
		if e != nil {
			t.Fatal(e)
		}
		exists := strings.HasSuffix(p.Path, ".mdx") && variant < count
		step, e = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: p.ID, Path: p.Path, Present: exists})
		if e != nil {
			t.Fatal(e)
		}
	}
	modelBytes := r11Hex(t, r11ABBAHex)
	res := r12Resources(t, step.Selection.ModelRequests())
	catalog, e := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{UniverseKey: cliff.Key{14, 3}, Resources: res, GroundIDs: step.Selection.RequiredGroundIDs(), SourceKey: cliff.Key{10, 3}, OwnedBytes: uint64(len(modelBytes)) + (4 << 20)})
	if e != nil {
		t.Fatal(e)
	}
	layers, e := special.CompileLayerState(special.LayerInput{Definition: def, Width: uint32(w), Height: uint32(h), Point: func(i uint32) ([7]byte, error) {
		if int(i) >= len(points) {
			return [7]byte{}, errors.New("点越界")
		}
		return points[i], nil
	}, Limits: special.LayerLimits{MaxValidationPoints: 1 << 20, MaxOwnedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	if !withSpecial && (layers.Info().RuntimeCount != 0 || layers.Info().InconsistentCount != 0 || layers.Info().DefinitionKey != def.Info().Key) {
		t.Fatal("方向专用空层态与special定义不同体")
	}
	state, e = cliff.BindTopology(state, cliff.TopologyBindInput{Catalog: catalog, Layers: layers, Snapshot: snapshot, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	s := testScene(w)
	s.DocID = id
	s.ModelState.DocID = id
	s.Models = nil
	s.Objects = nil
	s.Terrain = TerrainSource{Width: uint32(w), Height: uint32(h), Center: origin, Points: points, GroundTiles: r11PaletteWords(palette)}
	s.Textures = nil
	s.Ground = nil
	var bindings []TopologyGroundBinding
	var rows []editdoc.GroundMaterialRule
	all := append(append([]cliff.FourCC(nil), palette...), cliff.FourCC{'L', 'd', 'r', 'o'})
	seen := map[cliff.FourCC]bool{}
	for i, tile := range all {
		if seen[tile] {
			continue
		}
		seen[tile] = true
		g, asset, binding, row := r11Ground(t, tile, i, s.GroundProfile)
		s.Ground = append(s.Ground, g)
		found := false
		for _, old := range s.Textures {
			found = found || old.Key == asset.Key
		}
		if !found {
			s.Textures = append(s.Textures, asset)
		}
		bindings = append(bindings, binding)
		rows = append(rows, row)
	}
	u, e := editdoc.NewMaterialUniverse(editdoc.MaterialUniverseInput{RulesID: id + "规则", SourceKey: [32]byte{11, 44}, Rows: rows, MaxOwnedBytes: 16 << 20})
	if e != nil {
		t.Fatal(e)
	}
	s.Shade.ShadowEnabled = true
	s.Shade.BoundaryEnabled = false
	for row := range s.Shade.LUT {
		color := [4]byte{255, 255, 255, 255}
		// mode2接收器不是乘白；透明白保持纯色中性，几何和draw仍真实保留。
		if row < 2 {
			color[3] = 0
		}
		// 对象RGB查询行2/3保持原白色。
		for i := range s.Shade.LUT[row] {
			s.Shade.LUT[row][i] = color
		}
	}
	s.Environment.LightingEnabled = true
	s.Environment.Terrain = LightingState{Ambient: [3]float32{.25, .25, .25}, Directional: []DirectionalLight{{Direction: [3]float32{.6, -.8, 0}, Diffuse: [3]float32{.5, .5, .5}}}}
	s.Environment.Unit = s.Environment.Terrain
	s.Environment.ShowBlight = true
	s.NativePoints = nativePoints
	s.Cliffs = &CliffSource{ResourceUniverseKey: AssetKey{14, 3}, Key: AssetKey{11, 4}, State: state, Ground: height.Ground(), ColdCatalogBytes: 32 << 20, Profile: DefaultCliffProfile(), RuntimeGround: append([]GroundTexture(nil), s.Ground[:len(palette)]...), TopologyGroundPool: bindings}
	for i := range palette {
		s.Cliffs.RuntimeGroundObjects = append(s.Cliffs.RuntimeGroundObjects, bindings[i].ObjectKey)
	}
	for i, color := range [][4]byte{{224, 80, 32, 255}, {96, 160, 224, 255}} {
		key := AssetKey{byte(100 + i)}
		flags := uint32(14)
		if i == 0 {
			flags = 11
		}
		s.Textures = append(s.Textures, TextureAsset{Key: key, Sampling: SamplingNativeCliff, NativeSamplerFlags: flags, Levels: r10Mips(color, 4)})
		s.Cliffs.Textures = append(s.Cliffs.Textures, CliffTextureBinding{ObjectKey: cliff.TextureObjectKey{byte(50 + i)}, Texture: key, NativeSamplerFlags: flags, SourceKey: LogicalSourceKey{byte(100 + i)}})
	}
	stock := AssetKey{119}
	s.Textures = append(s.Textures, TextureAsset{Key: stock, Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 8, Height: 8, Pixels: bytes.Repeat([]byte{0, 0, 0, 255}, 64)}}})
	s.Cliffs.GroundFallback = &CliffTextureBinding{ObjectKey: cliff.TextureObjectKey{119}, SourceKey: LogicalSourceKey{119}, Texture: stock, NativeSamplerFlags: 0xff000001}
	wet := r5Scene(17, false)
	wet.Water.GroundRules.MaxHeight = 1024
	r5RefreshSource(wet.Water)
	s.WaterResources, e = NewTerrainWaterBinding(*wet.Water)
	if e != nil {
		t.Fatal(e)
	}
	for _, asset := range wet.Textures {
		if asset.Sampling == SamplingNativeWater {
			s.Textures = append(s.Textures, asset)
		}
	}
	s.Water = nil
	key := AssetKey{120}
	s.Textures = append(s.Textures, TextureAsset{Key: key, Sampling: SamplingNativeBlight, NativeSamplerFlags: 14, Levels: r10Mips([4]byte{96, 48, 144, 255}, 4)})
	profile := DefaultBlightProfile(s.GroundProfile)
	bt := BlightTextureBinding{Texture: key, SourceKey: LogicalSourceKey{120}, NativeSamplerFlags: 14}
	resource, e := BlightResourceKey(bt, BlightOrdinary, false, profile)
	if e != nil {
		t.Fatal(e)
	}
	bd, e := blight.CompileDefinition(blight.DefinitionInput{ResourceKey: resource, UVQualityCache: 0})
	if e != nil {
		t.Fatal(e)
	}
	bs, e := blight.CompileLogicalCold(blight.ColdInput{Definition: bd, Ground: snapshot, Surface: state, Limits: blight.Limits{MaxPoints: uint64(w * h), MaxQuads: uint64((w - 1) * (h - 1)), MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
	if e != nil {
		t.Fatal(e)
	}
	s.Blight = &BlightSource{Definition: bd, State: bs, Texture: bt, Outcome: BlightOrdinary, Profile: profile}
	e = doc.BindTerrainRuntime(editdoc.TerrainRuntimeBinding{Water: &editdoc.TerrainWaterBinding{CatalogKey: [32]byte(s.WaterResources.Info().CatalogHash), DefinitionKey: [32]byte(wet.Water.Definitions[0].Key), SourceKey: [32]byte{14, 4}, HeightOffset: wet.Water.Definitions[0].HeightOffset, DeepLevel: wet.Water.Definitions[0].DeepLevel, NativePoints: nativePoints}, DocID: id, Revision: 1, Catalog: catalog, Surface: state, Blight: bs, CliffRules: editdoc.CliffBrushRules{CatalogKey: catalog.Info().Key, Height: height, SourceKey: [32]byte{10, 5}}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24, MaxTraceBytes: 32 << 20}, Materials: u, ScheduleEnabled: true})
	if e != nil {
		t.Fatal(e)
	}
	rt, e := doc.TerrainRuntime(id, doc.State().Revision)
	if e != nil {
		t.Fatal(e)
	}
	s.Cliffs.State = rt.Surface
	s.Blight.State = rt.Blight
	s.TerrainMaterials = &TerrainMaterialState{Universe: u, PaletteKey: rt.Surface.PaletteKey(), GroundIDs: r11PaletteIDs(rt.Surface.GroundIDs()), Bindings: bindings}
	s.Terrain.GroundTiles = r11PaletteWords(rt.Surface.GroundIDs())
	return doc, s, process
}

func R14TestView(revision uint64) ViewState {
	v := R12TestView(revision)
	v.Width, v.Height = 320, 256
	v.View[12], v.View[13] = 0, 0
	v.Projection[0], v.Projection[5] = 1.0/1024, -1.0/1024
	v.NativeCamera.Eye, v.NativeCamera.Target = [3]float32{0, 0, 2048}, [3]float32{}
	return v
}

func r14Open(t *testing.T, s InitialScene) (*Renderer, *fakeResources) {
	t.Helper()
	f := newFakeResources()
	r := newRenderer(f, 1401)
	r.camera = f.ref()
	if err := r.SetView(R14TestView(1)); err != nil {
		t.Fatal(err)
	}
	if err := r.Open(s); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r, f
}

// 公共作者返回的opaque Plan直接过B桥，7B只作为同根净证而非Native重建输入。
func R14TestBridge(t *testing.T, c editdoc.ChangeSet) ChangeSet {
	t.Helper()
	out := R11TestBridge(t, c)
	out.NativePoints = c.Native
	return out
}

func R14TestPrefix(t *testing.T, d *editdoc.Document, target [4]byte) *cliff.CliffPrefixTransition {
	t.Helper()
	rt, err := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if err != nil {
		t.Fatal(err)
	}
	palette, err := d.ReadTerrainCliffPalette(d.State().Revision)
	if err != nil {
		t.Fatal(err)
	}
	var before []cliff.FourCC
	for _, id := range palette.CliffIDs {
		if id == target {
			return nil
		}
		before = append(before, cliff.FourCC(id))
	}
	after := append(append([]cliff.FourCC(nil), before...), cliff.FourCC(target))
	input, err := rt.Catalog.PrefixInput(after)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := cliff.PlanTopologyCatalog(input)
	if err != nil {
		t.Fatal(err)
	}
	var rows []cliff.CliffTypeRow
	for _, req := range plan.RequiredCliffTypes() {
		rows = append(rows, cliff.CliffTypeRow{PaletteIndex: req.PaletteIndex, ID: req.ID, ModelStem: "R11\\Wall", RampStem: "R11\\Ramp", GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: input.Initial.GroundIDs[0]}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileNothing}, TexturePath: "fixture.blp"})
	}
	step, err := cliff.BeginTopologyCatalog(plan, rows)
	if err != nil {
		t.Fatal(err)
	}
	for n := 0; step.Selection == nil; n++ {
		if n > 80000 || len(step.Probes) != 1 {
			t.Fatal("有限Cliff前缀探测未闭")
		}
		probe := step.Probes[0]
		step, err = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: probe.ID, Path: probe.Path, Present: strings.HasSuffix(probe.Path, "0.mdx")})
		if err != nil {
			t.Fatal(err)
		}
	}
	resources := r12Resources(t, step.Selection.ModelRequests())
	compiled, err := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{UniverseKey: input.UniverseKey, Resources: resources, GroundIDs: step.Selection.RequiredGroundIDs(), SourceKey: cliff.Key{10, 3}, OwnedBytes: uint64(len(r11Hex(t, r11ABBAHex))) + (4 << 20)})
	if err != nil {
		t.Fatal(err)
	}
	prefix, err := cliff.CompileCliffPrefix(cliff.CliffPrefixInput{UniverseKey: input.UniverseKey, Before: rt.Catalog, After: compiled, BeforeIDs: before, AfterIDs: after, MaxOwnedBytes: cliff.CatalogBudgetBytes, MaxExportBytes: cliff.CatalogBudgetBytes})
	if err != nil {
		t.Fatal(err)
	}
	return prefix
}

func R14TestFrameInput(r *Renderer) ModelFrameInput {
	in := r4Input(r, r4Times{})
	if r.scene.water != nil {
		phase := r.scene.water.source.Phase
		phase.Types = append([]WaterPhaseState(nil), r.scene.water.lastPhase...)
		in.Water = &phase
	}
	return in
}

func R14TestFresh(t *testing.T, d *editdoc.Document, r *Renderer, source InitialScene, sh FixedShadowState, mo *ModelRecoveryState, cp *CliffRecoveryState, tail []ChangeSet) InitialScene {
	t.Helper()
	out := R11TestFresh(t, d, source, sh, mo, cp, tail)
	rt, err := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if err != nil {
		t.Fatal(err)
	}
	out.NativePoints = rt.NativePoints
	if rt.WaterCreated {
		w := r.scene.water.source
		w.Phase.Types = append([]WaterPhaseState(nil), r.scene.water.lastPhase...)
		out.Water = &w
	} else {
		out.Water = nil
	}
	return out
}

func R14TestWater(t *testing.T, d *editdoc.Document, name string, tool editdoc.BrushTool, world [2]float64, prefix *cliff.CliffPrefixTransition, id [4]byte) editdoc.ChangeSet {
	t.Helper()
	state := d.State()
	rt, err := d.TerrainRuntime(state.DocID, state.Revision)
	if err != nil {
		t.Fatal(err)
	}
	begin := editdoc.BrushBegin{StrokeID: name, Tool: tool, RulesID: state.DocID + "规则", Size: 2, Shape: editdoc.BrushSquare, Water: &editdoc.WaterBrush{CliffID: id}, CliffPrefix: prefix}
	if _, err = d.BeginBrush(r9CPUMeta(d, name+"开始"), begin); err != nil {
		t.Fatal(err)
	}
	meta := r9CPUMeta(d, name+"落笔")
	meta.TerrainOrder = rt.Schedule.Order + 1
	receipt, err := d.StampBrush(meta, editdoc.BrushStamp{StrokeID: name, Sequence: 1, World: world})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = d.EndBrush(r9CPUMeta(d, name+"结束"), editdoc.BrushEnd{StrokeID: name, LastSequence: 1}); err != nil {
		t.Fatal(err)
	}
	return receipt.Change
}

func r14WaterCount(w *waterData) uint32 {
	var out uint32
	if w != nil {
		for _, c := range w.chunks {
			if c != nil {
				for _, g := range c.geometry {
					out += g.count
				}
			}
		}
	}
	return out
}

func TestR14WaterAuthorStagesDormantActivationAndReference(t *testing.T) {
	d, s, _ := R14TestFixture(t)
	r, f := r14Open(t, s)
	R11TestMaintain(t, d, r)
	before, err := r.terrainBudgetIdentity()
	if err != nil {
		t.Fatal(err)
	}
	if before.WaterCreated || before.WaterCatalog != (AssetKey{}) || before.WaterPreparedCatalog == (AssetKey{}) || r.scene.water != nil {
		t.Fatal("潜在资源错误激活首水", before)
	}
	oldNative, oldSurface := r.scene.terrain.native, r.scene.terrain.state
	geometries := f.geometryCalls
	c := R14TestWater(t, d, "首浅水", editdoc.BrushShallow, [2]float64{-512, 0}, nil, [4]byte{'C', 'L', 'd', 'i'})
	i := c.Terrain.Info()
	if c.Revision != c.BaseRevision+1 || c.Terrain.StageCount() != 3 || i.AfterOrder != i.BeforeOrder+3 {
		t.Fatal("三段被压成净差或拆成公开版本", i)
	}
	if err = validateTerrainBatch(c.Terrain, oldSurface, r.scene.blight.source.State, oldNative, AssetKey{14, 3}); err != nil {
		t.Fatal(err)
	}
	first, err := c.Terrain.Stage(0)
	if err != nil {
		t.Fatal(err)
	}
	waterOnly, err := first.NativeAfter().AuthorPoint(8*17 + 4)
	if err != nil || waterOnly != ([7]byte{0, 32, 0, 32, 64, 7, 2}) {
		t.Fatal("首段真实water写不见中间7B", waterOnly, err)
	}
	final, err := c.Terrain.NativeAfter().AuthorPoint(8*17 + 4)
	if err != nil || binary.LittleEndian.Uint16(final[:2]) != 8192 || binary.LittleEndian.Uint16(final[2:4]) != 8192 || final[4]&0x40 == 0 || final[5]&31 != 7 || final[6]&15 != 1 {
		t.Fatal("浅水不等独立非随机点值", final, err)
	}
	change := R14TestBridge(t, c)
	q, err := r.QuoteTerrainApply(change)
	if err != nil || !q.AfterWaterCreated || q.CandidateWaterTypeCount != 1 || q.AfterWaterCatalog != before.WaterPreparedCatalog || q.AfterNativePointsKey != nativePointsKey(c.Terrain.NativeAfter()) || q.RetainedBytes == 0 {
		t.Fatal("首类型候选报价未按AfterCreated", q, err)
	}
	if err = r.Apply(change); err != nil {
		t.Fatal(err)
	}
	if r.scene.water == nil || r14WaterCount(r.scene.water) != 0 || f.geometryCalls != geometries {
		t.Fatal("作者段内私造GPU水或丢Created")
	}
	if flag, e := oldNative.HasWaterFlag(); e != nil || flag || oldSurface.ScheduleInfo().Order != before.Order {
		t.Fatal("旧Native或调度根被改写", e)
	}
	R11TestMaintain(t, d, r)
	if r14WaterCount(r.scene.water) != 16*6 {
		t.Fatal("真实驻留水缓存不是3×3旗产生的16格", r14WaterCount(r.scene.water))
	}
	for _, chunk := range r.scene.water.chunks {
		for _, g := range chunk.geometry {
			if g.count == 0 {
				continue
			}
			body, ok := f.geometry[g.ref]
			if !ok || !g.ref.Valid() || len(body.indices) != int(g.count) {
				t.Fatal("首水quad未到资源owner的Ref", g.ref)
			}
			for _, v := range body.vertices {
				if v.Position[1] != 0 || v.Position[0] < -768 || v.Position[0] > -256 || v.Position[2] < -256 || v.Position[2] > 256 {
					t.Fatal("实际水顶点偏离原PackedXY/静水高", v.Position)
				}
			}
		}
	}
	// 同命令memo只返空delta；即使首Noop有运行事件也不可再次执行ensure/Order。
	replay, err := d.StampBrush(editdoc.Meta{CommandID: "首浅水落笔", ExpectedRevision: c.BaseRevision, TerrainOrder: i.BeforeOrder + 1}, editdoc.BrushStamp{StrokeID: "首浅水", Sequence: 1, World: [2]float64{-512, 0}})
	if err != nil || !replay.Change.Replayed || replay.Change.Terrain != nil || len(replay.Change.Points) != 0 {
		t.Fatal("memo冒新运行事件", err)
	}
}

func TestR14WaterAuthorBudgetIdentityAndCandidateAtomicity(t *testing.T) {
	d, s, _ := R14TestFixture(t)
	r, f := r14Open(t, s)
	R11TestMaintain(t, d, r)
	c := R14TestBridge(t, R14TestWater(t, d, "首深水", editdoc.BrushDeep, [2]float64{512, 0}, nil, [4]byte{'C', 'L', 'd', 'i'}))
	a, b, err := terrainPlanWorkspace(c.TerrainPlan, 0)
	x, y, err1 := terrainPlanWorkspace(c.TerrainPlan, 1)
	activation, err2 := waterActivationBytes(c.TerrainPlan, 1)
	if err != nil || err1 != nil || err2 != nil || a != x || b != y || activation == 0 {
		t.Fatal("外部旧类型数0不能把候选1型漏账", a, b, x, y, activation, err, err1, err2)
	}
	identity, _ := r.terrainBudgetIdentity()
	bad := c
	bad.NativePoints = nil
	bad.Terrain = append([]TerrainPointChange(nil), c.Terrain...)
	bad.Terrain[0].Before[0] ^= 1
	if err = r.Apply(bad); err == nil {
		t.Fatal("非同根净证被接纳")
	}
	after, _ := r.terrainBudgetIdentity()
	if after != identity || r.scene.water != nil {
		t.Fatal("资格失败激活/发布了候选")
	}
	if err = r.Apply(c); err != nil {
		t.Fatal(err)
	}
	maintenance := R14TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
	beforeState, beforeNative, beforeOrder := r.scene.terrain.state, r.scene.terrain.native, r.scene.terrainBoundary
	f.failGeometry = f.geometryCalls + 1
	if err = r.Apply(maintenance); err == nil {
		t.Fatal("真实维护未命中定向资源失败")
	}
	f.failGeometry = 0
	if r.scene.terrain.state != beforeState || r.scene.terrain.native != beforeNative || r.scene.terrainBoundary != beforeOrder || r14WaterCount(r.scene.water) != 0 {
		t.Fatal("资源失败撕裂首水候选")
	}
	if err = r.Apply(maintenance); err != nil {
		t.Fatal("真实已提交维护不可重试", err)
	}
	if r14WaterCount(r.scene.water) == 0 {
		t.Fatal("重试没有实际水缓存")
	}
	var refs []rendering.SceneResourceRef
	for _, chunk := range r.scene.water.chunks {
		for _, g := range chunk.geometry {
			if g.count != 0 {
				refs = append(refs, g.ref)
			}
		}
	}
	if len(refs) == 0 {
		t.Fatal("重试没有真实资源Ref")
	}
}

func TestR14WaterAuthorCliffPrefixCheckpointTailAndFlights(t *testing.T) {
	d, s, _ := R14TestFixture(t)
	r, _ := r14Open(t, s)
	R11TestMaintain(t, d, r)
	held := r6Packet(t, r)
	defer held.Lease.Release()
	oldPush := append([]byte(nil), held.Passes[0].Push...)
	sh, err := r.ExportFixedShadowState()
	if err != nil {
		t.Fatal(err)
	}
	mo, err := r.ExportModelState()
	if err != nil {
		t.Fatal(err)
	}
	cp, err := r.ExportCliffRecoveryState()
	if err != nil {
		t.Fatal(err)
	}
	base := cp.Info()
	if base.WaterCreated || base.NativePointsKey == (AssetKey{}) || base.CliffResourceUniverse != (AssetKey{14, 3}) {
		t.Fatal("干CP缺联合生命周期身份", base)
	}
	id := [4]byte{'C', 'L', 'g', 'r'}
	prefix := R14TestPrefix(t, d, id)
	var tail []ChangeSet
	c := R14TestBridge(t, R14TestWater(t, d, "追加真CliffID首浅水", editdoc.BrushShallow, [2]float64{-512, 0}, prefix, id))
	if err = r.Apply(c); err != nil {
		t.Fatal(err)
	}
	tail = append(tail, c)
	tail = append(tail, R14TestBridge(t, R11TestPlanMaintenance(t, d, r, nil)))
	if err = r.Apply(tail[len(tail)-1]); err != nil {
		t.Fatal(err)
	}
	palette, err := d.ReadTerrainCliffPalette(d.State().Revision)
	if err != nil || len(palette.CliffIDs) != 2 || palette.CliffIDs[0] != ([4]byte{'C', 'L', 'd', 'i'}) || palette.CliffIDs[1] != id {
		t.Fatal("真实作者头没有append完整ID", palette, err)
	}
	if r.scene.terrain.catalog == base.CatalogHash || r.scene.terrain.state.TopologyCatalogKey() != prefix.Info().AfterCatalogKey {
		t.Fatal("实际几何目录仍借旧Cliff前缀")
	}
	input := R14TestFrameInput(r)
	input.Water.Types[0].UpdateSerial = 1
	input.Water.Types[0].Offset = [3]float32{.5, 1, .5}
	input.Water.Types[0].TextureTime = 0
	input.Water.Types[0].TextureIndex = 0
	if err = r.PrepareModelFrame(input); err != nil {
		t.Fatal(err)
	}
	phase := r.scene.water.lastPhase[0]
	undo, err := d.Undo(r9CPUMeta(d, "全干暖撤销"))
	if err != nil {
		t.Fatal(err)
	}
	u := R14TestBridge(t, undo)
	if err = r.Apply(u); err != nil {
		t.Fatal(err)
	}
	tail = append(tail, u)
	m := R14TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
	if err = r.Apply(m); err != nil {
		t.Fatal(err)
	}
	tail = append(tail, m)
	if wet, e := r.scene.terrain.native.HasWaterFlag(); e != nil || wet || r.scene.water == nil || r14WaterCount(r.scene.water) != 0 || !equalWaterPhase(phase, r.scene.water.lastPhase[0]) {
		t.Fatal("暖全干丢Created/phase或留水quad", e)
	}
	palette, err = d.ReadTerrainCliffPalette(d.State().Revision)
	if err != nil || len(palette.CliffIDs) != 2 {
		t.Fatal("Undo错误回收sticky作者头", err)
	}
	fresh := R14TestFresh(t, d, r, s, sh, mo, cp, tail)
	other, _ := r14Open(t, fresh)
	if len(tail) != 4 || nativePointsKey(other.scene.terrain.native) != nativePointsKey(r.scene.terrain.native) || other.scene.terrain.catalog != r.scene.terrain.catalog || r14WaterCount(other.scene.water) != r14WaterCount(r.scene.water) || !equalWaterPhase(other.scene.water.lastPhase[0], phase) || !bytes.Equal(oldPush, held.Passes[0].Push) || cp.Info() != base {
		t.Fatal("旧前缀CP/4尾/旧flight/相位联合恢复断开")
	}
	bad := fresh
	w := *fresh.Water
	w.Definitions = append([]WaterDefinition(nil), w.Definitions...)
	w.Definitions[0].HeightOffset++
	r5RefreshSource(&w)
	bad.Water = &w
	bad.WaterResources, err = NewTerrainWaterBinding(w)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err = prepareTerrainState(bad); err == nil {
		t.Fatal("同Doc旧CP被不同潜在水目录接纳")
	}
	redo, err := d.Redo(r9CPUMeta(d, "暖恢复水重做"))
	if err != nil {
		t.Fatal(err)
	}
	x := R14TestBridge(t, redo)
	if err = other.Apply(x); err != nil {
		t.Fatal(err)
	}
	R11TestMaintain(t, d, other)
	if r14WaterCount(other.scene.water) != 96 || !equalWaterPhase(other.scene.water.lastPhase[0], phase) {
		t.Fatal("全干暖恢复后Redo丢首类型/相位/真实quad")
	}
}

package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 受控冷目录复用R11测试夹具构造；本图全为普通干陆，不提交目录中的prototype崖模型。
// Noise原七字节来自A独立有理推导9fe6b2b8...5053，实际GPU不读取旧R11封存或原111模型。
func R12TestFixture(t *testing.T) (*editdoc.Document, InitialScene, *kkwerand.Process) {
	t.Helper()
	paletteCount, size, withSpecial := 1, 17, false
	override := R12TestExpectedBody(false)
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
	dir := r9CPUWork(t)
	mapPath := filepath.Join(dir, "r11-author.w3x")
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
	id := "R12普通干陆Noise受控合同"
	if maintenance {
		id = "R10真实零净维护"
	}
	rules := editdoc.BrushRules{ID: id + "规则", MinHeight: -1024, MaxHeight: 1024, MaxSlope: 85, SmoothNormal: [2]float32{1, 1}, SmoothReverse: [2]float32{1, 1}}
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
	if e = doc.BindPathingRules(pr); e != nil {
		t.Fatal(e)
	}
	layout, e := cliff.CompileLayout(cliff.GridInput{Width: uint32(w), Height: uint32(h), AuthorOrigin: cliff.Vec2(origin)})
	if e != nil {
		t.Fatal(e)
	}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: id, Revision: 1, SourceSHA: sha256.Sum256(raw)}, View: water.GroundView{Width: uint32(w), Height: uint32(h), Points: points, Deformation: water.GroundDeformationInactive}, Ground: height.Ground()}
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
	cp, e := cliff.PlanTopologyCatalog(cliff.TopologyCatalogInput{Initial: initial, InitialSelection: selection.Selection, Height: height, SourceKey: cliff.Key{10, 2}})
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
	catalog, e := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{Resources: res, GroundIDs: step.Selection.RequiredGroundIDs(), SourceKey: cliff.Key{10, 3}, OwnedBytes: uint64(len(modelBytes)) + (4 << 20)})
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
	s.Cliffs = &CliffSource{Key: AssetKey{11, 4}, State: state, Ground: height.Ground(), ColdCatalogBytes: 32 << 20, Profile: DefaultCliffProfile(), RuntimeGround: append([]GroundTexture(nil), s.Ground[:len(palette)]...), TopologyGroundPool: bindings}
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
	e = doc.BindTerrainRuntime(editdoc.TerrainRuntimeBinding{DocID: id, Revision: 1, Catalog: catalog, Surface: state, Blight: bs, CliffRules: editdoc.CliffBrushRules{CatalogKey: catalog.Info().Key, Height: height, SourceKey: [32]byte{10, 5}}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24, MaxTraceBytes: 32 << 20}, Materials: u, ScheduleEnabled: true})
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

func r12Resources(t *testing.T, requests []cliff.ModelRequest) cliff.Resources {
	t.Helper()
	out := cliff.Resources{}
	sources := map[string]*mdx.TerrainSourceDefinition{}
	for _, m := range requests {
		body := r11ABBAHex
		if strings.Contains(m.RequestedPath, "floor") {
			body = r11FloorMDXHex
		} else if strings.Contains(m.RequestedPath, "LHBA") {
			body = r11LHBAHex
		} else if strings.Contains(m.RequestedPath, "ABHL") {
			body = r11ABHLHex
		}
		source := sources[body]
		if source == nil {
			var e error
			raw := r11Hex(t, body)
			format := mdx.ClassicBinaryMDX
			if len(raw) < 4 || string(raw[:4]) != "MDLX" {
				format = mdx.ClassicTextMDL
			}
			source, e = mdx.CompileTerrainSource(raw, mdx.TerrainSourceOptions{Format: format, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
			if e != nil {
				t.Fatal(e)
			}
			sources[body] = source
		}
		out.Models = append(out.Models, cliff.ModelResource{ID: m.ID, Source: source})
		for _, r := range source.TextureRequirements() {
			out.Textures = append(out.Textures, cliff.TextureBinding{Model: m.ID, TextureID: r.TextureID, Object: cliff.TextureObjectKey{byte(50 + r.TextureID)}})
		}
	}
	return out
}

// 九点字面金值来自原KKWE指令的独立有理推导，不调用产品Noise或随机核。
// 完整原件SHA256：9fe6b2b8f954d62ca7df7ef9f727e1e6c4f7c2689d7ca6c8385d89bf50eb5053。
func R12TestExpectedBody(after bool) []byte {
	out := bytes.Repeat([]byte{0, 32, 0, 32, 0, 7, 2}, 17*17)
	if after {
		for i, raw := range []uint16{7961, 8115, 8294, 7936, 8166, 8038, 8396, 8396, 7987} {
			x, y := 3+i/3, 3+i%3
			binary.LittleEndian.PutUint16(out[(y*17+x)*7:], raw)
		}
	}
	return out
}

func R12TestView(revision uint64) ViewState {
	return ViewState{Revision: revision, Width: 256, Height: 256, Clear: [4]float32{20.0 / 255, 40.0 / 255, 80.0 / 255, 1},
		View:         [16]float32{0: 1, 6: 1, 9: 1, 12: 512, 13: 512, 14: -2048, 15: 1},
		Projection:   [16]float32{0: 1.0 / 512, 5: -1.0 / 512, 10: -1.0 / 4096, 15: 1},
		NativeCamera: mdx.ClassicCamera{Present: true, Eye: [3]float32{-512, -512, 2048}, Target: [3]float32{-512, -512, 0}, Direction: [3]float32{0, 0, -1}}}
}

func R12TestNoise(t *testing.T, d *editdoc.Document, name string) editdoc.ChangeSet {
	t.Helper()
	rt, e := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.BeginBrush(r9CPUMeta(d, name+"开始"), editdoc.BrushBegin{StrokeID: name, Tool: editdoc.BrushTool("noise"), Size: 2, Shape: editdoc.BrushSquare, RulesID: "R12普通干陆Noise受控合同规则"}); e != nil {
		t.Fatal(e)
	}
	meta := r9CPUMeta(d, name+"落笔")
	meta.TerrainOrder = rt.Surface.ScheduleInfo().Order + 1
	receipt, e := d.StampBrush(meta, editdoc.BrushStamp{StrokeID: name, Sequence: 1, World: [2]float64{-512, -512}})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.EndBrush(r9CPUMeta(d, name+"结束"), editdoc.BrushEnd{StrokeID: name, LastSequence: 1}); e != nil {
		t.Fatal(e)
	}
	if receipt.Change.Terrain == nil || receipt.Change.Terrain.Info().RandomDraws != 9 || len(receipt.Change.Points) != 9 || !bytes.Equal(r11AuthorBytes(t, d), R12TestExpectedBody(true)) {
		t.Fatal("真实Noise作者不等原有理九点／九抽参考")
	}
	return receipt.Change
}

func r12CheckDerived(t *testing.T, r *Renderer, body []byte) {
	t.Helper()
	points := make([][7]byte, 17*17)
	for i := range points {
		copy(points[i][:], body[i*7:])
	}
	if !reflect.DeepEqual(r.scene.terrain.source.Points, points) {
		t.Fatal("Renderer完整7B作者不等独立正文")
	}
	for y := 0; y < 17; y++ {
		for x := 0; x < 17; x++ {
			p, e := r.TerrainState().Point(cliff.PointID(y*17 + x))
			if e != nil {
				t.Fatal(e)
			}
			z := float32(binary.LittleEndian.Uint16(points[y*17+x][:2])&16383)*.25 - 2048
			wantPos := [3]float32{float32(-1024 + x*128), float32(-1024 + y*128), z}
			if p.Position != cliff.Vec3(wantPos) {
				t.Fatal("同版ground位置不等独立low14", x, y, p.Position, wantPos)
			}
			n := reference571CE0(points, 17, 17, x, y)
			for a, b := range [3]int{0, 2, 1} {
				if math.Float32bits(p.Normal[a]) != math.Float32bits(n[b]) {
					t.Fatal("normal没有消费完整Noise邻域", x, y, a, p.Normal, n)
				}
			}
		}
	}
}

func r12Open(t *testing.T, s InitialScene) (*Renderer, *fakeResources) {
	t.Helper()
	f := newFakeResources()
	r := newRenderer(f, 1201)
	r.camera = f.ref()
	v := R12TestView(1)
	v.Projection[0], v.Projection[5] = 1.0/2048, -1.0/2048
	if e := r.SetView(v); e != nil {
		t.Fatal(e)
	}
	if e := r.Open(s); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r, f
}

func TestR12NoiseHeightConsumerIndependentReference(t *testing.T) {
	d, s, _ := R12TestFixture(t)
	if s.Terrain.Center != ([2]float32{-1024, -1024}) || s.Water != nil || len(s.Objects) != 0 || s.Cliffs.State.SpecialRuntime().Info().RawCount != 0 {
		t.Fatal("Noise夹具不是独立普通干陆")
	}
	// 本主独立开启合法SavedSHD及非零alpha，公共GPU夹具仍保透明中性输入。
	s.Shade.ShadowEnabled, s.Shade.SavedPresent = true, true
	s.Shade.SavedSHD = bytes.Repeat([]byte{1}, 64*64)
	for i := range s.Shade.LUT[0] {
		s.Shade.LUT[0][i] = [4]byte{96, 96, 96, 128}
	}
	r, resources := r12Open(t, s)
	R11TestMaintain(t, d, r)
	before := append([][7]byte(nil), s.Terrain.Points...)
	old := r6Packet(t, r)
	defer old.Lease.Release()
	checkReceiverDraw := func(packet rendering.SceneFramePacket, ref rendering.SceneResourceRef, count uint32) {
		t.Helper()
		seen := 0
		for _, pass := range packet.Passes {
			for _, run := range pass.Runs {
				if run.Geometry != ref {
					continue
				}
				if run.Pipeline != r.target.pipelines[pipelineKey{shade: true, blend: BlendAlpha}] || run.IndexCount != count || run.InstanceCount != 1 {
					t.Fatal("真实receiver Ref未进入对应shade管线／完整索引Draw", run)
				}
				seen++
			}
		}
		if seen != 1 {
			t.Fatal("该receiver必须在实际packet恰绘一次", ref, seen)
		}
	}
	oldReceiverRef := r.scene.chunks[0].shadeGeometry
	oldReceiver, registered := resources.geometry[oldReceiverRef]
	if !registered || !oldReceiverRef.Valid() || len(oldReceiver.vertices) == 0 || len(oldReceiver.indices) == 0 {
		t.Fatal("基线receiver没有真实登记到资源owner")
	}
	if !r.scene.shade.source.ShadowEnabled || !r.scene.shade.source.SavedPresent || r.scene.shade.runtime[0]&1 == 0 || r.scene.shade.chunkPixels(0, r.scene.terrain.columns)[3] != 128 {
		t.Fatal("本主非零SHD及可见alpha没有进入真实receiver纹理输入")
	}
	for _, vertex := range oldReceiver.vertices {
		if vertex.Position[1] != 0 {
			t.Fatal("独立平面基线receiver高度不是零", vertex.Position)
		}
	}
	checkReceiverDraw(old, oldReceiverRef, uint32(len(oldReceiver.indices)))
	untouched := r.scene.chunks[15].groups[0].geometry
	palette := r.TerrainState().PaletteKey()
	c := R12TestNoise(t, d, "独立Noise")
	delta := R11TestBridge(t, c)
	if delta.TerrainChanges != TerrainChangeHeightLow14 {
		t.Fatal("Noise不是实际low14分型", delta.TerrainChanges)
	}
	if e := r.Apply(delta); e != nil {
		t.Fatal(e)
	}
	if r.TerrainScopeReady() {
		t.Fatal("作者Noise被旧维护冒新画面")
	}
	if e := r.PrepareModelFrame(ModelFrameInput{}); !errors.Is(e, ErrTerrainScopePending) {
		t.Fatal("Noise等待维护必须背压", e)
	}
	R11TestMaintain(t, d, r)
	r12CheckDerived(t, r, R12TestExpectedBody(true))
	if !reflect.DeepEqual(s.Terrain.Points, before) || r.TerrainState().PaletteKey() != palette || r.scene.chunks[15].groups[0].geometry != untouched {
		t.Fatal("局部Noise改变旧输入、palette或未影响块Ref")
	}
	packet := r6Packet(t, r)
	defer packet.Lease.Release()
	receipt := R10TestFrozenReceipt(t, r, packet.Identity)
	if receipt.Identity.Revision != c.Revision || receipt.Identity.RequiredAuthorOrder != c.Terrain.Info().AfterOrder || receipt.Identity.VisibleExecutedThroughOrder < receipt.Identity.RequiredAuthorOrder {
		t.Fatal("新Noise包无真实维护因果", receipt.Identity)
	}
	receiver := r.scene.chunks[0]
	geometry, registered := resources.geometry[receiver.shadeGeometry]
	// registerChunk已把正文交给owner并清除Renderer临时slice，断言真实登记体和Draw。
	if !registered || !receiver.shadeGeometry.Valid() || receiver.shadeGeometry == oldReceiverRef || len(geometry.vertices) == 0 || len(geometry.indices) == 0 || uint32(len(geometry.indices)) != receiver.shadeCount {
		t.Fatal("Noise receiver没有真实新几何／Ref／完整索引")
	}
	for _, index := range geometry.indices {
		if int(index) >= len(geometry.vertices) {
			t.Fatal("Noise receiver真实登记索引越界")
		}
	}
	wantBody := R12TestExpectedBody(true)
	changedVertexSeen := false
	for _, vertex := range geometry.vertices {
		x, y := int(math.Round(float64(vertex.Position[0]+1024)/128)), int(math.Round(float64(vertex.Position[2]+1024)/128))
		if x < 0 || x > 16 || y < 0 || y > 16 || vertex.Position[0] != float32(-1024+x*128) || vertex.Position[2] != float32(-1024+y*128) {
			t.Fatal("receiver登记顶点不在独立原格点", vertex.Position)
		}
		wantZ := float32(binary.LittleEndian.Uint16(wantBody[(y*17+x)*7:])&16383)*.25 - 2048
		if vertex.Position[1] != wantZ {
			t.Fatal("receiver没有消费独立Noise完整low14高度", x, y, vertex.Position[1], wantZ)
		}
		if x == 3 && y == 3 {
			changedVertexSeen = vertex.Position[1] == -57.75
		}
	}
	if !changedVertexSeen {
		t.Fatal("receiver实际登记体缺独立九点中的非零Noise顶点")
	}
	checkReceiverDraw(packet, receiver.shadeGeometry, receiver.shadeCount)
	if !r.scene.shade.source.ShadowEnabled || !r.scene.shade.source.SavedPresent || !bytes.Equal(r.scene.shade.source.SavedSHD, bytes.Repeat([]byte{1}, 64*64)) || r.scene.shade.chunkPixels(0, r.scene.terrain.columns)[3] != 128 {
		t.Fatal("Noise改变了受控完整SHD基底或非零alpha receiver输入")
	}
	for _, vertex := range oldReceiver.vertices {
		if vertex.Position[1] != 0 {
			t.Fatal("新Noise原地覆盖了旧receiver owner正文")
		}
	}
}

func TestR12NoiseScheduledCheckpointTailAndRetry(t *testing.T) {
	d, s, _ := R12TestFixture(t)
	r, f := r12Open(t, s)
	R11TestMaintain(t, d, r)
	old := r6Packet(t, r)
	defer old.Lease.Release()
	oldPush := append([]byte(nil), old.Passes[0].Push...)
	c := R12TestNoise(t, d, "失败恢复Noise")
	if e := r.Apply(R11TestBridge(t, c)); e != nil {
		t.Fatal(e)
	}
	maintenance := R11TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
	before := r.terrainScopeStatus()
	root := r.scene.terrain.state
	f.failGeometry = f.geometryCalls + 1
	if e := r.Apply(maintenance); e == nil {
		t.Fatal("真实资源候选失败门未触发")
	}
	f.failGeometry = 0
	if r.terrainScopeStatus() != before || r.scene.terrain.state != root || !bytes.Equal(r11AuthorBytes(t, d), R12TestExpectedBody(true)) {
		t.Fatal("失败部分安装或回滚作者Noise")
	}
	if e := r.Apply(maintenance); e != nil {
		t.Fatal("同已提交维护必须可完整重试", e)
	}
	sh, e := r.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	mo, e := r.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	cp, e := r.ExportCliffRecoveryState()
	if e != nil {
		t.Fatal(e)
	}
	var tail []ChangeSet
	u, e := d.Undo(r9CPUMeta(d, "撤销Noise"))
	if e != nil {
		t.Fatal(e)
	}
	uDelta := R11TestBridge(t, u)
	tail = append(tail, uDelta)
	if e = r.Apply(uDelta); e != nil {
		t.Fatal(e)
	}
	tail = append(tail, R11TestMaintain(t, d, r))
	if !bytes.Equal(r11AuthorBytes(t, d), R12TestExpectedBody(false)) {
		t.Fatal("Undo没有还原完整独立基线")
	}
	u, e = d.Redo(r9CPUMeta(d, "重做Noise"))
	if e != nil {
		t.Fatal(e)
	}
	uDelta = R11TestBridge(t, u)
	tail = append(tail, uDelta)
	if e = r.Apply(uDelta); e != nil {
		t.Fatal(e)
	}
	tail = append(tail, R11TestMaintain(t, d, r))
	if len(tail) != 4 || !bytes.Equal(oldPush, old.Passes[0].Push) {
		t.Fatal("四尾或旧packet正文被更改")
	}
	fresh := R11TestFresh(t, d, s, sh, mo, cp, tail)
	other, _ := r12Open(t, fresh)
	R11TestMaintain(t, d, other)
	r12CheckDerived(t, other, R12TestExpectedBody(true))
	if other.Status().AppliedRevision != d.State().Revision || !other.TerrainScopeReady() {
		t.Fatal("同Doc恢复没有覆盖当前Noise作者")
	}
}

// 原CreateGeometry入参复制后仍交给真实owner，返回Ref必须实际进入Draw。
// 这里只验普通干陆顶点，不能把未绘制prototype目录当原生cliff像素证明。
func R12TestWatchGeometry(t *testing.T, r *Renderer) func(rendering.SceneFramePacket, bool) {
	t.Helper()
	o := &r11GeometryOwner{resourceOwner: r.resources, records: map[rendering.SceneResourceRef]fakeGeometry{}}
	r.resources = o
	return func(packet rendering.SceneFramePacket, after bool) {
		t.Helper()
		body := R12TestExpectedBody(after)
		points := make([][7]byte, 289)
		for i := range points {
			copy(points[i][:], body[i*7:])
		}
		seen := map[rendering.SceneResourceRef]bool{}
		for _, pass := range packet.Passes {
			for _, packed := range pass.Runs {
				// R86起地表族网格拼进共享页，capture后run是页Ref；按登记虚Ref核正文。
				run := R86TestLogicalRun(t, r, packed)
				g, ok := o.records[run.Geometry]
				if !ok || !packed.Geometry.Valid() || packed.Geometry.Epoch == packedEpoch {
					t.Fatal("Draw没有实际登记几何Ref", packed.Geometry)
				}
				seen[run.Geometry] = true
				for _, at := range g.indices {
					if int(at) >= len(g.vertices) {
						t.Fatal("Draw索引越界")
					}
				}
				for _, v := range g.vertices {
					x, y := int(math.Round(float64(v.Position[0]+1024)/128)), int(math.Round(float64(v.Position[2]+1024)/128))
					if x < 0 || x > 16 || y < 0 || y > 16 {
						t.Fatal("本门出现普通干陆以外顶点", v.Position)
					}
					z := float32(binary.LittleEndian.Uint16(points[y*17+x][:2])&16383)*.25 - 2048
					n := reference571CE0(points, 17, 17, x, y)
					if v.Position != ([3]float32{float32(-1024 + x*128), z, float32(-1024 + y*128)}) {
						t.Fatal("真实GPU几何位置不等独立Noise7B", v.Position, x, y, z)
					}
					for a := range n {
						if math.Float32bits(v.Normal[a]) != math.Float32bits(n[a]) {
							t.Fatal("真实GPU几何normal不等原独立核", x, y, a, v.Normal, n)
						}
					}
				}
			}
		}
		if len(seen) == 0 {
			t.Fatal("实际packet没有普通地表Draw")
		}
		if packet.Identity.Revision != r.Status().AppliedRevision {
			t.Fatal("冻结包不是当前已接纳作者")
		}
	}
}

// 保留一次显式scope未完成探针，不能用旧可绘帧替代新作者维护。
func R12TestPendingPacket(t *testing.T, r *Renderer) {
	t.Helper()
	p, e := r.CaptureSceneFrame(engine.RenderFrame{Width: 256, Height: 256})
	if e != nil || len(p) != 0 {
		t.Fatal("Noise待维护阶段产生了可绘packet", e, len(p))
	}
}

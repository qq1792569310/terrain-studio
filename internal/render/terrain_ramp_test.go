package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"kaijuengine.com/rendering"
	"math"
	"os"
	"path/filepath"
	"reflect"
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

func R11TestFixture(t *testing.T, paletteCount int, override []byte) (*editdoc.Document, InitialScene, *kkwerand.Process) {
	t.Helper()
	return r11SizedFixture(t, paletteCount, override, 17)
}

// 八方向独立作者向量只核方向消费；不叠加主图固定位置的YCx1。
func R11TestDirectionalFixture(t *testing.T, index int) (*editdoc.Document, InitialScene, *kkwerand.Process) {
	t.Helper()
	before, _ := R11TestAuthorCase(t, index)
	return r11Fixture(t, 1, before, 17, false)
}

// 33点受控平面只验规模/预算，不替换真实主图及其独立几何金值。
func r11SizedFixture(t *testing.T, paletteCount int, override []byte, size int) (*editdoc.Document, InitialScene, *kkwerand.Process) {
	t.Helper()
	return r11Fixture(t, paletteCount, override, size, true)
}

func r11Fixture(t *testing.T, paletteCount int, override []byte, size int, withSpecial bool, factory ...func(*testing.T, cliff.FourCC, int, GroundProfile) (GroundTexture, TextureAsset, TopologyGroundBinding, editdoc.GroundMaterialRule)) (*editdoc.Document, InitialScene, *kkwerand.Process) {
	t.Helper()
	groundFactory := r11Ground
	if len(factory) != 0 {
		groundFactory = factory[0]
	}
	maintenance := false
	var native map[string][]byte
	if os.Getenv("TERRAIN_V3_GPU_TEST") == "1" {
		native = r11NativeBodies(t)
	}
	present := func(p string) bool {
		if native != nil {
			return r11NativeModelPresent(native, p)
		}
		return r11ModelPresent(p)
	}
	w, h := size, size
	ids := []string{"CLdi"}
	raw := r11TerrainBytes(t, paletteCount, override)
	header := len(raw) - 7*17*17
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
	id := "R11原槽调度受控合同"
	if maintenance {
		id = "R10真实零净维护"
	}
	rules := editdoc.BrushRules{ID: id + "规则", MinHeight: -512, MaxHeight: 1536, MaxSlope: 60, SmoothNormal: [2]float32{1, 1}, SmoothReverse: [2]float32{1, 1}}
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
	height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{10, 1}})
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
	state, e := cliff.CompileLogicalCold(cliff.ColdInput{Layout: layout, Snapshot: snapshot, Selection: selection.Selection, Resources: r11Resources(t, selection.Selection.ModelRequests()), Limits: limits})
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
		if native != nil {
			exists = present(p.Path)
		}
		step, e = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: p.ID, Path: p.Path, Present: exists})
		if e != nil {
			t.Fatal(e)
		}
	}
	modelBytes := r11Hex(t, r11ABBAHex)
	res := r11Resources(t, step.Selection.ModelRequests())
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
		g, asset, binding, row := groundFactory(t, tile, i, s.GroundProfile)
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
	s.Environment.Terrain = LightingState{Ambient: [3]float32{1, 1, 1}}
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
	wet := r5Scene(17, false)
	s.Water = wet.Water
	s.Water.GroundRules.MaxHeight = 1536
	s.Water.Definitions[0].DepthRGBA = [4][4]byte{{255, 255, 255, 255}, {255, 255, 255, 255}, {255, 255, 255, 255}, {255, 255, 255, 255}}
	r5RefreshSource(s.Water)
	for _, asset := range wet.Textures {
		if asset.Sampling == SamplingNativeWater {
			s.Textures = append(s.Textures, asset)
		}
	}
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

func TestR11TerrainRampGeometryAndRawFPublication(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprint("native0-", native), func(t *testing.T) {
			d, s, _ := R11TestFixture(t, 1, nil)
			sourceBefore := append([][7]byte(nil), s.Terrain.Points...)
			r, f := r11Open(t, s)
			R11TestMaintain(t, d, r)
			before := r6Packet(t, r)
			defer before.Lease.Release()
			r11CheckUploadedMain(t, r, f, false)
			c := R11TestRamp(t, d, "真实三点", editdoc.RampKeep, native, false)
			i := c.Terrain.Info()
			calls := f.geometryCalls
			if e := r.Apply(R11TestBridge(t, c)); e != nil {
				t.Fatal(e)
			}
			if r.TerrainScopeReady() || f.geometryCalls != calls || r.Status().TerrainScope.RequiredAuthorOrder != i.AfterOrder {
				t.Fatal("作者提前登记GPU或借旧维护覆盖")
			}
			if !native && !bytes.Equal(r11AuthorBytes(t, d), r11Hex(t, r11Members.Keep)) {
				t.Fatal("keep全289作者偏离独立原体")
			}
			R11TestMaintain(t, d, r)
			packet := r6Packet(t, r)
			defer packet.Lease.Release()
			r11CheckUploadedMain(t, r, f, true)
			if !reflect.DeepEqual(sourceBefore, s.Terrain.Points) {
				t.Fatal("Renderer穿透修改Open借入的C作者正文")
			}
			if native {
				author := r11AuthorBytes(t, d)
				for _, id := range []cliff.PointID{71, 72, 73} {
					p, e := r.TerrainState().Point(id)
					// 55EDC0(0)先写作者低F；5804E0再按真实CLdi的Ldrt首项写display高0。
					if e != nil || author[int(id)*7+4]&15 != 15 || p.Display.AuthorGroundIndex != 15 || p.Display.Code != 0 || p.Display.RuntimeGroundIndex != 0 || p.Display.UsesStock0 || p.Display.GroundID != (cliff.FourCC{'L', 'd', 'r', 't'}) || !p.Display.HasAllocation || p.Display.AllocatedRuntimeGroundIndex != 0 {
						t.Fatal("native0作者低F与CLdi最终display覆盖不同", id, p, e)
					}
				}
			}
			if len(before.Passes[0].Push) == 0 || packet.Identity.Token == before.Identity.Token {
				t.Fatal("未冻结独立新包")
			}
		})
	}
	t.Run("NOTH和NOTR只由受信RampPlan开放bit80", func(t *testing.T) {
		d, in, _ := R11TestFixture(t, 1, nil)
		r, _ := r11Open(t, in)
		R11TestMaintain(t, d, r)
		for j, kind := range []editdoc.RampMaterialKind{editdoc.RampNothing, editdoc.RampUnnothing} {
			c := R11TestRamp(t, d, fmt.Sprintf("隐藏位%d", j), kind, false, false)
			if c.Terrain == nil || !c.Terrain.Info().Ramp || actualTerrainKind(R11TestBridge(t, c).Terrain)&TerrainChangeGroundMaterial == 0 {
				t.Fatal("真实隐藏位净证未归入ground material")
			}
			if e := r.Apply(R11TestBridge(t, c)); e != nil {
				t.Fatal("opaque ramp Plan合法bit80被旧门误拒", e)
			}
			R11TestMaintain(t, d, r)
			for _, at := range []int{71, 72, 73} {
				if (r.scene.terrain.source.Points[at][4]&0x80 != 0) != (j == 0) || r.scene.terrain.source.Points[at][4]&0x40 != in.Terrain.Points[at][4]&0x40 {
					t.Fatal("NOTH/NOTR未保原water位", at)
				}
			}
		}
	})
	// 精确F0过滤与FF保留由独立packed字节门判，不由颜色或missing纹理替换。
	s := testScene(3)
	p := s.Terrain.Points[0]
	a := p
	a[4] |= 0x10
	if actualTerrainKind([]TerrainPointChange{{Before: p, After: a}}) != TerrainChangeRamp {
		t.Fatal("ramp位缺独立净证分型")
	}
}

func TestR11TerrainPaletteAppendResourcesAndPureChange(t *testing.T) {
	t.Run("维护真实扩头可由自身执行覆盖", r11MaintenanceDisplayHeaderConsumer)
	body := R11TestPurePaletteBody(t)
	d, s, _ := R11TestFixture(t, 15, body)
	r, f := r11Open(t, s)
	R11TestMaintain(t, d, r)
	held := r6Packet(t, r)
	defer held.Lease.Release()
	before := r.scene.terrain.state
	refs := append([]terrainChunk(nil), r.scene.chunks...)
	calls := f.geometryCalls
	raw := r11AuthorBytes(t, d)
	c := R11TestRamp(t, d, "纯表第16项", editdoc.RampGround, false, false)
	if len(c.Points) != 0 || !c.Terrain.Info().AuthorChanged || c.Revision != c.BaseRevision+1 || len(c.Terrain.PaletteDelta().Appended) != 1 {
		t.Fatal("纯append必须独立作者版本且没有伪点净证", c.Terrain.Info())
	}
	if e := r.Apply(R11TestBridge(t, c)); e != nil {
		t.Fatal(e)
	}
	if f.geometryCalls != calls || !reflect.DeepEqual(refs, r.scene.chunks) || !bytes.Equal(raw, r11AuthorBytes(t, d)) {
		t.Fatal("纯palette提前重绑远处旧stock缓存")
	}
	R11TestMaintain(t, d, r)
	if f.geometryCalls != calls || !reflect.DeepEqual(refs, r.scene.chunks) || !r.TerrainScopeReady() {
		t.Fatal("无真实dirty的维护冒全图重建")
	}
	if len(r.scene.terrainMaterials.state.GroundIDs) != 16 || r.scene.terrainMaterials.state.GroundIDs[15] != ([4]byte{'L', 'd', 'r', 'o'}) || before.PaletteKey() == r.TerrainState().PaletteKey() {
		t.Fatal("完整同表第15索引/新身份未接纳")
	}
	oldCell, e := r.TerrainState().GroundCell(cliff.CellID(12*16 + 8))
	if e != nil || len(oldCell.Layers) == 0 || !oldCell.Layers[0].UsesStock0 || oldCell.Layers[0].PackedMaterialByte != 0xff {
		t.Fatal("旧远F被新N重新解释", oldCell, e)
	}
	var oldStockRef rendering.SceneResourceRef
	for _, g := range r.scene.chunks[14].groups {
		if g.texture == s.Cliffs.GroundFallback.Texture && g.geometry.Valid() {
			oldStockRef = g.geometry
		}
	}
	if !oldStockRef.Valid() {
		t.Fatal("短表FF没有实际登记stock0 geometry Ref")
	}
	rt, e := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if e != nil {
		t.Fatal(e)
	}
	meta := r9CPUMeta(d, "真实远dirty")
	meta.TerrainOrder = rt.Surface.ScheduleInfo().Order + 1
	height, e := d.Apply(meta, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{9, 13, 9, 13}, DeltaRaw: 4}}})
	if e != nil {
		t.Fatal(e)
	}
	if e = r.Apply(R11TestBridge(t, height)); e != nil {
		t.Fatal(e)
	}
	R11TestMaintain(t, d, r)
	stillOld, e := r.TerrainState().GroundCell(cliff.CellID(12*16 + 8))
	if e != nil || !reflect.DeepEqual(stillOld, oldCell) {
		t.Fatal("原bit1只更新位置法线，不应重解旧stock材质", stillOld, e)
	}
	// 原bit4/8000才重造材质；目标格首角改偶数variation，直接覆盖合法0F误成F0的回归。
	material := R11TestRebuildRemoteMaterial(t, d, "远F真实材质重造")
	if e = r.Apply(R11TestBridge(t, material)); e != nil {
		t.Fatal(e)
	}
	maintained := R11TestMaintain(t, d, r)
	if ref := R11TestRemoteMaterialRef(t, r, maintained); ref == oldStockRef {
		t.Fatal("真实entry15重造仍复用旧stock geometry Ref")
	}
	undo, e := d.Undo(r9CPUMeta(d, "撤真实远dirty"))
	if e != nil {
		t.Fatal(e)
	}
	if e = r.Apply(R11TestBridge(t, undo)); e != nil {
		t.Fatal(e)
	}
	if len(r.scene.terrainMaterials.state.GroundIDs) != 16 {
		t.Fatal("Undo逆删sticky作者表")
	}
	for _, mutate := range []func(*InitialScene){func(v *InitialScene) {
		m := *v.TerrainMaterials
		m.Bindings = append([]TopologyGroundBinding(nil), m.Bindings...)
		m.Bindings[0].SourceKey[0] ^= 1
		v.TerrainMaterials = &m
	}, func(v *InitialScene) { m := *v.TerrainMaterials; m.PaletteKey[0] ^= 1; v.TerrainMaterials = &m }} {
		v := s
		mutate(&v)
		if _, e := prepareTerrainMaterials(v, s.Cliffs.State); e == nil {
			t.Fatal("不完整来源或假palette授信被接受")
		}
	}
}

// 冻结WPM是完整文件；公开ReadPathing只返回selector3的Cells正文。
func r11ReferenceWPMCells(t *testing.T, encoded string) []byte {
	t.Helper()
	raw := r11Hex(t, encoded)
	if len(raw) != 16+64*64 || string(raw[:4]) != "MP3W" || binary.LittleEndian.Uint32(raw[4:]) != 0 || binary.LittleEndian.Uint32(raw[8:]) != 64 || binary.LittleEndian.Uint32(raw[12:]) != 64 {
		t.Fatal("冻结WPM完整头、版本、64x64或长度不同")
	}
	return raw[16:]
}

// 合法纹理作者只把目标格首角212的同表entry15 variation由7改0；高度点230保持。
func R11TestRebuildRemoteMaterial(t *testing.T, d *editdoc.Document, name string) editdoc.ChangeSet {
	t.Helper()
	st := d.State()
	rt, e := d.TerrainRuntime(st.DocID, st.Revision)
	if e != nil {
		t.Fatal(e)
	}
	ids := rt.Surface.GroundIDs()
	if len(ids) != 16 || ids[15] != (cliff.FourCC{'L', 'd', 'r', 'o'}) {
		t.Fatal("真实材质重造必须绑定已追加的同表entry15")
	}
	begin := editdoc.BrushBegin{StrokeID: name, Tool: editdoc.BrushTexture, Size: 1, Shape: editdoc.BrushCircle, RulesID: st.DocID + "规则", Texture: &editdoc.TextureBrush{GroundID: [4]byte(ids[15]), Variation: 0}}
	if _, e = d.BeginBrush(r9CPUMeta(d, name+"开始"), begin); e != nil {
		t.Fatal(e)
	}
	meta := r9CPUMeta(d, name+"落笔")
	meta.TerrainOrder = rt.Surface.ScheduleInfo().Order + 1
	stamp, e := d.StampBrush(meta, editdoc.BrushStamp{StrokeID: name, Sequence: 1, World: [2]float64{8 * 128, 12 * 128}})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.EndBrush(r9CPUMeta(d, name+"结束"), editdoc.BrushEnd{StrokeID: name, LastSequence: 1}); e != nil {
		t.Fatal(e)
	}
	if len(stamp.Change.Points) != 1 {
		t.Fatal("远材质作者不是单点实际净变", stamp.Change.Points)
	}
	p := stamp.Change.Points[0]
	want := p.Before
	want[5] &= 0xe0
	if p.X != 8 || p.Y != 12 || p.Before[4]&15 != 15 || p.Before[5]&31 != 7 || p.After != want {
		t.Fatal("远材质作者混入索引、高度或其他作者写集", p)
	}
	return stamp.Change
}

// CPU与唯一GPU共同核真实8000、独立mask0/正常tag0F及同表Ldro绑定，不从截图填期望。
func R11TestRemoteMaterialRef(t *testing.T, r *Renderer, maintained ChangeSet) rendering.SceneResourceRef {
	t.Helper()
	rebuilt := false
	for _, id := range maintained.TerrainPlan.SchedulePatch().Rebuilt {
		rebuilt = rebuilt || id == cliff.ChunkID(14)
	}
	if !rebuilt {
		t.Fatal("同表variation净变没有触发远块真实8000重建")
	}
	cell, e := r.TerrainState().GroundCell(cliff.CellID(12*16 + 8))
	ldro := [4]byte{'L', 'd', 'r', 'o'}
	if e != nil || len(cell.Layers) == 0 || cell.Layers[0].UsesStock0 || cell.Layers[0].RuntimeGroundIndex != 15 || cell.Layers[0].PackedMaterialByte != 0x0f || cell.Layers[0].CornerMask != 0 || cell.Layers[0].Variation != 0 || [4]byte(cell.Layers[0].GroundID) != ldro {
		t.Fatal("真实执行重建未消费entry15/tag0F/独立mask0", cell, e)
	}
	if len(r.scene.terrainMaterials.state.GroundIDs) != 16 || r.scene.terrainMaterials.state.GroundIDs[15] != ldro {
		t.Fatal("材质Ref不属于当前完整同表entry15")
	}
	binding, ok := r.scene.terrainMaterials.bindings[ldro]
	if !ok || binding.Ground.TileID != binary.LittleEndian.Uint32(ldro[:]) {
		t.Fatal("真实Ldro来源绑定缺失")
	}
	for _, g := range r.scene.chunks[14].groups {
		if g.texture == binding.Ground.Texture && g.geometry.Valid() {
			return g.geometry
		}
	}
	t.Fatal("合法tag0F/mask0的entry15没有实际登记并绑定真实Ldro geometry Ref")
	return rendering.SceneResourceRef{}
}

func TestR11TerrainRampFailureAtomicityAndFlights(t *testing.T) {
	for _, late := range []bool{false, true} {
		t.Run(fmt.Sprint("晚绑定-", late), func(t *testing.T) {
			d, s, _ := R11TestFixture(t, 1, nil)
			f := &r6FailureResources{fakeResources: newFakeResources()}
			r := newRenderer(f, 1111)
			r.camera = f.ref()
			if e := r.SetView(R11TestView(t, 1, 1280, 780, false)); e != nil {
				t.Fatal(e)
			}
			if e := r.Open(s); e != nil {
				t.Fatal(e)
			}
			defer r.Close()
			R11TestMaintain(t, d, r)
			held := r6Packet(t, r)
			defer held.Lease.Release()
			push := append([]byte(nil), held.Passes[0].Push...)
			c := R11TestRamp(t, d, "原作者先提交", editdoc.RampGround, false, false)
			if e := r.Apply(R11TestBridge(t, c)); e != nil {
				t.Fatal(e)
			}
			m := R11TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
			state, boundary := r.scene.terrain.state, r.scene.terrainBoundary
			materials, water, extra := r.scene.terrainMaterials, r.scene.water.chunks, r.scene.blight.source.State
			chunks := append([]terrainChunk(nil), r.scene.chunks...)
			if late {
				r.target.bindings = make(map[bindingKey]rendering.SceneResourceRef)
			}
			f.armed = true
			f.failBinding = late
			if e := r.Apply(m); e == nil {
				t.Fatal("真实维护候选未触发定向失败")
			}
			if r.scene.terrain.state != state || r.scene.terrainBoundary != boundary || r.scene.terrainMaterials != materials || r.scene.blight.source.State != extra || !reflect.DeepEqual(water, r.scene.water.chunks) || !reflect.DeepEqual(chunks, r.scene.chunks) || !bytes.Equal(push, held.Passes[0].Push) {
				t.Fatal("失败撕裂已接纳作者/执行/资源/旧lease")
			}
			for _, ref := range f.allocated {
				if _, ok := f.retired[ref]; !ok {
					t.Fatal("私候选漏退休", ref)
				}
			}
			f.armed = false
			if e := r.Apply(m); e != nil {
				t.Fatal("原已提交维护应完整重试", e)
			}
			if !r.TerrainScopeReady() || r.scene.terrainBoundary.order != m.TerrainPlan.Info().AfterOrder || !bytes.Equal(push, held.Passes[0].Push) {
				t.Fatal("重试丢作者或借用/改写旧包")
			}
		})
	}
}

func TestR11TerrainRampCheckpointPaletteAndScheduleTail(t *testing.T) {
	d, s, _ := R11TestFixture(t, 1, nil)
	r, _ := r11Open(t, s)
	R11TestMaintain(t, d, r)
	p := r6Packet(t, r)
	p.Lease.Release()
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
	base := cp.Info()
	var checkpointWater bytes.Buffer
	for _, c := range cp.waterBody {
		waterRecoveryBytes(&checkpointWater, c)
	}
	quoteBefore, e := r.QuoteTerrainRecovery()
	if e != nil {
		t.Fatal(e)
	}
	if quoteBefore.RecoveryPeakBytes <= quoteBefore.RecoveryRetainedBytes {
		t.Fatal("三CP报价缺新owner/完整性阶段")
	}
	var tail []ChangeSet
	for i := 0; i < 2; i++ {
		kind := editdoc.RampGround
		if i == 1 {
			kind = editdoc.RampKeep
		}
		c := R11TestBridge(t, R11TestRamp(t, d, fmt.Sprintf("四尾作者%d", i), kind, false, i == 1))
		if e = r.Apply(c); e != nil {
			t.Fatal(e)
		}
		tail = append(tail, c)
		tail = append(tail, R11TestMaintain(t, d, r))
	}
	warmQuote, e := r.QuoteTerrainRecovery()
	if e != nil {
		t.Fatal(e)
	}
	frame := r.modelFrame
	r.modelFrame = nil
	withoutFrame, e := r.QuoteTerrainRecovery()
	r.modelFrame = frame
	if e != nil || warmQuote.TerrainOwnedBytes <= withoutFrame.TerrainOwnedBytes {
		t.Fatal("旧准备帧仍借water/地形目录却提前退账", e)
	}
	if warmQuote.Identity.Order != tail[3].TerrainPlan.Info().AfterOrder || warmQuote.Identity.Order <= quoteBefore.Identity.Order {
		t.Fatal("暖报价借旧owner/order")
	}
	// 旧CP仍独立持退休页；union不能只按AfterOwned猜，也不能按引用数重算共享页。
	current := editdoc.TerrainBudgetRoot{Surface: r.scene.terrain.state, Blight: r.scene.blight.source.State}
	only, e := editdoc.TerrainRootsOwnedBytes([]editdoc.TerrainBudgetRoot{current})
	if e != nil {
		t.Fatal(e)
	}
	both, e := editdoc.TerrainRootsOwnedBytes([]editdoc.TerrainBudgetRoot{current, {Surface: cp.state, Blight: cp.blight.State}})
	if e != nil || both <= only {
		t.Fatal("旧CP退休页/旧根小头未计", only, both, e)
	}
	dup, e := editdoc.TerrainRootsOwnedBytes([]editdoc.TerrainBudgetRoot{current, current})
	if e != nil || dup != only {
		t.Fatal("同根重复引用被重复收费", only, dup, e)
	}
	fresh := R11TestFresh(t, d, s, sh, mo, cp, tail)
	bare := fresh
	bare.CliffRecovery, bare.FixedShadowState, bare.ModelRecovery = nil, nil, nil
	bare.PendingCliffChanges, bare.PendingShadowChanges = nil, nil
	if _, e = prepareBlightState(bare, r.TerrainState(), r.scene.terrain.groundDefinition); e == nil {
		t.Fatal("暖LogicalCold来源缺CP时不得重置为冷空荒芜")
	}
	rr, _ := r11Open(t, fresh)
	if rr.scene.terrainBoundary != r.scene.terrainBoundary || rr.TerrainState().Info() != r.TerrainState().Info() || !reflect.DeepEqual(rr.scene.terrainMaterials.state.GroundIDs, r.scene.terrainMaterials.state.GroundIDs) || rr.Status().CliffUpdate.ReplayCount != 4 {
		t.Fatal("三CP没有同体恢复palette/执行调度及四尾")
	}
	for i, c := range r.scene.water.chunks {
		var a, b bytes.Buffer
		waterRecoveryBytes(&a, c)
		waterRecoveryBytes(&b, rr.scene.water.chunks[i])
		if !bytes.Equal(a.Bytes(), b.Bytes()) {
			t.Fatal("恢复重冷水缓存", i)
		}
	}
	if cp.Info() != base || cp.materials.PaletteKey == r.scene.terrainMaterials.state.PaletteKey || len(cp.materials.GroundIDs) != 1 {
		t.Fatal("恢复消耗/改写原CP表")
	}
	var stillWater bytes.Buffer
	for _, c := range cp.waterBody {
		waterRecoveryBytes(&stillWater, c)
	}
	if !bytes.Equal(checkpointWater.Bytes(), stillWater.Bytes()) {
		t.Fatal("暖恢复/报价改写原CP water正文")
	}
	for _, badTail := range [][]ChangeSet{tail[1:], append(append([]ChangeSet(nil), tail...), tail[3]), {tail[1], tail[0], tail[2], tail[3]}} {
		bad := fresh
		bad.PendingCliffChanges = badTail
		bad.PendingShadowChanges = badTail
		if _, _, _, e = prepareTerrainState(bad); e == nil {
			t.Fatal("漏尾/超四尾/换序被CP接受")
		}
	}
	bad := *cp
	bad.terrainBoundary.coverage[0] ^= 1
	bad.info.Integrity = cliffRecoveryIntegrity(&bad)
	if _, e = TerrainCheckpointOrder(&sh, mo, &bad); e == nil {
		t.Fatal("同rev不同coverage的三CP被接受")
	}
}

func R11TestFresh(t *testing.T, d *editdoc.Document, s InitialScene, sh FixedShadowState, mo *ModelRecoveryState, cp *CliffRecoveryState, tail []ChangeSet) InitialScene {
	t.Helper()
	rt, e := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if e != nil {
		t.Fatal(e)
	}
	v, e := d.ReadTerrain(d.State().Revision, [4]int{0, 0, 16, 16})
	if e != nil {
		t.Fatal(e)
	}
	fresh := s
	fresh.Revision = d.State().Revision
	fresh.Terrain = s.Terrain
	fresh.Terrain.Points = v.Points
	fresh.Terrain.GroundTiles = r11PaletteWords(rt.Surface.GroundIDs())
	cl := *s.Cliffs
	cl.State = rt.Surface
	fresh.Cliffs = &cl
	bs := *s.Blight
	bs.State = rt.Blight
	fresh.Blight = &bs
	m := *s.TerrainMaterials
	m.PaletteKey = rt.Surface.PaletteKey()
	m.GroundIDs = r11PaletteIDs(rt.Surface.GroundIDs())
	fresh.TerrainMaterials = &m
	fresh.FixedShadowState = &sh
	fresh.ModelRecovery = mo
	fresh.CliffRecovery = cp
	fresh.PendingCliffChanges = tail
	fresh.PendingShadowChanges = tail
	return fresh
}

// 只为下述平地两层夹具声明独立反馈：无水坡特殊贡献、两ground均许可；不是Doc实际WPM证明。
func r21HeaderPathingReference(t *testing.T, points [][7]byte, width, height uint32) cliff.SchedulePathingConsumer {
	t.Helper()
	if width < 2 || height < 2 || uint64(len(points)) != uint64(width)*uint64(height) {
		t.Fatal("表头参考consumer的声明点数量／尺寸不符")
	}
	w, h := int(width-1)*4, int(height-1)*4
	cells := make([]byte, w*h)
	flags := func(x, y int, read func(uint32) ([7]byte, error)) (byte, error) {
		tx, ty := x/4, y/4
		lo, hi := byte(15), byte(0)
		for _, offset := range [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
			point, err := read(uint32((ty+offset[1])*int(width) + tx + offset[0]))
			if err != nil {
				return 0, err
			}
			if binary.LittleEndian.Uint16(point[:2])&0x3fff != 8192 || point[4]&0xf0 != 0 {
				return 0, fmt.Errorf("表头参考consumer超出声明的平面／无水坡荒芜输入")
			}
			lo, hi = min(lo, point[6]&15), max(hi, point[6]&15)
		}
		if lo != hi {
			return 5, nil
		}
		return 0, nil
	}
	// 初值取本夹具声明的cold点，不从运行中的层0或末尾Stage回填。
	readCold := func(id uint32) ([7]byte, error) {
		if uint64(id) >= uint64(len(points)) {
			return [7]byte{}, fmt.Errorf("表头参考cold点越界")
		}
		return points[id], nil
	}
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			value, err := flags(x, y, readCold)
			if err != nil {
				t.Fatal(err)
			}
			cells[y*w+x] = value
		}
	}
	return func(step cliff.ScheduleExecution) (cliff.SchedulePathingResult, error) {
		if step.Kind != cliff.SchedulePathing || step.Surface == nil || step.Surface.Layout().Info().Width != width || step.Surface.Layout().Info().Height != height {
			return cliff.SchedulePathingResult{}, fmt.Errorf("表头参考consumer的Stage／布局不符")
		}
		layout := step.Surface.Layout().Info()
		if uint64(step.Chunk) >= uint64(layout.ChunkWidth)*uint64(layout.ChunkHeight) {
			return cliff.SchedulePathingResult{}, fmt.Errorf("表头参考consumer的chunk越界")
		}
		cx, cy := int(step.Chunk)%int(layout.ChunkWidth), int(step.Chunk)/int(layout.ChunkWidth)
		readStage := func(id uint32) ([7]byte, error) {
			return step.Surface.ProjectAuthorPoint(cliff.PointID(id), [7]byte{255, 63, 0, 0, 0xf0, 0, 15})
		}
		var result cliff.SchedulePathingResult
		for x := cx * 16; x < min(w, cx*16+16); x++ {
			for y := cy * 16; y < min(h, cy*16+16); y++ {
				value, err := flags(x, y, readStage)
				if err != nil {
					return cliff.SchedulePathingResult{}, err
				}
				result.Selector1Changed = result.Selector1Changed || cells[y*w+x] != value
				cells[y*w+x] = value
				result.VisitedCells++
			}
		}
		return result, nil
	}
}

// 此子例只用公开纯核构造合法维护State，再核B完整表和帧边界消费；不伪造Doc opaque Plan。
func r11MaintenanceDisplayHeaderConsumer(t *testing.T) {
	t.Helper()
	const doc = "R11维护扩头消费"
	points := make([][7]byte, 289)
	for i := range points {
		binary.LittleEndian.PutUint16(points[i][:], 8192)
		binary.LittleEndian.PutUint16(points[i][2:], 8192)
		points[i][5] = 11
		points[i][6] = 0xf2
	}
	layout, e := cliff.CompileLayout(cliff.GridInput{Width: 17, Height: 17})
	if e != nil {
		t.Fatal(e)
	}
	height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{11, 71}})
	if e != nil {
		t.Fatal(e)
	}
	snap := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: doc, Revision: 1, SourceSHA: cliff.Key{11, 72}}, View: water.GroundView{Width: 17, Height: 17, Points: points, Deformation: water.GroundDeformationInactive}, Ground: height.Ground()}
	limits := cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
	ldrt, lgrs := cliff.FourCC{'L', 'd', 'r', 't'}, cliff.FourCC{'L', 'g', 'r', 's'}
	row := cliff.CliffTypeRow{PaletteIndex: 0, ID: cliff.FourCC{'C', 'L', 'd', 'i'}, ModelStem: "R11\\Wall", RampStem: "R11\\Ramp", GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: lgrs}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileNothing}}
	input := cliff.SelectionInput{Layout: layout, Snapshot: snap, GroundIDs: []cliff.FourCC{ldrt}, CliffIDs: []cliff.FourCC{row.ID}, Profile: cliff.KKWEEditorPreviewProfile(), Limits: limits}
	sel, e := cliff.PlanLogicalSelection(input)
	if e != nil {
		t.Fatal(e)
	}
	chosen, e := cliff.BeginSelection(sel, []cliff.CliffTypeRow{row})
	if e != nil || chosen.Selection == nil {
		t.Fatal("平地不应有当前模型请求", e)
	}
	cold, e := cliff.CompileLogicalCold(cliff.ColdInput{Layout: layout, Snapshot: snap, Selection: chosen.Selection, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	plan, e := cliff.PlanTopologyCatalog(cliff.TopologyCatalogInput{Initial: input, InitialSelection: chosen.Selection, Height: height, SourceKey: cliff.Key{11, 73}})
	if e != nil {
		t.Fatal(e)
	}
	cs, e := cliff.BeginTopologyCatalog(plan, []cliff.CliffTypeRow{row})
	if e != nil {
		t.Fatal(e)
	}
	for cs.Selection == nil {
		p := cs.Probes[0]
		cs, e = cliff.AdvanceTopologyCatalog(cs.Cursor, cliff.ModelPresence{ProbeID: p.ID, Path: p.Path, Present: r11ModelPresent(p.Path)})
		if e != nil {
			t.Fatal(e)
		}
	}
	cat, e := cliff.CompileTopologyCatalog(cs.Selection, cliff.TopologyCatalogResources{Resources: r11Resources(t, cs.Selection.ModelRequests()), GroundIDs: cs.Selection.RequiredGroundIDs(), SourceKey: cliff.Key{11, 74}, OwnedBytes: 4 << 20})
	if e != nil {
		t.Fatal(e)
	}
	layers, e := special.CompileLayerState(special.LayerInput{Width: 17, Height: 17, Point: func(i uint32) ([7]byte, error) { return points[i], nil }, Limits: special.LayerLimits{MaxValidationPoints: 1 << 20, MaxOwnedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	cold, e = cliff.BindTopology(cold, cliff.TopologyBindInput{Catalog: cat, Layers: layers, Snapshot: snap, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	cold, e = cliff.ColdSchedule(cold, limits)
	if e != nil {
		t.Fatal(e)
	}
	pathingReference := r21HeaderPathingReference(t, points, 17, 17)
	before, after := points[144], points[144]
	after[6] = after[6]&0xf0 | 3
	snapshot := snap
	snapshot.View.Patch = map[uint32][7]byte{144: after}
	lp, e := special.PreserveLayers(layers, special.LayerUpdate{Changes: []special.LayerChange{{Index: 144, Before: before, After: after}}, Point: func(i uint32) ([7]byte, error) {
		if i == 144 {
			return after, nil
		}
		return points[i], nil
	}, Limits: special.LayerLimits{MaxValidationPoints: 1 << 20, MaxOwnedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	next := snap.Stamp
	next.Revision = 2
	author, _, e := cliff.PrepareAuthor(cold, cliff.TopologyInput{UpdateInput: cliff.UpdateInput{Before: snapshot, Next: next, Changes: []cliff.PointChange{{Index: 144, Before: before, After: after}}, Limits: limits}, Catalog: cat, Layers: lp.Next, Work: cliff.TopologyWork{History: true, DirtyRebuildChunks: []cliff.ChunkID{5, 6, 9, 10}, TraceKey: cliff.Key{11, 75}}}, 1)
	if e != nil {
		t.Fatal(e)
	}
	state := author.After()
	if len(state.GroundIDs()) != 1 {
		t.Fatal("延迟历史错误提前扩显示表")
	}
	points = append([][7]byte(nil), points...)
	points[144] = after
	snapshot.View.Points = points
	snapshot.View.Patch = nil
	snapshot.Stamp = state.Info().GroundStamp
	camera, e := scheduleCamera(R11TestView(t, 1, 1280, 780, false), 1)
	if e != nil {
		t.Fatal(e)
	}
	sum := state.ScheduleInfo()
	executed, e := cliff.PrepareSchedulePathingConsumed(state, cliff.ScheduleInput{DocID: doc, AuthorRevision: 2, BeforeOrder: sum.Order, AfterOrder: 2, Tick: sum.Tick, BeforeSurfaceKey: state.Info().Key, BeforeScheduleKey: sum.Key, CurrentPaletteKey: state.PaletteKey(), LayoutKey: layout.Info().Key, Camera: camera, Policy: schedulePolicy(sum.BootstrapKey)}, snapshot, limits, nil, pathingReference)
	if e != nil {
		t.Fatal(e)
	}
	state = executed.Next
	sum = state.ScheduleInfo()
	if state.Info().GroundStamp.Revision != 3 || len(state.GroundIDs()) != 2 || state.GroundIDs()[1] != lgrs || sum.RequiredAuthorOrder != 2 || sum.VisibleExecutedThroughOrder != 2 {
		t.Fatal("维护扩头必须真实新revision且自身覆盖", state.Info(), sum)
	}
	scene := testScene(17)
	scene.DocID = doc
	scene.Revision = 3
	scene.Models = nil
	scene.Objects = nil
	scene.ModelState = ModelState{DocID: doc, SimulationRevision: 1}
	scene.Terrain = TerrainSource{Width: 17, Height: 17, Points: points, GroundTiles: r11PaletteWords(state.GroundIDs())}
	scene.Textures = nil
	scene.Ground = nil
	var bindings []TopologyGroundBinding
	var rules []editdoc.GroundMaterialRule
	for i, id := range []cliff.FourCC{ldrt, lgrs} {
		g, a, b, r := r11Ground(t, id, i, scene.GroundProfile)
		scene.Ground = append(scene.Ground, g)
		found := false
		for _, old := range scene.Textures {
			found = found || old.Key == a.Key
		}
		if !found {
			scene.Textures = append(scene.Textures, a)
		}
		bindings = append(bindings, b)
		rules = append(rules, r)
	}
	u, e := editdoc.NewMaterialUniverse(editdoc.MaterialUniverseInput{RulesID: doc, SourceKey: [32]byte{11, 76}, Rows: rules, MaxOwnedBytes: 16 << 20})
	if e != nil {
		t.Fatal(e)
	}
	scene.TerrainMaterials = &TerrainMaterialState{Universe: u, PaletteKey: state.PaletteKey(), GroundIDs: r11PaletteIDs(state.GroundIDs()), Bindings: bindings}
	texture := AssetKey{111, 71}
	scene.Textures = append(scene.Textures, TextureAsset{Key: texture, Sampling: SamplingNativeCliff, NativeSamplerFlags: 11, Levels: r10Mips([4]byte{224, 80, 32, 255}, 4)})
	scene.Cliffs = &CliffSource{Key: AssetKey{11, 77}, State: state, Ground: height.Ground(), ColdCatalogBytes: 32 << 20, Profile: DefaultCliffProfile(), TopologyGroundPool: bindings, RuntimeGround: scene.Ground[:1], RuntimeGroundObjects: []cliff.TextureObjectKey{bindings[0].ObjectKey}, Textures: []CliffTextureBinding{{ObjectKey: cliff.TextureObjectKey{50}, Texture: texture, NativeSamplerFlags: 11, SourceKey: LogicalSourceKey{11, 78}}}}
	renderer, _ := r11Open(t, scene)
	packet := r6Packet(t, renderer)
	defer packet.Lease.Release()
	identity := R10TestFrozenReceipt(t, renderer, packet.Identity).Identity
	if identity.Revision != 3 || identity.Order != 2 || identity.RequiredAuthorOrder != 2 || identity.VisibleExecutedThroughOrder != 2 || identity.PaletteKey != AssetKey(state.PaletteKey()) {
		t.Fatal("维护新头的真实帧边界不能强制等旧作者Order", identity)
	}
}

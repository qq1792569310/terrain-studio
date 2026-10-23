package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/water"
)

type r6FixtureOptions struct {
	size, layers                   int
	mixed, debug, nothing, alias18 bool
}

// 独立写原MDX数组，不借Classic修复、骨槽、Stand或生产导出的顶点制造源。
func r6SourceBytes(layers int, mixed bool) []byte {
	word := func(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }
	chunk := func(tag string, b []byte) []byte {
		out := append([]byte(tag), word(uint32(len(b)))...)
		return append(out, b...)
	}
	section := func(tag string, n uint32, b []byte) []byte {
		out := append([]byte(tag), word(n)...)
		return append(out, b...)
	}
	var out []byte
	out = append(out, "MDLX"...)
	out = append(out, chunk("VERS", word(800))...)
	tex := make([]byte, 536)
	copy(tex[4:], "ordinary.blp")
	binary.LittleEndian.PutUint32(tex[268:], 11)
	copy(tex[272:], "replace.blp")
	out = append(out, chunk("TEXS", tex)...)
	var materials []byte
	for _, count := range []int{layers, 0} {
		var body []byte
		body = append(body, make([]byte, 8)...)
		body = append(body, "LAYS"...)
		body = append(body, word(uint32(count))...)
		for i := 0; i < count; i++ {
			for _, v := range []uint32{28, 2, 0, uint32(i % 2), 0xffffffff, uint32(i % 2), 0x3f800000} {
				body = append(body, word(v)...)
			}
		}
		materials = append(materials, word(uint32(len(body)+4))...)
		materials = append(materials, body...)
	}
	out = append(out, chunk("MTLS", materials)...)
	var geos []byte
	for geo := 0; geo < 3; geo++ {
		var body, positions, normals, indices, types, counts []byte
		for _, p := range [][3]float32{{-16, 16, 32 + float32(geo)*16}, {-16, 112, 32 + float32(geo)*16}, {-112, 16, 32 + float32(geo)*16}, {-112, 112, 32 + float32(geo)*16}} {
			for _, v := range p {
				positions = append(positions, word(math.Float32bits(v))...)
			}
		}
		for i := 0; i < 4; i++ {
			for _, v := range []uint32{0, 0, 0x40000000} {
				normals = append(normals, word(v)...)
			}
		}
		body = append(body, section("VRTX", 4, positions)...)
		body = append(body, section("NRMS", 4, normals)...)
		pt, pc, pv := []uint32{4}, []uint32{6}, []uint16{0, 1, 2, 2, 1, 3}
		if mixed {
			pt = []uint32{4, 5, 0, 6}
			pc = []uint32{6, 4, 1, 1}
			pv = []uint16{0, 1, 2, 2, 1, 3, 0, 1, 2, 3, 0, 3}
		}
		for _, v := range pt {
			types = append(types, word(v)...)
		}
		for _, v := range pc {
			counts = append(counts, word(v)...)
		}
		for _, v := range pv {
			indices = binary.LittleEndian.AppendUint16(indices, v)
		}
		body = append(body, section("PTYP", uint32(len(pt)), types)...)
		body = append(body, section("PCNT", uint32(len(pc)), counts)...)
		body = append(body, section("PVTX", uint32(len(pv)), indices)...)
		body = append(body, section("GNDX", 4, make([]byte, 4))...)
		body = append(body, section("MTGC", 0, nil)...)
		body = append(body, section("MATS", 0, nil)...)
		material := uint32(0)
		if geo == 2 {
			material = 1
		}
		body = append(body, word(material)...)
		body = append(body, make([]byte, 8+32)...)
		body = append(body, "UVAS"...)
		body = append(body, word(2)...)
		for set := 0; set < 2; set++ {
			var uv []byte
			for _, p := range [][2]float32{{.125, .125}, {.875, .125}, {.125, .875}, {.875, .875}} {
				if set == 1 {
					p[1] = 1 - p[1]
				}
				uv = append(uv, word(math.Float32bits(p[0]))...)
				uv = append(uv, word(math.Float32bits(p[1]))...)
			}
			body = append(body, section("UVBS", 4, uv)...)
		}
		geos = append(geos, word(uint32(len(body)+4))...)
		geos = append(geos, body...)
	}
	return append(out, chunk("GEOS", geos)...)
}

// 两行真实大图的独立原MDX：非共线三点、原PTYP4/PVTX012，不借导出几何造源。
func r6Alias18SourceBytes() []byte {
	w := func(v uint32) []byte { return binary.LittleEndian.AppendUint32(nil, v) }
	chunk := func(tag string, body []byte) []byte {
		return append(append([]byte(tag), w(uint32(len(body)))...), body...)
	}
	part := func(tag string, count uint32, body []byte) []byte {
		return append(append([]byte(tag), w(count)...), body...)
	}
	out := append([]byte("MDLX"), chunk("VERS", w(800))...)
	texture := make([]byte, 268)
	copy(texture[4:], "ordinary.blp")
	out = append(out, chunk("TEXS", texture)...)
	material := append(make([]byte, 8), []byte("LAYS")...)
	material = append(material, w(1)...)
	for _, v := range []uint32{28, 2, 0, 0, 0xffffffff, 0, 0x3f800000} {
		material = append(material, w(v)...)
	}
	out = append(out, chunk("MTLS", append(w(uint32(len(material)+4)), material...))...)
	var positions, normals []byte
	for _, p := range [][3]float32{{-128.0625, 64, 0}, {-128.03125, 80, 0}, {-128.09375, 96, 0}} {
		for _, v := range p {
			positions = append(positions, w(math.Float32bits(v))...)
		}
		for _, v := range []uint32{0, 0, 0x3f800000} {
			normals = append(normals, w(v)...)
		}
	}
	body := part("VRTX", 3, positions)
	body = append(body, part("NRMS", 3, normals)...)
	body = append(body, part("PTYP", 1, w(4))...)
	body = append(body, part("PCNT", 1, w(3))...)
	body = append(body, part("PVTX", 3, []byte{0, 0, 1, 0, 2, 0})...)
	body = append(body, part("GNDX", 3, make([]byte, 3))...)
	body = append(body, part("MTGC", 0, nil)...)
	body = append(body, part("MATS", 0, nil)...)
	body = append(body, make([]byte, 4+8+32)...)
	body = append(body, []byte("UVAS")...)
	body = append(body, w(1)...)
	body = append(body, part("UVBS", 3, make([]byte, 3*8))...)
	return append(out, chunk("GEOS", append(w(uint32(len(body)+4)), body...))...)
}

func r6CompileFixture(t *testing.T, s InitialScene, o r6FixtureOptions) InitialScene {
	t.Helper()
	s.Models = nil
	s.Objects = nil
	if o.size == 0 {
		o.size = int(s.Terrain.Width)
	}
	for y := 0; y < int(s.Terrain.Height); y++ {
		for x := 0; x < int(s.Terrain.Width); x++ {
			i := y*int(s.Terrain.Width) + x
			s.Terrain.Points[i][6] = 2
			if !o.alias18 && x >= o.size/2 || o.alias18 && x == 771 {
				s.Terrain.Points[i][6] = 3
			}
		}
	}
	layout, err := cliff.CompileLayout(cliff.GridInput{Width: s.Terrain.Width, Height: s.Terrain.Height, AuthorOrigin: cliff.Vec2(s.Terrain.Center)})
	if err != nil {
		t.Fatal(err)
	}
	ground, err := water.CompileGround(water.GroundRules{MaxHeight: 1280})
	if err != nil {
		t.Fatal(err)
	}
	var raw bytes.Buffer
	raw.WriteString("R6独立地表输入")
	for _, v := range []uint32{s.Terrain.Width, s.Terrain.Height, math.Float32bits(s.Terrain.Center[0]), math.Float32bits(s.Terrain.Center[1])} {
		_ = binary.Write(&raw, binary.LittleEndian, v)
	}
	for _, id := range s.Terrain.GroundTiles {
		_ = binary.Write(&raw, binary.LittleEndian, id)
	}
	for _, p := range s.Terrain.Points {
		raw.Write(p[:])
	}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: s.DocID, Revision: s.Revision, SourceSHA: sha256.Sum256(raw.Bytes())}, View: water.GroundView{Width: s.Terrain.Width, Height: s.Terrain.Height, Points: s.Terrain.Points, Deformation: water.GroundDeformationInactive}, Ground: ground}
	ids := make([]cliff.FourCC, len(s.Terrain.GroundTiles))
	for i, id := range s.Terrain.GroundTiles {
		binary.LittleEndian.PutUint32(ids[i][:], id)
	}
	profile := cliff.KKWEEditorPreviewProfile()
	profile.DebugNormals = o.debug
	if o.alias18 {
		profile.ColdSeam = false
	}
	limits := cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
	plan, err := cliff.PlanSelection(cliff.SelectionInput{Layout: layout, Snapshot: snapshot, GroundIDs: ids, CliffIDs: []cliff.FourCC{{'C', 'l', 'f', '0'}}, Profile: profile, Limits: limits})
	if err != nil {
		t.Fatal(err)
	}
	var rows []cliff.CliffTypeRow
	for _, r := range plan.RequiredCliffTypes() {
		field := cliff.CliffTileField{Kind: cliff.CliffTileID, ID: ids[0]}
		if o.nothing {
			field = cliff.CliffTileField{Kind: cliff.CliffTileNothing, Raw: "_"}
		}
		rows = append(rows, cliff.CliffTypeRow{PaletteIndex: r.PaletteIndex, ID: r.ID, GroundTile: field, UpperTile: field, TexturePath: "fixture.blp", ModelStem: "Fixture", RampStem: "FixtureRamp"})
	}
	step, err := cliff.BeginSelection(plan, rows)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; step.Selection == nil && i < 256; i++ {
		if len(step.Probes) != 1 {
			t.Fatal("原有序probe数量", step)
		}
		p := step.Probes[0]
		step, err = cliff.AdvanceSelection(step.Cursor, []cliff.ModelPresence{{ProbeID: p.ID, Path: p.Path, Present: strings.HasSuffix(p.Path, "0.mdl")}})
		if err != nil {
			t.Fatal(err)
		}
	}
	if step.Selection == nil {
		t.Fatal("probe未有界完成")
	}
	data := r6SourceBytes(o.layers, o.mixed)
	if o.alias18 {
		data = r6Alias18SourceBytes()
	}
	definition, err := mdx.CompileTerrainSource(data, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if err != nil {
		t.Fatal(err)
	}
	resources := cliff.Resources{NormalLineTexture: cliff.TextureObjectKey{60}}
	for _, m := range step.Selection.ModelRequests() {
		resources.Models = append(resources.Models, cliff.ModelResource{ID: m.ID, Source: definition})
		for _, r := range definition.TextureRequirements() {
			resources.Textures = append(resources.Textures, cliff.TextureBinding{Model: m.ID, TextureID: r.TextureID, Object: cliff.TextureObjectKey{byte(50 + r.TextureID)}})
		}
	}
	state, err := cliff.CompileCold(cliff.ColdInput{Layout: layout, Snapshot: snapshot, Selection: step.Selection, Resources: resources, Limits: limits})
	if err != nil {
		t.Fatal(err)
	}
	if state.Info().SlotCount == 0 {
		t.Fatal("夹具没有真实普通cliff slot")
	}
	source := &CliffSource{Key: AssetKey(sha256.Sum256(data)), State: state, Ground: ground, Profile: DefaultCliffProfile()}
	for i, color := range [][4]byte{{180, 80, 40, 128}, {40, 160, 220, 128}, {128, 128, 255, 255}} {
		object, key, flags := cliff.TextureObjectKey{byte(50 + i)}, AssetKey{byte(100 + i)}, uint32(14)
		if i == 2 {
			object = cliff.TextureObjectKey{60}
			flags = 0xff8080c1
		}
		pixels := make([]byte, 256)
		for j := 0; j < len(pixels); j += 4 {
			copy(pixels[j:j+4], color[:])
		}
		s.Textures = append(s.Textures, TextureAsset{Key: key, Sampling: SamplingNativeCliff, NativeSamplerFlags: flags, Levels: []rendering.TextureMipRGBA{{Width: 8, Height: 8, Pixels: pixels}}})
		source.Textures = append(source.Textures, CliffTextureBinding{ObjectKey: object, Texture: key, NativeSamplerFlags: flags, SourceKey: LogicalSourceKey{byte(100 + i)}})
	}
	for _, g := range step.Selection.RuntimeGrounds() {
		id := binary.LittleEndian.Uint32(g.ID[:])
		var mapping GroundTexture
		for _, v := range s.Ground {
			if v.TileID == id {
				mapping = v
				break
			}
		}
		source.RuntimeGround = append(source.RuntimeGround, mapping)
		var key cliff.TextureObjectKey
		binary.LittleEndian.PutUint32(key[:4], id)
		key[31] = 1
		source.RuntimeGroundObjects = append(source.RuntimeGroundObjects, key)
	}
	black := make([]byte, 256)
	for i := 3; i < len(black); i += 4 {
		black[i] = 255
	}
	s.Textures = append(s.Textures, TextureAsset{Key: AssetKey{110}, Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 8, Height: 8, Pixels: black}}})
	source.GroundFallback = &CliffTextureBinding{ObjectKey: cliff.TextureObjectKey{70}, Texture: AssetKey{110}, NativeSamplerFlags: 0xff000001, SourceKey: LogicalSourceKey{110}}
	// 夹具声明原源、导出、真实像素、固定目录及预留scratch；不冒实际进程heap。
	source.ColdCatalogBytes = definition.Info().RetainedBytes + uint64(len(data)) + uint64(len(source.Textures))*100 + 4*256 + 4096
	s.Cliffs = source
	return s
}

func r6Scene(t *testing.T, o r6FixtureOptions) InitialScene {
	t.Helper()
	if o.size == 0 {
		o.size = 9
	}
	return r6CompileFixture(t, testScene(o.size), o)
}
func r6Open(t *testing.T, s InitialScene) (*Renderer, *fakeResources) {
	t.Helper()
	f := newFakeResources()
	r := newRenderer(f, 701)
	r.camera = f.ref()
	if err := r.SetView(testView()); err != nil {
		t.Fatal(err)
	}
	if err := r.Open(s); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r, f
}
func r6Delta(r *Renderer, at uint32, quarter uint16) ChangeSet {
	s := r.scene
	before := s.terrain.source.Points[at]
	after := before
	binary.LittleEndian.PutUint16(after[:2], (binary.LittleEndian.Uint16(before[:2])&0xc000)|((binary.LittleEndian.Uint16(before[:2])+quarter)&0x3fff))
	return ChangeSet{DocID: s.docID, BaseRevision: s.revision, Revision: s.revision + 1, Terrain: []TerrainPointChange{{Index: at, Before: before, After: after}}, TerrainChanges: TerrainChangeHeightLow14}
}
func r6Packet(t *testing.T, r *Renderer) rendering.SceneFramePacket {
	t.Helper()
	sample := r.lastSampleSerial + 1
	input := ModelFrameInput{DocID: r.scene.docID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: sample, Times: classicTestTime{}}
	if r.scene.water != nil {
		phase := WaterFrameInput{CatalogHash: r.scene.water.catalog, Types: append([]WaterPhaseState(nil), r.scene.water.lastPhase...)}
		input.Water = &phase
	}
	if err := r.PrepareModelFrame(input); err != nil {
		t.Fatal(err)
	}
	packets, err := r.CaptureSceneFrame(engine.RenderFrame{Width: int32(r.view.Width), Height: int32(r.view.Height)})
	if err != nil || len(packets) != 1 {
		t.Fatal("真实生产冻结入口", len(packets), err)
	}
	return packets[0]
}

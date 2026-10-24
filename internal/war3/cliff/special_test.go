package cliff

import (
	"encoding/binary"
	"math"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
)

// 字面值来自施工前冻结的A事前表，不由本合同或产品输出倒造。
var r9StageBits = [7][3]struct{ position, normal [3]uint32 }{
	{{[3]uint32{0x43c00000, 0x43800000, 0x00000000}, [3]uint32{0x00000000, 0x00000000, 0x3f800000}}, {[3]uint32{0x44600000, 0x437ffffb, 0x00000000}, [3]uint32{0x00000000, 0x00000000, 0x3f800000}}, {[3]uint32{0x43bfffff, 0x43000000, 0x00000000}, [3]uint32{0x00000000, 0x00000000, 0x3f800000}}},
	{{[3]uint32{0x43c00000, 0x43800000, 0x42800000}, [3]uint32{0x00000000, 0x00000000, 0x3f800000}}, {[3]uint32{0x44600000, 0x437ffffb, 0x00000000}, [3]uint32{0x00000000, 0x00000000, 0x3f800000}}, {[3]uint32{0x43bfffff, 0x43000000, 0x00000000}, [3]uint32{0x00000000, 0xbe785b3f, 0x3f785b43}}},
	{{[3]uint32{0x43c00000, 0x43800000, 0x42800000}, [3]uint32{0x00000000, 0x00000000, 0x3f800000}}, {[3]uint32{0x44600000, 0x437ffffb, 0x427ffff6}, [3]uint32{0x00000000, 0xb41b3909, 0x3f800000}}, {[3]uint32{0x43bfffff, 0x43000000, 0x00000000}, [3]uint32{0x00000000, 0xbe785b3f, 0x3f785b43}}},
	{{[3]uint32{0x43c00000, 0x43800000, 0x42800000}, [3]uint32{0x00000000, 0x00000000, 0x3f800000}}, {[3]uint32{0x44600000, 0x437ffffb, 0x00000000}, [3]uint32{0x00000000, 0x00000000, 0x3f800000}}, {[3]uint32{0x43bfffff, 0x43000000, 0x00000000}, [3]uint32{0x00000000, 0xbe785b3f, 0x3f785b43}}},
	{{[3]uint32{0x43c00000, 0x43800000, 0x42800000}, [3]uint32{0x00000000, 0x00000000, 0x3f800000}}, {[3]uint32{0x44600000, 0x437ffffb, 0x427ffff6}, [3]uint32{0x00000000, 0xb41b3909, 0x3f800000}}, {[3]uint32{0x43bfffff, 0x43000000, 0x00000000}, [3]uint32{0x00000000, 0xbe785b3f, 0x3f785b43}}},
	{{[3]uint32{0x43c00000, 0x43800000, 0x42800000}, [3]uint32{0x00000000, 0x3dfe05ec, 0x3f7e05ec}}, {[3]uint32{0x44600000, 0x437ffffb, 0x427ffff6}, [3]uint32{0x00000000, 0xb41b3909, 0x3f800000}}, {[3]uint32{0x43bfffff, 0x43000000, 0x41fffffc}, [3]uint32{0xb2fe05ed, 0xbe785b3f, 0x3f785b43}}},
	{{[3]uint32{0x43c00000, 0x43800000, 0x42c00000}, [3]uint32{0x00000000, 0x3dfe05ec, 0x3f7e05ec}}, {[3]uint32{0x44600000, 0x437ffffb, 0x427ffff6}, [3]uint32{0x00000000, 0xb41b3909, 0x3f800000}}, {[3]uint32{0x43bfffff, 0x43000000, 0x41fffffc}, [3]uint32{0xb2fe05ec, 0xbeb3c671, 0x3f6fb345}}},
}
var r9RealRows = [...]struct {
	source Vec3
	cold   [3]uint32
	reads  [4]PointID
	hotZ   uint32
}{
	{Vec3{-64.0000991821289, 63.97200012207031, -0.025200000032782555}, [3]uint32{0x433ff8d7, 0x43400004, 0xbcce703a}, [4]PointID{162, 163, 179, 180}, 0x417f7c34},
	{Vec3{-128.0, 128.0, 0.0}, [3]uint32{0x43800001, 0x437ffffd, 0x00000000}, [4]PointID{163, 164, 180, 181}, 0x427ffff6},
	{Vec3{-128.0, 0.0, -0.0502999983727932}, [3]uint32{0x43000003, 0x437fffff, 0xbd4e075e}, [4]PointID{162, 163, 179, 180}, 0xbd4def5e},
	{Vec3{-36.0, 99.98780059814453, 0.0}, [3]uint32{0x4363fce2, 0x4323fffe, 0x00000000}, [4]PointID{162, 163, 179, 180}, 0x4160f8f0},
	{Vec3{-35.841400146484375, 36.26570129394531, -17.06800079345703}, [3]uint32{0x43244407, 0x4323d764, 0xc1888b43}, [4]PointID{162, 163, 179, 180}, 0xc13fd982},
	{Vec3{-96.0, 31.986000061035156, -0.012600000016391277}, [3]uint32{0x431ffc6c, 0x435ffffe, 0xbc4e703a}, [4]PointID{162, 163, 179, 180}, 0x413fb6e8},
	{Vec3{-63.788299560546875, 8.358940124511719, -17.0664005279541}, [3]uint32{0x43085be6, 0x433fc9cd, 0xc18887fc}, [4]PointID{162, 163, 179, 180}, 0xc16fbcb1},
	{Vec3{-128.0, 0.0, -0.0502999983727932}, [3]uint32{0x43000003, 0x437fffff, 0xbd4e075e}, [4]PointID{162, 163, 179, 180}, 0xbd4def5e},
	{Vec3{0.0, 128.0, 0.0}, [3]uint32{0x43800001, 0x42fffffb, 0x00000000}, [4]PointID{146, 147, 163, 164}, 0x00000000},
	{Vec3{0.26440000534057617, 64.54190063476562, 4.970860004425049}, [3]uint32{0x43408abb, 0x42ff789d, 0x409f1148}, [4]PointID{145, 146, 162, 163}, 0x409f1148},
	{Vec3{0.4231100082397461, 0.7318000197410583, -17.060100555419922}, [3]uint32{0x4300bb58, 0x42ff275b, 0xc1887b15}, [4]PointID{145, 146, 162, 163}, 0xc1887b15},
	{Vec3{36.05270004272461, -99.92070007324219, -0.010900000110268593}, [3]uint32{0x41e0a270, 0x42b7e503, 0xbc3295e9}, [4]PointID{144, 145, 161, 162}, 0xbc3295e9},
	{Vec3{0.21150000393390656, -63.640899658203125, -17.0664005279541}, [3]uint32{0x4280b7df, 0x42ff93b5, 0xc18887fc}, [4]PointID{144, 145, 161, 162}, 0xc18887fc},
	{Vec3{0.0, -128.0, 0.0}, [3]uint32{0x37aeef4c, 0x43000000, 0x00000000}, [4]PointID{161, 162, 178, 179}, 0x00000000},
	{Vec3{128.0, -128.0, 0.0}, [3]uint32{0x00000000, 0x00000000, 0x00000000}, [4]PointID{144, 145, 161, 162}, 0x00000000},
	{Vec3{63.99959945678711, -64.02780151367188, -0.025200000032782555}, [3]uint32{0x427fe38b, 0x42800033, 0xbcce703a}, [4]PointID{144, 145, 161, 162}, 0xbcce703a},
	{Vec3{99.9999008178711, -36.01210021972656, -0.010900000110268593}, [3]uint32{0x42b7f9cf, 0x41e0002c, 0xbc3295e9}, [4]PointID{144, 145, 161, 162}, 0xbc3295e9},
	{Vec3{32.15850067138672, -31.736000061035156, -0.00800000037997961}, [3]uint32{0x42c0872d, 0x42bfaed7, 0xbc03126e}, [4]PointID{144, 145, 161, 162}, 0xbc03126e},
	{Vec3{64.26419830322266, 0.541890025138855, -0.006000000052154064}, [3]uint32{0x43008aba, 0x427ef171, 0xbbc49ba5}, [4]PointID{145, 146, 162, 163}, 0xbbc49ba5},
	{Vec3{0.4231100082397461, 0.7318000197410583, -17.060100555419922}, [3]uint32{0x4300bb58, 0x42ff275b, 0xc1887b15}, [4]PointID{145, 146, 162, 163}, 0xc1887b15},
	{Vec3{128.0, 0.0, 0.0}, [3]uint32{0x43000000, 0xb7aeef4c, 0x00000000}, [4]PointID{128, 129, 145, 146}, 0x00000000},
	{Vec3{0.21150000393390656, -63.640899658203125, -17.0664005279541}, [3]uint32{0x4280b7df, 0x42ff93b5, 0xc18887fc}, [4]PointID{144, 145, 161, 162}, 0xc18887fc},
	{Vec3{0.4231100082397461, 0.7318000197410583, -17.060100555419922}, [3]uint32{0x4300bb58, 0x42ff275b, 0xc1887b15}, [4]PointID{145, 146, 162, 163}, 0xc1887b15},
	{Vec3{-31.788400650024414, -31.644500732421875, 4.967700004577637}, [3]uint32{0x42c0b607, 0x431fc9d4, 0x409ef765}, [4]PointID{161, 162, 178, 179}, 0x409ef765},
	{Vec3{-35.947200775146484, -99.92070007324219, -0.010900000110268593}, [3]uint32{0x41e0a276, 0x4323f27c, 0xbc3295e9}, [4]PointID{161, 162, 178, 179}, 0xbc3295e9},
	{Vec3{-64.0000991821289, -64.02780151367188, -0.025200000032782555}, [3]uint32{0x427fe390, 0x43400005, 0xbcce703a}, [4]PointID{161, 162, 178, 179}, 0xbcce703a},
	{Vec3{-128.0, -128.0, 0.0}, [3]uint32{0x382eef4c, 0x43800000, 0x00000000}, [4]PointID{178, 179, 195, 196}, 0x00000000},
	{Vec3{-99.94709777832031, -35.92070007324219, 4.966119766235352}, [3]uint32{0x42b8289f, 0x4363f274, 0x409eea73}, [4]PointID{161, 162, 178, 179}, 0x409eea73},
	{Vec3{-128.0, 0.0, -0.0502999983727932}, [3]uint32{0x43000003, 0x437fffff, 0xbd4e075e}, [4]PointID{162, 163, 179, 180}, 0xbd4def5e},
	{Vec3{-63.788299560546875, 8.358940124511719, -17.0664005279541}, [3]uint32{0x43085be6, 0x433fc9cd, 0xc18887fc}, [4]PointID{162, 163, 179, 180}, 0xc16fbcb1},
	{Vec3{0.0, -128.0, 0.0}, [3]uint32{0x37aeef4c, 0x43000000, 0x00000000}, [4]PointID{161, 162, 178, 179}, 0x00000000},
	{Vec3{32.52880096435547, 33.08720016479492, 4.967700004577637}, [3]uint32{0x43211654, 0x42bef13e, 0x409ef765}, [4]PointID{145, 146, 162, 163}, 0x409ef765},
	{Vec3{0.26440000534057617, 64.54190063476562, 4.970860004425049}, [3]uint32{0x43408abb, 0x42ff789d, 0x409f1148}, [4]PointID{145, 146, 162, 163}, 0x409f1148},
	{Vec3{0.4231100082397461, 0.7318000197410583, -17.060100555419922}, [3]uint32{0x4300bb58, 0x42ff275b, 0xc1887b15}, [4]PointID{145, 146, 162, 163}, 0xc1887b15},
	{Vec3{36.581600189208984, 100.81099700927734, -0.010900000110268593}, [3]uint32{0x4364cf9f, 0x42b6d633, 0xbc3295e9}, [4]PointID{145, 146, 162, 163}, 0xbc3295e9},
	{Vec3{64.84600067138672, 65.43560028076172, -0.025200000032782555}, [3]uint32{0x43416f85, 0x427c9daa, 0xbcce703a}, [4]PointID{145, 146, 162, 163}, 0xbcce703a},
	{Vec3{128.8459930419922, 128.0, 0.0}, [3]uint32{0x43800000, 0xbf5895bc, 0x00000000}, [4]PointID{129, 130, 146, 147}, 0x00000000},
	{Vec3{100.58100128173828, 36.81100082397461, -0.010900000110268593}, [3]uint32{0x4324cf9e, 0x41db5a0e, 0xbc3295e9}, [4]PointID{145, 146, 162, 163}, 0xbc3295e9},
	{Vec3{128.0, 0.0, 0.0}, [3]uint32{0x43000000, 0xb7aeef4c, 0x00000000}, [4]PointID{128, 129, 145, 146}, 0x00000000},
	{Vec3{64.26419830322266, 0.541890025138855, -0.006000000052154064}, [3]uint32{0x43008aba, 0x427ef171, 0xbbc49ba5}, [4]PointID{145, 146, 162, 163}, 0xbbc49ba5},
	{Vec3{0.0, 128.0, 0.0}, [3]uint32{0x43800001, 0x42fffffb, 0x00000000}, [4]PointID{146, 147, 163, 164}, 0x00000000},
}
var r9SourcePoints = []Vec3{{128, -128, 0}, {128, 384, 0}, {256, -128, 0}}

func r9Definition(t *testing.T, l *GridLayout, s GroundSnapshot, records []special.RawRecord, images []special.FootprintInput) *special.Definition {
	t.Helper()
	height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{7}})
	if e != nil {
		t.Fatal(e)
	}
	d, e := special.Compile(special.Input{Identity: special.Identity{DocumentID: s.Stamp.DocumentID, W3ESHA: special.Key(s.Stamp.SourceSHA), DOOTailSHA: special.Key{2}, Width: l.info.Width, Height: l.info.Height}, CapturedRevision: s.Stamp.Revision, Points: s.View.Points, Height: height, Records: records, Footprints: images, Limits: special.Limits{MaxRecords: 64, MaxImagePixels: 1 << 20, MaxValidationPoints: 1 << 20, MaxOwnedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	return d
}
func r9Footprint(w, h uint32) special.FootprintInput {
	rgba := make([]byte, int(w*h*4))
	for i := 0; i < len(rgba); i += 4 {
		rgba[i+2] = 255
	}
	return special.FootprintInput{Kind: special.PathTexImage, FieldSourceKey: special.Key{3}, ImageSourceKey: special.Key{4}, EncodedSHA: special.Key{5}, Width: w, Height: h, RGBA: rgba}
}
func r9Select(t *testing.T, l *GridLayout, s GroundSnapshot, d *special.Definition, profile Profile) *Selection {
	t.Helper()
	var rules []special.ModelRule
	for _, id := range d.ActiveTypes() {
		rules = append(rules, special.ModelRule{TypeID: id, File: "special\\Floor", NumVar: 1, FileSourceKey: special.Key{8}, NumVarSourceKey: special.Key{9}})
	}
	p, e := PlanSelection(SelectionInput{Layout: l, Snapshot: s, GroundIDs: []FourCC{{'L', 'd', 'r', 't'}}, CliffIDs: []FourCC{{'C', 'L', 'd', 'i'}}, Profile: profile, Limits: rlimits(), SpecialRuntime: d, SpecialModels: rules})
	if e != nil {
		t.Fatal(e)
	}
	step, e := BeginSelection(p, []CliffTypeRow{{PaletteIndex: 0, ID: FourCC{'C', 'L', 'd', 'i'}, ModelStem: "Cliffs\\Cliffs", RampStem: "CliffTrans\\CliffTrans", GroundTile: CliffTileField{Kind: CliffTileID, ID: FourCC{'L', 'd', 'r', 't'}}, UpperTile: CliffTileField{Kind: CliffTileNothing}}})
	if e != nil {
		t.Fatal(e)
	}
	for step.Selection == nil {
		q := step.Probes[0]
		step, e = AdvanceSelection(step.Cursor, []ModelPresence{{q.ID, q.Path, strings.HasSuffix(q.Path, "0.mdl")}})
		if e != nil {
			t.Fatal(e)
		}
	}
	return step.Selection
}
func r9Resources(sel *Selection, src *mdx.TerrainSourceDefinition) Resources {
	out := Resources{NormalLineTexture: TextureObjectKey{12}}
	for _, m := range sel.ModelRequests() {
		out.Models = append(out.Models, ModelResource{m.ID, src})
		for n := range src.Export().Textures {
			out.Textures = append(out.Textures, TextureBinding{m.ID, uint32(n), TextureObjectKey{byte(n + 1)}})
		}
	}
	return out
}
func r9Cold(t *testing.T, l *GridLayout, s GroundSnapshot, d *special.Definition, profile Profile, src *mdx.TerrainSourceDefinition) (*State, *Selection, Resources) {
	t.Helper()
	sel := r9Select(t, l, s, d, profile)
	res := r9Resources(sel, src)
	state, e := CompileCold(ColdInput{l, s, sel, res, rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	return state, sel, res
}
func r9Fixture(t *testing.T) (*State, GroundSnapshot, *Selection, Resources) {
	t.Helper()
	l, s := rsnapshot(t, 9, 9, Vec2{})
	rec := special.RawRecord{TypeID: special.FourCC{'S', 'P', '0', '1'}, DiskValue: 0xffffffff, X: 3, Y: 2}
	none := special.RawRecord{TypeID: special.FourCC{'N', 'O', 'N', 'E'}, DiskValue: 17, X: 1, Y: 1}
	second := rec
	second.DiskValue = 42
	f := r9Footprint(8, 8)
	d := r9Definition(t, l, s, []special.RawRecord{rec, none, second}, []special.FootprintInput{f, {Kind: special.PathTexNone, FieldSourceKey: special.Key{6}}, f})
	src := rsource(t, r9SourcePoints, []Vec3{{0, 0, 1}, {0, 0, 1}, {0, 0, 1}}, 2, 4)
	state, sel, res := r9Cold(t, l, s, d, KKWEEditorPreviewProfile(), src)
	return state, s, sel, res
}
func r9CheckStage(t *testing.T, s *State, stage int) {
	t.Helper()
	g, e := s.ExportChunks([]ChunkID{0})
	if e != nil {
		t.Fatal(e)
	}
	if len(g[0].Slots) != 2 {
		t.Fatal("同origin两个runtime槽不完整", len(g[0].Slots))
	}
	for _, slot := range g[0].Slots {
		for i, p := range slot.Nodes[0].Position {
			for c := 0; c < 3; c++ {
				if math.Float32bits(p[c]) != r9StageBits[stage][i].position[c] || math.Float32bits(slot.Nodes[0].Normal[i][c]) != r9StageBits[stage][i].normal[c] {
					t.Fatalf("stage%d/vertex%d/c%d 位置或normal不符：%v %v", stage+1, i, c, p, slot.Nodes[0].Normal[i])
				}
			}
		}
	}
}
func r9Apply(t *testing.T, state *State, s GroundSnapshot, id PointID, delta int) (*State, GroundSnapshot, UpdateInput, HeightPatch) {
	t.Helper()
	in := rupdate(t, state, s, []PointID{id}, delta)
	patch, e := HeightUpdate(state, in)
	if e != nil {
		t.Fatal(e)
	}
	next := s
	next.Stamp = in.Next
	next.View.Points = append([][7]byte(nil), s.View.Points...)
	next.View.Patch = nil
	for _, c := range in.Changes {
		next.View.Points[c.Index] = c.After
	}
	return patch.Next, next, in, patch
}

// 合同源自己构造三GEOS、两CoordID和零层材质，不使用生产Export生成golden。
func r9MultiSource(t *testing.T) *mdx.TerrainSourceDefinition {
	t.Helper()
	var geos []byte
	// 末残块结构夹具只用局部非共线源；远端位级向量r9SourcePoints保持原件。
	for ordinal, p := range []Vec3{{32, -32, 0}, {64, -32, 0}, {32, 0, 0}} {
		g := append([]byte("VRTX"), ru32(1)...)
		g = append(g, rvec(p[:]...)...)
		g = append(g, []byte("NRMS")...)
		g = append(g, ru32(1)...)
		g = append(g, rvec(0, 0, 1)...)
		g = append(g, []byte("PTYP")...)
		g = append(g, ru32(1, 4)...)
		g = append(g, []byte("PCNT")...)
		g = append(g, ru32(1, 3)...)
		g = append(g, []byte("PVTX")...)
		g = append(g, ru32(3)...)
		g = append(g, 0, 0, 0, 0, 0, 0)
		g = append(g, []byte("GNDX")...)
		g = append(g, ru32(1)...)
		g = append(g, 0)
		g = append(g, []byte("MTGC")...)
		g = append(g, ru32(0)...)
		g = append(g, []byte("MATS")...)
		g = append(g, ru32(0)...)
		material := uint32(0)
		if ordinal == 2 {
			material = 1
		}
		g = append(g, ru32(material, 0, 0)...)
		g = append(g, make([]byte, 28)...)
		g = append(g, ru32(0)...)
		g = append(g, []byte("UVAS")...)
		g = append(g, ru32(2)...)
		for _, uv := range []Vec2{{.125, .25}, {.75, .875}} {
			g = append(g, []byte("UVBS")...)
			g = append(g, ru32(1)...)
			g = append(g, rvec(uv[:]...)...)
		}
		g = append(ru32(uint32(len(g)+4)), g...)
		geos = append(geos, g...)
	}
	material := ru32(76, 0, 0)
	material = append(material, []byte("LAYS")...)
	material = append(material, ru32(2)...)
	material = append(material, ru32(28, 0, 0, 0, 0xffffffff, 0, math.Float32bits(1))...)
	material = append(material, ru32(28, 0, 0, 1, 0xffffffff, 1, math.Float32bits(1))...)
	empty := ru32(20, 0, 0)
	empty = append(empty, []byte("LAYS")...)
	empty = append(empty, ru32(0)...)
	material = append(material, empty...)
	textures := make([]byte, 536)
	binary.LittleEndian.PutUint32(textures, 11)
	copy(textures[272:], "explicit.blp")
	body := []byte("MDLX")
	body = append(body, rchunk("VERS", ru32(800))...)
	body = append(body, rchunk("TEXS", textures)...)
	body = append(body, rchunk("MTLS", material)...)
	body = append(body, rchunk("GEOS", geos)...)
	src, e := mdx.CompileTerrainSource(body, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 8 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	return src
}

func TestR9SpecialOriginSlotOrderAndReplacement(t *testing.T) {
	state, _, sel, _ := r9Fixture(t)
	if state.SpecialRuntime() != sel.SpecialRuntime() || sel.SpecialRuntime().Info().RawCount != 3 || len(sel.SpecialModelIDs()) != 1 {
		t.Fatal("冷共享事实或模型源共享不符")
	}
	ids := sel.SpecialModelIDs()
	ids[0] = 999
	if sel.SpecialModelIDs()[0] == 999 {
		t.Fatal("模型ID返回别名")
	}
	req := sel.plan.RequiredCliffTypes()
	if len(req) != 1 || req[0].Fields&NeedTexture == 0 {
		t.Fatal("无普通槽时漏ID11实际域", req)
	}
	for _, m := range sel.ModelRequests() {
		if m.RequestedPath != "special\\Floor.mdl" || m.CliffTypeIndex != 0 || m.Variation != 0 || m.Ramp {
			t.Fatal("冷请求身份不符", m)
		}
	}
	all, e := state.ExportChunks(nil)
	if e != nil {
		t.Fatal(e)
	}
	slots := 0
	for _, g := range all {
		slots += len(g.Slots)
		if g.Chunk != 0 && len(g.Slots) != 0 {
			t.Fatal("跨footprint重复造槽")
		}
	}
	if slots != 2 || all[0].Slots[0].SlotID != 0 || all[0].Slots[1].SlotID != 1 {
		t.Fatal("原序slot不符", slots)
	}
	l, s := rsnapshot(t, 10, 7, Vec2{})
	for i := range s.View.Points {
		s.View.Points[i][6] = 0xf2
	}
	records := []special.RawRecord{{TypeID: special.FourCC{'S', 'P', '0', '1'}, X: 8, Y: 5}}
	d := r9Definition(t, l, s, records, []special.FootprintInput{r9Footprint(4, 4)})
	multi := r9MultiSource(t)
	key := multi.Info().Key
	compiled, selected, _ := r9Cold(t, l, s, d, KKWEEditorPreviewProfile(), multi)
	if selected.ModelRequests()[0].CliffTypeIndex != 0 {
		t.Fatal("origin高F没有映射替换域0")
	}
	owner := ChunkID(5)
	g, e := compiled.ExportChunks([]ChunkID{owner})
	if e != nil || len(g[0].Slots) != 1 || len(g[0].Slots[0].Nodes) != 3 {
		t.Fatalf("最后残块/完整GEOS：%v %v", g, e)
	}
	for n, node := range g[0].Slots[0].Nodes {
		if node.NodeID != uint32(n) || len(node.Primitives) != 1 || !reflect.DeepEqual(node.Primitives[0].Indices, []uint16{0, 0, 0}) || len(node.ShadeUV) != 1 {
			t.Fatal("原node/receiver/primitive不符", node)
		}
		if n < 2 {
			if len(node.Materials) != 2 || node.Materials[0].CoordID != 0 || node.Materials[1].CoordID != 1 || node.Materials[0].UV[0] != (Vec2{.125, .25}) || node.Materials[1].UV[0] != (Vec2{.75, .875}) || node.Materials[0].TextureObject != (TextureObjectKey{1}) || node.Materials[1].TextureObject != (TextureObjectKey{2}) {
				t.Fatal("全层/UV/真实纹理域不符")
			}
		} else if len(node.Materials) != 0 {
			t.Fatal("零层GEOS被造层")
		}
	}
	if multi.Info().Key != key {
		t.Fatal("实例污染源prototype")
	}
	for y := int32(5); y <= 6; y++ {
		for x := int32(8); x <= 9; x++ {
			q, _ := compiled.Point(PointID(uint32(y)*10 + uint32(x)))
			if q.Display.Code != 14 {
				t.Fatal("F display被当成替换域0")
			}
		}
	}
}

func TestR9SpecialBaseGroundAndColdHotReference(t *testing.T) {
	state, s, _, _ := r9Fixture(t)
	r9CheckStage(t, state, 0)
	for i, edit := range []struct {
		id    PointID
		delta int
	}{{21, 256}, {25, 256}, {25, -256}, {25, 256}, {12, 128}, {21, 128}} {
		state, s, _, _ = r9Apply(t, state, s, edit.id, edit.delta)
		r9CheckStage(t, state, i+1)
	}
	t.Run("非正方形仅偏移一次", func(t *testing.T) {
		l, s := rsnapshot(t, 9, 9, Vec2{})
		r := special.RawRecord{TypeID: special.FourCC{'S', 'P', '0', '1'}, X: 1, Y: 1}
		d := r9Definition(t, l, s, []special.RawRecord{r}, []special.FootprintInput{r9Footprint(6, 10)})
		src := rsource(t, []Vec3{{160, -96, 0}}, []Vec3{{0, 0, 1}}, 1, 4)
		state, _, _ := r9Cold(t, l, s, d, KKWEEditorPreviewProfile(), src)
		before, _ := state.ExportChunks([]ChunkID{0})
		if before[0].Slots[0].Nodes[0].Position[0] != (Vec3{128, 128, 0}) {
			t.Fatal("H/W交叉偏移错误")
		}
		next, _, _, _ := r9Apply(t, state, s, 10, 256)
		after, _ := next.ExportChunks([]ChunkID{0})
		if after[0].Slots[0].Nodes[0].Position[0][0] != 128 || after[0].Slots[0].Nodes[0].Position[0][1] != 128 {
			t.Fatal("warm累计偏移")
		}
	})
	t.Run("真实41点独立表", func(t *testing.T) {
		l, s := rsnapshot(t, 17, 17, Vec2{-1024, -1024})
		for i := range s.View.Points {
			s.View.Points[i][6] = 0xf2
		}
		r := special.RawRecord{TypeID: special.FourCC{'Y', 'C', 'x', '1'}, DiskValue: 42, X: 8, Y: 8}
		d := r9Definition(t, l, s, []special.RawRecord{r}, []special.FootprintInput{r9Footprint(8, 8)})
		var p, n []Vec3
		for _, v := range r9RealRows {
			p = append(p, v.source)
			n = append(n, Vec3{0, 0, 1})
		}
		state, _, _ := r9Cold(t, l, s, d, KKWEEditorPreviewProfile(), rsource(t, p, n, 1, 4))
		owner := ChunkID(10)
		c := pageGet(state.chunks, uint32(owner))
		if len(c.slots) != 1 {
			t.Fatal("真实控点槽缺失")
		}
		for i, v := range r9RealRows {
			for j, b := range v.cold {
				got := c.slots[0].geometry.Nodes[0].Position[i][j]
				if math.Float32bits(got) != b {
					t.Fatalf("真实cold点%d分量%d got=%08x(%g) want=%08x(%g)，source=%v，base=%v，anchor=%v", i, j, math.Float32bits(got), got, b, math.Float32frombits(b), v.source, c.slots[0].base[0][i], c.slots[0].anchor)
				}
			}
			if c.slots[0].cold[0][i].points != v.reads {
				t.Fatalf("真实全读域点%d got=%v want=%v", i, c.slots[0].cold[0][i].points, v.reads)
			}
		}
		out, _, _, _ := r9Apply(t, state, s, 180, 256)
		after := pageGet(out.chunks, uint32(owner))
		changed := 0
		for i, v := range r9RealRows {
			got := math.Float32bits(after.slots[0].geometry.Nodes[0].Position[i][2])
			if got != v.hotZ {
				t.Fatalf("真实hot点%d got%08x want%08x", i, got, v.hotZ)
			}
			if got != v.cold[2] {
				changed++
			}
		}
		if changed != 10 {
			t.Fatal("外覆盖控点实际变化数", changed)
		}
	})
}

func TestR9SpecialSeamOriginLocatorReference(t *testing.T) {
	state, _, _, _ := r9Fixture(t)
	chunks := map[ChunkID]*chunkState{}
	for _, id := range state.layout.ColdChunkOrder() {
		chunks[id] = pageGet(state.chunks, uint32(id))
	}
	got, e := specialSlotLookup(state.layout, chunks, state.special, 4, 3)
	if e != nil || got != &chunks[0].slots[0] {
		t.Fatalf("跨chunk未按首runtime原点定位：%v %p", e, got)
	}
	legacy, e := specialSlotLookup(state.layout, chunks, nil, 4, 3)
	if e != nil || legacy != nil {
		t.Fatal("夹具未区别只按query chunk的错误")
	}
	first := chunks[0].slots[0]
	first.plan.special = false
	chunks[0] = &chunkState{slots: []slotState{first, chunks[0].slots[0], chunks[0].slots[1]}}
	got, e = specialSlotLookup(state.layout, chunks, state.special, 4, 3)
	if e != nil || got != &chunks[0].slots[0] {
		t.Fatal("origin后没有按槽原序首命中")
	}
	l, s := rsnapshot(t, 9, 9, Vec2{})
	r := special.RawRecord{TypeID: special.FourCC{'S', 'P', '0', '1'}, X: 1, Y: 1}
	d := r9Definition(t, l, s, []special.RawRecord{r}, []special.FootprintInput{r9Footprint(3, 3)})
	small, _, _ := r9Cold(t, l, s, d, KKWEEditorPreviewProfile(), rsource(t, []Vec3{{48, -48, 0}}, []Vec3{{0, 0, 1}}, 1, 4))
	if _, ok, _ := d.FirstAtCell(0, 0); ok {
		t.Fatal("倒向覆盖被归一")
	}
	g, _ := small.ExportChunks([]ChunkID{0})
	if len(g[0].Slots) != 1 || g[0].Slots[0].Range != ([4]uint32{1, 1, 0, 0}) {
		t.Fatal("倒向slot丢失")
	}
	// 非normal门顶点保冷合并结果，warm不重跑coldSeams；由直接旧主核有序seam算术。
	if state.SpecialRuntime() != state.Clone().SpecialRuntime() {
		t.Fatal("Clone复制不可变事实")
	}
}

func TestR9SpecialHeightDependenciesCOWAndRestore(t *testing.T) {
	state, s, _, _ := r9Fixture(t)
	state, s, _, _ = r9Apply(t, state, s, 21, 256)
	closure, e := state.HeightDependencies().Query([]PointID{25})
	if e != nil || containsChunk(closure.NativeVisits, 0) || !containsChunk(closure.ReverseVisits, 0) || !containsChunk(closure.Execution, 0) {
		t.Fatalf("外footprint读取未进owner反向：%+v %v", closure, e)
	}
	state, s, _, _ = r9Apply(t, state, s, 25, 256)
	cp, snap := state.Clone(), s
	held, _ := cp.ExportChunks(nil)
	oldInfo := cp.Info()
	var tail []UpdateInput
	for _, edit := range []struct {
		id    PointID
		delta int
	}{{25, -256}, {25, 256}, {12, 128}, {21, 128}} {
		var in UpdateInput
		var patch HeightPatch
		far := pageGet(state.chunks, 3)
		state, s, in, patch = r9Apply(t, state, s, edit.id, edit.delta)
		tail = append(tail, in)
		if patch.CopiedBytes == 0 {
			t.Fatal("局部COW账本不符")
		}
		if pageGet(state.chunks, 3) != far {
			t.Fatal("无依赖的远chunk被复制")
		}
	}
	replay := cp.Clone()
	for _, in := range tail {
		out, e := HeightUpdate(replay, in)
		if e != nil {
			t.Fatal(e)
		}
		replay = out.Next
	}
	if replay.Info() != state.Info() || cp.Info() != oldInfo || reflect.DeepEqual(s.View.Points, snap.View.Points) || replay.SpecialRuntime() != cp.SpecialRuntime() {
		t.Fatal("CP3四尾到7不是完整暖恢复")
	}
	r9CheckStage(t, replay, 6)
	again, _ := cp.ExportChunks(nil)
	if !reflect.DeepEqual(held, again) {
		t.Fatal("旧CP或Export被回写")
	}
	noop := UpdateInput{Before: s, Next: s.Stamp, Limits: rlimits()}
	n, e := HeightUpdate(state, noop)
	if e != nil || n.Next.Info() != state.Info() || n.CopiedBytes != 0 {
		t.Fatal("Noop误改几何", e)
	}
	noop.Next.Revision++
	n, e = HeightUpdate(state, noop)
	if e != nil || n.Next.Info().DerivedKey != state.Info().DerivedKey || len(n.Touched) != 0 {
		t.Fatal("对象only误跑special高度", e)
	}
	material := s.View.Points[0]
	after := material
	after[5] = 1
	mi := UpdateInput{Before: s, Next: s.Stamp, Changes: []PointChange{{0, material, after}}, Limits: rlimits()}
	mi.Next.Revision++
	mi.Before.View.Patch = map[uint32][7]byte{0: after}
	mo, e := HeightUpdate(state, mi)
	if e != nil || len(mo.Touched) != 0 {
		t.Fatal("纹理only误重建special", e)
	}
	t.Run("实际special远端18bit别名", func(t *testing.T) {
		l, s := rsnapshot(t, 262144, 2, Vec2{-32768, -32768})
		r := special.RawRecord{TypeID: special.FourCC{'S', 'P', '0', '1'}, X: 770, Y: 0}
		d := r9Definition(t, l, s, []special.RawRecord{r}, []special.FootprintInput{r9Footprint(4, 4)})
		profile := KKWEEditorPreviewProfile()
		profile.ColdSeam = false
		state, _, _ := r9Cold(t, l, s, d, profile, rsource(t, []Vec3{{-64.0625, 0, 0}}, []Vec3{{0, 0, 1}}, 1, 4))
		q := PointID(262144 + 259)
		closure, e := state.HeightDependencies().Query([]PointID{q})
		hasFar := false
		for _, point := range closure.QualificationPoints {
			if point == q {
				hasFar = true
			}
		}
		if e != nil || containsChunk(closure.NativeVisits, 192) || !containsChunk(closure.ReverseVisits, 192) || !hasFar {
			t.Fatalf("special别名完整资格缺门：%v %d %v", closure.ReverseVisits, len(closure.QualificationPoints), e)
		}
		out, _, _, _ := r9Apply(t, state, s, q, 128)
		g, _ := out.ExportChunks([]ChunkID{192})
		pos := rworld(Vec3{-128.0625, 64, 0}, Vec3{256, -32768, 0})
		u := rf(rd(rs(r32(pos[0]), rr(256)), rr(128)))
		v := rf(rd(rs(r32(pos[1]), rr(-32768)), rr(128)))
		want := rf(rm(rm(rr(32), r32(v)), r32(u)))
		if math.Float32bits(g[0].Slots[0].Nodes[0].Position[0][2]) != math.Float32bits(want) {
			t.Fatal("special别名插值字面参考不符")
		}
	})
}

func TestR9SpecialBudgetAndGeometryIdentity(t *testing.T) {
	state, s, sel, res := r9Fixture(t)
	before := state.Info()
	exported, _ := state.ExportChunks([]ChunkID{0})
	input := ColdInput{state.layout, s, sel, res, Limits{1, 1}}
	if next, e := CompileCold(input); e == nil || next != nil {
		t.Fatal("冷预算失败没有原子拒绝")
	}
	bad := rupdate(t, state, s, []PointID{25}, 256)
	bad.Limits.MaxExportBytes = 1
	if out, e := HeightUpdate(state, bad); e == nil || out.Next != nil {
		t.Fatal("窄导出预算漏门")
	}
	bad = rupdate(t, state, s, []PointID{25}, 256)
	bad.Changes[0].After[6]++
	bad.Before.View.Patch[25] = bad.Changes[0].After
	if out, e := HeightUpdate(state, bad); e == nil || out.Next != nil {
		t.Fatal("拓扑变更未拒绝")
	}
	if state.Info() != before {
		t.Fatal("失败污染旧state")
	}
	// 相同draw正文、不同盘诊断必须保ChunkGeometry.Key；完整逻辑身份仍不同。
	f := r9Footprint(8, 8)
	r := special.RawRecord{TypeID: special.FourCC{'S', 'P', '0', '1'}, DiskValue: 42, X: 3, Y: 2}
	none := special.RawRecord{TypeID: special.FourCC{'N', 'O', 'N', 'E'}, DiskValue: 17, X: 1, Y: 1}
	d := r9Definition(t, state.layout, s, []special.RawRecord{r, none, r}, []special.FootprintInput{f, {Kind: special.PathTexNone, FieldSourceKey: special.Key{6}}, f})
	other, _, _ := r9Cold(t, state.layout, s, d, KKWEEditorPreviewProfile(), res.Models[0].Source)
	g, _ := other.ExportChunks([]ChunkID{0})
	if g[0].Key != exported[0].Key || state.Info().Key == other.Info().Key {
		t.Fatal("盘身份与最终几何键未分域")
	}
	exported[0].Slots[0].Nodes[0].Position[0][2] = 999
	again, _ := state.ExportChunks([]ChunkID{0})
	if again[0].Slots[0].Nodes[0].Position[0][2] != 0 {
		t.Fatal("Export不是自有深复制")
	}
	t.Run("共享目录不重复归实例", func(t *testing.T) {
		r := special.RawRecord{TypeID: special.FourCC{'S', 'P', '0', '1'}, X: 7, Y: 2}
		var costs [2]Cost
		var directories [2]special.Cost
		for n, size := range []uint32{8, 256} {
			d := r9Definition(t, state.layout, s, []special.RawRecord{r}, []special.FootprintInput{r9Footprint(size, size)})
			other, _, _ := r9Cold(t, state.layout, s, d, KKWEEditorPreviewProfile(), res.Models[0].Source)
			if other.Info().SlotCount != 0 || other.SpecialRuntime() != d {
				t.Fatal("范围拒绝或共享绑定不符")
			}
			costs[n], directories[n] = other.Cost(), d.Info().Cost
		}
		if costs[0] != costs[1] || directories[1].OwnedBytes <= directories[0].OwnedBytes || directories[1].ImagePixels != 65536 {
			t.Fatal("不可变RGBA目录被重复计入State或漏记目录")
		}
	})
	sources := res.Models[0].Source.Info().Key
	badRes := res
	badRes.Textures = nil
	if out, e := CompileCold(ColdInput{state.layout, s, sel, badRes, rlimits()}); e == nil || out != nil || sources != res.Models[0].Source.Info().Key {
		t.Fatal("晚绑定失败污染源")
	}
}

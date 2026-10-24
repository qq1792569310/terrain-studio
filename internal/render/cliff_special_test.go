package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
)

const r9CPUDoc = "R9特殊源真实作者CPU"

func r9CPUDecode(t *testing.T, s string) []byte {
	t.Helper()
	b, e := hex.DecodeString(s)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func r9CPUPoints(rev int, joint bool) [][7]byte {
	p := make([][7]byte, 81)
	for i := range p {
		p[i] = [7]byte{0, 32, 0, 0, 0, 0, 2}
	}
	if rev >= 2 {
		p[21][1] = 33
	}
	if rev == 3 || rev >= 5 {
		p[25][1] = 33
	}
	if rev >= 6 {
		p[12][0] = 128
	}
	if rev >= 7 {
		p[21][0] = 128
	}
	if joint {
		p[0][4] = 0x20
		for _, i := range []int{54, 55, 63, 64} {
			binary.LittleEndian.PutUint16(p[i][2:4], 8320)
			p[i][4] |= 0x40
		}
	}
	return p
}
func r9CPUWork(t *testing.T) string {
	t.Helper()
	root, e := os.Getwd()
	if e != nil {
		t.Fatal(e)
	}
	for {
		if b, e := os.ReadFile(filepath.Join(root, "go.mod")); e == nil && bytes.Contains(b, []byte("module terrainstudiokaijuv3")) {
			break
		}
		next := filepath.Dir(root)
		if next == root {
			t.Fatal("未找到V3根")
		}
		root = next
	}
	base := filepath.Join(root, "tmp")
	if e = os.MkdirAll(base, 0o755); e != nil {
		t.Fatal(e)
	}
	dir, e := os.MkdirTemp(base, "r9-cpu-author-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		absolute, e := filepath.Abs(dir)
		rel, re := filepath.Rel(base, absolute)
		if e != nil || re != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) || !strings.HasPrefix(filepath.Base(absolute), "r9-cpu-author-") {
			t.Error("拒绝越界清理")
			return
		}
		if e = os.RemoveAll(absolute); e != nil {
			t.Error(e)
		}
	})
	return dir
}
func r9CPUMeta(d *editdoc.Document, name string) editdoc.Meta {
	return editdoc.Meta{CommandID: name, ExpectedRevision: d.State().Revision}
}
func r9CPUSource() []byte {
	w := func(n uint32) []byte { return binary.LittleEndian.AppendUint32(nil, n) }
	chunk := func(tag string, b []byte) []byte { return append(append([]byte(tag), w(uint32(len(b)))...), b...) }
	part := func(tag string, n uint32, b []byte) []byte { return append(append([]byte(tag), w(n)...), b...) }
	out := append([]byte("MDLX"), chunk("VERS", w(800))...)
	tex := make([]byte, 536)
	copy(tex[4:], "special-ordinary.blp")
	binary.LittleEndian.PutUint32(tex[268:], 11)
	out = append(out, chunk("TEXS", tex)...)
	var materials []byte
	for _, count := range []int{2, 1, 0} {
		b := append(make([]byte, 8), []byte("LAYS")...)
		b = append(b, w(uint32(count))...)
		for i := 0; i < count; i++ {
			tid, coord := uint32(i), uint32(i)
			if count == 1 {
				tid, coord = 1, 0
			}
			for _, v := range []uint32{28, 2, 0, tid, 0xffffffff, coord, 0x3f800000} {
				b = append(b, w(v)...)
			}
		}
		materials = append(materials, w(uint32(len(b)+4))...)
		materials = append(materials, b...)
	}
	out = append(out, chunk("MTLS", materials)...)
	var geos []byte
	for g, p := range [][3]float32{{128, -128, 0}, {128, 384, 0}, {256, -128, 0}} {
		var pos, norm []byte
		for _, f := range p {
			pos = append(pos, w(math.Float32bits(f))...)
		}
		for _, f := range [3]float32{0, 0, 1} {
			norm = append(norm, w(math.Float32bits(f))...)
		}
		b := part("VRTX", 1, pos)
		b = append(b, part("NRMS", 1, norm)...)
		b = append(b, part("PTYP", 1, w(1))...)
		b = append(b, part("PCNT", 1, w(1))...)
		b = append(b, part("PVTX", 1, []byte{0, 0})...)
		b = append(b, part("GNDX", 1, []byte{0})...)
		b = append(b, part("MTGC", 0, nil)...)
		b = append(b, part("MATS", 0, nil)...)
		b = append(b, w(uint32(g))...)
		b = append(b, make([]byte, 40)...)
		uvs := [][2]float32{{.125, .125}, {.875, .875}}
		if g == 1 {
			uvs = [][2]float32{{.375, .625}}
		}
		if g == 2 {
			uvs = [][2]float32{{.625, .375}}
		}
		b = append(b, []byte("UVAS")...)
		b = append(b, w(uint32(len(uvs)))...)
		for _, uv := range uvs {
			b = append(b, part("UVBS", 1, append(w(math.Float32bits(uv[0])), w(math.Float32bits(uv[1]))...))...)
		}
		geos = append(geos, w(uint32(len(b)+4))...)
		geos = append(geos, b...)
	}
	return append(out, chunk("GEOS", geos)...)
}
func r9CPUFlat(c [4]byte, full bool) []rendering.TextureMipRGBA {
	var levels []rendering.TextureMipRGBA
	for n := uint32(256); ; n = max(1, n/2) {
		levels = append(levels, rendering.TextureMipRGBA{Width: n, Height: n, Pixels: bytes.Repeat(c[:], int(n*n))})
		if !full || n == 1 {
			return levels
		}
	}
}

func r9CPUFixture(t *testing.T, joint bool) (*editdoc.Document, InitialScene) {
	t.Helper()
	points := r9CPUPoints(1, joint)
	raw := r9CPUDecode(t, r9CPUW3EHex)
	for i, p := range points {
		copy(raw[45+i*7:], p[:])
	}
	doo := r9CPUDecode(t, r9CPUDOOHex)
	dir := r9CPUWork(t)
	path := filepath.Join(dir, "author.w3x")
	archive, e := mpq.Create(path, 4096)
	if e != nil {
		t.Fatal(e)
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
	archive, e = mpq.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	for _, m := range []struct {
		name string
		data []byte
	}{{"war3map.w3e", raw}, {"war3map.doo", doo}} {
		got, err := archive.Read(m.name)
		if err != nil || !bytes.Equal(got, m.data) {
			t.Fatal("作者归档前置完整读回", m.name, err)
		}
	}
	if e = archive.Close(); e != nil {
		t.Fatal(e)
	}
	process, e := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if e != nil {
		t.Fatal(e)
	}
	rules := editdoc.BrushRules{ID: "R9CPU受信小域", MinHeight: -512, MaxHeight: 1536, MaxSlope: 60, SmoothNormal: [2]float32{1, 1}, SmoothReverse: [2]float32{1, 1}}
	rules.TextureWeights[0] = 1
	policy := func(in editdoc.TerrainIntent) error {
		if in.View == nil {
			if len(in.Points) == 0 && len(in.DirtyChunks) == 0 {
				return nil
			}
			return errors.New("缺完整View")
		}
		info, e := in.View.Info()
		if e != nil {
			return e
		}
		if info.DocID != r9CPUDoc || info.Width != 9 || info.Height != 9 {
			return errors.New("policy身份不同")
		}
		for _, p := range in.Points {
			b, a, e := in.View.Point(p.X, p.Y)
			if e != nil || b != p.Before || a != p.After {
				return errors.New("候选View不同于完整delta")
			}
		}
		return nil
	}
	doc, e := editdoc.Open(path, editdoc.OpenOptions{DocumentID: r9CPUDoc, WorkDir: dir, BrushRules: &rules, Random: process, TerrainPolicy: policy})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := doc.Close(); e != nil {
			t.Error(e)
		}
	})
	height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{91}})
	if e != nil {
		t.Fatal(e)
	}
	records := []special.RawRecord{{TypeID: special.FourCC{'S', 'P', '0', '1'}, DiskValue: 0xffffffff, X: 3, Y: 2}, {TypeID: special.FourCC{'N', 'O', 'N', 'E'}, DiskValue: 17, X: 1, Y: 1}, {TypeID: special.FourCC{'S', 'P', '0', '1'}, DiskValue: 42, X: 3, Y: 2}}
	image := bytes.Repeat([]byte{0, 0, 255, 0}, 64)
	foot := special.FootprintInput{Kind: special.PathTexImage, FieldSourceKey: special.Key{92}, ImageSourceKey: special.Key{93}, EncodedSHA: special.Key(sha256.Sum256(image)), Width: 8, Height: 8, RGBA: image}
	definition, e := special.Compile(special.Input{Identity: special.Identity{DocumentID: r9CPUDoc, W3ESHA: special.Key(sha256.Sum256(raw)), DOOTailSHA: special.Key(sha256.Sum256(doo[16:])), Width: 9, Height: 9}, CapturedRevision: 1, Points: points, Height: height, Records: records, Footprints: []special.FootprintInput{foot, {Kind: special.PathTexNone, FieldSourceKey: special.Key{94}}, foot}, Limits: special.Limits{MaxRecords: 3, MaxImagePixels: 128, MaxValidationPoints: 32, MaxOwnedBytes: 1 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	pathRules := editdoc.PathingRules{DocID: r9CPUDoc, Revision: 1, ID: "R9CPU同一runtime", Bounds: [4][2]float32{{0, 0}, {1024, 0}, {0, 1024}, {1024, 1024}}, Ground: []editdoc.GroundPathingRule{{ID: [4]byte{'T', '0', '0', '0'}, Buildable: 1, Walkable: 1, Flyable: 1}}, SpecialRuntime: definition}
	if joint {
		pathRules.Water = editdoc.WaterPathingRule{Present: true, Height: 0, DeepLevelPathing: 50, Special: 0}
	}
	for _, rec := range records {
		pathRules.TerrainDoodads = append(pathRules.TerrainDoodads, editdoc.TerrainDoodadPathingRule{TypeID: [4]byte(rec.TypeID), Variation: rec.DiskValue, X: rec.X, Y: rec.Y})
	}
	if e = doc.BindPathingRules(pathRules); e != nil {
		t.Fatal(e)
	}
	s := testScene(9)
	s.DocID = r9CPUDoc
	s.ModelState.DocID = r9CPUDoc
	s.Models = nil
	s.Objects = nil
	s.Terrain.Center = [2]float32{}
	s.Terrain.Points = points
	s.Terrain.GroundTiles = []uint32{binary.LittleEndian.Uint32([]byte("T000"))}
	s.Textures = []TextureAsset{{Key: AssetKey{1}, Sampling: SamplingNativeGroundSingleLevel, Levels: r9CPUFlat([4]byte{20, 40, 80, 255}, false)}}
	s.Ground = []GroundTexture{{TileID: s.Terrain.GroundTiles[0], Texture: AssetKey{1}, Columns: 4}}
	layout, e := cliff.CompileLayout(cliff.GridInput{Width: 9, Height: 9})
	if e != nil {
		t.Fatal(e)
	}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: r9CPUDoc, Revision: 1, SourceSHA: sha256.Sum256(raw)}, Ground: height.Ground(), View: water.GroundView{Width: 9, Height: 9, Points: points, Deformation: water.GroundDeformationInactive}}
	limits := cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
	ids := []cliff.FourCC{{'T', '0', '0', '0'}}
	plan, e := cliff.PlanSelection(cliff.SelectionInput{Layout: layout, Snapshot: snapshot, GroundIDs: ids, CliffIDs: []cliff.FourCC{{'C', 'L', 'F', '0'}}, Profile: cliff.KKWEEditorPreviewProfile(), Limits: limits, SpecialRuntime: definition, SpecialModels: []special.ModelRule{{TypeID: records[0].TypeID, File: "r9-special", NumVar: 1, FileSourceKey: special.Key{95}, NumVarSourceKey: special.Key{96}}}})
	if e != nil {
		t.Fatal(e)
	}
	var rows []cliff.CliffTypeRow
	for _, r := range plan.RequiredCliffTypes() {
		tile := cliff.CliffTileField{Kind: cliff.CliffTileID, ID: ids[0]}
		rows = append(rows, cliff.CliffTypeRow{PaletteIndex: r.PaletteIndex, ID: r.ID, GroundTile: tile, UpperTile: tile, TexturePath: "fixture.blp", ModelStem: "unused", RampStem: "unused-ramp"})
	}
	step, e := cliff.BeginSelection(plan, rows)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; step.Selection == nil && i < 128; i++ {
		if len(step.Probes) != 1 {
			t.Fatal("选择probe非单笔")
		}
		p := step.Probes[0]
		step, e = cliff.AdvanceSelection(step.Cursor, []cliff.ModelPresence{{ProbeID: p.ID, Path: p.Path, Present: true}})
		if e != nil {
			t.Fatal(e)
		}
	}
	if step.Selection == nil || len(step.Selection.ModelRequests()) != 1 {
		t.Fatal("实际特殊模型请求未闭")
	}
	modelBytes := r9CPUSource()
	source, e := mdx.CompileTerrainSource(modelBytes, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	resources := cliff.Resources{}
	for _, m := range step.Selection.ModelRequests() {
		if m.RequestedPath != "r9-special.mdl" || m.CliffTypeIndex != 0 || m.Ramp || m.Variation != 0 {
			t.Fatal("冷路径/ID11类型域不同", m)
		}
		resources.Models = append(resources.Models, cliff.ModelResource{ID: m.ID, Source: source})
		for _, r := range source.TextureRequirements() {
			resources.Textures = append(resources.Textures, cliff.TextureBinding{Model: m.ID, TextureID: r.TextureID, Object: cliff.TextureObjectKey{byte(50 + r.TextureID)}})
		}
	}
	state, e := cliff.CompileCold(cliff.ColdInput{Layout: layout, Snapshot: snapshot, Selection: step.Selection, Resources: resources, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	s.Cliffs = &CliffSource{Key: AssetKey(sha256.Sum256(modelBytes)), State: state, Ground: height.Ground(), Profile: DefaultCliffProfile(), ColdCatalogBytes: uint64(len(modelBytes)) + source.Info().RetainedBytes + definition.Info().Cost.OwnedBytes + 4096, RuntimeGround: append([]GroundTexture(nil), s.Ground...), RuntimeGroundObjects: []cliff.TextureObjectKey{{80}}}
	for i, c := range [][4]byte{{180, 80, 40, 128}, {40, 160, 220, 128}} {
		flags := uint32(14)
		if i == 1 {
			flags = 17
		}
		key := AssetKey{byte(100 + i)}
		s.Textures = append(s.Textures, TextureAsset{Key: key, Sampling: SamplingNativeCliff, NativeSamplerFlags: flags, Levels: r9CPUFlat(c, true)})
		s.Cliffs.Textures = append(s.Cliffs.Textures, CliffTextureBinding{ObjectKey: cliff.TextureObjectKey{byte(50 + i)}, Texture: key, NativeSamplerFlags: flags, SourceKey: LogicalSourceKey{byte(100 + i)}})
	}
	for _, a := range s.Textures {
		for _, m := range a.Levels {
			s.Cliffs.ColdCatalogBytes += uint64(len(m.Pixels))
		}
	}
	if joint {
		wet := r5Scene(9, false)
		s.Water = wet.Water
		s.Water.GroundRules.MaxHeight = 1536
		s.Water.Definitions[0].DepthRGBA[0] = [4]byte{0, 0, 0, 255}
		s.Water.Definitions[0].DepthRGBA[1] = [4]byte{255, 255, 255, 255}
		r5RefreshSource(s.Water)
		for _, a := range wet.Textures {
			if a.Sampling == SamplingNativeWater {
				s.Textures = append(s.Textures, a)
				s.Cliffs.ColdCatalogBytes += uint64(len(a.Levels[0].Pixels))
			}
		}
		s = r7Attach(t, s, r7Texture(14, [4]byte{255, 0, 0, 128}), BlightOrdinary, false)
	}
	return doc, s
}

// 只运输真实作者delta；kind已由本夹具限定为low14，不复制C资格/分类算法。
func r9CPUTransport(t *testing.T, d editdoc.ChangeSet) ChangeSet {
	t.Helper()
	if d.Noop || d.Replayed || d.DocID != r9CPUDoc || d.Revision != d.BaseRevision+1 {
		t.Fatal("真实作者delta缺完整版本", d)
	}
	out := ChangeSet{DocID: d.DocID, BaseRevision: d.BaseRevision, Revision: d.Revision, TerrainChanges: TerrainChangeHeightLow14}
	for _, p := range d.Points {
		out.Terrain = append(out.Terrain, TerrainPointChange{Index: uint32(p.Y*9 + p.X), Before: p.Before, After: p.After})
	}
	for _, c := range d.DirtyChunks {
		var m DirtyMask
		if c.Mask&editdoc.DirtyGeometry != 0 {
			m |= DirtyGeometry | DirtyNormals | DirtyShadeReceiver
		}
		if c.Mask&editdoc.DirtyCliff != 0 {
			m |= DirtyCliff
		}
		if c.Mask&editdoc.DirtyWater != 0 {
			m |= DirtyWater
		}
		if c.Mask&editdoc.DirtyBounds != 0 {
			m |= DirtyBounds
		}
		if c.Mask&editdoc.DirtyGroundedObjects != 0 {
			m |= DirtyGroundedObjects
		}
		if m != 0 {
			out.Dirty = append(out.Dirty, DirtyChunk{X: uint32(c.X), Y: uint32(c.Y), Mask: m})
		}
	}
	return out
}
func r9CPUHeight(t *testing.T, d *editdoc.Document, name string, x, y int, n int32) ChangeSet {
	t.Helper()
	change, e := d.Apply(r9CPUMeta(d, name), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{x, y, x, y}, DeltaRaw: n}}})
	if e != nil {
		t.Fatal(e)
	}
	return r9CPUTransport(t, change)
}
func r9CPUCheckBits(t *testing.T, state *cliff.State, rev int) {
	t.Helper()
	chunks, e := state.ExportChunks([]cliff.ChunkID{0})
	if e != nil || len(chunks) != 1 || len(chunks[0].Slots) != 2 {
		t.Fatal("特殊槽导出不完整", e)
	}
	for si, slot := range chunks[0].Slots {
		if len(slot.Nodes) != 3 || slot.SlotID != uint32(si) || slot.Range != [4]uint32{2, 3, 3, 4} || slot.Ramp || slot.Merged {
			t.Fatal("GEOS缺失")
		}
		for i, node := range slot.Nodes {
			if node.SourceGEOS != uint32(i) || len(node.Position) != 1 || len(node.Materials) != []int{2, 1, 0}[i] || len(node.Primitives) != 1 || node.Primitives[0].NativeTopology != 0 || !reflect.DeepEqual(node.Primitives[0].Indices, []uint16{0}) {
				t.Fatal("原GEOS身份不同")
			}
			for layer, m := range node.Materials {
				tid, coord := uint32(layer), uint32(layer)
				if i == 1 {
					tid, coord = 1, 0
				}
				if m.SourceMaterial != uint32(i) || m.SourceLayer != uint32(layer) || m.TextureID != tid || m.CoordID != coord || m.TextureObject != (cliff.TextureObjectKey{byte(50 + tid)}) {
					t.Fatal("原层序/UV/ID11逻辑对象身份改变", i, layer, m)
				}
			}
			for a := 0; a < 3; a++ {
				if math.Float32bits(node.Position[0][a]) != r9CPUPositionBits[rev-1][i][a] || math.Float32bits(node.Normal[0][a]) != r9CPUNormalBits[rev-1][i][a] {
					t.Fatal("独立A字面位置/normal bits不同", rev, i, a, node.Position, node.Normal)
				}
			}
		}
	}
	for a := 0; a < 3; a++ {
		lo, hi := float32(math.Inf(1)), float32(math.Inf(-1))
		for i := 0; i < 3; i++ {
			v := math.Float32frombits(r9CPUPositionBits[rev-1][i][a])
			lo = min(lo, v)
			hi = max(hi, v)
		}
		if chunks[0].GeometryBounds.Min[a] != lo || chunks[0].GeometryBounds.Max[a] != hi {
			t.Fatal("全部GEOS union不完整", chunks[0].GeometryBounds)
		}
	}
}

func TestR9SpecialRenderAllGEOSLayersAndOrder(t *testing.T) {
	_, s := r9CPUFixture(t, false)
	s.Shade.ShadowEnabled = true
	r, f := r6Open(t, s)
	r9CPUCheckBits(t, r.TerrainState(), 1)
	if r.TerrainState().SpecialRuntime() != s.Cliffs.State.SpecialRuntime() || r.TerrainState().SpecialRuntime().Info().RuntimeCount != 2 {
		t.Fatal("同一冷runtime被复制/丢失")
	}
	for i, ordinal := range []uint32{0, 2} {
		fact, err := r.TerrainState().SpecialRuntime().Runtime(uint32(i))
		if err != nil || fact.RawOrdinal != ordinal || fact.Variation != 0 || fact.X != 3 || fact.Y != 2 {
			t.Fatal("原序runtime被去重或盘第二uint进入variation", fact, err)
		}
	}
	packet := r6Packet(t, r)
	defer packet.Lease.Release()
	st := r.Status()
	if st.Cliffs.Slots != 2 || st.Cliffs.Nodes != 6 || st.Cliffs.Layers != 6 || st.Cliffs.PrimitiveRuns != 6 || st.Cliffs.ShadeRuns != 6 {
		t.Fatal("实际全GEOS/两层/零层receiver数量不同", st.Cliffs)
	}
	chunk := r.scene.cliffs.chunks[0]
	if len(chunk.slots) != 2 || len(chunk.receivers) != 6 {
		t.Fatal("独立receiver被按layer筛掉")
	}
	for si, slot := range chunk.slots {
		if len(slot.entities) != 3 {
			t.Fatal("原实体层序不同")
		}
		for di, draw := range slot.entities {
			g := f.geometry[draw.geometry]
			sourceIndex := []int{0, 0, 1}[di]
			v := g.vertices[0]
			want := r9CPUPositionBits[0][sourceIndex]
			n := r9CPUNormalBits[0][sourceIndex]
			if len(g.vertices) != 1 || !reflect.DeepEqual(g.indices, []uint32{0}) || draw.topology != 0 || [3]uint32{math.Float32bits(v.Position[0]), math.Float32bits(v.Position[2]), math.Float32bits(v.Position[1])} != want || [3]uint32{math.Float32bits(v.Normal[0]), math.Float32bits(v.Normal[2]), math.Float32bits(v.Normal[1])} != n {
				t.Fatal("GPU登记一次XZY/原point primitive/完整normal不同", si, di, g)
			}
			uv := [][2]float32{{.125, .125}, {.875, .875}, {.375, .625}}[di]
			tid := []int{0, 1, 1}[di]
			if [2]float32(v.UV0) != uv || draw.texture != (AssetKey{byte(100 + tid)}) || draw.object != (cliff.TextureObjectKey{byte(50 + tid)}) || draw.count != 1 {
				t.Fatal("各CoordID UV来源不同")
			}
		}
	}
	for i, draw := range chunk.receivers {
		g := f.geometry[draw.geometry]
		want := r9CPUPositionBits[0][i%3]
		if len(g.vertices) != 1 || !reflect.DeepEqual(g.indices, []uint32{0}) || draw.topology != 0 || draw.count != 1 || [3]uint32{math.Float32bits(g.vertices[0].Position[0]), math.Float32bits(g.vertices[0].Position[2]), math.Float32bits(g.vertices[0].Position[1])} != want {
			t.Fatal("独立receiver原序或零层GEOS丢失", i)
		}
	}
	before := r.Status().Stats.GeometryCreated
	second := r6Packet(t, r)
	second.Lease.Release()
	if r.Status().Stats.GeometryCreated != before {
		t.Fatal("Prepare重编码/重建同值几何")
	}
	if chunk.active.min[0] != -128 || chunk.active.max[0] != 640 || chunk.active.max[0] >= math.Float32frombits(r9CPUPositionBits[0][1][0]) {
		t.Fatal("tight union冒原生active")
	}
}

func TestR9SpecialSparseDeltaCandidateAndFlightLifetime(t *testing.T) {
	for _, late := range []bool{false, true} {
		t.Run(fmt.Sprintf("完整候选晚绑定%v", late), func(t *testing.T) {
			doc, s := r9CPUFixture(t, true)
			f := &r6FailureResources{fakeResources: newFakeResources()}
			r := newRenderer(f, 991)
			r.camera = f.ref()
			v := ViewState{Revision: 1, Width: 128, Height: 96, View: [16]float32{0: -1, 5: -.6, 6: .8, 9: -.8, 10: -.6, 12: 516, 13: 380, 14: -1600, 15: 1}, Projection: [16]float32{0: 1.0 / 512, 5: -1.0 / 384, 10: -1.0 / 4000, 15: 1}, NativeCamera: mdx.ClassicCamera{Present: true, Eye: [3]float32{516, -656, 1508}, Direction: [3]float32{0, .6, -.8}}}
			if e := r.SetView(v); e != nil {
				t.Fatal(e)
			}
			if e := r.Open(s); e != nil {
				t.Fatal(e)
			}
			defer r.Close()
			old := r6Packet(t, r)
			defer old.Lease.Release()
			if r.Status().Water.Quads == 0 || r.scene.blight.source.State.Cost().VertexCount == 0 || r.Status().Cliffs.Nodes == 0 {
				t.Fatal("联合子输入不能空水/空荒芜/空特殊模型")
			}
			push := append([]byte(nil), old.Passes[0].Push...)
			uniform := append([]byte(nil), old.Uploads[1].Source...)
			oldState := r.scene.terrain.state
			oldStateInfo := oldState.Info()
			oldChunk := r.scene.cliffs.chunks[0]
			oldGround := r.scene.chunks[3]
			// 快照深复制正文，避免与活chunk共用切片而掩盖原地污染；完整Ref值保持原样。
			groundSnapshot := oldGround
			groundSnapshot.groups = slices.Clone(oldGround.groups)
			groundSnapshot.shadeVertices = slices.Clone(oldGround.shadeVertices)
			groundSnapshot.shadeIndices = slices.Clone(oldGround.shadeIndices)
			groundGeometry := make(map[rendering.SceneResourceRef]fakeGeometry)
			groundTextures := make(map[AssetKey]rendering.SceneResourceRef)
			rememberGeometry := func(ref rendering.SceneResourceRef) {
				if !ref.Valid() {
					return
				}
				g, ok := f.geometry[ref]
				if !ok {
					t.Fatal("未触ground原真实geometry缺失", ref)
				}
				groundGeometry[ref] = fakeGeometry{vertices: slices.Clone(g.vertices), indices: slices.Clone(g.indices)}
			}
			for i, group := range oldGround.groups {
				groundSnapshot.groups[i].vertices = slices.Clone(group.vertices)
				groundSnapshot.groups[i].indices = slices.Clone(group.indices)
				rememberGeometry(group.geometry)
				ref, ok := r.scene.terrain.textures[group.texture]
				if !ok || !ref.Valid() {
					t.Fatal("未触ground原纹理Ref缺失", group.texture)
				}
				groundTextures[group.texture] = ref
			}
			rememberGeometry(oldGround.shadeGeometry)
			checkGroundResources := func(stage string) {
				for ref, want := range groundGeometry {
					got, ok := f.geometry[ref]
					_, retired := f.retired[ref]
					if !ok || retired || !reflect.DeepEqual(got, want) {
						t.Fatal("未触ground实际geometry/Ref保活被破坏", stage, ref)
					}
				}
				for key, want := range groundTextures {
					got, ok := r.scene.terrain.textures[key]
					_, retired := f.retired[want]
					if !ok || retired || got != want {
						t.Fatal("未触ground实际纹理Ref身份被替换/退休", stage, key)
					}
				}
			}
			oldPhase := append([]WaterPhaseState(nil), r.scene.water.lastPhase...)
			oldStats := r.Status()
			oldRaw := append([][7]byte(nil), r.scene.terrain.source.Points...)
			delta := r9CPUHeight(t, doc, "远域P2", 7, 2, 256)
			if late {
				// 只使既有绑定缓存缺项，逼实际后绑定分配；旧packet的Ref仍真实保活。
				r.target.bindings = make(map[bindingKey]rendering.SceneResourceRef)
			}
			f.armed, f.failBinding = true, late
			if e := r.Apply(delta); !errors.Is(e, r6AllocationFailure) {
				t.Fatal("真实候选失败未命中", e)
			}
			if !late && !f.hitCliff || late && !f.hitBinding || len(f.cliffAllocated) == 0 {
				t.Fatal("失败没有经过真实special候选分配")
			}
			statusAfterFailure := r.Status()
			var changed []string
			for _, check := range []struct {
				name      string
				unchanged bool
			}{
				{"真实内部State身份", r.scene.terrain.state == oldState},
				{"State完整Info", r.scene.terrain.state.Info() == oldStateInfo},
				{"特殊chunk身份", r.scene.cliffs.chunks[0] == oldChunk},
				{"未触ground完整内容和Ref", reflect.DeepEqual(r.scene.chunks[3], groundSnapshot)},
				{"作者接纳版本", statusAfterFailure.AppliedRevision == 1},
				{"ready采样序号", statusAfterFailure.ReadySampleSerial == oldStats.ReadySampleSerial},
				{"完整81点7B镜像", reflect.DeepEqual(r.scene.terrain.source.Points, oldRaw)},
				{"water phase", reflect.DeepEqual(r.scene.water.lastPhase, oldPhase)},
				{"旧packet push正文", bytes.Equal(push, old.Passes[0].Push)},
				{"旧packet uniform正文", bytes.Equal(uniform, old.Uploads[1].Source)},
			} {
				if !check.unchanged {
					changed = append(changed, check.name)
				}
			}
			if len(changed) != 0 {
				t.Fatal("失败污染旧state/ref/完整作者镜像/phase/冻结页", changed)
			}
			checkGroundResources("完整候选失败后")
			for _, ref := range f.allocated {
				if _, ok := f.retired[ref]; !ok {
					t.Fatal("失败候选漏退休", ref)
				}
			}
			f.armed = false
			if e := r.Apply(delta); e != nil {
				t.Fatal("同完整delta不能重试", e)
			}
			if r.Status().CliffUpdate.ReverseVisits == 0 || r.scene.cliffs.chunks[0] == oldChunk || !reflect.DeepEqual(r.scene.chunks[3], groundSnapshot) {
				t.Fatal("footprint外实际reverse/未触chunk复用缺失", r.Status().CliffUpdate)
			}
			checkGroundResources("同完整delta成功重试后")
			next := r6Packet(t, r)
			defer next.Lease.Release()
			if !bytes.Equal(push, old.Passes[0].Push) || !bytes.Equal(uniform, old.Uploads[1].Source) {
				t.Fatal("成功发布改写旧包")
			}
			for _, slot := range oldChunk.slots {
				for _, draw := range slot.entities {
					if _, ok := f.geometry[draw.geometry]; !ok {
						t.Fatal("旧包几何未保活")
					}
				}
			}
		})
	}
}

func TestR9SpecialCheckpointTailAndCatalogIdentity(t *testing.T) {
	doc, s := r9CPUFixture(t, false)
	r, _ := r6Open(t, s)
	for i, p := range [][2]int{{3, 2}, {7, 2}} {
		d := r9CPUHeight(t, doc, fmt.Sprint("P", i+1), p[0], p[1], 256)
		if e := r.Apply(d); e != nil {
			t.Fatal(e)
		}
	}
	r9CPUCheckBits(t, r.TerrainState(), 3)
	basePacket := r6Packet(t, r)
	basePacket.Lease.Release()
	cp, e := r.ExportCliffRecoveryState()
	if e != nil {
		t.Fatal(e)
	}
	shadow, e := r.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	model, e := r.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	originalCP, originalShadow, originalModel := cp.Info(), shadow.Integrity, model.Info()
	var tail []ChangeSet
	for rev := 4; rev <= 7; rev++ {
		var d ChangeSet
		if rev == 4 || rev == 5 {
			var change editdoc.ChangeSet
			var err error
			if rev == 4 {
				change, err = doc.Undo(r9CPUMeta(doc, "UndoP2"))
			} else {
				change, err = doc.Redo(r9CPUMeta(doc, "RedoP2"))
			}
			if err != nil {
				t.Fatal(err)
			}
			d = r9CPUTransport(t, change)
		} else {
			p, n := [2]int{3, 1}, int32(128)
			if rev == 7 {
				p = [2]int{3, 2}
			}
			d = r9CPUHeight(t, doc, fmt.Sprint("tail", rev), p[0], p[1], n)
		}
		if e := r.Apply(d); e != nil {
			t.Fatal(e)
		}
		tail = append(tail, d)
		r9CPUCheckBits(t, r.TerrainState(), rev)
	}
	hot := r6Packet(t, r)
	defer hot.Lease.Release()
	warm := r.TerrainState().Info()
	fresh := s
	fresh.Revision = 7
	fresh.Terrain.Points = r9CPUPoints(7, false)
	fresh.FixedShadowState = &shadow
	fresh.ModelRecovery = model
	fresh.CliffRecovery = cp
	fresh.PendingShadowChanges = tail
	fresh.PendingCliffChanges = tail
	tailSnapshot := make([]ChangeSet, len(tail))
	for i, delta := range tail {
		tailSnapshot[i] = delta
		tailSnapshot[i].Terrain = append([]TerrainPointChange(nil), delta.Terrain...)
		tailSnapshot[i].Dirty = append([]DirtyChunk(nil), delta.Dirty...)
	}
	wrongBefore := append([]ChangeSet(nil), tail...)
	wrongBefore[0].Terrain = append([]TerrainPointChange(nil), tail[0].Terrain...)
	wrongBefore[0].Terrain[0].Before[0] ^= 1
	for _, badTail := range [][]ChangeSet{nil, tail[3:], {tail[1], tail[0], tail[2], tail[3]}, {tail[0], tail[2], tail[3]}, wrongBefore} {
		bad := fresh
		bad.PendingShadowChanges = badTail
		bad.PendingCliffChanges = badTail
		rr := newRenderer(newFakeResources(), 992)
		_ = rr.SetView(testView())
		if err := rr.Open(bad); !errors.Is(err, ErrConflict) || rr.scene != nil {
			t.Fatal("不完整有序tail未拒", err)
		}
		_ = rr.Close()
	}
	for _, mutate := range []func(*InitialScene){
		func(in *InitialScene) { c := *in.Cliffs; c.Key[0] ^= 1; in.Cliffs = &c },
		func(in *InitialScene) { c := *in.Cliffs; c.Profile.MaterialARGB ^= 1; in.Cliffs = &c },
		func(in *InitialScene) {
			c := *in.Cliffs
			c.Textures = append([]CliffTextureBinding(nil), c.Textures...)
			c.Textures[0].SourceKey[0] ^= 1
			in.Cliffs = &c
		},
		func(in *InitialScene) { in.Terrain.Center[0] = 128 },
		func(in *InitialScene) {
			c := *in.Cliffs
			var err error
			c.Ground, err = water.CompileGround(water.GroundRules{MaxHeight: 1664})
			if err != nil {
				t.Fatal(err)
			}
			in.Cliffs = &c
		},
		func(in *InitialScene) {
			c := *in.ModelRecovery
			c.info.Revision = 2
			c.info.Integrity = modelRecoveryIntegrity(&c)
			in.ModelRecovery = &c
		},
		func(in *InitialScene) { in.FixedShadowState = &FixedShadowState{} },
	} {
		bad := fresh
		mutate(&bad)
		rr := newRenderer(newFakeResources(), 993)
		_ = rr.SetView(testView())
		if err := rr.Open(bad); err == nil || rr.scene != nil {
			t.Fatal("错源/profile/三base恢复被接纳")
		}
		_ = rr.Close()
	}
	rr, _ := r6Open(t, fresh)
	if rr.TerrainState().Info() != warm || rr.Status().CliffUpdate.RestoreRevision != 3 || rr.Status().CliffUpdate.ReplayCount != 4 || rr.Status().ShadowRestoreRevision != 3 || rr.Status().ShadowReplayCount != 4 {
		t.Fatal("没有实际CP3四尾到7", rr.Status())
	}
	before, e := rr.ExportModelState()
	if e != nil || before.Info().LastSampleSerial != originalModel.LastSampleSerial {
		t.Fatal("恢复丢模型样本基底")
	}
	p := r6Packet(t, rr)
	defer p.Lease.Release()
	if rr.modelFrame.cliff.hash != r.modelFrame.cliff.hash || rr.modelFrame.cliff.derived != r.modelFrame.cliff.derived {
		t.Fatal("恢复缺冻结完整hash")
	}
	result, e := rr.ExportCliffRecoveryState()
	if e != nil || result.Info().Revision != 7 || result.Info().StateKey == originalCP.StateKey || cp.Info() != originalCP || shadow.Integrity != originalShadow || model.Info() != originalModel || !reflect.DeepEqual(tail, tailSnapshot) {
		t.Fatal("恢复输入被消耗或终态不是7")
	}
	resultShadow, e := rr.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	resultModel, e := rr.ExportModelState()
	if e != nil || resultShadow.Revision != 7 || resultModel.Info().Revision != 7 || resultModel.Info().LastSampleSerial <= originalModel.LastSampleSerial {
		t.Fatal("恢复结果三CP并非完整7/样本未推进", e)
	}
}

// 事前A独立RNE64/f32逐点表；B只核运输/换轴，不调用生产数学造期望。
const r9CPUW3EHex = "573345210b0000004c01000000010000005430303001000000434c463009000000090000000000000000000000002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002002000000000020020000000000200200000000002"
const r9CPUDOOHex = "5733646f080000000b00000000000000000000000300000053503031ffffffff03000000020000004e4f4e45110000000100000001000000535030312a0000000300000002000000"

var r9CPUPositionBits = [7][3][3]uint32{
	{{0x43c00000, 0x43800000, 0x00000000}, {0x44600000, 0x437ffffb, 0x00000000}, {0x43bfffff, 0x43000000, 0x00000000}},
	{{0x43c00000, 0x43800000, 0x42800000}, {0x44600000, 0x437ffffb, 0x00000000}, {0x43bfffff, 0x43000000, 0x00000000}},
	{{0x43c00000, 0x43800000, 0x42800000}, {0x44600000, 0x437ffffb, 0x427ffff6}, {0x43bfffff, 0x43000000, 0x00000000}},
	{{0x43c00000, 0x43800000, 0x42800000}, {0x44600000, 0x437ffffb, 0x00000000}, {0x43bfffff, 0x43000000, 0x00000000}},
	{{0x43c00000, 0x43800000, 0x42800000}, {0x44600000, 0x437ffffb, 0x427ffff6}, {0x43bfffff, 0x43000000, 0x00000000}},
	{{0x43c00000, 0x43800000, 0x42800000}, {0x44600000, 0x437ffffb, 0x427ffff6}, {0x43bfffff, 0x43000000, 0x41fffffc}},
	{{0x43c00000, 0x43800000, 0x42c00000}, {0x44600000, 0x437ffffb, 0x427ffff6}, {0x43bfffff, 0x43000000, 0x41fffffc}},
}
var r9CPUNormalBits = [7][3][3]uint32{
	{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}},
	{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0xbe785b3f, 0x3f785b43}},
	{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0xb41b3909, 0x3f800000}, {0x00000000, 0xbe785b3f, 0x3f785b43}},
	{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0xbe785b3f, 0x3f785b43}},
	{{0x00000000, 0x00000000, 0x3f800000}, {0x00000000, 0xb41b3909, 0x3f800000}, {0x00000000, 0xbe785b3f, 0x3f785b43}},
	{{0x00000000, 0x3dfe05ec, 0x3f7e05ec}, {0x00000000, 0xb41b3909, 0x3f800000}, {0xb2fe05ed, 0xbe785b3f, 0x3f785b43}},
	{{0x00000000, 0x3dfe05ec, 0x3f7e05ec}, {0x00000000, 0xb41b3909, 0x3f800000}, {0xb2fe05ec, 0xbeb3c671, 0x3f6fb345}},
}

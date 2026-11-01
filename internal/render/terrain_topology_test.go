package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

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

type r10LiteralDomain struct {
	Width, Height int
	W3EHex        string
	CliffIDs      []string
	Model         struct {
		MDXHex, SHA256 string
		Bytes          int
	}
	Stages []struct {
		Stage               string
		AuthorRevision      int
		Raw7BHex, RawSHA256 string
		Slots               int
	}
}
type r10Literals struct {
	Main        r10LiteralDomain
	Maintenance struct {
		Width, Height                    int
		W3EHex, ModelMDXHex, ModelSHA256 string
		CliffIDs                         []string
	}
}

func r10Literal(t *testing.T) r10Literals {
	t.Helper()
	var j r10Literals
	if e := json.Unmarshal([]byte(r10FrozenInput), &j); e != nil {
		t.Fatal(e)
	}
	return j
}
func r10Hex(t *testing.T, s string) []byte {
	t.Helper()
	b, e := hex.DecodeString(s)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func r10Mips(color [4]byte, n int) []rendering.TextureMipRGBA {
	var out []rendering.TextureMipRGBA
	for {
		out = append(out, rendering.TextureMipRGBA{Width: uint32(n), Height: uint32(n), Pixels: bytes.Repeat(color[:], n*n)})
		if n == 1 {
			return out
		}
		n = max(1, n/2)
	}
}

// 测试导出仅供同包外的实际Vulkan合同复用真实作者输入；产品构建不含本文件。
func R10TestFixture(t *testing.T, maintenance, multi bool) (*editdoc.Document, InitialScene, *kkwerand.Process) {
	t.Helper()
	lit := r10Literal(t)
	w, h, rawHex, ids, sourceHex := lit.Main.Width, lit.Main.Height, lit.Main.W3EHex, []string{"CLdi"}, lit.Main.Model.MDXHex
	if maintenance {
		w, h, rawHex, ids, sourceHex = lit.Maintenance.Width, lit.Maintenance.Height, lit.Maintenance.W3EHex, lit.Maintenance.CliffIDs, lit.Maintenance.ModelMDXHex
	}
	raw := r10Hex(t, rawHex)
	header := len(raw) - 7*w*h
	if header < 37 {
		t.Fatal("固定W3E头无效")
	}
	points := make([][7]byte, w*h)
	for i := range points {
		copy(points[i][:], raw[header+7*i:header+7*(i+1)])
	}
	origin := [2]float32{math.Float32frombits(binary.LittleEndian.Uint32(raw[header-8:])), math.Float32frombits(binary.LittleEndian.Uint32(raw[header-4:]))}
	dir := r9CPUWork(t)
	mapPath := filepath.Join(dir, "r10-author.w3x")
	archive, e := mpq.Create(mapPath, 4096)
	if e != nil {
		t.Fatal(e)
	}
	doo := []byte{'W', '3', 'd', 'o', 8, 0, 0, 0, 11, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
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
	id := "R10真实层作者主图"
	if maintenance {
		id = "R10真实零净维护"
	}
	rules := editdoc.BrushRules{ID: id + "规则", MinHeight: -512, MaxHeight: 1536, MaxSlope: 60, SmoothNormal: [2]float32{1, 1}, SmoothReverse: [2]float32{1, 1}}
	rules.TextureWeights[0] = 1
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
	def, e := special.Compile(special.Input{Identity: special.Identity{DocumentID: id, W3ESHA: special.Key(sha256.Sum256(raw)), DOOTailSHA: special.Key(sha256.Sum256(doo[16:])), Width: uint32(w), Height: uint32(h)}, CapturedRevision: 1, Points: points, Height: height, Limits: special.Limits{MaxRecords: 1, MaxImagePixels: 1, MaxValidationPoints: 1 << 20, MaxOwnedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	groundID := cliff.FourCC{'L', 'd', 'r', 't'}
	pr := editdoc.PathingRules{DocID: id, Revision: 1, ID: id + "路径", Bounds: [4][2]float32{{origin[0], origin[1]}, {origin[0] + float32(w-1)*128, origin[1]}, {origin[0], origin[1] + float32(h-1)*128}, {origin[0] + float32(w-1)*128, origin[1] + float32(h-1)*128}}, Ground: []editdoc.GroundPathingRule{{ID: [4]byte(groundID), Buildable: 1, Walkable: 1, Flyable: 1}}, SpecialRuntime: def}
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
	initial := cliff.SelectionInput{Layout: layout, Snapshot: snapshot, GroundIDs: []cliff.FourCC{groundID}, CliffIDs: cliffIDs, Profile: cliff.KKWEEditorPreviewProfile(), SpecialRuntime: def, Limits: limits}
	plan, e := cliff.PlanSelection(initial)
	if e != nil {
		t.Fatal(e)
	}
	row := func(req []cliff.CliffTypeRequirement) []cliff.CliffTypeRow {
		var rows []cliff.CliffTypeRow
		for _, r := range req {
			stem := "R10\\Wall"
			if maintenance {
				stem = "Same\\Same"
			}
			rows = append(rows, cliff.CliffTypeRow{PaletteIndex: r.PaletteIndex, ID: r.ID, ModelStem: stem, RampStem: "Unused\\Ramp", GroundTile: cliff.CliffTileField{Kind: cliff.CliffTileID, ID: groundID}, UpperTile: cliff.CliffTileField{Kind: cliff.CliffTileNothing}, TexturePath: "fixture.blp"})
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
		selection, e = cliff.AdvanceSelection(selection.Cursor, []cliff.ModelPresence{{ProbeID: p.ID, Path: p.Path, Present: false}})
		if e != nil {
			t.Fatal(e)
		}
	}
	state, e := cliff.CompileCold(cliff.ColdInput{Layout: layout, Snapshot: snapshot, Selection: selection.Selection, Resources: cliff.Resources{}, Limits: limits})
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
	count := 3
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
		present := strings.HasSuffix(p.Path, ".mdl") && variant < count
		step, e = cliff.AdvanceTopologyCatalog(step.Cursor, cliff.ModelPresence{ProbeID: p.ID, Path: p.Path, Present: present})
		if e != nil {
			t.Fatal(e)
		}
	}
	modelBytes := r10Hex(t, sourceHex)
	if multi {
		modelBytes = r6SourceBytes(2, true)
	} else {
		want := lit.Main.Model.SHA256
		if maintenance {
			want = lit.Maintenance.ModelSHA256
		}
		if fmt.Sprintf("%x", sha256.Sum256(modelBytes)) != want {
			t.Fatal("实际合成MDX不等事前来源SHA")
		}
	}
	source, e := mdx.CompileTerrainSource(modelBytes, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	res := cliff.Resources{}
	for _, m := range step.Selection.ModelRequests() {
		res.Models = append(res.Models, cliff.ModelResource{ID: m.ID, Source: source})
		for _, tr := range source.TextureRequirements() {
			res.Textures = append(res.Textures, cliff.TextureBinding{Model: m.ID, TextureID: tr.TextureID, Object: cliff.TextureObjectKey{byte(50 + tr.TextureID)}})
		}
	}
	catalog, e := cliff.CompileTopologyCatalog(step.Selection, cliff.TopologyCatalogResources{Resources: res, GroundIDs: step.Selection.RequiredGroundIDs(), SourceKey: cliff.Key{10, 3}, OwnedBytes: uint64(len(modelBytes)) + source.Info().RetainedBytes + 4096})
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
	state, e = cliff.BindTopology(state, cliff.TopologyBindInput{Catalog: catalog, Layers: layers, Snapshot: snapshot, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	s := testScene(w)
	s.DocID = id
	s.ModelState.DocID = id
	s.Models = nil
	s.Objects = nil
	s.Terrain = TerrainSource{Width: uint32(w), Height: uint32(h), Center: origin, Points: points, GroundTiles: []uint32{binary.LittleEndian.Uint32(groundID[:])}}
	s.Textures = []TextureAsset{{Key: AssetKey{1}, Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 256, Height: 256, Pixels: bytes.Repeat([]byte{40, 160, 72, 255}, 256*256)}}}}
	s.Ground = []GroundTexture{{TileID: s.Terrain.GroundTiles[0], Texture: AssetKey{1}, Columns: 4}}
	s.Shade.ShadowEnabled = false
	s.Shade.BoundaryEnabled = false
	s.Environment.LightingEnabled = true
	s.Environment.Terrain = LightingState{Ambient: [3]float32{1, 1, 1}}
	s.Environment.Unit = s.Environment.Terrain
	s.Environment.ShowBlight = true
	s.Cliffs = &CliffSource{Key: AssetKey{10, 4}, State: state, Ground: height.Ground(), ColdCatalogBytes: catalog.Info().OwnedBytes + (16 << 20), Profile: DefaultCliffProfile(), RuntimeGround: append([]GroundTexture(nil), s.Ground...), RuntimeGroundObjects: []cliff.TextureObjectKey{{80}}, TopologyGroundPool: []TopologyGroundBinding{{Ground: s.Ground[0], ObjectKey: cliff.TextureObjectKey{80}, SourceKey: LogicalSourceKey{10, 80}}}}
	for _, tr := range source.TextureRequirements() {
		key := AssetKey{byte(100 + tr.TextureID)}
		flags := uint32(14)
		s.Textures = append(s.Textures, TextureAsset{Key: key, Sampling: SamplingNativeCliff, NativeSamplerFlags: flags, Levels: r10Mips([4]byte{224, 80, 32, 255}, 4)})
		s.Cliffs.Textures = append(s.Cliffs.Textures, CliffTextureBinding{ObjectKey: cliff.TextureObjectKey{byte(50 + tr.TextureID)}, Texture: key, NativeSamplerFlags: flags, SourceKey: LogicalSourceKey{byte(100 + tr.TextureID)}})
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
	bs, e := blight.CompileCold(blight.ColdInput{Definition: bd, Ground: snapshot, Surface: state, Limits: blight.Limits{MaxPoints: uint64(w * h), MaxQuads: uint64((w - 1) * (h - 1)), MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
	if e != nil {
		t.Fatal(e)
	}
	s.Blight = &BlightSource{Definition: bd, State: bs, Texture: bt, Outcome: BlightOrdinary, Profile: profile}
	e = doc.BindTerrainRuntime(editdoc.TerrainRuntimeBinding{DocID: id, Revision: 1, Catalog: catalog, Surface: state, Blight: bs, CliffRules: editdoc.CliffBrushRules{CatalogKey: catalog.Info().Key, Height: height, SourceKey: [32]byte{10, 5}}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24, MaxTraceBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	return doc, s, process
}

func R10TestBridge(t *testing.T, d editdoc.ChangeSet, before, after uint64) ChangeSet {
	t.Helper()
	if d.Terrain == nil || d.Replayed {
		t.Fatal("缺实际作者Plan")
	}
	w := int(d.Terrain.AfterSurface().Layout().Info().Width)
	out := ChangeSet{DocID: d.DocID, BaseRevision: d.BaseRevision, Revision: d.Revision, TerrainPlan: d.Terrain}
	for _, p := range d.Points {
		out.Terrain = append(out.Terrain, TerrainPointChange{Index: uint32(p.Y*w + p.X), Before: p.Before, After: p.After})
	}
	for _, c := range d.DirtyChunks {
		var mask DirtyMask
		for _, pair := range []struct {
			a editdoc.DirtyMask
			b DirtyMask
		}{{editdoc.DirtyGeometry, DirtyGeometry | DirtyNormals | DirtyShadeReceiver}, {editdoc.DirtyGroundMaterial, DirtyGroundMaterial}, {editdoc.DirtyCliff, DirtyCliff}, {editdoc.DirtyWater, DirtyWater}, {editdoc.DirtyBounds, DirtyBounds}, {editdoc.DirtyGroundedObjects, DirtyGroundedObjects}} {
			if c.Mask&pair.a != 0 {
				mask |= pair.b
			}
		}
		if mask != 0 {
			out.Dirty = append(out.Dirty, DirtyChunk{X: uint32(c.X), Y: uint32(c.Y), Mask: mask})
		}
	}
	out.TerrainChanges = actualTerrainKind(out.Terrain)
	b, e := BindTerrainPlan(d.Terrain, before, after)
	if e != nil {
		t.Fatal(e)
	}
	out, e = AttachTerrainPlan(out, b)
	if e != nil {
		t.Fatal(e)
	}
	return out
}
func R10TestCliff(t *testing.T, d *editdoc.Document, name string, maintenance bool) editdoc.ChangeSet {
	t.Helper()
	id := [4]byte{'C', 'L', 'd', 'i'}
	size := uint8(1)
	world := [2]float64{32, 32}
	operation := editdoc.CliffRaiseOne
	if maintenance {
		size = 2
		world = [2]float64{384, 384}
		operation = editdoc.CliffFlatten
	}
	_, e := d.BeginBrush(r9CPUMeta(d, name+"开始"), editdoc.BrushBegin{StrokeID: name, Tool: editdoc.BrushCliff, Size: size, Shape: editdoc.BrushSquare, RulesID: d.State().DocID + "规则", Cliff: &editdoc.CliffBrush{CliffID: id, Operation: operation}})
	if e != nil {
		t.Fatal(e)
	}
	r, e := d.StampBrush(r9CPUMeta(d, name+"落笔"), editdoc.BrushStamp{StrokeID: name, Sequence: 1, World: world})
	if e != nil {
		t.Fatal(e)
	}
	_, e = d.EndBrush(r9CPUMeta(d, name+"结束"), editdoc.BrushEnd{StrokeID: name, LastSequence: 1})
	if e != nil {
		t.Fatal(e)
	}
	return r.Change
}
func r10Apply(t *testing.T, r *Renderer, d editdoc.ChangeSet, before, after uint64) ChangeSet {
	t.Helper()
	delta := R10TestBridge(t, d, before, after)
	if e := r.Apply(delta); e != nil {
		t.Fatal(e)
	}
	return delta
}
func R10TestBits(t *testing.T, state *cliff.State) {
	t.Helper()
	var ref struct {
		ColdWallAtRevision2 []struct {
			OwnerChunk uint32
			Vertices   []struct{ Position, NormalAfterSeam []struct{ Bits string } }
		}
	}
	if e := json.Unmarshal([]byte(r10FrozenWalls), &ref); e != nil {
		t.Fatal(e)
	}
	for _, w := range ref.ColdWallAtRevision2 {
		chunks, e := state.ExportChunks([]cliff.ChunkID{cliff.ChunkID(w.OwnerChunk)})
		if e != nil || len(chunks) != 1 || len(chunks[0].Slots) != 1 {
			t.Fatal("四墙完整槽", e)
		}
		node := chunks[0].Slots[0].Nodes[0]
		if len(node.Position) != 4 {
			t.Fatal("四点源缺失")
		}
		for i, v := range w.Vertices {
			for a := 0; a < 3; a++ {
				p, e := strconv.ParseUint(v.Position[a].Bits, 16, 32)
				if e != nil {
					t.Fatal(e)
				}
				n, e := strconv.ParseUint(v.NormalAfterSeam[a].Bits, 16, 32)
				if e != nil {
					t.Fatal(e)
				}
				if math.Float32bits(node.Position[i][a]) != uint32(p) || math.Float32bits(node.Normal[i][a]) != uint32(n) {
					t.Fatalf("独立四墙位不符 chunk%d vertex%d axis%d", w.OwnerChunk, i, a)
				}
			}
		}
	}
}

// 冻结计划的完整作者期望；不从Doc或渲染输出计算。
func R10TestExpectedRaw(t *testing.T, rev uint64) [][7]byte {
	t.Helper()
	for _, s := range r10Literal(t).Main.Stages {
		if uint64(s.AuthorRevision) == rev {
			b := r10Hex(t, s.Raw7BHex)
			if len(b) != 289*7 {
				t.Fatal("事前阶段长度")
			}
			out := make([][7]byte, 289)
			for i := range out {
				copy(out[i][:], b[i*7:(i+1)*7])
			}
			return out
		}
	}
	t.Fatal("事前阶段不存在", rev)
	return nil
}

type r10ObservedGeometry struct {
	owner int
	body  fakeGeometry
	// R86起崖坡网格拼进共享页：登记时记下所在页与页内索引起点，成员退休后旧包仍能对回。
	page       *packedPage
	firstIndex uint32
}

// 只读冻结帧自身的小型hash，不从后续head或readback重建期望。
func R10TestFrozenReceipt(t *testing.T, r *Renderer, id rendering.SceneFrameIdentity) Receipt {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	f := r.progress[id.Token]
	if f == nil || !sameIdentity(f.identity, id) {
		t.Fatal("缺原冻结progress")
	}
	v := f.receipt
	v.Identity = f.identity
	return v
}

type r10GeometryOwner struct {
	resourceOwner
	packer  *geometryPacker
	records map[rendering.SceneResourceRef]r10ObservedGeometry
}

func (o *r10GeometryOwner) CreateGeometry(name string, v []rendering.Vertex, idx []uint32) (rendering.SceneResourceRef, error) {
	ref, e := o.resourceOwner.CreateGeometry(name, v, idx)
	if e == nil && strings.Contains(name, "/cliff/") {
		parts := strings.Split(name, "/")
		owner, parse := strconv.Atoi(parts[len(parts)-2])
		if parse != nil {
			return rendering.SceneResourceRef{}, parse
		}
		g := r10ObservedGeometry{owner: owner, body: fakeGeometry{vertices: append([]rendering.Vertex(nil), v...), indices: append([]uint32(nil), idx...)}}
		if o.packer != nil && ref.Epoch == packedEpoch {
			o.packer.mu.Lock()
			m := o.packer.members[ref.Slot]
			o.packer.mu.Unlock()
			g.page, g.firstIndex = m.page, m.firstIndex
		}
		o.records[ref] = g
	}
	return ref, e
}

// 捕获时打包器把run的Geometry换成页几何、FirstIndex加页内起点（R86 translate）。
// 按页Ref与页内起点找回登记时的虚Ref；页Ref在封页时才定，所以比对时再读。非打包几何原样返回。
func (o *r10GeometryOwner) logged(run rendering.SceneDrawRun) rendering.SceneResourceRef {
	if o.packer == nil {
		return run.Geometry
	}
	o.packer.mu.Lock()
	defer o.packer.mu.Unlock()
	for ref, g := range o.records {
		if g.page != nil && g.page.ref == run.Geometry && g.firstIndex == run.FirstIndex {
			return ref
		}
	}
	return run.Geometry
}

// 真实登记口与实际draw Ref相连；这是CPU入参观察，不冒静态VB已被fence回读。
func R10TestWatchGeometry(t *testing.T, r *Renderer) func(rendering.SceneFramePacket, bool) {
	t.Helper()
	o := &r10GeometryOwner{resourceOwner: r.resources, packer: r.packer, records: map[rendering.SceneResourceRef]r10ObservedGeometry{}}
	r.resources = o
	var ref struct {
		ColdWallAtRevision2 []struct {
			OwnerChunk uint32
			Vertices   []struct{ Position, NormalAfterSeam []struct{ Bits string } }
		}
	}
	if e := json.Unmarshal([]byte(r10FrozenWalls), &ref); e != nil {
		t.Fatal(e)
	}
	return func(packet rendering.SceneFramePacket, walls bool) {
		t.Helper()
		seen := map[int]bool{}
		for _, pass := range packet.Passes {
			for _, run := range pass.Runs {
				if run.PushBytes != 32 {
					continue
				}
				g, ok := o.records[o.logged(run)]
				if !ok || !run.Geometry.Valid() || run.Geometry.Epoch == packedEpoch {
					t.Fatal("实际draw没有完整真实登记Ref")
				}
				if !reflect.DeepEqual(g.body.indices, []uint32{0, 2, 1, 1, 2, 3}) || run.IndexCount != 6 || len(g.body.vertices) != 4 {
					t.Fatal("真实原indices/四点不同")
				}
				at := int(run.PushOffset)
				if at+32 > len(pass.Push) || binary.LittleEndian.Uint32(pass.Push[at:]) != 127 || binary.LittleEndian.Uint32(pass.Push[at+4:]) != 0xffffffff {
					t.Fatal("实际default7f/白材质改变")
				}
				var expected int = -1
				for i, w := range ref.ColdWallAtRevision2 {
					if int(w.OwnerChunk) == g.owner {
						expected = i
						break
					}
				}
				if expected < 0 {
					t.Fatal("未声明owner", g.owner)
				}
				w := ref.ColdWallAtRevision2[expected]
				for i, v := range w.Vertices {
					for a, axis := range []int{0, 2, 1} {
						p, e := strconv.ParseUint(v.Position[axis].Bits, 16, 32)
						if e != nil {
							t.Fatal(e)
						}
						n, e := strconv.ParseUint(v.NormalAfterSeam[axis].Bits, 16, 32)
						if e != nil {
							t.Fatal(e)
						}
						if math.Float32bits(g.body.vertices[i].Position[a]) != uint32(p) || math.Float32bits(g.body.vertices[i].Normal[a]) != uint32(n) {
							t.Fatal("真实登记口XZY/normal独立位不同", g.owner, i, a)
						}
					}
					uv := [4][2]float32{{0, 0}, {1, 0}, {0, 1}, {1, 1}}
					if [2]float32(g.body.vertices[i].UV0) != uv[i] {
						t.Fatal("原UV不同")
					}
				}
				seen[g.owner] = true
			}
		}
		if walls && len(seen) != 4 || !walls && len(seen) != 0 {
			t.Fatal("实际draw四墙出现/消失不同", len(seen), walls)
		}
	}
}

func TestR10TerrainTopologyKindPlanAndDomain(t *testing.T) {
	for _, v := range []struct {
		at    int
		value byte
		want  TerrainChangeMask
	}{{0, 1, TerrainChangeHeightLow14}, {4, 1, TerrainChangeGroundMaterial}, {5, 1, TerrainChangeGroundMaterial}, {5, 0x20, TerrainChangeTopology}, {6, 1, TerrainChangeTopology}} {
		p := TerrainPointChange{}
		p.After[v.at] = v.value
		if actualTerrainKind([]TerrainPointChange{p}) != v.want {
			t.Fatal("精确7B kind", v)
		}
	}
	d, s, _ := R10TestFixture(t, false, false)
	r, _ := r6Open(t, s)
	t.Run("冷地面池来源与真实消费门", func(t *testing.T) {
		binding := s.Cliffs.TopologyGroundPool[0]
		if binding.SourceKey != (LogicalSourceKey{10, 80}) || r.scene.terrain.topologyGround[binding.Ground.TileID] != binding {
			t.Fatal("完整冷池没有保留事先声明的真实对象来源")
		}
		publication, e := r.TerrainState().GroundCell(0)
		if e != nil || len(publication.Layers) != 1 {
			t.Fatal("固定平地缺唯一实际ground层", e)
		}
		ground, object, e := r.scene.terrain.groundBinding(publication.Layers[0], r.scene.terrain.state)
		if e != nil || ground != binding.Ground || object != binding.ObjectKey {
			t.Fatal("实际ground索引没有消费同一已装冷池", e)
		}
		for _, test := range []struct {
			name, reason string
			mutate       func(*CliffSource, *terrainData)
		}{
			{"空对象", "对象身份为空", func(v *CliffSource, _ *terrainData) { v.TopologyGroundPool[0].ObjectKey = cliff.TextureObjectKey{} }},
			{"空来源", "来源身份为空", func(v *CliffSource, _ *terrainData) { v.TopologyGroundPool[0].SourceKey = LogicalSourceKey{} }},
			{"空纹理", "纹理身份为空", func(v *CliffSource, _ *terrainData) { v.TopologyGroundPool[0].Ground.Texture = AssetKey{} }},
			{"非法图集", "图集列数1不是4或8", func(v *CliffSource, _ *terrainData) { v.TopologyGroundPool[0].Ground.Columns = 1 }},
			{"纹理未登记", "纹理未登记", func(v *CliffSource, _ *terrainData) { v.TopologyGroundPool[0].Ground.Texture = AssetKey{222} }},
			{"错误采样域", "不是原级单层地表", func(v *CliffSource, candidate *terrainData) {
				candidate.sampling[v.TopologyGroundPool[0].Ground.Texture] = SamplingNativeCliff
			}},
		} {
			t.Run(test.name, func(t *testing.T) {
				source := *s.Cliffs
				source.TopologyGroundPool = append([]TopologyGroundBinding(nil), s.Cliffs.TopologyGroundPool...)
				candidate := *r.scene.terrain
				candidate.sampling = make(map[AssetKey]TextureSampling, len(r.scene.sampling))
				for key, sampling := range r.scene.sampling {
					candidate.sampling[key] = sampling
				}
				test.mutate(&source, &candidate)
				if e := candidate.configureCliffGround(&source); !errors.Is(e, ErrInvalidInput) || !strings.Contains(e.Error(), test.reason) {
					t.Fatal("真实consumer没有保留精确拒绝原因", e)
				}
				if s.Cliffs.TopologyGroundPool[0] != binding || r.scene.terrain.topologyGround[binding.Ground.TileID] != binding {
					t.Fatal("失败私有候选修改了已安装冷池")
				}
			})
		}
		bad := s
		source := *s.Cliffs
		source.TopologyGroundPool = append([]TopologyGroundBinding(nil), source.TopologyGroundPool...)
		source.TopologyGroundPool[0].SourceKey = LogicalSourceKey{}
		bad.Cliffs = &source
		resources := newFakeResources()
		candidate := newRenderer(resources, 1011)
		candidate.camera = resources.ref()
		defer candidate.Close()
		if e := candidate.SetView(testView()); e != nil {
			t.Fatal(e)
		}
		if e := candidate.Open(bad); !errors.Is(e, ErrInvalidInput) || !strings.Contains(e.Error(), "来源身份为空") || candidate.scene != nil {
			t.Fatal("完整Open未在缺真实来源时保留typed原因与未发布状态", e)
		}
	})
	c := R10TestCliff(t, d, "造墙", false)
	delta := R10TestBridge(t, c, 0, 101)
	for _, change := range []func(ChangeSet) ChangeSet{func(v ChangeSet) ChangeSet { v.terrainBinding = nil; return v }, func(v ChangeSet) ChangeSet { v.DocID += "异"; return v }, func(v ChangeSet) ChangeSet { v.TerrainChanges = TerrainChangeHeightLow14; return v }, func(v ChangeSet) ChangeSet {
		v.Terrain = append([]TerrainPointChange(nil), v.Terrain...)
		v.Terrain[0].After[2] ^= 1
		return v
	}} {
		before := r.scene.terrain.state
		if e := r.Apply(change(delta)); e == nil || r.scene.terrain.state != before || r.scene.terrainBoundary.order != 0 {
			t.Fatal("伪Plan/净证未原子拒", e)
		}
	}
	if _, e := AttachTerrainPlan(delta, delta.terrainBinding); e == nil {
		t.Fatal("重复Attach")
	}
	if _, e := BindTerrainPlan(nil, 0, 1); e == nil {
		t.Fatal("nil绑定")
	}
	if e := r.Apply(delta); e != nil {
		t.Fatal(e)
	}
	if e := r.Apply(delta); !errors.Is(e, ErrConflict) {
		t.Fatal("重复原capsule未拒", e)
	}
	legacy := testScene(9)
	rr, _ := r6Open(t, legacy)
	if e := rr.Apply(ChangeSet{DocID: legacy.DocID, BaseRevision: 1, Revision: 1}); !errors.Is(e, ErrConflict) {
		t.Fatal("旧模式同rev应拒", e)
	}
}
func TestR10TerrainTopologyPublicationAndNativeRebuild(t *testing.T) {
	for _, multi := range []bool{false, true} {
		t.Run(fmt.Sprint("全源", multi), func(t *testing.T) {
			d, s, _ := R10TestFixture(t, false, multi)
			s.Shade.ShadowEnabled = true
			// 冻结主输入没有special原记录；本主的四槽均为本笔新增ordinary。
			if s.Cliffs.State.Info().SlotCount != 0 || s.Cliffs.State.SpecialRuntime() == nil || s.Cliffs.State.SpecialRuntime().Info().RuntimeCount != 0 {
				t.Fatal("四墙删除合同的初始special/ordinary域已改变")
			}
			r, f := r6Open(t, s)
			r10Apply(t, r, R10TestCliff(t, d, "层作者", false), 0, 101)
			if !multi {
				R10TestBits(t, r.TerrainState())
			}
			packet := r6Packet(t, r)
			defer packet.Lease.Release()
			lease, ok := packet.Lease.(*modelPageLease)
			if !ok || lease.released || !lease.page.busy {
				t.Fatal("旧冻结包没有持有自己的页Lease")
			}
			oldIdentity := packet.Identity
			oldPush := append([]byte(nil), packet.Passes[0].Push...)
			oldDrawRefs := make([]rendering.SceneResourceRef, len(packet.Passes[0].Runs))
			for i, run := range packet.Passes[0].Runs {
				oldDrawRefs[i] = run.Geometry
			}
			oldUploads := make([][]byte, len(packet.Uploads))
			oldUploadRefs := make([]rendering.SceneBufferRange, len(packet.Uploads))
			for i, upload := range packet.Uploads {
				oldUploads[i] = append([]byte(nil), upload.Source...)
				oldUploadRefs[i] = upload.Target
			}
			oldWalls := make(map[rendering.SceneResourceRef]fakeGeometry)
			preparedStats, preparedSample := r.Status().Cliffs, r.Status().ReadySampleSerial
			if r.Status().Cliffs.Slots != 4 {
				t.Fatal("真实四墙未发布", r.Status().Cliffs)
			}
			for _, id := range []int{5, 6, 9, 10} {
				cg := r.scene.cliffs.chunks[cliff.ChunkID(id)]
				if len(cg.slots) != 1 {
					t.Fatal("owner槽归属")
				}
				for _, geometry := range cg.geometries {
					body, ok := f.geometry[geometry.ref]
					if !ok {
						t.Fatal("四墙实际登记几何Ref缺失", geometry.ref)
					}
					oldWalls[geometry.ref] = fakeGeometry{vertices: append([]rendering.Vertex(nil), body.vertices...), indices: append([]uint32(nil), body.indices...)}
				}
				if multi && len(cg.receivers) != 12 {
					t.Fatal("三GEOS含零层receiver应完整")
				}
				for _, slot := range cg.slots {
					if multi && len(slot.entities) != 16 {
						t.Fatal("全GEOS/层未消费")
					}
				}
				chunks, e := r.TerrainState().ExportChunks([]cliff.ChunkID{cliff.ChunkID(id)})
				if e != nil {
					t.Fatal(e)
				}
				if multi {
					nodes := chunks[0].Slots[0].Nodes
					if len(nodes) != 3 {
						t.Fatal("三GEOS原序")
					}
					for i, node := range nodes {
						if node.SourceGEOS != uint32(i) || len(node.Materials) != []int{2, 2, 0}[i] || len(node.Primitives) != 4 {
							t.Fatal("全GEOS/layer/primitive身份")
						}
						for j, m := range node.Materials {
							if m.SourceLayer != uint32(j) || m.CoordID != uint32(j) || m.TextureObject != (cliff.TextureObjectKey{byte(50 + j)}) {
								t.Fatal("独立层UV与真实对象来源")
							}
						}
					}
				}
			}
			for _, cell := range []cliff.CellID{119, 120, 135, 136} {
				g, e := r.scene.terrain.state.GroundCell(cell)
				if e != nil || g.Visible {
					t.Fatal("墙格旧地面未隐藏", cell, e)
				}
				_, e = r.scene.terrain.state.SurfaceTriangle(cell, 0)
				var typed *cliff.Error
				if !errors.As(e, &typed) || typed.Code != cliff.NoSurface {
					t.Fatal("隐藏格不能继续发布拾取三角", cell, e)
				}
			}
			if len(f.geometry) == 0 || len(oldWalls) == 0 {
				t.Fatal("无完整四墙实际登记几何")
			}
			checkHeld := func(stage string) {
				if lease.released || !lease.page.busy || packet.Identity != oldIdentity || !bytes.Equal(packet.Passes[0].Push, oldPush) {
					t.Fatal("旧包Lease/完整身份/push改变", stage)
				}
				for i, run := range packet.Passes[0].Runs {
					if run.Geometry != oldDrawRefs[i] {
						t.Fatal("旧包完整draw Ref被替换", stage, i)
					}
				}
				for i, upload := range packet.Uploads {
					if upload.Target != oldUploadRefs[i] || !bytes.Equal(upload.Source, oldUploads[i]) {
						t.Fatal("旧包完整上传Ref/自有正文改变", stage, i)
					}
				}
				for ref, body := range oldWalls {
					if got, ok := f.geometry[ref]; !ok || !reflect.DeepEqual(got, body) {
						t.Fatal("旧墙登记正文被原地覆盖", stage, ref)
					}
				}
			}
			c, e := d.Undo(r9CPUMeta(d, "撤销层"))
			if e != nil {
				t.Fatal(e)
			}
			r10Apply(t, r, c, 101, 107)
			if r.scene.terrain.state.Info().SlotCount != 0 || r.scene.terrain.state.SpecialRuntime().Info().RuntimeCount != 0 {
				t.Fatal("当前ordinary没有删除到初始空special状态")
			}
			for _, chunk := range r.scene.cliffs.chunks {
				if chunk != nil && (len(chunk.slots) != 0 || len(chunk.receivers) != 0 || len(chunk.geometries) != 0) {
					t.Fatal("当前已登记目录仍含删除的ordinary槽或receiver")
				}
			}
			pending := make(map[rendering.SceneResourceRef]bool, len(r.pendingRetire))
			for _, ref := range r.pendingRetire {
				pending[ref] = true
			}
			for ref := range oldWalls {
				_, retired := f.retired[ref]
				if !pending[ref] || retired {
					t.Fatal("旧墙未完整列入延后退休或在下次捕获前已退休", ref)
				}
			}
			checkHeld("删除后未Prepare")
			// Cliffs统计只在成功Prepare发布；此时保留旧四槽统计是接口原义。
			if r.Status().Cliffs != preparedStats {
				t.Fatal("Apply把未Prepare的状态冒成新frame统计")
			}
			deleted := r6Packet(t, r)
			defer deleted.Lease.Release()
			if r.Status().Cliffs.Slots != 0 || r.Status().ReadySampleSerial <= preparedSample || deleted.Identity.Revision != c.Revision || deleted.Identity.Token <= packet.Identity.Token {
				t.Fatal("删除后新Prepare/冻结包没有发布零ordinary槽")
			}
			for _, run := range deleted.Passes[0].Runs {
				if _, old := oldWalls[run.Geometry]; old {
					t.Fatal("删除后的新包仍使用旧墙Ref")
				}
			}
			for ref := range oldWalls {
				if _, retired := f.retired[ref]; !retired {
					t.Fatal("新包捕获未提交旧墙退休记录", ref)
				}
			}
			checkHeld("删除后新包")
			c, e = d.Redo(r9CPUMeta(d, "重做层"))
			if e != nil {
				t.Fatal(e)
			}
			r10Apply(t, r, c, 107, 112)
			if !multi {
				R10TestBits(t, r.TerrainState())
			}
			redone := r6Packet(t, r)
			defer redone.Lease.Release()
			if r.scene.terrain.state.Info().SlotCount != 4 || r.Status().Cliffs.Slots != 4 || redone.Identity.Revision != c.Revision {
				t.Fatal("重做后live目录和新Prepare没有恢复四ordinary槽")
			}
			checkHeld("重做后新包")
		})
	}
}
func TestR10TerrainTopologyFailureAtomicityAndFlights(t *testing.T) {
	for _, late := range []bool{false, true} {
		t.Run(fmt.Sprint("候选晚失败", late), func(t *testing.T) {
			d, s, _ := R10TestFixture(t, false, false)
			f := &r6FailureResources{fakeResources: newFakeResources()}
			r := newRenderer(f, 1010)
			r.camera = f.ref()
			if e := r.SetView(testView()); e != nil {
				t.Fatal(e)
			}
			if e := r.Open(s); e != nil {
				t.Fatal(e)
			}
			defer r.Close()
			held := r6Packet(t, r)
			defer held.Lease.Release()
			oldState, oldInfo := r.scene.terrain.state, r.scene.terrain.state.Info()
			raw := append([][7]byte(nil), r.scene.terrain.source.Points...)
			chunks := append([]terrainChunk(nil), r.scene.chunks...)
			oldBlight, phase, frame := r.scene.blight.source.State, r.scene.water, r.modelFrame
			push := append([]byte(nil), held.Passes[0].Push...)
			uploads := make([][]byte, len(held.Uploads))
			for i, u := range held.Uploads {
				uploads[i] = append([]byte(nil), u.Source...)
			}
			delta := R10TestBridge(t, R10TestCliff(t, d, "候选造墙", false), 0, 101)
			if late {
				r.target.bindings = make(map[bindingKey]rendering.SceneResourceRef)
			}
			f.armed = true
			f.failBinding = late
			if e := r.Apply(delta); e == nil {
				t.Fatal("定向失败未发生")
			}
			if r.scene.terrain.state != oldState || r.scene.terrain.state.Info() != oldInfo || r.scene.blight.source.State != oldBlight || r.scene.water != phase || r.modelFrame != frame || r.scene.terrainBoundary.order != 0 || !reflect.DeepEqual(raw, r.scene.terrain.source.Points) || !reflect.DeepEqual(chunks, r.scene.chunks) || !bytes.Equal(push, held.Passes[0].Push) {
				t.Fatal("失败污染旧内部state/Info/完整raw/chunk正文Ref/phase/冻结包")
			}
			for i, u := range held.Uploads {
				if !bytes.Equal(uploads[i], u.Source) {
					t.Fatal("冻结上传页改变")
				}
			}
			for _, ref := range f.allocated {
				if _, ok := f.retired[ref]; !ok {
					t.Fatal("整组候选未退休", ref)
				}
			}
			f.armed = false
			if e := r.Apply(delta); e != nil {
				t.Fatal(e)
			}
			if r.scene.terrainBoundary.order != 101 || r.Status().AppliedRevision != 2 {
				t.Fatal("原delta重试未接纳")
			}
			if !bytes.Equal(push, held.Passes[0].Push) {
				t.Fatal("成功后旧包改变")
			}
		})
	}
}
func TestR10TerrainTopologyCheckpointTailAndCatalog(t *testing.T) {
	d, s, _ := R10TestFixture(t, false, false)
	r, _ := r6Open(t, s)
	r10Apply(t, r, R10TestCliff(t, d, "造墙", false), 0, 101)
	c, e := d.Apply(r9CPUMeta(d, "远点"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{14, 14, 14, 14}, DeltaRaw: 256}}})
	if e != nil {
		t.Fatal(e)
	}
	r10Apply(t, r, c, 101, 107)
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
	if n, e := TerrainCheckpointOrder(&sh, mo, cp); e != nil || n != 107 {
		t.Fatal("实际三CP3前缀", n, e)
	}
	var tail []ChangeSet
	before := uint64(107)
	for i, after := range []uint64{112, 130, 131, 144} {
		var c editdoc.ChangeSet
		var e error
		switch i {
		case 0:
			c, e = d.Undo(r9CPUMeta(d, "撤远点"))
		case 1:
			c, e = d.Undo(r9CPUMeta(d, "撤墙"))
		case 2:
			c, e = d.Redo(r9CPUMeta(d, "重墙"))
		case 3:
			c, e = d.Apply(r9CPUMeta(d, "终远点"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{14, 14, 14, 14}, DeltaRaw: 128}}})
		}
		if e != nil {
			t.Fatal(e)
		}
		tail = append(tail, r10Apply(t, r, c, before, after))
		before = after
	}
	view, e := d.ReadTerrain(7, [4]int{0, 0, 16, 16})
	if e != nil {
		t.Fatal(e)
	}
	rt, e := d.TerrainRuntime(d.State().DocID, 7)
	if e != nil {
		t.Fatal(e)
	}
	fresh := s
	source := *s.Cliffs
	source.State = rt.Surface
	fresh.Cliffs = &source
	bs := *s.Blight
	bs.State = rt.Blight
	fresh.Blight = &bs
	fresh.Revision = 7
	fresh.Terrain.Points = view.Points
	fresh.FixedShadowState = &sh
	fresh.ModelRecovery = mo
	fresh.CliffRecovery = cp
	fresh.PendingCliffChanges = tail
	fresh.PendingShadowChanges = tail
	for _, bad := range [][]ChangeSet{nil, tail[3:], append(append([]ChangeSet(nil), tail[:2]...), tail[1:]...)} {
		v := fresh
		v.PendingCliffChanges = bad
		v.PendingShadowChanges = bad
		if _, _, _, e := prepareTerrainState(v); e == nil {
			t.Fatal("旧CP吞遗漏/重复尾")
		}
	}
	state, _, catalog, e := prepareTerrainState(fresh)
	if e != nil {
		t.Fatal(e)
	}
	if state.Info() != r.scene.terrain.state.Info() || catalog != r.scene.terrain.catalog {
		t.Fatal("CP3四尾热态/稳定目录不同")
	}
	rr, _ := r6Open(t, fresh)
	if rr.Status().CliffUpdate.RestoreRevision != 3 || rr.Status().CliffUpdate.ReplayCount != 4 || rr.scene.terrainBoundary.order != 144 {
		t.Fatal("未实际CP3四尾恢复", rr.Status().CliffUpdate)
	}
	bad := *cp
	bad.terrainBoundary.order++
	bad.info.Integrity = cliffRecoveryIntegrity(&bad)
	if _, e := TerrainCheckpointOrder(&sh, mo, &bad); e == nil {
		t.Fatal("三CP同rev异边界未拒")
	}
	for _, mutate := range []func(*InitialScene){func(v *InitialScene) { v.ModelRecovery = nil }, func(v *InitialScene) { x := *v.Cliffs; x.Key[0] ^= 1; v.Cliffs = &x }, func(v *InitialScene) {
		x := *v.Cliffs
		x.TopologyGroundPool = append([]TopologyGroundBinding(nil), x.TopologyGroundPool...)
		x.TopologyGroundPool[0].SourceKey[0] ^= 1
		v.Cliffs = &x
	}} {
		v := fresh
		mutate(&v)
		if _, _, _, e := prepareTerrainState(v); e == nil {
			t.Fatal("缺CP/完整源目录漂移未拒")
		}
	}
	md, ms, _ := R10TestFixture(t, true, false)
	mr, _ := r6Open(t, ms)
	for i, n := range []int32{1, -1} {
		c, e := md.Apply(r9CPUMeta(md, fmt.Sprint("维护热前态", i)), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{6, 6, 6, 6}, DeltaRaw: n}}})
		if e != nil {
			t.Fatal(e)
		}
		r10Apply(t, mr, c, []uint64{0, 201}[i], []uint64{201, 203}[i])
	}
	msh, _ := mr.ExportFixedShadowState()
	mmo, _ := mr.ExportModelState()
	mcp, _ := mr.ExportCliffRecoveryState()
	runtimeCount := mr.scene.terrain.state.RuntimeGroundCount()
	c = R10TestCliff(t, md, "真实81抽维护", true)
	if c.Terrain == nil || c.Terrain.Info().RandomDraws != 81 || !c.Terrain.Info().NativeMaintenance || c.Terrain.Info().AuthorChanged || c.Revision != 3 {
		t.Fatal("具体V05原维护未到达", c)
	}
	delta := r10Apply(t, mr, c, 203, 211)
	if mr.scene.terrain.state.RuntimeGroundCount() != runtimeCount || mr.scene.terrain.state.LayerState() == nil {
		t.Fatal("真实维护虚增运行Ground或丢LayerState")
	}
	if e := mr.Apply(delta); !errors.Is(e, ErrConflict) {
		t.Fatal("同rev原capsule重复未拒", e)
	}
	if n, e := TerrainCheckpointOrder(&msh, mmo, mcp); e != nil || n != 203 {
		t.Fatal("旧维护CP被作者同rev冒已消费", n, e)
	}
	currentRuntime, e := md.TerrainRuntime(md.State().DocID, 3)
	if e != nil {
		t.Fatal(e)
	}
	mfresh := ms
	mc := *ms.Cliffs
	mc.State = currentRuntime.Surface
	mfresh.Cliffs = &mc
	mb := *ms.Blight
	mb.State = currentRuntime.Blight
	mfresh.Blight = &mb
	mfresh.Revision = 3
	mv, e := md.ReadTerrain(3, [4]int{0, 0, 8, 8})
	if e != nil {
		t.Fatal(e)
	}
	mfresh.Terrain.Points = mv.Points
	mfresh.FixedShadowState = &msh
	mfresh.ModelRecovery = mmo
	mfresh.CliffRecovery = mcp
	mfresh.PendingCliffChanges = []ChangeSet{delta}
	mfresh.PendingShadowChanges = []ChangeSet{delta}
	mrestored, _ := r6Open(t, mfresh)
	if mrestored.scene.terrainBoundary.order != 211 || mrestored.Status().CliffUpdate.RestoreRevision != 3 || mrestored.Status().CliffUpdate.ReplayCount != 1 || mrestored.scene.terrain.state.Info() != mr.scene.terrain.state.Info() {
		t.Fatal("same-rev维护未真实沿原capsule恢复")
	}
	// 同rev同Key且没有尾的旧CP只能描述旧前缀203；C还须核捕获Q211，不能冒最新已接纳。
	oldPrefix := mfresh
	oldPrefix.PendingCliffChanges = nil
	oldPrefix.PendingShadowChanges = nil
	if b, e := terrainRecoveryFinal(oldPrefix); e != nil || b.order != 203 {
		t.Fatal("旧有效CP前缀语义不符", b, e)
	}
	wrong := delta
	capsule := *delta.terrainBinding
	capsule.beforeOrder = 204
	capsule.seal = terrainBindingSeal(capsule.plan, capsule.beforeOrder, capsule.afterOrder)
	wrong.terrainBinding = &capsule
	for _, badTail := range [][]ChangeSet{{delta, delta}, {wrong}} {
		v := mfresh
		v.PendingCliffChanges = badTail
		v.PendingShadowChanges = badTail
		if _, _, _, e := prepareTerrainState(v); e == nil {
			t.Fatal("同rev重复/错前驱capsule被吞")
		}
	}
}
func TestR10TerrainTopologyGrowthBudgetAndLocality(t *testing.T) {
	d, s, _ := R10TestFixture(t, false, false)
	r, f := r6Open(t, s)
	old := r.scene.chunks[15]
	delta := R10TestBridge(t, R10TestCliff(t, d, "增长", false), 0, 101)
	if e := CheckTerrainPlanBudget(delta.TerrainPlan); e != nil {
		t.Fatal(e)
	}
	before := f.geometryCalls
	if e := r.Apply(delta); e != nil {
		t.Fatal(e)
	}
	if f.geometryCalls <= before || !reflect.DeepEqual(old, r.scene.chunks[15]) {
		t.Fatal("增长未登记或未触块未完整复用")
	}
	if r.scene.blight.source.State.Info().SurfaceKey != r.scene.terrain.state.Info().Key || r.scene.blight.source.State.Cost().QuadCount != 0 {
		t.Fatal("空R7态绕过同体推进")
	}
	cat := r.scene.terrain.catalog
	p := r6Packet(t, r)
	p.Lease.Release()
	count := f.geometryCalls
	for i := 0; i < 3; i++ {
		p = r6Packet(t, r)
		p.Lease.Release()
	}
	if f.geometryCalls != count || r.scene.terrain.catalog != cat {
		t.Fatal("Prepare重造几何或目录")
	}
	for _, cost := range []cliff.Cost{{OwnedBytes: math.MaxUint64, ExportBytes: 1}, {LayerVertexCount: math.MaxUint64}, {OwnedBytes: cliff.InstanceBudgetBytes}} {
		if _, e := jointTerrainInstanceBytes(cost, blight.Cost{OwnedBytes: 1}); e == nil {
			t.Fatal("联合预算溢出/触限未拒", cost)
		}
	}
	c, e := d.Apply(r9CPUMeta(d, "局部远点"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{14, 14, 14, 14}, DeltaRaw: 128}}})
	if e != nil {
		t.Fatal(e)
	}
	walls := map[cliff.ChunkID]*cliffChunkGPU{}
	for _, id := range []cliff.ChunkID{5, 6, 9, 10} {
		walls[id] = r.scene.cliffs.chunks[id]
	}
	r10Apply(t, r, c, 101, 107)
	for id, v := range walls {
		if !reflect.DeepEqual(v, r.scene.cliffs.chunks[id]) {
			t.Fatal("远点重建无读依赖墙", id)
		}
	}
}

// 事前冻结独立输入；不从运行readback补期望。
const r10FrozenInput = `{
  "Schema": "v3/r10/b-gpu-declared-input/v1",
  "EvidenceLayer": "仅事前固定输入与独立格式编码/简单投影；无产品或Go/GPU运行，不是原PE/FPCW现场oracle",
  "MathematicalSource": {
    "APath": "tmp/r10-candidate/a-editing-r0/independent-author-vectors-r0.json",
    "SHA256": "17b5b5b95139fd9463580920899bb82c4b72b4a4f5a4ce5e85b22a16834e3885",
    "Case": "V01_17x17_raise_one",
    "GeometryOwner": "A另冻16顶点/normal/read域；不从产品Prepare或readback造期望",
    "WallReference": {
      "Path": "tmp/r10-candidate/a-editing-r0/four-wall-reference-r0.json",
      "Length": 38808,
      "SHA256": "7a0c0a67d55be316f16e5dd947bcbc6d5afa36afa38e4bc2bb3a6dd8690086e8",
      "DirtyRebuildOrder": [
        5,
        6,
        9,
        10
      ],
      "PrimaryDisplayChunks": [
        5,
        9,
        6,
        10
      ],
      "BaseRawPointCount": 18,
      "NormalRawPointCount": 34
    }
  },
  "Main": {
    "Width": 17,
    "Height": 17,
    "AuthorOrigin": [
      -1024,
      -1024
    ],
    "NativeOrigin": [
      -1024,
      -1024
    ],
    "TestProcessSeed": 1,
    "ProductSeedUnchanged": "GetTickCount进程唯一MSVCRT",
    "W3EHex": "573345210b0000004c01000000010000004c64727401000000434c64691100000011000000000080c4000080c400200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf2",
    "W3EBytes": 2068,
    "W3ESHA256": "63cd6e50b8e862a54551b4b96f3da3e2f708332320917e592e1814acf86801b6",
    "GroundIDs": [
      "Ldrt"
    ],
    "CliffIDs": [
      "CLdi"
    ],
    "Water": false,
    "Ramp": false,
    "Blight": false,
    "SpecialRuntimeCount": 0,
    "Model": {
      "Format": "ClassicBinaryMDX800",
      "MDXHex": "4d444c58564552530400000020030000544558530c0100000b0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004d544c53300000003000000000000000000000004c415953010000001c000000000000000000000000000000ffffffff000000000000803f47454f5318010000180100005652545804000000000000000000000000000000000000c30000000000000043000000000000004300000000000000c300000043000000434e524d530400000000000000000000000000803f00000000000000000000803f00000000000000000000803f00000000000000000000803f50545950010000000400000050434e5401000000060000005056545806000000000002000100010002000300474e445804000000000000004d544743000000004d4154530000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005556415301000000555642530400000000000000000000000000803f00000000000000000000803f0000803f0000803f",
      "Bytes": 636,
      "SHA256": "b6d7320b8d21f08af1874c7828972be8cc58cd605df21b7852a2d4ec535260c1",
      "GEOS": 1,
      "Position": [
        [
          0,
          0,
          0
        ],
        [
          -128,
          0,
          128
        ],
        [
          0,
          128,
          0
        ],
        [
          -128,
          128,
          128
        ]
      ],
      "Normal": [
        [
          0,
          0,
          1
        ],
        [
          0,
          0,
          1
        ],
        [
          0,
          0,
          1
        ],
        [
          0,
          0,
          1
        ]
      ],
      "UV0": [
        [
          0,
          0
        ],
        [
          1,
          0
        ],
        [
          0,
          1
        ],
        [
          1,
          1
        ]
      ],
      "PVTX": [
        0,
        2,
        1,
        1,
        2,
        3
      ],
      "PrimitiveType": 4,
      "LayerCount": 1,
      "FilterMode": 0,
      "TextureID": 0,
      "CoordID": 0,
      "TEXSReplaceableID": 11,
      "TEXSPath": "",
      "MaterialAlpha": 1,
      "Flags": 0,
      "NativeProfileBaseFlags": "0x7f",
      "MaterialARGB": "0xffffffff",
      "BackCull": true
    },
    "Catalog": {
      "MaxLayer": 14,
      "OrdinaryGroups": 64,
      "VariantsPerGroup": 3,
      "Present": "variant0/1/2.mdl真实可读同一合成MDX；各逻辑ModelID/替换11绑定独立",
      "Stop": "variant3.mdl与variant3.mdx双缺首孔，count3",
      "ModelStem": "R10\\Wall",
      "RowGroundTile": "Ldrt",
      "RowUpperTile": "NOTH",
      "GroundPool": [
        "Ldrt"
      ],
      "InitialRuntimeGround": [
        "Ldrt"
      ],
      "NoWarmIO": true,
      "Rule": "CatalogKey含完整有序probe/资源对象/源/profile，不含活动Selection/实际append运行集合"
    },
    "Texture": {
      "Ground": {
        "RGBA": [
          40,
          160,
          72,
          255
        ],
        "Width": 256,
        "Height": 256,
        "Levels": 1,
        "Columns": 4,
        "Sampling": "SamplingNativeGroundSingleLevel",
        "Repeat": false
      },
      "Cliff": {
        "RGBA": [
          224,
          80,
          32,
          255
        ],
        "Mips": [
          4,
          2,
          1
        ],
        "EveryTexelSame": true,
        "Sampling": "SamplingNativeCliff",
        "NativeSamplerFlags": "0x0e",
        "PhysicalBias": 0,
        "FragmentBiasBits": "0xbf004189"
      }
    },
    "Environment": {
      "Revision": 1,
      "LightingEnabled": true,
      "Fog": "FogNone",
      "ShowBlight": true,
      "ShadowEnabled": false,
      "BoundaryEnabled": false,
      "Models": 0,
      "Objects": 0,
      "Water": 0,
      "Meaning": "保default7f/BackCull及实际push127，用固定单位环境光/无雾隔离实际拓扑发布；normal位级由独立A表及GPU真实buffer另核，不冒完整DNC像素新矩阵",
      "TerrainAmbient": [
        1,
        1,
        1
      ],
      "UnitAmbient": [
        1,
        1,
        1
      ],
      "DirectionalLights": 0
    },
    "Camera": {
      "Width": 256,
      "Height": 256,
      "View": [
        1,
        0,
        0,
        0,
        0,
        0,
        1,
        0,
        0,
        1,
        0,
        0,
        -256,
        0,
        -2048,
        1
      ],
      "Projection": [
        0.0009765625,
        0,
        0,
        0,
        0,
        -0.0009765625,
        0,
        0,
        0,
        0,
        -0.000244140625,
        0,
        0,
        0,
        0,
        1
      ],
      "NativeEye": [
        256,
        0,
        2048
      ],
      "NativeDirection": [
        0,
        0,
        -1
      ],
      "ClearRGBA": [
        20,
        40,
        80,
        255
      ],
      "PixelCenterFormula": "X=8*(px+0.5-96), Y=8*(128-py-0.5); depth=(2048-Z)/4096；所有矩阵非零系数均二进制精确",
      "ProjectedWinding": "每三角形signed framebuffer XY双面积约-256，与原R9 default7f/PVTX021已验前面方向同号；未来实际GPU仍必须通过，未运行",
      "PositionInput": "GPU vertex使用Kaiju(X,Z,Y)，A literal保持WC3(X,Y,Z)，此View显式交换回投影轴"
    },
    "Controls": [
      {
        "Name": "W77",
        "Pixel": [
          84,
          138
        ],
        "Cell": [
          7,
          7
        ],
        "RayXY": [
          -92,
          -84
        ]
      },
      {
        "Name": "W87",
        "Pixel": [
          100,
          138
        ],
        "Cell": [
          8,
          7
        ],
        "RayXY": [
          36,
          -84
        ]
      },
      {
        "Name": "W78",
        "Pixel": [
          84,
          122
        ],
        "Cell": [
          7,
          8
        ],
        "RayXY": [
          -92,
          44
        ]
      },
      {
        "Name": "W88",
        "Pixel": [
          100,
          122
        ],
        "Cell": [
          8,
          8
        ],
        "RayXY": [
          36,
          44
        ]
      },
      {
        "Name": "Ground",
        "Pixel": [
          160,
          160
        ],
        "Cell": [
          12,
          5
        ],
        "RayXY": [
          516,
          -260
        ]
      },
      {
        "Name": "Clear",
        "Pixel": [
          248,
          128
        ],
        "Cell": null,
        "RayXY": [
          1220,
          -4
        ]
      }
    ],
    "Stages": [
      {
        "Stage": "G0",
        "AuthorRevision": 1,
        "Raw7BHex": "00200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf2",
        "RawSHA256": "5ede4c1092437424035630c18e63caf9df60bf6a7245df0325623453bb68b831",
        "Slots": 0,
        "ExpectedPixels": [
          {
            "Name": "W77",
            "Pixel": [
              84,
              138
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W87",
            "Pixel": [
              100,
              138
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W78",
            "Pixel": [
              84,
              122
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W88",
            "Pixel": [
              100,
              122
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Ground",
            "Pixel": [
              160,
              160
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Clear",
            "Pixel": [
              248,
              128
            ],
            "RGBA": [
              20,
              40,
              80,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          }
        ],
        "Capture": true
      },
      {
        "Stage": "G1",
        "AuthorRevision": 2,
        "Raw7BHex": "00200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000004b0200200000004b0200200000000b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000002b0200200000004b0300200000000b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000002b0200200000002b0200200000002b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf2",
        "RawSHA256": "c80ffaf035169293690a1ad445537df269e3e1b4bf1681f9dadf84781e9f1445",
        "Slots": 4,
        "ExpectedPixels": [
          {
            "Name": "W77",
            "Pixel": [
              84,
              138
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W87",
            "Pixel": [
              100,
              138
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W78",
            "Pixel": [
              84,
              122
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W88",
            "Pixel": [
              100,
              122
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Ground",
            "Pixel": [
              160,
              160
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Clear",
            "Pixel": [
              248,
              128
            ],
            "RGBA": [
              20,
              40,
              80,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          }
        ],
        "Capture": true
      },
      {
        "Stage": "G2",
        "AuthorRevision": 3,
        "Raw7BHex": "00200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000004b0200200000004b0200200000000b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000002b0200200000004b0300200000000b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000002b0200200000002b0200200000002b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200210000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf2",
        "RawSHA256": "20215b74edd924c55200b571fc7ef0cfa91295af86e24c0a097e2398b2d666e7",
        "Slots": 4,
        "ExpectedPixels": [
          {
            "Name": "W77",
            "Pixel": [
              84,
              138
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W87",
            "Pixel": [
              100,
              138
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W78",
            "Pixel": [
              84,
              122
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W88",
            "Pixel": [
              100,
              122
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Ground",
            "Pixel": [
              160,
              160
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Clear",
            "Pixel": [
              248,
              128
            ],
            "RGBA": [
              20,
              40,
              80,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          }
        ],
        "Capture": true
      },
      {
        "Stage": "U4",
        "AuthorRevision": 4,
        "Raw7BHex": "00200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000004b0200200000004b0200200000000b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000002b0200200000004b0300200000000b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000002b0200200000002b0200200000002b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf2",
        "RawSHA256": "c80ffaf035169293690a1ad445537df269e3e1b4bf1681f9dadf84781e9f1445",
        "Slots": 4,
        "ExpectedPixels": [
          {
            "Name": "W77",
            "Pixel": [
              84,
              138
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W87",
            "Pixel": [
              100,
              138
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W78",
            "Pixel": [
              84,
              122
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W88",
            "Pixel": [
              100,
              122
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Ground",
            "Pixel": [
              160,
              160
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Clear",
            "Pixel": [
              248,
              128
            ],
            "RGBA": [
              20,
              40,
              80,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          }
        ],
        "Capture": false
      },
      {
        "Stage": "G3",
        "AuthorRevision": 5,
        "Raw7BHex": "00200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf2",
        "RawSHA256": "5ede4c1092437424035630c18e63caf9df60bf6a7245df0325623453bb68b831",
        "Slots": 0,
        "ExpectedPixels": [
          {
            "Name": "W77",
            "Pixel": [
              84,
              138
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W87",
            "Pixel": [
              100,
              138
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W78",
            "Pixel": [
              84,
              122
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W88",
            "Pixel": [
              100,
              122
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Ground",
            "Pixel": [
              160,
              160
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Clear",
            "Pixel": [
              248,
              128
            ],
            "RGBA": [
              20,
              40,
              80,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          }
        ],
        "Capture": true
      },
      {
        "Stage": "R6",
        "AuthorRevision": 6,
        "Raw7BHex": "00200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000004b0200200000004b0200200000000b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000002b0200200000004b0300200000000b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000002b0200200000002b0200200000002b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf2",
        "RawSHA256": "c80ffaf035169293690a1ad445537df269e3e1b4bf1681f9dadf84781e9f1445",
        "Slots": 4,
        "ExpectedPixels": [
          {
            "Name": "W77",
            "Pixel": [
              84,
              138
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W87",
            "Pixel": [
              100,
              138
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W78",
            "Pixel": [
              84,
              122
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W88",
            "Pixel": [
              100,
              122
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Ground",
            "Pixel": [
              160,
              160
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Clear",
            "Pixel": [
              248,
              128
            ],
            "RGBA": [
              20,
              40,
              80,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          }
        ],
        "Capture": false
      },
      {
        "Stage": "G4",
        "AuthorRevision": 7,
        "Raw7BHex": "00200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000004b0200200000004b0200200000000b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000002b0200200000004b0300200000000b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000002b0200200000002b0200200000002b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf280200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf2",
        "RawSHA256": "5874300635e598709fcd15f54602029a8647c7c97ce8001e6fa6e31228b6d1f0",
        "Slots": 4,
        "ExpectedPixels": [
          {
            "Name": "W77",
            "Pixel": [
              84,
              138
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W87",
            "Pixel": [
              100,
              138
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W78",
            "Pixel": [
              84,
              122
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W88",
            "Pixel": [
              100,
              122
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Ground",
            "Pixel": [
              160,
              160
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Clear",
            "Pixel": [
              248,
              128
            ],
            "RGBA": [
              20,
              40,
              80,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          }
        ],
        "Capture": true
      },
      {
        "Stage": "G5",
        "AuthorRevision": 7,
        "Raw7BHex": "00200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000004b0200200000004b0200200000000b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000002b0200200000004b0300200000000b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000002b0200200000002b0200200000002b0200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf280200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf200200000000bf2",
        "RawSHA256": "5874300635e598709fcd15f54602029a8647c7c97ce8001e6fa6e31228b6d1f0",
        "Slots": 4,
        "ExpectedPixels": [
          {
            "Name": "W77",
            "Pixel": [
              84,
              138
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W87",
            "Pixel": [
              100,
              138
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W78",
            "Pixel": [
              84,
              122
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "W88",
            "Pixel": [
              100,
              122
            ],
            "RGBA": [
              224,
              80,
              32,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Ground",
            "Pixel": [
              160,
              160
            ],
            "RGBA": [
              40,
              160,
              72,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          },
          {
            "Name": "Clear",
            "Pixel": [
              248,
              128
            ],
            "RGBA": [
              20,
              40,
              80,
              255
            ],
            "RGBTolerance": 2,
            "AlphaTolerance": 0
          }
        ],
        "Capture": true
      }
    ],
    "FarHeight": {
      "Point": [
        14,
        14
      ],
      "Index": 252,
      "WorldXY": [
        768,
        768
      ],
      "Rev3Point7B": "00210000000bf2",
      "Rev7Point7B": "80200000000bf2",
      "Operation": "公开精确low14 Edit/Undo，不用Raise brush或推测brush强度",
      "NativeVisitChunk": [
        3,
        3
      ],
      "Condition": "A four-wall-reference-r0独立读域已闭：18个base原点与34个normal原点均不含252，native只chunk15，normal候选12..16不交四墙；不是按距离推断"
    }
  },
  "Maintenance": {
    "ProofPath": "tmp/r10-candidate/a-editing-r0/noop-maintenance-proof-r0.json",
    "ProofBytes": 11020,
    "ProofSHA256": "644d1ee5250d22b133a5fa81c9fb10688cc652cec764e28fbd779cff4bd2d002",
    "AOriginalProofPreserved": true,
    "Width": 9,
    "Height": 9,
    "RawSHA256": "28b4298a60376cded755e26e145368914367b7c4e99bcd35beea300e63543bbc",
    "AuthorRevision": 3,
    "Row0": "C000/Same\\Same/Ldrt/NOTH",
    "CompleteGroups": 64,
    "CountPerGroup": 1,
    "ModelMDXHex": "4d444c58564552530400000020030000544558530c0100000b0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004d544c53300000003000000000000000000000004c415953010000001c000000000000000000000000000000ffffffff000000000000803f47454f53f1000000f10000005652545803000000000080c10000804100000000000080410000804100000000000080c100004042000000004e524d530300000000000000000000000000803f00000000000000000000803f00000000000000000000803f50545950010000000400000050434e5401000000030000005056545803000000000001000200474e4458030000000000004d544743000000004d4154530000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005556415301000000555642530300000000000000000000000000803f00000000000000000000803f",
    "ModelBytes": 597,
    "ModelSHA256": "fe36a4815af6b420e5224ece7cc19349e7bc9d4b3ff9a6e2d29eb0010e53c2db",
    "SourcePosition": [
      [
        -16,
        16,
        0
      ],
      [
        16,
        16,
        0
      ],
      [
        -16,
        48,
        0
      ]
    ],
    "PVTX": [
      0,
      1,
      2
    ],
    "ModelScope": "对应A补件的同一3点/源normal/1层受信合成格式，无active slot，不冒客户端stock源",
    "Preflight": "完整冷绑定，精确(6,6)+1再-1到hot3，均0draw；M0前完成CPU派生，不为前奏额外注册GPU完成",
    "ExpectedDraws": 81,
    "TransientWrites": 56,
    "DirtyRebuildChunkSet": [
      0,
      1,
      2,
      3
    ],
    "Net7BChanges": 0,
    "HistoryAdded": 0,
    "RuntimeGroundAppend": 0,
    "NativeMaintenance": true,
    "RequireRuntimeChanged": false,
    "RequireGeometryKeyChange": false,
    "NextRaw82": 12623,
    "Submissions": [
      "M0-before-maintenance-NoCapture",
      "M1-after-maintenance-NoCapture"
    ],
    "EachRegistersObserver": true,
    "ImageCopy": 0,
    "Raw7BHex": "00200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000004b0200200000004b0200200000002b0200200000002b0200200000002b0200200000000b0200200000000b0200200000000b0200200000000b0200200000004b0200200000002b0200200000000b0200200000004b0200200000002b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000002b0200200000002b0200200000004b0200200000004b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000004b0200200000004b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b02",
    "W3EHex": "573345210b0000004c01000000010000004c6472741100000043303030433030304330303043303030433030304330303043303030433030304330303043303030433030304330303043303030433030304330303043303030434c64690900000009000000000000000000000000200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000004b0200200000004b0200200000002b0200200000002b0200200000002b0200200000000b0200200000000b0200200000000b0200200000000b0200200000004b0200200000002b0200200000000b0200200000004b0200200000002b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000002b0200200000002b0200200000004b0200200000004b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000004b0200200000004b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b0200200000000b02",
    "W3EBytes": 676,
    "W3ESHA256": "c51713aef440b8465860f28888e3264b93d2a9b699e4c75cf6bb294f88431b17",
    "CliffIDs": [
      "C000",
      "C000",
      "C000",
      "C000",
      "C000",
      "C000",
      "C000",
      "C000",
      "C000",
      "C000",
      "C000",
      "C000",
      "C000",
      "C000",
      "C000",
      "C000",
      "CLdi"
    ],
    "TestRandomLifecycle": "主图与维护图是两个独立注入seed1的测试域；维护前奏0draw。主图同Doc恢复保原Process，不重seed，不冒产品同进程可多流。"
  },
  "Counts": {
    "CaptureRequests": 6,
    "ActualFenceImageCopies": 6,
    "NoCaptureSubmissions": 2,
    "RegisteredObserverCompletions": 8,
    "OldGPUMains": 0,
    "RootMergedCPUMains": 180,
    "RootMergedPackages": 9,
    "Source": "root-coordination/scope-review-r0.json只读候选，不在本轮落脚本或运行"
  },
  "NotClaimed": [
    "不是实际运行结果",
    "不是stock自然墙或原D3D8/FPCW像素oracle",
    "不是多GEOS/0层GPU覆盖",
    "无岸线/水/坡作者/特殊删除/FX新增",
    "此处主图不混维护图的RGBA相等结论"
  ],
  "EmptyBlightBinding": {
    "Required": true,
    "MainAndMaintenance": true,
    "AuthorBlightPoints": 0,
    "Quads": 0,
    "Definition": "真实CompileDefinition(ResourceKey非零/Extended=false/UVQualityCache0)及按最终Surface CompileCold；不传nil绕过Plan/旧R7空态门",
    "Texture": {
      "RGBA": [
        96,
        48,
        144,
        255
      ],
      "Mips": [
        4,
        2,
        1
      ],
      "Flags": "0x0e",
      "Outcome": "BlightOrdinary",
      "Sampling": "SamplingNativeBlight"
    },
    "Profile": "DefaultBlightProfile按实际embed SPV字节取SHA，不伪hash或新shader",
    "Expected": "每次Plan.AfterBlight/Receipt.BlightSampleHash保持真实绑定，零draw不等于未更新"
  }
}
`
const r10FrozenWalls = `{
  "Scope": "R10计划事前独立有理数/RNE64参考；未加载产品、Go、原PE或CRT；不是原现场FPCW实测",
  "Reference": [
    "R6原73E508/73D450/73D830完整零项顺序与封存angle证书",
    "608880 flags4仅low14、5A5270原双线性、571CE0点normal、57F290落点",
    "57F3A0原位置距平方<=4接缝；本例所有参与normal精确+Z，任意实际原序合并后仍+Z"
  ],
  "IndependentMath": "Fraction逐步RNE64、float32存储、160项三角级数与180位sqrt区间；无产品import/call",
  "Grid": {
    "Width": 17,
    "Height": 17,
    "AuthorOrigin": [
      -1024,
      -1024
    ],
    "Before7BHex": "00200000000bf2",
    "MaxHeight": 1536,
    "MaxLayer": 14,
    "NativeChunkWidth": 4
  },
  "AngleBits": "bfc90fdc",
  "Sin32": {
    "value": -1.0,
    "bits": "bf800000"
  },
  "Cos32": {
    "value": -1.6292068494294654e-07,
    "bits": "b42eef4c"
  },
  "ZScale32": {
    "value": 0.9999999403953552,
    "bits": "3f7fffff"
  },
  "Source": {
    "GEOS": 1,
    "Position": [
      [
        0,
        0,
        0
      ],
      [
        -128,
        0,
        128
      ],
      [
        0,
        128,
        0
      ],
      [
        -128,
        128,
        128
      ]
    ],
    "Normal": [
      [
        0,
        0,
        1
      ],
      [
        0,
        0,
        1
      ],
      [
        0,
        0,
        1
      ],
      [
        0,
        0,
        1
      ]
    ],
    "UV0": [
      [
        0,
        0
      ],
      [
        1,
        0
      ],
      [
        0,
        1
      ],
      [
        1,
        1
      ]
    ],
    "PVTX": [
      0,
      2,
      1,
      1,
      2,
      3
    ],
    "StaticLayers": 1,
    "BaseFlags": 127,
    "Meaning": "合成有效专用MDX source，显式倾斜源顶点/全+Z源normal，不冒stock自然墙"
  },
  "PrimaryDisplayChunks": [
    5,
    9,
    6,
    10
  ],
  "DirtyRebuildOrder": [
    5,
    6,
    9,
    10
  ],
  "Scheduling": "本批涉及chunk均已驻留；原5E5290物理148B数组序，逐块56D260，非Primary或全清后批建",
  "ColdWallAtRevision2": [
    {
      "cell": [
        7,
        7
      ],
      "cellID": 119,
      "ownerChunk": 5,
      "anchor": [
        -128,
        -128,
        0
      ],
      "key": "ABAA",
      "variation": 2,
      "vertices": [
        {
          "source": [
            0,
            0,
            0
          ],
          "position": [
            {
              "value": -128.0,
              "bits": "c3000000"
            },
            {
              "value": -128.0,
              "bits": "c3000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            7,
            7
          ],
          "aliasOriginPoint": 126,
          "pointsXY": [
            [
              7,
              7
            ],
            [
              8,
              7
            ],
            [
              7,
              8
            ],
            [
              8,
              8
            ]
          ],
          "pointIDs": [
            126,
            127,
            143,
            144
          ],
          "normalRawPointIDs": [
            109,
            110,
            125,
            126,
            127,
            128,
            142,
            143,
            144,
            145,
            160,
            161
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 0.0,
            "bits": "00000000"
          },
          "v": {
            "value": 0.0,
            "bits": "00000000"
          }
        },
        {
          "source": [
            -128,
            0,
            128
          ],
          "position": [
            {
              "value": -127.9999771118164,
              "bits": "c2fffffd"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 127.99999237060547,
              "bits": "42ffffff"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            7,
            8
          ],
          "aliasOriginPoint": 143,
          "pointsXY": [
            [
              7,
              8
            ],
            [
              8,
              8
            ],
            [
              7,
              9
            ],
            [
              8,
              9
            ]
          ],
          "pointIDs": [
            143,
            144,
            160,
            161
          ],
          "normalRawPointIDs": [
            126,
            127,
            142,
            143,
            144,
            145,
            159,
            160,
            161,
            162,
            177,
            178
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 1.7881393432617188e-07,
            "bits": "34400000"
          },
          "v": {
            "value": 0.0,
            "bits": "00000000"
          }
        },
        {
          "source": [
            0,
            128,
            0
          ],
          "position": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": -128.00001525878906,
              "bits": "c3000001"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            8,
            6
          ],
          "aliasOriginPoint": 110,
          "pointsXY": [
            [
              8,
              6
            ],
            [
              9,
              6
            ],
            [
              8,
              7
            ],
            [
              9,
              7
            ]
          ],
          "pointIDs": [
            110,
            111,
            127,
            128
          ],
          "normalRawPointIDs": [
            93,
            94,
            109,
            110,
            111,
            112,
            126,
            127,
            128,
            129,
            144,
            145
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 0.0,
            "bits": "00000000"
          },
          "v": {
            "value": 0.9999998807907104,
            "bits": "3f7ffffe"
          }
        },
        {
          "source": [
            -128,
            128,
            128
          ],
          "position": [
            {
              "value": 2.0853847672697157e-05,
              "bits": "37aeef4c"
            },
            {
              "value": -2.0853847672697157e-05,
              "bits": "b7aeef4c"
            },
            {
              "value": 127.99999237060547,
              "bits": "42ffffff"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            8,
            7
          ],
          "aliasOriginPoint": 127,
          "pointsXY": [
            [
              8,
              7
            ],
            [
              9,
              7
            ],
            [
              8,
              8
            ],
            [
              9,
              8
            ]
          ],
          "pointIDs": [
            127,
            128,
            144,
            145
          ],
          "normalRawPointIDs": [
            110,
            111,
            126,
            127,
            128,
            129,
            143,
            144,
            145,
            146,
            161,
            162
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 1.6292068494294654e-07,
            "bits": "342eef4c"
          },
          "v": {
            "value": 0.9999998211860657,
            "bits": "3f7ffffd"
          }
        }
      ]
    },
    {
      "cell": [
        8,
        7
      ],
      "cellID": 120,
      "ownerChunk": 6,
      "anchor": [
        0,
        -128,
        0
      ],
      "key": "BAAA",
      "variation": 2,
      "vertices": [
        {
          "source": [
            0,
            0,
            0
          ],
          "position": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": -128.0,
              "bits": "c3000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            8,
            7
          ],
          "aliasOriginPoint": 127,
          "pointsXY": [
            [
              8,
              7
            ],
            [
              9,
              7
            ],
            [
              8,
              8
            ],
            [
              9,
              8
            ]
          ],
          "pointIDs": [
            127,
            128,
            144,
            145
          ],
          "normalRawPointIDs": [
            110,
            111,
            126,
            127,
            128,
            129,
            143,
            144,
            145,
            146,
            161,
            162
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 0.0,
            "bits": "00000000"
          },
          "v": {
            "value": 0.0,
            "bits": "00000000"
          }
        },
        {
          "source": [
            -128,
            0,
            128
          ],
          "position": [
            {
              "value": 2.0853847672697157e-05,
              "bits": "37aeef4c"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 127.99999237060547,
              "bits": "42ffffff"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            8,
            8
          ],
          "aliasOriginPoint": 144,
          "pointsXY": [
            [
              8,
              8
            ],
            [
              9,
              8
            ],
            [
              8,
              9
            ],
            [
              9,
              9
            ]
          ],
          "pointIDs": [
            144,
            145,
            161,
            162
          ],
          "normalRawPointIDs": [
            127,
            128,
            143,
            144,
            145,
            146,
            160,
            161,
            162,
            163,
            178,
            179
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 1.6292068494294654e-07,
            "bits": "342eef4c"
          },
          "v": {
            "value": 0.0,
            "bits": "00000000"
          }
        },
        {
          "source": [
            0,
            128,
            0
          ],
          "position": [
            {
              "value": 128.0,
              "bits": "43000000"
            },
            {
              "value": -128.00001525878906,
              "bits": "c3000001"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            9,
            6
          ],
          "aliasOriginPoint": 111,
          "pointsXY": [
            [
              9,
              6
            ],
            [
              10,
              6
            ],
            [
              9,
              7
            ],
            [
              10,
              7
            ]
          ],
          "pointIDs": [
            111,
            112,
            128,
            129
          ],
          "normalRawPointIDs": [
            94,
            95,
            110,
            111,
            112,
            113,
            127,
            128,
            129,
            130,
            145,
            146
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 0.0,
            "bits": "00000000"
          },
          "v": {
            "value": 0.9999998807907104,
            "bits": "3f7ffffe"
          }
        },
        {
          "source": [
            -128,
            128,
            128
          ],
          "position": [
            {
              "value": 128.00001525878906,
              "bits": "43000001"
            },
            {
              "value": -2.0853847672697157e-05,
              "bits": "b7aeef4c"
            },
            {
              "value": 127.99999237060547,
              "bits": "42ffffff"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            9,
            7
          ],
          "aliasOriginPoint": 128,
          "pointsXY": [
            [
              9,
              7
            ],
            [
              10,
              7
            ],
            [
              9,
              8
            ],
            [
              10,
              8
            ]
          ],
          "pointIDs": [
            128,
            129,
            145,
            146
          ],
          "normalRawPointIDs": [
            111,
            112,
            127,
            128,
            129,
            130,
            144,
            145,
            146,
            147,
            162,
            163
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 1.1920928955078125e-07,
            "bits": "34000000"
          },
          "v": {
            "value": 0.9999998211860657,
            "bits": "3f7ffffd"
          }
        }
      ]
    },
    {
      "cell": [
        7,
        8
      ],
      "cellID": 135,
      "ownerChunk": 9,
      "anchor": [
        -128,
        0,
        0
      ],
      "key": "AABA",
      "variation": 1,
      "vertices": [
        {
          "source": [
            0,
            0,
            0
          ],
          "position": [
            {
              "value": -128.0,
              "bits": "c3000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            7,
            8
          ],
          "aliasOriginPoint": 143,
          "pointsXY": [
            [
              7,
              8
            ],
            [
              8,
              8
            ],
            [
              7,
              9
            ],
            [
              8,
              9
            ]
          ],
          "pointIDs": [
            143,
            144,
            160,
            161
          ],
          "normalRawPointIDs": [
            126,
            127,
            142,
            143,
            144,
            145,
            159,
            160,
            161,
            162,
            177,
            178
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 0.0,
            "bits": "00000000"
          },
          "v": {
            "value": 0.0,
            "bits": "00000000"
          }
        },
        {
          "source": [
            -128,
            0,
            128
          ],
          "position": [
            {
              "value": -127.9999771118164,
              "bits": "c2fffffd"
            },
            {
              "value": 128.0,
              "bits": "43000000"
            },
            {
              "value": 127.99999237060547,
              "bits": "42ffffff"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            7,
            9
          ],
          "aliasOriginPoint": 160,
          "pointsXY": [
            [
              7,
              9
            ],
            [
              8,
              9
            ],
            [
              7,
              10
            ],
            [
              8,
              10
            ]
          ],
          "pointIDs": [
            160,
            161,
            177,
            178
          ],
          "normalRawPointIDs": [
            143,
            144,
            159,
            160,
            161,
            162,
            176,
            177,
            178,
            179,
            194,
            195
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 1.7881393432617188e-07,
            "bits": "34400000"
          },
          "v": {
            "value": 0.0,
            "bits": "00000000"
          }
        },
        {
          "source": [
            0,
            128,
            0
          ],
          "position": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": -2.0853847672697157e-05,
              "bits": "b7aeef4c"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            8,
            7
          ],
          "aliasOriginPoint": 127,
          "pointsXY": [
            [
              8,
              7
            ],
            [
              9,
              7
            ],
            [
              8,
              8
            ],
            [
              9,
              8
            ]
          ],
          "pointIDs": [
            127,
            128,
            144,
            145
          ],
          "normalRawPointIDs": [
            110,
            111,
            126,
            127,
            128,
            129,
            143,
            144,
            145,
            146,
            161,
            162
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 0.0,
            "bits": "00000000"
          },
          "v": {
            "value": 0.9999998211860657,
            "bits": "3f7ffffd"
          }
        },
        {
          "source": [
            -128,
            128,
            128
          ],
          "position": [
            {
              "value": 2.0853847672697157e-05,
              "bits": "37aeef4c"
            },
            {
              "value": 127.9999771118164,
              "bits": "42fffffd"
            },
            {
              "value": 127.99999237060547,
              "bits": "42ffffff"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            8,
            8
          ],
          "aliasOriginPoint": 144,
          "pointsXY": [
            [
              8,
              8
            ],
            [
              9,
              8
            ],
            [
              8,
              9
            ],
            [
              9,
              9
            ]
          ],
          "pointIDs": [
            144,
            145,
            161,
            162
          ],
          "normalRawPointIDs": [
            127,
            128,
            143,
            144,
            145,
            146,
            160,
            161,
            162,
            163,
            178,
            179
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 1.6292068494294654e-07,
            "bits": "342eef4c"
          },
          "v": {
            "value": 0.9999998211860657,
            "bits": "3f7ffffd"
          }
        }
      ]
    },
    {
      "cell": [
        8,
        8
      ],
      "cellID": 136,
      "ownerChunk": 10,
      "anchor": [
        0,
        0,
        0
      ],
      "key": "AAAB",
      "variation": 2,
      "vertices": [
        {
          "source": [
            0,
            0,
            0
          ],
          "position": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            8,
            8
          ],
          "aliasOriginPoint": 144,
          "pointsXY": [
            [
              8,
              8
            ],
            [
              9,
              8
            ],
            [
              8,
              9
            ],
            [
              9,
              9
            ]
          ],
          "pointIDs": [
            144,
            145,
            161,
            162
          ],
          "normalRawPointIDs": [
            127,
            128,
            143,
            144,
            145,
            146,
            160,
            161,
            162,
            163,
            178,
            179
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 0.0,
            "bits": "00000000"
          },
          "v": {
            "value": 0.0,
            "bits": "00000000"
          }
        },
        {
          "source": [
            -128,
            0,
            128
          ],
          "position": [
            {
              "value": 2.0853847672697157e-05,
              "bits": "37aeef4c"
            },
            {
              "value": 128.0,
              "bits": "43000000"
            },
            {
              "value": 127.99999237060547,
              "bits": "42ffffff"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            8,
            9
          ],
          "aliasOriginPoint": 161,
          "pointsXY": [
            [
              8,
              9
            ],
            [
              9,
              9
            ],
            [
              8,
              10
            ],
            [
              9,
              10
            ]
          ],
          "pointIDs": [
            161,
            162,
            178,
            179
          ],
          "normalRawPointIDs": [
            144,
            145,
            160,
            161,
            162,
            163,
            177,
            178,
            179,
            180,
            195,
            196
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 1.6292068494294654e-07,
            "bits": "342eef4c"
          },
          "v": {
            "value": 0.0,
            "bits": "00000000"
          }
        },
        {
          "source": [
            0,
            128,
            0
          ],
          "position": [
            {
              "value": 128.0,
              "bits": "43000000"
            },
            {
              "value": -2.0853847672697157e-05,
              "bits": "b7aeef4c"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            9,
            7
          ],
          "aliasOriginPoint": 128,
          "pointsXY": [
            [
              9,
              7
            ],
            [
              10,
              7
            ],
            [
              9,
              8
            ],
            [
              10,
              8
            ]
          ],
          "pointIDs": [
            128,
            129,
            145,
            146
          ],
          "normalRawPointIDs": [
            111,
            112,
            127,
            128,
            129,
            130,
            144,
            145,
            146,
            147,
            162,
            163
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 0.0,
            "bits": "00000000"
          },
          "v": {
            "value": 0.9999998211860657,
            "bits": "3f7ffffd"
          }
        },
        {
          "source": [
            -128,
            128,
            128
          ],
          "position": [
            {
              "value": 128.00001525878906,
              "bits": "43000001"
            },
            {
              "value": 127.9999771118164,
              "bits": "42fffffd"
            },
            {
              "value": 127.99999237060547,
              "bits": "42ffffff"
            }
          ],
          "normalBeforeSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "normalAfterSeam": [
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 0.0,
              "bits": "00000000"
            },
            {
              "value": 1.0,
              "bits": "3f800000"
            }
          ],
          "actualCell": [
            9,
            8
          ],
          "aliasOriginPoint": 145,
          "pointsXY": [
            [
              9,
              8
            ],
            [
              10,
              8
            ],
            [
              9,
              9
            ],
            [
              10,
              9
            ]
          ],
          "pointIDs": [
            145,
            146,
            162,
            163
          ],
          "normalRawPointIDs": [
            128,
            129,
            144,
            145,
            146,
            147,
            161,
            162,
            163,
            164,
            179,
            180
          ],
          "inside": true,
          "normalWrite": true,
          "u": {
            "value": 1.1920928955078125e-07,
            "bits": "34000000"
          },
          "v": {
            "value": 0.9999998211860657,
            "bits": "3f7ffffd"
          }
        }
      ]
    }
  ],
  "BaseRawPointIDs": [
    110,
    111,
    112,
    126,
    127,
    128,
    129,
    143,
    144,
    145,
    146,
    160,
    161,
    162,
    163,
    177,
    178,
    179
  ],
  "NormalRawPointIDs": [
    93,
    94,
    95,
    109,
    110,
    111,
    112,
    113,
    125,
    126,
    127,
    128,
    129,
    130,
    142,
    143,
    144,
    145,
    146,
    147,
    159,
    160,
    161,
    162,
    163,
    164,
    176,
    177,
    178,
    179,
    180,
    194,
    195,
    196
  ],
  "AliasOriginPointIDs": [
    110,
    111,
    126,
    127,
    128,
    143,
    144,
    145,
    160,
    161
  ],
  "FarEdit": {
    "XY": [
      14,
      14
    ],
    "PointID": 252,
    "BeforeHex": "00200000000bf2",
    "Revision3Hex": "00210000000bf2",
    "Revision7Hex": "80200000000bf2",
    "Mode": "精确low14 Edit，不是原raise brush，不触发5A65A0松弛",
    "NativeVisits": [
      15
    ],
    "RawReadOverlap": false,
    "NormalRawReadOverlap": false,
    "DirtyChunkOverlap": false,
    "NativePointNormalChunkRange": [
      12,
      12,
      16,
      16
    ],
    "Reason": "14*128±129均入chunk3,3；normal候选与墙读点/四个owner不交，墙seam位置亦不交"
  },
  "Stages": [
    {
      "Revision": 1,
      "WallSlots": 0,
      "Meaning": "V01 Before完整平地"
    },
    {
      "Revision": 2,
      "WallSlots": 4,
      "Use": "ColdWallAtRevision2",
      "Meaning": "原+1生成四墙，cold1"
    },
    {
      "Revision": 3,
      "WallSlots": 4,
      "Use": "ColdWallAtRevision2",
      "Meaning": "far精确low14+256，仅chunk15和其真实ground闭包，墙不热重写；CP3"
    },
    {
      "Revision": 4,
      "WallSlots": 4,
      "Use": "ColdWallAtRevision2",
      "Meaning": "Undo far，墙同值"
    },
    {
      "Revision": 5,
      "WallSlots": 0,
      "Meaning": "Undo Raise，四墙退休"
    },
    {
      "Revision": 6,
      "WallSlots": 4,
      "Use": "ColdWallAtRevision2",
      "Meaning": "Redo Raise原7B，不重抽；原dirty再cold1造墙"
    },
    {
      "Revision": 7,
      "WallSlots": 4,
      "Use": "ColdWallAtRevision2",
      "Meaning": "far精确low14+128；raw7不等CP3"
    },
    {
      "Revision": "restore7",
      "WallSlots": 4,
      "Use": "ColdWallAtRevision2",
      "Meaning": "同三CP+四原尾实际恢复；必须核order/key链，不用终点字面量替代回放"
    }
  ],
  "Boundaries": [
    "此参考只证明上述专用四点source；任意stock GEOS远读必须由A真实reverse判断，不能按地图距离猜",
    "原normal源全+Z但源形状有坡度，此输入显式保normal；不声称自然几何法线应与源normal相同",
    "发布地表H7含layer，与flags4的模型base不同，不把中心层3的+128重复加到墙模型Z",
    "正常剔除/屏幕投影/像素颜色由B独立给定，不由本参考确认现场GPU"
  ]
}
`

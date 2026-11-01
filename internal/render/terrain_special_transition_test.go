package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unsafe"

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

// 此输入只装载事前源字节；期望像素保留在独立oracle，不从本夹具采样生成。
type R15TestInput struct {
	Schema              int
	Version             string
	Width, Height       uint32
	Origin              [2]float32
	Points              [][7]byte
	GroundIDs, CliffIDs [][4]byte
	RawSpecial          []special.RawRecord
	Models              []struct{ Name, RequestedPath, MDXBase64, MDXSHA256 string }
	TypeModels          map[string]string
	Footprint           struct {
		Width, Height uint32
		RGBA          []byte
		SHA256        string
	}
	Colors      map[string][4]byte
	Place       editdoc.SpecialPlace
	Move, Reset struct {
		TargetTypeID [4]byte
		World        [2]float32
	}
	FarHeight editdoc.HeightEdit
	SavedSHD  struct {
		Width, Height int
		Rect          [4]int
		Nonzero       byte
		LUTNonzero    [4]byte
	}
	View struct {
		Width, Height    uint32
		View, Projection [16]float32
		Eye, Direction   [3]float32
		Clear            [4]byte
	}
}

type r15CatalogProvider struct {
	u                                            cliff.Key
	ground                                       *water.GroundDefinition
	sources                                      map[string]*mdx.TerrainSourceDefinition
	poolPaths, maxBindings, maxPathBytes, points uint64
}

func (p *r15CatalogProvider) ResourceUniverseKey() cliff.Key { return p.u }
func (p *r15CatalogProvider) QuoteSpecialCatalog(in editdoc.SpecialCatalogQuoteInput) (editdoc.SpecialCatalogQuote, error) {
	if in.Before == nil || in.Before.Info().UniverseKey != p.u || len(in.CliffIDs) == 0 || p.poolPaths == 0 || p.maxBindings == 0 || p.maxPathBytes == 0 || p.points == 0 {
		return editdoc.SpecialCatalogQuote{}, errors.New("固定special目录/实际预冷计数不完整")
	}
	// 此受控池的Wall/Ramp行共用相同单变体规则。按全部可达低4位域放大真实旧目录，
	// 覆盖Before到真实prefix中间目录；完整Cliff头字节另外计，不把新目录误当净增。
	domains := uint64(min(15, len(in.CliffIDs)))
	runtime := uint64(in.MaxRuntimeCount)
	var oldMeta, oldModels, poolModels, newBindings terrainByteBudget
	oldMeta.add(in.Before.MetadataBytes(), domains)
	oldModels.add(in.Before.Info().ModelCount, domains)
	poolModels.add(p.poolPaths, domains)
	if oldMeta.err != nil || oldModels.err != nil || poolModels.err != nil {
		return editdoc.SpecialCatalogQuote{}, editdoc.ErrHistoryBudget
	}
	newModels := min(runtime, poolModels.bytes)
	newBindings.add(newModels, p.maxBindings)
	if newBindings.err != nil {
		return editdoc.SpecialCatalogQuote{}, editdoc.ErrHistoryBudget
	}
	var retained, workspace terrainByteBudget
	// 四倍旧小目录含克隆map/请求及路径容量，也盖住A的旧texture/modelIDs名义前闸；
	// 512/model与2048/runtime另覆盖该前闸、slot分组/规则及append容量，模型/纹理正文只借固定池。
	retained.add(oldMeta.bytes, 4)
	retained.add(oldModels.bytes, 512)
	retained.add(runtime, 512)
	retained.add(newModels, 2*(uint64(unsafe.Sizeof(cliff.ModelResource{}))+uint64(unsafe.Sizeof(cliff.ModelRequest{}))+2*p.maxPathBytes+192))
	retained.add(newBindings.bytes, 2*(uint64(unsafe.Sizeof(cliff.TextureBinding{}))+96))
	retained.add(runtime, 2048)
	retained.add(uint64(len(in.CliffIDs)), 16)
	retained.add(1, uint64(unsafe.Sizeof(cliff.TopologyCatalog{}))+uint64(unsafe.Sizeof(cliff.TopologyCatalogInput{}))+8192)
	// 临时请求/绑定、排序key与special选择的points*128预留均按真实计数封上界。
	workspace.add(oldMeta.bytes, 2)
	workspace.add(oldModels.bytes, 2*(uint64(unsafe.Sizeof(cliff.ModelRequest{}))+p.maxPathBytes+128))
	workspace.add(newModels, 2*(uint64(unsafe.Sizeof(cliff.ModelRequest{}))+p.maxPathBytes+128))
	workspace.add(newBindings.bytes, 2*uint64(unsafe.Sizeof(cliff.TextureBinding{})))
	workspace.add(runtime, 512)
	workspace.add(p.points, 128)
	workspace.add(uint64(len(in.CliffIDs)), 16)
	workspace.add(1, 8192)
	if retained.err != nil || workspace.err != nil || retained.bytes > in.MaxOwnedBytes || workspace.bytes > in.MaxOwnedBytes-retained.bytes {
		return editdoc.SpecialCatalogQuote{}, editdoc.ErrHistoryBudget
	}
	q := editdoc.SpecialCatalogQuote{ResourceUniverseKey: p.u, BeforeCatalogKey: in.Before.Info().Key, CliffPaletteKey: cliff.CliffPaletteKey(in.CliffIDs), MaxRuntimeCount: in.MaxRuntimeCount, MetadataOwnedUpper: retained.bytes, WorkspacePeakUpper: workspace.bytes}
	h := sha256.New()
	h.Write([]byte("R15/B/actual-special-catalog-quote/1"))
	h.Write(p.u[:])
	h.Write(q.BeforeCatalogKey[:])
	h.Write(q.CliffPaletteKey[:])
	h.Write(binary.LittleEndian.AppendUint32(nil, q.MaxRuntimeCount))
	for _, n := range []uint64{q.MetadataOwnedUpper, q.WorkspacePeakUpper, p.poolPaths, p.maxBindings, p.maxPathBytes, p.points} {
		h.Write(binary.LittleEndian.AppendUint64(nil, n))
	}
	copy(q.Key[:], h.Sum(nil))
	return q, nil
}
func (p *r15CatalogProvider) resolve(request cliff.ModelRequest, _ cliff.FourCC) (cliff.ModelResource, []cliff.TextureBinding, error) {
	source := p.sources[strings.ToLower(strings.ReplaceAll(request.RequestedPath, "/", "\\"))]
	if source == nil {
		source = p.sources["ordinary"]
	}
	if source == nil {
		return cliff.ModelResource{}, nil, errors.New("固定预冷池缺实际source")
	}
	model := cliff.ModelResource{ID: request.ID, Source: source}
	var bindings []cliff.TextureBinding
	for _, r := range source.TextureRequirements() {
		object := cliff.TextureObjectKey{52}
		if r.Source.ReplaceableID == 11 {
			object = cliff.TextureObjectKey{byte(50 + request.CliffTypeIndex)}
		}
		bindings = append(bindings, cliff.TextureBinding{Model: request.ID, TextureID: r.TextureID, Object: object})
	}
	return model, bindings, nil
}
func (p *r15CatalogProvider) CompileSpecialCatalog(in editdoc.SpecialCatalogInput) (*cliff.TopologyCatalog, error) {
	if in.Before == nil || in.Base == nil || in.After == nil || in.Native == nil || in.Quote.ResourceUniverseKey != p.u || in.After.Info().RuntimeCount > in.Quote.MaxRuntimeCount {
		return nil, errors.New("special固定目录非同体")
	}
	var credit terrainByteBudget
	credit.add(in.Quote.MetadataOwnedUpper, 1)
	credit.add(in.Quote.WorkspacePeakUpper, 1)
	if credit.err != nil {
		return nil, editdoc.ErrHistoryBudget
	}
	expected, err := p.QuoteSpecialCatalog(editdoc.SpecialCatalogQuoteInput{Before: in.Before, CliffIDs: in.CliffIDs, MaxRuntimeCount: in.Quote.MaxRuntimeCount, MaxOwnedBytes: credit.bytes})
	if err != nil {
		return nil, err
	}
	if expected != in.Quote || in.Limits.MaxOwnedBytes < in.Quote.MetadataOwnedUpper {
		return nil, editdoc.ErrHistoryBudget
	}
	snap := cliff.GroundSnapshot{Stamp: in.Stamp, Ground: p.ground, View: water.GroundView{Width: in.Native.Info().Width, Height: in.Native.Info().Height, Native: in.Native, Deformation: water.GroundDeformationInactive}}
	limits := in.Limits
	limits.MaxOwnedBytes = in.Quote.MetadataOwnedUpper
	catalog, err := in.Base.CompileSpecialCatalog(cliff.SpecialCatalogCompileInput{After: in.After, Snapshot: snap, GroundIDs: in.GroundIDs, CliffIDs: in.CliffIDs, ResolveModel: p.resolve, Limits: limits})
	if err != nil {
		return nil, err
	}
	if catalog.MetadataBytes() > in.Quote.MetadataOwnedUpper {
		return nil, editdoc.ErrHistoryBudget
	}
	return catalog, nil
}

func r15Work(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("R15源码位置不可得")
	}
	base := filepath.Join(filepath.Dir(file), "..", "..", "tmp", "r15-20261026", "b-cpu-work")
	if err := os.MkdirAll(base, 0755); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(base, "case-")
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// CPU输入是明示源形状，不是产品变换结果；GPU另由独立工具生成全部原始MDX字节。
func r15CPUInput() R15TestInput {
	in := R15TestInput{Schema: 1, Version: "0.16.0", Width: 17, Height: 17, Origin: [2]float32{-1024, -1024}, GroundIDs: [][4]byte{{'L', 'd', 'r', 't'}}, CliffIDs: [][4]byte{{'C', 'L', 'd', 'i'}, {'C', 'L', 'g', 'r'}}, TypeModels: map[string]string{"ZSA0": "A", "ZSB0": "B", "ZSC0": "Cold", "ZSD0": "Cold", "ZSE0": "Last"}, Colors: map[string][4]byte{"Ground": {90, 90, 90, 255}, "Cliff0": {200, 40, 20, 255}, "Cliff1": {20, 180, 60, 255}, "Marker": {20, 40, 220, 255}}}
	in.Points = make([][7]byte, 289)
	for i := range in.Points {
		in.Points[i] = [7]byte{0, 32, 0, 32, 0, 7, 2}
	}
	in.Points[3*17+3][4] = 0x10
	for y := 4; y < 8; y++ {
		for x := 8; x < 12; x++ {
			in.Points[y*17+x][6] = 0x12
		}
	}
	in.RawSpecial = []special.RawRecord{{TypeID: special.FourCC{'Z', 'S', 'C', '0'}, DiskValue: 0xfedcba98, X: 3, Y: 3}, {TypeID: special.FourCC{'Z', 'S', 'C', '0'}, DiskValue: 0x12345678, X: -1, Y: -1}, {TypeID: special.FourCC{'Z', 'S', 'D', '0'}, DiskValue: 0x89abcdef, X: 3, Y: 3}, {TypeID: special.FourCC{'Z', 'S', 'E', '0'}, X: 12, Y: 3}}
	in.Footprint.Width, in.Footprint.Height = 8, 8
	in.Footprint.RGBA = bytes.Repeat([]byte{0, 0, 255, 0}, 64)
	for _, name := range []string{"A", "B", "Cold", "Last"} {
		body := r15ModelBytes(name == "B", name == "Cold" || name == "Last")
		in.Models = append(in.Models, struct{ Name, RequestedPath, MDXBase64, MDXSHA256 string }{name, "R15\\" + name + ".mdl", base64.StdEncoding.EncodeToString(body), fmt.Sprintf("%x", sha256.Sum256(body))})
	}
	in.Place = editdoc.SpecialPlace{TypeID: [4]byte{'Z', 'S', 'A', '0'}, World: [2]float32{-512, -512}}
	in.Move.TargetTypeID = in.Place.TypeID
	in.Move.World = [2]float32{256, -256}
	in.Reset.TargetTypeID = [4]byte{'Z', 'S', 'B', '0'}
	in.Reset.World = in.Move.World
	// 原旋转的微小cos保留；四边各留一格恒高halo，不把边沿取样误当精确整数网格。
	in.FarHeight = editdoc.HeightEdit{Rect: [4]int{3, 12, 6, 15}, DeltaRaw: 256}
	in.SavedSHD.Width, in.SavedSHD.Height = 64, 64
	in.SavedSHD.Rect = [4]int{32, 16, 47, 31}
	in.SavedSHD.Nonzero = 1
	in.SavedSHD.LUTNonzero = [4]byte{0, 0, 0, 128}
	in.View.Width, in.View.Height = 512, 384
	in.View.View = [16]float32{-1, 0, 0, 0, 0, -.6, .8, 0, 0, -.8, -.6, 0, 0, 0, -2560, 1}
	in.View.Projection = [16]float32{0: 1.0 / 1280, 5: -1.0 / 960, 10: -1.0 / 8192, 15: 1}
	in.View.Eye = [3]float32{0, -1536, 2048}
	in.View.Direction = [3]float32{0, .6, -.8}
	in.View.Clear = [4]byte{20, 40, 80, 255}
	return in
}
func r15ModelBytes(direction, compact bool) []byte {
	w := func(n uint32) []byte { return binary.LittleEndian.AppendUint32(nil, n) }
	chunk := func(tag string, b []byte) []byte { return append(append([]byte(tag), w(uint32(len(b)))...), b...) }
	part := func(tag string, n uint32, b []byte) []byte { return append(append([]byte(tag), w(n)...), b...) }
	out := append([]byte("MDLX"), chunk("VERS", w(800))...)
	textures := make([]byte, 536)
	binary.LittleEndian.PutUint32(textures, 11)
	copy(textures[272:], "R15-marker.blp")
	out = append(out, chunk("TEXS", textures)...)
	var materials []byte
	for _, tid := range []int{0, 1, -1} {
		b := append(make([]byte, 8), []byte("LAYS")...)
		n := uint32(1)
		if tid < 0 {
			n = 0
		}
		b = append(b, w(n)...)
		if n != 0 {
			for _, v := range []uint32{28, 0, 0, uint32(tid), 0xffffffff, 0, 0x3f800000} {
				b = append(b, w(v)...)
			}
		}
		materials = append(materials, w(uint32(len(b)+4))...)
		materials = append(materials, b...)
	}
	out = append(out, chunk("MTLS", materials)...)
	vertices := [][][3]float32{{{0, 0, 64}, {128, 0, 64}, {128, 128, 64}, {0, 128, 64}}, {{-256, 0, 64}, {-128, 0, 64}, {-128, 128, 64}, {-256, 128, 64}}, {{-1280, 0, 32}, {-1152, 0, 32}, {-1152, 128, 32}, {-1280, 128, 32}}, {{64, -256, 48}}}
	ids := []uint32{0, 1, 1, 2}
	if compact {
		vertices = [][][3]float32{vertices[0], vertices[3]}
		ids = []uint32{0, 2}
	}
	var geos []byte
	for gi, points := range vertices {
		var pos, nrm, uv []byte
		for i, p := range points {
			if direction {
				p[0], p[1] = -p[1], p[0]
			}
			for _, v := range p {
				pos = append(pos, w(math.Float32bits(v))...)
			}
			for _, v := range []float32{0, 0, 1} {
				nrm = append(nrm, w(math.Float32bits(v))...)
			}
			for _, v := range [][2]float32{{0, 0}, {1, 0}, {1, 1}, {0, 1}}[i : i+1] {
				for _, s := range v {
					uv = append(uv, w(math.Float32bits(s))...)
				}
			}
		}
		// 专用源保原PVTX；本受控正面经一次XZY及显式VP后有向面积为负。
		indices := []uint16{0, 1, 2, 0, 2, 3}
		primitive := uint32(4)
		if len(points) == 1 {
			indices = []uint16{0}
			primitive = 0
		}
		var idx []byte
		for _, v := range indices {
			idx = binary.LittleEndian.AppendUint16(idx, v)
		}
		b := part("VRTX", uint32(len(points)), pos)
		b = append(b, part("NRMS", uint32(len(points)), nrm)...)
		b = append(b, part("PTYP", 1, w(primitive))...)
		b = append(b, part("PCNT", 1, w(uint32(len(indices))))...)
		b = append(b, part("PVTX", uint32(len(indices)), idx)...)
		b = append(b, part("GNDX", uint32(len(points)), make([]byte, len(points)))...)
		b = append(b, part("MTGC", 0, nil)...)
		b = append(b, part("MATS", 0, nil)...)
		b = append(b, w(ids[gi])...)
		b = append(b, make([]byte, 40)...)
		b = append(b, part("UVAS", 1, part("UVBS", uint32(len(points)), uv))...)
		geos = append(geos, w(uint32(len(b)+4))...)
		geos = append(geos, b...)
	}
	return append(out, chunk("GEOS", geos)...)
}

func R15TestFixture(t *testing.T, in R15TestInput) (*editdoc.Document, InitialScene, *kkwerand.Process) {
	t.Helper()
	if in.Width != 17 || in.Height != 17 || len(in.Points) != 289 || len(in.GroundIDs) != 1 || len(in.CliffIDs) != 2 {
		t.Fatal("R15受控完整输入规模不符")
	}
	w := func(n uint32) []byte { return binary.LittleEndian.AppendUint32(nil, n) }
	raw := append([]byte("W3E!"), w(11)...)
	raw = append(raw, 'L')
	raw = append(raw, w(0)...)
	raw = append(raw, w(uint32(len(in.GroundIDs)))...)
	for _, v := range in.GroundIDs {
		raw = append(raw, v[:]...)
	}
	raw = append(raw, w(uint32(len(in.CliffIDs)))...)
	for _, v := range in.CliffIDs {
		raw = append(raw, v[:]...)
	}
	raw = append(raw, w(17)...)
	raw = append(raw, w(17)...)
	for _, v := range in.Origin {
		raw = append(raw, w(math.Float32bits(v))...)
	}
	for _, p := range in.Points {
		raw = append(raw, p[:]...)
	}
	doo := append([]byte("W3do"), w(8)...)
	for _, v := range []uint32{11, 0, 0, uint32(len(in.RawSpecial))} {
		doo = append(doo, w(v)...)
	}
	for _, r := range in.RawSpecial {
		doo = append(doo, r.TypeID[:]...)
		for _, v := range []uint32{r.DiskValue, uint32(r.X), uint32(r.Y)} {
			doo = append(doo, w(v)...)
		}
	}
	dir := r15Work(t)
	path := filepath.Join(dir, "r15-special.w3x")
	archive, e := mpq.Create(path, 4096)
	if e != nil {
		t.Fatal(e)
	}
	for _, m := range []struct {
		p string
		b []byte
	}{{"war3map.w3e", raw}, {"war3map.doo", doo}} {
		if e = archive.Upsert(m.p, m.b); e != nil {
			t.Fatal(e)
		}
	}
	if e = archive.Close(); e != nil {
		t.Fatal(e)
	}
	process, e := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if e != nil {
		t.Fatal(e)
	}
	id := "R15特殊作者受控完整链"
	rules := editdoc.BrushRules{ID: id + "规则", MinHeight: -1024, MaxHeight: 1024, MaxSlope: 85, SmoothNormal: [2]float32{1, 1}, SmoothReverse: [2]float32{1, 1}, EnforceWaterLimits: true}
	rules.TextureWeights[0] = 1
	doc, e := editdoc.Open(path, editdoc.OpenOptions{DocumentID: id, WorkDir: dir, Random: process, BrushRules: &rules, TerrainPolicy: func(intent editdoc.TerrainIntent) error {
		if intent.View == nil {
			if len(intent.Points) == 0 && len(intent.DirtyChunks) == 0 && intent.Terrain == nil {
				return nil
			}
			return errors.New("R15缺政策Native视图")
		}
		for _, p := range intent.Points {
			b, a, e := intent.View.Point(p.X, p.Y)
			if e != nil || b != p.Before || a != p.After {
				return errors.New("R15政策点非真实7B前后")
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
	height, e := special.CompileHeight(special.HeightInput{Value: 1024, SourceKey: special.Key{15, 1}})
	if e != nil {
		t.Fatal(e)
	}
	np, e := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: sha256.Sum256(raw), Width: 17, Height: 17, GroundCount: 1, CenterX: in.Origin[0], CenterY: in.Origin[1], DiskPoints: in.Points, Limits: water.NativePointLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24}})
	if e != nil {
		t.Fatal(e)
	}
	identity := special.Identity{DocumentID: id, W3ESHA: special.Key(sha256.Sum256(raw)), DOOTailSHA: special.Key(sha256.Sum256(doo[16:])), Width: 17, Height: 17}
	limits := special.Limits{MaxRecords: 256, MaxImagePixels: 4096, MaxValidationPoints: 1 << 20, MaxOwnedBytes: 32 << 20}
	foot := special.FootprintInput{Kind: special.PathTexImage, FieldSourceKey: special.Key{15, 2}, ImageSourceKey: special.Key{15, 3}, EncodedSHA: special.Key(sha256.Sum256(in.Footprint.RGBA)), Width: in.Footprint.Width, Height: in.Footprint.Height, RGBA: in.Footprint.RGBA}
	uinput := special.ResourceUniverseInput{Identity: identity, ResourceUniverseKey: special.Key{15, 4}, SourceKey: special.Key{15, 5}, Height: height, Limits: limits}
	for _, typ := range []string{"ZSA0", "ZSB0", "ZSC0", "ZSD0", "ZSE0"} {
		var tid special.FourCC
		copy(tid[:], typ)
		uinput.Entries = append(uinput.Entries, special.ResourceEntryInput{TypeID: tid, Footprint: foot, Model: special.ModelRule{TypeID: tid, File: "R15\\" + in.TypeModels[typ], NumVar: 1, FileSourceKey: special.Key{15, 6}, NumVarSourceKey: special.Key{15, 7}}})
		uinput.AuthorTypes = append(uinput.AuthorTypes, special.AuthorTypeInput{TypeID: tid, EffectiveCategory: 'C', CategorySourceKey: special.Key{15, 8}, ClassCSourceKey: special.Key{15, 9}})
	}
	u, e := special.CompileResourceUniverse(uinput)
	if e != nil {
		t.Fatal(e)
	}
	feet := make([]special.FootprintInput, len(in.RawSpecial))
	for i := range feet {
		feet[i] = foot
	}
	probe, e := special.ProbeColdAdmission(special.ColdAdmissionInput{Identity: identity, Native: np, Records: in.RawSpecial, Footprints: feet, Height: height, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	def, np, e := special.CompileCold(special.ColdInput{Identity: identity, CapturedRevision: 1, AdmissionKey: probe.Info().Key, Native: np, Records: in.RawSpecial, Universe: u, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	if e = doc.BindNativePoints(id, 1, np); e != nil {
		t.Fatal(e)
	}
	pathing := editdoc.PathingRules{DocID: id, Revision: 1, ID: id + "路径", Bounds: [4][2]float32{{-1024, -1024}, {1024, -1024}, {-1024, 1024}, {1024, 1024}}, Ground: []editdoc.GroundPathingRule{{ID: in.GroundIDs[0], Buildable: 1, Walkable: 1, Flyable: 1}}, Water: editdoc.WaterPathingRule{Present: true, Height: 0, DeepLevelPathing: 16}, SpecialRuntime: def}
	for _, r := range in.RawSpecial {
		pathing.TerrainDoodads = append(pathing.TerrainDoodads, editdoc.TerrainDoodadPathingRule{TypeID: [4]byte(r.TypeID), Variation: r.DiskValue, X: r.X, Y: r.Y})
	}
	if e = doc.BindPathingRules(pathing); e != nil {
		t.Fatal(e)
	}
	layout, e := cliff.CompileLayout(cliff.GridInput{Width: 17, Height: 17, AuthorOrigin: cliff.Vec2(in.Origin)})
	if e != nil {
		t.Fatal(e)
	}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: id, Revision: 1, SourceSHA: sha256.Sum256(raw)}, Ground: height.Ground(), View: water.GroundView{Width: 17, Height: 17, Points: in.Points, Native: np, Deformation: water.GroundDeformationInactive}}
	climits := cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
	gids := []cliff.FourCC{cliff.FourCC(in.GroundIDs[0])}
	cids := []cliff.FourCC{cliff.FourCC(in.CliffIDs[0]), cliff.FourCC(in.CliffIDs[1])}
	provider := &r15CatalogProvider{u: cliff.Key(uinput.ResourceUniverseKey), ground: height.Ground(), sources: map[string]*mdx.TerrainSourceDefinition{}, points: uint64(in.Width) * uint64(in.Height)}
	for _, m := range in.Models {
		body, e := base64.StdEncoding.DecodeString(m.MDXBase64)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != m.MDXSHA256 {
			t.Fatal("R15模型输入身份不符", m.Name, e)
		}
		source, e := mdx.CompileTerrainSource(body, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
		if e != nil {
			t.Fatal(e)
		}
		provider.sources[strings.ToLower(m.RequestedPath)] = source
		provider.poolPaths++
		provider.maxPathBytes = max(provider.maxPathBytes, uint64(len(m.RequestedPath)))
		provider.maxBindings = max(provider.maxBindings, uint64(len(source.TextureRequirements())))
	}
	ordinary, e := mdx.CompileTerrainSource(r11Hex(t, r11ABBAHex), mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	provider.sources["ordinary"] = ordinary
	// 固定池仍完整保留五型的四条真实源路径；冷active规则不能靠普通模型回退补齐。
	if len(in.Models) != 4 || len(provider.sources) != 5 || len(u.ModelRules()) != 5 {
		t.Fatal("R15完整latent资源池被冷active过滤或源路径重复")
	}
	for _, rule := range u.ModelRules() {
		path, err := special.ColdModelPath(rule)
		if err != nil || provider.sources[strings.ToLower(strings.ReplaceAll(path, "/", "\\"))] == nil {
			t.Fatal("R15固定池缺真实特殊源，禁止借ordinary回退", rule.TypeID, path, err)
		}
	}
	resources := func(requests []cliff.ModelRequest) cliff.Resources {
		var out cliff.Resources
		for _, r := range requests {
			model, bindings, e := provider.resolve(r, cids[r.CliffTypeIndex])
			if e != nil {
				t.Fatal(e)
			}
			out.Models = append(out.Models, model)
			out.Textures = append(out.Textures, bindings...)
		}
		return out
	}
	rows := func(requests []cliff.CliffTypeRequirement) []cliff.CliffTypeRow {
		var out []cliff.CliffTypeRow
		for _, r := range requests {
			tile := cliff.CliffTileField{Kind: cliff.CliffTileID, ID: gids[0]}
			out = append(out, cliff.CliffTypeRow{PaletteIndex: r.PaletteIndex, ID: r.ID, ModelStem: "R15\\Wall", RampStem: "R15\\Ramp", GroundTile: tile, UpperTile: tile, TexturePath: "R15-fixture.blp"})
		}
		return out
	}
	// 冷active TypeID与未来可Place/Reset的五型universe分域；同路径的C/D也各保一条规则。
	var activeModels []special.ModelRule
	for _, typ := range def.ActiveTypes() {
		rule, err := def.ModelRule(typ)
		if err != nil {
			t.Fatal("R15冷active类型缺模型字段", typ, err)
		}
		activeModels = append(activeModels, rule)
	}
	initial := cliff.SelectionInput{Layout: layout, Snapshot: snapshot, GroundIDs: gids, CliffIDs: cids, Profile: cliff.KKWEEditorPreviewProfile(), SpecialRuntime: def, SpecialModels: activeModels, Limits: climits}
	logical, e := cliff.PlanLogicalSelection(initial)
	if e != nil {
		t.Fatal(e)
	}
	selectStep, e := cliff.BeginSelection(logical, rows(logical.RequiredCliffTypes()))
	if e != nil {
		t.Fatal(e)
	}
	for n := 0; selectStep.Selection == nil; n++ {
		if n > 100000 || len(selectStep.Probes) != 1 {
			t.Fatal("R15冷有限探测未闭")
		}
		p := selectStep.Probes[0]
		selectStep, e = cliff.AdvanceSelection(selectStep.Cursor, []cliff.ModelPresence{{ProbeID: p.ID, Path: p.Path, Present: true}})
		if e != nil {
			t.Fatal(e)
		}
	}
	state, e := cliff.CompileLogicalCold(cliff.ColdInput{Layout: layout, Snapshot: snapshot, Selection: selectStep.Selection, Resources: resources(selectStep.Selection.ModelRequests()), Limits: climits})
	if e != nil {
		t.Fatal(e)
	}
	catalogPlan, e := cliff.PlanTopologyCatalog(cliff.TopologyCatalogInput{UniverseKey: provider.u, Initial: initial, InitialSelection: selectStep.Selection, Height: height, SourceKey: cliff.Key{15, 10}})
	if e != nil {
		t.Fatal(e)
	}
	cs, e := cliff.BeginTopologyCatalog(catalogPlan, rows(catalogPlan.RequiredCliffTypes()))
	if e != nil {
		t.Fatal(e)
	}
	for n := 0; cs.Selection == nil; n++ {
		if n > 100000 || len(cs.Probes) != 1 {
			t.Fatal("R15有限目录探测未闭")
		}
		p := cs.Probes[0]
		cs, e = cliff.AdvanceTopologyCatalog(cs.Cursor, cliff.ModelPresence{ProbeID: p.ID, Path: p.Path, Present: strings.HasSuffix(p.Path, "0.mdx")})
		if e != nil {
			t.Fatal(e)
		}
	}
	catalog, e := cliff.CompileTopologyCatalog(cs.Selection, cliff.TopologyCatalogResources{UniverseKey: provider.u, Resources: resources(cs.Selection.ModelRequests()), GroundIDs: cs.Selection.RequiredGroundIDs(), SourceKey: cliff.Key{15, 11}, OwnedBytes: 8 << 20})
	if e != nil {
		t.Fatal(e)
	}
	// 同一受控目录的正报价、容量差一拒绝与Doc 1/4空间均保留，不能靠增大MaxTrace过门。
	quoteInput := editdoc.SpecialCatalogQuoteInput{Before: catalog, CliffIDs: cids, MaxRuntimeCount: def.Info().RuntimeCount + 1, MaxOwnedBytes: 32 << 20}
	quote, e := provider.QuoteSpecialCatalog(quoteInput)
	if e != nil {
		t.Fatal("R15实际小目录报价", e)
	}
	credit := quote.MetadataOwnedUpper + quote.WorkspacePeakUpper
	if credit > quoteInput.MaxOwnedBytes/4 {
		t.Fatal("受控目录真实上界不适配Doc1/4空间", credit, quote.MetadataOwnedUpper, quote.WorkspacePeakUpper, catalog.MetadataBytes(), catalog.Info().ModelCount)
	}
	quoteInput.MaxOwnedBytes = credit - 1
	if _, e = provider.QuoteSpecialCatalog(quoteInput); !errors.Is(e, editdoc.ErrHistoryBudget) {
		t.Fatal("小于已封元数据/临时上界的信用未拒绝", e)
	}
	t.Logf("R15实际quote beforeMeta=%d beforeModels=%d paths=%d maxBindings=%d maxPath=%d R=%d retainedUpper=%d workspaceUpper=%d Doc空间=%d", catalog.MetadataBytes(), catalog.Info().ModelCount, provider.poolPaths, provider.maxBindings, provider.maxPathBytes, quote.MaxRuntimeCount, quote.MetadataOwnedUpper, quote.WorkspacePeakUpper, uint64(32<<20)/4)
	layers, e := special.CompileLayerState(special.LayerInput{Definition: def, Width: 17, Height: 17, Point: func(i uint32) ([7]byte, error) {
		return np.ProjectAuthor(i, [7]byte{255, 255, 255, 255, 255, 255, 255})
	}, Limits: special.LayerLimits{MaxValidationPoints: 1 << 20, MaxOwnedBytes: 32 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	state, e = cliff.BindTopology(state, cliff.TopologyBindInput{Catalog: catalog, Layers: layers, Snapshot: snapshot, Limits: climits})
	if e != nil {
		t.Fatal(e)
	}
	s := testScene(17)
	s.DocID = id
	s.ModelState.DocID = id
	s.Models = nil
	s.Objects = nil
	s.NativePoints = np
	s.Textures = nil
	s.Ground = nil
	s.Terrain = TerrainSource{Width: 17, Height: 17, Center: in.Origin, Points: append([][7]byte(nil), in.Points...), GroundTiles: r11PaletteWords(gids)}
	g, asset, binding, row := r11Ground(t, gids[0], 0, s.GroundProfile)
	groundColor := in.Colors["Ground"]
	asset.Levels = []rendering.TextureMipRGBA{{Width: 256, Height: 256, Pixels: bytes.Repeat(groundColor[:], 256*256)}}
	// 重新封实际恒色正文；逻辑对象和规则身份保持源域，内容键由原函数计算。
	g.Texture = terrainMaterialTextureKey(asset, g, s.GroundProfile)
	asset.Key = g.Texture
	binding.Ground = g
	row.TextureKey = [32]byte(g.Texture)
	s.Ground = []GroundTexture{g}
	s.Textures = append(s.Textures, asset)
	material, e := editdoc.NewMaterialUniverse(editdoc.MaterialUniverseInput{RulesID: rules.ID, SourceKey: [32]byte{15, 12}, Rows: []editdoc.GroundMaterialRule{row}, MaxOwnedBytes: 16 << 20})
	if e != nil {
		t.Fatal(e)
	}
	s.Cliffs = &CliffSource{Key: AssetKey{15, 13}, ResourceUniverseKey: AssetKey(provider.u), State: state, Ground: height.Ground(), ColdCatalogBytes: 48 << 20, Profile: DefaultCliffProfile(), RuntimeGround: []GroundTexture{g}, RuntimeGroundObjects: []cliff.TextureObjectKey{binding.ObjectKey}, TopologyGroundPool: []TopologyGroundBinding{binding}}
	for i, name := range []string{"Cliff0", "Cliff1", "Marker"} {
		key := AssetKey{byte(100 + i)}
		s.Textures = append(s.Textures, TextureAsset{Key: key, Sampling: SamplingNativeCliff, NativeSamplerFlags: 17, Levels: r10Mips(in.Colors[name], 4)})
		s.Cliffs.Textures = append(s.Cliffs.Textures, CliffTextureBinding{ObjectKey: cliff.TextureObjectKey{byte(50 + i)}, Texture: key, NativeSamplerFlags: 17, SourceKey: LogicalSourceKey{byte(100 + i)}})
	}
	stock := AssetKey{119}
	s.Textures = append(s.Textures, TextureAsset{Key: stock, Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 8, Height: 8, Pixels: bytes.Repeat([]byte{0, 0, 0, 255}, 64)}}})
	s.Cliffs.GroundFallback = &CliffTextureBinding{ObjectKey: cliff.TextureObjectKey{119}, SourceKey: LogicalSourceKey{119}, Texture: stock, NativeSamplerFlags: 0xff000001}
	s.Environment.LightingEnabled = true
	s.Environment.Terrain = LightingState{Ambient: [3]float32{1, 1, 1}}
	s.Environment.Unit = s.Environment.Terrain
	s.Shade.ShadowEnabled = true
	s.Shade.BoundaryEnabled = false
	s.Shade.SavedPresent = true
	s.Shade.SavedSHD = make([]byte, 64*64)
	for y := in.SavedSHD.Rect[1]; y <= in.SavedSHD.Rect[3]; y++ {
		for x := in.SavedSHD.Rect[0]; x <= in.SavedSHD.Rect[2]; x++ {
			s.Shade.SavedSHD[y*64+x] = in.SavedSHD.Nonzero
		}
	}
	for row := range s.Shade.LUT {
		for n := range s.Shade.LUT[row] {
			color := [4]byte{255, 255, 255, 255}
			if row < 2 {
				color = [4]byte{}
				if n != 0 {
					color = in.SavedSHD.LUTNonzero
				}
			}
			s.Shade.LUT[row][n] = color
		}
	}
	wet := r5Scene(17, false)
	wet.Water.GroundRules.MaxHeight = 1024
	r5RefreshSource(wet.Water)
	s.WaterResources, e = NewTerrainWaterBinding(*wet.Water)
	if e != nil {
		t.Fatal(e)
	}
	s.Water = nil
	for _, a := range wet.Textures {
		if a.Sampling == SamplingNativeWater {
			s.Textures = append(s.Textures, a)
		}
	}
	blightKey := AssetKey{120}
	s.Textures = append(s.Textures, TextureAsset{Key: blightKey, Sampling: SamplingNativeBlight, NativeSamplerFlags: 14, Levels: r10Mips([4]byte{96, 48, 144, 255}, 4)})
	bp := DefaultBlightProfile(s.GroundProfile)
	bt := BlightTextureBinding{Texture: blightKey, SourceKey: LogicalSourceKey{120}, NativeSamplerFlags: 14}
	bk, e := BlightResourceKey(bt, BlightOrdinary, false, bp)
	if e != nil {
		t.Fatal(e)
	}
	bd, e := blight.CompileDefinition(blight.DefinitionInput{ResourceKey: bk})
	if e != nil {
		t.Fatal(e)
	}
	bs, e := blight.CompileLogicalCold(blight.ColdInput{Definition: bd, Ground: snapshot, Surface: state, Limits: blight.Limits{MaxPoints: 289, MaxQuads: 256, MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
	if e != nil {
		t.Fatal(e)
	}
	s.Blight = &BlightSource{Definition: bd, State: bs, Texture: bt, Outcome: BlightOrdinary, Profile: bp}
	if e = doc.BindTerrainRuntime(editdoc.TerrainRuntimeBinding{DocID: id, Revision: 1, Catalog: catalog, Surface: state, Blight: bs, CliffRules: editdoc.CliffBrushRules{CatalogKey: catalog.Info().Key, Height: height, SourceKey: [32]byte{15, 14}}, Water: &editdoc.TerrainWaterBinding{CatalogKey: [32]byte(s.WaterResources.Info().CatalogHash), DefinitionKey: [32]byte(wet.Water.Definitions[0].Key), SourceKey: [32]byte{15, 15}, HeightOffset: wet.Water.Definitions[0].HeightOffset, DeepLevel: wet.Water.Definitions[0].DeepLevel, NativePoints: np}, Limits: editdoc.TerrainRuntimeLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24, MaxTraceBytes: 32 << 20}, Materials: material, ScheduleEnabled: true}); e != nil {
		t.Fatal(e)
	}
	if e = doc.BindSpecialUniverse(id, 1, u, provider); e != nil {
		t.Fatal(e)
	}
	rt, e := doc.TerrainRuntime(id, 1)
	if e != nil {
		t.Fatal(e)
	}
	s.Cliffs.State = rt.Surface
	s.Blight.State = rt.Blight
	s.NativePoints = rt.NativePoints
	s.TerrainMaterials = &TerrainMaterialState{Universe: material, PaletteKey: rt.Surface.PaletteKey(), GroundIDs: r11PaletteIDs(rt.Surface.GroundIDs()), Bindings: []TopologyGroundBinding{binding}}
	return doc, s, process
}

func R15TestView(in R15TestInput, revision uint64) ViewState {
	return ViewState{Revision: revision, Width: in.View.Width, Height: in.View.Height, View: in.View.View, Projection: in.View.Projection, Clear: [4]float32{float32(in.View.Clear[0]) / 255, float32(in.View.Clear[1]) / 255, float32(in.View.Clear[2]) / 255, float32(in.View.Clear[3]) / 255}, NativeCamera: mdx.ClassicCamera{Present: true, Eye: in.View.Eye, Direction: in.View.Direction}}
}
func r15Open(t *testing.T, s InitialScene, in R15TestInput) (*Renderer, *fakeResources) {
	t.Helper()
	f := newFakeResources()
	r := newRenderer(f, 1501)
	r.camera = f.ref()
	if e := r.SetView(R15TestView(in, 1)); e != nil {
		t.Fatal(e)
	}
	if e := r.Open(s); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r, f
}
func R15TestSpecial(t *testing.T, d *editdoc.Document, name string, step editdoc.SpecialStep) editdoc.ChangeSet {
	t.Helper()
	meta := r9CPUMeta(d, name)
	rt, e := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if e != nil {
		t.Fatal(e)
	}
	meta.TerrainOrder = rt.Schedule.Order + 1
	c, e := d.ApplySpecial(meta, editdoc.SpecialEdit{Steps: []editdoc.SpecialStep{step}})
	if e != nil {
		t.Fatal(name, e)
	}
	if c.Terrain == nil || c.Terrain.SpecialTransition() == nil {
		t.Fatal("实际特殊作者缺同体转移")
	}
	return c
}
func R15TestHandle(t *testing.T, d *editdoc.Document, tid [4]byte) editdoc.SpecialHandle {
	t.Helper()
	rt, e := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if e != nil {
		t.Fatal(e)
	}
	def := rt.Surface.SpecialRuntime()
	for i := uint32(0); i < def.Info().RuntimeCount; i++ {
		r, e := def.Runtime(i)
		if e != nil {
			t.Fatal(e)
		}
		if [4]byte(r.TypeID) == tid {
			h, e := def.RuntimeHandle(i)
			if e != nil {
				t.Fatal(e)
			}
			return editdoc.SpecialHandle{Slot: h.Slot, Generation: h.Generation}
		}
	}
	t.Fatal("运行目录缺声明TypeID", tid)
	return editdoc.SpecialHandle{}
}
func R15TestApply(t *testing.T, r *Renderer, c editdoc.ChangeSet) ChangeSet {
	t.Helper()
	delta := R14TestBridge(t, c)
	if e := r.Apply(delta); e != nil {
		t.Fatal(e)
	}
	return delta
}

func TestR15SpecialTransitionAuthorityAndCanonicalIdentity(t *testing.T) {
	in := r15CPUInput()
	d, s, _ := R15TestFixture(t, in)
	cold := s.Cliffs.State.SpecialRuntime()
	wantTypes := []special.FourCC{{'Z', 'S', 'C', '0'}, {'Z', 'S', 'D', '0'}, {'Z', 'S', 'E', '0'}}
	gotTypes := cold.ActiveTypes()
	if len(gotTypes) != len(wantTypes) || len(cold.ResourceUniverse().ModelRules()) != 5 {
		t.Fatal("冷三型/完整五型资源域混淆", gotTypes)
	}
	for i, typ := range wantTypes {
		if gotTypes[i] != typ {
			t.Fatal("原冷active类型顺序不符", gotTypes)
		}
	}
	initial, err := s.Cliffs.State.TopologyCatalog().PrefixInput([]cliff.FourCC{cliff.FourCC(in.CliffIDs[0]), cliff.FourCC(in.CliffIDs[1])})
	if err != nil || len(initial.Initial.SpecialModels) != 3 {
		t.Fatal("初始目录未保冷active规则完整性", err)
	}
	for i, path := range []string{"R15\\Cold.mdl", "R15\\Cold.mdl", "R15\\Last.mdl"} {
		rule := initial.Initial.SpecialModels[i]
		got, err := special.ColdModelPath(rule)
		if err != nil || rule.TypeID != wantTypes[i] || got != path {
			t.Fatal("同源C/D规则被路径去重或latent规则流入冷目录", i, rule, got, err)
		}
	}
	r, _ := r15Open(t, s, in)
	R11TestMaintain(t, d, r)
	before := r.scene.terrain.state
	oldRuntime, oldAuthor := specialStateKeys(before)
	c := R15TestSpecial(t, d, "完整热Place", editdoc.SpecialStep{Place: &in.Place})
	p := c.Terrain
	if p.StageCount() != 0 || p.Info().Kind != editdoc.TerrainPlanSpecial {
		t.Fatal("特殊Plan不应伪造水三段")
	}
	proof, e := validateSpecialTerrainPlan(p, before, r.scene.terrain.cliffResources)
	if e != nil || proof == nil {
		t.Fatal(e)
	}
	info := p.SpecialTransition().Info()
	if info.BeforeRuntimeKey != special.Key(oldRuntime) || info.BeforeAuthorKey != special.Key(oldAuthor) || info.TraceKey == ([32]byte{}) || info.StepCount != 1 || info.EventCount < 1 || info.AfterCanonical != true {
		t.Fatal("原序/canonical身份缺失", info)
	}
	if _, e = validateSpecialTerrainPlan(p, before, AssetKey{255}); e == nil {
		t.Fatal("跨universe转移获得权限")
	}
	var clear TerrainPointChange
	hasClear := false
	for _, point := range c.Points {
		if point.Before[4]&0x10 != 0 && point.After[4]&0x10 == 0 {
			clear = TerrainPointChange{Index: uint32(point.Y*17 + point.X), Before: point.Before, After: point.After}
			hasClear = true
			break
		}
	}
	if !hasClear {
		t.Fatal("热夹具缺真实ramp clear登记")
	}
	if _, e = r.scene.terrain.planPatchWithSpecial([]TerrainPointChange{clear}, proof, true, false, false); e != nil {
		t.Fatal("真实ramp clear未过受信转移", e)
	}
	for _, mask := range []byte{0x80, 0x40} {
		badPoint := clear
		badPoint.After[4] |= mask
		if _, e = r.scene.terrain.planPatchWithSpecial([]TerrainPointChange{badPoint}, proof, true, false, false); e == nil {
			t.Fatal("special窄权限泛放shadow/水旗", mask)
		}
	}
	zero, e := r.scene.terrain.pointValue(0, nil)
	if e != nil {
		t.Fatal(e)
	}
	setPoint := zero
	setPoint[4] |= 0x10
	if _, e = r.scene.terrain.planPatchWithSpecial([]TerrainPointChange{{Index: 0, Before: zero, After: setPoint}}, proof, true, false, false); e == nil {
		t.Fatal("真实特殊proof误授ramp置位")
	}
	delta := R14TestBridge(t, c)
	bad := delta
	bad.TerrainPlan = nil
	bad.terrainBinding = nil
	if e = r.Apply(bad); e == nil {
		t.Fatal("移除opaque证明仍获特殊权限")
	}
	for _, mask := range []byte{0x80, 0x40} {
		bad = delta
		bad.Terrain = append([]TerrainPointChange(nil), delta.Terrain...)
		if len(bad.Terrain) == 0 {
			t.Fatal("热整地必须有实际点登记")
		}
		bad.Terrain[0].After[4] ^= mask
		if e = r.Apply(bad); e == nil {
			t.Fatal("special存在被借作shadow/水旗权限", mask)
		}
	}
	if e = r.Apply(delta); e != nil {
		t.Fatal(e)
	}
	if _, e = r.scene.terrain.planPatchWithSpecial([]TerrainPointChange{{Index: 0, Before: r.scene.terrain.source.Points[0], After: [7]byte{0, 32, 0, 32, 0x10, 7, 2}}}, proof, true, false, false); e == nil {
		t.Fatal("旧证明被复用作ramp置位")
	}
	R11TestMaintain(t, d, r)
	q, e := r.terrainBudgetIdentity()
	if e != nil {
		t.Fatal(e)
	}
	runtimeKey, authorKey := specialStateKeys(r.TerrainState())
	if q.SpecialRuntimeKey != runtimeKey || q.SpecialAuthorKey != authorKey {
		t.Fatal("预算遗漏当前特殊两键")
	}
	undo := R15TestUndo(t, d, "恢复原ramp登记")
	undoProof, e := validateSpecialTerrainPlan(undo.Terrain, r.TerrainState(), r.scene.terrain.cliffResources)
	if e != nil || undoProof == nil {
		t.Fatal(e)
	}
	var restore TerrainPointChange
	found := false
	for _, point := range undo.Points {
		if uint32(point.Y*17+point.X) == clear.Index {
			restore = TerrainPointChange{Index: clear.Index, Before: point.Before, After: point.After}
			found = true
			break
		}
	}
	if !found || restore.Before[4]&0x10 != 0 || restore.After[4]&0x10 == 0 || !undoProof.allowsRampChange(r.scene.terrain, restore) {
		t.Fatal("实际28B历史没有恢复原ramp=1")
	}
	wrong := restore
	wrong.Before[0] ^= 1
	if undoProof.allowsRampChange(r.scene.terrain, wrong) {
		t.Fatal("History标量放过错误完整点")
	}
	fake := &editdoc.SpecialTransition{}
	fakeInfo := fake.Info()
	fakeInfo.History = true
	if !fakeInfo.History || fake.AllowsRampChange(cliff.PointChange{Index: cliff.PointID(restore.Index), Before: restore.Before, After: restore.After}) {
		t.Fatal("Info副本可伪造History proof")
	}
	R15TestApply(t, r, undo)
	R11TestMaintain(t, d, r)
	nativePoint, e := r.scene.terrain.native.AuthorPoint(clear.Index)
	if e != nil || nativePoint[4]&0x10 == 0 {
		t.Fatal("Undo实际Native/ramp未恢复", e)
	}
	meta := r9CPUMeta(d, "重做原clear")
	rt, e := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if e != nil {
		t.Fatal(e)
	}
	meta.TerrainOrder = rt.Schedule.Order + 1
	redo, e := d.Redo(meta)
	if e != nil {
		t.Fatal(e)
	}
	R15TestApply(t, r, redo)
	R11TestMaintain(t, d, r)
	nativePoint, e = r.scene.terrain.native.AuthorPoint(clear.Index)
	if e != nil || nativePoint[4]&0x10 != 0 {
		t.Fatal("Redo实际Native/ramp未清", e)
	}
	// 首次canonical可无运行差；移除不存在的有效首句柄由A拒绝，不能由B合成Noop。
	if _, e := d.ApplySpecial(r9CPUMeta(d, "无效句柄"), editdoc.SpecialEdit{Steps: []editdoc.SpecialStep{{Remove: &editdoc.SpecialRemove{Handle: editdoc.SpecialHandle{Slot: 9999, Generation: 1}}}}}); e == nil {
		t.Fatal("坏句柄被规范化为成功")
	}
	t.Run("canonical-only-keeps-runtime-keys", func(t *testing.T) {
		input := r15CPUInput()
		input.RawSpecial = input.RawSpecial[:1]
		input.Points[3*17+3][4] = 0
		doc, scene, _ := R15TestFixture(t, input)
		owner, _ := r15Open(t, scene, input)
		R11TestMaintain(t, doc, owner)
		base := owner.TerrainState()
		beforeR, beforeA := specialStateKeys(base)
		revision := doc.State().Revision
		h := R15TestHandle(t, doc, [4]byte{'Z', 'S', 'C', '0'})
		c := R15TestReset(t, doc, "非零盘字首次canonical", h, [4]byte{'Z', 'S', 'C', '0'}, input.Place.World)
		info := c.Terrain.SpecialTransition().Info()
		afterR, afterA := specialStateKeys(c.Terrain.AfterSurface())
		if beforeR != afterR || beforeA != afterA || !info.AuthorChanged || info.BeforeCanonical || !info.AfterCanonical || c.Revision != revision+1 {
			t.Fatal("纯规范化用键净差丢真实作者事件", info)
		}
		if _, e := validateSpecialTerrainPlan(c.Terrain, base, owner.scene.terrain.cliffResources); e != nil {
			t.Fatal(e)
		}
		R15TestApply(t, owner, c)
		R11TestMaintain(t, doc, owner)
	})
}

func TestR15SpecialFullBuildGeometryDependenciesAndReceivers(t *testing.T) {
	in := r15CPUInput()
	d, s, _ := R15TestFixture(t, in)
	r, f := r15Open(t, s, in)
	R11TestMaintain(t, d, r)
	R15TestApply(t, r, R15TestSpecial(t, d, "新增越footprint模型", editdoc.SpecialStep{Place: &in.Place}))
	if r.TerrainScopeReady() {
		t.Fatal("作者dirty8000被冒为完成帧")
	}
	maintenance := R11TestPlanMaintenance(t, d, r, nil)
	builds := 0
	for _, a := range maintenance.Terrain.SchedulePatch().Actions {
		if a.Kind == cliff.ScheduleBuild {
			builds++
		}
	}
	if builds == 0 {
		t.Fatal("真实0x8000后继缺Build")
	}
	R15TestApply(t, r, maintenance)
	packet := r6Packet(t, r)
	packet.Lease.Release()
	if r.Status().Cliffs.ShadeRuns == 0 {
		t.Fatal("非零SHD实际receiver未提交")
	}
	zeroReceiver := false
	for _, chunk := range r.scene.cliffs.chunks {
		if chunk == nil {
			continue
		}
		for _, draw := range chunk.receivers {
			if g, ok := f.geometry[draw.geometry]; ok && len(g.vertices) == 1 {
				zeroReceiver = true
			}
		}
	}
	if !zeroReceiver {
		t.Fatal("零层receiver被footprint裁去")
	}
	// 依同一实际chunk/slot与SourceGEOS锁定A远端node，不借另一个实例的相似坐标。
	findFar := func() (fakeGeometry, rendering.SceneResourceRef, cliff.ModelID) {
		t.Helper()
		chunks, e := r.TerrainState().ExportChunks([]cliff.ChunkID{0})
		if e != nil || len(chunks) != 1 || r.scene.cliffs.chunks[0] == nil {
			t.Fatal("远端源的真实chunk缺失", e)
		}
		for si, slot := range chunks[0].Slots {
			if slot.Range != ([4]uint32{3, 3, 4, 4}) {
				continue
			}
			if len(slot.Nodes) != 4 || si >= len(r.scene.cliffs.chunks[0].slots) {
				t.Fatal("新增A完整GEOS或实际slot缺失")
			}
			entity := 0
			for _, node := range slot.Nodes {
				for _, material := range node.Materials {
					for _, primitive := range material.Primitives {
						if len(primitive.Indices) == 0 {
							continue
						}
						gpu := r.scene.cliffs.chunks[0].slots[si]
						if entity >= len(gpu.entities) {
							t.Fatal("同源node没有真实GPU实体run")
						}
						draw := gpu.entities[entity]
						entity++
						if node.SourceGEOS != 2 {
							continue
						}
						g, ok := f.geometry[draw.geometry]
						if !ok || len(g.vertices) != 4 || len(node.Position) != 4 {
							t.Fatal("远端GEOS2没有完整实际geometry")
						}
						for i, v := range g.vertices {
							if v.Position[0] != node.Position[i][0] || v.Position[1] != node.Position[i][2] || v.Position[2] != node.Position[i][1] || v.Position[2] <= 512 {
								t.Fatal("同一源GEOS2未传入实际GPU顶点", i, v.Position, node.Position[i])
							}
						}
						return g, draw.geometry, node.SourceModel
					}
				}
			}
		}
		t.Fatal("源A的原点slot/远端GEOS2不存在")
		return fakeGeometry{}, rendering.SceneResourceRef{}, 0
	}
	farBefore, farRef, farModel := findFar()
	var heightPoints []cliff.PointID
	for x := in.FarHeight.Rect[0]; x <= in.FarHeight.Rect[2]; x++ {
		for y := in.FarHeight.Rect[1]; y <= in.FarHeight.Rect[3]; y++ {
			heightPoints = append(heightPoints, cliff.PointID(y*17+x))
		}
	}
	closure, e := r.TerrainState().HeightDependencies().Query(heightPoints)
	if e != nil {
		t.Fatal(e)
	}
	foundReverse := false
	for _, id := range closure.ReverseVisits {
		foundReverse = foundReverse || id == 0
	}
	if !foundReverse {
		t.Fatal("已Built远端GEOS2缺真实逆向height读目录", closure.NativeVisits, closure.ReverseVisits)
	}
	meta := r9CPUMeta(d, "远端低14依赖")
	rt, e := d.TerrainRuntime(d.State().DocID, d.State().Revision)
	if e != nil {
		t.Fatal(e)
	}
	meta.TerrainOrder = rt.Schedule.Order + 1
	c, e := d.Apply(meta, editdoc.Edit{Height: []editdoc.HeightEdit{in.FarHeight}})
	if e != nil {
		t.Fatal(e)
	}
	R15TestApply(t, r, c)
	maintenance = R11TestPlanMaintenance(t, d, r, nil)
	R15TestApply(t, r, maintenance)
	farAfter, nextRef, nextModel := findFar()
	if nextModel != farModel || nextRef == farRef {
		t.Fatal("远端高度未保同源并刷新实际geometry Ref", farModel, nextModel, farRef, nextRef, maintenance.Terrain.SchedulePatch().Actions)
	}
	for i, v := range farAfter.vertices {
		if v.Position[0] != farBefore.vertices[i].Position[0] || v.Position[2] != farBefore.vertices[i].Position[2] || v.Position[1] != farBefore.vertices[i].Position[1]+64 {
			t.Fatal("独立256/4高度增量未进同源远端顶点，或XY被改", i, v.Position, farBefore.vertices[i].Position)
		}
	}
	if r.scene.terrain.native != r.TerrainState().NativePoints() {
		t.Fatal("Native和实际派生根分叉")
	}
}

// 核实际packet的源目录和资源run对应，不以最新State计数冒完成包。
func R15TestPacketSources(t *testing.T, r *Renderer, p rendering.SceneFramePacket) []string {
	t.Helper()
	id := r14FrozenPacketIdentity(t, r, p)
	if id.Order != r.scene.terrainBoundary.order || id.Revision != r.scene.revision {
		t.Fatal("源序查询不是同次冻结包")
	}
	type capturedSource struct {
		slot         uint64
		name         string
		first, count uint32
	}
	byGeometry := map[rendering.SceneResourceRef][]capturedSource{}
	count := 0
	for ci, chunk := range r.scene.cliffs.chunks {
		if chunk == nil || !r.terrainResident(ci) {
			continue
		}
		geometry, e := r.TerrainState().ExportChunks([]cliff.ChunkID{cliff.ChunkID(ci)})
		if e != nil || len(geometry) != 1 {
			t.Fatal(e)
		}
		for si, slot := range geometry[0].Slots {
			var source *special.RuntimeInfo
			def := r.TerrainState().SpecialRuntime()
			for n := uint32(0); n < def.Info().RuntimeCount; n++ {
				runtime, e := def.Runtime(n)
				if e != nil {
					t.Fatal(e)
				}
				if slot.Range == ([4]uint32{uint32(runtime.Range.Y0), uint32(runtime.Range.X0), uint32(runtime.Range.Y1), uint32(runtime.Range.X1)}) {
					source = &runtime
					break
				}
			}
			if source == nil {
				continue
			}
			if si >= len(chunk.slots) {
				t.Fatal("源槽与实际GPU槽失配")
			}
			gpu := chunk.slots[si]
			count++
			for _, draw := range gpu.entities {
				byGeometry[draw.geometry] = append(byGeometry[draw.geometry], capturedSource{slot: uint64(ci)<<32 | uint64(si), name: fmt.Sprintf("%s/%d/%d/runtime=%d", source.TypeID[:], source.X, source.Y, source.Index), first: draw.first, count: draw.count})
			}
		}
	}
	// 顺序取真正packet runs；不把State的槽序代替实际提交序。
	var result []string
	seen := map[uint64]bool{}
	for _, pass := range p.Passes {
		for _, packed := range pass.Runs {
			// R86起崖坡网格拼进共享页，capture后run是页Ref、FirstIndex含页内起点；还原后对实体draw。
			run := R86TestLogicalRun(t, r, packed)
			for _, source := range byGeometry[run.Geometry] {
				if run.FirstIndex == source.first && run.IndexCount == source.count && !seen[source.slot] {
					seen[source.slot] = true
					result = append(result, source.name)
				}
			}
		}
	}
	if len(seen) != count {
		t.Fatal("实际特殊源未进入packet draw", len(seen), count)
	}
	return result
}

// 空Frame检查只确认作者/维护发布门，不向设备提交，不生成图像。
func r15Pending(t *testing.T, r *Renderer) {
	t.Helper()
	p, e := r.CaptureSceneFrame(engine.RenderFrame{Width: int32(r.view.Width), Height: int32(r.view.Height)})
	if e != nil || len(p) != 0 {
		t.Fatal("等待Build仍伪发新包", len(p), e)
	}
}

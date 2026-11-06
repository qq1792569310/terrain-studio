package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/slk"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 独立格式字节与固定期望；不调用作者或special核生成黄金。
func r9ColdFiles(t *testing.T, records []doo.SpecialDoodad) (resourceMap, *Prepared) {
	t.Helper()
	p := r6CliffPrepared()
	p.Terrain.Width, p.Terrain.Height, p.Terrain.MainTileset = 17, 17, 'L'
	p.Terrain.CenterX, p.Terrain.CenterY = -1024, -1024
	p.Scene.Terrain.Width, p.Scene.Terrain.Height, p.Scene.Terrain.Center = 17, 17, [2]float32{-1024, -1024}
	p.GroundBytes = bytes.Repeat([]byte{0, 32, 0, 0, 0, 0, 0xf2}, 289)
	p.Terrain.Points = bytes.Clone(p.GroundBytes)
	p.Scene.Terrain.Points = make([][7]byte, 289)
	for n := range p.Scene.Terrain.Points {
		copy(p.Scene.Terrain.Points[n][:], p.GroundBytes[n*7:n*7+7])
	}
	terrain := (&w3e.Terrain{Version: 11, MainTileset: 'L', Custom: 1, Width: 17, Height: 17, CenterX: -1024, CenterY: -1024, GroundIDs: p.Terrain.GroundIDs, CliffIDs: p.Terrain.CliffIDs, Points: p.GroundBytes}).Build()
	tail, err := doo.BuildSpecial(records)
	if err != nil {
		t.Fatal(err)
	}
	dooBody, err := (&doo.File{Version: 8, SubVersion: 11, Special: tail}).Build()
	if err != nil {
		t.Fatal(err)
	}
	world := "[TileSets]\nL=名称,x\n[WorldEditMisc]\nSmoothBrushWeightsNormal=0.7,0.3\nSmoothBrushWeightsReverse=1,0.1\n[TerrainCellRarity]\n"
	for n := 0; n < 18; n++ {
		world += fmt.Sprintf("%02d=1\n", n)
	}
	world += "[TerrainLights]\nL=light.mdx\n[UnitLights]\nL=light.mdx\n"
	misc := "[Terrain]\nMinHeight=-128\nMaxHeight=1536\nMaxSlope=50\n[Water]\nDeepLevelPathing=64\n[Misc]\nScaledAnimTime=60\nDayHours=24\n[FogOfWar]\n"
	for _, key := range []string{"foggedterrain", "foggedboundaryterrain", "foggedobject", "foggedboundaryobject", "boundaryterrain", "boundaryobject", "darkmaskedterrain", "darkmaskedobject", "blackmaskedterrain", "blackmaskedobject"} {
		misc += key + "=255,0,0,0\n"
	}
	misc += "[TerrainZFog]\nStyle=1\nStart=0\nEnd=1000\nDensity=0\nColor=255,0,0,0\n"
	info := r2W3I()
	for n := 48; n < 64; n++ {
		info[n] = 0
	}
	info[76] = 'L'
	seq := make([]byte, 132)
	copy(seq, "Stand")
	binary.LittleEndian.PutUint32(seq[84:], 60000)
	light := append([]byte("MDLX"), r6Chunk("VERS", r6Word(800))...)
	light = append(light, r6Chunk("SEQS", seq)...)
	_, fields := r9FieldTable(t, `"models\floor"`, "1", `"p.blp"`)
	fields = append(fields, []byte("C;X1;Y3;K\"NONE\"\nC;X2;K\"unused\"\nC;X3;K1.5\nC;X4;K\"_\"\n")...)
	model := r6TerrainModel()
	at := bytes.Index(model, []byte("TEXS"))
	if at < 0 {
		t.Fatal("手写模型TEXS缺失")
	}
	binary.LittleEndian.PutUint32(model[at+8:], 11)
	clear(model[at+12 : at+12+260])
	wpm := make([]byte, 16+4096)
	copy(wpm, "MP3W")
	binary.LittleEndian.PutUint32(wpm[8:], 64)
	binary.LittleEndian.PutUint32(wpm[12:], 64)
	files := resourceMap{"war3map.w3e": terrain, "war3map.doo": dooBody, "war3map.w3i": info, "war3map.wpm": wpm,
		`ui\miscdata.txt`: []byte(misc), `ui\worldeditdata.txt`: []byte(world), `terrainart\terrain.slk`: r2SLK([]string{"tileID", "dir", "file", "buildable", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "grounddir", "ground", "1", "1", "1", "2"}),
		`terrainart\water.slk`: r2SLK([]string{"ID", "height", "impassable"}, []string{"LSha", "-0.25", "0"}), `terrainart\clifftypes.slk`: r6CliffRows(), `doodads\doodads.slk`: fields,
		`grounddir\ground.tga`: r5WaterTGA(4, 4, []byte{1, 2, 3, 255}), "p.tga": r5WaterTGA(8, 8, []byte{0, 0, 255, 0}), "x.tga": r5WaterTGA(1, 1, []byte{4, 5, 6, 255}), `models\floor.mdx`: model,
		`terrainart\123.tga`: r5WaterTGA(1, 1, []byte{7, 8, 9, 255}), "b.tga": r5WaterTGA(1, 1, []byte{10, 11, 12, 255}), "light.mdx": light}
	for key := range files {
		if normalizedResource(key) != key {
			t.Fatal("夹具资源必须同时满足真实mock规范键", key)
		}
	}
	return files, p
}
func r9DefaultRaw() []doo.SpecialDoodad {
	return []doo.SpecialDoodad{{TypeID: r9Type, Variation: 0xffffffff, X: 8, Y: 8}, {TypeID: [4]byte{'N', 'O', 'N', 'E'}, Variation: 17, X: 4, Y: 4}, {TypeID: r9Type, Variation: 0x12345678, X: 16, Y: 16}}
}
func r9Seed(p *Prepared) editdoc.SceneSeed {
	return editdoc.SceneSeed{DocID: p.Scene.DocID, Revision: 1, Terrain: p.Terrain}
}
func r9ColdSetup(t *testing.T, files resourceMap, p *Prepared) (*importer, *cliffBuilder, *slk.Table, *slk.Table) {
	t.Helper()
	i, _, _ := r6CliffImporter(files)
	p.Rules = r8PolicyRules(p.Terrain.GroundIDs)
	p.Rules.MaxHeight = 1536
	b, err := newCliffBuilder(i, p, 256<<20)
	if err != nil {
		t.Fatal(err)
	}
	ground, err := i.table(`TerrainArt\Terrain.slk`)
	if err != nil {
		t.Fatal(err)
	}
	doodads, err := i.table(`Doodads\Doodads.slk`)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range p.Terrain.GroundIDs {
		row := ground.Row(string(id[:]))
		texture, obj, err := b.ground(id, row["dir"], row["file"])
		if err != nil {
			t.Fatal(err)
		}
		p.Scene.Ground = append(p.Scene.Ground, texture)
		b.baseGroundObjects = append(b.baseGroundObjects, obj)
	}
	return i, b, ground, doodads
}
func r9CompleteCold(t *testing.T, files resourceMap, p *Prepared, previous *PreparedSpecial) (*importer, *cliffBuilder) {
	t.Helper()
	i, b, ground, doodads := r9ColdSetup(t, files, p)
	if err := i.prepareSpecial(p, r9Seed(p), doodads, nil, b, previous); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareR2Resources(p, r9Seed(p), ground, doodads, nil); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareCliffs(p, ground, b, nil); err != nil {
		t.Fatal(err)
	}
	if err := i.prepareBlight(p, b, nil); err != nil {
		t.Fatal(err)
	}
	p.Special.freezeColdFacts(p.Cliffs)
	var err error
	p.Manifest, err = i.newCapabilityManifest(r9Seed(p), nil, capabilityPreparation{Rules: p.Rules, Cliffs: p.Cliffs, Blight: p.Blight, Special: p.Special})
	if err != nil {
		t.Fatal(err)
	}
	p.Sources = i.sourceList()
	return i, b
}

func r9OpenColdDocument(t *testing.T, files resourceMap, p *Prepared, policy editdoc.TerrainPolicy) *editdoc.Document {
	t.Helper()
	path := filepath.Join(t.TempDir(), "special.w3x")
	a, err := mpq.Create(path, 4096)
	if err != nil {
		t.Fatal(err)
	}
	for key, body := range files {
		if err = a.Upsert(strings.ReplaceAll(key, "/", `\`), body); err != nil {
			_ = a.Close()
			t.Fatal(err)
		}
	}
	if err = a.Close(); err != nil {
		t.Fatal(err)
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	doc, err := editdoc.Open(path, editdoc.OpenOptions{DocumentID: p.Scene.DocID, WorkDir: t.TempDir(), BrushRules: &p.Rules, TerrainPolicy: policy, Random: random})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = doc.Close() })
	return doc
}

func TestR9SceneImportSpecialColdEntryIsComplete(t *testing.T) {
	files, p := r9ColdFiles(t, r9DefaultRaw())
	before := bytes.Clone(p.GroundBytes)
	r9CompleteCold(t, files, p, nil)
	// a1aa741起表头无点引用的缺行崖型BAD!沿首个真实崖型CLIF取模型，按表头序各登记一项、共用同一模型。
	if p.PathingRules.SpecialRuntime != p.Special.Definition || p.Cliffs.State.SpecialRuntime() != p.Special.Definition || !p.Manifest.specialReady || p.Special.Definition.Info().RuntimeCount != 1 || len(p.Cliffs.Manifest.Models) != 2 || p.Cliffs.Manifest.Models[1].Info.Key != p.Cliffs.Manifest.Models[0].Info.Key || p.Special.Height.Ground() != p.Cliffs.Ground {
		t.Fatal("真实冷管线未闭合所有消费者")
	}
	if p.Special.Manifest.Raw[0].Record.DiskValue != 0xffffffff || p.Special.Manifest.Raw[1].State != special.NoRuntimePathTexNone || p.Special.Manifest.Raw[2].State != special.NoRuntimeBounds || len(p.PathingRules.TerrainDoodads) != 3 || len(p.PathingRules.TerrainDoodads[0].Image.RGBA) != 0 {
		t.Fatal("raw/runtime或唯一图像接线错误", p.Special.Manifest.Raw)
	}
	if !bytes.Equal(before, p.GroundBytes) || !bytes.Equal(before, p.Terrain.Points) || p.Blight == nil || p.Special.ColdFacts().Models[0].Layers != 2 {
		t.Fatal("冷资源改作者或丢完整材质层")
	}
	// 继续覆盖真正公开Prepare，而不只验证load helper。
	// 仅给后半公开Native冷入口补齐Replaceable11实读的两行，不改变前半局部管线输入。
	files[`terrainart\clifftypes.slk`] = r2SLK(
		[]string{"cliffID", "cliffModelDir", "rampModelDir", "groundTile", "upperTile", "texDir", "texFile"},
		[]string{"CLIF", "Cliffs", "CliffTrans", "Ldrt", "_", `TerrainArt`, "123"},
		[]string{"BAD!", "Cliffs", "CliffTrans", "Ldrt", "_", `TerrainArt`, "123"},
	)
	gameDir := t.TempDir()
	archive, err := mpq.Create(filepath.Join(gameDir, "war3.mpq"), 4096)
	if err != nil {
		t.Fatal(err)
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	doc := r9OpenColdDocument(t, files, p, nil)
	actual, err := Prepare(context.Background(), doc, gameDir, nil)
	if err != nil {
		t.Fatal("真实Prepare完整前置", err)
	}
	if actual.Special == nil || actual.Special.Definition != actual.PathingRules.SpecialRuntime || actual.Special.Definition != actual.Cliffs.State.SpecialRuntime() || actual.Special.ColdFacts() == nil {
		t.Fatal("公开Prepare只局部挂载")
	}
	t.Run("真实41点独立位置表", r9CheckRealPositions)
}

func TestR9SceneImportSpecialRawRuntimeAndGEOSAreSeparate(t *testing.T) {
	for _, geosets := range []uint32{0, 1, 2} {
		files, p := r9ColdFiles(t, r9DefaultRaw())
		if geosets != 1 {
			model := files[`models\floor.mdx`]
			at := bytes.Index(model, []byte("GEOS"))
			if at < 0 {
				t.Fatal("手写GEOS缺失")
			}
			if geosets == 0 {
				files[`models\floor.mdx`] = bytes.Clone(model[:at])
			} else {
				size := int(binary.LittleEndian.Uint32(model[at+4:]))
				payload := append(bytes.Clone(model[at+8:at+8+size]), model[at+8:at+8+size]...)
				files[`models\floor.mdx`] = append(bytes.Clone(model[:at]), r6Chunk("GEOS", payload)...)
			}
		}
		r9CompleteCold(t, files, p, nil)
		// BAD!沿CLIF模型，崖模型目录按表头序两项。
		if len(p.Special.Manifest.Raw) != 3 || len(p.Special.Manifest.Runtime) != 1 || p.Special.Manifest.Runtime[0].Variation != 0 || len(p.Cliffs.Manifest.Models) != 2 {
			t.Fatal("raw、runtime、模型定义混同")
		}
		if p.Cliffs.Manifest.Models[0].Info.GeosetCount != geosets {
			t.Fatal("合法零GEOS冒KnownNone", p.Cliffs.Manifest.Models)
		}
		facts := p.Special.ColdFacts()
		facts.Raw[0].Record.DiskValue = 0
		facts.Fields[0].StringValue.Value = "改变"
		if p.Special.ColdFacts().Raw[0].Record.DiskValue != 0xffffffff || p.Special.Manifest.Fields[0].StringValue != "p.blp" {
			t.Fatal("快照暴露资源别名")
		}
	}
}

func TestR9SceneImportSpecialRecoveryComparesContentAndSources(t *testing.T) {
	files, p := r9ColdFiles(t, r9DefaultRaw())
	r9CompleteCold(t, files, p, nil)
	freshFiles, fresh := r9ColdFiles(t, r9DefaultRaw())
	r9CompleteCold(t, freshFiles, fresh, p.Special)
	if fresh.Special.Definition != p.Special.Definition || fresh.Special.Height != p.Special.Height || !SameResources(p, fresh) {
		t.Fatal("等价恢复未在新State前复用旧体")
	}
	for _, mutate := range []func(resourceMap){
		func(f resourceMap) { f["war3mapmisc.txt"] = []byte("[Terrain]\nMaxHeight=1536\n") },
		func(f resourceMap) { f["p.tga"] = r5WaterTGA(8, 8, []byte{1, 0, 255, 0}) },
		func(f resourceMap) {
			f[`doodads\doodads.slk`] = bytes.ReplaceAll(f[`doodads\doodads.slk`], []byte("K1\n"), []byte("K2\n"))
		},
	} {
		fs, q := r9ColdFiles(t, r9DefaultRaw())
		mutate(fs)
		i, b, _, table := r9ColdSetup(t, fs, q)
		if err := i.prepareSpecial(q, r9Seed(q), table, nil, b, p.Special); err == nil || q.Special != nil {
			t.Fatal("变源恢复发布半组", err)
		}
	}
	clone := *p.Special
	clone.Manifest = p.Special.Manifest
	clone.Manifest.Fields = append([]SpecialFieldSource(nil), clone.Manifest.Fields...)
	clone.Manifest.Fields[0].RawToken = "同Key被改正文"
	if equalSpecial(p.Special, &clone) || sameSpecialResources(p, &Prepared{}) || equalSpecial(nil, &PreparedSpecial{}) {
		t.Fatal("仅指针/Key或nil替代完整语义")
	}
	if !reflect.DeepEqual(p.Special.Manifest.Raw, fresh.Special.Manifest.Raw) {
		t.Fatal("恢复改变原序")
	}
	if !errors.Is(specialFieldFailure(SpecialFieldSource{}, "受信错误"), editdoc.ErrUnsupported) {
		t.Fatal("typed错误不保留")
	}
}

// stock数值输入见C stage2 b0a46c67与A独立41点表ca5c9770；只核位置，不冒cold/warm法线等价或GUI逐顶点读回。
func r9CheckRealPositions(t *testing.T) {
	files, p := r9ColdFiles(t, r9DefaultRaw())
	files[`models\floor.mdx`] = r9RealStaticModel()
	files[`textures\crackedfloor.tga`] = r5WaterTGA(1, 1, []byte{255, 255, 255, 255})
	r9CompleteCold(t, files, p, nil)
	positions := func(state *cliff.State) []cliff.Vec3 {
		t.Helper()
		chunks, err := state.ExportChunks(nil)
		if err != nil {
			t.Fatal(err)
		}
		var got []cliff.Vec3
		for _, c := range chunks {
			for _, s := range c.Slots {
				for _, node := range s.Nodes {
					if len(node.Position) == 41 {
						if got != nil {
							t.Fatal("真实41点实例不唯一")
						}
						got = node.Position
					}
				}
			}
		}
		if len(got) != 41 {
			t.Fatal("没有完整真实41点源")
		}
		return got
	}
	cold := positions(p.Cliffs.State)
	for n, v := range cold {
		for axis := 0; axis < 3; axis++ {
			if math.Float32bits(v[axis]) != r9RealColdPositionBits[n][axis] {
				t.Fatalf("独立cold位置点%d轴%d: %08x != %08x", n, axis, math.Float32bits(v[axis]), r9RealColdPositionBits[n][axis])
			}
		}
	}
	before := p.Scene.Terrain.Points[180]
	after := before
	after[1]++
	stamp := p.Cliffs.State.Info().GroundStamp
	next := stamp
	next.Revision++
	patch, err := cliff.HeightUpdate(p.Cliffs.State, cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, Ground: p.Cliffs.Ground, View: water.GroundView{Width: 17, Height: 17, Points: p.Scene.Terrain.Points, Patch: map[uint32][7]byte{180: after}, Deformation: water.GroundDeformationInactive}}, Next: next, Changes: []cliff.PointChange{{Index: 180, Before: before, After: after}}, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}})
	if err != nil {
		t.Fatal(err)
	}
	hot := positions(patch.Next)
	changed := 0
	for n, v := range hot {
		if math.Float32bits(v[2]) != r9RealHotZBits[n] {
			t.Fatalf("独立P10,10+256位置点%d: %08x != %08x", n, math.Float32bits(v[2]), r9RealHotZBits[n])
		}
		if v[2] != cold[n][2] {
			changed++
		}
	}
	if changed != 10 {
		t.Fatal("真实footprint外读取点数偏离独立表", changed)
	}
}

func r9RealStaticModel() []byte {
	positions, normals := []byte{}, []byte{}
	for _, row := range r9RealSourcePositionBits {
		for _, v := range row {
			positions = append(positions, r6Word(v)...)
		}
	}
	for _, row := range r9RealSourceNormalBits {
		for _, v := range row {
			normals = append(normals, r6Word(v)...)
		}
	}
	var pvtx []byte
	for _, v := range r9RealIndices {
		pvtx = binary.LittleEndian.AppendUint16(pvtx, v)
	}
	geo := make([]byte, 4)
	for _, v := range []struct {
		tag   string
		count uint32
		body  []byte
	}{{"VRTX", 41, positions}, {"NRMS", 41, normals}, {"PTYP", 1, r6Word(4)}, {"PCNT", 1, r6Word(141)}, {"PVTX", 141, pvtx}, {"GNDX", 41, make([]byte, 41)}, {"MTGC", 1, r6Word(1)}, {"MATS", 1, r6Word(0)}} {
		geo = append(geo, r6Section(v.tag, v.count, v.body)...)
	}
	geo = append(geo, make([]byte, 44)...)
	var uv []byte
	for _, set := range r9RealUVBits {
		var values []byte
		for _, row := range set {
			for _, v := range row {
				values = append(values, r6Word(v)...)
			}
		}
		uv = append(uv, r6Section("UVBS", 41, values)...)
	}
	geo = append(geo, r6Section("UVAS", 2, uv)...)
	binary.LittleEndian.PutUint32(geo, uint32(len(geo)))
	textures := make([]byte, 536)
	binary.LittleEndian.PutUint32(textures, 11)
	copy(textures[272:], `Textures\CrackedFloor.blp`)
	var layers []byte
	for n, filter := range []uint32{0, 2} {
		for _, v := range []uint32{28, filter, 0, uint32(n), 0xffffffff, uint32(n), 0x3f800000} {
			layers = append(layers, r6Word(v)...)
		}
	}
	material := make([]byte, 12)
	binary.LittleEndian.PutUint32(material[8:], 16)
	material = append(material, r6Section("LAYS", 2, layers)...)
	binary.LittleEndian.PutUint32(material, uint32(len(material)))
	model := append([]byte("MDLX"), r6Chunk("VERS", r6Word(800))...)
	for _, v := range []struct {
		tag  string
		body []byte
	}{{"TEXS", textures}, {"MTLS", material}, {"GEOS", geo}} {
		model = append(model, r6Chunk(v.tag, v.body)...)
	}
	return model
}

// 以下独立输入只做float32位级转录；期望来自冻结A事前表，未调用产品。
var r9RealSourcePositionBits = [][3]uint32{
	{0xc280000d, 0x427fe354, 0xbcce703b},
	{0xc3000000, 0x43000000, 0x00000000},
	{0xc3000000, 0x00000000, 0xbd4e075f},
	{0xc2100000, 0x42c7f9c1, 0x00000000},
	{0xc20f5d98, 0x42111014, 0xc1888b44},
	{0xc2c00000, 0x41ffe354, 0xbc4e703b},
	{0xc27f2738, 0x4105be38, 0xc18887fd},
	{0xc3000000, 0x00000000, 0xbd4e075f},
	{0x00000000, 0x43000000, 0x00000000},
	{0x3e875f70, 0x42811574, 0x409f1149},
	{0x3ed8a1e0, 0x3f3b573f, 0xc1887b16},
	{0x421035f7, 0xc2c7d766, 0xbc3295ea},
	{0x3e589375, 0xc27e9048, 0xc18887fd},
	{0x00000000, 0xc3000000, 0x00000000},
	{0x43000000, 0xc3000000, 0x00000000},
	{0x427fff97, 0xc2800e3c, 0xbcce703b},
	{0x42c7fff3, 0xc2100c64, 0xbc3295ea},
	{0x4200a24e, 0xc1fde354, 0xbc03126f},
	{0x42808745, 0x3f0ab94e, 0xbbc49ba6},
	{0x3ed8a1e0, 0x3f3b573f, 0xc1887b16},
	{0x43000000, 0x00000000, 0x00000000},
	{0x3e589375, 0xc27e9048, 0xc18887fd},
	{0x3ed8a1e0, 0x3f3b573f, 0xc1887b16},
	{0xc1fe4ea5, 0xc1fd27f0, 0x409ef766},
	{0xc20fc9ef, 0xc2c7d766, 0xbc3295ea},
	{0xc280000d, 0xc2800e3c, 0xbcce703b},
	{0xc3000000, 0xc3000000, 0x00000000},
	{0xc2c7e4ea, 0xc20faecc, 0x409eea74},
	{0xc3000000, 0x00000000, 0xbd4e075f},
	{0xc27f2738, 0x4105be38, 0xc18887fd},
	{0x00000000, 0xc3000000, 0x00000000},
	{0x42021d7e, 0x4204594b, 0x409ef766},
	{0x3e875f70, 0x42811574, 0x409f1149},
	{0x3ed8a1e0, 0x3f3b573f, 0xc1887b16},
	{0x4212538f, 0x42c99f3b, 0xbc3295ea},
	{0x4281b127, 0x4282df07, 0xbcce703b},
	{0x4300d893, 0x43000000, 0x00000000},
	{0x42c92979, 0x42133e77, 0xbc3295ea},
	{0x43000000, 0x00000000, 0x00000000},
	{0x42808745, 0x3f0ab94e, 0xbbc49ba6},
	{0x00000000, 0x43000000, 0x00000000},
}
var r9RealSourceNormalBits = [][3]uint32{
	{0x3e1b2b77, 0xbe09ad43, 0x3f7ab11c},
	{0xb9a377bf, 0xba1b6efe, 0x3f800000},
	{0xba4e7fbc, 0xba9acf24, 0x3f7fffef},
	{0xbcb4df05, 0xbdadc246, 0x3f7f03b0},
	{0x3d1598ee, 0xbe7332f0, 0x3f787fdc},
	{0x3e8f852f, 0xbe8f7f8d, 0x3f6b075b},
	{0x3e12862f, 0x3e028b6e, 0x3f7b414a},
	{0x3de2d05f, 0x3b90977d, 0x3f7e6c3c},
	{0xba088c8a, 0x3d1f6f31, 0x3f7fce53},
	{0xbe1fc222, 0xbde24e59, 0x3f7b4730},
	{0xbe052fc2, 0xbd00d97a, 0x3f7db292},
	{0xbe075a75, 0x3d3e3250, 0x3f7d799e},
	{0x3cd92931, 0x3d92235b, 0x3f7f41e1},
	{0xb8baa7ed, 0x3e0340d5, 0x3f7de365},
	{0xb94e5ca2, 0x394e6985, 0x3f800000},
	{0x37cfa4e1, 0xb7c8c3ba, 0x3f800000},
	{0xb938aa70, 0xb92f97ef, 0x3f800000},
	{0xbe4dad75, 0x3d1c990e, 0x3f7a977d},
	{0xbd90c86f, 0xbd0cb3a2, 0x3f7f353b},
	{0xbe052fc2, 0xbd00d97a, 0x3f7db292},
	{0xb981ced5, 0x35116243, 0x3f800000},
	{0x3cd92931, 0x3d92235b, 0x3f7f41e1},
	{0xbe052fc2, 0xbd00d97a, 0x3f7db292},
	{0x3e3cdb38, 0x3df378ee, 0x3f79c2d2},
	{0x3e00be0e, 0x3c9a1fd1, 0x3f7dec4e},
	{0x39a6c25d, 0xbd9d5c82, 0x3f7f3e47},
	{0xbcc7050d, 0xbc9d5e15, 0x3f7fe08b},
	{0x3ca0395b, 0x3ddc486b, 0x3f7e772d},
	{0x3de2d05f, 0x3b90977d, 0x3f7e6c3c},
	{0x3e12862f, 0x3e028b6e, 0x3f7b414a},
	{0xb8baa7ed, 0x3e0340d5, 0x3f7de365},
	{0xbd2dcd7e, 0xbdbdb304, 0x3f7eaaf3},
	{0xbe1fc222, 0xbde24e59, 0x3f7b4730},
	{0xbe052fc2, 0xbd00d97a, 0x3f7db292},
	{0x3d2d7442, 0x3d2fed7e, 0x3f7f88a9},
	{0x3d1d1e1e, 0x3d1ce8f4, 0x3f7f9f99},
	{0xb9507e5d, 0xb9528879, 0x3f800000},
	{0x3cec8aa3, 0x3ae651d9, 0x3f7fe49b},
	{0xb981ced5, 0x35116243, 0x3f800000},
	{0xbd90c86f, 0xbd0cb3a2, 0x3f7f353b},
	{0xba088c8a, 0x3d1f6f31, 0x3f7fce53},
}
var r9RealIndices = []uint16{0, 1, 2, 1, 0, 3, 4, 3, 0, 5, 4, 0, 6, 4, 5, 7, 6, 5, 1, 3, 8, 9, 8, 3, 9, 3, 4, 10, 9, 4, 6, 10, 4, 11, 12, 13, 13, 14, 11, 11, 14, 15, 14, 16, 15, 17, 15, 16, 17, 16, 18, 19, 17, 18, 17, 19, 12, 17, 12, 11, 15, 17, 11, 14, 20, 16, 18, 16, 20, 21, 22, 23, 21, 23, 24, 24, 23, 25, 26, 24, 25, 25, 27, 26, 27, 28, 26, 28, 27, 29, 27, 25, 23, 27, 23, 29, 29, 23, 22, 30, 21, 24, 26, 30, 24, 31, 32, 33, 34, 32, 31, 35, 34, 31, 34, 35, 36, 37, 36, 35, 38, 36, 37, 39, 38, 37, 31, 37, 35, 39, 37, 31, 33, 39, 31, 40, 34, 36, 34, 40, 32}
var r9RealUVBits = [][][2]uint32{
	{
		{0x3f5f8002, 0x3e01fff8},
		{0x3f7f8002, 0x3b000015},
		{0x3f407ffe, 0x3b000015},
		{0x3f6f8002, 0x3e400000},
		{0x3f520008, 0x3e380022},
		{0x3f500000, 0x3d83fffd},
		{0x3f407ffe, 0x3e000000},
		{0x3f407ffe, 0x3b000015},
		{0x3f7f8002, 0x3e7e0008},
		{0x3f600000, 0x3e7e0008},
		{0x3f407ffe, 0x3e7e0008},
		{0x3f500000, 0x3d83fffd},
		{0x3f600000, 0x3b000015},
		{0x3f407ffe, 0x3b000015},
		{0x3f407ffe, 0x3e7e0008},
		{0x3f5f8002, 0x3e01fff8},
		{0x3f6f8002, 0x3e400000},
		{0x3f6d9008, 0x3d938002},
		{0x3f7f8002, 0x3e000000},
		{0x3f7f8002, 0x3b000015},
		{0x3f7f8002, 0x3e7e0008},
		{0x3f600000, 0x3e7e0008},
		{0x3f7f8002, 0x3e7e0008},
		{0x3f6f8002, 0x3e400000},
		{0x3f520008, 0x3e380022},
		{0x3f5f8002, 0x3e01fff8},
		{0x3f407ffe, 0x3b000015},
		{0x3f6d9008, 0x3d938002},
		{0x3f7f8002, 0x3b000015},
		{0x3f7f8002, 0x3e000000},
		{0x3f407ffe, 0x3e7e0008},
		{0x3f500000, 0x3d83fffd},
		{0x3f600000, 0x3b000015},
		{0x3f407ffe, 0x3b000015},
		{0x3f6d9008, 0x3d938002},
		{0x3f5f8002, 0x3e01fff8},
		{0x3f7f8002, 0x3e7e0008},
		{0x3f520008, 0x3e380022},
		{0x3f407ffe, 0x3e7e0008},
		{0x3f407ffe, 0x3e000000},
		{0x3f7f8002, 0x3b000015},
	},
	{
		{0x3f30e454, 0x3f15f612},
		{0x3f40e619, 0x3f05f612},
		{0x3f20e619, 0x3f05f612},
		{0x3f39e55c, 0x3f1cf616},
		{0x3f28f41f, 0x3f1bfe8f},
		{0x3f28e53f, 0x3f0df612},
		{0x3f20fd8f, 0x3f1603a3},
		{0x3f20e619, 0x3f05f612},
		{0x3f40e619, 0x3f25f612},
		{0x3f3108d5, 0x3f2606fb},
		{0x3f2114f5, 0x3f261123},
		{0x3f07eb3a, 0x3f2ef976},
		{0x3f10fd1a, 0x3f2603a3},
		{0x3f00e619, 0x3f25f612},
		{0x3f00e619, 0x3f45f612},
		{0x3f10e454, 0x3f35f612},
		{0x3f17e554, 0x3f3ef60e},
		{0x3f18f701, 0x3f2e003b},
		{0x3f2108d5, 0x3f3606fb},
		{0x3f2114f5, 0x3f261123},
		{0x3f20e619, 0x3f45f612},
		{0x3f10fd1a, 0x3f2603a3},
		{0x3f2114f5, 0x3f261123},
		{0x3f19f9cf, 0x3f1d01f3},
		{0x3f07eb3a, 0x3f1cf96e},
		{0x3f10e454, 0x3f15f612},
		{0x3f00e619, 0x3f05f612},
		{0x3f18eb14, 0x3f0df97b},
		{0x3f20e619, 0x3f05f612},
		{0x3f20fd8f, 0x3f1603a3},
		{0x3f00e619, 0x3f25f612},
		{0x3f292bb2, 0x3f2e17f4},
		{0x3f3108d5, 0x3f2606fb},
		{0x3f2114f5, 0x3f261123},
		{0x3f3a1a0d, 0x3f2f1b48},
		{0x3f31420b, 0x3f362c34},
		{0x3f40e619, 0x3f462c34},
		{0x3f2a1a0d, 0x3f3f1b48},
		{0x3f20e619, 0x3f45f612},
		{0x3f2108d5, 0x3f3606fb},
		{0x3f40e619, 0x3f25f612},
	},
}
var r9RealColdPositionBits = [][3]uint32{
	{0x433ff8d7, 0x43400004, 0xbcce703a},
	{0x43800001, 0x437ffffd, 0x00000000},
	{0x43000003, 0x437fffff, 0xbd4e075e},
	{0x4363fce2, 0x4323fffe, 0x00000000},
	{0x43244407, 0x4323d764, 0xc1888b43},
	{0x431ffc6c, 0x435ffffe, 0xbc4e703a},
	{0x43085be6, 0x433fc9cd, 0xc18887fc},
	{0x43000003, 0x437fffff, 0xbd4e075e},
	{0x43800001, 0x42fffffb, 0x00000000},
	{0x43408abb, 0x42ff789d, 0x409f1148},
	{0x4300bb58, 0x42ff275b, 0xc1887b15},
	{0x41e0a270, 0x42b7e503, 0xbc3295e9},
	{0x4280b7df, 0x42ff93b5, 0xc18887fc},
	{0x37aeef4c, 0x43000000, 0x00000000},
	{0x00000000, 0x00000000, 0x00000000},
	{0x427fe38b, 0x42800033, 0xbcce703a},
	{0x42b7f9cf, 0x41e0002c, 0xbc3295e9},
	{0x42c0872d, 0x42bfaed7, 0xbc03126e},
	{0x43008aba, 0x427ef171, 0xbbc49ba5},
	{0x4300bb58, 0x42ff275b, 0xc1887b15},
	{0x43000000, 0xb7aeef4c, 0x00000000},
	{0x4280b7df, 0x42ff93b5, 0xc18887fc},
	{0x4300bb58, 0x42ff275b, 0xc1887b15},
	{0x42c0b607, 0x431fc9d4, 0x409ef765},
	{0x41e0a276, 0x4323f27c, 0xbc3295e9},
	{0x427fe390, 0x43400005, 0xbcce703a},
	{0x382eef4c, 0x43800000, 0x00000000},
	{0x42b8289f, 0x4363f274, 0x409eea73},
	{0x43000003, 0x437fffff, 0xbd4e075e},
	{0x43085be6, 0x433fc9cd, 0xc18887fc},
	{0x37aeef4c, 0x43000000, 0x00000000},
	{0x43211654, 0x42bef13e, 0x409ef765},
	{0x43408abb, 0x42ff789d, 0x409f1148},
	{0x4300bb58, 0x42ff275b, 0xc1887b15},
	{0x4364cf9f, 0x42b6d633, 0xbc3295e9},
	{0x43416f85, 0x427c9daa, 0xbcce703a},
	{0x43800000, 0xbf5895bc, 0x00000000},
	{0x4324cf9e, 0x41db5a0e, 0xbc3295e9},
	{0x43000000, 0xb7aeef4c, 0x00000000},
	{0x43008aba, 0x427ef171, 0xbbc49ba5},
	{0x43800001, 0x42fffffb, 0x00000000},
}
var r9RealHotZBits = []uint32{0x417f7c34, 0x427ffff6, 0xbd4def5e, 0x4160f8f0, 0xc13fd982, 0x413fb6e8, 0xc16fbcb1, 0xbd4def5e, 0x00000000, 0x409f1148, 0xc1887b15, 0xbc3295e9, 0xc18887fc, 0x00000000, 0x00000000, 0xbcce703a, 0xbc3295e9, 0xbc03126e, 0xbbc49ba5, 0xc1887b15, 0x00000000, 0xc18887fc, 0xc1887b15, 0x409ef765, 0xbc3295e9, 0xbcce703a, 0x00000000, 0x409eea73, 0xbd4def5e, 0xc16fbcb1, 0x00000000, 0x409ef765, 0x409f1148, 0xc1887b15, 0xbc3295e9, 0xbcce703a, 0x00000000, 0xbc3295e9, 0x00000000, 0xbbc49ba5, 0x00000000}

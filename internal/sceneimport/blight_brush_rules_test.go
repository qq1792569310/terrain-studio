package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

func r8RuleTerrain(ids ...[4]byte) []byte {
	if len(ids) == 0 {
		ids = [][4]byte{{'L', 'd', 'r', 't'}}
	}
	points := bytes.Repeat([]byte{0, 32, 0, 0, 0, 0, 2}, 25)
	return (&w3e.Terrain{Version: 11, MainTileset: 'L', Custom: 1, GroundIDs: ids, Width: 5, Height: 5, Points: points}).Build()
}
func r8Archive(t *testing.T, path string, files resourceMap) {
	t.Helper()
	a, err := mpq.Create(path, 4096)
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		if err = a.Upsert(name, body); err != nil {
			_ = a.Close()
			t.Fatal(err)
		}
	}
	if err = a.Close(); err != nil {
		t.Fatal(err)
	}
}
func r8Info(width, height int) []byte {
	var b bytes.Buffer
	write := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	write(uint32(18))
	write(uint32(1))
	write(uint32(52240))
	b.Write([]byte{'R', '8', 0, 0, 0, 0})
	x, y := float32((width-1)*128), float32((height-1)*128)
	write([8]float32{0, 0, x, y, 0, y, x, 0})
	write([4]int32{})
	write([2]int32{int32(width - 1), int32(height - 1)})
	write(uint32(0x400))
	b.WriteByte('L')
	write(int32(-1))
	b.Write([]byte{0, 0, 0})
	write(uint32(0))
	b.Write([]byte{0, 0, 0})
	write(uint32(0))
	return b.Bytes()
}
func r8DNC() []byte {
	// 真实格式最小Stand，零灯亦是明确正文，不猜静态光源。
	model := append([]byte("MDLX"), r6Chunk("VERS", r6Word(800))...)
	model = append(model, r6Chunk("MODL", make([]byte, 372))...)
	seq := make([]byte, 132)
	copy(seq, "Stand")
	binary.LittleEndian.PutUint32(seq[84:], 60000)
	return append(model, r6Chunk("SEQS", seq)...)
}
func r8FullColdFiles() (resourceMap, resourceMap) {
	i, g := ruleImporter()
	game := resourceMap{}
	for name, body := range g.files {
		game[name] = bytes.Clone(body)
	}
	game[`ui\miscdata.txt`] = append(game[`ui\miscdata.txt`], []byte("[Misc]\nScaledAnimTime=60\nDayHours=24\n[Water]\nDeepLevelPathing=64\n[FogOfWar]\nFoggedTerrain=0,0,0,0\nFoggedBoundaryTerrain=0,0,0,0\nBlackMaskedTerrain=255,0,0,0\nBoundaryTerrain=0,0,0,0\nFoggedObject=0,0,0,0\nFoggedBoundaryObject=0,0,0,0\nBlackMaskedObject=255,0,0,0\nBoundaryObject=0,0,0,0\n")...)
	game[`ui\miscdata.txt`] = append(game[`ui\miscdata.txt`], []byte("[TerrainZFog]\nStyle=1\nStart=0\nEnd=1000\nDensity=0\nColor=255,0,0,0\n")...)
	game[`ui\worldeditdata.txt`] = append(game[`ui\worldeditdata.txt`], []byte("[TerrainLights]\nL=dnc\n[UnitLights]\nL=dnc\n[TileSets]\nL=name,NULL\n")...)
	game[`terrainart\terrain.slk`] = r2SLK([]string{"ID", "dir", "file", "buildable", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "GroundDir", "Ground", "1", "1", "1", "2"})
	game[`grounddir\ground.tga`] = r2TGA(4, 4, bytes.Repeat([]byte{20, 40, 80, 255}, 16))
	game[`terrainart\water.slk`] = r2SLK([]string{"ID", "height", "impassable"}, []string{"LSha", "0", "0"})
	game[`terrainart\clifftypes.slk`] = r2SLK([]string{"cliffID"})
	game[`doodads\doodads.slk`] = r2SLK([]string{"ID", "file", "pathtex", "shadow"})
	game[`units\destructabledata.slk`] = r2SLK([]string{"ID", "file", "pathtex", "shadow", "walkable"})
	game["dnc.mdx"] = r8DNC()
	mapFiles := resourceMap{}
	for name, body := range i.doc.(resourceMap) {
		mapFiles[name] = bytes.Clone(body)
	}
	mapFiles["war3map.w3i"] = r8Info(5, 5)
	doo := make([]byte, 24)
	copy(doo, "W3do")
	binary.LittleEndian.PutUint32(doo[4:], 8)
	binary.LittleEndian.PutUint32(doo[8:], 11)
	mapFiles["war3map.doo"] = doo
	return mapFiles, game
}

func TestR8SceneImportBlightRulesRealSourcesAndIdentity(t *testing.T) {
	mapFiles, gameFiles := r8FullColdFiles()
	mapFiles["war3mapmisc.txt"] = []byte("[Blight]\nDCT_s1=0x64tail\nDCT_d2=\n")
	mapPath := filepath.Join(t.TempDir(), "r8.w3x")
	gameDir := t.TempDir()
	r8Archive(t, mapPath, mapFiles)
	r8Archive(t, filepath.Join(gameDir, "war3.mpq"), gameFiles)
	rules, err := ReadOpenRules(context.Background(), mapPath, gameDir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if rules.Blight == nil || len(rules.Blight.Ground) != 1 || rules.Blight.Ground[0].Priority != 2 {
		t.Fatal("真实原palette／priority未物化")
	}
	random, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	holder := &PolicyHolder{}
	doc, err := editdoc.Open(mapPath, editdoc.OpenOptions{WorkDir: t.TempDir(), BrushRules: &rules, Random: random, TerrainPolicy: holder.Terrain, PlacementPolicy: holder.Placement})
	if err != nil {
		t.Fatal(err)
	}
	defer doc.Close()
	p, err := Prepare(context.Background(), doc, gameDir, nil)
	if err != nil {
		t.Fatal("完整冷入口前置未齐", err)
	}
	if p.Rules.ID != rules.ID || !p.BlightAuthorReady() || !p.Manifest.BlightReady() {
		t.Fatal("双次规则／实际NULL准备不同")
	}
	e := p.BlightRulesEvidence
	if e == nil || e.Fields[0].NativeValue != 100 || e.Fields[0].Selected.Source != "map" || e.Fields[4].NativeValue != 0 || e.Fields[4].State != "present-token" || e.Fields[1].State != "logical-missing" || e.Fields[1].Selected != (ResourceSource{}) {
		t.Fatal("真实逐键胜出／缺项空源丢失", e)
	}
	if err = holder.Publish(p.Manifest); err != nil {
		t.Fatal(err)
	}
	// 与正式宿主一致先接纳冷Native根，作者修改后同Doc恢复才能取得当前运行根。
	if err = doc.BindNativePoints(p.Scene.DocID, p.Scene.Revision, p.Scene.NativePoints); err != nil {
		t.Fatal("绑定同版冷Native运行根：", err)
	}
	if err = doc.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal(err)
	}
	if _, err = doc.Apply(editdoc.Meta{CommandID: "height", ExpectedRevision: 1}, editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{2, 2, 2, 2}, DeltaRaw: 1}}}); err != nil {
		t.Fatal(err)
	}
	if _, err = doc.BeginBrush(editdoc.Meta{CommandID: "auto-begin", ExpectedRevision: 2}, editdoc.BrushBegin{StrokeID: "auto", Tool: editdoc.BrushTexture, Size: 1, Shape: editdoc.BrushSquare, RulesID: rules.ID, Texture: &editdoc.TextureBrush{GroundID: p.Terrain.GroundIDs[0], Variation: -1}}); err != nil {
		t.Fatal(err)
	}
	if _, err = doc.StampBrush(editdoc.Meta{CommandID: "auto-stamp", ExpectedRevision: 2}, editdoc.BrushStamp{StrokeID: "auto", Sequence: 1, World: [2]float64{256, 256}}); err != nil {
		t.Fatal(err)
	}
	if _, err = doc.EndBrush(editdoc.Meta{CommandID: "auto-end", ExpectedRevision: doc.State().Revision}, editdoc.BrushEnd{StrokeID: "auto", LastSequence: 1}); err != nil {
		t.Fatal(err)
	}
	fresh, err := PrepareRecovery(context.Background(), doc, p)
	if err != nil || !SameResources(p, fresh) || fresh.Rules.Blight == p.Rules.Blight || fresh.Rules.ID != rules.ID {
		t.Fatal("真实热7B／随机消费后的同值独立冷规则误拒恢复", err)
	}
}

func TestR8SceneImportBlightRulesMissingMalformedAndFullPalette(t *testing.T) {
	// 字面期望来自冻结A24 token表；不调用CRT或另一份产品转换器生成golden。
	cases := []struct {
		token string
		want  int32
	}{{"", 0}, {"   ", 0}, {"junk", 0}, {"12junk", 12}, {"12.75", 12}, {"1e3", 1}, {"+17", 17}, {"-17", -17}, {"010", 8}, {"08", 0}, {"0x10", 16}, {"2147483648", 2147483647}, {"0xFFFFFFFF", 2147483647}, {"-2147483649", -2147483648}, {"-0x80000000", -2147483648}, {"''", 0}, {"'A'", 65}, {"'AB'", 16706}, {"'ABCD'", 1094861636}, {"'ABCDE'", 1094861636}, {"'ABCD", 1094861636}, {" 'ABCD'", 0}, {"'A\x00BC'\x00", 65}, {"'\xffABC'\x00", -12500413}, {"0b10", 0}, {"0o10", 0}, {"1_000", 1}}
	for n, tc := range cases {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			if got := nativeBlightIntegerToken(tc.token); got != tc.want {
				t.Fatal(tc.token, got, tc.want)
			}
		})
	}
	i, g := ruleImporter()
	base, err := i.brushRules()
	if err != nil {
		t.Fatal(err)
	}
	if i.blightRulesEvidence.Fields[0].State != "logical-missing" {
		t.Fatal("缺DCT不再为原零")
	}
	files := i.doc.(resourceMap)
	files["war3mapmisc.txt"] = []byte("[Blight]\nDCT_s1=,7\nDCT_s2=-999\nDCT_sd=1000\n")
	changed, err := i.brushRules()
	if err != nil || changed.ID == base.ID || i.blightRulesEvidence.Fields[0].NativeValue != 0 || i.blightRulesEvidence.Fields[1].NativeValue != -999 {
		t.Fatal("容器首空／signed值或来源未保持", err)
	}
	var ids [][4]byte
	var rows [][]string
	for n := 0; n < 18; n++ {
		id := [4]byte{}
		copy(id[:], fmt.Sprintf("T%03d", n))
		ids = append(ids, id)
		rows = append(rows, []string{string(id[:]), fmt.Sprint(n - 30), "1", "1", "1"})
	}
	columns := []string{"ID", "blightPri", "buildable", "walkable", "flyable"}
	ids = append(ids, ids[0])
	files["war3map.w3e"] = r8RuleTerrain(ids...)
	g.files[`terrainart\terrain.slk`] = r2SLK(columns, rows...)
	full, err := i.brushRules()
	if err != nil || len(full.Blight.Ground) != 19 || full.Blight.Ground[16].Priority != -14 || full.Blight.Ground[18].ID != ids[0] {
		t.Fatal("完整N被截断／去重", err)
	}
	g.files[`terrainart\terrain.slk`] = r2SLK(columns, rows[:17]...)
	missing, err := i.brushRules()
	if err != nil || missing.Blight.Ground[17].Present {
		t.Fatal("缺行不再与坏值区分", err)
	}
	ground, err := i.table(`TerrainArt\Terrain.slk`)
	if err != nil {
		t.Fatal(err)
	}
	seed := editdoc.SceneSeed{DocID: "doc", Revision: 1, Terrain: editdoc.TerrainSeed{GroundIDs: ids}}
	if i.prepareR2Resources(&Prepared{}, seed, ground, nil, nil) == nil {
		t.Fatal("DCT适配放宽旧R2完整ground门")
	}
	for _, bad := range []resourceMap{{`terrainart\terrain.slk`: r2SLK([]string{"ID"}, []string{"T000"})}, {`terrainart\terrain.slk`: r2SLK([]string{"ID", "blightPri"}, []string{"T000", ""})}, {`terrainart\terrain.slk`: r2SLK([]string{"ID", "blightPri"}, []string{"T000", "2147483648"})}, {`terrainart\terrain.slk`: []byte("坏SLK")}} {
		g.files[`terrainart\terrain.slk`] = bad[`terrainart\terrain.slk`]
		if _, err = i.brushRules(); err == nil {
			t.Fatal("priority缺坏被DCT零策略吞掉")
		}
	}
	cause := errors.New("原读取错误")
	g.bad = cause
	files["war3mapmisc.txt"] = []byte("[Blight]\nDCT_s1=1\n")
	if _, err = i.brushRules(); !errors.Is(err, cause) {
		t.Fatal("I/O坏读降逻辑缺失", err)
	}
}

func TestR8SceneImportSameResourcesUsesRuleContent(t *testing.T) {
	i, _ := ruleImporter()
	rules, err := i.brushRules()
	if err != nil {
		t.Fatal(err)
	}
	clone := func() *Prepared {
		r := rules
		b := *rules.Blight
		b.Ground = append([]editdoc.BlightGroundRule(nil), b.Ground...)
		r.Blight = &b
		return &Prepared{Rules: r}
	}
	a, b := clone(), clone()
	if a.Rules.Blight == b.Rules.Blight || !SameResources(a, b) {
		t.Fatal("恢复仍比较新指针")
	}
	for _, change := range []func(*Prepared){func(p *Prepared) { p.Rules.ID += "x" }, func(p *Prepared) { p.Rules.MaxHeight++ }, func(p *Prepared) { p.Rules.Blight = nil }, func(p *Prepared) { p.Rules.Blight = &editdoc.BlightBrushRules{} }, func(p *Prepared) { p.Rules.Blight.DCT[0]++ }, func(p *Prepared) { p.Rules.Blight.Ground[0].Priority++ }, func(p *Prepared) { p.Sources = []ResourceSource{{Path: "different"}} }} {
		b = clone()
		change(b)
		if SameResources(a, b) {
			t.Fatal("规则／来源差异被吞")
		}
	}
}

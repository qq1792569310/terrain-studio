package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

// 真实公开Prepare的独立小容器，所有字节由格式声明构造，产品不参与黄金计算。
func r9AppPrepared(t *testing.T, count int, longToken bool, changes ...func(map[string][]byte, map[string][]byte)) (*sceneimport.Prepared, *editdoc.Document) {
	t.Helper()
	files := map[string][]byte{}
	points := bytes.Repeat([]byte{0, 32, 0, 0, 0, 0, 0xf2}, 289)
	files["war3map.w3e"] = (&w3e.Terrain{Version: 11, MainTileset: 'L', Custom: 1, Width: 17, Height: 17, CenterX: -1024, CenterY: -1024, GroundIDs: [][4]byte{{'L', 'd', 'r', 't'}}, CliffIDs: [][4]byte{{'C', 'L', 'I', 'F'}}, Points: points}).Build()
	var records []doo.SpecialDoodad
	var table strings.Builder
	table.WriteString("ID;PWXL;N;E\nC;X1;Y1;K\"ID\"\nC;X2;K\"file\"\nC;X3;K\"numVar\"\nC;X4;K\"pathTex\"\n")
	mdl := []byte(`Version { FormatVersion 800, }
Textures 1 { Bitmap { Image "pixel.blp", } }
Materials 1 { Material { Layer { FilterMode None, static TextureID 0, static Alpha 1, } } }
Geoset { Vertices 3 { {0,0,0},{128,0,0},{0,128,0}, } Normals 3 { {0,0,1},{0,0,1},{0,0,1}, }
TVertices 3 { {0,0},{1,0},{0,1}, } VertexGroup { 0,0,0, } Faces 1 3 { Triangles { {0,1,2}, } }
Groups 1 1 { Matrices { 0 }, } MaterialID 0, }`)
	for n := 0; n < count; n++ {
		id := fmt.Sprintf("S%03d", n)
		var typ [4]byte
		copy(typ[:], id)
		records = append(records, doo.SpecialDoodad{TypeID: typ, Variation: uint32(99 + n), X: 8, Y: 8})
		num := "1"
		if longToken {
			num = `"` + strings.Repeat("汉", 2048) + `"`
		}
		fmt.Fprintf(&table, "C;X1;Y%d;K%q\nC;X2;K%q\nC;X3;K%s\nC;X4;K\"path.blp\"\n", n+2, id, fmt.Sprintf("model%d", n), num)
		files[fmt.Sprintf("model%d.mdl", n)] = mdl
	}
	tail, err := doo.BuildSpecial(records)
	if err != nil {
		t.Fatal(err)
	}
	files["war3map.doo"], err = (&doo.File{Version: 8, SubVersion: 11, Special: tail}).Build()
	if err != nil {
		t.Fatal(err)
	}
	var info bytes.Buffer
	for _, v := range []any{int32(25), [2]int32{1, 52240}, [4]byte{}, [8]float32{}, [4]int32{}, [2]int32{16, 16}, uint32(0x400), byte('L'), int32(-1), [4]byte{}, int32(0), [4]byte{}, int32(0), [3]float32{}, [4]byte{}, [4]byte{}, byte(0), byte('L'), [4]byte{255, 255, 255, 255}} {
		if err = binary.Write(&info, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	files["war3map.w3i"] = info.Bytes()
	wpm := make([]byte, 4112)
	copy(wpm, "MP3W")
	binary.LittleEndian.PutUint32(wpm[8:], 64)
	binary.LittleEndian.PutUint32(wpm[12:], 64)
	files["war3map.wpm"] = wpm
	files[`doodads\doodads.slk`] = []byte(table.String())
	slk := func(cols, row []string) []byte {
		var b strings.Builder
		b.WriteString("ID;PWXL;N;E\n")
		for y, values := range [][]string{cols, row} {
			for x, v := range values {
				fmt.Fprintf(&b, "C;X%d;Y%d;K%q\n", x+1, y+1, v)
			}
		}
		return []byte(b.String())
	}
	files[`terrainart\terrain.slk`] = slk([]string{"ID", "dir", "file", "buildable", "walkable", "flyable", "blightPri"}, []string{"Ldrt", "ground", "tile", "1", "1", "1", "1"})
	files[`terrainart\clifftypes.slk`] = slk([]string{"ID", "texDir", "texFile"}, []string{"CLIF", "replacement", "cliff"})
	files[`terrainart\water.slk`] = slk([]string{"ID", "height", "impassable"}, []string{"LSha", "-0.25", "0"})
	tga := func(w, h int, rgba [4]byte) []byte {
		b := make([]byte, 18+w*h*4)
		b[2], b[16], b[17] = 2, 32, 0x28
		binary.LittleEndian.PutUint16(b[12:], uint16(w))
		binary.LittleEndian.PutUint16(b[14:], uint16(h))
		for n := 18; n < len(b); n += 4 {
			copy(b[n:], []byte{rgba[2], rgba[1], rgba[0], rgba[3]})
		}
		return b
	}
	files[`ground\tile.tga`] = tga(4, 4, [4]byte{255, 255, 255, 255})
	files["pixel.tga"] = tga(1, 1, [4]byte{255, 255, 255, 255})
	files["path.tga"] = tga(8, 8, [4]byte{0, 0, 255, 0})
	files["blight.tga"] = tga(1, 1, [4]byte{255, 255, 255, 255})
	world := "[TileSets]\nL=名称,blight\n[WorldEditMisc]\nSmoothBrushWeightsNormal=0.7,0.3\nSmoothBrushWeightsReverse=1,0.1\n[TerrainCellRarity]\n"
	for n := 0; n < 18; n++ {
		world += fmt.Sprintf("%02d=1\n", n)
	}
	world += "[TerrainLights]\nL=light.mdx\n[UnitLights]\nL=light.mdx\n"
	files[`ui\worldeditdata.txt`] = []byte(world)
	misc := "[Terrain]\nMinHeight=-128\nMaxHeight=1536\nMaxSlope=50\n[Water]\nDeepLevelPathing=64\n[Misc]\nScaledAnimTime=60\nDayHours=24\n[FogOfWar]\n"
	for _, k := range []string{"foggedterrain", "foggedboundaryterrain", "foggedobject", "foggedboundaryobject", "boundaryterrain", "boundaryobject", "darkmaskedterrain", "darkmaskedobject", "blackmaskedterrain", "blackmaskedobject"} {
		misc += k + "=255,0,0,0\n"
	}
	files[`ui\miscdata.txt`] = []byte(misc)
	seq := make([]byte, 132)
	copy(seq, "Stand")
	binary.LittleEndian.PutUint32(seq[84:], 60000)
	light := []byte("MDLX")
	chunk := func(tag string, b []byte) {
		light = append(light, []byte(tag)...)
		light = binary.LittleEndian.AppendUint32(light, uint32(len(b)))
		light = append(light, b...)
	}
	chunk("VERS", []byte{32, 3, 0, 0})
	chunk("SEQS", seq)
	files["light.mdx"] = light
	gameFiles := map[string][]byte{}
	for _, change := range changes {
		change(files, gameFiles)
	}
	mapPath := filepath.Join(t.TempDir(), "r9.w3x")
	archive, err := mpq.Create(mapPath, 4096)
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range files {
		if err = archive.Upsert(name, b); err != nil {
			_ = archive.Close()
			t.Fatal(err)
		}
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	gameDir := t.TempDir()
	archive, err = mpq.Create(filepath.Join(gameDir, "war3.mpq"), 4096)
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range gameFiles {
		if err = archive.Upsert(name, body); err != nil {
			_ = archive.Close()
			t.Fatal(err)
		}
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	rules, err := sceneimport.ReadOpenRules(context.Background(), mapPath, gameDir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	holder := new(sceneimport.PolicyHolder)
	doc, err := editdoc.Open(mapPath, editdoc.OpenOptions{DocumentID: "doc", WorkDir: t.TempDir(), BrushRules: &rules, TerrainPolicy: holder.Terrain, Random: r8AppProcess(t)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = doc.Close() })
	p, err := sceneimport.Prepare(context.Background(), doc, gameDir, nil)
	if err != nil {
		t.Fatal("真实冷资源前置", err)
	}
	// 旧非Topology合同也沿生产Open绑定唯一冷Native，后继只用Document真实不可变根。
	if err = bindPreparedNative(doc, p); err != nil {
		t.Fatal(err)
	}
	if err = doc.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal(err)
	}
	if len(changes) > 0 {
		if err = bindPreparedTerrain(doc, p); err != nil {
			t.Fatal(err)
		}
	}
	if err = holder.Publish(p.Manifest); err != nil {
		t.Fatal(err)
	}
	return p, doc
}

func TestR9SpecialSnapshotOwnsBoundedColdFacts(t *testing.T) {
	p, doc := r9AppPrepared(t, 40, true)
	c := &Controller{prepared: p, doc: doc}
	s := c.State().Special
	if s == nil || s.RawCount != 40 || len(s.Raw) != 32 || s.FieldCount != 120 || len(s.Fields) != 32 || s.ModelCount != 40 || len(s.Models) != 32 || !s.Truncated {
		t.Fatal("有界数组或总数错误", s)
	}
	textBytes := 0
	check := func(v SpecialTextSnapshot, max int) {
		t.Helper()
		if len(v.Value) > max || !utf8.ValidString(v.Value) || len(v.SHA256) != 64 {
			t.Fatal("UTF-8/文本上限或原身份丢失", v)
		}
		textBytes += len(v.Value)
	}
	for _, f := range s.Fields {
		check(f.RawToken, 256)
		check(f.StringValue, 256)
		check(f.Resource.Path, 1024)
		check(f.Resource.Source, 1024)
	}
	textures := 0
	for _, m := range s.Models {
		check(m.Requested, 1024)
		check(m.Selected, 1024)
		check(m.Resource.Path, 1024)
		check(m.Resource.Source, 1024)
		textures += len(m.TextureSources)
		for _, v := range m.TextureSources {
			check(v.Requested, 1024)
			check(v.Selected, 1024)
			check(v.Profile, 1024)
			check(v.Resource.Path, 1024)
			check(v.Resource.Source, 1024)
		}
	}
	if textures > 32 || textBytes > 32<<10 {
		t.Fatal("完整摘要纹理/文本总预算失效", textures, textBytes)
	}
	s.Raw[0].Record.DiskValue = 0
	s.Fields[0].RawToken.Value = "篡改"
	if len(s.Models[0].TextureSources) > 0 {
		s.Models[0].TextureSources[0].Resource.SHA256 = "篡改"
	}
	if again := c.State().Special; again.Raw[0].Record.DiskValue != 99 || again.Fields[0].RawToken.Value == "篡改" {
		t.Fatal("State共享可变摘要切片")
	}
	if specialResourceSnapshot(p, "wrong", false) != nil || specialResourceSnapshot(p, "doc", true) != nil || specialResourceSnapshot(nil, "doc", false) != nil {
		t.Fatal("错Doc/loading/nil被旧prepared填入")
	}
	original := p.Special.Definition.Info()
	p.Scene.Revision = 100
	if got := c.State().Special; got == nil || got.DefinitionKey != fmt.Sprintf("%x", original.Key) || got.RawCount != 40 {
		t.Fatal("冷Prepared被热revision计数覆盖", got)
	}
	one, _ := r9AppPrepared(t, 1, true)
	bounded := specialResourceSnapshot(one, "doc", false)
	found := false
	for _, f := range bounded.Fields {
		if f.Field == "numvar" {
			found = true
			if f.ValueKind != "S" || f.Int32 != 0 || f.RawToken.Bytes < 6000 || !f.RawToken.Truncated || len(f.RawToken.Value) > 256 || !utf8.ValidString(f.RawToken.Value) {
				t.Fatal("巨长S token的类型/原身份或展示预算失真", f)
			}
		}
	}
	if !found {
		t.Fatal("未测试真实巨长token字段")
	}
}

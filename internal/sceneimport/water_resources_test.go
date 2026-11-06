package sceneimport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
)

// 独立写实际SLK/W3I字节，不手造缺索引的Table或由产品资源函数生成期望。
func r5WaterRow() map[string]string {
	row := map[string]string{"height": "-0.25", "cells": "2", "numtex": "3", "texrate": "1", "texoffset": "2", "lighting": "1", "alphamode": "0", "texfile": `Water\Frame`, "revx": "1", "revy": "0"}
	for _, axis := range []string{"x", "y", "z"} {
		row["min"+axis] = "0"
		row["max"+axis] = "256"
		row["rate"+axis] = "8"
	}
	for _, name := range []string{"smin", "smax", "dmin", "dmax"} {
		for _, c := range []string{"r", "g", "b", "a"} {
			row[name+"_"+c] = "128"
		}
	}
	return row
}
func r5WaterSLK(rows map[string]map[string]string, omitHeader string) []byte {
	keys := []string{}
	for key := range r5WaterRow() {
		if key != omitHeader {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	cols := append([]string{"waterID"}, keys...)
	var b strings.Builder
	b.WriteString("ID;PWXL;N;E\n")
	quote := func(value string) string { return `"` + strings.ReplaceAll(value, `"`, `""`) + `"` }
	for n, key := range cols {
		fmt.Fprintf(&b, "C;X%d;Y1;K%s\n", n+1, quote(key))
	}
	ids := []string{}
	for id := range rows {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for n, id := range ids {
		fmt.Fprintf(&b, "C;X1;Y%d;K%s\n", n+2, quote(id))
		for x, key := range keys {
			if value, ok := rows[id][key]; ok {
				fmt.Fprintf(&b, "C;X%d;Y%d;K%s\n", x+2, n+2, quote(value))
			}
		}
	}
	b.WriteString("E\n")
	return []byte(b.String())
}
func r5WaterMapInfo(custom bool) []byte {
	var b bytes.Buffer
	write := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	write(int32(25))
	write([2]int32{})
	b.Write([]byte{0, 0, 0, 0})
	write([8]float32{})
	write([4]int32{})
	write([2]int32{4, 4})
	flags := uint32(0)
	if custom {
		flags = 1 << 16
	}
	write(flags)
	b.WriteByte('Y')
	write(int32(-1))
	b.Write([]byte{0, 0, 0, 0})
	write(int32(0))
	b.Write([]byte{0, 0, 0, 0})
	write(int32(0))
	write([3]float32{0, 1000, 0})
	write([4]byte{})
	write([4]byte{})
	b.WriteByte(0)
	b.WriteByte('L')
	b.Write([]byte{3, 5, 7, 9})
	return b.Bytes()
}
func r5WaterPrepared() *Prepared {
	p := &Prepared{Terrain: editdoc.TerrainSeed{Width: 5, Height: 5, MainTileset: 'Y'}}
	p.Scene = render.InitialScene{DocID: "doc", Revision: 1, Terrain: render.TerrainSource{Width: 5, Height: 5, Points: make([][7]byte, 25)}}
	for n := range p.Scene.Terrain.Points {
		p.Scene.Terrain.Points[n] = [7]byte{0, 0x20, 0, 0x21, 0x40, 0, 2}
	}
	return p
}
func r5WaterImporter(files resourceMap) (*importer, *resourceGame) {
	game := &resourceGame{files: resourceMap{}}
	return &importer{ctx: context.Background(), doc: files, game: game, textures: map[render.AssetKey]render.TextureAsset{}}, game
}
func r5WaterFiles() resourceMap {
	return resourceMap{`terrainart\water.slk`: r5WaterSLK(map[string]map[string]string{"YSha": r5WaterRow()}, ""), `ui\miscdata.txt`: []byte("[Water]\nMinDepth=10\nMaxDepth=74\nDeepLevel=42\n[Terrain]\nMaxHeight=1536\n"), `war3map.w3i`: r5WaterMapInfo(true), `water\frame00.tga`: r5WaterTGA(2, 2, []byte{10, 20, 30, 255}), `water\frame01.blp`: fixtureMips()}
}
func TestR5SceneImportWaterColdRowsFieldsAndGlobalColor(t *testing.T) {
	files := r5WaterFiles()
	i, _ := r5WaterImporter(files)
	p := r5WaterPrepared()
	before := bytes.Clone(files[`terrainart\water.slk`])
	if err := i.prepareWater(p, nil); err != nil {
		t.Fatal(err)
	}
	w := p.Water
	d := w.Source.Definitions[0]
	if w.Manifest.RequestedRow != "YSha" || w.Manifest.SelectedRow != "YSha" || d.HeightOffset != -32 || d.GlobalRGBA != [4]byte{7, 5, 3, 9} || d.FilterMode != 2 || d.Cells != 2 || d.TextureRate != 1 || w.Source.GroundRules.MaxHeight != 1536 {
		t.Fatal("实际行/字段或独立地图水色被改写", d, w.Manifest)
	}
	if len(d.Frames) != 3 || w.Manifest.FallbackSlots != 1 || d.Frames[0].Profile != render.WaterSlotOrdinary || d.Frames[2].Profile != render.WaterSlotNullFallbackV2 {
		t.Fatal("原全槽被压缩或同sampler", d.Frames)
	}
	initial := w.Source.Phase.Types[0]
	if initial.TextureIndex != 0 || initial.UpdateSerial != 0 || initial.TextureTime != 0 || initial.Offset != [3]float32{} || initial.Direction != [3]int32{1, 1, 1} {
		t.Fatal("冷准备偷偷执行首update", initial)
	}
	if len(w.Phase) != 1 || len(w.Depth) != 1 || p.Scene.Water != &w.Source || w.Source.Phase.CatalogHash == (render.AssetKey{}) {
		t.Fatal("完整冷定义/身份未交付")
	}
	if !bytes.Equal(before, files[`terrainart\water.slk`]) {
		t.Fatal("改写源表")
	}
	for _, f := range w.Manifest.Fields {
		if f.Source != "map" || len(f.SHA256) != 64 {
			t.Fatal("字段没有实际来源", f)
		}
	}
}
func TestR5SceneImportWaterNumericMissingAndMalformedStayDistinct(t *testing.T) {
	for key := range r5WaterRow() {
		if key == "texfile" {
			continue
		}
		for _, kind := range []string{"omitted", "empty", "invalid"} {
			t.Run(key+"/"+kind, func(t *testing.T) {
				row := r5WaterRow()
				switch kind {
				case "omitted":
					delete(row, key)
				case "empty":
					row[key] = ""
				default:
					row[key] = "not-a-number"
				}
				files := r5WaterFiles()
				files[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"YSha": row}, "")
				i, _ := r5WaterImporter(files)
				p := r5WaterPrepared()
				err := i.prepareWater(p, nil)
				var field *WaterResourceError
				if !errors.As(err, &field) || field.Field.Field != key || field.Field.Source != "map" || p.Water != nil {
					t.Fatal("缺值/坏值被默认或丢来源", err)
				}
				expected := map[string]string{"omitted": "omitted-cell", "empty": "empty", "invalid": "invalid-value"}[kind]
				if field.Field.State != expected {
					t.Fatal("错误种类混淆", field.Field)
				}
			})
		}
	}
	files := r5WaterFiles()
	files[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"YSha": r5WaterRow()}, "height")
	i, _ := r5WaterImporter(files)
	err := i.prepareWater(r5WaterPrepared(), nil)
	var field *WaterResourceError
	if !errors.As(err, &field) || field.Field.State != "missing-column" {
		t.Fatal("真缺列被当缺单元", err)
	}
}
func TestR5SceneImportWaterNoWaterAndExactShaFallback(t *testing.T) {
	p := r5WaterPrepared()
	for n := range p.Scene.Terrain.Points {
		p.Scene.Terrain.Points[n][4] = 0
	}
	i, g := r5WaterImporter(resourceMap{})
	if err := i.prepareWater(p, nil); err != nil || p.Water != nil || g.reads != 0 {
		t.Fatal("无水强制读表/造clock", err)
	}
	for _, kind := range []string{"empty", "omitted"} {
		t.Run("prefix/"+kind, func(t *testing.T) {
			files := r5WaterFiles()
			row := r5WaterRow()
			if kind == "empty" {
				row["texfile"] = ""
			} else {
				delete(row, "texfile")
			}
			files[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"YSha": row}, "")
			files[`00.tga`] = r5WaterTGA(1, 1, []byte{10, 20, 30, 40})
			i, _ := r5WaterImporter(files)
			p := r5WaterPrepared()
			if err := i.prepareWater(p, nil); err != nil {
				t.Fatal(err)
			}
			if p.Water.Manifest.Frames[0].Requested != "00" || p.Water.Manifest.Frames[0].Selected != "00.tga" || len(p.Water.Source.Definitions[0].Frames) != 3 {
				t.Fatal("空声明前缀被猜成其它路径或丢槽", p.Water.Manifest)
			}
		})
	}
	filesZero := r5WaterFiles()
	rowZero := r5WaterRow()
	rowZero["height"], rowZero["revx"], rowZero["lighting"], rowZero["alphamode"] = "0", "0", "0", "9"
	filesZero[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"YSha": rowZero}, "")
	filesZero[`war3map.w3i`] = r5WaterMapInfo(false)
	zeroImporter, _ := r5WaterImporter(filesZero)
	zero := r5WaterPrepared()
	if err := zeroImporter.prepareWater(zero, nil); err != nil {
		t.Fatal(err)
	}
	actual := zero.Water.Source.Definitions[0]
	if actual.HeightOffset != 0 || actual.Lighting || actual.Motion.ReverseUV[0] || actual.FilterMode != 0 || actual.GlobalRGBA != ([4]byte{255, 255, 255, 255}) {
		t.Fatal("合法零/原alpha默认分支或无自定义水色被当缺失", actual)
	}
	filesColumn := r5WaterFiles()
	filesColumn[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"YSha": r5WaterRow()}, "texfile")
	missing, _ := r5WaterImporter(filesColumn)
	var field *WaterResourceError
	if err := missing.prepareWater(r5WaterPrepared(), nil); !errors.As(err, &field) || field.Field.State != "missing-column" {
		t.Fatal("真缺texfile列被当空声明", err)
	}
	files := r5WaterFiles()
	files[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"LSha": r5WaterRow()}, "")
	i, _ = r5WaterImporter(files)
	p = r5WaterPrepared()
	if err := i.prepareWater(p, nil); err != nil {
		t.Fatal(err)
	}
	if p.Water.Manifest.RequestedRow != "YSha" || p.Water.Manifest.SelectedRow != "LSha" {
		t.Fatal("未按真实Sha回退")
	}
	delete(files, `terrainart\water.slk`)
	i, _ = r5WaterImporter(files)
	if err := i.prepareWater(r5WaterPrepared(), nil); !errors.Is(err, ErrMissing) {
		t.Fatal("缺表伪造默认水", err)
	}
	files[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"YDee": r5WaterRow()}, "")
	i, _ = r5WaterImporter(files)
	if err := i.prepareWater(r5WaterPrepared(), nil); err == nil {
		t.Fatal("Dee或缺行被假作普通水")
	}
}
func TestR5SceneImportWaterRulesOriginsCatalogAndUnsafeDomains(t *testing.T) {
	files := r5WaterFiles()
	files[`war3mapmisc.txt`] = []byte("[Water]\nDeepLevel=50\n")
	i, _ := r5WaterImporter(files)
	p := r5WaterPrepared()
	if err := i.prepareWater(p, nil); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range p.Water.Manifest.Fields {
		if f.Field == "DeepLevel" {
			found = f.Resource == "war3mapMisc.txt" && f.Source == "map"
		}
	}
	if !found {
		t.Fatal("显式配置覆盖来源未保留")
	}
	files[`war3mapmisc.txt`] = []byte("[Water]\nDeepLevel=51\n")
	i, _ = r5WaterImporter(files)
	fresh := r5WaterPrepared()
	if err := i.prepareWater(fresh, nil); err != nil {
		t.Fatal(err)
	}
	if sameWaterCatalog(p, fresh) {
		t.Fatal("实际冷规则改变未改目录身份")
	}
	for _, input := range []string{"[Water]\nMinDepth=74\n", "[Water]\nDeepLevel=10\n", "[Water]\nDeepLevel=74\n", "[Water]\nDeepLevel=NaN\n", "[Terrain]\nMaxHeight=NaN\n"} {
		files[`war3mapmisc.txt`] = []byte(input)
		i, _ = r5WaterImporter(files)
		if err := i.prepareWater(r5WaterPrepared(), nil); err == nil {
			t.Fatal("无防御数值域被默认", input)
		}
	}
	for _, entry := range [][2]string{{"texrate", "0"}, {"cells", "0"}, {"numtex", "0"}, {"numtex", "-1"}, {"numtex", "2147483648"}, {"smin_r", "256"}, {"minx", "300"}} {
		row := r5WaterRow()
		row[entry[0]] = entry[1]
		files = r5WaterFiles()
		files[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"YSha": row}, "")
		i, _ = r5WaterImporter(files)
		if err := i.prepareWater(r5WaterPrepared(), nil); err == nil {
			t.Fatal("非法定义被默改", entry)
		}
	}
}

// 最大合法帧数只测字段解析；完整资源准备沿下面513槽夹具，不物化二十亿个声明槽。
func TestWaterTextureCountInt32Boundary(t *testing.T) {
	for _, tc := range []struct {
		raw string
		bad bool
	}{{"2147483647", false}, {"2147483648", true}} {
		t.Run(tc.raw, func(t *testing.T) {
			row := r5WaterRow()
			row["numtex"] = tc.raw
			i, _ := r5WaterImporter(resourceMap{`terrainart\water.slk`: r5WaterSLK(map[string]map[string]string{"YSha": row}, "")})
			table, err := i.table(`TerrainArt\Water.slk`)
			if err != nil {
				t.Fatal(err)
			}
			var fields []WaterFieldSource
			reader := waterRowReader{table: table, row: table.Row("YSha"), id: "YSha", source: i.source(`TerrainArt\Water.slk`), fields: &fields}
			count, err := reader.integer("numTex")
			if len(fields) != 1 || fields[0].Raw != tc.raw || fields[0].Field != "numtex" || fields[0].Source != "map" || fields[0].SHA256 == "" {
				t.Fatal("帧数字段解析丢失真实原值或来源", fields)
			}
			if tc.bad {
				var invalid *WaterResourceError
				if !errors.As(err, &invalid) || invalid.Field.State != "invalid-value" {
					t.Fatal("int32溢出未保字段错误", err)
				}
			} else if err != nil || count != 2147483647 || fields[0].State != "present" {
				t.Fatal("合法int32最大值被当作字节额度拒绝", count, err)
			}
		})
	}
}

func TestR5SceneImportWaterHeightGateKeepsActualUnsupportedConsumers(t *testing.T) {
	seed := editdoc.SceneSeed{DocID: "doc", Revision: 1, Terrain: editdoc.TerrainSeed{Width: 13, Height: 13, Points: make([]byte, 13*13*7), GroundIDs: [][4]byte{{'A', 'A', 'A', 'A'}}}}
	for n := 0; n < 13*13; n++ {
		seed.Terrain.Points[n*7+1] = 0x20
		seed.Terrain.Points[n*7+6] = 2
	}
	seed.Terrain.Points[4] = 0x40
	i, _ := r5WaterImporter(resourceMap{})
	m, err := i.newCapabilityManifest(seed, nil)
	if err != nil {
		t.Fatal(err)
	}
	before := [7]byte{0, 0x20, 0, 0, 0x40, 0, 2}
	after := before
	after[0] = 1
	err = r8CheckTerrain(t, seed, m, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{{X: 0, Y: 0, Before: before, After: after}}})
	if err == nil || !strings.Contains(err.Error(), "岸线") || strings.Contains(err.Error(), "水/岸线派生尚未支持") {
		t.Fatal("显示与作者门没有分层", err)
	}
	if !reflect.DeepEqual(m.stats.Rejected, map[string]int{"普通水可预览；该高度域仍需岸线/复杂水地形作者消费者": 1}) || m.stats.SupportedCells == 0 {
		t.Fatal("地图有水被全图拒绝", m.stats)
	}
}

func TestR5SceneImportWaterDeclared513SlotsRemainWhole(t *testing.T) {
	files := r5WaterFiles()
	row := r5WaterRow()
	row["numtex"] = "513"
	files[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"YSha": row}, "")
	i, _ := r5WaterImporter(files)
	p := r5WaterPrepared()
	if err := i.prepareWater(p, nil); err != nil {
		t.Fatal(err)
	}
	frames := p.Water.Source.Definitions[0].Frames
	if len(frames) != 513 || len(p.Water.Manifest.Frames) != 513 || p.Water.Manifest.FallbackSlots != 511 || p.Water.Manifest.Frames[512].Requested != `Water\Frame512` {
		t.Fatal("完整N被512查看器旧上限截断", len(frames), p.Water.Manifest.FallbackSlots)
	}
	if len(i.textures) != 3 {
		t.Fatal("两个真实纹理与同内容NULL常量未按物理身份去重", len(i.textures))
	}
	for n, frame := range p.Water.Manifest.Frames {
		if frame.Index != n || frame.Requested != fmt.Sprintf(`Water\Frame%02d`, n) {
			t.Fatal("声明序或十进制槽名被压缩", n, frame)
		}
		if n >= 2 && (frames[n].Profile != render.WaterSlotNullFallbackV2 || frames[n].Texture != frames[2].Texture || len(frame.Attempts) != 2 || frame.Attempts[0].Stage != "missing" || frame.Attempts[1].Stage != "missing") {
			t.Fatal("逐槽缺失事实或共享常量纹理身份不符", n, frame)
		}
	}
}

func TestR5SceneImportWaterTexFileTypedCellsAndMalformedQuotes(t *testing.T) {
	for _, test := range []struct {
		name, token, state, requested string
	}{
		{"number", "123", "invalid-type", ""},
		{"true", "TRUE", "invalid-type", ""},
		{"false", "FALSE", "invalid-type", ""},
		{"unclosed", `"broken`, "malformed-quote", ""},
		{"trailing", `"closed"tail`, "malformed-quote", ""},
		{"numeric-string", `"123"`, "present", "12300"},
		{"boolean-string", `"TRUE"`, "present", "TRUE00"},
		{"empty-string", `""`, "empty", "00"},
	} {
		t.Run(test.name, func(t *testing.T) {
			files := r5WaterFiles()
			row := r5WaterRow()
			row["texfile"] = "__RAW_TEXFILE__"
			raw := string(r5WaterSLK(map[string]map[string]string{"YSha": row}, ""))
			files[`terrainart\water.slk`] = []byte(strings.Replace(raw, `K"__RAW_TEXFILE__"`, "K"+test.token, 1))
			files[`12300.tga`] = r5WaterTGA(1, 1, []byte{1, 2, 3, 255})
			files[`00.tga`] = r5WaterTGA(1, 1, []byte{1, 2, 3, 255})
			if test.requested != "" {
				files[strings.ToLower(test.requested)+".tga"] = r5WaterTGA(1, 1, []byte{1, 2, 3, 255})
			}
			i, _ := r5WaterImporter(files)
			p := r5WaterPrepared()
			err := i.prepareWater(p, nil)
			if test.requested == "" {
				var field *WaterResourceError
				var cold *WaterColdError
				if !errors.As(err, &field) || !errors.As(err, &cold) || field.Field.State != test.state || field.Field.Token != test.token || field.Field.Field != "texfile" || field.Field.Row != "YSha" || len(field.Field.SHA256) != 64 || p.Water != nil || p.Scene.Water != nil || len(i.textures) != 0 {
					t.Fatal("原坏类型/坏引号降格为可用槽", field, cold, err)
				}
				return
			}
			if err != nil || p.Water == nil || p.Water.Manifest.Frames[0].Requested != test.requested || p.Water.Manifest.Frames[0].Selected != test.requested+".tga" || len(p.Water.Source.Definitions[0].Frames) != 3 {
				t.Fatal("合法字符串prefix被数值外观误拒", test.name, err)
			}
			found := false
			for _, field := range p.Water.Manifest.Fields {
				if field.Field == "texfile" {
					found = field.Token == test.token && field.State == test.state
				}
			}
			if !found {
				t.Fatal("原字符串token/空声明诊断丢失")
			}
		})
	}
	// 原省略与缺列门继续沿真实字节区别，不靠元数据制造默认声明。
	for _, omitColumn := range []bool{false, true} {
		files := r5WaterFiles()
		row := r5WaterRow()
		delete(row, "texfile")
		column := ""
		if omitColumn {
			column = "texfile"
		}
		files[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"YSha": row}, column)
		i, _ := r5WaterImporter(files)
		p := r5WaterPrepared()
		err := i.prepareWater(p, nil)
		if omitColumn {
			var field *WaterResourceError
			if !errors.As(err, &field) || field.Field.State != "missing-column" {
				t.Fatal("缺列变成空prefix", err)
			}
		} else if err != nil || p.Water.Manifest.Frames[0].Requested != "00" {
			t.Fatal("列内省略不再保原空请求", err)
		}
	}
}

type r5WaterReadSourceGame struct {
	failure error
	reads   int
}

func (*r5WaterReadSourceGame) Has(string) bool { return true }
func (*r5WaterReadSourceGame) Read(string) ([]byte, error) {
	return nil, errors.New("不应绕开带真实来源的读取入口")
}
func (g *r5WaterReadSourceGame) ReadSource(string) ([]byte, string, error) {
	g.reads++
	return nil, "fixture:patch.mpq", g.failure
}

func TestR5SceneImportWaterFailuresKeepTypedSourceContext(t *testing.T) {
	for _, test := range []struct {
		name, stage, resource string
		mutate                func(resourceMap)
	}{
		{"bad-table", "table-parse", `terrainart\water.slk`, func(files resourceMap) { files[`terrainart\water.slk`] = []byte("不是SLK") }},
		{"missing-rows", "row-missing", `terrainart\water.slk`, func(files resourceMap) {
			files[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"YDee": r5WaterRow()}, "")
		}},
		{"phase-domain", "phase-rules", `terrainart\water.slk`, func(files resourceMap) {
			row := r5WaterRow()
			row["minx"] = "300"
			files[`terrainart\water.slk`] = r5WaterSLK(map[string]map[string]string{"YSha": row}, "")
		}},
		{"depth-domain", "depth-rules", `ui\miscdata.txt`, func(files resourceMap) { files[`war3mapmisc.txt`] = []byte("[Water]\nDeepLevel=10\n") }},
		{"map-misc-parse", "misc-parse", "war3mapmisc.txt", func(files resourceMap) { files[`war3mapmisc.txt`] = []byte("[Water]\n坏赋值\n") }},
		{"selected-pixels", "base-decode", `water\frame00.tga`, func(files resourceMap) { files[`water\frame00.tga`] = r5WaterTGA(2, 2, []byte{1, 2, 3, 255})[:18] }},
	} {
		t.Run(test.name, func(t *testing.T) {
			files := r5WaterFiles()
			test.mutate(files)
			i, game := r5WaterImporter(files)
			p := r5WaterPrepared()
			err := i.prepareWater(p, nil)
			var cold *WaterColdError
			wantSHA := fmt.Sprintf("%x", sha256.Sum256(files[test.resource]))
			if !errors.As(err, &cold) || cold.Stage != test.stage || cold.Resource.Path != test.resource || cold.Resource.Source != "map" || cold.Resource.SHA256 != wantSHA || cold.RequestedRow != "YSha" || p.Water != nil || p.Scene.Water != nil || game.reads != 0 {
				t.Fatal("失败来源/阶段丢失或被宽回退", cold, err)
			}
			if test.name == "missing-rows" && cold.Row != "LSha" {
				t.Fatal("请求行/最后实际查询行混淆", cold)
			}
			if test.name == "phase-domain" || test.name == "depth-domain" {
				if len(cold.Fields) == 0 {
					t.Fatal("核数值域失败没有保留真实字段来源")
				}
			}
			if test.name == "depth-domain" {
				found := false
				for _, field := range cold.Fields {
					if field.Field == "DeepLevel" && field.Resource == "war3mapMisc.txt" && field.Source == "map" && field.Raw == "10" && len(field.SHA256) == 64 {
						found = true
					}
				}
				if !found {
					t.Fatal("depth错误丢地图逐键覆盖来源", cold.Fields)
				}
			}
			if test.name == "selected-pixels" {
				if cold.Frame == nil || cold.Frame.Selected != "Water/Frame00.tga" || len(cold.Frame.Attempts) != 2 || cold.Frame.Attempts[0].Stage != "constructor-selected" || cold.Frame.Attempts[1].Stage != "base-decode" || cold.Frame.Attempts[1].Source.SHA256 != wantSHA {
					t.Fatal("已选对象后置失败丢掉真实尝试", cold.Frame)
				}
			}
		})
	}
	i, game := r5WaterImporter(nil)
	i.doc = fakeMap{err: errors.New("真实坏读尚未取得正文")}
	_, frame, err := i.waterTexture("bad", 0)
	var cold *WaterColdError
	if !errors.As(err, &cold) || cold.Stage != "frame-read" || cold.Resource.Path != "bad.tga" || cold.Resource.SHA256 != "" || frame.Selected != "" || game.reads != 0 {
		t.Fatal("坏读丢阶段、伪造SHA或客户端回退", cold, err)
	}
	// 同名曾成功读取也不能把旧SHA移记给当前失败；ReadSource给出的归档必须穿透。
	broken := errors.New("最高优先归档CRC失败")
	client := &r5WaterReadSourceGame{failure: broken}
	i.doc, i.game = fakeMap{err: editdoc.ErrMemberNotFound}, client
	i.record("client.tga", "旧来源", []byte("旧正文"))
	_, _, err = i.waterTexture("client", 0)
	var read *ResourceReadError
	if !errors.As(err, &cold) || !errors.As(err, &read) || !errors.Is(err, broken) || cold.Resource.Source != "fixture:patch.mpq" || cold.Resource.SHA256 != "" || read.Source != cold.Resource.Source || client.reads != 1 {
		t.Fatal("真实失败归档丢失、借旧SHA或继续下个来源", cold, read, err)
	}
}

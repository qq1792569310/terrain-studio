package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/slk"
)

type r6CliffMap struct {
	files         resourceMap
	bad           map[string]error
	reads, probes []string
}

func (m *r6CliffMap) ReadOriginalMember(name string) ([]byte, error) {
	key := normalizedResource(name)
	m.reads = append(m.reads, key)
	if e := m.bad[key]; e != nil {
		return nil, e
	}
	return m.files.ReadOriginalMember(name)
}
func (m *r6CliffMap) HasOriginalMember(name string) (bool, error) {
	key := normalizedResource(name)
	m.probes = append(m.probes, key)
	if e := m.bad[key]; e != nil {
		return false, e
	}
	_, yes := m.files[key]
	return yes, nil
}

type r6CliffGame struct {
	*resourceGame
	probes        []string
	presenceError error
}

func (g *r6CliffGame) HasSource(name string) (bool, string, error) {
	g.probes = append(g.probes, normalizedResource(name))
	if g.presenceError != nil {
		return false, "client/patch.mpq", g.presenceError
	}
	return g.Has(name), "client/patch.mpq", nil
}
func r6CliffImporter(files resourceMap) (*importer, *r6CliffMap, *r6CliffGame) {
	m := &r6CliffMap{files: files}
	g := &r6CliffGame{resourceGame: &resourceGame{files: resourceMap{}}}
	return &importer{ctx: context.Background(), doc: m, game: g, textures: map[render.AssetKey]render.TextureAsset{}}, m, g
}
func r6CliffTable(t *testing.T, body []byte) *slk.Table {
	t.Helper()
	table, e := slk.Parse(body)
	if e != nil {
		t.Fatal(e)
	}
	return table
}
func r6CliffRows() []byte {
	return r2SLK([]string{"cliffID", "cliffModelDir", "rampModelDir", "groundTile", "upperTile", "texDir", "texFile"}, []string{"CLIF", "Cliffs", "CliffTrans", "Ldrt", "_", `TerrainArt`, "123"})
}
func r6CliffPrepared() *Prepared {
	p := &Prepared{Terrain: editdoc.TerrainSeed{Version: 11, Width: 5, Height: 5, GroundIDs: [][4]byte{{'L', 'd', 'r', 't'}}, CliffIDs: [][4]byte{{'C', 'L', 'I', 'F'}, {'B', 'A', 'D', '!'}}}, Rules: editdoc.BrushRules{ID: "real-rules", MaxHeight: 1234}, Placements: map[editdoc.Handle]editdoc.Placement{}}
	p.Scene = render.InitialScene{DocID: "doc", Revision: 1, GroundProfile: render.DefaultGroundProfile(), Terrain: render.TerrainSource{Width: 5, Height: 5, GroundTiles: []uint32{binary.LittleEndian.Uint32([]byte("Ldrt"))}, Points: make([][7]byte, 25)}}
	p.Terrain.Points = make([]byte, 25*7)
	for n := range p.Scene.Terrain.Points {
		p.Scene.Terrain.Points[n] = [7]byte{0, 0x20, 0, 0, 0, 0, 2}
		copy(p.Terrain.Points[n*7:], p.Scene.Terrain.Points[n][:])
	}
	p.GroundBytes = bytes.Clone(p.Terrain.Points)
	return p
}
func r6CliffBuilder(t *testing.T, files resourceMap) (*cliffBuilder, *r6CliffMap, *r6CliffGame) {
	t.Helper()
	i, m, g := r6CliffImporter(files)
	b, e := newCliffBuilder(i, r6CliffPrepared(), 1<<20)
	if e != nil {
		t.Fatal(e)
	}
	return b, m, g
}
func r6Word(v uint32) []byte { b := make([]byte, 4); binary.LittleEndian.PutUint32(b, v); return b }
func r6Floats(v ...float32) []byte {
	var b []byte
	for _, x := range v {
		b = append(b, r6Word(math.Float32bits(x))...)
	}
	return b
}
func r6Section(tag string, n uint32, body []byte) []byte {
	return append(append([]byte(tag), r6Word(n)...), body...)
}
func r6Chunk(tag string, body []byte) []byte { return r6Section(tag, uint32(len(body)), body) }

// 两静态层、两UV组、源strip/triangle原序，无骨槽；普通Classic发布不参与此夹具。
func r6TerrainModel() []byte {
	tex := make([]byte, 268*2)
	copy(tex[4:], "a.blp")
	copy(tex[268+4:], "b.blp")
	var layers []byte
	for n := uint32(0); n < 2; n++ {
		for _, v := range []uint32{28, 5, 0, n, math.MaxUint32, n, math.Float32bits(.5)} {
			layers = append(layers, r6Word(v)...)
		}
	}
	material := append(make([]byte, 12), r6Section("LAYS", 2, layers)...)
	binary.LittleEndian.PutUint32(material, uint32(len(material)))
	geo := make([]byte, 4)
	for _, v := range []struct {
		tag string
		n   uint32
		b   []byte
	}{{"VRTX", 3, r6Floats(0, 0, 0, 128, 0, 0, 0, 128, 0)}, {"NRMS", 3, r6Floats(0, 0, 2, 0, 0, 2, 0, 0, 2)}, {"PTYP", 2, append(r6Word(5), r6Word(4)...)}, {"PCNT", 2, append(r6Word(3), r6Word(3)...)}, {"PVTX", 6, []byte{0, 0, 1, 0, 2, 0, 2, 0, 1, 0, 0, 0}}, {"GNDX", 3, []byte{255, 255, 255}}, {"MTGC", 0, nil}, {"MATS", 0, nil}} {
		geo = append(geo, r6Section(v.tag, v.n, v.b)...)
	}
	geo = append(geo, make([]byte, 44)...)
	uv := r6Section("UVBS", 3, r6Floats(0, 0, 1, 0, 0, 1))
	uv = append(uv, r6Section("UVBS", 3, r6Floats(.2, .3, .4, .5, .6, .7))...)
	geo = append(geo, r6Section("UVAS", 2, uv)...)
	binary.LittleEndian.PutUint32(geo, uint32(len(geo)))
	out := append([]byte("MDLX"), r6Chunk("VERS", r6Word(800))...)
	for _, v := range []struct {
		tag string
		b   []byte
	}{{"TEXS", tex}, {"MTLS", material}, {"GEOS", geo}} {
		out = append(out, r6Chunk(v.tag, v.b)...)
	}
	return out
}
func TestR6SceneImportCliffRowsPreservePaletteAndTypedFields(t *testing.T) {
	c := &cliffCatalog{table: r6CliffTable(t, r6CliffRows()), resource: ResourceSource{Path: "TerrainArt/CliffTypes.slk", Source: "map", SHA256: "actual"}}
	ids := [][4]byte{{'C', 'L', 'I', 'F'}, {'C', 'L', 'I', 'F'}, {'B', 'A', 'D', '!'}}
	before := append([][4]byte(nil), ids...)
	rows, e := c.rows([]cliff.CliffTypeRequirement{{PaletteIndex: 1, ID: cliff.FourCC(ids[1]), Fields: cliff.NeedModelStem | cliff.NeedGroundTile | cliff.NeedUpperTile}})
	if e != nil || len(rows) != 1 || rows[0].PaletteIndex != 1 || rows[0].GroundTile.ID != (cliff.FourCC{'L', 'd', 'r', 't'}) || rows[0].UpperTile.Kind != cliff.CliffTileID || rows[0].UpperTile.ID != rows[0].GroundTile.ID || rows[0].UpperTile.Raw != "_" || !reflect.DeepEqual(ids, before) {
		t.Fatal(rows, e)
	}
	// 未使用尾行/字段不读取；实际数字字符串合法，原数值token不合法。
	name, e := c.texture(1, cliff.FourCC(ids[1]))
	if e != nil || name != `TerrainArt\123.blp` {
		t.Fatal(name, e)
	}
	bad := bytes.Replace(r6CliffRows(), []byte(`K"123"`), []byte(`K123`), 1)
	c.table = r6CliffTable(t, bad)
	_, e = c.texture(1, cliff.FourCC(ids[1]))
	var field *CliffFieldError
	if !errors.As(e, &field) || field.Field.State != "invalid-type" || field.Field.Cell.Token != "123" {
		t.Fatal("原K类型丢失", e)
	}
	for _, tc := range []struct {
		name  string
		body  []byte
		state string
	}{{"empty", bytes.Replace(r6CliffRows(), []byte(`K"123"`), []byte(`K""`), 1), "empty"}, {"quote", bytes.Replace(r6CliffRows(), []byte(`K"123"`), []byte(`K"123`), 1), "malformed-quote"}, {"boolean", bytes.Replace(r6CliffRows(), []byte(`K"123"`), []byte(`KTRUE`), 1), "invalid-type"}, {"omitted", bytes.Replace(r6CliffRows(), []byte("C;X7;Y2;K\"123\"\n"), nil, 1), "omitted"}, {"missing-column", bytes.Replace(r6CliffRows(), []byte("C;X7;Y1;K\"texFile\"\n"), nil, 1), "missing-column"}} {
		t.Run(tc.name, func(t *testing.T) {
			c.table = r6CliffTable(t, tc.body)
			_, e := c.texture(0, cliff.FourCC(ids[0]))
			if !errors.As(e, &field) || field.Field.State != tc.state {
				t.Fatal(e)
			}
		})
	}
}
func TestR6SceneImportCliffDirectoryStemsAndUnresolvedLocalization(t *testing.T) {
	c := &cliffCatalog{table: r6CliffTable(t, r6CliffRows())}
	rows, e := c.rows([]cliff.CliffTypeRequirement{{ID: cliff.FourCC{'C', 'L', 'I', 'F'}, Fields: cliff.NeedModelStem | cliff.NeedRampStem}})
	if e != nil || rows[0].ModelStem != `Cliffs\Cliffs` || rows[0].RampStem != `CliffTrans\CliffTrans` {
		t.Fatal(rows, e)
	}
	c.table = r6CliffTable(t, bytes.Replace(r6CliffRows(), []byte(`K"Cliffs"`), []byte(`K"WESTRING_CUSTOM"`), 1))
	_, e = c.rows([]cliff.CliffTypeRequirement{{ID: cliff.FourCC{'C', 'L', 'I', 'F'}, Fields: cliff.NeedModelStem}})
	var field *CliffFieldError
	if !errors.As(e, &field) || field.Field.State != "unresolved-localization" || !strings.Contains(field.Field.Raw, "WESTRING_") {
		t.Fatal("未解本地化伪成目录", e)
	}
	a, _ := cliffTile("_")
	b, _ := cliffTile("NOTH")
	if a.Kind != cliff.CliffTileID || a.ID != (cliff.FourCC{}) || b.Kind != cliff.CliffTileNothing || a.Raw != "_" || b.Raw != "NOTH" {
		t.Fatal("零FourCC和字面Nothing被误归一")
	}
	if _, e = cliffTile("123"); e == nil {
		t.Fatal("非法四字ID被补齐")
	}
	t.Run("Upper原空值回Ground并保来源", func(t *testing.T) {
		for _, upper := range []string{"", "_", "_unused"} {
			c := &cliffCatalog{table: r6CliffTable(t, r2SLK([]string{"cliffID", "groundTile", "upperTile"}, []string{"CLIF", "Lgrs", upper}))}
			rows, err := c.rows([]cliff.CliffTypeRequirement{{ID: cliff.FourCC{'C', 'L', 'I', 'F'}, Fields: cliff.NeedUpperTile}})
			if err != nil || len(rows) != 1 || rows[0].UpperTile.Kind != cliff.CliffTileID || rows[0].UpperTile.ID != (cliff.FourCC{'L', 'g', 'r', 's'}) || rows[0].UpperTile.Raw != upper {
				t.Fatal("Upper没有按原首byte回退", upper, rows, err)
			}
			if len(c.fields) != 2 || c.fields[0].Field != "upperTile" || c.fields[0].Raw != upper || c.fields[0].Effective != "Lgrs" || c.fields[0].State != "fallback-groundTile" || c.fields[1].Field != "groundTile" || c.fields[1].Raw != "Lgrs" {
				t.Fatal("原值/实际值/回退字段来源混写", c.fields)
			}
		}
	})
	t.Run("Ground零和字面NOTH分域", func(t *testing.T) {
		for _, raw := range []string{"", "_", "_unused"} {
			c := &cliffCatalog{table: r6CliffTable(t, r2SLK([]string{"cliffID", "groundTile", "upperTile"}, []string{"CLIF", raw, "_"}))}
			rows, err := c.rows([]cliff.CliffTypeRequirement{{ID: cliff.FourCC{'C', 'L', 'I', 'F'}, Fields: cliff.NeedGroundTile | cliff.NeedUpperTile}})
			if err != nil || len(rows) != 1 || rows[0].GroundTile.Kind != cliff.CliffTileID || rows[0].GroundTile.ID != (cliff.FourCC{}) || rows[0].UpperTile.Kind != cliff.CliffTileID || rows[0].UpperTile.ID != (cliff.FourCC{}) || c.fields[0].State != "zero-fourcc" || c.fields[0].Effective != "\x00\x00\x00\x00" {
				t.Fatal("Ground零被造为Nothing或有效地材", raw, rows, err)
			}
		}
		for _, ground := range []string{"Lgrs", "NOTH"} {
			c := &cliffCatalog{table: r6CliffTable(t, r2SLK([]string{"cliffID", "groundTile", "upperTile"}, []string{"CLIF", ground, "NOTH"}))}
			rows, err := c.rows([]cliff.CliffTypeRequirement{{ID: cliff.FourCC{'C', 'L', 'I', 'F'}, Fields: cliff.NeedUpperTile}})
			if err != nil || len(rows) != 1 || rows[0].UpperTile.Kind != cliff.CliffTileNothing || len(c.fields) != 1 {
				t.Fatal("字面NOTH被回退或读取无用Ground", rows, err)
			}
		}
	})
	t.Run("回退不放宽缺坏字段", func(t *testing.T) {
		base := r2SLK([]string{"cliffID", "groundTile", "upperTile"}, []string{"CLIF", "Lgrs", "_"})
		missing := &cliffCatalog{table: r6CliffTable(t, base)}
		_, err := missing.rows([]cliff.CliffTypeRequirement{{ID: cliff.FourCC{'B', 'A', 'D', '!'}, Fields: cliff.NeedUpperTile}})
		var absent *CliffFieldError
		if !errors.As(err, &absent) || absent.Field.State != "missing-row" {
			t.Fatal("缺行被当空值回退", err)
		}
		for _, tc := range []struct {
			name, state string
			body        []byte
		}{
			{"missing-column", "missing-column", bytes.Replace(base, []byte("C;X2;Y1;K\"groundTile\"\n"), nil, 1)},
			{"omitted", "omitted", bytes.Replace(base, []byte("C;X2;Y2;K\"Lgrs\"\n"), nil, 1)},
			{"number", "invalid-type", bytes.Replace(base, []byte(`K"Lgrs"`), []byte(`K123`), 1)},
			{"quote", "malformed-quote", bytes.Replace(base, []byte(`K"Lgrs"`), []byte(`K"Lgrs`), 1)},
		} {
			t.Run(tc.name, func(t *testing.T) {
				c := &cliffCatalog{table: r6CliffTable(t, tc.body)}
				_, err := c.rows([]cliff.CliffTypeRequirement{{ID: cliff.FourCC{'C', 'L', 'I', 'F'}, Fields: cliff.NeedUpperTile}})
				var field *CliffFieldError
				if !errors.As(err, &field) || field.Field.Field != "groundTile" || field.Field.State != tc.state {
					t.Fatal("回退缺坏单元被吞为零或Nothing", err)
				}
			})
		}
	})
}

package sceneimport

import (
	"bytes"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/obj"
	"terrainstudiokaijuv3/internal/war3/slk"
)

var r9Type = [4]byte{'S', 'P', '0', '1'}

func r9FieldTable(t *testing.T, file, num, pathtex string) (*slk.Table, []byte) {
	t.Helper()
	body := []byte("ID;PWXL;N;E\nC;X1;Y1;K\"ID\"\nC;X2;K\"file\"\nC;X3;K\"numVar\"\nC;X4;K\"pathTex\"\nC;X1;Y2;K\"SP01\"\n")
	for n, v := range []string{file, num, pathtex} {
		if v != "<omitted>" {
			body = append(body, []byte("C;X"+string(rune('2'+n))+";Y2;K"+v+"\n")...)
		}
	}
	table, err := slk.Parse(body)
	if err != nil {
		t.Fatal(err)
	}
	return table, body
}
func r9FieldImporter(t *testing.T, file, num, pathtex string) (*importer, *slk.Table) {
	t.Helper()
	table, body := r9FieldTable(t, file, num, pathtex)
	i, _, _ := r6CliffImporter(nil)
	i.record(`Doodads\Doodads.slk`, "client/patch.mpq", body)
	return i, table
}
func r9Mod(field string, kind int32, value string) obj.Modification {
	_, id := specialFieldName(field)
	return obj.Modification{FieldID: id, Type: kind, String: value, Value: 7}
}

func TestR9SpecialFieldSourcesRemainIndependent(t *testing.T) {
	i, table := r9FieldImporter(t, `"models\floor"`, "1", `"p.blp"`)
	mods := &obj.Table{Entries: []obj.Entry{{OldID: r9Type, Mods: []obj.Modification{r9Mod("file", obj.ValueString, `models\map`)}}}}
	i.record("war3map.w3d", "map", []byte("真实受信物编源"))
	file, err := i.specialField(table, mods, r9Type, "file", newCliffBudget(1<<20))
	if err != nil {
		t.Fatal(err)
	}
	num, err := i.specialField(table, mods, r9Type, "numVar", newCliffBudget(1<<20))
	if err != nil {
		t.Fatal(err)
	}
	if file.State != "object-direct" || file.Resource.Source != "map" || num.Resource.Source != "client/patch.mpq" || num.Int32 != 1 || file.Key == num.Key {
		t.Fatal("两个字段被合并来源", file, num)
	}
	stock, err := i.specialField(table, nil, r9Type, "numVar", newCliffBudget(1<<20))
	if err != nil {
		t.Fatal(err)
	}
	if stock.Key == num.Key {
		t.Fatal("存在物编表与完全absent身份被合并")
	}
	before := file
	file.StringValue = "外部改写"
	if before.StringValue != `models\map` || table.Get("SP01", "file") != `models\floor` {
		t.Fatal("字段值泄漏解析器别名")
	}
}

func TestR9SpecialFieldMissingEmptyAndUnsupportedTypes(t *testing.T) {
	for _, tc := range []struct {
		token, kind, state string
		value              int32
		bad                bool
	}{
		{"<omitted>", "omitted", "slk-omitted", 0, false}, {`""`, "S", "slk-empty", 0, false}, {`"9"`, "S", "slk-value", 0, false}, {"TRUE", "Boolean", "slk-value", 0, false}, {"-9", "I", "slk-value", -9, false}, {"1.5", "F", "slk-value", 0, true}, {"1e2", "F", "slk-value", 0, true}, {"2147483648", "", "", 0, true}, {"NaN", "", "", 0, true}, {"garbage", "", "", 0, true}, {`"bad`, "", "", 0, true},
	} {
		t.Run(tc.token, func(t *testing.T) {
			i, table := r9FieldImporter(t, `""`, tc.token, `"_"`)
			f, err := i.specialField(table, nil, r9Type, "numVar", newCliffBudget(1<<20))
			if tc.bad {
				var typed *SpecialFieldError
				if !errors.As(err, &typed) || !errors.Is(err, editdoc.ErrUnsupported) {
					t.Fatal("坏类型变逻辑0", f, err)
				}
				return
			}
			if err != nil || f.ValueKind != tc.kind || f.State != tc.state || f.Int32 != tc.value {
				t.Fatal(f, err)
			}
		})
	}
	for _, token := range []string{"<omitted>", `""`, "123", "FALSE", "1.5"} {
		i, table := r9FieldImporter(t, token, "1", `"_"`)
		f, err := i.specialField(table, nil, r9Type, "file", newCliffBudget(1<<20))
		if err != nil || f.StringValue != "" {
			t.Fatal("合法非S/缺/空未给有效空file", f, err)
		}
	}
	i, table := r9FieldImporter(t, `"f"`, "1", `"_"`)
	delete(table.ByID, "SP01")
	if _, err := i.specialField(table, nil, r9Type, "file", newCliffBudget(1<<20)); !errors.Is(err, editdoc.ErrUnsupported) {
		t.Fatal("缺行冒逻辑缺cell", err)
	}
	table, body := r9FieldTable(t, `"f"`, "1", `"_"`)
	table.Columns = []string{"ID"}
	i.record(`Doodads\Doodads.slk`, "map", body)
	if _, err := i.specialField(table, nil, r9Type, "file", newCliffBudget(1<<20)); !errors.Is(err, editdoc.ErrUnsupported) {
		t.Fatal("缺列被吞", err)
	}
}

func TestR9SpecialObjectOverrideInfluenceIsExplicit(t *testing.T) {
	other := [4]byte{'O', 'T', 'H', 'R'}
	direct := func() obj.Entry {
		return obj.Entry{OldID: r9Type, Block: obj.CustomBlock, Mods: []obj.Modification{r9Mod("file", obj.ValueString, "direct")}}
	}
	for _, tc := range []struct {
		name      string
		entries   []obj.Entry
		tail, bad bool
		value     string
	}{
		{"empty", nil, false, false, "stock"}, {"unrelated", []obj.Entry{{OldID: other, Mods: []obj.Modification{r9Mod("file", obj.ValueReal, "")}}}, false, false, "stock"},
		{"different-newid", []obj.Entry{{OldID: r9Type, NewID: other, Mods: []obj.Modification{r9Mod("file", obj.ValueString, "other")}}}, false, false, "stock"},
		{"unrelated-field", []obj.Entry{{OldID: r9Type, Mods: []obj.Modification{{FieldID: [4]byte{'d', 'n', 'a', 'm'}, Type: obj.ValueString, String: "n"}}}}, false, false, "stock"},
		{"direct", []obj.Entry{direct()}, false, false, "direct"}, {"same-newid", []obj.Entry{{OldID: r9Type, NewID: r9Type, Block: obj.OriginalBlock, Mods: direct().Mods}}, false, false, "direct"},
		{"inheritance", []obj.Entry{{OldID: other, NewID: r9Type}}, false, true, ""}, {"duplicate", []obj.Entry{direct(), direct()}, false, true, ""},
		{"bad-type", []obj.Entry{{OldID: r9Type, Mods: []obj.Modification{r9Mod("file", obj.ValueInt, "")}}}, false, true, ""},
		{"level", []obj.Entry{{OldID: r9Type, Mods: []obj.Modification{{FieldID: [4]byte{'d', 'f', 'i', 'l'}, Type: obj.ValueString, String: "x", Level: 1}}}}, false, true, ""},
		{"data", []obj.Entry{{OldID: r9Type, Mods: []obj.Modification{{FieldID: [4]byte{'d', 'f', 'i', 'l'}, Type: obj.ValueString, String: "x", DataPtr: 1}}}}, false, true, ""},
		{"unknown-tail", nil, true, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, table := r9FieldImporter(t, `"stock"`, "1", `"_"`)
			mods := &obj.Table{Version: 2, Leveled: true, Entries: tc.entries, UnknownTail: tc.tail}
			if !tc.tail {
				body, e := mods.Build()
				if e != nil {
					t.Fatal("物理物编容器构造失败", e)
				}
				mods, e = obj.ParsePreservingTail(body, true)
				if e != nil {
					t.Fatal("物理物编容器读取失败", e)
				}
				i.record("war3map.w3d", "map", body)
			} else {
				i.record("war3map.w3d", "map", []byte(tc.name))
			}
			f, err := i.specialField(table, mods, r9Type, "file", newCliffBudget(1<<20))
			if tc.bad {
				var e *SpecialFieldError
				if !errors.As(err, &e) || !errors.Is(err, editdoc.ErrUnsupported) {
					t.Fatal("相关影响未typed拒绝", f, err)
				}
			} else if err != nil || f.StringValue != tc.value {
				t.Fatal("无关项误拒或直接字段错源", f, err)
			}
		})
	}
	i, table := r9FieldImporter(t, `"stock"`, "1", `"_"`)
	mods := &obj.Table{Entries: []obj.Entry{direct(), {OldID: r9Type, Block: obj.OriginalBlock, Mods: []obj.Modification{r9Mod("numVar", obj.ValueInt, "")}}}}
	i.record("war3map.w3d", "map", []byte("两物理块"))
	for _, field := range []string{"file", "numVar"} {
		f, err := i.specialField(table, mods, r9Type, field, newCliffBudget(1<<20))
		if err != nil || f.State != "object-direct" {
			t.Fatal("独立跨块字段被错误视作竞争", f, err)
		}
	}
	if !bytes.Equal([]byte(table.Get("SP01", "file")), []byte("stock")) {
		t.Fatal("查询改写stock")
	}
}

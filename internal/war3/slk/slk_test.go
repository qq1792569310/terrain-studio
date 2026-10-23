package slk

import "testing"

func TestR5SLKCellMetadataPreservesLegacyValues(t *testing.T) {
	data := []byte("ID;PWXL;N;E\nC;X1;Y1;K\"id\"\nC;X2;K\"value\"\nC;X1;Y2;K\"Number\"\nC;X2;K123\nC;X1;Y3;K\"String\"\nC;X2;K\"123\"\nC;X1;Y4;K\"Bool\"\nC;X2;KTRUE\nC;X1;Y5;K\"Empty\"\nC;X2;K\"\"\nC;X1;Y6;K\"Omitted\"\nC;X1;Y7;K\"Escaped\"\nC;X2;K\"a;\"\"b\"\nE\n")
	table, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		id, token, value string
		kind             CellKind
	}{
		{"Number", "123", "123", CellNumber},
		{"String", `"123"`, "123", CellString},
		{"Bool", "TRUE", "TRUE", CellBoolean},
		{"Empty", `""`, "", CellString},
		{"Escaped", `"a;""b"`, `a;"b`, CellString},
	} {
		info, ok := table.Cell(test.id, "VaLuE")
		if !ok || info.Token != test.token || info.Kind != test.kind || info.MalformedQuote {
			t.Fatal("原类型/token或继承坐标丢失", test.id, info, ok)
		}
		if table.Get(test.id, "value") != test.value || table.Row(test.id)["value"] != test.value || table.GetFold(test.id, "value") != test.value || table.RowFold(test.id)["value"] != test.value {
			t.Fatal("新增元数据改变旧字符串查询", test.id)
		}
		info.Token = "不可写回"
		again, _ := table.Cell(test.id, "value")
		if again.Token != test.token {
			t.Fatal("按值元数据泄漏可写状态")
		}
	}
	if _, ok := table.Cell("Omitted", "value"); ok || len(table.Rows) != 6 || len(table.Columns) != 3 {
		t.Fatal("省略单元被造空值或旧表结构改变")
	}
}

func TestR5SLKMalformedQuoteMetadataPreservesLegacyAcceptance(t *testing.T) {
	for _, token := range []string{`"unclosed`, `"closed"tail`, `unquoted"quote`, `"""`} {
		data := []byte("C;X1;Y1;K\"id\"\nC;X2;K\"value\"\nC;X1;Y2;K\"Row\"\nC;X2;K" + token + "\nE\n")
		table, err := Parse(data)
		if err != nil {
			t.Fatal("不应扩大共享Parse的旧拒绝域", token, err)
		}
		info, ok := table.Cell("Row", "value")
		if !ok || !info.MalformedQuote || info.Kind != CellUnknown || info.Token != token {
			t.Fatal("坏引号元数据失真", token, info)
		}
		// 原未闭合值不被新元数据修补，旧查询仍按原unquote语义返回。
		want := token
		if token == `"""` {
			want = `"`
		}
		if table.Get("Row", "value") != want {
			t.Fatal("新增词法信息改变旧值", token, table.Get("Row", "value"))
		}
	}
}

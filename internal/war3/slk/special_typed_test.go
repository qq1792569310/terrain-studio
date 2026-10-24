package slk

import (
	"fmt"
	"testing"
)

func TestR9SLKTypedCellPreservesIAndFWithoutStringCoercion(t *testing.T) {
	for _, tc := range []struct {
		token   string
		kind    CellKind
		numeric NumericInfo
		value   string
	}{
		{"1", CellNumber, NumericInfo{Kind: NumericInt32, Int32: 1}, "1"},
		{"-2147483648", CellNumber, NumericInfo{Kind: NumericInt32, Int32: -2147483648}, "-2147483648"},
		{"2147483647", CellNumber, NumericInfo{Kind: NumericInt32, Int32: 2147483647}, "2147483647"},
		{"2147483648", CellNumber, NumericInfo{Kind: NumericUnrepresentable}, "2147483648"},
		{"1.5", CellNumber, NumericInfo{Kind: NumericFloat32, Float32Bits: 0x3fc00000}, "1.5"},
		{"1e2", CellNumber, NumericInfo{Kind: NumericFloat32, Float32Bits: 0x42c80000}, "1e2"},
		{"NaN", CellNumber, NumericInfo{Kind: NumericUnrepresentable}, "NaN"},
		{`"1"`, CellString, NumericInfo{}, "1"},
		{`""`, CellString, NumericInfo{}, ""},
		{"TRUE", CellBoolean, NumericInfo{}, "TRUE"},
		{"garbage", CellUnknown, NumericInfo{}, "garbage"},
	} {
		t.Run(tc.token, func(t *testing.T) {
			data := []byte("ID;PWXL;N;E\nC;X1;Y1;K\"id\"\nC;X2;K\"value\"\nC;X1;Y2;K\"Row\"\nC;X2;K" + tc.token + "\nE\n")
			table, err := Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := table.Cell("Row", "value")
			if !ok || got.Kind != tc.kind || got.Token != tc.token || got.Numeric != tc.numeric || table.Get("Row", "value") != tc.value {
				t.Fatal("typed原K与独立literal不符", got, table.Get("Row", "value"))
			}
		})
	}
}

func TestR9SLKTypedMetadataKeepsLegacyQueriesAndErrors(t *testing.T) {
	for _, token := range []string{`"a;""b"`, `"unclosed`, `"closed"tail`, `unquoted"quote`} {
		table, err := Parse([]byte(fmt.Sprintf("C;X1;Y1;K\"id\"\nC;X2;K\"value\"\nC;X1;Y2;K\"Ldrt\"\nC;X2;K%s\nC;X1;Y3;K\"ldrt\"\nE\n", token)))
		if err != nil {
			t.Fatal("typed补充不得扩大旧Parse拒绝域", err)
		}
		v, present := table.Cell("Ldrt", "VALUE")
		if !present || v.Token != token || table.Get("Ldrt", "value") != table.Row("Ldrt")["value"] || table.Has("LDRT") {
			t.Fatal("精确大小写/查询改变", v)
		}
		v.Numeric = NumericInfo{Kind: NumericInt32, Int32: 77}
		v.Token = "改写"
		again, _ := table.Cell("Ldrt", "value")
		if again.Token != token || again.Numeric.Int32 != 0 {
			t.Fatal("元数据泄漏可写别名")
		}
		if _, ok := table.Cell("ldrt", "value"); ok {
			t.Fatal("省略单元被造空")
		}
		if table.GetFold("Ldrt", "value") != table.Get("Ldrt", "value") {
			t.Fatal("旧Fold精确优先改变")
		}
	}
}

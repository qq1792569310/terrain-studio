package slk

import (
	"strings"
	"testing"
)

// 地图导出的UberSplatData覆盖表：行首记录只写Y，列沿用上一记录的X（此处为X1）。
func TestR78ParseCarriesColumnAcrossRecords(t *testing.T) {
	body := "ID;PWXL;N;E\nC;X1;Y1;K\"Name\"\nC;X2;K\"file\"\nC;X3;K\"Scale\"\n" +
		"C;Y2;K\"DNMA\"\nC;X2;K\"Scorched\"\nC;X3;K200\nC;X1;K\"DNMB\"\n" +
		"C;Y3;K\"HSMA\"\nC;X2;K\"HumanUberSplat\"\nC;X3;K110\n"
	table, err := Parse([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if len(table.Rows) != 2 {
		t.Fatal("行数", table.Rows)
	}
	// 行2首记录沿用X3（随后被同行K200覆盖）、X1为DNMB；行3首记录沿用X1成为HSMA。
	if table.Row("DNMB")["scale"] != "200" || table.Row("HSMA")["file"] != "HumanUberSplat" || table.Row("HSMA")["scale"] != "110" || table.Row("DNMA") != nil {
		t.Fatal("省略X的记录没有沿用上一记录列", table.Rows)
	}
}

func TestSLKFormatRecordCoordinateInheritance(t *testing.T) {
	// 已交Excel源先用无K的C注释设Y1/X5，再以F换列；正文与expected均为独立字面。
	const body = `ID;PWXL;N;E
C;Y1;X5;A独立注释
F;X1
C;K"Name"
F;P0;FG0R;X2
C;K"EndR"
F;X3
C;K"EndG"
F;X2;Y2
C;X1;K"TEST"
F;X2
C;K255
F;X3
F;P0;FG0R;C1;R3;SM209;W1 2 10
C;K128
F;X3;Y3
C;X1;Y4;K"NEXT"
F;X2
C;K64
F;X3
E
`
	table, err := Parse([]byte(body))
	if err != nil {
		t.Fatal("合法F/C坐标夹具未到断言", err)
	}
	if len(table.Columns) != 4 || table.Columns[1] != "name" || table.Columns[2] != "endr" || table.Columns[3] != "endg" || len(table.Rows) != 2 {
		t.Fatal("F/C坐标继承、显式覆盖或无值记录发布错误", table.Columns, table.Rows)
	}
	for _, want := range []struct {
		id, column, token string
		value             int32
	}{{"TEST", "EndR", "255", 255}, {"TEST", "EndG", "128", 128}, {"NEXT", "EndR", "64", 64}} {
		info, ok := table.Cell(want.id, want.column)
		if !ok || info != (CellInfo{Kind: CellNumber, Token: want.token, Numeric: NumericInfo{Kind: NumericInt32, Int32: want.value}}) || table.Get(want.id, want.column) != want.token {
			t.Fatal("F坐标后的C值或typed元数据改变", want, info)
		}
	}
	if _, ok := table.Cell("NEXT", "EndG"); ok {
		t.Fatal("只有F的末单元被造出值或元数据")
	}
	t.Run("坏F坐标仍拒绝", func(t *testing.T) {
		if _, err := Parse([]byte("F;X0;Y1\n")); err == nil || !strings.Contains(err.Error(), "非法列号") {
			t.Fatal("坏F列号降成无值记录或缺失", err)
		}
	})
}

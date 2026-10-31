package slk

import "testing"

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

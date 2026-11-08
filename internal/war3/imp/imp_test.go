package imp

import (
	"bytes"
	"testing"
)

func TestImportTablePreservesSourceEntries(t *testing.T) {
	source := []byte("\x01\x00\x00\x00\x03\x00\x00\x00\x05Local.BLP\x00\x0dPath\\Keep.mdx\x00\xad\xffx\x00")
	file, err := Parse(source)
	if err != nil || file.Entries[0].StoragePath() != "war3mapImported\\Local.BLP" ||
		file.Entries[1].StoragePath() != "Path\\Keep.mdx" || !bytes.Equal(file.Build(), source) {
		t.Fatal("原导入表的条目标志、编码或顺序未保全", err)
	}
	file.Entries = append(file.Entries, Entry{Flags: 13, Path: "war3mapImported\\v3\\D000\\new.mdl"})
	want := append(bytes.Clone(source), []byte("\x0dwar3mapImported\\v3\\D000\\new.mdl\x00")...)
	want[4] = 4
	if got := file.Build(); !bytes.Equal(got, want) {
		t.Fatal("追加导入条目改了原记录")
	}
	for _, malformed := range [][]byte{source[:len(source)-1], append(bytes.Clone(source), 0)} {
		if _, err := Parse(malformed); err == nil {
			t.Fatal("截断或未知尾部被接受")
		}
	}
}

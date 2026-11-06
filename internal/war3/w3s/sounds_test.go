package w3s

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"
)

// 按版本1盘序手写两条记录，不调用待测读取器生成输入。
func testTable(names ...string) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, [2]uint32{1, uint32(len(names))})
	for _, name := range names {
		b.WriteString(name + "\x00sounds\\a.wav\x00DefaultEAXON\x00")
		b.Write(make([]byte, fixedRecordBytes))
	}
	return b.Bytes()
}

func TestNames(t *testing.T) {
	raw := testTable("gg_snd_A", "gg_snd_湖")
	names, err := Names(raw)
	if err != nil || !slices.Equal(names, []string{"gg_snd_A", "gg_snd_湖"}) {
		t.Fatal("声音名或盘序不符", names, err)
	}
	if names, err = Names(testTable()); err != nil || len(names) != 0 {
		t.Fatal("空声音表", names, err)
	}
	for _, bad := range [][]byte{raw[:len(raw)-1], raw[:20], {2, 0, 0, 0, 0, 0, 0, 0}, raw[:7]} {
		if _, err = Names(bad); err == nil {
			t.Fatal("截断或未知版本未拒绝", len(bad))
		}
	}
}

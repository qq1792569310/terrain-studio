package editdoc

import (
	"bytes"
	"os"
	"path/filepath"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"testing"
)

func TestR25CompositeArchiveSaveAndColdReopen(t *testing.T) {
	d := waterDoc(t)
	original := bytes.Clone(d.rawTerrain)
	special := bytes.Clone(d.dooSpecial)
	r25Begin(t, d, "save", r25Nothing(RampNothing), 1)
	r25Stamp(t, d, "save", 1, r25World(d, 8, 8), false)
	endOK(t, d, "save", 1, false)
	data, e := d.serialize()
	if e != nil {
		t.Fatal(e)
	}
	raw := data.expected["war3map.w3e"]
	parsed, e := w3e.Parse(raw)
	if e != nil {
		t.Fatal(e)
	}
	if len(parsed.Points) != 289*7 || parsed.Points[(8*17+8)*7+4]&0x80 == 0 || !bytes.Equal(d.rawTerrain, original) || !bytes.Equal(d.dooSpecial, special) {
		t.Fatal("完整作者保存/原盘保护错误")
	}
	copyDoc, e := newFromMembers(raw, data.expected["war3map.doo"], true, OpenOptions{DocumentID: "R25保存冷开"})
	if e != nil {
		t.Fatal(e)
	}
	defer copyDoc.Close()
	v, e := copyDoc.ReadTerrain(copyDoc.revision, [4]int{8, 8, 8, 8})
	if e != nil || len(v.Points) != 1 || v.Points[0][4]&0x80 == 0 {
		t.Fatal("冷开作者位丢失", e)
	}
	if _, e = d.Undo(command(d, "save-undo")); e != nil {
		t.Fatal(e)
	}
	undo, e := d.serialize()
	if e != nil {
		t.Fatal(e)
	}
	u, e := w3e.Parse(undo.expected["war3map.w3e"])
	if e != nil || u.Points[(8*17+8)*7+4]&0x80 != 0 {
		t.Fatal("回放未保存目标作者", e)
	}
	// 真MPQ另走正式SaveAs与新Open，验证未知成员和原包正文保留。
	dir := testDirectory(t)
	source, target := filepath.Join(dir, "source.w3x"), filepath.Join(dir, "saved.w3x")
	archive, e := mpq.Create(source, 4096)
	if e != nil {
		t.Fatal(e)
	}
	opaque := []byte{0, 1, 0xfe, 0xff, 17}
	// 底层MPQ写入口保原名称；用经典反斜线名建夹具，Doc读取再核分隔符折叠。
	const opaqueMember = "opaque\\unknown.bin"
	for name, body := range map[string][]byte{"war3map.w3e": d.rawTerrain, "war3map.doo": d.rawDoodads, "war3map.wpm": r2WPM(64, 64, bytes.Repeat([]byte{0x40}, 4096)), opaqueMember: opaque} {
		if e = archive.Upsert(name, body); e != nil {
			archive.Close()
			t.Fatal(e)
		}
	}
	if e = archive.Close(); e != nil {
		t.Fatal(e)
	}
	sourceBytes, e := os.ReadFile(source)
	if e != nil {
		t.Fatal(e)
	}
	full, e := Open(source, OpenOptions{DocumentID: "R25真保存", WorkDir: filepath.Join(dir, "work"), BrushRules: d.brushRules, Random: r8Process(t, 1), TerrainPolicy: func(TerrainIntent) error { return nil }})
	if e != nil {
		t.Fatal(e)
	}
	defer full.Close()
	if originalOpaque, err := full.ReadOriginalMember("opaque/unknown.bin"); err != nil || !bytes.Equal(originalOpaque, opaque) {
		t.Fatal("保存前原夹具未知成员不可读", err)
	}
	if e = full.BindNativePoints(full.id, full.revision, d.nativePoints); e != nil {
		t.Fatal(e)
	}
	pathRules := d.pathing.rules
	pathRules.DocID = full.id
	pathRules.Revision = full.revision
	if e = full.BindPathingRules(pathRules); e != nil {
		t.Fatal(e)
	}
	r14BindWaterDoc(t, full, 3)
	r25Begin(t, full, "archive", r25Nothing(RampNothing), 1)
	r25Stamp(t, full, "archive", 1, r25World(full, 8, 8), false)
	endOK(t, full, "archive", 1, false)
	if _, e = full.SaveAs(target); e != nil {
		t.Fatal(e)
	}
	reopened, e := Open(target, OpenOptions{WorkDir: filepath.Join(dir, "reopen")})
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	value, e := reopened.ReadTerrain(reopened.revision, [4]int{8, 8, 8, 8})
	if e != nil || value.Points[0][4]&0x80 == 0 {
		t.Fatal("正式MPQ冷开作者丢失", e)
	}
	unknown, e := reopened.ReadOriginalMember(opaqueMember)
	if e != nil || !bytes.Equal(unknown, opaque) {
		t.Fatal("未知成员损坏", e)
	}
	still, e := os.ReadFile(source)
	if e != nil || !bytes.Equal(still, sourceBytes) {
		t.Fatal("原包被修改", e)
	}
}

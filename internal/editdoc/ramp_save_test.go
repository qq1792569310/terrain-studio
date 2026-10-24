package editdoc

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"terrainstudiokaijuv3/internal/mpq"
	"testing"
)

func TestR11RampArchivePathingSaveAndReopen(t *testing.T) {
	var refs struct {
		States map[string]struct {
			PointsHex string
			WPM       struct{ WPMHex string }
		}
	}
	json.Unmarshal(r11Reference(t)["main"], &refs)
	template := r11Open(t, r11Hex(t, refs.States["before"].PointsHex), [][4]byte{{'L', 'd', 'r', 't'}}, false)
	members := map[string][]byte{"war3map.w3e": template.rawTerrain, "war3map.doo": template.rawDoodads, "war3map.wpm": r2WPM(64, 64, bytes.Repeat([]byte{0x40}, 4096)), "war3map.shd": bytes.Repeat([]byte{0x49}, 4096), "opaque/r11.bin": {0, 0xff, 0x11, 0x52}}
	dir := testDirectory(t)
	archivePath := filepath.Join(dir, "body.mpq")
	a, e := mpq.Create(archivePath, 64)
	if e != nil {
		t.Fatal(e)
	}
	for name, body := range members {
		if e = a.Upsert(strings.ReplaceAll(name, "/", "\\"), body); e != nil {
			a.Close()
			t.Fatal(e)
		}
	}
	if e = a.Flush(); e != nil {
		a.Close()
		t.Fatal(e)
	}
	if e = a.Close(); e != nil {
		t.Fatal(e)
	}
	body, e := os.ReadFile(archivePath)
	if e != nil {
		t.Fatal(e)
	}
	prefix := bytes.Repeat([]byte{0x71}, 512)
	source := filepath.Join(dir, "source.w3x")
	original := append(bytes.Clone(prefix), body...)
	if e = os.WriteFile(source, original, 0600); e != nil {
		t.Fatal(e)
	}
	rules := *template.brushRules
	rules.Cliff = nil
	options := OpenOptions{DocumentID: "R11归档", WorkDir: filepath.Join(dir, "work"), BrushRules: &rules, Random: r8Process(t, 1), TerrainPolicy: func(TerrainIntent) error { return nil }, PlacementPolicy: func(PlacementIntent) error { return nil }}
	d, e := Open(source, options)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	path := template.pathing.rules
	path.DocID, path.Revision = d.id, d.revision
	r2Bind(t, d, path)
	r11BindDoc(t, d, 1)
	r11Maintain(t, d)
	r11Begin(t, d, "save", r11Ground([4]byte{'L', 'd', 'r', 'o'}, 7))
	r11Stamp(t, d, "save", 1, [2]float64{544, 544}, false)
	r11Maintain(t, d)
	endOK(t, d, "save", 1, false)
	want, e := d.serialize()
	if e != nil {
		t.Fatal(e)
	}
	target := filepath.Join(dir, "saved.w3x")
	receipt, e := d.SaveAs(target)
	if e != nil || !reflect.DeepEqual(receipt.WrittenMembers, []string{"war3map.w3e", "war3map.wpm"}) || d.State().Dirty {
		t.Fatal("追加头真实写集/检查点错误", e, receipt)
	}
	saved, e := os.ReadFile(target)
	if e != nil || !bytes.Equal(saved[:512], prefix) {
		t.Fatal("512B原前缀变化", e)
	}
	if got, e := os.ReadFile(source); e != nil || !bytes.Equal(got, original) {
		t.Fatal("原地图被写", e)
	}
	options.DocumentID = "R11新Doc"
	options.WorkDir = filepath.Join(dir, "reopen")
	options.BrushRules = d.brushRules
	reopened, e := Open(target, options)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	for name, old := range members {
		expected := old
		if v, ok := want.expected[name]; ok {
			expected = v
		}
		got, e := reopened.ReadOriginalMember(name)
		if e != nil || !bytes.Equal(got, expected) {
			t.Fatal("头/全部点/WPM/未知成员不保全", name, e)
		}
	}
	if len(reopened.terrain.GroundIDs) != 2 || reopened.State().CanUndo || !bytes.Equal(r8Points(t, reopened), r8Points(t, d)) {
		t.Fatal("新Doc未保完整表或继承旧历史")
	}
}

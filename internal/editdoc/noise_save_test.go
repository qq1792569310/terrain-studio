package editdoc

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
)

func TestR12NoiseSaveWholeGridAndUnknownMembers(t *testing.T) {
	terrain, rules, pathing := r8Input(17, 17, [25]int32{})
	rules.ID, rules.MinHeight, rules.MaxHeight, rules.MaxSlope, rules.Blight = "r12-noise-save", -1024, 1024, 85, nil
	terrain.GroundIDs, pathing.Ground = nil, nil
	for n := 0; n < 17; n++ {
		var id [4]byte
		copy(id[:], fmt.Sprintf("T%03d", n))
		terrain.GroundIDs = append(terrain.GroundIDs, id)
		pathing.Ground = append(pathing.Ground, GroundPathingRule{ID: id, Buildable: 1, Walkable: 1, Flyable: 1})
	}
	terrain.CliffIDs = [][4]byte{{'C', '0', '0', '0'}, {'C', '1', '1', '1'}}
	process := r8Process(t, 1)
	template := r8OpenInput(t, terrain, rules, pathing, process, 0x40, "noise-template")
	rawTerrain := append(bytes.Clone(template.rawTerrain), 0xa3, 0x00, 0xff)
	wantWPM := r2WPM(64, 64, bytes.Repeat([]byte{0x40}, 4096))
	members := map[string][]byte{
		"war3map.w3e": rawTerrain, "war3map.doo": bytes.Clone(template.rawDoodads), "war3map.wpm": wantWPM,
		"war3map.shd": bytes.Repeat([]byte{0x37}, 4096), "war3mapMisc.txt": []byte("[Terrain]\nMaxSlope=85\n"), "unknown/noise.bin": {0x52, 0x12, 0, 0xff},
	}
	dir := testDirectory(t)
	bodyPath := filepath.Join(dir, "body.mpq")
	archive, err := mpq.Create(bodyPath, 64)
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range members {
		if err = archive.Upsert(strings.ReplaceAll(name, "/", "\\"), body); err != nil {
			_ = archive.Close()
			t.Fatal(err)
		}
	}
	if err = archive.Close(); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(bodyPath)
	if err != nil {
		t.Fatal(err)
	}
	prefix := bytes.Repeat([]byte{0x5a}, 512)
	original := append(bytes.Clone(prefix), body...)
	source := filepath.Join(dir, "source.w3x")
	if err = os.WriteFile(source, original, 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := Open(source, OpenOptions{DocumentID: "noise-author", WorkDir: filepath.Join(dir, "work"), Random: process, BrushRules: rules, TerrainPolicy: func(TerrainIntent) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for name, want := range members {
		if got, err := d.ReadOriginalMember(name); err != nil || !bytes.Equal(got, want) {
			t.Fatal("原包成员前置不符", name, err)
		}
	}
	pathing.DocID, pathing.Revision = d.id, 1
	r2Bind(t, d, pathing)
	r12BeginNoise(t, d, "save-noise", 2, BrushSquare)
	stamp := r8Stamp(t, d, "save-noise", 1, 4, 4, false)
	endOK(t, d, "save-noise", 1, false)
	// 只转录事前九词金值；完整WPM为独立平干陆四层合成的4096个40。
	wantPoints := bytes.Clone(terrain.Points)
	values := [...]uint16{7961, 8115, 8294, 7936, 8166, 8038, 8396, 8396, 7987}
	n := 0
	for x := 3; x <= 5; x++ {
		for y := 3; y <= 5; y++ {
			at := (y*17 + x) * 7
			binary.LittleEndian.PutUint16(wantPoints[at:], binary.LittleEndian.Uint16(wantPoints[at:])&0xc000|values[n])
			n++
		}
	}
	wantTerrain := bytes.Clone(rawTerrain)
	copy(wantTerrain[d.pointOffset:], wantPoints)
	if len(stamp.Change.Points) != 9 || !bytes.Equal(r8Points(t, d), wantPoints) || r8PeekRandom(t, process) != 24464 || d.State().PathingTouched || len(stamp.Change.Pathing) != 0 {
		t.Fatal("真实噪声作者、完整原点或正向寻路保持不符")
	}
	output := filepath.Join(dir, "saved.w3x")
	receipt, err := d.SaveAs(output)
	if err != nil || !reflect.DeepEqual(receipt.WrittenMembers, []string{"war3map.w3e"}) || d.State().Dirty || d.State().DerivedDirty || r8PeekRandom(t, process) != 24464 {
		t.Fatal("保存写集/checkpoint/随机不符", receipt, err)
	}
	saved, err := os.ReadFile(output)
	if err != nil || len(saved) < 512 || !bytes.Equal(saved[:512], prefix) {
		t.Fatal("512B前缀未保持", err)
	}
	if current, err := os.ReadFile(source); err != nil || !bytes.Equal(current, original) {
		t.Fatal("原图被修改", err)
	}
	fresh := r8Process(t, 0)
	reopened, err := Open(output, OpenOptions{DocumentID: "noise-reopened", WorkDir: filepath.Join(dir, "reopen"), Random: fresh, BrushRules: rules, TerrainPolicy: func(TerrainIntent) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	for name, want := range members {
		if name == "war3map.w3e" {
			want = wantTerrain
		}
		if name == "war3map.wpm" {
			want = wantWPM
		}
		if got, err := reopened.ReadOriginalMember(name); err != nil || !bytes.Equal(got, want) {
			t.Fatal("新Doc完整成员不符", name, err)
		}
	}
	pathing.DocID, pathing.Revision = reopened.id, 1
	r2Bind(t, reopened, pathing)
	grid, err := reopened.ReadPathing(1, [4]int{0, 0, 63, 63})
	scene, seedErr := reopened.InitialScene()
	if err != nil || seedErr != nil || !bytes.Equal(grid.Cells, wantWPM[16:]) || !bytes.Equal(scene.Terrain.Points, wantPoints) || !reflect.DeepEqual(scene.Terrain.GroundIDs, terrain.GroundIDs) || !reflect.DeepEqual(scene.Terrain.CliffIDs, terrain.CliffIDs) || reopened.State().CanUndo || reopened.State().CanRedo || reopened.State().HistoryBytes != 0 || reopened.State().Dirty || reopened.State().DerivedDirty || r8PeekRandom(t, fresh) != 38 {
		t.Fatal("新Doc作者/全N/全WPM/历史或新流不符", err, seedErr)
	}
}

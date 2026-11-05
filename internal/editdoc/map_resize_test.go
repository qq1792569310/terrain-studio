package editdoc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/units"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/w3i"
	"terrainstudiokaijuv3/internal/war3/w3r"
)

// 最小经典TFT v25 W3I：补边{2,2,2,2}，环境段之后只有玩家起点记录。
func resizeW3I(starts ...[2]float32) []byte {
	var out bytes.Buffer
	write := func(v any) { _ = binary.Write(&out, binary.LittleEndian, v) }
	write(int32(25))
	write([2]int32{1, 6052})
	out.WriteString("n\x00a\x00d\x00p\x00")
	write([8]float32{})
	write([4]int32{2, 2, 2, 2})
	write([2]int32{28, 28})
	write(uint32(0))
	out.WriteByte('L')
	write(int32(-1))
	out.WriteString("\x00t\x00t\x00t\x00")
	write(int32(0))
	out.WriteString("\x00p\x00t\x00s\x00")
	write([4]int32{0, 0, 0, 0})
	out.Write([]byte{1, 2, 3, 4, 0, 0, 0, 0})
	out.WriteString("\x00L")
	out.Write([]byte{255, 255, 255, 255})
	write(int32(len(starts)))
	for n, s := range starts {
		write([4]int32{int32(n), 1, 1, 0})
		out.WriteString("TRIGSTR_000\x00")
		write(s)
		write([2]uint32{})
	}
	return out.Bytes()
}

// WE生成形状的main：原W3I四点{-256,-1536}…外扩512／256；另有不应改写的触发器调用。
const resizeScript = "function Trig_Cam takes nothing returns nothing\r\n    call SetCameraBounds( 1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0 )\r\nendfunction\r\n" +
	"function main takes nothing returns nothing\r\n" +
	"    call SetCameraBounds( -768.0 + GetCameraMargin(CAMERA_MARGIN_LEFT), -1792.0 + GetCameraMargin(CAMERA_MARGIN_BOTTOM), 2816.0 - GetCameraMargin(CAMERA_MARGIN_RIGHT), 1792.0 - GetCameraMargin(CAMERA_MARGIN_TOP), -768.0 + GetCameraMargin(CAMERA_MARGIN_LEFT), 1792.0 - GetCameraMargin(CAMERA_MARGIN_TOP), 2816.0 - GetCameraMargin(CAMERA_MARGIN_RIGHT), -1792.0 + GetCameraMargin(CAMERA_MARGIN_BOTTOM) )\r\n" +
	"    call DefineStartLocation( 0, 0.0, 0.0 )\r\n    call DefineStartLocation( 1, 1024.0, 1400.0 )\r\nendfunction\r\n"

func TestResizeDocumentRewritesMembersAndSavesNewLayout(t *testing.T) {
	dir := testDirectory(t)
	archivePath := filepath.Join(dir, "resize.w3x")
	a, err := mpq.Create(archivePath, 64)
	if err != nil {
		t.Fatal(err)
	}
	terrain, doodads := fixtureMembers(t, 33, 33, 2)
	regions, err := (&w3r.File{Version: 5, Regions: []w3r.Region{{Rect: [4]float32{-1024, -2048, -700, -1500}, Name: "gone"}, {Rect: [4]float32{-1000, -2048, 0, 0}, Name: "clip", CreationNumber: 1}}}).Build()
	if err != nil {
		t.Fatal(err)
	}
	slocs, err := (&units.Table{Version: 8, SubVersion: 11, Records: []units.Record{units.NewRecord(11, nil, units.Placement{TypeID: [4]byte{'s', 'l', 'o', 'c'}, Scale: [3]float32{1, 1, 1}, Owner: 0})}}).Build()
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string][]byte{"war3map.w3e": terrain, doo.FileName: doodads, "war3map.w3i": resizeW3I([2]float32{0, 0}, [2]float32{1024, 1400}), "war3map.w3r": regions, "war3map.j": []byte(resizeScript), units.FileName: slocs} {
		if err := a.Upsert(name, value); err != nil {
			a.Close()
			t.Fatal(err)
		}
	}
	if err := errors.Join(a.Flush(), a.Close()); err != nil {
		t.Fatal(err)
	}
	opts := testOptions(OpenOptions{WorkDir: filepath.Join(dir, "work")})
	d, err := Open(archivePath, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	state := d.State()
	if !state.Map.BoundsKnown || state.Map.Tiles != [2]int32{32, 32} || state.Map.Unplayable != (MapEdges{2, 2, 2, 2}) {
		t.Fatalf("冷开地图信息错误：%+v", state.Map)
	}
	if _, _, err := d.Resize(Meta{CommandID: "small", ExpectedRevision: 1}, MapResize{Edges: MapEdges{Left: -1}}, opts, nil); !errors.Is(err, ErrInvalidEdit) {
		t.Fatalf("小于32格未拒绝：%v", err)
	}
	// 起始位置政策：sloc或W3I起点落到新可玩区外即拒绝并写明玩家，文档不变。
	if _, _, err := d.Resize(Meta{CommandID: "sloc", ExpectedRevision: 1}, MapResize{Playable: &MapEdges{20, 2, 2, 2}}, opts, nil); !errors.Is(err, ErrInvalidEdit) || !strings.Contains(err.Error(), "Units.doo起始位置单位：玩家1") {
		t.Fatalf("sloc落到可玩区外未拒绝：%v", err)
	}
	if _, _, err := d.Resize(Meta{CommandID: "w3i", ExpectedRevision: 1}, MapResize{Playable: &MapEdges{2, 2, 2, 8}}, opts, nil); !errors.Is(err, ErrInvalidEdit) || !strings.Contains(err.Error(), "W3I玩家2") {
		t.Fatalf("W3I起点落到可玩区外未拒绝：%v", err)
	}
	next, receipt, err := d.Resize(Meta{CommandID: "resize", ExpectedRevision: 1}, MapResize{Edges: MapEdges{Left: -4, Right: 8, Top: 4}}, opts, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	after := next.State()
	if after.DocID == state.DocID || after.Revision != 1 || after.CanUndo || !after.Dirty || after.TerrainWidth != 37 || after.Map != receipt.After {
		t.Fatalf("新文档身份/尺寸错误：%+v %+v", after, receipt.After)
	}
	if receipt.After.Center != [2]float32{-512, -2048} || receipt.After.Unplayable != (MapEdges{0, 10, 2, 6}) || receipt.After.PlayableSize != [2]int32{26, 28} ||
		receipt.RemovedDoodads != 1 || receipt.RemovedRegions != 1 || receipt.ClippedRegions != 1 || receipt.RemovedUnits != 0 ||
		!slices.Equal(receipt.RewrittenMembers, []string{"war3map.doo", "war3map.j", "war3map.w3e", "war3map.w3i", "war3map.w3r"}) || !slices.Equal(receipt.CameraScripts, []string{"war3map.j"}) || receipt.ScriptNote != "" {
		t.Fatalf("重排回执错误：%+v", receipt)
	}
	if d.State() != state {
		t.Fatal("重排改动了原文档")
	}
	// 原(4,2)平移到(0,2)；下边2行为边缘，右侧不可玩10格含第26..36列角点。
	if p := next.point(2 * 37); p[5] != 6 || w3e.IsBoundary(p) || !w3e.IsBoundary(next.point(2*37+26)) || w3e.IsBoundary(next.point(2*37+25)) || !w3e.IsBoundary(next.point(37)) || w3e.IsBoundary(next.point(2*37+36)) {
		t.Fatal("角点平移或0x4000边缘位错误")
	}
	output := filepath.Join(dir, "resized.w3x")
	saved, err := next.SaveAs(output)
	if err != nil || !slices.Equal(saved.WrittenMembers, receipt.RewrittenMembers) || next.State().Dirty {
		t.Fatalf("保存写集错误：%+v %v", saved, err)
	}
	reopened, err := Open(output, testOptions(OpenOptions{WorkDir: filepath.Join(dir, "work")}))
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	info, err := reopened.ReadOriginalMember("war3map.w3i")
	if err != nil {
		t.Fatal(err)
	}
	env, _ := w3i.ParseEnvironment(info)
	if reopened.State().Map != receipt.After || reopened.State().PlacementCount != 1 || env.CameraBounds != receipt.After.CameraBounds {
		t.Fatalf("冷开读回错误：%+v", reopened.State().Map)
	}
	// 左边不可玩2→0：新四点左x由-256变0，脚本左x两处-768.0→-512.0，其余（含DefineStartLocation与触发器）不变。
	script, err := reopened.ReadOriginalMember("war3map.j")
	if want := strings.ReplaceAll(resizeScript, "-768.0 + GetCameraMargin", "-512.0 + GetCameraMargin"); err != nil || string(script) != want {
		t.Fatalf("脚本镜头边界读回错误：%v\n%s", err, script)
	}
	if starts, err := w3i.StartLocations(info); err != nil || !slices.Equal(starts, []w3i.Start{{Player: 0}, {Player: 1, X: 1024, Y: 1400}}) {
		t.Fatalf("W3I起点被改动：%v %v", starts, err)
	}
	if _, again, err := reopened.Resize(Meta{CommandID: "same", ExpectedRevision: 1}, MapResize{}, opts, nil); err != nil || !again.Noop || len(again.CameraScripts) != 0 || again.ScriptNote != "war3map.j的SetCameraBounds已与新镜头边界一致，脚本未改" {
		t.Fatalf("一致地图的零增量应为Noop：%+v %v", again, err)
	}
}

package editdoc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/w3i"
	"terrainstudiokaijuv3/internal/war3/w3r"
)

// 最小经典TFT v25 W3I：环境段之后无玩家等记录，补边{2,2,2,2}。
func resizeW3I() []byte {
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
	return out.Bytes()
}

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
	for name, value := range map[string][]byte{"war3map.w3e": terrain, doo.FileName: doodads, "war3map.w3i": resizeW3I(), "war3map.w3r": regions} {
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
		receipt.RemovedDoodads != 1 || receipt.RemovedRegions != 1 || receipt.ClippedRegions != 1 || !slices.Equal(receipt.RewrittenMembers, []string{"war3map.doo", "war3map.w3e", "war3map.w3i", "war3map.w3r"}) {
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
	if _, again, err := reopened.Resize(Meta{CommandID: "same", ExpectedRevision: 1}, MapResize{}, opts, nil); err != nil || !again.Noop {
		t.Fatalf("一致地图的零增量应为Noop：%+v %v", again, err)
	}
}

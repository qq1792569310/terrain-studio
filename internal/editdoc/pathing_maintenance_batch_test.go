package editdoc

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/special"
)

func TestMaintenancePathingQuadReuse(t *testing.T) {
	const w, h = 18, 14
	const stride = (w - 1) * 4
	terrain, brush, rules := r8Input(w, h, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.CliffIDs = [][4]byte{{'C', 'L', 'd', 'i'}}
	rules.Water = WaterPathingRule{Present: true, DeepLevelPathing: 64}
	// tile(1,1)的四个最近点分别覆盖浅水、干地、荒芜和浅水荒芜。
	for i, flags := range [...]byte{0x40, 0, 0x20, 0x60} {
		x, y := 1+i%2, 1+i/2
		p := terrain.Points[(y*w+x)*7:][:7]
		binary.LittleEndian.PutUint16(p[2:], 8192)
		p[4] = flags
	}
	// 特殊tile(3,2)的同一2×2块内，四个细格使用不同的RGB许可。
	pixels := make([]byte, 4*4*4)
	for i, rgb := range [...][3]byte{{255, 0, 0}, {0, 255, 0}, {0, 0, 255}, {255, 255, 255}} {
		x, y := i%2, 3-i/2
		copy(pixels[(y*4+x)*4:], rgb[:])
	}
	row := TerrainDoodadPathingRule{TypeID: [4]byte{'Y', 'C', 'x', '1'}, X: 3, Y: 2}
	record := doo.SpecialDoodad{TypeID: row.TypeID, X: row.X, Y: row.Y}
	rules.TerrainDoodads = []TerrainDoodadPathingRule{row}
	referenceRules := rules
	row.Image = FootprintImage{Width: 4, Height: 4, RGBA: pixels}
	referenceRules.TerrainDoodads = []TerrainDoodadPathingRule{row}
	seed := TerrainSeed{Width: w, Height: h, GroundIDs: terrain.GroundIDs, Points: terrain.Points}
	oldCells := r21ScalarCells(seed, referenceRules)
	for i, want := range [...]byte{0x14, 0x10, 0x18, 0x1c} {
		x, y := 4+(i%2)*2, 4+(i/2)*2
		if got := byte(oldCells[y*stride+x].layers); got != want {
			t.Fatalf("声明的最近点细格(%d,%d)期望%02x，参考得到%02x", x, y, want, got)
		}
	}
	for i, want := range [...]byte{0x31, 0x02, 0x04, 0x37} {
		x, y := 12+i%2, 8+i/2
		if got := byte(oldCells[y*stride+x].layers); got != want {
			t.Fatalf("声明的特殊细格(%d,%d)期望%02x，参考得到%02x", x, y, want, got)
		}
	}
	const raisedPoint = w + 1
	raised := seed
	raised.Points = bytes.Clone(seed.Points)
	binary.LittleEndian.PutUint16(raised.Points[raisedPoint*7:], 8196)
	newCells := r21ScalarCells(raised, referenceRules)
	if got := byte(newCells[4*stride+4].layers); got != 0x10 {
		t.Fatalf("声明的抬高点应由浅水变干地，参考得到%02x", got)
	}

	tail, err := doo.BuildSpecial([]doo.SpecialDoodad{record})
	if err != nil {
		t.Fatal(err)
	}
	body, err := (&doo.File{Version: 8, SubVersion: 11, Special: tail}).Build()
	if err != nil {
		t.Fatal(err)
	}
	raw := terrain.Build()
	d, err := newFromMembers(raw, body, true, testOptions(OpenOptions{DocumentID: "维护寻路细格复用", BrushRules: brush}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Error(err)
		}
	})
	height, err := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{1}})
	if err != nil {
		t.Fatal(err)
	}
	points := make([][7]byte, w*h)
	for i := range points {
		copy(points[i][:], seed.Points[i*7:])
	}
	rules.DocID, rules.Revision = d.id, d.revision
	rules.SpecialRuntime, err = special.Compile(special.Input{
		Identity:         special.Identity{DocumentID: d.id, W3ESHA: special.Key(sha256.Sum256(raw)), DOOTailSHA: special.Key(sha256.Sum256(tail)), Width: w, Height: h},
		CapturedRevision: d.revision,
		Points:           points,
		Height:           height,
		Records:          []special.RawRecord{{TypeID: special.FourCC(record.TypeID), X: record.X, Y: record.Y}},
		Footprints: []special.FootprintInput{{
			Kind: special.PathTexImage, FieldSourceKey: special.Key{2}, ImageSourceKey: special.Key{3}, EncodedSHA: special.Key{4},
			Width: 4, Height: 4, RGBA: pixels,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	r2Bind(t, d, rules)
	r11BindDoc(t, d, 1)
	oldStage := d.terrainRuntime.surface
	p := &pathingPlan{source: d.pathing, pages: make(map[int][]pathingCell)}
	check := func(stage cliff.SchedulePathingSource, chunk cliff.ChunkID, rect [4]int, view *pointPlan, want []pathingCell) {
		t.Helper()
		feedback, err := p.rebuildTerrainMaintenanceChunk(view, stage, chunk)
		if err != nil || feedback.VisitedCells != uint32((rect[2]-rect[0])*(rect[3]-rect[1])) {
			t.Fatalf("维护块%d访问范围错误：%+v，%v", chunk, feedback, err)
		}
		for x := rect[0]; x < rect[2]; x++ {
			for y := rect[1]; y < rect[3]; y++ {
				i := y*stride + x
				if got, expected := p.cell(i).layers&0x3f, want[i].layers; got != expected {
					t.Fatalf("维护块%d细格(%d,%d)得到%02x，期望%02x", chunk, x, y, got, expected)
				}
			}
		}
	}
	full := [4]int{0, 0, 16, 16}
	check(oldStage, 0, full, &pointPlan{d: d}, oldCells)
	check(oldStage, 19, [4]int{64, 48, 68, 52}, &pointPlan{d: d}, oldCells)

	applyOK(t, d, "抬高浅水最近点", Edit{Height: []HeightEdit{{Rect: [4]int{1, 1, 1, 1}, DeltaRaw: 4}}})
	// 作者覆盖仍可变；重跑同一候选中的新旧阶段时均从各自冻结作者根读取。
	changed := [7]byte(raised.Points[raisedPoint*7:])
	changed[4] = 0x60
	view := pointPlan{d: d, values: map[int][7]byte{raisedPoint: changed}}
	author := newTerrainPathingKernel(&view, d.pathing)
	if got := author.flags(4, 4); got != 0x18 || view.err != nil {
		t.Fatalf("作者覆盖未读取荒芜许可：%02x，%v", got, view.err)
	}
	check(d.terrainRuntime.surface, 0, full, &view, newCells)
	check(oldStage, 0, full, &view, oldCells)
	changed[4] = 0x40
	view.values[raisedPoint] = changed
	if got := author.flags(4, 4); got != 0x10 || view.err != nil {
		t.Fatalf("作者覆盖变动后仍读到旧许可：%02x，%v", got, view.err)
	}
}

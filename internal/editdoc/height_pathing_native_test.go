package editdoc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

type r18HeightGold struct {
	seed  TerrainSeed
	rules PathingRules
	cells []pathingCell
	disk  []byte
}

// 预期只由声明点和既有独立标量参考建立，不读产品暖页生成gold。
func r18HeightExpected(seed TerrainSeed, rules PathingRules) r18HeightGold {
	g := r18HeightGold{seed: seed, rules: rules, cells: make([]pathingCell, 1024), disk: make([]byte, 1024)}
	r := r2ReferenceTerrain{seed, rules, 1536}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			flag := r.flags(x, y)
			g.cells[y*32+x].layers = uint32(flag)
			g.disk[y*32+x] = (r2ReferenceCell{layers: [4]byte{flag}}).disk(3)
		}
	}
	return g
}

func r18HeightDocument(t *testing.T, raw uint16, peak, footprint bool) (*Document, r18HeightGold) {
	t.Helper()
	d, rules := r2Document(t, 9, 9, nil)
	points := make([]byte, 81*7)
	for i := 0; i < 81; i++ {
		q := points[i*7 : (i+1)*7]
		binary.LittleEndian.PutUint16(q, raw)
		binary.LittleEndian.PutUint16(q[2:], 8192)
		q[4], q[6] = 0x40, 2
	}
	if peak {
		binary.LittleEndian.PutUint16(points[40*7:], 8448)
	}
	for i := 0; i < 81; i++ {
		copy(d.point(i), points[i*7:(i+1)*7])
	}
	rebaseFixturePoints(d)
	d.brushRules.EnforceWaterLimits = true
	rules.Ground[1].Buildable, rules.Ground[1].Walkable, rules.Ground[1].Flyable = 1, 1, 1
	rules.Water = WaterPathingRule{Present: true, DeepLevelPathing: 64}
	if footprint {
		rules.Placements[0].Alive = r2Solid(1, 1, 1, 0, 0)
	}
	seed := TerrainSeed{Version: 11, MainTileset: 'L', Width: 9, Height: 9, CenterX: -1024, CenterY: -2048,
		GroundIDs: [][4]byte{{'L', 'd', 'r', 't'}, {'L', 'g', 'r', 's'}}, Points: points}
	g := r18HeightExpected(seed, rules)
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": r2WPM(32, 32, g.disk)}}
	r2Bind(t, d, rules)
	return d, g
}

func r18CheckWarm(t *testing.T, d *Document, g r18HeightGold, touched bool) {
	t.Helper()
	for i, want := range g.cells {
		if got := d.pathing.cell(i); got != want {
			t.Fatalf("四层／计数不等独立预期cell%d：%+v／%+v", i, got, want)
		}
	}
	v, err := d.ReadPathing(d.State().Revision, [4]int{0, 0, 31, 31})
	if err != nil || !bytes.Equal(v.Cells, g.disk) || d.State().PathingTouched != touched {
		t.Fatal("selector3或touched不等事前预期", err, d.State())
	}
}

func r18HeightNext(g r18HeightGold, texture bool) r18HeightGold {
	seed := g.seed
	seed.Points = bytes.Clone(seed.Points)
	binary.LittleEndian.PutUint16(seed.Points[40*7:], binary.LittleEndian.Uint16(seed.Points[40*7:])+1)
	if texture {
		seed.Points[40*7+4] = 0x41
		seed.Points[40*7+5] = 0
	}
	return r18HeightExpected(seed, g.rules)
}

func TestR18HeightPathingPreservesWarmTerrainAcrossThresholds(t *testing.T) {
	for _, tc := range []struct {
		name          string
		raw           uint16
		before, after byte
	}{{"deep", 7936, 0x0a, 0x08}, {"water", 8192, 0x48, 0x40}} {
		t.Run(tc.name, func(t *testing.T) {
			d, g := r18HeightDocument(t, tc.raw, false, false)
			next := r18HeightNext(g, true)
			if g.disk[16*32+16] != tc.before || next.disk[16*32+16] != tc.after || bytes.Equal(g.disk, next.disk) {
				t.Fatal("声明源没有独立阈值判别")
			}
			held := d.pathing.pages[0]
			v := applyOK(t, d, "height", Edit{Height: []HeightEdit{{Rect: [4]int{4, 4, 4, 4}, DeltaRaw: 1}}})
			if len(v.Points) != 1 || len(v.Pathing) != 0 || binary.LittleEndian.Uint16(v.Points[0].After[:]) != tc.raw+1 || &held[0] != &d.pathing.pages[0][0] {
				t.Fatal("正向高度未写作者或错误刷新暖页", v)
			}
			r18CheckWarm(t, d, g, false)
			r2BeginTexture(t, d, "texture", 1, 0)
			stampOK(t, d, "texture", 1, 4, 4)
			endOK(t, d, "texture", 1, false)
			r18CheckWarm(t, d, next, true)
		})
	}
	for _, tool := range []BrushTool{BrushRaise, BrushLower, BrushPlateau, BrushNoise, BrushSmooth} {
		t.Run(string(tool), func(t *testing.T) {
			d, g := r18HeightDocument(t, 8192, true, false)
			beginOK(t, d, "tool", tool, 2)
			v := stampOK(t, d, "tool", 1, 4, 4)
			endOK(t, d, "tool", 1, false)
			if len(v.Change.Points) == 0 || len(v.Change.Pathing) != 0 {
				t.Fatal("五工具必须有真实净变且不主动刷新寻路", tool)
			}
			r18CheckWarm(t, d, g, false)
		})
	}
}

func TestR18HeightForwardAndReplayMaskDomains(t *testing.T) {
	d, g := r18HeightDocument(t, 7936, false, false)
	applyOK(t, d, "forward", Edit{Height: []HeightEdit{{Rect: [4]int{4, 4, 4, 4}, DeltaRaw: 1}}})
	r18CheckWarm(t, d, g, false)
	if _, err := d.Undo(command(d, "undo")); err != nil {
		t.Fatal(err)
	}
	// 旧记录回放即使投影相同仍真实触及；此无scheduled夹具不冒维护前时序同构。
	r18CheckWarm(t, d, g, true)
	if _, err := d.Redo(command(d, "redo")); err != nil {
		t.Fatal(err)
	}
	r18CheckWarm(t, d, r18HeightNext(g, false), true)

	d, g = r18HeightDocument(t, 7936, false, true)
	add := make([]PlacementSpec, 32)
	for i := range add {
		add[i] = simplePlacement(-768, -1792)
	}
	v := applyOK(t, d, "mixed", Edit{Height: []HeightEdit{{Rect: [4]int{4, 4, 4, 4}, DeltaRaw: 1}}, Add: add})
	if len(v.Added) != 32 || !d.State().PathingTouched || d.pathing.cell(7*32 + 7).counts[0]&31 != 31 {
		t.Fatal("混合height吞掉对象贡献／sticky31")
	}
	for i, c := range g.cells {
		if d.pathing.cell(i).layers&255 != c.layers {
			t.Fatal("混合正向height重算了terrain层", i)
		}
	}
	if _, err := d.Undo(command(d, "mixed-undo")); err != nil {
		t.Fatal(err)
	}
	if d.pathing.cell(7*32 + 7).counts[0]&31 != 31 || d.aliveCount != 0 {
		t.Fatal("历史回放错误恢复旧计数快照")
	}

	// 完整Native／scheduled准备复用原水夹具，不增加known-mask或净位准入门。
	native := waterDoc(t)
	r11Maintain(t, native)
	applyOK(t, native, "native-height", Edit{Height: []HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 1}}})
	if native.State().PathingTouched {
		t.Fatal("Native正向高度误触寻路")
	}
	if _, err := native.Undo(command(native, "native-undo")); err != nil {
		t.Fatal(err)
	}
	r11Maintain(t, native)
	if !native.State().PathingTouched {
		t.Fatal("scheduled历史真实维护未刷新寻路")
	}
	if _, err := native.Redo(command(native, "native-redo")); err != nil {
		t.Fatal(err)
	}
	r11Maintain(t, native)
	if !native.State().PathingTouched {
		t.Fatal("Redo丢原回放域")
	}
}

func TestR21HeightPathingScheduleAndFailureAtomicity(t *testing.T) {
	d := r11ScaleDocument(t, 17)
	r11Maintain(t, d)
	heldSurface := d.terrainRuntime.surface
	heldPages := append([][]pathingCell(nil), d.pathing.pages...)
	heldCopies := make([][]pathingCell, len(heldPages))
	for i := range heldPages {
		heldCopies[i] = append([]pathingCell(nil), heldPages[i]...)
	}
	v := applyOK(t, d, "scheduled-height", Edit{Height: []HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 1}}})
	if v.Terrain == nil || v.Terrain.Info().Kind != TerrainPlanHeightMaterial || d.State().PathingTouched {
		t.Fatal("高度来源改变Kind或触及寻路")
	}
	var marked bool
	for _, c := range d.terrainRuntime.surface.ScheduleChunks() {
		if c.Dirty&0x8008 != 0 {
			t.Fatal("正向height新增旧0008／Build", c)
		}
		marked = marked || c.Dirty&0x0100 != 0
	}
	if !marked {
		t.Fatal("正向height没有100维护请求")
	}
	m := r11Maintain(t, d)
	before, _ := heldSurface.Point(cliff.PointID(8*17 + 8))
	after, _ := d.terrainRuntime.surface.Point(cliff.PointID(8*17 + 8))
	if after.Position[2] != before.Position[2]+0.25 || !d.State().PathingTouched || len(m.Terrain.SchedulePatch().PathingChunks) == 0 {
		t.Fatal("真实维护未更新高度或没有消费WPM", before, after)
	}
	for i := range heldPages {
		if !reflect.DeepEqual(heldPages[i], heldCopies[i]) {
			t.Fatal("维护写穿旧暖页", i)
		}
	}
	state, points, surface := d.State(), r8Points(t, d), d.terrainRuntime.surface
	policy := d.terrainPolicy
	cause := errors.New("受控高度政策拒绝")
	d.terrainPolicy = func(TerrainIntent) error { return cause }
	meta := command(d, "retry-height")
	edit := Edit{Height: []HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 1}}}
	if _, err := d.Apply(meta, edit); !errors.Is(err, cause) || d.State() != state || !bytes.Equal(r8Points(t, d), points) || d.terrainRuntime.surface != surface {
		t.Fatal("失败发布半作者／半调度", err)
	}
	d.terrainPolicy = policy
	if _, err := d.Apply(meta, edit); err != nil {
		t.Fatal("同命令失败后不能重试", err)
	}

	// 已有材质0x8000／0x0100请求不得被后续height清除。
	_, err := d.BeginBrush(command(d, "paint-begin"), BrushBegin{StrokeID: "paint", Tool: BrushTexture, Size: 1, Shape: BrushSquare, RulesID: d.brushRules.ID, Texture: &TextureBrush{GroundID: d.terrain.GroundIDs[0], Variation: 1}})
	if err != nil {
		t.Fatal(err)
	}
	stampOK(t, d, "paint", 1, 8, 8)
	endOK(t, d, "paint", 1, false)
	var pending []cliff.ChunkID
	for _, c := range d.terrainRuntime.surface.ScheduleChunks() {
		if c.Dirty&0x8100 != 0 {
			pending = append(pending, c.ID)
		}
	}
	if len(pending) == 0 {
		t.Fatal("材质正控没有合法pending")
	}
	applyOK(t, d, "height-after-paint", Edit{Height: []HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 1}}})
	for _, id := range pending {
		c, e := d.terrainRuntime.surface.ScheduleChunk(id)
		if e != nil || c.Dirty&0x8100 == 0 {
			t.Fatal("height清除了合法pending", id, e)
		}
	}
	r11Maintain(t, d)
	if !d.State().PathingTouched {
		t.Fatal("合法维护被height门吞掉")
	}
}

func TestR18HeightPathingWarmSaveAndReopenPolicy(t *testing.T) {
	d, g := r18HeightDocument(t, 7936, false, false)
	dir := testDirectory(t)
	bodyPath := filepath.Join(dir, "body.mpq")
	a, err := mpq.Create(bodyPath, 64)
	if err != nil {
		t.Fatal(err)
	}
	unknown := []byte{0x18, 0xc1, 0, 0xff}
	d0 := r2WPM(32, 32, g.disk)
	for name, b := range map[string][]byte{"war3map.w3e": d.rawTerrain, "war3map.doo": d.rawDoodads, "war3map.wpm": d0, "opaque\\r18.bin": unknown} {
		if e := a.Upsert(name, b); e != nil {
			a.Close()
			t.Fatal(e)
		}
	}
	if err = a.Close(); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(bodyPath)
	if err != nil {
		t.Fatal(err)
	}
	original := append(bytes.Repeat([]byte{0x5a}, 512), body...)
	source := filepath.Join(dir, "source.w3x")
	if err = os.WriteFile(source, original, 0600); err != nil {
		t.Fatal(err)
	}
	live, err := Open(source, testOptions(OpenOptions{DocumentID: "r18-live", WorkDir: filepath.Join(dir, "live"), BrushRules: d.brushRules}))
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	rules := g.rules
	rules.DocID, rules.Revision = live.id, 1
	r2Bind(t, live, rules)
	applyOK(t, live, "height", Edit{Height: []HeightEdit{{Rect: [4]int{4, 4, 4, 4}, DeltaRaw: 1}}})
	warm := live.pathing
	first := filepath.Join(dir, "first.w3x")
	receipt, err := live.SaveAs(first)
	if err != nil || !reflect.DeepEqual(receipt.WrittenMembers, []string{"war3map.w3e"}) || live.pathing != warm {
		t.Fatal("正向height保存误物化WPM或替换暖态", receipt, err)
	}
	r18CheckWarm(t, live, g, false)
	fresh, err := Open(first, testOptions(OpenOptions{DocumentID: "r18-cold", WorkDir: filepath.Join(dir, "cold"), BrushRules: d.brushRules}))
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	for name, want := range map[string][]byte{"war3map.wpm": d0, "opaque\\r18.bin": unknown} {
		got, e := fresh.ReadOriginalMember(name)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal("冷开原成员被height改写", name, e)
		}
	}
	rules.DocID, rules.Revision = fresh.id, 1
	r2Bind(t, fresh, rules)
	r18CheckWarm(t, fresh, r18HeightNext(g, false), false)
	r2BeginTexture(t, live, "material", 1, 0)
	stampOK(t, live, "material", 1, 4, 4)
	endOK(t, live, "material", 1, false)
	next := r18HeightNext(g, true)
	r18CheckWarm(t, live, next, true)
	receipt, err = live.SaveAs(filepath.Join(dir, "second.w3x"))
	if err != nil || !reflect.DeepEqual(receipt.WrittenMembers, []string{"war3map.w3e", "war3map.wpm"}) || live.pathing != warm {
		t.Fatal("合法材质刷新未保存当前暖WPM", receipt, err)
	}
	if b, e := os.ReadFile(source); e != nil || !bytes.Equal(b, original) {
		t.Fatal("原包被改写", e)
	}
}

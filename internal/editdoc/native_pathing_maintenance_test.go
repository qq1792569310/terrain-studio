package editdoc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 输入及预期只来自声明点/原独立标量，不从产品暖页回填gold。
func r21HeightDocument(t *testing.T, w, h int, raw uint16) (*Document, TerrainSeed, PathingRules) {
	t.Helper()
	terrain, brush, rules := r8Input(w, h, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.Custom = 1
	terrain.GroundIDs = [][4]byte{{'L', 'd', 'r', 't'}}
	terrain.CliffIDs = [][4]byte{{'C', 'L', 'd', 'i'}}
	for i := 0; i < w*h; i++ {
		p := terrain.Points[i*7:][:7]
		binary.LittleEndian.PutUint16(p, raw)
		binary.LittleEndian.PutUint16(p[2:], 8192)
		p[4], p[5], p[6] = 0x40, 0, 2
	}
	brush.Blight.Ground = []BlightGroundRule{{ID: terrain.GroundIDs[0], Present: true, Priority: 2}}
	rules.Ground = []GroundPathingRule{{ID: terrain.GroundIDs[0], Buildable: 1, Walkable: 1, Flyable: 1}}
	rules.Water = WaterPathingRule{Present: true, DeepLevelPathing: 64}
	tail, e := doo.BuildSpecial(nil)
	if e != nil {
		t.Fatal(e)
	}
	body, e := (&doo.File{Version: 8, SubVersion: 11, Special: tail}).Build()
	if e != nil {
		t.Fatal(e)
	}
	d, e := newFromMembers(terrain.Build(), body, true, OpenOptions{DocumentID: fmt.Sprintf("R21-%dx%d-%d", w, h, raw), BrushRules: brush, Random: r8Process(t, 1), TerrainPolicy: func(TerrainIntent) error { return nil }, PlacementPolicy: func(PlacementIntent) error { return nil }})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := d.Close(); e != nil {
			t.Error(e)
		}
	})
	seed := TerrainSeed{Version: 11, MainTileset: d.terrain.MainTileset, Width: w, Height: h, CenterX: d.terrain.CenterX, CenterY: d.terrain.CenterY, GroundIDs: append([][4]byte(nil), terrain.GroundIDs...), Points: bytes.Clone(terrain.Points)}
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": r2WPM((w-1)*4, (h-1)*4, bytes.Repeat([]byte{17}, (w-1)*(h-1)*16))}}
	rules.DocID, rules.Revision = d.id, d.revision
	r2Bind(t, d, rules)
	r11BindDoc(t, d, 1)
	return d, seed, rules
}

func r21ScalarCells(seed TerrainSeed, rules PathingRules) []pathingCell {
	w, h := (seed.Width-1)*4, (seed.Height-1)*4
	out := make([]pathingCell, w*h)
	ref := r2ReferenceTerrain{seed: seed, rules: rules, maxHeight: 1536}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out[y*w+x].layers = uint32(ref.flags(x, y))
		}
	}
	return out
}

func r21CheckCells(t *testing.T, d *Document, want []pathingCell, touched bool) {
	t.Helper()
	for i, v := range want {
		if got := d.pathing.cell(i); got != v {
			t.Fatalf("全四层/两计数cell%d: got %+v want %+v", i, got, v)
		}
	}
	if d.State().PathingTouched != touched {
		t.Fatal("实际触及资格错误", d.State().PathingTouched, touched)
	}
}

func TestR21MaintenancePathingBoundsLowSixAndSelectorFeedback(t *testing.T) {
	for _, size := range [][2]int{{17, 17}, {18, 14}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			d, seed, rules := r21HeightDocument(t, size[0], size[1], 8192)
			r11Maintain(t, d)
			before := r21ScalarCells(seed, rules)
			r21CheckCells(t, d, before, false)
			w, h := d.pathing.width, d.pathing.height
			// 事前声明高位及其它三层/计数；layer1的40可遮Save3但不遮selector1。
			for i := range before {
				x, y := i%w, i/w
				high := [4]uint32{0, 0x40, 0x80, 0xc0}[(x+3*y)%4]
				before[i].layers |= high | 0x15404000
				before[i].counts = [2]uint32{31, 0x01010101}
				d.pathing.pages[i/pathingPageCells][i%pathingPageCells] = before[i]
			}
			held := make([][]pathingCell, len(d.pathing.pages))
			for i, p := range d.pathing.pages {
				held[i] = append([]pathingCell(nil), p...)
			}
			applyOK(t, d, "全图受控高度", Edit{Height: []HeightEdit{{Rect: [4]int{0, 0, size[0] - 1, size[1] - 1}, DeltaRaw: 1}}})
			afterSeed := seed
			afterSeed.Points = bytes.Clone(seed.Points)
			for i := 0; i < size[0]*size[1]; i++ {
				binary.LittleEndian.PutUint16(afterSeed.Points[i*7:], 8193)
			}
			afterScalar := r21ScalarCells(afterSeed, rules)
			stage := d.terrainRuntime.surface
			g := stage.Layout().Info()
			id := cliff.ChunkID((g.ChunkHeight-1)*g.ChunkWidth + g.ChunkWidth - 1)
			x0, y0 := int(g.ChunkWidth-1)*16, int(g.ChunkHeight-1)*16
			x1, y1 := min(x0+16, w), min(y0+16, h)
			if size == ([2]int{18, 14}) && (x0 != 64 || x1 != 68 || y0 != 48 || y1 != 52) {
				t.Fatal("非4tile声明范围错误", g)
			}
			want := append([]pathingCell(nil), before...)
			changed := false
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					i := y*w + x
					want[i].layers = before[i].layers&^0x3f | afterScalar[i].layers&0x3f
					// 独立selector1：本层含40时getter为0，不能用raw byte差代替。
					old, new := byte(before[i].layers), byte(want[i].layers)
					if old&0x40 != 0 {
						old = 0
					}
					if new&0x40 != 0 {
						new = 0
					}
					changed = changed || old != new
				}
			}
			p := newPathingPlan(d.pathing)
			view := pointPlan{d: d, values: map[int][7]byte{0: {0xff, 0xff}}}
			got, e := p.rebuildTerrainMaintenanceChunk(&view, stage, id)
			if e != nil || got.VisitedCells != uint32((x1-x0)*(y1-y0)) || got.Selector1Changed != changed || !p.touched {
				t.Fatal("实际访问/selector1反馈错误", got, changed, e)
			}
			if !changed {
				t.Fatal("声明源没有selector1变化判别")
			}
			for i, v := range want {
				if p.cell(i) != v {
					t.Fatal("访问越界/低6位或计数被破坏", i, p.cell(i), v)
				}
			}
			for i, v := range held {
				if !reflect.DeepEqual(d.pathing.pages[i], v) {
					t.Fatal("私有候选写穿live/旧页", i)
				}
			}
			key, e := d.executedPathingStageKey(stage, p, id)
			if e != nil {
				t.Fatal(e)
			}
			again, e := p.rebuildTerrainMaintenanceChunk(&pointPlan{d: d}, stage, id)
			if e != nil || again.Selector1Changed || again.VisitedCells != got.VisitedCells {
				t.Fatal("同值重复call被跳过或伪造净变", again, e)
			}
			key2, e := d.executedPathingStageKey(stage, p, id)
			if e != nil || key2 != key {
				t.Fatal("相同实际输入输出被nonce改键", e)
			}
			// live Doc进入新作者版本后，旧stage的key与点读仍不能借末根。
			applyOK(t, d, "后继作者", Edit{Height: []HeightEdit{{Rect: [4]int{1, 1, 1, 1}, DeltaRaw: 1}}})
			oldKey, e := d.executedPathingStageKey(stage, p, id)
			if e != nil || oldKey != key {
				t.Fatal("旧callback键被live末根改写", e)
			}
			newKey, e := d.executedPathingStageKey(d.terrainRuntime.surface, p, id)
			if e != nil || newKey == key {
				t.Fatal("真实Stage输入未进入键", e)
			}
			// 完整层0含40时，写入真实低6变化仍不能冒selector1净变。
			masked := newPathingPlan(d.pathing)
			for i := range before {
				if i/w >= y0 && i/w < y1 && i%w >= x0 && i%w < x1 {
					c := masked.cell(i)
					c.layers = c.layers&^0x3f | 0x40
					if e := masked.set(i, c); e != nil {
						t.Fatal(e)
					}
				}
			}
			fb, e := masked.rebuildTerrainMaintenanceChunk(&pointPlan{d: d}, stage, id)
			if e != nil || fb.Selector1Changed || fb.VisitedCells != got.VisitedCells || !masked.touched {
				t.Fatal("40遮层反馈不遵守getter", fb, e)
			}
		})
	}
	t.Run("局部点读取错误捕获与维护零发布", func(t *testing.T) {
		d := waterDoc(t)
		known := d.nativePoints
		stage := d.terrainRuntime.surface
		before, body := d.State(), d.pathing.serialize()
		inherited := errors.New("本细格前已有读取错误")
		const tile, nearest = uint32(2*17 + 2), uint32(3*17 + 3)
		for _, tc := range []struct {
			name     string
			unknown  []uint32
			outside  bool
			wantSlot int
			wantFlag byte
		}{
			{name: "成功读取保继承错误", wantSlot: -1, wantFlag: 0x10},
			{name: "成功tile不缓存继承错误", unknown: []uint32{nearest}, wantSlot: int(nearest)},
			{name: "成功nearest不清tile错误", unknown: []uint32{tile}, wantSlot: int(tile)},
			{name: "重复tile重放实际错误", unknown: []uint32{tile, nearest}, wantSlot: int(tile)},
			{name: "边界外不读未知tile", unknown: []uint32{tile}, outside: true, wantSlot: -1, wantFlag: 0x37},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var writes []water.NativePointWrite
				for _, slot := range tc.unknown {
					r, err := known.Record(slot)
					if err != nil {
						t.Fatal(err)
					}
					unknown := r
					// 来源：water.ProjectNativeAuthor将作者byte4低四位映射到KnownMask[2]低四位。
					unknown.KnownMask[2] &^= 1
					writes = append(writes, water.NativePointWrite{SourceSlot: slot, TargetSlot: slot, Before: r, After: unknown})
				}
				patch, err := known.Apply(writes, d.nativeLimits())
				if err != nil {
					t.Fatal(err)
				}
				// 来源：pointPlan.native借真实Native COW候选；err由project赋值，成功投影不清继承错误。
				view := pointPlan{d: d, native: patch.Next, err: inherited}
				state := *d.pathing
				if tc.outside {
					loX, loY := d.terrain.CenterX+3*128, d.terrain.CenterY+3*128
					hiX, hiY := state.rules.Bounds[3][0], state.rules.Bounds[3][1]
					state.rules.Bounds = [4][2]float32{{loX, loY}, {hiX, loY}, {loX, hiY}, {hiX, hiY}}
				}
				k := newTerrainPathingKernel(&view, &state)
				flags := k.flags(10, 10)
				if tc.wantSlot < 0 {
					if view.err != inherited || flags != tc.wantFlag {
						t.Fatal("成功或不可达读取改变继承错误/固定许可位", flags, view.err)
					}
				} else {
					var unknown *water.NativePointUnknownError
					// 预期来自原point固定mask及声明的物理slot，不从产品错误回填。
					wantRequired := [7]uint32{0x3fff, 0, 0xf000f, 0x56}
					if !errors.As(view.err, &unknown) || unknown.Slot != uint32(tc.wantSlot) || unknown.Required != wantRequired {
						t.Fatal("真实读取失败被继承错误或后续成功命中覆盖", tc.wantSlot, view.err)
					}
				}
				failure := view.err
				p := newPathingPlan(d.pathing)
				// 来源：维护核在完整flags后检查view.err，已有真实读取错误也必须零访问反馈/零候选写入。
				maintenanceView := pointPlan{d: d, err: failure}
				result, err := p.rebuildTerrainMaintenanceChunk(&maintenanceView, stage, 0)
				if err != failure || result != (cliff.SchedulePathingResult{}) || len(p.pages) != 0 || len(p.before) != 0 || p.touched {
					t.Fatal("Stage成功点读吞掉已有失败或留下部分WPM候选", result, err)
				}
				if d.State() != before || d.nativePoints != known || d.terrainRuntime.surface != stage || !bytes.Equal(body, d.pathing.serialize()) {
					t.Fatal("局部失败发布作者/Native/Stage/WPM")
				}
			})
		}
	})
}

func TestMaintenancePathingFrozenPointReuse(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("Native=%t", native), func(t *testing.T) {
			var d *Document
			if native {
				d = waterDoc(t)
			} else {
				d, _, _ = r21HeightDocument(t, 17, 17, 8192)
			}
			stage := d.terrainRuntime.surface
			view := pointPlan{d: d, native: stage.NativePoints()}
			cached := newTerrainPathingKernel(&view, d.pathing)
			cached.stage, cached.stagePoints = stage, make(map[int]terrainPathingPoint)
			referenceView := pointPlan{d: d, native: stage.NativePoints()}
			reference := newTerrainPathingKernel(&referenceView, d.pathing)
			reference.stage = stage
			for x := 0; x < 16; x++ {
				for y := 0; y < 16; y++ {
					if got, want := cached.flags(x, y), reference.flags(x, y); got != want || view.err != nil || referenceView.err != nil {
						t.Fatal("冻结阶段点复用改变六类许可", x, y, got, want, view.err, referenceView.err)
					}
				}
			}
			want := reference.point(2, 2)
			inherited := errors.New("先前真实读取错误")
			view.err = inherited
			if cached.point(2, 2) != want || view.err != inherited {
				t.Fatal("缓存成功命中吞掉继承错误")
			}
			view.err = nil
			cached.point(-1, 0)
			failure := view.err
			if failure == nil {
				t.Fatal("无效物理点未失败")
			}
			view.err = inherited
			cached.point(-1, 0)
			if view.err != failure {
				t.Fatal("缓存失败未重放本次读取错误")
			}
			cached.point(2, 2)
			if view.err != failure {
				t.Fatal("后续成功命中清掉读取失败")
			}
			view.err = nil
			// 来源：作者核读pointPlan覆盖；维护核只读冻结Stage，不共享可变作者缓存。
			index := 2*17 + 2
			if native {
				r, err := stage.NativePoints().Record(uint32(index))
				if err != nil {
					t.Fatal(err)
				}
				r.Words[0]++
				view.records = map[int]water.NativePointRecord{index: r}
			} else {
				changed := d.pointValue(index)
				changed[0]++
				view.values = map[int][7]byte{index: changed}
			}
			author := newTerrainPathingKernel(&view, d.pathing)
			if author.stagePoints != nil || author.point(2, 2)[0] != want[0]+1 || cached.point(2, 2) != want {
				t.Fatal("阶段点复用串入可变作者或借用作者覆盖")
			}
			if native {
				r := view.records[index]
				r.Words[0]++
				view.records[index] = r
			} else {
				changed := view.values[index]
				changed[0]++
				view.values[index] = changed
			}
			if author.point(2, 2)[0] != want[0]+2 || cached.point(2, 2) != want {
				t.Fatal("下一次作者点读被缓存旧值替代")
			}
		})
	}
}

func TestMaintenancePathingPageCandidateAtomicity(t *testing.T) {
	d, seed, rules := r21HeightDocument(t, 18, 14, 8192)
	r11Maintain(t, d)
	before := r21ScalarCells(seed, rules)
	for i := range before {
		before[i].layers |= []uint32{0, 0x40, 0x80, 0xc0}[i%4] | 0x08040200
		before[i].counts = [2]uint32{31, 0x01010101}
		d.pathing.pages[i/pathingPageCells][i%pathingPageCells] = before[i]
	}
	// 原图字节与打开时派生不同，未净改的格保存时仍须保留原字节。
	d.pathing.base = bytes.Clone(d.pathing.serialize()[16:])
	d.pathing.original = bytes.Repeat([]byte{17}, len(before))
	d.pathing.saved = bytes.Clone(d.pathing.original)
	d.pathing.diff = 0
	held := append([][]pathingCell(nil), d.pathing.pages...)
	applyOK(t, d, "维护页来源高度", Edit{Height: []HeightEdit{{Rect: [4]int{0, 0, 17, 13}, DeltaRaw: 1}}})
	afterSeed := seed
	afterSeed.Points = bytes.Clone(seed.Points)
	for i := 0; i < seed.Width*seed.Height; i++ {
		binary.LittleEndian.PutUint16(afterSeed.Points[i*7:], 8193)
	}
	afterScalar := r21ScalarCells(afterSeed, rules)
	want := append([]pathingCell(nil), before...)
	var changes []PathingChange
	wantDisk := bytes.Clone(d.pathing.original)
	width := d.pathing.width
	for i := range want {
		want[i].layers = before[i].layers&^0x3f | afterScalar[i].layers&0x3f
		old, next := pathingDisk(before[i].layers, 3), pathingDisk(want[i].layers, 3)
		if old != next {
			changes = append(changes, PathingChange{i % width, i / width, old, next})
			wantDisk[i] = next
		}
	}
	if len(changes) == 0 {
		t.Fatal("夹具没有真实WPM净变化")
	}
	stage := d.terrainRuntime.surface
	candidate := &pathingPlan{source: d.pathing, pages: make(map[int][]pathingCell)}
	var visited uint32
	for _, chunk := range stage.ScheduleChunks() {
		result, err := candidate.rebuildTerrainMaintenanceChunk(&pointPlan{d: d}, stage, chunk.ID)
		if err != nil {
			t.Fatal(err)
		}
		visited += result.VisitedCells
	}
	if candidate.before != nil || visited != uint32(len(before)) || !reflect.DeepEqual(candidate.changes(), changes) {
		t.Fatal("页候选未从实际源页产生完整升序净变化", visited)
	}
	for i, cell := range want {
		if candidate.cell(i) != cell || held[i/pathingPageCells][i%pathingPageCells] != before[i] {
			t.Fatal("页候选改动控制位、其它层、计数或旧页", i)
		}
		if err := candidate.set(i, before[i]); err != nil {
			t.Fatal(err)
		}
	}
	if len(candidate.changes()) != 0 {
		t.Fatal("恢复原值后仍产生WPM净变化")
	}
	// 失败发生在全部候选完成后的策略封口，必须保作者、运行根和WPM零发布。
	state, body := d.State(), d.pathing.serialize()
	failure := errors.New("维护候选封口失败")
	policy := d.terrainPolicy
	d.terrainPolicy = func(TerrainIntent) error { return failure }
	_, err := d.PlanMaintenance(command(d, "维护页封口失败"), r21MaintenanceInput(d))
	d.terrainPolicy = policy
	if !errors.Is(err, failure) || d.State() != state || d.terrainRuntime.surface != stage || !bytes.Equal(d.pathing.serialize(), body) {
		t.Fatal("失败维护发布了部分候选", err)
	}
	change := r11Maintain(t, d)
	if !reflect.DeepEqual(change.Pathing, changes) || d.terrainRuntime.surface.PathingPending() || change.Terrain.AfterSurface() != d.terrainRuntime.surface {
		t.Fatal("实际维护遗漏寻路、改变净变化或终点身份")
	}
	r21CheckCells(t, d, want, true)
	if !bytes.Equal(d.pathing.diskBody()[16:], wantDisk) {
		t.Fatal("页候选改变保存内容或覆盖未改原图格")
	}
	dirty := 0
	for i, v := range wantDisk {
		if v != d.pathing.saved[i] {
			dirty++
		}
		if held[i/pathingPageCells][i%pathingPageCells] != before[i] {
			t.Fatal("提交维护写穿旧页", i)
		}
	}
	if d.pathing.diff != dirty {
		t.Fatal("页候选提交后Dirty计数错误", d.pathing.diff, dirty)
	}
}

func r21MaintenanceInput(d *Document) cliff.ScheduleInput {
	s := d.terrainRuntime.surface
	q := s.ScheduleInfo()
	return cliff.ScheduleInput{DocID: d.id, AuthorRevision: d.revision, BeforeOrder: q.Order, AfterOrder: q.Order + 1, Tick: q.Tick, BeforeSurfaceKey: s.Info().Key, BeforeScheduleKey: q.Key, CurrentPaletteKey: s.PaletteKey(), LayoutKey: s.Layout().Info().Key, Camera: r11AllCamera(d), Policy: cliff.SchedulePolicy{Key: cliff.Key{3}, BootstrapKey: q.BootstrapKey, EditorPathingEnabled: true, EvictInactiveEnabled: true}}
}

func TestR21MaintenancePathingSaveRecoveryHistoryAndBudget(t *testing.T) {
	seedDoc, seed, rules := r21HeightDocument(t, 17, 17, 7936)
	dir := testDirectory(t)
	bodyPath := filepath.Join(dir, "r21-body.mpq")
	a, e := mpq.Create(bodyPath, 64)
	if e != nil {
		t.Fatal(e)
	}
	d0 := r2WPM(64, 64, bytes.Repeat([]byte{17}, 4096))
	unknown := []byte{0x21, 0, 0xfe, 0xff, 0x3f, 0x80}
	for name, body := range map[string][]byte{"war3map.w3e": seedDoc.rawTerrain, "war3map.doo": seedDoc.rawDoodads, "war3map.wpm": d0, "opaque\\r21.bin": unknown} {
		if e = a.Upsert(name, body); e != nil {
			a.Close()
			t.Fatal(e)
		}
	}
	if e = a.Close(); e != nil {
		t.Fatal(e)
	}
	body, e := os.ReadFile(bodyPath)
	if e != nil {
		t.Fatal(e)
	}
	original := append(bytes.Repeat([]byte{0x21}, 512), body...)
	source := filepath.Join(dir, "r21-source.w3x")
	if e = os.WriteFile(source, original, 0600); e != nil {
		t.Fatal(e)
	}
	d, e := Open(source, testOptions(OpenOptions{DocumentID: "r21-save-live", WorkDir: filepath.Join(dir, "live"), BrushRules: seedDoc.brushRules, TerrainPolicy: func(TerrainIntent) error { return nil }}))
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	rules.DocID, rules.Revision = d.id, d.revision
	r2Bind(t, d, rules)
	r11BindDoc(t, d, 1)
	p0 := r21ScalarCells(seed, rules)
	r21CheckCells(t, d, p0, false)
	r11Maintain(t, d)
	r21CheckCells(t, d, p0, false)
	oldSurface := d.terrainRuntime.surface
	oldInfo := oldSurface.Info()
	heldPages := append([][]pathingCell(nil), d.pathing.pages...)
	held := make([][]pathingCell, len(heldPages))
	for i, p := range heldPages {
		held[i] = append([]pathingCell(nil), p...)
	}
	forward := applyOK(t, d, "r21-height", Edit{Height: []HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 1}}})
	if len(forward.Pathing) != 0 {
		t.Fatal("作者即时策略被M维修改变", forward.Pathing)
	}
	r21CheckCells(t, d, p0, false)
	nextSeed := seed
	nextSeed.Points = bytes.Clone(seed.Points)
	binary.LittleEndian.PutUint16(nextSeed.Points[(8*17+8)*7:], 7937)
	p1 := r21ScalarCells(nextSeed, rules)
	if reflect.DeepEqual(p0, p1) {
		t.Fatal("独立阈值源无判别")
	}
	state, root, points, cursor := d.State(), d.terrainRuntime.surface, r8Points(t, d), d.cursor
	rootInfo := root.Info()
	policy := d.terrainPolicy
	stop := errors.New("维护末政策受控拒绝")
	d.terrainPolicy = func(TerrainIntent) error { return stop }
	meta := command(d, "r21-M-retry")
	in := r21MaintenanceInput(d)
	if _, e = d.PlanMaintenance(meta, in); !errors.Is(e, stop) || d.State() != state || d.terrainRuntime.surface != root || d.cursor != cursor || !bytes.Equal(points, r8Points(t, d)) {
		t.Fatal("回调后政策失败半安装", e)
	}
	r21CheckCells(t, d, p0, false)
	d.terrainPolicy = policy
	m, e := d.PlanMaintenance(meta, in)
	if e != nil {
		t.Fatal("同命令失败后不能完整重试", e)
	}
	if m.Terrain == nil || m.DocID != state.DocID || m.Revision != state.Revision || m.Terrain.AfterSurface() != d.terrainRuntime.surface || m.Terrain.AfterBlight() != d.terrainRuntime.blight || m.Terrain.Info().BeforeSurfaceKey != rootInfo.Key || m.Terrain.Info().BeforeOrder != in.BeforeOrder || m.Terrain.Info().AfterOrder != in.AfterOrder || d.State().TerrainOrder != in.AfterOrder {
		t.Fatal("合法维护未完整发布同体终点")
	}
	if root.Info() != rootInfo || !bytes.Equal(points, r8Points(t, d)) || len(m.Terrain.SchedulePatch().PathingChunks) == 0 || d.cursor != cursor {
		t.Fatal("维护改写旧快照或作者历史，或遗漏实际寻路消费")
	}
	r21CheckCells(t, d, p1, true)
	for i, p := range heldPages {
		if !reflect.DeepEqual(p, held[i]) {
			t.Fatal("M写穿旧CP页", i)
		}
	}
	if oldSurface.Info() != oldInfo {
		t.Fatal("M写穿旧Surface CP")
	}
	for _, id := range m.Terrain.SchedulePatch().PathingChunks {
		c, e := d.terrainRuntime.surface.ScheduleChunk(id)
		if e != nil || c.ExecutedWPMKey == (cliff.Key{}) {
			t.Fatal("实际执行键未绑定同体根", id, e)
		}
	}
	// Undo只改作者/请求；真实M随后重算，不恢复旧WPM/计数快照。
	if _, e = d.Undo(command(d, "r21-undo")); e != nil {
		t.Fatal(e)
	}
	r21CheckCells(t, d, p1, true)
	r11Maintain(t, d)
	r21CheckCells(t, d, p0, true)
	if _, e = d.Redo(command(d, "r21-redo")); e != nil {
		t.Fatal(e)
	}
	r21CheckCells(t, d, p0, true)
	r11Maintain(t, d)
	r21CheckCells(t, d, p1, true)
	clean := r11Maintain(t, d)
	if len(clean.Terrain.SchedulePatch().PathingChunks) != 0 {
		t.Fatal("clean M伪造额外寻路")
	}
	r21CheckCells(t, d, p1, true)
	saved := filepath.Join(dir, "r21-saved.w3x")
	receipt, e := d.SaveAs(saved)
	if e != nil || !reflect.DeepEqual(receipt.WrittenMembers, []string{"war3map.w3e", "war3map.wpm"}) {
		t.Fatal("M后Save写集不符", receipt, e)
	}
	fresh, e := Open(saved, testOptions(OpenOptions{DocumentID: "r21-cold", WorkDir: filepath.Join(dir, "cold"), BrushRules: seedDoc.brushRules, TerrainPolicy: func(TerrainIntent) error { return nil }}))
	if e != nil {
		t.Fatal(e)
	}
	defer fresh.Close()
	rules.DocID, rules.Revision = fresh.id, fresh.revision
	r2Bind(t, fresh, rules)
	r11BindDoc(t, fresh, 1)
	r21CheckCells(t, fresh, p1, false)
	member, e := fresh.ReadOriginalMember("opaque\\r21.bin")
	if e != nil || !bytes.Equal(member, unknown) {
		t.Fatal("未知成员正文未完整保护", e)
	}
	member, e = fresh.ReadOriginalMember("war3map.wpm")
	if e != nil || len(member) != 4112 {
		t.Fatal("保存WPM成员坏", e)
	}
	// 按格增量：派生偏离打开基线p0的格写p1派生，其余格保留原WPM字节17。
	disk := func(c pathingCell) byte {
		return (r2ReferenceCell{layers: [4]byte{byte(c.layers), byte(c.layers >> 8), byte(c.layers >> 16), byte(c.layers >> 24)}}).disk(3)
	}
	kept, changed := 0, 0
	for i, c := range p1 {
		want := byte(17)
		if v := disk(c); v != disk(p0[i]) {
			want = v
			changed++
		} else {
			kept++
		}
		if member[16+i] != want {
			t.Fatal("保存selector3未按格增量", i)
		}
	}
	if kept == 0 || changed == 0 {
		t.Fatal("夹具未同时覆盖保留格与改动格", kept, changed)
	}
	if b, e := os.ReadFile(source); e != nil || !bytes.Equal(b, original) {
		t.Fatal("原包被改写", e)
	}
}

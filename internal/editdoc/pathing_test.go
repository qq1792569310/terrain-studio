package editdoc

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/doo"
)

func r2Entry(id [4]byte, x, y float32) doo.Entry {
	return doo.Entry{TypeID: id, Variation: 3, X: x, Y: y, ScaleX: 1, ScaleY: 1, ScaleZ: 1, Flags: 2, Life: 255, ItemTable: -1}
}

func TestR2PathingBindingAndColdInputOwnership(t *testing.T) {
	t.Run("未就绪拒写与正向高度保寻路", func(t *testing.T) {
		d, rules := r2Document(t, 9, 9, nil)
		if _, err := d.ReadPathing(1, [4]int{}); !errors.Is(err, ErrUnsupported) {
			t.Fatal("未绑定读取未失败关闭")
		}
		state := d.State()
		if _, err := d.Apply(command(d, "unbound-height"), Edit{Height: []HeightEdit{{[4]int{2, 2, 2, 2}, 1}}}); !errors.Is(err, ErrUnsupported) || d.State() != state {
			t.Fatal("未绑定高度仍发布")
		}
		r2Bind(t, d, rules)
		v := applyOK(t, d, "noop", Edit{Height: []HeightEdit{{[4]int{2, 2, 2, 2}, 0}}})
		if !v.Noop || d.State().PathingTouched {
			t.Fatal("Noop误物化WPM")
		}
		v = applyOK(t, d, "real", Edit{Height: []HeightEdit{{[4]int{2, 2, 2, 2}, 1}}})
		if v.Noop || d.State().PathingTouched || len(v.Pathing) != 0 {
			t.Fatal("正向高度应改变作者但不主动刷新寻路")
		}
	})
	t.Run("原WPM不是冷层残差", func(t *testing.T) {
		d, rules := r2Document(t, 9, 9, nil)
		original := r2WPM(32, 32, bytes.Repeat([]byte{0xee}, 32*32))
		d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": original}}
		r2Bind(t, d, rules)
		view, err := d.ReadPathing(1, [4]int{0, 0, 0, 0})
		if err != nil || view.Cells[0] != 0x40 || d.State().Dirty || d.State().PathingTouched || d.pathing.original[0] != 0xee || d.pathing.base[0] != 0x40 {
			t.Fatalf("冷建混入原WPM或未触发即dirty：%+v %v", view, err)
		}
		if raw, _ := d.ReadOriginalMember("war3map.wpm"); !bytes.Equal(raw, original) {
			t.Fatal("原WPM未独立保存")
		}
		if err := d.BindPathingRules(rules); !errors.Is(err, ErrRevisionConflict) {
			t.Fatal("同Doc重Bind会抹暖身份")
		}
	})
	t.Run("冷规则和图像值拥有", func(t *testing.T) {
		id := [4]byte{'Z', 'P', 'f', 'w'}
		d, rules := r2Document(t, 9, 9, []doo.Entry{r2Entry(id, -768, -1792)})
		rules.Placements[0].Alive = r2Solid(2, 3, 1, 0, 0)
		r2Bind(t, d, rules)
		before := d.pathing.serialize()
		rules.Ground[0].Walkable = 0
		rules.Placements[0].Alive.RGBA[0] = 0
		rules.Placements[0].Kind = "unknown"
		p, _ := d.Placement(Handle{0, 1})
		result := applyOK(t, d, "remove", Edit{Remove: []Handle{p.Handle}})
		if len(result.PlacementEvents) != 1 {
			t.Fatal("缺真实事件")
		}
		if _, err := d.Undo(command(d, "restore")); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(before, d.pathing.serialize()) {
			t.Fatal("调用方改冷输入污染Undo挂载")
		}
	})
	for _, kind := range []string{"missing-profile", "water", "ramp", "special-tail", "bad-image", "bad-sha", "bad-bounds", "stale-identity"} {
		t.Run(kind, func(t *testing.T) {
			entry := r2Entry([4]byte{'Z', 'P', 'f', 'w'}, -768, -1792)
			d, rules := r2Document(t, 9, 9, []doo.Entry{entry})
			switch kind {
			case "missing-profile":
				rules.Placements = nil
			case "water":
				d.point(0)[4] |= 64
			case "ramp":
				d.point(0)[4] |= 16
				d.brushRules = nil
			case "special-tail":
				d.dooSpecial = []byte{1, 2, 3}
			case "bad-image":
				rules.Placements[0].Alive = r2Solid(2, 2, 1, 0, 0)
				rules.Placements[0].Alive.RGBA = rules.Placements[0].Alive.RGBA[:3]
			case "bad-sha":
				rules.Placements[0].Alive = r2Solid(2, 2, 1, 0, 0)
				rules.Placements[0].Alive.SourceSHA256 = "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz"
			case "bad-bounds":
				rules.Bounds[0][0] = float32(math.NaN())
			case "stale-identity":
				rules.DocID = "old"
			}
			if err := d.BindPathingRules(rules); err == nil || d.pathing != nil || d.State().PathingReady {
				t.Fatalf("%s部分发布或未失败：%v", kind, err)
			}
		})
	}
	// 原特殊pathTex已证none不是未知；保原行身份但不造遮挡矩形。
	t.Run("特殊none仍保全量身份", func(t *testing.T) {
		d, rules := r2Document(t, 9, 9, nil)
		id := [4]byte{'N', 'O', 'N', 'E'}
		d.dooSpecial, _ = doo.BuildSpecial([]doo.SpecialDoodad{{TypeID: id, Variation: 4, X: 1, Y: 2}})
		rules.TerrainDoodads = []TerrainDoodadPathingRule{{TypeID: id, Variation: 4, X: 1, Y: 2}}
		r2Bind(t, d, rules)
		if len(d.pathing.rules.TerrainDoodads) != 1 || len(d.pathing.special) != 0 {
			t.Fatal("none丢行或伪造特殊域")
		}
	})
}

func TestR2PathingLocalCOWReadsAndFailure(t *testing.T) {
	d, rules := r2Document(t, 33, 33, nil)
	r2Bind(t, d, rules)
	old0, oldLast := d.pathing.pages[0], d.pathing.pages[len(d.pathing.pages)-1]
	old0Copy := append([]pathingCell(nil), old0...)
	view, err := d.ReadPathing(1, [4]int{0, 0, 63, 63})
	if err != nil || len(view.Cells) != 4096 {
		t.Fatal("闭矩形读取失败", err)
	}
	view.Cells[0] = 0xff
	if fresh, _ := d.ReadPathing(1, [4]int{0, 0, 0, 0}); fresh.Cells[0] != 0x40 {
		t.Fatal("查询借用live正文")
	}
	for _, rect := range [][4]int{{0, 0, 64, 63}, {-1, 0, 0, 0}, {1, 0, 0, 0}, {0, 0, 128, 0}} {
		if _, err := d.ReadPathing(1, rect); !errors.Is(err, ErrInvalidEdit) {
			t.Fatal("非法矩形未拒", rect, err)
		}
	}
	if _, err := d.ReadPathing(2, [4]int{}); !errors.Is(err, ErrRevisionConflict) {
		t.Fatal("旧CAS不拒")
	}
	r2BeginTexture(t, d, "local", 1, 1)
	stampOK(t, d, "local", 1, 1, 1)
	endOK(t, d, "local", 1, false)
	if &d.pathing.pages[0][0] == &old0[0] || &d.pathing.pages[len(d.pathing.pages)-1][0] != &oldLast[0] || !reflect.DeepEqual(old0, old0Copy) {
		t.Fatal("未局部COW或覆盖旧页")
	}
	before := d.State()
	body := d.pathing.serialize()
	pages := append([][]pathingCell(nil), d.pathing.pages...)
	d.historyLimit = 1
	if _, err := d.Apply(command(d, "budget"), Edit{Height: []HeightEdit{{[4]int{4, 4, 4, 4}, 1}}}); !errors.Is(err, ErrHistoryBudget) {
		t.Fatal("预算未失败", err)
	}
	if d.State() != before || !bytes.Equal(body, d.pathing.serialize()) {
		t.Fatal("失败改变暖状态")
	}
	for i := range pages {
		if &pages[i][0] != &d.pathing.pages[i][0] {
			t.Fatal("失败发布页")
		}
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := d.ReadPathing(d.revision, [4]int{}); !errors.Is(err, ErrClosed) {
		t.Fatal("关闭后仍借页")
	}
}

func TestR2FootprintRotationQuantizationAndLayerScope(t *testing.T) {
	d, rules := r2Document(t, 17, 17, nil)
	pixels := make([]byte, 6*4)
	for i, bits := range []byte{1, 2, 4, 3, 5, 6} {
		if bits&1 != 0 {
			pixels[i*4] = 1
		}
		if bits&2 != 0 {
			pixels[i*4+1] = 1
		}
		if bits&4 != 0 {
			pixels[i*4+2] = 1
		}
	}
	image := r2Image(2, 3, pixels)
	rules.Placements[0].Alive = image
	r2Bind(t, d, rules)
	positions := [][3]float32{{-768, -1792, 3}, {-1025, -2049, 0}}
	want := [][]byte{{0x31, 4, 0x35, 2, 0x33, 6}, {2, 0x31, 0x33, 4, 6, 0x35}, {6, 0x33, 2, 0x35, 4, 0x31}, {0x35, 6, 4, 0x33, 0x31, 2}}
	for q := 0; q < 4; q++ {
		for _, position := range positions {
			v := Placement{TypeID: rules.Placements[0].TypeID, Variation: 3, Position: position, Angle: float32(float64(math.Float32frombits(0x3c8efa36)) * 90 * float64(q)), Scale: [3]float32{17, -2, 0}}
			v.RuntimeAngle = v.Angle
			f, err := planFootprint(d, v, rules.Placements[0])
			if err != nil {
				t.Fatal(err)
			}
			if f.turn != q {
				t.Fatal("四向量化不同", q, f.turn)
			}
			var got []byte
			for y := 0; y < f.h; y++ {
				for x := 0; x < f.w; x++ {
					got = append(got, f.flags(x, y))
				}
			}
			if !bytes.Equal(got, want[q]) {
				t.Fatalf("q=%d got=%x want=%x", q, got, want[q])
			}
			if position[0] == -1025 {
				// 负分数向零截断；不能用floor把x=-0.53125变为-1。
				if q%2 == 0 && f.x != -1 || q%2 == 1 && f.x != 0 {
					t.Fatalf("负边缘/偶中心不符：q=%d x=%d", q, f.x)
				}
			}
		}
	}
	// 同贴图普通doodad进2，destructible进4；walkable额外2的40抑制ground。
	for _, kind := range []string{"doodad", "destructible"} {
		t.Run(kind, func(t *testing.T) {
			d, rules := r2Document(t, 9, 9, nil)
			rules.Placements[0].Kind = kind
			rules.Placements[0].Alive = r2Solid(1, 1, 1, 1, 1)
			rules.Placements[0].Walkable = kind == "destructible"
			r2Bind(t, d, rules)
			result := applyOK(t, d, "add", Edit{Add: []PlacementSpec{simplePlacement(-768, -1792)}})
			c := d.pathing.cell(7*d.pathing.width + 7)
			if kind == "doodad" {
				if byte(c.layers>>8) != 0x37 || byte(c.layers>>16) != 0 {
					t.Fatal("doodad层不同")
				}
			} else {
				if byte(c.layers>>8) != 0x40 || byte(c.layers>>16) != 0x37 || pathingDisk(c.layers, 3) != 0 {
					t.Fatal("walkable/Save3层不同")
				}
			}
			if _, err := d.Undo(command(d, "undo")); err != nil {
				t.Fatal(err)
			}
			if _, err := d.Redo(command(d, "redo")); err != nil {
				t.Fatal(err)
			}
			if got, _ := d.Placement(result.Added[0].Handle); got.Handle != result.Added[0].Handle {
				t.Fatal("Redo句柄丢失")
			}
		})
	}
	t.Run("死态只选death图或none", func(t *testing.T) {
		for _, hasDead := range []bool{false, true} {
			d, rules := r2Document(t, 9, 9, nil)
			rules.Placements[0].Kind = "destructible"
			rules.Placements[0].Alive = r2Solid(1, 1, 1, 0, 0)
			if hasDead {
				rules.Placements[0].Dead = r2Solid(1, 1, 0, 1, 0)
			}
			r2Bind(t, d, rules)
			dead := simplePlacement(-768, -1792)
			dead.Life = 0
			applyOK(t, d, "dead", Edit{Add: []PlacementSpec{dead}})
			want := byte(0)
			if hasDead {
				want = 2
			}
			if got := byte(d.pathing.cell(7*32+7).layers >> 16); got != want {
				t.Fatal("死态错用alive图", hasDead, got)
			}
			if d.State().PathingTouched != hasDead {
				t.Fatal("none被当作未知或伪挂载")
			}
		}
	})
}

func TestR2FootprintOrderedHistoryAndSticky31(t *testing.T) {
	id := [4]byte{'Z', 'P', 'f', 'w'}
	t.Run("事件原向与逆向", func(t *testing.T) {
		d, rules := r2Document(t, 17, 17, []doo.Entry{r2Entry(id, -768, -1792), r2Entry(id, -640, -1664)})
		rules.Placements[0].Alive = r2Solid(2, 2, 1, 0, 0)
		r2Bind(t, d, rules)
		p, _ := d.Placement(Handle{1, 1})
		position := p.Position
		position[0] += 32
		v := applyOK(t, d, "mixed", Edit{Remove: []Handle{{0, 1}}, Add: []PlacementSpec{simplePlacement(-512, -1536)}, Update: []PlacementTransform{{Handle: p.Handle, Position: position, Angle: p.Angle, Scale: p.Scale}}})
		want := []PlacementEvent{{PlacementEventRemove, Handle{0, 1}}, {PlacementEventAdd, v.Added[0].Handle}, {PlacementEventUpdate, p.Handle}}
		if !reflect.DeepEqual(v.PlacementEvents, want) {
			t.Fatalf("原向顺序=%+v", v.PlacementEvents)
		}
		undo, err := d.Undo(command(d, "undo"))
		if err != nil {
			t.Fatal(err)
		}
		wantUndo := []PlacementEvent{{PlacementEventUpdate, p.Handle}, {PlacementEventRemove, v.Added[0].Handle}, {PlacementEventAdd, Handle{0, 1}}}
		if !reflect.DeepEqual(undo.PlacementEvents, wantUndo) {
			t.Fatal("Undo没有逆序反操作")
		}
		redo, err := d.Redo(command(d, "redo"))
		if err != nil || !reflect.DeepEqual(redo.PlacementEvents, want) {
			t.Fatal("Redo没有原序")
		}
		v.PlacementEvents[0].Kind = 99
		v.Pathing = nil
		if _, err := d.Undo(command(d, "undo-owned")); err != nil {
			t.Fatal("调用方改delta影响历史", err)
		}
	})
	t.Run("饱和保持与冷重开差异", func(t *testing.T) {
		d, rules := r2Document(t, 9, 9, nil)
		rules.Placements[0].Alive = r2Solid(1, 1, 1, 0, 0)
		r2Bind(t, d, rules)
		add := make([]PlacementSpec, 32)
		for i := range add {
			add[i] = simplePlacement(-768, -1792)
		}
		v := applyOK(t, d, "overlap", Edit{Add: add})
		index := 7*32 + 7
		if d.pathing.cell(index).counts[0]&31 != 31 {
			t.Fatal("没到sticky31")
		}
		if _, err := d.Undo(command(d, "undo-all")); err != nil {
			t.Fatal(err)
		}
		if d.aliveCount != 0 || d.pathing.cell(index).counts[0]&31 != 31 || !d.State().DerivedDirty || !d.State().PathingTouched || !d.State().Dirty {
			t.Fatal("作者净Undo错误恢复计数快照/丢派生dirty")
		}
		cold, err := d.buildPathingState(rules)
		if err != nil {
			t.Fatal(err)
		}
		if cold.cell(index).counts[0] != 0 || cold.cell(index).layers == d.pathing.cell(index).layers {
			t.Fatal("冷暖差异没有保留")
		}
		if _, err := d.Redo(command(d, "redo-all")); err != nil {
			t.Fatal(err)
		}
		if got, _ := d.Placement(v.Added[0].Handle); got.Handle != v.Added[0].Handle {
			t.Fatal("Redo重挂身份不同")
		}
	})
	t.Run("scale不拆挂而位置含Z拆挂", func(t *testing.T) {
		// R95起flags&4==0的Z由地面派生；显式改Z须用固定Z对象。
		fixed := r2Entry(id, -768, -1792)
		fixed.Flags = 6
		d, rules := r2Document(t, 9, 9, []doo.Entry{fixed})
		rules.Placements[0].Alive = r2Solid(1, 1, 1, 0, 0)
		r2Bind(t, d, rules)
		p, _ := d.Placement(Handle{0, 1})
		old := d.pathing.pages[0]
		v := applyOK(t, d, "scale", Edit{Update: []PlacementTransform{{Handle: p.Handle, Position: p.Position, Angle: p.Angle, Scale: [3]float32{2, 3, 4}}}})
		if len(v.Pathing) != 0 || d.State().PathingTouched || &old[0] != &d.pathing.pages[0][0] {
			t.Fatal("scale错误拆挂")
		}
		p = v.Updated[0].After
		position := p.Position
		position[2] += 1
		v = applyOK(t, d, "z", Edit{Update: []PlacementTransform{{Handle: p.Handle, Position: position, Angle: p.Angle, Scale: p.Scale}}})
		if len(v.Pathing) != 0 || !d.State().PathingTouched {
			t.Fatal("Z应拆挂但磁盘最终可相同")
		}
	})
}

func TestR2FootprintAuthorAndRuntimeAngles(t *testing.T) {
	for _, withImage := range []bool{false, true} {
		t.Run(map[bool]string{false: "仅主模型", true: "主模型和footprint"}[withImage], func(t *testing.T) {
			entry := r2Entry([4]byte{'Z', 'P', 'f', 'w'}, -768, -1792)
			entry.Angle = 1
			d, rules := r2Document(t, 17, 17, []doo.Entry{entry})
			if withImage {
				pixels := make([]byte, 2*3*4)
				pixels[0] = 255
				rules.Placements[0].Alive = r2Image(2, 3, pixels)
			}
			r2Bind(t, d, rules)
			old, _ := d.Placement(Handle{0, 1})
			degree := math.Float32frombits(0x3c8efa36)
			if old.Angle != 1 || math.Float32bits(old.RuntimeAngle) != math.Float32bits(degree) {
				t.Fatal("冷值未分离或重复转度", old)
			}
			checkViews := func(want Placement) {
				t.Helper()
				p, ok := d.Placement(want.Handle)
				if !ok || !sameRuntimePlacement(p, want) {
					t.Fatal("单对象观察丢运行姿态")
				}
				seed, _ := d.InitialScene()
				found := false
				for _, p := range seed.Placements {
					if p.Handle == want.Handle {
						found = sameRuntimePlacement(p, want)
					}
				}
				if !found {
					t.Fatal("冷恢复seed重转角或丢姿态")
				}
				rows := d.QueryPlacements([4]float32{-2048, -4096, 2048, 0})
				found = false
				for _, p := range rows {
					if p.Handle == want.Handle {
						found = sameRuntimePlacement(p, want)
					}
				}
				if !found {
					t.Fatal("桶查询丢运行姿态")
				}
			}
			checkViews(old)
			position := old.Position
			position[0] += 32
			move := applyOK(t, d, "move", Edit{Update: []PlacementTransform{{Handle: old.Handle, Position: position, Angle: old.Angle, Scale: old.Scale}}})
			moved := move.Updated[0].After
			if moved.RuntimeAngle != degree || moved.Angle != old.Angle {
				t.Fatal("位置更新把冷角当热角")
			}
			checkViews(moved)
			scale := applyOK(t, d, "scale", Edit{Update: []PlacementTransform{{Handle: old.Handle, Position: position, Angle: old.Angle, Scale: [3]float32{2, 3, 4}}}})
			scaled := scale.Updated[0].After
			if scaled.RuntimeAngle != degree || len(scale.Pathing) != 0 {
				t.Fatal("仅缩放错误改角或footprint")
			}
			if _, err := d.Undo(command(d, "undo-scale")); err != nil {
				t.Fatal(err)
			}
			if _, err := d.Undo(command(d, "undo-move")); err != nil {
				t.Fatal(err)
			}
			checkViews(old)
			if d.originalUpdated != 0 {
				t.Fatal("回原作者字段仍判DOO改动")
			}
			// 同raw热赋角必须实际更新；未显式赋角则是Noop。
			noop := applyOK(t, d, "same-noop", Edit{Update: []PlacementTransform{{Handle: old.Handle, Position: old.Position, Angle: old.Angle, Scale: old.Scale}}})
			if !noop.Noop {
				t.Fatal("同作者字段未保持运行姿态")
			}
			meta := command(d, "hot-same-raw")
			update := PlacementTransform{Handle: old.Handle, Position: old.Position, Angle: 1, Scale: old.Scale, SetAngle: true}
			rotated, err := d.Apply(meta, Edit{Update: []PlacementTransform{update}})
			if err != nil || rotated.Noop || len(rotated.Updated) != 1 {
				t.Fatal("显式同raw热赋被吞", err)
			}
			hot := rotated.Updated[0].After
			if hot.RuntimeAngle != 1 || hot.Angle != old.Angle || !samePlacement(old, hot) || sameRuntimePlacement(old, hot) {
				t.Fatal("作者/运行equality混淆")
			}
			checkViews(hot)
			data, err := d.serialize()
			if err != nil || data.writes["war3map.doo"] != nil || !bytes.Equal(data.expected["war3map.doo"], d.rawDoodads) {
				t.Fatal("runtime-only错误改原DOO字节")
			}
			if withImage && len(rotated.Pathing) == 0 {
				t.Fatal("运行旋转未更新真实footprint")
			}
			update.SetAngle = false
			if _, err := d.Apply(meta, Edit{Update: []PlacementTransform{update}}); !errors.Is(err, ErrCommandConflict) {
				t.Fatal("重试指纹遗漏SetAngle")
			}
			if _, err := d.Undo(command(d, "undo-angle")); err != nil {
				t.Fatal(err)
			}
			checkViews(old)
			if _, err := d.Redo(command(d, "redo-angle")); err != nil {
				t.Fatal(err)
			}
			checkViews(hot)
			applyOK(t, d, "delete", Edit{Remove: []Handle{hot.Handle}})
			if _, err := d.Undo(command(d, "undo-delete")); err != nil {
				t.Fatal(err)
			}
			checkViews(hot)
		})
	}
	t.Run("热Add与槽代次", func(t *testing.T) {
		d, rules := r2Document(t, 9, 9, nil)
		r2Bind(t, d, rules)
		spec := simplePlacement(-768, -1792)
		spec.Angle = 1
		first := applyOK(t, d, "first", Edit{Add: []PlacementSpec{spec}}).Added[0]
		if first.RuntimeAngle != 1 {
			t.Fatal("热Add错误进行旧文件转度")
		}
		if _, err := d.Undo(command(d, "undo-first")); err != nil {
			t.Fatal(err)
		}
		applyOK(t, d, "branch", Edit{Add: []PlacementSpec{spec}})
		second := applyOK(t, d, "reuse", Edit{Add: []PlacementSpec{spec}}).Added[0]
		if second.Handle.Slot != first.Handle.Slot || second.Handle.Generation <= first.Handle.Generation || second.RuntimeAngle != 1 {
			t.Fatal("重用槽误借旧代运行姿态")
		}
		if _, ok := d.Placement(first.Handle); ok {
			t.Fatal("旧generation重新冒活")
		}
	})
}

package editdoc

import (
	"bytes"
	"fmt"
	"reflect"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
)

func r25Begin(t testing.TB, d *Document, id string, b CompositeBrush, size uint8) BrushBegin {
	t.Helper()
	v := BrushBegin{StrokeID: id, Tool: BrushComposite, RulesID: d.brushRules.ID, Size: size, Shape: BrushSquare, Composite: &b}
	if b.Material.Kind == RampGround {
		var e error
		v.MaterialGrant, e = d.terrainRuntime.materials.Grant(d.id, d.terrainRuntime.surface.PaletteKey(), *b.Material.GroundID)
		if e != nil {
			t.Fatal(e)
		}
	}
	if _, e := d.BeginBrush(command(d, id+"-begin"), v); e != nil {
		t.Fatal(e)
	}
	return v
}
func r25Nothing(kind RampMaterialKind) CompositeBrush {
	return CompositeBrush{Structure: CompositeStructure{Kind: CompositeNone}, Material: RampMaterial{Kind: kind}}
}
func r25World(d *Document, x, y int) [2]float64 {
	w := pointWorld(d, x, y)
	w[0] += 64
	w[1] += 64
	return w
}
func r25Stamp(t testing.TB, d *Document, id string, seq uint64, world [2]float64, shift bool) BrushReceipt {
	t.Helper()
	return r11Stamp(t, d, id, seq, world, shift)
}

func r25IndependentFlatPoints() (out [289][7]byte) {
	for n := range out {
		out[n] = [7]byte{0, 32, 0, 32, 0, 7, 2}
	}
	return out
}

// 有限输入固定MinHeight=-1024/MaxSlope85、Size2/square/shallow、第二地材/variation11、raise。
// 水点raw下界为-64，故四个边点-0.25确在松弛界内，不能被默认MinHeight=-128抹平。
// want只读字面输入；不借生产作者、量化或CRT核。原X外Y内主点及nx外ny内八邻共81词。
func r25IndependentFive(before [289][7]byte, seed uint32, cx, cy int, raw uint16) (out [5][289][7]byte, state uint32) {
	body := before
	for x := cx - 1; x <= cx+1; x++ {
		for y := cy - 1; y <= cy+1; y++ {
			p := &body[y*17+x]
			p[2], p[3] = byte(raw), byte(raw>>8)
			p[4] |= 0x40
		}
	}
	out[0] = body
	// Water内部plateau的Size4触及7×7，首锚raw不从阶段结果回填。
	for x := cx - 3; x <= cx+3; x++ {
		for y := cy - 3; y <= cy+3; y++ {
			p := &body[y*17+x]
			p[0], p[1] = byte(raw), byte(raw>>8)
		}
	}
	out[1] = body
	state = seed
	writeVariation := func(x, y int) {
		state = state*214013 + 2531011
		word := state >> 16 & 0x7fff
		p := &body[y*17+x]
		p[5] = p[5]&31 | byte(word%3)<<5
	}
	for x := cx - 1; x <= cx+1; x++ {
		for y := cy - 1; y <= cy+1; y++ {
			body[y*17+x][6] = 1
			writeVariation(x, y)
			for nx := x - 1; nx <= x+1; nx++ {
				for ny := y - 1; ny <= y+1; ny++ {
					if nx != x || ny != y {
						writeVariation(nx, ny)
					}
				}
			}
		}
	}
	// 干邻点的真实repair也保存水raw，但不凭近水就置WaterFlag或抬层。
	for x := cx - 2; x <= cx+2; x++ {
		for y := cy - 2; y <= cy+2; y++ {
			p := &body[y*17+x]
			p[2], p[3] = byte(raw), byte(raw>>8)
		}
	}
	out[2] = body
	for x := cx - 1; x <= cx+1; x++ {
		for y := cy - 1; y <= cy+1; y++ {
			p := &body[y*17+x]
			p[4] = p[4]&0xf0 | 1
			p[5] = p[5]&0xe0 | 11
		}
	}
	out[3] = body
	// f32 pi使四个distance1点的cos略负，ftol后raw减1；中心12.8量化为51。
	for _, v := range [5][3]int{{cx, cy, 51}, {cx - 1, cy, -1}, {cx + 1, cy, -1}, {cx, cy - 1, -1}, {cx, cy + 1, -1}} {
		p := &body[v[1]*17+v[0]]
		n := uint16(int(raw) + v[2])
		p[0], p[1] = byte(n), byte(n>>8)
	}
	out[4] = body
	return out, state
}

func r25AssertIndependentPoints(t testing.TB, label string, got *water.NativePointView, want [289][7]byte) {
	t.Helper()
	if got == nil {
		t.Fatal(label, "实际Native根缺失")
	}
	for n, expected := range want {
		actual, e := got.AuthorPoint(uint32(n))
		if e != nil || actual != expected {
			t.Fatalf("%s独立完整7B slot%d got=%v want=%v err=%v", label, n, actual, expected, e)
		}
	}
}

// Begin持住进程锁，reflect只读这次借用的完整DWORD；所有返回/失败均Abort解锁，不抽词。
func r25ActualRandomState(t testing.TB, d *Document) uint32 {
	t.Helper()
	tx, e := d.random.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Abort()
	v := reflect.ValueOf(tx).Elem().FieldByName("state")
	if !v.IsValid() || v.Kind() != reflect.Uint32 {
		t.Fatal("CRT实际状态字段合同改变")
	}
	return uint32(v.Uint())
}

func r25AssertIndependentFive(t testing.TB, p *TerrainPlan, want [5][289][7]byte, base uint64) {
	t.Helper()
	if p == nil || p.StageCount() != 5 || p.Info().RandomDraws != 81 {
		t.Fatal("五真实叶或实际81抽词不符", p)
	}
	i, ok := p.CompositeInfo()
	if !ok || i.ProgramStepCount != 3 || i.ActualStageCount != 5 {
		t.Fatal(i)
	}
	sources := [5]TerrainCompositeSource{TerrainCompositeWaterWrite, TerrainCompositeWaterPlateau, TerrainCompositeWaterCliffFlatten, TerrainCompositeGround, TerrainCompositeHeight}
	intervals := [5][2]uint64{{0, 0}, {0, 0}, {0, 81}, {81, 81}, {81, 81}}
	for n, source := range sources {
		s, e := p.CompositeStageInfo(n)
		if e != nil || s.Source != source || s.BaseRevision != base || s.Revision != base+1 || s.DrawStart != intervals[n][0] || s.DrawEnd != intervals[n][1] {
			t.Fatal("真实叶/共同版本/CRT消费区间不符", n, s, e)
		}
		if n > 0 {
			prev, _ := p.CompositeStageInfo(n - 1)
			if prev.AfterNativeKey != s.BeforeNativeKey || prev.AfterOrder != s.BeforeOrder {
				t.Fatal("未使用真实前缀", n)
			}
		}
		leaf, e := p.Stage(n)
		if e != nil {
			t.Fatal(e)
		}
		r25AssertIndependentPoints(t, fmt.Sprintf("叶%d", n), leaf.NativeAfter(), want[n])
	}
	r25AssertIndependentPoints(t, "外层尾", p.NativeAfter(), want[4])
}

func TestR25CompositeDispatchPrefixAnchorsAndRandomReference(t *testing.T) {
	for _, seed := range []uint32{1, 0x12345678} {
		t.Run(fmt.Sprintf("固定seed-%08x", seed), func(t *testing.T) {
			d := waterDoc(t, -1024)
			d.random = r8Process(t, seed)
			initial := r25IndependentFlatPoints()
			r25AssertIndependentPoints(t, "字面冷输入", d.nativePoints, initial)
			id, ground, variation := [4]byte{'C', 'L', 'd', 'i'}, [4]byte{'T', '1', '1', '1'}, int32(11)
			b := CompositeBrush{Structure: CompositeStructure{Kind: CompositeShallow, CliffID: &id}, Material: RampMaterial{Kind: RampGround, GroundID: &ground, Variation: &variation}, Height: &CompositeHeight{Tool: BrushRaise}}
			r25Begin(t, d, "five", b, 2)
			want, state := r25IndependentFive(initial, seed, 8, 8, 8192)
			v := r25Stamp(t, d, "five", 1, pointWorld(d, 8, 8), false)
			r25AssertIndependentFive(t, v.Change.Terrain, want, 1)
			if actual := r25ActualRandomState(t, d); actual != state {
				t.Fatalf("独立81词末DWORD got=%08x want=%08x", actual, state)
			}
			if a := d.stroke.waterAnchor; a.ground != 0 || a.water != 0 || a.layer != 1 || d.stroke.compositeHeightAnchor != 0 {
				t.Fatal("实际Water/Height首锚不是字面冷点0/0/layer1", a, d.stroke.compositeHeightAnchor)
			}
			endOK(t, d, "five", 1, false)
		})
	}
	t.Run("Water首锚跨笔保持且不采后点64", func(t *testing.T) {
		d := waterDoc(t, -1024)
		applyOK(t, d, "anchor-input", Edit{Height: []HeightEdit{{Rect: [4]int{4, 8, 4, 8}, DeltaRaw: 64}, {Rect: [4]int{12, 8, 12, 8}, DeltaRaw: 256}}})
		body := r25IndependentFlatPoints()
		body[8*17+4][0], body[8*17+4][1] = 64, 32
		body[8*17+12][0], body[8*17+12][1] = 0, 33
		r25AssertIndependentPoints(t, "字面16/64输入", d.nativePoints, body)
		state := uint32(0x13579bdf)
		d.random = r8Process(t, state)
		id, ground, variation := [4]byte{'C', 'L', 'd', 'i'}, [4]byte{'T', '1', '1', '1'}, int32(11)
		b := CompositeBrush{Structure: CompositeStructure{Kind: CompositeShallow, CliffID: &id}, Material: RampMaterial{Kind: RampGround, GroundID: &ground, Variation: &variation}, Height: &CompositeHeight{Tool: BrushRaise}}
		r25Begin(t, d, "sticky-water", b, 2)
		for n, x := range []int{4, 12} {
			base := d.revision
			want, next := r25IndependentFive(body, state, x, 8, 8256)
			v := r25Stamp(t, d, "sticky-water", uint64(n+1), pointWorld(d, x, 8), false)
			r25AssertIndependentFive(t, v.Change.Terrain, want, base)
			if a := d.stroke.waterAnchor; a.ground != 16 || a.water != 16 || a.layer != 1 || d.stroke.compositeHeightAnchor != 16 {
				t.Fatal("实际首锚重采或混用", a, d.stroke.compositeHeightAnchor)
			}
			if actual := r25ActualRandomState(t, d); actual != next {
				t.Fatalf("第%d笔CRT末态 got=%08x want=%08x", n+1, actual, next)
			}
			body, state = want[4], next
		}
		endOK(t, d, "sticky-water", 2, false)
	})
	t.Run("Height首锚同值首笔16随后覆盖64", func(t *testing.T) {
		d := waterDoc(t)
		applyOK(t, d, "height-anchor-input", Edit{Height: []HeightEdit{{Rect: [4]int{4, 8, 4, 8}, DeltaRaw: 64}, {Rect: [4]int{12, 8, 12, 8}, DeltaRaw: 256}}})
		body := r25IndependentFlatPoints()
		body[8*17+4][0], body[8*17+4][1] = 64, 32
		body[8*17+12][0], body[8*17+12][1] = 0, 33
		r25AssertIndependentPoints(t, "Height字面输入", d.nativePoints, body)
		const seed = uint32(0x2468ace0)
		d.random = r8Process(t, seed)
		r25Begin(t, d, "sticky-height", CompositeBrush{Structure: CompositeStructure{Kind: CompositeNone}, Material: RampMaterial{Kind: RampKeep}, Height: &CompositeHeight{Tool: BrushPlateau}}, 1)
		first := r25Stamp(t, d, "sticky-height", 1, pointWorld(d, 4, 8), false)
		if !first.Change.Noop || first.Change.Terrain != nil || d.stroke.compositeHeightAnchor != 16 {
			t.Fatal("同值首笔不应造叶，但必须捕获16首锚", d.stroke.compositeHeightAnchor)
		}
		second := r25Stamp(t, d, "sticky-height", 2, pointWorld(d, 12, 8), false)
		body[8*17+12][0], body[8*17+12][1] = 64, 32
		r25AssertIndependentPoints(t, "Height第二笔独立16", d.nativePoints, body)
		if second.Change.Noop || second.Change.Terrain == nil || second.Change.Terrain.StageCount() != 1 || second.Change.Terrain.Info().RandomDraws != 0 || d.stroke.compositeHeightAnchor != 16 || r25ActualRandomState(t, d) != seed {
			t.Fatal("Height重采后点、造额外叶或消费CRT")
		}
		endOK(t, d, "sticky-height", 2, false)
	})
	// CPU核对可见的逐叶结果、消费区间和末DWORD；未暴露的中间词不冒逐词观测。
	// HTTP只有事前候选筛选，与本固定seed内部数值证明分域。
	// 无效ramp仍继续独立尾高度，外层材质不会再执行。
	d2 := waterDoc(t)
	r25Begin(t, d2, "skip-ramp", CompositeBrush{Structure: CompositeStructure{Kind: CompositeRamp}, Material: RampMaterial{Kind: RampNothing}, Height: &CompositeHeight{Tool: BrushRaise}}, 1)
	r := r25Stamp(t, d2, "skip-ramp", 1, pointWorld(d2, 8, 8), false)
	if r.Change.Terrain == nil || r.Change.Terrain.StageCount() != 1 {
		t.Fatal("无效ramp制造Stage或吞尾高度")
	}
	s0, _ := r.Change.Terrain.CompositeStageInfo(0)
	if s0.Source != TerrainCompositeHeight {
		t.Fatal(s0)
	}
}

func TestR25CompositeOrdinaryPseudoMarkerAndTouchedReference(t *testing.T) {
	for _, tc := range []struct {
		kind      RampMaterialKind
		shift, on bool
	}{{RampNothing, false, true}, {RampNothing, true, false}, {RampUnnothing, false, false}, {RampUnnothing, true, true}} {
		t.Run(string(tc.kind)+map[bool]string{false: "正向", true: "Shift"}[tc.shift], func(t *testing.T) {
			d := waterDoc(t)
			before, _ := d.ReadTerrain(d.revision, [4]int{0, 0, 16, 16})
			r25Begin(t, d, "pseudo", r25Nothing(tc.kind), 1)
			v := r25Stamp(t, d, "pseudo", 1, r25World(d, 8, 8), tc.shift)
			after, _ := d.ReadTerrain(d.revision, [4]int{0, 0, 16, 16})
			want := append([][7]byte(nil), before.Points...)
			if tc.on {
				want[8*17+8][4] |= 0x80
			} else {
				want[8*17+8][4] &^= 0x80
			}
			for n := range want {
				if after.Points[n] != want[n] {
					t.Fatal("独立完整7B期望不符", n, after.Points[n], want[n])
				}
			}
			p := v.Change.Terrain
			if p == nil || p.StageCount() != 1 {
				t.Fatal("同值触及丢真实Stage")
			}
			m, ok := p.MarkerTraceInfo()
			if !ok || m.GridWidth != 64 || m.RowStrideBytes != 64 || m.RefreshCount == 0 {
				t.Fatal("真实chunk marker调用缺失", m)
			}
			if e := p.ValidateMarkerTraceSeal(); e != nil {
				t.Fatal(e)
			}
			if !tc.on && !v.Change.Noop {
				t.Fatal("同值调用错误增加作者版本")
			}
			endOK(t, d, "pseudo", 1, false)
			if !tc.on && len(d.history) != 0 {
				t.Fatal("同值marker/P调用造空history")
			}
			var old, newBytes bytes.Buffer
			for n := range before.Points {
				old.Write(before.Points[n][:])
				newBytes.Write(after.Points[n][:])
			}
			if tc.on && bytes.Equal(old.Bytes(), newBytes.Bytes()) {
				t.Fatal("作者位未落地")
			}
		})
	}
	t.Run("Native-bit0排除不造Stage", func(t *testing.T) {
		template := waterDoc(t)
		d, e := newFromMembers(template.rawTerrain, template.rawDoodads, true, OpenOptions{DocumentID: "R25位0参考", BrushRules: template.brushRules, Random: r8Process(t, 1), TerrainPolicy: func(TerrainIntent) error { return nil }})
		if e != nil {
			t.Fatal(e)
		}
		defer d.Close()
		before, e := template.nativePoints.Record(8*17 + 8)
		if e != nil {
			t.Fatal(e)
		}
		after := before
		after.Words[3] |= 1
		patch, e := template.nativePoints.Apply([]water.NativePointWrite{{SourceSlot: 8*17 + 8, TargetSlot: 8*17 + 8, Before: before, After: after}}, template.nativeLimits())
		if e != nil {
			t.Fatal(e)
		}
		if e = d.BindNativePoints(d.id, d.revision, patch.Next); e != nil {
			t.Fatal(e)
		}
		path := template.pathing.rules
		path.DocID = d.id
		path.Revision = d.revision
		if e = d.BindPathingRules(path); e != nil {
			t.Fatal(e)
		}
		r14BindWaterDoc(t, d, 3)
		r25Begin(t, d, "excluded", r25Nothing(RampNothing), 1)
		r := r25Stamp(t, d, "excluded", 1, r25World(d, 8, 8), false)
		if !r.Change.Noop || r.Change.Terrain != nil || len(r.Change.Points) != 0 {
			t.Fatal("未执行目标产生伪Stage或作者")
		}
	})
}

package render

import (
	"bytes"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func r25MarkerNative(t *testing.T, w, h uint32, marked map[[2]uint32]uint32) *water.NativePointView {
	t.Helper()
	points := make([][7]byte, (w+1)*(h+1))
	for i := range points {
		points[i] = [7]byte{0, 32, 0, 32, 0, 7, 2}
	}
	native, err := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: [32]byte{25, 1}, Width: w + 1, Height: h + 1, GroundCount: 1, CenterX: -1024, CenterY: -1024, DiskPoints: points, Limits: water.NativePointLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24}})
	if err != nil {
		t.Fatal(err)
	}
	var writes []water.NativePointWrite
	for at, bits := range marked {
		slot := at[1]*(w+1) + at[0]
		before, err := native.Record(slot)
		if err != nil {
			t.Fatal(err)
		}
		after := before
		after.Words[3] = after.Words[3]&^0xc0 | bits&0xc0
		after.KnownMask[3] |= 0xc0
		writes = append(writes, water.NativePointWrite{SourceSlot: slot, TargetSlot: slot, Before: before, After: after, DirtyMask: 0x8000})
	}
	patch, err := native.Apply(writes, water.NativePointLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24})
	if err != nil {
		t.Fatal(err)
	}
	return patch.Next
}

func r25MarkerRect(set [4]uint32, native *water.NativePointView) editdoc.TerrainMarkerRefresh {
	r := editdoc.TerrainMarkerRefresh{SetSourceCellRect: set, ReadNativeKey: native.Info().Key, Source: editdoc.TerrainMarkerNothingImmediate}
	if int64(set[0])*4+3 < int64(set[2])*4-3 && int64(set[1])*4+3 < int64(set[3])*4-3 {
		r.ClearRawRect = [4]uint32{4*set[0] + 3, 4*set[1] + 3, 4*set[2] - 3, 4*set[3] - 3}
	}
	return r
}

// 测试保留原 Native 的逐点读取，作为紧凑快照消费者的独立对照。
type r25MarkerC0Reader struct {
	native *water.NativePointView
	set    [4]uint32
}

func (r r25MarkerC0Reader) Info() editdoc.TerrainMarkerC0Info {
	i := r.native.Info()
	return editdoc.TerrainMarkerC0Info{Key: i.Key, SourceSHA: i.SourceSHA, InitializationKey: i.InitializationKey, Width: i.Width, Height: i.Height, PointCount: i.PointCount, SetSourceCellRect: r.set}
}

func (r r25MarkerC0Reader) C0(slot uint32) (uint32, error) {
	point, err := r.native.Require(slot, [7]uint32{0, 0, 0, 0xc0})
	if err != nil {
		return 0, err
	}
	return point.Words[3] & 0xc0, nil
}

// 独立按原ASM四个首尾开关计数；不调用生产operator，也不读got反填。
func r25MarkerReference(raw []byte, width int, set [4]uint32, marked map[[2]uint32]uint32) {
	c0, r0, c1, r1 := int(set[0]), int(set[1]), int(set[2]), int(set[3])
	for r := 4*r0 + 3; r < 4*r1-3; r++ {
		for c := 4*c0 + 3; c < 4*c1-3; c++ {
			raw[r*width+c] &= 0xef
		}
	}
	for r := r0; r < r1; r++ {
		for c := c0; c < c1; c++ {
			if marked[[2]uint32{uint32(c), uint32(r)}]&0xc0 == 0 {
				continue
			}
			y, x, nr, nc := 4*r, 4*c, 4, 4
			if r != r0 {
				y--
				nr = 5
			}
			if c != c0 {
				x--
				nc = 5
			}
			if r != r1-1 {
				nr++
			}
			if c != c1-1 {
				nc++
			}
			for i := 0; i < nr; i++ {
				for j := 0; j < nc; j++ {
					raw[(y+i)*width+x+j] |= 0x10
				}
			}
		}
	}
}

func r25MarkerPatch() *shadowPatch {
	return &shadowPatch{runtime: make(map[int]byte), combined: make(map[int]byte)}
}

func r25PatchRaw(s *shadeData, p *shadowPatch) []byte {
	raw := append([]byte(nil), s.runtime...)
	for at, v := range p.runtime {
		raw[at] = v
	}
	return raw
}

func r25ReferenceCombined(raw []byte, width, height int) []byte {
	combined := append([]byte(nil), raw...)
	for y := 16; y < height; y += 16 {
		for x := 0; x < width; x++ {
			a, b := (y-1)*width+x, y*width+x
			v := byte((int(combined[a]) + int(combined[b])) / 2)
			combined[a], combined[b] = v, v
		}
	}
	for x := 16; x < width; x += 16 {
		for y := 0; y < height; y++ {
			a, b := y*width+x-1, y*width+x
			v := byte((int(combined[a]) + int(combined[b])) / 2)
			combined[a], combined[b] = v, v
		}
	}
	return combined
}

func TestR25NothingMarkerHotClearSetAndWarmCompatibility(t *testing.T) {
	t.Run("原热循环边界与非目标位", func(t *testing.T) {
		cases := []struct {
			name   string
			set    [4]uint32
			marked map[[2]uint32]uint32
		}{
			{"单格空clear仍set", [4]uint32{1, 1, 2, 2}, map[[2]uint32]uint32{{1, 1}: 0x40}},
			{"子矩形向内halo", [4]uint32{1, 1, 4, 4}, map[[2]uint32]uint32{{1, 1}: 0x40, {3, 3}: 0x80}},
			{"全图四边", [4]uint32{0, 0, 5, 4}, map[[2]uint32]uint32{{0, 0}: 0x80, {4, 3}: 0x40, {2, 2}: 0xc0}},
			{"只有空列清域", [4]uint32{2, 0, 3, 4}, map[[2]uint32]uint32{{2, 1}: 0x40}},
			{"清旧位没有新源", [4]uint32{0, 0, 5, 4}, nil},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				native := r25MarkerNative(t, 5, 4, c.marked)
				raw := make([]byte, 20*16)
				for i := range raw {
					raw[i] = []byte{0, 97, 130, 242}[i%4] | 16
				}
				shade := &shadeData{source: ShadeSource{ShadowEnabled: true, BoundaryEnabled: true}, width: 20, height: 16, runtime: raw, combined: r25ReferenceCombined(raw, 20, 16)}
				before := append([]byte(nil), raw...)
				want := append([]byte(nil), raw...)
				r25MarkerReference(want, 20, c.set, c.marked)
				patch := r25MarkerPatch()
				if err := patch.markerRefresh(shade, r25MarkerRect(c.set, native), r25MarkerC0Reader{native, c.set}); err != nil {
					t.Fatal(err)
				}
				if got := r25PatchRaw(shade, patch); !bytes.Equal(got, want) {
					t.Fatal("热clear/set不等原四边开关参考")
				}
				for at, v := range patch.runtime {
					if (v^raw[at])&^16 != 0 {
						t.Fatal("改写SavedSHD/固定计数/强度", at)
					}
				}
				if !bytes.Equal(before, raw) {
					t.Fatal("候选写穿live正文")
				}
				patch.planCombined(shade, 2)
				combined := append([]byte(nil), shade.combined...)
				for at, v := range patch.combined {
					combined[at] = v
				}
				if !bytes.Equal(combined, r25ReferenceCombined(want, 20, 16)) {
					t.Fatal("完整INDEX接缝顺序不等独立参考")
				}
			})
		}
	})
	t.Run("重叠实际call按序且同值触及", func(t *testing.T) {
		a := map[[2]uint32]uint32{{2, 1}: 0x40}
		b := map[[2]uint32]uint32{{1, 1}: 0x80}
		nativeA, nativeB := r25MarkerNative(t, 5, 4, a), r25MarkerNative(t, 5, 4, b)
		shade := &shadeData{source: ShadeSource{ShadowEnabled: true}, width: 20, height: 16, runtime: make([]byte, 320), combined: make([]byte, 320)}
		patch, want := r25MarkerPatch(), make([]byte, 320)
		sets := [][4]uint32{{1, 0, 4, 3}, {0, 0, 3, 3}, {0, 0, 3, 3}}
		for i, set := range sets {
			native, marked := nativeB, b
			if i == 0 {
				native, marked = nativeA, a
			}
			if err := patch.markerRefresh(shade, r25MarkerRect(set, native), r25MarkerC0Reader{native, set}); err != nil {
				t.Fatal(err)
			}
			r25MarkerReference(want, 20, set, marked)
		}
		if !bytes.Equal(r25PatchRaw(shade, patch), want) {
			t.Fatal("重叠call被合成最终净Native重算")
		}
		bad := r25MarkerRect(sets[0], nativeA)
		bad.ReadNativeKey[0] ^= 1
		if err := r25MarkerPatch().markerRefresh(shade, bad, r25MarkerC0Reader{nativeA, bad.SetSourceCellRect}); !errors.Is(err, ErrConflict) {
			t.Fatal("不同prefix key未拒绝", err)
		}
		if err := r25MarkerPatch().markerRefresh(shade, r25MarkerRect(sets[0], nativeA), r25MarkerC0Reader{nativeA, sets[1]}); !errors.Is(err, ErrConflict) {
			t.Fatal("快照与真实Set矩形不符未拒绝", err)
		}
		bad = r25MarkerRect([4]uint32{1, 1, 2, 2}, nativeA)
		bad.ClearRawRect = [4]uint32{7, 7, 7, 7}
		if err := r25MarkerPatch().markerRefresh(shade, bad, r25MarkerC0Reader{nativeA, bad.SetSourceCellRect}); !errors.Is(err, ErrConflict) {
			t.Fatal("空clear未采用明确全0编码", err)
		}
	})
	t.Run("row选择单独变脏", func(t *testing.T) {
		raw := make([]byte, 32*4)
		raw[15] = 16
		s := &shadeData{source: ShadeSource{BoundaryEnabled: true}, width: 32, height: 4, runtime: raw, combined: r25ReferenceCombined(raw, 32, 4)}
		p := r25MarkerPatch()
		p.runtime[15], p.runtime[16] = 0, 16
		p.planCombined(s, 2)
		if len(p.combined) != 0 || len(p.chunks) != 2 || p.chunks[0] != 0 || p.chunks[1] != 1 {
			t.Fatal("INDEX均值相同吞掉raw marker的LUT行变化", p.chunks, p.combined)
		}
	})
	t.Run("旧height与cleanM不强制刷新", func(t *testing.T) {
		d, source, _ := R14TestFixture(t)
		r, _ := r14Open(t, source)
		R11TestMaintain(t, d, r)
		old := r.scene.shade.marker
		raw := append([]byte(nil), r.scene.shade.runtime...)
		height, err := d.Apply(r18HeightMeta(t, d, "R25旧height无refresh"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{9, 13, 9, 13}, DeltaRaw: 4}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := height.Terrain.MarkerTraceInfo(); ok {
			t.Fatal("旧纯height被补造marker call")
		}
		if err = r.Apply(R14TestBridge(t, height)); err != nil {
			t.Fatal(err)
		}
		m := r.scene.shade.marker
		if m.native == old.native || m.last != old.last || m.chain != old.chain || !m.known || m.canonical || !bytes.Equal(raw, r.scene.shade.runtime) {
			t.Fatal("Native总key推进被当作冷重建或丢warm资格")
		}
		R11TestMaintain(t, d, r)
		before := r.scene.shade.marker
		raw = append(raw[:0], r.scene.shade.runtime...)
		clean := R14TestBridge(t, R11TestPlanMaintenance(t, d, r, nil))
		if _, ok := clean.TerrainPlan.MarkerTraceInfo(); ok {
			t.Fatal("cleanM被补造真实refresh")
		}
		if err = r.Apply(clean); err != nil {
			t.Fatal(err)
		}
		if r.scene.shade.marker.order <= before.order || r.scene.shade.marker.last != before.last || r.scene.shade.marker.chain != before.chain || !bytes.Equal(raw, r.scene.shade.runtime) {
			t.Fatal("无refresh的M没有只推进bound/order")
		}
	})
	t.Run("显示开关与P00独立及未知C0", func(t *testing.T) {
		d, source, _ := R14TestFixture(t)
		_ = d
		r, _ := r14Open(t, source)
		for _, shadow := range []bool{false, true} {
			for _, boundary := range []bool{false, true} {
				in := source.Shade
				in.ShadowEnabled, in.BoundaryEnabled = shadow, boundary
				shade, err := newShade(r.scene.terrain, in)
				if err != nil {
					t.Fatal("合法手工显示组合被P00拒绝", err)
				}
				if shade.marker.known != shadow || !shade.marker.present {
					t.Fatal("disabled被签已知零marker")
				}
				r25Query(t, r.scene.terrain.state)
			}
		}
		native := r25MarkerNative(t, 2, 2, nil)
		before, err := native.Record(0)
		if err != nil {
			t.Fatal(err)
		}
		after := before
		after.KnownMask[3] &^= 0xc0
		unknown, err := native.Apply([]water.NativePointWrite{{SourceSlot: 0, TargetSlot: 0, Before: before, After: after, DirtyMask: 0x8000}}, water.NativePointLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24})
		if err != nil {
			t.Fatal(err)
		}
		shade := &shadeData{source: ShadeSource{ShadowEnabled: true}, width: 8, height: 8, runtime: make([]byte, 64)}
		refresh := r25MarkerRect([4]uint32{0, 0, 1, 1}, unknown.Next)
		unknownRecord, err := unknown.Next.Record(0)
		if err != nil {
			t.Fatal(err)
		}
		reader := r25MarkerC0Reader{unknown.Next, refresh.SetSourceCellRect}
		err = r25MarkerPatch().markerRefresh(shade, refresh, reader)
		var unknownErr *water.NativePointUnknownError
		if !errors.As(err, &unknownErr) || unknownErr.Slot != 0 || unknownErr.Required != ([7]uint32{0, 0, 0, 0xc0}) || unknownErr.KnownMask != unknownRecord.KnownMask {
			t.Fatal("未知C0被补0", err)
		}
		shade.source.ShadowEnabled = false
		if err = r25MarkerPatch().markerRefresh(shade, refresh, reader); err != nil {
			t.Fatal("disabled额外要求C0", err)
		}
	})
}

func TestR25NothingMarkerCheckpointTraceAndSourceKnown(t *testing.T) {
	t.Run("真正warm基底与有序tail", func(t *testing.T) {
		d, source, _ := R14TestFixture(t)
		r25VisibleShade(&source)
		r, _ := r14Open(t, source)
		R11TestMaintain(t, d, r)
		old := append([]byte(nil), r.scene.shade.runtime...)
		countMarker := func(raw []byte) int {
			n := 0
			for _, value := range raw {
				if value&16 != 0 {
					n++
				}
			}
			return n
		}
		if len(old) != 64*64 || countMarker(old) != 0 {
			t.Fatal("有限角落夹具必须从无C0的64×64真实冷网格开始")
		}
		// R14是平地，不能借无效Ramp冒延迟C0；用真实角落热clear/set建立169→69。
		corner := [2]float64{-832, -832}
		marked := make(map[[2]uint32]uint32)
		for row := uint32(0); row < 3; row++ {
			for col := uint32(0); col < 3; col++ {
				marked[[2]uint32{col, row}] = 0x40
			}
		}
		expected := append([]byte(nil), old...)
		r25MarkerReference(expected, 64, [4]uint32{0, 0, 5, 5}, marked)
		nothing := r25CompositeAt(t, d, "R25角落Nothing基底", editdoc.CompositeNone, editdoc.RampNothing, "", nil, [4]byte{}, corner)
		if err := r.Apply(R14TestBridge(t, nothing)); err != nil {
			t.Fatal(err)
		}
		if countMarker(expected) != 169 || !bytes.Equal(expected, r.scene.shade.runtime) {
			t.Fatal("实际NOTH未命中事前完整169点marker参考")
		}
		R11TestMaintain(t, d, r)
		if !bytes.Equal(expected, r.scene.shade.runtime) {
			t.Fatal("NOTH后实际维护破坏相同C0的热参考")
		}
		r25MarkerReference(expected, 64, [4]uint32{0, 0, 5, 5}, nil)
		unnothing := r25CompositeAt(t, d, "R25角落Unnothing基底", editdoc.CompositeNone, editdoc.RampUnnothing, "", nil, [4]byte{}, corner)
		if err := r.Apply(R14TestBridge(t, unnothing)); err != nil {
			t.Fatal(err)
		}
		if countMarker(expected) != 69 || !bytes.Equal(expected, r.scene.shade.runtime) || !r.scene.shade.marker.known || r.scene.shade.marker.canonical {
			t.Fatal("warm与当前canonical被混同")
		}
		// 先结清真实改点的Build；它仍按局部inset3清除，不能把69边缘换成冷0。
		R11TestMaintain(t, d, r)
		if !bytes.Equal(expected, r.scene.shade.runtime) || r25Query(t, r.scene.terrain.state).Pending8Count != 0 || !r.TerrainScopeReady() {
			t.Fatal("导出CP前真实改点维护未结清，或暖残留被冷重建")
		}
		cold, err := newShade(r.scene.terrain, source.Shade)
		if err != nil || countMarker(cold.runtime) != 0 || bytes.Equal(cold.runtime, r.scene.shade.runtime) {
			t.Fatal("夹具未建立真实cold/warm差异", err)
		}
		sh, err := r.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		mo, err := r.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		cp, err := r.ExportCliffRecoveryState()
		if err != nil {
			t.Fatal(err)
		}
		baseRaw, baseBasis := append([]byte(nil), sh.Runtime...), sh.markerBasis
		current := R14TestFresh(t, d, r, source, sh, mo, cp, nil)
		reopened, _ := r14Open(t, current)
		if !bytes.Equal(reopened.scene.shade.runtime, baseRaw) || reopened.scene.shade.marker != baseBasis {
			t.Fatal("CP被当前冷Native重建替换")
		}
		var tail []ChangeSet
		// 同值UNNOTH仍真实produce8/refresh，且没有改点dirtyRebuild；独立P消费才可保留到后继。
		author := r25CompositeAt(t, d, "R25恢复后同值Unnothing", editdoc.CompositeNone, editdoc.RampUnnothing, "", nil, [4]byte{}, corner)
		if !author.Noop || author.Terrain == nil || author.Terrain.StageCount() != 1 || author.Terrain.Info().AuthorChanged {
			t.Fatal("同值实际调用被冒改点或丢真实叶")
		}
		c := R14TestBridge(t, author)
		if err = r.Apply(c); err != nil {
			t.Fatal(err)
		}
		tail = append(tail, c, R11TestMaintain(t, d, r))
		fresh := R14TestFresh(t, d, r, source, sh, mo, cp, tail)
		other, _ := r14Open(t, fresh)
		if !bytes.Equal(other.scene.shade.runtime, r.scene.shade.runtime) || other.scene.shade.marker != r.scene.shade.marker || !bytes.Equal(sh.Runtime, baseRaw) || sh.markerBasis != baseBasis {
			t.Fatal("恢复未按实际warm trace或写穿CP")
		}
		q := r25Query(t, other.scene.terrain.state)
		if q.Pending8Count != 0 || q.LastConsumedCount == 0 {
			t.Fatal("逻辑P独立consume顺序丢失", q)
		}
		produced, consumed, material := false, false, false
		for _, action := range c.TerrainPlan.SchedulePatch().Actions {
			produced = produced || action.Kind == cliff.ScheduleTileQueryProduce
		}
		for _, action := range tail[1].TerrainPlan.SchedulePatch().Actions {
			if action.Kind == cliff.ScheduleBuild || action.Kind == cliff.ScheduleTileQueryProduce {
				t.Fatal("无改点同值tail不应Build取消8或重发producer", action)
			}
			consumed = consumed || action.Kind == cliff.ScheduleTileQueryConsume
			material = material || action.Kind == cliff.ScheduleMaterial
		}
		if !produced || !consumed || !material || c.TerrainPlan.Info().AfterOrder >= tail[1].TerrainPlan.Info().AfterOrder || tail[1].TerrainPlan.Info().AfterOrder != q.Order || q.LastProducerOrder != c.TerrainPlan.Info().AfterOrder || q.LastConsumeOrder != q.Order {
			t.Fatal("P生产与独立后继消费次序被折叠成假pass")
		}
		for _, badKind := range []string{"Native", "Order", "SavedSHD"} {
			bad := sh
			bad.Runtime = append([]byte(nil), sh.Runtime...)
			switch badKind {
			case "Native":
				bad.markerBasis.native[0] ^= 1
			case "Order":
				bad.markerBasis.order++
			case "SavedSHD":
				bad.Runtime[0] ^= 1
			}
			bad.Integrity = shadowStateIntegrity(bad)
			input := fresh
			input.FixedShadowState = &bad
			if _, err := NewFixedShadowState(input); !errors.Is(err, ErrConflict) {
				t.Fatal("错误私有基底被恢复", badKind, err)
			}
		}
	})
	t.Run("disabledCP保未知来源", func(t *testing.T) {
		d, source, _ := R14TestFixture(t)
		source.Shade.ShadowEnabled = false
		source.Shade.BoundaryEnabled = true
		r, _ := r14Open(t, source)
		sh, err := r.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		mo, err := r.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		cp, err := r.ExportCliffRecoveryState()
		if err != nil {
			t.Fatal(err)
		}
		if !sh.markerBasis.present || sh.markerBasis.known || sh.markerBasis.canonical || sh.markerBasis.last != (AssetKey{}) {
			t.Fatal("没有消费者的零字节被冒已知marker")
		}
		fresh := R14TestFresh(t, d, r, source, sh, mo, cp, nil)
		restored, err := NewFixedShadowState(fresh)
		if err != nil || restored.markerBasis.known || restored.markerBasis.canonical || !bytes.Equal(restored.Runtime, sh.Runtime) {
			t.Fatal("unknown warm恢复伪签来源", err)
		}
		r25Query(t, cp.state)
	})
}

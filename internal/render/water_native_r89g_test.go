package render

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/water"
)

func r98WaterColorScene() InitialScene {
	s := r5Scene(5, true)
	d := &s.Water.Definitions[0]
	d.GlobalRGBA = [4]byte{193, 147, 109, 181}
	for i := range d.DepthRGBA {
		d.DepthRGBA[i] = [4]byte{231, 173, 97, 201}
	}
	r5RefreshSource(s.Water)
	s.Shade.ShadowEnabled = true
	for i := range s.Shade.LUT[3] {
		s.Shade.LUT[3][i] = [4]byte{117, 203, 51, 0}
	}
	s.Shade.LUT[2][255] = [4]byte{51, 102, 153, 0}
	for i := range s.Terrain.Points {
		s.Terrain.Points[i][4] |= 0x80
	}
	return s
}

func r98VertexRGBA(v rendering.Vertex) (out [4]byte) {
	for i := range out {
		out[i] = byte(v.Color[i]*255 + .5)
	}
	return
}

// R98更正旧noObject前提；精确算术、实际候选与暖CP由同一完整父集中承证。
func TestR98WaterObjectPaletteColorAndWarmReplay(t *testing.T) {
	t.Run("独立分步字面值", func(t *testing.T) {
		s := r98WaterColorScene()
		d := s.Water.Definitions[0]
		depth, err := water.CompileDepth(waterDepthRules(d))
		if err != nil {
			t.Fatal(err)
		}
		for _, z := range []float32{-100, 0, 1, 49, 50, 100, 200} {
			base, got, err := waterVertexColor(waterType{d, depth}, z, [3]byte{117, 203, 51})
			if err != nil || base != ([4]byte{174, 99, 41, 142}) || got != ([4]byte{79, 78, 8, 142}) {
				t.Fatal("独立两段整数预期不符", z, base, got, err)
			}
			// 三因子一次乘除会得80/79；不能用GPU容差替代本精确差异。
			if got == ([4]byte{80, 79, 8, 142}) {
				t.Fatal("误合并两次截断")
			}
		}
	})

	t.Run("两冷源网格与旧包冻结", func(t *testing.T) {
		s := r98WaterColorScene()
		r, f := r4Open(t, s)
		defer r.Close()
		old := r.scene.water.chunks[0]
		body := f.geometry[old.geometry[0].ref]
		frozen := append([]rendering.Vertex(nil), body.vertices...)
		if len(body.vertices) != 64 || len(old.geometry[0].baseColors) != 0 {
			t.Fatal("普通非scheduled登记后应按原政策释放CPU正文", len(body.vertices))
		}
		check := func(vertices []rendering.Vertex, inside [4]byte) {
			t.Helper()
			for _, v := range vertices {
				// 此合法128格点夹具的末行/列走row2/index255，其余首次全为row3。
				want := inside
				if v.Position[0] == 256 || v.Position[2] == 256 {
					want = [4]byte{34, 39, 24, 142}
				}
				if got := r98VertexRGBA(v); got != want {
					t.Fatal("实际水上传颜色/独立alpha不符", v.Position, got, want)
				}
			}
		}
		check(body.vertices, [4]byte{79, 78, 8, 142})
		r5Prepare(t, r, s, s.Water.Phase)
		held := r5Packet(t, r)
		defer held.Lease.Release()
		push := append([]byte(nil), held.Passes[0].Push...)
		// 普通Apply不接受边界位编辑；第二份合法冷源只清此位，不扩大产品写入资格。
		nextSource := r98WaterColorScene()
		for i := range nextSource.Terrain.Points {
			nextSource.Terrain.Points[i][4] &^= 0x80
		}
		other, nextResources := r4Open(t, nextSource)
		defer other.Close()
		next := other.scene.water.chunks[0]
		if next == old || other.Status().AppliedRevision != 1 || r.Status().AppliedRevision != 1 {
			t.Fatal("冷重开应保持各自原始版本")
		}
		check(nextResources.geometry[next.geometry[0].ref].vertices, [4]byte{174, 99, 41, 142})
		if !reflect.DeepEqual(frozen, f.geometry[old.geometry[0].ref].vertices) || !bytes.Equal(push, held.Passes[0].Push) {
			t.Fatal("第二冷源覆盖旧geometry或已冻结packet")
		}
	})

	t.Run("共同选择口与typed未知门", func(t *testing.T) {
		s := r98WaterColorScene()
		r, _ := r4Open(t, s)
		defer r.Close()
		terrain, shade := *r.scene.terrain, *r.scene.shade
		point := s.Terrain.Points[12]
		point[4] &^= 0x80
		point[3] |= 0x40
		view := terrain.nativeGroundView(map[uint32][7]byte{12: point})
		got, err := shade.objectRGBForViewChecked(&terrain, view, [2]float32{})
		if err != nil || got != ([3]byte{117, 203, 51}) {
			t.Fatal("候选水字边界未取Object行3", got, err)
		}
		shade.source.BoundaryEnabled = !shade.source.BoundaryEnabled
		if next, err := shade.objectRGBForViewChecked(&terrain, view, [2]float32{}); err != nil || next != got {
			t.Fatal("Terrain边界开关误改Object行", next, err)
		}
		limits := water.NativePointLimits{MaxOwnedBytes: 16 << 20, MaxWorkSteps: 1 << 20}
		native, err := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: [32]byte{98}, Width: 5, Height: 5, GroundCount: 1, CenterX: -256, CenterY: -256, DiskPoints: s.Terrain.Points, Limits: limits})
		if err != nil {
			t.Fatal(err)
		}
		before, err := native.Record(12)
		if err != nil {
			t.Fatal(err)
		}
		after := before
		after.Words[3] &^= 0xc0
		known, err := native.Apply([]water.NativePointWrite{{SourceSlot: 12, TargetSlot: 12, Before: before, After: after}}, limits)
		if err != nil {
			t.Fatal(err)
		}
		terrain.native = known.Next
		if got, err := shade.objectRGBForViewChecked(&terrain, terrain.nativeGroundView(nil), [2]float32{}); err != nil || got != ([3]byte{255, 255, 255}) {
			t.Fatal("真实Native候选仍读旧dense边界", got, err)
		}
		after = before
		after.KnownMask[3] &^= 0xc0
		unknown, err := native.Apply([]water.NativePointWrite{{SourceSlot: 12, TargetSlot: 12, Before: before, After: after}}, limits)
		if err != nil {
			t.Fatal(err)
		}
		terrain.native = unknown.Next
		_, err = shade.objectRGBForViewChecked(&terrain, terrain.nativeGroundView(nil), [2]float32{})
		var typed *water.NativePointUnknownError
		if !errors.As(err, &typed) {
			t.Fatal("未知Object边界被白色fallback吞掉", err)
		}
		shade.source.ShadowEnabled = false
		if got, err := shade.objectRGBChecked(&terrain, Object{World: identity()}); err != nil || got != ([3]byte{255, 255, 255}) {
			t.Fatal("旧模型wrapper或关闭未知读取门改变", got, err)
		}
		for _, xy := range [][2]float32{{256, 0}, {0, 256}, {-512, 0}, {0, -512}} {
			got, err := shade.objectRGBForViewChecked(&terrain, terrain.nativeGroundView(nil), xy)
			if err != nil || got != ([3]byte{51, 102, 153}) {
				t.Fatal("末行列/出界未保row2的255端点", xy, got, err)
			}
		}
	})

	t.Run("真实调度基色与CP重绑尾", func(t *testing.T) {
		doc, source, _ := R14TestFixture(t)
		for row := 2; row < 4; row++ {
			for i := range source.Shade.LUT[row] {
				source.Shade.LUT[row][i] = [4]byte{117, 203, 51, 0}
			}
		}
		r, _ := r14Open(t, source)
		R11TestMaintain(t, doc, r)
		waterChange := R14TestBridge(t, R14TestWater(t, doc, "R98首浅水", editdoc.BrushShallow, [2]float64{-512, 0}, nil, [4]byte{'C', 'L', 'd', 'i'}))
		if err := r.Apply(waterChange); err != nil {
			t.Fatal(err)
		}
		maintained := R14TestBridge(t, R11TestPlanMaintenance(t, doc, r, nil))
		if quote, err := r.QuoteTerrainApply(maintained); err != nil || quote.RetainedBytes == 0 {
			t.Fatal("真实维护候选报价失败", quote, err)
		}
		if err := r.Apply(maintained); err != nil {
			t.Fatal(err)
		}
		if r14WaterCount(r.scene.water) != 96 {
			t.Fatal("合法维护未生成实际16湿格水缓存")
		}
		var vertexCount uint64
		for _, c := range r.scene.water.chunks {
			without := copyWaterChunk(c, false, false)
			var localVertices uint64
			for i, g := range c.geometry {
				if len(g.baseColors) != len(g.vertices) {
					t.Fatal("调度水正文缺一一对应基色")
				}
				for vi, base := range g.baseColors {
					vertexCount++
					localVertices++
					if base != ([4]byte{255, 255, 255, 255}) || r98VertexRGBA(g.vertices[vi]) != ([4]byte{117, 203, 51, 255}) {
						t.Fatal("基色或低Object alpha实际消费错误", base, g.vertices[vi])
					}
				}
				without.geometry[i].baseColors = nil
			}
			if waterBodyBytes(c)-waterBodyBytes(without) != localVertices*4 {
				t.Fatal("CP正文漏计每顶点4B")
			}
			shared, owned := copyWaterChunk(c, false, false), copyWaterChunk(c, true, false)
			ownedWithout := copyWaterChunk(owned, false, false)
			for i := range ownedWithout.geometry {
				ownedWithout.geometry[i].baseColors = nil
			}
			var sharedBudget, ownedBudget, withoutBudget, ownedWithoutBudget terrainByteBudget
			terrainWaterBodyBytes(&sharedBudget, shared, c)
			terrainWaterBodyBytes(&ownedBudget, owned, c)
			terrainWaterBodyBytes(&withoutBudget, without, c)
			terrainWaterBodyBytes(&ownedWithoutBudget, ownedWithout, c)
			var baseBytes uint64
			for i := range c.geometry {
				g, copy := c.geometry[i], owned.geometry[i]
				baseBytes += uint64(cap(copy.baseColors)) * 4
				if len(g.baseColors) != 0 && (&g.baseColors[0] != &shared.geometry[i].baseColors[0] || &g.baseColors[0] == &copy.baseColors[0]) {
					t.Fatal("基色共享/深拷所有权不符")
				}
			}
			if sharedBudget.err != nil || ownedBudget.err != nil || withoutBudget.err != nil || ownedWithoutBudget.err != nil || sharedBudget.bytes != withoutBudget.bytes || ownedBudget.bytes-ownedWithoutBudget.bytes != baseBytes {
				t.Fatal("真实共享字节账漏基色或重复计共享正文")
			}
		}
		if vertexCount != 64 {
			t.Fatal("调度湿格顶点数不符", vertexCount)
		}
		cp, err := r.ExportCliffRecoveryState()
		if err != nil {
			t.Fatal(err)
		}
		shadow, err := r.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		models, err := r.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		if err = r.PrepareModelFrame(R14TestFrameInput(r)); err != nil {
			t.Fatal(err)
		}
		held := r5Packet(t, r)
		defer held.Lease.Release()
		frozenPush := append([]byte(nil), held.Passes[0].Push...)
		// 真实作者只置pending：升高全3×3水旗点，若拿最终作者重建CP会错误提前变全干。
		h, err := doc.Apply(r18HeightMeta(t, doc, "R98延期高度"), editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{3, 7, 5, 9}, DeltaRaw: 2048}}})
		if err != nil {
			t.Fatal(err)
		}
		height := R14TestBridge(t, h)
		if err = r.Apply(height); err != nil {
			t.Fatal(err)
		}
		if r.TerrainScopeReady() || r14WaterCount(r.scene.water) != 96 {
			t.Fatal("作者延期前态丢失实际旧水缓存")
		}
		fresh := R14TestFresh(t, doc, r, source, shadow, models, cp, []ChangeSet{height})
		fresh.Shade.ShadowEnabled = false
		for row := 2; row < 4; row++ {
			for i := range fresh.Shade.LUT[row] {
				fresh.Shade.LUT[row][i] = [4]byte{51, 102, 153, 0}
			}
		}
		restored, _ := r14Open(t, fresh)
		if r14WaterCount(restored.scene.water) != 96 || restored.Status().AppliedRevision != height.Revision {
			t.Fatal("恢复用最终作者深度提前重建延期水")
		}
		for i, old := range cp.waterBody {
			for j, g := range old.geometry {
				new := restored.scene.water.chunks[i].geometry[j]
				if !reflect.DeepEqual(g.baseColors, new.baseColors) || !reflect.DeepEqual(g.indices, new.indices) {
					t.Fatal("重绑改变CP基色或索引")
				}
				for v, before := range g.vertices {
					after := new.vertices[v]
					if r98VertexRGBA(before) != ([4]byte{117, 203, 51, 255}) || r98VertexRGBA(after) != ([4]byte{51, 102, 153, 255}) || before.Position != after.Position || before.UV0 != after.UV0 || before.Normal != after.Normal {
						t.Fatal("CP合法LUT/开关重绑没有只重乘Object", before, after)
					}
				}
			}
		}
		if !bytes.Equal(frozenPush, held.Passes[0].Push) || cp.info.Integrity != cliffRecoveryIntegrity(cp) {
			t.Fatal("重绑污染原CP或旧packet")
		}
		bad := *cp
		bad.waterBody = append([]*waterChunk(nil), cp.waterBody...)
		for i, c := range bad.waterBody {
			bad.waterBody[i] = copyWaterChunk(c, true, true)
		}
		changed := false
		for _, c := range bad.waterBody {
			for i := range c.geometry {
				if len(c.geometry[i].baseColors) > 0 && !changed {
					c.geometry[i].baseColors = c.geometry[i].baseColors[1:]
					changed = true
				}
			}
		}
		if !changed || cliffRecoveryIntegrity(&bad) == cp.info.Integrity {
			t.Fatal("基色未进入实际CP完整性")
		}
		bad.info.Integrity = cliffRecoveryIntegrity(&bad)
		invalid := fresh
		invalid.CliffRecovery = &bad
		probeResources := newFakeResources()
		probe := newRenderer(probeResources, 9801)
		probe.camera = probeResources.ref()
		defer probe.Close()
		if err = probe.SetView(R14TestView(1)); err != nil {
			t.Fatal(err)
		}
		if err = probe.Open(invalid); !errors.Is(err, ErrConflict) {
			t.Fatal("完整性有效但基色不对齐的CP被接纳", err)
		}
		maintenance := R14TestBridge(t, R11TestPlanMaintenance(t, doc, r, nil))
		if err = r.Apply(maintenance); err != nil {
			t.Fatal(err)
		}
		final := R14TestFresh(t, doc, r, source, shadow, models, cp, []ChangeSet{height, maintenance})
		final.Shade = fresh.Shade
		replayed, _ := r14Open(t, final)
		if r14WaterCount(r.scene.water) != 0 || r14WaterCount(replayed.scene.water) != 0 {
			t.Fatal("真实维护/逐前缀tail未按新高度退去水缓存")
		}
	})
}

// R89g（batch04 §2）：bit9与bit10同置时仅湿角取深度LUT的alpha，干角保1，不乘全局水色。
// 全局水色alpha取128只影响水面网格；影子湿角仍取LUT，干角保1，单置WaterAlpha仍与陆地影子相同。
func TestR89gWaterShadowAlphaDepthLUTOnly(t *testing.T) {
	s, origin, _ := r89WaterScene(t)
	s.Water.Definitions[0].GlobalRGBA = [4]byte{255, 255, 255, 128}
	r5RefreshSource(s.Water)
	bit10 := s.GroundImages[0]
	bit10.WaterAlpha = true
	s.GroundImages = append(s.GroundImages, bit10)
	r, f := r4Open(t, s)
	defer r.Close()
	g := r.scene.groundImages
	if got := r.Status().GroundImages; got != (GroundImageStats{Records: 4, Shadows: 4, Meshes: 3, GeometryCreated: 3, WaterShadows: 2}) {
		t.Fatal("贴地图目录统计", got)
	}
	// 深度LUT：min10、max72、deep64，分段222；A通道10→219、219→250。手算各角alpha（深度＝水皮64−16x）。
	lut := map[int]uint32{1: 156, 2: 94, 3: 32, 4: 10}
	surface := map[int]float32{}
	for _, c := range r.scene.water.chunks {
		for _, geo := range c.geometry {
			if geo.ref.Valid() {
				for _, v := range f.geometry[geo.ref].vertices {
					surface[r89Corner(origin, v)] = v.Color[3]
				}
			}
		}
	}
	water := f.geometry[g.records[1].geometry]
	if len(water.vertices) != 12*4 {
		t.Fatal("水面影子cell数", len(water.vertices)/4)
	}
	for _, v := range water.vertices {
		at := r89Corner(origin, v)
		x := at % 9
		want := float32(1)
		if x <= 3 {
			want = float32(lut[x]) / 255
		}
		if v.Color[3] != want {
			t.Fatal("水面影子湿角未取LUT或干角未保1", at, v.Color[3], want)
		}
		// 水面网格同角alpha已乘全局128/255（整数），与影子不同。
		wantWater := float32(lut[x]*128/255) / 255
		if a, ok := surface[at]; !ok || a != wantWater {
			t.Fatal("水面网格alpha应保独立Global128预期", at, a, wantWater, ok)
		}
	}
	only := f.geometry[g.records[3].geometry]
	if len(only.vertices) != 16*4 {
		t.Fatal("只置WaterAlpha的记录应按陆地影子建全部cell", len(only.vertices)/4)
	}
	for _, v := range only.vertices {
		if v.Position[1] != groundImageLift || v.Color[3] != 1 {
			t.Fatal("只置WaterAlpha不应取水皮或水alpha", v.Position, v.Color)
		}
	}
}

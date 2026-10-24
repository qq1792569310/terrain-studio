package cliff

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strconv"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/special"
	"testing"
)

func TestR11RampCatalogAllPatternsAndDynamicSelection(t *testing.T) {
	s, snap, cat := r11ScheduledFixture(t)
	if cat.Info().ModelCount != 80 {
		t.Fatal("64普通variant0＋16原primary ramp未完整准备", cat.Info())
	}
	for _, entry := range []string{"HLAA", "LHAA", "AALH", "AAHL", "AHLA", "ALHA", "HAAL", "LAAH", "HLAB", "LHBA", "BALH", "ABHL", "BHLA", "ALHB", "HBAL", "LABH"} {
		path := "Doodads\\Terrain\\CliffTrans\\CliffTrans" + entry + "0.mdl"
		if _, ok := cat.modelIDs[catalogModelKey{0, path, true, false}]; !ok {
			t.Fatal("原R→L路径缺失", path)
		}
	}

	raw, e := os.ReadFile("testdata/r11_ycx1_ground_reference.json")
	if e != nil {
		t.Fatal(e)
	}
	var refs struct {
		RampAuthorReference struct {
			Cases []struct{ BeforeHex, AfterHex string }
		}
	}
	if e = json.Unmarshal(raw, &refs); e != nil {
		t.Fatal(e)
	}
	patterns := map[int]bool{}
	directions := [16][2]int32{{1, 0}, {-1, 0}, {1, 0}, {-1, 0}, {0, -1}, {0, 1}, {0, -1}, {0, 1}, {1, 0}, {-1, 0}, {1, 0}, {-1, 0}, {0, -1}, {0, 1}, {0, -1}, {0, 1}}
	for _, tc := range refs.RampAuthorReference.Cases {
		body, e := hex.DecodeString(tc.AfterHex)
		if e != nil {
			t.Fatal(e)
		}
		copySnap := snap
		copySnap.View.Points = make([][7]byte, 289)
		for i := range copySnap.View.Points {
			copy(copySnap.View.Points[i][:], body[i*7:])
		}
		for _, id := range s.layout.ColdChunkOrder() {
			plans, _, e := cat.chunkPlans(copySnap, id, nil)
			if e != nil {
				t.Fatal(e)
			}
			for _, p := range plans {
				if !p.ramp {
					continue
				}
				patterns[p.pattern] = true
				x, y := uint32(p.cell)%16, uint32(p.cell)/16
				want := [4]uint32{y, x, uint32(int64(y) + int64(directions[p.pattern][1])), uint32(int64(x) + int64(directions[p.pattern][0]))}
				if p.range4 != want {
					t.Fatal("反向第二端原序被归一", p.range4, want)
				}
			}
		}
	}
	if len(patterns) != 16 {
		t.Fatal("冻结34向量未遍历完整16 primary动态槽", len(patterns))
	}

}
func TestR11RampTopologyDependenciesSurfaceAndCOW(t *testing.T) {
	t.Run("33和65平地真冷及连续clean", r11ScheduleScaleReference)
	t.Run("拒已建预览伪冷", func(t *testing.T) {
		legacy, _, _ := r10TopologyFixture(t, 17, 17, 14, false, 1)
		identity := legacy.Info()
		if _, e := ColdSchedule(legacy, rlimits()); e == nil || legacy.Info() != identity {
			t.Fatal("完整legacy预览被清空冒逻辑冷根")
		}
	})

	s, snap, cat := r11ScheduledFixture(t)
	wall := r10WallInput(s, snap, cat)
	p, sp, e := PrepareAuthor(s, wall, 1)
	if e != nil {
		t.Fatal(e)
	}
	if p.After().Info().SlotCount != 0 || len(sp.Rebuilt) != 0 || sp.After.RequiredAuthorOrder != 1 || sp.After.VisibleExecutedThroughOrder != 0 {
		t.Fatal("作者被eager构建")
	}
	for _, c := range wall.Changes {
		snap.View.Points[c.Index] = c.After
	}
	snap.Stamp = p.After().stamp
	before := p.After()
	oldInfo := before.Info()
	m := r11ScheduleMaintain(t, before, snap, [4]float32{-4096, -4096, 8192, 8192})
	if len(m.Rebuilt) != 16 || m.After.Tick != 1 || m.After.VisibleExecutedThroughOrder != 1 || m.Next.Info().SlotCount != 4 || m.Next.AuthorKey() != before.AuthorKey() {
		t.Fatal("首维护实际构造或作者身份错误")
	}
	if before.Info() != oldInfo || s.Info().SlotCount != 0 {
		t.Fatal("维护写穿旧根")
	}
	q, e := m.Next.HeightDependencies().Query([]PointID{144})
	if e != nil || len(q.QualificationChunks) == 0 {
		t.Fatal("真实槽依赖未发布", e)
	}
	bad := r11ScheduleInput(m.Next, [4]float32{-4096, -4096, 8192, 8192})
	bad.BeforeOrder--
	if _, e := PrepareSchedule(m.Next, bad, snap, rlimits()); e == nil {
		t.Fatal("历史前驱错Order未拒")
	}
	// 原200/201阈值及uint32 wrap，以真实已built根作离屏输入。
	for _, tick := range []uint32{200, 201} {
		n := m.Next.Clone()
		r := *n.schedule
		r.tick = tick
		n.schedule = &r
		for _, id := range n.layout.ColdChunkOrder() {
			v := pageGet(r.chunks, uint32(id))
			v.LastUse = 0
			scheduleSet(&r, v)
		}
		r.seal(n.layout)
		n.seal()
		out := r11ScheduleMaintain(t, n, snap, [4]float32{16000, 16000, 17000, 17000})
		if (len(out.Destroyed) > 0) != (tick == 201) {
			t.Fatal("200/201原销毁阈值错误", tick)
		}
	}
}
func r11Bits(t *testing.T, s string) uint32 {
	t.Helper()
	v, e := strconv.ParseUint(s, 16, 32)
	if e != nil {
		t.Fatal(e)
	}
	return uint32(v)
}
func r11RealSource(t *testing.T, raw json.RawMessage) *mdx.TerrainSourceDefinition {
	t.Helper()
	var v struct {
		Input struct {
			SourceVertexBits, SourceNormalBits [][]string
			SourceOtherArrays                  struct {
				PTYP, PCNT, MTGC, MATS []uint32
				PVTX                   []uint16
				GNDX                   []byte
			}
		}
		Before struct{ UVSetsBits [][][]string }
	}
	if e := json.Unmarshal(raw, &v); e != nil {
		t.Fatal(e)
	}
	g := []byte("VRTX")
	g = append(g, ru32(uint32(len(v.Input.SourceVertexBits)))...)
	for _, row := range v.Input.SourceVertexBits {
		for _, x := range row {
			g = append(g, ru32(r11Bits(t, x))...)
		}
	}
	g = append(g, []byte("NRMS")...)
	g = append(g, ru32(uint32(len(v.Input.SourceNormalBits)))...)
	for _, row := range v.Input.SourceNormalBits {
		for _, x := range row {
			g = append(g, ru32(r11Bits(t, x))...)
		}
	}
	for _, arr := range []struct {
		tag    string
		values []uint32
	}{{"PTYP", v.Input.SourceOtherArrays.PTYP}, {"PCNT", v.Input.SourceOtherArrays.PCNT}} {
		g = append(g, []byte(arr.tag)...)
		g = append(g, ru32(uint32(len(arr.values)))...)
		g = append(g, ru32(arr.values...)...)
	}
	g = append(g, []byte("PVTX")...)
	g = append(g, ru32(uint32(len(v.Input.SourceOtherArrays.PVTX)))...)
	for _, idx := range v.Input.SourceOtherArrays.PVTX {
		g = binary.LittleEndian.AppendUint16(g, idx)
	}
	g = append(g, []byte("GNDX")...)
	g = append(g, ru32(uint32(len(v.Input.SourceOtherArrays.GNDX)))...)
	g = append(g, v.Input.SourceOtherArrays.GNDX...)
	for _, arr := range []struct {
		tag    string
		values []uint32
	}{{"MTGC", v.Input.SourceOtherArrays.MTGC}, {"MATS", v.Input.SourceOtherArrays.MATS}} {
		g = append(g, []byte(arr.tag)...)
		g = append(g, ru32(uint32(len(arr.values)))...)
		g = append(g, ru32(arr.values...)...)
	}
	g = append(g, ru32(0, 0, 0)...)
	g = append(g, make([]byte, 28)...)
	g = append(g, ru32(0)...)
	g = append(g, []byte("UVAS")...)
	g = append(g, ru32(uint32(len(v.Before.UVSetsBits)))...)
	for _, set := range v.Before.UVSetsBits {
		g = append(g, []byte("UVBS")...)
		g = append(g, ru32(uint32(len(set)))...)
		for _, row := range set {
			for _, x := range row {
				g = append(g, ru32(r11Bits(t, x))...)
			}
		}
	}
	g = append(ru32(uint32(len(g)+4)), g...)
	materials := ru32(76, 0, 16)
	materials = append(materials, []byte("LAYS")...)
	materials = append(materials, ru32(2)...)
	materials = append(materials, ru32(28, 0, 0, 0, 0xffffffff, 0, math.Float32bits(1))...)
	materials = append(materials, ru32(28, 2, 0, 1, 0xffffffff, 1, math.Float32bits(1))...)
	textures := make([]byte, 536)
	binary.LittleEndian.PutUint32(textures, 11)
	copy(textures[272:], "Textures\\CrackedFloor.blp")
	body := []byte("MDLX")
	body = append(body, rchunk("VERS", ru32(800))...)
	body = append(body, rchunk("TEXS", textures)...)
	body = append(body, rchunk("MTLS", materials)...)
	body = append(body, rchunk("GEOS", g)...)
	src, e := mdx.CompileTerrainSource(body, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	return src
}
func TestR11RampSpecialGroundStageIndependentBits(t *testing.T) {
	t.Run("冻结Stage与同步失败保前驱", r11ScheduleStagePins)
	raw, e := os.ReadFile("testdata/r11_ycx1_ground_reference.json")
	if e != nil {
		t.Fatal(e)
	}
	var reference struct {
		Before, After struct {
			PositionBits, NormalBits [][]string
			UVSetsBits               [][][]string
			PVTX                     []uint16
		}
	}
	if e = json.Unmarshal(raw, &reference); e != nil {
		t.Fatal(e)
	}
	src := r11RealSource(t, raw)
	l, snap := rsnapshot(t, 17, 17, Vec2{})
	height, e := special.CompileHeight(special.HeightInput{Value: 1536, SourceKey: special.Key{1}})
	if e != nil {
		t.Fatal(e)
	}
	snap.Ground = height.Ground()
	for i := range snap.View.Points {
		layer := byte(2)
		if i%17 >= 5 {
			layer = 3
		}
		snap.View.Points[i] = [7]byte{0, 32, 0, 32, 0, 0, layer}
	}
	definition := r9Definition(t, l, snap, []special.RawRecord{{TypeID: special.FourCC{'Y', 'C', 'x', '1'}, DiskValue: 0xdeadbeef, X: 2, Y: 3}}, []special.FootprintInput{r9Footprint(8, 8)})
	profile := KKWEEditorPreviewProfile()
	profile.ColdSeam = false
	selection := r9Select(t, l, snap, definition, profile)
	// 专用41点源只属于YCx1；普通墙明确使用受控1格CPU夹具，不冒真实ABBA资源。
	ordinary, e := mdx.CompileTerrainSource([]byte(r10WallSource), mdx.TerrainSourceOptions{Format: mdx.ClassicTextMDL, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: 1 << 20, MaxRetainedBytes: 16 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	resources := Resources{NormalLineTexture: TextureObjectKey{12}}
	specialCount := 0
	for _, request := range selection.ModelRequests() {
		chosen := ordinary
		if specialModel(selection.specialModels, request.ID) {
			chosen = src
			specialCount++
		}
		resources.Models = append(resources.Models, ModelResource{ID: request.ID, Source: chosen})
		for n := range chosen.Export().Textures {
			resources.Textures = append(resources.Textures, TextureBinding{Model: request.ID, TextureID: uint32(n), Object: TextureObjectKey{byte(n + 1)}})
		}
	}
	if specialCount != 1 || ordinary.Info().Key == src.Info().Key {
		t.Fatal("special/普通受控源分域错误")
	}
	before, e := CompileCold(ColdInput{Layout: l, Snapshot: snap, Selection: selection, Resources: resources, Limits: rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	var specialPlan slotPlan
	for _, p := range selection.slots {
		if p.special {
			specialPlan = p
			break
		}
	}
	check := func(state *State, want struct {
		PositionBits, NormalBits [][]string
		UVSetsBits               [][][]string
		PVTX                     []uint16
	}) {
		t.Helper()
		g, e := state.ExportChunks([]ChunkID{0})
		if e != nil {
			t.Fatal(e)
		}
		found := false
		for _, slot := range g[0].Slots {
			if slot.Range != specialPlan.range4 {
				continue
			}
			found = true
			node := slot.Nodes[0]
			if len(node.Position) != 41 {
				t.Fatal("真实41点丢失")
			}
			for i := range node.Position {
				for axis := 0; axis < 3; axis++ {
					if math.Float32bits(node.Position[i][axis]) != r11Bits(t, want.PositionBits[i][axis]) || math.Float32bits(node.Normal[i][axis]) != r11Bits(t, want.NormalBits[i][axis]) {
						t.Fatalf("Ground阶段点%d轴%d不符", i, axis)
					}
				}
			}
			if !reflect.DeepEqual(node.Primitives[0].Indices, want.PVTX) || len(node.Materials) != 2 {
				t.Fatal("完整141索引/两层丢失")
			}
			for j, layer := range node.Materials {
				for i, uv := range layer.UV {
					for a := range uv {
						if math.Float32bits(uv[a]) != r11Bits(t, want.UVSetsBits[j][i][a]) {
							t.Fatal("双UV bits不符")
						}
					}
				}
			}
		}
		if !found {
			t.Fatal("special原槽缺失")
		}
	}
	check(before, reference.Before)
	after := before.Clone()
	for _, i := range []int{71, 72, 73} {
		snap.View.Points[i][4] |= 16
	}
	for _, q := range l.chunkPoints(0) {
		v := pageGet(after.points, uint32(q))
		v.surface.Position, e = PointSurface(l, snap, q)
		if e != nil {
			t.Fatal(e)
		}
		v.surface.Normal, e = PointNormal(l, snap, q)
		if e != nil {
			t.Fatal(e)
		}
		after.points = pageSet(after.points, uint32(q), v, pointBytes)
	}
	c := copyChunkForNormals(pageGet(before.chunks, 0))
	for i := range c.slots {
		if c.slots[i].plan.special {
			if e := deformSlot(&c.slots[i], after, snap, false); e != nil {
				t.Fatal(e)
			}
		}
	}
	refreshChunk(c, after)
	after.chunks = pageSet(after.chunks, 0, c, chunkBytes)
	after.seal()
	check(after, reference.After)
	// 这里精确止于Ground阶段；最终post-seam由B独立真实邻模型参考负责。

}

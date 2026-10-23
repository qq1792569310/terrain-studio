package cliff

import (
	"math"
	"reflect"
	"testing"
)

func rvisits(l *GridLayout, ids []PointID) []ChunkID {
	i := l.Info()
	origin := rpointXY(i.Width, i.AuthorOrigin, 0)
	var out []ChunkID
	seen := map[ChunkID]bool{}
	for _, id := range ids {
		p := rpointXY(i.Width, i.AuthorOrigin, id)
		for _, c := range [4][2]float64{{-129, -129}, {129, -129}, {-129, 129}, {129, 129}} {
			x := uint32(int64(math.Trunc((float64(float32(float64(p[0])+c[0])) - float64(origin[0])) / 512)))
			y := uint32(int64(math.Trunc((float64(float32(float64(p[1])+c[1])) - float64(origin[1])) / 512)))
			if x < i.ChunkWidth && y < i.ChunkHeight {
				id := ChunkID(y*i.ChunkWidth + x)
				if !seen[id] {
					seen[id] = true
					out = append(out, id)
				}
			}
		}
	}
	return out
}
func containsChunk(v []ChunkID, q ChunkID) bool {
	for _, x := range v {
		if x == q {
			return true
		}
	}
	return false
}

func TestR6CliffHeightNativeAndValueReverseReference(t *testing.T) {
	l, s := rsnapshot(t, 262144, 2, Vec2{-32768, -32768})
	// 两行实际大图；special/GPU均不参与。远端逻辑771折返为259，world选点ID已超过18位。
	for _, y := range []uint32{0, 1} {
		s.View.Points[y*262144+771][6] = 3
	}
	p := KKWEEditorPreviewProfile()
	p.ColdSeam = false
	state := rprepare(t, l, s, p, []FourCC{{'L', 'd', 'r', 't'}}, []Vec3{{-128.0625, 64, 0}}, []Vec3{{0, 0, 1}}, 1)
	q := PointID(262144 + 259)
	in := rupdate(t, state, s, []PointID{q}, 128)
	closure, e := state.HeightDependencies().Query([]PointID{q})
	if e != nil {
		t.Fatal(e)
	}
	if want := rvisits(l, []PointID{q}); !reflect.DeepEqual(closure.NativeVisits, want) {
		t.Fatal(closure.NativeVisits, want)
	}
	remote := ChunkID(770 / 4)
	if containsChunk(closure.NativeVisits, remote) || !containsChunk(closure.ReverseVisits, remote) {
		t.Fatalf("远端value消费者漏门 native%v reverse%v", closure.NativeVisits, closure.ReverseVisits)
	}
	// 手写整图只有770/771两个有槽格；独立穷举其alias四角均只追加原chunk192。
	if !reflect.DeepEqual(closure.ReverseVisits, []ChunkID{remote}) {
		t.Fatal("完整远端集合", closure.ReverseVisits)
	}
	patch, e := HeightUpdate(state, in)
	if e != nil {
		t.Fatal(e)
	}
	g, e := patch.Next.ExportChunks([]ChunkID{remote})
	if e != nil {
		t.Fatal(e)
	}
	// 独立求5725A0的alias格：选中row1，返回低18位row0；v稍大于1，和直接record采样必须有值差。
	pos := rworld(Vec3{-128.0625, 64, 0}, Vec3{-32768 + 258*128, -32768, 0})
	u := rf(rd(rs(r32(pos[0]), rr(-32768+258*128)), rr(128)))
	v := rf(rd(rs(r32(pos[1]), rr(-32768)), rr(128)))
	wantZ := rf(rm(rm(rr(32), r32(v)), r32(u)))
	if v <= 1 || wantZ == float32(32*u) {
		t.Fatal("夹具没有区别ID18别名插值", u, v, wantZ)
	}
	if len(g[0].Slots) != 2 {
		t.Fatal("远端原槽目录", len(g[0].Slots))
	}
	got := g[0].Slots[0].Nodes[0].Position[0][2]
	if math.Float32bits(got) != math.Float32bits(wantZ) {
		t.Fatalf("别名热值 got%08x want%08x", math.Float32bits(got), math.Float32bits(wantZ))
	}
}
func TestR6CliffHeightColdHotReadPlanReference(t *testing.T) {
	l, s := rsnapshot(t, 1025, 5, Vec2{})
	for y := 0; y < 5; y++ {
		for x := 515; x < 1025; x++ {
			s.View.Points[y*1025+x][6] = 3
		}
	}
	p := KKWEEditorPreviewProfile()
	p.ColdSeam = false
	p.EditorTerrainMode = 0
	p.MergeFlag5 = OptionalBool{true, true}
	state := rprepare(t, l, s, p, []FourCC{{'L', 'd', 'r', 't'}}, []Vec3{{65, 0, 0}}, []Vec3{{0, 1, 0}}, 1)
	q := PointID(1025 + 3)
	remote := ChunkID(514 / 4)
	c := pageGet(state.chunks, uint32(remote))
	if c == nil || len(c.slots) != 1 || !c.slots[0].geometry.Merged {
		t.Fatal("未形成完整合批夹具")
	}
	// 实际源冷位置在x=256左一ulp；合批重定后的第三个vertex在右一ulp，跨_ftol格界。
	cold := rworld(Vec3{65, 0, 0}, Vec3{256, 256, 0})
	hot := rworld(Vec3{65 - 256, 0, 0}, Vec3{256, 0, 0})
	if !(cold[0] < 256 && hot[0] > 256) {
		t.Fatal("夹具未跨格", cold, hot)
	}
	for _, node := range c.slots[0].cold {
		for _, read := range node {
			for _, id := range read.points {
				if id == q {
					t.Fatal("q意外已在cold表")
				}
			}
		}
	}
	closure, e := state.HeightDependencies().Query([]PointID{q})
	if e != nil || containsChunk(closure.NativeVisits, remote) || !containsChunk(closure.ReverseVisits, remote) {
		t.Fatal("future-hot反向门缺失", closure, e)
	}
	if !reflect.DeepEqual(closure.ReverseVisits, []ChunkID{remote}) {
		t.Fatal("cold并hot的完整远端集合", closure.ReverseVisits)
	}
	patch, e := HeightUpdate(state, rupdate(t, state, s, []PointID{q}, 128))
	if e != nil {
		t.Fatal(e)
	}
	g, e := patch.Next.ExportChunks([]ChunkID{remote})
	if e != nil {
		t.Fatal(e)
	}
	u := rf(rd(rs(r32(hot[0]), rr(256)), rr(128)))
	v := rf(rd(rs(r32(hot[1]), rr(128)), rr(128)))
	iv := rf(rs(rr(1), r32(v)))
	want := rf(rm(rm(rr(32), r32(iv)), r32(u)))
	if want == 0 {
		t.Fatal("去hot表没有数值区别")
	}
	got := g[0].Slots[0].Nodes[0].Position[2][2]
	if math.Float32bits(got) != math.Float32bits(want) {
		t.Fatalf("future-hot值 got=%08x want=%08x", math.Float32bits(got), math.Float32bits(want))
	}
}
func TestR6CliffHeightWholeChunkNormalReference(t *testing.T) {
	p := KKWEEditorPreviewProfile()
	p.ColdSeam = true
	// 两相邻slot顶点距接缝小于2，但一端距格边3.5、另一端4.5，只有前者会热写角点normal。
	positions := []Vec3{{-124.5, 0, 0}, {4.5, 0, 0}}
	normals := []Vec3{{1, 0, 0}, {0, 1, 0}}
	state, s := rcliff(t, 9, 9, Vec2{}, p, positions, normals, 1)
	old, e := state.ExportChunks([]ChunkID{0})
	if e != nil {
		t.Fatal(e)
	}
	// 无直接数值依赖的点(0,0)仍访问整个chunk0，触发所有slot角点normal写；不重跑cold seam。
	patch, e := HeightUpdate(state, rupdate(t, state, s, []PointID{0}, 4))
	if e != nil {
		t.Fatal(e)
	}
	next, e := patch.Next.ExportChunks([]ChunkID{0})
	if e != nil {
		t.Fatal(e)
	}
	changed := false
	for si := range old[0].Slots {
		for ni := range old[0].Slots[si].Nodes {
			a, b := old[0].Slots[si].Nodes[ni], next[0].Slots[si].Nodes[ni]
			for vi := range a.Normal {
				if !equalVec(a.Normal[vi], b.Normal[vi]) {
					changed = true
					rbits(t, b.Normal[vi], Vec3{0, 0, 1})
				}
			}
		}
	}
	if !changed {
		t.Fatal("夹具没有区别完整chunk角点重写与只更数值消费者")
	}
	if !containsChunk(patch.NativeVisits, 0) {
		t.Fatal(patch.NativeVisits)
	}
	// 该点变化不影响远离它的原点normal，独立参考仍up；冷热normal差只来自原访问语义。
	rbits(t, rnormal(9, 9, Vec2{}, s.View.Points, PointID(3*9+3)), Vec3{0, 0, 1})

	// 独立平坦17×17：原四chunk完整写81点/候选100格，实际地表只变12格。
	l, flat := rsnapshot(t, 17, 17, Vec2{})
	surface, e := CompileSurface(SurfaceInput{l, flat, []FourCC{{'L', 'd', 'r', 't'}}, rlimits()})
	if e != nil {
		t.Fatal(e)
	}
	closure, e := surface.HeightDependencies().Query([]PointID{144})
	if e != nil {
		t.Fatal(e)
	}
	wantVisits := []ChunkID{5, 6, 9, 10}
	var wantWrites []PointID
	for row := 4; row <= 12; row++ {
		for col := 4; col <= 12; col++ {
			wantWrites = append(wantWrites, PointID(row*17+col))
		}
	}
	var wantCandidates []CellID
	for row := 3; row <= 12; row++ {
		for col := 3; col <= 12; col++ {
			wantCandidates = append(wantCandidates, CellID(row*16+col))
		}
	}
	if !reflect.DeepEqual(closure.NativeVisits, wantVisits) || len(closure.ReverseVisits) != 0 || !reflect.DeepEqual(closure.Execution, wantVisits) || !reflect.DeepEqual(closure.PointNormalWrites, wantWrites) || !reflect.DeepEqual(closure.SurfaceCells, wantCandidates) {
		t.Fatal("原完整访问/资格候选被实际值集合缩小", closure)
	}
	actual, e := HeightUpdate(surface, rupdate(t, surface, flat, []PointID{144}, 512))
	if e != nil {
		t.Fatal(e)
	}
	wantCells := []CellID{103, 104, 118, 119, 120, 121, 134, 135, 136, 137, 151, 152}
	if !reflect.DeepEqual(actual.ChangedSurfaceCells, wantCells) || !reflect.DeepEqual(actual.NativeVisits, wantVisits) || len(actual.ReverseVisits) != 0 || !reflect.DeepEqual(actual.Touched, wantVisits) {
		t.Fatal("实际12格与原四chunk访问未分域", actual.ChangedSurfaceCells, actual.NativeVisits, actual.ReverseVisits, actual.Touched)
	}
	var actualNormals []PointID
	after := append([][7]byte(nil), flat.View.Points...)
	rheight(&after[144], 8704)
	for _, change := range actual.PointNormals {
		actualNormals = append(actualNormals, change.Point)
		rbits(t, change.Before, rnormal(17, 17, Vec2{}, flat.View.Points, change.Point))
		rbits(t, change.After, rnormal(17, 17, Vec2{}, after, change.Point))
	}
	if !reflect.DeepEqual(actualNormals, []PointID{127, 143, 145, 161}) {
		t.Fatal("实际轴邻normal集合不符", actualNormals)
	}
	point, e := actual.Next.Point(144)
	if e != nil {
		t.Fatal(e)
	}
	rbits(t, point.Position, Vec3{1024, 1024, 128})
	var groundChunks []ChunkID
	for _, id := range wantCells {
		chunk := ChunkID((uint32(id)/16/4)*4 + uint32(id)%16/4)
		if !containsChunk(groundChunks, chunk) {
			groundChunks = append(groundChunks, chunk)
		}
	}
	if !reflect.DeepEqual(groundChunks, wantVisits) {
		t.Fatal("独立12格没有仅落四个地表chunk", groundChunks)
	}
}

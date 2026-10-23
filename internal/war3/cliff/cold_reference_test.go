package cliff

import (
	"math"
	"math/big"
	"reflect"
	"testing"
)

func TestR6CliffColdMatrixReference(t *testing.T) {
	if math.Float32bits(rangle()) != 0xbfc90fdc {
		t.Fatal("独立原角初始化不符固定证书")
	}
	// |angle|<2，160项尾项小于2^-1800；256位逐项舍入总界取更宽2^-230。
	// 两个区间端点落同一64位值才允许作为参考期望，不调用生产sincos。
	for _, cos := range []bool{false, true} {
		v := rtrigHigh(rangle(), cos)
		eps := new(big.Float).SetPrec(256).SetMantExp(rr(1), -230)
		lo := new(big.Float).SetPrec(256).Sub(v, eps)
		hi := new(big.Float).SetPrec(256).Add(v, eps)
		if rq(lo).Cmp(rq(hi)) != 0 {
			t.Fatal("独立三角区间跨64位舍入界")
		}
	}
	if got, want := terrainAngle(), rangle(); math.Float32bits(got) != math.Float32bits(want) {
		t.Fatalf("原角 %08x != %08x", math.Float32bits(got), math.Float32bits(want))
	}
	anchor := Vec3{256, -128, 128}
	m, r, e := worldMatrix(anchor)
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range []Vec3{{1, 2, 3}, {-64, 64, 0}, {123.25, -17.75, 83.5}, {0, 0, 128}} {
		got, e := transform(r, p)
		if e != nil {
			t.Fatal(e)
		}
		want := rrotate(p)
		rbits(t, got, want)
		got, e = transform(m, p)
		if e != nil {
			t.Fatal(e)
		}
		rbits(t, got, rworld(p, anchor))
	}
	if math.Float32bits(r[10]) != 0x3f7fffff {
		t.Fatal("夹具未区别1-cos先f32与强制单位Z")
	}
	profile := KKWEEditorPreviewProfile()
	profile.ColdSeam = false
	state, _ := rcliff(t, 9, 5, Vec2{}, profile, []Vec3{{-64, 64, 0}}, []Vec3{{0, 0, 1}}, 1)
	chunks, e := state.ExportChunks([]ChunkID{0})
	if e != nil {
		t.Fatal(e)
	}
	n := chunks[0].Slots[0].Nodes[0]
	want := rworld(Vec3{-64, 64, 0}, Vec3{256, 0, 0})
	rbits(t, n.Position[0], want)
	if n.Primitives[0].NativeTopology != 3 || n.Materials[0].SourceLayer != 0 {
		t.Fatal(n)
	}
	// epsilon比较没有f32存储：new=2^-22、old为正微量时，真实差略小于门；
	// 若先把差存f32会舍入到门值并错误覆盖old。
	l, s := rsnapshot(t, 3, 2, Vec2{})
	s.View.Points[1][6] = 3
	s.View.Points[4][6] = 3
	rheight(&s.View.Points[1], 8193)
	base := Vec3{0, 0x1p-13, 0x1p-47}
	small := rprepare(t, l, s, profile, []FourCC{{'L', 'd', 'r', 't'}}, []Vec3{base}, []Vec3{{0, 0, 1}}, 1)
	cg, e := small.ExportChunks([]ChunkID{0})
	if e != nil {
		t.Fatal(e)
	}
	wantSmall := rworld(base, Vec3{})
	if got := cg[0].Slots[0].Nodes[0].Position[0][2]; math.Float32bits(got) != math.Float32bits(wantSmall[2]) {
		t.Fatalf("epsilon差值被提前f32化 got=%08x want=%08x", math.Float32bits(got), math.Float32bits(wantSmall[2]))
	}
}
func TestR6CliffColdSeamAndMergeReference(t *testing.T) {
	p := KKWEEditorPreviewProfile()
	if yes, e := p.MergeSingleLayer(); e != nil || yes {
		t.Fatal(yes, e)
	}
	p.EditorTerrainMode = 0
	if _, e := p.MergeSingleLayer(); e == nil {
		t.Fatal("Mode0缺flag5未拒")
	}
	p.MergeFlag5 = OptionalBool{true, false}
	if yes, e := p.MergeSingleLayer(); e != nil || yes {
		t.Fatal(yes, e)
	}
	// 直接手写接缝输入保首点/自身其余点/邻点序，边界距离平方4参与，>4不参与。
	a := slotState{geometry: SlotGeometry{Nodes: []NodeGeometry{{Position: []Vec3{{0, 0, 0}}, Normal: []Vec3{{1, 0, 0}}}}}}
	b := slotState{geometry: SlotGeometry{Nodes: []NodeGeometry{{Position: []Vec3{{2, 0, 0}, {2.0001, 0, 0}}, Normal: []Vec3{{0, 1, 0}, {0, 0, 1}}}}}}
	if e := seamPair(&a, &b); e != nil {
		t.Fatal(e)
	}
	inv := rd(rr(1), rsqrt(rr(2)))
	want := Vec3{rf(inv), rf(r32(rf(inv))), 0}
	rbits(t, a.geometry.Nodes[0].Normal[0], want)
	rbits(t, b.geometry.Nodes[0].Normal[0], want)
	rbits(t, b.geometry.Nodes[0].Normal[1], Vec3{0, 0, 1})
	l, _ := rsnapshot(t, 9, 5, Vec2{})
	for _, count := range []int{3, 4} {
		mk := func(col uint32) slotState {
			indices := make([]uint16, count)
			pos := make([]Vec3, count)
			norms := make([]Vec3, count)
			for i := range indices {
				indices[i] = uint16(i)
				norms[i] = Vec3{0, 0, 1}
			}
			pr := []PrimitiveGeometry{{SourceType: 5, NativeTopology: 4, Indices: indices}}
			return slotState{plan: slotPlan{minimum: 2}, base: [][]Vec3{pos}, cold: [][]vertexRead{make([]vertexRead, count)}, geometry: SlotGeometry{Range: [4]uint32{0, col, 0, col}, Nodes: []NodeGeometry{{Position: pos, Normal: norms, Primitives: pr, Materials: []MaterialGeometry{{TextureObject: TextureObjectKey{1}, UV: make([]Vec2, count), Primitives: clonePrimitives(pr)}}}}}}
		}
		c := chunkState{slots: []slotState{mk(0), mk(1)}}
		if e := mergeChunk(&c, l); e != nil {
			t.Fatal(e)
		}
		if len(c.slots) != 1 || !c.slots[0].geometry.Merged || len(c.slots[0].cold[0]) != count*2 {
			t.Fatal("合并冷读计划丢失")
		}
		want := []uint16{0, 1, 2, 2, 3, 3, 3, 4, 5}
		if count == 4 {
			want = []uint16{0, 1, 2, 3, 3, 4, 4, 5, 6, 7}
		}
		if !reflect.DeepEqual(c.slots[0].geometry.Nodes[0].Primitives[0].Indices, want) {
			t.Fatal(c.slots[0].geometry.Nodes[0].Primitives)
		}
		if c.slots[0].base[0][count][1] != 128 || c.slots[0].geometry.Nodes[0].Position[count][1] != 0 {
			t.Fatal("base/current未分域")
		}
	}
	p = KKWEEditorPreviewProfile()
	p.ColdSeam = false
	p.EditorTerrainMode = 0
	p.MergeFlag5 = OptionalBool{true, true}
	state, _ := rcliff(t, 9, 5, Vec2{}, p, []Vec3{{-16, 16, 0}}, []Vec3{{0, 0, 1}}, 1)
	g, e := state.ExportChunks([]ChunkID{0})
	if e != nil || len(g[0].Slots) != 1 || !g[0].Slots[0].Merged {
		t.Fatal(g, e)
	}
}

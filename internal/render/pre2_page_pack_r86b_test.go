package render

import (
	"reflect"
	"testing"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// R86b：同模型两发射器，各出PRE2 draw；每页只登记一次几何。
func r86bTwoEmitterScene(t *testing.T) (InitialScene, *R13TestRuntime) {
	t.Helper()
	s := testScene(9)
	a := r13Asset(t, false)
	src := `Version {FormatVersion 800,} Textures 1 {Bitmap {Image "r13.blp",}}` + r13EmitterMDL(0, "Unshaded, ModelSpace,", "Blend", 48, 0) + r13EmitterMDL(1, "Unshaded, ModelSpace,", "Additive", 32, 0) + `PivotPoints 2 {{0,0,0},{0,0,0},}`
	d, err := mdx.CompilePRE2([]byte(src), mdx.ClassicCompileOptions{Format: mdx.ClassicTextMDL, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal(err)
	}
	a.PRE2 = d
	a.PRE2Textures = append(a.PRE2Textures, PRE2TextureBinding{SourceOrdinal: 1, Binding: a.PRE2Textures[0].Binding})
	s.Models = []ModelAsset{a}
	s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()}}
	rt := R13TestRuntimeFor(t, s.DocID, []ModelAsset{a}, []uint64{101})
	rt.Publish(t, 101, identity(), .25, 0)
	return s, rt
}

// 逐draw核：Run按页内FirstIndex取回的顶点序列与该draw自有quad逐个相同。
func r86bCheckPackedRuns(t *testing.T, r *Renderer, f *fakeResources, p rendering.SceneFramePacket) rendering.SceneResourceRef {
	t.Helper()
	page := p.Lease.(*modelPageLease).page
	var shared rendering.SceneResourceRef
	draws := 0
	for _, q := range r.modelFrame.q24 {
		d := q.pre2
		if d == nil || len(d.indices) == 0 {
			continue
		}
		g, ok := page.pre2Geometry[d.hash]
		if !ok || !g.ref.Valid() {
			t.Fatal("PRE2 draw未登记页几何")
		}
		if shared.Valid() && g.ref != shared {
			t.Fatal("同页PRE2 draw没有共用一份几何", g.ref, shared)
		}
		shared = g.ref
		found := 0
		for _, run := range p.Passes[0].Runs {
			if run.Geometry != g.ref || run.FirstIndex != g.first {
				continue
			}
			found++
			if run.IndexCount != uint32(len(d.indices)) || run.VertexOffset != 0 {
				t.Fatal("PRE2 Run的索引范围不同", run, len(d.indices))
			}
			body := f.geometry[g.ref]
			for i, at := range d.indices {
				if body.vertices[body.indices[run.FirstIndex+uint32(i)]] != d.vertices[at] {
					t.Fatal("页内顶点与draw自有quad不同", i)
				}
			}
		}
		if found != 1 {
			t.Fatal("PRE2 draw没有唯一Run", found)
		}
		draws++
	}
	if draws < 2 {
		t.Fatal("夹具没有出两个PRE2 draw", draws)
	}
	return shared
}

func TestR86bPRE2PagePacksDrawsIntoOneGeometry(t *testing.T) {
	t.Run("去重次序和精确正文", func(t *testing.T) {
		r, resources := testRenderer(t, 5)
		defer r.Close()
		// quad正文取自R86c固定夹具；本例直接测试合页消费者的去重与拼接次序。
		aVertices, aIndices := r86cQuad(1)
		bVertices, bIndices := r86cQuad(2)
		moreVertices, moreIndices := r86cQuad(3)
		bVertices = append(bVertices, moreVertices...)
		for _, index := range moreIndices {
			bIndices = append(bIndices, index+4)
		}
		// 沿testScene已登记的模型纹理Key2补全绑定，不新增纹理或改几何金值。
		binding := ModelTextureBinding{Texture: AssetKey{2}}
		a := &pre2Draw{hash: AssetKey{1}, binding: binding, vertices: aVertices, indices: aIndices}
		b := &pre2Draw{hash: AssetKey{2}, binding: binding, vertices: bVertices, indices: bIndices}
		empty := &pre2Draw{hash: AssetKey{3}, binding: binding, vertices: aVertices}
		frame := &classicFrame{q24: []modelRecord24{{pre2: b}, {}, {pre2: empty}, {pre2: a}, {pre2: b}}}
		page := &modelPacketPage{}
		calls := resources.geometryCalls
		if err := r.preparePRE2Page(page, frame); err != nil {
			t.Fatal(err)
		}
		ga, gb := page.pre2Geometry[a.hash], page.pre2Geometry[b.hash]
		if resources.geometryCalls != calls+1 || len(page.pre2Geometry) != 2 || !ga.ref.Valid() || ga.ref != gb.ref || gb.first != 0 || gb.count != 12 || ga.first != 12 || ga.count != 6 {
			t.Fatal("合页去重、登记次数或首索引不同", resources.geometryCalls-calls, ga, gb)
		}
		body := resources.geometry[ga.ref]
		wantIndices := []uint32{0, 1, 2, 3, 2, 1, 4, 5, 6, 7, 6, 5, 8, 9, 10, 11, 10, 9}
		wantPositions := [12][3]float32{{2, 0, 4}, {2, 1, 4}, {2, 2, 4}, {2, 3, 4}, {3, 0, 6}, {3, 1, 6}, {3, 2, 6}, {3, 3, 6}, {1, 0, 2}, {1, 1, 2}, {1, 2, 2}, {1, 3, 2}}
		if len(body.vertices) != 12 || !reflect.DeepEqual(body.indices, wantIndices) {
			t.Fatal("合页顶点数量或索引不同", len(body.vertices), body.indices)
		}
		for i, vertex := range body.vertices {
			if vertex.Position != wantPositions[i] || vertex.UV0 != ([2]float32{float32(i % 4), wantPositions[i][0]}) {
				t.Fatal("合页顶点或图集正文不同", i, vertex)
			}
		}
		wantBytes := uint64(12)*uint64(unsafe.Sizeof(rendering.Vertex{})) + 18*4
		if page.pre2Bytes != wantBytes {
			t.Fatal("合页字节账不同", page.pre2Bytes, wantBytes)
		}
		if err := r.preparePRE2Page(page, frame); err != nil || resources.geometryCalls != calls+1 || page.pre2Geometry[a.hash] != ga || page.pre2Geometry[b.hash] != gb {
			t.Fatal("相同集合没有复用原页", err)
		}
		if err := r.preparePRE2Page(page, &classicFrame{}); err != nil || len(page.pre2Geometry) != 0 {
			t.Fatal("空集合未清理原页", err)
		}
		if _, retired := resources.retired[ga.ref]; !retired {
			t.Fatal("空集合未退休原合页")
		}
	})

	s, rt := r86bTwoEmitterScene(t)
	r, f := r13Open(t, s)
	calls := f.geometryCalls
	r13Prepare(t, r, rt)
	first := r13Freeze(t, r)
	if f.geometryCalls != calls+1 {
		t.Fatal("一页多draw应只登记一次几何", f.geometryCalls-calls)
	}
	oldRef := r86bCheckPackedRuns(t, r, f, first)
	t.Logf("单页PRE2 draw=%d 几何登记=%d", r.Status().PRE2.Draws, f.geometryCalls-calls)
	oldBody := f.geometry[oldRef]
	oldVertices := append([]rendering.Vertex(nil), oldBody.vertices...)

	// 旧页仍在途：新样本走另一页并另建一份几何，旧几何正文不被改写或提前退休。
	world := identity()
	world[12] = 64
	rt.Publish(t, 101, world, .25, 0)
	calls = f.geometryCalls
	r13Prepare(t, r, rt)
	second := r13Freeze(t, r)
	if f.geometryCalls != calls+1 {
		t.Fatal("第二页多draw应只登记一次几何", f.geometryCalls-calls)
	}
	nextRef := r86bCheckPackedRuns(t, r, f, second)
	if nextRef == oldRef || !reflect.DeepEqual(f.geometry[oldRef].vertices, oldVertices) {
		t.Fatal("新样本改写了在途旧页几何")
	}
	if _, retired := f.retired[oldRef]; retired {
		t.Fatal("在途旧页几何提前退休")
	}
	for _, p := range []rendering.SceneFramePacket{first, second} {
		completeTestFrame(r, p)
		presentTestFrame(r, p)
		p.Lease.Release()
	}
	// 首页被复用且draw集合不同：整页几何一次退休。
	r13Prepare(t, r, rt)
	third := r13Freeze(t, r)
	if third.Lease.(*modelPageLease).page != first.Lease.(*modelPageLease).page {
		t.Fatal("夹具未复用首页")
	}
	if _, retired := f.retired[oldRef]; !retired {
		t.Fatal("复用页后旧整页几何未退休")
	}
	completeTestFrame(r, third)
	presentTestFrame(r, third)
	third.Lease.Release()
}

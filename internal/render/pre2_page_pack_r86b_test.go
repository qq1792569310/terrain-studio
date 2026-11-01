package render

import (
	"reflect"
	"testing"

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

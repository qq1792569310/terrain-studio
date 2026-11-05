package render

import (
	"bytes"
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

// 从真实packet的绑定和direct run取回紧凑输入序列；只解码已上传9word，不登记假几何。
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
		if !ok || !g.ref.Valid() || !r112DrawMatches(page, d) {
			t.Fatal("PRE2 draw未冻结完整stream")
		}
		if shared.Valid() && g.ref != shared {
			t.Fatal("小页PRE2 draw未共用一份stream")
		}
		shared = g.ref
		found := 0
		for _, run := range p.Passes[0].Runs {
			if r112RunMatches(page, run, g.ref, g.first, g.count) {
				found++
				if run.VertexCount != uint32(len(d.indices)) || run.VertexOffset != 0 {
					t.Fatal("PRE2 direct范围不同", run)
				}
			}
		}
		if found != 1 {
			t.Fatal("PRE2 draw没有唯一Run", found)
		}
		draws++
	}
	if draws < 2 {
		t.Fatal("夹具没有两个PRE2 draw", draws)
	}
	return shared
}

func TestR86bPRE2PagePacksDrawsIntoOneGeometry(t *testing.T) {
	t.Run("去重次序和精确正文", func(t *testing.T) {
		r, resources := testRenderer(t, 5)
		defer r.Close()
		av, ai := r86cQuad(1)
		bv, bi := r86cQuad(2)
		cv, ci := r86cQuad(3)
		bv = append(bv, cv...)
		for _, i := range ci {
			bi = append(bi, i+4)
		}
		binding := ModelTextureBinding{Texture: AssetKey{2}}
		a := &pre2Draw{hash: AssetKey{1}, binding: binding, vertices: r117Compact(av), indices: ai}
		b := &pre2Draw{hash: AssetKey{2}, binding: binding, vertices: r117Compact(bv), indices: bi}
		frame := &classicFrame{q24: []modelRecord24{{pre2: b}, {}, {pre2: &pre2Draw{hash: AssetKey{3}, binding: binding, vertices: r117Compact(av)}}, {pre2: a}, {pre2: b}}}
		page, err := r.acquireModelPage()
		if err != nil {
			t.Fatal(err)
		}
		defer r.releaseModelPage(page)
		calls := resources.geometryCalls
		if err = r.preparePRE2Page(page, frame); err != nil {
			t.Fatal(err)
		}
		ga, gb := page.pre2Geometry[a.hash], page.pre2Geometry[b.hash]
		if resources.geometryCalls != calls || len(page.pre2Geometry) != 2 || !ga.ref.Valid() || ga.ref != gb.ref || gb.first != 0 || gb.count != 12 || ga.first != 12 || ga.count != 6 {
			t.Fatal("合页去重/stream首项不同", ga, gb)
		}
		body := r112Body(page, ga.ref)
		wantIndices := []uint32{0, 1, 2, 3, 2, 1, 4, 5, 6, 7, 6, 5, 8, 9, 10, 11, 10, 9}
		wantPositions := [12][3]float32{{2, 0, 4}, {2, 1, 4}, {2, 2, 4}, {2, 3, 4}, {3, 0, 6}, {3, 1, 6}, {3, 2, 6}, {3, 3, 6}, {1, 0, 2}, {1, 1, 2}, {1, 2, 2}, {1, 3, 2}}
		if len(body.vertices) != 12 || !reflect.DeepEqual(body.indices, wantIndices) {
			t.Fatal("合页顶点数或WORD不同", body.indices)
		}
		for i, v := range body.vertices {
			if v.Position != wantPositions[i] || v.UV0 != ([2]float32{float32(i % 4), wantPositions[i][0]}) {
				t.Fatal("原顶点/UV字面改变", i, v)
			}
		}
		if page.pre2Bytes != pre2StreamBytes(12*36+18*4) {
			t.Fatal("完整Source/mirror/flight份数漏记", page.pre2Bytes)
		}
		revision := page.pre2Revision
		if err = r.preparePRE2Page(page, frame); err != nil || resources.geometryCalls != calls || !reflect.DeepEqual(page.pre2Geometry[a.hash], ga) || !reflect.DeepEqual(page.pre2Geometry[b.hash], gb) || page.pre2Revision != revision {
			t.Fatal("相同集合未复用原流", err)
		}
		if err = r.preparePRE2Page(page, &classicFrame{}); err != nil || len(page.pre2Geometry) != 0 || page.pre2Active != 0 {
			t.Fatal("零quad仍提交旧流", err)
		}
		if _, retired := resources.retired[ga.ref]; retired {
			t.Fatal("空集合不应冒退休仍可复用的页容量")
		}
	})
	s, rt := r86bTwoEmitterScene(t)
	r, f := r13Open(t, s)
	calls := f.geometryCalls
	r13Prepare(t, r, rt)
	first := r13Freeze(t, r)
	if f.geometryCalls != calls {
		t.Fatal("PRE2仍CreateGeometry", f.geometryCalls-calls)
	}
	oldRef := r86bCheckPackedRuns(t, r, f, first)
	oldPage := first.Lease.(*modelPageLease).page
	old := append([]byte(nil), r112Source(oldPage, oldRef)...)
	world := identity()
	world[12] = 64
	rt.Publish(t, 101, world, .25, 0)
	r13Prepare(t, r, rt)
	second := r13Freeze(t, r)
	nextRef := r86bCheckPackedRuns(t, r, f, second)
	if nextRef == oldRef || !bytes.Equal(old, r112Source(oldPage, oldRef)) || f.geometryCalls != calls {
		t.Fatal("新样本共享旧busy流或仍登记几何")
	}
	if _, retired := f.retired[oldRef]; retired {
		t.Fatal("旧busy页提前退休")
	}
	for _, p := range []rendering.SceneFramePacket{first, second} {
		completeTestFrame(r, p)
		presentTestFrame(r, p)
		p.Lease.Release()
	}
	r13Prepare(t, r, rt)
	third := r13Freeze(t, r)
	if third.Lease.(*modelPageLease).page != oldPage {
		t.Fatal("夹具未复用首页")
	}
	if _, retired := f.retired[oldRef]; !retired {
		t.Fatal("真实增长后旧buffer未退休")
	}
	completeTestFrame(r, third)
	presentTestFrame(r, third)
	third.Lease.Release()
}

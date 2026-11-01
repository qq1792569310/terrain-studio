package render

import (
	"testing"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

func r86Mesh(base matrix.Float, n int) ([]rendering.Vertex, []uint32) {
	v := make([]rendering.Vertex, n)
	for i := range v {
		v[i].Position.SetX(base + matrix.Float(i))
	}
	idx := make([]uint32, 0, 3*(n-2))
	for i := 0; i+2 < n; i++ {
		idx = append(idx, uint32(i), uint32(i+1), uint32(i+2))
	}
	return v, idx
}

// R86Test把捕获后的共享页run还原为登记时的虚Ref与成员内起点，供按登记Ref核draw的GPU门助手使用。
// 页内成员按登记序排列、起点递增：取起点不超过run.FirstIndex的最后一个在册成员。页封存后不留索引，
// 这里不核成员长度；调用方再按自己登记的几何核Ref、起点与索引数。
// 没有打包器或run不在页上时原样返回。只用于capture后、成员退休前的包。
func R86TestLogicalRun(t testing.TB, r *Renderer, run rendering.SceneDrawRun) rendering.SceneDrawRun {
	t.Helper()
	if r.packer == nil {
		return run
	}
	p := r.packer
	p.mu.Lock()
	defer p.mu.Unlock()
	var page *packedPage
	for _, m := range p.members {
		if m.page.ref == run.Geometry {
			page = m.page
			break
		}
	}
	if page == nil {
		return run
	}
	for i := len(page.members) - 1; i >= 0; i-- {
		m, ok := p.members[page.members[i]]
		if !ok || m.firstIndex > run.FirstIndex {
			continue
		}
		run.Geometry = rendering.SceneResourceRef{Slot: page.members[i], Generation: 1, Epoch: packedEpoch}
		run.FirstIndex -= m.firstIndex
		return run
	}
	t.Fatal("共享页run找不到在册成员", run)
	return run
}

// 地表族小网格共享一页并按页内基点改写索引；模型geoset保持独立；页在全部成员退休后才退休。
func TestR86GeometryPackerSharesPageAndRetiresLast(t *testing.T) {
	f := newFakeResources()
	p := newGeometryPacker(f)
	var refs []rendering.SceneResourceRef
	for n, key := range []string{"v3/7/chunk/0/1/0", "v3/7/cliff/3/2", "v3/7/shade-geometry/0/3"} {
		v, i := r86Mesh(matrix.Float(100*n), 4+n)
		ref, err := p.CreateGeometry(key, v, i)
		if err != nil || ref.Epoch != packedEpoch {
			t.Fatal("地表族应进入打包页", key, ref, err)
		}
		refs = append(refs, ref)
	}
	v, i := r86Mesh(900, 3)
	model, err := p.CreateGeometry("v3/classic/abcd/geo/1", v, i)
	if err != nil || model.Epoch == packedEpoch || f.geometryCalls != 1 {
		t.Fatal("模型geoset应独立分配且不等页封存", model, f.geometryCalls, err)
	}
	packet := rendering.SceneFramePacket{Passes: []rendering.ScenePassPacket{{Runs: []rendering.SceneDrawRun{{Geometry: refs[0], IndexCount: 6}, {Geometry: refs[1], IndexCount: 9}, {Geometry: model, IndexCount: 3}, {Geometry: refs[2], FirstIndex: 3, IndexCount: 9}}}}}
	if err = p.translate(&packet); err != nil || f.geometryCalls != 2 {
		t.Fatal("首帧应只封存一页", f.geometryCalls, err)
	}
	runs := packet.Passes[0].Runs
	page := runs[0].Geometry
	if runs[1].Geometry != page || runs[3].Geometry != page || runs[2].Geometry != model || page.Epoch == packedEpoch {
		t.Fatal("同页成员应换成同一页几何", runs)
	}
	body := f.geometry[page]
	if len(body.vertices) != 4+5+6 || len(body.indices) != 6+9+12 {
		t.Fatal("页正文长度", len(body.vertices), len(body.indices))
	}
	// 每个run解出的顶点序列须与原网格逐一相同。
	for n, want := range []struct {
		run   rendering.SceneDrawRun
		base  matrix.Float
		local []uint32
	}{{runs[0], 0, []uint32{0, 1, 2, 1, 2, 3}}, {runs[1], 100, []uint32{0, 1, 2, 1, 2, 3, 2, 3, 4}}, {runs[3], 200, []uint32{1, 2, 3, 2, 3, 4, 3, 4, 5}}} {
		for k := uint32(0); k < want.run.IndexCount; k++ {
			got := body.vertices[body.indices[want.run.FirstIndex+k]].Position.X()
			if got != want.base+matrix.Float(want.local[k]) {
				t.Fatal("页内索引改写错误", n, k, got)
			}
		}
	}
	for n, ref := range refs {
		if err = p.Retire(ref, uint64(10+n)); err != nil {
			t.Fatal(err)
		}
		if _, retired := f.retired[page]; retired != (n == len(refs)-1) {
			t.Fatal("页应在最后一个成员退休时才退休", n)
		}
	}
	if f.retired[page] != 12 {
		t.Fatal("页退休序号应取成员最大值", f.retired[page])
	}
	if err = p.Retire(refs[0], 13); err == nil {
		t.Fatal("重复退休应报错")
	}
	// 新网格进入新页，不改写已封存页。
	v, i = r86Mesh(0, 3)
	next, err := p.CreateGeometry("v3/7/water/1/0/9", v, i)
	if err != nil || next.Epoch != packedEpoch || f.geometryCalls != 2 {
		t.Fatal("封存后新网格应进开放页", err)
	}
}

// 生产冻结入口：冷帧与地形编辑后的帧，打包与独立分配解出的每个run顶点序列一致；
// 包里不留虚Ref，编辑后的帧也不引用已退休的页。
func TestR86PackedFrameMatchesUnpacked(t *testing.T) {
	positions := func(packed bool) ([2][][]matrix.Float, int) {
		f := newFakeResources()
		var owner resourceOwner = f
		var packer *geometryPacker
		if packed {
			packer = newGeometryPacker(f)
			owner = packer
		}
		r := newRenderer(owner, 701)
		r.packer = packer
		r.camera = f.ref()
		if err := r.SetView(testView()); err != nil {
			t.Fatal(err)
		}
		if err := r.Open(r6Scene(t, r6FixtureOptions{layers: 1})); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Close() }()
		var out [2][][]matrix.Float
		for step := range out {
			if step == 1 {
				if err := r.Apply(r6Delta(r, 4*9+4, 64)); err != nil {
					t.Fatal(err)
				}
			}
			p := r6Packet(t, r)
			for _, run := range p.Passes[0].Runs {
				if run.Geometry.Epoch == packedEpoch {
					t.Fatal("冻结包残留虚Ref", step)
				}
				g, ok := f.geometry[run.Geometry]
				if !ok {
					continue
				}
				if _, retired := f.retired[run.Geometry]; retired {
					t.Fatal("帧引用了已退休的几何", step)
				}
				var seq []matrix.Float
				for k := uint32(0); k < run.IndexCount; k++ {
					v := g.vertices[g.indices[run.FirstIndex+k]]
					seq = append(seq, v.Position.X(), v.Position.Y(), v.Position.Z(), v.UV0.X(), v.UV0.Y())
				}
				out[step] = append(out[step], seq)
			}
			p.Lease.Release()
		}
		return out, f.geometryCalls
	}
	plain, plainCalls := positions(false)
	packed, packedCalls := positions(true)
	for step := range plain {
		if len(plain[step]) == 0 || len(plain[step]) != len(packed[step]) {
			t.Fatal("run数不同", step, len(plain[step]), len(packed[step]))
		}
		for n := range plain[step] {
			if len(plain[step][n]) != len(packed[step][n]) {
				t.Fatal("run顶点数不同", step, n)
			}
			for k := range plain[step][n] {
				if plain[step][n][k] != packed[step][n][k] {
					t.Fatal("打包后顶点序列不同", step, n, k)
				}
			}
		}
	}
	if packedCalls >= plainCalls {
		t.Fatal("打包未减少FW几何分配", plainCalls, packedCalls)
	}
	t.Logf("FW几何分配：独立=%d 打包=%d", plainCalls, packedCalls)
}

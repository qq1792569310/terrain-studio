package render

import (
	"reflect"
	"testing"
	"unsafe"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

// R86c：整页合并几何内取回本draw的段并核其等于draw自有正文：段内索引须为“局部索引+同一顶点基址”，
// 且基址起的顶点逐个等于draw顶点。基址取段首，不假定局部索引从0起。
func pagedDrawMatches(vertices []rendering.Vertex, indices []uint32, first, count uint32, ownVertices []rendering.Vertex, ownIndices []uint32) bool {
	if count != uint32(len(ownIndices)) || uint64(first)+uint64(count) > uint64(len(indices)) || len(ownIndices) == 0 || indices[first] < ownIndices[0] {
		return false
	}
	base := indices[first] - ownIndices[0]
	if uint64(base)+uint64(len(ownVertices)) > uint64(len(vertices)) {
		return false
	}
	for i, at := range ownIndices {
		if indices[first+uint32(i)] != base+at {
			return false
		}
	}
	return reflect.DeepEqual(vertices[base:base+uint32(len(ownVertices))], ownVertices)
}

func r86cQuad(seed float32) ([]rendering.Vertex, []uint32) {
	v := make([]rendering.Vertex, 4)
	for i := range v {
		v[i].Position = matrix.Vec3{seed, float32(i), seed * 2}
		v[i].UV0 = matrix.Vec2{float32(i), seed}
	}
	return v, []uint32{0, 1, 2, 3, 2, 1}
}

// RIBB：本页全部strip只登记一份几何，每strip经FirstIndex取回自身；同集合复用不登记，换集合整页退休旧Ref。
func TestR86cRibbonPagePacksStripsIntoOneGeometry(t *testing.T) {
	r, f := testRenderer(t, 5)
	var texture AssetKey
	for key := range r.scene.textures {
		texture = key
		break
	}
	layer := ribbonLayerDraw{binding: RibbonTextureBinding{Binding: ModelTextureBinding{Texture: texture}}}
	strip := func(seed float32, n int) *ribbonDraw {
		d := &ribbonDraw{layers: []ribbonLayerDraw{layer}, hash: AssetKey{byte(seed)}}
		for i := 0; i < n; i++ {
			d.vertices = append(d.vertices, rendering.Vertex{Position: matrix.Vec3{seed, float32(i), 0}})
			d.indices = append(d.indices, uint32(i))
		}
		return d
	}
	a, b := strip(1, 6), strip(2, 10)
	page := &modelPacketPage{}
	frame := &classicFrame{q24: []modelRecord24{{ribbon: a}, {ribbon: b}, {ribbon: a}}}
	calls := f.geometryCalls
	if err := r.prepareRibbonPage(page, frame); err != nil {
		t.Fatal(err)
	}
	ga, gb := page.ribbonGeometry[a.hash], page.ribbonGeometry[b.hash]
	if f.geometryCalls != calls+1 || len(page.ribbonGeometry) != 2 || ga.ref != gb.ref || !ga.ref.Valid() {
		t.Fatal("单页RIBB未合成一份几何", f.geometryCalls-calls, len(page.ribbonGeometry))
	}
	body := f.geometry[ga.ref]
	if !pagedDrawMatches(body.vertices, body.indices, ga.first, ga.count, a.vertices, a.indices) || !pagedDrawMatches(body.vertices, body.indices, gb.first, gb.count, b.vertices, b.indices) {
		t.Fatal("页内strip段不等于自有正文", ga, gb)
	}
	if want := uint64(len(a.vertices)+len(b.vertices))*uint64(unsafe.Sizeof(rendering.Vertex{})) + uint64(len(a.indices)+len(b.indices))*4; page.ribbonBytes != want {
		t.Fatal("页字节未按strip累计", page.ribbonBytes, want)
	}
	var pass rendering.ScenePassPacket
	if err := r.appendRibbonRuns(&pass, page, b); err != nil {
		t.Fatal(err)
	}
	if len(pass.Runs) != 1 || pass.Runs[0].Geometry != gb.ref || pass.Runs[0].FirstIndex != gb.first || pass.Runs[0].IndexCount != uint32(len(b.indices)) {
		t.Fatal("RIBB run未带页内首索引", pass.Runs)
	}
	calls = f.geometryCalls
	if err := r.prepareRibbonPage(page, frame); err != nil || f.geometryCalls != calls || page.ribbonGeometry[a.hash] != ga {
		t.Fatal("同strip集合未原样复用", err, f.geometryCalls-calls)
	}
	if _, retired := f.retired[ga.ref]; retired {
		t.Fatal("复用时误退休整页")
	}
	c := strip(3, 4)
	if err := r.prepareRibbonPage(page, &classicFrame{q24: []modelRecord24{{ribbon: a}, {ribbon: c}}}); err != nil {
		t.Fatal(err)
	}
	if _, retired := f.retired[ga.ref]; !retired || f.geometryCalls != calls+1 || len(page.ribbonGeometry) != 2 || page.ribbonGeometry[a.hash].ref == ga.ref {
		t.Fatal("换strip集合未整页换新", f.geometryCalls-calls, len(page.ribbonGeometry))
	}
}

// 天气：同hash只收一次；run按页内首索引取回本draw；同集合复用，空集合退休整页。
func TestR86cWeatherPagePacksDrawsIntoOneGeometry(t *testing.T) {
	r, f := testRenderer(t, 5)
	draw := func(seed float32) *weatherDraw {
		v, i := r86cQuad(seed)
		return &weatherDraw{vertices: v, indices: i, hash: AssetKey{byte(seed)}}
	}
	a, b := draw(1), draw(2)
	frame := &weatherFrame{draws: []*weatherDraw{a, b, a}}
	needed := map[AssetKey]bool{a.hash: true, b.hash: true}
	page := &modelPacketPage{}
	calls := f.geometryCalls
	if err := r.packWeatherPage(page, frame, needed); err != nil {
		t.Fatal(err)
	}
	ga, gb := page.weatherGeometry[a.hash], page.weatherGeometry[b.hash]
	body := f.geometry[ga.ref]
	if f.geometryCalls != calls+1 || ga.ref != gb.ref || len(body.indices) != 12 || !pagedDrawMatches(body.vertices, body.indices, ga.first, ga.count, a.vertices, a.indices) || !pagedDrawMatches(body.vertices, body.indices, gb.first, gb.count, b.vertices, b.indices) {
		t.Fatal("天气页未合成一份几何或段不等于自有正文", f.geometryCalls-calls, ga, gb, len(body.indices))
	}
	if err := r.packWeatherPage(page, frame, needed); err != nil || f.geometryCalls != calls+1 {
		t.Fatal("同天气集合未复用", err)
	}
	if err := r.packWeatherPage(page, &weatherFrame{}, map[AssetKey]bool{}); err != nil || len(page.weatherGeometry) != 0 {
		t.Fatal("空天气集合未清页", err)
	}
	if _, retired := f.retired[ga.ref]; !retired {
		t.Fatal("空天气集合未退休整页")
	}
}

// 贴地splat：共享网格只收一次、空网格不收；集合相同复用，换网格整页换新。
func TestR86cGroundSplatPagePacksMeshesIntoOneGeometry(t *testing.T) {
	r, f := testRenderer(t, 5)
	mesh := func(seed float32) *groundSplatMesh {
		v, i := r86cQuad(seed)
		return &groundSplatMesh{vertices: v, indices: i, hash: AssetKey{byte(seed)}}
	}
	a, b := mesh(1), mesh(2)
	empty := &groundSplatMesh{hash: AssetKey{9}}
	draws := []groundSplatDraw{{mesh: a}, {mesh: b}, {mesh: a}, {mesh: empty}}
	page := &modelPacketPage{}
	calls := f.geometryCalls
	if err := r.packGroundSplatPage(page, draws); err != nil {
		t.Fatal(err)
	}
	ga, gb := page.splatGeometry[a.hash], page.splatGeometry[b.hash]
	body := f.geometry[ga.ref]
	if f.geometryCalls != calls+1 || len(page.splatGeometry) != 2 || ga.ref != gb.ref || !pagedDrawMatches(body.vertices, body.indices, ga.first, ga.count, a.vertices, a.indices) || !pagedDrawMatches(body.vertices, body.indices, gb.first, gb.count, b.vertices, b.indices) {
		t.Fatal("splat页未合成一份几何或段不等于自有网格", f.geometryCalls-calls, len(page.splatGeometry))
	}
	if err := r.packGroundSplatPage(page, draws[:2]); err != nil || f.geometryCalls != calls+1 {
		t.Fatal("同网格集合未复用", err)
	}
	c := mesh(3)
	if err := r.packGroundSplatPage(page, []groundSplatDraw{{mesh: a}, {mesh: c}}); err != nil || f.geometryCalls != calls+2 || page.splatGeometry[c.hash].ref == ga.ref {
		t.Fatal("换网格未整页换新", err)
	}
	if _, retired := f.retired[ga.ref]; !retired {
		t.Fatal("换网格未退休旧整页")
	}
}

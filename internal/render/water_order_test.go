package render

import (
	"math"
	"reflect"
	"testing"
)

func TestR5WaterActivePredicatesAndCameraMapping(t *testing.T) {
	scope, e := makeWaterScope(testView())
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 40; i++ {
		c := &waterChunk{min: [3]float32{float32(i*40 - 800), -100, -10}, max: [3]float32{float32(i*40 - 700), 100, 10}}
		if got, want := scope.accepts(c), r5ReferenceActive(c, scope); got != want {
			t.Fatal("原两门独立参考不同", i, got, want)
		}
	}
	base := waterScope{rect: [4]float32{-1, -1, 1, 1}}
	for i := range base.planes {
		base.planes[i] = [4]float32{0, 0, 0, -1}
	}
	c := &waterChunk{min: [3]float32{-2, -2, -2}, max: [3]float32{2, 2, 2}}
	if !base.accepts(c) {
		t.Fatal("原双门内部未接受")
	}
	base.rect[0] = 2
	if base.accepts(c) {
		t.Fatal("矩形切线0被纳入")
	}
	base.rect[0] = -1
	base.planes[0] = [4]float32{1, 0, 0, 2}
	if base.accepts(c) {
		t.Fatal("选角平面值0被纳入")
	}
	base.planes[0][3] = math.Nextafter32(2, 0)
	if !base.accepts(c) {
		t.Fatal("负值被epsilon误拒")
	}
	// 不复用紧水面AABB：此范围位于源一格halo且水geometry为空，仍应接纳。
	r, _ := r4Open(t, r5Scene(9, false))
	defer r.Close()
	c = r.scene.water.chunks[0]
	if c.min[0] != r.scene.terrain.source.Center[0]-128 || c.max[0] != r.scene.terrain.source.Center[0]+640 || c.center[0] != r.scene.terrain.source.Center[0]+256 {
		t.Fatal("源footprint/halo/排序中心不同", c)
	}
	v := testView()
	v.Projection = [16]float32{}
	if _, e = makeWaterScope(v); e == nil {
		t.Fatal("坏scope被成功发布")
	}
}

func TestR5WaterSharedQueueNativePrefix(t *testing.T) {
	d := WaterDefinition{Key: AssetKey{9}, Frames: []WaterTextureSlot{{Texture: AssetKey{8}, Profile: WaterSlotOrdinary}}}
	w := &waterData{catalog: AssetKey{7}, types: []waterType{{definition: d}}}
	for i := 0; i < 10003; i++ {
		w.chunks = append(w.chunks, &waterChunk{index: i, min: [3]float32{-1, -1, -1}, max: [3]float32{1, 1, 1}, geometry: make([]waterGeometry, 1)})
	}
	p := WaterFrameInput{CatalogHash: w.catalog, Types: []WaterPhaseState{{Definition: d.Key, Direction: [3]int32{1, 1, 1}}}}
	r := newRenderer(newFakeResources(), 1)
	r.view = testView()
	r.view.NativeCamera.Eye = [3]float32{0, 0, 1000}
	r.scene = &sceneData{water: w}
	f := &classicFrame{}
	if e := r.prepareWaterFrame(&p, f); e != nil {
		t.Fatal(e)
	}
	if len(f.q24) != 10000 || f.stats.Queue24Collected != 10003 || f.water.stats.QueueAccepted != 10000 {
		t.Fatal("空水块未保共同前缀/统计", len(f.q24), f.stats, f.water.stats)
	}
	for i, record := range f.q24 {
		if record.words != ([6]uint32{5, 0xffffff9c, math.Float32bits(1000000), 0x57415452, uint32(i + 1), 0}) || record.water == nil {
			t.Fatal("原240B producer实际word不符", i, record.words)
		}
	}
	// 原固定CRT独立实现对同一原20/24B字序排序；不调用生产compare24生成期望。
	idx := make([]int, len(f.q24))
	for i := range idx {
		idx[i] = i
	}
	referenceCRT(idx, func(a, b int) int {
		pa, pb := int32(f.q24[a].words[1]), int32(f.q24[b].words[1])
		if pa < pb {
			return -1
		}
		if pa > pb {
			return 1
		}
		if math.Float32frombits(f.q24[a].words[2]) >= math.Float32frombits(f.q24[b].words[2]) {
			return -1
		}
		return 1
	})
	sorted := sorted24(f.q24)
	for i, j := range idx {
		if sorted[i].words != f.q24[j].words {
			t.Fatal("共同24B固定CRT字序不同", i)
		}
	}
	// 类型倒序，每类型内仍源chunk序，不能按水geometry有无先滤。
	w.chunks = w.chunks[:3]
	d2 := d
	d2.Key = AssetKey{10}
	d2.TypeIndex = 1
	w.types = append(w.types, waterType{definition: d2})
	for _, c := range w.chunks {
		c.geometry = make([]waterGeometry, 2)
	}
	p.Types = append(p.Types, WaterPhaseState{Definition: d2.Key, Direction: [3]int32{1, 1, 1}})
	f = &classicFrame{}
	if e := r.prepareWaterFrame(&p, f); e != nil {
		t.Fatal(e)
	}
	want := [][2]uint32{{1, 1}, {2, 1}, {3, 1}, {1, 0}, {2, 0}, {3, 0}}
	var got [][2]uint32
	for _, q := range f.q24 {
		got = append(got, [2]uint32{q.words[4], q.words[5]})
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("type倒序/source序不同", got)
	}
	// 两种消费者进入同一个排序流，负priority不能被水末尾pass改写。
	f.q24 = append(f.q24, modelRecord24{words: [6]uint32{0, 0xffffff38, 0, 55, 0, 0}}, modelRecord24{words: [6]uint32{0, 0, 0, 66, 0, 0}})
	q := sorted24(f.q24)
	if q[0].words[3] != 55 || q[len(q)-1].words[3] != 66 {
		t.Fatal("水没有同模型共享priority域")
	}
}

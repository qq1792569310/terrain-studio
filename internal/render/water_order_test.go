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
	t.Run("非方离轴透视与独立六面", func(t *testing.T) {
		actual, err := makeWaterScope(r5ReferencePerspectiveView())
		if err != nil {
			t.Fatal(err)
		}
		wanted := r5ReferencePerspectiveScope()
		if actual != wanted {
			t.Fatal("透视scope不同于事前独立解析值", actual, wanted)
		}
		cases := []struct {
			name    string
			tangent [3]float32
			axis    int
			inward  float32
		}{
			{"左面正系数", [3]float32{1408, -128, 256}, 0, -1},
			{"右面负系数", [3]float32{-1664, -128, 256}, 0, 1},
			{"下面负系数", [3]float32{256, -512, 256}, 1, 1},
			{"上面正系数", [3]float32{256, 1024, 256}, 1, -1},
			{"近面512", [3]float32{256, -128, 512}, 2, -1},
			{"远面1024", [3]float32{256, -128, 0}, 2, 1},
		}
		for _, test := range cases {
			t.Run(test.name, func(t *testing.T) {
				for _, offset := range []float32{0, 1, -1} {
					point := test.tangent
					point[test.axis] += offset * test.inward
					chunk := &waterChunk{min: point, max: point}
					want := offset > 0
					if got := actual.accepts(chunk); got != want || r5ReferenceActive(chunk, wanted) != want {
						t.Fatal("六面严格负域/切线0/外点身份不同", point, offset, got, want)
					}
				}
				inside, outside := test.tangent, test.tangent
				inside[test.axis] += test.inward
				outside[test.axis] -= test.inward
				box := &waterChunk{}
				for axis := 0; axis < 3; axis++ {
					box.min[axis], box.max[axis] = min(inside[axis], outside[axis]), max(inside[axis], outside[axis])
				}
				if !actual.accepts(box) || !r5ReferenceActive(box, wanted) {
					t.Fatal("跨面范围没有按实际系数取最小支持角", box)
				}
			})
		}
	})
	t.Run("末块保完整源footprint与真实短几何", func(t *testing.T) {
		partial, resources := r4Open(t, r5Scene(10, true))
		defer partial.Close()
		if len(partial.scene.water.chunks) != 9 {
			t.Fatal("9×9 tile没有保三行三列源块", len(partial.scene.water.chunks))
		}
		last := partial.scene.water.chunks[8]
		// 原writer截断(-576+32768)/128=251.5后解码为-640，不能沿author origin。
		if [2]float32(partial.scene.terrain.layout.AuthorOrigin()) != ([2]float32{-576, -576}) || [2]float32(partial.scene.terrain.layout.NativeOrigin()) != ([2]float32{-640, -640}) {
			t.Fatal("末块夹具没有区别author/native origin")
		}
		if last.index != 8 || last.min != ([3]float32{256, 256, 0}) || last.max != ([3]float32{1024, 1024, 32}) || last.center != ([3]float32{640, 640, 16}) || last.geometry[0].count != 6 {
			t.Fatal("末1×1 tile错误缩小原4×4源footprint或中心", last)
		}
		vertices := resources.geometry[last.geometry[0].ref].vertices
		if len(vertices) != 4 {
			t.Fatal("末真实短块没有完整quad", len(vertices))
		}
		for _, vertex := range vertices {
			if vertex.Position[0] < 384 || vertex.Position[0] > 512 || vertex.Position[2] < 384 || vertex.Position[2] > 512 {
				t.Fatal("源footprint扩展被错画成虚构几何", vertex.Position)
			}
		}
	})
	t.Run("坏scope经联合Prepare保持旧正文", func(t *testing.T) {
		input := r5Scene(9, true)
		joint, _ := r4Open(t, input)
		defer joint.Close()
		r5Prepare(t, joint, input, input.Water.Phase)
		previous, previousStatus := joint.modelFrame, joint.Status()
		previousPhase := append([]WaterPhaseState(nil), joint.scene.water.lastPhase...)
		previousBytes := joint.modelSnapshots.bytes
		cache := make(map[ObjectID]*modelSnapshot, len(joint.modelSnapshots.entries))
		for id, body := range joint.modelSnapshots.entries {
			cache[id] = body
		}
		broken := joint.view
		broken.Revision++
		broken.Projection = [16]float32{}
		if err := joint.SetView(broken); err != nil {
			t.Fatal("零投影未到达本次scope门", err)
		}
		ahead := input.Water.Phase
		ahead.Types = append([]WaterPhaseState(nil), ahead.Types...)
		ahead.Types[0].UpdateSerial, ahead.Types[0].Offset[0] = 1, .25
		request := r4Input(joint, r4Times{assets: input.Models})
		request.Water = &ahead
		if err := joint.PrepareModelFrame(request); err == nil {
			t.Fatal("坏scope经真实Prepare被接纳")
		}
		status := joint.Status()
		if joint.modelFrame != previous || !reflect.DeepEqual(previousPhase, joint.scene.water.lastPhase) || status.ReadySimulationRevision != previousStatus.ReadySimulationRevision || status.ReadySampleSerial != previousStatus.ReadySampleSerial || status.Models != previousStatus.Models || status.Water != previousStatus.Water || joint.modelSnapshots.bytes != previousBytes || len(joint.modelSnapshots.entries) != len(cache) {
			t.Fatal("坏scope部分发布联合frame、phase、ready或实际cache", status)
		}
		for id, body := range cache {
			if joint.modelSnapshots.entries[id] != body {
				t.Fatal("坏scope修改旧缓存正文", id)
			}
		}
	})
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
	t.Run("透视接纳保非连续源身份和原word", func(t *testing.T) {
		definition := WaterDefinition{Key: AssetKey{9}, Frames: []WaterTextureSlot{{Texture: AssetKey{8}, Profile: WaterSlotOrdinary}}}
		water := &waterData{catalog: AssetKey{7}, types: []waterType{{definition: definition}}}
		points := [][3]float32{{256, -128, 256}, {256, -128, 600}, {2000, -128, 256}, {512, 0, 128}, {256, -128, -64}, {-512, 256, 384}}
		for index, point := range points {
			water.chunks = append(water.chunks, &waterChunk{index: index, min: point, max: point, center: point, geometry: make([]waterGeometry, 1)})
		}
		renderer := newRenderer(newFakeResources(), 3)
		renderer.view = r5ReferencePerspectiveView()
		renderer.scene = &sceneData{water: water}
		phase := WaterFrameInput{CatalogHash: water.catalog, Types: []WaterPhaseState{{Definition: definition.Key, Direction: [3]int32{1, 1, 1}}}}
		frame := &classicFrame{}
		if err := renderer.prepareWaterFrame(&phase, frame); err != nil {
			t.Fatal(err)
		}
		wantIndices := []int{0, 3, 5}
		wantDistances := []float32{589824, 884736, 1146880}
		if len(frame.water.active) != 3 || len(frame.q24) != 3 || frame.water.stats.QueueCollected != 3 {
			t.Fatal("透视接纳集合不同于事前身份表", frame.water.stats, len(frame.q24))
		}
		for i, index := range wantIndices {
			want := [6]uint32{5, 0xffffff9c, math.Float32bits(wantDistances[i]), 0x57415452, uint32(index + 1), 0}
			if frame.water.active[i] != water.chunks[index] || frame.q24[i].words != want || frame.q24[i].water == nil {
				t.Fatal("透视非连续源序、空块或原24B word不同", i, frame.q24[i].words, want)
			}
		}
	})
}

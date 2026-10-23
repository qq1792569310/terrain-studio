package render

import (
	"encoding/binary"
	"math"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func TestR6CliffColdHotGeometryAndLocalClosure(t *testing.T) {
	s := r6Scene(t, r6FixtureOptions{size: 17, layers: 2})
	r, f := r6Open(t, s)
	oldState := r.TerrainState()
	oldChunks := append([]*cliffChunkGPU(nil), r.scene.cliffs.chunks...)
	// 第一个普通slot为cell(7,0)，BL的raw +48使内点(1/8,1/8)增12*49/64。
	d := r6Delta(r, 7, 48)
	if err := r.Apply(d); err != nil {
		t.Fatal(err)
	}
	next := r.TerrainState()
	geometry, err := next.ExportChunks([]cliff.ChunkID{1})
	if err != nil {
		t.Fatal(err)
	}
	p := geometry[0].Slots[0].Nodes[0].Position[0]
	if p != (cliff.Vec3{-112, -1008, 41.1875}) {
		t.Fatal("hot位置没有消费独立49/64双线性期望", p)
	}
	ground, err := next.Point(7)
	if err != nil || ground.Position[2] != 12 {
		t.Fatal("地表H7与cliff未同版", ground, err)
	}
	before, err := oldState.Point(7)
	if err != nil || before.Position[2] != 0 {
		t.Fatal("旧不可变point页被改", before, err)
	}
	if r.scene.terrain.source.Points[7] != d.Terrain[0].After || r.Status().CliffUpdate.CopiedBytes == 0 {
		t.Fatal("canonical7B或真实COW成本缺失")
	}
	changed := 0
	for i, c := range r.scene.cliffs.chunks {
		if c != oldChunks[i] {
			changed++
		} else if oldChunks[i] != nil {
			for _, g := range c.geometries {
				if _, retired := f.retired[g.ref]; retired {
					t.Fatal("无关chunk原Ref被退休", i)
				}
			}
		}
	}
	if changed == 0 || changed >= len(oldChunks) {
		t.Fatal("热路没有局部Touched边界", changed, len(oldChunks))
	}
	undo := d
	undo.BaseRevision = 2
	undo.Revision = 3
	undo.Terrain = []TerrainPointChange{{Index: 7, Before: d.Terrain[0].After, After: d.Terrain[0].Before}}
	if err := r.Apply(undo); err != nil {
		t.Fatal(err)
	}
	if r.scene.terrain.source.Points[7] != d.Terrain[0].Before {
		t.Fatal("Undo非low14位或作者正文改变")
	}
	// Undo保hot数学历史；本断言只对该孤立不seam内点的独立Z，不将整图cold PNG当预期。
	g, err := r.TerrainState().ExportChunks([]cliff.ChunkID{1})
	if err != nil || math.Float32bits(g[0].Slots[0].Nodes[0].Position[0][2]) != 0x41ffffff {
		t.Fatal("hot Undo独立参考不符", err)
	}
}

func TestR6CliffNativeVisitsReverseAliasesAndFullChunk(t *testing.T) {
	s := r6Scene(t, r6FixtureOptions{size: 17, layers: 1})
	r, _ := r6Open(t, s)
	d := r6Delta(r, 8*17+8, 16)
	second := r6Delta(r, 18, 8).Terrain[0]
	d.Terrain = append(d.Terrain, second)
	if err := r.Apply(d); err != nil {
		t.Fatal(err)
	}
	// 独立四探针(-129,-129),(+129,-129),(-129,+129),(+129,+129)，向零截断。
	want := []cliff.ChunkID{5, 6, 9, 10, 0}
	closure, err := s.Cliffs.State.HeightDependencies().Query([]cliff.PointID{144, 18})
	if err != nil || !reflect.DeepEqual(closure.NativeVisits, want) {
		t.Fatal("Native访问顺序不符", closure.NativeVisits, want, err)
	}
	if r.Status().CliffUpdate.NativeVisits != uint64(len(want)) || r.Status().CliffUpdate.TouchedChunks != uint64(len(closure.Execution)) {
		t.Fatal("实际renderer没有完整传递访问/全chunk", r.Status().CliffUpdate, closure)
	}
	for _, id := range closure.Execution {
		if r.scene.cliffs.chunks[id] == nil {
			t.Fatal("Touched全chunk缺失", id)
		}
	}
	t.Run("跨区实际值消费者", func(t *testing.T) {
		// 原writer的Y不mask；1025行旧夹具末行会令法线零长，不能造默认normal。
		// 两行/262144列同时区别9位XY折返和真实ID18返回，保完整实际记录。
		const width, height, point, remote = 262144, 2, 262403, 192
		base := testScene(2)
		base.Terrain.Width, base.Terrain.Height = width, height
		base.Terrain.Center = [2]float32{-32768, -32768}
		base.Terrain.Points = make([][7]byte, width*height)
		for i := range base.Terrain.Points {
			binary.LittleEndian.PutUint16(base.Terrain.Points[i][:2], 8192)
			base.Terrain.Points[i][6] = 2
		}
		large := r6CompileFixture(t, base, r6FixtureOptions{size: width, layers: 1, alias18: true})
		query, err := large.Cliffs.State.HeightDependencies().Query([]cliff.PointID{point})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(query.NativeVisits, []cliff.ChunkID{64, 65}) || !reflect.DeepEqual(query.ReverseVisits, []cliff.ChunkID{remote}) || !reflect.DeepEqual(query.Execution, []cliff.ChunkID{64, 65, remote}) {
			t.Fatal("真实ID18完整访问/远端消费者不符独立表", query)
		}
		// 只将A真实导出交给生产B候选，不造opaque State；此子门不冒GPU执行。
		fake := newFakeResources()
		renderer := newRenderer(fake, 730)
		data := &cliffData{profile: DefaultCliffProfile(), bindings: map[cliff.TextureObjectKey]CliffTextureBinding{{50}: {ObjectKey: cliff.TextureObjectKey{50}, Texture: AssetKey{100}}}, chunks: make([]*cliffChunkGPU, 65536)}
		var refs []rendering.SceneResourceRef
		candidate, err := renderer.prepareCliffChunks(data, large.Cliffs.State, []cliff.ChunkID{remote}, large.Cliffs.State.Cost(), &refs, false)
		if err != nil {
			t.Fatal(err)
		}
		if candidate.chunks[remote] == nil || len(candidate.chunks[remote].slots) != 2 || len(refs) != 2 {
			t.Fatal("远端候选未完整消费实际两slot", candidate.stats, len(refs))
		}
		candidate.commit(data)
		coldChunk := data.chunks[remote]
		coldRefs := append([]rendering.SceneResourceRef(nil), refs...)
		coldGeometry, err := large.Cliffs.State.ExportChunks([]cliff.ChunkID{remote})
		if err != nil || len(coldGeometry) != 1 || len(coldGeometry[0].Slots) != 2 || len(coldGeometry[0].Slots[0].Nodes) != 1 || math.Float32bits(coldGeometry[0].Slots[0].Nodes[0].Position[0][0]) != 0x43a00001 || coldGeometry[0].Slots[0].Nodes[0].Position[0][2] != 0 {
			t.Fatal("真实远端冷源没有区别cos残项和完整slot", coldGeometry, err)
		}
		before := large.Terrain.Points[point]
		after := before
		binary.LittleEndian.PutUint16(after[:2], 8320)
		stamp := large.Cliffs.State.Info().GroundStamp
		next := stamp
		next.Revision++
		input := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, Ground: large.Cliffs.Ground, View: water.GroundView{Width: width, Height: height, Points: large.Terrain.Points, Patch: map[uint32][7]byte{point: after}, Deformation: water.GroundDeformationInactive}}, Next: next, Changes: []cliff.PointChange{{Index: point, Before: before, After: after}}, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
		cost, err := cliff.EstimateHeightUpdate(large.Cliffs.State, input)
		if err != nil {
			t.Fatal(err)
		}
		hot, err := cliff.HeightUpdate(large.Cliffs.State, input)
		if err != nil {
			t.Fatal(err)
		}
		hotGeometry, err := hot.Next.ExportChunks([]cliff.ChunkID{remote})
		if err != nil || len(hotGeometry) != 1 || len(hotGeometry[0].Slots) != 2 {
			t.Fatal("真实远端hot没有完整slot", hotGeometry, err)
		}
		// u=.5+2^-22、v=1+2^-11；取消ID18会变成41800004，差1/128。
		if z := math.Float32bits(hotGeometry[0].Slots[0].Nodes[0].Position[0][2]); z != 0x41801004 || z == 0x41800004 || coldGeometry[0].Slots[0].Nodes[0].Position[0][2] != 0 || large.Terrain.Points[point] != before {
			t.Fatal("远端只改访问表而未消费真实ID18值，或污染旧正文", z)
		}
		var newRefs []rendering.SceneResourceRef
		updated, err := renderer.prepareCliffChunks(data, hot.Next, []cliff.ChunkID{remote}, cost, &newRefs, false)
		if err != nil {
			t.Fatal(err)
		}
		if updated.chunks[remote] == coldChunk || len(updated.chunks[remote].slots) != 2 || len(newRefs) != 2 {
			t.Fatal("远端实际消费者未生成同版全slot hot geometry", updated.stats)
		}
		for _, ref := range newRefs {
			for _, old := range coldRefs {
				if ref == old {
					t.Fatal("远端hot新建Ref冒旧值", ref)
				}
			}
		}
		for _, ref := range coldRefs {
			if _, retired := fake.retired[ref]; retired {
				t.Fatal("私有hot候选提前退休旧ref", ref)
			}
		}
		_ = renderer.Close()
	})
}

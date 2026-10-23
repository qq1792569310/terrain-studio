package render

import (
	"encoding/binary"
	"kaijuengine.com/rendering"
	"reflect"
	"testing"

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
	if err != nil || g[0].Slots[0].Nodes[0].Position[0][2] != 32 {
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
		base := testScene(257)
		base.Terrain.Height = 1025
		base.Terrain.Center = [2]float32{-32768, -32768}
		base.Terrain.Points = make([][7]byte, 257*1025)
		for i := range base.Terrain.Points {
			binary.LittleEndian.PutUint16(base.Terrain.Points[i][:2], 8192)
			base.Terrain.Points[i][6] = 2
		}
		large := r6CompileFixture(t, base, r6FixtureOptions{size: 257, layers: 1})
		query, err := large.Cliffs.State.HeightDependencies().Query([]cliff.PointID{128})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, id := range query.ReverseVisits {
			if id == 8223 {
				found = true
			}
		}
		if !found {
			t.Fatal("预建cold/hot实际读反向表漏远端chunk8223", query.ReverseVisits)
		}
		// 只将A真实导出交给生产B候选，不造opaque State；此子门不冒GPU执行。
		fake := newFakeResources()
		renderer := newRenderer(fake, 730)
		data := &cliffData{profile: DefaultCliffProfile(), bindings: map[cliff.TextureObjectKey]CliffTextureBinding{{50}: {ObjectKey: cliff.TextureObjectKey{50}, Texture: AssetKey{100}}}, chunks: make([]*cliffChunkGPU, 64*256)}
		var refs []rendering.SceneResourceRef
		candidate, err := renderer.prepareCliffChunks(data, large.Cliffs.State, []cliff.ChunkID{8223}, large.Cliffs.State.Cost(), &refs, false)
		if err != nil {
			t.Fatal(err)
		}
		if candidate.chunks[8223] == nil || len(candidate.chunks[8223].slots) != 4 || len(refs) == 0 {
			t.Fatal("远端候选没有整4tile slot消费", candidate.stats, len(refs))
		}
		candidate.commit(data)
		coldChunk := data.chunks[8223]
		coldRefs := append([]rendering.SceneResourceRef(nil), refs...)
		before := large.Terrain.Points[128]
		after := before
		binary.LittleEndian.PutUint16(after[:2], 8208)
		stamp := large.Cliffs.State.Info().GroundStamp
		next := stamp
		next.Revision++
		input := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, Ground: large.Cliffs.Ground, View: water.GroundView{Width: 257, Height: 1025, Points: large.Terrain.Points, Patch: map[uint32][7]byte{128: after}, Deformation: water.GroundDeformationInactive}}, Next: next, Changes: []cliff.PointChange{{Index: 128, Before: before, After: after}}, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
		cost, err := cliff.EstimateHeightUpdate(large.Cliffs.State, input)
		if err != nil {
			t.Fatal(err)
		}
		hot, err := cliff.HeightUpdate(large.Cliffs.State, input)
		if err != nil {
			t.Fatal(err)
		}
		var newRefs []rendering.SceneResourceRef
		updated, err := renderer.prepareCliffChunks(data, hot.Next, []cliff.ChunkID{8223}, cost, &newRefs, false)
		if err != nil {
			t.Fatal(err)
		}
		if updated.chunks[8223] == coldChunk || len(updated.chunks[8223].slots) != 4 || len(newRefs) == 0 {
			t.Fatal("远端实际消费者未生成同版全slot hot geometry", updated.stats)
		}
		for _, ref := range newRefs {
			for _, old := range coldRefs {
				if ref == old {
					t.Fatal("远端hot新建Ref冒旧值", ref)
				}
			}
		}
		_ = renderer.Close()
	})
}

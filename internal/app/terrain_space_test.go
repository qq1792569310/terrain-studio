package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

// 此处是纯CPU地表/所有权夹具，不模拟renderer接纳，更不作为GUI证据。
func r6AppPrepared(t *testing.T, w, h int, origin [2]float32) *sceneimport.Prepared {
	t.Helper()
	id := [4]byte{'T', 'E', 'S', 'T'}
	p := &sceneimport.Prepared{Terrain: editdoc.TerrainSeed{Width: w, Height: h, CenterX: origin[0], CenterY: origin[1], GroundIDs: [][4]byte{id}}, GroundBytes: make([]byte, w*h*7), Placements: map[editdoc.Handle]editdoc.Placement{}, Rules: editdoc.BrushRules{ID: "fixture-rules", MaxHeight: 1234}}
	p.Scene = render.InitialScene{DocID: "doc", Revision: 1, ModelState: render.ModelState{DocID: "doc", SimulationRevision: 1}, GroundProfile: render.DefaultGroundProfile(), Terrain: render.TerrainSource{Width: uint32(w), Height: uint32(h), Center: origin, GroundTiles: []uint32{binary.LittleEndian.Uint32(id[:])}, Points: make([][7]byte, w*h)}}
	for n := range p.Scene.Terrain.Points {
		p.Scene.Terrain.Points[n] = [7]byte{0, 0x20, 0, 0, 0, 0, 2}
		copy(p.GroundBytes[n*7:], p.Scene.Terrain.Points[n][:])
	}
	p.Terrain.Points = bytes.Clone(p.GroundBytes)
	l, e := cliff.CompileLayout(cliff.GridInput{Width: uint32(w), Height: uint32(h), AuthorOrigin: cliff.Vec2(origin)})
	if e != nil {
		t.Fatal(e)
	}
	ground, e := water.CompileGround(water.GroundRules{MaxHeight: p.Rules.MaxHeight})
	if e != nil {
		t.Fatal(e)
	}
	limits := cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}
	snapshot := cliff.GroundSnapshot{Stamp: cliff.GroundStamp{DocumentID: "doc", SourceSHA: sha256.Sum256(p.GroundBytes), Revision: 1}, Ground: ground, View: water.GroundView{Width: uint32(w), Height: uint32(h), Points: p.Scene.Terrain.Points, Deformation: water.GroundDeformationInactive}}
	plan, e := cliff.PlanSelection(cliff.SelectionInput{Layout: l, Snapshot: snapshot, GroundIDs: []cliff.FourCC{cliff.FourCC(id)}, Profile: cliff.KKWEEditorPreviewProfile(), Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	step, e := cliff.BeginSelection(plan, nil)
	if e != nil || step.Selection == nil {
		t.Fatal("平地不应有模型probe", e)
	}
	state, e := cliff.CompileCold(cliff.ColdInput{Layout: l, Snapshot: snapshot, Selection: step.Selection, Limits: limits})
	if e != nil {
		t.Fatal(e)
	}
	texture := render.AssetKey{1}
	p.Scene.Textures = []render.TextureAsset{{Key: texture, Sampling: render.SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{{Width: 4, Height: 4, Pixels: bytes.Repeat([]byte{255, 255, 255, 255}, 16)}}}}
	p.Scene.Ground = []render.GroundTexture{{TileID: binary.LittleEndian.Uint32(id[:]), Texture: texture, Columns: 4}}
	cells := uint64(w-1) * uint64(h-1)
	nodes := cells*4 - 1
	surfaceBytes := nodes*80 + cells*8 + 128
	catalogBytes := surfaceBytes + 64 + 256
	key := render.AssetKey{91}
	p.Cliffs = &sceneimport.PreparedCliffs{CatalogHash: key, State: state, Ground: ground, CatalogBytes: catalogBytes, SurfaceIndexBytes: surfaceBytes, SurfaceNodeCapacity: uint32(nodes)}
	p.Scene.Cliffs = &render.CliffSource{Key: key, State: state, Ground: ground, ColdCatalogBytes: catalogBytes, Profile: render.DefaultCliffProfile(), RuntimeGround: append([]render.GroundTexture(nil), p.Scene.Ground...), RuntimeGroundObjects: []cliff.TextureObjectKey{{2}}}
	return p
}
func r6SurfaceUpdate(t *testing.T, p *sceneimport.Prepared, s *terrainSurface, id uint32, delta byte) *cliff.State {
	t.Helper()
	before := p.Scene.Terrain.Points[id]
	after := before
	after[0] += delta
	stamp := s.state.Info().GroundStamp
	next := stamp
	next.Revision++
	patch := map[uint32][7]byte{id: after}
	in := cliff.UpdateInput{Before: cliff.GroundSnapshot{Stamp: stamp, Ground: p.Cliffs.Ground, View: water.GroundView{Width: p.Scene.Terrain.Width, Height: p.Scene.Terrain.Height, Points: p.Scene.Terrain.Points, Patch: patch, Deformation: water.GroundDeformationInactive}}, Next: next, Changes: []cliff.PointChange{{Index: cliff.PointID(id), Before: before, After: after}}, Limits: cliff.Limits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxExportBytes: cliff.InstanceBudgetBytes}}
	plan, e := s.plan([]cliff.PointID{cliff.PointID(id)}, in.Before)
	if e != nil {
		t.Fatal(e)
	}
	update, e := cliff.HeightUpdate(s.state, in)
	if e != nil {
		plan.abort()
		t.Fatal(e)
	}
	publishTerrainMirror(p, plan, update.Next)
	p.Scene.Terrain.Points[id] = after
	copy(p.GroundBytes[id*7:], after[:])
	p.Scene.Revision = next.Revision
	return update.Next
}
func TestR6ControllerTerrainSpacesKeepPickingAndAuthorBrushDistinct(t *testing.T) {
	for _, tc := range []struct {
		name   string
		w, h   int
		origin [2]float32
	}{{"Western", 5, 5, [2]float32{-512, -512}}, {"nonaligned", 5, 5, [2]float32{17.5, -.5}}, {"packedFold", 513, 2, [2]float32{17.5, -.5}}} {
		t.Run(tc.name, func(t *testing.T) {
			p := r6AppPrepared(t, tc.w, tc.h, tc.origin)
			s, e := newTerrainSurface(p)
			if e != nil {
				t.Fatal(e)
			}
			tri, e := s.state.SurfaceTriangle(0, 0)
			if e != nil {
				t.Fatal(e)
			}
			x, y, z := float64(0), float64(0), float64(0)
			for _, v := range tri.Position {
				x += float64(v[0]) / 3
				y += float64(v[1]) / 3
				z += float64(v[2]) / 3
			}
			hit, ok := s.ray([3]float64{x, y, z + 100}, [3]float64{0, 0, -1}, 200)
			if !ok || hit.hit.Cell != 0 || hit.hit.Triangle != 0 || math.Abs(hit.author[0]-(float64(tc.origin[0])+128.0/3)) > .001 || math.Abs(hit.author[1]-(float64(tc.origin[1])+128.0/3)) > .001 {
				t.Fatal("实际三角/稳定Cell或作者局部映射错误", hit, ok)
			}
			if tc.name == "nonaligned" && hit.author == ([2]float64{hit.world[0], hit.world[1]}) {
				t.Fatal("Native世界直接送旧作者换算")
			}
			if s.checkStamp("other", 1) == nil || s.checkStamp("doc", 2) == nil {
				t.Fatal("旧view被冒新作者版本")
			}
			if _, ok = groundHeight(p, x, y); ok {
				t.Fatal("缺实际索引却回退世界除128")
			}
			if height, yes := groundHeight(p, x, y, s); !yes || math.Abs(height-z) > .001 {
				t.Fatal("camera高度不沿同一可见ground", height, yes)
			}
		})
	}
}
func TestR6ControllerSurfaceIndexUpdatesOnlyActualTouchedBounds(t *testing.T) {
	p := r6AppPrepared(t, 33, 33, [2]float32{-2048, -2048})
	s, e := newTerrainSurface(p)
	if e != nil {
		t.Fatal(e)
	}
	before := append([]terrainSurfaceNode(nil), s.nodes...)
	id := uint32(16*33 + 16)
	raw := p.Scene.Terrain.Points[id]
	after := raw
	after[0] = 128
	snapshot := cliff.GroundSnapshot{Stamp: s.state.Info().GroundStamp, Ground: p.Cliffs.Ground, View: water.GroundView{Width: 33, Height: 33, Points: p.Scene.Terrain.Points, Patch: map[uint32][7]byte{id: after}, Deformation: water.GroundDeformationInactive}}
	plan, e := s.plan([]cliff.PointID{cliff.PointID(id)}, snapshot)
	if e != nil || plan.count == 0 || plan.count >= s.used/2 || !reflect.DeepEqual(before, s.nodes) {
		t.Fatal("候选整图重建或提前发布", plan.count, s.used, e)
	}
	plan.abort()
	if s.count != 0 || !reflect.DeepEqual(before, s.nodes) {
		t.Fatal("失败候选污染正文")
	}
	oldState := s.state
	r6SurfaceUpdate(t, p, s, id, 128)
	changed := 0
	for n := range before {
		if before[n] != s.nodes[n] {
			changed++
		}
	}
	if changed == 0 || changed >= s.used/2 || s.state == oldState || s.checkStamp("doc", 2) != nil {
		t.Fatal("局部bounds未发布或被整图替换", changed, s.used)
	}
	oldKey := s.state.Info().Key
	if _, e = s.plan([]cliff.PointID{math.MaxUint32}, snapshot); e == nil || s.count != 0 || s.state.Info().Key != oldKey {
		t.Fatal("坏索引候选没有原子拒绝", e)
	}
}

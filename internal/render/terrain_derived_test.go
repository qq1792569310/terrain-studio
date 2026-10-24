package render

import (
	"encoding/binary"
	"errors"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

func TestR6TerrainSpatialLayoutGroundWaterShadeObjects(t *testing.T) {
	s := r5Scene(3, true)
	s.Terrain.Height = 2
	s.Terrain.Points = s.Terrain.Points[:6]
	s.Terrain.Center = [2]float32{-1000.25, -513.75}
	s.Objects[0].World[12], s.Objects[0].World[13], s.Objects[0].World[14] = -872.25, 48, -385.75
	authorWorld := s.Objects[0].World
	r, resources := r6Open(t, s)
	td := r.scene.terrain
	if r.scene.objects[s.Objects[0].ID].object.World != authorWorld || td.source.Center != s.Terrain.Center {
		t.Fatal("packed空间接线平移了作者绝对world/origin")
	}
	if td.layout.AuthorOrigin() != (cliff.Vec2{-1000.25, -513.75}) || td.layout.NativeOrigin() != (cliff.Vec2{-1024, -640}) {
		t.Fatal("作者origin和原runtime origin被混同")
	}
	p, err := td.state.Point(4)
	if err != nil || p.Position != (cliff.Vec3{-896, -512, 0}) {
		t.Fatal("实际point未消费packed XY", p, err)
	}
	w := r.scene.water.chunks[0]
	geo := w.geometry[0]
	uploaded := resources.geometry[geo.ref].vertices
	if len(uploaded) != 8 || geo.count != 12 {
		t.Fatal("实际两格水上传正文不完整", len(uploaded), geo.count)
	}
	if uploaded[0].Position[0] != -1024 || uploaded[0].Position[2] != -640 || uploaded[0].Position[1] != 32 || uploaded[3].Position[0] != -896 || uploaded[3].Position[2] != -512 {
		t.Fatal("水用author Center整数步长替代真实point XY", uploaded)
	}
	if w.min != ([3]float32{-1152, -768, 0}) || w.max != ([3]float32{-384, 0, 32}) || w.center != ([3]float32{-768, -384, 16}) {
		t.Fatal("partial实际几何与原full4tile连续active footprint混同", w.min, w.max, w.center)
	}
	chunk := td.buildDerivedChunk(0, td.state)
	if chunk.err != nil || len(chunk.shadeVertices) != 8 {
		t.Fatal(chunk.err)
	}
	if chunk.shadeVertices[0].UV0[0] != .0390625 || chunk.shadeVertices[1].UV0[0] != .5078125 || chunk.shadeVertices[2].UV0[1] != .9765625 || chunk.shadeVertices[7].UV0[0] != .9765625 {
		t.Fatal("partial ground receiver误用512跨度或actual XY除法", chunk.shadeVertices)
	}
	cp, err := r.ExportFixedShadowState()
	if err != nil || cp.Center != ([2]float32{-1024, -640}) || cp.LayoutKey != AssetKey(td.layout.Info().Key) {
		t.Fatal("bshd checkpoint未绑定NativeOrigin和Layout", cp, err)
	}
	if x, y := td.objectCell(-1024, -640); x != 0 || y != 0 {
		t.Fatal("ObjectLUT没消费native origin", x, y)
	}
	// 大图折返是几何域；水active仍按连续chunk base，不以tight bbox替换。
	big := r5Scene(513, true)
	big.Terrain.Height = 2
	big.Terrain.Points = big.Terrain.Points[:1026]
	big.Terrain.Center = [2]float32{-32768, -32768}
	big.Models = nil
	big.Objects = nil
	large, largeResources := r6Open(t, big)
	last := large.scene.water.chunks[127]
	vertices := largeResources.geometry[last.geometry[0].ref].vertices
	if len(vertices) != 16 || last.geometry[0].count != 24 {
		t.Fatal("实际四格水上传正文不完整", len(vertices), last.geometry[0].count)
	}
	if vertices[13].Position[0] != -32768 || vertices[12].Position[0] != 32640 || last.min[0] != 32128 || last.max[0] != 32896 {
		t.Fatal("9位折返和water连续footprint被统一成另一bbox", vertices[12].Position, vertices[13].Position, last.min, last.max)
	}
	// 独立崖坡receiver仍用明确512 profile；每个node的最终worldXY一次取样。
	cliffs := r6Scene(t, r6FixtureOptions{size: 11, layers: 2})
	g, err := cliffs.Cliffs.State.ExportChunks(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range g {
		for _, slot := range c.Slots {
			for _, n := range slot.Nodes {
				for i, pos := range n.Position {
					want := cliff.Vec2{float32((float64(pos[0])-float64(c.NativeBase[0]))/512*.9375 + .0390625), float32((float64(pos[1])-float64(c.NativeBase[1]))/512*.9375 + .0390625)}
					if n.ShadeUV[i] != want {
						t.Fatal("cliff receiver profile/最终XY接线错误", c.Chunk, i, n.ShadeUV[i], want)
					}
				}
			}
		}
	}
}

func TestR6TerrainHeightKindAndQualification(t *testing.T) {
	s := r6Scene(t, r6FixtureOptions{layers: 1})
	r, f := r6Open(t, s)
	d := r6Delta(r, 3, 48)
	for _, kind := range []TerrainChangeMask{0, TerrainChangeGroundMaterial, 128} {
		bad := d
		bad.TerrainChanges = kind
		calls := f.geometryCalls
		if err := r.Apply(bad); err == nil || r.scene.revision != 1 || f.geometryCalls != calls {
			t.Fatal("实际净证/声明不符未在候选前拒绝", kind, err)
		}
	}
	for _, field := range []int{1, 2, 3, 4, 5, 6} {
		bad := d
		bad.Terrain = append([]TerrainPointChange(nil), d.Terrain...)
		bad.Terrain[0].After[field] ^= map[int]byte{1: 0x40, 2: 1, 3: 1, 4: 0x10, 5: 0x20, 6: 1}[field]
		calls := f.geometryCalls
		if err := r.Apply(bad); err == nil || f.geometryCalls != calls {
			t.Fatal("新height域顺带接纳非low14/拓扑字段", field, err)
		}
	}
	if err := r.Apply(d); err != nil {
		t.Fatal("已准备dry普通cliff的真实low14热路不通", err)
	}
	if r.scene.terrain.source.Points[3] != d.Terrain[0].After || r.TerrainState().Info().GroundStamp.Revision != 2 {
		t.Fatal("作者7B与唯一派生根不同版")
	}
	// Renderer接受完整准备的低层语义，不授予作者许可；special/shore/blight/未知对象双表由C前置合同独立检查。
	legacy := testScene(9)
	legacy.Terrain.Points[41][6] = 3
	td, err := newTerrain(legacy.Terrain, legacy.Ground, map[AssetKey]rendering.SceneResourceRef{{1}: {Slot: 1, Generation: 1, Epoch: 1}})
	if err != nil {
		t.Fatal(err)
	}
	before := legacy.Terrain.Points[40]
	after := before
	binary.LittleEndian.PutUint16(after[:2], 8240)
	if _, _, err := td.planHeight([]TerrainPointChange{{Index: 40, Before: before, After: after}}); err == nil {
		t.Fatal("无完整准备的旧halo资格被显示支持放开")
	}
	state := r.TerrainState()
	root := r.scene.terrain.state
	old := r.scene.terrain.source.Points[0]
	bad := old
	bad[6] ^= 1
	topology := []TerrainPointChange{{Index: 0, Before: old, After: bad}}
	if reflect.DeepEqual(old, bad) || actualTerrainKind(topology) != TerrainChangeTopology || actualTerrainKind(topology)&TerrainChangeHeightLow14 != 0 {
		t.Fatal("拓扑没有独立分型或被误分类为height")
	}
	if _, _, err := r.scene.terrain.planHeight(topology); !errors.Is(err, ErrUnsupported) {
		t.Fatal("高度私有入口接纳了独立拓扑字段", err)
	}
	// 独立分型只说明净证，旧场景没有合法Plan仍不得新增拓扑准入。
	for _, kind := range []TerrainChangeMask{0, TerrainChangeTopology} {
		calls := f.geometryCalls
		delta := ChangeSet{DocID: s.DocID, BaseRevision: 2, Revision: 3, Terrain: topology, TerrainChanges: kind}
		if err := r.Apply(delta); !errors.Is(err, ErrUnsupported) || f.geometryCalls != calls || r.scene.revision != 2 || r.scene.terrain.source.Points[0] != old {
			t.Fatal("legacy无Plan的拓扑在候选前未严格拒绝", kind, err)
		}
	}
	if r.scene.terrain.state != root || r.TerrainState().Info().Key != state.Info().Key || r.scene.terrainBoundary != (terrainBoundary{}) {
		t.Fatal("拒绝或getter改变了旧派生根与legacy边界")
	}
}

package app

import (
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

func TestR10ControllerTopologySurfaceLeavesActivateRetireLocally(t *testing.T) {
	p, doc := r10AppFixture(t)
	surface, e := newTerrainSurface(p)
	if e != nil {
		t.Fatal(e)
	}
	if surface.used != len(surface.nodes) || len(surface.nodes) != 1023 {
		t.Fatal("未为所有cell预留固定二叶树")
	}
	base := append([]terrainSurfaceNode(nil), surface.nodes...)
	r10Begin(t, doc, p, "walls", editdoc.CliffRaiseOne)
	d := r10Stamp(t, doc, "walls", 1)
	r10End(t, doc, "walls", 1)
	converted, e := bridgeDelta(d, p, 1)
	if e != nil {
		t.Fatal(e)
	}
	candidate, e := planTerrainDelta(surface, p, converted)
	if e != nil {
		t.Fatal(e)
	}
	if candidate.count == 0 || candidate.count >= surface.used || !reflect.DeepEqual(base, surface.nodes) {
		t.Fatal("局部候选全重建或提前发布", candidate.count)
	}
	candidate.publish(d.Terrain.AfterSurface())
	updatePreparedMirror(p, d)
	p.Cliffs.State = d.Terrain.AfterSurface()
	p.Scene.Cliffs.State = p.Cliffs.State
	p.Scene.Blight.State = d.Terrain.AfterBlight()
	p.Blight.State = d.Terrain.AfterBlight()
	retired := 0
	for cell, leaves := range surface.cells {
		want := cell%16 >= 7 && cell%16 <= 8 && cell/16 >= 7 && cell/16 <= 8
		for _, leaf := range leaves {
			if surface.nodes[leaf].padding[0] == 0 {
				retired++
				if !want {
					t.Fatal("独立四cell域外retire", cell)
				}
			} else if want {
				t.Fatal("墙cell仍发布ground", cell)
			}
		}
	}
	if retired != 8 || surface.nodes[surface.cells[0][0]] != base[surface.cells[0][0]] {
		t.Fatal("退叶数量或远叶变动", retired)
	}
	u, e := doc.Undo(editdoc.Meta{CommandID: "walls-undo", ExpectedRevision: 2})
	if e != nil {
		t.Fatal(e)
	}
	converted, e = bridgeDelta(u, p, 2)
	if e != nil {
		t.Fatal(e)
	}
	candidate, e = planTerrainDelta(surface, p, converted)
	if e != nil {
		t.Fatal(e)
	}
	candidate.publish(u.Terrain.AfterSurface())
	for _, leafs := range surface.cells {
		for _, leaf := range leafs {
			if surface.nodes[leaf].padding[0] == 0 {
				t.Fatal("Undo未重新激活ground leaf")
			}
		}
	}
}

func TestR10ControllerTopologyPickingPublishesOnlyAcceptedVersion(t *testing.T) {
	t.Run("R11作者及随后维护分别局部发布", func(t *testing.T) {
		p, d := r11Fixture(t)
		surface, err := newTerrainSurface(p)
		if err != nil {
			t.Fatal(err)
		}
		old := surface.state
		nodes := append([]terrainSurfaceNode(nil), surface.nodes...)
		author := r11Brush(t, p, d, "ramp-pick", &editdoc.RampMaterial{Kind: editdoc.RampKeep}, false)
		converted, err := bridgeDelta(author, p, 1)
		if err != nil {
			t.Fatal(err)
		}
		candidate, err := planTerrainDelta(surface, p, converted)
		if err != nil {
			t.Fatal(err)
		}
		candidate.abort()
		if surface.state != old || !reflect.DeepEqual(nodes, surface.nodes) {
			t.Fatal("未接纳R位抢先污染BVH")
		}
		r11Publish(t, p, author)
		maintenance := r11Maintain(t, p, d, "ramp-pick-maintain", 2)
		converted, err = bridgeDelta(maintenance, p, p.Scene.Revision)
		if err != nil {
			t.Fatal(err)
		}
		current, err := newTerrainSurface(p)
		if err != nil {
			t.Fatal(err)
		}
		candidate, err = planTerrainDelta(current, p, converted)
		if err != nil {
			t.Fatal(err)
		}
		candidate.publish(maintenance.Terrain.AfterSurface())
		if current.state != maintenance.Terrain.AfterSurface() || current.state.ScheduleInfo().VisibleExecutedThroughOrder < author.Terrain.Info().AfterOrder || current.used != surface.used {
			t.Fatal("维护未覆盖作者或重建固定拓扑")
		}
	})
	p, doc := r10AppFixture(t)
	s, e := newTerrainSurface(p)
	if e != nil {
		t.Fatal(e)
	}
	triangle, e := s.state.SurfaceTriangle(119, 0)
	if e != nil {
		t.Fatal(e)
	}
	var origin [3]float64
	for _, v := range triangle.Position {
		for n := 0; n < 3; n++ {
			origin[n] += float64(v[n]) / 3
		}
	}
	origin[2] += 1024
	if _, ok := s.ray(origin, [3]float64{0, 0, -1}, 2048); !ok {
		t.Fatal("冷实际ground不可拾取")
	}
	old := s.state
	nodes := append([]terrainSurfaceNode(nil), s.nodes...)
	r10Begin(t, doc, p, "pick", editdoc.CliffRaiseOne)
	d := r10Stamp(t, doc, "pick", 1)
	plan, e := s.planAfter(d.Terrain.AfterSurface(), d.Terrain.SurfacePatch().ChangedSurfaceCells)
	if e != nil {
		t.Fatal(e)
	}
	if s.state != old || !reflect.DeepEqual(nodes, s.nodes) {
		t.Fatal("作者领先时抢先发布")
	}
	plan.abort()
	if s.state != old || s.count != 0 || !reflect.DeepEqual(nodes, s.nodes) {
		t.Fatal("Apply失败未保旧视图")
	}
	if _, e = s.planAfter(d.Terrain.AfterSurface(), []cliff.CellID{999999}); e == nil || s.state != old || s.count != 0 {
		t.Fatal("失败查询半发布")
	}
	plan, e = s.planAfter(d.Terrain.AfterSurface(), d.Terrain.SurfacePatch().ChangedSurfaceCells)
	if e != nil {
		t.Fatal(e)
	}
	plan.publish(d.Terrain.AfterSurface())
	if e = s.checkStamp("doc", 2); e != nil {
		t.Fatal(e)
	}
	if e = s.checkStamp("doc", 1); e == nil {
		t.Fatal("旧view冒新版本")
	}
	if _, ok := s.ray(origin, [3]float64{0, 0, -1}, 2048); ok {
		t.Fatal("NoSurface墙洞仍命中旧ground")
	}
	if old.Info().GroundStamp.Revision != 1 {
		t.Fatal("旧只读State被改")
	}
}

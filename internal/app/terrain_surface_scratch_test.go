package app

import (
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

// 冷建不再按满节点容量预分配计划scratch；计划只装实际触及节点，发布/中止后清空且标记全归零。
func TestMemOwnerSurfaceScratchGrowsWithPlan(t *testing.T) {
	p, doc := r10AppFixture(t)
	surface, err := newTerrainSurface(p)
	if err != nil {
		t.Fatal(err)
	}
	if cap(surface.scratch) != 0 || len(surface.marks) != len(surface.nodes) {
		t.Fatal("冷建仍按满容量持有scratch或缺满容量标记", cap(surface.scratch), len(surface.marks))
	}
	base := append([]terrainSurfaceNode(nil), surface.nodes...)
	r10Begin(t, doc, p, "walls", editdoc.CliffRaiseOne)
	d := r10Stamp(t, doc, "walls", 1)
	r10End(t, doc, "walls", 1)
	converted, err := bridgeDelta(d, p, 1)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := planTerrainDelta(surface, p, converted)
	if err != nil {
		t.Fatal(err)
	}
	if candidate.count == 0 || len(surface.scratch) != candidate.count || surface.count != candidate.count || !reflect.DeepEqual(base, surface.nodes) {
		t.Fatal("计划scratch与触及节点数不符或提前改树", candidate.count, len(surface.scratch))
	}
	candidate.abort()
	if len(surface.scratch) != 0 || surface.count != 0 || !reflect.DeepEqual(base, surface.nodes) {
		t.Fatal("中止未清空计划或污染树")
	}
	for _, mark := range surface.marks {
		if mark != 0 {
			t.Fatal("中止后残留节点标记")
		}
	}
	again, err := planTerrainDelta(surface, p, converted)
	if err != nil {
		t.Fatal(err)
	}
	if again.count != candidate.count {
		t.Fatal("同一增量重算计划规模改变", again.count, candidate.count)
	}
	again.publish(d.Terrain.AfterSurface())
	if len(surface.scratch) != 0 || surface.count != 0 || reflect.DeepEqual(base, surface.nodes) {
		t.Fatal("发布未写树或未清空计划")
	}
	for _, mark := range surface.marks {
		if mark != 0 {
			t.Fatal("发布后残留节点标记")
		}
	}
}

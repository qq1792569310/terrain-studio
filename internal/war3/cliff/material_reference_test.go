package cliff

import (
	"reflect"
	"testing"
)

func TestR11RampPaletteEpochAndDeferredFallbackReference(t *testing.T) {
	r11ScheduleEdges(t)
	s, snap, _ := r11ScheduledFixture(t)
	n := s.Clone()
	for n.runtimeCount < 15 {
		id := FourCC{'G', '0', byte('A' + n.runtimeCount), '0'}
		if e := n.appendRuntime(id); e != nil {
			t.Fatal(e)
		}
	}
	for i := range snap.View.Points {
		snap.View.Points[i][4] = 15
		snap.View.Points[i][5] = 7
		n.authorPages = pageSet(n.authorPages, uint32(i), snap.View.Points[i], rawBytes)
		v := pageGet(n.points, uint32(i))
		v.surface.Display.AuthorGroundIndex = 15
		v.surface.Display.Code = 14
		v.surface.Display = n.resolveDisplay(v.surface.Display)
		v.variation = 7
		n.points = pageSet(n.points, uint32(i), v, pointBytes)
	}
	for _, id := range n.layout.ColdChunkOrder() {
		if e := n.publishGroundChunk(id); e != nil {
			t.Fatal(e)
		}
	}
	n.seal()
	before, e := n.GroundCell(0)
	if e != nil || len(before.Layers) != 1 || !before.Layers[0].UsesStock0 || before.Layers[0].CornerMask != 15 || before.Layers[0].PackedMaterialByte != 0xff {
		t.Fatal("旧N15 rawF必须stock0 FF", e)
	}
	oldKey := n.derived
	after := n.Clone()
	if e := after.appendRuntime(FourCC{'B', 'd', 'r', 't'}); e != nil {
		t.Fatal(e)
	}
	after.seal()
	held, e := after.GroundCell(0)
	if e != nil || !reflect.DeepEqual(held, before) || after.derived != oldKey || after.PaletteKey() == n.PaletteKey() {
		t.Fatal("纯append提前重绑remote旧primitive", e)
	}
	if e := after.publishGroundChunk(0); e != nil {
		t.Fatal(e)
	}
	now, e := after.GroundCell(0)
	if e != nil || len(now.Layers) != 1 || now.Layers[0].UsesStock0 || now.Layers[0].RuntimeGroundIndex != 15 || now.Layers[0].GroundID != (FourCC{'B', 'd', 'r', 't'}) || now.Layers[0].CornerMask != 15 || now.Layers[0].Variation != 7 || now.Layers[0].PackedMaterialByte != 0x0f {
		t.Fatal("真实重造未保entry15/tag0F与角mask15", now, e)
	}
	original, _ := n.GroundCell(0)
	if !reflect.DeepEqual(original, before) {
		t.Fatal("新publication写穿旧根")
	}
	// 正常index15的tag与角mask独立；mask为0也不能冒原空组F0。
	changed := after.Clone()
	for _, id := range []uint32{0, 1, 17, 18} {
		v := pageGet(changed.points, id)
		v.variation = 0
		changed.points = pageSet(changed.points, id, v, pointBytes)
	}
	if e := changed.publishGroundChunk(0); e != nil {
		t.Fatal(e)
	}
	zeroMask, e := changed.GroundCell(0)
	if e != nil || len(zeroMask.Layers) != 1 || zeroMask.Layers[0].UsesStock0 || zeroMask.Layers[0].RuntimeGroundIndex != 15 || zeroMask.Layers[0].GroundID != (FourCC{'B', 'd', 'r', 't'}) || zeroMask.Layers[0].CornerMask != 0 || zeroMask.Layers[0].Variation != 0 || zeroMask.Layers[0].PackedMaterialByte != 0x0f {
		t.Fatal("正常entry15/mask0被误造为空组F0", zeroMask, e)
	}
}

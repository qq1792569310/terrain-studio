package editdoc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

func TestR13WaterLimitsNativeFloorsHistoryAndRejection(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		d := brushFixture(t, 9, 9, 85)
		d.brushRules.EnforceWaterLimits = enabled
		for i := 0; i < 81; i++ {
			binary.LittleEndian.PutUint16(d.point(i), uint16(8192-512))
			d.point(i)[4] = 0
		}
		d.point(40)[4] = 64
		rebaseFixturePoints(d)
		before := r8Points(t, d)
		beginOK(t, d, "water", BrushLower, 1)
		stampOK(t, d, "water", 1, 4, 4)
		if enabled && (rawHeight(d.pointValue(40)) < -64 || rawHeight(d.pointValue(39)) < -3.25) {
			t.Fatal("本点/邻水原下限未执行")
		}
		endOK(t, d, "water", 1, false)
		after := r8Points(t, d)
		if _, err := d.Undo(command(d, "undo-water")); err != nil || !bytes.Equal(r8Points(t, d), before) {
			t.Fatal("135作者Undo未保完整7B", err)
		}
		if _, err := d.Redo(command(d, "redo-water")); err != nil || !bytes.Equal(r8Points(t, d), after) {
			t.Fatal("135作者Redo重跑约束而未重放原净证", err)
		}
	}
	d, process := r12NoiseFixture(t, 9, 9, 1, 10)
	d.brushRules.EnforceWaterLimits = true
	d.point(40)[4] = 64
	rebaseFixturePoints(d)
	before := r8Points(t, d)
	r12BeginNoise(t, d, "reject-water", 1, BrushSquare)
	cause := errors.New("真实岸浪资格拒绝")
	d.terrainPolicy = func(TerrainIntent) error { return cause }
	_, err := d.StampBrush(command(d, "reject-water-stamp"), BrushStamp{StrokeID: "reject-water", Sequence: 1, World: pointWorld(d, 4, 4)})
	if !errors.Is(err, cause) || r8PeekRandom(t, process) != 41 || !bytes.Equal(r8Points(t, d), before) {
		t.Fatal("完整水/岸资格拒绝未回滚随机和点阵", err)
	}
}

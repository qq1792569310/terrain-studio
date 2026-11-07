package editdoc

import (
	"crypto/sha256"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func TestPathingRampTileSkipsUnmarkedClasses(t *testing.T) {
	const size = 17
	terrain, brush, rules := r8Input(size, size, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.CliffIDs = [][4]byte{{'C', 'L', 'd', 'i'}}
	rules.Water = WaterPathingRule{Present: true, Height: -0.1, DeepLevelPathing: 64}
	for _, p := range []struct {
		x, y        int
		mark, layer byte
	}{
		{4, 4, 0, 3},
		{8, 7, 0x10, 3}, {7, 8, 0x10, 3}, {8, 8, 0x10, 2}, {9, 8, 0x10, 2}, {10, 8, 0x10, 3},
		{8, 9, 0x10, 2}, {9, 9, 0, 3}, {8, 10, 0x10, 3},
		{16, 14, 0x10, 3}, {16, 15, 0x10, 2}, {16, 16, 0x10, 2},
	} {
		i := (p.y*size + p.x) * 7
		terrain.Points[i+4], terrain.Points[i+6] = p.mark, p.layer
	}
	d := r8OpenInput(t, terrain, brush, rules, r8Process(t, 1), 0x40, "坡道分类资格")
	points := make([][7]byte, size*size)
	for i := range points {
		points[i] = [7]byte(terrain.Points[i*7:])
	}
	native, err := water.CompileNativePoints(water.NativePointColdInput{
		SourceSHA: sha256.Sum256(terrain.Build()), Width: size, Height: size,
		GroundCount: uint32(len(terrain.GroundIDs)), DiskPoints: points,
		Limits: water.NativePointLimits{MaxWorkSteps: 1 << 24},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.BindNativePoints(d.id, d.revision, native); err != nil {
		t.Fatal(err)
	}
	r14BindWaterDoc(t, d, 3)
	frozen, err := d.TerrainRuntime(d.id, d.revision)
	if err != nil {
		t.Fatal(err)
	}
	stage := frozen.Surface

	// 同一点在平地四角之外，在混合坡道的必要邻域内，也是另一平地的右下角。
	const slot = uint32(7*size + 7)
	before, err := stage.NativePoints().Record(slot)
	if err != nil {
		t.Fatal(err)
	}
	unknown := before
	// 来源：water.ProjectNativeAuthor用Native字3的第1位证明作者0x10标记。
	unknown.KnownMask[3] &^= 2
	patch, err := stage.NativePoints().Apply([]water.NativePointWrite{{SourceSlot: slot, TargetSlot: slot, Before: before, After: unknown}}, d.nativeLimits())
	if err != nil {
		t.Fatal(err)
	}
	for _, tile := range []struct {
		x, y       int
		needsPoint bool
	}{{5, 6, false}, {8, 8, true}, {6, 6, true}} {
		// 来源：pointPlan.native读取本次私有Native候选，不修改Doc或冻结阶段。
		view := pointPlan{d: d, native: patch.Next}
		k := newTerrainPathingKernel(&view, d.pathing)
		any, good := k.isRampTile(tile.x, tile.y)
		if !tile.needsPoint {
			if any || good || view.err != nil {
				t.Fatalf("平地读取了无消费者邻点：%t，%t，%v", any, good, view.err)
			}
			continue
		}
		var missing *water.NativePointUnknownError
		wantRequired := [7]uint32{0x3fff, 0, 0xf000f, 0x56}
		if !errors.As(view.err, &missing) || missing.Slot != slot || missing.Required != wantRequired {
			t.Fatalf("地块(%d,%d)未报告必要的整点投影错误：%v", tile.x, tile.y, view.err)
		}
	}
	gotPoint, err := stage.ProjectAuthorPoint(cliff.PointID(slot), [7]byte{255, 255, 255, 255, 255, 255, 255})
	if err != nil || gotPoint != points[slot] {
		t.Fatalf("旧冻结点被候选改变：%v，%v", gotPoint, err)
	}

	ref := r2ReferenceTerrain{seed: TerrainSeed{Width: size, Height: size, GroundIDs: terrain.GroundIDs, Points: terrain.Points}, rules: rules, maxHeight: brush.MaxHeight}
	if ref.class(8, 8) != 'S' || ref.class(9, 8) != 'R' || ref.class(9, 9) != 'B' || ref.class(16, 15) != 'R' {
		t.Fatal("声明点未构成预期的混合坡道和边缘单R坡道")
	}
	// 来源：维护核的stage和stagePoints只读同一份冻结作者数据。
	view := pointPlan{d: d, native: stage.NativePoints()}
	k := newTerrainPathingKernel(&view, d.pathing)
	k.stage, k.stagePoints = stage, make(map[int]terrainPathingPoint)
	for _, tile := range []struct {
		x, y      int
		any, good bool
	}{
		{5, 6, false, false},  // 无标记平地
		{4, 4, false, false},  // 无标记高差
		{8, 8, true, true},    // 混合R/S及无标记角
		{7, 7, true, true},    // 单S仍达阈值
		{15, 15, true, false}, // 最大边界处单R不达阈值
	} {
		any, good := k.isRampTile(tile.x, tile.y)
		px, py := tile.x*4, tile.y*4
		flags, wantFlags := k.flags(px, py), ref.flags(px, py)
		if view.err != nil || any != tile.any || good != tile.good || flags != wantFlags {
			t.Fatalf("冻结地块(%d,%d)坡道为(%t,%t)，许可为%02x，期望(%t,%t)/%02x，错误%v", tile.x, tile.y, any, good, flags, tile.any, tile.good, wantFlags, view.err)
		}
	}
}

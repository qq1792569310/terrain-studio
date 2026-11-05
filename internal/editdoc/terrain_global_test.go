package editdoc

import (
	"errors"
	"slices"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

// 起伏夹具：高度按序号交错，层与其余字节保持夹具原值。
func terrainGlobalFixture(t *testing.T) *Document {
	d := brushFixture(t, 17, 17, 85)
	for i := 0; i < 17*17; i++ {
		w3e.SetGroundHeight(d.point(i), w3e.ZeroHeight+uint16(i*37%23)*16)
	}
	rebaseFixturePoints(d)
	return d
}

func terrainGlobalPoints(d *Document) [][7]byte {
	out := make([][7]byte, int(d.terrain.Width)*int(d.terrain.Height))
	for i := range out {
		out[i] = d.pointValue(i)
	}
	return out
}

func TestTerrainGlobalSmoothMatchesBrushAndHistory(t *testing.T) {
	brush := terrainGlobalFixture(t)
	begin := BrushBegin{StrokeID: "s", Tool: BrushSmooth, Size: 3, Shape: BrushSquare, RulesID: brush.brushRules.ID}
	if _, err := brush.BeginBrush(command(brush, "s-begin"), begin); err != nil {
		t.Fatal(err)
	}
	stampOK(t, brush, "s", 1, 8, 8)
	endOK(t, brush, "s", 1, false)

	d := terrainGlobalFixture(t)
	initial := terrainGlobalPoints(d)
	rect := [4]int{6, 6, 10, 10}
	edit := TerrainGlobalEdit{Op: TerrainGlobalSmooth, Rect: &rect}
	meta := command(d, "global-smooth")
	change, receipt, err := d.ApplyTerrainGlobal(meta, edit, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := terrainGlobalPoints(d); !slices.Equal(got, terrainGlobalPoints(brush)) {
		t.Fatal("矩形smooth与同域方形笔刷一次stamp不一致")
	}
	if receipt.Selected != 25 || receipt.Passes != 1 || receipt.Skipped != 0 || receipt.Changed == 0 || receipt.Changed != len(change.Points) {
		t.Fatal("回执计数不符", receipt)
	}
	for _, c := range change.Points {
		if c.Before[1]&0xc0 != c.After[1]&0xc0 || [5]byte(c.Before[2:]) != [5]byte(c.After[2:]) {
			t.Fatal("全图工具改了高度低14位以外的位", c)
		}
	}
	if len(d.history) != 1 || d.State().Revision != 2 || !d.State().Dirty || len(change.DirtyChunks) == 0 {
		t.Fatal("未形成一条历史与一次作者版本")
	}
	replay, _, err := d.ApplyTerrainGlobal(meta, edit, nil)
	if err != nil || !replay.Replayed || len(replay.Points) != 0 || d.State().Revision != 2 {
		t.Fatal("同命令重试重复应用", err)
	}
	edit.Passes = 2
	if _, _, err = d.ApplyTerrainGlobal(meta, edit, nil); !errors.Is(err, ErrCommandConflict) {
		t.Fatal("同ID异请求未拒绝", err)
	}
	after := terrainGlobalPoints(d)
	if _, err = d.Undo(command(d, "undo")); err != nil || !slices.Equal(terrainGlobalPoints(d), initial) || d.State().Dirty {
		t.Fatal("Undo未回到前态", err)
	}
	if _, err = d.Redo(command(d, "redo")); err != nil || !slices.Equal(terrainGlobalPoints(d), after) {
		t.Fatal("Redo未回到后态", err)
	}
}

// 调度表面上整图净变化的Undo/Redo按回放实际作者步计预算：块重建与寻路留给维护，不按块重复计费。
func TestTerrainGlobalWholeMapUndoOnScheduledSurface(t *testing.T) {
	// 257²（66049点）即刷刷刷尺寸：旧每点8KiB报价约2.3万点即超作者上限，整图在提交前被拒；
	// 旧维护预扣按全部脏块格数计寻路before项（约86MB），超1/4 Doc信用，作者已提交却出不了新帧。
	d := r11ScaleDocument(t, 257)
	// 夹具绑定32MiB候选上限；生产按cliff.CandidateBudgetBytes绑定（app/terrain_plan.go）。
	d.terrainRuntime.limits.MaxTraceBytes = cliff.CandidateBudgetBytes
	initial := terrainGlobalPoints(d)
	change, receipt, err := d.ApplyTerrainGlobal(command(d, "whole"), TerrainGlobalEdit{Op: TerrainGlobalOffset, Offset: 16}, nil)
	if err != nil || change.Terrain == nil || receipt.Changed != 257*257 {
		t.Fatal("调度整图offset失败", err, receipt)
	}
	r11Maintain(t, d)
	after := terrainGlobalPoints(d)
	if _, err = d.Undo(command(d, "whole-undo")); err != nil || !slices.Equal(terrainGlobalPoints(d), initial) || d.State().Dirty {
		t.Fatal("整图Undo未回到前态", err)
	}
	r11Maintain(t, d)
	if _, err = d.Redo(command(d, "whole-redo")); err != nil || !slices.Equal(terrainGlobalPoints(d), after) {
		t.Fatal("整图Redo未回到后态", err)
	}
	r11Maintain(t, d)
}

func TestTerrainGlobalRandomizeOffsetGateAndLimits(t *testing.T) {
	// randomize默认幅度与同域方形Noise一次stamp逐点同抽样序、同松弛。
	brush, _ := r12NoiseFixture(t, 17, 17, 7, 60)
	r12BeginNoise(t, brush, "n", 2, BrushSquare)
	r8Stamp(t, brush, "n", 1, 6, 6, false)
	endOK(t, brush, "n", 1, false)
	d, _ := r12NoiseFixture(t, 17, 17, 7, 60)
	rect := [4]int{5, 5, 7, 7}
	random, _, err := d.ApplyTerrainGlobal(command(d, "random"), TerrainGlobalEdit{Op: TerrainGlobalRandomize, Rect: &rect}, nil)
	if err != nil || len(random.Points) == 0 {
		t.Fatal("randomize未产生变化", err)
	}
	if !slices.Equal(terrainGlobalPoints(d), terrainGlobalPoints(brush)) {
		t.Fatal("randomize与同域Noise笔刷不一致")
	}

	d = terrainGlobalFixture(t)
	initial := terrainGlobalPoints(d)
	rect = [4]int{2, 2, 5, 5}
	change, _, err := d.ApplyTerrainGlobal(command(d, "offset"), TerrainGlobalEdit{Op: TerrainGlobalOffset, Rect: &rect, Offset: 32}, nil)
	if err != nil || len(change.Points) != 16 {
		t.Fatal("offset未作用整矩形", err, len(change.Points))
	}
	for _, c := range change.Points {
		if c.X < 2 || c.X > 5 || c.Y < 2 || c.Y > 5 || w3e.GroundHeight(c.After[:]) != w3e.GroundHeight(c.Before[:])+128 {
			t.Fatal("offset点或增量不符", c)
		}
	}

	// gate不放行的点保持原值并计入Skipped，不整笔拒绝；只向gate询问净变化点。
	d = terrainGlobalFixture(t)
	asked := 0
	gate := func(ids []cliff.PointID) ([]bool, error) {
		out := make([]bool, len(ids))
		for i, id := range ids {
			out[i] = int(id)%17 >= 8
		}
		asked += len(ids)
		return out, nil
	}
	_, receipt, err := d.ApplyTerrainGlobal(command(d, "gated"), TerrainGlobalEdit{Op: TerrainGlobalSmooth, Passes: 3}, gate)
	if err != nil || receipt.Selected != 289 || receipt.Skipped == 0 || receipt.Changed == 0 || asked == 0 {
		t.Fatal("跳过规则不符", err, receipt)
	}
	for i, p := range terrainGlobalPoints(d) {
		if i%17 < 8 && p != initial[i] {
			t.Fatal("gate不放行的点被改写", i%17, i/17)
		}
	}

	for _, bad := range []TerrainGlobalEdit{{Op: "flatten"}, {Op: TerrainGlobalSmooth, Rect: &[4]int{0, 0, 17, 3}}, {Op: TerrainGlobalSmooth, Passes: 65}, {Op: TerrainGlobalRandomize, Passes: 2}, {Op: TerrainGlobalOffset}, {Op: TerrainGlobalOffset, Offset: 1, Shift: true}} {
		if _, _, err = d.ApplyTerrainGlobal(command(d, "bad-"+string(bad.Op)), bad, nil); !errors.Is(err, ErrInvalidEdit) {
			t.Fatal("非法参数未拒绝", bad, err)
		}
	}

	// 超历史预算在提交前拒绝并给出原因，不截断、不留历史。
	small := fixtureDocument(t, 17, 17, 0, OpenOptions{HistoryBytes: 4096, BrushRules: &BrushRules{ID: "rules", MinHeight: -128, MaxHeight: 1536, MaxSlope: 85, SmoothNormal: [2]float32{0.8, 0.2}, SmoothReverse: [2]float32{1, 0.05}}})
	if _, _, err = small.ApplyTerrainGlobal(command(small, "big"), TerrainGlobalEdit{Op: TerrainGlobalOffset, Offset: 8}, nil); !errors.Is(err, ErrHistoryBudget) || small.State().Revision != 1 || len(small.history) != 0 {
		t.Fatal("超预算未在提交前拒绝", err)
	}
}

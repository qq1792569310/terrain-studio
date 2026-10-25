package editdoc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func brushFixture(t testing.TB, w, h int, slope float32) *Document {
	return fixtureDocument(t, w, h, 0, OpenOptions{BrushRules: &BrushRules{ID: "rules", MinHeight: -128, MaxHeight: 1536, MaxSlope: slope, SmoothNormal: [2]float32{0.8, 0.2}, SmoothReverse: [2]float32{1, 0.05}}})
}
func pointWorld(d *Document, x, y int) [2]float64 {
	return [2]float64{float64(d.terrain.CenterX) + float64(x)*128, float64(d.terrain.CenterY) + float64(y)*128}
}
func rebaseFixturePoints(d *Document) {
	for i := range d.savedPoints {
		d.savedPoints[i] = d.pointValue(i)
		copy(d.rawTerrain[d.pointOffset+7*i:], d.point(i))
	}
	d.heightDiff, d.originalDiff = 0, 0
}
func beginOK(t testing.TB, d *Document, id string, tool BrushTool, size uint8) BrushBegin {
	t.Helper()
	v := BrushBegin{StrokeID: id, Tool: tool, Size: size, Shape: BrushCircle, RulesID: d.brushRules.ID}
	if _, err := d.BeginBrush(command(d, id+"-begin"), v); err != nil {
		t.Fatal(err)
	}
	return v
}
func stampOK(t testing.TB, d *Document, id string, seq uint64, x, y int) BrushReceipt {
	t.Helper()
	v, err := d.StampBrush(command(d, fmt.Sprintf("%s-%d", id, seq)), BrushStamp{StrokeID: id, Sequence: seq, World: pointWorld(d, x, y)})
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func endOK(t testing.TB, d *Document, id string, seq uint64, cancel bool) BrushReceipt {
	t.Helper()
	v, err := d.EndBrush(command(d, id+"-end"), BrushEnd{id, seq, cancel})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestKKWEStrokeLifecycleAndRetry(t *testing.T) {
	d := brushFixture(t, 17, 17, 50)
	before, _ := d.InitialScene()
	begin := beginOK(t, d, "stroke", BrushRaise, 3)
	if d.State().Revision != 1 || d.State().CanUndo || d.State().ActiveStrokeID != "stroke" {
		t.Fatal("开始时错误提交作者历史")
	}
	firstMeta := command(d, "first")
	req := BrushStamp{"stroke", 1, pointWorld(d, 8, 8), false}
	first, err := d.StampBrush(firstMeta, req)
	if err != nil {
		t.Fatal(err)
	}
	if first.Change.Noop || d.State().Revision != 2 || len(first.Change.Points) == 0 {
		t.Fatal("事件未即时发布")
	}
	replay, err := d.StampBrush(firstMeta, req)
	if err != nil || !replay.Change.Replayed || len(replay.Change.Points) != 0 || replay.NextSequence != 2 {
		t.Fatal("事件重试重复应用")
	}
	req.World[0]++
	if _, err := d.StampBrush(firstMeta, req); !errors.Is(err, ErrCommandConflict) {
		t.Fatal("同ID异请求未拒绝")
	}
	if _, err := d.BeginBrush(command(d, "duplicate-begin"), begin); !errors.Is(err, ErrStrokeActive) {
		t.Fatal("活动手势被替换")
	}
	if _, err := d.Apply(command(d, "active-apply"), Edit{}); !errors.Is(err, ErrStrokeActive) {
		t.Fatal("活动手势允许普通Apply")
	}
	if _, err := d.Undo(command(d, "active-undo")); !errors.Is(err, ErrStrokeActive) {
		t.Fatal("活动手势允许Undo")
	}
	if _, err := d.SaveAs("unused"); !errors.Is(err, ErrStrokeActive) {
		t.Fatal("活动手势允许保存")
	}
	if _, err := d.StampBrush(command(d, "gap"), BrushStamp{"stroke", 3, pointWorld(d, 8, 8), false}); !errors.Is(err, ErrStrokeSequence) {
		t.Fatal("跳号未拒绝")
	}
	stampOK(t, d, "stroke", 2, 9, 8)
	ended := endOK(t, d, "stroke", 2, true)
	if !ended.Cancelled || d.State().ActiveStrokeID != "" || !d.State().CanUndo || len(d.history) != 1 {
		t.Fatal("取消未保留单手势历史")
	}
	if _, err := d.Undo(command(d, "undo")); err != nil {
		t.Fatal(err)
	}
	after, _ := d.InitialScene()
	if !bytes.Equal(before.Terrain.Points, after.Terrain.Points) || d.State().Dirty {
		t.Fatal("一次Undo未还原整手势")
	}
	if _, err := d.Redo(command(d, "redo")); err != nil || !d.State().Dirty {
		t.Fatal("Redo失败")
	}
	if _, err := d.StampBrush(firstMeta, BrushStamp{"stroke", 1, pointWorld(d, 8, 8), false}); err != nil {
		t.Fatal("结束后合法重试未先查memo")
	}
	if _, err := d.BeginBrush(command(d, "reuse-stroke"), begin); !errors.Is(err, ErrStrokeSequence) {
		t.Fatal("新命令复用旧手势身份")
	}
}

func TestKKWEPlateauAnchorAndFailureRetry(t *testing.T) {
	d := brushFixture(t, 17, 17, 85)
	binary.LittleEndian.PutUint16(d.point(10*17+10), 0xc000|8224)
	rebaseFixturePoints(d)
	beginOK(t, d, "plateau", BrushPlateau, 1)
	badMeta := command(d, "same-retry")
	bad := BrushStamp{"plateau", 1, [2]float64{math.Inf(1), 0}, false}
	if _, err := d.StampBrush(badMeta, bad); !errors.Is(err, ErrInvalidEdit) || d.State().StrokeSequence != 0 {
		t.Fatal("失败事件提前保存锚高")
	}
	first, err := d.StampBrush(badMeta, BrushStamp{"plateau", 1, pointWorld(d, 4, 4), false})
	if err != nil || !first.Change.Noop {
		t.Fatal("失败ID不能修正重试或首点制造写入")
	}
	stampOK(t, d, "plateau", 2, 10, 10)
	if rawHeight(d.pointValue(10*17+10)) != 0 {
		t.Fatal("Plateau每事件重新采样锚高")
	}
	endOK(t, d, "plateau", 2, false)
	if _, err := d.Undo(command(d, "undo")); err != nil || rawHeight(d.pointValue(10*17+10)) != 8 {
		t.Fatal("锚高事务不能完整撤销")
	}
}

func TestKKWEStrokeAtomicBudgetAndHistory(t *testing.T) {
	t.Run("budget", func(t *testing.T) {
		d := brushFixture(t, 17, 17, 85)
		d.historyLimit = historyEntryBaseCost + 32
		beginOK(t, d, "budget", BrushRaise, 1)
		stampOK(t, d, "budget", 1, 4, 4)
		before, _ := d.InitialScene()
		meta := command(d, "budget-fail")
		if _, err := d.StampBrush(meta, BrushStamp{"budget", 2, pointWorld(d, 12, 12), false}); !errors.Is(err, ErrHistoryBudget) {
			t.Fatalf("预算失败=%v", err)
		}
		after, _ := d.InitialScene()
		if !bytes.Equal(before.Terrain.Points, after.Terrain.Points) || d.State().StrokeSequence != 1 || len(d.memos) == 0 {
			t.Fatal("失败污染作者或序号")
		}
		if _, exists := d.memos[meta.CommandID]; exists {
			t.Fatal("失败消费命令ID")
		}
		endOK(t, d, "budget", 1, false)
		if _, err := d.Undo(command(d, "undo")); err != nil || d.State().Dirty {
			t.Fatal("预算失败后前缀不能撤销")
		}
	})
	t.Run("net-zero-and-branch", func(t *testing.T) {
		d := brushFixture(t, 9, 9, 85)
		for i := 0; i < 81; i++ {
			binary.LittleEndian.PutUint16(d.point(i), 0xc000|8196)
			copy(d.savedPoints[i][:], d.point(i))
			copy(d.rawTerrain[d.pointOffset+7*i:], d.point(i))
		}
		d.brushRules.SmoothNormal = [2]float32{-1, 0}
		applyOK(t, d, "branch", Edit{Height: []HeightEdit{{[4]int{8, 8, 8, 8}, 4}}})
		if _, err := d.Undo(command(d, "undo")); err != nil {
			t.Fatal(err)
		}
		beginOK(t, d, "empty", BrushPlateau, 1)
		stampOK(t, d, "empty", 1, 4, 4)
		endOK(t, d, "empty", 1, false)
		if !d.State().CanRedo {
			t.Fatal("无变化手势清Redo")
		}
		beginOK(t, d, "zero", BrushSmooth, 1)
		stampOK(t, d, "zero", 1, 4, 4)
		stampOK(t, d, "zero", 2, 4, 4)
		endOK(t, d, "zero", 2, false)
		if d.State().Dirty || d.State().CanUndo || d.State().CanRedo || d.historyUsed != 0 || d.State().Revision != 5 {
			t.Fatalf("净零/分支状态错误：%+v", d.State())
		}
	})
}

func TestKKWEPointPatchHaloAndOwnedViews(t *testing.T) {
	d := brushFixture(t, 17, 17, 1)
	binary.LittleEndian.PutUint16(d.point(4*17+8), 0xc000|12288)
	rebaseFixturePoints(d)
	before, _ := d.InitialScene()
	var observed TerrainIntent
	d.terrainPolicy = func(v TerrainIntent) error {
		observed = v
		for _, p := range v.Points {
			if p.X == 8 && p.Y == 4 {
				return ErrUnsupported
			}
		}
		return nil
	}
	beginOK(t, d, "cascade", BrushRaise, 1)
	if _, err := d.StampBrush(command(d, "rejected"), BrushStamp{"cascade", 1, pointWorld(d, 4, 4), false}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("外扩政策未拒绝：%v", err)
	}
	after, _ := d.InitialScene()
	if len(observed.Points) == 0 || !bytes.Equal(before.Terrain.Points, after.Terrain.Points) || d.State().StrokeSequence != 0 {
		t.Fatal("政策没有看到完整松弛或失败写入正文")
	}
	d.terrainPolicy = func(TerrainIntent) error { return nil }
	receipt := stampOK(t, d, "cascade", 1, 4, 4)
	view, err := d.ReadTerrain(d.State().Revision, [4]int{3, 3, 8, 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(receipt.Change.DirtyChunks) == 0 {
		t.Fatal("未交付派生halo")
	}
	oldView := append([][7]byte(nil), view.Points...)
	receipt.Change.Points[0].After = [7]byte{}
	endOK(t, d, "cascade", 1, false)
	if _, err := d.Undo(command(d, "undo")); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(oldView, view.Points) {
		t.Fatal("旧读取视图被覆写")
	}
	view.Points[0] = [7]byte{}
	current, _ := d.ReadTerrain(d.State().Revision, [4]int{3, 3, 8, 5})
	if current.Points[0] == ([7]byte{}) {
		t.Fatal("读取结果借用了作者页")
	}
	if _, err := d.ReadTerrain(1, [4]int{0, 0, 1, 1}); !errors.Is(err, ErrRevisionConflict) {
		t.Fatal("旧版本读取未拒绝")
	}
}

func TestKKWEBrushRulesAndForceBoundaries(t *testing.T) {
	t.Run("point-conversion", func(t *testing.T) {
		for _, c := range []struct {
			world  float64
			center float32
			index  int
			valid  bool
		}{
			{0, 0, 0, true}, {63, 0, 0, true}, {63.5, 0, 1, true}, {64, 0, 1, true},
			{-64, 0, 0, true}, {-191, 0, 0, true}, {-191.5, 0, 0, false},
			{1087, 0, 8, true}, {1087.5, 0, 0, false}, {95.5, 32, 1, true},
			{math.Inf(1), 0, 0, false}, {float64(math.MaxFloat32) * 2, 0, 0, false}, {8388608, 0, 0, false},
		} {
			index, valid := brushPointIndex(c.world, c.center, 9)
			if valid != c.valid || valid && index != c.index {
				t.Fatalf("原落点转换world=%v center=%v: %d/%v，期望%d/%v", c.world, c.center, index, valid, c.index, c.valid)
			}
		}
		d := brushFixture(t, 9, 9, 85)
		beginOK(t, d, "boundary", BrushRaise, 1)
		v, err := d.StampBrush(command(d, "boundary-stamp"), BrushStamp{"boundary", 1, [2]float64{float64(d.terrain.CenterX) + 63.5, float64(d.terrain.CenterY) + 128}, false})
		if err != nil || len(v.Change.Points) != 1 || v.Change.Points[0].X != 1 || v.Change.Points[0].Y != 1 {
			t.Fatalf("位提取临界落点未用于真实stamp：%+v，%v", v.Change, err)
		}
	})
	for _, slope := range []float32{0, 84.999, 85, 86} {
		t.Run(fmt.Sprint(slope), func(t *testing.T) {
			d := brushFixture(t, 9, 9, slope)
			beginOK(t, d, "slope", BrushRaise, 1)
			v := stampOK(t, d, "slope", 1, 4, 4)
			if slope == 0 && !v.Change.Noop || slope >= 85 && v.Change.Noop {
				t.Fatal("85阈值没有按原分支执行")
			}
			endOK(t, d, "slope", 1, false)
		})
	}
	for _, rules := range []BrushRules{{ID: "bad", MinHeight: 1, MaxHeight: 0}, {ID: "bad", MaxSlope: -1}, {ID: "bad", MaxSlope: float32(math.NaN())}} {
		terrain, doo := fixtureMembers(t, 3, 3, 0)
		if d, err := newFromMembers(terrain, doo, true, OpenOptions{BrushRules: &rules}); err == nil {
			d.Close()
			t.Fatal("非法配置被接纳")
		}
	}
	d := brushFixture(t, 9, 9, 85)
	d.brushRules.MinHeight = -128
	d.brushRules.MaxHeight = 16
	for i := 0; i < 81; i++ {
		d.point(i)[6] = 3
		binary.LittleEndian.PutUint16(d.point(i), 0xc000|8192)
	}
	rebaseFixturePoints(d)
	beginOK(t, d, "layer", BrushRaise, 1)
	stampOK(t, d, "layer", 1, 4, 4)
	if got := rawHeight(d.pointValue(4*9 + 4)); got != -112 {
		t.Fatalf("全局max未扣层高：%v", got)
	}
}

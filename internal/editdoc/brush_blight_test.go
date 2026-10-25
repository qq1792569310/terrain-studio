package editdoc

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

func r8BeginAuto(t testing.TB, d *Document, id string) {
	t.Helper()
	if _, err := d.BeginBrush(command(d, id+"-begin"), BrushBegin{StrokeID: id, Tool: BrushTexture, Size: 1, Shape: BrushSquare, RulesID: d.brushRules.ID, Texture: &TextureBrush{GroundID: d.terrain.GroundIDs[0], Variation: -1}}); err != nil {
		t.Fatal(err)
	}
}

func TestR8BlightRandomTransactionAndDualDocument(t *testing.T) {
	t.Run("V08-V09成功Noop与双Doc共流", func(t *testing.T) {
		calls := 0
		process, err := kkwerand.NewProcess(func() (uint32, error) { calls++; return 1, nil })
		if err != nil {
			t.Fatal(err)
		}
		terrain, rules, pathing := r8Input(7, 7, BuildBlightDCT(0, 0, 0, 0, 0))
		for n := 0; n < 49; n++ {
			terrain.Points[n*7+5] = 64
		}
		a := r8OpenInput(t, terrain, rules, pathing, process, 0x40, "doc-a")
		b := r8OpenInput(t, terrain, rules, pathing, process, 0x40, "doc-b")
		original := r8Points(t, a)
		r8BeginAuto(t, a, "auto")
		meta := command(a, "auto-first")
		req := BrushStamp{StrokeID: "auto", Sequence: 1, World: pointWorld(a, 3, 3)}
		first, err := a.StampBrush(meta, req)
		if err != nil || !first.Change.Noop || first.Change.Revision != 1 || first.NextSequence != 2 || len(first.Change.Points)+len(first.Change.Pathing) != 0 || a.State().PathingTouched || a.State().HistoryBytes != 0 || r8PeekRandom(t, process) != 18467 {
			t.Fatal("V08成功Noop未提交原抽样，或污染作者", err)
		}
		r8Begin(t, b, "set", 1, BrushSquare)
		set := r8Stamp(t, b, "set", 1, 3, 3, false)
		endOK(t, b, "set", 1, false)
		if len(set.Change.Points) != 1 || r8PeekRandom(t, process) != 12382 {
			t.Fatal("DocB未接自动texture后的第2..25抽")
		}
		second := r8Stamp(t, a, "auto", 2, 3, 3, false)
		if !second.Change.Noop || r8PeekRandom(t, process) != r8RawAfterState(811474043) || !bytes.Equal(r8Points(t, a), original) {
			t.Fatal("DocA未消费第26抽或Noop改正文")
		}
		phase := r8PeekRandom(t, process)
		if replay, err := a.StampBrush(meta, req); err != nil || !replay.Change.Replayed || replay.NextSequence != 2 || r8PeekRandom(t, process) != phase {
			t.Fatal("Noop成功memo重放又抽或改变原receipt", err)
		}
		endOK(t, a, "auto", 2, false)
		if err := b.Close(); err != nil {
			t.Fatal(err)
		}
		c := r8OpenInput(t, terrain, rules, pathing, process, 0x40, "doc-c")
		if _, err := c.InitialScene(); err != nil || calls != 1 || c.random != a.random || r8PeekRandom(t, process) != phase {
			t.Fatal("冷载/关闭/读恢复种子重置进程或克隆流", err)
		}
		if _, err := b.Undo(Meta{CommandID: "closed", ExpectedRevision: b.State().Revision}); !errors.Is(err, ErrClosed) || r8PeekRandom(t, process) != phase {
			t.Fatal("关闭Doc仍消费流", err)
		}
	})
	t.Run("随机入口缺来源双typed错误", func(t *testing.T) {
		for _, process := range []*kkwerand.Process{nil, {}} {
			terrain, rules, pathing := r8Input(7, 7, BuildBlightDCT(0, 0, 0, 0, 0))
			d := r8OpenInput(t, terrain, rules, pathing, process, 0x40, "no-random")
			for _, begin := range []BrushBegin{{StrokeID: "blight", Tool: BrushBlight, Size: 1, Shape: BrushSquare, RulesID: rules.ID}, {StrokeID: "auto", Tool: BrushTexture, Size: 1, Shape: BrushSquare, RulesID: rules.ID, Texture: &TextureBrush{GroundID: terrain.GroundIDs[0], Variation: -1}}} {
				before := d.State()
				if _, err := d.BeginBrush(command(d, begin.StrokeID), begin); !errors.Is(err, ErrUnsupported) || !errors.Is(err, kkwerand.ErrUninitialized) || d.State() != before {
					t.Fatal("缺流没有保双typed错误或部分开启", err)
				}
			}
			if _, err := d.BeginBrush(command(d, "fixed-begin"), BrushBegin{StrokeID: "fixed", Tool: BrushTexture, Size: 1, Shape: BrushSquare, RulesID: rules.ID, Texture: &TextureBrush{GroundID: terrain.GroundIDs[0], Variation: 2}}); err != nil {
				t.Fatal("固定variation错误依赖随机", err)
			}
			r8Stamp(t, d, "fixed", 1, 3, 3, false)
			endOK(t, d, "fixed", 1, false)
			if _, err := d.Apply(command(d, "height"), Edit{Height: []HeightEdit{{Rect: [4]int{3, 3, 3, 3}, DeltaRaw: 1}}}); err != nil {
				t.Fatal("无随机高度被误拒", err)
			}
		}
	})
	for _, failure := range []string{"policy", "temporary-budget", "pathing-budget", "history-budget", "coordinate", "revision", "sequence", "cas"} {
		t.Run("V10失败/"+failure, func(t *testing.T) {
			d, p := r8Fixture(t, 7, 7, BuildBlightDCT(0, 0, 0, 0, 0), 1)
			r8Begin(t, d, "set", 1, BrushSquare)
			cause := errors.New("同笔政策拒绝")
			request := BrushStamp{StrokeID: "set", Sequence: 1, World: pointWorld(d, 3, 3)}
			wantErr := ErrHistoryBudget
			limit := d.historyLimit
			switch failure {
			case "policy":
				d.terrainPolicy = func(v TerrainIntent) error {
					if len(v.Points) != 0 {
						return cause
					}
					return nil
				}
				wantErr = cause
			case "temporary-budget":
				d.historyLimit = 31
			case "pathing-budget":
				d.historyLimit = 64
			case "history-budget":
				d.historyUsed = d.historyLimit - 159
				d.history = []historyEntry{{cost: d.historyUsed}}
				d.cursor = 1
			case "coordinate":
				request.World[0] = -1e20
				wantErr = ErrInvalidEdit
			case "revision":
				d.revision = math.MaxUint64
				wantErr = ErrInvalidEdit
			case "sequence":
				request.Sequence = 2
				wantErr = ErrStrokeSequence
			case "cas":
				wantErr = ErrRevisionConflict
			}
			d.publishState()
			state, points := d.State(), r8Points(t, d)
			pointPage, pathingPage := d.pointPages[0], d.pathing.pages[0]
			meta := command(d, "retry")
			if failure == "cas" {
				meta.ExpectedRevision++
			}
			_, err := d.StampBrush(meta, request)
			if !errors.Is(err, wantErr) || failure == "pathing-budget" && !strings.Contains(err.Error(), "寻路局部") {
				t.Fatal("失败没有触及声明阶段", failure, err)
			}
			if d.State() != state || !bytes.Equal(r8Points(t, d), points) || r8PeekRandom(t, p) != 41 || &d.pointPages[0][0] != &pointPage[0] || &d.pathing.pages[0][0] != &pathingPage[0] {
				t.Fatal("失败污染作者/路径页/随机/历史")
			}
			if _, ok := d.memos["retry"]; ok {
				t.Fatal("失败进入成功memo")
			}
			d.historyLimit, d.historyUsed, d.history, d.cursor, d.revision = limit, 0, nil, 0, 1
			d.terrainPolicy = func(TerrainIntent) error { return nil }
			d.publishState()
			request.Sequence, request.World = 1, pointWorld(d, 3, 3)
			meta = command(d, "retry")
			first, err := d.StampBrush(meta, request)
			if err != nil || len(first.Change.Points) != 1 || r8PeekRandom(t, p) != 292 {
				t.Fatal("失败同ID不能完整重试", err)
			}
			if replay, err := d.StampBrush(meta, request); err != nil || !replay.Change.Replayed || len(replay.Change.Points)+len(replay.Change.Pathing) != 0 || r8PeekRandom(t, p) != 292 {
				t.Fatal("成功重试memo消费或重发正文", err)
			}
			request.Sequence = 2
			if _, err := d.StampBrush(meta, request); !errors.Is(err, ErrCommandConflict) || r8PeekRandom(t, p) != 292 {
				t.Fatal("同ID混参通过或抽样", err)
			}
		})
	}
}

func TestR8BlightStrokeHistoryAndBudget(t *testing.T) {
	t.Run("V14同手势净零仍保派生物化", func(t *testing.T) {
		terrain, rules, pathing := r8Input(7, 7, BuildBlightDCT(0, 0, 0, 0, 0))
		for n := 0; n < 49; n++ {
			terrain.Points[n*7+4] = 1
		}
		p := r8Process(t, 1)
		d := r8OpenInput(t, terrain, rules, pathing, p, 0, "net-zero")
		r8Begin(t, d, "gesture", 1, BrushSquare)
		if _, err := d.Undo(command(d, "active-undo")); !errors.Is(err, ErrStrokeActive) {
			t.Fatal("活动手势允许历史移动", err)
		}
		set := r8Stamp(t, d, "gesture", 1, 3, 3, false)
		if set.Change.Revision != 2 || len(set.Change.Points) != 1 || d.State().CanUndo || d.State().HistoryBytes != historyEntryBaseCost+32 {
			t.Fatal("stamp未即时发布或提前封历史")
		}
		clear := r8Stamp(t, d, "gesture", 2, 3, 3, true)
		if clear.Change.Revision != 3 || len(clear.Change.Points) != 1 || d.State().HistoryBytes != 0 || r8PeekRandom(t, p) != 292 {
			t.Fatal("clear未净抵或抽样")
		}
		endOK(t, d, "gesture", 2, false)
		state := d.State()
		if !bytes.Equal(r8Points(t, d), terrain.Points) || state.Revision != 3 || state.CanUndo || state.CanRedo || state.HistoryBytes != 0 || !state.PathingTouched || !state.DerivedDirty || !state.Dirty || d.originalDiff != 0 || d.placementDiff != 0 {
			t.Fatal("作者净0被混同首次WPM物化义务", state)
		}
	})
	t.Run("取消封存完整外层历史与Noop不清Redo", func(t *testing.T) {
		d, p := r8Fixture(t, 7, 7, BuildBlightDCT(5, 10, 15, 5, 20), 1)
		original := r8Points(t, d)
		r8Begin(t, d, "cancel", 1, BrushSquare)
		set := r8Stamp(t, d, "cancel", 1, 3, 3, false)
		noop := r8Stamp(t, d, "cancel", 2, 3, 3, false)
		if !noop.Change.Noop || d.revision != 2 || r8PeekRandom(t, p) != 292 {
			t.Fatal("同态中心仍抽或升版本")
		}
		end := endOK(t, d, "cancel", 2, true)
		if !end.Cancelled || len(d.history) != 1 || !reflect.DeepEqual(d.history[0].points, set.Change.Points) {
			t.Fatal("取消丢弃已提交stamp或历史不完整")
		}
		phase := r8PeekRandom(t, p)
		if _, err := d.Undo(command(d, "undo")); err != nil || !bytes.Equal(r8Points(t, d), original) || !d.State().CanRedo || r8PeekRandom(t, p) != phase {
			t.Fatal("Undo回流/丢7B", err)
		}
		r8Begin(t, d, "clear-empty", 1, BrushSquare)
		if !r8Stamp(t, d, "clear-empty", 1, 3, 3, true).Change.Noop {
			t.Fatal("空clear不应改作者")
		}
		endOK(t, d, "clear-empty", 1, false)
		if !d.State().CanRedo || len(d.history) != 1 || r8PeekRandom(t, p) != phase {
			t.Fatal("Noop清Redo或消费")
		}
		if _, err := d.Redo(command(d, "redo")); err != nil || r8PeekRandom(t, p) != phase {
			t.Fatal("Redo重抽", err)
		}
	})
	t.Run("Begin准备门与混参不改状态", func(t *testing.T) {
		for _, kind := range []string{"rules", "pathing", "policy", "mixed", "size", "shape"} {
			d, p := r8Fixture(t, 7, 7, BuildBlightDCT(0, 0, 0, 0, 0), 1)
			begin := BrushBegin{StrokeID: kind, Tool: BrushBlight, Size: 1, Shape: BrushSquare, RulesID: d.brushRules.ID}
			switch kind {
			case "rules":
				d.brushRules.Blight = nil
			case "pathing":
				d.pathing = nil
			case "policy":
				d.terrainPolicy = nil
			case "mixed":
				begin.Texture = &TextureBrush{GroundID: d.terrain.GroundIDs[0]}
			case "size":
				begin.Size = 9
			case "shape":
				begin.Shape = "triangle"
			}
			d.publishState()
			before := d.State()
			if _, err := d.BeginBrush(command(d, "bad"), begin); err == nil || d.State() != before || r8PeekRandom(t, p) != 41 {
				t.Fatal("准备/参数门部分开启或消费", kind, err)
			}
		}
	})
}

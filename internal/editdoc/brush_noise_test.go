package editdoc

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

func r12NoiseFixture(t testing.TB, w, h int, seed uint32, slope float32) (*Document, *kkwerand.Process) {
	t.Helper()
	process := r8Process(t, seed)
	d := fixtureDocument(t, w, h, 0, OpenOptions{Random: process, BrushRules: &BrushRules{ID: "r12-noise-rules", MinHeight: -1024, MaxHeight: 1024, MaxSlope: slope, SmoothNormal: [2]float32{0.8, 0.2}, SmoothReverse: [2]float32{1, 0.05}}})
	return d, process
}

func r12BeginNoise(t testing.TB, d *Document, id string, size uint8, shape BrushShape) BrushBegin {
	t.Helper()
	begin := BrushBegin{StrokeID: id, Tool: BrushNoise, Size: size, Shape: shape, RulesID: d.brushRules.ID}
	if _, err := d.BeginBrush(command(d, id+"-begin"), begin); err != nil {
		t.Fatal(err)
	}
	return begin
}

func TestR12NoiseStencilEdgesAndShift(t *testing.T) {
	for _, tc := range []struct {
		name  string
		x, y  int
		size  uint8
		shape BrushShape
		slope float32
	}{
		{"圆边界", 8, 8, 3, BrushCircle, 85},
		{"方形", 8, 8, 3, BrushSquare, 85},
		{"左下圆裁剪", 0, 0, 3, BrushCircle, 85},
		{"右上方裁剪", 16, 16, 3, BrushSquare, 85},
		{"尺寸八", 8, 8, 8, BrushCircle, 85},
		{"真实坡度松弛", 8, 8, 1, BrushSquare, 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var first []byte
			for _, shift := range []bool{false, true} {
				seed := r12SeedForResidue(t, 0)
				d, process := r12NoiseFixture(t, 17, 17, seed, tc.slope)
				before, err := d.InitialScene()
				if err != nil {
					t.Fatal(err)
				}
				begin := r12BeginNoise(t, d, "shape", tc.size, tc.shape)
				request := BrushStamp{StrokeID: "shape", Sequence: 1, World: pointWorld(d, tc.x, tc.y), Shift: shift}
				want, state, draws := r12NoiseReference(before.Terrain, *d.brushRules, begin, request, seed)
				got, err := d.StampBrush(command(d, "shape-stamp"), request)
				if err != nil || !reflect.DeepEqual(got.Change.Points, want) || r8PeekRandom(t, process) != r8RawAfterState(state) {
					t.Fatal("圆方裁剪/原序消费/完整松弛不符", err, draws)
				}
				points := r8Points(t, d)
				if !bytes.Equal(points, r12ApplyReference(before.Terrain, want)) {
					t.Fatal("独立完整正文不符")
				}
				if tc.name == "真实坡度松弛" && rawHeight(d.pointValue(tc.y*17+tc.x)) == -64 {
					t.Fatal("夹具没有实际触发坡度松弛")
				}
				if !shift {
					first = points
				} else if !bytes.Equal(first, points) {
					t.Fatal("Noise错误消费Shift反向")
				}
			}
		})
	}
	t.Run("高度配置边界仍由完整尾夹限", func(t *testing.T) {
		d, _ := r12NoiseFixture(t, 9, 9, r12SeedForResidue(t, 0), 85)
		d.brushRules.MinHeight, d.brushRules.MaxHeight = -16, 16
		before, _ := d.InitialScene()
		begin := r12BeginNoise(t, d, "limited", 1, BrushSquare)
		request := BrushStamp{StrokeID: "limited", Sequence: 1, World: pointWorld(d, 4, 4)}
		want, _, _ := r12NoiseReference(before.Terrain, *d.brushRules, begin, request, r12SeedForResidue(t, 0))
		got, err := d.StampBrush(command(d, "limited-stamp"), request)
		if err != nil || !reflect.DeepEqual(got.Change.Points, want) || rawHeight(d.pointValue(40)) != -16 {
			t.Fatal("原高度配置尾被Noise绕过", err)
		}
	})
}

func TestR12NoiseRandomTransactionsAndDualDocument(t *testing.T) {
	t.Run("共享流不开笔抽样且跨Doc不重置", func(t *testing.T) {
		process := r8Process(t, 1)
		open := func(id string) *Document {
			d := fixtureDocument(t, 9, 9, 0, OpenOptions{DocumentID: id, Random: process, BrushRules: &BrushRules{ID: "shared-noise", MinHeight: -1024, MaxHeight: 1024, MaxSlope: 85}})
			r12BeginNoise(t, d, id, 1, BrushSquare)
			return d
		}
		a, b := open("a"), open("b")
		if r8PeekRandom(t, process) != 41 || a.State().Revision != 1 || b.State().Revision != 1 {
			t.Fatal("Begin/Open消耗了共享流或作者版本")
		}
		for n, d := range []*Document{a, b} {
			r8Stamp(t, d, d.id, 1, 4, 4, false)
			if got := uint16(d.pointValue(40)[0]) | uint16(d.pointValue(40)[1]&63)<<8; got != []uint16{7961, 8115}[n] {
				t.Fatal("跨Doc共享原序消费不符", n, got)
			}
			endOK(t, d, d.id, 1, false)
		}
		if r8PeekRandom(t, process) != 6334 {
			t.Fatal("两个成功点没有恰好消费两个raw")
		}
	})
	t.Run("缺真实流关闭随机入口", func(t *testing.T) {
		d, _ := r12NoiseFixture(t, 9, 9, 1, 85)
		d.random = nil
		before := d.State()
		_, err := d.BeginBrush(command(d, "missing"), BrushBegin{StrokeID: "missing", Tool: BrushNoise, Size: 1, Shape: BrushSquare, RulesID: d.brushRules.ID})
		if !errors.Is(err, ErrUnsupported) || !errors.Is(err, kkwerand.ErrUninitialized) || d.State() != before || d.stroke != nil {
			t.Fatal("缺流未失败关闭", err)
		}
	})
	for _, failure := range []string{"policy", "temporary-budget", "history-budget", "coordinate", "revision", "sequence", "cas", "raw-range"} {
		t.Run("失败原子性/"+failure, func(t *testing.T) {
			d, process := r12NoiseFixture(t, 17, 17, 1, 85)
			r12BeginNoise(t, d, "failed", 2, BrushSquare)
			request := BrushStamp{StrokeID: "failed", Sequence: 1, World: pointWorld(d, 4, 4)}
			cause := errors.New("Noise完整资格拒绝")
			wantErr := ErrHistoryBudget
			limit := d.historyLimit
			switch failure {
			case "policy":
				d.terrainPolicy = func(intent TerrainIntent) error {
					if len(intent.Points) != 9 || len(intent.DirtyChunks) != 4 || intent.View == nil {
						t.Fatal("资格未收到完整净点/跨块halo")
					}
					return cause
				}
				wantErr = cause
			case "temporary-budget":
				d.historyLimit = 31
			case "history-budget":
				d.historyUsed = d.historyLimit - 415
				d.history, d.cursor = []historyEntry{{cost: d.historyUsed}}, 1
			case "coordinate":
				request.World[0], wantErr = -1e20, ErrInvalidEdit
			case "revision":
				d.revision, wantErr = math.MaxUint64, ErrInvalidEdit
			case "sequence":
				request.Sequence, wantErr = 2, ErrStrokeSequence
			case "cas":
				wantErr = ErrRevisionConflict
			case "raw-range":
				for y := 3; y <= 5; y++ {
					for x := 3; x <= 5; x++ {
						p := d.point(y*17 + x)
						p[0], p[1] = 0, 0xc0
					}
				}
				rebaseFixturePoints(d)
				wantErr = ErrInvalidEdit
			}
			d.publishState()
			before, points, phase := d.State(), r8Points(t, d), r8PeekRandom(t, process)
			pointPage, pathingPage := d.pointPages[0], d.pathing.pages[0]
			meta := command(d, "retry-noise")
			if failure == "cas" {
				meta.ExpectedRevision++
			}
			_, err := d.StampBrush(meta, request)
			if !errors.Is(err, wantErr) || d.State() != before || !bytes.Equal(points, r8Points(t, d)) || r8PeekRandom(t, process) != phase || &d.pointPages[0][0] != &pointPage[0] || &d.pathing.pages[0][0] != &pathingPage[0] {
				t.Fatal("失败污染原作者/随机/历史/页或未触及预期门", failure, err)
			}
			if _, ok := d.memos[meta.CommandID]; ok {
				t.Fatal("失败写入成功memo")
			}
			if failure == "raw-range" {
				return
			}
			d.historyLimit, d.historyUsed, d.history, d.cursor, d.revision = limit, 0, nil, 0, 1
			d.terrainPolicy = func(TerrainIntent) error { return nil }
			d.publishState()
			request.Sequence, request.World = 1, pointWorld(d, 4, 4)
			if _, err := d.StampBrush(command(d, "retry-noise"), request); err != nil || r8PeekRandom(t, process) != 24464 {
				t.Fatal("失败同ID重试没有从原流完成全部九点", failure, err)
			}
		})
	}
}

func TestR12NoiseHistoryReplayNoopAndBudgets(t *testing.T) {
	t.Run("一笔多事件取消历史和重放不抽", func(t *testing.T) {
		d, process := r12NoiseFixture(t, 17, 17, 1, 85)
		before := r8Points(t, d)
		r12BeginNoise(t, d, "history", 1, BrushSquare)
		meta := command(d, "history-stamp")
		request := BrushStamp{StrokeID: "history", Sequence: 1, World: pointWorld(d, 4, 4)}
		first, err := d.StampBrush(meta, request)
		if err != nil || first.Change.Noop || r8PeekRandom(t, process) != 18467 {
			t.Fatal("首Noise未真实提交", err)
		}
		if replay, err := d.StampBrush(meta, request); err != nil || !replay.Change.Replayed || len(replay.Change.Points)+len(replay.Change.Pathing) != 0 || replay.NextSequence != 2 || r8PeekRandom(t, process) != 18467 {
			t.Fatal("幂等重放重抽或重复投递正文", err)
		}
		request.Shift = true
		if _, err := d.StampBrush(meta, request); !errors.Is(err, ErrCommandConflict) || r8PeekRandom(t, process) != 18467 {
			t.Fatal("同ID混参未拒或重抽", err)
		}
		r8Stamp(t, d, "history", 2, 4, 4, true)
		end := endOK(t, d, "history", 2, true)
		after := r8Points(t, d)
		if !end.Cancelled || !d.State().CanUndo || d.cursor != 1 || bytes.Equal(before, after) || r8PeekRandom(t, process) != 6334 {
			t.Fatal("取消撤掉已提交事件或手势未合并历史")
		}
		if _, err := d.Undo(command(d, "undo-noise")); err != nil || !bytes.Equal(r8Points(t, d), before) || r8PeekRandom(t, process) != 6334 {
			t.Fatal("Undo重抽或未恢复完整7B", err)
		}
		if _, err := d.Redo(command(d, "redo-noise")); err != nil || !bytes.Equal(r8Points(t, d), after) || r8PeekRandom(t, process) != 6334 {
			t.Fatal("Redo重抽或未恢复真实after", err)
		}
	})
	t.Run("原余数十净零仍消费且保Redo", func(t *testing.T) {
		seed := r12SeedForResidue(t, 10)
		d, process := r12NoiseFixture(t, 9, 9, seed, 85)
		applyOK(t, d, "branch", Edit{Height: []HeightEdit{{Rect: [4]int{4, 4, 4, 4}, DeltaRaw: 4}}})
		if _, err := d.Undo(command(d, "branch-undo")); err != nil {
			t.Fatal(err)
		}
		before, phase := d.State(), r8PeekRandom(t, process)
		cursor, historyCount := d.cursor, len(d.history)
		r12BeginNoise(t, d, "noop", 1, BrushSquare)
		meta := command(d, "noop-stamp")
		request := BrushStamp{StrokeID: "noop", Sequence: 1, World: pointWorld(d, 4, 4)}
		got, err := d.StampBrush(meta, request)
		state := seed
		r12RandomReference(&state)
		if err != nil || !got.Change.Noop || got.Change.Revision != before.Revision || got.NextSequence != 2 || len(got.Change.Points) != 0 || d.cursor != cursor || len(d.history) != historyCount || r8PeekRandom(t, process) != r8RawAfterState(state) || r8PeekRandom(t, process) == phase {
			t.Fatal("成功净零未消费一次或错误清Redo", err)
		}
		if replay, err := d.StampBrush(meta, request); err != nil || !replay.Change.Replayed || r8PeekRandom(t, process) != r8RawAfterState(state) {
			t.Fatal("净零memo重放再次抽样", err)
		}
		endOK(t, d, "noop", 1, false)
		if !d.State().CanRedo {
			t.Fatal("净零结束清空既有Redo")
		}
	})
	t.Run("混合字段和失配规则仍拒绝", func(t *testing.T) {
		d, process := r12NoiseFixture(t, 9, 9, 1, 85)
		base := BrushBegin{StrokeID: "bad", Tool: BrushNoise, Size: 1, Shape: BrushSquare, RulesID: d.brushRules.ID}
		for n := 0; n < 5; n++ {
			b := base
			switch n {
			case 0:
				b.Texture = &TextureBrush{}
			case 1:
				b.Cliff = &CliffBrush{}
			case 2:
				b.Ramp = &RampBrush{Entry: RampNative}
			case 3:
				b.RulesID = "stale"
			case 4:
				b.Size = 9
			}
			before := d.State()
			if _, err := d.BeginBrush(command(d, fmt.Sprintf("bad-%d", n)), b); err == nil || d.State() != before || d.stroke != nil || r8PeekRandom(t, process) != 41 {
				t.Fatal("非法Noise混合字段/规则/尺寸进入作者", n, err)
			}
		}
	})
}

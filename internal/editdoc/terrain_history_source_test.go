package editdoc

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
	"unsafe"
)

func TestR13TerrainHistoryTrustedSourcesAndReplay(t *testing.T) {
	for _, tc := range []struct {
		name      string
		source    TerrainHistorySource
		cancelled bool
		paint     func(*testing.T) (*Document, BrushReceipt)
	}{
		{"高度取消仍封原源", TerrainHistoryHeightMaterial, true, func(t *testing.T) (*Document, BrushReceipt) {
			d := r11ScaleDocument(t, 17)
			beginOK(t, d, "source", BrushRaise, 1)
			return d, stampOK(t, d, "source", 1, 8, 8)
		}},
		{"材质", TerrainHistoryHeightMaterial, false, func(t *testing.T) (*Document, BrushReceipt) {
			d := r11ScaleDocument(t, 17)
			_, err := d.BeginBrush(command(d, "source-begin"), BrushBegin{StrokeID: "source", Tool: BrushTexture, Size: 1, Shape: BrushSquare, RulesID: d.brushRules.ID, Texture: &TextureBrush{GroundID: d.terrain.GroundIDs[0], Variation: 1}})
			if err != nil {
				t.Fatal(err)
			}
			return d, stampOK(t, d, "source", 1, 8, 8)
		}},
		{"悬崖", TerrainHistoryTopology, false, func(t *testing.T) (*Document, BrushReceipt) {
			d := r11ScaleDocument(t, 17)
			r10Begin(t, d, "source", CliffRaiseOne, 1)
			return d, r10Stamp(t, d, "source", 1, 8, 8)
		}},
		{"坡道", TerrainHistoryRamp, false, func(t *testing.T) (*Document, BrushReceipt) {
			var ref struct {
				Cases []struct {
					BeforeHex string
					World     [2]float64
				}
			}
			if err := json.Unmarshal(r11Reference(t)["author"], &ref); err != nil || len(ref.Cases) == 0 {
				t.Fatal("原坡道输入缺失", err)
			}
			d := r11Open(t, r11Hex(t, ref.Cases[0].BeforeHex), [][4]byte{{'L', 'd', 'r', 't'}}, false)
			r11Begin(t, d, "source", r11Keep())
			return d, r11Stamp(t, d, "source", 1, ref.Cases[0].World, false)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, painted := tc.paint(t)
			if painted.Change.Noop || painted.Change.Terrain == nil || len(painted.Change.Points) == 0 || !d.terrainRuntime.surface.Scheduled() {
				t.Fatal("来源夹具不是实际scheduled作者", painted.Change)
			}
			if info := painted.Change.Terrain.Info(); info.History || info.HistorySource != TerrainHistoryUnknown {
				t.Fatal("即时作者冒历史来源", info)
			}
			paintedPoints := r8Points(t, d)
			endOK(t, d, "source", 1, tc.cancelled)
			if len(d.history) != 1 || d.history[0].terrainSource != tc.source {
				t.Fatal("EndBrush未封存实际原作者类别", d.history)
			}
			phase := r8PeekRandom(t, d.random)
			meta := command(d, "source-undo")
			undo, err := d.Undo(meta)
			if err != nil || undo.Terrain == nil {
				t.Fatal("Undo未产生实际计划", err)
			}
			info := undo.Terrain.Info()
			if !info.History || info.HistorySource != tc.source || r8PeekRandom(t, d.random) != phase {
				t.Fatal("Undo以回放Kind/净位推来源或重抽", info)
			}
			info.History, info.HistorySource = false, TerrainHistoryUnknown
			if got := undo.Terrain.Info(); !got.History || got.HistorySource != tc.source {
				t.Fatal("Info副本可伪造opaque计划来源")
			}
			beforeReplay := d.State()
			if replay, err := d.Undo(meta); err != nil || !replay.Replayed || replay.Terrain != nil || d.State() != beforeReplay || r8PeekRandom(t, d.random) != phase {
				t.Fatal("Undo memo重复回放/推进来源状态", err)
			}
			redo, err := d.Redo(command(d, "source-redo"))
			if err != nil || redo.Terrain == nil || !redo.Terrain.Info().History || redo.Terrain.Info().HistorySource != tc.source || !bytes.Equal(paintedPoints, r8Points(t, d)) || r8PeekRandom(t, d.random) != phase {
				t.Fatal("Redo丢原作者类别/净7B或重抽", err)
			}
		})
	}
}

func TestR13TerrainHistoryIdenticalHeightNetSourcesAndAtomicity(t *testing.T) {
	for _, source := range []TerrainHistorySource{TerrainHistoryUnknown, TerrainHistoryHeightMaterial, TerrainHistoryTopology, TerrainHistoryRamp, TerrainHistoryRawHeight} {
		t.Run(string(rune('0'+source)), func(t *testing.T) {
			d := r11ScaleDocument(t, 17)
			painted := applyOK(t, d, "raw", Edit{Height: []HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 1}}})
			if len(d.history) != 1 || d.history[0].terrainSource != TerrainHistoryRawHeight || painted.Terrain == nil || painted.Terrain.Info().History || painted.Terrain.Info().HistorySource != TerrainHistoryUnknown {
				t.Fatal("Apply原高度来源未封存或提前冒历史")
			}
			// 同一真实低14净证分别配原类别；此内部对抗夹具不声称重新执行了cliff/ramp。
			// 目的是证明历史来源不会因净位相同而自动晋升为HeightMaterial。
			d.history[0].terrainSource = source
			cause := errors.New("原类别的完整消费者拒绝")
			policyCalls := 0
			d.terrainPolicy = func(in TerrainIntent) error {
				policyCalls++
				if in.Terrain == nil || !in.Terrain.Info().History || in.Terrain.Info().HistorySource != source || in.Terrain.Info().Kind != TerrainPlanTopology {
					t.Fatal("政策未看到同体scheduled历史及原来源")
				}
				for _, point := range in.Points {
					if (point.Before[1]^point.After[1])&0xc0 != 0 || !bytes.Equal(point.Before[2:], point.After[2:]) {
						t.Fatal("来源对抗夹具不再仅低14净变化")
					}
				}
				return cause
			}
			state, before, surface := d.State(), r8Points(t, d), d.terrainRuntime.surface
			cursor, phase := d.cursor, r8PeekRandom(t, d.random)
			meta := command(d, "retry-history")
			if _, err := d.Undo(meta); !errors.Is(err, cause) || policyCalls != 1 || d.State() != state || !bytes.Equal(before, r8Points(t, d)) || d.cursor != cursor || d.terrainRuntime.surface != surface || r8PeekRandom(t, d.random) != phase || d.history[0].terrainSource != source {
				t.Fatal("来源政策拒绝未原子保留历史/派生/随机", err)
			}
			if _, exists := d.memos[meta.CommandID]; exists {
				t.Fatal("失败历史抢占memo")
			}
			d.terrainPolicy = func(in TerrainIntent) error {
				if in.Terrain == nil || !in.Terrain.Info().History || in.Terrain.Info().HistorySource != source {
					t.Fatal("同ID重试丢原来源")
				}
				return nil
			}
			undo, err := d.Undo(meta)
			if err != nil || undo.Terrain == nil || undo.Terrain.Info().HistorySource != source || d.cursor != cursor-1 || r8PeekRandom(t, d.random) != phase {
				t.Fatal("同ID失败重试不保原来源", err)
			}
			beforeCAS := d.State()
			if _, err := d.Redo(Meta{CommandID: "wrong-cas", ExpectedRevision: d.revision - 1}); !errors.Is(err, ErrRevisionConflict) || d.State() != beforeCAS {
				t.Fatal("来源出口改变CAS拒绝", err)
			}
			redo, err := d.Redo(command(d, "retry-redo"))
			if err != nil || redo.Terrain == nil || redo.Terrain.Info().HistorySource != source || !bytes.Equal(before, r8Points(t, d)) || r8PeekRandom(t, d.random) != phase {
				t.Fatal("重做把相同低14净证当成高度来源", err)
			}
		})
	}
}

func TestR13TerrainHistoryMetadataBudgetAndNoop(t *testing.T) {
	for _, brush := range []bool{false, true} {
		d := r11ScaleDocument(t, 17)
		want := int64(unsafe.Sizeof(historyEntry{})) + 32
		d.historyLimit = want - 1
		if brush {
			beginOK(t, d, "budget", BrushRaise, 1)
		}
		state, before, phase := d.State(), r8Points(t, d), r8PeekRandom(t, d.random)
		meta := command(d, "budget-retry")
		accept := func() (ChangeSet, error) {
			if brush {
				r, err := d.StampBrush(meta, BrushStamp{StrokeID: "budget", Sequence: 1, World: pointWorld(d, 8, 8)})
				return r.Change, err
			}
			return d.Apply(meta, Edit{Height: []HeightEdit{{Rect: [4]int{8, 8, 8, 8}, DeltaRaw: 1}}})
		}
		if _, err := accept(); !errors.Is(err, ErrHistoryBudget) || d.State() != state || !bytes.Equal(before, r8Points(t, d)) || r8PeekRandom(t, d.random) != phase {
			t.Fatal("来源元数据漏记基础信用或失败有副作用", brush, err)
		}
		d.historyLimit = want
		painted, err := accept()
		if err != nil || painted.Noop || len(painted.Points) != 1 {
			t.Fatal("单点精确来源信用不能重试", brush, err)
		}
		if brush {
			endOK(t, d, "budget", 1, false)
		}
		if d.State().HistoryBytes != want || len(d.history) != 1 || d.history[0].cost != want {
			t.Fatal("入栈来源元数据与真实基础信用不一致", brush, d.State().HistoryBytes, want)
		}
		if _, err = d.Undo(command(d, "budget-undo")); err != nil {
			t.Fatal(err)
		}
		state, count := d.State(), len(d.history)
		noop, err := d.Undo(command(d, "empty-undo"))
		if err != nil || !noop.Noop || noop.Terrain != nil || d.State() != state || len(d.history) != count || !d.State().CanRedo {
			t.Fatal("空历史伪造来源/计划或丢Redo", brush, err)
		}
	}
}

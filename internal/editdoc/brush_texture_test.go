package editdoc

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
)

func r2BeginTexture(t testing.TB, d *Document, id string, size uint8, variation int32) {
	t.Helper()
	_, err := d.BeginBrush(command(d, id+"-begin"), BrushBegin{StrokeID: id, Tool: BrushTexture, Size: size, Shape: BrushSquare, RulesID: d.brushRules.ID, Texture: &TextureBrush{GroundID: d.terrain.GroundIDs[1], Variation: variation}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestR2TextureAtomicPolicyBudgetRetryAndHistory(t *testing.T) {
	d, rules := r2Document(t, 17, 17, nil)
	r2Bind(t, d, rules)
	r2BeginTexture(t, d, "paint", 2, -1)
	before, _ := d.InitialScene()
	state, nextRaw := d.State(), r8PeekRandom(t, d.random)
	oldPage := d.pathing.pages[0]
	denied := errors.New("实际点政策拒绝")
	d.terrainPolicy = func(v TerrainIntent) error {
		if len(v.Points) != 0 {
			return denied
		}
		return nil
	}
	meta := command(d, "retry")
	request := BrushStamp{StrokeID: "paint", Sequence: 1, World: pointWorld(d, 8, 8)}
	if _, err := d.StampBrush(meta, request); !errors.Is(err, denied) {
		t.Fatal(err)
	}
	if got, _ := d.InitialScene(); !reflect.DeepEqual(got, before) || d.State() != state || r8PeekRandom(t, d.random) != nextRaw || &d.pathing.pages[0][0] != &oldPage[0] {
		t.Fatal("政策失败污染作者/页/历史/随机")
	}
	d.terrainPolicy = func(TerrainIntent) error { return nil }
	limit := d.historyLimit
	d.historyLimit = 1
	if _, err := d.StampBrush(meta, request); !errors.Is(err, ErrHistoryBudget) {
		t.Fatalf("预算失败=%v", err)
	}
	if r8PeekRandom(t, d.random) != nextRaw || d.State() != state {
		t.Fatal("预算失败仍推进")
	}
	d.historyLimit = limit
	first, err := d.StampBrush(meta, request)
	if err != nil || first.Change.Noop {
		t.Fatalf("同ID失败后不能重试：%v", err)
	}
	replayed, err := d.StampBrush(meta, request)
	if err != nil || !replayed.Change.Replayed || len(replayed.Change.Points)+len(replayed.Change.Pathing) != 0 {
		t.Fatal("成功memo重复发delta")
	}
	request.Sequence = 2
	if _, err := d.StampBrush(meta, request); !errors.Is(err, ErrCommandConflict) {
		t.Fatal("同ID异请求未拒")
	}
	stampOK(t, d, "paint", 2, 9, 8)
	endOK(t, d, "paint", 2, true)
	if len(d.history) != 1 || d.State().ActiveStrokeID != "" {
		t.Fatal("取消没有封存整个手势")
	}
	if _, err := d.Undo(command(d, "undo")); err != nil {
		t.Fatal(err)
	}
	after, _ := d.InitialScene()
	if !bytes.Equal(after.Terrain.Points, before.Terrain.Points) {
		t.Fatal("手势Undo不完整")
	}
	lastRaw := r8PeekRandom(t, d.random)
	if _, err := d.Redo(command(d, "redo")); err != nil || r8PeekRandom(t, d.random) != lastRaw {
		t.Fatal("Redo重新抽variation")
	}
}

func TestR2TextureFullChunkTailAndPaletteGate(t *testing.T) {
	t.Run("实际外点必须受政策核验", func(t *testing.T) {
		d, rules := r2Document(t, 13, 13, nil)
		// 选择点(5,5)，但同chunk(1,1)的(8,8)也进入原完整5×5尾。
		p := d.point(8*13 + 8)
		p[4] = 0x21
		rebaseFixturePoints(d)
		r2Bind(t, d, rules)
		r2BeginTexture(t, d, "tail", 1, 3)
		before, _ := d.InitialScene()
		blocked := false
		d.terrainPolicy = func(v TerrainIntent) error {
			for _, p := range v.Points {
				if p.X == 8 && p.Y == 8 {
					blocked = true
					return ErrUnsupported
				}
			}
			return nil
		}
		meta := command(d, "tail-stamp")
		req := BrushStamp{StrokeID: "tail", Sequence: 1, World: pointWorld(d, 5, 5)}
		if _, err := d.StampBrush(meta, req); !errors.Is(err, ErrUnsupported) || !blocked {
			t.Fatal("外扩尾点未统一预检")
		}
		if got, _ := d.InitialScene(); !bytes.Equal(got.Terrain.Points, before.Terrain.Points) {
			t.Fatal("失败仍发布选择点")
		}
		d.terrainPolicy = func(TerrainIntent) error { return nil }
		result, err := d.StampBrush(meta, req)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, p := range result.Change.Points {
			if p.X == 8 && p.Y == 8 {
				found = p.Before[4]&32 != 0 && p.After[4]&32 == 0
			}
		}
		if !found {
			t.Fatal("漏完整chunk去blight尾")
		}
	})
	t.Run("已寻址palette与失败关闭", func(t *testing.T) {
		d, rules := r2Document(t, 9, 9, nil)
		r2Bind(t, d, rules)
		base := BrushBegin{StrokeID: "palette", Tool: BrushTexture, Size: 1, Shape: BrushCircle, RulesID: d.brushRules.ID, Texture: &TextureBrush{GroundID: [4]byte{'N', 'E', 'W', '!'}, Variation: 0}}
		if _, err := d.BeginBrush(command(d, "unknown"), base); !errors.Is(err, ErrUnsupported) {
			t.Fatal("热新增palette未拒")
		}
		for len(d.terrain.GroundIDs) < 17 {
			d.terrain.GroundIDs = append(d.terrain.GroundIDs, [4]byte{'T', byte(len(d.terrain.GroundIDs)), 0, 0})
		}
		base.Texture.GroundID = d.terrain.GroundIDs[16]
		if _, err := d.BeginBrush(command(d, "index16"), base); !errors.Is(err, ErrUnsupported) {
			t.Fatal("第17项被低4位截断")
		}
		base.Texture.GroundID = d.terrain.GroundIDs[0]
		base.Texture.Variation = 32
		if _, err := d.BeginBrush(command(d, "badvariation"), base); !errors.Is(err, ErrInvalidEdit) {
			t.Fatal("非法variation未拒")
		}
		d.pathing = nil
		base.Texture.Variation = 0
		if _, err := d.BeginBrush(command(d, "unbound"), base); !errors.Is(err, ErrUnsupported) {
			t.Fatal("未冷准备即允许texture")
		}
	})
}

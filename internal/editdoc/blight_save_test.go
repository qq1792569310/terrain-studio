package editdoc

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/mpq"
)

// 全网格金值只按事前给定矩形写字面60/40，不调用产品pathing核或selector投影。
func r8ExpectedWPM(w, h, centerX, centerY int, set bool) []byte {
	cells := bytes.Repeat([]byte{0x40}, w*h)
	if set {
		for y := centerY*4 - 2; y <= centerY*4+1; y++ {
			for x := centerX*4 - 2; x <= centerX*4+1; x++ {
				if x >= 0 && y >= 0 && x < w && y < h {
					cells[y*w+x] = 0x60
				}
			}
		}
	}
	return r2WPM(w, h, cells)
}

func TestR8BlightPathingSaveAndReopen(t *testing.T) {
	t.Run("局部COW与其它层sticky31保持", func(t *testing.T) {
		terrain, rules, pathing := r8Input(33, 33, BuildBlightDCT(0, 0, 0, 0, 0))
		pathing.Placements = []PlacementPathingRule{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, Kind: "doodad", Alive: r2Solid(1, 1, 1, 0, 0)}}
		d := r8OpenInput(t, terrain, rules, pathing, r8Process(t, 1), 0x40, "cow")
		placements := make([]PlacementSpec, 32)
		for i := range placements {
			placements[i] = simplePlacement(384, 384)
		}
		applyOK(t, d, "sticky-add", Edit{Add: placements})
		if _, err := d.Undo(command(d, "sticky-undo")); err != nil {
			t.Fatal(err)
		}
		index := 11*128 + 11
		warm := d.pathing.cell(index)
		if warm.counts[0]&31 != 31 || pathingDisk(warm.layers, 3) != 0xc2 {
			t.Fatal("未实际建立原暖态sticky31前置", warm)
		}
		oldPage := d.pathing.pages[index/pathingPageCells]
		oldPageCopy := append([]pathingCell(nil), oldPage...)
		far := d.pathing.pages[len(d.pathing.pages)-1]
		allBefore := make([]pathingCell, 128*128)
		for n := range allBefore {
			allBefore[n] = d.pathing.cell(n)
		}
		r8Begin(t, d, "blight", 1, BrushSquare)
		set := r8Stamp(t, d, "blight", 1, 3, 3, false)
		endOK(t, d, "blight", 1, false)
		if len(set.Change.Points) != 1 || len(set.Change.Pathing) != 16 || &d.pathing.pages[index/pathingPageCells][0] == &oldPage[0] || &d.pathing.pages[len(d.pathing.pages)-1][0] != &far[0] || !reflect.DeepEqual(oldPage, oldPageCopy) {
			t.Fatal("荒芜尾未局部COW或污染旧/远页")
		}
		for n, before := range allBefore {
			after := d.pathing.cell(n)
			if before.layers&0xffffff00 != after.layers&0xffffff00 || before.counts != after.counts {
				t.Fatal("地形尾覆写对象层/暖计数", n)
			}
		}
		if pathingDisk(d.pathing.cell(index).layers, 3) != 0xe2 {
			t.Fatal("地形荒芜位未与sticky对象层合成")
		}
		if _, err := d.Undo(command(d, "undo-set")); err != nil || pathingDisk(d.pathing.cell(index).layers, 3) != 0xc2 || d.pathing.cell(index).counts[0]&31 != 31 {
			t.Fatal("Undo回滚了暖计数快照", err)
		}
	})
	t.Run("V14作者净0保留原WPM与失败checkpoint", func(t *testing.T) {
		terrain, rules, pathing := r8Input(7, 7, BuildBlightDCT(0, 0, 0, 0, 0))
		for n := 0; n < 49; n++ {
			terrain.Points[n*7+4] = 1
		}
		d := r8OpenInput(t, terrain, rules, pathing, r8Process(t, 1), 0, "v14-save")
		dir := r2SavePaths(t, d)
		r8Begin(t, d, "net", 1, BrushSquare)
		set := r8Stamp(t, d, "net", 1, 3, 3, false)
		if len(set.Change.Pathing) != 16 {
			t.Fatal("V14 set公开Save3净delta不是16格")
		}
		for _, c := range set.Change.Pathing {
			if c.X < 10 || c.X > 13 || c.Y < 10 || c.Y > 13 || c.Before != 0x40 || c.After != 0x60 {
				t.Fatal("V14 pathing矩形/原值不符", c)
			}
		}
		if got, err := d.ReadPathing(2, [4]int{0, 0, 23, 23}); err != nil || !bytes.Equal(got.Cells, r8ExpectedWPM(24, 24, 3, 3, true)[16:]) {
			t.Fatal("set完整576格不符", err)
		}
		r8Stamp(t, d, "net", 2, 3, 3, true)
		endOK(t, d, "net", 2, false)
		if got, err := d.ReadPathing(3, [4]int{0, 0, 23, 23}); err != nil || !bytes.Equal(got.Cells, r8ExpectedWPM(24, 24, 3, 3, false)[16:]) {
			t.Fatal("clear后完整576格不是40", err)
		}
		// 派生回到打开基线，原WPM全0字节原样保留。
		want := r2WPM(24, 24, make([]byte, 576))
		if d.State().Dirty || d.State().DerivedDirty || d.State().CanUndo || d.originalDiff != 0 {
			t.Fatal("作者净0后仍报dirty")
		}
		state := d.State()
		failure := errors.New("首份WPM发布失败")
		d.saver = func(_, _ string, writes map[string][]byte, _ mpq.SaveChecks, _ mpq.Logf) error {
			if len(writes) != 1 || !bytes.Equal(writes["war3map.wpm"], want) {
				t.Fatal("作者净0未保留原WPM字节或错误写W3E/DOO")
			}
			return failure
		}
		if _, err := d.SaveAs(filepath.Join(dir, "failed.w3x")); !errors.Is(err, failure) || d.State() != state {
			t.Fatal("失败建立了checkpoint", err)
		}
		var saved map[string][]byte
		d.saver = func(_, _ string, writes map[string][]byte, checks mpq.SaveChecks, _ mpq.Logf) error {
			if err := checks.BeforePublish(); err != nil {
				return err
			}
			saved = writes
			*checks.PublishedSHA256 = fmt.Sprintf("%x", sha256.Sum256(want))
			return nil
		}
		if receipt, err := d.SaveAs(filepath.Join(dir, "success.w3x")); err != nil || !reflect.DeepEqual(receipt.WrittenMembers, []string{"war3map.wpm"}) || len(saved) != 1 || !bytes.Equal(saved["war3map.wpm"], want) || d.State().Dirty || d.State().DerivedDirty || !d.State().PathingTouched {
			t.Fatal("完整WPM成功checkpoint不符", err)
		}
	})
	t.Run("真实归档完整N七字节写集前缀与新Doc重开", func(t *testing.T) {
		terrain, rules, pathing := r8Input(7, 7, BuildBlightDCT(100, 100, 100, 100, 100))
		terrain.GroundIDs, rules.Blight.Ground, pathing.Ground = nil, nil, nil
		for n := 0; n < 17; n++ {
			var id [4]byte
			copy(id[:], fmt.Sprintf("T%03d", n))
			terrain.GroundIDs = append(terrain.GroundIDs, id)
			rules.Blight.Ground = append(rules.Blight.Ground, BlightGroundRule{id, true, 100})
			pathing.Ground = append(pathing.Ground, GroundPathingRule{id, 1, 1, 1})
		}
		rules.Blight.Ground[16].Priority = -1
		for n := 0; n < 49; n++ {
			terrain.Points[n*7+4] = 2
		}
		process := r8Process(t, 1)
		template := r8OpenInput(t, terrain, rules, pathing, process, 0x40, "template")
		rawTerrain := append(bytes.Clone(template.rawTerrain), 0xa3, 0x00, 0xff)
		originalWPM := r8ExpectedWPM(24, 24, 3, 3, false)
		unknown, shd, misc := []byte{0x52, 0x38, 0, 0xff}, bytes.Repeat([]byte{0x35}, 576), []byte("[Blight]\nDCT_s1=100\n")
		dir := testDirectory(t)
		bodyPath := filepath.Join(dir, "input.mpq")
		a, err := mpq.Create(bodyPath, 64)
		if err != nil {
			t.Fatal(err)
		}
		members := map[string][]byte{"war3map.w3e": rawTerrain, "war3map.doo": template.rawDoodads, "war3map.wpm": originalWPM, "war3map.shd": shd, "war3mapMisc.txt": misc, "opaque/r8.bin": unknown}
		for name, body := range members {
			// 低层归档创建使用MPQ分隔符，逻辑名仍保正斜杠以覆盖公开读取规范化。
			archiveName := strings.ReplaceAll(name, "/", "\\")
			if err := a.Upsert(archiveName, body); err != nil {
				a.Close()
				t.Fatal(err)
			}
		}
		if err := a.Flush(); err != nil {
			a.Close()
			t.Fatal(err)
		}
		if err := a.Close(); err != nil {
			t.Fatal(err)
		}
		body, err := os.ReadFile(bodyPath)
		if err != nil {
			t.Fatal(err)
		}
		prefix := bytes.Repeat([]byte{0x5a}, 512)
		original := append(bytes.Clone(prefix), body...)
		source := filepath.Join(dir, "source.w3x")
		if err := os.WriteFile(source, original, 0o600); err != nil {
			t.Fatal(err)
		}
		d, err := Open(source, OpenOptions{DocumentID: "archive-author", WorkDir: filepath.Join(dir, "work"), Random: process, BrushRules: rules, TerrainPolicy: func(TerrainIntent) error { return nil }})
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		// 先证明全部原成员经同一公开入口可读，再判断编辑和保存的完整保护。
		for name, want := range members {
			if got, err := d.ReadOriginalMember(name); err != nil || !bytes.Equal(got, want) {
				t.Fatal("保存前原夹具完整成员不符", name, err)
			}
		}
		pathing.DocID, pathing.Revision = d.id, 1
		r2Bind(t, d, pathing)
		r8Begin(t, d, "paint", 1, BrushSquare)
		set := r8Stamp(t, d, "paint", 1, 3, 3, false)
		endOK(t, d, "paint", 1, false)
		wantPoints := bytes.Clone(terrain.Points)
		for y := 1; y <= 5; y++ {
			for x := 1; x <= 5; x++ {
				wantPoints[(y*7+x)*7+4] = 0
			}
		}
		wantPoints[24*7+4] = 32
		wantTerrain := bytes.Clone(rawTerrain)
		copy(wantTerrain[d.pointOffset:], wantPoints)
		wantWPM := r8ExpectedWPM(24, 24, 3, 3, true)
		if len(set.Change.Points) != 25 || !bytes.Equal(r8Points(t, d), wantPoints) || d.blightGround != 16 {
			t.Fatal("真实归档fullN/index16作者不符")
		}
		output := filepath.Join(dir, "saved.w3x")
		receipt, err := d.SaveAs(output)
		if err != nil || !reflect.DeepEqual(receipt.WrittenMembers, []string{"war3map.w3e", "war3map.wpm"}) || d.State().Dirty || !d.State().PathingTouched || r8PeekRandom(t, process) != 292 {
			t.Fatal("保存写集/随机/checkpoint不符", receipt, err)
		}
		saved, err := os.ReadFile(output)
		if err != nil || len(saved) < 512 || !bytes.Equal(saved[:512], prefix) {
			t.Fatal("归档前缀不保", err)
		}
		if raw, err := os.ReadFile(source); err != nil || !bytes.Equal(raw, original) {
			t.Fatal("原图被改", err)
		}
		freshProcess := r8Process(t, 0)
		reopened, err := Open(output, OpenOptions{DocumentID: "new-doc", WorkDir: filepath.Join(dir, "reopen-work"), Random: freshProcess, BrushRules: rules, TerrainPolicy: func(TerrainIntent) error { return nil }})
		if err != nil {
			t.Fatal(err)
		}
		defer reopened.Close()
		for name, want := range members {
			if name == "war3map.w3e" {
				want = wantTerrain
			}
			if name == "war3map.wpm" {
				want = wantWPM
			}
			if got, err := reopened.ReadOriginalMember(name); err != nil || !bytes.Equal(got, want) {
				t.Fatal("完整保存成员不符", name, err)
			}
		}
		pathing.DocID, pathing.Revision = reopened.id, 1
		r2Bind(t, reopened, pathing)
		grid, err := reopened.ReadPathing(1, [4]int{0, 0, 23, 23})
		seed, seedErr := reopened.InitialScene()
		if err != nil || seedErr != nil || !bytes.Equal(grid.Cells, wantWPM[16:]) || !bytes.Equal(seed.Terrain.Points, wantPoints) || !reflect.DeepEqual(seed.Terrain.GroundIDs, terrain.GroundIDs) || reopened.State().CanUndo || reopened.State().CanRedo || reopened.State().HistoryBytes != 0 || reopened.State().PathingTouched || reopened.State().Dirty || reopened.pathing.diff != 0 || r8PeekRandom(t, freshProcess) != 38 {
			t.Fatal("新Doc冷重开未保完整作者/WPM/原表或复用了旧进程相位", err, seedErr)
		}
	})
}

package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"path/filepath"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/mpq"
	"terrainstudiokaijuv3/internal/sceneimport"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
	"terrainstudiokaijuv3/internal/war3/w3e"
)

func r8AppProcess(t *testing.T) *kkwerand.Process {
	t.Helper()
	p, err := kkwerand.NewProcess(func() (uint32, error) { return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func r8AppPeek(t *testing.T, p *kkwerand.Process) uint32 {
	t.Helper()
	tx, err := p.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Abort()
	v, err := tx.Next15()
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func r8AppPrepared(t *testing.T, size int) *sceneimport.Prepared {
	t.Helper()
	p := r6AppPrepared(t, size, size, [2]float32{})
	r7RecoveryBlight(t, p)
	p.Terrain.GroundIDs = append(p.Terrain.GroundIDs, [4]byte{'O', 'T', 'H', 'R'})
	p.Rules.MinHeight = -2048
	p.Rules.MaxSlope = 85
	p.Rules.Blight = &editdoc.BlightBrushRules{DCT: editdoc.BuildBlightDCT(100, 100, 100, 100, 100), Ground: []editdoc.BlightGroundRule{{ID: p.Terrain.GroundIDs[0], Present: true, Priority: 2}, {ID: p.Terrain.GroundIDs[1], Present: true, Priority: 1}}}
	return p
}

// 用真实公开Open和路径规则绑定取得作者；随机指针经过生产同一OpenOptions接线。
func r8AppOpen(t *testing.T, c *Controller, p *sceneimport.Prepared, policy editdoc.TerrainPolicy) *editdoc.Document {
	t.Helper()
	size := p.Terrain.Width
	terrain := (&w3e.Terrain{Version: 11, MainTileset: 'L', Custom: 1, Width: int32(size), Height: int32(p.Terrain.Height), GroundIDs: p.Terrain.GroundIDs, Points: bytes.Clone(p.GroundBytes)}).Build()
	doo := make([]byte, 24)
	copy(doo, "W3do")
	doo[4], doo[8] = 8, 11
	w, h := (size-1)*4, (p.Terrain.Height-1)*4
	wpm := make([]byte, 16+w*h)
	copy(wpm, "MP3W")
	binary.LittleEndian.PutUint32(wpm[8:], uint32(w))
	binary.LittleEndian.PutUint32(wpm[12:], uint32(h))
	for n := 16; n < len(wpm); n++ {
		wpm[n] = 0x40
	}
	path := filepath.Join(t.TempDir(), "r8.w3x")
	a, err := mpq.Create(path, 4096)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []struct {
		name string
		raw  []byte
	}{{"war3map.w3e", terrain}, {"war3map.doo", doo}, {"war3map.wpm", wpm}} {
		if err = a.Upsert(m.name, m.raw); err != nil {
			_ = a.Close()
			t.Fatal(err)
		}
	}
	if err = a.Close(); err != nil {
		t.Fatal(err)
	}
	options := c.authorOpenOptions(t.TempDir(), nil, &p.Rules, nil)
	options.DocumentID = p.Scene.DocID
	options.TerrainPolicy = policy
	doc, err := editdoc.Open(path, options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = doc.Close() })
	x, y := float32(size-1)*128, float32(p.Terrain.Height-1)*128
	rules := editdoc.PathingRules{ID: "r8-app-pathing", DocID: p.Scene.DocID, Revision: 1, Bounds: [4][2]float32{{0, 0}, {x, 0}, {0, y}, {x, y}}}
	for _, id := range p.Terrain.GroundIDs {
		rules.Ground = append(rules.Ground, editdoc.GroundPathingRule{ID: id, Buildable: 1, Walkable: 1, Flyable: 1})
	}
	if err = doc.BindPathingRules(rules); err != nil {
		t.Fatal(err)
	}
	return doc
}
func r8AppBegin(t *testing.T, d *editdoc.Document, p *sceneimport.Prepared, id string, size uint8) {
	t.Helper()
	if _, err := d.BeginBrush(editdoc.Meta{CommandID: id + "-begin", ExpectedRevision: d.State().Revision}, editdoc.BrushBegin{StrokeID: id, Tool: editdoc.BrushBlight, Size: size, Shape: editdoc.BrushSquare, RulesID: p.Rules.ID}); err != nil {
		t.Fatal(err)
	}
}

func TestR8ControllerProcessBindingAndRecovery(t *testing.T) {
	root := t.TempDir()
	calls := 0
	process, err := kkwerand.NewProcess(func() (uint32, error) { calls++; return 1, nil })
	if err != nil {
		t.Fatal(err)
	}
	for _, random := range []*kkwerand.Process{nil, {}} {
		if _, err = New(context.Background(), Options{Random: random}); !errors.Is(err, kkwerand.ErrUninitialized) {
			t.Fatal("控制器隐式初始化缺失流", err)
		}
	}
	var controllers []*Controller
	for _, name := range []string{"first", "second"} {
		c, err := New(context.Background(), Options{ProjectDir: root, WorkDir: filepath.Join(root, "tmp", name), Random: process})
		if err != nil {
			t.Fatal(err)
		}
		controllers = append(controllers, c)
		defer c.Close()
	}
	p := r8AppPrepared(t, 7)
	rulesID := p.Rules.ID
	for _, c := range controllers {
		if c.opts.Random != process || c.authorOpenOptions(t.TempDir(), nil, &p.Rules, nil).Random != process {
			t.Fatal("Open复制或替换Process")
		}
	}
	preview := controllers[0].runtime.random
	if controllers[0].runtime != controllers[1].runtime || controllers[0].runtime.authorRandom != process || preview == process || r8AppPeek(t, preview) != 41 {
		t.Fatal("同作者Process未复用独立预览流")
	}
	doc := r8AppOpen(t, controllers[0], p, func(editdoc.TerrainIntent) error { return nil })
	r8AppBegin(t, doc, p, "set", 1)
	if _, err = doc.StampBrush(editdoc.Meta{CommandID: "set", ExpectedRevision: 1}, editdoc.BrushStamp{StrokeID: "set", Sequence: 1, World: [2]float64{3 * 128, 3 * 128}}); err != nil {
		t.Fatal(err)
	}
	phase := r8AppPeek(t, process)
	if phase == 41 {
		t.Fatal("作者没有推进作者流")
	}
	if _, err = doc.EndBrush(editdoc.Meta{CommandID: "end", ExpectedRevision: doc.State().Revision}, editdoc.BrushEnd{StrokeID: "set", LastSequence: 1}); err != nil {
		t.Fatal(err)
	}
	if err = doc.Close(); err != nil {
		t.Fatal(err)
	}
	other := r8AppOpen(t, controllers[1], p, func(editdoc.TerrainIntent) error { return nil })
	if _, err = other.InitialScene(); err != nil {
		t.Fatal(err)
	}
	fresh := r6ClonePrepared(p)
	if err = restoreTerrainView(p, fresh); err != nil {
		t.Fatal("真实资源恢复失败", err)
	}
	if calls != 1 || r8AppPeek(t, process) != phase || r8AppPeek(t, preview) != 41 || p.Rules.ID != rulesID || fresh.Rules.ID != rulesID {
		t.Fatal("关闭／Open／恢复重抽、重播种或改变规则身份")
	}
	if !sceneimport.SameResources(p, fresh) {
		t.Fatal("独立恢复规则不同")
	}
}

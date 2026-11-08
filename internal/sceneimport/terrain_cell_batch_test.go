package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/w3i"
	"terrainstudiokaijuv3/internal/war3/water"
)

func TestTerrainPolicyCellBatchAcceptance(t *testing.T) {
	t.Run("Native矩形作者与历史", func(t *testing.T) { testTerrainCellBatchRectangle(t, true) })
	t.Run("无Native的旧读面", func(t *testing.T) { testTerrainCellBatchRectangle(t, false) })
	t.Run("真实浅水初建态", testTerrainCellBatchWaterCreation)
	t.Run("满批并行与原序首错", testTerrainCellBatchParallel)
	t.Run("收集错误排在待检格之后", func(t *testing.T) {
		cellErr, collectErr := errors.New("前项格政策错误"), errors.New("后项范围错误")
		for _, want := range []error{cellErr, collectErr} {
			batch := terrainCellBatch{check: func(id cliff.CellID) error {
				if id == 7 && want == cellErr {
					return cellErr
				}
				return nil
			}}
			if err := batch.add(7); err != nil {
				t.Fatal(err)
			}
			if err := batch.finish(collectErr); err != want {
				t.Fatalf("收集结束返回%v，预期%v", err, want)
			}
		}
	})
}

func testTerrainCellBatchRectangle(t *testing.T, native bool) {
	const edge = 33
	const side = edge - 1
	const lastX, lastY = 19, 15
	const lateCell = 23*side + 20
	const chunkCell = 3*side + 31
	initial := [7]byte{0, 32, 0, 0, 0, 11, 2}
	p, _, _, files := r10ColdFixture(t, func(files resourceMap, p *Prepared) {
		p.Terrain.Width, p.Terrain.Height = edge, edge
		p.Terrain.CenterX, p.Terrain.CenterY = -2048, -2048
		p.Scene.Terrain.Width, p.Scene.Terrain.Height = edge, edge
		p.Scene.Terrain.Center = [2]float32{-2048, -2048}
		p.Scene.Terrain.Points = make([][7]byte, edge*edge)
		for i := range p.Scene.Terrain.Points {
			p.Scene.Terrain.Points[i] = initial
		}
		p.GroundBytes = bytes.Repeat(initial[:], edge*edge)
		p.Terrain.Points = bytes.Clone(p.GroundBytes)
		const pathingSide = side * 4
		wpm := make([]byte, 16+pathingSide*pathingSide)
		copy(wpm, "MP3W")
		binary.LittleEndian.PutUint32(wpm[8:], pathingSide)
		binary.LittleEndian.PutUint32(wpm[12:], pathingSide)
		files["war3map.wpm"] = wpm
		info := files["war3map.w3i"]
		binary.LittleEndian.PutUint32(info[64:], side)
		binary.LittleEndian.PutUint32(info[68:], side)
		if native {
			compileTerrainCellBatchFixtureNative(t, p)
		}
	})
	if !p.TopologyReady() {
		t.Fatal("矩形夹具的拓扑目录未准备", p.Cliffs.TopologyPreparation)
	}

	// 平地的改点在左下20×16，资格沿相邻块、法线和半径四格外扩。
	// (20,23)在Cells后批，(31,3)只由最右块补齐，右上角(31,31)超出闭包。
	faults := []struct {
		id     cliff.CellID
		reason string
	}{{0, "矩形首格"}, {lateCell, "矩形后批格"}, {chunkCell, "矩形最右块补格"}}
	probe := *p.Manifest
	probe.heightAllowed = append([]bool(nil), probe.heightAllowed...)
	probe.heightReasons = append([]string(nil), probe.heightReasons...)
	for _, f := range faults {
		probe.heightAllowed[f.id], probe.heightReasons[f.id] = false, f.reason
	}
	probe.heightAllowed[side*side-1], probe.heightReasons[side*side-1] = false, "闭包外角格"

	doc := openTerrainCellBatchFixture(t, p, files, func(in editdoc.TerrainIntent) error {
		plan := in.Terrain
		before, after := in.View.NativeBefore(), in.View.NativeAfter()
		if plan == nil || plan.Info().Kind != editdoc.TerrainPlanHeightMaterial ||
			(before != nil) != native || (after != nil) != native ||
			before != plan.NativeBefore() || after != plan.NativeAfter() {
			t.Fatal("作者或历史没有取得预期的同体资格计划")
		}
		count, late := 0, -1
		if err := plan.QualificationCells(func(id cliff.CellID) error {
			switch id {
			case lateCell:
				late = count
			case chunkCell:
				t.Fatal("块补格提前出现在Cells流")
			}
			count++
			return nil
		}); err != nil || late < 512 {
			t.Fatalf("矩形后批格索引%d，共%d格，错误%v", late, count, err)
		}
		return probe.CheckTerrain(in)
	})
	assertPoints := func(raised bool) {
		t.Helper()
		body, err := doc.ReadTerrain(doc.State().Revision, [4]int{0, 0, side, side})
		if err != nil || len(body.Points) != edge*edge {
			t.Fatalf("完整作者点读出%d项，错误%v", len(body.Points), err)
		}
		for i, got := range body.Points {
			x, y := i%edge, i/edge
			want := initial
			if raised && x <= lastX && y <= lastY {
				want[0]++
			}
			if got != want {
				t.Fatalf("作者点(%d,%d)为%v，预期%v", x, y, got, want)
			}
		}
	}
	assertRejected := func(err error, reason string, before editdoc.State) {
		t.Helper()
		if want := fmt.Sprintf("%v：静态消费者未闭：%s", editdoc.ErrUnsupported, reason); !errors.Is(err, editdoc.ErrUnsupported) || err.Error() != want {
			t.Fatalf("资格错误为%v，预期%s", err, want)
		}
		if doc.State() != before {
			t.Fatal("拒绝后作者或历史状态改变")
		}
	}
	edit := editdoc.Edit{Height: []editdoc.HeightEdit{{Rect: [4]int{0, 0, lastX, lastY}, DeltaRaw: 1}}}
	for i, fault := range faults {
		before := doc.State()
		_, err := doc.Apply(editdoc.Meta{CommandID: fmt.Sprintf("rect-reject-%d", i), ExpectedRevision: before.Revision}, edit)
		assertRejected(err, fault.reason, before)
		assertPoints(false)
		probe.heightAllowed[fault.id] = true
	}
	change, err := doc.Apply(editdoc.Meta{CommandID: "rect-apply", ExpectedRevision: doc.State().Revision}, edit)
	if err != nil || change.Terrain == nil || change.Terrain.Info().History {
		t.Fatal("合法矩形作者未接纳", err)
	}
	assertPoints(true)
	if !native {
		return
	}

	probe.heightAllowed[lateCell] = false
	before := doc.State()
	_, err = doc.Undo(editdoc.Meta{CommandID: "rect-undo-reject", ExpectedRevision: before.Revision})
	assertRejected(err, faults[1].reason, before)
	assertPoints(true)
	probe.heightAllowed[lateCell] = true
	change, err = doc.Undo(editdoc.Meta{CommandID: "rect-undo", ExpectedRevision: before.Revision})
	if err != nil || change.Terrain == nil || !change.Terrain.Info().History || change.Terrain.Info().HistorySource != editdoc.TerrainHistoryRawHeight {
		t.Fatal("合法矩形Undo未接纳原作者历史", err)
	}
	assertPoints(false)
	change, err = doc.Redo(editdoc.Meta{CommandID: "rect-redo", ExpectedRevision: doc.State().Revision})
	if err != nil || change.Terrain == nil || !change.Terrain.Info().History || change.Terrain.Info().HistorySource != editdoc.TerrainHistoryRawHeight {
		t.Fatal("合法矩形Redo未接纳原作者历史", err)
	}
	assertPoints(true)
}

func testTerrainCellBatchWaterCreation(t *testing.T) {
	p, importer, builder, ground, files := r11LogicalInput(t, func(files resourceMap, p *Prepared) {
		dry := [7]byte{0, 32, 0, 0, 0, 0, 2}
		for i := range p.Scene.Terrain.Points {
			p.Scene.Terrain.Points[i] = dry
		}
		p.GroundBytes = bytes.Repeat(dry[:], len(p.Scene.Terrain.Points))
		p.Terrain.Points = bytes.Clone(p.GroundBytes)
		for path, body := range r5WaterFiles() {
			if strings.HasPrefix(path, `water\`) {
				files[path] = body
			}
		}
		row := r13ShoreRow()
		row["height"] = "0"
		files[`terrainart\water.slk`] = bytes.ReplaceAll(r13ShoreTable(row, ""), []byte("YSha"), []byte("LSha"))
		files[`ui\miscdata.txt`] = append(files[`ui\miscdata.txt`], []byte("\n[Water]\nMinDepth=0\nMaxDepth=128\nDeepLevel=64\nWavesDepth=16\n")...)
		info := files["war3map.w3i"]
		binary.LittleEndian.PutUint32(info[72:], binary.LittleEndian.Uint32(info[72:])|w3i.ShowWavesOnCliffShores|w3i.ShowWavesOnRollingShores)
		compileTerrainCellBatchFixtureNative(t, p)
	})
	if err := importer.prepareWaterAndShore(p, nil); err != nil {
		t.Fatal(err)
	}
	if err := importer.prepareTerrainCold(p, ground, builder, nil); err != nil {
		t.Fatal(err)
	}
	p.Special.freezeColdFacts(p.Cliffs)
	var err error
	p.Manifest, err = importer.newCapabilityManifest(r9Seed(p), nil, capabilityPreparation{Rules: p.Rules, Cliffs: p.Cliffs, Blight: p.Blight, Special: p.Special, Water: p.Water, Shore: p.Shore, Native: p.Scene.NativePoints})
	if err != nil || !p.RampReady() || p.Water == nil || p.Scene.WaterResources == nil || !p.Shore.Complete() ||
		!p.Shore.Rules.CliffShore || !p.Shore.Rules.RollingShore || p.Shore.Rules.TypeCreated {
		t.Fatal("干图的普通水或岸浪目录未冷备", err, p.Shore)
	}
	probe, shore := *p.Manifest, *p.Shore
	shore.Failure = PreparationFact{State: "unavailable"}
	probe.shore = &shore
	waterChecks := 0
	doc := openTerrainCellBatchFixture(t, p, files, func(in editdoc.TerrainIntent) error {
		// BeginBrush 用空意图预检，实际水计划由 StampBrush 提交给政策。
		if in.View == nil && in.Terrain == nil && len(in.Points) == 0 && len(in.DirtyChunks) == 0 {
			return p.Manifest.CheckTerrain(in)
		}
		wi, ok := in.Terrain.WaterInfo()
		if !ok || in.Terrain.Info().Kind != editdoc.TerrainPlanWater || wi.Origin != editdoc.TerrainWaterOriginDeepShallow ||
			wi.BeforeCreated || !wi.AfterCreated || in.View.NativeBefore() == nil || in.View.NativeAfter() == nil {
			t.Fatal("浅水笔未产生真实的前干后创建计划", wi)
		}
		if err := p.Manifest.CheckTerrain(in); err != nil {
			t.Fatalf("完整岸浪目录拒绝合法浅水笔：%v", err)
		}
		waterChecks++
		return probe.CheckTerrain(in)
	})
	if _, err = doc.BeginBrush(editdoc.Meta{CommandID: "water-begin", ExpectedRevision: 1}, editdoc.BrushBegin{
		StrokeID: "water", RulesID: p.Rules.ID, Tool: editdoc.BrushShallow, Shape: editdoc.BrushSquare, Size: 2,
		Water: &editdoc.WaterBrush{CliffID: p.Terrain.CliffIDs[0]},
	}); err != nil {
		t.Fatal(err)
	}
	before := doc.State()
	_, err = doc.StampBrush(editdoc.Meta{CommandID: "water-stamp", ExpectedRevision: before.Revision}, editdoc.BrushStamp{StrokeID: "water", Sequence: 1, World: [2]float64{32, 32}})
	if waterChecks != 1 {
		t.Fatalf("浅水实际资格检查%d次，预期1次，笔刷错误%v", waterChecks, err)
	}
	if want := fmt.Sprintf("%v：岸浪基础目录未准备", editdoc.ErrUnsupported); !errors.Is(err, editdoc.ErrUnsupported) || err.Error() != want {
		t.Fatalf("首次创建岸浪错误为%v，预期%s", err, want)
	}
	after := doc.State()
	state, err := doc.TerrainRuntime(after.DocID, after.Revision)
	if err != nil || after != before || state.WaterCreated || state.NativePoints != p.Scene.NativePoints {
		t.Fatal("拒绝浅水后作者或Native前根改变", err)
	}
}

func compileTerrainCellBatchFixtureNative(t *testing.T, p *Prepared) {
	t.Helper()
	var err error
	p.Scene.NativePoints, err = water.CompileNativePoints(water.NativePointColdInput{
		SourceSHA: sha256.Sum256(r10TerrainBody(p)), Width: uint32(p.Terrain.Width), Height: uint32(p.Terrain.Height),
		GroundCount: uint32(len(p.Terrain.GroundIDs)), CenterX: p.Terrain.CenterX, CenterY: p.Terrain.CenterY,
		DiskPoints: p.Scene.Terrain.Points, Limits: water.NativePointLimits{MaxWorkSteps: 1 << 24},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func openTerrainCellBatchFixture(t *testing.T, p *Prepared, files resourceMap, policy editdoc.TerrainPolicy) *editdoc.Document {
	t.Helper()
	doc := r9OpenColdDocument(t, files, p, policy)
	if p.Scene.NativePoints != nil {
		if err := doc.BindNativePoints(p.Scene.DocID, p.Scene.Revision, p.Scene.NativePoints); err != nil {
			t.Fatal(err)
		}
	}
	if err := doc.BindPathingRules(p.PathingRules); err != nil {
		t.Fatal(err)
	}
	topo := p.Cliffs.Topology
	binding := editdoc.TerrainRuntimeBinding{
		DocID: p.Scene.DocID, Revision: p.Scene.Revision, Catalog: topo.Catalog, Surface: p.Cliffs.State, Blight: p.Blight.State,
		CliffRules: editdoc.CliffBrushRules{CatalogKey: topo.Catalog.Info().Key, Height: topo.Height, SourceKey: [32]byte(topo.SourceKey)},
		Limits:     editdoc.TerrainRuntimeLimits{MaxOwnedBytes: 512 << 20, MaxExportBytes: 512 << 20, MaxWorkSteps: 1 << 24, MaxTraceBytes: 32 << 20},
	}
	if p.Water != nil {
		definition := p.Water.Source.Definitions[0]
		native := p.Scene.NativePoints.Info()
		source := sha256.Sum256(append(append([]byte("v3/water-author-source/1"), definition.Key[:]...), native.SourceSHA[:]...))
		binding.Materials, binding.ScheduleEnabled = p.Ramp.Universe, true
		binding.Water = &editdoc.TerrainWaterBinding{
			CatalogKey: [32]byte(p.Scene.WaterResources.Info().CatalogHash), DefinitionKey: [32]byte(definition.Key),
			SourceKey: source, HeightOffset: definition.HeightOffset, DeepLevel: definition.DeepLevel,
			InitiallyCreated: p.Scene.Water != nil, NativePoints: p.Scene.NativePoints,
		}
	}
	if err := doc.BindTerrainRuntime(binding); err != nil {
		t.Fatal(err)
	}
	return doc
}

func testTerrainCellBatchParallel(t *testing.T) {
	prior := runtime.GOMAXPROCS(8)
	defer runtime.GOMAXPROCS(prior)
	synctest.Test(t, func(t *testing.T) {
		first, later := errors.New("最前段失败"), errors.New("后段先失败")
		entered := make(chan cliff.CellID, 512)
		releaseFirst, releaseLater := make(chan struct{}), make(chan struct{})
		batch := terrainCellBatch{check: func(id cliff.CellID) error {
			entered <- id
			if id == 0 {
				<-releaseFirst
				return first
			}
			<-releaseLater
			return later
		}}
		result := make(chan error, 1)
		go func() {
			for i := range 512 {
				if err := batch.add(cliff.CellID(i)); err != nil {
					result <- err
					return
				}
			}
			result <- nil
		}()
		synctest.Wait()
		if len(entered) != 4 {
			t.Errorf("满批同时进入%d段，预期4段", len(entered))
		}
		var seen [512]bool
		for range len(entered) {
			seen[<-entered] = true
		}
		if !seen[0] || !seen[128] || !seen[256] || !seen[384] {
			t.Error("满批没有按四个连续原序段启动")
		}
		close(releaseLater)
		synctest.Wait()
		if len(result) != 0 {
			t.Error("最前段仍在执行，满批已返回")
		}
		close(releaseFirst)
		if err := <-result; err != first {
			t.Fatalf("后段先完成时得到%v，预期%v", err, first)
		}
	})
}

package editdoc

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"runtime"
	"slices"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/water"
)

func TestMaintenancePathingParallelBatch(t *testing.T) {
	previous := runtime.GOMAXPROCS(2)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("Native=%t", native), func(t *testing.T) {
			var d *Document
			var seed TerrainSeed
			var rules PathingRules
			if native {
				record := doo.SpecialDoodad{TypeID: [4]byte{'C', '0', '0', '1'}, X: 3, Y: 2}
				d, _ = r15Doc(t, []doo.SpecialDoodad{record})
				// 沿r15Doc声明的固定点与红色特殊图像，使用独立六许可参考。
				seed = TerrainSeed{Width: 17, Height: 17, CenterX: -1024, CenterY: -1024, GroundIDs: d.terrain.GroundIDs, Points: bytes.Repeat([]byte{0, 32, 0, 32, 0, 7, 2}, 17*17)}
				rules = d.pathing.rules
				rules.TerrainDoodads = []TerrainDoodadPathingRule{{TypeID: record.TypeID, X: record.X, Y: record.Y, Image: *r2Solid(8, 8, 255, 0, 0)}}
			} else {
				d, seed, rules = r21HeightDocument(t, 18, 14, 8192)
			}
			r11Maintain(t, d)
			heldStage := d.terrainRuntime.surface
			width := d.pathing.width
			// pages是四层及计数的暖态正文；声明含40和不含40的整块反馈，以及不同格的计数。
			want := r21ScalarCells(seed, rules)
			beforeCells := make([]pathingCell, len(want))
			for i := range want {
				want[i].layers |= 0x15400480
				if (i%width)/16 == 1 {
					want[i].layers |= 0x40
				}
				want[i].counts = [2]uint32{uint32(i%32) | 31<<5, 0x01010101}
				before := want[i]
				before.layers ^= 1
				beforeCells[i] = before
				d.pathing.pages[i/pathingPageCells][i%pathingPageCells] = before
			}
			warm := d.pathing.serialize()[16:]
			d.pathing.base, d.pathing.original, d.pathing.saved = warm, warm, warm
			heldPages := slices.Clone(d.pathing.pages)
			applyOK(t, d, "并行维护高度来源", Edit{Height: []HeightEdit{{Rect: [4]int{0, 0, seed.Width - 1, seed.Height - 1}, DeltaRaw: 1}}})
			stage := d.terrainRuntime.surface
			ids := stage.Layout().ColdChunkOrder()
			// 同量抬升所有点使原浅水转干；特殊区无水，逐像素许可沿原图像。
			if !native {
				for i := range seed.Width * seed.Height {
					binary.LittleEndian.PutUint16(seed.Points[i*7:], 8193)
				}
				for i, cell := range r21ScalarCells(seed, rules) {
					want[i].layers = want[i].layers&^0x3f | cell.layers
				}
			}
			serial := &pathingPlan{source: d.pathing, pages: make(map[int][]pathingCell)}
			wantKeys := make(map[cliff.ChunkID]cliff.Key)
			wantFeedback := make([]cliff.SchedulePathingResult, len(ids))
			for i, id := range ids {
				fb, err := serial.rebuildTerrainMaintenanceChunk(&pointPlan{d: d}, stage, id)
				if err != nil {
					t.Fatal(err)
				}
				key, err := d.executedPathingStageKey(stage, serial, id)
				if err != nil {
					t.Fatal(err)
				}
				wantKeys[id], wantFeedback[i] = key, fb
			}
			edgeVisits := uint32(16)
			if native {
				edgeVisits = 256
			}
			if wantFeedback[0] != (cliff.SchedulePathingResult{VisitedCells: 256, Selector1Changed: true}) || wantFeedback[1] != (cliff.SchedulePathingResult{VisitedCells: 256}) || wantFeedback[len(ids)-1].VisitedCells != edgeVisits {
				t.Fatal("串行参考夹具未到达掩码反馈或裁边", wantFeedback)
			}
			batch := &pathingPlan{source: d.pathing, pages: make(map[int][]pathingCell)}
			keys := make(map[cliff.ChunkID]cliff.Key)
			feedback, err := batch.rebuildTerrainMaintenanceBatch(d, stage, ids, keys)
			if err != nil || !slices.Equal(feedback, wantFeedback) || !maps.Equal(keys, wantKeys) {
				t.Fatal("并行反馈或执行键与原串行不同", feedback, err)
			}
			for i, cell := range want {
				if got := batch.cell(i); got != cell || got != serial.cell(i) {
					t.Fatalf("细格%d四层或计数：并行%+v 串行%+v 独立预期%+v", i, got, serial.cell(i), cell)
				}
			}
			if native {
				checkMaintenancePathingBatchBadRead(t, d, stage)
			}
			wantChanges := serial.changes()
			m := r11Maintain(t, d)
			if !slices.Equal(m.Terrain.SchedulePatch().PathingChunks, ids) || !slices.Equal(m.Pathing, wantChanges) {
				t.Fatal("文档维护未按原序提交整批WPM")
			}
			r21CheckCells(t, d, want, true)
			for _, c := range m.Terrain.AfterSurface().ScheduleChunks() {
				if c.ExecutedWPMKey != wantKeys[c.ID] {
					t.Fatal("调度目录未封入真实执行键", c.ID)
				}
			}
			for i, before := range beforeCells {
				if heldPages[i/pathingPageCells][i%pathingPageCells] != before {
					t.Fatal("维护写穿持有的旧页", i)
				}
			}
			old, err := heldStage.ProjectAuthorPoint(0, [7]byte{255, 63})
			next, nextErr := stage.ProjectAuthorPoint(0, [7]byte{255, 63})
			if err != nil || nextErr != nil || binary.LittleEndian.Uint16(old[:2]) != 8192 || binary.LittleEndian.Uint16(next[:2]) != 8193 {
				t.Fatal("持有的旧作者来源随维护改变", old, next, err, nextErr)
			}
		})
	}
}

func checkMaintenancePathingBatchBadRead(t *testing.T, d *Document, stage *cliff.State) {
	t.Helper()
	// 两个坏读槽分别在块1和块2内部；其前块0仍能产生真正的许可变化。
	known := stage.NativePoints()
	var writes []water.NativePointWrite
	for _, slot := range []uint32{6, 10} {
		record, err := known.Record(slot)
		if err != nil {
			t.Fatal(err)
		}
		unknown := record
		// 作者byte4低四位由Native第2字的低四位提供。
		unknown.KnownMask[2] &^= 1
		writes = append(writes, water.NativePointWrite{SourceSlot: slot, TargetSlot: slot, Before: record, After: unknown})
	}
	patch, err := known.Apply(writes, d.nativeLimits())
	if err != nil {
		t.Fatal(err)
	}
	r := d.terrainRuntime
	stamp := stage.Info().GroundStamp
	snapshot := cliff.GroundSnapshot{Stamp: stamp, Ground: r.rules.Height.Ground(), View: water.GroundView{Width: uint32(d.terrain.Width), Height: uint32(d.terrain.Height), Native: patch.Next, Deformation: water.GroundDeformationInactive}}
	bad, err := cliff.PrepareTopology(stage, cliff.TopologyInput{UpdateInput: cliff.UpdateInput{Before: snapshot, Next: stamp}, Catalog: r.catalog, Layers: stage.LayerState()})
	if err != nil {
		t.Fatal(err)
	}
	p := &pathingPlan{source: d.pathing, pages: make(map[int][]pathingCell)}
	keys := map[cliff.ChunkID]cliff.Key{0: {1}}
	later := p.readTerrainMaintenanceChunk(&pointPlan{d: d}, bad.After(), 2, &maintenancePathingChunk{})
	var unknown *water.NativePointUnknownError
	if !errors.As(later, &unknown) || unknown.Slot != 10 {
		t.Fatal("夹具未到达第二个坏读", later)
	}
	feedback, err := p.rebuildTerrainMaintenanceBatch(d, bad.After(), []cliff.ChunkID{0, 1, 2}, keys)
	if !errors.As(err, &unknown) || unknown.Slot != 6 || feedback != nil || p.touched || len(p.pages) != 0 || len(keys) != 1 || keys[0] != (cliff.Key{1}) {
		t.Fatal("批处理未返回原序首错或写入了失败候选", feedback, err)
	}

	// 安装夹具的坏读前驱；真实PlanMaintenance应保留当前Doc发布头和暖态正文。
	r.surface, d.nativePoints = bad.After(), patch.Next
	d.publishState()
	defer func() {
		r.surface, d.nativePoints = stage, known
		d.publishState()
	}()
	before, body := d.view.Load(), d.pathing.serialize()
	change, err := d.PlanMaintenance(command(d, "维护坏读"), r21MaintenanceInput(d))
	if !errors.As(err, &unknown) || unknown.Slot != 6 || change.Terrain != nil || d.view.Load() != before || r.surface != bad.After() || d.nativePoints != patch.Next || !bytes.Equal(body, d.pathing.serialize()) {
		t.Fatal("真实坏读维护产生发布或改变首错", err)
	}
}

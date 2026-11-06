package editdoc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/doo"
	"terrainstudiokaijuv3/internal/war3/special"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
	"unsafe"
)

func TestTerrainMaintenanceIgnoresMemoryCredit(t *testing.T) {
	d := r11ScaleDocument(t, 33)
	before := d.terrainRuntime.surface
	beforeInfo := before.Info()
	d.terrainRuntime.limits.MaxTraceBytes = 1
	change := r11Maintain(t, d)
	p := change.Terrain
	if p == nil || p.AfterSurface() != d.terrainRuntime.surface || p.Info().BeforeSurfaceKey != beforeInfo.Key || p.Info().AfterOrder <= p.Info().BeforeOrder {
		t.Fatal("维护未发布同体真实终点")
	}
	if before.Info() != beforeInfo || p.AfterBlight().Info().SurfaceKey != p.AfterSurface().Info().Key || p.AfterSurface().PathingPending() {
		t.Fatal("旧信用改变前驱、荒芜绑定或留下寻路尾")
	}
	if p.AfterSurface().ScheduleInfo().ResidentCount != 64 || len(p.SchedulePatch().Rebuilt) != 64 {
		t.Fatal("低信用导致全域维护被分笔或省略")
	}
}

func TestR11TerrainScheduleColdScopeOrderAndPNStages(t *testing.T) {
	t.Run("首次Seed前的未绑定D及导出上界", r11DocUnboundSeedBudget)
	t.Run("33和65全域维护真实保留及封键成本", r11DocScheduleScale)
	t.Run("Doc首次维护扩头保Redo", r11DocMaintenanceDisplayAppend)
	t.Run("作者首封后置Bind与历史重封沿新增上界", func(t *testing.T) {
		d := r11ScaleDocument(t, 33)
		r11Maintain(t, d)
		before := d.State()
		surface := d.terrainRuntime.surface
		raw, e := d.pointKnown(2*33 + 2)
		if e != nil {
			t.Fatal(e)
		}
		after := raw
		after[0]++
		p, e := d.planTerrain(command(d, "作者信用首封"), []TerrainPointChange{{X: 2, Y: 2, Before: raw, After: after}}, true, nil, 0)
		if e != nil || p == nil || p.Info().EventKind != TerrainEventAuthor || p.AfterSurface().Cost().OwnedBytes == ^uint64(0) || p.Info().RetainedBytes == 0 || d.State() != before {
			t.Fatal("作者首封未保真实候选/未发布边界", e)
		}
		candidate := p.AfterSurface()
		info := p.Info()
		limits := d.terrainRuntime.limits
		d.terrainRuntime.limits.MaxTraceBytes = info.RetainedBytes
		if e := d.bindTerrainPathing(p, nil, nil); e != ErrHistoryBudget || p.AfterSurface() != candidate || p.Info() != info || d.State() != before {
			t.Fatal("后置Bind少付未保原子", e)
		}
		d.terrainRuntime.limits = limits
		if e := d.bindTerrainPathing(p, nil, nil); e != nil {
			t.Fatal(e)
		}
		sealed := p.Info()
		if e := d.sealTerrainBudget(p); e != nil || p.Info().RetainedBytes != sealed.RetainedBytes || d.State() != before || d.terrainRuntime.surface != surface {
			t.Fatal("历史同根重封把upper当实际R或提前安装", e)
		}
		workspace := cliff.NewOwnedWorkspaceBytes(surface, p.AfterSurface())
		owned := cliff.NewOwnedBytesWithWorkspace(surface, p.AfterSurface(), workspace)
		var nativeExtra uint64
		if p.nativeBefore != nil && p.nativeAfter != nil {
			nativeExtra, e = d.sealTerrainNativeBudget(p, owned+p.blightNewBytes+terrainPlanMetadata(p))
			if e != nil {
				t.Fatal(e)
			}
		}
		if p.Info().RetainedBytes != owned+p.blightNewBytes+terrainPlanMetadata(p)+nativeExtra {
			t.Fatal("作者最终R未按真实并集守恒", p.Info().RetainedBytes)
		}
	})
	t.Run("真实M前后根的已付目录与保留量分域", func(t *testing.T) {
		d := r11ScaleDocument(t, 33)
		before := d.terrainRuntime.surface
		beforeBlight := d.terrainRuntime.blight
		beforeBlightInfo := beforeBlight.Info()
		beforeInfo := before.Info()
		change := r11Maintain(t, d)
		p := change.Terrain
		if p == nil || p.Info().EventKind != TerrainEventMaintenance || p.Info().BeforeSurfaceKey != beforeInfo.Key || p.AfterSurface() != d.terrainRuntime.surface {
			t.Fatal("实际M没有保持真实前后根")
		}
		workspace := cliff.NewOwnedWorkspaceBytes(before, p.AfterSurface())
		owned := cliff.NewOwnedBytesWithWorkspace(before, p.AfterSurface(), workspace)
		if workspace == ^uint64(0) || owned == ^uint64(0) || owned != cliff.NewOwnedBytes(before, p.AfterSurface()) || cliff.NewOwnedBytesWithWorkspace(before, p.AfterSurface(), workspace-1) != ^uint64(0) {
			t.Fatal("合法M目录报价或少付拒绝不符", workspace, owned)
		}
		metadata := terrainPlanMetadata(p)
		blightOwned, e := blight.OwnedUnionBytes([]*blight.State{p.AfterBlight()})
		if e != nil || p.AfterBlight().Cost().OwnedBytes != blightOwned || p.blightNewBytes != blight.NewOwnedBytes(beforeBlight, p.AfterBlight()) || beforeBlight.Info() != beforeBlightInfo {
			t.Fatal("M会话原根/最终物理Owned或新增量不符", e)
		}
		var nativeExtra uint64
		if p.nativeBefore != nil && p.nativeAfter != nil {
			var err error
			nativeExtra, err = d.sealTerrainNativeBudget(p, owned+p.blightNewBytes+metadata)
			if err != nil {
				t.Fatal(err)
			}
		}
		if p.Info().RetainedBytes != owned+p.blightNewBytes+metadata+nativeExtra || before.Info() != beforeInfo || p.Info().BeforeOrder != before.ScheduleInfo().Order || p.Info().AfterOrder != d.State().TerrainOrder {
			t.Fatal("临时workspace混入retained、漏真根或改写前缀", p.Info().RetainedBytes)
		}
		original := p.SchedulePatch()
		originalInfo := original.Next.Info()
		chunk := original.Next.ScheduleChunks()[0]
		// 非空绑定沿用本次真实WPM执行键，不从末根伪造另一来源。
		for _, keys := range []map[cliff.ChunkID]cliff.Key{nil, {chunk.ID: chunk.ExecutedWPMKey}} {
			var workspaces []uint64
			var added uint64
			bound, e := cliff.BindSchedulePathingWithWorkspace(original, keys, func(upper, workspace uint64) error {
				if upper == 0 || added != 0 && added != upper {
					t.Fatal("Bind预扣未冻结新增上界", added, upper)
				}
				added = upper
				workspaces = append(workspaces, workspace)
				return nil
			})
			legacy := cliff.BindSchedulePathing(original, keys)
			if e != nil || bound.Next == nil || bound.Next.Info() != legacy.Next.Info() || bound.After != legacy.After || original.Next.Info() != originalInfo {
				t.Fatal("已付Bind改变默认键、顺序或旧根", e)
			}
			quote := cliff.NewOwnedWorkspaceBytes(nil, bound.Next)
			// coverage重封只改键值，正文与票据沿用首次single封存，不再二次冻结。
			if len(workspaces) != 3 || workspaces[0] != 0 || workspaces[1] != 0 || workspaces[2] != quote {
				t.Fatal("空/非空Bind未先付元数据再闭合一次single封存", workspaces, quote)
			}
			pair := cliff.NewOwnedWorkspaceBytes(original.Next, bound.Next)
			if measured := cliff.NewOwnedBytesWithWorkspace(original.Next, bound.Next, pair); measured > added {
				t.Fatal("Bind实际新增正文超过分配前上界", measured, added)
			}
			for _, rejectFirst := range []bool{true, false} {
				refused, e := cliff.BindSchedulePathingWithWorkspace(original, keys, func(_, workspace uint64) error {
					if rejectFirst || workspace != 0 {
						return ErrHistoryBudget
					}
					return nil
				})
				if e != ErrHistoryBudget || refused.Next != nil || original.Next.Info() != originalInfo || d.terrainRuntime.surface != original.Next {
					t.Fatal("Bind拒绝发布候选或污染已提交前缀", e)
				}
			}
		}
		// 用本图已冻结的7B作者输入创建真实Native根；重复别名只计一次正文。
		native, e := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: beforeInfo.GroundStamp.SourceSHA, Width: uint32(d.terrain.Width), Height: uint32(d.terrain.Height), GroundCount: uint32(len(d.terrain.GroundIDs)), CenterX: d.terrain.CenterX, CenterY: d.terrain.CenterY, DiskPoints: d.terrainRuntime.author, Limits: water.NativePointLimits{MaxOwnedBytes: 512 << 20, MaxWorkSteps: 1 << 24}})
		if e != nil {
			t.Fatal(e)
		}
		root := TerrainBudgetRoot{NativePoints: native, Surface: original.Next, Blight: d.terrainRuntime.blight}
		wantRoots, e := TerrainRootsOwnedBytes([]TerrainBudgetRoot{root})
		if e != nil {
			t.Fatal(e)
		}
		roots := []TerrainBudgetRoot{root, root, {NativePoints: native}}
		quote, e := cliff.OwnedUnionWorkspace([]*cliff.State{root.Surface, root.Blight.SurfaceRoot(), root.Surface, root.Blight.SurfaceRoot()})
		if e != nil {
			t.Fatal(e)
		}
		var quoted uint64
		calls := 0
		gotRoots, e := TerrainRootsOwnedBytesWithWorkspace(roots, func(workspace uint64) error {
			calls++
			quoted = workspace
			return nil
		})
		// R86d：荒芜份额按布局与不同根数报价，同一荒芜根重复出现只多一个状态头，不再固定加2MiB。
		blightQuote := blight.OwnedUnionWorkspace([]*blight.State{root.Blight, root.Blight})
		if blightQuote != blight.OwnedUnionWorkspace([]*blight.State{root.Blight})+256 {
			t.Fatal("重复荒芜根被重复计目录", blightQuote)
		}
		if e != nil || gotRoots != wantRoots || calls != 1 || quoted != quote+blightQuote || original.Next.Info() != originalInfo {
			t.Fatal("held报价不等崖目录加荒芜布局报价，或真实根/Native alias正文不符", e, gotRoots, wantRoots, quoted, quote, blightQuote)
		}
		refused, e := TerrainRootsOwnedBytesWithWorkspace(roots, func(workspace uint64) error {
			if workspace > quoted-1 {
				return ErrHistoryBudget
			}
			return nil
		})
		if e != ErrHistoryBudget || refused != 0 || original.Next.Info() != originalInfo {
			t.Fatal("held少付未在量测前拒绝", e, refused)
		}
		if got, e := TerrainRootsOwnedBytesWithWorkspace(roots, nil); e != nil || got != wantRoots {
			t.Fatal("无grant入口改变", e, got)
		}
		var boundary [17]TerrainBudgetRoot
		for i := range boundary {
			boundary[i] = root
		}
		if got, e := TerrainRootsOwnedBytesWithWorkspace(boundary[:16], func(uint64) error { return nil }); e != nil || got != wantRoots {
			t.Fatal("16笔/32个Surface边界未按共享正文量测", e, got)
		}
		called := false
		if _, e := TerrainRootsOwnedBytesWithWorkspace(boundary[:], func(uint64) error { called = true; return nil }); e != ErrHistoryBudget || called {
			t.Fatal("超16笔在报价回调前未拒绝", e, called)
		}
	})

	var ref struct {
		States map[string]struct{ PointsHex string }
	}
	json.Unmarshal(r11Reference(t)["main"], &ref)
	d := r11Open(t, r11Hex(t, ref.States["before"].PointsHex), [][4]byte{{'L', 'd', 'r', 't'}}, true)
	cold := d.terrainRuntime.surface
	sum := cold.ScheduleInfo()
	if sum.Tick != 0 || sum.Order != 0 || sum.ResidentCount != 0 || cold.Info().SlotCount != 0 {
		t.Fatal("冷预装冒built/resident")
	}
	for _, c := range cold.ScheduleChunks() {
		if c.Flags != 0 || c.Dirty != 0x8000 || c.CachePresent {
			t.Fatal("冷flags/dirty/cache错误")
		}
	}
	r11Begin(t, d, "interleave", r11Keep())
	m0 := r11Maintain(t, d)
	if d.stroke == nil || m0.Revision != 1 || m0.Terrain.Info().AfterSchedule.Tick != 1 {
		t.Fatal("维护拒活动stroke或推进作者")
	}
	r11LayerOwnershipContract(t, d)
	v := r11Stamp(t, d, "interleave", 1, [2]float64{544, 544}, false)
	old := v.Change.Terrain.AfterSurface()
	if v.Change.Terrain.SchedulePatch().Next != old {
		t.Fatal("作者Plan缺同体SchedulePatch")
	}
	m1 := r11Maintain(t, d)
	if m1.Terrain.Info().BeforeOrder != v.Change.Terrain.Info().AfterOrder || m1.Terrain.Info().AfterOrder <= v.Change.Terrain.Info().AfterOrder || m1.Terrain.Info().AfterSchedule.VisibleExecutedThroughOrder < v.Change.Terrain.Info().AfterOrder {
		t.Fatal("因果维护Order未覆盖作者")
	}
	noop := r11Stamp(t, d, "interleave", 2, [2]float64{544, 544}, false)
	if !noop.Change.Noop || noop.Change.Terrain == nil || !noop.Change.Terrain.Info().NativeMaintenance || noop.Change.Terrain.Info().AfterOrder <= m1.Terrain.Info().AfterOrder {
		t.Fatal("合法same-rev空Work被丢Order前缀")
	}
	r11Maintain(t, d)
	endOK(t, d, "interleave", 2, false)
	if old.ScheduleInfo().Tick != 1 || cold.ScheduleInfo() != sum {
		t.Fatal("新维护污染旧根")
	}
	s := d.terrainRuntime.surface
	summary := s.ScheduleInfo()
	input := cliff.ScheduleInput{DocID: d.id, AuthorRevision: d.revision, BeforeOrder: summary.Order, Tick: summary.Tick + 1}
	before := d.State()
	if _, e := d.PlanMaintenance(command(d, "bad-tick"), input); e == nil || d.State() != before || s != d.terrainRuntime.surface {
		t.Fatal("错tick/键前驱被接纳")
	}
}

func r11DocUnboundSeedBudget(t *testing.T) {
	raw, doodads := fixtureMembers(t, 33, 33, 3)
	terrain, _, e := parseTerrainEnvelope(raw)
	if e != nil {
		t.Fatal(e)
	}
	terrain.GroundIDs = [][4]byte{{'L', 'd', 'r', 't'}, {'L', 'd', 'r', 'o'}, {'L', 'g', 'r', 's'}}
	d, e := newFromMembers(terrain.Build(), doodads, true, testOptions(OpenOptions{DocumentID: "R11未绑定Seed"}))
	if e != nil {
		t.Fatal(e)
	}
	// 本子例的原N有三行；只在局部提供真实完整规则，不扩大公共单材质夹具。
	d.brushRules = &BrushRules{ID: "fixture-rules", MinHeight: -128, MaxHeight: 1536, MaxSlope: 85, SmoothNormal: [2]float32{0.8, 0.2}, SmoothReverse: [2]float32{1, 0.05}}
	x0, y0 := d.terrain.CenterX, d.terrain.CenterY
	x1, y1 := x0+float32(d.terrain.Width-1)*128, y0+float32(d.terrain.Height-1)*128
	rules := PathingRules{DocID: d.id, Revision: d.revision, ID: "fixture-pathing", Bounds: [4][2]float32{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}}, Ground: []GroundPathingRule{
		{ID: [4]byte{'L', 'd', 'r', 't'}, Buildable: 1, Walkable: 1, Flyable: 1},
		{ID: [4]byte{'L', 'd', 'r', 'o'}, Buildable: 1, Walkable: 1, Flyable: 1},
		{ID: [4]byte{'L', 'g', 'r', 's'}, Buildable: 1, Walkable: 1, Flyable: 1},
	}, Placements: []PlacementPathingRule{{TypeID: [4]byte{'Z', 'P', 'f', 'w'}, Variation: 3, Kind: "doodad"}}}
	p, e := d.buildPathingState(rules)
	if e != nil {
		t.Fatal(e)
	}
	p.saved = append([]byte(nil), p.serialize()[16:]...)
	p.base, p.original = p.saved, p.saved
	d.pathing = p
	d.publishState()
	t.Cleanup(func() {
		if e := d.Close(); e != nil {
			t.Error(e)
		}
	})
	before := d.State()
	cost, e := d.TerrainBudgetCosts(d.id, d.revision)
	if e != nil || d.terrainRuntime != nil || cost.SurfaceOwnedBytes != 0 || cost.BlightOwnedBytes != 0 || cost.DocumentOwnedBytes == 0 {
		t.Fatal("未绑定候选Doc不能在seed前核D", e, cost)
	}
	upper, e := d.TerrainSeedExportBytes(d.id, d.revision)
	if e != nil {
		t.Fatal(e)
	}
	seed, e := d.InitialScene()
	actual := uint64(cap(seed.Terrain.Points)) + uint64(cap(seed.Terrain.GroundIDs)+cap(seed.Terrain.CliffIDs))*4 + uint64(cap(seed.Placements))*uint64(unsafe.Sizeof(Placement{})) + uint64(len(seed.Placements))*uint64(unsafe.Sizeof((*placementSlot)(nil)))
	if e != nil || upper < actual || len(seed.Terrain.GroundIDs) != 3 || len(seed.Placements) != 3 || len(seed.Terrain.Points) != 33*33*7 || d.State() != before {
		t.Fatal("首次seed丢完整原N/对象或报价漏真实导出容量", e, upper, actual)
	}
	after, e := d.TerrainBudgetCosts(d.id, d.revision)
	if e != nil || after != cost {
		t.Fatal("报价/seed写了Doc常驻", e)
	}
	if _, e = d.TerrainSeedExportBytes(d.id, d.revision+1); e == nil {
		t.Fatal("首次seed报价允许错CAS")
	}
}

func r11ScaleDocument(t *testing.T, edge int) *Document {
	t.Helper()
	terrain, rules, path := r8Input(edge, edge, BuildBlightDCT(0, 0, 0, 0, 0))
	terrain.Custom = 1
	terrain.GroundIDs = [][4]byte{{'L', 'd', 'r', 't'}}
	terrain.CliffIDs = [][4]byte{{'C', 'L', 'd', 'i'}}
	for q := 0; q < edge*edge; q++ {
		copy(terrain.Points[q*7:], []byte{0, 32, 0, 32, 0, 0, 2})
	}
	rules.Blight.Ground = []BlightGroundRule{{ID: terrain.GroundIDs[0], Present: true, Priority: 2}}
	path.Ground = []GroundPathingRule{{ID: terrain.GroundIDs[0], Buildable: 1, Walkable: 1, Flyable: 1}}
	tail, e := doo.BuildSpecial(nil)
	if e != nil {
		t.Fatal(e)
	}
	body, e := (&doo.File{Version: 8, SubVersion: 11, Special: tail}).Build()
	if e != nil {
		t.Fatal(e)
	}
	d, e := newFromMembers(terrain.Build(), body, true, OpenOptions{DocumentID: fmt.Sprintf("R11规模%d", edge), BrushRules: rules, Random: r8Process(t, 1), TerrainPolicy: func(TerrainIntent) error { return nil }, PlacementPolicy: func(PlacementIntent) error { return nil }})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := d.Close(); e != nil {
			t.Error(e)
		}
	})
	w := (edge - 1) * 4
	d.reader = &r2OriginalReader{map[string][]byte{"war3map.wpm": r2WPM(w, w, bytes.Repeat([]byte{0x40}, w*w))}}
	path.DocID, path.Revision = d.id, d.revision
	r2Bind(t, d, path)
	r11BindDoc(t, d, 1)
	return d
}
func r11DocScheduleScale(t *testing.T) {
	for _, tc := range []struct{ edge, count int }{{33, 64}, {65, 256}} {
		t.Run(fmt.Sprintf("%d点", tc.edge), func(t *testing.T) {
			d := r11ScaleDocument(t, tc.edge)
			cold := d.terrainRuntime.surface
			old := cold.Info()
			beforeD, e := d.TerrainBudgetCosts(d.id, d.revision)
			if e != nil || beforeD.DocumentOwnedBytes == 0 {
				t.Fatal(e)
			}
			first := r11Maintain(t, d)
			p := first.Terrain
			if p == nil || len(p.SchedulePatch().Executions) != 0 || len(p.SchedulePatch().Rebuilt) != tc.count || p.BudgetBeforeCosts() != beforeD || p.Info().AuthorChanged || d.State().CanUndo {
				t.Fatal("真冷M或sealed Before成本错误")
			}
			current, e := d.TerrainBudgetCosts(d.id, d.revision)
			if e != nil || current != p.BudgetAfterCosts() {
				t.Fatal("Doc D不等opaque After", e, current, p.BudgetAfterCosts())
			}
			if p.BudgetExportCosts().SurfaceOwnedBytes == 0 || p.Info().ExportBytes == 0 {
				t.Fatal("首M真实导出报价缺失")
			}
			initial := d.terrainRuntime.surface
			initialInfo := initial.Info()
			initialBP := d.terrainRuntime.blight
			for i := 0; i < 3; i++ {
				m := r11Maintain(t, d)
				q := m.Terrain
				if q == nil || q.Info().AfterOrder != uint64(i+2) || q.Info().AfterSchedule.Tick != uint32(i+2) || q.Info().Revision != 1 || q.Info().RetainedBytes > 4<<20 || len(q.SchedulePatch().Actions) != 0 {
					t.Fatal("clean被固定预算拒绝/重造/改rev", q.Info())
				}
				if q.BudgetExportCosts().SurfaceOwnedBytes != 0 || q.BudgetExportCosts().BlightOwnedBytes != 0 {
					t.Fatal("clean按完整After虚报导出")
				}
			}
			if cold.Info() != old || initial.Info() != initialInfo || initialBP.Info().SurfaceKey != initialInfo.Key {
				t.Fatal("新M写穿旧CP/BP pin")
			}
			local := r11DocMaintainRect(t, d, [4]float32{-1, -1, 512, 512})
			if len(local.Terrain.SchedulePatch().CacheRetired) == 0 {
				t.Fatal("退出scope没有退休cache")
			}
			resume := r11Maintain(t, d).Terrain
			sp := resume.SchedulePatch()
			work := resume.BudgetRenderWork()
			if len(sp.CacheCreated) == 0 || len(sp.Rebuilt) != 0 || len(sp.Surface.Touched) != 0 || work.GroundChunks == 0 || work.SurfaceExportBytes == 0 || work.BlightExportBytes == 0 || work.WaterChunks == 0 {
				t.Fatal("仅CacheCreated重入的真实报价遗漏", work)
			}
			roots := []TerrainBudgetRoot{{Surface: initial, Blight: initialBP}, {Surface: initial, Blight: initialBP}, {Surface: d.terrainRuntime.surface, Blight: d.terrainRuntime.blight}}
			u, e := TerrainRootsOwnedBytes(roots)
			if e != nil || u > initial.Cost().OwnedBytes+initialBP.Cost().OwnedBytes+d.terrainRuntime.surface.Cost().OwnedBytes+d.terrainRuntime.blight.Cost().OwnedBytes {
				t.Fatal("shared页被按引用数重复收费", e, u)
			}
			if tc.edge == 33 {
				other := r11ScaleDocument(t, 17)
				mixed := append(roots, TerrainBudgetRoot{Surface: other.terrainRuntime.surface, Blight: other.terrainRuntime.blight})
				if _, e = TerrainRootsOwnedBytes(mixed); e == nil {
					t.Fatal("根并集接受混Doc/布局/冷源")
				}
				called := false
				if _, e = TerrainRootsOwnedBytesWithWorkspace(mixed, func(uint64) error { called = true; return nil }); e == nil || called {
					t.Fatal("已付根并集在来源拒绝前报价", e, called)
				}
			}
			state := d.State()
			surface := d.terrainRuntime.surface
			limits := d.terrainRuntime.limits
			d.terrainRuntime.limits.MaxTraceBytes = 1024
			if _, e := d.PlanMaintenance(command(d, "小候选拒绝"), cliff.ScheduleInput{}); e == nil || d.State() != state || d.terrainRuntime.surface != surface {
				t.Fatal("预算拒绝发布部分Doc")
			}
			d.terrainRuntime.limits = limits
			if _, e = d.TerrainBudgetCosts(d.id, d.revision+1); e == nil {
				t.Fatal("D getter允许错CAS")
			}
		})
	}
}

func r11DocMaintainRect(t *testing.T, d *Document, rect [4]float32) ChangeSet {
	t.Helper()
	s := d.terrainRuntime.surface
	q := s.ScheduleInfo()
	camera := r11AllCamera(d)
	camera.Rect = rect
	in := cliff.ScheduleInput{DocID: d.id, AuthorRevision: d.revision, BeforeOrder: q.Order, AfterOrder: q.Order + 1, Tick: q.Tick, BeforeSurfaceKey: s.Info().Key, BeforeScheduleKey: q.Key, CurrentPaletteKey: s.PaletteKey(), LayoutKey: s.Layout().Info().Key, Camera: camera, Policy: cliff.SchedulePolicy{Key: cliff.Key{3}, BootstrapKey: q.BootstrapKey, EditorPathingEnabled: true, EvictInactiveEnabled: true}}
	v, e := d.PlanMaintenance(command(d, "局部scope维护"), in)
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func r11LayerOwnershipContract(t *testing.T, d *Document) {
	t.Helper()
	before := d.terrainRuntime.surface.LayerState()
	points := append([][7]byte(nil), d.terrainRuntime.author...)
	changes := make([]special.LayerChange, len(points))
	for i, b := range points {
		a := b
		a[6] = a[6]&0xf0 | ((a[6] + 1) & 15)
		points[i] = a
		changes[i] = special.LayerChange{Index: uint32(i), Before: b, After: a}
	}
	p, e := special.PreserveLayers(before, special.LayerUpdate{Changes: changes, Point: func(q uint32) ([7]byte, error) { return points[q], nil }, Limits: special.LayerLimits{MaxValidationPoints: 1 << 20, MaxOwnedBytes: 32 << 20}})
	if e != nil {
		t.Fatal(e)
	}
	a, b := before.OwnershipIdentity(), p.Next.OwnershipIdentity()
	if a[0] == b[0] || a[1] == b[1] || a[2] != b[2] || a[3] != b[3] {
		t.Fatal("层COW未保真实共享索引/私有页身份")
	}
	parts := func(s *special.LayerState, mask uint8) map[uintptr]uint64 {
		out := map[uintptr]uint64{}
		if e := s.VisitOwnedAllocations(mask, func(v special.LayerAllocation) error { out[v.Identity] = v.Bytes; return nil }); e != nil {
			t.Fatal(e)
		}
		return out
	}
	oldIndex, newIndex := parts(before, special.LayerOwnedIndex), parts(p.Next, special.LayerOwnedIndex)
	if len(oldIndex) == 0 || len(oldIndex) != len(newIndex) {
		t.Fatal("有效special索引票据缺失")
	}
	for id, n := range oldIndex {
		if newIndex[id] != n {
			t.Fatal("索引按内容键重造或复制")
		}
	}
	allOld, allNew := parts(before, 7), parts(p.Next, 7)
	var sum, union uint64
	seen := map[uintptr]bool{}
	for _, set := range []map[uintptr]uint64{allOld, allNew} {
		for id, n := range set {
			sum += n
			if !seen[id] {
				seen[id] = true
				union += n
			}
		}
	}
	if union >= sum {
		t.Fatal("真实共享索引没有进入唯一并集")
	}
}

// 直接走Doc历史与不透明Maintenance Plan；不以纯核或伪造Info替代。
func r11DocMaintenanceDisplayAppend(t *testing.T) {
	raw := make([]byte, 17*17*7)
	for y := 0; y < 17; y++ {
		for x := 0; x < 17; x++ {
			q := (y*17 + x) * 7
			raw[q] = byte((x*3 + y*5) % 17)
			raw[q+1] = 32
			raw[q+3] = 32
			raw[q+6] = 2
			if x >= 9 {
				raw[q+6] = 3
			}
		}
	}
	id := [4]byte{'L', 'd', 'r', 'o'}
	d := r11Open(t, raw, [][4]byte{{'L', 'd', 'r', 't'}}, false, id)
	if len(d.terrain.GroundIDs) != 1 || !d.terrainRuntime.surface.LogicalCold() || d.terrainRuntime.surface.Info().SlotCount != 0 || d.terrainRuntime.blight.Cost().QuadCount != 0 {
		t.Fatal("初根已经消费display/实例")
	}
	for q := uint32(0); q < 289; q++ {
		point, e := d.terrainRuntime.surface.Point(cliff.PointID(q))
		if e != nil || point.Normal != (cliff.Vec3{0, 0, 1}) {
			t.Fatal("初根不应全图求PN", q, e)
		}
	}
	for c := uint32(0); c < 256; c++ {
		cell, e := d.terrainRuntime.surface.GroundCell(cliff.CellID(c))
		if e != nil || cell.Visible || len(cell.Layers) != 0 {
			t.Fatal("未执行块提前发布ground", c, e)
		}
	}
	applyOK(t, d, "real-height", Edit{Height: []HeightEdit{{Rect: [4]int{14, 14, 14, 14}, DeltaRaw: 1}}})
	if _, e := d.Undo(command(d, "real-history")); e != nil {
		t.Fatal(e)
	}
	if !d.State().CanRedo || d.State().CanUndo || !sameGroundIDs(d.terrain.GroundIDs, d.savedGroundIDs) || len(d.terrain.GroundIDs) != 1 || !bytes.Equal(raw, r8Points(t, d)) {
		t.Fatal("仅History dirty前驱错误")
	}
	beforeRevision := d.revision
	history, cursor := len(d.history), d.cursor
	oldSurface := d.terrainRuntime.surface
	beforeOrder := oldSurface.ScheduleInfo().Order
	m := r11Maintain(t, d)
	if m.Terrain == nil {
		t.Fatal("首M没有opaque Plan")
	}
	info := m.Terrain.Info()
	delta := m.Terrain.PaletteDelta()
	if info.EventKind != TerrainEventMaintenance || !info.AuthorChanged || info.BaseRevision != beforeRevision || info.Revision != beforeRevision+1 || m.Revision != info.Revision || info.BeforeOrder != beforeOrder || info.AfterOrder != beforeOrder+1 || info.AfterSchedule.RequiredAuthorOrder != info.AfterOrder || info.AfterSchedule.VisibleExecutedThroughOrder != info.AfterOrder || info.AfterSchedule.CoverageKey == (cliff.Key{}) {
		t.Fatal("维护扩头版本/自身覆盖错误", info)
	}
	if len(delta.Appended) != 1 || delta.Appended[0].Reason != PaletteAppendDisplay || delta.Appended[0].FullIndex != 1 || delta.Appended[0].GroundID != id || len(delta.AfterGroundIDs) != 2 || sameGroundIDs(d.terrain.GroundIDs, d.savedGroundIDs) || !d.State().Dirty || d.originalDiff != 0 || !bytes.Equal(raw, r8Points(t, d)) {
		t.Fatal("维护首append丢头dirty或夹带7B")
	}
	if len(d.history) != history || d.cursor != cursor || !d.State().CanRedo || d.State().CanUndo {
		t.Fatal("维护建空历史或截Redo")
	}
	saved, e := d.serialize()
	if e != nil {
		t.Fatal(e)
	}
	// 固定v11完整头49B；后接的289个7B必须逐字节等原输入。
	wantHeader := r11Hex(t, "573345210b0000004c01000000020000004c6472744c64726f01000000434c646911000000110000000000000000000000")
	body := saved.expected["war3map.w3e"]
	if len(body) != len(wantHeader)+len(raw) || !bytes.Equal(body[:len(wantHeader)], wantHeader) || !bytes.Equal(body[len(wantHeader):], raw) || saved.writes["war3map.w3e"] == nil {
		t.Fatal("维护首扩表未写完整保存头/点正文")
	}
	sp := m.Terrain.SchedulePatch()
	if sp.Next != m.Terrain.AfterSurface() || sp.Before != info.BeforeSchedule || sp.After != info.AfterSchedule || oldSurface.ScheduleInfo().Order != beforeOrder || oldSurface.RuntimeGroundCount() != 1 {
		t.Fatal("Plan非同体或写穿前驱")
	}
	if _, e := d.Redo(command(d, "redo-after-header")); e != nil || len(d.terrain.GroundIDs) != 2 || !d.State().CanUndo {
		t.Fatal("扩头后真实Redo失效或删sticky表", e)
	}
}

package editdoc

import (
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

func checkTerrainQualificationIDs[T ~uint32](t *testing.T, label string, visit func(func(T) error) error, edge int, include func(int, int) bool) {
	t.Helper()
	var want []T
	for y := range edge {
		for x := range edge {
			if include(x, y) {
				want = append(want, T(y*edge+x))
			}
		}
	}
	i := 0
	err := visit(func(q T) error {
		if i >= len(want) {
			t.Fatalf("%s资格多出编号%d", label, q)
		}
		if q != want[i] {
			t.Fatalf("%s资格第%d项为%d，应为%d", label, i, q, want[i])
		}
		i++
		return nil
	})
	if err != nil || i != len(want) {
		t.Fatalf("%s资格读取%d项，应为%d项，错误%v", label, i, len(want), err)
	}
}

func TestTerrainPlanQualificationRootReuse(t *testing.T) {
	t.Run("同根保留三组资格种子", func(t *testing.T) {
		const edge = 33
		d := r11ScaleDocument(t, edge)
		before, err := d.TerrainRuntime(d.id, d.State().Revision)
		if err != nil {
			t.Fatal(err)
		}
		beforeInfo := before.Surface.Info()
		points := []TerrainPointChange{{X: 0, Y: 0, Before: [7]byte{0, 32, 0, 32, 0, 0, 2}, After: [7]byte{1, 32, 0, 32, 0, 0, 2}}}
		work := cliff.TopologyWork{
			QualificationPoints: []cliff.PointID{32, 0, 32},
			PathingPoints:       []cliff.PointID{1088, 32, 1088},
			TraceKey:            cliff.Key{0x42},
		}
		// 三个角各从一块5×5点起算，法线邻点扩一格，资格再扩四格。
		// 点与格均为10×10去内角，块为3×3。三个角各对应一种输入来源。
		corners := func(size, span int, omitInner bool) func(int, int) bool {
			return func(x, y int) bool {
				if x >= size-span {
					x = size - 1 - x
				} else if y >= size-span {
					return false
				}
				y = min(y, size-1-y)
				return x < span && y < span && (!omitInner || x != span-1 || y != span-1)
			}
		}
		check := func(p *TerrainPlan) {
			t.Helper()
			checkTerrainQualificationIDs(t, "点", p.QualificationPoints, edge, corners(edge, 10, true))
			checkTerrainQualificationIDs(t, "格", p.QualificationCells, edge-1, corners(edge-1, 10, true))
			checkTerrainQualificationIDs(t, "块", p.QualificationChunks, 8, corners(8, 3, false))
		}
		var held *TerrainPlan
		d.terrainPolicy = func(intent TerrainIntent) error {
			b, a, err := intent.View.Point(0, 0)
			if err != nil || b != points[0].Before || a != points[0].After || intent.Terrain == nil {
				t.Fatal("策略未读到真实作者候选", b, a, err)
			}
			held = intent.Terrain
			check(held)
			return nil
		}
		// 直接给真实计划入口三组输入，以分别验证额外资格点和寻路点的覆盖。
		meta := command(d, "资格")
		func() {
			d.mu.Lock()
			defer d.mu.Unlock()
			p, err := d.planTerrain(meta, points, true, &work, 0)
			if err != nil || p == nil {
				t.Fatal("未生成调度作者计划", err)
			}
			// HeightDependencies 返回 State 封存的不可变反向依赖根。
			if p.AfterSurface().HeightDependencies() != before.Surface.HeightDependencies() {
				t.Fatal("调度作者无块改动时未共享依赖根")
			}
			if err := d.checkPoliciesTerrain(points, nil, nil, nil, nil, p); err != nil || held != p {
				t.Fatal("作者计划未传到策略", err)
			}
		}()
		heldInfo := held.Info()
		d.terrainPolicy = func(TerrainIntent) error { return nil }
		applyOK(t, d, "后继高度", Edit{Height: []HeightEdit{{Rect: [4]int{16, 16, 16, 16}, DeltaRaw: 1}}})
		check(held)
		if held.Info() != heldInfo || before.Surface.Info() != beforeInfo {
			t.Fatal("后继作者改写持有的计划或前驱状态")
		}
	})

	t.Run("真实崖墙异根资格", func(t *testing.T) {
		d := r10Fixture(t, 17, 17, 8192, false)
		before, err := d.TerrainRuntime(d.id, d.State().Revision)
		if err != nil {
			t.Fatal(err)
		}
		oldInfo := before.Surface.Info()
		r10Begin(t, d, "崖墙", CliffRaiseOne, 1)
		var held *TerrainPlan
		d.terrainPolicy = func(intent TerrainIntent) error {
			held = intent.Terrain
			if held == nil || held.AfterSurface().HeightDependencies() == before.Surface.HeightDependencies() {
				t.Fatal("真实崖墙作者须生成不同的依赖根")
			}
			// 17×17平地中心四块的资格半径覆盖全部编号。
			all := func(int, int) bool { return true }
			checkTerrainQualificationIDs(t, "点", held.QualificationPoints, 17, all)
			checkTerrainQualificationIDs(t, "格", held.QualificationCells, 16, all)
			checkTerrainQualificationIDs(t, "块", held.QualificationChunks, 4, all)
			return nil
		}
		change := r10Stamp(t, d, "崖墙", 1, 8, 8).Change
		if held == nil || change.Terrain != held || before.Surface.Info() != oldInfo {
			t.Fatal("真实崖墙未提交已读的策略计划或改写旧根")
		}
		endOK(t, d, "崖墙", 1, false)
	})
}

package editdoc

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"terrainstudiokaijuv3/internal/war3/blight"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
	"testing"
)

// R86d夹具：与waterDoc同一输入（flat layer2、rawG/rawW8192、B5低5=7、原WaterHeight=-0.1），按边长放大，
// 并在blightAt起的8×8点上置荒芜位；trace按生产CandidateBudgetBytes，与app绑定一致。
func r86dWaterDoc(t testing.TB, edge int, blightAt [2]int) *Document {
	t.Helper()
	terrain, rules, path := r8Input(edge, edge, BuildBlightDCT(0, 0, 0, 0, 0))
	half := float32(edge-1) * 64
	terrain.CenterX, terrain.CenterY = -half, -half
	terrain.CliffIDs = [][4]byte{{'C', 'L', 'd', 'i'}}
	for i := 0; i < edge*edge; i++ {
		copy(terrain.Points[i*7:], []byte{0, 32, 0, 32, 0, 7, 2})
	}
	for y := blightAt[1]; y < blightAt[1]+8; y++ {
		for x := blightAt[0]; x < blightAt[0]+8; x++ {
			terrain.Points[(y*edge+x)*7+4] |= 0x20
		}
	}
	rules.MaxSlope = 85
	rules.EnforceWaterLimits = true
	rules.MinHeight = -1024
	path.Water = WaterPathingRule{Present: true, Height: -0.1, DeepLevelPathing: 64}
	path.Bounds = [4][2]float32{{-half, -half}, {half, -half}, {-half, half}, {half, half}}
	d := r8OpenInput(t, terrain, rules, path, r8Process(t, 1), 0x40, fmt.Sprintf("R86d荒芜多根%d", edge))
	points := make([][7]byte, edge*edge)
	for i := range points {
		copy(points[i][:], terrain.Points[i*7:])
	}
	native, e := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: sha256.Sum256(d.rawTerrain), Width: uint32(edge), Height: uint32(edge), GroundCount: uint32(len(terrain.GroundIDs)), CenterX: -half, CenterY: -half, DiskPoints: points, Limits: water.NativePointLimits{MaxOwnedBytes: 512 << 20, MaxWorkSteps: 1 << 24}})
	if e != nil {
		t.Fatal(e)
	}
	if e = d.BindNativePoints(d.id, d.revision, native); e != nil {
		t.Fatal(e)
	}
	r14BindWaterDoc(t, d, 3)
	d.terrainRuntime.limits.MaxTraceBytes = cliff.CandidateBudgetBytes
	return d
}

// 只读冻结块表根地址判断是否为不同块根；字段合同改变时直接失败，不静默通过。
func r86dChunkRoot(t testing.TB, s *blight.State) uintptr {
	t.Helper()
	v := reflect.ValueOf(s).Elem().FieldByName("chunks")
	if v.IsValid() {
		v = v.FieldByName("root")
	}
	if !v.IsValid() || v.Kind() != reflect.Pointer || v.IsNil() {
		t.Fatal("荒芜块表根字段合同改变")
	}
	return v.Pointer()
}

// R86d：荒芜多根并集按本图布局与不同根数预扣，不再按固定2MiB拒绝。
// 维护物化荒芜块后冷根与当前根是两个不同块根，193×193即约2.9MB，原门使held根报价返回CapacityExceeded。
// 复合笔刷与水批各stage由DeferTopology克隆当前荒芜根，并集只有一个块根；257×257单根即超2MiB，
// 原门使复合笔刷、水批与维护都返回CapacityExceeded。
func TestR86dBlightMultiRootUnionFollowsLayout(t *testing.T) {
	for _, edge := range []int{193, 257} {
		t.Run(fmt.Sprintf("%d点", edge), func(t *testing.T) {
			c := edge / 2
			d := r86dWaterDoc(t, edge, [2]int{c - 4, c + 24})
			cold := TerrainBudgetRoot{Surface: d.terrainRuntime.surface, Blight: d.terrainRuntime.blight}
			// 只让荒芜块所在区域进入scope；世界坐标为(点-中心)×128。
			r11DocMaintainRect(t, d, [4]float32{-1024, 2560, 1024, 4608})
			cur := TerrainBudgetRoot{Surface: d.terrainRuntime.surface, Blight: d.terrainRuntime.blight}
			if r86dChunkRoot(t, cold.Blight) == r86dChunkRoot(t, cur.Blight) {
				t.Fatal("维护未物化荒芜块，没有第二个块根")
			}
			bq := blight.OwnedUnionWorkspace([]*blight.State{cold.Blight, cur.Blight})
			if bq <= 2<<20 {
				t.Fatal("两个块根的荒芜报价未越过原固定2MiB", bq)
			}
			cq, e := cliff.OwnedUnionWorkspace([]*cliff.State{cold.Surface, cold.Blight.SurfaceRoot(), cur.Surface, cur.Blight.SurfaceRoot()})
			if e != nil {
				t.Fatal(e)
			}
			var quoted uint64
			owned, e := TerrainRootsOwnedBytesWithWorkspace([]TerrainBudgetRoot{cold, cur}, func(w uint64) error {
				quoted = w
				return nil
			})
			if e != nil || owned == 0 || quoted != cq+bq {
				t.Fatal("两个块根的held报价被拒绝或不等崖目录加荒芜布局报价", e, owned, quoted, cq, bq)
			}

			union := func(before *blight.State, p *TerrainPlan) uint64 {
				states := []*blight.State{before}
				for _, s := range p.stages {
					states = append(states, s.blight.Next)
				}
				return blight.OwnedUnionWorkspace(states)
			}
			id, ground, variation := [4]byte{'C', 'L', 'd', 'i'}, [4]byte{'T', '1', '1', '1'}, int32(11)
			b := CompositeBrush{Structure: CompositeStructure{Kind: CompositeShallow, CliffID: &id}, Material: RampMaterial{Kind: RampGround, GroundID: &ground, Variation: &variation}, Height: &CompositeHeight{Tool: BrushRaise}}
			r25Begin(t, d, "composite", b, 2)
			before := d.terrainRuntime.blight
			p := r25Stamp(t, d, "composite", 1, pointWorld(d, c-24, c-24), false).Change.Terrain
			if p == nil || p.StageCount() < 2 {
				t.Fatal("复合笔刷未形成多stage并集", p)
			}
			qc := union(before, p)
			if edge >= 257 && qc <= 2<<20 {
				t.Fatal("257×257复合并集报价未越过原固定2MiB", qc)
			}
			endOK(t, d, "composite", 1, false)

			waterBegin(t, d, "water", BrushShallow)
			before = d.terrainRuntime.blight
			w := r25Stamp(t, d, "water", 1, pointWorld(d, c+24, c-24), false).Change.Terrain
			if w == nil || w.StageCount() != 3 || w.Info().Kind != TerrainPlanWater {
				t.Fatal("水批未形成三段并集", w)
			}
			qw := union(before, w)
			if edge >= 257 && qw <= 2<<20 {
				t.Fatal("257×257水批并集报价未越过原固定2MiB", qw)
			}
			endOK(t, d, "water", 1, false)
			t.Logf("荒芜去重报价：held根%dB，复合%d段%dB，水批%dB", bq, p.StageCount(), qc, qw)
		})
	}
}

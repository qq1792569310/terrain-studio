package sceneimport

import (
	"context"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r88PivotRow struct {
	model, kind, path string
	ordinal           uint32
	before, after     [3]float32
	delta             float64
	visible           bool
}

// 取首个Stand序列起帧（无则首序列；无序列取-1）、单位实例World与有限相机，只作只读核对。
func r88PoseAt(def *mdx.NodePoseDefinition, sequences []mdx.ClassicSequenceInfo) (*mdx.NodePoseResult, error) {
	state, err := def.NewState()
	if err != nil {
		return nil, err
	}
	time := mdx.ClassicTime{Sequence: -1}
	for i, s := range sequences {
		if i >= 255 {
			break
		}
		if time.Sequence < 0 {
			time = mdx.ClassicTime{Sequence: int32(i), FrameMS: s.Start}
		}
		if strings.HasPrefix(strings.ToLower(s.Name), "stand") {
			time = mdx.ClassicTime{Sequence: int32(i), FrameMS: s.Start}
			break
		}
	}
	camera := mdx.ClassicCamera{Present: true, Eye: [3]float32{0, -1000, 1000}, Direction: [3]float32{0, 0.70710677, -0.70710677}}
	_, pose, err := def.Prepare(state, mdx.NodePosePrepareInput{NodeDomain: mdx.ClassicNodeGameArithmetic, Time: time, InstanceWorld: [16]float32{0: 1, 5: 1, 10: 1, 15: 1}, Camera: camera})
	return pose, err
}

// 逐位比较：真实Game算术域不拦非有限（如零缩放广告牌），NaN槽修前修后同为NaN。
func r88SameBits(a, b mdx.ClassicMatrix48) bool {
	for i := range a {
		if math.Float32bits(a[i]) != math.Float32bits(b[i]) {
			return false
		}
	}
	return true
}

func r88Row(model, kind, path string, ordinal uint32, world, stack mdx.ClassicMatrix48) r88PivotRow {
	r := r88PivotRow{model: model, kind: kind, path: path, ordinal: ordinal, before: [3]float32(world[9:]), after: [3]float32(stack[9:])}
	for i := range 3 {
		d := float64(r.after[i] - r.before[i])
		r.delta += d * d
	}
	r.delta = math.Sqrt(r.delta)
	return r
}

func (r r88PivotRow) String() string {
	return fmt.Sprintf("%s %s#%d %q 修前%v 修后%v 差%.2f Stand可见=%v", r.model, r.kind, r.ordinal, r.path, r.before, r.after, r.delta, r.visible)
}

// 真实客户端只读核对：设TERRAIN_V3_R78_GAME_DIRECTORY时，统计UnitUI／Doodads／DestructableData模型
// ATCH挂点与PREM发射点修前（顶点矩阵平移）修后（pivot锚定栈平移）的世界坐标差，并记Stand起帧是否可见。
func TestR88RealClientAttachmentAndPREMPivotShift(t *testing.T) {
	dir := os.Getenv("TERRAIN_V3_R78_GAME_DIRECTORY")
	if dir == "" {
		t.Skip("未设TERRAIN_V3_R78_GAME_DIRECTORY")
	}
	client, err := gamedata.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	i := &importer{ctx: context.Background(), doc: resourceMap{}, game: client, textures: map[render.AssetKey]render.TextureAsset{}}
	type entry struct{ name, table string }
	var names []entry
	seen := map[string]bool{}
	for _, table := range []string{`Units\UnitUI.slk`, `Doodads\Doodads.slk`, `Units\DestructableData.slk`} {
		slk, err := i.table(table)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range slk.Rows {
			name := strings.TrimSpace(row["file"])
			if dir := strings.TrimSpace(row["dir"]); table == `Units\DestructableData.slk` && dir != "" && !nonePath(name) {
				name = strings.TrimRight(strings.ReplaceAll(dir, "/", `\`), `\`) + `\` + name
			}
			if !nonePath(name) && !seen[strings.ToLower(name)] {
				seen[strings.ToLower(name)] = true
				names = append(names, entry{name, table})
			}
		}
	}
	var atch, prem []r88PivotRow
	atchModels, premModels := 0, 0
	byTable := map[string][2]int{}
	// 次要项取证：SPN／PREM子模型因自带RIBB或PRE2被具名不画的真实槽，按Detail去重。
	// R88b起SPN子模型可带RIBB，旧"含RIBB"具名不再出现；此处只余PREM子非纯GEOS。
	childFX := map[string]bool{}
	for _, item := range names {
		name := item.name
		model, err := i.model(&Profile{Path: name})
		if err != nil {
			continue
		}
		for _, f := range model.Unsupported {
			if f.Feature == eventResourceFeature && strings.Contains(f.Detail, "含RIBB") || f.Feature == premResourceFeature && strings.Contains(f.Detail, "不是纯主网格") {
				childFX[f.Detail] = true
			}
		}
		if a := model.Attachments; a != nil {
			pose, err := r88PoseAt(a.NodePoseDefinition(), a.Sequences())
			if err != nil {
				continue
			}
			samples, err := a.Sample(pose)
			if err != nil {
				t.Fatal(name, err)
			}
			atchModels++
			c := byTable[item.table]
			c[0]++
			byTable[item.table] = c
			for _, slot := range a.Slots() {
				world, e1 := pose.NodeWorld(slot.NodeIndex)
				stack, e2 := pose.NodeStack(slot.NodeIndex)
				if e1 != nil || e2 != nil || !r88SameBits(samples[slot.Ordinal].World, stack) {
					t.Fatal("附件采样未取pivot锚定栈", name, slot.Ordinal, e1, e2, samples[slot.Ordinal], stack, world)
				}
				row := r88Row(name, "ATCH", slot.Path, slot.Ordinal, world, stack)
				row.visible = samples[slot.Ordinal].Visibility > 0
				atch = append(atch, row)
			}
		}
		if p := model.PREM; p != nil {
			pose, err := r88PoseAt(p.NodePoseDefinition(), p.Sequences())
			if err != nil {
				continue
			}
			samples, err := p.Sample(pose)
			if err != nil {
				t.Fatal(name, err)
			}
			premModels++
			c := byTable[item.table]
			c[1]++
			byTable[item.table] = c
			for _, e := range p.Emitters() {
				world, e1 := pose.NodeWorld(e.NodeIndex)
				stack, e2 := pose.NodeStack(e.NodeIndex)
				if e1 != nil || e2 != nil || !r88SameBits(samples[e.Ordinal].World, stack) {
					t.Fatal("PREM采样未取pivot锚定栈", name, e.Ordinal, e1, e2)
				}
				row := r88Row(name, "PREM", e.Path, e.Ordinal, world, stack)
				row.visible = samples[e.Ordinal].Visible && samples[e.Ordinal].EmissionRate > 0
				prem = append(prem, row)
			}
		}
	}
	report := func(label string, rows []r88PivotRow, models, limit int) {
		moved, shown, nonFinite, sum, max := 0, 0, 0, 0.0, 0.0
		var finite []r88PivotRow
		for _, r := range rows {
			if math.IsNaN(r.delta) || math.IsInf(r.delta, 0) {
				nonFinite++
				continue
			}
			finite = append(finite, r)
			if r.delta > 0.5 {
				moved++
				if r.visible {
					shown++
				}
			}
			sum += r.delta
			max = math.Max(max, r.delta)
		}
		t.Logf("%s：模型%d、槽%d（非有限%d），差>0.5的%d（其中Stand起帧可见%d），平均差%.2f，最大差%.2f", label, models, len(rows), nonFinite, moved, shown, sum/math.Max(1, float64(len(finite))), max)
		sorted := finite
		sort.SliceStable(sorted, func(a, b int) bool { return sorted[a].delta > sorted[b].delta })
		for n, r := range sorted {
			if n >= limit {
				break
			}
			t.Log("  最大差", r)
		}
	}
	t.Logf("各表带ATCH／PREM模型数：%v（候选模型%d）", byTable, len(names))
	t.Logf("SPN含RIBB或PREM子非纯GEOS而不画的源槽%d：%v", len(childFX), childFX)
	if udeath, err := i.model(&Profile{Path: `Objects\Spawnmodels\Undead\UDeathMedium\UDeath.mdl`}); err == nil {
		t.Logf("UDeath子模型：GEOS=%v PRE2=%v RIBB=%v", udeath.Definition != nil, udeath.PRE2 != nil, udeath.Ribbon != nil)
	}
	report("ATCH全部", atch, atchModels, 6)
	var withPath, hero, building []r88PivotRow
	for _, r := range atch {
		lower := strings.ToLower(r.model)
		if r.path != "" {
			withPath = append(withPath, r)
		}
		if strings.Contains(lower, `\hero`) {
			hero = append(hero, r)
		}
		if strings.HasPrefix(lower, `buildings\`) {
			building = append(building, r)
		}
	}
	// 非空Path槽会冷载并画child，全列出供挑真实可见验收对象。
	report("ATCH非空Path", withPath, 0, len(withPath))
	report("ATCH英雄", hero, 0, 6)
	report("ATCH建筑", building, 0, 6)
	report("PREM", prem, premModels, len(prem))
	if atchModels < 20 || premModels == 0 {
		t.Fatal("真实客户端ATCH／PREM模型过少", atchModels, premModels)
	}
}

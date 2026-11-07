package sceneimport

import (
	"errors"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/w3e"
	"terrainstudiokaijuv3/internal/war3/water"
)

func TestShorePolicyUsesObservedWetCorners(t *testing.T) {
	prepared := r5WaterPrepared()
	importer, _ := r5WaterImporter(r13ShoreFiles(r13ShoreRow()))
	if err := importer.prepareWaterAndShore(prepared, nil); err != nil || !prepared.Shore.Complete() || !prepared.Shore.Rules.TypeCreated {
		t.Fatal("岸浪测试资源未准备", err)
	}
	badFamily := *prepared.Shore
	badFamily.Families[water.ShoreIC].Fact = PreparationFact{State: "unavailable"}
	badBase := *prepared.Shore
	badBase.Failure = PreparationFact{State: "unavailable"}

	limits := water.NativePointLimits{MaxWorkSteps: 4}
	point := [7]byte{0, 0x20, 0, 0x24, 0, 0, 2}
	dry, err := water.CompileNativePoints(water.NativePointColdInput{
		SourceSHA: [32]byte{1}, Width: 2, Height: 2, GroundCount: 1,
		DiskPoints: [][7]byte{point, point, point, point}, Limits: limits,
	})
	if err != nil {
		t.Fatal(err)
	}
	const corner = 3
	record, err := dry.Record(corner)
	if err != nil {
		t.Fatal(err)
	}
	withCorner := func(after water.NativePointRecord) *water.NativePointView {
		t.Helper()
		patch, err := dry.Apply([]water.NativePointWrite{{SourceSlot: corner, TargetSlot: corner, Before: record, After: after}}, limits)
		if err != nil {
			t.Fatal(err)
		}
		return patch.Next
	}
	// 右上角独湿时选择IC；清除原生字2内H7层级的已知位，保留资格投影读取的水标记。
	point[4] = w3e.WaterFlag
	wetRecord := water.EncodeNativeAuthor(record, point)
	wet := withCorner(wetRecord)
	dryRecord := record
	dryRecord.KnownMask[2] &^= 15 << 16
	wetRecord.KnownMask[2] &^= 15 << 16
	dryUnknownLayer, wetUnknownLayer := withCorner(dryRecord), withCorner(wetRecord)

	for _, tc := range []struct {
		name          string
		before, after *water.NativePointView
		shore         *PreparedShore
		want          error
		reason        string
	}{
		{"仅Before湿，跳过After未知层级", wet, dryUnknownLayer, prepared.Shore, nil, ""},
		{"仅After湿，跳过Before未知层级并拒绝所需坏族", dryUnknownLayer, wet, &badFamily, editdoc.ErrUnsupported, "实际岸浪所需族2未准备"},
		{"两阶段干，跳过两份未知层级", dryUnknownLayer, dryUnknownLayer, prepared.Shore, nil, ""},
		{"湿阶段仍报告未知层级", wetUnknownLayer, dryUnknownLayer, prepared.Shore, water.ErrNativePointUnknown, "实际岸浪资格"},
		{"两阶段干仍检查基础目录", dryUnknownLayer, dryUnknownLayer, &badBase, editdoc.ErrUnsupported, "岸浪基础目录未准备"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &CapabilityManifest{width: 2, height: 2, allowed: []bool{true}, waterHeightReady: true, shore: tc.shore}
			view := terrainPrefixRead{info: editdoc.TerrainPolicyInfo{Width: 2, Height: 2}, before: tc.before, after: tc.after}
			read := terrainPolicyRead{m: m, view: view}
			err := read.cell(0, 0, false)
			if !errors.Is(err, tc.want) || tc.reason != "" && !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("资格错误为%v，预期%v %s", err, tc.want, tc.reason)
			}
		})
	}

	t.Run("首次真实创建水类型仍检查基础目录", func(t *testing.T) {
		p, doc, _ := r25SceneCompositeFixture(t, func(p *Prepared, in editdoc.TerrainIntent) error {
			if in.Terrain == nil {
				return p.Manifest.CheckTerrain(in)
			}
			stage, err := in.Terrain.CompositeStageInfo(0)
			if err != nil || stage.Source != editdoc.TerrainCompositeWaterWrite || stage.BeforeCreated || !stage.AfterCreated || p.Shore.Rules.TypeCreated {
				t.Fatal("首笔浅水未得到真实创建前缀", err, stage)
			}
			m, shore := *p.Manifest, badBase
			shore.Rules.TypeCreated = p.Shore.Rules.TypeCreated
			m.shore = &shore
			return m.CheckTerrain(in)
		})
		id := p.Terrain.CliffIDs[0]
		r25SceneCompositeBegin(t, p, doc, "shore-creation", &editdoc.CompositeBrush{
			Structure: editdoc.CompositeStructure{Kind: editdoc.CompositeShallow, CliffID: &id},
			Material:  editdoc.RampMaterial{Kind: editdoc.RampKeep},
		})
		_, err := doc.StampBrush(editdoc.Meta{CommandID: "shore-creation-stamp", ExpectedRevision: 1}, editdoc.BrushStamp{StrokeID: "shore-creation", Sequence: 1, World: [2]float64{32, 32}})
		if !errors.Is(err, editdoc.ErrUnsupported) || !strings.Contains(err.Error(), "岸浪基础目录未准备") {
			t.Fatal("首笔水的After阶段未执行基础目录门", err)
		}
	})
}

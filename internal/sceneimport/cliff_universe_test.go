package sceneimport

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

func TestR14SceneImportCliffUniverseAppendDiscoveryAndCredit(t *testing.T) {
	target := [4]byte{'N', 'E', 'W', '1'}
	p, i, b, files := r11ColdFixture(t, func(files resourceMap, _ *Prepared) {
		files[`terrainart\clifftypes.slk`] = r2SLK([]string{"cliffID", "cliffModelDir", "rampModelDir", "groundTile", "upperTile", "texDir", "texFile"}, []string{"CLIF", "Cliffs", "CliffTrans", "Ldrt", "_", "TerrainArt", "123"}, []string{"NEW1", "Cliffs", "CliffTrans", "Ldrt", "Ldrt", "TerrainArt", "123"})
	})
	if !p.TopologyReady() || p.Cliffs.Topology.Universe == nil || p.Cliffs.Topology.UniversePreparation.State != "complete" {
		t.Fatal("真实有限universe未完成", p.Cliffs.TopologyPreparation)
	}
	before := p.Cliffs.Topology.Catalog
	if !reflect.DeepEqual(p.Cliffs.Topology.Universe.IDs, [][4]byte{{'C', 'L', 'I', 'F'}, target}) {
		t.Fatal("真实首列Master顺序/缺ID发现为空或被排序", p.Cliffs.Topology.Universe.IDs)
	}
	oldKey := before.Info().Key
	oldIDs := append([][4]byte(nil), p.Terrain.CliffIDs...)
	oldBytes := bytes.Clone(files[`terrainart\clifftypes.slk`])
	left := b.budget.remaining
	sources := len(i.sources)
	quote, err := p.QuoteCliffPrefix(before, oldIDs, target)
	if err != nil || quote.CandidateBytes == 0 || quote.WorkspaceBytes == 0 || quote.AdditionalPeakBytes != quote.CandidateBytes+quote.WorkspaceBytes {
		t.Fatal("热目录/临时信用没有分计", quote, err)
	}
	prefix, err := p.CliffPrefix(before, oldIDs, target)
	if err != nil {
		t.Fatal(err)
	}
	if prefix.Info().BeforeCount != 1 || prefix.Info().AfterCount != 2 || prefix.Info().UniverseKey != before.Info().UniverseKey || prefix.AfterCatalog().Info().Key == oldKey || prefix.AfterCatalog().Info().UniverseKey != before.Info().UniverseKey {
		t.Fatal("完整头前缀没有同资源域", prefix.Info())
	}
	if before.Info().Key != oldKey || !reflect.DeepEqual(p.Terrain.CliffIDs, oldIDs) || b.budget.remaining != left || len(i.sources) != sources || !bytes.Equal(oldBytes, files[`terrainart\clifftypes.slk`]) {
		t.Fatal("热候选改头、I/O或冷账")
	}
	ids := prefix.CliffIDs()
	if err = prefix.Validate(before, []cliff.FourCC{cliff.FourCC(oldIDs[0])}); err != nil {
		t.Fatal(err)
	}
	ids[0] = cliff.FourCC(target)
	if prefix.CliffIDs()[0] != cliff.FourCC(oldIDs[0]) {
		t.Fatal("前缀头暴露可写别名")
	}
	total, choices, err := p.CliffChoicesFor(oldIDs, 0, 256)
	if err != nil || total != 2 || len(choices) != 2 || !choices[1].FromMaster || !choices[1].Selectable || choices[1].ExpectedAppendIndex == nil || *choices[1].ExpectedAppendIndex != 1 || choices[1].StoredType != 1 {
		t.Fatal("真实Master缺ID发现", total, choices, err)
	}
	if existing, err := p.CliffPrefix(before, oldIDs, oldIDs[0]); err != nil || existing != nil {
		t.Fatal("已有ID没有first match早退", err)
	}
	if _, err = p.CliffPrefix(before, oldIDs, [4]byte{'B', 'A', 'D', '!'}); !errors.Is(err, editdoc.ErrUnsupported) {
		t.Fatal("确无行被构造", err)
	}
	t.Run("物理低4投影保完整N", func(t *testing.T) {
		full := make([][4]byte, 17)
		for n := range full {
			full[n] = oldIDs[0]
		}
		_, out, e := p.CliffChoicesFor(full, 16, 2)
		if e != nil || len(out) != 2 || out[0].PaletteIndex != 16 || out[0].FirstPaletteIndex != 0 || out[1].ExpectedAppendIndex == nil || *out[1].ExpectedAppendIndex != 17 || out[1].StoredType != 1 || out[1].ConsumedCliffID == nil || *out[1].ConsumedCliffID != oldIDs[0] {
			t.Fatal("完整N被15槽/去重截断", out, e)
		}
	})
	t.Run("未准备目标报价先拒", func(t *testing.T) {
		u := p.Cliffs.Topology.Universe
		old := u.Failures[target]
		u.Failures[target] = "直接坏源"
		defer func() { u.Failures[target] = old }()
		if _, e := p.QuoteCliffPrefix(before, oldIDs, target); !errors.Is(e, editdoc.ErrUnsupported) {
			t.Fatal(e)
		}
		if before.Info().Key != oldKey {
			t.Fatal("报价失败改变原根")
		}
	})
}

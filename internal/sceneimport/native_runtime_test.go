package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/war3/water"
)

func TestR14SceneImportNativeRequiredFieldsAndDormantResources(t *testing.T) {
	files := r13ShoreFiles(r13ShoreRow())
	p := r5WaterPrepared()
	for i := range p.Scene.Terrain.Points {
		p.Scene.Terrain.Points[i][4] = 0
	}
	files["war3map.w3e"] = []byte("独立原W3E身份，运行点由明确冷输入提供")
	i, _ := r5WaterImporter(files)
	budget := newCliffBudget(32 << 20)
	if err := i.prepareNativePoints(p, budget); err != nil {
		t.Fatal(err)
	}
	if p.Scene.NativePoints.Info().SourceSHA != sha256.Sum256(files["war3map.w3e"]) {
		t.Fatal("Native没有保实际原盘来源")
	}
	before := append([][7]byte(nil), p.Scene.Terrain.Points...)
	if err := i.prepareWaterAndShore(p, nil); err != nil {
		t.Fatal(err)
	}
	if p.Scene.Water != nil || p.Scene.WaterResources == nil || p.Water == nil || p.Shore == nil || p.Shore.Rules.TypeCreated {
		t.Fatal("潜在资源预冷提前激活或未保Dormant绑定")
	}
	if got, err := preparedWaterCreated(p); err != nil || got {
		t.Fatal("原无flag创建证明", got, err)
	}
	old := p.Scene.NativePoints
	record, err := old.Record(12)
	if err != nil {
		t.Fatal(err)
	}
	unknown := record
	unknown.KnownMask[0] &^= 0x3fff
	patch, err := old.Apply([]water.NativePointWrite{{SourceSlot: 12, TargetSlot: 12, Before: record, After: unknown}}, water.NativePointLimits{MaxOwnedBytes: 32 << 20, MaxWorkSteps: 100})
	if err != nil {
		t.Fatal(err)
	}
	p.Scene.NativePoints = patch.Next
	if _, err = preparedLayerPoint(p, 12); err != nil {
		t.Fatal("仅请求已证layer被无关ground未知阻断", err)
	}
	if _, err = preparedPoint(p, 12); !errors.Is(err, water.ErrNativePointUnknown) {
		t.Fatal("完整Before借disk补未知", err)
	}
	if got, err := preparedWaterCreated(p); err != nil || got {
		t.Fatal("不相关ground未知污染全局flag证明", got, err)
	}
	for n, point := range before {
		if !bytes.Equal(point[:], p.Scene.Terrain.Points[n][:]) {
			t.Fatal("运行未知改写保护盘正文")
		}
	}
	t.Run("实际所需flag未知单独降能力", func(t *testing.T) {
		r, e := patch.Next.Record(12)
		if e != nil {
			t.Fatal(e)
		}
		after := r
		after.KnownMask[3] &^= 0x10
		bad, e := patch.Next.Apply([]water.NativePointWrite{{SourceSlot: 12, TargetSlot: 12, Before: r, After: after}}, water.NativePointLimits{MaxOwnedBytes: 32 << 20, MaxWorkSteps: 100})
		if e != nil {
			t.Fatal(e)
		}
		p.Scene.NativePoints = bad.Next
		if _, e = preparedWaterCreated(p); !errors.Is(e, water.ErrNativePointUnknown) {
			t.Fatal("未知flag冒全干", e)
		}
		if e = i.prepareWaterAndShore(p, nil); e != nil || p.Scene.Water != nil || p.Scene.WaterResources != nil || p.WaterPreparation.State != "unavailable" {
			t.Fatal("未知created保留了可写水资格或无故阻断干图", e, p.WaterPreparation)
		}
	})
}

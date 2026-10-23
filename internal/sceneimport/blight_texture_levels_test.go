package sceneimport

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/render"
)

func TestR7BlightMipProfilesAndOriginalMode(t *testing.T) {
	i, _, _ := r6CliffImporter(resourceMap{"x.blp": r5WaterBLP(2, 1)})
	p := r7BlightProfile()
	p.Ground.LegacyMaxDimension = 1
	m, levels, e := i.loadBlight("x", p, newCliffBudget(1<<20))
	if e != nil || m.Outcome != render.BlightOrdinary || m.OriginalWidth != 2 || m.OriginalHeight != 1 || !m.Extended || levels[0].Width != 1 || levels[0].Height != 1 || m.Mips[0].Level != 1 || m.Binding.NativeSamplerFlags != 14 {
		t.Fatal("原尺寸Extended/完整flags丢失", m, e)
	}
	i, _, _ = r6CliffImporter(resourceMap{"x.tga": r5WaterTGA(4, 4, []byte{100, 100, 100, 255}), "x_mip1.tga": r5WaterTGA(2, 2, []byte{7, 8, 9, 200})})
	m, levels, e = i.loadBlight("x", r7BlightProfile(), newCliffBudget(1<<20))
	if e != nil || len(levels) != 3 || m.Mips[1].Kind != "external" || m.Mips[2].Kind != "V2-generated" || !bytes.Equal(levels[2].Pixels, []byte{7, 8, 9, 200}) {
		t.Fatal("TGA外挂/生成来源或正文变更", m, e)
	}
}
func TestR7BlightInitialDecodeAndPostSelectFailureBoundary(t *testing.T) {
	i, _, _ := r6CliffImporter(resourceMap{"x.tga": r5WaterTGA(2, 2, []byte{1, 2, 3, 255})[:18], "x.blp": r5WaterBLP(2, 2)})
	m, _, e := i.loadBlight("x", r7BlightProfile(), newCliffBudget(1<<20))
	if e != nil || m.Selected != "x.blp" || m.Attempts[0].Stage != BlightBadDecode {
		t.Fatal("初始基级eager失败没有续suffix", m, e)
	}
	raw := r5WaterBLP(4, 4)
	binary.LittleEndian.PutUint32(raw[92+4:], 1)
	i, _, _ = r6CliffImporter(resourceMap{"x.blp": raw})
	b := newCliffBudget(1 << 20)
	initialCalls := 0
	b.started = func(s string) {
		if s == "blight-initial-decode" {
			initialCalls++
		}
	}
	_, _, e = i.loadBlight("x", r7BlightProfile(), b)
	var cold *BlightColdError
	if !errors.As(e, &cold) || cold.Stage != "selected-mips" || cold.Selected != "x.blp" || initialCalls != 1 {
		t.Fatal("后置坏级回退或重复首级", initialCalls, e)
	}
}

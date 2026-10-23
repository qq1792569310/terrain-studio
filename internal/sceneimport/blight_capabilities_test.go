package sceneimport

import (
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

func TestR7BlightPreviewKeepsAuthorCapabilities(t *testing.T) {
	seed := ordinarySeed()
	seed.Terrain.GroundIDs = [][4]byte{{'L', 'd', 'r', 't'}}
	seed.Terrain.Points[(2*25+2)*7+4] = 0x20
	i, _, _ := r6CliffImporter(nil)
	ready := r6CapabilityState(t, seed)
	m, e := i.newCapabilityManifest(seed, nil, capabilityPreparation{Cliffs: ready})
	if e != nil {
		t.Fatal(e)
	}
	if m.BlightReady() || !m.allowed[1*24+1] || !m.heightAllowed[1*24+1] || !m.allowed[20*24+20] || !m.heightAllowed[20*24+20] {
		t.Fatal("静态底表烙印荒芜或未准备资源被冒成作者许可")
	}
	var before [7]byte
	copy(before[:], seed.Terrain.Points[(2*25+2)*7:])
	after := before
	after[4] &^= 0x20
	if e = r8CheckTerrain(t, seed, m, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{{X: 2, Y: 2, Before: before, After: after}}}); !errors.Is(e, editdoc.ErrUnsupported) {
		t.Fatal("0x20清位被当已授权作者", e)
	}
	after = before
	after[0]++
	if e = r8CheckTerrain(t, seed, m, editdoc.TerrainIntent{Points: []editdoc.TerrainPointChange{{X: 2, Y: 2, Before: before, After: after}}}); e == nil {
		t.Fatal("荒芜点height绕过完整资格域")
	}
}

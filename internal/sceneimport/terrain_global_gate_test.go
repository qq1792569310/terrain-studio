package sceneimport

import (
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
)

// 二分整组闭包的结果须与逐点笔刷高度闭包完全一致；水域高度消费者未准备时水点邻域不放行。
func TestTerrainGlobalGateMatchesPerPointClosure(t *testing.T) {
	seed := ordinarySeed()
	seed.Terrain.GroundIDs = [][4]byte{{'L', 'd', 'r', 't'}}
	seed.Terrain.CliffIDs = [][4]byte{{'C', 'L', 'I', 'F'}}
	seed.Terrain.Points[(24*25+24)*7+4] |= 0x40
	i, _, _ := r6CliffImporter(nil)
	m, e := i.newCapabilityManifest(seed, nil, capabilityPreparation{Cliffs: r6CapabilityState(t, seed)})
	if e != nil {
		t.Fatal(e)
	}
	h := &PolicyHolder{}
	if e = h.Publish(m); e != nil {
		t.Fatal(e)
	}
	ids := make([]cliff.PointID, 25*25)
	for n := range ids {
		ids[n] = cliff.PointID(n)
	}
	allowed, e := h.HeightPointsAllowed(ids)
	if e != nil {
		t.Fatal(e)
	}
	blocked := 0
	for n, ok := range allowed {
		if ok != (m.checkHeightClosure(ids[n:n+1]) == nil) {
			t.Fatal("二分门与逐点闭包不一致", n%25, n/25)
		}
		if !ok {
			blocked++
		}
	}
	if blocked == 0 || blocked == len(ids) {
		t.Fatal("夹具没有同时覆盖放行与不放行", blocked)
	}
}

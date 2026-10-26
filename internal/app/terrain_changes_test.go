package app

import (
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/sceneimport"
)

func TestR6ControllerTerrainKindsMapActualSevenByteProof(t *testing.T) {
	base := [7]byte{1, 0xa0, 4, 5, 0x03, 0x64, 2}
	t.Run("R11受信Ramp与隐藏位独立分类", func(t *testing.T) {
		for _, entry := range []struct {
			bit  byte
			kind render.TerrainChangeMask
		}{{0x10, render.TerrainChangeRamp}, {0x80, render.TerrainChangeGroundMaterial}, {0x90, render.TerrainChangeRamp | render.TerrainChangeGroundMaterial}} {
			after := base
			after[4] ^= entry.bit
			point := []editdoc.TerrainPointChange{{Before: base, After: after}}
			if _, err := terrainChangeKinds(point); err == nil {
				t.Fatal("旧门放未知作者位")
			}
			if got, err := terrainChangeKinds(point, true); err != nil || got != entry.kind {
				t.Fatal("真Ramp净证分类错误", got, err)
			}
		}
		after := base
		after[4] ^= 0x40
		if _, err := terrainChangeKinds([]editdoc.TerrainPointChange{{Before: base, After: after}}, true); err == nil {
			t.Fatal("受信Ramp改水作者位")
		}
	})
	for _, tc := range []struct {
		name   string
		change func(*[7]byte)
		kind   render.TerrainChangeMask
	}{{"height", func(p *[7]byte) { p[0]++ }, render.TerrainChangeHeightLow14}, {"texture", func(p *[7]byte) { p[4] ^= 1 }, render.TerrainChangeGroundMaterial}, {"variation", func(p *[7]byte) { p[5] ^= 1 }, render.TerrainChangeGroundMaterial}, {"mixed", func(p *[7]byte) { p[0]++; p[5] ^= 1 }, render.TerrainChangeHeightLow14 | render.TerrainChangeGroundMaterial}} {
		t.Run(tc.name, func(t *testing.T) {
			after := base
			tc.change(&after)
			point := editdoc.TerrainPointChange{Before: base, After: after}
			kind, e := terrainChangeKinds([]editdoc.TerrainPointChange{point})
			if e != nil || kind != tc.kind {
				t.Fatal(kind, e)
			}
			p := &sceneimport.Prepared{Scene: render.InitialScene{DocID: "doc"}, Terrain: editdoc.TerrainSeed{Width: 2, Height: 2, GroundIDs: make([][4]byte, 16)}, GroundBytes: make([]byte, 28)}
			copy(p.GroundBytes, base[:])
			out, e := bridgeDelta(editdoc.ChangeSet{DocID: "doc", BaseRevision: 1, Revision: 2, Points: []editdoc.TerrainPointChange{point}}, p, 1)
			if e != nil || out.TerrainChanges != tc.kind {
				t.Fatal("桥没有按实际净证发类型", out, e)
			}
		})
	}
	blight := base
	blight[4] ^= 0x20
	if kind, err := terrainChangeKinds([]editdoc.TerrainPointChange{{Before: base, After: blight}}); err != nil || kind != render.TerrainChangeGroundMaterial {
		t.Fatal("纯荒芜位没有分类为地表材质", kind, err)
	}
	for n := 0; n < 7; n++ {
		after := base
		bit := byte(0x80)
		if n == 2 || n == 3 || n == 6 {
			bit = 1
		}
		after[n] ^= bit
		if n == 0 || n == 5 || n == 6 {
			continue
		}
		if _, e := terrainChangeKinds([]editdoc.TerrainPointChange{{Before: base, After: after}}); e == nil {
			t.Fatal("不支持作者位未拒", n)
		}
	}
	for _, index := range []int{5, 6} {
		after := base
		after[index] ^= 0x80
		kind, e := terrainChangeKinds([]editdoc.TerrainPointChange{{Before: base, After: after}})
		if e != nil || kind != render.TerrainChangeTopology {
			t.Fatal("真实拓扑位未分类", index, kind, e)
		}
	}
	mask, e := terrainDirty(editdoc.DirtyGeometry|editdoc.DirtyCliff|editdoc.DirtyWater|editdoc.DirtyPathing|editdoc.DirtyShoreline, true)
	want := render.DirtyGeometry | render.DirtyNormals | render.DirtyShadeReceiver | render.DirtyCliff | render.DirtyWater | render.DirtyShoreline
	if e != nil || mask != want {
		t.Fatal("A/B整数位被强转", mask, e)
	}
	// 正向高度不请求WPM仍须刷新几何；原先合法Pathing不能变成GPU脏位。
	for _, dirty := range []editdoc.DirtyMask{editdoc.DirtyGeometry, editdoc.DirtyGeometry | editdoc.DirtyPathing} {
		got, err := terrainDirty(dirty, true)
		if err != nil || got != render.DirtyGeometry|render.DirtyNormals|render.DirtyShadeReceiver {
			t.Fatal("高度与CPU寻路域污染实际几何刷新", dirty, got, err)
		}
	}
	if _, e = terrainDirty(editdoc.DirtyMask(1<<31), true); e == nil {
		t.Fatal("未知dirty未拒")
	}
	if _, e = terrainDirty(editdoc.DirtyCliff, false); e == nil {
		t.Fatal("旧场景接纳未准备cliff域")
	}
}
func TestR6ControllerToolEligibilitySeparatesHeightAndMaterial(t *testing.T) {
	for _, tool := range []string{"raise", "lower", "plateau", "smooth"} {
		if !terrainToolAvailable(tool, true, false, 0, 2) || terrainToolAvailable(tool, true, false, 2, 0) {
			t.Fatal("高度工具仍绑定旧material表", tool)
		}
	}
	if !terrainToolAvailable("blight", true, true, 2, 0) || terrainToolAvailable("blight", true, false, 2, 100) || terrainToolAvailable("texture", true, false, 0, 100) || !terrainToolAvailable("texture", true, false, 2, 0) || terrainToolAvailable("raise", false, false, 0, 100) {
		t.Fatal("material/legacy资格错误复用height统计")
	}
}

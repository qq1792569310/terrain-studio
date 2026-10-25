package render

import (
	"encoding/binary"
	"errors"
	"testing"

	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/water"
)

func TestR14NativePointRequiredReadsAndPackedXY(t *testing.T) {
	d, s, _ := R14TestFixture(t)
	_ = d
	r, _ := r14Open(t, s)
	p := s.NativePoints
	for _, at := range []uint32{0, 4 + 8*17, 288} {
		xy, err := p.PackedXY(at)
		want := [2]float32{-1024 + float32(at%17)*128, -1024 + float32(at/17)*128}
		if err != nil || xy != want {
			t.Fatal("冷record packedXY不等独立magic98304向量", at, xy, want, err)
		}
		got, err := r.scene.terrain.pointChecked(int(at%17), int(at/17), nil)
		if err != nil || got != ([7]byte{0, 32, 0, 32, 0, 7, 2}) {
			t.Fatal("Native便捷入口仍读dense", at, got, err)
		}
	}
	// 同一28B record的PackedXY显式变更，与nominal slot XY不同仍交真实水顶点使用。
	before, err := p.Record(8*17 + 4)
	if err != nil {
		t.Fatal(err)
	}
	after := before
	packed := uint32(253)<<23 | uint32(256)<<14
	after.Words[0] = after.Words[0]&0x3fff | packed
	after.KnownMask[0] |= 0xffffc000
	after.Words[3] |= 0x10
	patch, err := p.Apply([]water.NativePointWrite{{SourceSlot: 8*17 + 4, TargetSlot: 8*17 + 4, Before: before, After: after}}, water.NativePointLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	got, err := patch.Next.PackedXY(8*17 + 4)
	if err != nil || got[0] != -384 || nativePointsKey(p) == nativePointsKey(patch.Next) {
		t.Fatal("实际运行packedXY被nominal坐标替代", got, err)
	}
	if old, _ := p.PackedXY(8*17 + 4); old[0] != -512 {
		t.Fatal("旧record页被改写", old)
	}
	view := water.GroundView{Width: 17, Height: 17, Native: patch.Next, Deformation: water.GroundDeformationInactive}
	flagged, err := patch.Next.AuthorPoint(8*17 + 4)
	if err != nil || flagged[4]&0x40 == 0 || binary.LittleEndian.Uint16(flagged[:2]) != 8192 || binary.LittleEndian.Uint16(flagged[2:4]) != 8192 {
		t.Fatal("等高对照缺真实水旗或原水/地字", flagged, err)
	}
	tie, err := s.WaterResources.ground.WaterCorner(view, 8*17+4, 0)
	if err != nil || tie.Wet || tie.GroundZ != 0 || tie.StaticZ != 0 || tie.Depth != 0 {
		t.Fatal("有旗但等高的角点不满足原严格正深度门", tie, err)
	}
	// rawG8064给地高-32、水高仍0，形成原5EF2D0/5EF710真正会写quad的正例。
	wetBefore, err := patch.Next.Record(8*17 + 4)
	if err != nil {
		t.Fatal(err)
	}
	wetAfter := wetBefore
	wetAfter.Words[0] = wetAfter.Words[0]&^0x3fff | 8064
	patch, err = patch.Next.Apply([]water.NativePointWrite{{SourceSlot: 8*17 + 4, TargetSlot: 8*17 + 4, Before: wetBefore, After: wetAfter}}, water.NativePointLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	view.Native = patch.Next
	wet, err := s.WaterResources.ground.WaterCorner(view, 8*17+4, 0)
	if err != nil || !wet.Wet || wet.GroundZ != -32 || wet.StaticZ != 0 || wet.Depth != 32 {
		t.Fatal("受控正例不是原严格湿角", wet, err)
	}
	candidate := *r.scene
	topology := *r.scene.terrain
	topology.native = patch.Next
	candidate.terrain = &topology
	w, err := s.WaterResources.activate(&candidate)
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	var indices uint32
	for _, index := range []int{4, 5, 8, 9} {
		chunk, e := w.buildChunk(&candidate, index, nil)
		if e != nil {
			t.Fatal(e)
		}
		for _, g := range chunk.geometry {
			indices += g.count
			for _, vertex := range g.vertices {
				if vertex.Position == ([3]float32{-512, 0, 0}) {
					t.Fatal("真实quad回读nominal slot XY")
				}
				seen = seen || vertex.Position == ([3]float32{-384, 0, 0})
			}
		}
	}
	if !seen || indices != 4*6 {
		t.Fatal("修改后的record packedXY没有进入实际四quad", seen, indices)
	}
	large := make([][7]byte, 513*513)
	for i := range large {
		copy(large[i][:], []byte{0, 32, 0, 32, 0, 7, 2})
	}
	v, err := water.CompileNativePoints(water.NativePointColdInput{SourceSHA: [32]byte{14, 93}, Width: 513, Height: 513, GroundCount: 1, CenterX: -32768, CenterY: -32768, DiskPoints: large, Limits: water.NativePointLimits{MaxOwnedBytes: cliff.InstanceBudgetBytes, MaxWorkSteps: 1 << 24}})
	if err != nil {
		t.Fatal("不得按地图大小预拒已知语义", err)
	}
	target := terrainData{source: TerrainSource{Width: 513, Height: 513, Points: large}, native: v}
	_, err = target.pointChecked(512, 512, nil)
	if !errors.Is(err, water.ErrNativePointUnknown) {
		t.Fatal("实际未知字段没有typed拒绝/被补dense或零", err)
	}
}

func TestR14WaterByteGateAndPreparedAssetIdentity(t *testing.T) {
	_, s, _ := R14TestFixture(t)
	r, _ := r14Open(t, s)
	p := s.Terrain.Points[8*17+4]
	waterRaw := p
	binary.LittleEndian.PutUint16(waterRaw[2:4], 8196)
	flag := p
	flag[4] |= 0x40
	for _, q := range [][7]byte{waterRaw, flag} {
		changes := []TerrainPointChange{{Index: 8*17 + 4, Before: p, After: q}}
		if _, err := r.scene.terrain.planPatch(changes, true, true, false); err == nil {
			t.Fatal("普通Topology权限夹入水字/旗")
		}
		if _, err := r.scene.terrain.planPatch(changes, true, false, true); err != nil {
			t.Fatal("受信水来源不接受合法低14/旗", err)
		}
	}
	reserved := p
	reserved[3] ^= 0x80
	if _, err := r.scene.terrain.planPatch([]TerrainPointChange{{Index: 8*17 + 4, Before: p, After: reserved}}, true, false, true); err == nil {
		t.Fatal("水作者误授reserved高位")
	}
	assets := append([]TextureAsset(nil), s.Textures...)
	for i := range assets {
		if assets[i].Sampling == SamplingNativeWater {
			assets[i].NativeSamplerFlags = 1
			break
		}
	}
	if err := s.WaterResources.validateAssets(assets); err == nil {
		t.Fatal("目录存在被冒实际typed采样资产")
	}
	copySource := s.WaterResources.source
	binding, err := NewTerrainWaterBinding(copySource)
	if err != nil {
		t.Fatal(err)
	}
	copySource.Definitions = append([]WaterDefinition(nil), copySource.Definitions...)
	copySource.Definitions[0].Frames = append([]WaterTextureSlot(nil), copySource.Definitions[0].Frames...)
	copySource.Definitions[0].Frames[0].Texture = AssetKey{99}
	if binding.source.Definitions[0].Frames[0].Texture == (AssetKey{99}) {
		t.Fatal("潜在水binding借可写槽")
	}
}

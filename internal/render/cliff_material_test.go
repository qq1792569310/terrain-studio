package render

import (
	"math"
	"testing"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

func TestR6CliffLightingScopeAndNormalLines(t *testing.T) {
	plain := r6Scene(t, r6FixtureOptions{layers: 1})
	r, _ := r6Open(t, plain)
	packet := r6Packet(t, r)
	packet.Lease.Release()
	if r.Status().Cliffs.NormalRuns != 0 || !r.Status().Cliffs.LocalPoolUnbound || !r.Status().Cliffs.AnchorGlobalsUnbound {
		t.Fatal("DNC范围或原默认normal门错误", r.Status().Cliffs)
	}
	bad := plain
	owner := *plain.Cliffs
	owner.Profile.Lighting = 2
	bad.Cliffs = &owner
	if _, _, _, err := prepareTerrainState(bad); err == nil {
		t.Fatal("未绑定point/spot或anchor输入冒完整local pool")
	}
	debug := r6Scene(t, r6FixtureOptions{layers: 1, debug: true})
	rr, f := r6Open(t, debug)
	p := r6Packet(t, rr)
	defer p.Lease.Release()
	chunks, err := debug.Cliffs.State.ExportChunks([]cliff.ChunkID{0})
	if err != nil {
		t.Fatal(err)
	}
	node := chunks[0].Slots[0].Nodes[0]
	line := node.NormalLines
	if line == nil || line.NativeTopology != 1 || len(line.Position) != 8 || len(line.Indices) != 8 || line.Normal != (cliff.Vec3{0, 0, 1}) || line.UV != (cliff.Vec2{}) {
		t.Fatal("5808B0两端点/常量normal/UV/native1缺失", line)
	}
	for i := 0; i < 4; i++ {
		want := node.Position[i]
		// 原辅助线先归一；实体normal保3fffffff，端点S32((32-2^-19)+32)=64。
		want[2] = math.Float32frombits(0x42800000)
		if math.Float32bits(node.Normal[i][2]) != 0x3fffffff || line.Position[i] != node.Position[i] || line.Position[i+4] != want || line.Indices[i*2] != uint16(i) || line.Indices[i*2+1] != uint16(i+4) {
			t.Fatal("原辅助线归一/端点存储序或实体非单位normal错误", i, line)
		}
	}
	// 三个源GEOS的Z32/48/64经M10=1-2^-24再落F32；归一辅助线长度32。
	endpointBits := map[uint32][2]uint32{0x41ffffff: {0x42800000, 0x42000000}, 0x423fffff: {0x42a00000, 0x42000001}, 0x427fffff: {0x42c00000, 0x42000001}}
	seen := false
	for _, d := range rr.modelFrame.cliff.entities {
		if !d.normal {
			continue
		}
		seen = true
		g := f.geometry[d.geometry]
		if len(g.vertices) != 8 || d.object != (cliff.TextureObjectKey{60}) {
			t.Fatal("normal线没有真实上传/stock12身份", d, g)
		}
		want, ok := endpointBits[math.Float32bits(g.vertices[0].Position[1])]
		if !ok {
			t.Fatal("上传normal线首端不是独立源GEOS高度", g.vertices[0].Position)
		}
		for i := 0; i < 4; i++ {
			if math.Float32bits(g.vertices[i+4].Position[1]) != want[0] || math.Float32bits(g.vertices[i+4].Position[1]-g.vertices[i].Position[1]) != want[1] || g.vertices[i+4].Position[0] != g.vertices[i].Position[0] || g.vertices[i+4].Position[2] != g.vertices[i].Position[2] {
				t.Fatal("真实上传normal线端点/差值不是原FST32期望", i, g.vertices)
			}
		}
	}
	if !seen || cliffPush(DefaultCliffProfile(), true, true) != ([8]uint32{127, 0xffffffff, 1, 0, 2, 4, 1, 0}) || cliffPush(DefaultCliffProfile(), false, false) != ([8]uint32{126, 0xffffffff, 1, 0, 2, 4, 0, 0}) {
		t.Fatal("线gate或精确push不同")
	}
	// 光/材质的数值语义由唯一实际GPU主固定像素检验；这里不以复制shader表达式冒执行。
	for _, flags := range []uint32{0x11, 0x0e, 0xff8080c1, 0xffff0001} {
		asset := TextureAsset{Sampling: SamplingNativeCliff, NativeSamplerFlags: flags, Levels: []rendering.TextureMipRGBA{{Width: 2, Height: 2, Pixels: make([]byte, 16)}, {Width: 1, Height: 1, Pixels: make([]byte, 4)}}}
		opt, err := textureSampler(asset)
		if err != nil || opt.MinFilter != gpu_types.FilterLinear || opt.MagFilter != gpu_types.FilterLinear || opt.RepeatU != (flags&4 != 0) || opt.RepeatV != (flags&8 != 0) || opt.MipmapLinear != (flags&3 == 3) {
			t.Fatal("full flags采样域不完整", flags, opt, err)
		}
	}
	if math.Float32bits(float32(-.501)) != 0xbf004189 {
		t.Fatal("原bias字面位型漂移")
	}
}

package render

import (
	"bytes"
	"encoding/binary"
	"math"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"testing"
)

func orderFixture(mode mdx.ClassicSkinMode, blend ...uint32) *sampledGeoset {
	g := &sampledGeoset{object: &objectGPU{object: Object{World: identity()}, geoTokens: []uint32{901}, descTokens: []uint32{1001, 1002, 1003}}, sourceGeo: 401, state: mdx.ClassicGeosetSample{Visible: true, SkinMode: mode}, material: mdx.ClassicMaterial{PriorityPlane: -7}, source: &modelSourceGPU{gpu: &modelGPU{data: mdx.ClassicGeometry{Geosets: []mdx.ClassicGeoset{{HasSortCenter: true, SortCenter: [3]float32{10, 20, 30}}}}, geosets: []classicGeometryGPU{{draws: []classicPrimitiveGPU{{first: 0, count: 3, topology: mdx.PrimitiveTriangles}}}}}}}
	for i, b := range blend {
		g.layers = append(g.layers, sampledLayer{visibility: 255, draw: classicLayerDraw{source: mdx.ClassicLayer{ID: uint32(i), SourceLayer: uint32(i)}, descriptor: nativeDescriptor{0, 1, 0, uint32(700 + i), 0, b}, coord: [2]uint32{0, 0}}})
	}
	return g
}
func TestR3RendererOrderNativeProducerAndDistance(t *testing.T) {
	for _, mode := range []mdx.ClassicSkinMode{mdx.ClassicRigidWorld, mdx.ClassicVertexGroups} {
		for _, blends := range [][]uint32{{0}, {1, 0}, {0, 2}, {2, 0}, {5, 1}} {
			g := orderFixture(mode, blends...)
			var a []modelRecord20
			var b []modelRecord24
			var stats ModelFrameStats
			appendNativeRecords(g, &a, &b, &stats, [3]float32{1, 2, 3}, false)
			if blends[0] >= 2 {
				if len(a) != 0 || len(b) != 1 || b[0].words[1] != uint32(0xfffffff9) || b[0].words[2] != math.Float32bits(1134) {
					t.Fatal("24B源extent/priority/distance错误", mode, blends, b)
				}
			} else {
				want := len(blends)
				if mode == mdx.ClassicVertexGroups {
					want = 1
				}
				if len(a) != want || len(b) != 0 {
					t.Fatal("20B前缀数量", mode, blends, len(a), len(b))
				}
				for i, r := range a {
					flags := uint32(0)
					if mode == mdx.ClassicVertexGroups {
						flags |= 1
					}
					if len(blends) > 1 {
						flags |= 2
					}
					want := [5]uint32{901, flags, uint32(i), uint32(i), uint32(1001 + i)}
					if r.words != want || len(r.bytes()) != 20 {
						t.Fatal("20B原字段错误", r.words, want)
					}
				}
			}
		}
	}
	// 两个producer独立截断，各自前10000，并继续记录完整Collected。
	var q20 []modelRecord20
	var q24 []modelRecord24
	var stats ModelFrameStats
	for i := 0; i < 10003; i++ {
		a := orderFixture(mdx.ClassicRigidWorld, 0)
		a.object.geoTokens[0] = uint32(i + 1)
		appendNativeRecords(a, &q20, &q24, &stats, [3]float32{}, false)
		b := orderFixture(mdx.ClassicRigidWorld, 2)
		b.object.geoTokens[0] = uint32(i + 20000)
		appendNativeRecords(b, &q20, &q24, &stats, [3]float32{}, false)
	}
	if len(q20) != 10000 || len(q24) != 10000 || stats.Queue20Collected != 10003 || stats.Queue24Collected != 10003 || q20[9999].words[0] != 10000 || q24[9999].words[3] != 29999 {
		t.Fatal("Native10000被全局合并/补画/丢Collected")
	}
}
func TestR3RendererOrderComparatorAndWholeLayerConsumer(t *testing.T) {
	var records20 []modelRecord20
	var records24 []modelRecord24
	for i := 0; i < 129; i++ {
		records20 = append(records20, modelRecord20{words: [5]uint32{uint32(i), uint32(i % 4), uint32(i % 3), uint32(i % 7), uint32(i + 500)}, sourceGeo: uint32(i % 11), descriptor: nativeDescriptor{uint32((i % 3) * 256), 1, 0, uint32(i % 5), 0, uint32(i % 2)}})
		records24 = append(records24, modelRecord24{words: [6]uint32{0, uint32(int32(i%5 - 3)), math.Float32bits(float32((i * 17) % 9)), uint32(i), 0, 0}})
	}
	indices := make([]int, len(records20))
	for i := range indices {
		indices[i] = i
	}
	referenceCRT(indices, func(a, b int) int { return referenceCompare20(records20[a], records20[b]) })
	sorted := sorted20(records20)
	for i, index := range indices {
		if sorted[i].bytes() != records20[index].bytes() {
			t.Fatal("完整20B记录/独立原比较器及CRT输出不同", i, index)
		}
	}
	for i := range indices {
		indices[i] = i
	}
	referenceCRT(indices, func(a, b int) int { return referenceCompare24(records24[a], records24[b]) })
	transparent := sorted24(records24)
	for i, index := range indices {
		if transparent[i].bytes() != records24[index].bytes() {
			t.Fatal("完整24B记录/独立原比较器及CRT输出不同", i, index)
		}
	}
	// memcmp24须比较unsigned bytes；0x100在word上大于1，在LE首byte却更小。
	a := modelRecord20{sourceGeo: 9, descriptor: nativeDescriptor{0x100, 1, 0, 88}}
	b := a
	b.descriptor[0] = 1
	if compare20(a, b) != -1 || compare20(a, a) != -1 {
		t.Fatal("24B descriptor不是字节序或相等不再-1")
	}
	a.words[1], b.words[1] = 2, 2
	a.sourceGeo = 4
	b.sourceGeo = 5
	if compare20(a, b) != -1 {
		t.Fatal("同flags2未先比较源共享GEOS")
	}
	a.words[1] = 3
	if compare20(a, b) != -1 {
		t.Fatal("flags3未优先")
	}
	x := modelRecord24{words: [6]uint32{0, uint32(0xffffffff), math.Float32bits(20)}}
	y := modelRecord24{words: [6]uint32{0, 0, math.Float32bits(100)}}
	if compare24(x, y) != -1 || compare24(x, x) != -1 {
		t.Fatal("signed priority/相等分支")
	}
	g := orderFixture(mdx.ClassicVertexGroups, 0, 4)
	g.source.gpu.geosets[0].draws = append(g.source.gpu.geosets[0].draws, classicPrimitiveGPU{first: 3, count: 3, topology: mdx.PrimitiveTriangles})
	g.layers[0].draw.matrix[0] = mdx.ClassicMatrix48{0: 2}
	g.layers[1].draw.matrix[0] = mdx.ClassicMatrix48{0: 7}
	g.layers[1].draw.packed = 0xaa123456
	f := &classicFrame{q20: []modelRecord20{{words: [5]uint32{0, 3}, geo: g}}}
	draws := nativeExecutables(f)
	if len(draws) != 4 || draws[0].primitive.first != 0 || draws[1].primitive.first != 0 || draws[2].primitive.first != 3 || draws[1].layer.matrix != g.layers[0].draw.matrix || draws[1].layer.packed != 0xaaffffff {
		t.Fatal("共享分支原primitive→layer/TXAN首层/Modulate白色错误", draws)
	}
	g.layers[1].visibility = 128
	draws = nativeExecutables(f)
	if draws[0].primitive.first != 0 || draws[1].primitive.first != 3 || draws[2].layer.matrix != g.layers[1].draw.matrix || draws[2].layer.packed != 0xaa123456 {
		t.Fatal("非共享分支必须layer→primitive且保本层matrix/color")
	}
	encoded := modelRecord24{words: [6]uint32{1, 2, 3, 4, 5, 6}}.bytes()
	var want [24]byte
	for i := 0; i < 6; i++ {
		binary.LittleEndian.PutUint32(want[i*4:], uint32(i+1))
	}
	if !bytes.Equal(encoded[:], want[:]) {
		t.Fatal("24B正文编码")
	}
}

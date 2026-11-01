package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"reflect"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR86kPRE2Float64MathAndGeometry(t *testing.T) {
	t.Run("深度与距离", func(t *testing.T) {
		if got := pre2DepthValue(matrixIdentity48(), [3]float32{1, 2, 3}); got != 3 {
			t.Fatalf("普通深度不同：%v", got)
		}
		if got := pre2Distance([3]float32{1, 2, 3}, [3]float32{-2, 6, 3}); got != 25 {
			t.Fatalf("共同队列距离不同：%v", got)
		}
		m := mdx.ClassicMatrix48{2: 1, 5: 1, 8: 1}
		got := pre2DepthValue(m, [3]float32{-0x1p100, 0x1p40, 0x1p100})
		if math.Float32bits(got) != 0 {
			t.Fatalf("float64 极端相消结果不同：%08x", math.Float32bits(got))
		}
	})

	t.Run("角点落存", func(t *testing.T) {
		center := [3]float32{16777216, 16777216, 16777216}
		got := pre2XYCorner(center, [3]float32{-1, -1, -1}, [3]float32{1, 1, 1}, 1, 1, 1)
		if got != ([3]float32{16777215, 16777216, 16777215}) {
			t.Fatalf("XY 角点中间落存不同：%v", got)
		}
		next := math.Float32frombits(0x3f800001)
		got = pre2XYCorner([3]float32{}, [3]float32{0, 0, next}, [3]float32{0, 0, -1}, next, 1, 1)
		if math.Float32bits(got[2]) != 0x34000000 {
			t.Fatalf("Z 基向量未按原位置落存：%08x", math.Float32bits(got[2]))
		}
	})

	t.Run("归一化阈值", func(t *testing.T) {
		if got := pre2Normalize([3]float32{3, 4, 0}, [3]int{0, 2, 1}); got != ([3]float32{0.6, 0.8, 0}) {
			t.Fatalf("普通向量归一化不同：%v", got)
		}
		d, e := r13RawEmitter()
		e.RuntimeFlags = 4 | 0x400
		for _, tc := range []struct {
			name string
			bits uint32
			want [3]float32
		}{
			{"低于阈值", 0x39ffffff, [3]float32{10.0009765625, 20.0009765625, 30}},
			{"等于阈值", 0x3a000000, [3]float32{12, 22, 30}},
			{"高于阈值", 0x3a000001, [3]float32{12, 22, 30}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				e.Live[0].Particle.Velocity = [3]float32{math.Float32frombits(tc.bits), 0, 0}
				vertices, _, err := pre2QuadGeometry(d, e, matrixIdentity48())
				if err != nil || len(vertices) != 4 || vertices[0].Position != tc.want {
					t.Fatalf("阈值分支或角点不同：%v %v", vertices, err)
				}
			})
		}
	})

	t.Run("零与非有限", func(t *testing.T) {
		zero := [3]float32{0, math.Float32frombits(0x80000000), 0}
		for i, v := range pre2Normalize(zero, [3]int{0, 2, 1}) {
			if math.Float32bits(v) != 0xffc00000 {
				t.Fatalf("零向量分量%d不同：%08x", i, math.Float32bits(v))
			}
		}
		inf := float32(math.Inf(1))
		if got := pre2Distance([3]float32{inf, 0, 0}, [3]float32{}); !math.IsInf(float64(got), 1) {
			t.Fatalf("无限距离类别不同：%v", got)
		}
		if got := pre2DepthValue(matrixIdentity48(), [3]float32{float32(math.NaN()), 0, 0}); !math.IsNaN(float64(got)) {
			t.Fatalf("非有限深度类别不同：%v", got)
		}
		normal := pre2Normalize([3]float32{inf, 2, 0}, [3]int{0, 2, 1})
		if !math.IsNaN(float64(normal[0])) || normal[1] != 0 || normal[2] != 0 {
			t.Fatalf("非有限归一化类别不同：%v", normal)
		}
		corner := pre2XYCorner([3]float32{inf, 2, 3}, [3]float32{-inf, 0, 0}, [3]float32{}, 1, 1, 1)
		if !math.IsNaN(float64(corner[0])) || corner[1] != 2 || corner[2] != 3 {
			t.Fatalf("非有限角点类别不同：%v", corner)
		}
	})

	t.Run("排序及完整几何", func(t *testing.T) {
		live := make([]mdx.PRE2LiveParticle, 5)
		for i, z := range []float32{2, 5, 5, 1, 3} {
			live[i].Particle.Position[2] = z
		}
		if got := pre2ParticleOrder(live, matrixIdentity48(), true); !reflect.DeepEqual(got, []int{2, 1, 4, 0, 3}) {
			t.Fatalf("相等深度的堆顺序不同：%v", got)
		}
		if got := pre2ParticleOrder(live, matrixIdentity48(), false); !reflect.DeepEqual(got, []int{0, 1, 2, 3, 4}) {
			t.Fatalf("未排序的粒子顺序不同：%v", got)
		}
		d, e := r13RawEmitter()
		e.Live = append(e.Live, e.Live[0])
		before := append([]mdx.PRE2LiveParticle(nil), e.Live...)
		vertices, indices, err := pre2QuadGeometry(d, e, matrixIdentity48())
		wantIndices := []uint32{0, 1, 2, 3, 2, 1, 4, 5, 6, 7, 6, 5, 8, 9, 10, 11, 10, 9, 12, 13, 14, 15, 14, 13}
		if err != nil || len(vertices) != 16 || !reflect.DeepEqual(indices, wantIndices) || !reflect.DeepEqual(e.Live, before) {
			t.Fatalf("头尾数量、索引或输入不同：顶点%d 索引%v 错误%v", len(vertices), indices, err)
		}
		wantUV := [4][2]float32{{0, 0}, {0, 1}, {1, 0}, {1, 1}}
		for i, vertex := range vertices {
			if vertex.UV0 != wantUV[i%4] {
				t.Fatalf("第%d个顶点的图集坐标不同：%v", i, vertex.UV0)
			}
		}
	})
}

// 按优化前逐词顺序独立构造摘要正文，不调用产品摘要写入器。
func r86kOldPRE2DrawDigest(d *pre2Draw) AssetKey {
	var data bytes.Buffer
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		data.Write(b[:])
	}
	writeU64 := func(v uint64) {
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], v)
		data.Write(b[:])
	}
	writeBytes := func(v []byte) {
		writeU64(uint64(len(v)))
		data.Write(v)
	}
	writeFloat := func(v float32) { writeU32(math.Float32bits(v)) }

	data.WriteString("v3/pre2-draw/v1\x00")
	e := d.emitter
	writeBytes(e.DefinitionKey[:])
	if e.NodeDomain != mdx.ClassicNodeLegacy {
		writeBytes([]byte("node-arithmetic/1"))
		writeU32(uint32(e.NodeDomain))
	}
	if e.VisibilityDomain != mdx.PRE2VisibilityLegacy {
		writeBytes([]byte("pre2-visibility/1\x00"))
		writeU32(uint32(e.VisibilityDomain))
	}
	writeU64(e.ModelInstanceID)
	writeU64(e.EmitterInstanceID)
	writeU64(e.Generation)
	writeU32(e.SourceOrdinal)
	writeU32(e.RuntimeFlags)
	if e.Retired {
		writeU32(1)
	} else {
		writeU32(0)
	}
	for _, v := range e.NodeWorld {
		writeFloat(v)
	}
	for _, v := range e.SortCenter {
		writeFloat(v)
	}
	writeBytes(d.source.asset.Key[:])
	writeBytes(d.source.asset.SourceKey[:])
	writeBytes(d.source.asset.RuntimeSourceKey[:])
	writeBytes(d.binding.Texture[:])
	writeBytes(d.binding.SourceKey[:])
	writeU32(d.binding.TextureID)
	writeU32(d.binding.NativeSamplerFlags)
	writeU64(24)
	for _, v := range d.descriptor {
		writeU32(v)
	}
	writeU64(uint64(len(e.Live)))
	for _, live := range e.Live {
		writeU32(live.PoolSlot)
		for _, v := range live.Particle.Position {
			writeFloat(v)
		}
		writeU32(live.Particle.Stage)
		for _, v := range live.Particle.Velocity {
			writeFloat(v)
		}
		writeFloat(live.Particle.Age)
	}
	writeU64(uint64(len(d.vertices)))
	for _, vertex := range d.vertices {
		for _, v := range vertex.Position {
			writeFloat(v)
		}
		for _, v := range vertex.Normal {
			writeFloat(v)
		}
		for _, v := range vertex.UV0 {
			writeFloat(v)
		}
		for _, v := range vertex.Color {
			writeFloat(v)
		}
	}
	writeU64(uint64(len(d.indices)))
	for _, v := range d.indices {
		writeU32(v)
	}
	return AssetKey(sha256.Sum256(data.Bytes()))
}

func TestR86kPRE2DrawDigestOldSequence(t *testing.T) {
	values := []float32{0, math.Float32frombits(0x80000000), math.Float32frombits(0x7f800000), math.Float32frombits(0xff800000), math.Float32frombits(0x7fc12345), -2.5, 3.25}
	for _, tc := range []struct {
		name       string
		node       mdx.ClassicNodeDomain
		visibility mdx.PRE2VisibilityDomain
		particles  int
		vertices   int
		indices    int
	}{
		{"旧域空段", mdx.ClassicNodeLegacy, mdx.PRE2VisibilityLegacy, 0, 0, 0},
		{"游戏域空段", mdx.ClassicNodeGameArithmetic, mdx.PRE2VisibilityGame, 0, 0, 0},
		{"单记录", mdx.ClassicNodeLegacy, mdx.PRE2VisibilityGame, 1, 1, 1},
		{"索引十一项", mdx.ClassicNodeGameArithmetic, mdx.PRE2VisibilityLegacy, 2, 3, 11},
		{"索引十二项", mdx.ClassicNodeLegacy, mdx.PRE2VisibilityLegacy, 2, 2, 12},
		{"索引十三项", mdx.ClassicNodeGameArithmetic, mdx.PRE2VisibilityGame, 3, 1, 13},
		{"索引多块", mdx.ClassicNodeGameArithmetic, mdx.PRE2VisibilityGame, 4, 5, 25},
	} {
		t.Run(tc.name, func(t *testing.T) {
			draw := &pre2Draw{
				source:     &modelSourceGPU{asset: ModelAsset{Key: AssetKey{1, 2}, SourceKey: LogicalSourceKey{3, 4}, RuntimeSourceKey: LogicalSourceKey{5, 6}}},
				binding:    ModelTextureBinding{Texture: AssetKey{7, 8}, SourceKey: LogicalSourceKey{9, 10}, TextureID: 11, NativeSamplerFlags: 12},
				descriptor: nativeDescriptor{13, 14, 15, 16, 17, 18},
				emitter: mdx.PRE2EmitterSnapshot{
					DefinitionKey: mdx.ClassicDefinitionKey{19, 20}, ModelInstanceID: 21, EmitterInstanceID: 22, Generation: 23,
					SourceOrdinal: 24, RuntimeFlags: 25, Retired: tc.particles%2 != 0, NodeDomain: tc.node, VisibilityDomain: tc.visibility,
					NodeWorld: mdx.ClassicMatrix48{0: values[1], 4: values[2], 8: values[4], 9: -7}, SortCenter: [3]float32{values[3], values[4], values[5]},
				},
			}
			draw.emitter.Live = make([]mdx.PRE2LiveParticle, tc.particles)
			for i := range draw.emitter.Live {
				draw.emitter.Live[i] = mdx.PRE2LiveParticle{PoolSlot: uint32(100 + i), Particle: mdx.PRE2Particle{
					Position: [3]float32{values[i%len(values)], values[(i+1)%len(values)], values[(i+2)%len(values)]}, Stage: uint32(200 + i),
					Velocity: [3]float32{values[(i+3)%len(values)], values[(i+4)%len(values)], values[(i+5)%len(values)]}, Age: values[(i+6)%len(values)],
				}}
			}
			draw.vertices = make([]rendering.Vertex, tc.vertices)
			for i := range draw.vertices {
				draw.vertices[i].Position = [3]float32{values[i%len(values)], values[(i+1)%len(values)], values[(i+2)%len(values)]}
				draw.vertices[i].Normal = [3]float32{values[(i+3)%len(values)], values[(i+4)%len(values)], values[(i+5)%len(values)]}
				draw.vertices[i].UV0 = [2]float32{values[(i+6)%len(values)], values[i%len(values)]}
				draw.vertices[i].Color = [4]float32{values[(i+1)%len(values)], values[(i+2)%len(values)], values[(i+3)%len(values)], values[(i+4)%len(values)]}
			}
			draw.indices = make([]uint32, tc.indices)
			for i := range draw.indices {
				draw.indices[i] = uint32(0x12340000 + i)
			}
			want := r86kOldPRE2DrawDigest(draw)
			if got := pre2DrawHash(draw); got != want {
				t.Fatalf("批量摘要与旧序列不同：got=%x want=%x", got, want)
			}
		})
	}
}

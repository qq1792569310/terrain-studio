package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"reflect"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 相邻triangle列表原会合并；第二组用三顶点strip，精确展开仍[0,2,3]，保两draw／两组／三层。
// Game共享层最终沿第一层AC00矩阵，不能按原层矩阵打包。
const r115PackSource = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, NonLooping, } }
Textures 1 { Bitmap { Image "a.blp", } }
TextureAnims 2 {
 TVertexAnim { Translation 2 { DontInterp, 0:{0,0,0}, 500:{0.5,0,0}, } }
 TVertexAnim { Translation 1 { DontInterp, 0:{0.25,0,0}, } }
}
Materials 1 { Material {
 Layer { FilterMode None, Unshaded, TwoSided, static TextureID 0, TVertexAnimId 0, static Alpha 1, }
 Layer { FilterMode None, Unshaded, TwoSided, static TextureID 0, TVertexAnimId 1, static Alpha 1, }
 Layer { FilterMode None, Unshaded, TwoSided, static TextureID 0, TVertexAnimId 0, static Alpha 1, }
} }
Geoset {
 Vertices 4 { {-64,-64,128}, {64,-64,128}, {64,64,128}, {-64,64,128}, }
 Normals 4 { {0,0,1}, {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 4 { {0.25,0.25}, {0.25,0.25}, {0.25,0.25}, {0.25,0.25}, }
 VertexGroup { 0,1,0,1, }
 Faces 2 6 { Triangles { {0,1,2}, } TriangleStrip { {0,2,3}, } }
 Groups 2 2 { Matrices {0}, Matrices {1}, }
 MaterialID 0, MinimumExtent {-64,-64,128}, MaximumExtent {64,64,128},
}
Bone "Root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, Translation 1 { DontInterp, 0:{0,0,0}, } }
Bone "Twin" { ObjectId 1, GeosetId Multiple, GeosetAnimId None, Translation 1 { DontInterp, 0:{0,0,0}, } }
PivotPoints 2 { {0,0,0}, {0,0,0}, }`

// 仅测试桥，共用真实冷源给CPU和GPU；独立RGBA预期不从采样结果生成。
func R115TestPackAsset(t testing.TB) ModelAsset {
	t.Helper()
	a := R37TestCompileAsset(t, r30Wire(t, r115PackSource, 800), 115, true, false, false)
	g := a.Definition.ExportGeometry()
	if len(g.Geosets) != 1 || len(g.Geosets[0].Draws) != 2 || len(g.Materials) != 1 || len(g.Materials[0].Layers) != 3 || len(g.Geosets[0].MTGC) != 2 {
		t.Fatal("R115冷源没有形成两primitive／三layer／两group", g)
	}
	return a
}

func r115MatrixBytes(m mdx.ClassicMatrix48) []byte {
	var b bytes.Buffer
	for _, v := range m {
		binary.Write(&b, binary.LittleEndian, math.Float32bits(v))
	}
	return b.Bytes()
}

func TestR115ClassicCapturePacking(t *testing.T) {
	for _, tc := range []struct {
		name    string
		objects int
		limit   uint64
		bytes   []int
	}{
		{"同GEOS六run共享", 1, 5000, []int{720}},
		{"跨原逻辑blob重写", 1, 500, []int{336, 336, 336}},
		{"同源不同对象不共享", 2, 5000, []int{1440}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := R115TestPackAsset(t)
			owner := &limitedModelResources{fakeResources: newFakeResources(), limit: tc.limit}
			r := newRenderer(owner, 115)
			r.camera = owner.ref()
			if err := r.SetView(testView()); err != nil {
				t.Fatal(err)
			}
			scene := testScene(9)
			scene.Models = []ModelAsset{a}
			scene.Objects = nil
			assets := map[ObjectID]ModelAsset{}
			times := map[ObjectID]mdx.ClassicTime{}
			for i := 0; i < tc.objects; i++ {
				id := ObjectID{uint32(i + 1), 1}
				world := identity()
				world[12] = float32(i * 160)
				scene.Objects = append(scene.Objects, Object{ID: id, Asset: a.Key, ModelSourceKey: a.SourceKey, World: world, Appearance: classicFixtureAppearance()})
				assets[id], times[id] = a, mdx.ClassicTime{Sequence: 0, FrameMS: int32(i * 500), GlobalElapsedMS: 1000}
			}
			if err := r.Open(scene); err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			capture := func() rendering.SceneFramePacket {
				if err := r.PrepareModelFrame(R37TestFrozenInput(t, r, assets, times, nil)); err != nil {
					t.Fatal(err)
				}
				p, err := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64})
				if err != nil || len(p) != 1 {
					t.Fatal("R115真实Capture失败", len(p), err)
				}
				return p[0]
			}
			packet := capture()
			defer packet.Lease.Release()
			page := packet.Lease.(*modelPageLease).page
			var actual []int
			bodies := map[rendering.SceneResourceRef][]byte{}
			for _, storage := range page.storage {
				for _, upload := range packet.Uploads {
					if upload.Target.Resource == storage.ref {
						actual = append(actual, len(upload.Source))
						bodies[storage.ref] = upload.Source
						if len(upload.Source) != cap(upload.Source) || uint64(len(upload.Source)) != upload.Target.Bytes {
							t.Fatal("compact正文未精确reserve", len(upload.Source), cap(upload.Source), upload.Target)
						}
					}
				}
			}
			if !reflect.DeepEqual(actual, tc.bytes) {
				t.Fatal("原logical边界或实际共享字节不同", actual, tc.bytes)
			}
			var runs []rendering.SceneDrawRun
			keys := map[rendering.SceneResourceRef]nativeBindingKey{}
			for key, ref := range page.bindings {
				keys[ref] = key
			}
			for _, run := range packet.Passes[0].Runs {
				if _, ok := keys[run.Bindings]; ok {
					runs = append(runs, run)
				}
			}
			draws := nativeExecutables(r.modelFrame)
			if len(draws) != tc.objects*6 || len(runs) != len(draws) {
				t.Fatal("完整primitive×layer数量不同", len(draws), len(runs))
			}
			for i, draw := range draws {
				run := runs[i]
				if run.IndexCount != 3 || run.FirstIndex != uint32((i%6)/3*3) || run.InstanceCount != 1 || run.PushBytes != 96 || !run.Geometry.Valid() {
					t.Fatal("原primitive／run语法变化", i, run)
				}
				push := packet.Passes[0].Push[run.PushOffset : run.PushOffset+96]
				var words [24]uint32
				for j := range words {
					words[j] = binary.LittleEndian.Uint32(push[j*4:])
				}
				body := bodies[keys[run.Bindings].data.Resource]
				check := func(offset uint32, m mdx.ClassicMatrix48) {
					want := r115MatrixBytes(m)
					at := int(offset) * 4
					if at+48 > len(body) || !bytes.Equal(body[at:at+48], want) {
						t.Fatal("offset未指向原矩阵位型", i, offset, len(body))
					}
				}
				for j, m := range draw.geo.groups {
					check(words[0]+uint32(j*12), m)
				}
				check(words[1], draw.geo.normal)
				check(words[2], draw.layer.matrix[0])
				check(words[3], draw.layer.matrix[1])
				// 本合法源：None／Unshaded／TwoSided、两组及coord0；其余push不随打包变化。
				want := [20]uint32{draw.layer.packed, 256, draw.layer.descriptor[1], draw.layer.descriptor[2], uint32(draw.geo.state.SkinMode), 2, 0, 31 &^ draw.layer.descriptor[0], 0, 0, 4, 0, 1, 0, 0, 0, 0, 0, 0, 0}
				if !reflect.DeepEqual(words[4:], want[:]) {
					t.Fatal("非offset push变化", i, words[4:], want)
				}
				if i%2 == 1 && tc.limit == 500 {
					prev := packet.Passes[0].Push[runs[i-1].PushOffset:]
					if words[0] != binary.LittleEndian.Uint32(prev) || words[1] != binary.LittleEndian.Uint32(prev[4:]) {
						t.Fatal("同blob未复用palette／normal")
					}
				}
			}
			oldPush := append([]byte(nil), packet.Passes[0].Push...)
			oldBodies := make([][]byte, len(packet.Uploads))
			for i, u := range packet.Uploads {
				oldBodies[i] = append([]byte(nil), u.Source...)
			}
			for id, tm := range times {
				tm.FrameMS = 500 - tm.FrameMS
				times[id] = tm
			}
			fresh := capture()
			defer fresh.Lease.Release()
			if fresh.Lease.(*modelPageLease).page == page {
				t.Fatal("busy旧页被复用")
			}
			if !bytes.Equal(oldPush, packet.Passes[0].Push) {
				t.Fatal("新frame改旧push")
			}
			for i, u := range packet.Uploads {
				if !bytes.Equal(oldBodies[i], u.Source) {
					t.Fatal("新frame改旧上传", i)
				}
			}
		})
	}
}

// 独立旧逐字段字节流；不调用新的writer／矩阵／PRE2 hash实现。
func r115ReferencePRE2Hash(d *pre2Draw) AssetKey {
	var b bytes.Buffer
	u32 := func(v uint32) { binary.Write(&b, binary.LittleEndian, v) }
	u64 := func(v uint64) { binary.Write(&b, binary.LittleEndian, v) }
	blob := func(v []byte) { u64(uint64(len(v))); b.Write(v) }
	f32 := func(v float32) { u32(math.Float32bits(v)) }
	b.WriteString("v3/pre2-draw/v1\x00")
	e := d.emitter
	blob(e.DefinitionKey[:])
	if e.NodeDomain != mdx.ClassicNodeLegacy {
		blob([]byte("node-arithmetic/1"))
		u32(uint32(e.NodeDomain))
	}
	if e.VisibilityDomain != mdx.PRE2VisibilityLegacy {
		blob([]byte("pre2-visibility/1\x00"))
		u32(uint32(e.VisibilityDomain))
	}
	u64(e.ModelInstanceID)
	u64(e.EmitterInstanceID)
	u64(e.Generation)
	u32(e.SourceOrdinal)
	u32(e.RuntimeFlags)
	if e.Retired {
		u32(1)
	} else {
		u32(0)
	}
	for _, v := range e.NodeWorld {
		f32(v)
	}
	for _, v := range e.SortCenter {
		f32(v)
	}
	blob(d.source.asset.Key[:])
	blob(d.source.asset.SourceKey[:])
	blob(d.source.asset.RuntimeSourceKey[:])
	blob(d.binding.Texture[:])
	blob(d.binding.SourceKey[:])
	u32(d.binding.TextureID)
	u32(d.binding.NativeSamplerFlags)
	u64(24)
	for _, v := range d.descriptor {
		u32(v)
	}
	u64(uint64(len(e.Live)))
	for _, l := range e.Live {
		u32(l.PoolSlot)
		for _, v := range l.Particle.Position {
			f32(v)
		}
		u32(l.Particle.Stage)
		for _, v := range l.Particle.Velocity {
			f32(v)
		}
		f32(l.Particle.Age)
	}
	u64(uint64(len(d.vertices)))
	for _, v := range d.vertices {
		for _, x := range v.Position {
			f32(x)
		}
		// 实际PRE2法线恒定；reference仍独立写完整48B，不改摘要字段位置。
		for _, x := range [3]float32{0, 0, 1} {
			f32(x)
		}
		for _, x := range v.UV0 {
			f32(x)
		}
		for _, x := range v.Color {
			f32(x)
		}
	}
	u64(uint64(len(d.indices)))
	for _, v := range d.indices {
		u32(v)
	}
	return AssetKey(sha256.Sum256(b.Bytes()))
}

func TestR115SnapshotDigestByteIdentity(t *testing.T) {
	var m mdx.ClassicMatrix48
	for i := range m {
		m[i] = math.Float32frombits(uint32(i) * 0x1020304)
	}
	m[2], m[3] = math.Float32frombits(0x80000000), math.Float32frombits(0x7fc01234)
	for _, n := range []int{0, 1, 255, 256, 257, 1025} {
		v := make([]uint32, n)
		for i := range v {
			v[i] = uint32(i) * 65537
		}
		w := newSnapshotDigest("R115独立逐字节\x00")
		w.matrix(m)
		w.tokens(v)
		var b bytes.Buffer
		b.WriteString("R115独立逐字节\x00")
		b.Write(r115MatrixBytes(m))
		binary.Write(&b, binary.LittleEndian, uint64(n))
		binary.Write(&b, binary.LittleEndian, v)
		if got, want := w.finish(), AssetKey(sha256.Sum256(b.Bytes())); got != want {
			t.Fatal("matrix／tokens原字节流变化", n, got, want)
		}
		if !bytes.Equal(appendMatrix48(nil, m), r115MatrixBytes(m)) {
			t.Fatal("普通／sky矩阵序列化变化")
		}
	}
	for _, sizes := range [][3]int{{0, 0, 0}, {64, 48, 576}, {65, 49, 577}, {129, 101, 1153}} {
		d := &pre2Draw{source: &modelSourceGPU{asset: ModelAsset{Key: AssetKey{4}, SourceKey: LogicalSourceKey{5}, RuntimeSourceKey: LogicalSourceKey{6}}}, binding: ModelTextureBinding{TextureID: 3, Texture: AssetKey{7}, SourceKey: LogicalSourceKey{8}, NativeSamplerFlags: 2}, descriptor: nativeDescriptor{1, 2, 3, 4, 5, 6}}
		d.emitter.DefinitionKey[0] = 9
		d.emitter.ModelInstanceID = 10
		d.emitter.EmitterInstanceID = 11
		d.emitter.Generation = 12
		d.emitter.NodeDomain = mdx.ClassicNodeGameArithmetic
		d.emitter.VisibilityDomain = mdx.PRE2VisibilityGame
		d.emitter.NodeWorld = m
		d.emitter.SourceOrdinal = 2
		d.emitter.RuntimeFlags = 4
		d.emitter.Retired = true
		d.emitter.Live = make([]mdx.PRE2LiveParticle, sizes[0])
		for i := range d.emitter.Live {
			l := &d.emitter.Live[i]
			l.PoolSlot = uint32(i)
			l.Particle.Position = [3]float32{m[i%12], 1, 2}
			l.Particle.Velocity = [3]float32{3, m[(i+1)%12], 4}
			l.Particle.Stage = uint32(i % 2)
			l.Particle.Age = float32(i) * .125
		}
		d.vertices = make([]pre2Vertex, sizes[1])
		for i := range d.vertices {
			v := &d.vertices[i]
			v.Position[0] = m[i%12]
			v.UV0[0] = .25
			v.Color[0] = .5
			v.Color[3] = 1
		}
		d.indices = make([]uint32, sizes[2])
		for i := range d.indices {
			d.indices[i] = uint32(uint16(i + 65530))
		}
		got, want := pre2DrawHash(d), r115ReferencePRE2Hash(d)
		if got != want {
			t.Fatal("PRE2分段批写改变旧摘要", sizes, got, want)
		}
		d.binding.NativeSamplerFlags++
		if changed := pre2DrawHash(d); changed == got || changed != r115ReferencePRE2Hash(d) {
			t.Fatal("绑定身份被省略", sizes)
		}
		if len(d.emitter.Live) > 0 {
			before := pre2DrawHash(d)
			d.emitter.Live[0].Particle.Age += .5
			if changed := pre2DrawHash(d); changed == before || changed != r115ReferencePRE2Hash(d) {
				t.Fatal("同几何的Live身份被省略", sizes)
			}
		}
	}
}

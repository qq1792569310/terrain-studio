package render

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 冻结的公开源由真实MDL编译入口装配；预期位型不从采样结果生成。
const R58TestSource = `Version { FormatVersion 800, } Sequences 1 { Anim "Stand" { Interval {0,2000}, } } Textures 1 { Bitmap { Image "r58.blp", } } ParticleEmitter2 "R58" { ObjectId 0, Unshaded, Unfogged, ModelSpace, Squirt, Blend, Head, static Speed 0, static Variation 0, static Latitude 0, static Gravity 0, LifeSpan 4, EmissionRate 2 { DontInterp, 0:0, 500:1, } static Width 0, static Length 0, Rows 1, Columns 1, TailLength 2, Time 0.5, SegmentColor { Color {1,1,1}, Color {1,1,1}, Color {1,1,1}, } Alpha {255,255,255}, ParticleScaling {0.5,0.5,0.5}, LifeSpanUVAnim {0,0,1}, DecayUVAnim {0,0,1}, TailUVAnim {0,0,1}, TailDecayUVAnim {0,0,1}, TextureID 0, PriorityPlane 0, ReplaceableId 0, } PivotPoints 1 { {0,0,0}, }`

// CPU与GPU复用真实资源入口；不公开产品写粒子或节点的能力。
func R58TestCompileDrawAsset(t testing.TB, source string) ModelAsset {
	t.Helper()
	body := r30Wire(t, source, 800)
	asset := R37TestCompileAsset(t, body, 158, false, true, false)
	asset.VisibilityDomain = mdx.PRE2VisibilityGame
	asset.SourceKey = GamePRE2VisibilitySourceKey(asset.SourceKey)
	return asset
}

func r58View(pointCase bool) ViewState {
	v := testView()
	v.Revision, v.Width, v.Height = 2, 512, 512
	v.Projection = [16]float32{0: math.Float32frombits(0x406ed9ec), 5: math.Float32frombits(0xc06ed9ec), 10: math.Float32frombits(0xbf808081), 11: -1, 14: math.Float32frombits(0xc0808081)}
	if pointCase {
		v.View = [16]float32{0: 1, 5: 1, 10: -1, 14: -64, 15: 1}
		v.NativeCamera = mdx.ClassicCamera{Present: true, Eye: [3]float32{0, -64, 0}, Target: [3]float32{}, Direction: [3]float32{0, 1, 0}}
	} else {
		q := math.Float32frombits(0x3f3504f3)
		v.View = [16]float32{0: 1, 5: q, 6: q, 9: q, 10: -q, 13: -23726570, 14: 23726478, 15: 1}
		v.NativeCamera = mdx.ClassicCamera{Present: true, Eye: [3]float32{0, 33554372, 64}, Target: [3]float32{0, 33554436, 0}, Direction: [3]float32{0, q, -q}}
	}
	return v
}

func r58Fixture(t testing.TB, pointCase bool) (*Renderer, *fakeResources, *R41VisibilityRuntime, ViewState) {
	t.Helper()
	source := R58TestSource
	world := identity()
	if pointCase {
		source = strings.Replace(source, "static Gravity 0", "static Gravity -8.000000953674316", 1)
		source = strings.Replace(source, "ParticleScaling {0.5,0.5,0.5}", "ParticleScaling {3.552713678800501e-15,3.552713678800501e-15,3.552713678800501e-15}", 1)
		world[5], world[13] = math.Float32frombits(0x3f800002), math.Float32frombits(0xbf800002)
	} else {
		world[14] = 33554436
	}
	asset := R58TestCompileDrawAsset(t, source)
	scene := r30Scene(asset)
	scene.Objects[0].World = world
	r, resources := r13Open(t, scene)
	view := r58View(pointCase)
	if err := r.SetView(view); err != nil {
		t.Fatal("R58合法公开相机未接纳", err)
	}
	R29TestObserveUVBindings(r)
	rt := R41TestNewRuntime(t, scene.DocID, []ModelAsset{asset}, []R41VisibilityObject{{ID: "R58", Slot: 1, ModelInstanceID: 101, World: world}})
	R55TestWarmMotion(t, rt, r, false)
	return r, resources, rt, view
}

func r58Packet(t testing.TB, r *Renderer, rt *R41VisibilityRuntime) (rendering.SceneFramePacket, R41VisibilityPacketFact) {
	t.Helper()
	if err := r.PrepareModelFrame(r56StepInput(t, r, rt)); err != nil {
		t.Fatal("R58实际粒子快照未进入renderer", err)
	}
	packet := r13Freeze(t, r)
	fact, err := R41TestInspectPacket(r, packet, rt)
	if err != nil || len(fact.Draws) != 1 || len(fact.Sorted) != 1 || fact.Queue20 != 0 || fact.Sorted[0].ID != "R58" || fact.Sorted[0].Words[0] != 2 {
		t.Fatal("R58实际PRE2目录或队列不同", err, fact)
	}
	d := fact.Draws[0]
	if d.Model != 101 || d.Source != rt.assets[101].SourceKey || d.Emitter.DefinitionKey != rt.assets[101].PRE2.Info().Key || d.Emitter.Generation != 1 || d.Emitter.SourceOrdinal != 0 || d.Emitter.NodeDomain != mdx.ClassicNodeGameArithmetic || d.Domain != mdx.PRE2VisibilityGame || d.Emitter.RuntimeFlags&^uint32(0x80) != 0xa46 || len(d.Emitter.Live) != 1 || d.Emitter.Live[0].PoolSlot != 3 || len(d.Vertices) != 4 || !reflect.DeepEqual(d.Indices, []uint32{0, 1, 2, 3, 2, 1}) || d.Descriptor != ([6]uint32{11, 1, 0, 1, 0, 2}) || d.Binding.Texture != (AssetKey{2}) || d.Run == nil || d.Run.IndexCount != 6 || !d.Geometry.Valid() || !d.Image.Valid() || len(d.Push) != 96 || fact.PRE2Stats.LiveParticles != 1 || fact.PRE2Stats.Vertices != 4 || fact.PRE2Stats.Indices != 6 {
		t.Fatal("R58实际particle/来源/quad/run不同", d, fact.PRE2Stats)
	}
	if binary.LittleEndian.Uint32(d.Push[64:]) != 4 || binary.LittleEndian.Uint32(d.Push[68:]) != 20 {
		t.Fatal("R58 alpha阈值或pipeline不同", d.Push)
	}
	for i, value := range r.view.Projection {
		if binary.LittleEndian.Uint32(d.Push[i*4:]) != math.Float32bits(value) {
			t.Fatal("R58 packet未上传同视图投影", i)
		}
	}
	return packet, fact
}

func r58Quad(t testing.TB, d R41VisibilityDrawFact, words [4][3]uint32) {
	t.Helper()
	uv := [4][2]float32{{0, 0}, {0, 1}, {1, 0}, {1, 1}}
	for i, vertex := range d.Vertices {
		for j, value := range vertex.Position {
			if math.Float32bits(value) != words[i][j] {
				t.Fatalf("R58独立quad顶点%d/%d got=%08x want=%08x", i, j, math.Float32bits(value), words[i][j])
			}
		}
		if [2]float32(vertex.UV0) != uv[i] || [3]float32(vertex.Normal) != ([3]float32{0, 0, 1}) || [4]float32(vertex.Color) != ([4]float32{1, 1, 1, 1}) {
			t.Fatal("R58完整UV/normal/颜色不同", i, vertex)
		}
	}
}

func TestR58PRE2DrawConsumersAndOldFlight(t *testing.T) {
	t.Run("model_space_head_and_camera_old_flight", func(t *testing.T) {
		r, resources, rt, view := r58Fixture(t, false)
		old, fact := r58Packet(t, r, rt)
		d := fact.Draws[0]
		p := d.Emitter.Live[0].Particle
		if d.Emitter.RuntimeFlags != 0xa46 || p.Position != ([3]float32{}) || p.Velocity != ([3]float32{}) || p.Stage != 0 || math.Float32bits(p.Age) != 0x3f000000 || d.Emitter.NodeWorld[10] != 33554436 || fact.Sorted[0].Words != ([6]uint32{2, 0, 0x46000000, 1, 0, 0}) {
			t.Fatal("R58 P0真实出生或组合前态不同", p, d.Emitter.NodeWorld, fact.Sorted)
		}
		r58Quad(t, d, [4][3]uint32{{0xbf000000, 0xbfc00000, 0xc2b40000}, {0xbf000000, 0xc0200000, 0xc2b40000}, {0x3f000000, 0xbfc00000, 0xc2b40000}, {0x3f000000, 0xc0200000, 0xc2b40000}})
		oldPush := append([]byte(nil), old.Passes[0].Push...)
		oldVertices := append([]rendering.Vertex(nil), resources.geometry[d.Geometry].vertices...)
		oldIndices := append([]uint32(nil), resources.geometry[d.Geometry].indices...)
		view.Revision++
		view.View[12] = -1
		view.NativeCamera.Eye[0], view.NativeCamera.Target[0] = 1, 1
		if err := r.SetView(view); err != nil {
			t.Fatal(err)
		}
		r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 501, GlobalElapsedMS: 501}, 0, true)
		next, nextFact := r58Packet(t, r, rt)
		if nextFact.Draws[0].Emitter.RuntimeFlags != 0xac6 {
			t.Fatal("R58零delta发布未保真实80标志", nextFact.Draws[0].Emitter.RuntimeFlags)
		}
		r58Quad(t, nextFact.Draws[0], [4][3]uint32{{0xbfc00000, 0xbfc00000, 0xc2b40000}, {0xbfc00000, 0xc0200000, 0xc2b40000}, {0xbf000000, 0xbfc00000, 0xc2b40000}, {0xbf000000, 0xc0200000, 0xc2b40000}})
		if !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldVertices, resources.geometry[d.Geometry].vertices) || !reflect.DeepEqual(oldIndices, resources.geometry[d.Geometry].indices) || fact.PRE2SampleHash == nextFact.PRE2SampleHash {
			t.Fatal("R58新相机帧覆盖旧flight或未重建真实几何")
		}
		if _, retired := resources.retired[d.Geometry]; retired {
			t.Fatal("R58旧flight未完成即退休")
		}
		r56Finish(t, r, old, fact)
		r56Finish(t, r, next, nextFact)
	})
	t.Run("nonzero_point_birth_to_quad", func(t *testing.T) {
		r, _, rt, _ := r58Fixture(t, true)
		packet, fact := r58Packet(t, r, rt)
		d := fact.Draws[0]
		p := d.Emitter.Live[0].Particle
		if d.Emitter.RuntimeFlags != 0xa46 || p.Position[0] != 0 || p.Position[1] != 0 || math.Float32bits(p.Position[2]) != 0x3f800001 || math.Float32bits(p.Velocity[2]) != 0x40800001 || math.Float32bits(p.Age) != 0x3f000000 || p.Stage != 0 || math.Float32bits(d.Emitter.NodeWorld[8]) != 0x3f800001 || math.Float32bits(d.Emitter.NodeWorld[11]) != 0xbf800002 {
			t.Fatal("R58非零点的真实出生/四分之一转角前态不同", p, d.Emitter.NodeWorld)
		}
		r58Quad(t, d, [4][3]uint32{{0xa7800000, 0x27800000, 0xc2800000}, {0xa7800000, 0xa7800000, 0xc2800000}, {0x27800000, 0x27800000, 0xc2800000}, {0x27800000, 0xa7800000, 0xc2800000}})
		r56Finish(t, r, packet, fact)
	})
}

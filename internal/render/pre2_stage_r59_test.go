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

// 独立冻结源经现有公开MDL编译，不从渲染结果生成预期。
const R59TestGPUSource = `Version { FormatVersion 800, } Sequences 1 { Anim "Stand" { Interval {0,2000}, } } Textures 1 { Bitmap { Image "r59.blp", } } ParticleEmitter2 "R59" { ObjectId 0, Unshaded, Unfogged, ModelSpace, Squirt, Blend, Head, static Speed 0, static Variation 0, static Latitude 0, static Gravity 0, LifeSpan 4, EmissionRate 2 { DontInterp, 0:0, 500:1, } static Width 0, static Length 0, Rows 2, Columns 2, TailLength 2, Time 0.5, SegmentColor { Color {1,1,1}, Color {1,1,1}, Color {1,1,1}, } Alpha {255,255,255}, ParticleScaling {4,4,4}, LifeSpanUVAnim {0,1,200}, DecayUVAnim {0,1,1}, TailUVAnim {0,1,200}, TailDecayUVAnim {0,1,1}, TextureID 0, PriorityPlane 0, ReplaceableId 0, } PivotPoints 1 { {0,0,0}, }`

// 公开signed差与动画采样分域；负delta进入发布后由现有step夹0出生。
func R59TestWarmZero(t testing.TB, rt *R41VisibilityRuntime, r *Renderer) {
	t.Helper()
	r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 0}, 0, false)
	r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 1, GlobalElapsedMS: 1}, .001, true)
	R55TestGlobalStep(t, rt, .001)
	delta := mdx.PRE2PublishDelta(0, 1, false, false)
	if math.Float32bits(delta) != 0xba83126f {
		t.Fatal("R59受控signed差不同", delta)
	}
	r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 501, GlobalElapsedMS: 501}, delta, true)
}

func r59CPUSource() string {
	source := strings.Replace(R59TestGPUSource, "Blend, Head,", "Blend, Both,", 1)
	source = strings.Replace(source, "LifeSpan 4,", "LifeSpan 4.6254,", 1)
	source = strings.Replace(source, "ParticleScaling {4,4,4}", "ParticleScaling {4,36,36}", 1)
	source = strings.Replace(source, "Color {1,1,1}, Color {1,1,1}, Color {1,1,1}", "Color {1,1,1}, Color {1,1,.503}, Color {1,1,.503}", 1)
	return source
}

func r59Fixture(t testing.TB) (*Renderer, *fakeResources, *R41VisibilityRuntime) {
	t.Helper()
	asset := R58TestCompileDrawAsset(t, r59CPUSource())
	stages := asset.PRE2.PRE2Emitters()
	if len(stages) != 1 || stages[0].Stages[0].Words[9] != 0x3edd62e2 || stages[0].Stages[0].Words[11] != 0x40140347 || stages[0].Stages[0].Words[12] != 0xffffffff || stages[0].Stages[0].Words[13] != 0xff80ffff || stages[0].Stages[0].Words[8] != 0x42000000 || stages[0].Stages[0].Words[20] != 0x43480000 {
		t.Fatal("R59实际源未生成约定stage前置", stages)
	}
	scene := r30Scene(asset)
	r, resources := r13Open(t, scene)
	R29TestObserveUVBindings(r)
	rt := R41TestNewRuntime(t, scene.DocID, []ModelAsset{asset}, []R41VisibilityObject{{ID: "R59", Slot: 1, ModelInstanceID: 101, World: scene.Objects[0].World}})
	R59TestWarmZero(t, rt, r)
	if rt.particles.StepSerial != 1 || rt.particles.System.Cost().AllocatedParticles != 8 || rt.particles.System.Cost().LiveParticles != 1 {
		t.Fatal("R59真实出生池容量或step不同", rt.particles.System.Cost(), rt.particles.StepSerial)
	}
	return r, resources, rt
}

func r59Packet(t testing.TB, r *Renderer, rt *R41VisibilityRuntime) (rendering.SceneFramePacket, R41VisibilityPacketFact) {
	t.Helper()
	if err := r.PrepareModelFrame(r56StepInput(t, r, rt)); err != nil {
		t.Fatal("R59真实快照未进入renderer", err)
	}
	packet := r13Freeze(t, r)
	fact, err := R41TestInspectPacket(r, packet, rt)
	if err != nil || len(fact.Draws) != 1 || len(fact.Sorted) != 1 || fact.Queue20 != 0 || fact.Sorted[0].ID != "R59" || fact.Sorted[0].Words[0] != 2 {
		t.Fatal("R59实际目录或队列不同", err, fact)
	}
	d := fact.Draws[0]
	if d.Model != 101 || d.Source != rt.assets[101].SourceKey || d.Emitter.DefinitionKey != rt.assets[101].PRE2.Info().Key || d.Emitter.Generation != 1 || d.Emitter.SourceOrdinal != 0 || d.Emitter.NodeDomain != mdx.ClassicNodeGameArithmetic || d.Domain != mdx.PRE2VisibilityGame || d.Emitter.RuntimeFlags != 0xa4e || len(d.Emitter.Live) != 1 || d.Emitter.Live[0].PoolSlot != 4 || len(d.Vertices) != 8 || !reflect.DeepEqual(d.Indices, []uint32{0, 1, 2, 3, 2, 1, 4, 5, 6, 7, 6, 5}) || d.Descriptor != ([6]uint32{11, 1, 0, 1, 0, 2}) || d.Binding.Texture != (AssetKey{2}) || d.Run == nil || d.Run.IndexCount != 12 || !d.Geometry.Valid() || !d.Image.Valid() || len(d.Push) != 96 || fact.PRE2Stats.LiveParticles != 1 || fact.PRE2Stats.Vertices != 8 || fact.PRE2Stats.Indices != 12 {
		t.Fatal("R59实际Both/绑定/WORD/来源不同", d, fact.PRE2Stats)
	}
	if binary.LittleEndian.Uint32(d.Push[64:]) != 4 || binary.LittleEndian.Uint32(d.Push[68:]) != 20 {
		t.Fatal("R59实际材质push不同")
	}
	return packet, fact
}

func r59Quad(t testing.TB, d R41VisibilityDrawFact, scale uint32, red uint32, cell uint32) {
	t.Helper()
	neg := scale | 0x80000000
	xy := [4][2]uint32{{neg, scale}, {neg, neg}, {scale, scale}, {scale, neg}}
	uv0 := [4][2]float32{{0, 0}, {0, .5}, {.5, 0}, {.5, .5}}
	uv1 := [4][2]float32{{.5, 0}, {.5, .5}, {1, 0}, {1, .5}}
	wantUV := uv0
	if cell == 1 {
		wantUV = uv1
	} else if cell != 0 {
		t.Fatal("R59固定cell越界", cell)
	}
	for i, v := range d.Vertices {
		if i < 4 {
			if math.Float32bits(v.Position[0]) != xy[i][0] || math.Float32bits(v.Position[1]) != xy[i][1] || math.Float32bits(v.Position[2]) != 0xc47a0000 {
				t.Fatal("R59 Head角点与独立scale不同", i, v.Position)
			}
		} else if v.Position[0] != 0 || v.Position[1] != 0 || math.Float32bits(v.Position[2]) != 0xc47a0000 {
			t.Fatal("R59零速Tail没有退化到真实中心", i, v.Position)
		}
		if [2]float32(v.UV0) != wantUV[i%4] || [3]float32(v.Normal) != ([3]float32{0, 0, 1}) || math.Float32bits(v.Color[0]) != red || v.Color[1] != 1 || v.Color[2] != 1 || v.Color[3] != 1 {
			t.Fatal("R59真实UV/颜色/normal不同", i, v)
		}
	}
}

func TestR59PRE2StageConsumersAndOldFlight(t *testing.T) {
	t.Run("age_zero_atlas", func(t *testing.T) {
		r, _, rt := r59Fixture(t)
		packet, fact := r59Packet(t, r, rt)
		p := fact.Draws[0].Emitter.Live[0].Particle
		if p.Position != ([3]float32{}) || p.Velocity != ([3]float32{}) || p.Stage != 0 || math.Float32bits(p.Age) != 0 || fact.Identity.SampleSerial == 0 {
			t.Fatal("R59真实Age0粒子不同", p, fact.Identity)
		}
		r59Quad(t, fact.Draws[0], 0x40851eb8, 0x3f7eff00, 0)
		r56Finish(t, r, packet, fact)
	})
	t.Run("age_one_color_scale_and_old_flight", func(t *testing.T) {
		r, resources, rt := r59Fixture(t)
		old, oldFact := r59Packet(t, r, rt)
		oldDraw := oldFact.Draws[0]
		r59Quad(t, oldDraw, 0x40851eb8, 0x3f7eff00, 0)
		oldVertices := append([]rendering.Vertex(nil), resources.geometry[oldDraw.Geometry].vertices...)
		oldIndices := append([]uint32(nil), resources.geometry[oldDraw.Geometry].indices...)
		oldPush := append([]byte(nil), old.Passes[0].Push...)
		R55TestGlobalStep(t, rt, .5)
		r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 1001, GlobalElapsedMS: 1001}, .5, true)
		R55TestGlobalStep(t, rt, .5)
		r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 1501, GlobalElapsedMS: 1501}, .5, true)
		if rt.particles.StepSerial != 3 {
			t.Fatal("R59实际StepSerial不同", rt.particles.StepSerial)
		}
		next, nextFact := r59Packet(t, r, rt)
		p := nextFact.Draws[0].Emitter.Live[0].Particle
		if math.Float32bits(p.Age) != 0x3f800000 || p.Stage != 0 {
			t.Fatal("R59真实Age1/Stage不同", p)
		}
		r59Quad(t, nextFact.Draws[0], 0x418eddbf, 0x3f48c8ca, 1)
		if !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldVertices, resources.geometry[oldDraw.Geometry].vertices) || !reflect.DeepEqual(oldIndices, resources.geometry[oldDraw.Geometry].indices) || oldFact.PRE2SampleHash == nextFact.PRE2SampleHash {
			t.Fatal("R59 Age1重写旧flight或丢失新几何")
		}
		if _, retired := resources.retired[oldDraw.Geometry]; retired {
			t.Fatal("R59旧flight未完成即退休")
		}
		r56Finish(t, r, old, oldFact)
		r56Finish(t, r, next, nextFact)
	})
}

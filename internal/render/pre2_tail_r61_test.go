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

// 公开源继承现有真实出生链；几何预期由原调用体事前推导。
var R61TestGPUSource = strings.NewReplacer(
	"Blend, Head,", "Blend, Tail,",
	"static Speed 0,", "static Speed 1,",
	"LifeSpan 4,", "LifeSpan 1,",
	"Rows 2, Columns 2, TailLength 2,", "Rows 1, Columns 1, TailLength 1,",
	"ParticleScaling {4,4,4},", "ParticleScaling {16777216,16777216,16777216},",
	"LifeSpanUVAnim {0,1,200}, DecayUVAnim {0,1,1}, TailUVAnim {0,1,200}, TailDecayUVAnim {0,1,1},", "LifeSpanUVAnim {0,0,1}, DecayUVAnim {0,0,1}, TailUVAnim {0,0,1}, TailDecayUVAnim {0,0,1},",
).Replace(R59TestGPUSource)

// 同一个公开对象World交给scene和真实runtime，不手填内部节点矩阵。
func R61TestHostWorld() [16]float32 {
	a, b := math.Float32frombits(0x3f800002), math.Float32frombits(0x39800001)
	return [16]float32{0, 0, 1, 0, -a, -b, 0, 0, b, -a, 0, 0, 4096, -16777215, 0, 1}
}

func r61Words(t testing.TB, got [4][3]float32, want [4][3]uint32) {
	t.Helper()
	for i := range got {
		for j := range got[i] {
			if math.Float32bits(got[i][j]) != want[i][j] {
				t.Fatalf("R61角点%d/%d got=%08x want=%08x", i, j, math.Float32bits(got[i][j]), want[i][j])
			}
		}
	}
}

func r61Packet(t testing.TB, r *Renderer, rt *R41VisibilityRuntime, flags uint32) (rendering.SceneFramePacket, R41VisibilityPacketFact) {
	t.Helper()
	if err := r.PrepareModelFrame(r56StepInput(t, r, rt)); err != nil {
		t.Fatal("R61真实快照未进入renderer", err)
	}
	packet := r13Freeze(t, r)
	fact, err := R41TestInspectPacket(r, packet, rt)
	if err != nil || len(fact.Draws) != 1 || len(fact.Sorted) != 1 || fact.Queue20 != 0 || fact.Sorted[0].ID != "R61" || fact.Sorted[0].Words != ([6]uint32{2, 0, 0x577fffff, 1, 0, 0}) {
		t.Fatal("R61实际目录或队列不同", err, fact)
	}
	d := fact.Draws[0]
	if d.Model != 101 || d.Source != rt.assets[101].SourceKey || d.Emitter.DefinitionKey != rt.assets[101].PRE2.Info().Key || d.Emitter.Generation != 1 || d.Emitter.SourceOrdinal != 0 || d.Emitter.NodeDomain != mdx.ClassicNodeGameArithmetic || d.Domain != mdx.PRE2VisibilityGame || d.Emitter.RuntimeFlags != flags || len(d.Emitter.Live) != 1 || d.Emitter.Live[0].PoolSlot != 0 || len(d.Vertices) != 4 || !reflect.DeepEqual(d.Indices, []uint32{0, 1, 2, 3, 2, 1}) || d.Descriptor != ([6]uint32{11, 1, 0, 1, 0, 2}) || d.Binding.Texture != (AssetKey{2}) || d.Run == nil || d.Run.IndexCount != 6 || !d.Geometry.Valid() || !d.Image.Valid() || len(d.Push) != 96 || fact.PRE2Stats.LiveParticles != 1 || fact.PRE2Stats.Vertices != 4 || fact.PRE2Stats.Indices != 6 {
		t.Fatal("R61实际Tail/绑定/WORD/来源不同", d, fact.PRE2Stats)
	}
	if binary.LittleEndian.Uint32(d.Push[64:]) != 4 || binary.LittleEndian.Uint32(d.Push[68:]) != 20 {
		t.Fatal("R61实际材质push不同")
	}
	for i, value := range r.view.Projection {
		if binary.LittleEndian.Uint32(d.Push[i*4:]) != math.Float32bits(value) {
			t.Fatal("R61实际投影push不同", i)
		}
	}
	return packet, fact
}

func r61Quad(t testing.TB, d R41VisibilityDrawFact, want [4][3]uint32) {
	t.Helper()
	uv := [4][2]float32{{0, 0}, {0, 1}, {1, 0}, {1, 1}}
	for i, v := range d.Vertices {
		for j, value := range v.Position {
			if math.Float32bits(value) != want[i][j] {
				t.Fatalf("R61真实角点%d/%d got=%08x want=%08x", i, j, math.Float32bits(value), want[i][j])
			}
		}
		if [2]float32(v.UV0) != uv[i] || [3]float32(v.Normal) != ([3]float32{0, 0, 1}) || [4]float32(v.Color) != ([4]float32{1, 1, 1, 1}) {
			t.Fatal("R61真实UV/normal/颜色不同", i, v)
		}
	}
}

func TestR61PRE2TailNativeAndConsumers(t *testing.T) {
	t.Run("finite_rounding_and_clamp", func(t *testing.T) {
		got := pre2TailCorners([3]float32{0, 0, -64}, [3]float32{math.Float32frombits(0x3f800001), math.Float32frombits(0x39800000), 0}, 1)
		r61Words(t, got, [4][3]uint32{{0xb97ffffe, 0x3f800000, 0xc2800000}, {0x397ffffe, 0xbf800000, 0xc2800000}, {0x3f7ff002, 0x3f800800, 0xc2800000}, {0x3f800801, 0xbf7ff000, 0xc2800000}})
		got = pre2TailCorners([3]float32{2, 3, 4}, [3]float32{0, 0, 3}, 2)
		r61Words(t, got, [4][3]uint32{{0x40000000, 0x40400000, 0x40800000}, {0x40000000, 0x40400000, 0x40800000}, {0x40000000, 0x40400000, 0x40e00000}, {0x40000000, 0x40400000, 0x40e00000}})
		got = pre2TailCorners([3]float32{}, [3]float32{math.Float32frombits(0x17800000), 0, 3}, 2)
		r61Words(t, got, [4][3]uint32{{0, 0x18000000, 0}, {0, 0x98000000, 0}, {0x17800000, 0x18000000, 0x40400000}, {0x17800000, 0x98000000, 0x40400000}})
	})
	t.Run("internal_ieee", func(t *testing.T) {
		got := pre2TailCorners([3]float32{}, [3]float32{math.Float32frombits(0x5f800000), 0, 0}, 1)
		r61Words(t, got, [4][3]uint32{{0, 0, 0}, {0, 0, 0}, {0x5f800000, 0, 0}, {0x5f800000, 0, 0}})
		for _, test := range []struct {
			delta [3]float32
			scale float32
		}{
			{[3]float32{math.Float32frombits(0xffc00001), 1, 3}, 1},
			{[3]float32{0, 0, 3}, float32(math.Inf(1))},
		} {
			q := pre2TailCorners([3]float32{2, 3, 4}, test.delta, test.scale)
			for i, p := range q {
				z := float32(4)
				if i >= 2 {
					z = 7
				}
				if !math.IsNaN(float64(p[0])) || !math.IsNaN(float64(p[1])) || p[2] != z {
					t.Fatal("R61内部IEEE类别或近远Z不同", i, p)
				}
			}
		}
	})
	t.Run("birth_to_packet_and_old_flight", func(t *testing.T) {
		asset := R58TestCompileDrawAsset(t, R61TestGPUSource)
		scene := r30Scene(asset)
		world := R61TestHostWorld()
		scene.Objects[0].World = world
		r, resources := r13Open(t, scene)
		view := r58View(true)
		if err := r.SetView(view); err != nil {
			t.Fatal("R61公开视角未接纳", err)
		}
		R29TestObserveUVBindings(r)
		rt := R41TestNewRuntime(t, scene.DocID, []ModelAsset{asset}, []R41VisibilityObject{{ID: "R61", Slot: 1, ModelInstanceID: 101, World: world}})
		R59TestWarmZero(t, rt, r)
		if rt.particles.StepSerial != 1 || rt.particles.System.Cost().AllocatedParticles != 1 || rt.particles.System.Cost().LiveParticles != 1 {
			t.Fatal("R61真实池或Step不同", rt.particles.System.Cost(), rt.particles.StepSerial)
		}
		old, oldFact := r61Packet(t, r, rt, 0xa4a)
		oldDraw := oldFact.Draws[0]
		p := oldDraw.Emitter.Live[0].Particle
		if p.Position != ([3]float32{}) || p.Velocity != ([3]float32{0, 0, 1}) || math.Float32bits(p.Age) != 0 || p.Stage != 0 {
			t.Fatal("R61真实出生前态不同", p)
		}
		r61Quad(t, oldDraw, [4][3]uint32{{0x3a000000, 0x3f800000, 0xc2800000}, {0x45ffffff, 0xcc000000, 0xc2800000}, {0x3f801000, 0x3f800000, 0xc2800000}, {0x46000400, 0xcc000000, 0xc2800000}})
		oldVertices := append([]rendering.Vertex(nil), resources.geometry[oldDraw.Geometry].vertices...)
		oldIndices := append([]uint32(nil), resources.geometry[oldDraw.Geometry].indices...)
		oldRuns := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
		oldPush := append([]byte(nil), old.Passes[0].Push...)
		view.Revision++
		view.View[12] = -1
		view.NativeCamera.Eye[0], view.NativeCamera.Target[0] = 1, 1
		if err := r.SetView(view); err != nil {
			t.Fatal("R61更新相机失败", err)
		}
		r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 501, GlobalElapsedMS: 501}, 0, true)
		if rt.particles.StepSerial != 1 {
			t.Fatal("R61零delta改变Step", rt.particles.StepSerial)
		}
		next, nextFact := r61Packet(t, r, rt, 0xaca)
		nextP := nextFact.Draws[0].Emitter.Live[0].Particle
		if nextP.Position != ([3]float32{}) || nextP.Velocity != ([3]float32{0, 0, 1}) || math.Float32bits(nextP.Age) != 0 || nextP.Stage != 0 {
			t.Fatal("R61零delta改变粒子", nextP)
		}
		r61Quad(t, nextFact.Draws[0], [4][3]uint32{{0xbf7fe000, 0x3f800000, 0xc2800000}, {0x45fff7ff, 0xcc000000, 0xc2800000}, {0x3a000000, 0x3f800000, 0xc2800000}, {0x45ffffff, 0xcc000000, 0xc2800000}})
		if !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldRuns, old.Passes[0].Runs) || !reflect.DeepEqual(oldVertices, resources.geometry[oldDraw.Geometry].vertices) || !reflect.DeepEqual(oldIndices, resources.geometry[oldDraw.Geometry].indices) || oldFact.PRE2SampleHash == nextFact.PRE2SampleHash {
			t.Fatal("R61新相机覆盖旧flight或未重建")
		}
		if _, retired := resources.retired[oldDraw.Geometry]; retired {
			t.Fatal("R61旧flight未完成即退休")
		}
		r56Finish(t, r, old, oldFact)
		r56Finish(t, r, next, nextFact)
	})
}

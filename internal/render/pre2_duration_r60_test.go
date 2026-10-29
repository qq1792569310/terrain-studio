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

// 只调整 R59 的寿命、分段点和第二段图集周期；预期独立事前确定。
var R60TestGPUSource = strings.NewReplacer(
	"LifeSpan 4,", "LifeSpan 1,",
	"Time 0.5,", "Time 0.00000004470348358154296875,",
	"LifeSpanUVAnim {0,1,200}, DecayUVAnim {0,1,1},", "LifeSpanUVAnim {0,1,200}, DecayUVAnim {0,1,200},",
).Replace(R59TestGPUSource)

// 外部 GPU 测试读取同一真实系统成本；不改变实例、步次或粒子。
func R60TestParticleCost(rt *R41VisibilityRuntime) mdx.PRE2Cost { return rt.particles.System.Cost() }

func r60Packet(t testing.TB, r *Renderer, rt *R41VisibilityRuntime) (rendering.SceneFramePacket, R41VisibilityPacketFact) {
	t.Helper()
	if err := r.PrepareModelFrame(r56StepInput(t, r, rt)); err != nil {
		t.Fatal("R60真实快照未进入renderer", err)
	}
	packet := r13Freeze(t, r)
	fact, err := R41TestInspectPacket(r, packet, rt)
	if err != nil || len(fact.Draws) != 1 || len(fact.Sorted) != 1 || fact.Queue20 != 0 || fact.Sorted[0].ID != "R60" || fact.Sorted[0].Words[0] != 2 {
		t.Fatal("R60实际目录或队列不同", err, fact)
	}
	d := fact.Draws[0]
	if d.Model != 101 || d.Source != rt.assets[101].SourceKey || d.Emitter.DefinitionKey != rt.assets[101].PRE2.Info().Key || d.Emitter.Generation != 1 || d.Emitter.SourceOrdinal != 0 || d.Emitter.NodeDomain != mdx.ClassicNodeGameArithmetic || d.Domain != mdx.PRE2VisibilityGame || d.Emitter.RuntimeFlags != 0xa46 || len(d.Emitter.Live) != 1 || d.Emitter.Live[0].PoolSlot != 0 || len(d.Vertices) != 4 || !reflect.DeepEqual(d.Indices, []uint32{0, 1, 2, 3, 2, 1}) || d.Descriptor != ([6]uint32{11, 1, 0, 1, 0, 2}) || d.Binding.Texture != (AssetKey{2}) || d.Run == nil || d.Run.IndexCount != 6 || !d.Geometry.Valid() || !d.Image.Valid() || len(d.Push) != 96 || fact.PRE2Stats.LiveParticles != 1 || fact.PRE2Stats.Vertices != 4 || fact.PRE2Stats.Indices != 6 {
		t.Fatal("R60实际Head/绑定/WORD/来源不同", d, fact.PRE2Stats)
	}
	if binary.LittleEndian.Uint32(d.Push[64:]) != 4 || binary.LittleEndian.Uint32(d.Push[68:]) != 20 {
		t.Fatal("R60实际材质push不同")
	}
	return packet, fact
}

func TestR60PRE2DurationConsumersAndOldFlight(t *testing.T) {
	source := strings.Replace(R60TestGPUSource, "ParticleScaling {4,4,4}", "ParticleScaling {4,8,8}", 1)
	asset := R58TestCompileDrawAsset(t, source)
	emitters := asset.PRE2.PRE2Emitters()
	if len(emitters) != 1 {
		t.Fatal("R60源发射器数量不同", emitters)
	}
	stages := emitters[0].Stages
	if stages[0].Words[9] != 0x4baaaaab || stages[0].Words[11] != 0x33400000 || stages[1].Words[9] != 0x3f800001 || stages[1].Words[10] != 0x33400000 || stages[1].Words[11] != 0x3f800000 || stages[1].Words[20] != 0x43480000 {
		t.Fatal("R60实际构造前态不同", stages)
	}
	scene := r30Scene(asset)
	r, resources := r13Open(t, scene)
	R29TestObserveUVBindings(r)
	rt := R41TestNewRuntime(t, scene.DocID, []ModelAsset{asset}, []R41VisibilityObject{{ID: "R60", Slot: 1, ModelInstanceID: 101, World: scene.Objects[0].World}})
	R59TestWarmZero(t, rt, r)
	if rt.particles.StepSerial != 1 || rt.particles.System.Cost().AllocatedParticles != 1 || rt.particles.System.Cost().LiveParticles != 1 {
		t.Fatal("R60实际出生池或Step不同", rt.particles.System.Cost(), rt.particles.StepSerial)
	}
	old, oldFact := r60Packet(t, r, rt)
	oldDraw := oldFact.Draws[0]
	oldParticle := oldDraw.Emitter.Live[0].Particle
	if oldParticle.Position != ([3]float32{}) || oldParticle.Velocity != ([3]float32{}) || oldParticle.Stage != 0 || math.Float32bits(oldParticle.Age) != 0 {
		t.Fatal("R60真实Age0/Stage0不同", oldParticle)
	}
	r59Quad(t, oldDraw, 0x4080a3d7, 0x3f800000, 0)
	oldVertices := append([]rendering.Vertex(nil), resources.geometry[oldDraw.Geometry].vertices...)
	oldIndices := append([]uint32(nil), resources.geometry[oldDraw.Geometry].indices...)
	oldRuns := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
	oldPush := append([]byte(nil), old.Passes[0].Push...)

	R55TestGlobalStep(t, rt, .5)
	r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: 1001, GlobalElapsedMS: 1001}, .5, true)
	if rt.particles.StepSerial != 2 {
		t.Fatal("R60实际StepSerial不同", rt.particles.StepSerial)
	}
	next, nextFact := r60Packet(t, r, rt)
	p := nextFact.Draws[0].Emitter.Live[0].Particle
	if p.Position != ([3]float32{}) || p.Velocity != ([3]float32{}) || math.Float32bits(p.Age) != 0x3f000000 || p.Stage != 1 {
		t.Fatal("R60真实Age.5/Stage1不同", p)
	}
	r59Quad(t, nextFact.Draws[0], 0x41000000, 0x3f800000, 0)
	if !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldRuns, old.Passes[0].Runs) || !reflect.DeepEqual(oldVertices, resources.geometry[oldDraw.Geometry].vertices) || !reflect.DeepEqual(oldIndices, resources.geometry[oldDraw.Geometry].indices) || oldFact.PRE2SampleHash == nextFact.PRE2SampleHash {
		t.Fatal("R60新样本覆盖旧flight正文或丢失差异")
	}
	if _, retired := resources.retired[oldDraw.Geometry]; retired {
		t.Fatal("R60旧flight未完成即退休")
	}
	r56Finish(t, r, old, oldFact)
	r56Finish(t, r, next, nextFact)
}

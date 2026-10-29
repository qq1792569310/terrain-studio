package render

import (
	"bytes"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 少量合法作者源共用旧测试模板；边界期望由下方字面位型事前固定。
func r56StepFixture(t testing.TB, life float32, track string, squirt, mixed, atlas bool) (*Renderer, *fakeResources, *R41VisibilityRuntime) {
	t.Helper()
	flags := "Unshaded, Unfogged,"
	if squirt {
		flags += " Squirt,"
	}
	emitter := r13EmitterMDL(0, flags, "Blend", 1, 0)
	emitter = strings.Replace(emitter, "LifeSpan 10,", "LifeSpan "+strconv.FormatFloat(float64(life), 'g', -1, 32)+",", 1)
	emitter = strings.Replace(emitter, "static EmissionRate 16", track, 1)
	if atlas {
		emitter = strings.Replace(emitter, "Rows 1, Columns 1", "Rows 1, Columns 2", 1)
		emitter = strings.Replace(emitter, "DecayUVAnim {0,0,1}", "DecayUVAnim {1,1,1}", 1)
	}
	source := `Version { FormatVersion 800, } Sequences 1 { Anim "Stand" { Interval {0,10000}, } } Textures 1 { Bitmap { Image "r56.blp", } }`
	if mixed {
		source += ` Materials 1 { Material { Layer { FilterMode Blend, Unshaded, static TextureID 0, static Alpha 1, } } }`
	}
	source += emitter
	if mixed {
		source += ` RibbonEmitter "R56" { ObjectId 1, static HeightAbove 0, static HeightBelow 0, static Alpha 0, static Color {1,1,1}, LifeSpan 1, EmissionRate 0, Rows 1, Columns 1, static TextureSlot 0, MaterialID 0, Gravity 0, } PivotPoints 2 { {0,0,0},{0,0,0}, }`
	} else {
		source += ` PivotPoints 1 { {0,0,0}, }`
	}
	body := r30Wire(t, source, 800)
	a := R37TestCompileAsset(t, body, 156, false, true, mixed)
	a.VisibilityDomain = mdx.PRE2VisibilityGame
	a.SourceKey = GamePRE2VisibilitySourceKey(a.SourceKey)
	s := r30Scene(a)
	r, resources := r13Open(t, s)
	R29TestObserveUVBindings(r)
	rt := R41TestNewRuntime(t, s.DocID, []ModelAsset{a}, []R41VisibilityObject{{ID: "R56", Slot: 1, ModelInstanceID: 101, World: s.Objects[0].World}})
	return r, resources, rt
}

// R41旧carrier的StepSerial固定1；这里只按真实Step和pose重封，不推进状态。
func r56StepInput(t testing.TB, r *Renderer, rt *R41VisibilityRuntime) ModelFrameInput {
	t.Helper()
	in := R41TestInput(t, rt, r)
	particles, stamp := r55BeginParticles(t, rt, r)
	rt.particles.System = particles
	var err error
	in.PRE2, err = particles.Snapshot(mdx.PRE2SnapshotInput{Stamp: stamp})
	if err != nil {
		t.Fatal(err)
	}
	in.PosePublishSerial = rt.pose
	info := in.PRE2.Info()
	if info.StepSerial != rt.particles.StepSerial || info.PosePublishSerial != rt.pose || info.SampleSerial != in.SampleSerial {
		t.Fatal("R56真实Step／pose序未进入当前粒子快照", info)
	}
	a := rt.assets[101]
	if a.Ribbon != nil && a.NodeDomain == mdx.ClassicNodeGameArithmetic {
		pub := rt.publications[101]
		if pub == nil || pub.NodePose() == nil || a.NodePose == nil || in.Ribbon == nil {
			t.Fatal("R56混合Game缺真实共同姿态")
		}
		pose, ribbon := pub.NodePose().Info(), in.Ribbon.Info()
		if !pose.Published || pose.DefinitionKey != a.NodePose.Info().Key || pose.SourceSHA != a.NodePose.Info().SourceSHA || pose.Key.DocID != in.DocID || pose.Key.ModelInstanceID != 101 || pose.Key.Generation != 1 || pose.PosePublishSerial != rt.pose || ribbon.PosePublishSerial != rt.pose || pose.SampleSerial != in.SampleSerial || ribbon.SampleSerial != in.SampleSerial {
			t.Fatal("R56混合pose／带状／粒子不是同源同事件")
		}
	}
	return in
}

func r56StepPacket(t testing.TB, r *Renderer, rt *R41VisibilityRuntime) (rendering.SceneFramePacket, R41VisibilityPacketFact) {
	t.Helper()
	if err := r.PrepareModelFrame(r56StepInput(t, r, rt)); err != nil {
		t.Fatal("R56真实快照未进入当前renderer", err)
	}
	packet := r13Freeze(t, r)
	fact, err := R41TestInspectPacket(r, packet, rt)
	if err != nil || len(fact.Draws) != 1 || fact.Draws[0].Model != 101 || fact.Draws[0].Source != rt.assets[101].SourceKey || fact.Draws[0].Emitter.SourceOrdinal != 0 || fact.Draws[0].Emitter.Generation != 1 {
		t.Fatal("R56实际packet／来源目录不符", err, fact)
	}
	rows := 0
	for _, row := range fact.Sorted {
		if row.ID == "R56" && row.Words[0] == 2 {
			rows++
		}
	}
	if rows != 1 {
		t.Fatal("R56缺实际PRE2 kind2队列行", fact.Sorted)
	}
	return packet, fact
}

func r56StepQuad(t testing.TB, fact R41VisibilityPacketFact, live bool, uv [4][2]float32) {
	t.Helper()
	draw := fact.Draws[0]
	if !live {
		if len(draw.Emitter.Live) != 0 || len(draw.Vertices) != 0 || len(draw.Indices) != 0 || draw.Run != nil || draw.Geometry.Valid() || fact.PRE2Stats.LiveParticles != 0 || fact.PRE2Stats.Draws != 0 {
			t.Fatal("R56空Live错误制造几何／run", draw, fact.PRE2Stats)
		}
		return
	}
	if len(draw.Emitter.Live) != 1 || len(draw.Vertices) != 4 || !reflect.DeepEqual(draw.Indices, []uint32{0, 1, 2, 3, 2, 1}) || draw.Run == nil || draw.Run.IndexCount != 6 || !draw.Geometry.Valid() || !draw.Image.Valid() || draw.Binding.Texture != (AssetKey{2}) || fact.PRE2Stats.LiveParticles != 1 || fact.PRE2Stats.Draws != 1 || fact.PRE2Stats.Vertices != 4 || fact.PRE2Stats.Indices != 6 {
		t.Fatal("R56实际quad／WORD／纹理run不同", draw, fact.PRE2Stats)
	}
	positions := [4][3]float32{{-1, 1, -1000}, {-1, -1, -1000}, {1, 1, -1000}, {1, -1, -1000}}
	for i, vertex := range draw.Vertices {
		if [3]float32(vertex.Position) != positions[i] || [3]float32(vertex.Normal) != ([3]float32{0, 0, 1}) || [2]float32(vertex.UV0) != uv[i] || [4]float32(vertex.Color) != ([4]float32{1, 1, 1, 1}) {
			t.Fatal("R56完整quad顶点不同", i, vertex, uv[i])
		}
	}
}

func r56PlainPose(t testing.TB, rt *R41VisibilityRuntime, r *Renderer, now, previous int32, first bool) {
	t.Helper()
	delta := mdx.PRE2PublishDelta(now, previous, first, false)
	r55PublishPlain(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: now, GlobalElapsedMS: uint32(now)}, delta, !first)
}

func r56Finish(t testing.TB, r *Renderer, packet rendering.SceneFramePacket, fact R41VisibilityPacketFact) {
	t.Helper()
	completeTestFrame(r, packet)
	presentTestFrame(r, packet)
	if receipt := r.Status().LastPresented; receipt == nil || receipt.Identity != fact.Identity || receipt.PRE2SampleHash != fact.PRE2SampleHash {
		t.Fatal("R56模拟完成票据未绑定同一packet")
	}
	packet.Lease.Release()
}

func TestR56PRE2StepConsumersAndIdentity(t *testing.T) {
	fullUV := [4][2]float32{{0, 0}, {0, 1}, {1, 0}, {1, 1}}
	leftUV := [4][2]float32{{0, 0}, {0, 1}, {.5, 0}, {.5, 1}}
	t.Run("stage_and_ttl_packet_flight", func(t *testing.T) {
		r, resources, rt := r56StepFixture(t, math.Float32frombits(0x3e99999a), "EmissionRate 2 { DontInterp, 0:0, 200:4, }", true, false, false)
		r56PlainPose(t, rt, r, 0, 0, true)
		R55TestGlobalStep(t, rt, .1)
		r56PlainPose(t, rt, r, 100, 0, false)
		R55TestGlobalStep(t, rt, .1)
		r56PlainPose(t, rt, r, 200, 100, false)
		old, oldFact := r56StepPacket(t, r, rt)
		r56StepQuad(t, oldFact, true, fullUV)
		if particle := oldFact.Draws[0].Emitter.Live[0].Particle; math.Float32bits(particle.Age) != 0x3dcccccd || particle.Stage != 0 {
			t.Fatal("R56 TTL前一粒实际年龄／阶段不同", particle)
		}
		oldDraw := oldFact.Draws[0]
		oldPush := append([]byte(nil), old.Passes[0].Push...)
		oldGeometry := resources.geometry[oldDraw.Geometry]
		oldVertices := append([]rendering.Vertex(nil), oldGeometry.vertices...)
		oldIndices := append([]uint32(nil), oldGeometry.indices...)
		R55TestGlobalStep(t, rt, .2)
		r56PlainPose(t, rt, r, 400, 200, false)
		next, nextFact := r56StepPacket(t, r, rt)
		r56StepQuad(t, nextFact, false, fullUV)
		if !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldVertices, resources.geometry[oldDraw.Geometry].vertices) || !reflect.DeepEqual(oldIndices, resources.geometry[oldDraw.Geometry].indices) {
			t.Fatal("R56 TTL后新空packet改写旧flight")
		}
		if _, retired := resources.retired[oldDraw.Geometry]; retired {
			t.Fatal("R56旧flight未完成就退休")
		}
		r56Finish(t, r, old, oldFact)
		r56Finish(t, r, next, nextFact)

		mixed, _, mixedRT := r56StepFixture(t, math.Float32frombits(0x3f4ccccd), "EmissionRate 2 { DontInterp, 0:0, 200:2, }", true, true, true)
		r55PublishMixed(t, mixedRT, mixed, 0)
		R55TestGlobalStep(t, mixedRT, .1)
		r55PublishMixed(t, mixedRT, mixed, 100)
		R55TestGlobalStep(t, mixedRT, .1)
		r55PublishMixed(t, mixedRT, mixed, 100)
		R55TestGlobalStep(t, mixedRT, .2)
		r55PublishMixed(t, mixedRT, mixed, 200)
		R55TestGlobalStep(t, mixedRT, .1)
		r55PublishMixed(t, mixedRT, mixed, 100)
		stagePacket, stageFact := r56StepPacket(t, mixed, mixedRT)
		r56StepQuad(t, stageFact, true, leftUV)
		if particle := stageFact.Draws[0].Emitter.Live[0].Particle; math.Float32bits(particle.Age) != 0x3ecccccd || particle.Stage != 0 || mixedRT.publications[101].Info().VisualFrameMS != 500 {
			t.Fatal("R56 strict stage或真实mixed时间不符", particle)
		}
		r56Finish(t, mixed, stagePacket, stageFact)
	})
	t.Run("pending_squirt_after_80_clear", func(t *testing.T) {
		r, _, rt := r56StepFixture(t, 2, "EmissionRate 2 { DontInterp, 0:1, 2000:1, }", true, false, false)
		r56PlainPose(t, rt, r, 0, 0, true)
		initial, err := r56StepInput(t, r, rt).PRE2.Emitter(0)
		if err != nil || initial.RuntimeFlags&0x8a0 != 0xa0 || len(initial.Live) != 0 {
			t.Fatal("R56首个零delta未保held／20／80", err, initial)
		}
		R55TestGlobalStep(t, rt, .5)
		r56PlainPose(t, rt, r, 500, 0, false)
		before, beforeFact := r56StepPacket(t, r, rt)
		r56StepQuad(t, beforeFact, false, fullUV)
		if flags := beforeFact.Draws[0].Emitter.RuntimeFlags; flags&0x8e0 != 0x8e0 {
			t.Fatal("R56受80抑制后未保pending", fmt.Sprintf("%x", flags))
		}
		r56Finish(t, r, before, beforeFact)
		R55TestGlobalStep(t, rt, .5)
		r56PlainPose(t, rt, r, 1000, 500, false)
		after, afterFact := r56StepPacket(t, r, rt)
		r56StepQuad(t, afterFact, true, fullUV)
		if emitter := afterFact.Draws[0].Emitter; emitter.RuntimeFlags&0xe0 != 0x40 || math.Float32bits(emitter.Live[0].Particle.Age) != 0x3f000000 {
			t.Fatal("R56清80后的真实补发／pending消费不符", emitter)
		}
		r56Finish(t, r, after, afterFact)
	})
	t.Run("continuous_first_birth_and_infinite_history", func(t *testing.T) {
		mixed, _, mixedRT := r56StepFixture(t, math.Float32frombits(0x3b83126f), "EmissionRate 2 { DontInterp, 0:0, 2:999.9999389648438, }", false, true, false)
		r55PublishMixed(t, mixedRT, mixed, 0)
		R55TestGlobalStep(t, mixedRT, .001)
		r55PublishMixed(t, mixedRT, mixed, 1)
		R55TestGlobalStep(t, mixedRT, .001)
		r55PublishMixed(t, mixedRT, mixed, 1)
		first, firstFact := r56StepPacket(t, mixed, mixedRT)
		r56StepQuad(t, firstFact, true, fullUV)
		age := firstFact.Draws[0].Emitter.Live[0].Particle.Age
		if age < math.Float32frombits(0x3a83126f) || age >= math.Float32frombits(0x3b03126f) || mixedRT.publications[101].Info().VisualFrameMS != 2 {
			t.Fatal("R56连续首粒年龄或实际mixed帧不同", age)
		}
		r56Finish(t, mixed, first, firstFact)

		r, _, rt := r56StepFixture(t, math.Float32frombits(0x00800000), "EmissionRate 3 { DontInterp, 0:0, 501:8.507059173023462e37, 5001:0, }", false, false, false)
		r56PlainPose(t, rt, r, 0, 0, true)
		R55TestGlobalStep(t, rt, .001)
		r56PlainPose(t, rt, r, 1, 0, false)
		previous := int32(1)
		for step := 1; step <= 10; step++ {
			now := previous + 500
			R55TestGlobalStep(t, rt, .5)
			r56PlainPose(t, rt, r, now, previous, false)
			previous = now
			if step == 1 || step == 8 || step == 9 || step == 10 {
				packet, fact := r56StepPacket(t, r, rt)
				r56StepQuad(t, fact, false, fullUV)
				r56Finish(t, r, packet, fact)
			}
		}
	})
}

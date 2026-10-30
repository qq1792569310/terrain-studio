package render

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type R63GravityControl struct {
	ID        string
	XY        [2]int
	RGBA      [4]byte
	Tolerance [4]byte
}

// 仅消费根事前冻结的唯一表；源、几何与像素都不从运行结果回填。
type R63GravityOracle struct {
	SchemaVersion                                       int
	Policy, Version                                     string
	PlainSource, MixedSource                            string
	WarmFrames                                          [3]int32
	WarmDeltas                                          [3]float32
	GlobalPeriods, FinalGlobalPhases                    [2]uint32
	InitialGlobal, FinalPreviewGlobal                   uint32
	GravityBits, BirthPositionZBits, BirthVelocityZBits string
	OldGravityBits, OldPositionZBits, OldVelocityZBits  string
	NextPositionZBits, NextVelocityZBits                string
	RetiredPositionZBits, RetiredVelocityZBits          string
	RuntimeFlags, PoolSlot                              uint32
	PoolLengthPerInstance, PoolCapacityPerInstance      uint64
	View, Projection                                    [16]float32
	Eye, Target, Direction                              [3]float32
	Clear                                               [4]float32
	Width, Height                                       int
	TextureRGBA                                         [4]byte
	SamplerFlags                                        uint32
	UV                                                  [4][2]float32
	Indices, Descriptor                                 [6]uint32
	AlphaRef, PipelineFlags                             uint32
	QuarterTurnZBits                                    string
	PlainWorld, MixedWorld                              [16]float32
	PlainVerticesBits, MixedVerticesBits                [4][3]string
	OldPlainVerticesBits, OldMixedVerticesBits          [4][3]string
	Controls                                            []R63GravityControl
	SceneCount, ImageCopyCount, CheckedPixels           int
	NativePixelGold                                     bool
}

func r63Word(t testing.TB, value string) uint32 {
	t.Helper()
	if len(value) != 8 {
		t.Fatal("R63独立位型长度不同", value)
	}
	n, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		t.Fatal("R63独立位型无效", value, err)
	}
	return uint32(n)
}

func R63TestReadOracle(t testing.TB) R63GravityOracle {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R63_EXPECTED_PATH")
	want, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r63-native-pre2-gravity-20261030", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), want) {
		t.Fatal("R63缺唯一独立预期路径", err)
	}
	body, err := os.ReadFile(path)
	var o R63GravityOracle
	if err != nil || json.Unmarshal(body, &o) != nil || o.SchemaVersion != 1 || o.Policy != "r63-native-pre2-gravity-independent-r0" || o.Version != "0.17.37" {
		t.Fatal("R63独立表无效", err)
	}
	if o.PlainSource == "" || o.MixedSource == "" || o.PlainSource == o.MixedSource || o.WarmFrames != ([3]int32{0, 500, 1000}) || o.WarmDeltas != ([3]float32{0, .5, .5}) || o.GlobalPeriods != ([2]uint32{1200, 3000}) || o.InitialGlobal != 3000 || o.FinalGlobalPhases != ([2]uint32{400, 1000}) || o.FinalPreviewGlobal != 4000 {
		t.Fatal("R63独立源或时钟前提不同")
	}
	if o.GravityBits != "40400000" || o.BirthPositionZBits != "bec00000" || o.BirthVelocityZBits != "bfc00000" || o.OldGravityBits != "41000000" || o.OldPositionZBits != "bf800000" || o.OldVelocityZBits != "c0800000" || o.NextPositionZBits != "bf580000" || o.NextVelocityZBits != "c0100000" || o.RetiredPositionZBits != "bfc00000" || o.RetiredVelocityZBits != "c0400000" || o.RuntimeFlags != 0xa46 || o.PoolSlot != 8 || o.PoolLengthPerInstance != 9 || o.PoolCapacityPerInstance != 16 || o.QuarterTurnZBits != "3f7fffff" {
		t.Fatal("R63独立运动或池前提不同")
	}
	if o.View != ([16]float32{0: 1, 5: 1, 10: -1, 14: -64, 15: 1}) || o.Projection != ([16]float32{0: .125, 5: -.125, 10: -1.0 / 1024, 15: 1}) || o.Eye != ([3]float32{0, -64, 0}) || o.Target != ([3]float32{}) || o.Direction != ([3]float32{0, 1, 0}) || o.Clear != ([4]float32{0, 0, 0, 1}) || o.Width != 512 || o.Height != 512 {
		t.Fatal("R63独立相机不同")
	}
	if o.PlainWorld != ([16]float32{0: 1, 5: 1, 10: 1, 12: -2, 15: 1}) || o.MixedWorld != ([16]float32{0: 1, 5: 1, 10: 1, 12: 2, 15: 1}) || o.TextureRGBA != ([4]byte{220, 20, 30, 255}) || o.SamplerFlags != 2 || o.UV != ([4][2]float32{{0, 0}, {0, 1}, {1, 0}, {1, 1}}) || o.Indices != ([6]uint32{0, 1, 2, 3, 2, 1}) || o.Descriptor != ([6]uint32{11, 1, 0, 1, 0, 2}) || o.AlphaRef != 4 || o.PipelineFlags != 20 {
		t.Fatal("R63独立世界、纹理或材质不同")
	}
	plain := [4][3]string{{"c0080000", "be7ffffe", "c2800000"}, {"c0080000", "beffffff", "c2800000"}, {"bff00000", "be7ffffe", "c2800000"}, {"bff00000", "beffffff", "c2800000"}}
	mixed := [4][3]string{{"3ff00000", "be7ffffe", "c2800000"}, {"3ff00000", "beffffff", "c2800000"}, {"40080000", "be7ffffe", "c2800000"}, {"40080000", "beffffff", "c2800000"}}
	oldPlain := [4][3]string{{"c0080000", "bf5fffff", "c2800000"}, {"c0080000", "bf900000", "c2800000"}, {"bff00000", "bf5fffff", "c2800000"}, {"bff00000", "bf900000", "c2800000"}}
	oldMixed := [4][3]string{{"3ff00000", "bf5fffff", "c2800000"}, {"3ff00000", "bf900000", "c2800000"}, {"40080000", "bf5fffff", "c2800000"}, {"40080000", "bf900000", "c2800000"}}
	controls := []R63GravityControl{{"plain_new", [2]int{191, 267}, [4]byte{220, 20, 30, 255}, [4]byte{1, 1, 1, 0}}, {"plain_old", [2]int{191, 287}, [4]byte{0, 0, 0, 255}, [4]byte{1, 1, 1, 0}}, {"mixed_new", [2]int{319, 267}, [4]byte{220, 20, 30, 255}, [4]byte{1, 1, 1, 0}}, {"mixed_old", [2]int{319, 287}, [4]byte{0, 0, 0, 255}, [4]byte{1, 1, 1, 0}}}
	if o.PlainVerticesBits != plain || o.MixedVerticesBits != mixed || o.OldPlainVerticesBits != oldPlain || o.OldMixedVerticesBits != oldMixed || !reflect.DeepEqual(o.Controls, controls) || o.SceneCount != 1 || o.ImageCopyCount != 1 || o.CheckedPixels != 4 || o.NativePixelGold {
		t.Fatal("R63独立角点或四控点不同")
	}
	return o
}

func R63TestView(o R63GravityOracle, revision uint64) ViewState {
	return ViewState{Revision: revision, Width: uint32(o.Width), Height: uint32(o.Height), View: o.View, Projection: o.Projection, Clear: o.Clear, NativeCamera: mdx.ClassicCamera{Present: true, Eye: o.Eye, Target: o.Target, Direction: o.Direction}}
}

func R63TestCompileAssets(t testing.TB, o R63GravityOracle) []ModelAsset {
	t.Helper()
	plain := r30Asset(t, r30Wire(t, o.PlainSource, 800), 201, false, true, false)
	mixed := R37TestCompileAsset(t, r30Wire(t, o.MixedSource, 800), 202, false, true, true)
	mixed.VisibilityDomain = mdx.PRE2VisibilityGame
	mixed.SourceKey = GamePRE2VisibilitySourceKey(mixed.SourceKey)
	assets := []ModelAsset{plain, mixed}
	if plain.NodeDomain != mdx.ClassicNodeLegacy || plain.VisibilityDomain != mdx.PRE2VisibilityLegacy || plain.Ribbon != nil || mixed.NodeDomain != mdx.ClassicNodeGameArithmetic || mixed.VisibilityDomain != mdx.PRE2VisibilityGame || mixed.Ribbon == nil || mixed.NodePose == nil || plain.RuntimeSourceKey == mixed.RuntimeSourceKey || plain.PRE2.Info().Key == mixed.PRE2.Info().Key {
		t.Fatal("R63实际源、域、原型或混合入口不同")
	}
	if !reflect.DeepEqual(mixed.PRE2.GlobalSequences(), o.GlobalPeriods[:]) || !reflect.DeepEqual(mixed.Ribbon.GlobalSequences(), o.GlobalPeriods[:]) {
		t.Fatal("R63实际GLBS目录不同")
	}
	for _, asset := range assets {
		d := asset.PRE2.PRE2Emitters()
		if asset.PRE2.Info().SourceVersion != 800 || len(d) != 1 || !d[0].Head || d[0].Tail || d[0].NativeFlags != 0x206 || d[0].Rows != 1 || d[0].Columns != 1 || d[0].TextureID != 0 || d[0].SourcePivot != ([3]float32{}) || d[0].Stages[0].Words[8] != 0 || d[0].Stages[0].Words[18] != 0x3e000000 || d[0].Material.DisableFlags != 11 || d[0].Material.GXBlendMode != 2 {
			t.Fatal("R63实际Head／stage／材质源前提不同", d)
		}
	}
	return assets
}

func R63TestObjects(o R63GravityOracle) []R41VisibilityObject {
	return []R41VisibilityObject{{ID: "plain", Slot: 1, ModelInstanceID: 101, World: o.PlainWorld}, {ID: "mixed", Slot: 2, ModelInstanceID: 102, World: o.MixedWorld}}
}

func r63Snapshot(t testing.TB, rt *R41VisibilityRuntime, r *Renderer) *mdx.PRE2RenderSnapshot {
	t.Helper()
	particles, stamp := r55BeginParticles(t, rt, r)
	rt.particles.System = particles
	snapshot, err := particles.Snapshot(mdx.PRE2SnapshotInput{Stamp: stamp})
	if err != nil || snapshot.EmitterCount() != 2 {
		t.Fatal("R63真实系统快照目录不同", err)
	}
	return snapshot
}

func r63SnapshotByModel(t testing.TB, snapshot *mdx.PRE2RenderSnapshot) map[uint64]mdx.PRE2EmitterSnapshot {
	t.Helper()
	out := make(map[uint64]mdx.PRE2EmitterSnapshot)
	for i := 0; i < snapshot.EmitterCount(); i++ {
		e, err := snapshot.Emitter(i)
		if err != nil || out[e.ModelInstanceID].ModelInstanceID != 0 {
			t.Fatal("R63快照存在错误或重复实例", err, e.ModelInstanceID)
		}
		out[e.ModelInstanceID] = e
	}
	if len(out) != 2 || out[101].ModelInstanceID != 101 || out[102].ModelInstanceID != 102 {
		t.Fatal("R63快照缺实际双实例", out)
	}
	return out
}

func r63CheckGate(t testing.TB, snapshot *mdx.PRE2RenderSnapshot, mask, want uint32) {
	t.Helper()
	for id, e := range r63SnapshotByModel(t, snapshot) {
		if e.RuntimeFlags&mask != want || len(e.Live) != 0 {
			t.Fatal("R63真实Held／Active门或预热live不同", id, e.RuntimeFlags, len(e.Live))
		}
	}
}

func r63CheckLive(t testing.TB, snapshot *mdx.PRE2RenderSnapshot, rt *R41VisibilityRuntime, o R63GravityOracle, pz, vz string, ageMin, ageMax float32, retired bool) {
	t.Helper()
	for id, e := range r63SnapshotByModel(t, snapshot) {
		a := rt.assets[id]
		if e.DefinitionKey != a.PRE2.Info().Key || e.Generation != 1 || e.SourceOrdinal != 0 || e.NodeDomain != a.NodeDomain || e.VisibilityDomain != a.VisibilityDomain || e.Retired != retired || len(e.Live) != 1 || e.Live[0].PoolSlot != o.PoolSlot {
			t.Fatal("R63实际快照来源、代或live目录不同", id, e)
		}
		p := e.Live[0].Particle
		if p.Position[0] != 0 || p.Position[1] != 0 || p.Velocity[0] != 0 || p.Velocity[1] != 0 || math.Float32bits(p.Position[2]) != r63Word(t, pz) || math.Float32bits(p.Velocity[2]) != r63Word(t, vz) || p.Stage != 0 || !finite(p.Age) || p.Age < ageMin || p.Age >= ageMax {
			t.Fatal("R63真实粒子与独立运动位型不同", id, p, pz, vz)
		}
	}
}

// 单个事件只封一次PRE2候选；两个实例分别走真实plain和opaque mixed发布。
func r63PublishEvent(t testing.TB, rt *R41VisibilityRuntime, r *Renderer, o R63GravityOracle, event int) {
	t.Helper()
	rt.pose++
	stamp := rt.stamp(r)
	pstamp := r41ParticleStamp(stamp)
	pstamp.StepSerial = rt.particles.StepSerial
	particles, err := rt.particles.System.BeginStep(pstamp)
	if err != nil {
		t.Fatal(err)
	}
	frame := o.WarmFrames[event]
	previous := int32(0)
	if event > 0 {
		previous = o.WarmFrames[event-1]
	}
	delta := mdx.PRE2PublishDelta(frame, previous, event == 0, false)
	if math.Float32bits(delta) != math.Float32bits(o.WarmDeltas[event]) {
		t.Fatal("R63实际plain发布delta不同", delta)
	}
	plain := rt.assets[101]
	if err = particles.PublishParams(rt.particles.Keys[101], mdx.PRE2PublishInput{NodeDomain: plain.NodeDomain, VisibilityDomain: plain.VisibilityDomain, VisibilityPreF: event != 0, Time: mdx.ClassicTime{Sequence: 0, FrameMS: frame, GlobalElapsedMS: uint32(frame)}, ModelWorld: war3World(rt.worlds[101]), Camera: r.view.NativeCamera, Deltas: []mdx.PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: delta}}}); err != nil {
		t.Fatal("R63真实plain发布失败", err)
	}
	q, err := rt.states[102].QuoteUpdate(1)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := rt.states[102].BeginUpdate(stamp, q, r16Budget())
	if err != nil {
		t.Fatal(err)
	}
	defer candidate.Abort()
	if event == 0 {
		sequence, firstFrame, global := int32(0), int32(0), o.InitialGlobal
		speed, paused := float32(1), false
		if err = candidate.SetPlayback(mdx.ModelPlaybackInput{Sequence: &sequence, FrameMS: &firstFrame, GlobalElapsedMS: &global, Speed: &speed, Paused: &paused}); err != nil {
			t.Fatal(err)
		}
	}
	increment := int32(0)
	if event > 0 {
		increment = frame - previous
	}
	if err = candidate.AdvanceAnimation(mdx.ModelAnimationInput{IncrementMS: &increment}); err != nil {
		t.Fatal(err)
	}
	mixed := rt.assets[102]
	calls := 0
	hooks := mdx.ModelPublishHooks{ReadRibbonTick: func() (uint32, error) { return 0, nil }, PublishPRE2Node: func(node *mdx.ModelNodePublication) error {
		calls++
		info := node.Info()
		if info.Key.DocID != rt.doc || info.Key.ModelInstanceID != 102 || info.Key.Generation != 1 || info.SourceOrdinal != 0 || info.PosePublishSerial != stamp.PosePublishSerial || info.SampleSerial != stamp.SampleSerial || info.NodeDomain != mixed.NodeDomain || info.VisibilityDomain != mixed.VisibilityDomain {
			return ErrConflict
		}
		return particles.PublishModelNode(rt.particles.Keys[102], node)
	}}
	if err = candidate.Publish(mdx.ModelPoseInput{NodeDomain: mixed.NodeDomain, VisibilityDomain: mixed.VisibilityDomain, InstanceWorld: war3World(rt.worlds[102]), Camera: r.view.NativeCamera}, hooks); err != nil || calls != 1 {
		t.Fatal("R63真实mixed node发布失败", err, calls)
	}
	state, publication, err := candidate.Freeze()
	if err != nil || publication.Info().Speed != 1 || publication.Info().Paused || publication.Info().VisualFrameMS != frame || publication.Info().PreviewGlobalElapsedMS != o.InitialGlobal+uint32(frame) {
		t.Fatal("R63真实mixed controller时序不同", err)
	}
	rt.states[102], rt.publications[102], rt.particles.System = state, publication, particles
	rt.global = publication.Info().PreviewGlobalElapsedMS
}

func R63TestWarm(t testing.TB, rt *R41VisibilityRuntime, r *Renderer, o R63GravityOracle) {
	t.Helper()
	r63PublishEvent(t, rt, r, o, 0)
	r63CheckGate(t, r63Snapshot(t, rt, r), 0x880, 0x80)
	r63PublishEvent(t, rt, r, o, 1)
	r63CheckGate(t, r63Snapshot(t, rt, r), 0x8c0, 0x8c0)
	R55TestGlobalStep(t, rt, .5)
	r63CheckGate(t, r63Snapshot(t, rt, r), 0x8c0, 0x800)
	r63PublishEvent(t, rt, r, o, 2)
	snapshot := r63Snapshot(t, rt, r)
	r63CheckLive(t, snapshot, rt, o, o.BirthPositionZBits, o.BirthVelocityZBits, .5, 1, false)
	for _, e := range r63SnapshotByModel(t, snapshot) {
		if e.RuntimeFlags != o.RuntimeFlags {
			t.Fatal("R63最终真实flags不同", e.RuntimeFlags)
		}
	}
	if rt.particles.StepSerial != 1 || rt.particles.System.Cost().AllocatedParticles != 2*o.PoolCapacityPerInstance || rt.particles.System.Cost().LiveParticles != 2 {
		t.Fatal("R63真实池容量、live或Step序不同", rt.particles.System.Cost(), rt.particles.StepSerial)
	}
}

// 仅重封当前FX正文，不推进时钟；mixed的节点姿态和粒子共用实际pose序。
func R63TestInput(t testing.TB, rt *R41VisibilityRuntime, r *Renderer) ModelFrameInput {
	t.Helper()
	in := R41TestInput(t, rt, r)
	in.PRE2 = r63Snapshot(t, rt, r)
	in.PosePublishSerial = rt.pose
	pub := rt.publications[102]
	asset := rt.assets[102]
	if pub == nil || pub.NodePose() == nil || in.Ribbon == nil || in.PRE2 == nil {
		t.Fatal("R63 mixed缺真实姿态／带状／粒子快照")
	}
	pose, ribbon, particles := pub.NodePose().Info(), in.Ribbon.Info(), in.PRE2.Info()
	if !pose.Published || pose.DefinitionKey != asset.NodePose.Info().Key || pose.SourceSHA != asset.NodePose.Info().SourceSHA || pose.Key.DocID != in.DocID || pose.Key.ModelInstanceID != 102 || pose.Key.Generation != 1 || pose.PosePublishSerial != rt.pose || ribbon.PosePublishSerial != rt.pose || particles.PosePublishSerial != rt.pose || pose.SampleSerial != in.SampleSerial || ribbon.SampleSerial != in.SampleSerial || particles.SampleSerial != in.SampleSerial || particles.StepSerial != rt.particles.StepSerial || pose.CameraRevision != r.view.Revision {
		t.Fatal("R63节点／带状／粒子不是同源同事件", pose, ribbon, particles)
	}
	return in
}

func R63TestCheckPacket(t testing.TB, r *Renderer, packet rendering.SceneFramePacket, rt *R41VisibilityRuntime, o R63GravityOracle) R41VisibilityPacketFact {
	t.Helper()
	fact, err := R41TestInspectPacket(r, packet, rt)
	if err != nil || len(fact.Draws) != 2 || fact.Queue20 != 0 || fact.PRE2Stats.LiveParticles != 2 || fact.PRE2Stats.Draws != 2 || fact.PRE2Stats.Vertices != 8 || fact.PRE2Stats.Indices != 12 {
		t.Fatal("R63双实例实际packet目录不同", err, fact)
	}
	seen := map[uint64]bool{}
	for _, d := range fact.Draws {
		id := d.Model
		asset, ok := rt.assets[id]
		if !ok || seen[id] || (id != 101 && id != 102) || d.Source != asset.SourceKey || d.Emitter.DefinitionKey != asset.PRE2.Info().Key || d.Emitter.Generation != 1 || d.Emitter.SourceOrdinal != 0 || d.Emitter.NodeDomain != asset.NodeDomain || d.Domain != asset.VisibilityDomain || d.Emitter.RuntimeFlags != o.RuntimeFlags || len(d.Emitter.Live) != 1 || d.Emitter.Live[0].PoolSlot != o.PoolSlot || d.Descriptor != o.Descriptor || d.Binding.Texture != (AssetKey{2}) || d.Run == nil || d.Run.IndexCount != 6 || !d.Geometry.Valid() || !d.Image.Valid() || len(d.Push) != 96 || len(d.Vertices) != 4 || !reflect.DeepEqual(d.Indices, o.Indices[:]) {
			t.Fatal("R63真实来源／发射器／纹理／run不同", id, d)
		}
		seen[id] = true
		p := d.Emitter.Live[0].Particle
		if p.Position[0] != 0 || p.Position[1] != 0 || p.Velocity[0] != 0 || p.Velocity[1] != 0 || math.Float32bits(p.Position[2]) != r63Word(t, o.BirthPositionZBits) || math.Float32bits(p.Velocity[2]) != r63Word(t, o.BirthVelocityZBits) || p.Stage != 0 || !finite(p.Age) || p.Age < .5 || p.Age >= 1 || math.Float32bits(d.Emitter.NodeWorld[8]) != r63Word(t, o.QuarterTurnZBits) {
			t.Fatal("R63同token粒子或四分之一转不同", id, p, d.Emitter.NodeWorld)
		}
		vertices := o.PlainVerticesBits
		if id == 102 {
			vertices = o.MixedVerticesBits
		}
		for i, vertex := range d.Vertices {
			for axis, value := range vertex.Position {
				if math.Float32bits(value) != r63Word(t, vertices[i][axis]) {
					t.Fatal("R63真实Head角点不是独立位型", id, i, axis, value)
				}
			}
			if [2]float32(vertex.UV0) != o.UV[i] || [3]float32(vertex.Normal) != ([3]float32{0, 0, 1}) || [4]float32(vertex.Color) != ([4]float32{1, 1, 1, 1}) {
				t.Fatal("R63真实UV／normal／颜色不同", id, i, vertex)
			}
		}
		for i, projection := range o.Projection {
			if binary.LittleEndian.Uint32(d.Push[i*4:]) != math.Float32bits(projection) {
				t.Fatal("R63真实投影push不同", id, i)
			}
		}
		if binary.LittleEndian.Uint32(d.Push[64:]) != o.AlphaRef || binary.LittleEndian.Uint32(d.Push[68:]) != o.PipelineFlags {
			t.Fatal("R63真实alpha／管线标志不同", id)
		}
	}
	rows := map[string]bool{}
	for _, row := range fact.Sorted {
		if row.Words[0] == 2 && (row.ID == "plain" || row.ID == "mixed") {
			if rows[row.ID] {
				t.Fatal("R63重复PRE2队列行", row.ID)
			}
			rows[row.ID] = true
		}
	}
	if !seen[101] || !seen[102] || !rows["plain"] || !rows["mixed"] {
		t.Fatal("R63两路未同时进入实际队列", seen, rows)
	}
	return fact
}

func r63Fixture(t testing.TB, o R63GravityOracle) (*Renderer, *fakeResources, *R41VisibilityRuntime) {
	t.Helper()
	assets := R63TestCompileAssets(t, o)
	s := testScene(9)
	s.DocID = "R63-PRE2-Gravity"
	s.ModelState.DocID = s.DocID
	s.Models = assets
	s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: assets[0].Key, ModelSourceKey: assets[0].SourceKey, World: o.PlainWorld, Appearance: classicFixtureAppearance()}, {ID: ObjectID{2, 1}, Asset: assets[1].Key, ModelSourceKey: assets[1].SourceKey, World: o.MixedWorld, Appearance: classicFixtureAppearance()}}
	r, resources := r13Open(t, s)
	if err := r.SetView(R63TestView(o, 2)); err != nil {
		t.Fatal(err)
	}
	R29TestObserveUVBindings(r)
	rt := R41TestNewRuntime(t, s.DocID, assets, R63TestObjects(o))
	R63TestWarm(t, rt, r, o)
	return r, resources, rt
}

func TestR63PRE2GravityConsumersAndIdentity(t *testing.T) {
	o := R63TestReadOracle(t)
	t.Run("published_gravity_to_packet", func(t *testing.T) {
		r, _, rt := r63Fixture(t, o)
		in := R63TestInput(t, rt, r)
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("R63真实双入口快照未被接纳", err)
		}
		packet := r13Freeze(t, r)
		fact := R63TestCheckPacket(t, r, packet, rt, o)
		r56Finish(t, r, packet, fact)
	})
	t.Run("warm_flight_and_retired_tail", func(t *testing.T) {
		r, resources, rt := r63Fixture(t, o)
		in := R63TestInput(t, rt, r)
		oldSnapshot := in.PRE2
		oldInfo := oldSnapshot.Info()
		oldEmitters := r63SnapshotByModel(t, oldSnapshot)
		oldRoot := rt.particles.System
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal(err)
		}
		old := r13Freeze(t, r)
		oldFact := R63TestCheckPacket(t, r, old, rt, o)
		oldPush := append([]byte(nil), old.Passes[0].Push...)
		oldRuns := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
		oldVertices := map[rendering.SceneResourceRef][]rendering.Vertex{}
		oldIndices := map[rendering.SceneResourceRef][]uint32{}
		for _, d := range oldFact.Draws {
			oldVertices[d.Geometry] = append([]rendering.Vertex(nil), resources.geometry[d.Geometry].vertices...)
			oldIndices[d.Geometry] = append([]uint32(nil), resources.geometry[d.Geometry].indices...)
		}
		warm, err := oldRoot.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		rt.particles.System = warm
		R55TestGlobalStep(t, rt, .25)
		r63CheckLive(t, r63Snapshot(t, rt, r), rt, o, o.BirthPositionZBits, o.BirthVelocityZBits, .5, 1, false)
		R55TestGlobalStep(t, rt, .25)
		nextInput := R63TestInput(t, rt, r)
		r63CheckLive(t, nextInput.PRE2, rt, o, o.NextPositionZBits, o.NextVelocityZBits, .75, 2, false)
		if err = r.PrepareModelFrame(nextInput); err != nil {
			t.Fatal("R63暖续态未被renderer接纳", err)
		}
		next := r13Freeze(t, r)
		nextFact, err := R41TestInspectPacket(r, next, rt)
		if err != nil || len(nextFact.Draws) != 2 || nextFact.PRE2SampleHash == oldFact.PRE2SampleHash {
			t.Fatal("R63新packet未携带实际续态", err, nextFact)
		}
		for _, d := range nextFact.Draws {
			if len(d.Emitter.Live) != 1 || math.Float32bits(d.Emitter.Live[0].Particle.Position[2]) != r63Word(t, o.NextPositionZBits) || math.Float32bits(d.Emitter.Live[0].Particle.Velocity[2]) != r63Word(t, o.NextVelocityZBits) {
				t.Fatal("R63新packet丢失真实续态", d.Model, d.Emitter.Live)
			}
		}
		retired, err := rt.particles.System.WarmClone()
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range []uint64{101, 102} {
			if err = retired.RetireInstance(rt.particles.Keys[id]); err != nil {
				t.Fatal(err)
			}
		}
		rt.particles.System = retired
		R55TestGlobalStep(t, rt, .25)
		r63CheckLive(t, r63Snapshot(t, rt, r), rt, o, o.RetiredPositionZBits, o.RetiredVelocityZBits, 1, 2, true)
		oldStamp := mdx.PRE2ClockStamp{DocID: oldInfo.DocID, Revision: oldInfo.Revision, TerrainOrder: oldInfo.TerrainOrder, SimulationRevision: oldInfo.SimulationRevision, SampleSerial: oldInfo.SampleSerial, StepSerial: oldInfo.StepSerial, PosePublishSerial: oldInfo.PosePublishSerial, CameraRevision: oldInfo.CameraRevision}
		oldAgain, err := oldRoot.Snapshot(mdx.PRE2SnapshotInput{Stamp: oldStamp})
		if err != nil || oldAgain.Info() != oldInfo || !reflect.DeepEqual(r63SnapshotByModel(t, oldAgain), oldEmitters) {
			t.Fatal("R63暖候选或退休写回旧系统", err)
		}
		if oldSnapshot.Info() != oldInfo || !reflect.DeepEqual(r63SnapshotByModel(t, oldSnapshot), oldEmitters) || !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldRuns, old.Passes[0].Runs) {
			t.Fatal("R63暖候选或退休改写旧snapshot／flight")
		}
		for ref, vertices := range oldVertices {
			if !reflect.DeepEqual(vertices, resources.geometry[ref].vertices) || !reflect.DeepEqual(oldIndices[ref], resources.geometry[ref].indices) {
				t.Fatal("R63暖续态改写旧几何", ref)
			}
			if _, released := resources.retired[ref]; released {
				t.Fatal("R63旧flight完成前几何已退休", ref)
			}
		}
		r56Finish(t, r, old, oldFact)
		r56Finish(t, r, next, nextFact)
	})
}

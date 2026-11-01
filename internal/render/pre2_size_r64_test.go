package render

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 仅消费事前独立表；任何源、粒子、几何和控点都不从实际结果回填。
type R64SizeOracle struct {
	SchemaVersion                                              int
	Policy, Version                                            string
	PlainSource, MixedSource, PlainIEEESource, MixedIEEESource string
	WarmFrames                                                 [3]int32
	WarmDeltas                                                 [3]float32
	GlobalPeriods, FinalGlobalPhases                           [2]uint32
	InitialGlobal, FinalPreviewGlobal                          uint32
	CRTRandomDraws                                             [8]uint32
	InstanceSeeds                                              [2]string
	RandomWords                                                [2][3]string
	ParameterBits, OldParameterBits                            string
	PlainPositionBits, MixedPositionBits, OldMixedPositionBits [3]string
	OldPlainXBits, OldMixedLocalYBits                          string
	BirthAgeBits, NextAgeBits, RetiredAgeBits                  [2]string
	RuntimeFlags                                               [2]uint32
	PoolSlot                                                   uint32
	PoolLengthPerInstance, PoolCapacityPerInstance             uint64
	View, Projection                                           [16]float32
	Eye, Target, Direction                                     [3]float32
	Clear                                                      [4]float32
	Width, Height                                              int
	TextureRGBA                                                [4]byte
	SamplerFlags                                               uint32
	UV                                                         [4][2]float32
	Indices, Descriptor                                        [6]uint32
	AlphaRef, PipelineFlags                                    uint32
	QuarterTurnCosBits, QuarterTurnSinBits, QuarterTurnZBits   string
	PlainWorld, MixedWorld                                     [16]float32
	PlainVerticesBits, MixedVerticesBits                       [4][3]string
	OldPlainVerticesBits, OldMixedVerticesBits                 [4][3]string
	Controls                                                   []R63GravityControl
	SceneCount, ImageCopyCount, CheckedPixels                  int
	NativePixelGold                                            bool
}

func R64TestReadOracle(t testing.TB) R64SizeOracle {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R64_EXPECTED_PATH")
	want, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r64-native-pre2-size-20261030", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), want) {
		t.Fatal("R64缺唯一独立预期路径", err)
	}
	body, err := os.ReadFile(path)
	var o R64SizeOracle
	if err != nil || json.Unmarshal(body, &o) != nil || o.SchemaVersion != 1 || o.Policy != "r64-native-pre2-size-independent-r0" || o.Version != "0.17.38" {
		t.Fatal("R64独立表无效", err)
	}
	finiteKeys := "0:8, InTan 0, OutTan 0, 2000:8, InTan 0, OutTan 0,"
	maximum := "3.4028234663852886e38"
	ieeeKeys := "0:" + maximum + ", InTan " + maximum + ", OutTan " + maximum + ", 2000:" + maximum + ", InTan " + maximum + ", OutTan " + maximum + ","
	if o.PlainSource == "" || o.MixedSource == "" || o.PlainSource == o.MixedSource || strings.Count(o.PlainSource, finiteKeys) != 1 || strings.Count(o.MixedSource, finiteKeys) != 1 || strings.Replace(o.PlainSource, finiteKeys, ieeeKeys, 1) != o.PlainIEEESource || strings.Replace(o.MixedSource, finiteKeys, ieeeKeys, 1) != o.MixedIEEESource {
		t.Fatal("R64有限源或独立IEEE源不同")
	}
	if o.WarmFrames != ([3]int32{0, 500, 1000}) || o.WarmDeltas != ([3]float32{0, .5, .5}) || o.GlobalPeriods != ([2]uint32{1200, 3000}) || o.FinalGlobalPhases != ([2]uint32{400, 1000}) || o.InitialGlobal != 3000 || o.FinalPreviewGlobal != 4000 || o.CRTRandomDraws != ([8]uint32{41, 18467, 6334, 26500, 19169, 15724, 11478, 29358}) || o.InstanceSeeds != ([2]string{"18be6784", "2cd672ae"}) || o.RandomWords != ([2][3]string{{"1d73048a", "4fa5ab64", "e7ad569a"}, {"295a7089", "1da3a2c7", "f8bf97aa"}}) {
		t.Fatal("R64独立时钟或随机构造前提不同")
	}
	if o.ParameterBits != "40400000" || o.OldParameterBits != "41000000" || o.PlainPositionBits != ([3]string{"3f77fc32", "00000000", "00000000"}) || o.MixedPositionBits != ([3]string{"404545eb", "334b350f", "3f800000"}) || o.OldPlainXBits != "402552cc" || o.OldMixedLocalYBits != "c038ba72" || o.OldMixedPositionBits != ([3]string{"409c5d39", "340778b4", "3f800000"}) || o.BirthAgeBits != ([2]string{"3f73048a", "3f5a7089"}) || o.NextAgeBits != ([2]string{"3f998245", "3f8d3844"}) || o.RetiredAgeBits != ([2]string{"3fb98245", "3fad3844"}) || o.RuntimeFlags != ([2]uint32{0xa46, 0x846}) || o.PoolSlot != 8 || o.PoolLengthPerInstance != 9 || o.PoolCapacityPerInstance != 16 || o.QuarterTurnCosBits != "b33bbd2e" || o.QuarterTurnSinBits != "3f800000" || o.QuarterTurnZBits != "3f7fffff" {
		t.Fatal("R64独立出生、池或旋转前提不同")
	}
	if o.View != ([16]float32{0: -1, 6: 1, 9: -1, 14: -64, 15: 1}) || o.Projection != ([16]float32{0: .125, 5: -.125, 10: -1.0 / 1024, 15: 1}) || o.Eye != ([3]float32{0, 0, 64}) || o.Target != ([3]float32{}) || o.Direction != ([3]float32{0, 0, -1}) || o.Clear != ([4]float32{0, 0, 0, 1}) || o.Width != 512 || o.Height != 512 || o.PlainWorld != ([16]float32{0: 1, 5: 1, 10: 1, 12: -2, 13: 1, 15: 1}) || o.MixedWorld != ([16]float32{0: 1, 5: 1, 10: 1, 12: 2, 13: 1, 15: 1}) {
		t.Fatal("R64独立视图或对象世界不同")
	}
	if o.TextureRGBA != ([4]byte{220, 20, 30, 255}) || o.SamplerFlags != 2 || o.UV != ([4][2]float32{{0, 0}, {0, 1}, {1, 0}, {1, 1}}) || o.Indices != ([6]uint32{0, 1, 2, 3, 2, 1}) || o.Descriptor != ([6]uint32{11, 1, 0, 1, 0, 2}) || o.AlphaRef != 4 || o.PipelineFlags != 20 {
		t.Fatal("R64独立纹理或材质不同")
	}
	plain := [4][3]string{{"3ff00000", "bf57fc32", "c27c0000"}, {"3ff00000", "bf8bfe19", "c27c0000"}, {"40080000", "bf57fc32", "c27c0000"}, {"40080000", "bf8bfe19", "c27c0000"}}
	mixed := [4][3]string{{"c04d45eb", "3dfffffa", "c27c0000"}, {"c04d45eb", "be000003", "c27c0000"}, {"c03d45eb", "3dfffffa", "c27c0000"}, {"c03d45eb", "be000003", "c27c0000"}}
	oldPlain := [4][3]string{{"3ff00000", "c01d52cc", "c27c0000"}, {"3ff00000", "c02d52cc", "c27c0000"}, {"40080000", "c01d52cc", "c27c0000"}, {"40080000", "c02d52cc", "c27c0000"}}
	oldMixed := [4][3]string{{"c0a05d39", "3dffffef", "c27c0000"}, {"c0a05d39", "be000008", "c27c0000"}, {"c0985d39", "3dffffef", "c27c0000"}, {"c0985d39", "be000008", "c27c0000"}}
	controls := []R63GravityControl{{"plain_new", [2]int{319, 285}, [4]byte{220, 20, 30, 255}, [4]byte{1, 1, 1, 0}}, {"plain_old", [2]int{319, 337}, [4]byte{20, 180, 30, 255}, [4]byte{1, 1, 1, 0}}, {"mixed_new", [2]int{156, 254}, [4]byte{220, 20, 30, 255}, [4]byte{1, 1, 1, 0}}, {"mixed_old", [2]int{99, 254}, [4]byte{20, 180, 30, 255}, [4]byte{1, 1, 1, 0}}}
	if o.PlainVerticesBits != plain || o.MixedVerticesBits != mixed || o.OldPlainVerticesBits != oldPlain || o.OldMixedVerticesBits != oldMixed || !reflect.DeepEqual(o.Controls, controls) || o.SceneCount != 1 || o.ImageCopyCount != 1 || o.CheckedPixels != 4 || o.NativePixelGold {
		t.Fatal("R64独立角点或四控点不同")
	}
	return o
}

func R64TestView(o R64SizeOracle, revision uint64) ViewState {
	return ViewState{Revision: revision, Width: uint32(o.Width), Height: uint32(o.Height), View: o.View, Projection: o.Projection, Clear: o.Clear, NativeCamera: mdx.ClassicCamera{Present: true, Eye: o.Eye, Target: o.Target, Direction: o.Direction}}
}

func R64TestCompileAssets(t testing.TB, o R64SizeOracle, ieee bool) []ModelAsset {
	t.Helper()
	plainSource, mixedSource := o.PlainSource, o.MixedSource
	if ieee {
		plainSource, mixedSource = o.PlainIEEESource, o.MixedIEEESource
	}
	plain := r30Asset(t, r30Wire(t, plainSource, 800), 201, false, true, false)
	mixed := R37TestCompileAsset(t, r30Wire(t, mixedSource, 800), 202, false, true, true)
	mixed.VisibilityDomain = mdx.PRE2VisibilityGame
	mixed.SourceKey = GamePRE2VisibilitySourceKey(mixed.SourceKey)
	assets := []ModelAsset{plain, mixed}
	if plain.NodeDomain != mdx.ClassicNodeLegacy || plain.VisibilityDomain != mdx.PRE2VisibilityLegacy || plain.Ribbon != nil || mixed.NodeDomain != mdx.ClassicNodeGameArithmetic || mixed.VisibilityDomain != mdx.PRE2VisibilityGame || mixed.Ribbon == nil || mixed.NodePose == nil || plain.RuntimeSourceKey == mixed.RuntimeSourceKey || plain.PRE2.Info().Key == mixed.PRE2.Info().Key {
		t.Fatal("R64实际源、域、原型或混合入口不同")
	}
	if !reflect.DeepEqual(mixed.PRE2.GlobalSequences(), o.GlobalPeriods[:]) || !reflect.DeepEqual(mixed.Ribbon.GlobalSequences(), o.GlobalPeriods[:]) {
		t.Fatal("R64实际GLBS目录不同")
	}
	for i, asset := range assets {
		d := asset.PRE2.PRE2Emitters()
		wantFlags := uint32(0x206)
		if i == 1 {
			wantFlags = 0x6
		}
		if asset.PRE2.Info().SourceVersion != 800 || len(d) != 1 || !d[0].Head || d[0].Tail || d[0].NativeFlags != wantFlags || d[0].Rows != 1 || d[0].Columns != 1 || d[0].TextureID != 0 || d[0].SourcePivot != ([3]float32{}) || d[0].Stages[0].Words[8] != 0 || d[0].Stages[0].Words[18] != 0x3e000000 || d[0].Material.DisableFlags != 11 || d[0].Material.GXBlendMode != 2 {
			t.Fatal("R64实际Head／ModelSpace／stage／材质源前提不同", d)
		}
		work, err := asset.PRE2.QuoteVisibilityWork(asset.VisibilityDomain)
		// R66（f1476ce）起公共EmissionRate进入采样工作报价，每条三键轨计128+8×3=152；
		// 本夹具plain、mixed及IEEE变体的PRE2各有一条三键EmissionRate，故由R64时的144／400各加152。
		wantWork := uint64(144 + 152)
		if i == 1 {
			wantWork = 400 + 152
		}
		if err != nil || work != wantWork {
			t.Fatal("R64真实单次PRE2采样工作报价不同", i, work, err)
		}
	}
	return assets
}

func R64TestObjects(o R64SizeOracle) []R41VisibilityObject {
	return []R41VisibilityObject{{ID: "plain", Slot: 1, ModelInstanceID: 101, World: o.PlainWorld}, {ID: "mixed", Slot: 2, ModelInstanceID: 102, World: o.MixedWorld}}
}

// 同一事件沿R63真实plain／opaque mixed发布，重封只引用实际Step与pose序。
func R64TestWarm(t testing.TB, rt *R41VisibilityRuntime, r *Renderer, o R64SizeOracle) {
	t.Helper()
	clock := R63GravityOracle{WarmFrames: o.WarmFrames, WarmDeltas: o.WarmDeltas, InitialGlobal: o.InitialGlobal}
	r63PublishEvent(t, rt, r, clock, 0)
	r63CheckGate(t, r63Snapshot(t, rt, r), 0x880, 0x80)
	r63PublishEvent(t, rt, r, clock, 1)
	r63CheckGate(t, r63Snapshot(t, rt, r), 0x8c0, 0x8c0)
	R55TestGlobalStep(t, rt, .5)
	r63CheckGate(t, r63Snapshot(t, rt, r), 0x8c0, 0x800)
	r63PublishEvent(t, rt, r, clock, 2)
	pub := rt.publications[102]
	if pub == nil || pub.Info().PreviewGlobalElapsedMS != o.FinalPreviewGlobal {
		t.Fatal("R64混合controller没有真实最终时序")
	}
	for i, want := range o.FinalGlobalPhases {
		got, err := pub.GlobalFrame(uint32(i))
		if err != nil || got != want {
			t.Fatal("R64实际逐槽global不同", i, got, want, err)
		}
	}
	cost := rt.particles.System.Cost()
	if rt.particles.StepSerial != 1 || cost.PrototypeCount != 2 || cost.ModelCount != 2 || cost.AllocatedParticles != 2*o.PoolCapacityPerInstance || cost.LiveParticles != 2 {
		t.Fatal("R64真实原型、池、live或Step序不同", cost, rt.particles.StepSerial)
	}
}

func r64CheckParticle(t testing.TB, id uint64, p mdx.PRE2Particle, o R64SizeOracle, ageBits [2]string, ieee bool) {
	t.Helper()
	index := 0
	position := o.PlainPositionBits
	if id == 102 {
		index, position = 1, o.MixedPositionBits
	}
	if p.Stage != 0 || math.Float32bits(p.Age) != r63Word(t, ageBits[index]) || p.Velocity != ([3]float32{}) {
		t.Fatal("R64真实年龄、stage或速度不同", id, p)
	}
	if ieee {
		if id == 101 && (!math.IsInf(float64(p.Position[0]), 1) || p.Position[1] != 0 || p.Position[2] != 0) {
			t.Fatal("R64 ModelSpace合法Position IEEE不同", p.Position)
		}
		if id == 102 && (!math.IsInf(float64(p.Position[0]), 1) || !math.IsInf(float64(p.Position[1]), 1) || !math.IsNaN(float64(p.Position[2]))) {
			t.Fatal("R64 world-space合法Position IEEE不同", p.Position)
		}
		return
	}
	for i, v := range p.Position {
		want := r63Word(t, position[i])
		if want == 0 && v == 0 {
			continue
		}
		if math.Float32bits(v) != want {
			t.Fatal("R64真实Position不同", id, i, v, position[i])
		}
	}
}

func r64CheckNodeWorld(t testing.TB, id uint64, world mdx.ClassicMatrix48, o R64SizeOracle) {
	t.Helper()
	x := o.PlainWorld[12]
	if id == 102 {
		x = o.MixedWorld[12]
	}
	if math.Float32bits(world[0]) != r63Word(t, o.QuarterTurnCosBits) || math.Float32bits(world[1]) != r63Word(t, o.QuarterTurnSinBits) || world[2] != 0 || world[3] != -1 || math.Float32bits(world[4]) != r63Word(t, o.QuarterTurnCosBits) || world[5] != 0 || world[6] != 0 || world[7] != 0 || math.Float32bits(world[8]) != r63Word(t, o.QuarterTurnZBits) || world[9] != x || world[10] != 0 || world[11] != 1 {
		t.Fatal("R64实际节点世界与独立位型不同", id, world)
	}
}

func r64CheckLive(t testing.TB, snapshot *mdx.PRE2RenderSnapshot, rt *R41VisibilityRuntime, o R64SizeOracle, ages [2]string, retired, ieee bool) {
	t.Helper()
	for id, e := range r63SnapshotByModel(t, snapshot) {
		a := rt.assets[id]
		if e.DefinitionKey != a.PRE2.Info().Key || e.EmitterInstanceID == 0 || e.Generation != 1 || e.SourceOrdinal != 0 || e.NodeDomain != a.NodeDomain || e.VisibilityDomain != a.VisibilityDomain || e.Retired != retired || len(e.Live) != 1 || e.Live[0].PoolSlot != o.PoolSlot {
			t.Fatal("R64实际快照身份、退休或live目录不同", id, e)
		}
		r64CheckNodeWorld(t, id, e.NodeWorld, o)
		r64CheckParticle(t, id, e.Live[0].Particle, o, ages, ieee)
	}
}

func R64TestCheckPacket(t testing.TB, r *Renderer, packet rendering.SceneFramePacket, rt *R41VisibilityRuntime, o R64SizeOracle) R41VisibilityPacketFact {
	t.Helper()
	fact, err := R41TestInspectPacket(r, packet, rt)
	if err != nil || len(fact.Draws) != 2 || fact.Queue20 != 0 || fact.PRE2Stats.LiveParticles != 2 || fact.PRE2Stats.Draws != 2 || fact.PRE2Stats.Vertices != 8 || fact.PRE2Stats.Indices != 12 {
		t.Fatal("R64双实例实际packet目录不同", err, fact)
	}
	seen := map[uint64]bool{}
	for _, d := range fact.Draws {
		id := d.Model
		asset, ok := rt.assets[id]
		index := 0
		vertices := o.PlainVerticesBits
		if id == 102 {
			index, vertices = 1, o.MixedVerticesBits
		}
		if !ok || seen[id] || (id != 101 && id != 102) || d.Source != asset.SourceKey || d.Emitter.DefinitionKey != asset.PRE2.Info().Key || d.Emitter.Generation != 1 || d.Emitter.SourceOrdinal != 0 || d.Emitter.NodeDomain != asset.NodeDomain || d.Domain != asset.VisibilityDomain || d.Emitter.RuntimeFlags != o.RuntimeFlags[index] || len(d.Emitter.Live) != 1 || d.Emitter.Live[0].PoolSlot != o.PoolSlot || d.Descriptor != o.Descriptor || d.Binding.Texture != (AssetKey{2}) || d.Run == nil || d.Run.IndexCount != 6 || !d.Geometry.Valid() || !d.Image.Valid() || len(d.Push) != 96 || len(d.Vertices) != 4 || !reflect.DeepEqual(d.Indices, o.Indices[:]) {
			t.Fatal("R64真实来源／发射器／纹理／run不同", id, d)
		}
		seen[id] = true
		r64CheckParticle(t, id, d.Emitter.Live[0].Particle, o, o.BirthAgeBits, false)
		r64CheckNodeWorld(t, id, d.Emitter.NodeWorld, o)
		for i, vertex := range d.Vertices {
			for axis, value := range vertex.Position {
				if math.Float32bits(value) != r63Word(t, vertices[i][axis]) {
					t.Fatal("R64真实Head角点不是独立位型", id, i, axis, value)
				}
			}
			if [2]float32(vertex.UV0) != o.UV[i] || [3]float32(vertex.Normal) != ([3]float32{0, 0, 1}) || [4]float32(vertex.Color) != ([4]float32{1, 1, 1, 1}) {
				t.Fatal("R64真实UV／normal／颜色不同", id, i)
			}
		}
		for i, projection := range o.Projection {
			if binary.LittleEndian.Uint32(d.Push[i*4:]) != math.Float32bits(projection) {
				t.Fatal("R64真实投影push不同", id, i)
			}
		}
		if binary.LittleEndian.Uint32(d.Push[64:]) != o.AlphaRef || binary.LittleEndian.Uint32(d.Push[68:]) != o.PipelineFlags {
			t.Fatal("R64真实alpha／管线标志不同", id)
		}
	}
	rows := map[string]bool{}
	for _, row := range fact.Sorted {
		if row.Words[0] == 2 && (row.ID == "plain" || row.ID == "mixed") {
			if rows[row.ID] {
				t.Fatal("R64重复PRE2队列行", row.ID)
			}
			rows[row.ID] = true
		}
	}
	if !seen[101] || !seen[102] || !rows["plain"] || !rows["mixed"] {
		t.Fatal("R64两路未同时进入实际队列", seen, rows)
	}
	return fact
}

func r64Fixture(t testing.TB, o R64SizeOracle, ieee bool) (*Renderer, *fakeResources, *R41VisibilityRuntime) {
	t.Helper()
	assets := R64TestCompileAssets(t, o, ieee)
	s := testScene(9)
	s.DocID = "R64-PRE2-Size"
	s.ModelState.DocID = s.DocID
	s.Models = assets
	s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: assets[0].Key, ModelSourceKey: assets[0].SourceKey, World: o.PlainWorld, Appearance: classicFixtureAppearance()}, {ID: ObjectID{2, 1}, Asset: assets[1].Key, ModelSourceKey: assets[1].SourceKey, World: o.MixedWorld, Appearance: classicFixtureAppearance()}}
	r, resources := r13Open(t, s)
	if err := r.SetView(R64TestView(o, 2)); err != nil {
		t.Fatal(err)
	}
	R29TestObserveUVBindings(r)
	rt := R41TestNewRuntime(t, s.DocID, assets, R64TestObjects(o))
	R64TestWarm(t, rt, r, o)
	return r, resources, rt
}

func TestR64PRE2SizeConsumersAndIdentity(t *testing.T) {
	o := R64TestReadOracle(t)
	t.Run("finite_dual_space_packet_and_flight", func(t *testing.T) {
		r, resources, rt := r64Fixture(t, o, false)
		in := R63TestInput(t, rt, r)
		r64CheckLive(t, in.PRE2, rt, o, o.BirthAgeBits, false, false)
		oldSnapshot, oldInfo, oldRoot := in.PRE2, in.PRE2.Info(), rt.particles.System
		oldEmitters := r63SnapshotByModel(t, oldSnapshot)
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("R64实际双入口快照未接纳", err)
		}
		old := r13Freeze(t, r)
		oldFact := R64TestCheckPacket(t, r, old, rt, o)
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
		r64CheckLive(t, r63Snapshot(t, rt, r), rt, o, o.BirthAgeBits, false, false)
		R55TestGlobalStep(t, rt, .25)
		nextInput := R63TestInput(t, rt, r)
		r64CheckLive(t, nextInput.PRE2, rt, o, o.NextAgeBits, false, false)
		if err = r.PrepareModelFrame(nextInput); err != nil {
			t.Fatal("R64暖续态未被renderer接纳", err)
		}
		next := r13Freeze(t, r)
		nextFact, err := R41TestInspectPacket(r, next, rt)
		if err != nil || len(nextFact.Draws) != 2 || nextFact.PRE2SampleHash == oldFact.PRE2SampleHash {
			t.Fatal("R64新packet未携带实际续态", err, nextFact)
		}
		for _, d := range nextFact.Draws {
			if len(d.Emitter.Live) != 1 {
				t.Fatal("R64续态live不同", d.Model)
			}
			r64CheckParticle(t, d.Model, d.Emitter.Live[0].Particle, o, o.NextAgeBits, false)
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
		r64CheckLive(t, r63Snapshot(t, rt, r), rt, o, o.RetiredAgeBits, true, false)
		oldStamp := mdx.PRE2ClockStamp{DocID: oldInfo.DocID, Revision: oldInfo.Revision, TerrainOrder: oldInfo.TerrainOrder, SimulationRevision: oldInfo.SimulationRevision, SampleSerial: oldInfo.SampleSerial, StepSerial: oldInfo.StepSerial, PosePublishSerial: oldInfo.PosePublishSerial, CameraRevision: oldInfo.CameraRevision}
		oldAgain, err := oldRoot.Snapshot(mdx.PRE2SnapshotInput{Stamp: oldStamp})
		if err != nil || oldAgain.Info() != oldInfo || !reflect.DeepEqual(r63SnapshotByModel(t, oldAgain), oldEmitters) || oldSnapshot.Info() != oldInfo || !reflect.DeepEqual(r63SnapshotByModel(t, oldSnapshot), oldEmitters) || !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldRuns, old.Passes[0].Runs) {
			t.Fatal("R64暖候选或退休写回旧系统／flight", err)
		}
		for ref, vertices := range oldVertices {
			if !reflect.DeepEqual(vertices, resources.geometry[ref].vertices) || !reflect.DeepEqual(oldIndices[ref], resources.geometry[ref].indices) {
				t.Fatal("R64暖续态改写旧几何", ref)
			}
			if _, released := resources.retired[ref]; released {
				t.Fatal("R64旧flight完成前几何已退休", ref)
			}
		}
		r56Finish(t, r, old, oldFact)
		r56Finish(t, r, next, nextFact)
	})
	t.Run("ieee_positions_and_velocity_boundary", func(t *testing.T) {
		r, _, rt := r64Fixture(t, o, true)
		in := R63TestInput(t, rt, r)
		r64CheckLive(t, in.PRE2, rt, o, o.BirthAgeBits, false, true)
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("R64可信Position IEEE未进入renderer", err)
		}
		packet := r13Freeze(t, r)
		fact, err := R41TestInspectPacket(r, packet, rt)
		if err != nil || len(fact.Draws) != 2 || fact.PRE2Stats.LiveParticles != 2 || fact.PRE2Stats.Vertices != 8 || fact.PRE2Stats.Indices != 12 {
			t.Fatal("R64可信IEEE未到完整packet", err, fact)
		}
		for _, d := range fact.Draws {
			if len(d.Emitter.Live) != 1 || len(d.Vertices) != 4 || !reflect.DeepEqual(d.Indices, o.Indices[:]) || d.Run == nil || !d.Geometry.Valid() {
				t.Fatal("R64 IEEE丢失真实粒子或quad", d.Model)
			}
			r64CheckParticle(t, d.Model, d.Emitter.Live[0].Particle, o, o.BirthAgeBits, true)
		}
		r56Finish(t, r, packet, fact)
		badWorld := war3World(o.PlainWorld)
		badWorld[0] = float32(math.NaN())
		candidate, _ := r55BeginParticles(t, rt, r)
		if err := candidate.PublishParams(rt.particles.Keys[101], mdx.PRE2PublishInput{NodeDomain: rt.assets[101].NodeDomain, VisibilityDomain: rt.assets[101].VisibilityDomain, VisibilityPreF: true, Time: mdx.ClassicTime{Sequence: 0, FrameMS: 1000}, ModelWorld: badWorld, Camera: r.view.NativeCamera, Deltas: []mdx.PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: .5}}}); err == nil {
			t.Fatal("R64错误放宽外部WORLD")
		}
		badView := R64TestView(o, 3)
		badView.NativeCamera.Eye[0] = float32(math.NaN())
		if err := r.SetView(badView); !errors.Is(err, ErrInvalidInput) {
			t.Fatal("R64错误放宽外部相机", err)
		}
	})
}

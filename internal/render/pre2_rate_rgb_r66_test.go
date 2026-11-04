package render

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_enums"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 仅借用已有视图载体；本轮出生、颜色及三粒目录均来自独立表。
type R66RateRGBOracle struct {
	R64SizeOracle
	PlainSourceBytes, MixedSourceBytes                                                    int
	Random18                                                                              [2][3][6]string
	RandomFinalValue, RandomFinalIndices                                                  [2]string
	PoolProductBits, OldPoolProductBits                                                   string
	OldPoolLength, OldPoolCapacity, OldBirthCount                                         uint32
	SourceColorBits, ColorProductBits, StagePackedARGB, OldStagePackedARGB, VertexRGBBits string
	BirthAges, NextAges, RetiredAges                                                      [2][3]string
	NextStages, RetiredStages                                                             [2][3]uint32
	PoolSlots                                                                             [3]uint32
}

func R66TestReadOracle(t testing.TB) R66RateRGBOracle {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R66_EXPECTED_PATH")
	want, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r66-native-pre2-rate-rgb-20261030", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), want) {
		t.Fatal("R66缺唯一独立预期路径", err)
	}
	body, err := os.ReadFile(path)
	var o R66RateRGBOracle
	if err != nil || json.Unmarshal(body, &o) != nil || o.SchemaVersion != 1 || o.Policy != "r66-native-pre2-rate-rgb-independent-r0" || o.Version != "0.17.40" {
		t.Fatal("R66独立表无效", err)
	}
	keys := "0:0, InTan 0, OutTan 0, 500:0, InTan 0, OutTan 0, 700:16, InTan 0, OutTan 0, 1300:16, InTan 0, OutTan 0,"
	if o.PlainSource == "" || o.MixedSource == "" || o.PlainSource == o.MixedSource || len(o.PlainSource) != o.PlainSourceBytes || len(o.MixedSource) != o.MixedSourceBytes || strings.Count(o.PlainSource, "EmissionRate 4 { Hermite, "+keys+" }") != 1 || strings.Count(o.MixedSource, "EmissionRate 4 { Hermite, GlobalSeqId 1, "+keys+" }") != 1 {
		t.Fatal("R66完整双源、长度或动态轨不同")
	}
	if o.WarmFrames != ([3]int32{0, 500, 1000}) || o.WarmDeltas != ([3]float32{0, .5, .5}) || o.GlobalPeriods != ([2]uint32{1200, 3000}) || o.FinalGlobalPhases != ([2]uint32{400, 1000}) || o.InitialGlobal != 3000 || o.FinalPreviewGlobal != 4000 || o.CRTRandomDraws != ([8]uint32{41, 18467, 6334, 26500, 19169, 15724, 11478, 29358}) || o.InstanceSeeds != ([2]string{"18be6784", "2cd672ae"}) {
		t.Fatal("R66独立时钟或公开种子不同")
	}
	words := [2][3][6]string{
		{{"1d73048a", "4fa5ab64", "e7ad569a", "708dfbc1", "58cd272b", "1eabdb77"}, {"5a463fb0", "c4742da9", "97c2fdab", "c325c170", "518f9b4e", "5c11d891"}, {"e582217c", "e4806b4b", "0b98ca92", "f72d5d52", "25159a20", "7dba0ba9"}},
		{{"295a7089", "1da3a2c7", "f8bf97aa", "c32fd1af", "9d4c8e45", "6407c0da"}, {"36405df1", "dd7f810e", "c4367f9c", "b149780b", "10bb73bd", "2ae0e288"}, {"43503d8a", "c7e89743", "69489106", "f1054976", "34c4cd26", "534dd2f3"}},
	}
	if o.Random18 != words || o.RandomFinalValue != ([2]string{"7dba0ba9", "534dd2f3"}) || o.RandomFinalIndices != ([2]string{"2c34a4b8", "10a0a8c8"}) {
		t.Fatal("R66独立三出生随机词不同")
	}
	if o.ParameterBits != "40c00000" || o.OldParameterBits != "41800000" || o.PoolProductBits != "41dccccc" || o.OldPoolProductBits != "42933333" || o.OldPoolLength != 73 || o.OldPoolCapacity != 128 || o.OldBirthCount != 8 || o.SourceColorBits != "47800001" || o.ColorProductBits != "4b7f0002" || o.StagePackedARGB != "ff020202" || o.OldStagePackedARGB != "ff010101" || o.VertexRGBBits != "3c008081" {
		t.Fatal("R66独立Rate、pool或RGB位型不同")
	}
	if o.BirthAges != ([2][3]string{{"3f73048a", "3f463fb0", "3f02217c"}, {"3f5a7089", "3f405df1", "3f503d8a"}}) || o.NextAges != ([2][3]string{{"3f998245", "3f831fd8", "3f42217c"}, {"3f8d3844", "3f802ef8", "3f881ec5"}}) || o.RetiredAges != ([2][3]string{{"3fb98245", "3fa31fd8", "3f8110be"}, {"3fad3844", "3fa02ef8", "3fa81ec5"}}) || o.NextStages != ([2][3]uint32{{1, 1, 0}, {1, 1, 1}}) || o.RetiredStages != ([2][3]uint32{{1, 1, 1}, {1, 1, 1}}) || o.RuntimeFlags != ([2]uint32{0xa46, 0x846}) || o.PoolSlots != ([3]uint32{26, 25, 24}) || o.PoolLengthPerInstance != 27 || o.PoolCapacityPerInstance != 32 {
		t.Fatal("R66独立年龄、阶段或池不同")
	}
	if o.View != ([16]float32{0: 1, 5: 1, 10: -1, 14: -64, 15: 1}) || o.Projection != ([16]float32{0: .0625, 5: -.0625, 10: -1.0 / 1024, 15: 1}) || o.Eye != ([3]float32{0, -64, 0}) || o.Target != ([3]float32{}) || o.Direction != ([3]float32{0, 1, 0}) || o.Clear != ([4]float32{0, 0, 0, 1}) || o.Width != 512 || o.Height != 512 || o.PlainWorld != ([16]float32{0: 1, 5: 1, 10: 1, 12: -4, 13: 8, 15: 1}) || o.MixedWorld != ([16]float32{0: 1, 5: 1, 10: 1, 12: 4, 13: 8, 15: 1}) {
		t.Fatal("R66独立视图或对象世界不同")
	}
	if o.TextureRGBA != ([4]byte{255, 255, 255, 255}) || o.SamplerFlags != 2 || o.UV != ([4][2]float32{{0, 0}, {0, 1}, {1, 0}, {1, 1}}) || o.Indices != ([6]uint32{0, 1, 2, 3, 2, 1}) || o.Descriptor != ([6]uint32{11, 1, 0, 1, 0, 3}) || o.AlphaRef != 4 || o.PipelineFlags != 20 || o.QuarterTurnCosBits != "b33bbd2e" || o.QuarterTurnSinBits != "3f800000" || o.QuarterTurnZBits != "3f7fffff" {
		t.Fatal("R66独立纹理、材质或旋转不同")
	}
	plain := [4][3]string{{"c0880000", "41040000", "c2800000"}, {"c0880000", "40f80000", "c2800000"}, {"c0700000", "41040000", "c2800000"}, {"c0700000", "40f80000", "c2800000"}}
	mixed := [4][3]string{{"40700000", "41040000", "c2800000"}, {"40700000", "40f80000", "c2800000"}, {"40880000", "41040000", "c2800000"}, {"40880000", "40f80000", "c2800000"}}
	controls := []R63GravityControl{{"plain_color", [2]int{190, 126}, [4]byte{6, 6, 6, 255}, [4]byte{1, 1, 1, 0}}, {"mixed_color", [2]int{318, 126}, [4]byte{6, 6, 6, 255}, [4]byte{1, 1, 1, 0}}, {"plain_background", [2]int{184, 126}, [4]byte{0, 0, 0, 255}, [4]byte{1, 1, 1, 0}}, {"mixed_background", [2]int{312, 126}, [4]byte{0, 0, 0, 255}, [4]byte{1, 1, 1, 0}}}
	if o.PlainVerticesBits != plain || o.MixedVerticesBits != mixed || !reflect.DeepEqual(o.Controls, controls) || o.SceneCount != 1 || o.ImageCopyCount != 1 || o.CheckedPixels != 4 || o.NativePixelGold {
		t.Fatal("R66独立角点或两差异两背景控点不同")
	}
	return o
}

// 从完整MDL进入真实wire和两个不同原型；九个源分量逐项核对。
func R66TestCompileAssets(t testing.TB, o R66RateRGBOracle) []ModelAsset {
	t.Helper()
	plainWire, mixedWire := r30Wire(t, o.PlainSource, 800), r30Wire(t, o.MixedSource, 800)
	for i, wire := range [][]byte{plainWire, mixedWire} {
		model, err := mdx.ParseSourceWithObjectIDs(wire)
		if err != nil || len(model.ParticleEmitters2) != 1 {
			t.Fatal("R66真实wire缺唯一发射器", i, err)
		}
		e := model.ParticleEmitters2[0]
		global := int32(-1)
		if i == 1 {
			global = 1
		}
		if e.NodeIndex < 0 || e.NodeIndex >= len(model.Nodes) || model.Nodes[e.NodeIndex].Flags&0x20000 == 0 || (model.Nodes[e.NodeIndex].Flags&0x80000 != 0) != (i == 0) || e.Speed != 0 || e.Variation != 0 || e.Latitude != 0 || e.Gravity != 0 || e.Width != 0 || e.Length != 0 || e.LifeSpan != 4 || e.TimeMiddle != .25 || e.Squirt != 0 || e.FilterMode != 1 || e.HeadOrTail != 0 || e.SegmentAlphas != ([3]uint8{255, 255, 255}) || e.SegmentScaling != ([3]float32{.25, .25, .25}) || e.HeadIntervals != ([2][3]uint32{{0, 0, 0}, {0, 0, 0}}) || e.EmissionRateTrack == nil || e.EmissionRateTrack.Interpolation != 2 || e.EmissionRateTrack.GlobalSequence != global || len(e.EmissionRateTrack.Keys) != 4 {
			t.Fatal("R66真实wire资格或Rate轨不同", i, e)
		}
		for k, key := range e.EmissionRateTrack.Keys {
			if key.Frame != [4]int32{0, 500, 700, 1300}[k] || key.Value[0] != [4]float32{0, 0, 16, 16}[k] || key.InTan[0] != 0 || key.OutTan[0] != 0 {
				t.Fatal("R66实际Rate键或切线不同", i, k, key)
			}
		}
		for row, c := range e.SegmentColors {
			for channel, value := range c {
				if math.Float32bits(value) != r63Word(t, o.SourceColorBits) {
					t.Fatal("R66源九处RGB位型不同", i, row, channel, value)
				}
			}
		}
	}
	plain := r30Asset(t, plainWire, 201, false, true, false)
	mixed := R37TestCompileAsset(t, mixedWire, 202, false, true, true)
	mixed.VisibilityDomain = mdx.PRE2VisibilityGame
	mixed.SourceKey = GamePRE2VisibilitySourceKey(mixed.SourceKey)
	assets := []ModelAsset{plain, mixed}
	if plain.NodeDomain != mdx.ClassicNodeLegacy || plain.VisibilityDomain != mdx.PRE2VisibilityLegacy || plain.Ribbon != nil || mixed.NodeDomain != mdx.ClassicNodeGameArithmetic || mixed.VisibilityDomain != mdx.PRE2VisibilityGame || mixed.Ribbon == nil || mixed.NodePose == nil || plain.RuntimeSourceKey == mixed.RuntimeSourceKey || plain.PRE2.Info().Key == mixed.PRE2.Info().Key {
		t.Fatal("R66真实源、域、原型或混合入口不同")
	}
	if !reflect.DeepEqual(mixed.PRE2.GlobalSequences(), o.GlobalPeriods[:]) || !reflect.DeepEqual(mixed.Ribbon.GlobalSequences(), o.GlobalPeriods[:]) {
		t.Fatal("R66实际GLBS目录不同")
	}
	for i, asset := range assets {
		defs := asset.PRE2.PRE2Emitters()
		flags, workWant := uint32(0x206), uint64(160)
		if i == 1 {
			flags, workWant = 0x6, 416
		}
		if asset.PRE2.Info().SourceVersion != 800 || len(defs) != 1 || !defs[0].Head || defs[0].Tail || defs[0].NativeFlags != flags || defs[0].Rows != 1 || defs[0].Columns != 1 || defs[0].TextureID != 0 || defs[0].SourcePivot != ([3]float32{}) || defs[0].Material.DisableFlags != 11 || defs[0].Material.GXBlendMode != 3 {
			t.Fatal("R66实际Head／空间／加法材质不同", i, defs)
		}
		for phase, stage := range defs[0].Stages {
			if stage.Words[0] != 0 || stage.Words[1] != 0 || stage.Words[2] != 0 || stage.Words[3] != 0 || stage.Words[8] != 0 || stage.Words[12] != r63Word(t, o.StagePackedARGB) || stage.Words[13] != r63Word(t, o.StagePackedARGB) || stage.Words[18] != 0x3e800000 || stage.Words[19] != 0x3e800000 || stage.Words[20] != 0 {
				t.Fatal("R66真实构造RGB、alpha、梯度或scale不同", i, phase, stage)
			}
			if phase == 0 && (stage.Words[9] != 0x3f800000 || stage.Words[10] != 0 || stage.Words[11] != 0x3f800000) || phase == 1 && (stage.Words[9] != 0x3eaaaaab || stage.Words[10] != 0x3f800000 || stage.Words[11] != 0x40800000) {
				t.Fatal("R66实际两段年龄区间不同", i, phase, stage)
			}
		}
		work, err := asset.PRE2.QuoteVisibilityWork(asset.VisibilityDomain)
		if err != nil || work != workWant {
			t.Fatal("R66真实Rate轨单次工作报价不同", i, work, err)
		}
	}
	return assets
}

func r66CheckWorld(t testing.TB, id uint64, world mdx.ClassicMatrix48, o R66RateRGBOracle) {
	t.Helper()
	x := o.PlainWorld[12]
	if id == 102 {
		x = o.MixedWorld[12]
	}
	if math.Float32bits(world[0]) != r63Word(t, o.QuarterTurnCosBits) || math.Float32bits(world[1]) != r63Word(t, o.QuarterTurnSinBits) || world[2] != 0 || world[3] != -1 || math.Float32bits(world[4]) != r63Word(t, o.QuarterTurnCosBits) || world[5] != 0 || world[6] != 0 || world[7] != 0 || math.Float32bits(world[8]) != r63Word(t, o.QuarterTurnZBits) || world[9] != x || world[10] != 0 || world[11] != 8 {
		t.Fatal("R66实际NodeWorld不同", id, world)
	}
}

func r66CheckEmitter(t testing.TB, e mdx.PRE2EmitterSnapshot, rt *R41VisibilityRuntime, o R66RateRGBOracle, phase int, retired bool) {
	t.Helper()
	id := e.ModelInstanceID
	index := 0
	if id == 102 {
		index = 1
	} else if id != 101 {
		t.Fatal("R66多出实例", id)
	}
	a := rt.assets[id]
	if e.DefinitionKey != a.PRE2.Info().Key || e.EmitterInstanceID == 0 || e.Generation != 1 || e.SourceOrdinal != 0 || e.NodeDomain != a.NodeDomain || e.VisibilityDomain != a.VisibilityDomain || e.Retired != retired || len(e.Live) != 3 {
		t.Fatal("R66真实快照来源、代或live目录不同", id, e)
	}
	r66CheckWorld(t, id, e.NodeWorld, o)
	ages, stages := o.BirthAges, [2][3]uint32{}
	if phase == 1 {
		ages, stages = o.NextAges, o.NextStages
	} else if phase == 2 {
		ages, stages = o.RetiredAges, o.RetiredStages
	} else if phase != 0 {
		t.Fatal("R66阶段参数不同", phase)
	}
	for i, live := range e.Live {
		p := live.Particle
		position := [3]float32{}
		if id == 102 {
			position = [3]float32{4, 0, 8}
		}
		if live.PoolSlot != o.PoolSlots[i] || math.Float32bits(p.Age) != r63Word(t, ages[index][i]) || p.Stage != stages[index][i] || p.Position != position || p.Velocity != ([3]float32{}) {
			t.Fatal("R66真实三粒槽、年龄、阶段或P/V不同", id, i, live)
		}
	}
}

func r66CheckLive(t testing.TB, snapshot *mdx.PRE2RenderSnapshot, rt *R41VisibilityRuntime, o R66RateRGBOracle, phase int, retired bool) {
	t.Helper()
	for _, e := range r63SnapshotByModel(t, snapshot) {
		r66CheckEmitter(t, e, rt, o, phase, retired)
	}
}

// 三事件和全局Step均复用R63真实入口；本轮只适配六粒断言。
func R66TestWarm(t testing.TB, rt *R41VisibilityRuntime, r *Renderer, o R66RateRGBOracle) {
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
		t.Fatal("R66真实mixed controller时序不同")
	}
	for i, want := range o.FinalGlobalPhases {
		got, err := pub.GlobalFrame(uint32(i))
		if err != nil || got != want {
			t.Fatal("R66实际逐槽global不同", i, got, want, err)
		}
	}
	snapshot := r63Snapshot(t, rt, r)
	r66CheckLive(t, snapshot, rt, o, 0, false)
	for id, e := range r63SnapshotByModel(t, snapshot) {
		index := 0
		if id == 102 {
			index = 1
		}
		if e.RuntimeFlags != o.RuntimeFlags[index] {
			t.Fatal("R66实际发布标志不同", id, e.RuntimeFlags)
		}
	}
	cost := rt.particles.System.Cost()
	if rt.particles.StepSerial != 1 || cost.PrototypeCount != 2 || cost.ModelCount != 2 || cost.AllocatedParticles != 2*o.PoolCapacityPerInstance || cost.LiveParticles != 6 {
		t.Fatal("R66实际原型、池、六粒或Step序不同", cost, rt.particles.StepSerial)
	}
}

// 从冻结packet核三粒quad、真实run、颜色和纹理，不从实际值形成预期。
func R66TestCheckPacket(t testing.TB, r *Renderer, packet rendering.SceneFramePacket, rt *R41VisibilityRuntime, o R66RateRGBOracle, phase int) R41VisibilityPacketFact {
	t.Helper()
	fact, err := R41TestInspectPacket(r, packet, rt)
	if err != nil || len(fact.Draws) != 2 || fact.Queue20 != 0 || fact.PRE2Stats.LiveParticles != 6 || fact.PRE2Stats.Draws != 2 || fact.PRE2Stats.Vertices != 24 || fact.PRE2Stats.Indices != 36 {
		t.Fatal("R66双实例实际packet目录不同", err, fact)
	}
	seen := map[uint64]bool{}
	for _, d := range fact.Draws {
		id := d.Model
		asset, ok := rt.assets[id]
		index, vertices := 0, o.PlainVerticesBits
		if id == 102 {
			index, vertices = 1, o.MixedVerticesBits
		}
		if !ok || seen[id] || (id != 101 && id != 102) || d.Source != asset.SourceKey || d.Emitter.DefinitionKey != asset.PRE2.Info().Key || d.Emitter.Generation != 1 || d.Emitter.SourceOrdinal != 0 || d.Emitter.NodeDomain != asset.NodeDomain || d.Domain != asset.VisibilityDomain || phase == 0 && d.Emitter.RuntimeFlags != o.RuntimeFlags[index] || len(d.Emitter.Live) != 3 || d.Descriptor != o.Descriptor || d.Binding.Texture != (AssetKey{2}) || d.Run == nil || d.Run.IndexCount != 18 || !d.Geometry.Valid() || !d.Image.Valid() || len(d.Push) != 96 || len(d.Vertices) != 12 || len(d.Indices) != 18 {
			t.Fatal("R66真实来源／三粒／加法纹理run不同", id, d)
		}
		seen[id] = true
		r66CheckEmitter(t, d.Emitter, rt, o, phase, false)
		for i, vertex := range d.Vertices {
			corner := i % 4
			for axis, value := range vertex.Position {
				if math.Float32bits(value) != r63Word(t, vertices[corner][axis]) {
					t.Fatal("R66真实Head角点不同", id, i, axis, value)
				}
			}
			if [2]float32(vertex.UV0) != o.UV[corner] || [3]float32(vertex.Normal) != ([3]float32{0, 0, 1}) || math.Float32bits(vertex.Color[0]) != r63Word(t, o.VertexRGBBits) || math.Float32bits(vertex.Color[1]) != r63Word(t, o.VertexRGBBits) || math.Float32bits(vertex.Color[2]) != r63Word(t, o.VertexRGBBits) || vertex.Color[3] != 1 {
				t.Fatal("R66真实UV／RGB／alpha不同", id, i, vertex)
			}
		}
		for i, value := range d.Indices {
			if value != uint32(i/6*4)+o.Indices[i%6] {
				t.Fatal("R66实际三粒WORD顺序不同", id, i, value)
			}
		}
		for i, projection := range o.Projection {
			if binary.LittleEndian.Uint32(d.Push[i*4:]) != math.Float32bits(projection) {
				t.Fatal("R66真实投影push不同", id, i)
			}
		}
		if binary.LittleEndian.Uint32(d.Push[64:]) != o.AlphaRef || binary.LittleEndian.Uint32(d.Push[68:]) != o.PipelineFlags {
			t.Fatal("R66真实alpha／管线标志不同", id)
		}
	}
	rows := map[string]bool{}
	for _, row := range fact.Sorted {
		if row.Words[0] == 2 && (row.ID == "plain" || row.ID == "mixed") {
			if rows[row.ID] {
				t.Fatal("R66重复PRE2队列行", row.ID)
			}
			rows[row.ID] = true
		}
	}
	if !seen[101] || !seen[102] || !rows["plain"] || !rows["mixed"] {
		t.Fatal("R66两路未同时进入实际队列", seen, rows)
	}
	return fact
}

func r66Fixture(t testing.TB, o R66RateRGBOracle) (*Renderer, *fakeResources, *R41VisibilityRuntime) {
	t.Helper()
	assets := R66TestCompileAssets(t, o)
	s := testScene(9)
	s.DocID = "R66-PRE2-Rate-RGB"
	s.ModelState.DocID = s.DocID
	s.Textures[1].Levels[0].Pixels = append([]byte(nil), o.TextureRGBA[:]...)
	s.Models = assets
	s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: assets[0].Key, ModelSourceKey: assets[0].SourceKey, World: o.PlainWorld, Appearance: classicFixtureAppearance()}, {ID: ObjectID{2, 1}, Asset: assets[1].Key, ModelSourceKey: assets[1].SourceKey, World: o.MixedWorld, Appearance: classicFixtureAppearance()}}
	r, resources := r13Open(t, s)
	if err := r.SetView(R64TestView(o.R64SizeOracle, 2)); err != nil {
		t.Fatal(err)
	}
	R29TestObserveUVBindings(r)
	rt := R41TestNewRuntime(t, s.DocID, assets, R64TestObjects(o.R64SizeOracle))
	R66TestWarm(t, rt, r, o)
	return r, resources, rt
}

func TestR66PRE2RateRGBConsumersAndIdentity(t *testing.T) {
	o := R66TestReadOracle(t)
	t.Run("finite_dual_space_stage_packet_flight_retire", func(t *testing.T) {
		r, resources, rt := r66Fixture(t, o)
		in := R63TestInput(t, rt, r)
		r66CheckLive(t, in.PRE2, rt, o, 0, false)
		oldSnapshot, oldInfo, oldRoot := in.PRE2, in.PRE2.Info(), rt.particles.System
		oldEmitters := r63SnapshotByModel(t, oldSnapshot)
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("R66真实双入口快照未接纳", err)
		}
		old := r13Freeze(t, r)
		oldFact := R66TestCheckPacket(t, r, old, rt, o, 0)
		additive := false
		for _, p := range resources.pipelines {
			if p.PushBytes != 112 || len(p.Pipeline.ColorBlendAttachments) != 1 {
				continue
			}
			b := p.Pipeline.ColorBlendAttachments[0]
			if b.BlendEnable && b.SrcColorBlendFactor == gpu_enums.BlendFactorSrcAlpha && b.DstColorBlendFactor == gpu_enums.BlendFactorOne && p.Pipeline.Rasterization.FrontFace == gpu_enums.FrontFaceCounterClockwise && p.Pipeline.Rasterization.CullMode == gpu_enums.CullModeBackBit && !p.Pipeline.DepthStencil.DepthWriteEnable && p.Pipeline.DepthStencil.DepthCompareOp == gpu_enums.CompareOpLessOrEqual {
				additive = true
			}
		}
		if !additive {
			t.Fatal("R66实际资源未创建约定加法管线")
		}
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
		r66CheckLive(t, r63Snapshot(t, rt, r), rt, o, 0, false)
		R55TestGlobalStep(t, rt, .25)
		nextInput := R63TestInput(t, rt, r)
		r66CheckLive(t, nextInput.PRE2, rt, o, 1, false)
		if err = r.PrepareModelFrame(nextInput); err != nil {
			t.Fatal("R66真实stage续态未被renderer接纳", err)
		}
		next := r13Freeze(t, r)
		nextFact := R66TestCheckPacket(t, r, next, rt, o, 1)
		if nextFact.PRE2SampleHash == oldFact.PRE2SampleHash {
			t.Fatal("R66续态丢失实际粒子样本")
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
		r66CheckLive(t, r63Snapshot(t, rt, r), rt, o, 2, true)
		oldStamp := mdx.PRE2ClockStamp{DocID: oldInfo.DocID, Revision: oldInfo.Revision, TerrainOrder: oldInfo.TerrainOrder, SimulationRevision: oldInfo.SimulationRevision, SampleSerial: oldInfo.SampleSerial, StepSerial: oldInfo.StepSerial, PosePublishSerial: oldInfo.PosePublishSerial, CameraRevision: oldInfo.CameraRevision}
		oldAgain, err := oldRoot.Snapshot(mdx.PRE2SnapshotInput{Stamp: oldStamp})
		if err != nil || oldAgain.Info() != oldInfo || !reflect.DeepEqual(r63SnapshotByModel(t, oldAgain), oldEmitters) || oldSnapshot.Info() != oldInfo || !reflect.DeepEqual(r63SnapshotByModel(t, oldSnapshot), oldEmitters) || !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldRuns, old.Passes[0].Runs) {
			t.Fatal("R66暖续态或退休写回旧系统／flight", err)
		}
		for ref, vertices := range oldVertices {
			if !reflect.DeepEqual(vertices, resources.geometry[ref].vertices) || !reflect.DeepEqual(oldIndices[ref], resources.geometry[ref].indices) {
				t.Fatal("R66暖续态改写旧几何", ref)
			}
			if _, released := resources.retired[ref]; released {
				t.Fatal("R66旧flight完成前几何已退休", ref)
			}
		}
		r56Finish(t, r, old, oldFact)
		r56Finish(t, r, next, nextFact)
	})
}

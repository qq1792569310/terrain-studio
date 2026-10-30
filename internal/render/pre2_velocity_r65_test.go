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

// 继承已用时钟与视图载体，速度和来源正文只取本轮事前独立表。
type R65VelocityOracle struct {
	R64SizeOracle
	PlainSourceBytes, MixedSourceBytes                                              int
	PlainIEEESourceBytes, MixedIEEESourceBytes                                      int
	RandomWords                                                                     [2][6]string
	MixedRandom6Bits, MixedProductBits, MixedLocalSpeedBits, OldMixedLocalSpeedBits string
	PlainVelocityBits, MixedVelocityBits                                            [3]string
	OldPlainPositionBits, OldPlainVelocityBits                                      [3]string
	OldMixedVelocityBits                                                            [3]string
	NextPositionZBits, RetiredPositionZBits                                         [2]string
}

func R65TestReadOracle(t testing.TB) R65VelocityOracle {
	t.Helper()
	path := os.Getenv("TERRAIN_V3_R65_EXPECTED_PATH")
	want, err := filepath.Abs(filepath.Join("..", "..", "tmp", "r65-native-pre2-velocity-20261030", "b", "gpu-expected-r0.json"))
	if err != nil || !filepath.IsAbs(path) || !strings.EqualFold(filepath.Clean(path), want) {
		t.Fatal("R65缺唯一独立预期路径", err)
	}
	body, err := os.ReadFile(path)
	var o R65VelocityOracle
	if err != nil || json.Unmarshal(body, &o) != nil || o.SchemaVersion != 1 || o.Policy != "r65-native-pre2-velocity-independent-r0" || o.Version != "0.17.39" {
		t.Fatal("R65独立表无效", err)
	}
	keys := "0:8, InTan 0, OutTan 0, 2000:8, InTan 0, OutTan 0,"
	speedTrack := "Speed 2 { Hermite, " + keys + " }"
	variationTrack := "Variation 2 { Hermite, GlobalSeqId 1, " + keys + " }"
	maximum := "3.4028234663852886e38"
	plainIEEE := strings.Replace(strings.Replace(o.PlainSource, speedTrack, "static Speed 2,", 1), "static Variation 0,", "static Variation "+maximum+",", 1)
	mixedIEEE := strings.Replace(strings.Replace(o.MixedSource, "static Speed 1,", "static Speed 2,", 1), variationTrack, "static Variation "+maximum+",", 1)
	if o.PlainSource == "" || o.MixedSource == "" || o.PlainSource == o.MixedSource || len(o.PlainSource) != o.PlainSourceBytes || len(o.MixedSource) != o.MixedSourceBytes || len(o.PlainIEEESource) != o.PlainIEEESourceBytes || len(o.MixedIEEESource) != o.MixedIEEESourceBytes || strings.Count(o.PlainSource, speedTrack) != 1 || strings.Count(o.MixedSource, variationTrack) != 1 || strings.Count(o.PlainSource, "static Variation 0,") != 1 || strings.Count(o.MixedSource, "static Speed 1,") != 1 || o.PlainIEEESource != plainIEEE || o.MixedIEEESource != mixedIEEE {
		t.Fatal("R65有限源或独立IEEE源不同")
	}
	if o.WarmFrames != ([3]int32{0, 500, 1000}) || o.WarmDeltas != ([3]float32{0, .5, .5}) || o.GlobalPeriods != ([2]uint32{1200, 3000}) || o.FinalGlobalPhases != ([2]uint32{400, 1000}) || o.InitialGlobal != 3000 || o.FinalPreviewGlobal != 4000 || o.CRTRandomDraws != ([8]uint32{41, 18467, 6334, 26500, 19169, 15724, 11478, 29358}) || o.InstanceSeeds != ([2]string{"18be6784", "2cd672ae"}) || o.RandomWords != ([2][6]string{{"1d73048a", "4fa5ab64", "e7ad569a", "708dfbc1", "58cd272b", "1eabdb77"}, {"295a7089", "1da3a2c7", "f8bf97aa", "c32fd1af", "9d4c8e45", "6407c0da"}}) {
		t.Fatal("R65独立时钟或六词前提不同")
	}
	if o.ParameterBits != "40400000" || o.OldParameterBits != "41000000" || o.MixedRandom6Bits != "bf707e4c" || o.MixedProductBits != "c0345eb9" || o.MixedLocalSpeedBits != "bfe8bd72" || o.OldMixedLocalSpeedBits != "c0d07e4c" || o.PlainPositionBits != ([3]string{"00000000", "00000000", "3fc00000"}) || o.PlainVelocityBits != ([3]string{"00000000", "00000000", "40400000"}) || o.MixedPositionBits != ([3]string{"40800000", "00000000", "40e2e852"}) || o.MixedVelocityBits != ([3]string{"00000000", "00000000", "bfe8bd71"}) || o.OldPlainPositionBits != ([3]string{"00000000", "00000000", "40800000"}) || o.OldPlainVelocityBits != ([3]string{"00000000", "00000000", "41000000"}) || o.OldMixedPositionBits != ([3]string{"40800000", "00000000", "4097c0da"}) || o.OldMixedVelocityBits != ([3]string{"00000000", "00000000", "c0d07e4b"}) {
		t.Fatal("R65独立新旧速度或出生位置不同")
	}
	if o.NextPositionZBits != ([2]string{"40100000", "40d45c7b"}) || o.RetiredPositionZBits != ([2]string{"40400000", "40c5d0a4"}) || o.BirthAgeBits != ([2]string{"3f73048a", "3f5a7089"}) || o.NextAgeBits != ([2]string{"3f998245", "3f8d3844"}) || o.RetiredAgeBits != ([2]string{"3fb98245", "3fad3844"}) || o.RuntimeFlags != ([2]uint32{0xa46, 0x846}) || o.PoolSlot != 8 || o.PoolLengthPerInstance != 9 || o.PoolCapacityPerInstance != 16 || o.QuarterTurnCosBits != "b33bbd2e" || o.QuarterTurnSinBits != "3f800000" || o.QuarterTurnZBits != "3f7fffff" {
		t.Fatal("R65独立续态、池或旋转前提不同")
	}
	if o.View != ([16]float32{0: 1, 5: 1, 10: -1, 14: -64, 15: 1}) || o.Projection != ([16]float32{0: .0625, 5: -.0625, 10: -1.0 / 1024, 15: 1}) || o.Eye != ([3]float32{0, -64, 0}) || o.Target != ([3]float32{}) || o.Direction != ([3]float32{0, 1, 0}) || o.Clear != ([4]float32{0, 0, 0, 1}) || o.Width != 512 || o.Height != 512 || o.PlainWorld != ([16]float32{0: 1, 5: 1, 10: 1, 12: -4, 13: 8, 15: 1}) || o.MixedWorld != ([16]float32{0: 1, 5: 1, 10: 1, 12: 4, 13: 8, 15: 1}) {
		t.Fatal("R65独立视图或对象世界不同")
	}
	if o.TextureRGBA != ([4]byte{220, 20, 30, 255}) || o.SamplerFlags != 2 || o.UV != ([4][2]float32{{0, 0}, {0, 1}, {1, 0}, {1, 1}}) || o.Indices != ([6]uint32{0, 1, 2, 3, 2, 1}) || o.Descriptor != ([6]uint32{11, 1, 0, 1, 0, 2}) || o.AlphaRef != 4 || o.PipelineFlags != 20 {
		t.Fatal("R65独立纹理或材质不同")
	}
	plain := [4][3]string{{"c0880000", "411c0000", "c2800000"}, {"c0880000", "41140000", "c2800000"}, {"c0700000", "411c0000", "c2800000"}, {"c0700000", "41140000", "c2800000"}}
	mixed := [4][3]string{{"40700000", "40eae852", "c2800000"}, {"40700000", "40dae852", "c2800000"}, {"40880000", "40eae852", "c2800000"}, {"40880000", "40dae852", "c2800000"}}
	oldPlain := [4][3]string{{"c0880000", "41440000", "c2800000"}, {"c0880000", "413c0000", "c2800000"}, {"c0700000", "41440000", "c2800000"}, {"c0700000", "413c0000", "c2800000"}}
	oldMixed := [4][3]string{{"40700000", "409fc0da", "c2800000"}, {"40700000", "408fc0da", "c2800000"}, {"40880000", "409fc0da", "c2800000"}, {"40880000", "408fc0da", "c2800000"}}
	controls := []R63GravityControl{{"plain_new", [2]int{191, 102}, [4]byte{220, 20, 30, 255}, [4]byte{1, 1, 1, 0}}, {"plain_old", [2]int{191, 62}, [4]byte{0, 0, 0, 255}, [4]byte{1, 1, 1, 0}}, {"mixed_new", [2]int{319, 141}, [4]byte{220, 20, 30, 255}, [4]byte{1, 1, 1, 0}}, {"mixed_old", [2]int{319, 178}, [4]byte{0, 0, 0, 255}, [4]byte{1, 1, 1, 0}}}
	if o.PlainVerticesBits != plain || o.MixedVerticesBits != mixed || o.OldPlainVerticesBits != oldPlain || o.OldMixedVerticesBits != oldMixed || !reflect.DeepEqual(o.Controls, controls) || o.SceneCount != 1 || o.ImageCopyCount != 1 || o.CheckedPixels != 4 || o.NativePixelGold {
		t.Fatal("R65独立角点或四控点不同")
	}
	return o
}

func R65TestCompileAssets(t testing.TB, o R65VelocityOracle, ieee bool) []ModelAsset {
	t.Helper()
	plainSource, mixedSource := o.PlainSource, o.MixedSource
	if ieee {
		plainSource, mixedSource = o.PlainIEEESource, o.MixedIEEESource
	}
	plainWire, mixedWire := r30Wire(t, plainSource, 800), r30Wire(t, mixedSource, 800)
	for i, wire := range [][]byte{plainWire, mixedWire} {
		model, err := mdx.ParseSourceWithObjectIDs(wire)
		if err != nil || len(model.ParticleEmitters2) != 1 {
			t.Fatal("R65实际wire没有唯一发射器", i, err)
		}
		emitter := model.ParticleEmitters2[0]
		if emitter.NodeIndex < 0 || emitter.NodeIndex >= len(model.Nodes) || model.Nodes[emitter.NodeIndex].Flags&0x20000 == 0 || emitter.Latitude != 0 || emitter.Width != 0 || emitter.Length != 0 || emitter.Gravity != 0 {
			t.Fatal("R65实际LineEmitter／零角与位置前提不同", i, emitter)
		}
		if ieee {
			if emitter.Speed != 2 || emitter.Variation != math.MaxFloat32 || emitter.SpeedTrack != nil || emitter.VariationTrack != nil {
				t.Fatal("R65 IEEE源不是有限静态参数", i, emitter)
			}
		} else if i == 0 {
			if emitter.SpeedTrack == nil || emitter.VariationTrack != nil || emitter.Variation != 0 {
				t.Fatal("R65纯效果不是Speed动态源", emitter)
			}
		} else if emitter.Speed != 1 || emitter.SpeedTrack != nil || emitter.VariationTrack == nil {
			t.Fatal("R65混合效果不是Variation动态源", emitter)
		}
	}
	plain := r30Asset(t, plainWire, 201, false, true, false)
	mixed := R37TestCompileAsset(t, mixedWire, 202, false, true, true)
	mixed.VisibilityDomain = mdx.PRE2VisibilityGame
	mixed.SourceKey = GamePRE2VisibilitySourceKey(mixed.SourceKey)
	assets := []ModelAsset{plain, mixed}
	if plain.NodeDomain != mdx.ClassicNodeLegacy || plain.VisibilityDomain != mdx.PRE2VisibilityLegacy || plain.Ribbon != nil || mixed.NodeDomain != mdx.ClassicNodeGameArithmetic || mixed.VisibilityDomain != mdx.PRE2VisibilityGame || mixed.Ribbon == nil || mixed.NodePose == nil || plain.RuntimeSourceKey == mixed.RuntimeSourceKey || plain.PRE2.Info().Key == mixed.PRE2.Info().Key {
		t.Fatal("R65实际源、域、原型或混合入口不同")
	}
	if !reflect.DeepEqual(mixed.PRE2.GlobalSequences(), o.GlobalPeriods[:]) || !reflect.DeepEqual(mixed.Ribbon.GlobalSequences(), o.GlobalPeriods[:]) {
		t.Fatal("R65实际GLBS目录不同")
	}
	for i, asset := range assets {
		d := asset.PRE2.PRE2Emitters()
		wantFlags := uint32(0x206)
		if i == 1 {
			wantFlags = 0x6
		}
		if asset.PRE2.Info().SourceVersion != 800 || len(d) != 1 || !d[0].Head || d[0].Tail || d[0].NativeFlags != wantFlags || d[0].Rows != 1 || d[0].Columns != 1 || d[0].TextureID != 0 || d[0].SourcePivot != ([3]float32{}) || d[0].Stages[0].Words[8] != 0 || d[0].Stages[0].Words[18] != 0x3e800000 || d[0].Material.DisableFlags != 11 || d[0].Material.GXBlendMode != 2 {
			t.Fatal("R65实际Head／空间／stage／材质源前提不同", d)
		}
		work, err := asset.PRE2.QuoteVisibilityWork(asset.VisibilityDomain)
		// R66公共Rate计入每个三键轨的128+8×3，IEEE仍只去掉原速度轨工作。
		wantWork := uint64(296)
		if i == 1 {
			wantWork = 552
		}
		if ieee {
			wantWork -= 144
		}
		if err != nil || work != wantWork {
			t.Fatal("R65真实单次PRE2采样工作报价不同", i, work, err)
		}
	}
	return assets
}

func r65CheckNodeWorld(t testing.TB, id uint64, world mdx.ClassicMatrix48, o R65VelocityOracle) {
	t.Helper()
	x := o.PlainWorld[12]
	if id == 102 {
		x = o.MixedWorld[12]
	}
	if math.Float32bits(world[0]) != r63Word(t, o.QuarterTurnCosBits) || math.Float32bits(world[1]) != r63Word(t, o.QuarterTurnSinBits) || world[2] != 0 || world[3] != -1 || math.Float32bits(world[4]) != r63Word(t, o.QuarterTurnCosBits) || world[5] != 0 || world[6] != 0 || world[7] != 0 || math.Float32bits(world[8]) != r63Word(t, o.QuarterTurnZBits) || world[9] != x || world[10] != 0 || world[11] != 8 {
		t.Fatal("R65实际节点世界与独立位型不同", id, world)
	}
}

// phase为出生、下一次实际运动、退休运动；所有位字事前固定。
func r65CheckParticle(t testing.TB, id uint64, p mdx.PRE2Particle, o R65VelocityOracle, phase int, ieee bool) {
	t.Helper()
	index := 0
	position, velocity := o.PlainPositionBits, o.PlainVelocityBits
	if id == 102 {
		index, position, velocity = 1, o.MixedPositionBits, o.MixedVelocityBits
	}
	ages := o.BirthAgeBits
	if phase == 1 {
		ages, position[2] = o.NextAgeBits, o.NextPositionZBits[index]
	}
	if phase == 2 {
		ages, position[2] = o.RetiredAgeBits, o.RetiredPositionZBits[index]
	}
	if p.Stage != 0 || math.Float32bits(p.Age) != r63Word(t, ages[index]) {
		t.Fatal("R65真实年龄或stage不同", id, p)
	}
	if ieee {
		if id == 101 {
			if !math.IsNaN(float64(p.Velocity[0])) || !math.IsNaN(float64(p.Velocity[1])) || !math.IsInf(float64(p.Velocity[2]), -1) || !math.IsNaN(float64(p.Position[0])) || !math.IsNaN(float64(p.Position[1])) || !math.IsInf(float64(p.Position[2]), -1) {
				t.Fatal("R65 ModelSpace速度与位置IEEE类别不同", p)
			}
		} else {
			for i := 0; i < 3; i++ {
				if !math.IsNaN(float64(p.Velocity[i])) || !math.IsNaN(float64(p.Position[i])) {
					t.Fatal("R65 w0后速度与位置IEEE类别不同", i, p)
				}
			}
		}
		return
	}
	for i, vector := range [2][3]float32{p.Position, p.Velocity} {
		want := position
		if i == 1 {
			want = velocity
		}
		for axis, v := range vector {
			bits := r63Word(t, want[axis])
			if bits == 0 && v == 0 {
				continue
			}
			if math.Float32bits(v) != bits {
				t.Fatal("R65真实P／V不同", id, i, axis, v, want[axis])
			}
		}
	}
}

func r65CheckLive(t testing.TB, snapshot *mdx.PRE2RenderSnapshot, rt *R41VisibilityRuntime, o R65VelocityOracle, phase int, retired, ieee bool) {
	t.Helper()
	for id, e := range r63SnapshotByModel(t, snapshot) {
		a := rt.assets[id]
		if e.DefinitionKey != a.PRE2.Info().Key || e.EmitterInstanceID == 0 || e.Generation != 1 || e.SourceOrdinal != 0 || e.NodeDomain != a.NodeDomain || e.VisibilityDomain != a.VisibilityDomain || e.Retired != retired || len(e.Live) != 1 || e.Live[0].PoolSlot != o.PoolSlot {
			t.Fatal("R65实际快照身份、退休或live目录不同", id, e)
		}
		r65CheckNodeWorld(t, id, e.NodeWorld, o)
		r65CheckParticle(t, id, e.Live[0].Particle, o, phase, ieee)
	}
}

func R65TestCheckPacket(t testing.TB, r *Renderer, packet rendering.SceneFramePacket, rt *R41VisibilityRuntime, o R65VelocityOracle) R41VisibilityPacketFact {
	t.Helper()
	fact, err := R41TestInspectPacket(r, packet, rt)
	if err != nil || len(fact.Draws) != 2 || fact.Queue20 != 0 || fact.PRE2Stats.LiveParticles != 2 || fact.PRE2Stats.Draws != 2 || fact.PRE2Stats.Vertices != 8 || fact.PRE2Stats.Indices != 12 {
		t.Fatal("R65双实例实际packet目录不同", err, fact)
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
			t.Fatal("R65真实来源／发射器／纹理／run不同", id, d)
		}
		seen[id] = true
		r65CheckParticle(t, id, d.Emitter.Live[0].Particle, o, 0, false)
		r65CheckNodeWorld(t, id, d.Emitter.NodeWorld, o)
		for i, vertex := range d.Vertices {
			for axis, value := range vertex.Position {
				if math.Float32bits(value) != r63Word(t, vertices[i][axis]) {
					t.Fatal("R65真实Head角点不是独立位型", id, i, axis, value)
				}
			}
			if [2]float32(vertex.UV0) != o.UV[i] || [3]float32(vertex.Normal) != ([3]float32{0, 0, 1}) || [4]float32(vertex.Color) != ([4]float32{1, 1, 1, 1}) {
				t.Fatal("R65真实UV／normal／颜色不同", id, i)
			}
		}
		for i, projection := range o.Projection {
			if binary.LittleEndian.Uint32(d.Push[i*4:]) != math.Float32bits(projection) {
				t.Fatal("R65真实投影push不同", id, i)
			}
		}
		if binary.LittleEndian.Uint32(d.Push[64:]) != o.AlphaRef || binary.LittleEndian.Uint32(d.Push[68:]) != o.PipelineFlags {
			t.Fatal("R65真实alpha／管线标志不同", id)
		}
	}
	rows := map[string]bool{}
	for _, row := range fact.Sorted {
		if row.Words[0] == 2 && (row.ID == "plain" || row.ID == "mixed") {
			if rows[row.ID] {
				t.Fatal("R65重复PRE2队列行", row.ID)
			}
			rows[row.ID] = true
		}
	}
	if !seen[101] || !seen[102] || !rows["plain"] || !rows["mixed"] {
		t.Fatal("R65两路未同时进入实际队列", seen, rows)
	}
	return fact
}

func r65Fixture(t testing.TB, o R65VelocityOracle, ieee bool) (*Renderer, *fakeResources, *R41VisibilityRuntime) {
	t.Helper()
	assets := R65TestCompileAssets(t, o, ieee)
	s := testScene(9)
	s.DocID = "R65-PRE2-Velocity"
	s.ModelState.DocID = s.DocID
	s.Models = assets
	s.Objects = []Object{{ID: ObjectID{1, 1}, Asset: assets[0].Key, ModelSourceKey: assets[0].SourceKey, World: o.PlainWorld, Appearance: classicFixtureAppearance()}, {ID: ObjectID{2, 1}, Asset: assets[1].Key, ModelSourceKey: assets[1].SourceKey, World: o.MixedWorld, Appearance: classicFixtureAppearance()}}
	r, resources := r13Open(t, s)
	if err := r.SetView(R64TestView(o.R64SizeOracle, 2)); err != nil {
		t.Fatal(err)
	}
	R29TestObserveUVBindings(r)
	rt := R41TestNewRuntime(t, s.DocID, assets, R64TestObjects(o.R64SizeOracle))
	R64TestWarm(t, rt, r, o.R64SizeOracle)
	return r, resources, rt
}

func TestR65PRE2VelocityConsumersAndIdentity(t *testing.T) {
	o := R65TestReadOracle(t)
	t.Run("finite_dual_space_packet_and_flight", func(t *testing.T) {
		r, resources, rt := r65Fixture(t, o, false)
		in := R63TestInput(t, rt, r)
		r65CheckLive(t, in.PRE2, rt, o, 0, false, false)
		oldSnapshot, oldInfo, oldRoot := in.PRE2, in.PRE2.Info(), rt.particles.System
		oldEmitters := r63SnapshotByModel(t, oldSnapshot)
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("R65实际双入口快照未接纳", err)
		}
		old := r13Freeze(t, r)
		oldFact := R65TestCheckPacket(t, r, old, rt, o)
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
		r65CheckLive(t, r63Snapshot(t, rt, r), rt, o, 0, false, false)
		R55TestGlobalStep(t, rt, .25)
		nextInput := R63TestInput(t, rt, r)
		r65CheckLive(t, nextInput.PRE2, rt, o, 1, false, false)
		if err = r.PrepareModelFrame(nextInput); err != nil {
			t.Fatal("R65暖续态未被renderer接纳", err)
		}
		next := r13Freeze(t, r)
		nextFact, err := R41TestInspectPacket(r, next, rt)
		if err != nil || len(nextFact.Draws) != 2 || nextFact.PRE2SampleHash == oldFact.PRE2SampleHash {
			t.Fatal("R65新packet未携带实际续态", err, nextFact)
		}
		for _, d := range nextFact.Draws {
			if len(d.Emitter.Live) != 1 {
				t.Fatal("R65续态live不同", d.Model)
			}
			r65CheckParticle(t, d.Model, d.Emitter.Live[0].Particle, o, 1, false)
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
		r65CheckLive(t, r63Snapshot(t, rt, r), rt, o, 2, true, false)
		oldStamp := mdx.PRE2ClockStamp{DocID: oldInfo.DocID, Revision: oldInfo.Revision, TerrainOrder: oldInfo.TerrainOrder, SimulationRevision: oldInfo.SimulationRevision, SampleSerial: oldInfo.SampleSerial, StepSerial: oldInfo.StepSerial, PosePublishSerial: oldInfo.PosePublishSerial, CameraRevision: oldInfo.CameraRevision}
		oldAgain, err := oldRoot.Snapshot(mdx.PRE2SnapshotInput{Stamp: oldStamp})
		if err != nil || oldAgain.Info() != oldInfo || !reflect.DeepEqual(r63SnapshotByModel(t, oldAgain), oldEmitters) || oldSnapshot.Info() != oldInfo || !reflect.DeepEqual(r63SnapshotByModel(t, oldSnapshot), oldEmitters) || !bytes.Equal(oldPush, old.Passes[0].Push) || !reflect.DeepEqual(oldRuns, old.Passes[0].Runs) {
			t.Fatal("R65暖候选或退休写回旧系统／flight", err)
		}
		for ref, vertices := range oldVertices {
			if !reflect.DeepEqual(vertices, resources.geometry[ref].vertices) || !reflect.DeepEqual(oldIndices[ref], resources.geometry[ref].indices) {
				t.Fatal("R65暖续态改写旧几何", ref)
			}
			if _, released := resources.retired[ref]; released {
				t.Fatal("R65旧flight完成前几何已退休", ref)
			}
		}
		r56Finish(t, r, old, oldFact)
		r56Finish(t, r, next, nextFact)
	})
	t.Run("ieee_velocity_source_boundary", func(t *testing.T) {
		r, _, rt := r65Fixture(t, o, true)
		in := R63TestInput(t, rt, r)
		r65CheckLive(t, in.PRE2, rt, o, 0, false, true)
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal("R65可信Velocity IEEE未进入renderer", err)
		}
		packet := r13Freeze(t, r)
		fact, err := R41TestInspectPacket(r, packet, rt)
		if err != nil || len(fact.Draws) != 2 || fact.PRE2Stats.LiveParticles != 2 || fact.PRE2Stats.Vertices != 8 || fact.PRE2Stats.Indices != 12 {
			t.Fatal("R65可信IEEE未到完整packet", err, fact)
		}
		for _, d := range fact.Draws {
			asset, ok := rt.assets[d.Model]
			if !ok || d.Source != asset.SourceKey || d.Emitter.DefinitionKey != asset.PRE2.Info().Key || d.Emitter.Generation != 1 || d.Emitter.SourceOrdinal != 0 || len(d.Emitter.Live) != 1 || len(d.Vertices) != 4 || !reflect.DeepEqual(d.Indices, o.Indices[:]) || d.Run == nil || !d.Geometry.Valid() || !d.Image.Valid() || len(d.Push) != 96 || d.Descriptor != o.Descriptor {
				t.Fatal("R65 IEEE丢失真实源、粒子或quad", d.Model)
			}
			r65CheckParticle(t, d.Model, d.Emitter.Live[0].Particle, o, 0, true)
			r65CheckNodeWorld(t, d.Model, d.Emitter.NodeWorld, o)
			for i, vertex := range d.Vertices {
				for _, v := range vertex.Position {
					if !math.IsNaN(float64(v)) {
						t.Fatal("R65可信IEEE未到quad", d.Model, i, vertex.Position)
					}
				}
				if [2]float32(vertex.UV0) != o.UV[i] || [4]float32(vertex.Color) != ([4]float32{1, 1, 1, 1}) {
					t.Fatal("R65 IEEE quad的UV／颜色不同", d.Model, i)
				}
			}
			for i, projection := range o.Projection {
				if binary.LittleEndian.Uint32(d.Push[i*4:]) != math.Float32bits(projection) {
					t.Fatal("R65 IEEE真实投影push不同", d.Model, i)
				}
			}
			if binary.LittleEndian.Uint32(d.Push[64:]) != o.AlphaRef || binary.LittleEndian.Uint32(d.Push[68:]) != o.PipelineFlags {
				t.Fatal("R65 IEEE材质push不同", d.Model)
			}
		}
		r56Finish(t, r, packet, fact)
		badWorld := war3World(o.PlainWorld)
		badWorld[0] = float32(math.NaN())
		candidate, _ := r55BeginParticles(t, rt, r)
		if err := candidate.PublishParams(rt.particles.Keys[101], mdx.PRE2PublishInput{NodeDomain: rt.assets[101].NodeDomain, VisibilityDomain: rt.assets[101].VisibilityDomain, VisibilityPreF: true, Time: mdx.ClassicTime{Sequence: 0, FrameMS: 1000}, ModelWorld: badWorld, Camera: r.view.NativeCamera, Deltas: []mdx.PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: .5}}}); err == nil {
			t.Fatal("R65错误放宽外部WORLD")
		}
		badView := R64TestView(o.R64SizeOracle, 3)
		badView.NativeCamera.Eye[0] = float32(math.NaN())
		if err := r.SetView(badView); !errors.Is(err, ErrInvalidInput) {
			t.Fatal("R65错误放宽外部相机", err)
		}
	})
}

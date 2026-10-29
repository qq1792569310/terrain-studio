package render

import (
	"crypto/sha256"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r53RenderRingExpected struct {
	Capacity, Head, Tail, IndexCount, VertexCount, RuntimeFlags uint32
	WORD                                                        []uint16
	LivePositions                                               [][3]float32
	RemainingZeroVertices                                       int
}

type r53RenderOverride struct {
	StepIndex             int
	Accepted, BeforeTick  bool
	Error                 string
	AlphaByte, PackedARGB uint32
	TickCalls             int
	Ring                  r53RenderRingExpected
}

type r53RenderExpected struct {
	SchemaVersion      int
	Policy             string
	R43Overrides       map[string]r53RenderOverride
	PublicationWitness struct {
		SequenceStart, SequenceEnd       int32
		KeyFrames                        [2]int32
		KeyValues                        [2]float32
		Interpolation                    uint32
		GlobalSequence                   int32
		AllTangentsZero                  bool
		Frames                           [3]int32
		Ticks                            [3]uint32
		Increments                       [3]int32
		WorldX                           [3]float32
		RGB                              uint32
		GameAlpha, LegacyAlpha           [3]uint32
		GamePackedARGB, LegacyPackedARGB uint32
	}
}

func r53RenderOracle(t testing.TB) r53RenderExpected {
	t.Helper()
	body, err := os.ReadFile(os.Getenv("R53_ALPHA_EXPECTED"))
	var o r53RenderExpected
	if err != nil || json.Unmarshal(body, &o) != nil || o.SchemaVersion != 1 || o.Policy != "r53-game-ribb-alpha-independent-r0" || len(o.R43Overrides) != 4 {
		t.Fatal("R53共同独立预期缺失或格式不同", err)
	}
	return o
}

// R43旧失败源只替换本次已证的接纳步骤；独立新环预期不改历史gold。
func r53CheckRenderOverride(t testing.TB, snapshot *mdx.RibbonRenderSnapshot, w r53RenderOverride) {
	t.Helper()
	e, err := snapshot.Emitter(0)
	r := w.Ring
	if err != nil || !w.Accepted || w.Error != "" || w.BeforeTick || e.PackedARGB != w.PackedARGB || e.PackedARGB>>24 != w.AlphaByte || e.Capacity != r.Capacity || e.Head != r.Head || e.Tail != r.Tail || e.IndexCount != r.IndexCount || e.VertexCount != r.VertexCount || e.RuntimeFlags != r.RuntimeFlags {
		t.Fatal("R53旧源新接纳环或alpha不同", e, w, err)
	}
	if len(r.LivePositions)+r.RemainingZeroVertices != int(e.VertexCount) || len(r.WORD) != int(e.IndexCount) {
		t.Fatal("R53独立环槽目录不同")
	}
	for i := uint32(0); i < e.VertexCount; i++ {
		v, err := snapshot.Vertex(0, i)
		want := [3]float32{}
		if int(i) < len(r.LivePositions) {
			want = r.LivePositions[i]
		}
		if err != nil || v.Position != want {
			t.Fatal("R53新接纳槽位置不同", i, v, want, err)
		}
	}
	for i, want := range r.WORD {
		got, err := snapshot.Index(0, uint32(i))
		if err != nil || got != want {
			t.Fatal("R53新接纳WORD不同", i, got, want, err)
		}
	}
}

func TestR53GameRibbonAlphaPacket(t *testing.T) {
	w := r53RenderOracle(t).PublicationWitness
	source := r16Source(false, false, 1)
	source = strings.Replace(source, "Textures 1 {", "Sequences 1 { Anim \"Stand\" { Interval {0,2000}, } } Textures 1 {", 1)
	source = strings.Replace(source, "static Alpha 0.5", "Alpha 2 { Hermite, 0:1, InTan 0, OutTan 0, 1000:1, InTan 0, OutTan 0, }", 1)
	source = strings.Replace(source, "static Color {1,0.5,0.25}", "static Color {1,1,1}", 1)
	raw := r30Wire(t, source, 800)
	parsed, err := mdx.ParseSource(raw)
	if err != nil || len(parsed.Sequences) != 1 || len(parsed.RibbonEmitters) != 1 || parsed.RibbonEmitters[0].AlphaTrack == nil {
		t.Fatal("R53源缺合法序列或KRAL", err)
	}
	track := parsed.RibbonEmitters[0].AlphaTrack
	if int32(parsed.Sequences[0].Start) != w.SequenceStart || int32(parsed.Sequences[0].End) != w.SequenceEnd || track.Interpolation != w.Interpolation || track.GlobalSequence != w.GlobalSequence || len(track.Keys) != 2 || !w.AllTangentsZero {
		t.Fatal("R53源轨资格与独立输入不同")
	}
	for i, key := range track.Keys {
		if key.Frame != w.KeyFrames[i] || key.Value[0] != w.KeyValues[i] || key.InTan != ([4]float32{}) || key.OutTan != ([4]float32{}) {
			t.Fatal("R53源轨键或切线不同", i, key)
		}
	}
	spec := R42VisibilitySource{ID: "R53", SourceBase64: raw, Format: mdx.ClassicBinaryMDX, Bytes: len(raw)}
	assets := []ModelAsset{
		R43TestCompileAsset(t, spec, mdx.RIBBScalarGame, 53, true),
		R43TestCompileAsset(t, spec, mdx.RIBBScalarLegacy, 53, true),
	}
	for i := range assets {
		assets[i].NodePose = assets[i].Ribbon.NodePoseDefinition()
	}
	wantKey := sha256.Sum256(append([]byte("game-ribb-scalars-source-v3\x00\x01"), assets[1].SourceKey[:]...))
	oldKey := sha256.Sum256(append([]byte("game-ribb-scalars-source-v2\x00\x01"), assets[1].SourceKey[:]...))
	if assets[0].SourceKey != LogicalSourceKey(wantKey) || assets[0].SourceKey == LogicalSourceKey(oldKey) || assets[0].RuntimeSourceKey != assets[1].RuntimeSourceKey || assets[0].Ribbon.Info().Key != assets[1].Ribbon.Info().Key {
		t.Fatal("R53新逻辑来源或同源物理身份不同")
	}
	scene := r30Scene(assets[0])
	scene.Models = assets
	scene.Textures = append(scene.Textures[:1:1], R42TestTexture())
	scene.Objects = nil
	objects := []R43ScalarObject{
		{ID: "G", Raw: "R53", Slot: 1, ModelInstanceID: 101, Generation: 1, NodeDomain: mdx.ClassicNodeGameArithmetic, RibbonVisibilityDomain: mdx.RIBBVisibilityGame, RibbonScalarDomain: mdx.RIBBScalarGame, World: R47TestColorWorld(0, 0)},
		{ID: "L", Raw: "R53", Slot: 2, ModelInstanceID: 102, Generation: 1, NodeDomain: mdx.ClassicNodeGameArithmetic, RibbonVisibilityDomain: mdx.RIBBVisibilityGame, RibbonScalarDomain: mdx.RIBBScalarLegacy, World: R47TestColorWorld(1, 0)},
	}
	for i, asset := range assets {
		world := R47TestColorWorld(i, 0)
		world[12] = w.WorldX[0]
		scene.Objects = append(scene.Objects, Object{ID: ObjectID{uint32(i + 1), 1}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: world, Appearance: classicFixtureAppearance()})
	}
	r, _ := r13Open(t, scene)
	R42TestObserve(r)
	rt := R43TestNewRuntime(t, scene.DocID, assets, objects)
	if rt.PrototypeCount != 1 {
		t.Fatal("R53同源视图没有复用物理原型", rt.PrototypeCount)
	}
	var before ModelFrameInput
	for pose := 0; pose < 2; pose++ {
		if pose == 1 {
			updates := make([]ObjectUpdate, 0, len(assets))
			for i := range assets {
				objectID := ObjectID{uint32(i + 1), 1}
				previous := r.scene.objects[objectID].object
				next := previous
				next.World = R47TestColorWorld(i, pose)
				next.World[12] = w.WorldX[pose]
				updates = append(updates, ObjectUpdate{Before: previous, After: next, ChangeMask: ObjectChangePosition})
			}
			rev := r.Status().AppliedRevision
			if err := r.Apply(ChangeSet{DocID: scene.DocID, BaseRevision: rev, Revision: rev + 1, Updated: updates}); err != nil {
				t.Fatal(err)
			}
		}
		for i, id := range []uint64{101, 102} {
			world := R47TestColorWorld(i, pose)
			world[12] = w.WorldX[pose]
			rt.Worlds[id] = world
		}
		R43TestPublish(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: w.Frames[pose]}, w.Increments[pose], w.Ticks[pose], pose == 0)
		input := R43TestInput(t, rt, r)
		r47CheckColorSnapshot(t, input, [2]uint32{w.GameAlpha[pose]<<24 | w.RGB, w.LegacyAlpha[pose]<<24 | w.RGB})
		if pose == 0 {
			if err := r.PrepareModelFrame(input); err != nil {
				t.Fatal("R53首个实际pose未进入renderer", err)
			}
		} else {
			before = input
		}
	}
	if err := r.PrepareModelFrame(before); err != nil {
		t.Fatal(err)
	}
	old := r13Freeze(t, r)
	keepOld := R16TestRetainFrameCheck(t, r, old)
	updates := make([]ObjectUpdate, 0, len(assets))
	for i, id := range []uint64{101, 102} {
		objectID := ObjectID{uint32(i + 1), 1}
		previous := r.scene.objects[objectID].object
		next := previous
		next.World = R47TestColorWorld(i, 2)
		next.World[12] = w.WorldX[2]
		rt.Worlds[id] = next.World
		updates = append(updates, ObjectUpdate{Before: previous, After: next, ChangeMask: ObjectChangePosition})
	}
	rev := r.Status().AppliedRevision
	if err := r.Apply(ChangeSet{DocID: scene.DocID, BaseRevision: rev, Revision: rev + 1, Updated: updates}); err != nil {
		t.Fatal(err)
	}
	R43TestPublish(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: w.Frames[2]}, w.Increments[2], w.Ticks[2], true)
	after := R43TestInput(t, rt, r)
	r47CheckColorSnapshot(t, after, [2]uint32{w.GamePackedARGB, w.LegacyPackedARGB})
	if err := r.PrepareModelFrame(after); err != nil {
		t.Fatal(err)
	}
	packet := r13Freeze(t, r)
	fact, err := R43TestInspectPacket(r, packet, rt)
	if err != nil {
		t.Fatal(err)
	}
	R47TestCheckColorPacket(t, fact, map[string]uint32{"G": w.GamePackedARGB, "L": w.LegacyPackedARGB})
	keepOld(t)
	r30FinishFrame(r, packet)
	r30FinishFrame(r, old)
}

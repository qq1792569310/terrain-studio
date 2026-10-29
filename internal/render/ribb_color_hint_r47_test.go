package render

import (
	"crypto/sha256"
	"encoding/binary"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 固定非单调源序；颜色端点和alpha均不依赖未闭的setter精度。
func R47TestColorSource(t testing.TB) R42VisibilitySource {
	t.Helper()
	source := r16Source(false, false, 1)
	source = strings.Replace(source, "Textures 1 {", "Sequences 1 { Anim \"Stand\" { Interval {0,200}, } } Textures 1 {", 1)
	source = strings.Replace(source, "static Color {1,0.5,0.25}", "Color 4 { DontInterp, 0:{1,0,0}, 128:{1,0,0}, 32:{0,1,0}, 160:{0,1,0}, }", 1)
	raw := r30Wire(t, source, 800)
	model, err := mdx.ParseSource(raw)
	if err != nil || len(model.RibbonEmitters) != 1 || model.RibbonEmitters[0].ColorTrack == nil {
		t.Fatal("R47源缺KRCO", err)
	}
	track := model.RibbonEmitters[0].ColorTrack
	if track.GlobalSequence != -1 || track.Interpolation != 0 || len(track.Keys) != 4 {
		t.Fatal("R47源轨资格不同")
	}
	for i, key := range track.Keys {
		want := [...][4]float32{{1, 0, 0}, {1, 0, 0}, {0, 1, 0}, {0, 1, 0}}[i]
		if key.Frame != [...]int32{0, 128, 32, 160}[i] || key.Value != want {
			t.Fatal("R47源序或端点颜色改变", i, key)
		}
	}
	return R42VisibilitySource{ID: "R47", SourceBase64: raw, Format: mdx.ClassicBinaryMDX, Bytes: len(raw)}
}

func R47TestColorAssets(t testing.TB) []ModelAsset {
	t.Helper()
	source := R47TestColorSource(t)
	return []ModelAsset{
		R43TestCompileAsset(t, source, mdx.RIBBScalarGame, 47, false),
		R43TestCompileAsset(t, source, mdx.RIBBScalarLegacy, 47, false),
	}
}

func R47TestColorWorld(object, pose int) [16]float32 {
	world := identity()
	world[12] = [...]float32{0, 32, 64}[pose]
	world[13] = 256
	world[14] = [...]float32{-80, 48}[object]
	return world
}

// 三个真实pose共享同一源；中间事件保留F1，最后一次显式seek清F。
func R47TestColorPublish(t testing.TB, rt *R42VisibilityRuntime, r *Renderer, pose int) {
	t.Helper()
	for i, id := range []uint64{101, 102} {
		rt.Worlds[id] = R47TestColorWorld(i, pose)
	}
	frame := [...]int32{150, 150, 50}[pose]
	tick := [...]uint32{0, 250, 500}[pose]
	delta := [...]int32{0, 250, 250}[pose]
	R43TestPublish(t, rt, r, mdx.ClassicTime{Sequence: 0, FrameMS: frame}, delta, tick, pose != 1)
}

func R47TestColorObjects() []R43ScalarObject {
	return []R43ScalarObject{
		{ID: "G", Raw: "R47", Slot: 1, ModelInstanceID: 101, Generation: 1, RibbonVisibilityDomain: mdx.RIBBVisibilityGame, RibbonScalarDomain: mdx.RIBBScalarGame, World: R47TestColorWorld(0, 0)},
		{ID: "L", Raw: "R47", Slot: 2, ModelInstanceID: 102, Generation: 1, RibbonVisibilityDomain: mdx.RIBBVisibilityGame, RibbonScalarDomain: mdx.RIBBScalarLegacy, World: R47TestColorWorld(1, 0)},
	}
}

func r47CheckColorSnapshot(t testing.TB, in ModelFrameInput, want [2]uint32) {
	t.Helper()
	for i, color := range want {
		emitter, err := in.Ribbon.Emitter(i)
		if err != nil || emitter.ModelInstanceID != uint64(101+i) || emitter.Generation != 1 || emitter.PackedARGB != color {
			t.Fatalf("R47真实快照颜色不同：索引%d，got=%08x want=%08x err=%v", i, emitter.PackedARGB, color, err)
		}
	}
}

func R47TestCheckColorPacket(t testing.TB, fact R43ScalarPacketFact, want map[string]uint32) {
	t.Helper()
	if len(fact.Draws) != 2 || fact.Stats.NonEmptyStrips != 2 || fact.NondegenerateTriangles == 0 {
		t.Fatal("R47实际两条带或面积不同", fact.Stats, fact.NondegenerateTriangles)
	}
	for _, draw := range fact.Draws {
		color, ok := want[draw.ID]
		if !ok || draw.Emitter.PackedARGB != color || len(draw.Runs) != 1 || len(draw.Push) != 1 || len(draw.Push[0]) != 32 || binary.LittleEndian.Uint32(draw.Push[0]) != color {
			t.Fatalf("R47真实带与push颜色不同：%s got=%08x want=%08x", draw.ID, draw.Emitter.PackedARGB, color)
		}
	}
}

func TestR47KRCOHintSnapshotAndPacket(t *testing.T) {
	assets := R47TestColorAssets(t)
	want := sha256.Sum256(append([]byte("game-ribb-scalars-source-v2\x00\x01"), assets[1].SourceKey[:]...))
	oldKey := sha256.Sum256(append([]byte("game-ribb-scalars-source-v1\x00\x01"), assets[1].SourceKey[:]...))
	if assets[0].SourceKey != LogicalSourceKey(want) || assets[0].SourceKey == LogicalSourceKey(oldKey) || assets[0].RuntimeSourceKey != assets[1].RuntimeSourceKey || assets[0].Ribbon.Info().Key != assets[1].Ribbon.Info().Key {
		t.Fatal("R47同物理源的两种逻辑视图不同")
	}
	scene := r30Scene(assets[0])
	scene.Models = assets
	scene.Textures = append(scene.Textures[:1:1], R42TestTexture())
	scene.Objects = nil
	for i, asset := range assets {
		scene.Objects = append(scene.Objects, Object{ID: ObjectID{uint32(i + 1), 1}, Asset: asset.Key, ModelSourceKey: asset.SourceKey, World: R47TestColorWorld(i, 1), Appearance: classicFixtureAppearance()})
	}
	r, _ := r13Open(t, scene)
	R42TestObserve(r)
	rt := R43TestNewRuntime(t, scene.DocID, assets, R47TestColorObjects())
	if rt.PrototypeCount != 1 {
		t.Fatal("R47同源视图没有复用物理原型", rt.PrototypeCount)
	}
	R47TestColorPublish(t, rt, r, 0)
	r47CheckColorSnapshot(t, R43TestInput(t, rt, r), [2]uint32{0x8000ff00, 0x8000ff00})
	R47TestColorPublish(t, rt, r, 1)
	before := R43TestInput(t, rt, r)
	r47CheckColorSnapshot(t, before, [2]uint32{0x8000ff00, 0x8000ff00})
	if err := r.PrepareModelFrame(before); err != nil {
		t.Fatal(err)
	}
	old := r13Freeze(t, r)
	keepOld := R16TestRetainFrameCheck(t, r, old)

	updates := make([]ObjectUpdate, 0, 2)
	for i := range assets {
		id := ObjectID{uint32(i + 1), 1}
		previous := r.scene.objects[id].object
		next := previous
		next.World = R47TestColorWorld(i, 2)
		updates = append(updates, ObjectUpdate{Before: previous, After: next, ChangeMask: ObjectChangePosition})
	}
	rev := r.Status().AppliedRevision
	if err := r.Apply(ChangeSet{DocID: scene.DocID, BaseRevision: rev, Revision: rev + 1, Updated: updates}); err != nil {
		t.Fatal(err)
	}
	R47TestColorPublish(t, rt, r, 2)
	after := R43TestInput(t, rt, r)
	r47CheckColorSnapshot(t, after, [2]uint32{0x800000ff, 0x8000ff00})
	if err := r.PrepareModelFrame(after); err != nil {
		t.Fatal(err)
	}
	packet := r13Freeze(t, r)
	fact, err := R43TestInspectPacket(r, packet, rt)
	if err != nil {
		t.Fatal(err)
	}
	R47TestCheckColorPacket(t, fact, map[string]uint32{"G": 0x800000ff, "L": 0x8000ff00})
	keepOld(t)
	r30FinishFrame(r, packet)
	r30FinishFrame(r, old)
}

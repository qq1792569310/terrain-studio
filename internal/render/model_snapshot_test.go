package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

var r4ResolverError = errors.New("R4定向resolver失败")

type r4Times struct {
	assets   []ModelAsset
	frame    int32
	global   uint32
	fail     ObjectID
	badLocal bool
	sequence int32
	override bool
}

func (s r4Times) ResolveClassicTime(id ObjectID, key AssetKey) (mdx.ClassicTime, error) {
	if id == s.fail {
		return mdx.ClassicTime{}, r4ResolverError
	}
	for _, a := range s.assets {
		if a.Key == key {
			sequence := a.Definition.Info().DefaultSequence
			if s.override {
				sequence = s.sequence
			}
			if s.badLocal {
				sequence = 12345
			}
			return mdx.ClassicTime{Sequence: sequence, FrameMS: s.frame, GlobalElapsedMS: s.global}, nil
		}
	}
	return mdx.ClassicTime{}, fmt.Errorf("R4夹具缺少定义%v", key)
}

func r4Scene(kind string, count int) InitialScene {
	s := testScene(9)
	animated := kind != "static"
	source := classicFixtureSource(48, 2, 0, false, animated)
	// 透明producer必须使用真实作者中心，不能借缓存发明动态bounds中心。
	source = strings.Replace(source, "MaterialID 0,", "MaterialID 0, MinimumExtent {-48,-48,128}, MaximumExtent {48,48,128},", 1)
	switch kind {
	case "constant":
		source = strings.Replace(source, "Translation 2 { Linear, 0:{0,0,0}, 1000:{256,0,0}, }", "Translation 1 { DontInterp, 0:{0,0,0}, }", 1)
	case "step":
		source = strings.Replace(source, "Translation 2 { Linear,", "Translation 2 { DontInterp,", 1)
	case "camera":
		source = strings.Replace(source, `Bone "Root" {`, `Bone "Root" { Billboarded,`, 1)
	case "multi":
		source = strings.Replace(source, "VertexGroup { 0,0,0, }", "VertexGroup { 0,1,0, }", 1)
		source = strings.Replace(source, "Groups 1 1 { Matrices {0}, }", "Groups 2 2 { Matrices {0}, Matrices {0}, }", 1)
	case "layers":
		source = strings.ReplaceAll(source, "static TextureID 0,", "TextureID 2 { DontInterp, 0:0, 500:1, } TVertexAnimId 0,")
		source = strings.ReplaceAll(source, "static Alpha 1,", "Alpha 2 { DontInterp, 0:1, 500:0.5, }")
		source = strings.Replace(source, `Textures 1 { Bitmap { Image "a.blp", } }`, `Textures 2 { Bitmap { Image "a.blp", } Bitmap { Image "b.blp", } }`, 1)
		source += `
GeosetAnim { GeosetId 0, Alpha 2 { Linear, 0:1, 1000:0.25, } }
TextureAnims 1 { TVertexAnim { Translation 2 { Linear, 0:{0,0,0}, 1000:{0.5,0,0}, } } }`
	}
	s.Models[0].Definition = classicDefinition(source)
	if kind == "layers" {
		t := s.Textures[1]
		t.Key = AssetKey{4}
		s.Textures = append(s.Textures, t)
		s.Models[0].Textures = append(s.Models[0].Textures, ModelTextureBinding{TextureID: 1, Texture: t.Key, NativeSamplerFlags: 2, SourceKey: LogicalSourceKey{4}})
	}
	base := s.Objects[0]
	s.Objects = make([]Object, count)
	for i := range s.Objects {
		o := base
		o.ID.Slot = uint32(i + 1)
		if i%3 == 1 {
			o.World[12] = 10000
		}
		if i%3 == 2 {
			o.Appearance.Opacity = 128
		}
		s.Objects[i] = o
	}
	return s
}

func r4Open(tb testing.TB, input InitialScene) (*Renderer, *fakeResources) {
	tb.Helper()
	f := newFakeResources()
	r := newRenderer(f, 41)
	r.camera = f.ref()
	if e := r.SetView(testView()); e != nil {
		tb.Fatal(e)
	}
	if e := r.Open(input); e != nil {
		tb.Fatal(e)
	}
	return r, f
}

func r4Input(r *Renderer, times r4Times) ModelFrameInput {
	return ModelFrameInput{DocID: r.scene.docID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, TimelineMS: int64(times.frame), GlobalElapsedMS: times.global, Times: times}
}

func r4Prepare(tb testing.TB, r *Renderer, times r4Times) ModelFrameInput {
	tb.Helper()
	in := r4Input(r, times)
	if e := r.PrepareModelFrame(in); e != nil {
		tb.Fatal(e)
	}
	s := r.Status().Models
	if s.SampledInstances != s.SamplerCalls+s.ReusedSnapshots || s.SnapshotProbeCount != s.SampledInstances || s.SnapshotCacheEntries > modelSnapshotEntryLimit || s.SnapshotCacheBytes > modelSnapshotByteLimit {
		tb.Fatal("实际采样/复用/预算分母不闭合", s)
	}
	return in
}

func r4FrameBodies(r *Renderer, f *classicFrame) map[ObjectID][]byte {
	groups := make(map[ObjectID][]*sampledGeoset)
	for _, g := range f.geos {
		id := g.object.object.ID
		groups[id] = append(groups[id], g)
	}
	out := make(map[ObjectID][]byte, len(groups))
	for id, geos := range groups {
		out[id] = r4ReferenceBodyBytes(r, geos)
	}
	return out
}

func r4AssertFrames(tb testing.TB, gotR, oldR *Renderer) {
	tb.Helper()
	a, b := gotR.modelFrame, oldR.modelFrame
	if a.author != b.author || a.camera != b.camera || a.environment != b.environment || a.simulation != b.simulation || a.sample != b.sample || a.timeline != b.timeline || a.global != b.global || a.viewEpoch != b.viewEpoch || !bytes.Equal(a.uniform, b.uniform) || a.visibleObjects != b.visibleObjects || a.culledObjects != b.culledObjects {
		tb.Fatal("新旧完整frame头/当前相机环境/可见计数不同")
	}
	aa, bb := a.stats, b.stats
	aa.SnapshotProbeCount, aa.SamplerCalls, aa.ReusedSnapshots, aa.PaletteCopiedBytes, aa.SnapshotCacheEntries, aa.SnapshotCacheBytes, aa.SnapshotBudgetBypasses = 0, 0, 0, 0, 0, 0, 0
	if aa != bb {
		tb.Fatal("新旧逻辑统计不同", aa, bb)
	}
	x, y := r4FrameBodies(gotR, a), r4FrameBodies(oldR, b)
	if len(x) != len(y) {
		tb.Fatal("新旧实例正文数量不同", len(x), len(y))
	}
	for id, body := range x {
		if !bytes.Equal(body, y[id]) {
			tb.Fatalf("实例%v完整矩阵/层/normal/bounds/色/身份正文不同", id)
		}
	}
	if len(a.q20) != len(b.q20) || len(a.q24) != len(b.q24) {
		tb.Fatal("新旧原producer前缀数量不同", len(a.q20), len(b.q20), len(a.q24), len(b.q24))
	}
	for i, v := range a.q20 {
		w := b.q20[i]
		if v.bytes() != w.bytes() || v.sourceGeo != w.sourceGeo || v.descriptor != w.descriptor || v.geo.object.object.ID != w.geo.object.object.ID || v.geo.index != w.geo.index || v.layer != w.layer {
			tb.Fatal("原20B/descriptor/CRT或consumer顺序不同", i, v.words, w.words)
		}
	}
	for i, v := range a.q24 {
		w := b.q24[i]
		if v.bytes() != w.bytes() || v.geo.object.object.ID != w.geo.object.object.ID || v.geo.index != w.geo.index {
			tb.Fatal("原24B/CRT顺序不同", i, v.words, w.words)
		}
	}
	xd, yd := nativeExecutables(a), nativeExecutables(b)
	if len(xd) != len(yd) {
		tb.Fatal("实际draw数量不同", len(xd), len(yd))
	}
	for i, d := range xd {
		w := yd[i]
		var xb, yb bytes.Buffer
		for _, pair := range []struct {
			b *bytes.Buffer
			d modelExecutable
		}{{&xb, d}, {&yb, w}} {
			for _, value := range []any{pair.d.geo.object.object.ID, uint32(pair.d.geo.index), pair.d.layer.source, pair.d.layer.descriptor, pair.d.layer.packed, pair.d.layer.texture, pair.d.layer.matrix, pair.d.layer.coord, pair.d.primitive.first, pair.d.primitive.count, uint32(pair.d.primitive.topology)} {
				if e := binary.Write(pair.b, binary.LittleEndian, value); e != nil {
					tb.Fatal(e)
				}
			}
		}
		if !bytes.Equal(xb.Bytes(), yb.Bytes()) {
			tb.Fatal("实际层/primitive共享次序或draw字不同", i)
		}
	}
}

func TestR4RendererSnapshotReferenceBodiesAndQueues(t *testing.T) {
	for _, kind := range []string{"static", "constant", "step", "dynamic", "multi", "layers", "camera", "prefix"} {
		t.Run(kind, func(t *testing.T) {
			count := 3
			if kind == "prefix" {
				count = 10003
				kind = "static"
			}
			input := r4Scene(kind, count)
			if count > 10000 {
				for i := range input.Objects {
					input.Objects[i].World = identity()
					input.Objects[i].Appearance.Opacity = 255
				}
			}
			r, _ := r4Open(t, input)
			old, _ := r4Open(t, input)
			if kind == "camera" {
				// WC3相机(0,-768,1024)看原点；XZY后同宿主翻right，矩阵与原相机同一真实斜视。
				view := testView()
				view.Revision++
				view.View = [16]float32{0: 1, 5: .6, 6: .8, 9: .8, 10: -.6, 14: -1280, 15: 1}
				view.NativeCamera = mdx.ClassicCamera{Present: true, Eye: [3]float32{0, -768, 1024}, Target: [3]float32{}, Direction: [3]float32{0, .6, -.8}}
				for _, renderer := range []*Renderer{r, old} {
					if e := renderer.SetView(view); e != nil {
						t.Fatal(e)
					}
				}
			}
			for round, frame := range []int32{0, 250, 250, 1000} {
				times := r4Times{assets: input.Models, frame: frame, global: uint32(round)}
				in := r4Prepare(t, r, times)
				if e := prepareR4ReferenceModelFrame(old, in); e != nil {
					t.Fatal(e)
				}
				r4AssertFrames(t, r, old)
				if want := r4ReferenceFrameHash(old, old.modelFrame, in); r.modelFrame.hash != want {
					t.Fatalf("独立v2规范摘要不同 got=%x want=%x", r.modelFrame.hash, want)
				}
				if round == 0 && (r.modelFrame.stats.SamplerCalls != uint64(count) || r.modelFrame.stats.ReusedSnapshots != 0) {
					t.Fatal("冷帧伪报复用", r.modelFrame.stats)
				}
				if round == 2 && r.modelFrame.stats.ReusedSnapshots != uint64(count) {
					t.Fatal("相同正文未实际复用", r.modelFrame.stats)
				}
			}
			if count > 10000 && (len(r.modelFrame.q20) != 10000 || r.modelFrame.stats.Queue20Truncated == 0) {
				t.Fatal("命中后改变原Native10000前缀")
			}
		})
	}
}

func TestR4RendererSnapshotDependenciesAndRuntimeIdentity(t *testing.T) {
	for _, field := range []string{"World", "World负零", "Opacity", "EffectiveScale", "DefinitionRGB", "LUT", "DefinitionPointer", "RuntimeToken", "GeoToken", "DescriptorToken", "SourceGeoToken", "SourceDescriptorToken", "ModelToken", "TextureToken"} {
		t.Run(field, func(t *testing.T) {
			input := r4Scene("static", 1)
			r, _ := r4Open(t, input)
			times := r4Times{assets: input.Models}
			r4Prepare(t, r, times)
			id := input.Objects[0].ID
			o := r.scene.objects[id]
			source := r.scene.modelSources[sourceID(o.object)]
			switch field {
			case "World":
				o.object.World[12] = 1
			case "World负零":
				o.object.World[1] = math.Float32frombits(0x80000000)
			case "Opacity":
				o.object.Appearance.Opacity = 254
			case "EffectiveScale":
				o.object.Appearance.EffectiveScale[0] = 2
			case "DefinitionRGB":
				o.object.Appearance.DefinitionRGB[0] = 100
			case "LUT":
				rows := [2][256][4]byte{r.scene.shade.source.LUT[2], r.scene.shade.source.LUT[3]}
				rows[0][0][0] = 11
				if e := SetR4TestObjectLUT(r, input.DocID, input.Revision, rows); e != nil {
					t.Fatal(e)
				}
			case "DefinitionPointer":
				source.asset.Definition = r4Scene("static", 1).Models[0].Definition
			case "RuntimeToken":
				o.token++
			case "GeoToken":
				o.geoTokens = append([]uint32(nil), o.geoTokens...)
				o.geoTokens[0]++
			case "DescriptorToken":
				o.descTokens = append([]uint32(nil), o.descTokens...)
				o.descTokens[0]++
			case "SourceGeoToken":
				r.scene.modelTokens.geos[source.asset.SourceKey][0]++
			case "SourceDescriptorToken":
				r.scene.modelTokens.descriptors[source.asset.SourceKey][0]++
			case "ModelToken":
				r.scene.modelTokens.models[source.asset.SourceKey]++
			case "TextureToken":
				r.scene.modelTokens.textures[source.asset.Textures[0].SourceKey]++
			}
			r4Prepare(t, r, times)
			if r.Status().Models.SamplerCalls != 1 || r.Status().Models.ReusedSnapshots != 0 {
				t.Fatal("外围依赖被缓存吞掉", field, r.Status().Models)
			}
		})
	}
	input := r4Scene("static", 1)
	other := input.Models[0]
	other.SourceKey = LogicalSourceKey{99}
	other.Textures = append([]ModelTextureBinding(nil), other.Textures...)
	other.Textures[0].SourceKey = LogicalSourceKey{98}
	input.Models = append(input.Models, other)
	r, _ := r4Open(t, input)
	times := r4Times{assets: input.Models}
	r4Prepare(t, r, times)
	id := input.Objects[0].ID
	oldToken := r.scene.objects[id].token
	before := r.scene.objects[id].object
	after := before
	after.ModelSourceKey = other.SourceKey
	if e := r.Apply(ChangeSet{DocID: input.DocID, BaseRevision: 1, Revision: 2, Updated: []ObjectUpdate{{Before: before, After: after, ChangeMask: ObjectChangeDefinition}}}); e != nil {
		t.Fatal(e)
	}
	r4Prepare(t, r, times)
	if r.Status().Models.SamplerCalls != 1 || r.scene.objects[id].token == oldToken {
		t.Fatal("相同GPU内容吞掉独立逻辑source活体")
	}
	beforeToken := r.scene.objects[id].token
	if e := r.Apply(ChangeSet{DocID: input.DocID, BaseRevision: 2, Revision: 3, Remove: []ObjectID{id}}); e != nil {
		t.Fatal(e)
	}
	if len(r.modelSnapshots.entries) != 0 {
		t.Fatal("移除仍保历史cache")
	}
	if e := r.Apply(ChangeSet{DocID: input.DocID, BaseRevision: 3, Revision: 4, Upsert: []Object{after}}); e != nil {
		t.Fatal(e)
	}
	r4Prepare(t, r, times)
	if r.Status().Models.SamplerCalls != 1 || r.scene.objects[id].token <= beforeToken {
		t.Fatal("相同Handle重挂复活旧cache/default anchor身份")
	}
}

func TestR4RendererSnapshotValidationAndAtomicFailure(t *testing.T) {
	input := r4Scene("dynamic", 3)
	r, _ := r4Open(t, input)
	times := r4Times{assets: input.Models}
	r4Prepare(t, r, times)
	old := r.modelFrame
	cache := make(map[ObjectID]*modelSnapshot)
	for id, b := range r.modelSnapshots.entries {
		cache[id] = b
	}
	oldBytes := r.modelSnapshots.bytes
	times.frame, times.fail = 250, input.Objects[2].ID
	in := r4Input(r, times)
	if e := r.PrepareModelFrame(in); !errors.Is(e, r4ResolverError) {
		t.Fatal("没捕获后实例真实resolver失败", e)
	}
	if r.modelFrame != old || r.modelSnapshots.bytes != oldBytes || r.Status().ReadySampleSerial != old.sample {
		t.Fatal("后实例失败部分发布frame或缓存")
	}
	for id, b := range cache {
		if r.modelSnapshots.entries[id] != b {
			t.Fatal("失败提交前实例候选cache", id)
		}
	}
	if e := r.PrepareModelFrame(in); e == nil {
		t.Fatal("失败serial被重用")
	}
	for _, bad := range []string{"Time", "Frame", "World", "Camera"} {
		t.Run(bad, func(t *testing.T) {
			o := r.scene.objects[input.Objects[0].ID]
			world, camera := o.object.World, r.view.NativeCamera
			x := r4Times{assets: input.Models}
			switch bad {
			case "Time":
				x.badLocal = true
			case "Frame":
				x.frame = 1001
			case "World":
				o.object.World[0] = float32(math.Inf(1))
			case "Camera":
				r.view.NativeCamera.Target[0] = float32(math.NaN())
			}
			if e := r.PrepareModelFrame(r4Input(r, x)); e == nil || r.modelFrame != old {
				t.Fatal("热缓存绕过坏输入或发布旧头", bad, e)
			}
			o.object.World, r.view.NativeCamera = world, camera
		})
	}
	times.fail = ObjectID{}
	r4Prepare(t, r, times)
	if r.Status().Models.SamplerCalls != 3 || r.Status().ReadySampleSerial <= in.SampleSerial {
		t.Fatal("失败后合法新号不能完整重试", r.Status())
	}
}

func TestR4RendererSnapshotHashCurrentHeaderAndTime(t *testing.T) {
	input := r4Scene("static", 1)
	r, _ := r4Open(t, input)
	times := r4Times{assets: input.Models}
	in := r4Prepare(t, r, times)
	previous := r.modelFrame
	for _, frame := range []int32{1, -1, math.MaxInt32} {
		times.frame, times.global = frame, times.global+1
		in = r4Prepare(t, r, times)
		if r.modelFrame.stats.ReusedSnapshots != 1 || r.modelFrame.hash == previous.hash || r.modelFrame.sample <= previous.sample || r.modelFrame.timeline != int64(frame) || r.modelFrame.global != times.global || r.modelFrame.hash != r4ReferenceFrameHash(r, r.modelFrame, in) {
			t.Fatal("正文复用把当前Time/header借成旧值", r.modelFrame.stats)
		}
		previous = r.modelFrame
	}
	if e := r.SetModelState(ModelState{DocID: input.DocID, SimulationRevision: 2}); e != nil {
		t.Fatal(e)
	}
	v := r.view
	v.Revision++
	v.View[12] = 12
	if e := r.SetView(v); e != nil {
		t.Fatal(e)
	}
	env := r.scene.environment
	env.Revision++
	env.Unit.Ambient = [3]float32{.3, .4, .5}
	if e := r.SetEnvironment(env); e != nil {
		t.Fatal(e)
	}
	in = r4Prepare(t, r, times)
	if r.modelFrame.stats.ReusedSnapshots != 1 || r.modelFrame.simulation != 2 || r.modelFrame.camera != v.Revision || r.modelFrame.environment != env.Revision || bytes.Equal(previous.uniform, r.modelFrame.uniform) || r.modelFrame.hash != r4ReferenceFrameHash(r, r.modelFrame, in) {
		t.Fatal("独立相机/环境/控制身份未真实更新或强制失效全部正文")
	}
	if e := r.RequestCapture(recoveryRequest(r, "R4新接受边界")); e != nil {
		t.Fatal(e)
	}
	packets, e := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64})
	if e != nil || len(packets) != 1 {
		t.Fatal(e)
	}
	if len(packets[0].ImageReadbacks) != 0 {
		t.Fatal("命中绕过capture接受边界")
	}
	packets[0].Lease.Release()
	r.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: packets[0].Identity, Status: rendering.SceneCompletionCancelled})
	r4Prepare(t, r, times)
	packets, e = r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64})
	if e != nil || len(packets) != 1 || len(packets[0].ImageReadbacks) != 1 || r.progress[packets[0].Identity.Token].identity.SampleSerial <= in.SampleSerial {
		t.Fatal("复用正文没有新capture sample", e)
	}
	packets[0].Lease.Release()
	r.CompleteSceneFrame(rendering.SceneFrameCompletion{Identity: packets[0].Identity, Status: rendering.SceneCompletionCancelled})
	// 两条合法序列共用同一窗口，正文可以相同，摘要仍须记录本轮resolver的Sequence。
	other := r4Scene("constant", 1)
	source := classicFixtureSource(48, 2, 0, false, true)
	source = strings.Replace(source, `Sequences 1 { Anim "Stand" { Interval {0,1000}, NonLooping, } }`, `Sequences 2 { Anim "A" { Interval {0,1000}, NonLooping, } Anim "B" { Interval {0,1000}, NonLooping, } }`, 1)
	source = strings.Replace(source, "Translation 2 { Linear, 0:{0,0,0}, 1000:{256,0,0}, }", "Translation 1 { DontInterp, 0:{0,0,0}, }", 1)
	other.Models[0].Definition = classicDefinition(source)
	seqRenderer, _ := r4Open(t, other)
	seqTime := r4Times{assets: other.Models, override: true}
	r4Prepare(t, seqRenderer, seqTime)
	first := seqRenderer.modelFrame.hash
	seqTime.sequence = 1
	seqInput := r4Prepare(t, seqRenderer, seqTime)
	if seqRenderer.modelFrame.hash == first || seqRenderer.modelFrame.hash != r4ReferenceFrameHash(seqRenderer, seqRenderer.modelFrame, seqInput) {
		t.Fatal("当前Sequence元数据从旧正文借出")
	}
}

func TestR4RendererSnapshotBudgetOwnershipAndBoundedLifecycle(t *testing.T) {
	input := r4Scene("static", 3)
	r, _ := r4Open(t, input)
	times := r4Times{assets: input.Models}
	r4Prepare(t, r, times)
	oldFrame := r.modelFrame
	oldBodies := r4FrameBodies(r, oldFrame)
	firstBytes := r.modelSnapshots.entries[input.Objects[0].ID].bytes
	r.modelSnapshots = newModelSnapshotCache(firstBytes, 1)
	r4Prepare(t, r, times)
	if r.Status().Models.SnapshotCacheEntries != 1 || r.Status().Models.SnapshotBudgetBypasses != 2 || r.Status().Models.SampledInstances != 3 {
		t.Fatal("预算不足截掉正文或失去计账", r.Status().Models)
	}
	r4Prepare(t, r, times)
	if r.Status().Models.ReusedSnapshots != 1 || r.Status().Models.SamplerCalls != 2 || r.Status().Models.SnapshotBudgetBypasses != 2 {
		t.Fatal("预算旁路与实际Sample分母混淆", r.Status().Models)
	}
	r.modelSnapshots = newModelSnapshotCache(firstBytes-1, 10)
	r4Prepare(t, r, times)
	if r.Status().Models.SnapshotCacheEntries != 0 || r.Status().Models.SnapshotBudgetBypasses != 3 {
		t.Fatal("单体过大没有走完整旁路", r.Status().Models)
	}
	for _, o := range r.scene.objects {
		o.sampler.Reset()
		_, _ = o.sampler.Sample(mdx.ClassicSampleInput{Time: mdx.ClassicTime{Sequence: 99}, InstanceWorld: identity()})
	}
	for id, b := range r4FrameBodies(r, oldFrame) {
		if !bytes.Equal(b, oldBodies[id]) {
			t.Fatal("旧自有正文借用了失败/Reset的scratch", id)
		}
	}
	r.modelSnapshots = newModelSnapshotCache(modelSnapshotByteLimit, 2)
	for round := 0; round < 8; round++ {
		r4Prepare(t, r, times)
		if len(r.modelSnapshots.entries) > 2 || r.modelSnapshots.bytes > modelSnapshotByteLimit {
			t.Fatal("当前entry上限失效")
		}
	}
	if e := r.Close(); e != nil || r.modelSnapshots != nil || r.modelFrame != nil {
		t.Fatal("Close未清派生memo", e)
	}
}

func TestR4RendererSnapshotOldFramesCaptureAndRecovery(t *testing.T) {
	input := r4Scene("dynamic", 1)
	r, _ := r4Open(t, input)
	times := r4Times{assets: input.Models}
	r4Prepare(t, r, times)
	oldFrame := r.modelFrame
	oldBody := r4FrameBodies(r, oldFrame)[input.Objects[0].ID]
	packets, e := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64})
	if e != nil || len(packets) != 1 {
		t.Fatal(e)
	}
	old := packets[0]
	var uploads [][]byte
	for _, u := range old.Uploads {
		uploads = append(uploads, append([]byte(nil), u.Source...))
	}
	times.frame = 500
	r4Prepare(t, r, times)
	if !bytes.Equal(oldBody, r4FrameBodies(r, oldFrame)[input.Objects[0].ID]) {
		t.Fatal("未捕获旧frame正文被下一miss改写")
	}
	fresh, e := r.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64})
	if e != nil || len(fresh) != 1 || old.Passes[0].Runs[len(old.Passes[0].Runs)-1].Bindings == fresh[0].Passes[0].Runs[len(fresh[0].Passes[0].Runs)-1].Bindings {
		t.Fatal("活旧包被新包复用页", e)
	}
	for i, b := range uploads {
		if !bytes.Equal(old.Uploads[i].Source, b) {
			t.Fatal("旧包上传正文被改写", i)
		}
	}
	completeTestFrame(r, fresh[0])
	presentTestFrame(r, fresh[0])
	latest := *r.Status().LastPresented
	presentTestFrame(r, old)
	completeTestFrame(r, old)
	if *r.Status().LastPresented != latest {
		t.Fatal("旧回调倒退完整成功票据")
	}
	old.Lease.Release()
	fresh[0].Lease.Release()
	cp, e := r.ExportModelState()
	if e != nil {
		t.Fatal(e)
	}
	shadow, e := r.ExportFixedShadowState()
	if e != nil {
		t.Fatal(e)
	}
	input.ModelRecovery, input.FixedShadowState = cp, &shadow
	next, _ := r4Open(t, input)
	if next.modelSnapshots.bytes != 0 || len(next.modelSnapshots.entries) != 0 || next.lastSampleSerial != cp.Info().LastSampleSerial {
		t.Fatal("恢复继承了cache或丢sample边界")
	}
	r4Prepare(t, next, times)
	if next.Status().Models.SamplerCalls != 1 || next.modelFrame.timeline != 500 {
		t.Fatal("恢复没按当前时基真实重建")
	}
	if e := next.SetSuspended(true); e != nil {
		t.Fatal(e)
	}
	if p, e := next.CaptureSceneFrame(engine.RenderFrame{Width: 64, Height: 64}); e != nil || len(p) != 0 {
		t.Fatal("暂停虚发包", e)
	}
	if e := next.SetSuspended(false); e != nil {
		t.Fatal(e)
	}
	r4Prepare(t, next, times)
	if next.Status().Models.ReusedSnapshots != 1 || next.modelFrame.sample <= cp.Info().LastSampleSerial {
		t.Fatal("恢复后memo命中借了旧身份")
	}
}

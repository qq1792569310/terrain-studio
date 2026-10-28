package render

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"strconv"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

type r34ScalarBinding struct {
	asset  AssetKey
	source LogicalSourceKey
	result *mdx.ClassicScalarResult
	time   mdx.ClassicTime
}
type r34ScalarInputs map[ObjectID]r34ScalarBinding

func (m r34ScalarInputs) ResolveClassicTime(id ObjectID, asset AssetKey) (mdx.ClassicTime, error) {
	b, ok := m[id]
	if !ok || b.asset != asset {
		return mdx.ClassicTime{}, ErrConflict
	}
	return b.time, nil
}
func (m r34ScalarInputs) ResolveClassicScalarResult(id ObjectID, asset AssetKey, source LogicalSourceKey) (*mdx.ClassicScalarResult, error) {
	b, ok := m[id]
	if !ok || b.asset != asset || b.source != source {
		return nil, ErrConflict
	}
	return b.result, nil
}

// 输入经真实MDL编码/MDX编译；只把独立字面给消费者，不在夹具内求expected。
func r34ScalarSource(end int32, globals, alpha, layer string) string {
	return `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,` + strconv.Itoa(int(end)) + `}, NonLooping, } }
` + globals + `
Textures 1 { Bitmap { Image "scalar.blp", } }
Materials 1 { Material { Layer { FilterMode None, Unshaded, static TextureID 0, ` + layer + ` } } }
Bone "Root" { ObjectId 0, GeosetId Multiple, GeosetAnimId None, }
PivotPoints 1 { {0,0,0}, }
Geoset {
 Vertices 3 { {-96,-96,128}, {96,-96,128}, {0,96,128}, }
 Normals 3 { {0,0,1}, {0,0,1}, {0,0,1}, }
 TVertices 3 { {0,0}, {1,0}, {0,1}, } VertexGroup {0,0,0,}
 Faces 1 3 { Triangles { {0,1,2}, } } Groups 1 1 { Matrices {0}, }
 MaterialID 0, MinimumExtent {-96,-96,128}, MaximumExtent {96,96,128},
}
GeosetAnim { GeosetId 0, static Color {1,1,1}, ` + alpha + ` }`
}

func r34ScalarAsset(t testing.TB, body []byte, key byte) ModelAsset {
	t.Helper()
	d, err := mdx.CompileClassicGameScalar(body, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
	if err != nil {
		t.Fatal("R34合法源未达显式Game标量编译", err)
	}
	a := ModelAsset{Key: AssetKey{key}, SourceKey: GameClassicScalarSourceKey(GameClassicMaterialSourceKey(LogicalSourceKey{key, 1})), RuntimeSourceKey: LogicalSourceKey{key, 2}, Definition: d}
	for _, q := range d.TextureRequirements() {
		a.Textures = append(a.Textures, ModelTextureBinding{TextureID: q.TextureID, Texture: AssetKey{2}, SourceKey: LogicalSourceKey{2}, NativeSamplerFlags: 2})
	}
	return a
}
func r34ScalarPrepare(t testing.TB, d *mdx.ClassicDefinition, before *mdx.ClassicScalarState, tm mdx.ClassicTime, opacity byte, preF bool, pub *mdx.ModelPublication) (*mdx.ClassicScalarState, *mdx.ClassicScalarResult) {
	t.Helper()
	if before == nil {
		var err error
		before, err = d.NewScalarState()
		if err != nil {
			t.Fatal(err)
		}
	}
	next, result, err := d.PrepareScalar(before, mdx.ClassicScalarPrepareInput{Time: tm, Opacity: opacity, PreF: preF, Publication: pub})
	if err != nil || result == nil {
		t.Fatal("R34真实宿主候选求值失败", err)
	}
	return next, result
}
func r34ScalarFrame(r *Renderer, inputs r34ScalarInputs, global uint32) ModelFrameInput {
	return ModelFrameInput{DocID: r.scene.docID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, GlobalElapsedMS: global, Times: inputs, ScalarResults: inputs}
}
func r34ScalarBindingFor(a ModelAsset, result *mdx.ClassicScalarResult) r34ScalarBinding {
	return r34ScalarBinding{asset: a.Key, source: a.SourceKey, result: result, time: result.Info().Time}
}

// 独立外包GPU沿已有packet旁录核全部GEOS，包括因零alpha未产生run的源。
type R34ScalarPacketFact struct {
	Sources []R30VersionFact
	Geosets []R31AppearanceFact
}

func R34TestInspectScalarPacket(r *Renderer, p rendering.SceneFramePacket) (R34ScalarPacketFact, error) {
	sources, err := R30TestVersionFacts(r, p)
	if err != nil {
		return R34ScalarPacketFact{}, err
	}
	if r.modelFrame == nil {
		return R34ScalarPacketFact{}, ErrConflict
	}
	out := R34ScalarPacketFact{Sources: sources}
	for _, g := range r.modelFrame.geos {
		if len(g.layers) != 1 {
			return out, ErrConflict
		}
		layer := g.layers[0]
		out.Geosets = append(out.Geosets, R31AppearanceFact{Object: g.object.object.ID, Definition: g.source.asset.Definition.Info().Key, RawAlphaBits: math.Float32bits(g.state.RawAlpha), PackedBGRA: g.state.PackedBGRA, LayerVisibility: layer.visibility, Packed: layer.draw.packed, Blend: layer.draw.descriptor[5], Unshaded: layer.draw.source.Shading & 1})
	}
	return out, nil
}

func TestR34GameScalarFrameConsumersAndRecovery(t *testing.T) {
	bodySource := r34ScalarSource(1000, "", `Alpha 2 { DontInterp, 0:0.5, 500:1, }`, `Alpha 2 { DontInterp, 0:1, 500:0.25, }`)
	t.Run("ordinary_result_binding_and_snapshot_reuse", func(t *testing.T) {
		a := r34ScalarAsset(t, r30Wire(t, bodySource, 800), 240)
		s := r30Scene(a)
		r, _ := r13Open(t, s)
		state, res := r34ScalarPrepare(t, a.Definition, nil, mdx.ClassicTime{Sequence: 0}, 255, false, nil)
		inputs := r34ScalarInputs{{1, 1}: r34ScalarBindingFor(a, res)}
		if err := r.PrepareModelFrame(r34ScalarFrame(r, inputs, 0)); err != nil {
			t.Fatal(err)
		}
		p := r31AssertPacket(t, r, 0x7fffffff, 0x7fffffff, 255, 256, 0)
		r30FinishFrame(r, p)
		_, same := r34ScalarPrepare(t, a.Definition, state, mdx.ClassicTime{Sequence: 0, FrameMS: 100}, 255, true, nil)
		if same.Info().BodyKey != res.Info().BodyKey || same.Info().Time == res.Info().Time {
			t.Fatal("夹具未形成新Time/同实际正文")
		}
		inputs[ObjectID{1, 1}] = r34ScalarBindingFor(a, same)
		if err := r.PrepareModelFrame(r34ScalarFrame(r, inputs, 0)); err != nil {
			t.Fatal(err)
		}
		if r.Status().Models.ReusedSnapshots != 1 || r.Status().Models.SamplerCalls != 0 || r.modelFrame.timeline != 0 {
			t.Fatal("只读结果未达真实复用", r.Status().Models)
		}
		p = r31AssertPacket(t, r, 0x7fffffff, 0x7fffffff, 255, 256, 0)
		r30FinishFrame(r, p)
		old := r.modelFrame
		bad := inputs[ObjectID{1, 1}]
		bad.time.FrameMS = 101
		inputs[ObjectID{1, 1}] = bad
		if err := r.PrepareModelFrame(r34ScalarFrame(r, inputs, 0)); err == nil || r.modelFrame != old {
			t.Fatal("Time不符借cache通过或污染旧frame", err)
		}
		bad = r34ScalarBindingFor(a, same)
		bad.source = LogicalSourceKey{99}
		inputs[ObjectID{1, 1}] = bad
		if err := r.PrepareModelFrame(r34ScalarFrame(r, inputs, 0)); !errors.Is(err, ErrConflict) {
			t.Fatal("resolver来源门失效", err)
		}
		inputs[ObjectID{1, 1}] = r34ScalarBindingFor(a, same)
		wrongOpacity := r.scene.objects[ObjectID{1, 1}].object.Appearance
		wrongOpacity.Opacity = 127
		r31Update(t, r, wrongOpacity)
		if err := r.PrepareModelFrame(r34ScalarFrame(r, inputs, 0)); err == nil {
			t.Fatal("旧opacity结果被当新输入")
		}
	})
	t.Run("derived_local_time_and_mixed_publication", func(t *testing.T) {
		a := r34ScalarAsset(t, r30Wire(t, bodySource, 800), 241)
		s := r30Scene(a)
		s.Objects = nil
		r, _ := r13Open(t, s)
		_, res := r34ScalarPrepare(t, a.Definition, nil, mdx.ClassicTime{Sequence: 0, FrameMS: 50, GlobalElapsedMS: 299}, 255, false, nil)
		d := DerivedModelFrame{ModelInstanceID: 501, Generation: 3, Asset: a.Key, SourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance(), Time: res.Info().Time, ScalarResult: res}
		in := r34ScalarFrame(r, nil, 300)
		in.DerivedModels = []DerivedModelFrame{d}
		if err := r.PrepareModelFrame(in); err != nil || r.Status().Models.SampledInstances != 1 {
			t.Fatal("派生本地时基/结果未到真实Prepare", err)
		}
		p := r31AssertPacket(t, r, 0x7fffffff, 0x7fffffff, 255, 256, 0)
		r30FinishFrame(r, p)
		old := r.modelFrame
		d.Generation = 0
		in = r34ScalarFrame(r, nil, 300)
		in.DerivedModels = []DerivedModelFrame{d}
		if err := r.PrepareModelFrame(in); !errors.Is(err, ErrConflict) || r.modelFrame != old {
			t.Fatal("派生代门失效", err)
		}
		mixedBody := r30Wire(t, r16Source(true, true, 2)+`GeosetAnim { GeosetId 0, static Alpha 0.5, }`, 800)
		m := r30Asset(t, mixedBody, 242, true, true, true)
		m.Definition = r34ScalarAsset(t, mixedBody, 242).Definition
		m.SourceKey = GameClassicScalarSourceKey(m.SourceKey)
		ms := r30Scene(m)
		rt := R16TestNewRuntime(t, ms.DocID, ms.Models, []uint64{101})
		world := identity()
		for i, x := range []float32{-96, -32, 32} {
			world[12] = x
			rt.Publish(t, 101, world, classicFixtureCamera(), 1, uint32(1000+i*500), uint32(3000+i*500))
		}
		ms.Objects[0].World = world
		mr, _ := r13Open(t, ms)
		mi := rt.Input(t, mr)
		pub := rt.Publications[101]
		info := pub.Info()
		_, mixed := r34ScalarPrepare(t, m.Definition, nil, pub.ClassicInput(255).Time, 255, false, pub)
		mi.ScalarResults = r34ScalarInputs{{1, 1}: r34ScalarBindingFor(m, mixed)}
		if err := mr.PrepareModelFrame(mi); err != nil || mr.Status().Ribbon.LayerRuns != 2 || mr.Status().PRE2.LiveParticles == 0 {
			t.Fatal("共同publication未达完整mixed消费", err)
		}
		mp := r13Freeze(t, mr)
		R16TestInspectPacket(t, mr, mp)
		r30FinishFrame(mr, mp)
		if pub.Info() != info || !mixed.Info().HasPublication || mixed.Info().PoseKey == ([32]byte{}) {
			t.Fatal("渲染改变共享pub或丢preF视觉绑定")
		}
		_, plain := r34ScalarPrepare(t, m.Definition, nil, mixed.Info().Time, 255, false, nil)
		mi = rt.Input(t, mr)
		mi.ScalarResults = r34ScalarInputs{{1, 1}: r34ScalarBindingFor(m, plain)}
		if err := mr.PrepareModelFrame(mi); err == nil {
			t.Fatal("plain结果绕过mixed PoseKey门")
		}
	})
	t.Run("failed_prepare_keeps_old_packet_and_warm_rebind", func(t *testing.T) {
		body := r30Wire(t, bodySource, 800)
		a := r34ScalarAsset(t, body, 243)
		s := r30Scene(a)
		second := s.Objects[0]
		second.ID = ObjectID{2, 1}
		second.World[12] = 192
		s.Objects = append(s.Objects, second)
		r, _ := r13Open(t, s)
		state, res := r34ScalarPrepare(t, a.Definition, nil, mdx.ClassicTime{Sequence: 0}, 255, false, nil)
		inputs := r34ScalarInputs{{1, 1}: r34ScalarBindingFor(a, res), {2, 1}: r34ScalarBindingFor(a, res)}
		if err := r.PrepareModelFrame(r34ScalarFrame(r, inputs, 0)); err != nil {
			t.Fatal(err)
		}
		oldFrame := r.modelFrame
		cache := r.modelSnapshots.entries[ObjectID{1, 1}]
		old := r13Freeze(t, r)
		push := append([]byte(nil), old.Passes[0].Push...)
		var uploads [][]byte
		for _, u := range old.Uploads {
			uploads = append(uploads, append([]byte(nil), u.Source...))
		}
		_, fresh := r34ScalarPrepare(t, a.Definition, state, mdx.ClassicTime{Sequence: 0, FrameMS: 500}, 255, true, nil)
		inputs[ObjectID{1, 1}] = r34ScalarBindingFor(a, fresh)
		delete(inputs, ObjectID{2, 1})
		if err := r.PrepareModelFrame(r34ScalarFrame(r, inputs, 0)); err == nil || r.modelFrame != oldFrame || r.modelSnapshots.entries[ObjectID{1, 1}] != cache {
			t.Fatal("后对象失败提前提交候选frame/cache", err)
		}
		inputs[ObjectID{2, 1}] = r34ScalarBindingFor(a, fresh)
		if err := r.PrepareModelFrame(r34ScalarFrame(r, inputs, 0)); err != nil {
			t.Fatal(err)
		}
		nextPacket := r13Freeze(t, r)
		if bytes.Equal(nextPacket.Passes[0].Push, push) || !bytes.Equal(old.Passes[0].Push, push) || oldFrame.geos[0].state.PackedBGRA != 0x7fffffff {
			t.Fatal("新正文未实变或旧flight被写")
		}
		for i, u := range old.Uploads {
			if !bytes.Equal(u.Source, uploads[i]) {
				t.Fatal("旧上传被后续样本改写")
			}
		}
		completeTestFrame(r, nextPacket)
		presentTestFrame(r, nextPacket)
		latest := *r.Status().LastPresented
		presentTestFrame(r, old)
		completeTestFrame(r, old)
		if *r.Status().LastPresented != latest {
			t.Fatal("旧回调倒退票据")
		}
		old.Lease.Release()
		nextPacket.Lease.Release()
		freshDefinition := r34ScalarAsset(t, body, 243)
		if freshDefinition.Definition == a.Definition || freshDefinition.Definition.Info().Key != a.Definition.Info().Key {
			t.Fatal("暖输入没有真正重新编译同完整键")
		}
		s.Models = []ModelAsset{freshDefinition}
		warm := r29Recover(t, r, s)
		if err := warm.PrepareModelFrame(r34ScalarFrame(warm, inputs, 0)); err != nil {
			t.Fatal("同完整Key不能借已接纳结果暖绑定", err)
		}
		p := r13Freeze(t, warm)
		facts, err := R31TestInspectAppearancePacket(warm, p)
		if err != nil || len(facts) != 2 {
			t.Fatal(err, facts)
		}
		for _, f := range facts {
			if f.Packed != 0x3fffffff || f.LayerVisibility != 63 {
				t.Fatal("warm丢实际标量字节", f)
			}
		}
		r30FinishFrame(warm, p)
		if !reflect.DeepEqual(warm.scene.modelTokens, r.scene.modelTokens) {
			t.Fatal("暖恢复改变逻辑来源身份")
		}
	})
	t.Run("scalar_source_token_alias_and_special_bits", func(t *testing.T) {
		body := r30Wire(t, bodySource, 800)
		o := mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8}
		legacy, err := mdx.CompileClassic(body, o)
		if err != nil {
			t.Fatal(err)
		}
		material, err := mdx.CompileClassicGame(body, o, mdx.ClassicMaterialGameD3D9)
		if err != nil {
			t.Fatal(err)
		}
		scalar := r34ScalarAsset(t, body, 244)
		other := r34ScalarAsset(t, r30Wire(t, r34ScalarSource(1001, "", `Alpha 2 { DontInterp, 0:0.5, 500:1, }`, `Alpha 2 { DontInterp, 0:1, 500:0.25, }`), 800), 247)
		if other.Definition.Info().SharedKey == scalar.Definition.Info().SharedKey {
			t.Fatal("异共同正文的真实编译前提未成立")
		}
		l := LogicalSourceKey{70}
		m := GameClassicMaterialSourceKey(l)
		sm := GameClassicScalarSourceKey(m)
		for _, order := range [][]int{{0, 1, 2}, {2, 1, 0}, {1, 2, 0}} {
			s := r30Scene(scalar)
			s.Models = nil
			s.Objects = nil
			for _, n := range order {
				a := scalar
				a.Key = AssetKey{byte(40 + n)}
				a.SourceKey = []LogicalSourceKey{l, m, sm}[n]
				a.Definition = []*mdx.ClassicDefinition{legacy, material, scalar.Definition}[n]
				s.Models = append(s.Models, a)
				s.Objects = append(s.Objects, Object{ID: ObjectID{uint32(n + 1), 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()})
			}
			r, _ := r13Open(t, s)
			tokens := r.scene.modelTokens
			if !reflect.DeepEqual(tokens.geos[l], tokens.geos[m]) || !reflect.DeepEqual(tokens.geos[m], tokens.geos[sm]) || reflect.DeepEqual(tokens.descriptors[l], tokens.descriptors[sm]) {
				t.Fatal("实际注册顺序未保有限有向同几何身份", order)
			}
			for _, different := range []uint8{0, 1, 2} {
				a := scalar
				a.Key = AssetKey{88}
				a.SourceKey = sm
				if different == 1 {
					a.RuntimeSourceKey = LogicalSourceKey{89}
				} else if different == 0 {
					a.SourceKey = GameClassicScalarSourceKey(GameClassicMaterialSourceKey(LogicalSourceKey{71}))
				} else {
					a.Definition = other.Definition
				}
				base := s.Models[0]
				base.Key = AssetKey{87}
				base.Definition = legacy
				base.SourceKey = l
				q := r30Scene(base)
				q.Models = []ModelAsset{base, a}
				q.Objects = append(q.Objects, Object{ID: ObjectID{2, 1}, Asset: a.Key, ModelSourceKey: a.SourceKey, World: identity(), Appearance: classicFixtureAppearance()})
				rr, _ := r13Open(t, q)
				if reflect.DeepEqual(rr.scene.modelTokens.geos[l], rr.scene.modelTokens.geos[a.SourceKey]) {
					t.Fatal("不同声明/物理来源/SharedKey被合并", different)
				}
			}
		}
		max := r31Number(0x7f7fffff)
		source := r34ScalarSource(701, `GlobalSequences 1 { Duration 1000, }`, `Alpha 2 { Linear, GlobalSeqId 0, 0:`+max+`, 700:`+max+`, }`, `static Alpha 1,`)
		n := r34ScalarAsset(t, r30Wire(t, source, 800), 245)
		s := r30Scene(n)
		r, _ := r13Open(t, s)
		_, nan := r34ScalarPrepare(t, n.Definition, nil, mdx.ClassicTime{Sequence: 0, GlobalElapsedMS: 900}, 255, false, nil)
		bits, alpha, err := nan.Geoset(0)
		if err != nil || bits&0x7f800000 != 0x7f800000 || bits&0x007fffff == 0 || alpha != 0 {
			t.Fatal("有限作者未到NaN raw/byte消费", bits, alpha, err)
		}
		if err := r.PrepareModelFrame(r34ScalarFrame(r, r34ScalarInputs{{1, 1}: r34ScalarBindingFor(n, nan)}, 900)); err != nil || math.Float32bits(r.modelFrame.geos[0].state.RawAlpha) != bits {
			t.Fatal("renderer错误拒绝/改写scalar NaN", err)
		}
		z := r34ScalarAsset(t, r30Wire(t, r34ScalarSource(1000, "", `Alpha 2 { DontInterp, 0:-0, 500:0, }`, `static Alpha 1,`), 800), 246)
		zs := r30Scene(z)
		zr, _ := r13Open(t, zs)
		zstate, negative := r34ScalarPrepare(t, z.Definition, nil, mdx.ClassicTime{Sequence: 0}, 255, false, nil)
		_, positive := r34ScalarPrepare(t, z.Definition, zstate, mdx.ClassicTime{Sequence: 0, FrameMS: 500}, 255, true, nil)
		if negative.Info().BodyKey == positive.Info().BodyKey {
			t.Fatal("有符号零被内容证明合并")
		}
		if err := zr.PrepareModelFrame(r34ScalarFrame(zr, r34ScalarInputs{{1, 1}: r34ScalarBindingFor(z, negative)}, 0)); err != nil || math.Float32bits(zr.modelFrame.geos[0].state.RawAlpha) != 0x80000000 {
			t.Fatal("负零未保到snapshot", err)
		}
		sample, err := z.Definition.NewSampler().Sample(mdx.ClassicSampleInput{Time: negative.Info().Time, InstanceWorld: war3World(identity()), Camera: classicFixtureCamera(), Opacity: 255, Scalar: negative})
		if err != nil {
			t.Fatal(err)
		}
		sample.Groups[0][0] = float32(math.NaN())
		obj := zr.scene.objects[ObjectID{1, 1}]
		src := zr.scene.modelSources[sourceID(obj.object)]
		if _, err := prepareModelSnapshot(obj, src, zr.scene.modelTokens, [3]byte{255, 255, 255}, mdx.ClassicSampleKey{}, sample); !errors.Is(err, ErrInvalidInput) {
			t.Fatal("标量特殊值放宽了原矩阵finite门", err)
		}
	})
}

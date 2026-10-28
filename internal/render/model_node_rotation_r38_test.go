package render

import (
	"bytes"
	"crypto/sha256"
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

type r38RotationSource struct {
	ID                 string
	SourceBase64       []byte
	SourceBytes        int
	Mesh, PRE2, Ribbon bool
}

type r38RotationObject struct {
	Slot                  uint32
	Source                string
	World                 [16]float32
	Time                  mdx.ClassicTime
	ModelInstanceID       uint64
	AllBad                bool
	ExpectedGroupBits     [12]uint32
	ExpectedGroupClasses  []string
	FirstTick, SecondTick uint32
	IncrementMS           int32
}

type r38RotationOracle struct {
	SchemaVersion int
	Frozen        bool
	Sources       []r38RotationSource
	Objects       []r38RotationObject
}

// 只消费A事前独立冻结的原始wire和矩阵；不调用产品生成expected。
func r38ReadRotationOracle(t testing.TB) r38RotationOracle {
	t.Helper()
	path := filepath.Join("..", "..", "tmp", "r38-game-node-rotation-20261029", "a", "gpu-expected-r0.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("R38缺独立冻结旋转输入", err)
	}
	var oracle r38RotationOracle
	if err = json.Unmarshal(body, &oracle); err != nil || oracle.SchemaVersion != 1 || !oracle.Frozen || len(oracle.Sources) != 2 || len(oracle.Objects) != 4 {
		t.Fatal("R38独立输入形状不符", err)
	}
	return oracle
}

func r38RotationCase(t testing.TB, oracle r38RotationOracle, bad bool) (r38RotationSource, r38RotationObject) {
	t.Helper()
	for _, object := range oracle.Objects {
		if object.AllBad != bad {
			continue
		}
		for _, source := range oracle.Sources {
			if source.ID == object.Source {
				if source.SourceBytes != len(source.SourceBase64) || !source.Mesh || source.PRE2 != bad || source.Ribbon != bad {
					t.Fatal("R38有限raw／真实三消费者源不符", source.ID)
				}
				return source, object
			}
		}
	}
	t.Fatal("R38独立目录缺目标源", bad)
	return r38RotationSource{}, r38RotationObject{}
}

// 三类sampler按原TEXS资格分别登记；不把raw flags1/2强制并到clamp2。
func r38RotationScene(a ModelAsset) (InitialScene, ModelAsset) {
	s := r30Scene(a)
	bind := func(b *ModelTextureBinding) {
		key := AssetKey{byte(100 + b.NativeSamplerFlags)}
		b.Texture, b.SourceKey = key, LogicalSourceKey(key)
		for _, old := range s.Textures {
			if old.Key == key {
				return
			}
		}
		s.Textures = append(s.Textures, TextureAsset{Key: key, ModelSampler: true, NativeSamplerFlags: b.NativeSamplerFlags, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{220, 20, 30, 255}}}})
	}
	for i := range a.Textures {
		bind(&a.Textures[i])
	}
	for i := range a.PRE2Textures {
		bind(&a.PRE2Textures[i].Binding)
	}
	for i := range a.RibbonTextures {
		bind(&a.RibbonTextures[i].Binding)
	}
	s.Models = []ModelAsset{a}
	return s, a
}

type r38RotationTimes map[ObjectID]mdx.ClassicTime

func (m r38RotationTimes) ResolveClassicTime(id ObjectID, _ AssetKey) (mdx.ClassicTime, error) {
	tm, ok := m[id]
	if !ok {
		return mdx.ClassicTime{}, ErrConflict
	}
	return tm, nil
}

// 私有正文只读来源为model_snapshot.go、model_classic.go与frame.go的冻结目录；不注入或改写运行体。
func TestR38GameNodeRotationConsumersAndIdentity(t *testing.T) {
	oracle := r38ReadRotationOracle(t)
	t.Run("ordinary_rotation_matrix_bounds_normal_and_upload", func(t *testing.T) {
		source, gold := r38RotationCase(t, oracle, false)
		a := R37TestCompileAsset(t, source.SourceBase64, 230, true, false, false)
		s, a := r38RotationScene(a)
		s.Objects[0].World = gold.World
		r, _ := r13Open(t, s)
		assets := map[ObjectID]ModelAsset{{1, 1}: a}
		times := map[ObjectID]mdx.ClassicTime{{1, 1}: gold.Time}
		if err := r.PrepareModelFrame(R37TestFrozenInput(t, r, assets, times, nil)); err != nil {
			t.Fatal(err)
		}
		p := r13Freeze(t, r)
		fact, err := R37TestInspectNodePacket(r, p)
		if err != nil || len(fact.Geosets) != 1 || fact.ModelStorageBytes != 192 {
			t.Fatal("R38普通旋转未到真实完整storage", err, fact)
		}
		g := fact.Geosets[0]
		if g.NodeDomain != mdx.ClassicNodeGameArithmetic || len(g.Groups) != 1 || g.Groups[0] != gold.ExpectedGroupBits || !g.UploadedGroups || !g.BoundsValid || g.BoundsConservative || r.Status().Models.NormalFallbackMatrices != 0 {
			t.Fatal("R38有限旋转矩阵／bounds／normal／上传不等独立值", g)
		}
		for _, normal := range g.Normal {
			for _, word := range normal {
				if word&0x7f800000 == 0x7f800000 {
					t.Fatal("有限旋转的normal出现特殊值", normal)
				}
			}
		}
		legacy, err := mdx.CompileClassic(source.SourceBase64, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		old, err := legacy.NewSampler().Sample(mdx.ClassicSampleInput{Time: gold.Time, InstanceWorld: war3World(gold.World), Camera: r.view.NativeCamera, Opacity: 255})
		if err != nil || len(old.Groups) != 1 || r37MatrixBits(old.Groups[0]) == gold.ExpectedGroupBits {
			t.Fatal("R38独立有限输入不能区分旧非unit旋转", err, old.Groups)
		}
		r30FinishFrame(r, p)
	})

	t.Run("rotation_publication_and_fx_ieee_closure", func(t *testing.T) {
		source, gold := r38RotationCase(t, oracle, true)
		a := R37TestCompileAsset(t, source.SourceBase64, 231, true, true, true)
		s, a := r38RotationScene(a)
		s.Objects[0].World = gold.World
		r, _ := r13Open(t, s)
		rt := R16TestNewRuntime(t, s.DocID, []ModelAsset{a}, []uint64{gold.ModelInstanceID})
		R37TestPublish(t, rt, r, gold.ModelInstanceID, gold.World, uint32(gold.Time.FrameMS), gold.FirstTick, gold.Time.GlobalElapsedMS)
		R37TestAssertFirstActive(t, rt, r)
		R16TestGlobalStepDelta(t, rt, .25)
		R37TestPublishHeld(t, rt, r, gold.ModelInstanceID, gold.World, gold.SecondTick, gold.IncrementMS)
		pub := rt.Publications[gold.ModelInstanceID]
		visual := pub.ClassicInput(255).Time
		if visual.Sequence != gold.Time.Sequence || visual.FrameMS != gold.Time.FrameMS || pub.Info().PreviewGlobalElapsedMS != gold.Time.GlobalElapsedMS || pub.Info().NodeDomain != a.NodeDomain || rt.PRE2.Cost().LiveParticles != 8 || rt.States[gold.ModelInstanceID].Cost().LivePairs != 2 {
			t.Fatal("R38真实共同旋转发布时基／域／8出生／2环点不闭", visual, pub.Info(), rt.PRE2.Cost())
		}
		in := R37TestFrozenInput(t, r, map[ObjectID]ModelAsset{{1, 1}: a}, nil, rt)
		if err := r.PrepareModelFrame(in); err != nil {
			t.Fatal(err)
		}
		p := r13Freeze(t, r)
		fact, err := R37TestInspectNodePacket(r, p)
		if err != nil || len(fact.Geosets) != 1 || !fact.Geosets[0].BoundsValid || !fact.Geosets[0].BoundsConservative || !fact.Geosets[0].UploadedGroups {
			t.Fatal("R38 KGRT内部特殊矩阵被拒绝或unknown冒empty", err, fact)
		}
		for _, word := range fact.Geosets[0].Groups[0] {
			if word&0x7f800000 != 0x7f800000 || word&0x007fffff == 0 {
				t.Fatal("R38有限KGRT-Max源没有到达完整特殊矩阵", fact.Geosets[0])
			}
		}
		r37AssertAllBadFX(t, fact.PRE2)
		r37AssertAllBadFX(t, fact.Ribbon)
		if fact.PRE2Stats.LiveParticles != 8 || fact.PRE2Stats.Vertices != 64 || fact.PRE2Stats.Indices != 96 || fact.RibbonStats.NonEmptyStrips != 1 || fact.RibbonStats.LayerRuns != 2 || fact.RibbonStats.Vertices != 20 || fact.RibbonStats.WordIndices != 6 || len(fact.Ribbon[0].Vertices) != 20 || len(fact.Ribbon[0].Indices) != 6 {
			t.Fatal("R38完整FX pool／slot／WORD被缩减", fact.PRE2Stats, fact.RibbonStats)
		}
		for i, index := range fact.Ribbon[0].Indices {
			word, e := in.Ribbon.Index(0, uint32(i))
			if e != nil || index != uint32(word) {
				t.Fatal("R38原WORD片段被重写", i, index, word, e)
			}
		}
		r30FinishFrame(r, p)
		wrong := a
		wrong.NodeDomain = mdx.ClassicNodeLegacy
		if err := validateModelNodeDomain(wrong); !errors.Is(err, ErrConflict) {
			t.Fatal("手填域覆盖了真实Game定义", err)
		}
		_, _, err = mdx.NativeNodeTransform([16]float64{0: 1, 5: 1, 10: 1, 15: 1}, [3]float32{}, [3]float32{}, [3]float32{}, [3]float32{1, 1, 1}, [4]float32{float32(math.NaN()), 0, 0, 1}, 0, mdx.NativeNodeContext{})
		if err == nil {
			t.Fatal("外部quaternion借内部IEEE资格通过")
		}
		// 独立PRE2经自己的公开PublishParams分支，不借共同pose冒该支通过。
		only := R37TestCompileAsset(t, source.SourceBase64, 232, false, true, false)
		ps, only := r38RotationScene(only)
		ps.Objects[0].World = gold.World
		pr, _ := r13Open(t, ps)
		// pre2_fixture_test.go的Input固定Object1→model101/gen1；克隆和发布沿该映射，不重写目录绕过身份门。
		const independentModelID uint64 = 101
		particles := R13TestRuntimeFor(t, ps.DocID, []ModelAsset{only}, []uint64{independentModelID})
		input := mdx.PRE2PublishInput{NodeDomain: mdx.ClassicNodeGameArithmetic, Time: gold.Time, ModelWorld: war3World(gold.World), Camera: pr.view.NativeCamera, Deltas: []mdx.PRE2EmitterDelta{{SourceOrdinal: 0, Seconds: .001}}}
		if err = particles.System.PublishParams(particles.Keys[independentModelID], input); err != nil {
			t.Fatal(err)
		}
		particles.PosePublishSerial++
		particles.Step(t, .25)
		input.Deltas[0].Seconds = .5
		if err = particles.System.PublishParams(particles.Keys[independentModelID], input); err != nil {
			t.Fatal(err)
		}
		particles.PosePublishSerial++
		frozen := particles.Input(t, pr)
		emitter, emitterErr := frozen.PRE2.Emitter(0)
		if emitterErr != nil || frozen.PRE2.EmitterCount() != 1 || emitter.ModelInstanceID != independentModelID || emitter.Generation != 1 || emitter.NodeDomain != mdx.ClassicNodeGameArithmetic || len(emitter.Live) != 8 || frozen.PRE2ObjectInstances[ObjectID{1, 1}] != independentModelID || len(frozen.PRE2DrawModels) != 1 || frozen.PRE2DrawModels[0] != (PRE2ModelIdentity{independentModelID, 1}) {
			t.Fatal("独立PRE2实际快照与同代提交目录不一致", emitterErr, emitter, frozen.PRE2ObjectInstances, frozen.PRE2DrawModels)
		}
		if err = pr.PrepareModelFrame(frozen); err != nil {
			t.Fatal(err)
		}
		packet := r13Freeze(t, pr)
		independent, err := R37TestInspectNodePacket(pr, packet)
		if err != nil || independent.PRE2Stats.LiveParticles != 8 || independent.PRE2Stats.Vertices != 64 || independent.PRE2Stats.Indices != 96 {
			t.Fatal("独立KGRT PRE2没有实际8个完整粒子", err, independent.PRE2Stats)
		}
		r37AssertAllBadFX(t, independent.PRE2)
		r30FinishFrame(pr, packet)
	})

	t.Run("rotation_fullkey_source_alias_and_warm_rebind", func(t *testing.T) {
		source, gold := r38RotationCase(t, oracle, false)
		a := R37TestCompileAsset(t, source.SourceBase64, 233, true, false, false)
		s, a := r38RotationScene(a)
		base := LogicalSourceKey{233, 1}
		legacy := a
		legacy.Key, legacy.SourceKey, legacy.NodeDomain = AssetKey{234}, base, mdx.ClassicNodeLegacy
		var err error
		legacy.Definition, err = mdx.CompileClassic(source.SourceBase64, mdx.ClassicCompileOptions{Format: mdx.ClassicBinaryMDX, Target: mdx.ClassicKKWEEditorD3D8})
		if err != nil {
			t.Fatal(err)
		}
		if a.Definition.Info().Key == legacy.Definition.Info().Key || a.Definition.Info().SharedKey != legacy.Definition.Info().SharedKey || !pairedClassicSourceKeys(a, legacy) || !pairedClassicSourceKeys(legacy, a) {
			t.Fatal("R38新完整定义和有向物理等价边不符")
		}
		oldHash := sha256.New()
		oldHash.Write([]byte("game-model-node-arithmetic-source-v1\x00\x01"))
		oldBase := GameClassicScalarSourceKey(GameClassicMaterialSourceKey(base))
		oldHash.Write(oldBase[:])
		oldView := a
		copy(oldView.SourceKey[:], oldHash.Sum(nil))
		if oldView.SourceKey == a.SourceKey || pairedClassicSourceKeys(oldView, legacy) || modelCatalogHash([]ModelAsset{oldView}) == modelCatalogHash([]ModelAsset{a}) {
			t.Fatal("N1被错误升级为N2 alias或恢复目录")
		}
		s.Models = append(s.Models, legacy)
		second := s.Objects[0]
		second.ID, second.Asset, second.ModelSourceKey = ObjectID{2, 1}, legacy.Key, legacy.SourceKey
		second.World[12] = 128
		s.Objects = append(s.Objects, second)
		r, _ := r13Open(t, s)
		_, result := r34ScalarPrepare(t, a.Definition, nil, gold.Time, 255, false, nil)
		in := ModelFrameInput{DocID: s.DocID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, GlobalElapsedMS: gold.Time.GlobalElapsedMS, Times: r38RotationTimes{{1, 1}: gold.Time, {2, 1}: gold.Time}, ScalarResults: r34ScalarInputs{{1, 1}: r34ScalarBindingFor(a, result)}}
		if err = r.PrepareModelFrame(in); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(r.scene.modelTokens.geos[a.SourceKey], r.scene.modelTokens.geos[legacy.SourceKey]) || len(r.scene.modelTokens.geos[a.SourceKey]) == 0 {
			t.Fatal("同SharedKey/runtime的真实GEOS token未共享")
		}
		r30FinishFrame(r, r13Freeze(t, r))
		warm := r29Recover(t, r, s)
		in.SampleSerial = warm.lastSampleSerial + 1
		if err = warm.PrepareModelFrame(in); err != nil || warm.scene.modelCatalog != r.scene.modelCatalog || !reflect.DeepEqual(warm.scene.modelTokens, r.scene.modelTokens) {
			t.Fatal("同N2来源暖恢复未保真实token目录", err)
		}
		r30FinishFrame(warm, r13Freeze(t, warm))
		badSource, _ := r38RotationCase(t, oracle, true)
		pure := R37TestCompileAsset(t, badSource.SourceBase64, 235, false, true, true)
		pureScene, pure := r38RotationScene(pure)
		pureOld := pure
		pureOld.NodeDomain, pureOld.SourceKey = mdx.ClassicNodeLegacy, LogicalSourceKey{235, 1}
		pureScene.Models, pureScene.Objects = []ModelAsset{pure, pureOld}, nil
		physical, _ := r13Open(t, pureScene)
		left := physical.scene.modelSources[modelSourceID{pure.Key, pure.SourceKey}]
		right := physical.scene.modelSources[modelSourceID{pureOld.Key, pureOld.SourceKey}]
		if left == nil || right == nil || left.gpu != right.gpu || left.asset.NodeDomain != mdx.ClassicNodeGameArithmetic || right.asset.NodeDomain != mdx.ClassicNodeLegacy || pure.RuntimeSourceKey != pureOld.RuntimeSourceKey || pure.PRE2.Info().Key != pureOld.PRE2.Info().Key || pure.Ribbon.Info().Key != pureOld.Ribbon.Info().Key {
			t.Fatal("纯FX逻辑view被合并或物理定义被拆分")
		}
	})

	t.Run("rotation_failed_candidate_keeps_old_flight", func(t *testing.T) {
		// 本输入来自已封ratio反例；wire是输入，不用Sampler输出构造expected。
		mdl := r34ScalarSource(33554435, "", "static Alpha 1,", "static Alpha 1,")
		mdl = strings.Replace(mdl, "Bone \"Root\" {", "Bone \"Root\" { Rotation 2 { Linear, 0:{1,0,0,1},33554435:{0,1,0,1}, }", 1)
		a := R37TestCompileAsset(t, r30Wire(t, mdl, 800), 236, true, false, false)
		s, a := r38RotationScene(a)
		r, _ := r13Open(t, s)
		assets := map[ObjectID]ModelAsset{{1, 1}: a}
		times := map[ObjectID]mdx.ClassicTime{{1, 1}: {Sequence: 0, FrameMS: 16777217, GlobalElapsedMS: 900}}
		if err := r.PrepareModelFrame(R37TestFrozenInput(t, r, assets, times, nil)); err != nil {
			t.Fatal(err)
		}
		before, cached := r.modelFrame, r.modelSnapshots.entries[ObjectID{1, 1}]
		old := r13Freeze(t, r)
		copies := make([][]byte, len(old.Uploads))
		for i, u := range old.Uploads {
			copies[i] = append([]byte(nil), u.Source...)
		}
		bad := R37TestFrozenInput(t, r, assets, times, nil)
		bad.ScalarResults = r34ScalarInputs{}
		if err := r.PrepareModelFrame(bad); err == nil || r.modelFrame != before || r.modelSnapshots.entries[ObjectID{1, 1}] != cached {
			t.Fatal("失败旋转候选覆盖已冻结正文", err)
		}
		times[ObjectID{1, 1}] = mdx.ClassicTime{Sequence: 0, FrameMS: 16777218, GlobalElapsedMS: 900}
		if err := r.PrepareModelFrame(R37TestFrozenInput(t, r, assets, times, nil)); err != nil {
			t.Fatal(err)
		}
		nextBody := r.modelSnapshots.entries[ObjectID{1, 1}]
		if nextBody == cached || cached.proof.Equivalent(nextBody.proof) || reflect.DeepEqual(cached.groups, nextBody.groups) || r.lastSampleSerial != r.modelFrame.sample {
			t.Fatal("KGRT新ratio或proof被旧姿态缓存合并")
		}
		next := r13Freeze(t, r)
		for i, upload := range old.Uploads {
			if !bytes.Equal(upload.Source, copies[i]) {
				t.Fatal("新旋转样本修改仍在flight的旧上传")
			}
		}
		r30FinishFrame(r, next)
		r30FinishFrame(r, old)
	})
}

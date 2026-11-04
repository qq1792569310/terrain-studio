package render

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

func TestR115ModelTokenBorrowAndFork(t *testing.T) {
	// 字面前缀在施工前冻结：testScene的一源、一纹理、一GEOS、一层依次占1..6。
	// 内部夹具来源为model_classic.go的modelTokens/alloc/source及model_recovery.go的恢复快照。
	baseTokens := func(next uint32) modelTokens {
		return modelTokens{
			next:        next,
			models:      map[LogicalSourceKey]uint32{{3}: 1},
			textures:    map[LogicalSourceKey]uint32{{2}: 2},
			geos:        map[LogicalSourceKey][]uint32{{3}: {3}},
			descriptors: map[LogicalSourceKey][]uint32{{3}: {4}},
		}
	}
	newSourceTokens := func() modelTokens {
		want := baseTokens(12)
		want.models[LogicalSourceKey{7}] = 7
		want.textures[LogicalSourceKey{8}] = 8
		want.geos[LogicalSourceKey{7}] = []uint32{9}
		want.descriptors[LogicalSourceKey{7}] = []uint32{10}
		return want
	}
	assertTokens := func(t *testing.T, got, want modelTokens) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("逻辑token目录或next与冻结前缀不同：got=%+v want=%+v", got, want)
		}
	}
	open := func(t *testing.T) (*Renderer, *classicFrame, func()) {
		t.Helper()
		input := testScene(9)
		extra := input.Models[0]
		extra.SourceKey = LogicalSourceKey{7}
		extra.Textures = append([]ModelTextureBinding(nil), extra.Textures...)
		extra.Textures[0].SourceKey = LogicalSourceKey{8}
		input.Models = append(input.Models, extra)
		r, _ := r4Open(t, input)
		t.Cleanup(func() {
			if err := r.Close(); err != nil {
				t.Error(err)
			}
		})
		prepareTestModel(t, r)
		assertTokens(t, r.scene.modelTokens, baseTokens(6))
		cp, err := r.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		old := r.modelFrame
		oldBody, oldHash := r4FrameBodies(r, old), old.hash
		integrity := cp.Info().Integrity
		assertFrozen := func() {
			t.Helper()
			assertTokens(t, cp.tokens, baseTokens(6))
			if cp.Info().Integrity != integrity || modelRecoveryIntegrity(cp) != integrity {
				t.Fatal("候选准备改写旧checkpoint")
			}
			if old.hash != oldHash || !reflect.DeepEqual(r4FrameBodies(r, old), oldBody) {
				t.Fatal("候选准备改写旧冻结帧正文")
			}
			o := r.scene.objects[ObjectID{1, 1}]
			if o.token != 5 || !reflect.DeepEqual(o.geoTokens, []uint32{6}) || !reflect.DeepEqual(o.descTokens, []uint32{4}) {
				t.Fatal("候选准备改写旧对象逻辑身份")
			}
		}
		return r, old, assertFrozen
	}
	object := func(t *testing.T, r *Renderer, source LogicalSourceKey, opacity byte) *objectGPU {
		t.Helper()
		o := r.scene.objects[ObjectID{1, 1}].object
		o.ID.Slot, o.ModelSourceKey, o.Appearance.Opacity = 2, source, opacity
		next, err := validateObject(o, r.scene.models)
		if err != nil {
			t.Fatal("合法对象夹具未到token准备入口：", err)
		}
		return next
	}

	t.Run("空派生目录和同源更新", func(t *testing.T) {
		r, _, assertFrozen := open(t)
		derived, tokens, err := r.prepareDerivedModels(ModelFrameInput{}, nil, nil)
		if err != nil || len(derived) != 0 {
			t.Fatal("空派生目录失败：", err)
		}
		assertTokens(t, tokens, baseTokens(6))
		before := r.scene.objects[ObjectID{1, 1}]
		after, err := validateObject(before.object, r.scene.models)
		if err != nil {
			t.Fatal(err)
		}
		after.object.World[12], after.object.Appearance.Opacity = 64, 128
		tokens, err = r.scene.stageModelInstances([]plannedObjectEvent{{before: before, after: after}})
		if err != nil {
			t.Fatal(err)
		}
		assertTokens(t, tokens, baseTokens(7))
		if after.token != 5 || after.sampler != before.sampler || !reflect.DeepEqual(after.geoTokens, []uint32{6}) || !reflect.DeepEqual(after.descTokens, []uint32{7}) {
			t.Fatal("同源更新重登记或丢失私有opacity descriptor")
		}
		assertTokens(t, r.scene.modelTokens, baseTokens(6))
		assertFrozen()
	})

	t.Run("已登记来源的新实例", func(t *testing.T) {
		r, _, assertFrozen := open(t)
		after := object(t, r, LogicalSourceKey{3}, 255)
		tokens, err := r.scene.stageModelInstances([]plannedObjectEvent{{after: after}})
		if err != nil {
			t.Fatal(err)
		}
		assertTokens(t, tokens, baseTokens(8))
		if after.token != 7 || !reflect.DeepEqual(after.geoTokens, []uint32{8}) || !reflect.DeepEqual(after.descTokens, []uint32{4}) {
			t.Fatal("已登记来源的新实例编号或descriptor不同")
		}
		assertTokens(t, r.scene.modelTokens, baseTokens(6))
		assertFrozen()
	})

	t.Run("新来源四图候选保持旧目录", func(t *testing.T) {
		r, _, assertFrozen := open(t)
		after := object(t, r, LogicalSourceKey{7}, 255)
		tokens, err := r.scene.stageModelInstances([]plannedObjectEvent{{after: after}})
		if err != nil {
			t.Fatal("合法新来源未到完整编号断言：", err)
		}
		assertTokens(t, tokens, newSourceTokens())
		if after.token != 11 || !reflect.DeepEqual(after.geoTokens, []uint32{12}) || !reflect.DeepEqual(after.descTokens, []uint32{10}) {
			t.Fatal("新来源实例编号与冻结前缀不同")
		}
		assertTokens(t, r.scene.modelTokens, baseTokens(6))
		assertFrozen()
	})

	t.Run("空模型仍有来源登记标记", func(t *testing.T) {
		r, _, assertFrozen := open(t)
		// source允许空GEOS和层目录；直接夹具只隔离其必写models标记，不扩冷资源合同。
		r.scene.modelSources[modelSourceID{AssetKey{9}, LogicalSourceKey{9}}] = &modelSourceGPU{asset: ModelAsset{Key: AssetKey{9}, SourceKey: LogicalSourceKey{9}}, gpu: &modelGPU{}}
		after := &objectGPU{object: Object{ID: ObjectID{2, 1}, Asset: AssetKey{9}, ModelSourceKey: LogicalSourceKey{9}, World: identity(), Appearance: classicFixtureAppearance()}}
		tokens, err := r.scene.stageModelInstances([]plannedObjectEvent{{after: after}})
		if err != nil {
			t.Fatal(err)
		}
		want := baseTokens(8)
		want.models[LogicalSourceKey{9}] = 7
		want.geos[LogicalSourceKey{9}], want.descriptors[LogicalSourceKey{9}] = []uint32{}, []uint32{}
		assertTokens(t, tokens, want)
		if after.token != 8 || len(after.geoTokens) != 0 || len(after.descTokens) != 0 {
			t.Fatal("空来源实例不遵守原登记顺序")
		}
		assertTokens(t, r.scene.modelTokens, baseTokens(6))
		assertFrozen()
	})

	t.Run("本地next递增后溢出不发布", func(t *testing.T) {
		r, old, assertFrozen := open(t)
		// alloc的真实uint32边界：对象先取得最大值，随后该对象GEOS分配必须失败。
		r.scene.modelTokens.next = 4294967294
		after := object(t, r, LogicalSourceKey{3}, 255)
		_, err := r.scene.stageModelInstances([]plannedObjectEvent{{after: after}})
		if !errors.Is(err, ErrInvalidInput) || !strings.Contains(err.Error(), "token耗尽") || after.token != 4294967295 {
			t.Fatal("未触达对象分配成功后的真实GEOS溢出：", err, after.token)
		}
		assertTokens(t, r.scene.modelTokens, baseTokens(4294967294))
		if r.modelFrame != old {
			t.Fatal("溢出替换旧帧")
		}
		assertFrozen()
	})

	for _, tc := range []struct {
		name                                        string
		start, end, model, texture, geo, descriptor uint32
		missingTexture, sourceOK                    bool
	}{
		{name: "来源标记后缺纹理", start: 6, end: 7, model: 7, missingTexture: true},
		{name: "纹理分配耗尽", start: 4294967294, end: 4294967295, model: 4294967295},
		{name: "GEOS分配耗尽", start: 4294967293, end: 4294967295, model: 4294967294, texture: 4294967295},
		{name: "descriptor分配耗尽", start: 4294967292, end: 4294967295, model: 4294967293, texture: 4294967294, geo: 4294967295},
		{name: "四图写完后对象耗尽", start: 4294967291, end: 4294967295, model: 4294967292, texture: 4294967293, geo: 4294967294, descriptor: 4294967295, sourceOK: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, old, assertFrozen := open(t)
			id := modelSourceID{AssetKey{3}, LogicalSourceKey{7}}
			original := r.scene.modelSources[id]
			source := original
			wantError := "token耗尽"
			if tc.missingTexture {
				bad := *original
				bad.textures = nil
				source, wantError = &bad, "原TextureID 0缺少绑定"
				r.scene.modelSources[id] = source
			}
			// 先在私有目录真调source，证明负例越过相应图写；期望来自施工前冻结的字面前缀。
			probe := baseTokens(tc.start)
			err := probe.source(source, r.scene.modelSources)
			if tc.sourceOK {
				if err != nil {
					t.Fatal("四图成功写入的前置未成立：", err)
				}
			} else if !errors.Is(err, ErrInvalidInput) || !strings.Contains(err.Error(), wantError) {
				t.Fatal("私有source未触达指定部分写失败：", err)
			}
			want := baseTokens(tc.end)
			want.models[LogicalSourceKey{7}] = tc.model
			if tc.texture != 0 {
				want.textures[LogicalSourceKey{8}] = tc.texture
			}
			if tc.geo != 0 {
				want.geos[LogicalSourceKey{7}] = []uint32{tc.geo}
			}
			if tc.descriptor != 0 {
				want.descriptors[LogicalSourceKey{7}] = []uint32{tc.descriptor}
			}
			assertTokens(t, probe, want)
			r.scene.modelTokens.next = tc.start
			after := object(t, r, LogicalSourceKey{7}, 255)
			_, err = r.scene.stageModelInstances([]plannedObjectEvent{{after: after}})
			if !errors.Is(err, ErrInvalidInput) || !strings.Contains(err.Error(), wantError) {
				t.Fatal("stage未触达指定失败：", err)
			}
			assertTokens(t, r.scene.modelTokens, baseTokens(tc.start))
			if r.modelFrame != old || len(r.scene.derived) != 0 {
				t.Fatal("部分来源准备失败仍发布帧或派生目录")
			}
			assertFrozen()
			r.scene.modelSources[id], r.scene.modelTokens.next = original, 6
			retry := object(t, r, LogicalSourceKey{7}, 255)
			tokens, err := r.scene.stageModelInstances([]plannedObjectEvent{{after: retry}})
			if err != nil {
				t.Fatal("拒绝污染了合法重试：", err)
			}
			assertTokens(t, tokens, newSourceTokens())
			assertTokens(t, r.scene.modelTokens, baseTokens(6))
			assertFrozen()
		})
	}

	t.Run("新派生来源准备后续帧失败再重试", func(t *testing.T) {
		r, old, assertFrozen := open(t)
		input := ModelFrameInput{DocID: r.scene.docID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1,
			Times:         classicTestTime{error: true, fail: ObjectID{1, 1}},
			DerivedModels: []DerivedModelFrame{{ModelInstanceID: 101, Generation: 1, Asset: AssetKey{3}, SourceKey: LogicalSourceKey{7}, World: identity(), Appearance: classicFixtureAppearance(), Time: mdx.ClassicTime{Sequence: -1}, DrawOrdinal: 1}},
		}
		err := r.PrepareModelFrame(input)
		if err == nil || !strings.Contains(err.Error(), "定向resolver失败") {
			t.Fatal("合法派生夹具未到后续普通实例失败点：", err)
		}
		assertTokens(t, r.scene.modelTokens, baseTokens(6))
		if r.modelFrame != old || len(r.scene.derived) != 0 {
			t.Fatal("后续普通实例失败仍发布新派生来源")
		}
		assertFrozen()
		input.SampleSerial, input.Times = r.lastSampleSerial+1, classicTestTime{}
		if err = r.PrepareModelFrame(input); err != nil {
			t.Fatal("完整帧合法重试失败：", err)
		}
		assertTokens(t, r.scene.modelTokens, newSourceTokens())
		derived := r.scene.derived[derivedModelKey{101, 1}]
		if r.modelFrame == old || derived == nil || derived.token != 11 || !reflect.DeepEqual(derived.geoTokens, []uint32{12}) || !reflect.DeepEqual(derived.descTokens, []uint32{10}) {
			t.Fatal("合法重试未按冻结前缀发布新派生实例")
		}
		assertFrozen()
	})
}

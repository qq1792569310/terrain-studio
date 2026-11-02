package render

import (
	"bytes"
	"encoding/binary"
	"errors"
	"reflect"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

// R86wTestGroundAsset 以固定黑白像素及已逐级核验的BLP正文构造独立测试资源。
func R86wTestGroundAsset(t *testing.T, mip int, profile GroundProfile) (TextureAsset, GroundTexture) {
	t.Helper()
	if mip != 0 && mip != 1 {
		t.Fatal("灰度地表夹具只提供原级0和1")
	}
	original, raw := r86pJPEGFixture(t, 0)
	level := original.Levels[mip]
	color := byte(255)
	if mip == 1 {
		color = 0
	}
	want := bytes.Repeat([]byte{color, color, color, 255}, int(level.Width*level.Height))
	if !bytes.Equal(level.Pixels, want) {
		t.Fatal("灰度原级与独立字面像素不同")
	}
	key := r86vGroundIdentity(level, uint32(mip), profile)
	asset := TextureAsset{Key: key, Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{level}}
	ground := GroundTexture{Texture: key, Columns: 4, SourceMip: uint32(mip)}
	return TakeGroundJPEGTexture(asset, raw, uint32(mip), 8192), ground
}

func r86wGround(t *testing.T, id cliff.FourCC, index int, profile GroundProfile) (GroundTexture, TextureAsset, TopologyGroundBinding, editdoc.GroundMaterialRule) {
	t.Helper()
	mip := 0
	if id == (cliff.FourCC{'L', 'd', 'r', 'o'}) {
		mip = 1
	}
	asset, ground := R86wTestGroundAsset(t, mip, profile)
	ground.TileID = binary.LittleEndian.Uint32(id[:])
	source := LogicalSourceKey{0x86, 0x77, byte(index + 1), 1}
	object := cliff.TextureObjectKey{0x86, 0x77, byte(index + 1), 2}
	sampling := LogicalSourceKey{0x86, 0x77, 3}
	binding := TopologyGroundBinding{Ground: ground, ObjectKey: object, SourceKey: source, ProfileKey: sampling}
	row := editdoc.GroundMaterialRule{ID: [4]byte(id), Buildable: 1, Walkable: 1, Flyable: 1, BlightPriority: int32(2 - index), SourceKey: [32]byte(source), ObjectKey: [32]byte(object), TextureKey: [32]byte(asset.Key), ProfileKey: [32]byte(sampling)}
	return ground, asset, binding, row
}

func r86wScheduledOpen(t *testing.T, input InitialScene) (*Renderer, *r86oOwner) {
	t.Helper()
	owner := &r86oOwner{fakeResources: newFakeResources(), calls: make(map[string][]r86oTextureCall)}
	r := newRenderer(owner, 187)
	r.camera = owner.ref()
	if err := r.SetView(R11TestView(t, 1, 1280, 780, false)); err != nil {
		t.Fatal(err)
	}
	if err := r.Open(input); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	return r, owner
}

func r86wCheckGroundCall(t *testing.T, owner *r86oOwner, key AssetKey, mip int) rendering.SceneResourceRef {
	t.Helper()
	calls := owner.calls[r86oName(key)]
	size, color := uint32(4), byte(255)
	if mip == 1 {
		size, color = 2, 0
	}
	want := bytes.Repeat([]byte{color, color, color, 255}, int(size*size))
	if len(calls) != 1 || len(calls[0].levels) != 1 || calls[0].levels[0].Width != size || calls[0].levels[0].Height != size || !bytes.Equal(calls[0].levels[0].Pixels, want) || calls[0].sampler.MinFilter != gpu_types.FilterLinear || calls[0].sampler.MagFilter != gpu_types.FilterLinear || calls[0].sampler.MipmapLinear || calls[0].sampler.RepeatU || calls[0].sampler.RepeatV || !calls[0].ref.Valid() {
		t.Fatal("原级地表首用次数、像素或采样不符", mip, calls)
	}
	return calls[0].ref
}

func r86wPrepareScheduled(t *testing.T, r *Renderer) {
	t.Helper()
	input := ModelFrameInput{DocID: r.scene.docID, SimulationRevision: r.modelState.SimulationRevision, SampleSerial: r.lastSampleSerial + 1, Times: classicTestTime{}}
	if r.scene.water != nil {
		input.Water = &WaterFrameInput{CatalogHash: r.scene.water.catalog, Types: append([]WaterPhaseState(nil), r.scene.water.lastPhase...)}
	}
	if err := r.PrepareModelFrame(input); err != nil {
		t.Fatal(err)
	}
}

func TestR86wGroundTextureFirstUse(t *testing.T) {
	t.Run("调度维护与首用恢复", func(t *testing.T) {
		doc, input, _ := r11Fixture(t, 1, nil, 17, true, r86wGround)
		input = TakeSceneModelTextures(input)
		used, unused := input.Ground[0].Texture, input.Ground[1].Texture
		if used == unused {
			t.Fatal("灰度地表源身份不独立")
		}
		r, owner := r86wScheduledOpen(t, input)
		if r.scene.textures[used].Valid() || r.scene.textures[unused].Valid() || len(owner.calls[r86oName(used)]) != 0 || len(owner.calls[r86oName(unused)]) != 0 {
			t.Fatal("冷Open提前登记地表JPEG")
		}
		pipeline := r.target.pipelines[pipelineKey{terrain: true, blend: BlendOpaque}]
		keys := [4]AssetKey{used, used, used, used}
		patch := &shadowPatch{textures: make(map[AssetKey]rendering.SceneResourceRef), bindings: make(map[bindingKey]rendering.SceneResourceRef)}
		var refs []rendering.SceneResourceRef
		if err := patch.stageBinding(r, keys, pipeline, &refs); err != nil || len(patch.bindings) != 0 || len(refs) != 0 || len(owner.calls[r86oName(used)]) != 0 {
			t.Fatal("同键待用地表在候选阶段建绑定或解码", err)
		}
		mixed := [4]AssetKey{used, AssetKey{0xfe}, used, used}
		if err := patch.stageBinding(r, mixed, pipeline, &refs); err == nil || len(patch.bindings) != 0 || len(refs) != 0 {
			t.Fatal("混合缺失键绕过原绑定校验", err)
		}
		missing := [4]AssetKey{{0xfe}, {0xfe}, {0xfe}, {0xfe}}
		if err := patch.stageBinding(r, missing, pipeline, &refs); err == nil || len(patch.bindings) != 0 || len(refs) != 0 {
			t.Fatal("缺失地表键绕过原绑定校验", err)
		}
		override := owner.ref()
		patch.textures[used] = override
		if err := patch.stageBinding(r, mixed, pipeline, &refs); err == nil || len(patch.bindings) != 0 || len(refs) != 0 {
			t.Fatal("候选覆盖后混合缺失键未校验", err)
		}
		if err := patch.stageBinding(r, keys, pipeline, &refs); err != nil || len(patch.bindings) != 1 || len(refs) != 1 {
			t.Fatal("候选纹理没有优先于待用地表", err)
		}
		for _, image := range owner.bindings[len(owner.bindings)-1].Images {
			if image.Image != override {
				t.Fatal("候选纹理没有进入真实绑定参数")
			}
		}
		if err := r.retire(refs); err != nil {
			t.Fatal(err)
		}
		R11TestMaintain(t, doc, r)
		usedGroups, unusedGroups := 0, 0
		for _, chunk := range r.scene.chunks {
			for _, group := range chunk.groups {
				if group.texture == used {
					usedGroups++
				}
				if group.texture == unused {
					unusedGroups++
				}
			}
		}
		if !r.TerrainScopeReady() || usedGroups == 0 || unusedGroups != 0 || r.scene.textures[used].Valid() || len(owner.calls[r86oName(used)]) != 0 || len(owner.calls[r86oName(unused)]) != 0 {
			t.Fatal("真实维护未产生地表组，或提前登记待用纹理", usedGroups, unusedGroups)
		}
		old := r6Packet(t, r)
		oldRuns := append([]rendering.SceneDrawRun(nil), old.Passes[0].Runs...)
		oldRef := r86wCheckGroundCall(t, owner, used, 0)
		if r.scene.textures[used] != oldRef || r.scene.sourceTextures[used].modelJPEG != nil || r.scene.textures[unused].Valid() || r.scene.sourceTextures[unused].modelJPEG == nil {
			t.Fatal("首用地表未转成有效引用或未用来源被消费")
		}
		var found bool
		for _, chunk := range r.scene.chunks {
			for _, group := range chunk.groups {
				if group.texture != used {
					continue
				}
				binding := r.target.bindings[bindingKey{r.target.pipelines[pipelineKey{terrain: true, blend: group.blend}], keys}]
				for _, run := range old.Passes[0].Runs {
					found = found || run.Geometry == group.geometry && run.Bindings == binding && binding.Valid()
				}
			}
		}
		if !found {
			t.Fatal("首用纹理没有进入实际地表draw")
		}
		again := r6Packet(t, r)
		if r86wCheckGroundCall(t, owner, used, 0) != oldRef || len(owner.calls[r86oName(unused)]) != 0 {
			t.Fatal("重复draw未复用或提前消费未用来源")
		}
		r86oFinish(r, again)
		shadow, err := r.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		model, err := r.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		checkpoint, err := r.ExportCliffRecoveryState()
		if err != nil {
			t.Fatal(err)
		}
		fresh := R11TestFresh(t, doc, input, shadow, model, checkpoint, nil)
		failed, failOwner := r86wScheduledOpen(t, fresh)
		failOwner.failName = r86oName(used)
		r86wPrepareScheduled(t, failed)
		_, err = failed.CaptureSceneFrame(engine.RenderFrame{Width: 1280, Height: 780})
		if !errors.Is(err, r86oTextureFailure) || failed.Status().LastError == nil || !failed.Status().LastError.RecoverRequired || failed.scene.textures[used].Valid() || failed.scene.sourceTextures[used].modelJPEG == nil {
			t.Fatal("首用失败未保来源及同文档恢复门", err)
		}
		restored, restoredOwner := r86wScheduledOpen(t, fresh)
		packet := r6Packet(t, restored)
		r86wCheckGroundCall(t, restoredOwner, used, 0)
		if !reflect.DeepEqual(old.Passes[0].Runs, oldRuns) || len(owner.calls[r86oName(used)]) != 1 {
			t.Fatal("新owner恢复改写旧冻结packet")
		}
		if _, retired := owner.retired[oldRef]; retired {
			t.Fatal("新owner恢复提前退休旧纹理")
		}
		r86oFinish(restored, packet)
		r86oFinish(r, old)
	})

	t.Run("普通Apply后首用", func(t *testing.T) {
		for _, mip := range []int{0, 1} {
			asset, ground := R86wTestGroundAsset(t, mip, DefaultGroundProfile())
			input := testScene(9)
			ground.TileID = input.Ground[0].TileID
			input.Textures[0], input.Ground[0] = asset, ground
			input.Models, input.Objects = nil, nil
			input = TakeSceneModelTextures(input)
			r, owner := r86oOpen(t, input)
			before := input.Terrain.Points[40]
			after := before
			binary.LittleEndian.PutUint16(after[:2], 8200)
			calls := owner.geometryCalls
			delta := ChangeSet{DocID: input.DocID, BaseRevision: 1, Revision: 2, Terrain: []TerrainPointChange{{Index: 40, Before: before, After: after}}}
			if err := r.Apply(delta); err != nil {
				t.Fatal("普通Apply未通过真实候选绑定", mip, err)
			}
			if owner.geometryCalls <= calls || r.scene.textures[asset.Key].Valid() || len(owner.calls[r86oName(asset.Key)]) != 0 || r.scene.sourceTextures[asset.Key].modelJPEG == nil {
				t.Fatal("普通Apply没有重建地表或提前登记纹理", mip)
			}
			packet := testFrame(t, r)
			ref := r86wCheckGroundCall(t, owner, asset.Key, mip)
			if r.scene.textures[asset.Key] != ref {
				t.Fatal("普通Apply后的draw未绑定原级", mip)
			}
			r86oFinish(r, packet)
		}
	})

	t.Run("冷描述符和普通输入", func(t *testing.T) {
		asset, ground := R86wTestGroundAsset(t, 0, DefaultGroundProfile())
		for _, mutate := range []func(*TextureAsset){
			func(a *TextureAsset) { a.Levels = nil },
			func(a *TextureAsset) { a.Levels[0].Width++ },
			func(a *TextureAsset) { a.Levels[0].Height++ },
			func(a *TextureAsset) { a.Levels[0].Pixels = []byte{1} },
		} {
			bad := asset
			bad.Levels = append([]rendering.TextureMipRGBA(nil), asset.Levels...)
			mutate(&bad)
			input := testScene(5)
			ground.TileID = input.Ground[0].TileID
			input.Textures[0], input.Ground[0] = bad, ground
			r, owner := r86oNewRenderer(t)
			if err := r.Open(TakeSceneModelTextures(input)); err == nil || len(owner.calls[r86oName(asset.Key)]) != 0 {
				t.Fatal("无效地表描述符未在Open拒绝", err)
			}
		}
		input := testScene(5)
		ground.TileID = input.Ground[0].TileID
		input.Textures[0], input.Ground[0] = asset, ground
		input.Textures = append(input.Textures, asset)
		r, owner := r86oNewRenderer(t)
		if err := r.Open(TakeSceneModelTextures(input)); err == nil || len(owner.calls[r86oName(asset.Key)]) != 0 {
			t.Fatal("重复地表key未在冷目录拒绝", err)
		}
		plain := testScene(5)
		plain.Models, plain.Objects = nil, nil
		ordinary, ordinaryOwner := r86oOpen(t, TakeSceneModelTextures(plain))
		if key := plain.Ground[0].Texture; !ordinary.scene.textures[key].Valid() || len(ordinaryOwner.calls[r86oName(key)]) != 1 {
			t.Fatal("普通RGBA地表的冷登记发生变化")
		}
		original, raw := r86pJPEGFixture(t, 0)
		other := TextureAsset{Key: asset.Key, Sampling: SamplingNativeGroundSingleLevel, Levels: original.Levels[:1]}
		other = TakeModelJPEGTexture(other, raw, 8192)
		plain.Textures[0], plain.Ground[0] = other, ground
		otherRenderer, otherOwner := r86oOpen(t, TakeSceneModelTextures(plain))
		if !otherRenderer.scene.textures[other.Key].Valid() || len(otherOwner.calls[r86oName(other.Key)]) != 1 {
			t.Fatal("非地表证书改变冷登记时序")
		}
	})
}

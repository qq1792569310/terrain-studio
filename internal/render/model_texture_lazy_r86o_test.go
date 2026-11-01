package render

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
)

type r86oTextureCall struct {
	levels  []rendering.TextureMipRGBA
	sampler rendering.TextureSamplerOptions
	ref     rendering.SceneResourceRef
}

type r86oOwner struct {
	*fakeResources
	calls    map[string][]r86oTextureCall
	failName string
}

var r86oTextureFailure = errors.New("R86o定向纹理登记失败")

func (f *r86oOwner) CreateTexture(name string, levels []rendering.TextureMipRGBA, sampler rendering.TextureSamplerOptions) (rendering.SceneResourceRef, error) {
	if name == f.failName {
		return rendering.SceneResourceRef{}, r86oTextureFailure
	}
	copyLevels := make([]rendering.TextureMipRGBA, len(levels))
	for i, level := range levels {
		copyLevels[i] = level
		copyLevels[i].Pixels = append([]byte(nil), level.Pixels...)
	}
	ref := f.ref()
	f.calls[name] = append(f.calls[name], r86oTextureCall{copyLevels, sampler, ref})
	return ref, nil
}

func r86oName(key AssetKey) string { return fmt.Sprintf("v3/texture/%x", key) }

func r86oNewRenderer(t *testing.T) (*Renderer, *r86oOwner) {
	t.Helper()
	f := &r86oOwner{fakeResources: newFakeResources(), calls: make(map[string][]r86oTextureCall)}
	r := newRenderer(f, 186)
	r.camera = f.ref()
	if err := r.SetView(testView()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	return r, f
}

func r86oOpen(t *testing.T, input InitialScene) (*Renderer, *r86oOwner) {
	t.Helper()
	r, f := r86oNewRenderer(t)
	if err := r.Open(input); err != nil {
		t.Fatal(err)
	}
	return r, f
}

func r86oCheckBindings(t *testing.T, f *r86oOwner) {
	t.Helper()
	if len(f.bindings) == 0 {
		t.Fatal("未生成真实资源绑定")
	}
	for _, binding := range f.bindings {
		for _, image := range binding.Images {
			if !image.Image.Valid() {
				t.Fatal("零纹理引用进入绑定")
			}
		}
	}
}

func r86oFinish(r *Renderer, p rendering.SceneFramePacket) {
	completeTestFrame(r, p)
	presentTestFrame(r, p)
	p.Lease.Release()
}

func TestR86oModelTextureOwnershipAndLazyBinding(t *testing.T) {
	t.Run("普通Open保留复制隔离", func(t *testing.T) {
		input := testScene(5)
		key := input.Textures[1].Key
		r, f := r86oOpen(t, input)
		if len(f.calls[r86oName(key)]) != 1 || !r.scene.textures[key].Valid() {
			t.Fatal("普通纹理未在Open登记")
		}
		input.Textures[1].Levels[0].Pixels[0] = 1
		if f.calls[r86oName(key)][0].levels[0].Pixels[0] != 220 {
			t.Fatal("普通Open后的外部写入改变已登记正文")
		}
		if asset, ok := r.scene.sourceTextures[key]; !ok || asset.Levels != nil {
			t.Fatal("普通纹理来源目录未保键清值")
		}
	})

	t.Run("同内容不同来源首用与旧页", func(t *testing.T) {
		input := testScene(9)
		copyAsset := input.Models[0]
		copyAsset.SourceKey = LogicalSourceKey{99}
		copyAsset.Textures = append([]ModelTextureBinding(nil), copyAsset.Textures...)
		copyAsset.Textures[0].SourceKey = LogicalSourceKey{98}
		input.Models = append(input.Models, copyAsset)
		other := input.Objects[0]
		other.ID.Slot = 2
		other.ModelSourceKey = copyAsset.SourceKey
		input.Objects = append(input.Objects, other)
		unused := TextureAsset{Key: AssetKey{0x86, 0x01}, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{7, 8, 9, 255}}}}
		input.Textures = append(input.Textures, unused)
		before := input
		input = TakeSceneModelTextures(input)
		if !input.modelTexturesTaken || before.modelTexturesTaken || &input.Textures[0] != &before.Textures[0] || &input.Textures[1].Levels[0] != &before.Textures[1].Levels[0] || &input.Textures[1].Levels[0].Pixels[0] != &before.Textures[1].Levels[0].Pixels[0] {
			t.Fatal("未移交纹理来源")
		}
		old, oldOwner := r86oOpen(t, input)
		next, nextOwner := r86oOpen(t, input)
		key := AssetKey{2}
		if old.scene.textures[key].Valid() || next.scene.textures[key].Valid() || len(oldOwner.calls[r86oName(key)]) != 0 || len(nextOwner.calls[r86oName(key)]) != 0 {
			t.Fatal("未使用模型纹理在Open被提前登记")
		}
		oldPacket := testFrame(t, old)
		ref := old.scene.textures[key]
		if !ref.Valid() || len(oldOwner.calls[r86oName(key)]) != 1 || old.scene.sourceTextures[key].Levels != nil || len(next.scene.sourceTextures[key].Levels) == 0 || !bytes.Equal(next.scene.sourceTextures[key].Levels[0].Pixels, input.Textures[1].Levels[0].Pixels) {
			t.Fatal("首用未单次登记或改变另一renderer来源")
		}
		if _, exists := old.scene.sourceTextures[key]; !exists {
			t.Fatal("首用后丢失外部来源键")
		}
		if old.scene.textures[unused.Key].Valid() || len(oldOwner.calls[r86oName(unused.Key)]) != 0 {
			t.Fatal("不可见纹理被登记")
		}
		again := testFrame(t, old)
		if len(oldOwner.calls[r86oName(key)]) != 1 || old.scene.textures[key] != ref {
			t.Fatal("后续帧没有复用已登记纹理")
		}
		nextPacket := testFrame(t, next)
		if len(nextOwner.calls[r86oName(key)]) != 1 || len(oldOwner.calls[r86oName(key)]) != 1 {
			t.Fatal("不同renderer没有各自登记一次")
		}
		if _, retired := oldOwner.retired[ref]; retired {
			t.Fatal("旧packet仍持有时纹理被退休")
		}
		r86oCheckBindings(t, oldOwner)
		r86oCheckBindings(t, nextOwner)
		r86oFinish(old, oldPacket)
		r86oFinish(old, again)
		r86oFinish(next, nextPacket)
	})

	t.Run("选级与冷校验", func(t *testing.T) {
		valid := []rendering.TextureMipRGBA{
			{Width: 4, Height: 4, Pixels: bytes.Repeat([]byte{1, 2, 3, 4}, 16)},
			{Width: 2, Height: 2, Pixels: bytes.Repeat([]byte{5, 6, 7, 8}, 4)},
			{Width: 1, Height: 1, Pixels: []byte{9, 10, 11, 12}},
		}
		input := testScene(5)
		key := AssetKey{0x86, 0x02}
		input.Textures = append(input.Textures, TextureAsset{Key: key, ModelSampler: true, NativeSamplerFlags: 15, Levels: valid})
		r, f := r86oOpen(t, TakeSceneModelTextures(input))
		keys := [4]AssetKey{key, key, key, key}
		if _, err := r.binding(r.target, r.target.pipelines[pipelineKey{terrain: true, blend: BlendOpaque}], keys, map[AssetKey]rendering.SceneResourceRef{}); err == nil || r.scene.textures[key].Valid() {
			t.Fatal("独立缺键目录错误地回退到场景")
		}
		if _, err := r.sceneTexture(key); err != nil {
			t.Fatal(err)
		}
		call := f.calls[r86oName(key)][0]
		if len(call.levels) != 3 || call.sampler.MinFilter != gpu_types.FilterLinear || call.sampler.MagFilter != gpu_types.FilterLinear || !call.sampler.MipmapLinear || !call.sampler.RepeatU || !call.sampler.RepeatV || !bytes.Equal(call.levels[2].Pixels, valid[2].Pixels) {
			t.Fatal("原多级或采样标志未送到owner", call)
		}
		for _, flags := range []uint32{0, 1, 18} {
			s := testScene(5)
			badHigh := []rendering.TextureMipRGBA{valid[0], {Width: 3, Height: 3, Pixels: []byte{1}}}
			s.Textures = append(s.Textures, TextureAsset{Key: key, ModelSampler: true, NativeSamplerFlags: flags, Levels: badHigh})
			one, owner := r86oOpen(t, TakeSceneModelTextures(s))
			if _, err := one.sceneTexture(key); err != nil || len(owner.calls[r86oName(key)]) != 1 || len(owner.calls[r86oName(key)][0].levels) != 1 {
				t.Fatal("未选中的坏高mip影响单级登记", flags, err)
			}
			filter := gpu_types.FilterLinear
			if flags == 0 {
				filter = gpu_types.FilterNearest
			}
			sampler := owner.calls[r86oName(key)][0].sampler
			if sampler.MinFilter != filter || sampler.MagFilter != filter || sampler.MipmapLinear || sampler.RepeatU || sampler.RepeatV {
				t.Fatal("单级采样标志变化", flags, sampler)
			}
		}
		cases := []struct {
			name   string
			levels []rendering.TextureMipRGBA
		}{
			{"零维", []rendering.TextureMipRGBA{{Width: 0, Height: 1}}},
			{"过大维度", []rendering.TextureMipRGBA{{Width: 1 << 31, Height: 1}}},
			{"级数过多", []rendering.TextureMipRGBA{valid[2], valid[2]}},
			{"级尺寸不连续", []rendering.TextureMipRGBA{valid[0], {Width: 3, Height: 2, Pixels: make([]byte, 24)}}},
			{"像素长度", []rendering.TextureMipRGBA{{Width: 2, Height: 2, Pixels: make([]byte, 15)}}},
			{"字节溢出", []rendering.TextureMipRGBA{{Width: 1<<31 - 1, Height: 1<<31 - 1}}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				s := testScene(5)
				s.Textures = append(s.Textures, TextureAsset{Key: key, ModelSampler: true, NativeSamplerFlags: 2, Levels: tc.levels})
				bad, owner := r86oNewRenderer(t)
				if err := bad.Open(TakeSceneModelTextures(s)); err == nil || len(owner.calls[r86oName(key)]) != 0 {
					t.Fatal("坏的实选级没有在Open拒绝", err)
				}
			})
		}
		s := testScene(5)
		s.Textures = append(s.Textures, s.Textures[1])
		bad, _ := r86oNewRenderer(t)
		if err := bad.Open(TakeSceneModelTextures(s)); err == nil {
			t.Fatal("零引用占位后未拒绝重复key")
		}
	})

	t.Run("首用失败与同文档恢复", func(t *testing.T) {
		input := TakeSceneModelTextures(testScene(9))
		old, owner := r86oOpen(t, input)
		prepareTestModel(t, old)
		owner.failName = r86oName(AssetKey{2})
		_, err := old.CaptureSceneFrame(engine.RenderFrame{Width: int32(old.view.Width), Height: int32(old.view.Height)})
		if !errors.Is(err, r86oTextureFailure) || old.Status().LastError == nil || !old.Status().LastError.RecoverRequired || old.scene.textures[AssetKey{2}].Valid() || old.scene.sourceTextures[AssetKey{2}].Levels == nil {
			t.Fatal("首用失败没有保留来源并进入原恢复路径", err, old.Status().LastError)
		}
		model, err := old.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		shadow, err := old.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		input.ModelRecovery, input.FixedShadowState = model, &shadow
		next, recovered := r86oOpen(t, input)
		packet := testFrame(t, next)
		if len(recovered.calls[r86oName(AssetKey{2})]) != 1 || !next.scene.textures[AssetKey{2}].Valid() {
			t.Fatal("同文档恢复后没有首用登记")
		}
		r86oCheckBindings(t, recovered)
		r86oFinish(next, packet)
	})

	t.Run("天空", func(t *testing.T) {
		input := testScene(5)
		input.Models, input.Objects = nil, nil
		input.Sky = r85bSkyInput(t, AssetKey{2}, false)
		r, owner := r86oOpen(t, TakeSceneModelTextures(input))
		packet := testFrame(t, r)
		if len(owner.calls[r86oName(AssetKey{2})]) != 1 || len(packet.Passes[0].Runs) == 0 || packet.Passes[0].Runs[0].Geometry != r.scene.sky.gpu.gpu.geosets[0].geometry {
			t.Fatal("天空没有实际绑定并绘制延迟纹理")
		}
		r86oCheckBindings(t, owner)
		r86oFinish(r, packet)
	})

	t.Run("PRE2", func(t *testing.T) {
		input, rt := r13Fixture(t, false)
		r, owner := r86oOpen(t, TakeSceneModelTextures(input))
		r13Prepare(t, r, rt)
		packet := r13Freeze(t, r)
		if len(owner.calls[r86oName(AssetKey{2})]) != 1 || r.Status().PRE2.LiveParticles == 0 {
			t.Fatal("PRE2没有实际登记纹理与非空粒子")
		}
		R16TestInspectPRE2(t, r, packet, 101)
		r86oCheckBindings(t, owner)
		r86oFinish(r, packet)
	})

	t.Run("RIBB", func(t *testing.T) {
		input, rt := r16Fixture(t, false, false)
		r, owner := r86oOpen(t, TakeSceneModelTextures(input))
		if err := r.PrepareModelFrame(rt.Input(t, r)); err != nil {
			t.Fatal(err)
		}
		packet := r13Freeze(t, r)
		if len(owner.calls[r86oName(AssetKey{2})]) != 1 || r.Status().Ribbon.LayerRuns == 0 {
			t.Fatal("RIBB没有实际登记纹理与非空层")
		}
		R16TestInspectPacket(t, r, packet)
		r86oCheckBindings(t, owner)
		r86oFinish(r, packet)
	})

	t.Run("静态贴地图与动态splat", func(t *testing.T) {
		input, origin := r78GroundScene(t)
		for i := 2; i < len(input.Textures); i++ {
			input.Textures[i].ModelSampler = true
			input.Textures[i].NativeSamplerFlags = 2
		}
		dynamic := AssetKey{0x86, 0x03}
		input.Textures = append(input.Textures, TextureAsset{Key: dynamic, ModelSampler: true, NativeSamplerFlags: 2, Levels: []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{255, 64, 32, 255}}}})
		r, owner := r86oOpen(t, TakeSceneModelTextures(input))
		packet := r84Capture(t, r, r84Splats(origin, dynamic))
		for _, key := range []AssetKey{input.GroundImages[0].Texture, input.GroundImages[1].Texture, dynamic} {
			if len(owner.calls[r86oName(key)]) != 1 || !r.scene.textures[key].Valid() {
				t.Fatal("贴地图或splat没有实际首用登记", key)
			}
		}
		if r.modelFrame.splats == nil || len(r.modelFrame.splats.draws) != 2 {
			t.Fatal("动态splat没有实际绘制项")
		}
		r86oCheckBindings(t, owner)
		r86oFinish(r, packet)
	})

	t.Run("外部shade来源不随局部图退休", func(t *testing.T) {
		seed, _ := r86oOpen(t, r2Scene(5))
		key := seed.scene.shade.keys[0]
		pixels := seed.scene.shade.chunkPixels(0, seed.scene.terrain.columns)
		input := r2Scene(5)
		input.Textures = append(input.Textures, TextureAsset{Key: key, Sampling: SamplingNativeShade, Levels: []rendering.TextureMipRGBA{{Width: 16, Height: 16, Pixels: pixels}}})
		r, owner := r86oOpen(t, TakeSceneModelTextures(input))
		ref := r.scene.textures[key]
		if asset, exists := r.scene.sourceTextures[key]; !exists || asset.Levels != nil || r.scene.shade.keys[0] != key {
			t.Fatal("外部shade来源未以清值目录保留")
		}
		o := r2ShadowObject(1, AssetKey{31}, 0, 0)
		change := ChangeSet{DocID: input.DocID, BaseRevision: 1, Revision: 2, Upsert: []Object{o}, ObjectEvents: []ObjectEvent{{ObjectEventAdd, o.ID}}}
		if err := r.Apply(change); err != nil {
			t.Fatal(err)
		}
		if r.scene.shade.keys[0] == key || r.scene.textures[key] != ref {
			t.Fatal("局部shade变化误删外部来源纹理")
		}
		if _, retired := owner.retired[ref]; retired {
			t.Fatal("局部shade变化误退休外部来源纹理")
		}
	})
}

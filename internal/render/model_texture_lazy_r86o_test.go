package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"testing"
	"unsafe"

	"kaijuengine.com/engine"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/gpu_types"
	"terrainstudiokaijuv3/internal/war3/blp"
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

// 各级独立白黑灰度 JPEG，期望正文直接由固定颜色构造。
func r86pJPEGFixture(t *testing.T, flags uint32) (TextureAsset, []byte) {
	t.Helper()
	raw := make([]byte, 160)
	copy(raw, "BLP1")
	binary.LittleEndian.PutUint32(raw[12:], 4)
	binary.LittleEndian.PutUint32(raw[16:], 4)
	binary.LittleEndian.PutUint32(raw[24:], 1)
	asset := TextureAsset{Key: AssetKey{2}, ModelSampler: true, NativeSamplerFlags: flags}
	for i, size := range []int{4, 2, 1} {
		shade := []byte{255, 0, 255}[i]
		picture := image.NewGray(image.Rect(0, 0, size, size))
		for j := range picture.Pix {
			picture.Pix[j] = shade
		}
		var body bytes.Buffer
		if err := jpeg.Encode(&body, picture, &jpeg.Options{Quality: 100}); err != nil {
			t.Fatal(err)
		}
		binary.LittleEndian.PutUint32(raw[28+4*i:], uint32(len(raw)))
		binary.LittleEndian.PutUint32(raw[92+4*i:], uint32(body.Len()))
		raw = append(raw, body.Bytes()...)
		asset.Levels = append(asset.Levels, rendering.TextureMipRGBA{Width: uint32(size), Height: uint32(size), Pixels: bytes.Repeat([]byte{shade, shade, shade, 255}, size*size)})
	}
	for i, level := range asset.Levels {
		got, err := blp.DecodeNativeMip(raw, i)
		if err != nil || got.Width != int(level.Width) || got.Height != int(level.Height) || !bytes.Equal(got.Pix, level.Pixels) {
			t.Fatal("JPEG 夹具与独立固定像素不符", i, got, err)
		}
	}
	return asset, raw
}

// 调色板与各级 alpha 使用独立字面像素，不从解码结果回填期望。
func r86zPaletteFixture(t *testing.T, flags uint32) (TextureAsset, []byte) {
	t.Helper()
	raw := make([]byte, 156+1024)
	copy(raw, "BLP1")
	binary.LittleEndian.PutUint32(raw[4:], 1)
	binary.LittleEndian.PutUint32(raw[8:], 8)
	binary.LittleEndian.PutUint32(raw[12:], 4)
	binary.LittleEndian.PutUint32(raw[16:], 4)
	binary.LittleEndian.PutUint32(raw[24:], 1)
	copy(raw[156+4:], []byte{56, 34, 12, 0, 123, 90, 78, 0, 178, 201, 234, 0})
	levels := []struct {
		size           uint32
		indices, alpha []byte
		pixels         []byte
	}{
		{4, bytes.Repeat([]byte{1, 2, 3, 1}, 4), bytes.Repeat([]byte{0, 85, 170, 255}, 4), bytes.Repeat([]byte{12, 34, 56, 0, 78, 90, 123, 85, 234, 201, 178, 170, 12, 34, 56, 255}, 4)},
		{2, []byte{3, 1, 2, 3}, []byte{255, 127, 63, 0}, []byte{234, 201, 178, 255, 12, 34, 56, 127, 78, 90, 123, 63, 234, 201, 178, 0}},
		{1, []byte{2}, []byte{17}, []byte{78, 90, 123, 17}},
	}
	asset := TextureAsset{Key: AssetKey{2}, ModelSampler: true, NativeSamplerFlags: flags}
	for i, level := range levels {
		binary.LittleEndian.PutUint32(raw[28+4*i:], uint32(len(raw)))
		binary.LittleEndian.PutUint32(raw[92+4*i:], uint32(len(level.indices)+len(level.alpha)))
		raw = append(raw, level.indices...)
		raw = append(raw, level.alpha...)
		asset.Levels = append(asset.Levels, rendering.TextureMipRGBA{Width: level.size, Height: level.size, Pixels: level.pixels})
	}
	for i, level := range asset.Levels {
		got, err := blp.DecodeNativeMip(raw, i)
		if err != nil || got.Width != int(level.Width) || got.Height != int(level.Height) || !bytes.Equal(got.Pix, level.Pixels) {
			t.Fatal("调色板夹具与独立像素不符", i, got, err)
		}
	}
	return asset, raw
}

func r86pCheckTextureCall(t *testing.T, call r86oTextureCall, original TextureAsset) {
	t.Helper()
	flags := original.NativeSamplerFlags
	wantCount := len(original.Levels)
	if flags&3 <= 1 || flags&16 != 0 {
		wantCount = 1
	}
	if len(call.levels) != wantCount {
		t.Fatal("纹理实选级数不同", flags, len(call.levels), wantCount)
	}
	for i, got := range call.levels {
		want := original.Levels[i]
		if got.Width != want.Width || got.Height != want.Height || !bytes.Equal(got.Pixels, want.Pixels) {
			t.Fatal("纹理实选级像素不同", flags, i, got.Width, got.Height)
		}
	}
	filter := gpu_types.FilterLinear
	if flags&3 == 0 {
		filter = gpu_types.FilterNearest
	}
	if call.sampler.MinFilter != filter || call.sampler.MagFilter != filter || call.sampler.MipmapLinear != (flags&3 == 3) || call.sampler.RepeatU != (flags&4 != 0) || call.sampler.RepeatV != (flags&8 != 0) {
		t.Fatal("纹理原采样标志不同", flags, call.sampler)
	}
}

// 按原地表身份字节序独立构造期望，不从新编码源的结果回填。
func r86vGroundIdentity(level rendering.TextureMipRGBA, mip uint32, profile GroundProfile) AssetKey {
	var old bytes.Buffer
	_ = binary.Write(&old, binary.LittleEndian, uint32(0))
	_ = binary.Write(&old, binary.LittleEndian, uint32(1))
	_ = binary.Write(&old, binary.LittleEndian, level.Width)
	_ = binary.Write(&old, binary.LittleEndian, level.Height)
	old.Write(level.Pixels)
	base := sha256.Sum256(old.Bytes())
	old.Reset()
	old.Write(base[:])
	_ = binary.Write(&old, binary.LittleEndian, mip)
	old.Write([]byte{byte(SamplingNativeGroundSingleLevel), byte(profile.Target), profile.TextureQuality, profile.UVQualityCache})
	_ = binary.Write(&old, binary.LittleEndian, profile.LegacyMaxDimension)
	return AssetKey(sha256.Sum256(old.Bytes()))
}

func TestR86oModelTextureOwnershipAndLazyBinding(t *testing.T) {
	t.Run("地表JPEG原级与首用", func(t *testing.T) {
		for _, mip := range []int{0, 1} {
			t.Run(fmt.Sprint(mip), func(t *testing.T) {
				original, raw := r86pJPEGFixture(t, 0)
				level := original.Levels[mip]
				profile := DefaultGroundProfile()
				key := r86vGroundIdentity(level, uint32(mip), profile)
				plain := TextureAsset{Key: key, Sampling: SamplingNativeGroundSingleLevel, Levels: []rendering.TextureMipRGBA{level}}
				ground := GroundTexture{Texture: key, Columns: 4, SourceMip: uint32(mip)}
				if got := terrainMaterialTextureKey(plain, ground, profile); got != key {
					t.Fatal("普通RGBA流式身份与旧字节不同", got, key)
				}
				source := TakeGroundJPEGTexture(plain, raw, uint32(mip), 8192)
				identity, owned := source.ModelBLP1Allocation()
				if source.Key != key || identity == nil || owned != uint64(cap(raw))+uint64(unsafe.Sizeof(modelBLP1Source{})) || source.ModelBLP1DecodeWorkspace() != 8192 || len(source.Levels) != 1 || source.Levels[0].Pixels != nil || source.Levels[0].Width != level.Width || source.Levels[0].Height != level.Height || &source.Levels[0] == &plain.Levels[0] {
					t.Fatal("地表编码源身份、描述符或所有权不同")
				}
				if got := terrainMaterialTextureKey(source, ground, profile); got != key {
					t.Fatal("地表冻结像素身份与原Key不同", got, key)
				}
				changedProfile := profile
				changedProfile.TextureQuality = 1
				if got, want := terrainMaterialTextureKey(source, ground, changedProfile), r86vGroundIdentity(level, uint32(mip), changedProfile); got != want || got == key {
					t.Fatal("地表profile未按原字节进入身份", got, want)
				}
				for _, mutate := range []func(*TextureAsset, *GroundTexture){
					func(a *TextureAsset, _ *GroundTexture) { a.Levels = nil },
					func(a *TextureAsset, _ *GroundTexture) { a.Levels[0].Width++ },
					func(a *TextureAsset, _ *GroundTexture) { a.Levels[0].Height++ },
					func(a *TextureAsset, _ *GroundTexture) { a.Levels[0].Pixels = []byte{1} },
					func(_ *TextureAsset, g *GroundTexture) { g.SourceMip++ },
				} {
					bad, badGround := source, ground
					bad.Levels = append([]rendering.TextureMipRGBA(nil), source.Levels...)
					mutate(&bad, &badGround)
					if terrainMaterialTextureKey(bad, badGround, profile) != (AssetKey{}) {
						t.Fatal("改变地表冻结描述符或来源级仍被接纳")
					}
				}
				for _, take := range []bool{false, true} {
					input := testScene(5)
					input.Textures[0] = source
					ground.TileID = input.Ground[0].TileID
					input.Ground[0] = ground
					if take {
						input = TakeSceneModelTextures(input)
					}
					r, owner := r86oOpen(t, input)
					if take {
						if r.scene.textures[key].Valid() || len(owner.calls[r86oName(key)]) != 0 || r.scene.sourceTextures[key].modelBLP1 == nil {
							t.Fatal("移交地表在实际draw前登记或丢失来源")
						}
						packet := testFrame(t, r)
						r86oCheckBindings(t, owner)
						r86oFinish(r, packet)
					}
					calls := owner.calls[r86oName(key)]
					if len(calls) != 1 || !r.scene.textures[key].Valid() || len(calls[0].levels) != 1 || calls[0].levels[0].Width != level.Width || calls[0].levels[0].Height != level.Height || !bytes.Equal(calls[0].levels[0].Pixels, level.Pixels) || calls[0].sampler.MipmapLinear || calls[0].sampler.RepeatU || calls[0].sampler.RepeatV {
						t.Fatal("地表Open或首用未解出原级或采样不同", take, calls)
					}
					if err := r.Close(); err != nil {
						t.Fatal(err)
					}
				}
				plain.Levels[0].Pixels[0] ^= 1
				if terrainMaterialTextureKey(source, ground, profile) != key {
					t.Fatal("旧RGBA别名改写了已冻结地表身份")
				}
			})
		}
	})

	t.Run("JPEG 编码源和普通 Open", func(t *testing.T) {
		original, raw := r86pJPEGFixture(t, 3)
		if identity, n := original.ModelBLP1Allocation(); identity != nil || n != 0 || original.ModelBLP1DecodeWorkspace() != 0 {
			t.Fatal("普通纹理意外携带 JPEG 源")
		}
		source := TakeModelBLP1Texture(original, raw, 12345)
		identity, n := source.ModelBLP1Allocation()
		copySource := source
		copyIdentity, copyBytes := copySource.ModelBLP1Allocation()
		if identity == nil || identity != copyIdentity || n != copyBytes || n != uint64(cap(raw))+uint64(unsafe.Sizeof(modelBLP1Source{})) || source.ModelBLP1DecodeWorkspace() != 12345 {
			t.Fatal("编码源身份、实际字节或工作区不符", n)
		}
		if source.Key != original.Key || source.NativeSamplerFlags != original.NativeSamplerFlags || &source.Levels[0] == &original.Levels[0] {
			t.Fatal("JPEG 移交改变原身份或借用了旧描述符")
		}
		for i, level := range source.Levels {
			if level.Pixels != nil || level.Width != original.Levels[i].Width || level.Height != original.Levels[i].Height || len(original.Levels[i].Pixels) == 0 {
				t.Fatal("JPEG 移交未保尺寸或修改旧级", i)
			}
		}
		input := testScene(5)
		input.Textures[1] = source
		input.Models[0].Textures[0].NativeSamplerFlags = original.NativeSamplerFlags
		r, owner := r86oOpen(t, input)
		calls := owner.calls[r86oName(original.Key)]
		if len(calls) != 1 || !r.scene.textures[original.Key].Valid() || r.scene.sourceTextures[original.Key].modelBLP1 != nil {
			t.Fatal("普通 Open 未同步登记 JPEG 或未清源")
		}
		r86pCheckTextureCall(t, calls[0], original)
		original.Levels[0].Pixels[0] = 0
		if calls[0].levels[0].Pixels[0] != 255 {
			t.Fatal("普通 Open 登记后未隔离旧像素")
		}
	})

	t.Run("JPEG 所有采样标志与选级", func(t *testing.T) {
		original, raw := r86pJPEGFixture(t, 0)
		for flags := uint32(0); flags < 64; flags++ {
			t.Run(fmt.Sprint(flags), func(t *testing.T) {
				asset := original
				asset.NativeSamplerFlags = flags
				source := TakeModelBLP1Texture(asset, raw, 4096)
				input := testScene(5)
				input.Textures[1] = source
				input.Models[0].Textures[0].NativeSamplerFlags = flags
				r, owner := r86oOpen(t, TakeSceneModelTextures(input))
				if r.scene.textures[asset.Key].Valid() || len(owner.calls[r86oName(asset.Key)]) != 0 || r.scene.sourceTextures[asset.Key].modelBLP1 == nil {
					t.Fatal("JPEG 在首用前登记或丢失来源", flags)
				}
				ref, err := r.sceneTexture(asset.Key)
				calls := owner.calls[r86oName(asset.Key)]
				if err != nil || !ref.Valid() || len(calls) != 1 || r.scene.sourceTextures[asset.Key].modelBLP1 != nil {
					t.Fatal("JPEG 首用未登记或未清源", flags, err)
				}
				r86pCheckTextureCall(t, calls[0], asset)
			})
		}
	})

	t.Run("JPEG 冷校验仅检查选中描述符", func(t *testing.T) {
		original, raw := r86pJPEGFixture(t, 0)
		source := TakeModelBLP1Texture(original, raw, 4096)
		source.Levels[1].Width = 3
		input := testScene(5)
		input.Textures[1] = source
		input.Models[0].Textures[0].NativeSamplerFlags = 0
		r, owner := r86oOpen(t, TakeSceneModelTextures(input))
		if _, err := r.sceneTexture(original.Key); err != nil || len(owner.calls[r86oName(original.Key)]) != 1 {
			t.Fatal("未选中的坏描述符影响单级", err)
		}
		r86pCheckTextureCall(t, owner.calls[r86oName(original.Key)][0], original)
		source.NativeSamplerFlags = 2
		input = testScene(5)
		input.Textures[1] = source
		input.Models[0].Textures[0].NativeSamplerFlags = 2
		bad, failed := r86oNewRenderer(t)
		if err := bad.Open(TakeSceneModelTextures(input)); err == nil || len(failed.calls[r86oName(original.Key)]) != 0 {
			t.Fatal("已选坏描述符未在 Open 拒绝", err)
		}
	})

	t.Run("JPEG 旧 owner 与同文档失败恢复", func(t *testing.T) {
		original, raw := r86pJPEGFixture(t, 3)
		input := testScene(9)
		input.Textures[1] = TakeModelBLP1Texture(original, raw, 4096)
		input.Models[0].Textures[0].NativeSamplerFlags = 3
		input = TakeSceneModelTextures(input)
		old, oldOwner := r86oOpen(t, input)
		next, nextOwner := r86oOpen(t, input)
		oldPacket := testFrame(t, old)
		oldRef := old.scene.textures[original.Key]
		if !oldRef.Valid() || next.scene.sourceTextures[original.Key].modelBLP1 == nil {
			t.Fatal("旧 owner 首用改变了新 owner 的来源")
		}
		nextPacket := testFrame(t, next)
		if _, retired := oldOwner.retired[oldRef]; retired || len(oldOwner.calls[r86oName(original.Key)]) != 1 || len(nextOwner.calls[r86oName(original.Key)]) != 1 {
			t.Fatal("旧 lease 或各 owner 登记不符")
		}
		r86pCheckTextureCall(t, oldOwner.calls[r86oName(original.Key)][0], original)
		r86pCheckTextureCall(t, nextOwner.calls[r86oName(original.Key)][0], original)
		r86oCheckBindings(t, oldOwner)
		r86oCheckBindings(t, nextOwner)
		r86oFinish(old, oldPacket)
		r86oFinish(next, nextPacket)

		failed, failingOwner := r86oOpen(t, input)
		prepareTestModel(t, failed)
		failingOwner.failName = r86oName(original.Key)
		_, err := failed.CaptureSceneFrame(engine.RenderFrame{Width: int32(failed.view.Width), Height: int32(failed.view.Height)})
		if !errors.Is(err, r86oTextureFailure) || failed.Status().LastError == nil || !failed.Status().LastError.RecoverRequired || failed.scene.textures[original.Key].Valid() || failed.scene.sourceTextures[original.Key].modelBLP1 == nil {
			t.Fatal("JPEG 首用失败未保源并进入原恢复路径", err)
		}
		model, err := failed.ExportModelState()
		if err != nil {
			t.Fatal(err)
		}
		shadow, err := failed.ExportFixedShadowState()
		if err != nil {
			t.Fatal(err)
		}
		input.ModelRecovery, input.FixedShadowState = model, &shadow
		recovered, recoveredOwner := r86oOpen(t, input)
		packet := testFrame(t, recovered)
		calls := recoveredOwner.calls[r86oName(original.Key)]
		if len(calls) != 1 || !recovered.scene.textures[original.Key].Valid() {
			t.Fatal("JPEG 同文档恢复后没有首用登记")
		}
		r86pCheckTextureCall(t, calls[0], original)
		r86oCheckBindings(t, recoveredOwner)
		r86oFinish(recovered, packet)
	})

	t.Run("调色板 BLP1 首用与恢复", func(t *testing.T) {
		t.Run("普通 Open 复制隔离", func(t *testing.T) {
			original, raw := r86zPaletteFixture(t, 3)
			source := TakeModelBLP1Texture(original, raw, 8192)
			identity, owned := source.ModelBLP1Allocation()
			if identity == nil || owned != uint64(unsafe.Sizeof(modelBLP1Source{}))+uint64(cap(raw)) || source.ModelBLP1DecodeWorkspace() != 8192 || source.Key != original.Key || &source.Levels[0] == &original.Levels[0] {
				t.Fatal("调色板源身份、字节、工作区或描述符不符")
			}
			for i, level := range source.Levels {
				if level.Width != original.Levels[i].Width || level.Height != original.Levels[i].Height || level.Pixels != nil {
					t.Fatal("调色板源未保原级描述符", i)
				}
			}
			input := testScene(5)
			input.Textures[1] = source
			input.Models[0].Textures[0].NativeSamplerFlags = original.NativeSamplerFlags
			r, owner := r86oOpen(t, input)
			calls := owner.calls[r86oName(original.Key)]
			if len(calls) != 1 || !r.scene.textures[original.Key].Valid() || r.scene.sourceTextures[original.Key].modelBLP1 != nil {
				t.Fatal("普通 Open 未同步登记调色板纹理")
			}
			r86pCheckTextureCall(t, calls[0], original)
			original.Levels[0].Pixels[0] = 99
			if calls[0].levels[0].Pixels[0] != 12 {
				t.Fatal("普通 Open 未隔离原像素")
			}
		})

		t.Run("全部采样标志与原级像素", func(t *testing.T) {
			original, raw := r86zPaletteFixture(t, 0)
			for flags := uint32(0); flags < 64; flags++ {
				t.Run(fmt.Sprint(flags), func(t *testing.T) {
					asset := original
					asset.NativeSamplerFlags = flags
					input := testScene(5)
					input.Textures[1] = TakeModelBLP1Texture(asset, raw, 8192)
					input.Models[0].Textures[0].NativeSamplerFlags = flags
					r, owner := r86oOpen(t, TakeSceneModelTextures(input))
					if r.scene.textures[asset.Key].Valid() || len(owner.calls[r86oName(asset.Key)]) != 0 || r.scene.sourceTextures[asset.Key].modelBLP1 == nil {
						t.Fatal("调色板纹理在首用前登记或丢失来源", flags)
					}
					ref, err := r.sceneTexture(asset.Key)
					calls := owner.calls[r86oName(asset.Key)]
					if err != nil || !ref.Valid() || len(calls) != 1 || r.scene.sourceTextures[asset.Key].modelBLP1 != nil {
						t.Fatal("调色板纹理首用登记失败", flags, err)
					}
					r86pCheckTextureCall(t, calls[0], asset)
				})
			}
		})

		t.Run("旧 owner 与同文档失败恢复", func(t *testing.T) {
			original, raw := r86zPaletteFixture(t, 3)
			input := testScene(9)
			input.Textures[1] = TakeModelBLP1Texture(original, raw, 8192)
			input.Models[0].Textures[0].NativeSamplerFlags = original.NativeSamplerFlags
			input = TakeSceneModelTextures(input)
			old, oldOwner := r86oOpen(t, input)
			failed, failedOwner := r86oOpen(t, input)
			oldPacket := testFrame(t, old)
			oldRef := old.scene.textures[original.Key]
			if !oldRef.Valid() || failed.scene.sourceTextures[original.Key].modelBLP1 == nil {
				t.Fatal("旧 owner 首用改变了另一 owner 的来源")
			}
			prepareTestModel(t, failed)
			failedOwner.failName = r86oName(original.Key)
			_, err := failed.CaptureSceneFrame(engine.RenderFrame{Width: int32(failed.view.Width), Height: int32(failed.view.Height)})
			if !errors.Is(err, r86oTextureFailure) || failed.Status().LastError == nil || !failed.Status().LastError.RecoverRequired || failed.scene.textures[original.Key].Valid() || failed.scene.sourceTextures[original.Key].modelBLP1 == nil {
				t.Fatal("调色板首用失败未保来源及原恢复门", err)
			}
			if _, retired := oldOwner.retired[oldRef]; retired {
				t.Fatal("旧 packet 持有的纹理被提前退休")
			}
			model, err := failed.ExportModelState()
			if err != nil {
				t.Fatal(err)
			}
			shadow, err := failed.ExportFixedShadowState()
			if err != nil {
				t.Fatal(err)
			}
			input.ModelRecovery, input.FixedShadowState = model, &shadow
			recovered, recoveredOwner := r86oOpen(t, input)
			packet := testFrame(t, recovered)
			calls := recoveredOwner.calls[r86oName(original.Key)]
			if len(calls) != 1 || !recovered.scene.textures[original.Key].Valid() {
				t.Fatal("同文档恢复后未登记调色板纹理")
			}
			r86pCheckTextureCall(t, oldOwner.calls[r86oName(original.Key)][0], original)
			r86pCheckTextureCall(t, calls[0], original)
			r86oCheckBindings(t, oldOwner)
			r86oCheckBindings(t, recoveredOwner)
			r86oFinish(old, oldPacket)
			r86oFinish(recovered, packet)
		})
	})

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

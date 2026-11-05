package sceneimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"testing"

	"terrainstudiokaijuv3/internal/render"
)

func TestSceneImportReplaceableTextureDefaults(t *testing.T) {
	// 沿源内二进制夹具，只改第一项TEXS声明；未来KMTF仍保原三项可达纹理。
	source := func(t *testing.T, id uint32, name string, flags uint32) []byte {
		t.Helper()
		raw := r3SourceModel()
		at := bytes.Index(raw, []byte("TEXS"))
		if at < 0 {
			t.Fatal("源内夹具缺TEXS")
		}
		at += 8
		binary.LittleEndian.PutUint32(raw[at:], id)
		clear(raw[at+4 : at+264])
		copy(raw[at+4:at+264], name)
		binary.LittleEndian.PutUint32(raw[at+264:], flags)
		return raw
	}
	firstBinding := func(t *testing.T, model render.ModelAsset) render.ModelTextureBinding {
		t.Helper()
		for _, binding := range model.Textures {
			if binding.TextureID == 0 {
				return binding
			}
		}
		t.Fatal("可达纹理0没有实际绑定")
		return render.ModelTextureBinding{}
	}
	for _, tc := range []struct {
		name                    string
		id                      uint32
		path, override, request string
		red                     byte
	}{
		{"崖默认", 11, "", "", "ReplaceableTextures/Cliff/Cliff0", 17},
		{"夏树默认", 31, "", "", "ReplaceableTextures/LordaeronTree/LordaeronSummerTree", 53},
		{"显式源优先", 11, "named.blp", "", "named.blp", 97},
		{"对象覆盖优先", 11, "named.blp", "override.blp", "override.blp", 131},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := r3ModelFiles()
			files[`models\tree.mdx`] = source(t, tc.id, tc.path, 3)
			for path, red := range map[string]byte{
				`replaceabletextures\cliff\cliff0.tga`:                      17,
				`replaceabletextures\lordaerontree\lordaeronsummertree.tga`: 53,
				"named.tga": 97, "override.tga": 131,
			} {
				files[path] = r2TGA(1, 1, []byte{red, 29, 43, 255})
			}
			i, _ := r3Importer(files)
			profile := Profile{Path: `models\tree.mdx`, TextureID: tc.id, TextureFile: tc.override}
			model, err := i.model(&profile)
			if err != nil || model.Definition == nil || len(model.Textures) != 3 || len(model.Unsupported) != 0 {
				t.Fatal("默认或显式资源未进入完整GEOS冷链", err, model.Unsupported)
			}
			binding := firstBinding(t, model)
			texture := i.textures[binding.Texture]
			actual := strings.TrimSuffix(tc.request, ".blp") + ".tga"
			wantSource := i.logicalSource("classic-texture", tc.request, actual, fmt.Sprintf("raw=3/gx=14/replace=%d/model-quality=2", tc.id))
			if binding.SourceKey != wantSource || normalizedResource(i.source(actual).Path) != normalizedResource(actual) || binding.NativeSamplerFlags != 14 || texture.NativeSamplerFlags != 14 || !texture.ModelSampler || !texture.RepeatU || !texture.RepeatV || len(texture.Levels) != 1 || !bytes.Equal(texture.Levels[0].Pixels, []byte{tc.red, 29, 43, 255}) {
				t.Fatal("优先级、实际像素、来源或原sampler声明变化", binding, texture)
			}
		})
	}
	t.Run("未知空绑定白替代且可编辑", func(t *testing.T) {
		files := r3ModelFiles()
		files[`models\tree.mdx`] = source(t, 999, "", 0)
		tracked := &r27TrackedMap{files: files}
		i, client := r3Importer(files)
		i.doc = tracked
		profile := Profile{Path: `models\tree.mdx`, PathingKnown: true, ShadowKnown: true, Pathing: "_", Shadow: "_"}
		model, err := i.model(&profile)
		if err != nil || model.Definition == nil {
			t.Fatal("未绑定纹理仍取消整件GEOS", err)
		}
		// 按import.go成功分支连接真实资产与消费者资格，路径／投影定义明确为空。
		profile.Asset, profile.ModelSourceKey, profile.Ready = model.Key, model.SourceKey, true
		profile.ConsumerReason = i.modelConsumer[modelConsumerKey(profile)]
		qualifyProfile(&profile)
		binding := firstBinding(t, model)
		levels := i.textures[binding.Texture].Levels
		detail := r81Unsupported(model, "模型源值替代")
		if !profile.Ready || !profile.Editable || profile.ConsumerReason != "" || len(model.Unsupported) != 1 || !strings.Contains(detail, "999未绑定") || strings.Contains(detail, "缺失") || len(levels) != 1 || levels[0].Width != 1 || levels[0].Height != 1 || !bytes.Equal(levels[0].Pixels, []byte{255, 255, 255, 255}) {
			t.Fatal("未绑定白替代诊断、像素或编辑资格错误", profile, model.Unsupported)
		}
		wantSource := i.logicalSource("classic-texture", "", "", "raw=0/gx=2/replace=999/unbound-substitute=white-1x1-v1")
		if binding.SourceKey != wantSource {
			t.Fatal("未绑定来源没有保原声明及专用标识")
		}
		sizes, reads, gameReads := len(tracked.sizes), len(tracked.reads), client.reads
		seen := map[render.LogicalSourceKey]bool{binding.SourceKey: true}
		for _, declaration := range [][3]uint32{{1000, 0, 2}, {999, 1, 2}, {999, 0, 6}} {
			key, logical, substitution, err := i.classicTexture("", declaration[1], declaration[2], declaration[0])
			if err != nil || logical == (render.LogicalSourceKey{}) || seen[logical] || substitution.Feature != "模型源值替代" || (key == binding.Texture) != (declaration[2] == 2) {
				t.Fatal("原ID／rawFlags／gx未区分逻辑身份或同sampler白像素未共享", declaration, err)
			}
			seen[logical] = true
		}
		if len(tracked.sizes) != sizes || len(tracked.reads) != reads || client.reads != gameReads {
			t.Fatal("未知空绑定产生了额外路径I/O")
		}
		for _, name := range tracked.sizes {
			if name == "" || name == ".tga" || name == ".blp" {
				t.Fatal("GEOS冷链尝试了空路径I/O", name)
			}
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		i.ctx = ctx
		if _, _, _, err := i.classicTexture("", 0, 2, 999); !errors.Is(err, context.Canceled) {
			t.Fatal("未绑定白替代绕过原取消门", err)
		}
	})
}

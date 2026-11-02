package sceneimport

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"testing"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/cliff"
	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 固定1024项合成目录及共享真实编译正文，只量两种生产分叉，不冒整次预热或整图收益。
func BenchmarkR86aiTopologyModelFork(b *testing.B) {
	const count = 1024
	i := &importer{textures: map[render.AssetKey]render.TextureAsset{}, sources: map[string]ResourceSource{}}
	p := r6CliffPrepared()
	p.Cliffs, p.Scene.Cliffs = &PreparedCliffs{}, &render.CliffSource{}
	builder, err := newCliffBuilder(i, p, 512<<20)
	if err != nil {
		b.Fatal(err)
	}
	raw := r6TerrainModel()
	definition, err := mdx.CompileTerrainSource(raw, mdx.TerrainSourceOptions{Format: mdx.ClassicBinaryMDX, Limits: mdx.TerrainSourceLimits{MaxSourceBytes: uint64(len(raw)), MaxRetainedBytes: 1 << 20}})
	if err != nil {
		b.Fatal(err)
	}
	levels := []rendering.TextureMipRGBA{{Width: 1, Height: 1, Pixels: []byte{1, 2, 3, 255}}}
	for n := 0; n < count; n++ {
		var key render.AssetKey
		binary.LittleEndian.PutUint32(key[:], uint32(n+1))
		object := cliff.TextureObjectKey(key)
		path := fmt.Sprintf("fixture\\cold-%04d.mdx", n)
		source := ResourceSource{Path: path, Source: "fixture", SHA256: fmt.Sprintf("%x", definition.Info().SourceSHA), Bytes: len(raw)}
		i.textures[key] = render.TextureAsset{Key: key, Levels: levels, Sampling: render.SamplingNativeCliff, NativeSamplerFlags: 14}
		i.sources[path] = source
		loaded := cliffLoadedTexture{object: object, texture: key}
		builder.objects[object], builder.textureCache[object] = loaded, loaded
		builder.images[key], builder.definitions[path] = true, definition
		builder.bindings = append(builder.bindings, render.CliffTextureBinding{ObjectKey: object, Texture: key, NativeSamplerFlags: 14})
		builder.manifest.Objects = append(builder.manifest.Objects, CliffTextureObject{Object: object, Texture: key, Profile: "cliff", Requested: path, Selected: path, Flags: 14, Source: source})
		builder.manifest.TextureRequests = append(builder.manifest.TextureRequests, CliffTextureRequest{Requested: path, Flags: 14, Object: object})
	}
	for _, delta := range []bool{false, true} {
		name := "Full"
		if delta {
			name = "Delta"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for n := 0; n < b.N; n++ {
				var fi *importer
				var fp *Prepared
				var fb *cliffBuilder
				var err error
				if delta {
					fi, fp, fb, _, err = forkFixedModel(i, p, builder)
				} else {
					fi, fp, fb, err = forkTopology(i, p, builder)
				}
				if err != nil {
					b.Fatal(err)
				}
				runtime.KeepAlive(fi)
				runtime.KeepAlive(fp)
				runtime.KeepAlive(fb)
			}
		})
	}
}

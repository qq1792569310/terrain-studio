package sceneimport

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"path"
	"strings"
	"unsafe"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/gamedata"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

type CliffTextureObject struct {
	Object                       cliff.TextureObjectKey
	Texture                      render.AssetKey
	SourceKey                    render.LogicalSourceKey
	Profile, Requested, Selected string
	Flags                        uint32
	Source                       ResourceSource
	Attempts                     []CliffTextureAttempt
	Levels                       []CliffMipSource
}
type cliffLoadedTexture struct {
	object    cliff.TextureObjectKey
	texture   render.AssetKey
	sourceMip uint32
}

func cliffObjectIdentity(profile, locator string, source render.LogicalSourceKey, flags uint32) cliff.TextureObjectKey {
	h := sha256.New()
	h.Write([]byte("v3/cliff-object/v1\x00"))
	h.Write([]byte(profile))
	h.Write([]byte{0})
	h.Write([]byte(locator))
	h.Write([]byte{0})
	h.Write(source[:])
	_ = binary.Write(h, binary.LittleEndian, flags)
	var out cliff.TextureObjectKey
	copy(out[:], h.Sum(nil))
	return out
}

// sidecar原级也是实际资源闭包；完整source key保每级原路径/归档/SHA，不只hash首级文件。
func (i *importer) cliffTextureSource(base render.LogicalSourceKey, levels []CliffMipSource) render.LogicalSourceKey {
	w := cliffHashWriter{sha256.New()}
	w.text("v3/cliff-texture-source/v1")
	w.fixed(base)
	w.fixed(uint64(len(levels)))
	for _, s := range levels {
		w.fixed(s.Level)
		w.text(s.Kind)
		w.text(s.Path)
		w.text(s.SourceSHA256)
		w.fixed(s.Width)
		w.fixed(s.Height)
		w.source(i.source(s.Path))
	}
	var out render.LogicalSourceKey
	copy(out[:], w.h.Sum(nil))
	return out
}
func cliffPhysicalIdentity(levels []rendering.TextureMipRGBA, flags uint32) render.AssetKey {
	h := sha256.New()
	h.Write([]byte("v3/native-cliff-image/v1\x00"))
	_ = binary.Write(h, binary.LittleEndian, flags)
	key := textureIdentity(levels, 0)
	h.Write(key[:])
	var out render.AssetKey
	copy(out[:], h.Sum(nil))
	return out
}

// 原正文已完整冷验；私有容器只保首用原级，来源目录仍记录完整原资源。
func compactGroundJPEG(raw []byte, sourceMip uint32) []byte {
	headerEnd := uint64(160) + uint64(binary.LittleEndian.Uint32(raw[156:]))
	offset := uint64(binary.LittleEndian.Uint32(raw[28+sourceMip*4:]))
	size := uint64(binary.LittleEndian.Uint32(raw[92+sourceMip*4:]))
	compact := make([]byte, headerEnd+size)
	copy(compact, raw[:headerEnd])
	clear(compact[28:156])
	binary.LittleEndian.PutUint32(compact[28+sourceMip*4:], uint32(headerEnd))
	binary.LittleEndian.PutUint32(compact[92+sourceMip*4:], uint32(size))
	copy(compact[headerEnd:], raw[offset:offset+size])
	return compact
}

func (b *cliffBuilder) registerTexture(profile, request, selected string, flags uint32, sourceKey render.LogicalSourceKey, levels []rendering.TextureMipRGBA, sources []CliffMipSource, attempts []CliffTextureAttempt, charged uint64, raw []byte, inputHeld uint64) (cliffLoadedTexture, uint64, error) {
	return b.registerTextureReuse(profile, request, selected, flags, sourceKey, levels, sources, attempts, charged, raw, inputHeld, nil)
}

// g非nil时：命中则levels是replay级（不带像素），登记Key与原像素身份取自记录；未命中则完整解码登记后写入记录。
func (b *cliffBuilder) registerTextureReuse(profile, request, selected string, flags uint32, sourceKey render.LogicalSourceKey, levels []rendering.TextureMipRGBA, sources []CliffMipSource, attempts []CliffTextureAttempt, charged uint64, raw []byte, inputHeld uint64, g *groundHit) (cliffLoadedTexture, uint64, error) {
	ground := profile == "ground" || profile == "stock-ground"
	object := cliffObjectIdentity(profile, normalizedResource(selected), sourceKey, flags)
	old, known := b.objects[object]
	if !known && b.prewarmBase != nil {
		old, known = b.prewarmBase.objects[object]
	}
	if known {
		b.budget.refund(charged)
		return old, 0, nil
	}
	var key render.AssetKey
	var sourceMip uint32
	if len(sources) > 0 {
		sourceMip = sources[0].Level
	}
	jpegGround := profile == "ground" && strings.EqualFold(path.Ext(selected), ".blp") && len(raw) >= 160 && string(raw[:4]) == "BLP1" && binary.LittleEndian.Uint32(raw[4:8]) == 0 && uint64(cap(raw))+uint64(256)+uint64(unsafe.Sizeof(rendering.TextureMipRGBA{})) < charged
	if g != nil && g.hit != nil && !jpegGround {
		// 记录只来自JPEG地表登记；本次不走该分支时补解首级，结果与完整解码相同。
		image, e := blp.DecodeNativeMip(raw, int(sourceMip))
		if e != nil {
			return cliffLoadedTexture{}, 0, cliffFailure("selected-decode", request, selected, b.importer.source(selected), attempts, e)
		}
		levels = []rendering.TextureMipRGBA{{Width: uint32(image.Width), Height: uint32(image.Height), Pixels: image.Pix}}
		g = nil
	}
	if ground && g != nil && g.hit != nil {
		key = g.hit.key
	} else if ground {
		key = nativeGroundIdentity(levels[:1], sourceMip, b.prepared.Scene.GroundProfile)
	} else {
		key = cliffPhysicalIdentity(levels, flags)
	}
	if e := b.budget.reserve("texture-register", selected, uint64(160+len(request)+len(selected)+len(sources)*80+len(attempts)*112)); e != nil {
		// 登记阶段已有选中对象；由本层参数保全实际来源和原尝试链。
		return cliffLoadedTexture{}, 0, cliffFailure("texture-register", request, selected, b.importer.source(selected), attempts, e)
	}
	var inputKept uint64
	_, known = b.images[key]
	if !known && b.prewarmBase != nil {
		_, known = b.prewarmBase.images[key]
	}
	if known {
		b.budget.refund(charged)
	} else {
		b.budget.step("texture-register")
		asset := render.TextureAsset{Key: key, Levels: levels, Sampling: render.SamplingNativeCliff, NativeSamplerFlags: flags, RepeatU: flags&4 != 0, RepeatV: flags&8 != 0}
		if ground {
			asset.Levels = levels[:1]
			asset.Sampling = render.SamplingNativeGroundSingleLevel
			asset.NativeSamplerFlags = 0
			asset.RepeatU, asset.RepeatV = false, false
		}
		if jpegGround {
			rawBytes := uint64(cap(raw))
			descriptorQuote := uint64(unsafe.Sizeof(rendering.TextureMipRGBA{}))
			metadataQuote := uint64(256) + descriptorQuote
			// 资格仍用既有源对象上界；8×8等小图自然保RGBA，不放宽stock同键合同。
			if rawBytes+metadataQuote < charged {
				q, e := modelTextureHeaderQuote(selected, raw, int(sourceMip))
				if e != nil {
					return cliffLoadedTexture{}, 0, cliffFailure("ground-jpeg-source", request, selected, b.importer.source(selected), attempts, e)
				}
				workspace, e := modelSum(descriptorQuote, q.Retained, q.Workspace, 256)
				if e != nil {
					return cliffLoadedTexture{}, 0, cliffFailure("ground-jpeg-source", request, selected, b.importer.source(selected), attempts, e)
				}
				sourceQuote := metadataQuote
				origin := b.importer.source(selected).Source
				compactBytes := uint64(160) + uint64(binary.LittleEndian.Uint32(raw[156:])) + uint64(binary.LittleEndian.Uint32(raw[92+sourceMip*4:]))
				// 客户端无Doc缓存共享；新backing的额外峰值不够时仍沿原整raw转留。
				compact := origin != "" && origin != "map" && compactBytes < rawBytes && compactBytes+metadataQuote <= b.budget.remaining
				if compact {
					sourceQuote += compactBytes
				}
				if e = b.budget.reserve("ground-jpeg-source", selected, sourceQuote); e != nil {
					return cliffLoadedTexture{}, 0, cliffFailure("ground-jpeg-source", request, selected, b.importer.source(selected), attempts, e)
				}
				b.budget.step("ground-jpeg-source")
				encoded := raw
				if compact {
					encoded = compactGroundJPEG(raw, sourceMip)
				}
				if g != nil && g.hit != nil {
					asset = render.TakeGroundJPEGTextureWithBase(asset, encoded, sourceMip, workspace, g.hit.base)
				} else {
					asset = render.TakeGroundJPEGTexture(asset, encoded, sourceMip, workspace)
					g.record(key, asset)
				}
				_, sourceBytes := asset.ModelBLP1Allocation()
				descriptorBytes := uint64(cap(asset.Levels)) * descriptorQuote
				if compact {
					b.budget.refund(sourceQuote - sourceBytes - descriptorBytes)
					b.budget.refund(charged)
				} else {
					metadataBytes := sourceBytes - rawBytes + descriptorBytes
					b.budget.refund(metadataQuote - metadataBytes)
					// 原输入峰值只转留真实cap；未覆盖部分从已付选中RGBA平移，不能双扣raw。
					inputKept = min(inputHeld, rawBytes)
					b.budget.refund(charged - (rawBytes - inputKept))
				}
			}
		}
		b.importer.textures[key] = asset
		b.images[key] = true
	}
	loaded := cliffLoadedTexture{object, key, sourceMip}
	b.objects[object] = loaded
	entry := CliffTextureObject{Object: object, Texture: key, SourceKey: sourceKey, Profile: profile, Requested: request, Selected: selected, Flags: flags, Source: b.importer.source(selected), Attempts: append([]CliffTextureAttempt(nil), attempts...), Levels: append([]CliffMipSource(nil), sources...)}
	b.manifest.Objects = append(b.manifest.Objects, entry)
	if !ground {
		b.bindings = append(b.bindings, render.CliffTextureBinding{ObjectKey: object, Texture: key, NativeSamplerFlags: flags, SourceKey: sourceKey})
	}
	return loaded, inputKept, nil
}

func (b *cliffBuilder) stock(id uint32, ground bool) (cliffLoadedTexture, error) {
	color := [4]byte{0, 0, 0, 255}
	packed := uint32(0xff000000)
	switch id {
	case 0:
	case 2:
		color = [4]byte{255, 0, 0, 255}
		packed = 0xffff0000
	case 12:
		color = [4]byte{128, 128, 255, 255}
		packed = 0xff8080ff
	default:
		return cliffLoadedTexture{}, errors.New("未声明stock对象")
	}
	profile := "stock-cliff"
	if ground {
		profile = "stock-ground"
	}
	flags := (packed &^ 63) ^ 1
	locator := fmt.Sprintf("stock:%d/alpha3/argb:%08x", id, packed)
	sourceKey := render.LogicalSourceKey(sha256.Sum256([]byte("native-stock/v1\x00" + locator)))
	object := cliffObjectIdentity(profile, locator, sourceKey, flags)
	v, known := b.objects[object]
	if !known && b.prewarmBase != nil {
		v, known = b.prewarmBase.objects[object]
	}
	if known {
		return v, nil
	}
	if _, e := b.budget.rgba("stock-allocation", locator, 0, 8, 8); e != nil {
		return cliffLoadedTexture{}, e
	}
	b.budget.step("stock-allocation")
	pixels := make([]byte, 8*8*4)
	for n := 0; n < len(pixels); n += 4 {
		copy(pixels[n:n+4], color[:])
	}
	loaded, _, e := b.registerTexture(profile, locator, locator, flags, sourceKey, []rendering.TextureMipRGBA{{Width: 8, Height: 8, Pixels: pixels}}, []CliffMipSource{{Kind: "native-stock", Path: locator, Width: 8, Height: 8}}, nil, 256, nil, 0)
	return loaded, e
}

func (b *cliffBuilder) texture(request string, flags uint32, ground bool) (loaded cliffLoadedTexture, result error) {
	if e := b.budget.reserve("texture-request-directory", request, uint64(384+len(request)*3)); e != nil {
		// 尚未I/O，只保请求和预算；不能借旧缓存补选中路径、来源或SHA。
		return loaded, cliffFailure("texture-request-directory", request, "", ResourceSource{}, nil, e)
	}
	profile := "cliff"
	if ground {
		profile = "ground"
	}
	base := strings.ReplaceAll(request, `\`, "/")
	base = strings.TrimSuffix(base, path.Ext(base))
	var attempts []CliffTextureAttempt
	defer func() {
		if result == nil {
			b.manifest.TextureRequests = append(b.manifest.TextureRequests, CliffTextureRequest{Requested: request, Flags: flags, Ground: ground, Object: loaded.object, Attempts: append([]CliffTextureAttempt(nil), attempts...)})
		}
	}()
	for _, candidate := range []string{base + ".tga", base + ".blp"} {
		var raw []byte
		var inputHeld uint64
		var e error
		borrowed := false
		if client, ok := b.importer.game.(*gamedata.Client); ok && b.prewarmBase != nil && b.budget.fixedInputs && !ground {
			borrowed = true
			raw, _, inputHeld, e = b.importer.specialReadUsing(candidate, b.budget, func(name string) ([]byte, string, error) {
				return client.ReadSourceBuffer(name, b.readScratch)
			})
		} else {
			raw, inputHeld, e = b.importer.cliffTextureBudgetRead(candidate, b.budget)
		}
		source := b.importer.source(candidate)
		attempt := CliffTextureAttempt{Path: candidate, Source: source}
		if e != nil {
			attempt.Source = waterFailedReadSource(candidate, e)
			attempt.Error = e.Error()
			if errors.Is(e, ErrMissing) {
				attempt.Stage = "missing"
				attempts = append(attempts, attempt)
				continue
			}
			attempt.Stage = "read-failed"
			attempts = append(attempts, attempt)
			return cliffLoadedTexture{}, cliffFailure("texture-read", request, candidate, attempt.Source, attempts, e)
		}
		if borrowed && source.Source != "map" && cap(raw) > 0 && unsafe.SliceData(raw) != unsafe.SliceData(b.readScratch) {
			// 新allocation只能转留已付H；父旧cap仍在，候选自有旧cap先断引用再退。
			n := uint64(cap(raw))
			if n <= inputHeld {
				old := b.scratchAdded
				b.readScratch, b.scratchAdded = raw, n
				b.budget.refund(old)
				inputHeld -= n
			}
		}
		if e = waterTextureProbe(candidate, raw); e != nil {
			b.budget.refund(inputHeld)
			attempt.Stage, attempt.Error = "constructor-null", e.Error()
			attempts = append(attempts, attempt)
			continue
		}
		refundInput := inputHeld
		defer func() { b.budget.refund(refundInput) }()
		attempt.Stage = "constructor-selected"
		attempts = append(attempts, attempt)
		decl := fmt.Sprintf("profile=%s/fullflags=%08x/quality=2/cap512", profile, flags)
		if ground {
			decl += fmt.Sprintf("/ground=%v", b.prepared.Scene.GroundProfile)
		}
		sourceKey := b.importer.logicalSource("cliff-texture", candidate, candidate, decl)
		object := cliffObjectIdentity(profile, normalizedResource(candidate), sourceKey, flags)
		old, known := b.textureCache[object]
		if !known && b.prewarmBase != nil {
			old, known = b.prewarmBase.textureCache[object]
		}
		if known {
			return old, nil
		}
		directoryBytes, e := cliffLevelDirectoryBytes(candidate, raw, ground)
		if e != nil {
			return cliffLoadedTexture{}, cliffFailure("texture-level-directory", request, candidate, source, attempts, e)
		}
		if e = b.budget.reserve("texture-level-directory", candidate, directoryBytes); e != nil {
			return cliffLoadedTexture{}, cliffFailure("texture-level-directory", request, candidate, source, attempts, e)
		}
		before := b.budget.remaining
		var g *groundHit
		if ground {
			g = b.importer.modelBank().memo.lookupGround(candidate, raw, b.prepared.Scene.GroundProfile)
		}
		var levels []rendering.TextureMipRGBA
		var sources []CliffMipSource
		if g != nil && g.hit != nil {
			levels, sources, e = b.importer.cliffBLPMips(candidate, raw, b.budget, true)
		} else {
			levels, sources, e = b.importer.cliffTextureLevels(candidate, raw, b.budget, ground)
		}
		if e != nil {
			return cliffLoadedTexture{}, cliffFailure("selected-decode", request, candidate, source, attempts, e)
		}
		charged := before - b.budget.remaining
		if ground && len(levels) > 1 {
			var tail uint64
			for _, v := range levels[1:] {
				// 解码级的像素长度已核为宽×高×4；replay级不带像素，按同式计。
				tail += uint64(v.Width) * uint64(v.Height) * 4
			}
			// 目录尚未发布；退账前断开尾像素引用，缩短slice本身不会解除强持。
			clear(levels[1:])
			b.budget.refund(tail)
			charged -= tail
			levels = levels[:1]
			sources = sources[:1]
		}
		sourceKey = b.importer.cliffTextureSource(sourceKey, sources)
		var inputKept uint64
		loaded, inputKept, e = b.registerTextureReuse(profile, request, candidate, flags, sourceKey, levels, sources, attempts, charged, raw, inputHeld, g)
		if e == nil {
			refundInput -= inputKept
			if b.textureCache == nil {
				b.textureCache = map[cliff.TextureObjectKey]cliffLoadedTexture{}
			}
			b.textureCache[object] = loaded
		}
		return loaded, e
	}
	if ground {
		return cliffLoadedTexture{}, cliffFailure("ground-constructor-null", request, "", ResourceSource{Path: request}, attempts, ErrMissing)
	}
	loaded, result = b.stock(2, false)
	if result != nil {
		result = cliffFailure("texture-constructor-null", request, "", ResourceSource{Path: request}, attempts, result)
	}
	return loaded, result
}

func (b *cliffBuilder) ground(id [4]byte, dir, file string) (render.GroundTexture, cliff.TextureObjectKey, error) {
	image, e := b.texture(strings.TrimRight(dir, `\/`)+`\`+file, 0, true)
	if e != nil {
		return render.GroundTexture{}, cliff.TextureObjectKey{}, e
	}
	level := b.importer.textures[image.texture].Levels[0]
	// 4/8列只由宽高比定，格UV按图分数取，不要求每格整像素。
	// 实图有510×255（69461368的City_Grass）与2×2占位（45F90762的Barrens_DesertDark），不能按高能否被4整除拒图。
	columns := level.Width * 4 / level.Height
	if level.Width*4%level.Height != 0 || (columns != 4 && columns != 8) {
		cause := fmt.Errorf("地表%s尺寸不符合原4行4/8列", id)
		for _, o := range b.manifest.Objects {
			if o.Object == image.object {
				return render.GroundTexture{}, cliff.TextureObjectKey{}, cliffFailure("ground-atlas", dir+`\`+file, o.Selected, o.Source, o.Attempts, cause)
			}
		}
		return render.GroundTexture{}, cliff.TextureObjectKey{}, cause
	}
	return render.GroundTexture{TileID: binary.LittleEndian.Uint32(id[:]), Texture: image.texture, Columns: columns, SourceMip: image.sourceMip}, image.object, nil
}

package sceneimport

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"path"
	"strconv"
	"strings"

	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/render"
	"terrainstudiokaijuv3/internal/war3/blp"
	"terrainstudiokaijuv3/internal/war3/mdx"
	"terrainstudiokaijuv3/internal/war3/texture"
)

func (i *importer) texture(name string, flags uint32) (render.AssetKey, error) {
	name = strings.ReplaceAll(strings.TrimSpace(name), `\`, "/")
	cacheKey := fmt.Sprintf("%s/%d", strings.ToLower(name), flags)
	if key, ok := i.textureCache[cacheKey]; ok {
		return key, nil
	}
	candidates := []string{name}
	if path.Ext(name) == "" {
		candidates = []string{name + ".tga", name + ".blp"}
	}
	var data []byte
	var err error
	actual := ""
	for _, candidate := range candidates {
		data, err = i.read(candidate)
		if err == nil {
			actual = candidate
			break
		}
		if !errors.Is(err, ErrMissing) {
			return render.AssetKey{}, err
		}
	}
	if actual == "" {
		return render.AssetKey{}, err
	}
	levels, err := textureLevels(actual, data)
	if err != nil {
		return render.AssetKey{}, fmt.Errorf("贴图%s：%w", actual, err)
	}
	key := textureIdentity(levels, flags)
	i.textures[key] = render.TextureAsset{Key: key, RepeatU: flags&1 != 0, RepeatV: flags&2 != 0, Levels: levels}
	i.textureCache[cacheKey] = key
	return key, nil
}

// 原BLP的连续有效mip逐层保留；缺失尾部合法，空洞/半声明/坏正文仍拒绝。
func textureLevels(name string, data []byte) ([]rendering.TextureMipRGBA, error) {
	first, err := texture.Decode(name, data)
	if err != nil {
		return nil, err
	}
	if len(data) >= 4 && string(data[:4]) == "BLP1" {
		first, err = blp.DecodeNativeMip(data, 0)
		if err != nil {
			return nil, err
		}
	}
	levels := []rendering.TextureMipRGBA{{Width: uint32(first.Width), Height: uint32(first.Height), Pixels: first.Pix}}
	if !strings.EqualFold(path.Ext(name), ".blp") && path.Ext(name) != "" {
		return levels, nil
	}
	if len(data) < 156 || string(data[:4]) != "BLP1" {
		return nil, errors.New("普通纹理仅支持BLP1原mip")
	}
	missing := false
	total := uint64(len(first.Pix))
	width, height := first.Width, first.Height
	for level := 1; level < 16; level++ {
		offset, size := binary.LittleEndian.Uint32(data[28+level*4:]), binary.LittleEndian.Uint32(data[92+level*4:])
		if offset == 0 && size == 0 {
			missing = true
			continue
		}
		if missing || offset == 0 || size == 0 {
			return nil, fmt.Errorf("BLP mip %d缺失后再现或偏移长度不成对", level)
		}
		terminalTail := width == 1 && height == 1
		width, height = max(1, width/2), max(1, height/2)
		want := uint64(width) * uint64(height) * 4
		if total+want > 128<<20 {
			return nil, errors.New("普通纹理mip总正文超过128MiB")
		}
		image, err := blp.DecodeNativeMip(data, level)
		if err != nil {
			return nil, err
		}
		if image.Width != width || image.Height != height || uint64(len(image.Pix)) != want {
			return nil, fmt.Errorf("BLP mip %d尺寸或正文不符", level)
		}
		// BLP固定表可以重复声明1×1；真实地图覆盖也存在独立正文副本。
		// 仍完整解码校验这些尾项，但GPU级数止于首个1×1，不能上传冗余级
		// 或用尾项覆盖有效终级。渲染身份只包含实际可采样的层。
		if terminalTail {
			continue
		}
		levels = append(levels, rendering.TextureMipRGBA{Width: uint32(width), Height: uint32(height), Pixels: image.Pix})
		total += want
	}
	return levels, nil
}

func textureIdentity(levels []rendering.TextureMipRGBA, flags uint32) render.AssetKey {
	h := sha256.New()
	binary.Write(h, binary.LittleEndian, flags&3)
	binary.Write(h, binary.LittleEndian, uint32(len(levels)))
	for _, level := range levels {
		binary.Write(h, binary.LittleEndian, level.Width)
		binary.Write(h, binary.LittleEndian, level.Height)
		h.Write(level.Pixels)
	}
	var key render.AssetKey
	copy(key[:], h.Sum(nil))
	return key
}

func (i *importer) model(profile *Profile) (render.ModelAsset, error) {
	request := strings.ReplaceAll(strings.TrimSpace(profile.Path), `\`, "/")
	base := modelBasename(request)
	candidates := []string{base + strconv.Itoa(int(profile.Variation)) + ".mdx", base + ".mdx", base + strconv.Itoa(int(profile.Variation)) + ".mdl", base + ".mdl"}
	var data []byte
	var err error
	actual := ""
	for _, candidate := range candidates {
		data, err = i.read(candidate)
		if err == nil {
			actual = candidate
			break
		}
		if !errors.Is(err, ErrMissing) {
			return render.ModelAsset{}, err
		}
	}
	if actual == "" {
		return render.ModelAsset{}, fmt.Errorf("模型缺失%s：%w", request, err)
	}
	profile.Path = actual
	cacheKey := modelConsumerKey(*profile)
	if result, ok := i.modelCache[cacheKey]; ok {
		return result, nil
	}
	var source *mdx.Model
	if strings.EqualFold(path.Ext(actual), ".mdl") {
		source, err = mdx.ParseMDLSource(data)
	} else {
		source, err = mdx.ParseSource(data)
	}
	if err != nil {
		return render.ModelAsset{}, fmt.Errorf("模型%s：%w", actual, err)
	}
	pose := source.PreviewPose()
	consumer := ""
	if source.HasAnimatedTracks() {
		consumer = "动态模型尚未实现"
	}
	if source.HasParticleEmitters2() || source.HasLegacyEffects() || len(source.Attachments) > 0 || source.HasSceneLights() || source.HasEventObjects() {
		consumer = "模型含尚未支持的粒子/附件/灯/事件消费者"
	}
	if i.modelConsumer == nil {
		i.modelConsumer = map[string]string{}
	}
	i.modelConsumer[modelConsumerKey(*profile)] = consumer
	if len(source.Sequences) > 0 && !strings.HasPrefix(strings.ToLower(pose.Name), "stand") {
		return render.ModelAsset{}, errors.New("没有可用Stand序列")
	}
	geos, warnings, err := source.SkinGeometry(pose)
	if err != nil {
		return render.ModelAsset{}, err
	}
	result := render.ModelAsset{}
	mark := func(feature, detail string) {
		result.Unsupported = append(result.Unsupported, render.UnsupportedFeature{Feature: feature, Detail: actual + "：" + detail})
	}
	if source.HasAnimatedTracks() {
		mark("固定Stand", "骨骼/材质只烘焙初始姿态，不动态推进")
	}
	if source.HasParticleEmitters2() || source.HasLegacyEffects() || len(source.Attachments) > 0 || source.HasSceneLights() || source.HasEventObjects() {
		mark("附带效果未实现", "保主网格，不运行粒子/飘带/附件/灯/事件")
	}
	for _, warning := range append(source.Warnings, warnings...) {
		mark("资源兼容", warning)
	}
	for _, geo := range geos {
		appearance := source.SampleGeoset(geo.ID, pose)
		if !appearance.Visible {
			continue
		}
		if int(geo.MaterialID) >= len(source.Materials) {
			return render.ModelAsset{}, errors.New("材质索引越界")
		}
		material := source.Materials[geo.MaterialID]
		for _, original := range material.Layers {
			layer := source.SampleLayer(original, pose)
			if !finite(layer.Alpha) || layer.Alpha <= 0 {
				continue
			}
			blend := render.BlendOpaque
			cutoff := float32(0)
			switch layer.FilterMode {
			case 0:
			case 1:
				blend = render.BlendCutout
				cutoff = .75
			case 2:
				blend = render.BlendAlpha
			case 3:
				blend = render.BlendAdditive
			default:
				mark("材质混合未实现", fmt.Sprintf("FilterMode=%d", layer.FilterMode))
				continue
			}
			if layer.TextureID < 0 || int(layer.TextureID) >= len(source.Textures) {
				return render.ModelAsset{}, errors.New("材质贴图索引无效")
			}
			tex := source.Textures[layer.TextureID]
			texPath := tex.Path
			if texPath == "" && profile.TextureFile != "" && profile.TextureID == tex.ReplaceableID {
				texPath = profile.TextureFile
			}
			if texPath == "" {
				switch tex.ReplaceableID {
				case 1:
					texPath = `ReplaceableTextures\TeamColor\TeamColor00.blp`
				case 2:
					texPath = `ReplaceableTextures\TeamGlow\TeamGlow15.blp`
				default:
					return render.ModelAsset{}, fmt.Errorf("替换贴图%d没有明确资源", tex.ReplaceableID)
				}
			}
			textureKey, err := i.texture(texPath, tex.Flags)
			if err != nil {
				return render.ModelAsset{}, err
			}
			uv := geo.UVs
			if len(geo.UVSets) > 0 {
				if int(layer.CoordID) >= len(geo.UVSets) {
					return render.ModelAsset{}, errors.New("材质UV集越界")
				}
				uv = geo.UVSets[layer.CoordID]
			} else if layer.CoordID != 0 {
				return render.ModelAsset{}, errors.New("缺少材质要求的UV集")
			}
			if len(geo.Vertices) != geo.VertexCount*3 || len(geo.Normals) != geo.VertexCount*3 || len(uv) != geo.VertexCount*2 {
				return render.ModelAsset{}, errors.New("网格顶点/法线/UV长度不匹配")
			}
			transform, err := source.SampleTextureAnimation(layer.TextureAnimationID, pose)
			if err != nil {
				return render.ModelAsset{}, err
			}
			firstVertex := len(result.Vertices)
			if uint64(firstVertex)+uint64(geo.VertexCount) > math.MaxUint32 {
				return render.ModelAsset{}, errors.New("顶点索引溢出")
			}
			for n := 0; n < geo.VertexCount; n++ {
				v := rendering.Vertex{Position: matrix.Vec3{geo.Vertices[n*3], geo.Vertices[n*3+2], geo.Vertices[n*3+1]}, Normal: matrix.Vec3{geo.Normals[n*3], geo.Normals[n*3+2], geo.Normals[n*3+1]}, Color: matrix.Color{appearance.Color[0], appearance.Color[1], appearance.Color[2], 1}}
				u, w := uv[n*2], uv[n*2+1]
				v.UV0 = matrix.Vec2{transform[0]*u + transform[1]*w + transform[2], transform[3]*u + transform[4]*w + transform[5]}
				result.Vertices = append(result.Vertices, v)
			}
			firstIndex := len(result.Indices)
			if len(geo.Indices)%3 != 0 {
				return render.ModelAsset{}, errors.New("首期只接受三角形表面")
			}
			for n := 0; n < len(geo.Indices); n += 3 {
				a, b, c := uint32(geo.Indices[n]), uint32(geo.Indices[n+1]), uint32(geo.Indices[n+2])
				if int(max(a, b, c)) >= geo.VertexCount {
					return render.ModelAsset{}, errors.New("三角索引越界")
				}
				result.Indices = append(result.Indices, uint32(firstVertex)+a, uint32(firstVertex)+c, uint32(firstVertex)+b)
			}
			result.Parts = append(result.Parts, render.ModelPart{FirstIndex: uint32(firstIndex), IndexCount: uint32(len(result.Indices) - firstIndex), Texture: textureKey, Blend: blend, Alpha: layer.Alpha * appearance.Alpha, AlphaCutoff: cutoff, TwoSided: layer.Shading&0x10 != 0 || material.RenderMode&2 != 0, Unlit: layer.Shading&1 != 0})
		}
	}
	if len(result.Parts) == 0 {
		return render.ModelAsset{}, errors.New("固定Stand没有有效可画主网格")
	}
	// 内容键覆盖实际冻结顶点、材质与纹理身份，不能按路径复用不同正文。
	var canonical bytes.Buffer
	for _, v := range result.Vertices {
		binary.Write(&canonical, binary.LittleEndian, v.Position)
		binary.Write(&canonical, binary.LittleEndian, v.Normal)
		binary.Write(&canonical, binary.LittleEndian, v.UV0)
		binary.Write(&canonical, binary.LittleEndian, v.Color)
	}
	binary.Write(&canonical, binary.LittleEndian, result.Indices)
	for _, p := range result.Parts {
		binary.Write(&canonical, binary.LittleEndian, p.FirstIndex)
		binary.Write(&canonical, binary.LittleEndian, p.IndexCount)
		canonical.Write(p.Texture[:])
		canonical.WriteByte(byte(p.Blend))
		binary.Write(&canonical, binary.LittleEndian, p.Alpha)
		binary.Write(&canonical, binary.LittleEndian, p.AlphaCutoff)
		binary.Write(&canonical, binary.LittleEndian, p.TwoSided)
		binary.Write(&canonical, binary.LittleEndian, p.Unlit)
	}
	result.Key = render.AssetKey(sha256.Sum256(canonical.Bytes()))
	if len(result.Unsupported) > 0 && i.modelConsumer[modelConsumerKey(*profile)] == "" {
		i.modelConsumer[modelConsumerKey(*profile)] = "模型材质/源兼容存在未支持消费者"
	}
	for n := range result.Unsupported {
		result.Unsupported[n].Asset = result.Key
	}
	i.modelCache[cacheKey] = result
	return result, nil
}

func modelBasename(name string) string {
	ext := path.Ext(name)
	if strings.EqualFold(ext, ".mdx") || strings.EqualFold(ext, ".mdl") {
		return name[:len(name)-len(ext)]
	}
	return name
}

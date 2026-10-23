package render

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"

	"kaijuengine.com/rendering"
)

type shadeData struct {
	source            ShadeSource
	width, height     int
	runtime, combined []byte
	keys              []AssetKey
	masks             map[AssetKey]FixedShadowMask
	uses              map[AssetKey]int
	definitionHash    AssetKey
}

// 冷基础保留SavedSHD boolean和边界位，固定位图随后按原DOO序逐对象叠加。
func newShade(t *terrainData, source ShadeSource) (*shadeData, error) {
	w, h := (int(t.source.Width)-1)*4, (int(t.source.Height)-1)*4
	if source.SavedPresent && uint64(len(source.SavedSHD)) != uint64(w)*uint64(h) || !source.SavedPresent && len(source.SavedSHD) != 0 {
		return nil, fmt.Errorf("%w：SavedSHD存在标记或正文尺寸不符", ErrInvalidInput)
	}
	s := &shadeData{source: source, width: w, height: h, runtime: make([]byte, w*h), keys: make([]AssetKey, t.columns*t.rows), uses: make(map[AssetKey]int)}
	for y := 0; y < int(t.source.Height)-1; y++ {
		for x := 0; x < int(t.source.Width)-1; x++ {
			p := t.point(x, y, nil)
			if binary.LittleEndian.Uint16(p[2:4])&0x4000 == 0 && p[4]&0x80 == 0 {
				continue
			}
			// 六乘六halo在两端独立裁剪；最后一行/列原顶点不属于cell域。
			for yy := max(0, y*4-1); yy < min(h, y*4+5); yy++ {
				for xx := max(0, x*4-1); xx < min(w, x*4+5); xx++ {
					s.runtime[yy*w+xx] |= 16
				}
			}
		}
	}
	for i := range s.runtime {
		if source.SavedPresent && source.SavedSHD[i] != 0 {
			s.runtime[i] |= 97
		}
	}
	s.combined = append([]byte(nil), s.runtime...)
	// 编辑器运行FoW输入在本子域明确为0；平滑完整INDEX，先Y后X，不能先查RGBA。
	smoothShadeIndices(s.combined, w, h)
	return s, nil
}

func smoothShadeIndices(p []byte, w, h int) {
	for y := 16; y < h; y += 16 {
		for x := 0; x < w; x++ {
			a, b := (y-1)*w+x, y*w+x
			v := byte((uint16(p[a]) + uint16(p[b])) / 2)
			p[a], p[b] = v, v
		}
	}
	for x := 16; x < w; x += 16 {
		for y := 0; y < h; y++ {
			a, b := y*w+x-1, y*w+x
			v := byte((uint16(p[a]) + uint16(p[b])) / 2)
			p[a], p[b] = v, v
		}
	}
}

func (s *shadeData) chunkPixels(index, columns int) []byte {
	x0, y0 := index%columns*16, index/columns*16
	p := make([]byte, 16*16*4)
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			// 非整块地图的无作者区域只作安全边缘扩展，不读取下一行或另一chunk。
			at := min(s.height-1, y0+y)*s.width + min(s.width-1, x0+x)
			row := 0
			if s.source.BoundaryEnabled && s.runtime[at]&16 != 0 {
				row = 1
			}
			color := s.source.LUT[row][s.combined[at]]
			copy(p[(y*16+x)*4:], color[:])
		}
	}
	return p
}

func (r *Renderer) registerShade(s *sceneData, refs *[]rendering.SceneResourceRef) error {
	if !s.shade.source.ShadowEnabled {
		return nil
	}
	for i := range s.shade.keys {
		pixels := s.shade.chunkPixels(i, s.terrain.columns)
		key := shadeTextureKey(pixels)
		s.shade.keys[i] = key
		s.shade.uses[key]++
		if _, ok := s.textures[key]; ok {
			if s.sampling[key] != SamplingNativeShade {
				return fmt.Errorf("%w：shade资源身份与其他采样域冲突", ErrInvalidInput)
			}
			continue
		}
		asset := TextureAsset{Key: key, Sampling: SamplingNativeShade, Levels: []rendering.TextureMipRGBA{{Width: 16, Height: 16, Pixels: pixels}}}
		opts, _ := textureSampler(asset)
		ref, err := r.resources.CreateTexture(fmt.Sprintf("v3/shade/%x", key), asset.Levels, opts)
		if err != nil {
			return err
		}
		s.textures[key] = ref
		s.sampling[key] = SamplingNativeShade
		*refs = append(*refs, ref)
	}
	return nil
}

func shadeTextureKey(pixels []byte) (key AssetKey) {
	h := sha256.New()
	h.Write([]byte("v3/SavedSHD/linearClamp/RGBA8/16x16\x00"))
	h.Write(pixels)
	copy(key[:], h.Sum(nil))
	return
}

func (p *shadowPatch) stageTextures(r *Renderer, refs *[]rendering.SceneResourceRef) error {
	s := r.scene
	if !s.shade.source.ShadowEnabled {
		return nil
	}
	for _, chunk := range p.chunks {
		pixels := p.chunkPixels(s.shade, chunk, s.terrain.columns)
		key := shadeTextureKey(pixels)
		p.keys[chunk] = key
		old := s.shade.keys[chunk]
		if old != key {
			p.uses[old]--
			p.uses[key]++
		}
		if _, ok := s.textures[key]; ok {
			if s.sampling[key] != SamplingNativeShade {
				return fmt.Errorf("%w：局部shade内容与其他采样域冲突", ErrInvalidInput)
			}
			p.stats.TextureReused++
		} else if _, ok := p.textures[key]; ok {
			p.stats.TextureReused++
		} else {
			asset := TextureAsset{Key: key, Sampling: SamplingNativeShade, Levels: []rendering.TextureMipRGBA{{Width: 16, Height: 16, Pixels: pixels}}}
			opts, _ := textureSampler(asset)
			ref, err := r.resources.CreateTexture(fmt.Sprintf("v3/shade/%x", key), asset.Levels, opts)
			if err != nil {
				return err
			}
			p.textures[key] = ref
			*refs = append(*refs, ref)
			p.stats.TextureCreated++
		}
		if err := p.stageBinding(r, [4]AssetKey{key, key, key, key}, r.target.pipelines[pipelineKey{shade: true, blend: BlendAlpha}], refs); err != nil {
			return err
		}
	}
	return nil
}

// 所有候选资源准备完成后才局部写正文；旧冻结packet只持旧GPU Ref和自有push。
func (p *shadowPatch) commit(r *Renderer) []rendering.SceneResourceRef {
	s := r.scene
	for at, value := range p.runtime {
		s.shade.runtime[at] = value
	}
	for at, value := range p.combined {
		s.shade.combined[at] = value
	}
	for chunk, key := range p.keys {
		s.shade.keys[chunk] = key
	}
	for key, ref := range p.textures {
		s.textures[key], s.sampling[key] = ref, SamplingNativeShade
	}
	for key, ref := range p.bindings {
		r.target.rememberBinding(key, ref)
	}
	var textures, bindings []rendering.SceneResourceRef
	for key, delta := range p.uses {
		n := s.shade.uses[key] + delta
		if n != 0 {
			s.shade.uses[key] = n
			continue
		}
		delete(s.shade.uses, key)
		// 外部原资产的同key即使被shade复用，也不是此局部目录可退休的资源。
		if s.sourceTextures[key] {
			continue
		}
		if ref, ok := s.textures[key]; ok {
			textures = append(textures, ref)
			bindings = append(bindings, r.target.detachTextureBindings(key)...)
			delete(s.textures, key)
			delete(s.sampling, key)
			p.stats.TextureRetired++
		}
	}
	// retire按逆序处理，先解除bindings再退休images；真实GPU完成和lease仍由FW负责。
	return append(textures, bindings...)
}

// 按原5724D0的f32 magic65536量化，不用普通floor/nearest替代边沿半单位。
func nativeObjectCell(position, origin float32) int {
	shifted := float32(position - 64)
	q := float32((float64(shifted)-float64(origin))/128 + .5)
	negative := math.Float32bits(q)>>31 != 0
	bits := math.Float32bits(float32(math.Abs(float64(q)) + 65536))
	i := int32((bits >> 7) & 0x7fff)
	if negative {
		i = -i
	}
	return int(int16(i))
}

func (s *shadeData) objectRGB(t *terrainData, o Object) [3]float32 {
	x, y := nativeObjectCell(o.World[12], t.source.Center[0]), nativeObjectCell(o.World[14], t.source.Center[1])
	row, index := 2, 0
	if x < 0 || y < 0 || x >= int(t.source.Width)-1 || y >= int(t.source.Height)-1 {
		index = 255
	} else {
		// 原corner id有低18位别名，明确按已知查询域消费而不混成SHD像素。
		at := (x + y*int(t.source.Width)) & 0x3ffff
		if at >= len(t.source.Points) {
			index = 255
		} else {
			p := t.source.Points[at]
			if s.source.ShadowEnabled && (p[4]&0x80 != 0 || binary.LittleEndian.Uint16(p[2:4])&0x4000 != 0) {
				row = 3
			}
		}
	}
	v := s.source.LUT[row][index]
	return [3]float32{float32(v[0]) / 255, float32(v[1]) / 255, float32(v[2]) / 255}
}

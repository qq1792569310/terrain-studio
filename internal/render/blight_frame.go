package render

import (
	"bytes"
	"crypto/sha256"
	"fmt"

	"kaijuengine.com/rendering"
)

// 页只保不可变chunk句柄和预缓存draw key；每帧不重新编码顶点或扫描7B/records。
type blightFrame struct {
	visible              []bool
	draws                []*blightChunkGPU
	texture              AssetKey
	textureRef, pipeline rendering.SceneResourceRef
	hash                 AssetKey
	stats                BlightFrameStats
}

func (r *Renderer) prepareBlightFrame(f *classicFrame) error {
	s := r.scene
	if s.blight == nil {
		return nil
	}
	b := s.blight
	if b.source.State == nil || b.source.State.Info().GroundStamp != s.terrain.stamp || b.source.State.Info().SurfaceKey != s.terrain.state.Info().Key {
		return fmt.Errorf("%w：荒芜Prepare不是同包R6态", ErrConflict)
	}
	bf := &blightFrame{visible: make([]bool, len(s.chunks)), draws: make([]*blightChunkGPU, len(s.chunks)), texture: b.source.Texture.Texture, textureRef: s.textures[b.source.Texture.Texture], pipeline: r.target.blightPipeline, stats: BlightFrameStats{Prepared: true, ShowBlight: s.environment.ShowBlight, InstanceBytes: b.instanceBytes}}
	if !bf.textureRef.Valid() || !bf.pipeline.Valid() {
		return fmt.Errorf("%w：荒芜冻结资源缺失", ErrInvalidInput)
	}
	vp := multiply(r.view.Projection, r.view.View)
	var digest bytes.Buffer
	digest.WriteString("v3/blight-frozen-draw/v1\x00")
	definition := b.source.Definition.Info()
	digest.Write(definition.Key[:])
	digest.Write(b.source.Texture.Texture[:])
	digest.Write(b.source.Texture.SourceKey[:])
	waterWord(&digest, b.source.Texture.NativeSamplerFlags)
	waterWord(&digest, uint32(b.source.Outcome))
	waterWord(&digest, b.source.Profile.LODBiasBits)
	waterWord(&digest, uint32(b.source.Profile.Implementation))
	digest.Write(b.source.Profile.FragmentShaderSHA[:])
	if s.environment.ShowBlight {
		waterWord(&digest, 1)
	} else {
		waterWord(&digest, 0)
	}
	digest.Write(f.uniform)
	for i, ordinary := range s.chunks {
		c := b.chunks[i]
		bf.visible[i] = visible(ordinary.groundBounds(c), vp)
		if !bf.visible[i] || !s.environment.ShowBlight || c == nil || !c.geometry.Valid() || c.count == 0 {
			continue
		}
		bf.draws[i] = c
		waterWord(&digest, uint32(i))
		digest.Write(c.key[:])
		waterWord(&digest, c.count)
		bf.stats.Draws++
		bf.stats.Quads += uint64(c.count / 6)
	}
	waterWord(&digest, uint32(bf.stats.Draws))
	waterWord(&digest, uint32(bf.stats.Draws>>32))
	bf.hash = AssetKey(sha256.Sum256(digest.Bytes()))
	f.blight = bf
	return nil
}

func (r *Renderer) appendBlightRun(pass *rendering.ScenePassPacket, index int) error {
	f := r.modelFrame.blight
	if f == nil || index < 0 || index >= len(f.draws) || f.draws[index] == nil {
		return nil
	}
	c := f.draws[index]
	keys := [4]AssetKey{f.texture, f.texture, f.texture, f.texture}
	binding, err := r.binding(r.target, f.pipeline, keys, map[AssetKey]rendering.SceneResourceRef{f.texture: f.textureRef})
	if err != nil {
		return err
	}
	var offset uint32
	pass.Push, offset = appendPush(pass.Push, r.terrainLightWorld(index), [4]float32{1, 1, 1, 1}, 1, 4.0/255, false, false)
	pass.Runs = append(pass.Runs, rendering.SceneDrawRun{Pipeline: f.pipeline, Bindings: binding, Geometry: c.geometry, IndexCount: c.count, InstanceCount: 1, PushOffset: offset, PushBytes: 96})
	return nil
}

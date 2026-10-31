package render

import (
	"bytes"
	"crypto/sha256"
	"fmt"

	"kaijuengine.com/rendering"
	"terrainstudiokaijuv3/internal/war3/cliff"
)

type cliffFrame struct {
	scope         waterScope
	entities      []cliffDraw
	receivers     []cliffDraw
	hash, derived AssetKey
	stats         CliffFrameStats
}

func (r *Renderer) prepareCliffFrame(f *classicFrame) error {
	s := r.scene
	c := s.cliffs
	if c == nil || s.terrain.state == nil {
		return fmt.Errorf("%w：地表派生态未准备", ErrInvalidInput)
	}
	cf := &cliffFrame{derived: AssetKey(s.terrain.state.Info().DerivedKey)}
	cf.stats.LocalPoolUnbound, cf.stats.AnchorGlobalsUnbound = true, true
	cf.stats.InstanceBytes = c.instanceBytes
	cf.stats.ColdCatalogBytes = c.catalogBytes
	var b bytes.Buffer
	b.WriteString("v3/cliff-frame/v1\x00")
	b.Write(cf.derived[:])
	b.Write(s.terrain.catalog[:])
	writeTerrainBoundary(&b, s.terrainBoundary)
	waterWord(&b, uint32(s.revision))
	waterWord(&b, uint32(s.revision>>32))
	for _, m := range [][16]float32{r.view.View, r.view.Projection} {
		for _, v := range m {
			waterFloat(&b, v)
		}
	}
	for _, v := range cliffPush(c.profile, s.environment.LightingEnabled, false) {
		waterWord(&b, v)
	}
	if s.terrain.state.Info().SlotCount > 0 {
		if !r.view.NativeCamera.Present {
			return fmt.Errorf("%w：崖坡缺同版原相机", ErrInvalidInput)
		}
		scope, err := makeWaterScope(r.view)
		if err != nil {
			return err
		}
		cf.scope = scope
		for _, v := range scope.rect {
			waterFloat(&b, v)
		}
		for _, p := range scope.planes {
			for _, v := range p {
				waterFloat(&b, v)
			}
		}
		for i, chunk := range c.chunks {
			if chunk == nil {
				continue
			}
			active := chunk.active
			if s.water != nil && i < len(s.water.chunks) {
				active.min[2] = s.water.chunks[i].min[2]
				active.max[2] = s.water.chunks[i].max[2]
			}
			if s.terrainMaterials != nil && !r.terrainResident(i) || s.terrainMaterials == nil && !scope.accepts(&active) {
				continue
			}
			cf.stats.ActiveChunks++
			waterWord(&b, uint32(i))
			b.Write(chunk.digest[:])
			for _, slot := range chunk.slots {
				cf.stats.Slots++
				cf.stats.Nodes += slot.nodes
				cf.stats.Layers += slot.layers
				first := len(cf.entities)
				cf.entities = append(cf.entities, slot.entities...)
				cf.entities = append(cf.entities, slot.normals...)
				for n := first; n < len(cf.entities); n++ {
					cf.entities[n].chunk = uint16(i)
				}
				cf.stats.PrimitiveRuns += uint64(len(slot.entities))
				cf.stats.NormalRuns += uint64(len(slot.normals))
			}
		}
	}
	// 原shade保持地面chunk.box可见集合，不借专用实体active或水q24换集合。
	if s.shade.source.ShadowEnabled {
		vp := multiply(r.view.Projection, r.view.View)
		for i, chunk := range c.chunks {
			if chunk == nil || s.terrainMaterials != nil && !r.terrainResident(i) || s.terrainMaterials == nil && !visible(s.chunks[i].box, vp) {
				continue
			}
			for _, d := range chunk.receivers {
				d.texture = s.shade.keys[i]
				d.chunk = uint16(i)
				cf.receivers = append(cf.receivers, d)
			}
		}
	}
	seen := make(map[cliff.TextureObjectKey]bool)
	for group, draws := range [][]cliffDraw{cf.entities, cf.receivers} {
		waterWord(&b, uint32(group))
		waterWord(&b, uint32(len(draws)))
		for _, d := range draws {
			waterWord(&b, d.first)
			waterWord(&b, d.count)
			waterWord(&b, d.topology)
			b.Write(d.texture[:])
			b.Write(d.object[:])
			if d.normal {
				waterWord(&b, 1)
			} else {
				waterWord(&b, 0)
			}
			if d.object != (cliff.TextureObjectKey{}) {
				seen[d.object] = true
			}
		}
	}
	cf.stats.TextureObjects = uint64(len(seen))
	cf.stats.ShadeRuns = uint64(len(cf.receivers))
	cf.hash = AssetKey(sha256.Sum256(b.Bytes()))
	f.cliff = cf
	return nil
}

func (r *Renderer) appendCliffEntities(pass *rendering.ScenePassPacket, page *modelPacketPage) error {
	for _, d := range r.modelFrame.cliff.entities {
		if err := r.appendCliffRun(pass, page, d); err != nil {
			return err
		}
	}
	return nil
}

func (r *Renderer) appendCliffReceivers(pass *rendering.ScenePassPacket, page *modelPacketPage) error {
	for _, d := range r.modelFrame.cliff.receivers {
		if err := r.appendCliffRun(pass, page, d); err != nil {
			return err
		}
	}
	return nil
}

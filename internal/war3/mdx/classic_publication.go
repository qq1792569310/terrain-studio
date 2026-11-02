package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
)

func (d *ClassicDefinition) validatePublicationInput(input ClassicSampleInput) error {
	p := input.Publication
	if p == nil || !p.MatchesSource(d.info.SourceSHA, d.info.Format, d.info.Target) || !p.info.PosePublished || len(p.worlds) != len(d.nodes) || len(p.stacks) != len(d.nodes) {
		return riberr("Classic publication源／视觉根不符")
	}
	if p.info.NodeDomain != d.info.NodeDomain {
		return riberr("Classic publication节点执行域不符")
	}
	expected := p.ClassicInput(input.Opacity)
	if input.Time != expected.Time || !classicSampleFloatBits(input.InstanceWorld[:], expected.InstanceWorld[:]) || input.Camera.Present != expected.Camera.Present || !classicSampleFloatBits(input.Camera.Eye[:], expected.Camera.Eye[:]) || !classicSampleFloatBits(input.Camera.Target[:], expected.Camera.Target[:]) || !classicSampleFloatBits(input.Camera.Direction[:], expected.Camera.Direction[:]) {
		return riberr("Classic输入不是该次已发布visual")
	}
	return nil
}
func (d *ClassicDefinition) publicationTime(t *classicTrack, input ClassicSampleInput) ClassicTime {
	if input.NodePose != nil {
		return ribTrackTime(t, input.Time, input.NodePose.body.globals)
	}
	if input.Publication == nil {
		return input.Time
	}
	return ribTrackTime(t, input.Time, input.Publication.globals)
}
func (d *ClassicDefinition) publicationVector(t *classicTrack, input ClassicSampleInput, fallback [3]float32) [3]float32 {
	return t.vector(d.publicationTime(t, input), d.sequences, d.globals, fallback)
}
func (d *ClassicDefinition) publicationTexture(t *classicTrack, input ClassicSampleInput, fallback int32) int32 {
	return t.texture(d.publicationTime(t, input), d.sequences, d.globals, fallback)
}
func (d *ClassicDefinition) publicationTextureMatrix(t classicTRS, input ClassicSampleInput) ClassicMatrix48 {
	return d.sampleTextureMatrixTimes(t, d.publicationTime(t.rotation, input), d.publicationTime(t.scaling, input), d.publicationTime(t.translation, input))
}

// 输出证明只封实际consumer的源key/比例和已发布矩阵，既不持pub也不把ring时钟当几何变化。
func (d *ClassicDefinition) publicationProof(input ClassicSampleInput) [32]byte {
	h := sha256.New()
	var bits [4]byte
	put := func(v uint32) { binary.LittleEndian.PutUint32(bits[:], v); h.Write(bits[:]) }
	f := func(v float32) { put(math.Float32bits(v)) }
	if d.info.ScalarDomain == ClassicScalarGame {
		h.Write(input.Scalar.info.BodyKey[:])
	}
	pose := input.NodePose
	if pose == nil && input.Publication != nil {
		pose = input.Publication.nodePose
	}
	var worlds []nativeNodeMatrix
	if pose != nil {
		worlds = pose.body.worlds
	} else if input.Publication != nil {
		worlds = input.Publication.worlds
	}
	// 同一world仍封全部16个原f32位；只合并Write，不改证明字节流。
	var worldBytes [64]byte
	for i := range worlds {
		for j := range worlds[i] {
			binary.LittleEndian.PutUint32(worldBytes[j*4:], math.Float32bits(worlds[i][j]))
		}
		h.Write(worldBytes[:])
	}
	for _, use := range d.samplePlan.tracks {
		if pose != nil && (use.kind == classicSampleNodeVector || use.kind == classicSampleNodeRotation) {
			continue
		}
		if d.info.ScalarDomain == ClassicScalarGame && use.kind == classicSampleScalar {
			continue
		}
		a, b, r, count, step := use.pair(d, d.publicationTime(use.track, input))
		if use.preservePresence {
			if count > 0 {
				put(1)
			} else {
				put(0)
			}
		}
		if a == nil {
			put(0)
			continue
		}
		put(1)
		if use.kind == classicSampleTexture {
			put(uint32(a.TextureID))
			continue
		}
		left := count == 1 || step || use.track.interpolation == 0
		if (use.kind == classicSampleTextureRotation || use.kind == classicSampleNodeRotation) && use.track.interpolation == 3 && !left {
			put(3)
			continue
		}
		dim := 3
		if use.kind == classicSampleScalar {
			dim = 1
		} else if use.kind == classicSampleTextureRotation || use.kind == classicSampleNodeRotation {
			dim = 4
		}
		if left {
			put(1)
			for _, v := range a.Value[:dim] {
				f(v)
			}
			continue
		}
		put(2)
		f(r)
		for _, k := range []*TrackKey{a, b} {
			for _, v := range k.Value[:dim] {
				f(v)
			}
			for _, v := range k.InTan[:dim] {
				f(v)
			}
			for _, v := range k.OutTan[:dim] {
				f(v)
			}
		}
	}
	var key [32]byte
	copy(key[:], h.Sum(nil))
	return key
}

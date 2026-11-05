package mdx

import (
	"fmt"
	"math"
	"unsafe"
)

// ClassicSampler只有实例私有scratch，不持时钟、不消耗RNG，也不写Definition。
// 同一个sampler不能并发Sample；不同实例可以共享同一Definition并行采样。
type ClassicSampler struct {
	definition     *ClassicDefinition
	stacks, worlds []nativeNodeMatrix
	bones          []ClassicMatrix48
	groups         []ClassicMatrix48
	geos           []ClassicGeosetSample
	layers         []ClassicLayerSample
	textures       []ClassicTextureMatrixSample
	valid          bool
}

func (d *ClassicDefinition) NewSampler() *ClassicSampler {
	if d == nil {
		return nil
	}
	s := &ClassicSampler{definition: d, stacks: make([]nativeNodeMatrix, len(d.nodes)), worlds: make([]nativeNodeMatrix, len(d.nodes)), bones: make([]ClassicMatrix48, len(d.geometry.BoneSlotToVisualNode)), geos: make([]ClassicGeosetSample, len(d.geos)), layers: make([]ClassicLayerSample, len(d.layers)), textures: make([]ClassicTextureMatrixSample, len(d.txans))}
	count := 0
	for _, g := range d.geometry.Geosets {
		count += len(g.GroupBindBounds)
	}
	s.groups = make([]ClassicMatrix48, count)
	return s
}

// SamplerBytes是NewSampler为一个实例私有scratch实际分配的字节（含头与各slice底层），
// Sample只写这些既有slice、不再增长；共享Definition正文不在内。
func (d *ClassicDefinition) SamplerBytes() uint64 {
	if d == nil {
		return 0
	}
	groups := 0
	for _, g := range d.geometry.Geosets {
		groups += len(g.GroupBindBounds)
	}
	return uint64(unsafe.Sizeof(ClassicSampler{})) + 2*uint64(len(d.nodes))*uint64(unsafe.Sizeof(nativeNodeMatrix{})) + uint64(len(d.geometry.BoneSlotToVisualNode)+groups)*uint64(unsafe.Sizeof(ClassicMatrix48{})) + uint64(len(d.geos))*uint64(unsafe.Sizeof(ClassicGeosetSample{})) + uint64(len(d.layers))*uint64(unsafe.Sizeof(ClassicLayerSample{})) + uint64(len(d.txans))*uint64(unsafe.Sizeof(ClassicTextureMatrixSample{}))
}

// Reset使借用正文和成功资格失效；存储仍归本实例，调用者须在此前复制帧。
func (s *ClassicSampler) Reset() {
	if s != nil {
		s.valid = false
	}
}

func (s *ClassicSampler) Sample(input ClassicSampleInput) (ClassicSample, error) {
	if s == nil || s.definition == nil {
		return ClassicSample{}, fmt.Errorf("经典采样器未初始化")
	}
	s.valid = false
	d := s.definition
	root, err := d.prepareSampleInput(input)
	if err != nil {
		return ClassicSample{}, err
	}
	context := NativeNodeContext{Root: NativeNodeRootState{Scale: root.scale, Translation: root.translation}}
	if input.Camera.Present {
		eye, target := [3]float64{}, [3]float64{}
		for i := 0; i < 3; i++ {
			eye[i] = float64(input.Camera.Eye[i])
			target[i] = float64(input.Camera.Target[i])
			context.CameraDirection[i] = float64(input.Camera.Direction[i])
		}
		context.CameraPosition = &eye
		context.CameraTarget = &target
	}
	for _, i := range d.order {
		if input.NodePose != nil {
			s.stacks[i], s.worlds[i] = input.NodePose.body.stacks[i], input.NodePose.body.worlds[i]
			continue
		}
		if input.Publication != nil {
			s.stacks[i] = input.Publication.stacks[i]
			s.worlds[i] = input.Publication.worlds[i]
			continue
		}
		n := d.nodes[i]
		parent, parentPivot := root.world, [3]float32{}
		if n.parent >= 0 {
			parent, parentPivot = s.stacks[n.parent], d.nodes[n.parent].pivot
		}
		t := n.trs.translation.nodeVector(input.Time, d.sequences, d.globals, [3]float32{}, d.info.NodeDomain)
		scale := n.trs.scaling.nodeVector(input.Time, d.sequences, d.globals, [3]float32{1, 1, 1}, d.info.NodeDomain)
		q, rotationWrite := n.trs.rotation.nodeRotationSample(input.Time, d.sequences, d.globals, d.info.NodeDomain)
		var rotation nativeNodeMatrix
		if rotationWrite {
			rotation = classicMatrix16(classicQuaternion48(q))
		}
		stack, world, e := nativeNodeTransformPreparedForNodeDomain(parent, n.pivot, parentPivot, t, scale, q, n.flags, context, &root.basis, &rotation, d.info.NodeDomain, rotationWrite)
		if e != nil {
			return ClassicSample{}, fmt.Errorf("视觉节点%d：%w", i, e)
		}
		s.stacks[i], s.worlds[i] = stack, world
	}
	for i, visual := range d.geometry.BoneSlotToVisualNode {
		s.bones[i] = classicMatrix48(s.worlds[visual])
	}
	gameMaterial := d.info.MaterialDomain == ClassicMaterialGameD3D9
	gameScalar := d.info.ScalarDomain == ClassicScalarGame
	var opacity float32
	if gameMaterial {
		// 原Game先DIVSS再存单精度因子；Legacy保既有倒数乘法近似。
		opacity = float32(float32(input.Opacity) / float32(255))
	} else {
		opacity = float32(float64(input.Opacity) * float64(math.Float32frombits(0x3b808081)))
	}
	first := 0
	for i, state := range d.geos {
		geo := d.geometry.Geosets[i]
		raw := state.staticAlpha
		color := state.staticColor
		if gameScalar {
			raw = input.Scalar.state.geos[i].raw
		} else if state.alpha != nil && state.alpha.compiledCount > 0 {
			raw = d.publicationVector(state.alpha, input, [3]float32{1})[0]
			raw = classicClamp(raw)
		}
		if !state.colorEnabled {
			color = [3]float32{1, 1, 1}
		} else if state.color != nil && state.color.compiledCount > 0 {
			color = d.publicationVector(state.color, input, [3]float32{})
			for c := range color {
				color[c] = classicClamp(color[c])
			}
		}
		if !gameScalar && !classicFinite(raw) || !classicFinite(color[:]...) {
			return ClassicSample{}, fmt.Errorf("GEOS%d appearance非有限", geo.ID)
		}
		alpha := classicPackMaterialAlpha(raw, opacity, gameMaterial)
		if gameScalar {
			alpha = input.Scalar.state.geos[i].alpha
		}
		packed := uint32(classicPackMaterialUnit(color[0], gameMaterial)) | uint32(classicPackMaterialUnit(color[1], gameMaterial))<<8 | uint32(classicPackMaterialUnit(color[2], gameMaterial))<<16 | uint32(alpha)<<24
		count := len(geo.GroupBindBounds)
		if geo.SkinMode == ClassicNoAnimationTree {
			s.groups[first] = classicMatrix48(root.world)
		} else {
			for j, members := range state.groups {
				matrix, e := classicGroupForNodeDomain(s.bones, members, d.info.NodeDomain)
				if e != nil {
					return ClassicSample{}, fmt.Errorf("GEOS%d组%d：%w", geo.ID, j, e)
				}
				s.groups[first+j] = matrix
			}
		}
		s.geos[i] = ClassicGeosetSample{GeosetID: geo.ID, SkinMode: geo.SkinMode, FirstGroup: uint32(first), GroupCount: uint32(count), PackedBGRA: packed, RawAlpha: raw, Visible: alpha != 0}
		first += count
	}
	for _, mat := range d.geometry.Materials {
		for _, layer := range mat.Layers {
			state := d.layers[layer.ID]
			alpha := layer.StaticAlpha
			if gameScalar {
				alpha = input.Scalar.state.layers[layer.ID].raw
			} else if state.alpha != nil && state.alpha.compiledCount > 0 {
				alpha = classicClamp(d.publicationVector(state.alpha, input, [3]float32{1})[0])
			}
			texture := d.publicationTexture(state.texture, input, layer.TextureID)
			if !gameScalar && !classicFinite(alpha) || texture < 0 || int64(texture) >= int64(len(d.geometry.Textures)) && !d.outsideTEXS(texture) {
				return ClassicSample{}, fmt.Errorf("层%d采样alpha/贴图无效", layer.ID)
			}
			visibility := classicPackMaterialUnit(alpha, gameMaterial)
			if gameScalar {
				visibility = input.Scalar.state.layers[layer.ID].visibility
			}
			s.layers[layer.ID] = ClassicLayerSample{LayerID: layer.ID, TextureID: texture, RawAlpha: alpha, Visibility: visibility, TextureAnimationID: layer.TextureAnimationID}
		}
	}
	for i, trs := range d.txans {
		matrix := d.publicationTextureMatrix(trs, input)
		if !gameMaterial && !classicFinite(matrix[:]...) {
			return ClassicSample{}, fmt.Errorf("TXAN%d矩阵非有限", i)
		}
		s.textures[i] = ClassicTextureMatrixSample{TextureAnimationID: uint32(i), Matrix: matrix}
	}
	s.valid = true
	return ClassicSample{Definition: d.info.Key, Time: input.Time, Groups: s.groups, Geosets: s.geos, Layers: s.layers, TextureMatrices: s.textures}, nil
}

func (d *ClassicDefinition) validateTime(t ClassicTime) error {
	if d.info.CompiledSequenceCount == 0 {
		if t.Sequence != -1 {
			return fmt.Errorf("无有效SEQS只能使用Sequence=-1")
		}
		return nil
	}
	if t.Sequence < 0 || uint64(t.Sequence) >= uint64(d.info.CompiledSequenceCount) {
		return fmt.Errorf("序列%d超出有效%d", t.Sequence, d.info.CompiledSequenceCount)
	}
	s := d.sequences[t.Sequence]
	if t.FrameMS < s.Start || t.FrameMS > s.End {
		return fmt.Errorf("序列%d帧%d不在%d..%d", t.Sequence, t.FrameMS, s.Start, s.End)
	}
	return nil
}

func classicClamp(v float32) float32 { return min(float32(1), max(float32(0), v)) }
func classicPackUnit(v float32) uint8 {
	product := float64(v) * 255
	packed := float32(product + 512)
	return uint8(math.Float32bits(packed) >> 14)
}
func classicPackAlpha(v, opacity float32) uint8 {
	product := float64(v) * float64(opacity)
	product = product * 255
	packed := float32(product + 512)
	return uint8(math.Float32bits(packed) >> 14)
}

func classicPackMaterialUnit(v float32, game bool) uint8 {
	if !game {
		return classicPackUnit(v)
	}
	// 显式转换保每条MULSS/ADDSS舍入，不能跨表达式收缩成一次量化。
	product := float32(v * float32(255))
	packed := float32(product + float32(512))
	return uint8(math.Float32bits(packed) >> 14)
}

func classicPackMaterialAlpha(v, opacity float32, game bool) uint8 {
	if !game {
		return classicPackAlpha(v, opacity)
	}
	product := float32(v * opacity)
	return classicPackMaterialUnit(product, true)
}

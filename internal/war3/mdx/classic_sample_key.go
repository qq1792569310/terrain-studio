package mdx

import (
	"fmt"
	"math"
)

// ClassicSampleKey只拥有经过验证的输入，不持成功资格或sampler借用正文。
// 该值不可用Go ==比较；Equivalent给出正文等价的充分证明，不比较Time元数据。
type ClassicSampleKey struct {
	_                                    [0]func()
	definition                           *ClassicDefinition
	input                                ClassicSampleInput
	hasPublication                       bool
	publicationDigest, publicationVisual [32]byte
	hasScalar                            bool
	scalarBody                           [32]byte
	hasNodePose                          bool
}

type classicSampleTrackKind uint8

const (
	classicSampleScalar classicSampleTrackKind = iota + 1
	classicSampleVector
	classicSampleTextureRotation
	classicSampleTexture
	classicSampleNodeVector
	classicSampleNodeRotation
	classicSampleTextureVector
)

type classicSampleTrackUse struct {
	track            *classicTrack
	kind             classicSampleTrackKind
	preservePresence bool
}

// 冷依赖表只描述Sample真正读到的正文；构造完毕后不再写入。
type classicSamplePlan struct {
	tracks                            []classicSampleTrackUse
	known, cameraEye, cameraDirection bool
}

// StaticPose只认可无全局序列、无有效时间轨道且节点不依赖相机的冻结定义。
func (d *ClassicDefinition) StaticPose() bool {
	return d != nil && d.samplePlan.known && len(d.globals) == 0 && len(d.samplePlan.tracks) == 0 && !d.samplePlan.cameraEye && !d.samplePlan.cameraDirection && d.nodePose != nil && d.nodePose.staticBody
}

// PrepareSampleKey与Sample保持输入错误顺序；成功或失败均不构成Sample尝试，
// 不触碰scratch或终结此前借用，也不证明后续节点、组或材质求值必定成功。
func (d *ClassicDefinition) PrepareSampleKey(input ClassicSampleInput) (ClassicSampleKey, error) {
	if d == nil {
		return ClassicSampleKey{}, fmt.Errorf("经典定义未初始化")
	}
	if _, err := d.prepareSampleInput(input); err != nil {
		return ClassicSampleKey{}, err
	}
	key := ClassicSampleKey{definition: d, input: input}
	if input.Scalar != nil {
		key.hasScalar = true
		key.scalarBody = input.Scalar.info.BodyKey
		key.input.Scalar = nil
	}
	if input.Publication != nil {
		key.hasPublication = true
		key.publicationDigest = input.Publication.info.Digest
		key.input.Publication = nil
	}
	if input.NodePose != nil {
		key.hasNodePose = true
		key.input.NodePose = nil
	} else if input.Publication != nil && input.Publication.nodePose != nil {
		key.hasNodePose = true
	}
	if key.hasPublication || key.hasNodePose {
		key.publicationVisual = d.publicationProof(input)
	}
	return key, nil
}

// Equivalent只覆盖Groups/Geosets/Layers/TextureMatrices，不返回旧Time。
// 调用方仍须保存自己的成功正文，并核运行体、资源和帧发布的外层资格。
func (key ClassicSampleKey) Equivalent(other ClassicSampleKey) bool {
	d := key.definition
	if d == nil || d != other.definition || !d.samplePlan.known {
		return false
	}
	a, b := &key.input, &other.input
	if key.hasPublication != other.hasPublication {
		return false
	}
	if key.hasNodePose != other.hasNodePose {
		return false
	}
	if key.hasScalar != other.hasScalar || key.scalarBody != other.scalarBody {
		return false
	}
	if a.Opacity != b.Opacity || !classicSampleFloatBits(a.InstanceWorld[:], b.InstanceWorld[:]) {
		return false
	}
	if d.samplePlan.cameraEye && !classicSampleFloatBits(a.Camera.Eye[:], b.Camera.Eye[:]) {
		return false
	}
	if d.samplePlan.cameraDirection && !classicSampleFloatBits(a.Camera.Direction[:], b.Camera.Direction[:]) {
		return false
	}
	if key.hasPublication || key.hasNodePose {
		return key.publicationVisual == other.publicationVisual
	}
	if a.Time == b.Time {
		return true
	}
	for _, use := range d.samplePlan.tracks {
		if key.hasScalar && use.kind == classicSampleScalar {
			continue
		}
		if !use.equivalent(d, a.Time, b.Time) {
			return false
		}
	}
	return true
}

// 验证仅返回按值根，不把相机局部数组的指针跨helper返回而增加逃逸。
// Sample仍在验证前终结旧借用，proof查询则从不写sampler。
func (d *ClassicDefinition) prepareSampleInput(input ClassicSampleInput) (nativeNodePreparedRoot, error) {
	if input.NodePose != nil {
		if err := validateNodePose(input.NodePose, d.nodePose, d.info.NodeDomain, input.Time, input.InstanceWorld, input.Camera); err != nil {
			return nativeNodePreparedRoot{}, err
		}
		if input.Publication != nil && input.Publication.nodePose != input.NodePose {
			return nativeNodePreparedRoot{}, riberr("Classic节点pose不是同次publication正文")
		}
	}
	if input.Publication != nil {
		if err := d.validatePublicationInput(input); err != nil {
			return nativeNodePreparedRoot{}, err
		}
	}
	if err := d.validateTime(input.Time); err != nil {
		return nativeNodePreparedRoot{}, err
	}
	if err := d.validateScalarInput(input); err != nil {
		return nativeNodePreparedRoot{}, err
	}
	var instance [16]float64
	for i, v := range input.InstanceWorld {
		instance[i] = float64(v)
	}
	root, err := nativeNodePrepareRoot(instance)
	if err != nil {
		return nativeNodePreparedRoot{}, err
	}
	if d.info.CameraDependent && !input.Camera.Present {
		return nativeNodePreparedRoot{}, fmt.Errorf("相机依赖节点缺少原War3相机")
	}
	if input.Camera.Present && (!classicFinite(input.Camera.Eye[:]...) || !classicFinite(input.Camera.Target[:]...) || !classicFinite(input.Camera.Direction[:]...)) {
		return nativeNodePreparedRoot{}, fmt.Errorf("相机输入非有限")
	}
	return root, nil
}

func (d *ClassicDefinition) buildSamplePlan() {
	p := classicSamplePlan{known: true}
	add := func(track *classicTrack, kind classicSampleTrackKind, presence bool) {
		if track == nil || track.compiledCount == 0 {
			return
		}
		// 全局单键无论局部动作或global相位都消费同一源值，且存在门恒为真。
		if track.global >= 0 && len(track.keys) == 1 {
			return
		}
		p.tracks = append(p.tracks, classicSampleTrackUse{track: track, kind: kind, preservePresence: presence})
	}
	for _, id := range d.order {
		node := d.nodes[id]
		p.cameraEye = p.cameraEye || node.flags&0x80 != 0
		p.cameraDirection = p.cameraDirection || node.flags&0x78 != 0
		add(node.trs.translation, classicSampleNodeVector, false)
		add(node.trs.scaling, classicSampleNodeVector, false)
		add(node.trs.rotation, classicSampleNodeRotation, false)
	}
	for _, geo := range d.geos {
		add(geo.alpha, classicSampleScalar, false)
		if geo.colorEnabled {
			add(geo.color, classicSampleVector, false)
		}
	}
	for _, material := range d.geometry.Materials {
		for _, layer := range material.Layers {
			state := d.layers[layer.ID]
			add(state.alpha, classicSampleScalar, false)
			add(state.texture, classicSampleTexture, false)
		}
	}
	for _, trs := range d.txans {
		// 原矩阵核先看count再执行中心平移；存在门也必须相同。
		add(trs.rotation, classicSampleTextureRotation, true)
		add(trs.scaling, classicSampleTextureVector, true)
		add(trs.translation, classicSampleTextureVector, true)
	}
	d.samplePlan = p
}

// 用途与执行域先分派，每次证明只执行实际消费的选点与比例。
func (use classicSampleTrackUse) pair(d *ClassicDefinition, time ClassicTime) (a, b *TrackKey, ratio float32, count int, step bool) {
	if (use.kind == classicSampleNodeVector || use.kind == classicSampleNodeRotation) && d.info.NodeDomain == ClassicNodeGameArithmetic {
		return use.track.nodePair(time, d.sequences, d.globals)
	}
	if use.kind == classicSampleTextureVector || use.kind == classicSampleTextureRotation {
		return use.track.texturePair(time, d.sequences, d.globals, d.info.MaterialDomain)
	}
	return use.track.pair(time, d.sequences, d.globals)
}

func (use classicSampleTrackUse) equivalent(d *ClassicDefinition, x, y ClassicTime) bool {
	if use.track == nil || use.kind < classicSampleScalar || use.kind > classicSampleTextureVector {
		return false
	}
	a, b, ratio, count, step := use.pair(d, x)
	c, e, otherRatio, otherCount, otherStep := use.pair(d, y)
	if use.preservePresence && (count > 0) != (otherCount > 0) {
		return false
	}
	if a == nil || c == nil {
		return a == nil && c == nil
	}
	if use.kind == classicSampleTexture {
		return a.TextureID == c.TextureID
	}
	leftOnly := count == 1 || step || use.track.interpolation == 0
	otherLeftOnly := otherCount == 1 || otherStep || use.track.interpolation == 0
	if leftOnly || otherLeftOnly {
		if leftOnly != otherLeftOnly {
			return false
		}
		dimensions := 3
		if use.kind == classicSampleScalar {
			dimensions = 1
		} else if use.kind == classicSampleTextureRotation || use.kind == classicSampleNodeRotation {
			dimensions = 4
		}
		return classicSampleFloatBits(a.Value[:dimensions], c.Value[:dimensions])
	}
	// 两个已证caller的多键type3都保identity；单键/零分母已在上方处理。
	if (use.kind == classicSampleTextureRotation || use.kind == classicSampleNodeRotation) && use.track.interpolation == 3 {
		return true
	}
	return a == c && b == e && math.Float32bits(ratio) == math.Float32bits(otherRatio)
}

func classicSampleFloatBits(a, b []float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if math.Float32bits(v) != math.Float32bits(b[i]) {
			return false
		}
	}
	return true
}

package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"math/bits"
	"sync"
)

// 临时采样只在一次Prepare内借用；结果仅保摘要和矩阵，不持有池中切片。
type nodePoseSample struct {
	translation, scale [3]float32
	rotation           [4]float32
	rotationWrite      bool
}

// 按容量分池，避免小定义借到大模型的临时槽，也使Quote覆盖实际借用容量。
var nodePoseSamplePools [bits.UintSize]sync.Pool

func borrowNodePoseSamples(count int) *[]nodePoseSample {
	if count == 0 {
		return nil
	}
	class := bits.Len(uint(count - 1))
	if slot := nodePoseSamplePools[class].Get(); slot != nil {
		samples := slot.(*[]nodePoseSample)
		*samples = (*samples)[:count]
		return samples
	}
	samples := make([]nodePoseSample, count, 1<<class)
	return &samples
}

func releaseNodePoseSamples(samples *[]nodePoseSample) {
	if samples != nil {
		nodePoseSamplePools[bits.Len(uint(cap(*samples)-1))].Put(samples)
	}
}

func (d *NodePoseDefinition) sampleNode(i int, next *NodeHintState, input *NodePosePrepareInput, globals []uint32, lightHints []nodeHint) nodePoseSample {
	n := d.nodes[i]
	t, s, r := ribTrackTime(n.trs.translation, input.Time, globals), ribTrackTime(n.trs.scaling, input.Time, globals), ribTrackTime(n.trs.rotation, input.Time, globals)
	sample := nodePoseSample{scale: [3]float32{1, 1, 1}, rotation: [4]float32{0, 0, 0, 1}}
	binding := d.bindings[i]
	var hint *nodeHint
	if binding.bank == 1 {
		hint = &next.type0[binding.ordinal]
	} else if binding.bank == 2 {
		hint = &next.type3[binding.ordinal]
	} else if binding.bank == 3 {
		hint = &lightHints[binding.ordinal]
	}
	if hint != nil {
		sample.translation = n.trs.translation.hintVector(t, d.sequences, d.globals, sample.translation, input.PreF, &hint.left[0])
		sample.scale = n.trs.scaling.hintVector(s, d.sequences, d.globals, sample.scale, input.PreF, &hint.left[2])
		sample.rotation, sample.rotationWrite = n.trs.rotation.hintRotation(r, d.sequences, d.globals, input.PreF, &hint.left[1])
	} else {
		sample.translation = n.trs.translation.nodeVector(t, d.sequences, d.globals, sample.translation, input.NodeDomain)
		sample.scale = n.trs.scaling.nodeVector(s, d.sequences, d.globals, sample.scale, input.NodeDomain)
		sample.rotation, sample.rotationWrite = n.trs.rotation.nodeRotationSample(r, d.sequences, d.globals, input.NodeDomain)
	}
	return sample
}

func nodePoseSampleKey(samples []nodePoseSample) [32]byte {
	h := sha256.New()
	var b [512]byte
	used := 0
	put := func(value uint32) {
		binary.LittleEndian.PutUint32(b[used:], value)
		used += 4
		if used == len(b) {
			h.Write(b[:])
			used = 0
		}
	}
	for _, sample := range samples {
		for _, v := range sample.translation {
			put(math.Float32bits(v))
		}
		for _, v := range sample.scale {
			put(math.Float32bits(v))
		}
		for _, v := range sample.rotation {
			put(math.Float32bits(v))
		}
		write := uint32(0)
		if sample.rotationWrite {
			write = 1
		}
		put(write)
	}
	if used != 0 {
		h.Write(b[:used])
	}
	var key [32]byte
	h.Sum(key[:0])
	return key
}

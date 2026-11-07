package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"math/bits"
	"sync"
	"unsafe"
)

// 临时采样只供一次Prepare或帧内批次；结果仅保摘要和矩阵，不持有采样切片。
type nodePoseSample struct {
	translation, scale [3]float32
	rotation           [4]float32
	rotationWrite      bool
}

// 候选只活在本次Prepare内；发布的状态不持旧根回链或额外共享标记。
type nodeHintCandidate struct {
	before, next *NodeHintState
}

func (c *nodeHintCandidate) write(binding nodeHintBinding, hint nodeHint) {
	if c.next == c.before {
		next := *c.before
		c.next = &next
	}
	if binding.bank == 1 {
		if unsafe.SliceData(c.next.type0) == unsafe.SliceData(c.before.type0) {
			c.next.type0 = ribbonCopy(c.before.type0)
		}
		c.next.type0[binding.ordinal] = hint
	} else {
		if unsafe.SliceData(c.next.type3) == unsafe.SliceData(c.before.type3) {
			c.next.type3 = ribbonCopy(c.before.type3)
		}
		c.next.type3[binding.ordinal] = hint
	}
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

func (d *NodePoseDefinition) sampleNode(i int, candidate *nodeHintCandidate, input *NodePosePrepareInput, globals []uint32, lightHints []nodeHint) nodePoseSample {
	n := d.nodes[i]
	t, s, r := ribTrackTime(n.trs.translation, input.Time, globals), ribTrackTime(n.trs.scaling, input.Time, globals), ribTrackTime(n.trs.rotation, input.Time, globals)
	sample := nodePoseSample{scale: [3]float32{1, 1, 1}, rotation: [4]float32{0, 0, 0, 1}}
	binding := d.bindings[i]
	var local nodeHint
	var hint *nodeHint
	if binding.bank == 1 {
		local = candidate.next.type0[binding.ordinal]
		hint = &local
	} else if binding.bank == 2 {
		local = candidate.next.type3[binding.ordinal]
		hint = &local
	} else if binding.bank == 3 {
		hint = &lightHints[binding.ordinal]
	}
	if hint != nil {
		sample.translation = n.trs.translation.hintVector(t, d.sequences, d.globals, sample.translation, input.PreF, &hint.left[0])
		sample.scale = n.trs.scaling.hintVector(s, d.sequences, d.globals, sample.scale, input.PreF, &hint.left[2])
		sample.rotation, sample.rotationWrite = n.trs.rotation.hintRotation(r, d.sequences, d.globals, input.PreF, &hint.left[1])
		// 两普通银行先完整取样局部三left；LIGHT仍写DNC已独占的候选银行。
		if binding.bank == 1 && local != candidate.next.type0[binding.ordinal] || binding.bank == 2 && local != candidate.next.type3[binding.ordinal] {
			candidate.write(binding, local)
		}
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

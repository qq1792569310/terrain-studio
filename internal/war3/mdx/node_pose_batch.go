package mdx

import "sync"

// NodePoseSampleBatch 在一次普通节点准备中共享只读取样；零值可用，不跨帧保留。
type NodePoseSampleBatch struct {
	mu      sync.Mutex
	entries map[nodePoseSampleBatchKey]*nodePoseSampleBatchEntry
}

type nodePoseSampleBatchKey struct {
	definition  *NodePoseDefinition
	before      *NodeHintState
	time        ClassicTime
	preF        bool
	effectsOnly bool
}

type nodePoseSampleBatchEntry struct {
	once     sync.Once
	globals  []uint32
	samples  []nodePoseSample
	inputKey [32]byte
	next     *NodeHintState
	err      error
}

// Prepare 允许nil历史按原NewState冷起；每个实例仍执行原验证、矩阵求值和发布。
func (b *NodePoseSampleBatch) Prepare(d *NodePoseDefinition, before *NodeHintState, input NodePosePrepareInput) (*NodeHintState, *NodePoseResult, error) {
	if d != nil && input.Ordinary && !d.staticBody && input.GlobalFrames == nil {
		return d.prepareSampleBatch(before, input, nil, b)
	}
	if before == nil {
		var err error
		before, err = d.NewState()
		if err != nil {
			return nil, nil, err
		}
	}
	return d.Prepare(before, input)
}

func (b *NodePoseSampleBatch) sample(d *NodePoseDefinition, before *NodeHintState, input NodePosePrepareInput, order []int) (*nodePoseSampleBatchEntry, error) {
	// 使用调用方原根；nil在首个执行者内冷起，不先为每个实例分配独立键。
	key := nodePoseSampleBatchKey{definition: d, before: before, time: input.Time, preF: input.PreF, effectsOnly: input.EffectsOnly}
	b.mu.Lock()
	if b.entries == nil {
		b.entries = make(map[nodePoseSampleBatchKey]*nodePoseSampleBatchEntry)
	}
	entry := b.entries[key]
	if entry == nil {
		entry = &nodePoseSampleBatchEntry{}
		b.entries[key] = entry
	}
	b.mu.Unlock()
	// 不同键在批次锁外并行取样；同键完成后只读独立样本与不可变hint根。
	entry.once.Do(func() {
		if before == nil {
			before, entry.err = d.NewState()
			if entry.err != nil {
				return
			}
		}
		entry.globals = make([]uint32, len(d.globals))
		for i, duration := range d.globals {
			if duration != 0 {
				entry.globals[i] = input.Time.GlobalElapsedMS % duration
			}
		}
		hints := nodeHintCandidate{before: before, next: before}
		entry.samples = make([]nodePoseSample, len(order))
		for ordinal, i := range order {
			entry.samples[ordinal] = d.sampleNode(i, &hints, &input, entry.globals, nil)
		}
		entry.inputKey, entry.next = nodePoseSampleKey(entry.samples), hints.next
	})
	return entry, entry.err
}

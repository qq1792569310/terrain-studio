package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"reflect"
	"sync/atomic"
	"unsafe"
)

// 共同定义借已解析的源及冷编译节点；不持实例时钟或可写历史。
type NodePoseDefinition struct {
	info              NodePoseDefinitionInfo
	nodes             []classicNode
	order             []int
	needed            []bool
	effectOrder       []int
	effectSlots       []int
	bindings          []nodeHintBinding
	sequences         []ClassicSequenceInfo
	globals           []uint32
	staticBody        bool
	allowsEffectsOnly bool
	hasRootExtent     bool
	rootExtent        ModelExtent
}

type NodePoseDefinitionInfo struct {
	Key, SourceSHA                                           ClassicDefinitionKey
	Format                                                   ClassicFormat
	Target                                                   ClassicTarget
	VisualNodeCount, SampleNodeCount, Type0Count, Type3Count uint32
	RetainedBytes                                            uint64
}

// 历史正文不可变；Prepare只在真实left变化时分离对应银行，暖恢复可以保留同一before根。
type NodeHintState struct {
	definition ClassicDefinitionKey
	type0      []nodeHint
	type3      []nodeHint
}

type NodePosePrepareInput struct {
	Stamp         RibbonFrameStamp
	Key           RibbonModelKey
	Ordinary      bool
	EffectsOnly   bool
	NodeDomain    ClassicNodeDomain
	Time          ClassicTime
	GlobalFrames  []uint32
	InstanceWorld [16]float32
	Camera        ClassicCamera
	PreF          bool
	Previous      *NodePoseResult
}

type NodePoseResultInfo struct {
	RibbonFrameStamp
	Key                      RibbonModelKey
	Ordinary                 bool
	EffectsOnly              bool
	DefinitionKey, SourceSHA ClassicDefinitionKey
	Format                   ClassicFormat
	Target                   ClassicTarget
	NodeDomain               ClassicNodeDomain
	LastPoseStamp            RibbonFrameStamp
	Time                     ClassicTime
	InstanceWorld            [16]float32
	Camera                   ClassicCamera
	PreF, Published          bool
	BodyKey                  [32]byte
}

type nodePoseBody struct {
	globals        []uint32
	stacks, worlds []nativeNodeMatrix
	instanceWorld  [16]float32
	bodyKey        atomic.Pointer[[32]byte]
	inputKey       [32]byte
	hasInputKey    bool
}

// 每个结果只保实例与本帧状态；定义元数据及矩阵输入从已有不可变所有者读取。
type nodePoseResultHeader struct {
	RibbonFrameStamp
	Key             RibbonModelKey
	Ordinary        bool
	EffectsOnly     bool
	NodeDomain      ClassicNodeDomain
	LastPoseStamp   RibbonFrameStamp
	Time            ClassicTime
	Camera          ClassicCamera
	PreF, Published bool
}

// 结果不回指hint；同正文的两个结果也不能替换彼此的未来历史。
type NodePoseResult struct {
	info       nodePoseResultHeader
	definition *NodePoseDefinition
	body       *nodePoseBody
}

type NodePoseQuote struct {
	StateBytes, ResultBytes, WorkspacePeakUpper, WorkStepsUpper uint64
}

type NodePoseBudgetRoot struct {
	State  *NodeHintState
	Result *NodePoseResult
}

func (d *ClassicDefinition) NodePoseDefinition() *NodePoseDefinition {
	if d == nil {
		return nil
	}
	return d.nodePose
}
func (d *PRE2Definition) NodePoseDefinition() *NodePoseDefinition {
	if d == nil {
		return nil
	}
	return d.nodePose
}
func (d *RibbonDefinition) NodePoseDefinition() *NodePoseDefinition {
	if d == nil {
		return nil
	}
	return d.nodePose
}
func (d *NodePoseDefinition) Info() NodePoseDefinitionInfo {
	if d == nil {
		return NodePoseDefinitionInfo{}
	}
	return d.info
}

// StaticBody 只报告节点正文的静态资格，不受模型其它消费者影响。
func (d *NodePoseDefinition) StaticBody() bool {
	return d != nil && d.staticBody
}

// RootExtent 按值返回同次源解析的 MODL 声明盒，不向缓存借用者暴露可写正文。
func (d *NodePoseDefinition) RootExtent() (ModelExtent, bool) {
	if d == nil {
		return ModelExtent{}, false
	}
	return d.rootExtent, d.hasRootExtent
}

func compileNodePoseDefinition(m *Model, source ClassicDefinitionKey, options ClassicCompileOptions, sequences []ClassicSequenceInfo, globals []uint32, nodes []classicNode, handle bool, dncRootSet ...[]uint32) (*NodePoseDefinition, error) {
	dnc := len(dncRootSet) != 0
	var dncRoots []uint32
	if dnc {
		dncRoots = dncRootSet[0]
	}
	return compileNodePoseRoots(m, source, options, sequences, globals, nodes, handle, false, dnc, dncRoots, nil, nil, nil, nil)
}

// 普通Game的附件根显式分域；局部灯根只由实际编LITE消费者的聚合入口加入，独立Game入口保原key。
// DNC可选根参数仍只服务原LITE入口。
func compileGameNodePoseDefinition(m *Model, source ClassicDefinitionKey, options ClassicCompileOptions, sequences []ClassicSequenceInfo, globals []uint32, nodes []classicNode, handle bool, withLights ...bool) (*NodePoseDefinition, error) {
	var roots, premRoots, lights, events []uint32
	if len(m.Attachments) != 0 {
		roots = make([]uint32, len(m.Attachments))
		for i, slot := range m.Attachments {
			if slot.NodeIndex < 0 || slot.NodeIndex >= len(m.Nodes) {
				return nil, fmt.Errorf("共同节点计划ATCH槽%d越界", i)
			}
			roots[i] = uint32(slot.NodeIndex)
		}
	}
	// PREM发射节点同入共同needed域；无PREM源的原key不变。
	for i, emitter := range m.ParticleEmitters {
		if emitter.NodeIndex < 0 || emitter.NodeIndex >= len(m.Nodes) {
			return nil, fmt.Errorf("共同节点计划PREM槽%d越界", i)
		}
		premRoots = append(premRoots, uint32(emitter.NodeIndex))
	}
	if len(withLights) != 0 && withLights[0] {
		for i, light := range m.Lights {
			if light.NodeIndex < 0 || light.NodeIndex >= len(m.Nodes) {
				return nil, fmt.Errorf("共同节点计划LITE%d越界", i)
			}
			lights = append(lights, uint32(light.NodeIndex))
		}
		// R84：可视EVTS节点同由Game聚合入needed域；纯声音事件不改原key。
		var err error
		if events, err = eventVisualRoots(m); err != nil {
			return nil, err
		}
	}
	return compileNodePoseRoots(m, source, options, sequences, globals, nodes, handle, true, false, nil, roots, premRoots, lights, events)
}

func compileNodePoseRoots(m *Model, source ClassicDefinitionKey, options ClassicCompileOptions, sequences []ClassicSequenceInfo, globals []uint32, nodes []classicNode, handle, game, dnc bool, dncRoots, attachmentRoots, premRoots, lightRoots, eventRoots []uint32) (*NodePoseDefinition, error) {
	d := &NodePoseDefinition{sequences: sequences, globals: globals, needed: make([]bool, len(m.Nodes)), bindings: make([]nodeHintBinding, len(m.Nodes))}
	d.allowsEffectsOnly = game && !dnc && len(m.RibbonEmitters) == 0
	if m.RootExtent != nil {
		d.hasRootExtent, d.rootExtent = true, *m.RootExtent
	}
	d.info = NodePoseDefinitionInfo{SourceSHA: source, Format: options.Format, Target: options.Target, VisualNodeCount: uint32(len(m.Nodes))}
	h := sha256.New()
	h.Write([]byte("classic-game-node-hint-bone-help-three-left-v3"))
	if dnc {
		// DNC真实LITE根与普通GEOS根不得命中同一冷定义；旧分支key不变。
		h.Write([]byte("dnc-game-lite-roots-v1"))
		for _, root := range dncRoots {
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], root)
			h.Write(b[:])
		}
	}
	if !dnc && len(attachmentRoots) != 0 {
		h.Write([]byte("game-attachment-needed-v1"))
		for _, root := range attachmentRoots {
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], root)
			h.Write(b[:])
		}
	}
	if !dnc && len(premRoots) != 0 {
		h.Write([]byte("game-prem-needed-v1"))
		for _, root := range premRoots {
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], root)
			h.Write(b[:])
		}
	}
	// 只有普通Game实际含LITE时才加局部灯根；无LITE计划与DNC原key保持。
	if !dnc && len(lightRoots) != 0 {
		h.Write([]byte("game-local-light-needed-v1"))
		for _, root := range lightRoots {
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], root)
			h.Write(b[:])
		}
	}
	// 只有普通Game实际含可视EVTS时才加事件根；无事件／纯声音源原key保持。
	if !dnc && len(eventRoots) != 0 {
		h.Write([]byte("game-event-needed-v1"))
		for _, root := range eventRoots {
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], root)
			h.Write(b[:])
		}
	}
	h.Write(source[:])
	var key [8]byte
	binary.LittleEndian.PutUint32(key[:4], uint32(options.Format))
	binary.LittleEndian.PutUint32(key[4:], uint32(options.Target))
	h.Write(key[:])
	copy(d.info.Key[:], h.Sum(nil))
	sources := m.SourceNodes
	if sources == nil {
		sources = m.Nodes
	}
	bones := make([]uint32, 0)
	for _, n := range sources {
		if n.Kind != "BONE" && n.Kind != "HELP" {
			continue
		}
		if n.ObjectID < 0 || int(n.ObjectID) >= len(m.Nodes) {
			return nil, fmt.Errorf("普通节点未发布visual槽")
		}
		binding := nodeHintBinding{}
		if n.Kind == "HELP" {
			binding.bank, binding.ordinal = 1, d.info.Type0Count
			d.info.Type0Count++
		} else {
			binding.bank, binding.ordinal = 2, d.info.Type3Count
			d.info.Type3Count++
			bones = append(bones, uint32(n.ObjectID))
		}
		d.bindings[n.ObjectID] = binding
	}
	if dnc {
		for ordinal, root := range dncRoots {
			if uint64(root) >= uint64(len(d.needed)) {
				return nil, fmt.Errorf("DNC LITE节点越界")
			}
			d.needed[root] = true
			d.bindings[root] = nodeHintBinding{bank: 3, ordinal: uint32(ordinal)}
		}
	} else if len(m.RibbonEmitters) != 0 {
		for i := range d.needed {
			d.needed[i] = true
		}
	} else {
		if handle && len(bones) != 0 {
			for _, geo := range m.Geosets {
				for _, group := range geo.MatrixGroups {
					for _, bone := range group {
						if uint64(bone) >= uint64(len(bones)) {
							return nil, fmt.Errorf("共同节点计划Bone槽越界")
						}
						d.needed[bones[bone]] = true
					}
				}
			}
		}
		for _, emitter := range m.ParticleEmitters2 {
			if emitter.NodeIndex < 0 || emitter.NodeIndex >= len(d.needed) {
				return nil, fmt.Errorf("共同节点计划PRE2槽越界")
			}
			d.needed[emitter.NodeIndex] = true
		}
	}
	if !dnc {
		for _, root := range attachmentRoots {
			d.needed[root] = true
		}
		for _, root := range premRoots {
			d.needed[root] = true
		}
		for _, root := range lightRoots {
			d.needed[root] = true
		}
		for _, root := range eventRoots {
			d.needed[root] = true
		}
	}
	order, _, err := m.validateNodeHierarchy(d.needed)
	if err != nil {
		return nil, err
	}
	d.order = order
	for _, i := range order {
		d.needed[i] = true
	}
	if d.allowsEffectsOnly {
		d.compileEffectNodes(m, attachmentRoots, premRoots, lightRoots, eventRoots)
	}
	d.info.SampleNodeCount = uint32(len(order))
	if nodes != nil {
		d.nodes = nodes
	} else {
		d.nodes = make([]classicNode, len(m.Nodes))
		for _, i := range order {
			n := m.Nodes[i]
			if i >= len(m.Pivots) || !nativeNodeFinite(m.Pivots[i][:]...) {
				return nil, fmt.Errorf("共同节点计划缺合法PIVT")
			}
			entry := classicNode{parent: n.ParentID, pivot: m.Pivots[i], flags: n.Flags}
			entry.trs.translation, err = compileClassicTrack(n.Translation, m.Sequences[:len(sequences)&255], globals, 3, false)
			if err != nil {
				return nil, err
			}
			entry.trs.rotation, err = compileClassicTrack(n.Rotation, m.Sequences[:len(sequences)&255], globals, 4, false)
			if err != nil {
				return nil, err
			}
			entry.trs.scaling, err = compileClassicTrack(n.Scaling, m.Sequences[:len(sequences)&255], globals, 3, false)
			if err != nil {
				return nil, err
			}
			d.nodes[i] = entry
		}
	}
	d.staticBody = len(d.globals) == 0
	for _, i := range d.order {
		n := d.nodes[i]
		if n.flags&0xf8 != 0 {
			d.staticBody = false
		}
		for _, track := range [3]*classicTrack{n.trs.translation, n.trs.rotation, n.trs.scaling} {
			if track != nil && track.compiledCount != 0 {
				d.staticBody = false
			}
		}
	}
	d.info.RetainedBytes = uint64(sourceAssetRetainedBytes(reflect.ValueOf(d), make(map[sourceAssetVisit]bool)))
	return d, nil
}

func (d *NodePoseDefinition) Quote() (NodePoseQuote, error) {
	if d == nil {
		return NodePoseQuote{}, ErrClassicUnsupported
	}
	state := uint64(unsafe.Sizeof(NodeHintState{})) + uint64(d.info.Type0Count+d.info.Type3Count)*uint64(unsafe.Sizeof(nodeHint{}))
	// Doc字符串借现有身份根；本核计结果头、矩阵正文及最多32字节按需摘要，不重复计借用字节。
	result := uint64(unsafe.Sizeof(NodePoseResult{})) + uint64(unsafe.Sizeof(nodePoseBody{})) + uint64(len(d.nodes))*128 + uint64(len(d.globals))*4 + 32
	work := uint64(128) * (1 + uint64(len(d.order)))
	for _, i := range d.order {
		for _, t := range []*classicTrack{d.nodes[i].trs.translation, d.nodes[i].trs.rotation, d.nodes[i].trs.scaling} {
			if t == nil || t.compiledCount == 0 {
				continue
			}
			keys := uint64(t.compiledCount)
			if keys > (math.MaxUint64-work)/8 {
				return NodePoseQuote{}, ErrRibbonBudget
			}
			work += keys * 8
		}
	}
	workspace := uint64(4096)
	if !d.staticBody && len(d.order) != 0 {
		capacity := uint64(1) << bits.Len(uint(len(d.order)-1))
		workspace += uint64(unsafe.Sizeof([]nodePoseSample{})) + capacity*uint64(unsafe.Sizeof(nodePoseSample{}))
	}
	return NodePoseQuote{StateBytes: state, ResultBytes: result, WorkspacePeakUpper: workspace, WorkStepsUpper: work}, nil
}

func (d *NodePoseDefinition) NewState() (*NodeHintState, error) {
	if _, err := d.Quote(); err != nil {
		return nil, err
	}
	return &NodeHintState{definition: d.info.Key, type0: make([]nodeHint, d.info.Type0Count), type3: make([]nodeHint, d.info.Type3Count)}, nil
}

func cloneNodeHintState(before *NodeHintState) *NodeHintState {
	if before == nil {
		return nil
	}
	return &NodeHintState{definition: before.definition, type0: ribbonCopy(before.type0), type3: ribbonCopy(before.type3)}
}

func (d *NodePoseDefinition) Prepare(before *NodeHintState, input NodePosePrepareInput) (*NodeHintState, *NodePoseResult, error) {
	return d.prepare(before, input, nil)
}

// LIGHT自己的三left由DNC候选持有；普通公开入口及两旧hint银行保持原布局。
func (d *NodePoseDefinition) prepare(before *NodeHintState, input NodePosePrepareInput, lightHints []nodeHint) (*NodeHintState, *NodePoseResult, error) {
	return d.prepareSampleBatch(before, input, lightHints, nil)
}

func (d *NodePoseDefinition) prepareSampleBatch(before *NodeHintState, input NodePosePrepareInput, lightHints []nodeHint, batch *NodePoseSampleBatch) (*NodeHintState, *NodePoseResult, error) {
	if d == nil || input.NodeDomain != ClassicNodeGameArithmetic {
		return nil, nil, ErrClassicUnsupported
	}
	order, count := d.order, len(d.nodes)
	if input.EffectsOnly {
		if !input.Ordinary || !d.allowsEffectsOnly {
			return nil, nil, ErrClassicUnsupported
		}
		order, count = d.effectOrder, len(d.effectOrder)
	}
	if before == nil && batch == nil || before != nil && (before.definition != d.info.Key || len(before.type0) != int(d.info.Type0Count) || len(before.type3) != int(d.info.Type3Count)) {
		return nil, nil, fmt.Errorf("节点hint与完整定义不符")
	}
	compiled := len(d.sequences) & 255
	if input.Time.Sequence < -1 || input.Time.Sequence >= int32(compiled) {
		return nil, nil, fmt.Errorf("节点pose序列越界")
	}
	if input.Time.Sequence >= 0 {
		seq := d.sequences[input.Time.Sequence]
		if input.Time.FrameMS < seq.Start || input.Time.FrameMS > seq.End {
			return nil, nil, fmt.Errorf("节点pose局部帧越界")
		}
	}
	if input.GlobalFrames != nil && len(input.GlobalFrames) != len(d.globals) {
		return nil, nil, fmt.Errorf("节点pose全局目录不符")
	}
	previous := input.Previous
	sameLayout := previous != nil && previous.definition == d && previous.info.EffectsOnly == input.EffectsOnly
	reuse := input.Ordinary && d.staticBody && sameLayout && classicSampleFloatBits(previous.body.instanceWorld[:], input.InstanceWorld[:])
	if input.Camera.Present && (!classicFinite(input.Camera.Eye[:]...) || !classicFinite(input.Camera.Target[:]...) || !classicFinite(input.Camera.Direction[:]...)) {
		return nil, nil, fmt.Errorf("节点pose相机非有限")
	}
	var root nativeNodePreparedRoot
	var context NativeNodeContext
	hints := nodeHintCandidate{before: before, next: before}
	var body *nodePoseBody
	var samples []nodePoseSample
	sampleInputs := input.Ordinary && !d.staticBody
	if sampleInputs {
		body = &nodePoseBody{instanceWorld: input.InstanceWorld, hasInputKey: true}
		if batch != nil {
			shared, err := batch.sample(d, before, input, order)
			if err != nil {
				return nil, nil, err
			}
			samples, body.globals, body.inputKey, hints.next = shared.samples, shared.globals, shared.inputKey, shared.next
		} else {
			body.globals = make([]uint32, len(d.globals))
			for i, duration := range d.globals {
				if input.GlobalFrames != nil {
					body.globals[i] = input.GlobalFrames[i]
				} else if duration != 0 {
					body.globals[i] = input.Time.GlobalElapsedMS % duration
				}
			}
			slot := borrowNodePoseSamples(len(order))
			defer releaseNodePoseSamples(slot)
			if slot != nil {
				samples = *slot
			}
			for ordinal, i := range order {
				samples[ordinal] = d.sampleNode(i, &hints, &input, body.globals, lightHints)
			}
			body.inputKey = nodePoseSampleKey(samples)
		}
		reuse = sameLayout && previous.body.hasInputKey && previous.body.inputKey == body.inputKey &&
			classicSampleFloatBits(previous.body.instanceWorld[:], input.InstanceWorld[:]) && previous.info.Camera.Present == input.Camera.Present &&
			classicSampleFloatBits(previous.info.Camera.Eye[:], input.Camera.Eye[:]) && classicSampleFloatBits(previous.info.Camera.Target[:], input.Camera.Target[:]) &&
			classicSampleFloatBits(previous.info.Camera.Direction[:], input.Camera.Direction[:])
		if reuse {
			// GLBS和hint仍属本次；只有真实输入未变的矩阵正文借用上次结果。
			body.stacks, body.worlds = previous.body.stacks, previous.body.worlds
			body.bodyKey.Store(previous.body.bodyKey.Load())
		}
	}
	if reuse {
		if !sampleInputs {
			// 静态正文（无全局序列、无TRS关键帧、无相机依赖节点）且世界矩阵逐位未变：共享上次正文，不重算根分解与
			// 相机上下文（只供正文求值）；未取样的hint保原根，结果仍新建并盖本帧stamp。
			// 上次世界矩阵已通过根分解检查，逐位相同即同样有效。
			body = previous.body
		}
	} else {
		var err error
		root, err = nativeNodePrepareRoot(nativeNodeExport(nativeNodeMatrix(input.InstanceWorld)))
		if err != nil {
			return nil, nil, err
		}
		context = NativeNodeContext{Root: NativeNodeRootState{Scale: root.scale, Translation: root.translation}}
		if input.Camera.Present {
			eye, target := [3]float64{}, [3]float64{}
			for i := 0; i < 3; i++ {
				eye[i], target[i], context.CameraDirection[i] = float64(input.Camera.Eye[i]), float64(input.Camera.Target[i]), float64(input.Camera.Direction[i])
			}
			context.CameraPosition, context.CameraTarget = &eye, &target
		}
	}
	if !reuse {
		if body == nil {
			body = &nodePoseBody{globals: make([]uint32, len(d.globals)), instanceWorld: input.InstanceWorld}
			for i, duration := range d.globals {
				if input.GlobalFrames != nil {
					body.globals[i] = input.GlobalFrames[i]
				} else if duration != 0 {
					body.globals[i] = input.Time.GlobalElapsedMS % duration
				}
			}
		}
		matrices := make([]nativeNodeMatrix, 2*count)
		body.stacks, body.worlds = matrices[:count:count], matrices[count:2*count:2*count]
		for ordinal, i := range order {
			n := d.nodes[i]
			if n.flags&0xf8 != 0 && !input.Camera.Present {
				return nil, nil, fmt.Errorf("节点pose缺原相机")
			}
			parent, pivot := root.world, [3]float32{}
			if n.parent >= 0 {
				parentSlot := int(n.parent)
				if input.EffectsOnly {
					parentSlot = d.effectSlots[parentSlot] - 1
				}
				parent, pivot = body.stacks[parentSlot], d.nodes[n.parent].pivot
			}
			var sample nodePoseSample
			if sampleInputs {
				sample = samples[ordinal]
			} else {
				sample = d.sampleNode(i, &hints, &input, body.globals, lightHints)
			}
			var rotation nativeNodeMatrix
			if sample.rotationWrite {
				rotation = classicMatrix16(classicQuaternion48(sample.rotation))
			}
			stack, world, e := nativeNodeTransformPreparedForNodeDomain(parent, n.pivot, pivot, sample.translation, sample.scale, sample.rotation, n.flags, context, &root.basis, &rotation, input.NodeDomain, sample.rotationWrite)
			if e != nil {
				return nil, nil, e
			}
			slot := i
			if input.EffectsOnly {
				slot = ordinal
			}
			body.stacks[slot], body.worlds[slot] = stack, world
		}
	}
	result := &NodePoseResult{definition: d, body: body, info: nodePoseResultHeader{RibbonFrameStamp: input.Stamp, Key: input.Key, Ordinary: input.Ordinary, EffectsOnly: input.EffectsOnly, NodeDomain: input.NodeDomain, LastPoseStamp: input.Stamp, Time: input.Time, Camera: input.Camera, PreF: input.PreF, Published: true}}
	return hints.next, result, nil
}

// PublishedAt 只读取发布头，判断结果是否带有指定的两个发布序号。
func (r *NodePoseResult) PublishedAt(sampleSerial, posePublishSerial uint64) bool {
	return r != nil && r.info.Published && r.info.SampleSerial == sampleSerial && r.info.PosePublishSerial == posePublishSerial
}

// EffectsOnly 只读取姿态覆盖范围。
func (r *NodePoseResult) EffectsOnly() bool {
	return r != nil && r.info.EffectsOnly
}

func (r *NodePoseResult) Info() NodePoseResultInfo {
	if r == nil {
		return NodePoseResultInfo{}
	}
	info := NodePoseResultInfo{RibbonFrameStamp: r.info.RibbonFrameStamp, Key: r.info.Key, Ordinary: r.info.Ordinary, EffectsOnly: r.info.EffectsOnly, NodeDomain: r.info.NodeDomain, LastPoseStamp: r.info.LastPoseStamp, Time: r.info.Time, Camera: r.info.Camera, PreF: r.info.PreF, Published: r.info.Published}
	if d := r.definition; d != nil {
		info.DefinitionKey, info.SourceSHA, info.Format, info.Target = d.info.Key, d.info.SourceSHA, d.info.Format, d.info.Target
	}
	if body := r.body; body != nil {
		info.InstanceWorld, info.BodyKey = body.instanceWorld, r.bodyKey()
	}
	return info
}

func validateNodePose(r *NodePoseResult, d *NodePoseDefinition, domain ClassicNodeDomain, time ClassicTime, world [16]float32, camera ClassicCamera) error {
	if err := validateNodePoseSource(r, d, domain); err != nil {
		return err
	}
	return validateNodePoseInput(r, time, world, camera)
}

func validateNodePoseInput(r *NodePoseResult, time ClassicTime, world [16]float32, camera ClassicCamera) error {
	if r.info.Time != time || !classicSampleFloatBits(r.body.instanceWorld[:], world[:]) || r.info.Camera.Present != camera.Present || !classicSampleFloatBits(r.info.Camera.Eye[:], camera.Eye[:]) || !classicSampleFloatBits(r.info.Camera.Target[:], camera.Target[:]) || !classicSampleFloatBits(r.info.Camera.Direction[:], camera.Direction[:]) {
		return fmt.Errorf("节点pose不是本次真实输入")
	}
	return nil
}

func validateNodePoseSource(r *NodePoseResult, d *NodePoseDefinition, domain ClassicNodeDomain) error {
	if r.EffectsOnly() {
		return fmt.Errorf("节点pose来源或执行域不符")
	}
	return validateEffectNodePoseSource(r, d, domain)
}

// 效果读者核共同姿态的完整来源及其覆盖范围；外部时间、World和相机仍按入口验证。
func validateEffectNodePoseSource(r *NodePoseResult, d *NodePoseDefinition, domain ClassicNodeDomain) error {
	if r == nil || d == nil || !r.info.Published || r.body == nil || r.definition == nil || r.definition.info.Key != d.info.Key || r.definition.info.SourceSHA != d.info.SourceSHA || r.definition.info.Format != d.info.Format || r.definition.info.Target != d.info.Target || r.info.NodeDomain != domain {
		return fmt.Errorf("节点pose来源或执行域不符")
	}
	count := len(d.nodes)
	if r.info.EffectsOnly {
		if !d.allowsEffectsOnly || !r.info.Ordinary {
			return fmt.Errorf("节点pose来源或执行域不符")
		}
		count = len(d.effectOrder)
	}
	if len(r.body.stacks) != count || len(r.body.worlds) != count {
		return fmt.Errorf("节点pose来源或执行域不符")
	}
	return nil
}
func (r *NodePoseResult) NodeWorld(node uint32) (ClassicMatrix48, error) {
	slot := r.nodeSlot(node)
	if slot < 0 || r.body == nil || slot >= len(r.body.worlds) {
		return ClassicMatrix48{}, fmt.Errorf("节点pose world未发布或越界")
	}
	return classicMatrix48(r.body.worlds[slot]), nil
}
func (r *NodePoseResult) NodeStack(node uint32) (ClassicMatrix48, error) {
	slot := r.nodeSlot(node)
	if slot < 0 || r.body == nil || slot >= len(r.body.stacks) {
		return ClassicMatrix48{}, fmt.Errorf("节点pose stack未发布或越界")
	}
	return classicMatrix48(r.body.stacks[slot]), nil
}
func (r *NodePoseResult) GlobalFrame(index uint32) (uint32, error) {
	if r == nil || r.body == nil || uint64(index) >= uint64(len(r.body.globals)) {
		return 0, fmt.Errorf("节点pose GLBS槽越界")
	}
	return r.body.globals[index], nil
}
func (r *NodePoseResult) ClassicInput(opacity uint8) ClassicSampleInput {
	if r == nil {
		return ClassicSampleInput{Opacity: opacity}
	}
	input := ClassicSampleInput{Time: r.info.Time, Camera: r.info.Camera, Opacity: opacity, NodePose: r}
	if r.body != nil {
		input.InstanceWorld = r.body.instanceWorld
	}
	return input
}

// 普通静态实例跳过Prepare；正文及hint不变，只更新同实例的发布头。
func (r *NodePoseResult) ReuseStatic(stamp RibbonFrameStamp, time ClassicTime, camera ClassicCamera) (*NodePoseResult, error) {
	if r == nil || r.definition == nil || !r.definition.staticBody || !r.info.Ordinary {
		return nil, fmt.Errorf("节点静态复用资格不符")
	}
	if camera.Present && (!classicFinite(camera.Eye[:]...) || !classicFinite(camera.Target[:]...) || !classicFinite(camera.Direction[:]...)) {
		return nil, fmt.Errorf("节点pose相机非有限")
	}
	next, err := r.Reframe(stamp)
	if err != nil {
		return nil, err
	}
	next.info.Time, next.info.Camera, next.info.PreF = time, camera, true
	next.info.LastPoseStamp = stamp
	return next, nil
}

// ValidateReframe 校验节点结果能否使用指定帧标记重封。
func (r *NodePoseResult) ValidateReframe(stamp RibbonFrameStamp) error {
	if r == nil || !r.info.Published || stamp.DocID != r.info.DocID || stamp.PosePublishSerial < r.info.PosePublishSerial || stamp.SampleSerial <= r.info.SampleSerial {
		return fmt.Errorf("节点pose重封身份不符")
	}
	return nil
}

func (r *NodePoseResult) Reframe(stamp RibbonFrameStamp) (*NodePoseResult, error) {
	if err := r.ValidateReframe(stamp); err != nil {
		return nil, err
	}
	v := *r
	v.info.RibbonFrameStamp = stamp
	return &v, nil
}
func (r *NodePoseResult) bodyKey() [32]byte {
	if key := r.body.bodyKey.Load(); key != nil {
		return *key
	}
	h := sha256.New()
	if r.info.EffectsOnly {
		h.Write([]byte("node-pose-effects-only-v1"))
		var node [4]byte
		binary.LittleEndian.PutUint32(node[:], uint32(len(r.definition.effectOrder)))
		h.Write(node[:])
		for _, id := range r.definition.effectOrder {
			binary.LittleEndian.PutUint32(node[:], uint32(id))
			h.Write(node[:])
		}
	}
	var b [512]byte
	for i, v := range r.body.instanceWorld {
		binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(v))
	}
	used := 64
	for _, matrices := range [][]nativeNodeMatrix{r.body.stacks, r.body.worlds} {
		for _, matrix := range matrices {
			for i, v := range matrix {
				binary.LittleEndian.PutUint32(b[used+i*4:], math.Float32bits(v))
			}
			used += 64
			if used == len(b) {
				h.Write(b[:])
				used = 0
			}
		}
	}
	if used != 0 {
		h.Write(b[:used])
	}
	var key [32]byte
	h.Sum(key[:0])
	// 矩阵正文不变；只发布完整的不可变摘要，并发计算失败者使用同一获胜值。
	if r.body.bodyKey.CompareAndSwap(nil, &key) {
		return key
	}
	return *r.body.bodyKey.Load()
}

// VisitNodePoseAllocationsUpper 按VisitNodePoseAllocations的同一遍历把每个身份都当首见交给visit（不去重），
// 字节和不低于去重总量；只供每帧观测上界，检查点仍用VisitNodePoseAllocations精确去重。
func VisitNodePoseAllocationsUpper(roots []NodePoseBudgetRoot, visit func(bytes uint64) error) error {
	for _, root := range roots {
		if s := root.State; s != nil {
			if err := visit(uint64(unsafe.Sizeof(*s))); err != nil {
				return err
			}
			for _, bank := range [][]nodeHint{s.type0, s.type3} {
				if cap(bank) != 0 {
					if err := visit(uint64(cap(bank)) * uint64(unsafe.Sizeof(nodeHint{}))); err != nil {
						return err
					}
				}
			}
		}
		if r := root.Result; r != nil {
			if err := visit(uint64(unsafe.Sizeof(*r))); err != nil {
				return err
			}
			if r.body == nil {
				continue
			}
			if err := visit(uint64(unsafe.Sizeof(*r.body))); err != nil {
				return err
			}
			if cap(r.body.globals) != 0 {
				if err := visit(uint64(cap(r.body.globals)) * 4); err != nil {
					return err
				}
			}
			for _, matrices := range [][]nativeNodeMatrix{r.body.stacks, r.body.worlds} {
				if cap(matrices) != 0 {
					if err := visit(uint64(cap(matrices)) * 64); err != nil {
						return err
					}
				}
			}
			if key := r.body.bodyKey.Load(); key != nil {
				if err := visit(uint64(unsafe.Sizeof(*key))); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

var nodeIdentitySlot atomic.Pointer[map[unsafe.Pointer]uint8]

// 这里只访问本核新分配；借用Doc字符串由已有Doc或Ribbon身份根计一次。
func VisitNodePoseAllocations(roots []NodePoseBudgetRoot, visit func(identity any, bytes uint64) error) error {
	// 单根最多九个强类型身份；局部槽只在本次访问内保活。
	single := len(roots) <= 1
	var identities [9]any
	used := 0
	// 多根去重键为（地址, 动态类型）：七种身份各占一位，同址异类型仍是不同身份，与按any比较等价；
	// 指针键避开接口哈希，键宽减半。
	var seen map[unsafe.Pointer]uint8
	if !single {
		// 去重表取自单槽复用（sync.Pool放回在本P私有位，换P即取不到）：只活在本次访问内，
		// 返回前清空再放回，不跨次保留身份；并发调用者取到空槽时自建。
		slot := nodeIdentitySlot.Swap(nil)
		if slot == nil {
			m := make(map[unsafe.Pointer]uint8, len(roots)*9)
			slot = &m
		}
		seen = *slot
		defer func() { clear(seen); nodeIdentitySlot.Store(slot) }()
	}
	add := func(identity any, at unsafe.Pointer, kind uint8, bytes uint64) (bool, error) {
		if single {
			for _, previous := range identities[:used] {
				if previous == identity {
					return false, nil
				}
			}
			identities[used] = identity
			used++
		} else {
			kinds := seen[at]
			if kinds&kind != 0 {
				return false, nil
			}
			seen[at] = kinds | kind
		}
		return true, visit(identity, bytes)
	}
	const (
		stateKind uint8 = 1 << iota
		hintKind
		resultKind
		bodyKind
		globalKind
		matrixKind
		keyKind
	)
	for _, root := range roots {
		if s := root.State; s != nil {
			fresh, err := add(s, unsafe.Pointer(s), stateKind, uint64(unsafe.Sizeof(*s)))
			if err != nil {
				return err
			}
			if fresh {
				for _, bank := range [][]nodeHint{s.type0, s.type3} {
					if cap(bank) != 0 {
						if _, err := add(unsafe.SliceData(bank), unsafe.Pointer(unsafe.SliceData(bank)), hintKind, uint64(cap(bank))*uint64(unsafe.Sizeof(nodeHint{}))); err != nil {
							return err
						}
					}
				}
			}
		}
		if r := root.Result; r != nil {
			fresh, err := add(r, unsafe.Pointer(r), resultKind, uint64(unsafe.Sizeof(*r)))
			if err != nil {
				return err
			}
			if !fresh || r.body == nil {
				continue
			}
			fresh, err = add(r.body, unsafe.Pointer(r.body), bodyKind, uint64(unsafe.Sizeof(*r.body)))
			if err != nil {
				return err
			}
			if !fresh {
				continue
			}
			if cap(r.body.globals) != 0 {
				if _, err := add(unsafe.SliceData(r.body.globals), unsafe.Pointer(unsafe.SliceData(r.body.globals)), globalKind, uint64(cap(r.body.globals))*4); err != nil {
					return err
				}
			}
			for _, matrices := range [][]nativeNodeMatrix{r.body.stacks, r.body.worlds} {
				if cap(matrices) != 0 {
					if _, err := add(unsafe.SliceData(matrices), unsafe.Pointer(unsafe.SliceData(matrices)), matrixKind, uint64(cap(matrices))*64); err != nil {
						return err
					}
				}
			}
			if key := r.body.bodyKey.Load(); key != nil {
				if _, err := add(key, unsafe.Pointer(key), keyKind, uint64(unsafe.Sizeof(*key))); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

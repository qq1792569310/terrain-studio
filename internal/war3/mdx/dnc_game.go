package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
)

type DNCCompileConfig struct{ ScaledAnimTime, DayHours float32 }
type DNCDefinitionInfo struct {
	Key, SourceSHA  ClassicDefinitionKey
	Format          ClassicFormat
	Target          ClassicTarget
	NodeDomain      ClassicNodeDomain
	Config          DNCCompileConfig
	DefaultSequence int32
	LightCount      uint32
}
type DNCPrepareInput struct {
	Stamp               RibbonFrameStamp
	EnvironmentRevision uint64
	Hour                float32
	GlobalElapsedMS     uint32
}
type DNCSnapshotInfo struct {
	Stamp                    RibbonFrameStamp
	DefinitionKey, SourceSHA ClassicDefinitionKey
	Time                     ClassicTime
	Hour                     float32
	EnvironmentRevision      uint64
	RecordCount              uint32
}
type DNCRecord struct {
	NodeIndex, SourceType              uint32
	Enabled, Positioned                bool
	Vector                             [3]float32
	DiffuseRGB, AmbientRGB             [3]byte
	DiffuseIntensity, AmbientIntensity float32
	Diffuse, Ambient                   [3]float32
}
type DNCDirectional struct{ Direction, Diffuse [3]float32 }
type DNCLighting struct {
	Ambient     [3]float32
	Directional []DNCDirectional
}
type DNCCompileQuote struct{ WorkStepsUpper uint64 }

// 定义持有DNC实际消费者及冷编译生成的工作量上界。
type DNCDefinition struct {
	info      DNCDefinitionInfo
	sequences []ClassicSequenceInfo
	globals   []uint32
	lights    []dncLightDefinition
	nodes     *NodePoseDefinition
	workSteps uint64
}
type DNCState struct {
	definition  ClassicDefinitionKey
	clock       []dncClockSlot
	flags       uint32
	global      uint32
	stamp       RibbonFrameStamp
	initialized bool
	nodes       *NodeHintState
	lightNodes  []nodeHint
	lights      []dncLightState
}
type dncSnapshotBody struct {
	records  []DNCRecord
	lighting DNCLighting
}
type DNCSnapshot struct {
	info DNCSnapshotInfo
	body *dncSnapshotBody
}

// 编译工作量只消费既有结构预扫结果。
func QuoteDNCGameCompile(source RibbonCompileQuote, maxWorkSteps uint64) (DNCCompileQuote, error) {
	n := source.SourceNodeUpper
	tracks, ok := ribMul(n, 8)
	if !ok {
		return DNCCompileQuote{}, ErrRibbonBudget
	}
	rows, err := dncWorkSum(287, dncProduct(n, 6), dncProduct(tracks, 4))
	if err != nil {
		return DNCCompileQuote{}, err
	}
	work, err := dncWorkSum(source.WorkStepsUpper, rows, dncProduct(n, 8))
	if err != nil || work > maxWorkSteps {
		return DNCCompileQuote{}, ErrRibbonBudget
	}
	return DNCCompileQuote{work}, nil
}
func dncProduct(a, b uint64) uint64 {
	v, ok := ribMul(a, b)
	if !ok {
		return math.MaxUint64
	}
	return v
}
func dncWorkSum(parts ...uint64) (uint64, error) {
	var n uint64
	for _, part := range parts {
		v, ok := ribAdd(n, part)
		if !ok {
			return 0, ErrRibbonBudget
		}
		n = v
	}
	return n, nil
}

// 输入Model已经过一次真实格式解析；本入口只建立DNC实际消费者及其私有root域。
func CompileDNCGame(model *Model, source ClassicDefinitionKey, options ClassicCompileOptions, config DNCCompileConfig) (*DNCDefinition, error) {
	if model == nil || options.Target != ClassicKKWEEditorD3D8 || options.Format != ClassicBinaryMDX && options.Format != ClassicTextMDL {
		return nil, fmt.Errorf("DNC源或执行域无效")
	}
	// 原FixedDNCPose的配置资格移至新冷编译边界，宿主不重复校验。
	if !dncFinite(config.ScaledAnimTime) || !dncFinite(config.DayHours) || config.ScaledAnimTime < 0 || config.DayHours <= 0 {
		return nil, fmt.Errorf("DNC日时配置无效")
	}
	if model.lightError != nil {
		return nil, model.lightError
	}
	if model.nodeParseError != nil {
		return nil, model.nodeParseError
	}
	pose := model.PreviewPose()
	compiled := len(model.Sequences) & 255
	if pose.Sequence < 0 || pose.Sequence >= compiled || !strings.HasPrefix(strings.ToLower(pose.Name), "stand") {
		return nil, fmt.Errorf("DNC缺少有效Stand动作")
	}
	d := &DNCDefinition{info: DNCDefinitionInfo{SourceSHA: source, Format: options.Format, Target: options.Target, NodeDomain: ClassicNodeGameArithmetic, Config: config, DefaultSequence: int32(pose.Sequence), LightCount: uint32(len(model.Lights))}}
	h := sha256.New()
	h.Write([]byte("dnc-game-native-clock-lite-roots-v1"))
	h.Write(source[:])
	var word [4]byte
	for _, v := range []uint32{uint32(options.Format), uint32(options.Target), math.Float32bits(config.ScaledAnimTime), math.Float32bits(config.DayHours)} {
		binary.LittleEndian.PutUint32(word[:], v)
		h.Write(word[:])
	}
	roots := make([]uint32, len(model.Lights))
	for i, light := range model.Lights {
		if light.Type != 1 && light.Type != 2 {
			return nil, fmt.Errorf("DNC含本批未支持的局部点灯")
		}
		if light.NodeIndex < 0 || light.NodeIndex >= len(model.Nodes) {
			return nil, fmt.Errorf("DNC LITE节点越界")
		}
		roots[i] = uint32(light.NodeIndex)
		binary.LittleEndian.PutUint32(word[:], roots[i])
		h.Write(word[:])
	}
	copy(d.info.Key[:], h.Sum(nil))
	d.sequences = make([]ClassicSequenceInfo, compiled)
	for i, sequence := range model.Sequences[:compiled] {
		start, end := int32(sequence.Start), int32(sequence.End)
		if end < start {
			return nil, fmt.Errorf("DNC SEQS %d区间倒置", i)
		}
		d.sequences[i] = ClassicSequenceInfo{Index: uint32(i), Name: strings.Clone(sequence.Name), Start: start, End: end, Flags: sequence.Flags, Rarity: sequence.Rarity, Compiled: true}
	}
	d.globals = append([]uint32(nil), model.GlobalSequences[:len(model.GlobalSequences)&255]...)
	var err error
	d.nodes, err = compileNodePoseDefinition(model, source, options, d.sequences, d.globals, nil, false, roots)
	if err != nil {
		return nil, err
	}
	for _, index := range d.nodes.order {
		if d.nodes.nodes[index].flags&0xf8 != 0 {
			return nil, fmt.Errorf("DNC含依赖相机的灯节点，不能使用猜测朝向")
		}
	}
	d.lights = make([]dncLightDefinition, len(model.Lights))
	for i, light := range model.Lights {
		d.lights[i], err = compileDNCLight(light, model.Sequences[:compiled], d.globals)
		if err != nil {
			return nil, err
		}
	}
	if err = d.finishWork(); err != nil {
		return nil, err
	}
	return d, nil
}
func (d *DNCDefinition) Info() DNCDefinitionInfo {
	if d == nil {
		return DNCDefinitionInfo{}
	}
	return d.info
}
func (d *DNCDefinition) WorkSteps() (uint64, error) {
	if d == nil {
		return 0, ErrClassicUnsupported
	}
	return d.workSteps, nil
}
func (d *DNCDefinition) NewState() (*DNCState, error) {
	if d == nil {
		return nil, ErrClassicUnsupported
	}
	s := &DNCState{definition: d.info.Key, clock: make([]dncClockSlot, len(d.sequences)), lightNodes: make([]nodeHint, len(d.lights)), lights: make([]dncLightState, len(d.lights))}
	for i, sequence := range d.sequences {
		s.clock[i] = dncClockSlot{frame: sequence.Start, state: 0x3f800000}
	}
	s.nodes = &NodeHintState{definition: d.nodes.info.Key, type0: make([]nodeHint, d.nodes.info.Type0Count), type3: make([]nodeHint, d.nodes.info.Type3Count)}
	for i, light := range d.lights {
		s.lights[i].record = light.initial
	}
	return s, nil
}
func (s *DNCState) clone(nodes bool) *DNCState {
	if s == nil {
		return nil
	}
	next := *s
	next.clock = ribbonCopy(s.clock)
	next.lightNodes = ribbonCopy(s.lightNodes)
	next.lights = ribbonCopy(s.lights)
	if nodes {
		next.nodes = cloneNodeHintState(s.nodes)
	}
	return &next
}
func (s *DNCState) Clone() *DNCState { return s.clone(true) }

func (d *DNCDefinition) Prepare(before *DNCState, input DNCPrepareInput) (*DNCState, *DNCSnapshot, error) {
	if d == nil || before == nil || before.definition != d.info.Key {
		return nil, nil, fmt.Errorf("DNC状态与定义不符")
	}
	if before.initialized && before.stamp.DocID != input.Stamp.DocID {
		return nil, nil, fmt.Errorf("DNC状态不能跨Doc提交")
	}
	next := before.clone(false)
	sequence := d.info.DefaultSequence
	oldFrame := next.clock[sequence].frame
	next.flags |= 0x20
	_ = dncSetClock(&next.clock[sequence], d.sequences[sequence], 1, dncPhaseMS(input.Hour, d.info.Config), nil, nil)
	if !before.initialized || oldFrame != next.clock[sequence].frame || before.global != input.GlobalElapsedMS {
		next.flags &^= 1
	}
	time := ClassicTime{Sequence: sequence, FrameMS: next.clock[sequence].frame, GlobalElapsedMS: input.GlobalElapsedMS}
	preF := next.flags&1 != 0
	root := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	var pose *NodePoseResult
	var err error
	next.nodes, pose, err = d.nodes.prepare(before.nodes, NodePosePrepareInput{Stamp: input.Stamp, Key: RibbonModelKey{DocID: input.Stamp.DocID}, NodeDomain: ClassicNodeGameArithmetic, Time: time, InstanceWorld: root, PreF: preF}, next.lightNodes)
	if err != nil {
		return nil, nil, err
	}
	body := &dncSnapshotBody{records: make([]DNCRecord, len(d.lights)), lighting: DNCLighting{Directional: make([]DNCDirectional, 0, len(d.lights))}}
	for i, light := range d.lights {
		world, e := pose.NodeWorld(light.initial.NodeIndex)
		if e != nil {
			return nil, nil, e
		}
		light.prepare(&next.lights[i], time, d.sequences, d.globals, preF, world)
		r := next.lights[i].record
		body.records[i] = r
		if !r.Enabled {
			continue
		}
		for c := range body.lighting.Ambient {
			body.lighting.Ambient[c] = float32(body.lighting.Ambient[c] + r.Ambient[c])
		}
		if r.SourceType == 1 {
			body.lighting.Directional = append(body.lighting.Directional, DNCDirectional{Direction: r.Vector, Diffuse: r.Diffuse})
		}
	}
	next.flags |= 1
	next.global, next.stamp, next.initialized = input.GlobalElapsedMS, input.Stamp, true
	sample := &DNCSnapshot{info: DNCSnapshotInfo{Stamp: input.Stamp, DefinitionKey: d.info.Key, SourceSHA: d.info.SourceSHA, Time: time, Hour: input.Hour, EnvironmentRevision: input.EnvironmentRevision, RecordCount: uint32(len(body.records))}, body: body}
	return next, sample, nil
}
func (s *DNCSnapshot) Info() DNCSnapshotInfo {
	if s == nil {
		return DNCSnapshotInfo{}
	}
	return s.info
}
func (s *DNCSnapshot) Record(index uint32) DNCRecord { return s.body.records[index] }
func (s *DNCSnapshot) Lighting() DNCLighting {
	if s == nil || s.body == nil {
		return DNCLighting{}
	}
	return DNCLighting{Ambient: s.body.lighting.Ambient, Directional: ribbonCopy(s.body.lighting.Directional)}
}
func (s *DNCSnapshot) Reframe(stamp RibbonFrameStamp) *DNCSnapshot {
	if s == nil || stamp.DocID != s.info.Stamp.DocID {
		return nil
	}
	next := *s
	next.info.Stamp = stamp
	return &next
}

// 冷编译缓存节点与灯轨道的工作量上界。
func (d *DNCDefinition) finishWork() error {
	nq, err := d.nodes.Quote()
	if err != nil {
		return err
	}
	work := nq.WorkStepsUpper
	for _, light := range d.lights {
		for _, t := range light.tracks {
			if t != nil {
				work, err = dncWorkSum(work, uint64(t.compiledCount)*8+32)
				if err != nil {
					return err
				}
			}
		}
	}
	d.workSteps = work
	return nil
}

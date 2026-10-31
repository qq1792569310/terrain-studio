package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"unsafe"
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
	RetainedBytes   uint64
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
type DNCCompileQuote struct{ WorkspacePeakUpper, RetainedUpper, WorkStepsUpper uint64 }
type DNCQuote struct {
	NewStateBytes, SnapshotBytes, PreparePeakBytes uint64
	CloneBytes, ReframeBytes, LightingCopyBytes    uint64
	WorkStepsUpper                                 uint64
}
type DNCBudgetRoot struct {
	Definition *DNCDefinition
	State      *DNCState
	Snapshot   *DNCSnapshot
}
type dncAllocation struct {
	identity any
	bytes    uint64
}

// 定义不回持Model或encoded正文；实际分配目录冷一次生成，热visitor不重走源图。
type DNCDefinition struct {
	info        DNCDefinitionInfo
	sequences   []ClassicSequenceInfo
	globals     []uint32
	lights      []dncLightDefinition
	nodes       *NodePoseDefinition
	quote       DNCQuote
	allocations []dncAllocation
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

// 报价只消费既有结构预扫结果；原parse并存峰值不能由宿主再叠加一次。
func QuoteDNCGameCompile(source RibbonCompileQuote, maxWorkSteps uint64) (DNCCompileQuote, error) {
	n := source.SourceNodeUpper
	tracks, ok := ribMul(n, 8)
	if !ok {
		return DNCCompileQuote{}, ErrRibbonBudget
	}
	rows, err := dncSize(287, dncProduct(n, 6), dncProduct(tracks, 4))
	if err != nil {
		return DNCCompileQuote{}, err
	}
	extra, err := dncSize(uint64(unsafe.Sizeof(DNCDefinition{})), dncProduct(n, uint64(unsafe.Sizeof(dncLightDefinition{}))+4), dncProduct(rows, uint64(unsafe.Sizeof(dncAllocation{}))))
	if err != nil {
		return DNCCompileQuote{}, err
	}
	retained, err := dncSize(source.TypedDefinitionsUpper, extra)
	if err != nil {
		return DNCCompileQuote{}, err
	}
	workspace, err := dncSize(source.WorkspacePeakUpper, extra, dncProduct(rows, 64), 4096)
	if err != nil {
		return DNCCompileQuote{}, err
	}
	work, err := dncSize(source.WorkStepsUpper, rows, dncProduct(n, 8))
	if err != nil || work > maxWorkSteps {
		return DNCCompileQuote{}, ErrRibbonBudget
	}
	return DNCCompileQuote{workspace, retained, work}, nil
}
func dncProduct(a, b uint64) uint64 {
	v, ok := ribMul(a, b)
	if !ok {
		return math.MaxUint64
	}
	return v
}
func dncSize(parts ...uint64) (uint64, error) {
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
	if err = d.finishAccounting(); err != nil {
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
func (d *DNCDefinition) Quote() (DNCQuote, error) {
	if d == nil {
		return DNCQuote{}, ErrClassicUnsupported
	}
	return d.quote, nil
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

// 冷目录只枚举本定义真正拥有的typed分配，不反射或回走解析源。
func (d *DNCDefinition) finishAccounting() error {
	seen := map[any]bool{}
	rows := []dncAllocation{}
	add := func(id any, n uint64) error {
		if id == nil || n == 0 || seen[id] {
			return nil
		}
		seen[id] = true
		rows = append(rows, dncAllocation{id, n})
		return nil
	}
	_ = add(d, uint64(unsafe.Sizeof(*d)))
	dncVisitSlice(d.sequences, add)
	dncVisitSlice(d.globals, add)
	dncVisitSlice(d.lights, add)
	for _, sequence := range d.sequences {
		if sequence.Name != "" {
			_ = add(unsafe.StringData(sequence.Name), uint64(len(sequence.Name)))
		}
	}
	n := d.nodes
	_ = add(n, uint64(unsafe.Sizeof(*n)))
	dncVisitSlice(n.nodes, add)
	dncVisitSlice(n.order, add)
	dncVisitSlice(n.needed, add)
	dncVisitSlice(n.bindings, add)
	track := func(t *classicTrack) {
		if t == nil {
			return
		}
		_ = add(t, uint64(unsafe.Sizeof(*t)))
		dncVisitSlice(t.keys, add)
		dncVisitSlice(t.windows, add)
	}
	for _, node := range n.nodes {
		track(node.trs.translation)
		track(node.trs.rotation)
		track(node.trs.scaling)
	}
	for _, light := range d.lights {
		for _, t := range light.tracks {
			track(t)
		}
	}
	d.allocations = make([]dncAllocation, len(rows)+1)
	copy(d.allocations, rows)
	d.allocations[len(rows)] = dncAllocation{unsafe.SliceData(d.allocations), uint64(cap(d.allocations)) * uint64(unsafe.Sizeof(dncAllocation{}))}
	var err error
	for _, row := range d.allocations {
		d.info.RetainedBytes, err = dncSize(d.info.RetainedBytes, row.bytes)
		if err != nil {
			return err
		}
	}
	nq, err := n.Quote()
	if err != nil {
		return err
	}
	state, err := dncSize(uint64(unsafe.Sizeof(DNCState{})), uint64(len(d.sequences))*uint64(unsafe.Sizeof(dncClockSlot{})), nq.StateBytes, uint64(len(d.lights))*(uint64(unsafe.Sizeof(nodeHint{}))+uint64(unsafe.Sizeof(dncLightState{}))))
	if err != nil {
		return err
	}
	snapshot, err := dncSize(uint64(unsafe.Sizeof(DNCSnapshot{}))+uint64(unsafe.Sizeof(dncSnapshotBody{})), uint64(len(d.lights))*(uint64(unsafe.Sizeof(DNCRecord{}))+uint64(unsafe.Sizeof(DNCDirectional{}))))
	if err != nil {
		return err
	}
	peak, err := dncSize(state, snapshot, nq.ResultBytes, nq.WorkspacePeakUpper, 4096)
	if err != nil {
		return err
	}
	work := nq.WorkStepsUpper
	for _, light := range d.lights {
		for _, t := range light.tracks {
			if t != nil {
				work, err = dncSize(work, uint64(t.compiledCount)*8+32)
				if err != nil {
					return err
				}
			}
		}
	}
	d.quote = DNCQuote{NewStateBytes: state, SnapshotBytes: snapshot, PreparePeakBytes: peak, CloneBytes: state, ReframeBytes: uint64(unsafe.Sizeof(DNCSnapshot{})), LightingCopyBytes: uint64(len(d.lights)) * uint64(unsafe.Sizeof(DNCDirectional{})), WorkStepsUpper: work}
	return nil
}
func dncVisitSlice[T any](slice []T, visit func(any, uint64) error) error {
	if cap(slice) == 0 {
		return nil
	}
	var value T
	return visit(unsafe.SliceData(slice), uint64(cap(slice))*uint64(unsafe.Sizeof(value)))
}
func VisitDNCAllocations(roots []DNCBudgetRoot, visit func(identity any, bytes uint64) error) error {
	seen := map[any]uint64{}
	add := func(id any, n uint64) error {
		if id == nil || n == 0 {
			return nil
		}
		if old, ok := seen[id]; ok {
			if old != n {
				return fmt.Errorf("DNC同分配身份尺寸漂移")
			}
			return nil
		}
		seen[id] = n
		return visit(id, n)
	}
	for _, root := range roots {
		if d := root.Definition; d != nil {
			for _, row := range d.allocations {
				if err := add(row.identity, row.bytes); err != nil {
					return err
				}
			}
		}
		if s := root.State; s != nil {
			if err := add(s, uint64(unsafe.Sizeof(*s))); err != nil {
				return err
			}
			if err := dncVisitSlice(s.clock, add); err != nil {
				return err
			}
			if err := dncVisitSlice(s.lightNodes, add); err != nil {
				return err
			}
			if err := dncVisitSlice(s.lights, add); err != nil {
				return err
			}
			if err := VisitNodePoseAllocations([]NodePoseBudgetRoot{{State: s.nodes}}, add); err != nil {
				return err
			}
		}
		if s := root.Snapshot; s != nil {
			if err := add(s, uint64(unsafe.Sizeof(*s))); err != nil {
				return err
			}
			if s.body == nil {
				continue
			}
			if err := add(s.body, uint64(unsafe.Sizeof(*s.body))); err != nil {
				return err
			}
			if err := dncVisitSlice(s.body.records, add); err != nil {
				return err
			}
			if err := dncVisitSlice(s.body.lighting.Directional, add); err != nil {
				return err
			}
		}
	}
	return nil
}

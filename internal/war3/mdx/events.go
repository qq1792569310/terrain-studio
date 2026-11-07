package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"reflect"
)

const EventCompilerABI uint32 = 1

// EventKind按原765130分派：*(DWORD*)name&0xFFFFFF，只看前三字节且区分大小写，第4字节跳过。
type EventKind uint8

const (
	EventUnsupported EventKind = iota
	// "SPL"=5001299→6F7646D0(...,0)；"FPT"=5525574→6F7646D0(...,1)。
	EventSplat
	EventFootprint
	// "UBR"=5390933→6F764AC0再6F76F800(handle,1)。
	EventUberSplat
	// "SPN"=5132371→6F76C710。
	EventSpawn
	// "SND"=4476499→6F33B210，属声音，不在渲染消费者内。
	EventSound
)

func (k EventKind) Visual() bool { return k >= EventSplat && k <= EventSpawn }

func (k EventKind) String() string {
	return [...]string{"other", "SPL", "FPT", "UBR", "SPN", "SND"}[k]
}

// ClassifyEventName取原分派类别与name[4:]资源ID（原Storm strncmp精确匹配，不折叠大小写）。
func ClassifyEventName(name string) (EventKind, string) {
	if len(name) < 3 {
		return EventUnsupported, ""
	}
	id := ""
	if len(name) > 4 {
		id = name[4:]
	}
	switch name[:3] {
	case "SPL":
		return EventSplat, id
	case "FPT":
		return EventFootprint, id
	case "UBR":
		return EventUberSplat, id
	case "SPN":
		return EventSpawn, id
	case "SND":
		return EventSound, id
	}
	return EventUnsupported, id
}

// EventObjectInfo为一个EVTS源对象；Frames保原KEVT整数毫秒、原序和重复。
type EventObjectInfo struct {
	Ordinal, NodeIndex uint32
	Name, ID           string
	Kind               EventKind
	GlobalSequence     int32
	Frames             []int32
}

type EventDefinitionInfo struct {
	Key, SourceSHA               ClassicDefinitionKey
	CompilerABI                  uint32
	Format                       ClassicFormat
	Target                       ClassicTarget
	EventCount, VisualCount      uint32
	SoundCount, UnsupportedCount uint32
	GlobalCount, KeyCount        uint32
	DefaultSequence              int32
	RetainedBytes                uint64
}

// EventDefinition只持不可变EVTS源；越键游标、子实例与splat池归逻辑owner。
type EventDefinition struct {
	info      EventDefinitionInfo
	events    []EventObjectInfo
	pivots    [][3]float32
	sequences []ClassicSequenceInfo
	globals   []uint32
	nodePose  *NodePoseDefinition
}

func (d *EventDefinition) Info() EventDefinitionInfo {
	if d == nil {
		return EventDefinitionInfo{}
	}
	return d.info
}

func (d *EventDefinition) Events() []EventObjectInfo {
	if d == nil {
		return nil
	}
	out := make([]EventObjectInfo, len(d.events))
	for i, e := range d.events {
		out[i] = e
		out[i].Frames = append([]int32(nil), e.Frames...)
	}
	return out
}

func (d *EventDefinition) Sequences() []ClassicSequenceInfo {
	if d == nil {
		return nil
	}
	return append([]ClassicSequenceInfo(nil), d.sequences...)
}

func (d *EventDefinition) GlobalSequences() []uint32 {
	if d == nil {
		return nil
	}
	return append([]uint32(nil), d.globals...)
}

// EventGlobalClock按已冷校验的源序号返回全局编号与周期；非全局事件周期为0。
func (d *EventDefinition) EventGlobalClock(ordinal uint32) (globalSequence int32, duration uint32) {
	globalSequence = d.events[ordinal].GlobalSequence
	if globalSequence >= 0 {
		duration = d.globals[globalSequence]
	}
	return globalSequence, duration
}

func (d *EventDefinition) NodePoseDefinition() *NodePoseDefinition {
	if d == nil {
		return nil
	}
	return d.nodePose
}

// eventVisualRoots给共同节点needed域：只收可视类，声音／其它类不改无事件源的原key。
func eventVisualRoots(m *Model) ([]uint32, error) {
	var roots []uint32
	for _, e := range m.Events {
		if kind, _ := ClassifyEventName(e.Name); !kind.Visual() {
			continue
		}
		if e.NodeIndex < 0 || e.NodeIndex >= len(m.Nodes) {
			return nil, fmt.Errorf("共同节点计划EVTS源%d越界", e.SourceIndex)
		}
		roots = append(roots, uint32(e.NodeIndex))
	}
	return roots, nil
}
func compileEventModel(m *Model, source ClassicDefinitionKey, options ClassicCompileOptions, shared *gameModelCompileShared) (*EventDefinition, error) {
	d := &EventDefinition{sequences: shared.sequences, globals: shared.globals, nodePose: shared.nodePose}
	d.info = EventDefinitionInfo{SourceSHA: source, CompilerABI: EventCompilerABI, Format: options.Format, Target: options.Target, EventCount: uint32(len(m.Events)), DefaultSequence: shared.defaultSequence}
	h := sha256.New()
	h.Write([]byte("game-event-definition-v1"))
	h.Write(source[:])
	var bits [12]byte
	binary.LittleEndian.PutUint32(bits[:4], EventCompilerABI)
	binary.LittleEndian.PutUint32(bits[4:8], uint32(options.Format))
	binary.LittleEndian.PutUint32(bits[8:], uint32(options.Target))
	h.Write(bits[:])
	h.Write(d.nodePose.info.Key[:])
	put := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	for ordinal, e := range m.Events {
		kind, id := ClassifyEventName(e.Name)
		if e.NodeIndex < 0 || e.NodeIndex >= len(m.Nodes) || kind.Visual() && (!d.nodePose.needed[e.NodeIndex] || e.NodeIndex >= len(m.Pivots)) {
			return nil, fmt.Errorf("EVTS源%d节点未入共同节点根或缺PIVT", ordinal)
		}
		var pivot [3]float32
		if kind.Visual() {
			pivot = m.Pivots[e.NodeIndex]
		}
		d.pivots = append(d.pivots, pivot)
		// 原只编低8位GLBS；越出已编目录的全局引用不能静默改成序列键。
		if e.GlobalSequence < -1 || e.GlobalSequence >= 0 && int(e.GlobalSequence) >= len(d.globals) {
			return nil, fmt.Errorf("EVTS源%d全局序列%d越界", ordinal, e.GlobalSequence)
		}
		out := EventObjectInfo{Ordinal: uint32(ordinal), NodeIndex: uint32(e.NodeIndex), Name: e.Name, ID: id, Kind: kind, GlobalSequence: e.GlobalSequence, Frames: append([]int32(nil), e.Frames...)}
		switch {
		case kind.Visual():
			d.info.VisualCount++
		case kind == EventSound:
			d.info.SoundCount++
		default:
			d.info.UnsupportedCount++
		}
		if e.GlobalSequence >= 0 {
			d.info.GlobalCount++
		}
		d.info.KeyCount += uint32(len(e.Frames))
		put(uint32(len(e.Name)))
		h.Write([]byte(e.Name))
		put(uint32(e.NodeIndex))
		put(uint32(e.GlobalSequence))
		put(uint32(len(e.Frames)))
		for _, f := range e.Frames {
			put(uint32(f))
		}
		d.events = append(d.events, out)
	}
	copy(d.info.Key[:], h.Sum(nil))
	d.info.RetainedBytes = uint64(sourceAssetRetainedBytes(reflect.ValueOf(d), make(map[sourceAssetVisit]bool)))
	return d, nil
}

// Position＝节点已接纳世界矩阵·PIVT（War3 Z-up，已含实例World），与R80局部灯位置同式；world映射模型空间顶点，平移列不含pivot。
func (d *EventDefinition) Position(pose *NodePoseResult, ordinal uint32) ([3]float32, error) {
	if d == nil || pose == nil || pose.definition == nil || uint64(ordinal) >= uint64(len(d.events)) || !d.events[ordinal].Kind.Visual() {
		return [3]float32{}, fmt.Errorf("EVTS缺已发布共同pose或源序越界")
	}
	if err := validateNodePose(pose, d.nodePose, ClassicNodeGameArithmetic, pose.info.Time, pose.info.InstanceWorld, pose.info.Camera); err != nil {
		return [3]float32{}, fmt.Errorf("EVTS共同pose：%w", err)
	}
	if pose.definition.info.Key != d.nodePose.info.Key {
		return [3]float32{}, fmt.Errorf("EVTS共同pose根不符")
	}
	world, err := pose.NodeWorld(d.events[ordinal].NodeIndex)
	if err != nil {
		return [3]float32{}, fmt.Errorf("EVTS源%d：%w", ordinal, err)
	}
	p := d.pivots[ordinal]
	var out [3]float32
	for a := range out {
		out[a] = float32(float64(world[a])*float64(p[0]) + float64(world[3+a])*float64(p[1]) + float64(world[6+a])*float64(p[2]) + float64(world[9+a]))
	}
	return out, nil
}

// EventWindow是一实例本帧在KEVT时间域内走过的区间；值相对域起点（序列Start或GLBS 0），循环已展开。
// Inclusive只用于新锚点首帧：锚点帧上的键也触发；其后均为(From,To]。
type EventWindow struct {
	Start     int32
	Span      int64
	From, To  int64
	Looping   bool
	Inclusive bool
}

// eventCrossed判一个相对键rel是否落在窗口内；每帧每键至多一次（V3政策：跨多圈不重复补发）。
func eventCrossed(w EventWindow, rel int64) bool {
	if rel < 0 || rel > w.Span || w.To < w.From {
		return false
	}
	if !w.Looping || w.Span == 0 {
		from, to := min(w.From, w.Span), min(w.To, w.Span)
		return rel > from && rel <= to || w.Inclusive && rel == from
	}
	if w.Inclusive && (rel-w.From)%w.Span == 0 {
		return true
	}
	if w.To-w.From >= w.Span {
		return true
	}
	// 取严格大于From的最小同余位置；End与Start同处循环接缝，End键在接缝取一次。
	next := w.From + ((rel-w.From)%w.Span+w.Span)%w.Span
	if next == w.From {
		next += w.Span
	}
	return next <= w.To
}

// Crossed返回该源对象本窗口触发的键数（重复键各算一次）；窗口域由调用者按GlobalSequence选择。
func (d *EventDefinition) Crossed(ordinal uint32, w EventWindow) uint32 {
	if d == nil || uint64(ordinal) >= uint64(len(d.events)) {
		return 0
	}
	var n uint32
	for _, frame := range d.events[ordinal].Frames {
		if eventCrossed(w, int64(frame)-int64(w.Start)) {
			n++
		}
	}
	return n
}

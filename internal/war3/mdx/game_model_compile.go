package mdx

import (
	"fmt"
	"strings"
)

// GameModelDefinitions固定持有同一源的各消费者及唯一共同节点根；Lights只在源含LITE时存在。
type GameModelDefinitions struct {
	HasRootExtent bool
	RootExtent    ModelExtent
	Classic       *ClassicDefinition
	PRE2          *PRE2Definition
	Ribbon        *RibbonDefinition
	Attachments   *AttachmentDefinition
	Lights        *LocalLightDefinition
	PREM          *PREMDefinition
	Events        *EventDefinition
	NodePose      *NodePoseDefinition
}

// 仅在一次完整解析内借用；不向调用者暴露可写Model或另建冷缓存。
type gameModelCompileShared struct {
	handle                 bool
	sequences              []ClassicSequenceInfo
	globals, sourceGlobals []uint32
	defaultSequence        int32
	nodePose               *NodePoseDefinition
}

// CompileGameModelNativeKRTX8沿原预扫预算门，一次完整解析后编译实际存在的消费者。
func CompileGameModelNativeKRTX8(source []byte, options ClassicCompileOptions, budget RibbonCompileBudget) (GameModelDefinitions, error) {
	var out GameModelDefinitions
	q, err := QuoteGameNativeKRTX8Compile(source, options, budget.MaxWorkSteps)
	if err != nil {
		return out, err
	}
	if budget.MaxRetainedBytes == 0 || budget.MaxWorkspaceBytes == 0 || q.RetainedUpper > budget.MaxRetainedBytes || q.WorkspacePeakUpper > budget.MaxWorkspaceBytes {
		return out, ErrRibbonBudget
	}
	owned := append([]byte(nil), source...)
	var m *Model
	switch options.Format {
	case ClassicBinaryMDX:
		m, err = parseModelWithWire(owned, false, true)
	case ClassicTextMDL:
		m, err = ParseMDLSource(owned)
	default:
		return out, fmt.Errorf("Game聚合源格式无效")
	}
	if err != nil {
		return out, err
	}
	if err = m.gameSourceVersionError(options.Format); err != nil {
		return out, err
	}
	// 缓存下来的结构错误须先消费，不能以没有成功发布的记录当作缺段；源法线修复只记入Classic Info。
	for _, sourceErr := range []error{m.skinError, m.textureAnimationError} {
		if sourceErr != nil {
			return out, sourceErr
		}
	}
	handle, err := NativeAnimationHandleRetained(m)
	if err != nil {
		return out, err
	}
	hasConsumer := len(m.Geosets)+len(m.ParticleEmitters2)+len(m.RibbonEmitters)+len(m.Attachments)+len(m.ParticleEmitters)+len(m.Lights) != 0
	if !hasConsumer {
		for _, event := range m.Events {
			if kind, _ := ClassifyEventName(event.Name); kind.Visual() {
				hasConsumer = true
				break
			}
		}
	}
	if !hasConsumer {
		return out, ErrNoGeometry
	}
	shared := &gameModelCompileShared{handle: handle, defaultSequence: -1}
	shared.sourceGlobals = append([]uint32(nil), m.GlobalSequences...)
	shared.globals = append([]uint32(nil), m.GlobalSequences[:len(m.GlobalSequences)&255]...)
	compiled := len(m.Sequences) & 255
	for i, seq := range m.Sequences {
		s := ClassicSequenceInfo{Index: uint32(i), Name: seq.Name, Start: int32(seq.Start), End: int32(seq.End), Flags: seq.Flags, Rarity: seq.Rarity, Compiled: i < compiled}
		if s.End < s.Start {
			return out, fmt.Errorf("SEQS %d区间倒置", i)
		}
		if seq.Extent != nil {
			s.HasExtent, s.Extent = true, *seq.Extent
		}
		shared.sequences = append(shared.sequences, s)
		if s.Compiled && shared.defaultSequence < 0 {
			shared.defaultSequence = int32(i)
		}
	}
	for _, seq := range shared.sequences {
		if seq.Compiled && strings.EqualFold(strings.TrimSpace(seq.Name), "Stand") {
			shared.defaultSequence = int32(seq.Index)
			break
		}
	}
	shared.nodePose, err = compileGameNodePoseDefinition(m, q.SourceSHA, options, shared.sequences, shared.globals, nil, handle, true)
	if err != nil {
		return out, err
	}
	if len(m.Geosets) != 0 {
		out.Classic, err = compileClassicModelPrepared(m, q.SourceSHA, uint64(len(owned)), options, true, ClassicMaterialGameD3D9, ClassicScalarGame, ClassicNodeGameArithmetic, shared)
		if err != nil {
			return GameModelDefinitions{}, err
		}
	}
	if len(m.ParticleEmitters2) != 0 {
		out.PRE2, err = compilePRE2Model(m, q.SourceSHA, uint64(len(owned)), options, true, shared)
		if err != nil {
			return GameModelDefinitions{}, err
		}
	}
	if len(m.RibbonEmitters) != 0 {
		out.Ribbon, err = compileRibbonModel(m, q, options, budget, true, shared)
		if err != nil {
			return GameModelDefinitions{}, err
		}
	}
	if len(m.Attachments) != 0 {
		out.Attachments, err = compileAttachmentModel(m, q.SourceSHA, uint64(len(owned)), options, shared)
		if err != nil {
			return GameModelDefinitions{}, err
		}
	}
	if len(m.Lights) != 0 {
		out.Lights, err = compileLocalLightModel(m, q.SourceSHA, options, shared)
		if err != nil {
			return GameModelDefinitions{}, err
		}
	}
	if len(m.ParticleEmitters) != 0 {
		out.PREM, err = compilePREMModel(m, q.SourceSHA, uint64(len(owned)), options, shared)
		if err != nil {
			return GameModelDefinitions{}, err
		}
	}
	// R84：源含EVTS即编事件定义；只有可视类进共同节点根，声音／其它类只计数。
	if len(m.Events) != 0 {
		out.Events, err = compileEventModel(m, q.SourceSHA, options, shared)
		if err != nil {
			return GameModelDefinitions{}, err
		}
	}
	// 各定义延续inclusive口径，共同根可能被保守计入多次；不称物理唯一内存。
	var retained uint64
	var consumerBytes [7]uint64
	if out.Classic != nil {
		consumerBytes[0] = out.Classic.Info().RetainedBytes
	}
	if out.PRE2 != nil {
		consumerBytes[1] = out.PRE2.Info().RetainedBytes
	}
	if out.Ribbon != nil {
		consumerBytes[2] = out.Ribbon.Info().RetainedBytes
	}
	if out.Attachments != nil {
		consumerBytes[3] = out.Attachments.Info().RetainedBytes
	}
	if out.Lights != nil {
		consumerBytes[4] = out.Lights.Info().RetainedBytes
	}
	if out.PREM != nil {
		consumerBytes[5] = out.PREM.Info().RetainedBytes
	}
	if out.Events != nil {
		consumerBytes[6] = out.Events.Info().RetainedBytes
	}
	for _, bytes := range consumerBytes {
		var ok bool
		retained, ok = ribAdd(retained, bytes)
		if !ok {
			return GameModelDefinitions{}, ErrRibbonBudget
		}
	}
	if retained > q.RetainedUpper || retained > budget.MaxRetainedBytes {
		return GameModelDefinitions{}, ErrRibbonBudget
	}
	out.NodePose = shared.nodePose
	out.RootExtent, out.HasRootExtent = shared.nodePose.RootExtent()
	return out, nil
}

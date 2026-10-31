package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"strings"
)

type pre2EmitterDefinition struct {
	public     PRE2EmitterDefinition
	properties ParticleEmitter2
	tracks     [8]*classicTrack
	disabled   string // 非空即本发射器坏参数停用（不发射、不画），只保源序槽；其余发射器照常。
}

// PRE2DisabledEmitter是冷编译按坏参数停用的发射器及具名原因。
type PRE2DisabledEmitter struct {
	SourceOrdinal uint32
	Reason        string
}

func (d *PRE2Definition) DisabledEmitters() []PRE2DisabledEmitter {
	if d == nil {
		return nil
	}
	var out []PRE2DisabledEmitter
	for _, e := range d.emitters {
		if e.disabled != "" {
			out = append(out, PRE2DisabledEmitter{e.public.SourceOrdinal, e.disabled})
		}
	}
	return out
}

// PRE2Definition独立支持纯效果，不要求制造经典主网格。
type PRE2Definition struct {
	info                   PRE2DefinitionInfo
	emitters               []pre2EmitterDefinition
	textures               []PRE2TextureRequirement
	sequences              []ClassicSequenceInfo
	globals, sourceGlobals []uint32
	plan                   *SkinSamplingPlan
	nodes                  []classicNode
	publicationOrder       []uint32
	nodePose               *NodePoseDefinition
}

func (d *PRE2Definition) Info() PRE2DefinitionInfo {
	if d == nil {
		return PRE2DefinitionInfo{}
	}
	return d.info
}
func (d *PRE2Definition) PRE2Emitters() []PRE2EmitterDefinition {
	if d == nil {
		return nil
	}
	out := make([]PRE2EmitterDefinition, len(d.emitters))
	for i := range out {
		out[i] = d.emitters[i].public
	}
	return out
}
func (d *PRE2Definition) PRE2TextureRequirements() []PRE2TextureRequirement {
	if d == nil {
		return nil
	}
	out := append([]PRE2TextureRequirement(nil), d.textures...)
	for i := range out {
		out[i].ReferencedBy = append([]uint32(nil), out[i].ReferencedBy...)
	}
	return out
}
func (d *PRE2Definition) Sequences() []ClassicSequenceInfo {
	if d == nil {
		return nil
	}
	return append([]ClassicSequenceInfo(nil), d.sequences...)
}
func (d *PRE2Definition) GlobalSequences() []uint32 {
	if d == nil {
		return nil
	}
	return append([]uint32(nil), d.sourceGlobals...)
}

func CompilePRE2(source []byte, options ClassicCompileOptions) (*PRE2Definition, error) {
	return compilePRE2Source(source, options, false)
}

// CompilePRE2Game与旧入口共用全部效果和采样资格，只分Game源版本准入。
func CompilePRE2Game(source []byte, options ClassicCompileOptions) (*PRE2Definition, error) {
	return compilePRE2Source(source, options, true)
}

// CompilePRE2GameNativeKRTX8与Game版本资格共用原生RIBB整数读取策略。
func CompilePRE2GameNativeKRTX8(source []byte, options ClassicCompileOptions) (*PRE2Definition, error) {
	return compilePRE2SourceWire(source, options, true, true)
}

func compilePRE2Source(source []byte, options ClassicCompileOptions, gameSource bool) (*PRE2Definition, error) {
	return compilePRE2SourceWire(source, options, gameSource, false)
}

func compilePRE2SourceWire(source []byte, options ClassicCompileOptions, gameSource, nativeKRTX8 bool) (*PRE2Definition, error) {
	if options.Target != ClassicKKWEEditorD3D8 {
		return nil, p2err("目标不是KKWE经典编辑器")
	}
	owned := append([]byte(nil), source...)
	var m *Model
	var err error
	switch options.Format {
	case ClassicBinaryMDX:
		m, err = parseModelWithWire(owned, false, nativeKRTX8)
	case ClassicTextMDL:
		m, err = ParseMDLSource(owned)
	default:
		return nil, p2err("源格式无效")
	}
	if err != nil {
		return nil, err
	}
	return compilePRE2Model(m, sha256.Sum256(owned), uint64(len(owned)), options, gameSource, nil)
}

func compilePRE2Model(m *Model, source ClassicDefinitionKey, sourceBytes uint64, options ClassicCompileOptions, gameSource bool, shared *gameModelCompileShared) (*PRE2Definition, error) {
	if gameSource {
		if err := m.gameSourceVersionError(options.Format); err != nil {
			return nil, err
		}
	} else if m.Version != 800 {
		return nil, fmt.Errorf("%w：版本%d", ErrPRE2Unsupported, m.Version)
	}
	rig, err := m.BuildParticleRig()
	if err != nil {
		return nil, err
	}
	if m.SequenceRarityError() != nil {
		return nil, m.SequenceRarityError()
	}
	var handle bool
	if shared != nil {
		handle = shared.handle
	} else {
		handle, err = NativeAnimationHandleRetained(m)
		if err != nil {
			return nil, err
		}
	}
	d := &PRE2Definition{}
	sha := source
	h := sha256.New()
	h.Write([]byte("KKWE-PRE2"))
	h.Write(sha[:])
	var keyBits [12]byte
	binary.LittleEndian.PutUint32(keyBits[:4], PRE2CompilerABI)
	binary.LittleEndian.PutUint32(keyBits[4:8], uint32(options.Format))
	binary.LittleEndian.PutUint32(keyBits[8:12], uint32(options.Target))
	h.Write(keyBits[:])
	d.info = PRE2DefinitionInfo{SourceSHA: sha, CompilerABI: PRE2CompilerABI, Format: options.Format, Target: options.Target, SourceVersion: m.SourceVersion, EmitterCount: uint32(len(m.ParticleEmitters2)), SequenceCount: uint32(len(m.Sequences)), CompiledSequenceCount: uint32(len(m.Sequences) & 255), GlobalSequenceCount: uint32(len(m.GlobalSequences)), CompiledGlobalSequenceCount: uint32(len(m.GlobalSequences) & 255), DefaultSequence: -1, HasAnimationHandle: handle, CameraDependent: rig.CameraDependent}
	copy(d.info.Key[:], h.Sum(nil))
	d.info.Dependencies = ClassicDependencies{PRE2: true, PREM: len(m.ParticleEmitters) > 0, RIBB: len(m.RibbonEmitters) > 0, Attachments: len(m.Attachments) > 0, LocalLights: m.HasSceneLights(), Events: m.HasEventObjects(), Sounds: len(m.SoundEmitters) > 0 || len(m.Sounds) > 0}
	if shared != nil {
		d.sourceGlobals, d.globals, d.sequences = shared.sourceGlobals, shared.globals, shared.sequences
		d.info.DefaultSequence = shared.defaultSequence
	} else {
		d.sourceGlobals = append([]uint32(nil), m.GlobalSequences...)
		d.globals = append([]uint32(nil), m.GlobalSequences[:d.info.CompiledGlobalSequenceCount]...)
		for i, seq := range m.Sequences {
			s := ClassicSequenceInfo{Index: uint32(i), Name: seq.Name, Start: int32(seq.Start), End: int32(seq.End), Flags: seq.Flags, Rarity: seq.Rarity, Compiled: uint32(i) < d.info.CompiledSequenceCount}
			if s.End < s.Start {
				return nil, p2err("序列区间倒置")
			}
			if seq.Extent != nil {
				s.HasExtent = true
				s.Extent = *seq.Extent
			}
			d.sequences = append(d.sequences, s)
			if s.Compiled && d.info.DefaultSequence < 0 {
				d.info.DefaultSequence = int32(i)
			}
		}
		for _, s := range d.sequences {
			if s.Compiled && strings.EqualFold(strings.TrimSpace(s.Name), "Stand") {
				d.info.DefaultSequence = int32(s.Index)
				break
			}
		}
	}
	d.plan, err = NewSkinSamplingPlan(rig.Nodes, rig.EmitterGroups, d.sourceGlobals)
	if err != nil {
		return nil, err
	}
	for _, node := range d.plan.nodes {
		d.info.Dependencies.CameraAnchored = d.info.Dependencies.CameraAnchored || node.flags&0x80 != 0
		d.info.Dependencies.Billboard = d.info.Dependencies.Billboard || node.flags&0x78 != 0
		d.info.Dependencies.DontInherit = d.info.Dependencies.DontInherit || node.flags&7 != 0
		entry := classicNode{parent: int32(node.parent), pivot: node.pivot, flags: node.flags}
		entry.trs.translation, err = compileClassicTrack(node.translation, m.Sequences[:d.info.CompiledSequenceCount], d.globals, 3, false)
		if err != nil {
			return nil, err
		}
		entry.trs.rotation, err = compileClassicTrack(node.rotation, m.Sequences[:d.info.CompiledSequenceCount], d.globals, 4, false)
		if err != nil {
			return nil, err
		}
		entry.trs.scaling, err = compileClassicTrack(node.scaling, m.Sequences[:d.info.CompiledSequenceCount], d.globals, 3, false)
		if err != nil {
			return nil, err
		}
		d.nodes = append(d.nodes, entry)
	}
	textureSlots := map[[2]uint32]int{}
	for i, p := range m.ParticleEmitters2 {
		values := []float32{p.Speed, p.Variation, p.Latitude, p.Gravity, p.LifeSpan, p.EmissionRate, p.Width, p.Length, p.TailLength, p.TimeMiddle}
		for _, v := range values {
			if !p2finite(v) {
				return nil, p2err("源发射参数不是有限f32")
			}
		}
		// 原13E0F0把Time直接乘寿命切两段、不钳到[0,1]；越界时后段只是不可达或负跨度，照原式编译。
		// 寿命为负：原不钳，池容量rate×1.15×life经_ftoui3回绕成近2^32，粒子出生即死；行列为0：原19F0C0
		// 求1/0得无穷格宽、UV全为非有限。两者原生都画不出有效粒子，V3只停用该发射器（V3政策，待原生证）。
		var disabled []string
		if p.LifeSpan < 0 {
			disabled = append(disabled, fmt.Sprintf("寿命%g为负", p.LifeSpan))
		}
		if p.Rows == 0 || p.Columns == 0 {
			disabled = append(disabled, fmt.Sprintf("图集行列%d×%d含0", p.Rows, p.Columns))
		}
		stages, e := compilePRE2Stages(p)
		if e != nil {
			return nil, e
		}
		node := rig.Nodes[p.NodeIndex]
		flags := uint32(2)
		head, tail, tailLength := p.HeadOrTail != 1, p.HeadOrTail != 0, p.TailLength
		if p.HeadOrTail > 2 {
			// 原13E0F0对>2不调用19F010，保留基类19CC60默认：flags|6即仅头部、TailLength=1。
			head, tail, tailLength = true, false, 1
		}
		if head {
			flags |= 4
		}
		if tail {
			flags |= 8
		}
		if node.Flags&0x10000 != 0 {
			flags |= 0x10
		}
		if node.Flags&0x80000 != 0 {
			flags |= 0x200
		}
		if node.Flags&0x100000 != 0 {
			flags |= 0x400
		}
		// 原switch只有0..4；>4落default，保留sub_6F0E44A0清零的材质：disable=0、Gx模式0（不透明），照常发射与绘制。
		disable, blend := uint32(0), uint32(0)
		if p.FilterMode <= 4 {
			disable, blend = []uint32{8, 10, 10, 10, 0}[p.FilterMode], []uint32{2, 3, 4, 5, 1}[p.FilterMode]
		}
		if node.Flags&0x8000 != 0 {
			disable |= 1
		}
		if node.Flags&0x40000 != 0 {
			disable |= 2
		}
		entry := pre2EmitterDefinition{properties: p, disabled: strings.Join(disabled, "、"), public: PRE2EmitterDefinition{SourceOrdinal: uint32(i), NodeIndex: uint32(p.NodeIndex), Stages: stages, Material: PRE2Material{disable, blend}, TextureID: p.TextureID, ReplaceableID: p.ReplaceableID, PriorityPlane: p.PriorityPlane, Rows: p.Rows, Columns: p.Columns, Head: head, Tail: tail, TailLength: tailLength, NativeFlags: flags, SourcePivot: node.Pivot}}
		for j, t := range p.tracks() {
			entry.tracks[j], err = compileClassicTrack(t, m.Sequences[:d.info.CompiledSequenceCount], d.globals, 1, false)
			if err != nil {
				return nil, err
			}
		}
		d.emitters = append(d.emitters, entry)
		tid := uint32(p.TextureID)
		textureIdentity := [2]uint32{tid, p.ReplaceableID}
		slot, exists := textureSlots[textureIdentity]
		if !exists {
			slot = len(d.textures)
			textureSlots[textureIdentity] = slot
			d.textures = append(d.textures, PRE2TextureRequirement{TextureID: tid, ReplaceableID: p.ReplaceableID, Source: m.Textures[tid], RawSamplerFlags: m.Textures[tid].Flags})
		}
		d.textures[slot].ReferencedBy = append(d.textures[slot].ReferencedBy, uint32(i))
		d.info.Dependencies.CameraAnchored = d.info.Dependencies.CameraAnchored || node.Flags&0x80 != 0
		d.info.Dependencies.Billboard = d.info.Dependencies.Billboard || node.Flags&0x78 != 0
		d.info.Dependencies.DontInherit = d.info.Dependencies.DontInherit || node.Flags&7 != 0
	}
	// 原4A8AD0：children正序深搜，全部完成后才发布当前node的PRE2。
	children := make([][]int, len(rig.Nodes))
	roots := []int{}
	required := make(map[int]bool, len(d.plan.order))
	for _, index := range d.plan.order {
		required[index] = true
	}
	for i, n := range rig.Nodes {
		if !required[i] {
			continue
		}
		if n.ParentID < 0 {
			roots = append(roots, i)
		} else {
			children[n.ParentID] = append(children[n.ParentID], i)
		}
	}
	byNode := make(map[int]uint32, len(d.emitters))
	for i, e := range d.emitters {
		byNode[e.properties.NodeIndex] = uint32(i)
	}
	type visit struct {
		index int
		exit  bool
	}
	stack := []visit{}
	for r := len(roots) - 1; r >= 0; r-- {
		stack = append(stack, visit{index: roots[r]})
	}
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if v.exit {
			if ord, ok := byNode[v.index]; ok {
				d.publicationOrder = append(d.publicationOrder, ord)
			}
			continue
		}
		stack = append(stack, visit{index: v.index, exit: true})
		for i := len(children[v.index]) - 1; i >= 0; i-- {
			stack = append(stack, visit{index: children[v.index][i]})
		}
	}
	if len(d.publicationOrder) != len(d.emitters) {
		return nil, p2err("源PRE2节点未完整到达发布树")
	}
	if shared != nil {
		d.nodePose = shared.nodePose
	} else if gameSource {
		d.nodePose, err = compileGameNodePoseDefinition(m, sha, options, d.sequences, d.globals, nil, handle)
	} else {
		d.nodePose, err = compileNodePoseDefinition(m, sha, options, d.sequences, d.globals, nil, handle)
	}
	if err != nil {
		return nil, err
	}
	d.info.RetainedBytes = sourceBytes + uint64(sourceAssetRetainedBytes(reflect.ValueOf(d), make(map[sourceAssetVisit]bool)))
	if d.info.RetainedBytes > math.MaxInt64 {
		return nil, p2err("定义保留字节超出表示")
	}
	return d, nil
}

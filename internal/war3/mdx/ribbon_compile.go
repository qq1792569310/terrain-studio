package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"strings"
	"unsafe"
)

// 预扫不创建token／节点数组；所有parser分配的count仍须受原encoded跨度约束。
func QuoteRibbonCompile(source []byte, options ClassicCompileOptions, maxWorkSteps uint64) (RibbonCompileQuote, error) {
	return quoteRibbonCompile(source, options, maxWorkSteps, false, false)
}

// QuoteGameNativeKRTX8Compile按Game原生RIBB整数布局预扫，文本仍保内部桥。
func QuoteGameNativeKRTX8Compile(source []byte, options ClassicCompileOptions, maxWorkSteps uint64) (RibbonCompileQuote, error) {
	return quoteRibbonCompile(source, options, maxWorkSteps, false, true)
}

// QuoteGameShoreCompile只扩已证原生失败分类，不扩大源版本或实际消费者资格。
func QuoteGameShoreCompile(source []byte, options ClassicCompileOptions, maxWorkSteps uint64) (RibbonCompileQuote, error) {
	return quoteRibbonCompile(source, options, maxWorkSteps, true, true)
}

func quoteRibbonCompile(source []byte, options ClassicCompileOptions, maxWorkSteps uint64, classifyNative, nativeKRTX8 bool) (RibbonCompileQuote, error) {
	q := RibbonCompileQuote{SourceSHA: sha256.Sum256(source), SourceBytes: uint64(len(source))}
	if options.Target != ClassicKKWEEditorD3D8 || len(source) == 0 {
		return q, riberr("源或执行域无效")
	}
	n := uint64(len(source))
	work, ok := ribMul(n, 8)
	if !ok || maxWorkSteps == 0 || work > maxWorkSteps {
		return q, ErrRibbonBudget
	}
	if classifyNative && options.Format != ClassicBinaryMDX {
		return q, riberr("Game岸浪报价只接受二进制格式")
	}
	counts := ribbonCompileCounts{nativeKRTX8: nativeKRTX8 && options.Format == ClassicBinaryMDX}
	switch options.Format {
	case ClassicBinaryMDX:
		if len(source) < 4 || string(source[:4]) != "MDLX" {
			err := riberr("MDX头无效")
			if classifyNative && len(source) >= 4 {
				err = nativeBinaryRejectedError{err}
			}
			return q, err
		}
		var version uint32
		seenVersion, lightBeforeVersion := false, false
		for p := 4; p < len(source); {
			if len(source)-p < 8 {
				err := riberr("chunk头截断")
				if classifyNative {
					err = nativeBinaryRejectedError{err}
				}
				return q, err
			}
			sz := uint64(binary.LittleEndian.Uint32(source[p+4:]))
			if sz > uint64(len(source)-p-8) {
				err := riberr("chunk跨度越界")
				if classifyNative {
					err = nativeBinaryRejectedError{err}
				}
				return q, err
			}
			tag, body := string(source[p:p+4]), source[p+8:p+8+int(sz)]
			if classifyNative {
				if err := nativeFixedBinarySectionError(tag, sz); err != nil {
					return q, nativeBinaryRejectedError{err}
				}
			}
			if tag == "VERS" {
				if sz != 4 {
					err := riberr("VERS长度不是4")
					if classifyNative && sz != 0 {
						err = nativeBinaryRejectedError{err}
					}
					return q, err
				}
				version = binary.LittleEndian.Uint32(body)
				seenVersion = true
			}
			lightFixed := 44
			if seenVersion && version < 700 {
				lightFixed = 28
			}
			if tag == "LITE" && sz > 0 && !seenVersion {
				lightBeforeVersion = true
			}
			if err := counts.chunk(tag, body, lightFixed); err != nil {
				if classifyNative && tag == "SEQS" && sz != 0 {
					return q, nativeBinaryRejectedError{err}
				}
				return q, err
			}
			p += 8 + int(sz)
		}
		q.GameVersionAdmissible = seenVersion && !lightBeforeVersion
	case ClassicTextMDL:
		if err := counts.text(source); err != nil {
			return q, err
		}
		q.GameVersionAdmissible = true
	default:
		return q, riberr("源格式无效")
	}
	q.NativeKRTX8Layout = counts.nativeKRTX8Layout
	// 数组只由已扫描正文数量报价；局部窗口按真实SEQS低8数量覆盖三typed并存。
	seq := counts.sequences & 255
	sum := func(parts ...uint64) (uint64, error) {
		v := uint64(0)
		for _, x := range parts {
			var good bool
			v, good = ribAdd(v, x)
			if !good {
				return 0, ErrRibbonBudget
			}
		}
		return v, nil
	}
	mul := func(a, b uint64) uint64 {
		v, good := ribMul(a, b)
		if !good {
			return math.MaxUint64
		}
		return v
	}
	// Game源中心的16B私有值按含页取整的GEOS组件延展一倍源长，只作逻辑owned上界。
	parse, err := sum(mul(n, 7), mul(counts.tokens, 80), mul(counts.keys, 72), mul(counts.tracks, 96), mul(counts.nodes, 256), mul(counts.layers, 128), 65536)
	if err != nil {
		return q, err
	}
	emitterLayers := mul(counts.emitters, counts.layers)
	retained, err := sum(mul(n, 8), mul(counts.tokens, 48), mul(counts.keys, 256), mul(counts.tracks, seq*64+160), mul(counts.nodes, 640), mul(counts.layers, 256), mul(emitterLayers, 256), mul(counts.emitters, 1024), uint64(unsafe.Sizeof(NodePoseDefinition{}))*3, 65536)
	if err != nil {
		return q, err
	}
	if counts.attachments != 0 {
		// 只增实际ATCH定义：源槽／KATV／metadata及其inclusive共同根，不改无附件报价。
		attachment, e := sum(uint64(unsafe.Sizeof(AttachmentDefinition{})), mul(counts.attachments, uint64(unsafe.Sizeof(attachmentSlotDefinition{}))+260), mul(counts.attachmentKeys, uint64(unsafe.Sizeof(TrackKey{}))), mul(counts.attachmentTracks, uint64(unsafe.Sizeof(classicTrack{}))+seq*uint64(unsafe.Sizeof(TrackWindow{}))), mul(counts.sequences, uint64(unsafe.Sizeof(ClassicSequenceInfo{}))), n,
			uint64(unsafe.Sizeof(NodePoseDefinition{})), mul(counts.nodes, uint64(unsafe.Sizeof(classicNode{}))+uint64(unsafe.Sizeof(nodeHintBinding{}))+9), mul(counts.keys, uint64(unsafe.Sizeof(TrackKey{}))), mul(counts.tracks, uint64(unsafe.Sizeof(classicTrack{}))+seq*uint64(unsafe.Sizeof(TrackWindow{}))), mul(counts.sequences, uint64(unsafe.Sizeof(ClassicSequenceInfo{}))), n)
		if e != nil {
			return q, e
		}
		retained, err = sum(retained, attachment)
		if err != nil {
			return q, err
		}
	}
	if counts.prems != 0 {
		// 只增实际PREM定义：源槽／七轨／路径／metadata及inclusive共同根，不改无PREM报价。
		prem, e := sum(uint64(unsafe.Sizeof(PREMDefinition{})), mul(counts.prems, uint64(unsafe.Sizeof(premEmitterDefinition{}))+260), mul(counts.premKeys, uint64(unsafe.Sizeof(TrackKey{}))), mul(counts.premTracks, uint64(unsafe.Sizeof(classicTrack{}))+seq*uint64(unsafe.Sizeof(TrackWindow{}))), mul(counts.sequences, uint64(unsafe.Sizeof(ClassicSequenceInfo{}))), n,
			uint64(unsafe.Sizeof(NodePoseDefinition{})), mul(counts.nodes, uint64(unsafe.Sizeof(classicNode{}))+uint64(unsafe.Sizeof(nodeHintBinding{}))+9), mul(counts.keys, uint64(unsafe.Sizeof(TrackKey{}))), mul(counts.tracks, uint64(unsafe.Sizeof(classicTrack{}))+seq*uint64(unsafe.Sizeof(TrackWindow{}))), mul(counts.sequences, uint64(unsafe.Sizeof(ClassicSequenceInfo{}))), n)
		if e != nil {
			return q, e
		}
		retained, err = sum(retained, prem)
		if err != nil {
			return q, err
		}
	}
	if counts.events != 0 {
		// 只增实际EVTS定义：源对象／名字／帧及inclusive共同根，不改无事件报价。
		event, e := sum(uint64(unsafe.Sizeof(EventDefinition{})), mul(counts.events, uint64(unsafe.Sizeof(EventObjectInfo{}))+2*260), mul(counts.eventKeys, 4), mul(counts.sequences, uint64(unsafe.Sizeof(ClassicSequenceInfo{}))), n,
			uint64(unsafe.Sizeof(NodePoseDefinition{})), mul(counts.nodes, uint64(unsafe.Sizeof(classicNode{}))+uint64(unsafe.Sizeof(nodeHintBinding{}))+9), mul(counts.keys, uint64(unsafe.Sizeof(TrackKey{}))), mul(counts.tracks, uint64(unsafe.Sizeof(classicTrack{}))+seq*uint64(unsafe.Sizeof(TrackWindow{}))), mul(counts.sequences, uint64(unsafe.Sizeof(ClassicSequenceInfo{}))), n)
		if e != nil {
			return q, e
		}
		retained, err = sum(retained, event)
		if err != nil {
			return q, err
		}
	}
	q.ParseWorkspaceUpper = parse
	q.TypedDefinitionsUpper = retained
	q.RetainedUpper = retained
	q.WorkspacePeakUpper, err = sum(parse, retained, retained)
	if err != nil {
		return q, err
	}
	var keyWork uint64
	if q.NativeKRTX8Layout {
		keyWork = 57
	}
	q.WorkStepsUpper, err = sum(work, mul(counts.tokens, 32), mul(counts.tracks, (seq+1)*2), mul(counts.keys, 4), mul(counts.nodes, 8), keyWork, mul(counts.attachments, 8), mul(counts.attachmentKeys, 4), mul(counts.attachmentTracks, (seq+1)*2), mul(counts.prems, 8), mul(counts.premKeys, 4), mul(counts.premTracks, (seq+1)*2))
	if err != nil || q.WorkStepsUpper > maxWorkSteps {
		return q, ErrRibbonBudget
	}
	q.SourceNodeUpper = counts.nodes
	q.EmitterUpper = counts.emitters
	q.TrackKeyUpper = counts.keys
	q.LayerUpper = max(counts.layers, emitterLayers)
	// 冷编译不创建环；这里给合法typed容量的保守上界，真实环信用由QuoteNew独立报价。
	q.CapacityUpper, ok = ribMul(counts.emitters, math.MaxInt32/2)
	if !ok {
		return q, ErrRibbonBudget
	}
	return q, nil
}

// 仅检查work15已证的非零固定块长度；不复制节点、轨道或消费者解析。
func nativeFixedBinarySectionError(tag string, size uint64) error {
	if size == 0 {
		return nil
	}
	switch tag {
	case "MODL":
		if size != 372 {
			return riberr("MODL长度不是372")
		}
	case "GLBS":
		if size%4 != 0 {
			return riberr("GLBS长度不是4的整数倍")
		}
	case "TEXS":
		if size%268 != 0 {
			return riberr("TEXS长度不是268的整数倍")
		}
	case "SNDS":
		if size%272 != 0 {
			return riberr("SNDS长度不是272的整数倍")
		}
	case "PIVT":
		if size%12 != 0 {
			return riberr("PIVT长度不是12的整数倍")
		}
	}
	return nil
}

func CompileRibbon(source []byte, options ClassicCompileOptions, budget RibbonCompileBudget) (*RibbonDefinition, error) {
	return compileRibbonSource(source, options, budget, false)
}

// CompileRibbonGame保原预算、共同节点和实际发布资格，独立扩大Game源准入。
func CompileRibbonGame(source []byte, options ClassicCompileOptions, budget RibbonCompileBudget) (*RibbonDefinition, error) {
	return compileRibbonSource(source, options, budget, true)
}

// CompileRibbonGameNativeKRTX8以同一原生策略报价和编译Game RIBB。
func CompileRibbonGameNativeKRTX8(source []byte, options ClassicCompileOptions, budget RibbonCompileBudget) (*RibbonDefinition, error) {
	return compileRibbonSourceWire(source, options, budget, true, true)
}

func compileRibbonSource(source []byte, options ClassicCompileOptions, budget RibbonCompileBudget, gameSource bool) (*RibbonDefinition, error) {
	return compileRibbonSourceWire(source, options, budget, gameSource, false)
}

func compileRibbonSourceWire(source []byte, options ClassicCompileOptions, budget RibbonCompileBudget, gameSource, nativeKRTX8 bool) (*RibbonDefinition, error) {
	q, err := quoteRibbonCompile(source, options, budget.MaxWorkSteps, false, nativeKRTX8)
	if err != nil {
		return nil, err
	}
	if budget.MaxRetainedBytes == 0 || budget.MaxWorkspaceBytes == 0 || q.RetainedUpper > budget.MaxRetainedBytes || q.WorkspacePeakUpper > budget.MaxWorkspaceBytes {
		return nil, ErrRibbonBudget
	}
	var m *Model
	if options.Format == ClassicBinaryMDX {
		m, err = parseModelWithWire(source, false, nativeKRTX8)
	} else {
		m, err = ParseMDLSource(source)
	}
	if err != nil {
		return nil, err
	}
	return compileRibbonModel(m, q, options, budget, gameSource, nil)
}

func compileRibbonModel(m *Model, q RibbonCompileQuote, options ClassicCompileOptions, budget RibbonCompileBudget, gameSource bool, shared *gameModelCompileShared) (*RibbonDefinition, error) {
	var err error
	if gameSource {
		if err := m.gameSourceVersionError(options.Format); err != nil {
			return nil, err
		}
	} else if m.Version != 800 {
		return nil, fmt.Errorf("%w：版本%d", ErrRibbonUnsupported, m.Version)
	}
	if err = m.LegacyEffectError("RIBB"); err != nil {
		return nil, err
	}
	if len(m.RibbonEmitters) == 0 {
		return nil, riberr("源没有RIBB")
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
	if _, err = m.BuildLegacyEffectRig("RIBB"); err != nil {
		return nil, err
	}
	if err = m.SequenceRarityError(); err != nil {
		return nil, err
	}
	d := &RibbonDefinition{}
	d.info = RibbonDefinitionInfo{SourceSHA: q.SourceSHA, CompilerABI: RibbonCompilerABI, Format: options.Format, Target: options.Target, SourceVersion: m.SourceVersion, EmitterCount: uint32(len(m.RibbonEmitters)), MaterialCount: uint32(len(m.Materials)), SourceNodeCount: uint32(len(m.SourceNodes)), VisualNodeCount: uint32(len(m.Nodes)), SequenceCount: uint32(len(m.Sequences)), CompiledSequenceCount: uint32(len(m.Sequences) & 255), GlobalSequenceCount: uint32(len(m.GlobalSequences)), CompiledGlobalSequenceCount: uint32(len(m.GlobalSequences) & 255), DefaultSequence: -1, HasAnimationHandle: handle, FullControllerMode: handle}
	d.info.Dependencies = ClassicDependencies{RIBB: true, PRE2: len(m.ParticleEmitters2) > 0, PREM: len(m.ParticleEmitters) > 0, Attachments: len(m.Attachments) > 0, LocalLights: m.HasSceneLights(), Events: m.HasEventObjects(), Sounds: len(m.Sounds) > 0 || len(m.SoundEmitters) > 0}
	h := sha256.New()
	h.Write([]byte("KKWE-RIBB-1"))
	h.Write(q.SourceSHA[:])
	h.Write([]byte{byte(options.Format), byte(options.Target)})
	copy(d.info.Key[:], h.Sum(nil))
	if q.NativeKRTX8Layout {
		var wireKey [57]byte
		copy(wireKey[:], "game-ribb-krtx8-wire-v1")
		wireKey[24] = 1
		copy(wireKey[25:], d.info.Key[:])
		d.info.Key = sha256.Sum256(wireKey[:])
	}
	if shared != nil {
		d.sourceGlobals, d.globals, d.sequences = shared.sourceGlobals, shared.globals, shared.sequences
		d.info.DefaultSequence = shared.defaultSequence
	} else {
		d.sourceGlobals = append([]uint32(nil), m.GlobalSequences...)
		d.globals = append([]uint32(nil), m.GlobalSequences[:d.info.CompiledGlobalSequenceCount]...)
		for i, s := range m.Sequences {
			v := ClassicSequenceInfo{Index: uint32(i), Name: s.Name, Start: int32(s.Start), End: int32(s.End), Flags: s.Flags, Rarity: s.Rarity, Compiled: uint32(i) < d.info.CompiledSequenceCount}
			if v.End < v.Start {
				return nil, riberr("SEQS倒置")
			}
			if s.Extent != nil {
				v.HasExtent = true
				v.Extent = *s.Extent
			}
			d.sequences = append(d.sequences, v)
			if v.Compiled && d.info.DefaultSequence < 0 {
				d.info.DefaultSequence = int32(i)
			}
		}
		for _, v := range d.sequences {
			if v.Compiled && strings.EqualFold(strings.TrimSpace(v.Name), "Stand") {
				d.info.DefaultSequence = int32(v.Index)
				break
			}
		}
	}
	ct := func(t *Track, dim int, integer bool) (*classicTrack, error) {
		return compileClassicTrack(t, m.Sequences[:d.info.CompiledSequenceCount], d.globals, dim, integer)
	}
	d.nodes = make([]classicNode, len(m.Nodes))
	d.ribbonByNode = make([]int32, len(m.Nodes))
	d.pre2ByNode = make([]int32, len(m.Nodes))
	for i, n := range m.Nodes {
		if i >= len(m.Pivots) || n.ObjectID != int32(i) {
			return nil, riberr("视觉节点或PIVT缺失")
		}
		d.ribbonByNode[i] = -1
		d.pre2ByNode[i] = -1
		v := classicNode{parent: n.ParentID, pivot: m.Pivots[i], flags: n.Flags}
		if v.trs.translation, err = ct(n.Translation, 3, false); err != nil {
			return nil, err
		}
		if v.trs.rotation, err = ct(n.Rotation, 4, false); err != nil {
			return nil, err
		}
		if v.trs.scaling, err = ct(n.Scaling, 3, false); err != nil {
			return nil, err
		}
		d.nodes[i] = v
		d.info.CameraDependent = d.info.CameraDependent || n.Flags&0xf8 != 0
		d.info.Dependencies.CameraAnchored = d.info.Dependencies.CameraAnchored || n.Flags&0x80 != 0
		d.info.Dependencies.Billboard = d.info.Dependencies.Billboard || n.Flags&0x78 != 0
		d.info.Dependencies.DontInherit = d.info.Dependencies.DontInherit || n.Flags&7 != 0
	}
	if d.order, err = classicParentOrder(d.nodes); err != nil {
		return nil, err
	}
	// root/child按原visual槽序注册；递归完成子项后发布当前节点。
	children := make([][]int, len(d.nodes))
	roots := []int{}
	for i, n := range d.nodes {
		if n.parent < 0 {
			roots = append(roots, i)
		} else {
			children[n.parent] = append(children[n.parent], i)
		}
	}
	type visit struct {
		node int
		exit bool
	}
	stack := []visit{}
	for i := len(roots) - 1; i >= 0; i-- {
		stack = append(stack, visit{node: roots[i]})
	}
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if v.exit {
			d.postorder = append(d.postorder, v.node)
			continue
		}
		stack = append(stack, visit{v.node, true})
		for i := len(children[v.node]) - 1; i >= 0; i-- {
			stack = append(stack, visit{node: children[v.node][i]})
		}
	}
	for i, p := range m.RibbonEmitters {
		if p.NodeIndex < 0 || p.NodeIndex >= len(d.nodes) || p.MaterialID < 0 || int(p.MaterialID) >= len(m.Materials) || p.Rows == 0 || p.Columns == 0 {
			return nil, riberr("发射器节点／材质／图集无效")
		}
		if !classicFinite(p.HeightAbove, p.HeightBelow, p.Alpha, p.Color[0], p.Color[1], p.Color[2], p.LifeSpan, p.Gravity) {
			return nil, riberr("参数非有限")
		}
		rate := float32(p.EmissionRate)
		life := max(p.LifeSpan, float32(.25))
		capacity := math.Ceil(float64(rate)*float64(life)) + 2
		if capacity < 2 || capacity > math.MaxInt32/2 {
			return nil, ErrRibbonBudget
		}
		// 482B98/BAE/BBF把静态wire三值分别装入B/G/R槽；公共parser仍保wire次序。
		// MDL沿现公共encoder的static Color翻转；KRCO键及tangent不在这里重排。
		e := ribbonEmitterDefinition{public: RibbonEmitterDefinition{SourceOrdinal: uint32(i), NodeIndex: uint32(p.NodeIndex), MaterialID: p.MaterialID, SourcePivot: d.nodes[p.NodeIndex].pivot, HeightAbove: p.HeightAbove, HeightBelow: p.HeightBelow, LifeSpan: life, Alpha: p.Alpha, Gravity: p.Gravity, EmissionRate: rate, Color: [3]float32{p.Color[2], p.Color[1], p.Color[0]}, Rows: p.Rows, Columns: p.Columns, TextureSlot: p.TextureSlot, Capacity: uint32(capacity)}}
		tt := []*Track{p.VisibilityTrack, p.HeightAboveTrack, p.HeightBelowTrack, p.TextureSlotTrack, p.ColorTrack, p.AlphaTrack}
		for j, t := range tt {
			dim := 1
			if j == 4 {
				dim = 3
			}
			e.tracks[j], err = ct(t, dim, j == 3)
			if err != nil {
				return nil, err
			}
		}
		d.emitters = append(d.emitters, e)
		d.ribbonByNode[p.NodeIndex] = int32(i)
		layers := []RibbonLayerDefinition{}
		for li, l := range m.Materials[p.MaterialID].Layers {
			if l.TextureID < 0 || int(l.TextureID) >= len(m.Textures) || l.FilterMode > 6 {
				return nil, riberr("层的纹理或GX模式无效")
			}
			tex := m.Textures[l.TextureID]
			cl := ClassicLayer{ID: d.info.LayerCount, MaterialID: uint32(p.MaterialID), SourceLayer: uint32(li), FilterMode: l.FilterMode, Shading: l.Shading, CoordID: l.CoordID, TextureID: l.TextureID, TextureAnimationID: l.TextureAnimationID, StaticAlpha: l.Alpha}
			layers = append(layers, RibbonLayerDefinition{uint32(li), cl, tex.ReplaceableID, tex.Flags})
			d.textures = append(d.textures, RibbonTextureRequirement{uint32(i), uint32(li), l.TextureID, tex.ReplaceableID, tex.Flags, tex})
			d.info.LayerCount++
		}
		d.layers = append(d.layers, layers)
	}
	for i, e := range m.ParticleEmitters2 {
		if e.NodeIndex < 0 || e.NodeIndex >= len(d.pre2ByNode) {
			return nil, riberr("PRE2源节点未发布")
		}
		d.pre2ByNode[e.NodeIndex] = int32(i)
	}
	if shared != nil {
		d.nodePose = shared.nodePose
	} else if gameSource {
		d.nodePose, err = compileGameNodePoseDefinition(m, d.info.SourceSHA, options, d.sequences, d.globals, d.nodes, handle)
	} else {
		d.nodePose, err = compileNodePoseDefinition(m, d.info.SourceSHA, options, d.sequences, d.globals, d.nodes, handle)
	}
	if err != nil {
		return nil, err
	}
	d.info.RetainedBytes = uint64(sourceAssetRetainedBytes(reflect.ValueOf(d), make(map[sourceAssetVisit]bool)))
	if d.info.RetainedBytes > q.RetainedUpper || d.info.RetainedBytes > budget.MaxRetainedBytes {
		return nil, ErrRibbonBudget
	}
	return d, nil
}

type ribbonCompileCounts struct {
	nodes, emitters, keys, tracks, layers, sequences, tokens uint64
	attachments, attachmentTracks, attachmentKeys            uint64
	prems, premTracks, premKeys                              uint64
	events, eventKeys                                        uint64
	nativeKRTX8, nativeKRTX8Layout                           bool
}

func ribTrackDimensions(tag string) int {
	switch tag {
	case "KGRT", "KTAR":
		return 4
	case "KGTR", "KGSC", "KRCO", "KGAC", "KTAT", "KTAS", "KLAC", "KLBC":
		return 3
	case "KRVS", "KRHA", "KRHB", "KRTX", "KRAL", "KGAO", "KMTA", "KMTF", "KP2S", "KP2R", "KP2L", "KP2G", "KP2E", "KP2N", "KP2W", "KP2V", "KPEE", "KPEG", "KPLN", "KPLT", "KPEL", "KPES", "KPEV", "KATV", "KLAS", "KLAE", "KLAI", "KLBI", "KLAV":
		return 1
	}
	return 0
}
func (c *ribbonCompileCounts) trackBytes(b []byte, nativeRIBB bool) error {
	for len(b) > 0 {
		if len(b) < 16 {
			return riberr("预扫轨道头截断")
		}
		dim := ribTrackDimensions(string(b[:4]))
		if dim == 0 {
			return riberr("预扫未知轨道")
		}
		count, mode := uint64(binary.LittleEndian.Uint32(b[4:])), binary.LittleEndian.Uint32(b[8:])
		if mode > 3 {
			return riberr("预扫插值模式无效")
		}
		stride := uint64(4 + dim*4)
		nativeKRTX8 := nativeKRTX8Track(nativeRIBB, string(b[:4]), mode)
		if mode > 1 && !nativeKRTX8 {
			stride += uint64(dim * 8)
		}
		if count > uint64(len(b)-16)/stride {
			return riberr("预扫轨道count超出实际跨度")
		}
		c.nativeKRTX8Layout = c.nativeKRTX8Layout || nativeKRTX8
		c.tracks++
		c.keys += count
		b = b[16+int(count*stride):]
	}
	return nil
}
func (c *ribbonCompileCounts) chunk(tag string, b []byte, lightFixed int) error {
	switch tag {
	case "SEQS":
		if len(b)%132 != 0 {
			return riberr("预扫SEQS跨度")
		}
		c.sequences += uint64(len(b) / 132)
	case "RIBB", "PRE2", "PREM", "ATCH", "LITE":
		for len(b) > 0 {
			if len(b) < 8 {
				return riberr("预扫节点头截断")
			}
			size, node := uint64(binary.LittleEndian.Uint32(b)), uint64(binary.LittleEndian.Uint32(b[4:]))
			if size > uint64(len(b)) || size < 100 || node < 96 || node > size-4 {
				return riberr("预扫节点count／跨度")
			}
			if err := c.trackBytes(b[100:4+int(node)], false); err != nil {
				return err
			}
			c.nodes++
			fixed := 52
			switch tag {
			case "PRE2":
				fixed = 171
			case "PREM":
				fixed = 284
			case "ATCH":
				fixed = 264
			case "LITE":
				fixed = lightFixed
			}
			base := 4 + int(node)
			if uint64(base+fixed) > size {
				return riberr("预扫属性截断")
			}
			beforeTracks, beforeKeys := c.tracks, c.keys
			if err := c.trackBytes(b[base+fixed:int(size)], c.nativeKRTX8 && tag == "RIBB"); err != nil {
				return err
			}
			if tag == "RIBB" {
				c.emitters++
			} else if tag == "ATCH" {
				c.attachments++
				c.attachmentTracks += c.tracks - beforeTracks
				c.attachmentKeys += c.keys - beforeKeys
			} else if tag == "PREM" {
				c.prems++
				c.premTracks += c.tracks - beforeTracks
				c.premKeys += c.keys - beforeKeys
			}
			b = b[int(size):]
		}
	case "BONE", "HELP", "CLID", "EVTS":
		for len(b) > 0 {
			if len(b) < 96 {
				return riberr("预扫骨架头截断")
			}
			size := uint64(binary.LittleEndian.Uint32(b))
			tail := 0
			if tag == "BONE" {
				tail = 8
			}
			if tag == "CLID" {
				if size+4 > uint64(len(b)) {
					return riberr("预扫CLID头截断")
				}
				kind := binary.LittleEndian.Uint32(b[int(size):])
				tail = 4
				if kind < 4 {
					tail += [4]int{24, 20, 16, 8}[kind]
				}
			}
			if tag == "EVTS" {
				if size+12 > uint64(len(b)) || string(b[int(size):int(size)+4]) != "KEVT" {
					return riberr("预扫EVTS头截断")
				}
				count := uint64(binary.LittleEndian.Uint32(b[int(size)+4:]))
				if count > (uint64(len(b))-size-12)/4 {
					return riberr("预扫EVTS数量越界")
				}
				tail = 12 + int(count)*4
				c.keys += count
				c.events++
				c.eventKeys += count
			}
			if size < 96 || size+uint64(tail) > uint64(len(b)) {
				return riberr("预扫骨架跨度")
			}
			if err := c.trackBytes(b[96:int(size)], false); err != nil {
				return err
			}
			c.nodes++
			b = b[int(size)+tail:]
		}
	case "GEOA", "TXAN":
		for len(b) > 0 {
			base := 4
			if tag == "GEOA" {
				base = 28
			}
			if len(b) < base {
				return riberr("预扫属性记录截断")
			}
			size := uint64(binary.LittleEndian.Uint32(b))
			if size < uint64(base) || size > uint64(len(b)) {
				return riberr("预扫属性记录跨度")
			}
			if err := c.trackBytes(b[base:int(size)], false); err != nil {
				return err
			}
			b = b[int(size):]
		}
	case "MTLS":
		for len(b) > 0 {
			if len(b) < 20 {
				return riberr("预扫材质头截断")
			}
			size := uint64(binary.LittleEndian.Uint32(b))
			if size < 20 || size > uint64(len(b)) || string(b[12:16]) != "LAYS" {
				return riberr("预扫材质跨度")
			}
			count := uint64(binary.LittleEndian.Uint32(b[16:]))
			if count > (size-20)/28 {
				return riberr("预扫层count超出跨度")
			}
			pos := 20
			for i := uint64(0); i < count; i++ {
				if pos+28 > int(size) {
					return riberr("预扫层头截断")
				}
				n := uint64(binary.LittleEndian.Uint32(b[pos:]))
				if n < 28 || n > size-uint64(pos) {
					return riberr("预扫层跨度")
				}
				if err := c.trackBytes(b[pos+28:pos+int(n)], false); err != nil {
					return err
				}
				c.layers++
				pos += int(n)
			}
			b = b[int(size):]
		}
	}
	return nil
}

// 文本只扫描token边界／括号，不构造token字符串或AST。声明count不用于分配。
func (c *ribbonCompileCounts) text(b []byte) error {
	depth := 0
	for p := 0; p < len(b); {
		v := b[p]
		if v == ' ' || v == '\t' || v == '\r' || v == '\n' {
			p++
			continue
		}
		if v == '/' && p+1 < len(b) && b[p+1] == '/' {
			for p < len(b) && b[p] != '\n' {
				p++
			}
			continue
		}
		if v == '/' && p+1 < len(b) && b[p+1] == '*' {
			p += 2
			for p+1 < len(b) && (b[p] != '*' || b[p+1] != '/') {
				p++
			}
			if p+1 >= len(b) {
				return riberr("文本注释截断")
			}
			p += 2
			continue
		}
		c.tokens++
		if v == '"' {
			p++
			closed := false
			for p < len(b) {
				v = b[p]
				p++
				if v == '\\' && p < len(b) {
					p++
					continue
				}
				if v == '"' {
					closed = true
					break
				}
			}
			if !closed {
				return riberr("文本字符串截断")
			}
			continue
		}
		if v == '{' {
			depth++
			p++
			continue
		}
		if v == '}' {
			depth--
			if depth < 0 {
				return riberr("文本括号倒置")
			}
			p++
			continue
		}
		if v == ':' {
			c.keys++
			p++
			continue
		}
		if v == ',' {
			p++
			continue
		}
		start := p
		for p < len(b) {
			v = b[p]
			if v == ' ' || v == '\t' || v == '\r' || v == '\n' || v == '{' || v == '}' || v == ',' || v == ':' || v == '"' {
				break
			}
			p++
		}
		if p == start {
			p++
			continue
		}
		word := b[start:p]
		for _, name := range [...]string{"Bone", "Helper", "Light", "ParticleEmitter", "ParticleEmitter2", "RibbonEmitter", "Attachment", "EventObject", "CollisionShape"} {
			if ribWord(word, name) {
				c.nodes++
				break
			}
		}
		if ribWord(word, "RibbonEmitter") {
			c.emitters++
		}
		if ribWord(word, "Attachment") {
			c.attachments++
		}
		if ribWord(word, "ParticleEmitter") {
			c.prems++
		}
		if ribWord(word, "EventObject") {
			c.events++
		}
		// PREM独有轨名只记入PREM子集，不改无PREM源的共同tracks报价。
		for _, name := range [...]string{"Longitude", "LifeSpan", "InitVelocity"} {
			if ribWord(word, name) {
				c.premTracks++
			}
		}
		if ribWord(word, "Layer") {
			c.layers++
		}
		if ribWord(word, "Anim") {
			c.sequences++
		}
		for _, name := range [...]string{"Translation", "Rotation", "Scaling", "HeightAbove", "HeightBelow", "Alpha", "Color", "Visibility", "TextureSlot", "Speed", "Variation", "Latitude", "Gravity", "EmissionRate", "Length", "Width", "TextureID"} {
			if ribWord(word, name) {
				c.tracks++
				break
			}
		}
	}
	if depth != 0 {
		return riberr("文本括号截断")
	}
	if c.attachments != 0 {
		// 文本预扫不建AST，全部实际键／轨作为附件属性的保守子集上界。
		c.attachmentKeys, c.attachmentTracks = c.keys, c.tracks
	}
	// 文本EventTrack帧不带冒号；有事件时以全部token作事件键保守上界。
	if c.events != 0 {
		c.eventKeys = c.tokens
	}
	// 无PREM源不得因PRE2/RIBB的LifeSpan词改变原报价。
	if c.prems != 0 {
		c.premKeys, c.premTracks = c.keys, c.tracks+c.premTracks
	} else {
		c.premTracks = 0
	}
	return nil
}

func ribWord(word []byte, want string) bool {
	if len(word) != len(want) {
		return false
	}
	for i, c := range word {
		if c != want[i] {
			return false
		}
	}
	return true
}

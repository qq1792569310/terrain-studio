package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"unsafe"
)

// 状态是宿主逻辑实例的不可变正文，不持时钟、F、Definition或以前的状态。
type ClassicScalarState struct {
	definition ClassicDefinitionKey
	bodyKey    [32]byte
	opacity    uint8
	geos       []classicScalarGeo
	layers     []classicScalarLayer
}

type classicScalarGeo struct {
	raw   float32
	left  uint32
	alpha uint8
}

type classicScalarLayer struct {
	raw        float32
	left       uint32
	visibility uint8
}

type ClassicScalarPrepareInput struct {
	Time        ClassicTime
	Opacity     uint8
	PreF        bool
	Publication *ModelPublication
}

type ClassicScalarResultInfo struct {
	DefinitionKey  ClassicDefinitionKey
	BodyKey        [32]byte
	PoseKey        [32]byte
	Time           ClassicTime
	Domain         ClassicScalarDomain
	Opacity        uint8
	PreF           bool
	HasPublication bool
}

// 结果只保本次next；没有before或pub回链，renderer只能读取。
type ClassicScalarResult struct {
	info  ClassicScalarResultInfo
	state *ClassicScalarState
}

type ClassicScalarQuote struct {
	StateBytes         uint64
	ResultBytes        uint64
	WorkspacePeakUpper uint64
	WorkStepsUpper     uint64
}

type ClassicScalarBudgetRoot struct {
	State  *ClassicScalarState
	Result *ClassicScalarResult
}

func (d *ClassicDefinition) QuoteScalar() (ClassicScalarQuote, error) {
	if d == nil || d.info.ScalarDomain != ClassicScalarGame || d.info.MaterialDomain != ClassicMaterialGameD3D9 {
		return ClassicScalarQuote{}, ErrClassicUnsupported
	}
	g, l := uint64(len(d.geos)), uint64(len(d.layers))
	gs, ls := uint64(unsafe.Sizeof(classicScalarGeo{})), uint64(unsafe.Sizeof(classicScalarLayer{}))
	header := uint64(unsafe.Sizeof(ClassicScalarState{}))
	if g > (math.MaxUint64-header)/gs {
		return ClassicScalarQuote{}, fmt.Errorf("标量状态GEOS计数溢出")
	}
	n := header + g*gs
	if l > (math.MaxUint64-n)/ls || g > math.MaxUint64-l-1 || g+l+1 > math.MaxUint64/128 {
		return ClassicScalarQuote{}, fmt.Errorf("标量状态层或工作计数溢出")
	}
	work := 128 * (1 + g + l)
	addLocalKeys := func(t *classicTrack) error {
		if t == nil || t.compiledCount == 0 || t.global >= 0 {
			return nil
		}
		keys := uint64(len(t.keys))
		if keys > (math.MaxUint64-work)/8 {
			return fmt.Errorf("标量局部探键工作计数溢出")
		}
		// 一次定位和before-first回退最多各扫一遍；逐绑定计，不按轨道指针合并。
		work += 8 * keys
		return nil
	}
	for _, geo := range d.geos {
		if err := addLocalKeys(geo.alpha); err != nil {
			return ClassicScalarQuote{}, err
		}
	}
	for _, layer := range d.layers {
		if err := addLocalKeys(layer.alpha); err != nil {
			return ClassicScalarQuote{}, err
		}
	}
	return ClassicScalarQuote{StateBytes: n + l*ls, ResultBytes: uint64(unsafe.Sizeof(ClassicScalarResult{})), WorkspacePeakUpper: 2048, WorkStepsUpper: work}, nil
}

func (d *ClassicDefinition) NewScalarState() (*ClassicScalarState, error) {
	if _, err := d.QuoteScalar(); err != nil {
		return nil, err
	}
	s := &ClassicScalarState{definition: d.info.Key, opacity: 255, geos: make([]classicScalarGeo, len(d.geos)), layers: make([]classicScalarLayer, len(d.layers))}
	for i, g := range d.geos {
		s.geos[i] = classicScalarGeo{raw: g.staticAlpha, left: math.MaxUint32, alpha: classicPackMaterialAlpha(g.staticAlpha, 1, true)}
	}
	for _, m := range d.geometry.Materials {
		for _, l := range m.Layers {
			s.layers[l.ID] = classicScalarLayer{raw: l.StaticAlpha, left: math.MaxUint32, visibility: classicPackMaterialUnit(l.StaticAlpha, true)}
		}
	}
	s.bodyKey = classicScalarBodyKey(s)
	return s, nil
}

func (d *ClassicDefinition) PrepareScalar(before *ClassicScalarState, in ClassicScalarPrepareInput) (*ClassicScalarState, *ClassicScalarResult, error) {
	if _, err := d.QuoteScalar(); err != nil {
		return nil, nil, err
	}
	if before == nil || before.definition != d.info.Key || len(before.geos) != len(d.geos) || len(before.layers) != len(d.layers) {
		return nil, nil, fmt.Errorf("标量历史与完整定义或目录不符")
	}
	if err := d.validateTime(in.Time); err != nil {
		return nil, nil, err
	}
	preF := in.PreF
	var pose [32]byte
	if p := in.Publication; p != nil {
		if !p.MatchesSource(d.info.SourceSHA, d.info.Format, d.info.Target) || !p.info.PosePublished || in.Time != p.ClassicInput(in.Opacity).Time {
			return nil, nil, fmt.Errorf("标量publication来源或visual时间不符")
		}
		preF = p.scalarPreF
		pose = classicScalarPoseKey(p)
	}
	next := before
	if in.Opacity != before.opacity {
		state := *before
		state.opacity = in.Opacity
		next = &state
	}
	var geosChanged, layersChanged, bodyChanged bool
	opacity := float32(float32(in.Opacity) / float32(255))
	for i, g := range d.geos {
		previous := before.geos[i]
		value := previous
		// 原外部alpha setter先按旧raw重包；没有轨道写入也须保本次opacity。
		if in.Opacity != before.opacity {
			value.alpha = classicPackMaterialAlpha(value.raw, opacity, true)
		}
		time := in.Time
		if in.Publication != nil {
			time = ribTrackTime(g.alpha, time, in.Publication.globals)
		}
		if raw, write := d.gameScalar(g.alpha, time, preF, &value.left); write {
			value.raw = classicScalarClamp(raw)
			value.alpha = classicPackMaterialAlpha(value.raw, opacity, true)
		}
		visibleChanged := math.Float32bits(value.raw) != math.Float32bits(previous.raw) || value.alpha != previous.alpha
		if visibleChanged || value.left != previous.left {
			if next == before {
				state := *before
				next = &state
			}
			if !geosChanged {
				next.geos = make([]classicScalarGeo, len(before.geos))
				copy(next.geos, before.geos)
				geosChanged = true
			}
			next.geos[i] = value
			bodyChanged = bodyChanged || visibleChanged
		}
	}
	for i, layer := range d.layers {
		previous := before.layers[i]
		value := previous
		time := in.Time
		if in.Publication != nil {
			time = ribTrackTime(layer.alpha, time, in.Publication.globals)
		}
		if raw, write := d.gameScalar(layer.alpha, time, preF, &value.left); write {
			// KMTA保独立比较/byte消费；RawAlpha只是V3最近写入的诊断值。
			raw = classicScalarClamp(raw)
			value.raw, value.visibility = raw, classicPackMaterialUnit(raw, true)
		}
		visibleChanged := math.Float32bits(value.raw) != math.Float32bits(previous.raw) || value.visibility != previous.visibility
		if visibleChanged || value.left != previous.left {
			if next == before {
				state := *before
				next = &state
			}
			if !layersChanged {
				next.layers = make([]classicScalarLayer, len(before.layers))
				copy(next.layers, before.layers)
				layersChanged = true
			}
			next.layers[i] = value
			bodyChanged = bodyChanged || visibleChanged
		}
	}
	if bodyChanged {
		next.bodyKey = classicScalarBodyKey(next)
	}
	r := &ClassicScalarResult{state: next, info: ClassicScalarResultInfo{DefinitionKey: d.info.Key, PoseKey: pose, Time: in.Time, Domain: ClassicScalarGame, Opacity: in.Opacity, PreF: preF, HasPublication: in.Publication != nil}}
	r.info.BodyKey = next.bodyKey
	return next, r, nil
}

// 静态实例只换当前时间头；冻结标量正文及旧帧仍共享原值。
func (d *ClassicDefinition) ReuseStaticScalar(previous *ClassicScalarResult, time ClassicTime) (*ClassicScalarResult, error) {
	if !d.StaticPose() || previous == nil || previous.info.DefinitionKey != d.info.Key || previous.info.HasPublication {
		return nil, fmt.Errorf("静态标量复用来源不符")
	}
	if err := d.validateTime(time); err != nil {
		return nil, err
	}
	next := *previous
	next.info.Time, next.info.PreF = time, true
	return &next, nil
}

func (r *ClassicScalarResult) Info() ClassicScalarResultInfo {
	if r == nil {
		return ClassicScalarResultInfo{}
	}
	return r.info
}

func (r *ClassicScalarResult) Geoset(index uint32) (uint32, uint8, error) {
	if r == nil || r.state == nil || uint64(index) >= uint64(len(r.state.geos)) {
		return 0, 0, fmt.Errorf("标量GEOS索引越界")
	}
	v := r.state.geos[index]
	return math.Float32bits(v.raw), v.alpha, nil
}

func (r *ClassicScalarResult) Layer(index uint32) (uint32, uint8, error) {
	if r == nil || r.state == nil || uint64(index) >= uint64(len(r.state.layers)) {
		return 0, 0, fmt.Errorf("标量层索引越界")
	}
	v := r.state.layers[index]
	return math.Float32bits(v.raw), v.visibility, nil
}

// identity可跨多次遍历进入宿主既有去重counter；本函数不另建银行或保活目录。
func VisitClassicScalarAllocations(roots []ClassicScalarBudgetRoot, visit func(any, uint64) error) error {
	state := func(s *ClassicScalarState) error {
		if s == nil {
			return nil
		}
		if err := visit(s, uint64(unsafe.Sizeof(*s))); err != nil {
			return err
		}
		if cap(s.geos) > 0 {
			if err := visit(&s.geos[:cap(s.geos)][0], uint64(cap(s.geos))*uint64(unsafe.Sizeof(classicScalarGeo{}))); err != nil {
				return err
			}
		}
		if cap(s.layers) > 0 {
			return visit(&s.layers[:cap(s.layers)][0], uint64(cap(s.layers))*uint64(unsafe.Sizeof(classicScalarLayer{})))
		}
		return nil
	}
	for _, root := range roots {
		if err := state(root.State); err != nil {
			return err
		}
		if r := root.Result; r != nil {
			if err := visit(r, uint64(unsafe.Sizeof(*r))); err != nil {
				return err
			}
			if err := state(r.state); err != nil {
				return err
			}
		}
	}
	return nil
}

func (d *ClassicDefinition) validateScalarInput(in ClassicSampleInput) error {
	if d.info.ScalarDomain != ClassicScalarGame {
		if in.Scalar != nil {
			return fmt.Errorf("Legacy定义不能消费Game标量结果")
		}
		return nil
	}
	r := in.Scalar
	if r == nil || r.state == nil || r.info.DefinitionKey != d.info.Key || r.state.definition != d.info.Key || r.info.Domain != ClassicScalarGame || r.info.Time != in.Time || r.info.Opacity != in.Opacity || len(r.state.geos) != len(d.geos) || len(r.state.layers) != len(d.layers) || r.info.HasPublication != (in.Publication != nil) {
		return fmt.Errorf("Game标量结果与定义、时间、opacity或目录不符")
	}
	if in.Publication != nil && (r.info.PreF != in.Publication.scalarPreF || r.info.PoseKey != classicScalarPoseKey(in.Publication)) {
		return fmt.Errorf("Game标量结果不是同一逻辑visual pose")
	}
	return nil
}

func classicScalarBodyKey(s *ClassicScalarState) [32]byte {
	h := sha256.New()
	h.Write([]byte("classic-game-scalar-body-v1\x00"))
	h.Write(s.definition[:])
	scalarHash32(h, uint32(len(s.geos)))
	for _, v := range s.geos {
		scalarHash32(h, math.Float32bits(v.raw))
		h.Write([]byte{v.alpha})
	}
	scalarHash32(h, uint32(len(s.layers)))
	for _, v := range s.layers {
		scalarHash32(h, math.Float32bits(v.raw))
		h.Write([]byte{v.visibility})
	}
	var key [32]byte
	h.Sum(key[:0])
	return key
}

func classicScalarPoseKey(p *ModelPublication) [32]byte {
	h := sha256.New()
	h.Write([]byte("classic-game-scalar-pose-v1\x00"))
	h.Write(p.info.SourceSHA[:])
	h.Write(p.info.RibbonDefinitionKey[:])
	h.Write(p.info.VisualKey[:])
	scalarHashString(h, p.info.Key.DocID)
	scalarHash64(h, p.info.Key.ModelInstanceID)
	scalarHash64(h, p.info.Key.Generation)
	s := p.info.LastPoseStamp
	scalarHashString(h, s.DocID)
	for _, v := range []uint64{s.Revision, s.TerrainOrder, s.SimulationRevision, s.SampleSerial, s.PosePublishSerial, s.CameraRevision} {
		scalarHash64(h, v)
	}
	if p.scalarPreF {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}
	var key [32]byte
	h.Sum(key[:0])
	return key
}

func scalarHash32(h hash.Hash, value uint32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], value)
	h.Write(b[:])
}

func scalarHash64(h hash.Hash, value uint64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], value)
	h.Write(b[:])
}

func scalarHashString(h hash.Hash, value string) {
	scalarHash32(h, uint32(len(value)))
	h.Write([]byte(value))
}

// 两个ordered比较对应原COMISS/JA；保unordered和负零，不能换成泛min/max。
func classicScalarClamp(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (d *ClassicDefinition) gameScalar(t *classicTrack, time ClassicTime, preF bool, localLeft *uint32) (float32, bool) {
	if t == nil || t.compiledCount == 0 {
		return 0, false
	}
	a, b, ratio, count, step := d.gameScalarPair(t, time, preF, localLeft)
	if count <= 1 {
		if preF {
			return 0, false
		}
		if count == 0 {
			return 1, true
		}
		return a.Value[0], true
	}
	return classicGameScalarValue(t.interpolation, a, b, ratio, step), true
}

// 纯值叶保现GEOS原运算落点；KP2V另有独立选窗、F和默认值策略。
func classicGameScalarValue(mode uint32, a, b *TrackKey, ratio float32, step bool) float32 {
	if step || mode == 0 {
		return a.Value[0]
	}
	if mode == 1 {
		// 78951B→789524→78952C→789530，保两个乘法的实际先后。
		oneMinus := float32(float32(1) - ratio)
		right := float32(b.Value[0] * ratio)
		left := float32(oneMinus * a.Value[0])
		return float32(left + right)
	}
	var table [4][4]float32
	if mode == 2 {
		table = [4][4]float32{{2, -3, 0, 1}, {1, -2, 1, 0}, {-2, 3, 0, 0}, {1, -1, 0, 0}}
	} else {
		table = [4][4]float32{{-1, 3, -3, 1}, {3, -6, 3, 0}, {-3, 3, 0, 0}, {1, 0, 0, 0}}
	}
	var weights [4]float32
	for i, c := range table {
		v := float32(c[0] * ratio)
		v = float32(v + c[1])
		v = float32(v * ratio)
		v = float32(v + c[2])
		v = float32(v * ratio)
		weights[i] = float32(v + c[3])
	}
	// 原叶先乘左OutTan，再乘左Value；Hermite也保右InTan/Value实际裸槽顺序。
	term := float32(a.OutTan[0] * weights[1])
	v := float32(a.Value[0] * weights[0])
	v = float32(v + term)
	term = float32(b.InTan[0] * weights[2])
	v = float32(v + term)
	term = float32(b.Value[0] * weights[3])
	return float32(v + term)
}

func (d *ClassicDefinition) gameScalarPair(t *classicTrack, time ClassicTime, preF bool, localLeft *uint32) (a, b *TrackKey, ratio float32, count int, step bool) {
	window := TrackWindow{Count: len(t.keys)}
	frame := time.FrameMS
	period := d.sequences[time.Sequence].End - d.sequences[time.Sequence].Start
	if t.global >= 0 {
		duration := d.globals[t.global]
		frame = 0
		if duration != 0 {
			frame = int32(time.GlobalElapsedMS % duration)
		}
	} else {
		window = t.windows[time.Sequence]
	}
	count = window.Count
	if count == 0 {
		return
	}
	first, end := window.First, window.First+count
	local := t.global < 0 && localLeft != nil
	if count == 1 {
		if local {
			*localLeft = uint32(first)
		}
		return &t.keys[first], &t.keys[first], 0, 1, true
	}
	// 冷F1或跨window未清F的旧公开组合只做一次原无状态选点，不冒原生冷cursor。
	compat := !local || preF && (*localLeft < uint32(first) || *localLeft >= uint32(end))
	left := first
	if compat {
		low, high := first, end
		for low < high {
			mid := low + (high-low)/2
			if t.keys[mid].Frame <= frame {
				low = mid + 1
			} else {
				high = mid
			}
		}
		left = max(first, low-1)
	} else {
		if preF {
			left = int(*localLeft)
		}
		left = classicScalarLocalLeft(t.keys, window, left, frame)
	}
	// 原delta使用首次定位的键；fallback换left后仍不能重算。
	delta := frame - t.keys[left].Frame
	if left == first && t.keys[left].Frame > frame {
		if compat {
			left = end - 1
		} else {
			left = classicScalarLocalLeft(t.keys, window, left, d.sequences[time.Sequence].End)
		}
	}
	if local {
		*localLeft = uint32(left)
	}
	right := left + 1
	if right == end {
		right = first
	}
	den := t.keys[right].Frame - t.keys[left].Frame
	if den < 0 {
		den += period
	}
	step = den == 0
	if !step {
		numerator := float32(delta)
		denominator := float32(den)
		ratio = float32(numerator / denominator)
	}
	return &t.keys[left], &t.keys[right], ratio, count, step
}

// 789830先以signed时间判断是否回first，末槽按unsigned终界保留，否则只向后探键。
func classicScalarLocalLeft(keys []TrackKey, window TrackWindow, left int, frame int32) int {
	last := window.First + window.Count - 1
	if frame < keys[left].Frame {
		left = window.First
	} else if uint32(left) >= uint32(last) {
		return left
	}
	for left < last && frame >= keys[left+1].Frame {
		left++
	}
	return left
}

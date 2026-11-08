package mdx

import (
	"math"
	"strings"
	"terrainstudiokaijuv3/internal/war3/kkwerand"
)

// PRE2固定轴修正沿原算法只在包初始化求一次，发布时按值读取。
var p2PublicationRotation, p2PublicationRotationErr = p2zRotation(math.Float32frombits(0x3fc90fdb))

// SelectClassicStand保5F49F0的前缀候选、原指数归权及4D7050半开抽样；不公开seed。
// 序列为空返回-1；有序列而无候选/权重未命中时保原fallback slot0。
func SelectClassicStand(sequences []ClassicSequenceInfo, random *kkwerand.Transaction) (int32, error) {
	return selectClassicStand(sequences, random, false)
}

// SelectClassicStandGame只切换Game归权及回绕跨度，不改变共享随机流或源序列。
func SelectClassicStandGame(sequences []ClassicSequenceInfo, random *kkwerand.Transaction) (int32, error) {
	return selectClassicStand(sequences, random, true)
}

func selectClassicStand(sequences []ClassicSequenceInfo, random *kkwerand.Transaction, game bool) (int32, error) {
	if random == nil {
		return -1, p2err("Stand选择缺原共享事务")
	}
	count := 0
	type choice struct {
		index  int32
		weight int32
	}
	choices := []choice{}
	total := int32(0)
	for i, seq := range sequences {
		if !seq.Compiled {
			continue
		}
		if seq.Index != uint32(i) {
			return -1, p2err("Stand序列元数据乱序")
		}
		count++
		if len(seq.Name) < 5 || !strings.EqualFold(seq.Name[:5], "stand") {
			continue
		}
		weightFn := p2sequenceWeight
		if game {
			weightFn = p2gameSequenceWeight
		}
		weight, err := weightFn(seq.Rarity)
		if err != nil {
			return -1, err
		}
		var integer int32
		if game {
			scaled := float32(weight * float32(100))
			if !p2finite(scaled) {
				return -1, p2err("SEQS rarity的Game整数权重不是有限值")
			}
			integer, err = p2trunc(p2f(scaled))
		} else {
			integer, err = p2trunc(p2mul(p2f(weight), p2f(100)))
		}
		if err != nil {
			return -1, err
		}
		choices = append(choices, choice{int32(seq.Index), integer})
		total = int32(uint32(total) + uint32(integer))
	}
	if count == 0 {
		return -1, nil
	}
	if len(choices) == 0 {
		return 0, nil
	}
	var picked int32
	var err error
	if game {
		// 原Game先SUB再TEST；total为MinInt32时回绕跨度为MaxInt32，仍须抽一次。
		span := int32(uint32(total) - uint32(1))
		picked, err = random.Range(0, span)
		picked = int32(uint32(picked) + uint32(1))
	} else {
		picked, err = random.Range(1, total)
	}
	if err != nil {
		return -1, err
	}
	sum := int32(0)
	for _, c := range choices {
		sum = int32(uint32(sum) + uint32(c.weight))
		if picked <= sum {
			return c.index, nil
		}
	}
	return 0, nil
}
func PRE2SelectStand(definition *PRE2Definition, random *kkwerand.Transaction) (int32, error) {
	if definition == nil {
		return -1, p2err("Stand定义为空")
	}
	return SelectClassicStand(definition.sequences, random)
}

// 视图只读借用共同pose正文；本地求值仍按plan顺序存放，getter按值返回矩阵。
type pre2NodeView struct {
	stacks      []nativeNodeMatrix
	plan        *SkinSamplingPlan
	effectSlots []int
}

func (v pre2NodeView) stack(planIndex int) nativeNodeMatrix {
	if v.plan != nil {
		planIndex = v.plan.nodes[planIndex].index
	}
	if v.effectSlots != nil {
		planIndex = v.effectSlots[planIndex] - 1
	}
	return v.stacks[planIndex]
}

func (d *PRE2Definition) sampleNodes(input PRE2PublishInput) (pre2NodeView, error) {
	if !nativeNodeFinite(input.ModelWorld[:]...) {
		return pre2NodeView{}, p2err("发布实例WORLD非有限")
	}
	if input.ModelWorld[3] != 0 || input.ModelWorld[7] != 0 || input.ModelWorld[11] != 0 || input.ModelWorld[15] != 1 {
		return pre2NodeView{}, p2err("发布实例WORLD不是仿射")
	}
	if input.Time.Sequence < -1 || input.Time.Sequence >= int32(d.info.CompiledSequenceCount) {
		return pre2NodeView{}, p2err("发布序列不在原编译目录")
	}
	if input.Time.Sequence >= 0 {
		seq := d.sequences[input.Time.Sequence]
		if input.Time.FrameMS < seq.Start || input.Time.FrameMS > seq.End {
			return pre2NodeView{}, p2err("发布帧不在选定序列")
		}
	}
	if input.NodePose != nil {
		if input.Camera.Present && (!nativeNodeFinite(input.Camera.Eye[:]...) || !nativeNodeFinite(input.Camera.Target[:]...) || !nativeNodeFinite(input.Camera.Direction[:]...)) {
			return pre2NodeView{}, p2err("发布相机不是有限值")
		}
		if err := validateEffectNodePoseSource(input.NodePose, d.nodePose, input.NodeDomain); err != nil {
			return pre2NodeView{}, err
		}
		if err := validateNodePoseInput(input.NodePose, input.Time, input.ModelWorld, input.Camera); err != nil {
			return pre2NodeView{}, err
		}
		view := pre2NodeView{stacks: input.NodePose.body.stacks, plan: d.plan}
		if input.NodePose.EffectsOnly() {
			view.effectSlots = input.NodePose.definition.effectSlots
		}
		return view, nil
	}
	root, err := nativeNodePrepareRoot(nativeNodeExport(nativeNodeMatrix(input.ModelWorld)))
	if err != nil {
		return pre2NodeView{}, err
	}
	context := NativeNodeContext{Root: NativeNodeRootState{Scale: root.scale, Translation: root.translation}}
	if input.Camera.Present {
		if !nativeNodeFinite(input.Camera.Eye[:]...) || !nativeNodeFinite(input.Camera.Target[:]...) || !nativeNodeFinite(input.Camera.Direction[:]...) {
			return pre2NodeView{}, p2err("发布相机不是有限值")
		}
		eye, target := [3]float64{}, [3]float64{}
		for i := 0; i < 3; i++ {
			eye[i] = float64(input.Camera.Eye[i])
			target[i] = float64(input.Camera.Target[i])
			context.CameraDirection[i] = float64(input.Camera.Direction[i])
		}
		context.CameraPosition = &eye
		context.CameraTarget = &target
	}
	stacks := make([]nativeNodeMatrix, len(d.nodes))
	for i, n := range d.nodes {
		parent, parentPivot := root.world, [3]float32{}
		if n.parent >= 0 {
			parent, parentPivot = stacks[n.parent], d.nodes[n.parent].pivot
		}
		t := n.trs.translation.nodeVector(input.Time, d.sequences, d.globals, [3]float32{}, input.NodeDomain)
		scale := n.trs.scaling.nodeVector(input.Time, d.sequences, d.globals, [3]float32{1, 1, 1}, input.NodeDomain)
		q, rotationWrite := n.trs.rotation.nodeRotationSample(input.Time, d.sequences, d.globals, input.NodeDomain)
		var rotation nativeNodeMatrix
		if rotationWrite {
			rotation = classicMatrix16(classicQuaternion48(q))
		}
		stack, _, e := nativeNodeTransformPreparedForNodeDomain(parent, n.pivot, parentPivot, t, scale, q, n.flags, context, &root.basis, &rotation, input.NodeDomain, rotationWrite)
		if e != nil {
			return pre2NodeView{}, e
		}
		stacks[i] = stack
	}
	return pre2NodeView{stacks: stacks}, nil
}

// 七个公共参数caller均以77A940默认0；lookup先接纳left，再按F决定空窗/单键是否写setter。
func (d *PRE2Definition) sampleParameter(t *classicTrack, time ClassicTime, preF bool, cache *int) (float32, bool) {
	if t == nil || t.compiledCount == 0 {
		return 0, false
	}
	hint := int(uint32(*cache))
	a, b, ratio, count, step := d.gameVisibilityPair(t, time, preF, &hint)
	if count > 0 {
		*cache = int(uint32(hint))
	}
	if count <= 1 {
		if preF {
			return 0, false
		}
		if count == 0 {
			return 0, true
		}
		return a.Value[0], true
	}
	return classicGameScalarValue(t.interpolation, a, b, ratio, step), true
}

func (e *pre2Emitter) publishProperties(input PRE2PublishInput) error {
	source := e.definition.emitters[e.ordinal]
	p := source.properties
	d := e.definition
	static := [8]float32{p.Speed, p.Variation, p.Latitude, p.Gravity, p.EmissionRate, p.Length, p.Width, 1}
	var values [8]float32
	speedWrite, variationWrite, latitudeWrite := false, false, false
	gravityWrite := false
	rateWrite := false
	lengthWrite, widthWrite := false, false
	for i, t := range source.tracks {
		if i == 0 {
			values[i], speedWrite = d.sampleParameter(t, input.Time, input.VisibilityPreF, &e.modelTrackCache[0])
			continue
		}
		if i == 1 {
			values[i], variationWrite = d.sampleParameter(t, input.Time, input.VisibilityPreF, &e.modelTrackCache[1])
			continue
		}
		if i == 2 {
			values[i], latitudeWrite = d.sampleParameter(t, input.Time, input.VisibilityPreF, &e.modelTrackCache[2])
			continue
		}
		if i == 3 {
			values[i], gravityWrite = d.sampleParameter(t, input.Time, input.VisibilityPreF, &e.modelTrackCache[3])
			continue
		}
		if i == 4 {
			values[i], rateWrite = d.sampleParameter(t, input.Time, input.VisibilityPreF, &e.modelTrackCache[4])
			continue
		}
		if i == 5 {
			values[i], lengthWrite = d.sampleParameter(t, input.Time, input.VisibilityPreF, &e.modelTrackCache[5])
			continue
		}
		if i == 6 {
			values[i], widthWrite = d.sampleParameter(t, input.Time, input.VisibilityPreF, &e.modelTrackCache[6])
			continue
		}
		if i == 7 && input.VisibilityDomain == PRE2VisibilityGame {
			values[i] = d.gameVisibility(t, input.Time, input.VisibilityPreF, &e.modelTrackCache[7])
			continue
		}
		values[i] = t.vector(input.Time, d.sequences, d.globals, [3]float32{static[i]})[0]
		if !p2finite(values[i]) {
			return p2err("发布发射轨道超过有限f32")
		}
	}
	// 原visibility只决定连续门；Squirt另由rate的0→正转换触发一次burst。
	e.flags &^= 1
	if values[7] > 0 && p.Squirt == 0 {
		e.flags |= 1
	}
	if variationWrite {
		e.parameters.variation = values[1]
	}
	if speedWrite {
		e.parameters.speed = values[0]
	}
	if rateWrite {
		if values[4] > 0 {
			if e.parameters.rate == 0 && p.Squirt != 0 {
				e.flags |= 0x20
			}
			e.parameters.rate = values[4]
		} else {
			e.parameters.rate = 0
		}
	}
	if gravityWrite {
		e.parameters.gravity = values[3]
	}
	if latitudeWrite {
		e.parameters.latitude = p2latitude(values[2])
	}
	if widthWrite {
		e.parameters.width = values[6]
	}
	if lengthWrite {
		e.parameters.length = values[5]
	}
	return nil
}
func (s *PRE2System) PublishParams(key PRE2ModelKey, input PRE2PublishInput) error {
	return s.publishParams(key, input, 0, false)
}

// PublishParamsUniformDelta以seconds统一发布该模型全部发射器，不消费input.Deltas。
func (s *PRE2System) PublishParamsUniformDelta(key PRE2ModelKey, input PRE2PublishInput, seconds float32) error {
	return s.publishParams(key, input, seconds, true)
}

func (s *PRE2System) publishParams(key PRE2ModelKey, input PRE2PublishInput, seconds float32, uniform bool) error {
	if s == nil {
		return p2err("系统未构造")
	}
	m := s.getModel(key)
	if m == nil || m.retired {
		return p2err("发布模型不在实际目录")
	}
	if uniform {
		if !p2finite(seconds) {
			return p2err("统一发布delta不是有限f32")
		}
	} else {
		if len(input.Deltas) != len(m.emitters) {
			return p2err("发布delta数量不完整")
		}
		for i, v := range input.Deltas {
			if v.SourceOrdinal != uint32(i) || !p2finite(v.Seconds) {
				return p2err("发布delta乱序或非有限")
			}
		}
	}
	if !validClassicNodeDomain(input.NodeDomain) || m.nodeDomainBound && m.nodeDomain != input.NodeDomain {
		return p2err("节点执行域无效或实例已绑定另一域")
	}
	if !validPRE2VisibilityDomain(input.VisibilityDomain) || m.visibilityDomainBound && m.visibilityDomain != input.VisibilityDomain {
		return p2err("显隐执行域无效或实例已绑定另一域")
	}
	newActive := 0
	for ordinal, id := range m.emitters {
		e := s.getEmitter(id)
		if e == nil {
			return p2err("模型物理slot已释放")
		}
		if e.resident {
			if err := s.checkResidentPublication(e); err != nil {
				return err
			}
			continue
		}
		delta := seconds
		if !uniform {
			delta = input.Deltas[ordinal].Seconds
		}
		if e.flags&0x800 == 0 && math.Abs(float64(delta)) >= math.Ldexp(1, -22) {
			newActive++
		}
	}
	// 半候选也保绑定，禁止前部写入后凭published=false切换策略。
	m = s.writableModel(key, m)
	m.nodeDomain, m.nodeDomainBound = input.NodeDomain, true
	m.visibilityDomain, m.visibilityDomainBound = input.VisibilityDomain, true
	if err := s.reserveDirectory(&s.active, newActive); err != nil {
		return err
	}
	stacks, err := m.definition.sampleNodes(input)
	if err != nil {
		return err
	}
	rotation, err := p2PublicationRotation, p2PublicationRotationErr
	if err != nil {
		return err
	}
	for _, ordinal := range m.definition.publicationOrder {
		e := s.writableEmitter(m.emitters[ordinal])
		if e == nil {
			return p2err("模型物理slot已释放")
		}
		e.nodeDomain = input.NodeDomain
		e.visibilityDomain = input.VisibilityDomain
		s.detachEmitterState(e)
		if err = e.publishProperties(input); err != nil {
			return err
		}
		pivotStack := classicMatrix48(stacks.stack(m.definition.plan.groups[ordinal][0]))
		world := p2multiply48(pivotStack, rotation)
		center := p2sortCenter(classicMatrix48(nativeNodeMatrix(input.ModelWorld)), m.definition.emitters[ordinal].public.SourcePivot)
		delta := seconds
		if !uniform {
			delta = input.Deltas[ordinal].Seconds
		}
		if err = s.publishNodeRuntime(e, world, center, delta); err != nil {
			return err
		}
	}
	m.time = input.Time
	m.published = true
	return nil
}

// 参数发布和单node回调共用原70AEE0后端状态转换，不重采时钟或祖先姿态。
func (s *PRE2System) publishNodeRuntime(e *pre2Emitter, world ClassicMatrix48, center [3]float32, delta float32) error {
	if e.resident {
		if err := s.checkResidentPublication(e); err != nil {
			return err
		}
	}
	s.detachEmitterState(e)
	e.world, e.sortCenter = world, center
	if e.resident {
		return s.publishResidentUpdate(e, delta)
	}
	if math.Abs(float64(delta)) < math.Ldexp(1, -22) {
		e.flags |= 0x80
		return nil
	}
	e.flags |= 0x40
	if err := s.stepEmitter(e, delta); err != nil {
		return err
	}
	if e.flags&0x800 == 0 {
		e.flags |= 0x800
		s.held = p2remove(s.held, e.id)
		s.active = append(s.active, e.id)
	}
	return nil
}

func p2zRotation(angle float32) (ClassicMatrix48, error) {
	sin, cos, err := p2sincos(angle)
	if err != nil {
		return ClassicMatrix48{}, err
	}
	oneMinusCos := p2store(p2sub(p2f(1), cos))
	return ClassicMatrix48{p2store(cos), p2store(sin), 0, -p2store(sin), p2store(cos), 0, 0, 0, p2store(p2add(p2f(oneMinusCos), cos))}, nil
}

// ShoreModelWorld沿5F13E0→466F30→4661D0→4BAAD0的单位scale模型WORLD。
// 这里只作原坐标数学，摄像机和Kaiju换轴仍由实际消费者各执行一次。
func ShoreModelWorld(position [3]float32, zRotation float32) ([16]float32, error) {
	if !nativeNodeFinite(position[:]...) || !p2finite(zRotation) {
		return [16]float32{}, p2err("岸浪模型WORLD输入非有限")
	}
	world := classicIdentity48()
	world[9], world[10], world[11] = position[0], position[1], position[2]
	if math.Abs(float64(zRotation)) >= float64(math.Float32frombits(0x34800000)) {
		rotation, err := p2zRotation(zRotation)
		if err != nil {
			return [16]float32{}, err
		}
		world = p2multiply48(world, rotation)
	}
	return [16]float32(classicMatrix16(world)), nil
}

// RepositionShoreModelWorld只重定位由同一不变旋转生成的岸浪WORLD，其余槽保持原位型。
// 旋转分支的三个平移乘积及前两次和均为正零，末次加法仍将负零位置变为正零。
func RepositionShoreModelWorld(world [16]float32, position [3]float32, zRotation float32) ([16]float32, error) {
	if !nativeNodeFinite(position[:]...) || !p2finite(zRotation) {
		return [16]float32{}, p2err("岸浪模型WORLD输入非有限")
	}
	if math.Abs(float64(zRotation)) >= float64(math.Float32frombits(0x34800000)) {
		for i, value := range position {
			world[12+i] = p2ieeeStore(float64(0) + float64(value))
		}
	} else {
		world[12], world[13], world[14] = position[0], position[1], position[2]
	}
	return world, nil
}

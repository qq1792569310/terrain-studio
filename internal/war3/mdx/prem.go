package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"unsafe"
)

const PREMCompilerABI uint32 = 1

// PREM一代发射器只持不可变源参数、七轨和共同根；粒子池与子实例归C运行态。
type PREMDefinitionInfo struct {
	Key, SourceSHA                                                                         ClassicDefinitionKey
	CompilerABI                                                                            uint32
	Format                                                                                 ClassicFormat
	Target                                                                                 ClassicTarget
	SourceVersion, EmitterCount                                                            uint32
	SequenceCount, CompiledSequenceCount, GlobalSequenceCount, CompiledGlobalSequenceCount uint32
	DefaultSequence                                                                        int32
	CameraDependent                                                                        bool
	Dependencies                                                                           ClassicDependencies
	RetainedBytes                                                                          uint64
}

// 静态值沿文件字段名；Flags为节点原字，0x8000=EmitterUsesMDL、0x10000=EmitterUsesTGA。
type PREMEmitter struct {
	Ordinal, NodeIndex, Flags                                   uint32
	Path                                                        string
	EmissionRate, Gravity, Longitude, Latitude, LifeSpan, Speed float32
}

// World为发射节点已接纳的War3 Z-up pivot锚定栈矩阵（已含实例World）：原6F77DB20 case4不减pivot，
// 1985F0出生点取栈顶·0即节点pivot所在世界点，初速同用其3×3；Visible取KPEV>0。
type PREMSample struct {
	Ordinal                                                     uint32
	World                                                       ClassicMatrix48
	EmissionRate, Gravity, Longitude, Latitude, LifeSpan, Speed float32
	Visible                                                     bool
}

type premEmitterDefinition struct {
	public PREMEmitter
	// 依次为KPEE/KPEG/KPLN/KPLT/KPEL/KPES/KPEV。
	tracks [7]*classicTrack
}

type PREMDefinition struct {
	info                   PREMDefinitionInfo
	emitters               []premEmitterDefinition
	sequences              []ClassicSequenceInfo
	globals, sourceGlobals []uint32
	nodePose               *NodePoseDefinition
	sampleResultBytes      uint64
	sampleWorkSteps        uint64
}

func (d *PREMDefinition) Info() PREMDefinitionInfo {
	if d == nil {
		return PREMDefinitionInfo{}
	}
	return d.info
}

func (d *PREMDefinition) Emitters() []PREMEmitter {
	if d == nil {
		return nil
	}
	out := make([]PREMEmitter, len(d.emitters))
	for i, e := range d.emitters {
		out[i] = e.public
	}
	return out
}

func (d *PREMDefinition) Sequences() []ClassicSequenceInfo {
	if d == nil {
		return nil
	}
	return append([]ClassicSequenceInfo(nil), d.sequences...)
}

func (d *PREMDefinition) NodePoseDefinition() *NodePoseDefinition {
	if d == nil {
		return nil
	}
	return d.nodePose
}

func compilePREMModel(m *Model, source ClassicDefinitionKey, sourceBytes uint64, options ClassicCompileOptions, shared *gameModelCompileShared) (*PREMDefinition, error) {
	rig, err := m.BuildLegacyEffectRig("PREM")
	if err != nil {
		return nil, err
	}
	d := &PREMDefinition{sequences: shared.sequences, globals: shared.globals, sourceGlobals: shared.sourceGlobals, nodePose: shared.nodePose}
	d.info = PREMDefinitionInfo{SourceSHA: source, CompilerABI: PREMCompilerABI, Format: options.Format, Target: options.Target, SourceVersion: m.SourceVersion, EmitterCount: uint32(len(m.ParticleEmitters)), SequenceCount: uint32(len(m.Sequences)), CompiledSequenceCount: uint32(len(m.Sequences) & 255), GlobalSequenceCount: uint32(len(m.GlobalSequences)), CompiledGlobalSequenceCount: uint32(len(m.GlobalSequences) & 255), DefaultSequence: shared.defaultSequence, CameraDependent: rig.CameraDependent}
	d.info.Dependencies = ClassicDependencies{PREM: true, PRE2: len(m.ParticleEmitters2) != 0, RIBB: len(m.RibbonEmitters) != 0, Attachments: len(m.Attachments) != 0, LocalLights: m.HasSceneLights(), Events: m.HasEventObjects(), Sounds: len(m.SoundEmitters) != 0 || len(m.Sounds) != 0}
	for _, index := range d.nodePose.order {
		flags := d.nodePose.nodes[index].flags
		d.info.Dependencies.CameraAnchored = d.info.Dependencies.CameraAnchored || flags&0x80 != 0
		d.info.Dependencies.Billboard = d.info.Dependencies.Billboard || flags&0x78 != 0
		d.info.Dependencies.DontInherit = d.info.Dependencies.DontInherit || flags&7 != 0
	}
	h := sha256.New()
	h.Write([]byte("game-prem-definition-v1"))
	h.Write(source[:])
	var keyBits [12]byte
	binary.LittleEndian.PutUint32(keyBits[:4], PREMCompilerABI)
	binary.LittleEndian.PutUint32(keyBits[4:8], uint32(options.Format))
	binary.LittleEndian.PutUint32(keyBits[8:], uint32(options.Target))
	h.Write(keyBits[:])
	h.Write(d.nodePose.info.Key[:])
	copy(d.info.Key[:], h.Sum(nil))
	sequences := m.Sequences[:d.info.CompiledSequenceCount]
	for ordinal, e := range m.ParticleEmitters {
		out := premEmitterDefinition{public: PREMEmitter{Ordinal: uint32(ordinal), NodeIndex: uint32(e.NodeIndex), Flags: m.Nodes[e.NodeIndex].Flags, Path: e.Path, EmissionRate: e.EmissionRate, Gravity: e.Gravity, Longitude: e.Longitude, Latitude: e.Latitude, LifeSpan: e.LifeSpan, Speed: e.Speed}}
		for n, track := range e.tracks() {
			out.tracks[n], err = compileClassicTrack(track, sequences, d.globals, 1, false)
			if err != nil {
				return nil, fmt.Errorf("PREM槽%d轨%d：%w", ordinal, n, err)
			}
		}
		d.emitters = append(d.emitters, out)
	}
	var ok bool
	d.sampleResultBytes, ok = ribMul(uint64(len(d.emitters)), uint64(unsafe.Sizeof(PREMSample{})))
	if !ok {
		return nil, ErrRibbonBudget
	}
	// 每槽一次world复制与七轨选键，键搜索另按实际compiled数计。
	d.sampleWorkSteps, ok = ribMul(uint64(len(d.emitters)), 7*128)
	if !ok {
		return nil, ErrRibbonBudget
	}
	for _, e := range d.emitters {
		for _, track := range e.tracks {
			if track == nil {
				continue
			}
			work, good := ribMul(uint64(track.compiledCount), 8)
			if good {
				d.sampleWorkSteps, good = ribAdd(d.sampleWorkSteps, work)
			}
			if !good {
				return nil, ErrRibbonBudget
			}
		}
	}
	d.info.RetainedBytes, ok = ribAdd(sourceBytes, uint64(sourceAssetRetainedBytes(reflect.ValueOf(d), make(map[sourceAssetVisit]bool))))
	if !ok {
		return nil, ErrRibbonBudget
	}
	return d, nil
}

func (d *PREMDefinition) SampleQuote() (resultBytes, workspaceBytes, workSteps uint64, err error) {
	if d == nil {
		return 0, 0, 0, fmt.Errorf("PREM定义为空")
	}
	workspace := uint64(unsafe.Sizeof(classicTrack{})) + uint64(unsafe.Sizeof(TrackWindow{})) + uint64(unsafe.Sizeof(ClassicSequenceInfo{})) + uint64(unsafe.Sizeof(ClassicMatrix48{})) + uint64(unsafe.Sizeof([4][4]float32{})) + uint64(unsafe.Sizeof([4]float32{}))
	return d.sampleResultBytes, workspace, d.sampleWorkSteps, nil
}

// Sample只借同源已发布Game pose；不自行Prepare、换轴、持时钟或积分粒子。
func (d *PREMDefinition) Sample(pose *NodePoseResult) ([]PREMSample, error) {
	if d == nil || pose == nil || pose.definition == nil {
		return nil, fmt.Errorf("PREM缺已发布共同pose")
	}
	if err := validateNodePose(pose, d.nodePose, ClassicNodeGameArithmetic, pose.info.Time, pose.info.InstanceWorld, pose.info.Camera); err != nil {
		return nil, fmt.Errorf("PREM共同pose：%w", err)
	}
	if pose.definition.info.Key != d.nodePose.info.Key || len(pose.body.globals) != len(d.globals) {
		return nil, fmt.Errorf("PREM共同pose根或GLBS正文不符")
	}
	out := make([]PREMSample, len(d.emitters))
	for i, e := range d.emitters {
		// 取栈顶S而非顶点矩阵S·T(−pivot)，否则出生点少一段R·S·pivot。
		world, err := pose.NodeStack(e.public.NodeIndex)
		if err != nil {
			return nil, fmt.Errorf("PREM槽%d：%w", i, err)
		}
		p := e.public
		out[i] = PREMSample{Ordinal: p.Ordinal, World: world,
			EmissionRate: d.trackValue(e.tracks[0], pose, p.EmissionRate), Gravity: d.trackValue(e.tracks[1], pose, p.Gravity),
			Longitude: d.trackValue(e.tracks[2], pose, p.Longitude), Latitude: d.trackValue(e.tracks[3], pose, p.Latitude),
			LifeSpan: d.trackValue(e.tracks[4], pose, p.LifeSpan), Speed: d.trackValue(e.tracks[5], pose, p.Speed),
			Visible: d.trackValue(e.tracks[6], pose, 1) > 0}
	}
	return out, nil
}

// 缺轨／compiled0／当前序列无键按V3政策取静态值（KPEV取1）；GLBS沿已接纳实际帧。
func (d *PREMDefinition) trackValue(track *classicTrack, pose *NodePoseResult, fallback float32) float32 {
	if track == nil || track.compiledCount == 0 {
		return fallback
	}
	time, sequences := pose.info.Time, d.sequences
	if track.global >= 0 {
		view := *track
		view.global = -1
		windows := [1]TrackWindow{{Count: len(track.keys)}}
		seqs := [1]ClassicSequenceInfo{{End: int32(d.globals[track.global])}}
		view.windows = windows[:]
		time = ClassicTime{Sequence: 0, FrameMS: int32(pose.body.globals[track.global])}
		track, sequences = &view, seqs[:]
	}
	a, b, delta, period, count := track.selectedPair(time, sequences, d.globals)
	if count == 0 {
		return fallback
	}
	if count == 1 {
		return a.Value[0]
	}
	den := b.Frame - a.Frame
	if den < 0 {
		den += period
	}
	step := den == 0
	var ratio float32
	if !step {
		ratio = float32(float32(delta) / float32(den))
	}
	return classicGameScalarValue(track.interpolation, a, b, ratio, step)
}

// PREMParticle对位原40B记录：+0寿命、+4起始龄、+8位置、+0x14速度；均为War3 Z-up世界值。
type PREMParticle struct {
	Life, StartAge     float32
	Position, Velocity [3]float32
}

// PREMCapacity对位原1990B0：(uint)((Rate×1.15)×LifeSpan)，非正或非有限为0。
func PREMCapacity(rate, life float32) uint64 {
	v := float32(float32(float64(rate)*1.15) * life)
	if !(v > 0) || math.IsInf(float64(v), 0) || v >= math.MaxUint32 {
		return 0
	}
	return uint64(v)
}

// PREMStep对位原198980：重力只作用世界Z，先位置后速度，全f32。
func PREMStep(p *PREMParticle, gravity, dt float32) {
	g := float32(-gravity)
	half := float32(float32(dt*dt) * 0.5)
	p.Position[0] = float32(float32(p.Velocity[0]*dt) + p.Position[0])
	p.Position[1] = float32(float32(p.Velocity[1]*dt) + p.Position[1])
	p.Position[2] = float32(float32(float32(g*half)+float32(p.Velocity[2]*dt)) + p.Position[2])
	p.Velocity[2] = float32(p.Velocity[2] + float32(g*dt))
}

// PREMSpawn对位原1985F0的出生次序：起始龄→两角→出生点/世界初速→起始龄预积分。
// unit每次消费一词共享随机并返回[0,1)；子实例与序列挑选由调用者随后完成。
func PREMSpawn(s PREMSample, dt float32, unit func() (float32, error)) (PREMParticle, error) {
	var p PREMParticle
	u, err := unit()
	if err != nil {
		return p, err
	}
	p.StartAge = float32(u * dt)
	if p.StartAge >= s.LifeSpan {
		p.StartAge = 0
	}
	p.Life = float32(s.LifeSpan - p.StartAge)
	w := s.World
	point := func(v [3]float32) (out [3]float32) {
		for axis := range out {
			first := float32(float32(w[axis]*v[0]) + float32(w[3+axis]*v[1]))
			out[axis] = float32(float32(first+float32(w[6+axis]*v[2])) + w[9+axis])
		}
		return
	}
	p.Position = point([3]float32{})
	// V3政策：两角沿V2对称展开[-x,x]，纬角取极角、经角取方位角；待原生证逐位实参。
	a, err := unit()
	if err != nil {
		return p, err
	}
	b, err := unit()
	if err != nil {
		return p, err
	}
	latitude := float32(float32(float32(s.Latitude*2)*a) - s.Latitude)
	longitude := float32(float32(float32(s.Longitude*2)*b) - s.Longitude)
	radial := float32(float32(math.Sin(float64(latitude))) * s.Speed)
	local := [3]float32{float32(float32(math.Cos(float64(longitude))) * radial), float32(float32(math.Sin(float64(longitude))) * radial), float32(float32(math.Cos(float64(latitude))) * s.Speed)}
	end := point(local)
	for axis := range p.Velocity {
		p.Velocity[axis] = float32(end[axis] - p.Position[axis])
	}
	PREMStep(&p, s.Gravity, p.StartAge)
	return p, nil
}

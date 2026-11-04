package mdx

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"reflect"
	"unsafe"
)

// LocalLightCompilerABI区分普通Game模型LITE消费者；DNC两槽沿原CompileDNCGame。
// 3：保留源Type的点光门；非0类型发布未归一化的负第三列方向。
const LocalLightCompilerABI uint32 = 3

type LocalLightDefinitionInfo struct {
	Key, SourceSHA  ClassicDefinitionKey
	CompilerABI     uint32
	Format          ClassicFormat
	Target          ClassicTarget
	LightCount      uint32
	DefaultSequence int32
	RetainedBytes   uint64
}

// LocalLightSample为War3 XYZ世界值；Type0为Point位置，其他类型的Vector为方向。
// Diffuse/Ambient已按原44B记录的字节色×强度/255发布，Intensity/AmbientIntensity另供选灯键。
type LocalLightSample struct {
	Ordinal                     uint32
	Point                       bool
	Vector                      [3]float32
	Diffuse, Ambient            [3]float32
	Intensity, AmbientIntensity float32
}

// 顺序沿DNC已审五个LIGHT caller：KLAV、KLAC、KLBC、KLAI、KLBI；KLAS/KLAE无原生reader（docs/377 B2）。
type localLightDefinition struct {
	node                        uint32
	pivot                       [3]float32
	color, ambientColor         [3]float32
	intensity, ambientIntensity float32
	tracks                      [5]*classicTrack
	point                       bool
}

// LocalLightDefinition只持不可变源LITE与共同节点根，不持实例状态或时钟。
type LocalLightDefinition struct {
	info              LocalLightDefinitionInfo
	lights            []localLightDefinition
	sequences         []ClassicSequenceInfo
	globals           []uint32
	nodePose          *NodePoseDefinition
	sampleResultBytes uint64
	sampleWorkSteps   uint64
}

func (d *LocalLightDefinition) Info() LocalLightDefinitionInfo {
	if d == nil {
		return LocalLightDefinitionInfo{}
	}
	return d.info
}

func (d *LocalLightDefinition) Sequences() []ClassicSequenceInfo {
	if d == nil {
		return nil
	}
	return append([]ClassicSequenceInfo(nil), d.sequences...)
}

func (d *LocalLightDefinition) NodePoseDefinition() *NodePoseDefinition {
	if d == nil {
		return nil
	}
	return d.nodePose
}

func compileLocalLightModel(m *Model, source ClassicDefinitionKey, options ClassicCompileOptions, shared *gameModelCompileShared) (*LocalLightDefinition, error) {
	d := &LocalLightDefinition{sequences: shared.sequences, globals: shared.globals, nodePose: shared.nodePose}
	d.info = LocalLightDefinitionInfo{SourceSHA: source, CompilerABI: LocalLightCompilerABI, Format: options.Format, Target: options.Target, LightCount: uint32(len(m.Lights)), DefaultSequence: shared.defaultSequence}
	h := sha256.New()
	h.Write([]byte("game-local-light-definition-v1"))
	h.Write(source[:])
	var bits [12]byte
	binary.LittleEndian.PutUint32(bits[:4], LocalLightCompilerABI)
	binary.LittleEndian.PutUint32(bits[4:8], uint32(options.Format))
	binary.LittleEndian.PutUint32(bits[8:], uint32(options.Target))
	h.Write(bits[:])
	h.Write(d.nodePose.info.Key[:])
	copy(d.info.Key[:], h.Sum(nil))
	compiled := m.Sequences[:len(m.Sequences)&255]
	for i, light := range m.Lights {
		if light.NodeIndex < 0 || light.NodeIndex >= len(m.Nodes) || light.NodeIndex >= len(m.Pivots) || !d.nodePose.needed[light.NodeIndex] {
			return nil, fmt.Errorf("LITE%d节点未入共同节点根", i)
		}
		// 原6F13D9C0写44B门控+4=(LITE.type==0)；非0类型沿77F1D0使用不含平移的方向。
		l := localLightDefinition{node: uint32(light.NodeIndex), pivot: m.Pivots[light.NodeIndex], color: light.Color, ambientColor: light.AmbientColor, intensity: light.Intensity, ambientIntensity: light.AmbientIntensity, point: light.Type == 0}
		for k, t := range [5]*Track{light.VisibilityTrack, light.ColorTrack, light.AmbientColorTrack, light.IntensityTrack, light.AmbientIntensityTrack} {
			dim := 1
			if k == 1 || k == 2 {
				dim = 3
			}
			var err error
			l.tracks[k], err = compileClassicTrack(t, compiled, d.globals, dim, false)
			if err != nil {
				return nil, fmt.Errorf("LITE%d轨道：%w", i, err)
			}
		}
		d.lights = append(d.lights, l)
	}
	var ok bool
	d.sampleResultBytes, ok = ribMul(uint64(len(d.lights)), uint64(unsafe.Sizeof(LocalLightSample{})))
	if !ok {
		return nil, ErrRibbonBudget
	}
	d.sampleWorkSteps, ok = ribMul(uint64(len(d.lights)), 160)
	if !ok {
		return nil, ErrRibbonBudget
	}
	for _, l := range d.lights {
		for _, t := range l.tracks {
			if t != nil {
				d.sampleWorkSteps, ok = ribAdd(d.sampleWorkSteps, uint64(t.compiledCount)*8)
				if !ok {
					return nil, ErrRibbonBudget
				}
			}
		}
	}
	// 混源共同根由同次聚合的其它定义计入；纯LIGHT没有其它承担者，连同SEQS/GLBS补入一份共同根。
	d.info.RetainedBytes = uint64(unsafe.Sizeof(*d)) + uint64(sourceAssetRetainedBytes(reflect.ValueOf(d.lights), make(map[sourceAssetVisit]bool)))
	if len(m.Geosets)+len(m.ParticleEmitters2)+len(m.RibbonEmitters)+len(m.Attachments)+len(m.ParticleEmitters)+len(m.Events) == 0 {
		d.info.RetainedBytes, ok = ribAdd(d.info.RetainedBytes, shared.nodePose.Info().RetainedBytes)
		if !ok {
			return nil, ErrRibbonBudget
		}
	}
	return d, nil
}

func (d *LocalLightDefinition) SampleQuote() (resultBytes, workSteps uint64, err error) {
	if d == nil {
		return 0, 0, fmt.Errorf("LITE定义为空")
	}
	return d.sampleResultBytes, d.sampleWorkSteps, nil
}

// Sample只借同源已接纳pose，按当前时刻无状态采样；可见性<=0的灯不进入结果。
func (d *LocalLightDefinition) Sample(pose *NodePoseResult) ([]LocalLightSample, error) {
	if d == nil || pose == nil || pose.definition == nil || pose.body == nil {
		return nil, fmt.Errorf("LITE缺已发布共同pose")
	}
	if pose.definition.info.Key != d.nodePose.info.Key || len(pose.body.globals) != len(d.globals) {
		return nil, fmt.Errorf("LITE共同pose根或GLBS正文不符")
	}
	out := make([]LocalLightSample, 0, len(d.lights))
	for i, l := range d.lights {
		if d.scalar(l.tracks[0], pose, 1) <= 0 {
			continue
		}
		world, err := pose.NodeWorld(l.node)
		if err != nil {
			return nil, fmt.Errorf("LITE%d：%w", i, err)
		}
		var diffuseRGB, ambientRGB [3]byte
		for c := range diffuseRGB {
			diffuseRGB[c], ambientRGB[c] = staticLightColorByte(l.color[c]), staticLightColorByte(l.ambientColor[c])
		}
		// 动画KLAC/KLBC键为BGR，沿77EFE0量化；静态值为RGB。
		if v, ok := d.vector(l.tracks[1], pose); ok {
			for c := range diffuseRGB {
				diffuseRGB[c] = animatedGameLightColorByte(v[2-c])
			}
		}
		if v, ok := d.vector(l.tracks[2], pose); ok {
			for c := range ambientRGB {
				ambientRGB[c] = animatedGameLightColorByte(v[2-c])
			}
		}
		sample := LocalLightSample{Ordinal: uint32(i), Point: l.point, Intensity: max(0, d.scalar(l.tracks[3], pose, l.intensity)), AmbientIntensity: max(0, d.scalar(l.tracks[4], pose, l.ambientIntensity))}
		sample.Diffuse = dncPublishedRGB(diffuseRGB, sample.Intensity)
		sample.Ambient = dncPublishedRGB(ambientRGB, sample.AmbientIntensity)
		if l.point {
			for a := 0; a < 3; a++ {
				sample.Vector[a] = float32(float64(world[a])*float64(l.pivot[0]) + float64(world[3+a])*float64(l.pivot[1]) + float64(world[6+a])*float64(l.pivot[2]) + float64(world[9+a]))
			}
		} else {
			// 原mode1只清平移；保留第三列的长度，不加pivot或额外归一化。
			sample.Vector = [3]float32{-world[6], -world[7], -world[8]}
		}
		// Game节点算术在退化输入下可合法产出NaN世界（如锁Z父遇相机水平投影为零、零scale列经DontInheritScale归一）；
		// 该灯不发布，不让单灯拖垮整帧，几何侧沿原非有限顶点裁除。
		if !classicFinite(sample.Vector[:]...) || !classicFinite(sample.Diffuse[:]...) || !classicFinite(sample.Ambient[:]...) || !classicFinite(sample.Intensity, sample.AmbientIntensity) {
			continue
		}
		out = append(out, sample)
	}
	return out, nil
}

// 全局轨取已接纳GLBS槽的实际帧，局部轨取pose本次时刻；与ATCH KATV读取一致。
func (d *LocalLightDefinition) trackAt(track *classicTrack, pose *NodePoseResult) (*classicTrack, ClassicTime, []ClassicSequenceInfo) {
	if track.global < 0 {
		return track, pose.info.Time, d.sequences
	}
	view := *track
	view.global = -1
	view.windows = []TrackWindow{{Count: len(track.keys)}}
	return &view, ClassicTime{Sequence: 0, FrameMS: int32(pose.body.globals[track.global])}, []ClassicSequenceInfo{{End: int32(d.globals[track.global])}}
}

func (d *LocalLightDefinition) scalar(track *classicTrack, pose *NodePoseResult, fallback float32) float32 {
	if track == nil || track.compiledCount == 0 {
		return fallback
	}
	view, time, sequences := d.trackAt(track, pose)
	a, b, delta, period, count := view.selectedPair(time, sequences, d.globals)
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
	var ratio float32
	if den != 0 {
		ratio = float32(float32(delta) / float32(den))
	}
	return classicGameScalarValue(view.interpolation, a, b, ratio, den == 0)
}

func (d *LocalLightDefinition) vector(track *classicTrack, pose *NodePoseResult) ([3]float32, bool) {
	if track == nil || track.compiledCount == 0 {
		return [3]float32{}, false
	}
	view, time, sequences := d.trackAt(track, pose)
	if a, _, _, _, count := view.selectedPair(time, sequences, d.globals); a == nil || count == 0 {
		return [3]float32{}, false
	}
	return view.vector(time, sequences, d.globals, [3]float32{}), true
}

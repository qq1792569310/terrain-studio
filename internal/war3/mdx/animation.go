package mdx

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"
)

type Sequence struct {
	Name       string       `json:"name"`
	Start      uint32       `json:"start"`
	End        uint32       `json:"end"`
	NonLooping bool         `json:"nonLooping"`
	Flags      uint32       `json:"flags"`
	Rarity     float32      `json:"rarity"`
	Extent     *ModelExtent `json:"extent,omitempty"`
}

// PreviewPose separates sequence time from elapsed global-sequence time. At a
// Stand start (e.g. frame 3000), a global sequence still starts at elapsed=0.
type PreviewPose struct {
	Sequence   int
	Name       string
	Frame      int64
	Start, End int64
	Elapsed    uint32
}

type TrackKey struct {
	Frame     int32      `json:"frame"`
	Value     [4]float32 `json:"value"` // xyz or quaternion xyzw; scalar uses x.
	InTan     [4]float32 `json:"inTan"`
	OutTan    [4]float32 `json:"outTan"`
	TextureID int32      `json:"textureId"`
}

type Track struct {
	Interpolation    uint32     `json:"interpolation"`
	GlobalSequence   int32      `json:"globalSequence"`
	Dimensions       int        `json:"dimensions"`
	Integer          bool       `json:"integer"`
	Keys             []TrackKey `json:"keys"`
	nativeWindows    []TrackWindow
	nativeKeys       []TrackKey
	nativeBound      bool
	nativeModelBound bool
}

type GeosetAnimation struct {
	GeosetID               int32
	Alpha                  float32
	Flags                  uint32
	Color                  [3]float32
	AlphaTrack, ColorTrack *Track
}

type GeosetAppearance struct {
	Alpha   float32
	Color   [3]float32
	Visible bool
}

// Chunk order is not guaranteed; references can only be checked after GLBS and
// all track-bearing chunks have been read. Material fallback stays visible.
func (m *Model) validateGlobalTrackReferences() {
	check := func(label string, track *Track, skin bool) {
		if track == nil || track.GlobalSequence < 0 || int64(track.GlobalSequence) < int64(len(m.GlobalSequences)) {
			return
		}
		err := fmt.Errorf("%s 的全局序列 %d 越界（GLBS 数量 %d）", label, track.GlobalSequence, len(m.GlobalSequences))
		if skin {
			if m.skinError == nil {
				m.skinError = err
			}
		} else {
			m.Warnings = append(m.Warnings, err.Error()+"，该轨道使用默认值")
		}
	}
	for i, n := range m.Nodes {
		check(fmt.Sprintf("节点 %d KGTR", i), n.Translation, true)
		check(fmt.Sprintf("节点 %d KGRT", i), n.Rotation, true)
		check(fmt.Sprintf("节点 %d KGSC", i), n.Scaling, true)
	}
	for i, mat := range m.Materials {
		for j, layer := range mat.Layers {
			check(fmt.Sprintf("材质 %d 层 %d KMTA", i, j), layer.AlphaTrack, false)
			check(fmt.Sprintf("材质 %d 层 %d KMTF", i, j), layer.TextureTrack, false)
		}
	}
	for i, geo := range m.GeosetAnimations {
		check(fmt.Sprintf("GEOA %d KGAO", i), geo.AlphaTrack, false)
		check(fmt.Sprintf("GEOA %d KGAC", i), geo.ColorTrack, false)
	}
}

func (m *Model) PreviewPose() PreviewPose {
	index := -1
	for i, sequence := range m.Sequences {
		if strings.EqualFold(strings.TrimSpace(sequence.Name), "Stand") {
			index = i
			break
		}
	}
	if index < 0 {
		for i, sequence := range m.Sequences {
			name := strings.ToLower(strings.TrimSpace(sequence.Name))
			if strings.HasPrefix(name, "stand ") || strings.HasPrefix(name, "stand-") {
				index = i
				break
			}
		}
	}
	if index < 0 && len(m.Sequences) > 0 {
		index = 0
	}
	return m.SequencePose(index)
}

func (m *Model) SequencePose(index int) PreviewPose {
	m.bindNativeTrackWindows()
	pose := PreviewPose{Sequence: -1}
	if index >= 0 && index < len(m.Sequences) {
		sequence := m.Sequences[index]
		pose = PreviewPose{Sequence: index, Name: sequence.Name, Frame: int64(int32(sequence.Start)), Start: int64(int32(sequence.Start)), End: int64(int32(sequence.End))}
	}
	return pose
}

func (m *Model) SampleLayer(layer Layer, pose PreviewPose) Layer {
	bindNativeTrack(layer.AlphaTrack, m.Sequences, true)
	bindNativeTrack(layer.TextureTrack, m.Sequences, true)
	if nativeCompiledKeyCount(layer.AlphaTrack) > 0 {
		// 已编译轨道在当前动作窗口无键时用默认1；零compiled count则保作者静态alpha。
		layer.Alpha = layer.AlphaTrack.Sample(pose, m.GlobalSequences, [3]float32{1})[0]
	}
	if layer.TextureTrack != nil {
		if key, _, _ := layer.TextureTrack.keyPair(pose, m.GlobalSequences); key != nil {
			layer.TextureID = key.TextureID
		}
	}
	return layer
}

func (m *Model) SampleGeoset(geosetID int, pose PreviewPose) GeosetAppearance {
	m.bindNativeTrackWindows()
	out := GeosetAppearance{Alpha: 1, Color: [3]float32{1, 1, 1}, Visible: true}
	for _, animation := range m.GeosetAnimations {
		if int(animation.GeosetID) != geosetID {
			continue
		}
		out.Alpha = animation.Alpha
		if nativeCompiledKeyCount(animation.AlphaTrack) > 0 {
			out.Alpha = animation.AlphaTrack.Sample(pose, m.GlobalSequences, [3]float32{1})[0]
		}
		if animation.Flags&2 != 0 {
			out.Color = animation.Color
			if animation.ColorTrack != nil {
				out.Color = animation.ColorTrack.Sample(pose, m.GlobalSequences, animation.Color)
			}
		}
		out.Visible = ClassicAlphaByte(out.Alpha) != 0
		return out
	}
	return out
}

// Sample 按原编译窗口与循环键对采样，不修改作者源键；首键之前允许负插值比例。
func (track *Track) Sample(pose PreviewPose, globals []uint32, fallback [3]float32) [3]float32 {
	a, b, t := track.keyPair(pose, globals)
	if a == nil {
		return fallback
	}
	if b == nil || track.Interpolation == 0 {
		return [3]float32{a.Value[0], a.Value[1], a.Value[2]}
	}
	var out [3]float32
	for i := 0; i < min(track.Dimensions, 3); i++ {
		av, bv := float64(a.Value[i]), float64(b.Value[i])
		var v float64
		switch track.Interpolation {
		case 1:
			v = av + (bv-av)*t
		case 2:
			t2, t3 := t*t, t*t*t
			v = (2*t3-3*t2+1)*av + (t3-2*t2+t)*float64(a.OutTan[i]) + (-2*t3+3*t2)*bv + (t3-t2)*float64(b.InTan[i])
		case 3:
			s := 1 - t
			v = s*s*s*av + 3*s*s*t*float64(a.OutTan[i]) + 3*s*t*t*float64(b.InTan[i]) + t*t*t*bv
		}
		out[i] = float32(v)
	}
	return out
}

func (track *Track) keyPair(pose PreviewPose, globals []uint32) (a, b *TrackKey, t float64) {
	return track.nativeKeyPair(pose, globals)
}

func parseSequences(model *Model, body []byte) error {
	if len(body)%132 != 0 {
		return fmt.Errorf("mdx: SEQS 长度 %d 不是 132 的整数倍", len(body))
	}
	for off := 0; off < len(body); off += 132 {
		start, end := binary.LittleEndian.Uint32(body[off+80:]), binary.LittleEndian.Uint32(body[off+84:])
		if int32(end) < int32(start) {
			return fmt.Errorf("mdx: SEQS 动作区间 %d..%d 非法", start, end)
		}
		if start > math.MaxInt32 || end > math.MaxInt32 {
			model.Warnings = append(model.Warnings, fmt.Sprintf("动作 %s 的预览区间按有符号帧解释为 %d..%d", cString(body[off:off+80]), int32(start), int32(end)))
		}
		rarityBits := binary.LittleEndian.Uint32(body[off+96:])
		rarity := math.Float32frombits(rarityBits)
		if math.IsNaN(float64(rarity)) || math.IsInf(float64(rarity), 0) {
			err := fmt.Errorf("SEQS %d 的 rarity 非有限数（bits=0x%08x）", len(model.Sequences), rarityBits)
			if model.sequenceRarityError == nil {
				model.sequenceRarityError = err
			}
			model.Warnings = append(model.Warnings, err.Error()+"，几何/灯光序列使用0兼容值，依赖 rarity 的随机序列选择不可用")
			rarity = 0
		}
		flags := binary.LittleEndian.Uint32(body[off+92:])
		extent := &ModelExtent{Radius: math.Float32frombits(binary.LittleEndian.Uint32(body[off+104:]))}
		for axis := 0; axis < 3; axis++ {
			extent.Minimum[axis] = math.Float32frombits(binary.LittleEndian.Uint32(body[off+108+axis*4:]))
			extent.Maximum[axis] = math.Float32frombits(binary.LittleEndian.Uint32(body[off+120+axis*4:]))
		}
		model.Sequences = append(model.Sequences, Sequence{Name: cString(body[off : off+80]), Start: start, End: end, NonLooping: flags&1 != 0, Flags: flags, Rarity: rarity, Extent: extent})
	}
	return nil
}

func parseGeosetAnimations(model *Model, body []byte) error {
	for off := 0; off < len(body); {
		if len(body)-off < 28 {
			return fmt.Errorf("mdx: GEOA 固定头不完整")
		}
		size := uint64(binary.LittleEndian.Uint32(body[off:]))
		if size < 28 || size > uint64(len(body)-off) {
			return fmt.Errorf("mdx: GEOA 长度 %d 越界", size)
		}
		end := off + int(size)
		alpha, err := floats(body[off+4:off+8], 1)
		if err != nil {
			return fmt.Errorf("mdx: GEOA alpha: %w", err)
		}
		color, err := floats(body[off+12:off+24], 3)
		if err != nil {
			return fmt.Errorf("mdx: GEOA color: %w", err)
		}
		tracks, err := parseTracks(body[off+28:end], map[string]int{"KGAO": 1, "KGAC": 3})
		if err != nil {
			return fmt.Errorf("mdx: GEOA: %w", err)
		}
		// 静态GEOA的wire为RGB，在源边界归一为既有typed BGR；KGAC保原轨道顺序。
		animation := GeosetAnimation{Alpha: alpha[0], Flags: binary.LittleEndian.Uint32(body[off+8:]), Color: [3]float32{color[2], color[1], color[0]}, GeosetID: int32(binary.LittleEndian.Uint32(body[off+24:])), AlphaTrack: tracks["KGAO"], ColorTrack: tracks["KGAC"]}
		model.GeosetAnimations = append(model.GeosetAnimations, animation)
		off = end
	}
	return nil
}

func parseTracks(body []byte, allowed map[string]int) (map[string]*Track, error) {
	return parseTracksWithBudget(body, allowed, -1)
}

// 非负边界在分配前检查；正常调用只约束数组字节的int表示，原轨道文件count/stride边界保持。
func parseTracksWithBudget(body []byte, allowed map[string]int, keyBudget int) (map[string]*Track, error) {
	return parseTracksWithWire(body, allowed, keyBudget, false)
}

// 只由真实RIBB属性区传入原生策略，整数材质轨与其他区域沿旧布局。
func nativeKRTX8Track(nativeRIBB bool, tag string, mode uint32) bool {
	return nativeRIBB && tag == "KRTX" && mode >= 2
}

func parseTracksWithWire(body []byte, allowed map[string]int, keyBudget int, nativeRIBB bool) (map[string]*Track, error) {
	tracks := map[string]*Track{}
	keys := uint64(0)
	for off := 0; off < len(body); {
		if len(body)-off < 16 {
			return nil, fmt.Errorf("动画轨道头不完整")
		}
		tag := string(body[off : off+4])
		dimensions, ok := allowed[tag]
		if !ok {
			return nil, fmt.Errorf("不支持的动画轨道 %q", tag)
		}
		count := uint64(binary.LittleEndian.Uint32(body[off+4:]))
		interpolation := binary.LittleEndian.Uint32(body[off+8:])
		global := int32(binary.LittleEndian.Uint32(body[off+12:]))
		if interpolation > 3 || global < -1 {
			return nil, fmt.Errorf("%s 的插值类型或全局序列 ID 非法", tag)
		}
		stride := 4 + dimensions*4
		nativeKRTX8 := nativeKRTX8Track(nativeRIBB, tag, interpolation)
		if interpolation > 1 && !nativeKRTX8 {
			stride += dimensions * 8
		}
		off += 16
		if count == 0 || count > uint64((len(body)-off)/stride) || count > uint64(MaxAnimationKeys) {
			return nil, fmt.Errorf("%s 关键帧数量 %d 非法或越界", tag, count)
		}
		keys += count
		if keyBudget >= 0 && keys > uint64(keyBudget) {
			return nil, fmt.Errorf("%s 关键帧超过调用者声明的剩余元素边界 %d", tag, keyBudget)
		}
		track := &Track{Interpolation: interpolation, GlobalSequence: global, Dimensions: dimensions, Integer: tag == "KMTF" || tag == "KRTX", Keys: make([]TrackKey, int(count))}
		for i := range track.Keys {
			key := &track.Keys[i]
			key.Frame = int32(binary.LittleEndian.Uint32(body[off:]))
			off += 4
			for _, dest := range []*[4]float32{&key.Value, &key.InTan, &key.OutTan} {
				if dest != &key.Value && (interpolation < 2 || nativeKRTX8) {
					break
				}
				for component := 0; component < dimensions; component++ {
					bits := binary.LittleEndian.Uint32(body[off:])
					off += 4
					if track.Integer {
						if dest == &key.Value {
							key.TextureID = int32(bits)
						}
						continue
					}
					value := math.Float32frombits(bits)
					if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
						return nil, fmt.Errorf("%s 关键帧 %d 含非有限数", tag, i)
					}
					dest[component] = value
				}
			}
		}
		if _, duplicate := tracks[tag]; duplicate {
			return nil, fmt.Errorf("重复动画轨道 %s", tag)
		}
		tracks[tag] = track
	}
	return tracks, nil
}

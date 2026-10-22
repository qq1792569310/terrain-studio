package mdx

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// ParticleEmitter2 preserves the classic PRE2 record. It describes an emitter;
// it does not claim that a renderer supports every flag or simulation branch.
// NodeIndex addresses Model.Nodes/Pivots in the shared file encounter order.
type ParticleEmitter2 struct {
	NodeIndex    int     `json:"nodeIndex"`
	Speed        float32 `json:"speed"`
	Variation    float32 `json:"variation"`
	Latitude     float32 `json:"latitude"`
	Gravity      float32 `json:"gravity"`
	LifeSpan     float32 `json:"lifeSpan"`
	EmissionRate float32 `json:"emissionRate"`
	// Native 1.27 and MDL round trips name file +24/KP2N Length and
	// +28/KP2W Width. mdx-m3-viewer's parser uses the opposite names.
	Length            float32       `json:"length"`
	Width             float32       `json:"width"`
	FilterMode        uint32        `json:"filterMode"` // PRE2 numbering; distinct from MDX material FilterMode.
	Rows              uint32        `json:"rows"`
	Columns           uint32        `json:"columns"`
	HeadOrTail        uint32        `json:"headOrTail"`
	TailLength        float32       `json:"tailLength"`
	TimeMiddle        float32       `json:"timeMiddle"`
	SegmentColors     [3][3]float32 `json:"segmentColors"` // File RGB order; only the MDL text boundary reverses it.
	SegmentAlphas     [3]uint8      `json:"segmentAlphas"`
	SegmentScaling    [3]float32    `json:"segmentScaling"`
	HeadIntervals     [2][3]uint32  `json:"headIntervals"` // Life and decay intervals: first, last, repeats.
	TailIntervals     [2][3]uint32  `json:"tailIntervals"`
	TextureID         int32         `json:"textureId"`
	Squirt            uint32        `json:"squirt"`
	PriorityPlane     int32         `json:"priorityPlane"`
	ReplaceableID     uint32        `json:"replaceableId"`
	SpeedTrack        *Track        `json:"speedTrack,omitempty"`
	VariationTrack    *Track        `json:"variationTrack,omitempty"`
	LatitudeTrack     *Track        `json:"latitudeTrack,omitempty"`
	GravityTrack      *Track        `json:"gravityTrack,omitempty"`
	EmissionRateTrack *Track        `json:"emissionRateTrack,omitempty"`
	LengthTrack       *Track        `json:"lengthTrack,omitempty"`
	WidthTrack        *Track        `json:"widthTrack,omitempty"`
	VisibilityTrack   *Track        `json:"visibilityTrack,omitempty"`
}

const MaxParticleEmitters2 = math.MaxInt32 // 与节点int32索引表示一致，不设查看器预算。

var ErrNoParticleEmitters = errors.New("mdx: 模型没有 PRE2 粒子发射器")

// 独立资源分派器解析完成后，效果选择仍须拒绝不能产生原经典权重的rarity。
func (m *Model) SequenceRarityError() error { return m.sequenceRarityError }

// HasParticleEmitters2 includes malformed nonempty PRE2 records so a mixed
// source cannot silently be reported as mesh-only after optional parsing fails.
func (m *Model) HasParticleEmitters2() bool {
	return m != nil && (m.particleDeclared || len(m.ParticleEmitters2) > 0)
}

// ParseEffect accepts classic PRE2 models with or without GEOS. Parse retains
// its geometry-only ErrNoGeometry contract. A HELP-only model is not an effect.
func ParseEffect(data []byte) (*Model, error) {
	m, err := parseModel(data)
	if err != nil {
		return nil, err
	}
	// Only weighted effect playback consumes rarity. Ordinary placed emitters
	// share their model's selected sequence and do not require random weights.
	if m.sequenceRarityError != nil {
		return nil, m.sequenceRarityError
	}
	if _, err := m.BuildParticleRig(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Model) recordParticleError(err error) {
	if m.particleError == nil {
		m.particleError = err
	}
	m.Warnings = append(m.Warnings, fmt.Sprintf("PRE2 粒子不可用，保留独立几何体：%v", err))
}

func parseParticleEmitters2(m *Model, body []byte, firstNode int) error {
	// parseNodes already validated record and generic-node inclusive sizes.
	for off, nodeIndex := 0, firstNode; off < len(body); nodeIndex++ {
		index := len(m.ParticleEmitters2)
		if index >= MaxParticleEmitters2 {
			return fmt.Errorf("PRE2 数量超出int32节点索引表示")
		}
		end := off + int(binary.LittleEndian.Uint32(body[off:]))
		base := off + 4 + int(binary.LittleEndian.Uint32(body[off+4:]))
		if end-base < 171 {
			return fmt.Errorf("PRE2 %d 固定属性截断：%d 字节，需171", index, end-base)
		}
		p := body[base : base+171]
		prefix, err := floats(p[:32], 1)
		if err != nil {
			return fmt.Errorf("PRE2 %d 属性: %w", index, err)
		}
		timing, err := floats(p[48:56], 1)
		if err != nil {
			return fmt.Errorf("PRE2 %d 尾长/中点: %w", index, err)
		}
		colors, err := floats(p[56:92], 3)
		if err != nil {
			return fmt.Errorf("PRE2 %d 颜色: %w", index, err)
		}
		// segmentAlpha is exactly THREE bytes: following floats are unaligned.
		scaling, err := floats(p[95:107], 1)
		if err != nil {
			return fmt.Errorf("PRE2 %d 大小: %w", index, err)
		}
		tracks, err := parseTracksWithBudget(body[base+171:end], map[string]int{"KP2S": 1, "KP2R": 1, "KP2L": 1, "KP2G": 1, "KP2E": 1, "KP2N": 1, "KP2W": 1, "KP2V": 1}, MaxAnimationKeys-m.particleKeys)
		if err != nil {
			return fmt.Errorf("PRE2 %d 轨道: %w", index, err)
		}
		e := ParticleEmitter2{NodeIndex: nodeIndex, Speed: prefix[0], Variation: prefix[1], Latitude: prefix[2], Gravity: prefix[3], LifeSpan: prefix[4], EmissionRate: prefix[5], Length: prefix[6], Width: prefix[7],
			FilterMode: binary.LittleEndian.Uint32(p[32:]), Rows: binary.LittleEndian.Uint32(p[36:]), Columns: binary.LittleEndian.Uint32(p[40:]), HeadOrTail: binary.LittleEndian.Uint32(p[44:]),
			TailLength: timing[0], TimeMiddle: timing[1], TextureID: int32(binary.LittleEndian.Uint32(p[155:])), Squirt: binary.LittleEndian.Uint32(p[159:]), PriorityPlane: int32(binary.LittleEndian.Uint32(p[163:])), ReplaceableID: binary.LittleEndian.Uint32(p[167:]),
			SpeedTrack: tracks["KP2S"], VariationTrack: tracks["KP2R"], LatitudeTrack: tracks["KP2L"], GravityTrack: tracks["KP2G"], EmissionRateTrack: tracks["KP2E"], LengthTrack: tracks["KP2N"], WidthTrack: tracks["KP2W"], VisibilityTrack: tracks["KP2V"]}
		for i := 0; i < 3; i++ {
			e.SegmentColors[i] = [3]float32{colors[3*i], colors[3*i+1], colors[3*i+2]}
			e.SegmentAlphas[i] = p[92+i]
			e.SegmentScaling[i] = scaling[i]
		}
		for interval := 0; interval < 2; interval++ {
			for component := 0; component < 3; component++ {
				e.HeadIntervals[interval][component] = binary.LittleEndian.Uint32(p[107+interval*12+component*4:])
				e.TailIntervals[interval][component] = binary.LittleEndian.Uint32(p[131+interval*12+component*4:])
			}
		}
		for _, track := range tracks {
			m.particleKeys += len(track.Keys)
		}
		m.ParticleEmitters2 = append(m.ParticleEmitters2, e)
		off = end
	}
	return nil
}

func (e *ParticleEmitter2) tracks() []*Track {
	return []*Track{e.SpeedTrack, e.VariationTrack, e.LatitudeTrack, e.GravityTrack, e.EmissionRateTrack, e.LengthTrack, e.WidthTrack, e.VisibilityTrack}
}

func (m *Model) validateParticleReferences() {
	if m.particleError != nil {
		return
	}
	for i, e := range m.ParticleEmitters2 {
		// The native creation path reads TEXS[textureId] even for replaceable
		// emitters; replaceableId does not legalize -1 or an invalid TEXS index.
		if e.TextureID < 0 || int64(e.TextureID) >= int64(len(m.Textures)) {
			m.recordParticleError(fmt.Errorf("PRE2 %d 贴图索引 %d 越界", i, e.TextureID))
			return
		}
		for _, track := range e.tracks() {
			if track != nil && (track.GlobalSequence < -1 || int64(track.GlobalSequence) >= int64(len(m.GlobalSequences))) {
				m.recordParticleError(fmt.Errorf("PRE2 %d 全局序列 %d 越界", i, track.GlobalSequence))
				return
			}
		}
	}
}

type ParticleRig struct {
	Nodes           []AnimationNode
	EmitterGroups   [][]uint32 // One {NodeIndex} per emitter; same order as ParticleEmitters2.
	CameraDependent bool
}

// BuildParticleRig validates only emitter transforms and their ancestors. Its
// groups can be sampled by SampleSkinPalette; identity InstanceWorld requests
// model-space transforms. It neither simulates particles nor samples UV frames.
func (m *Model) BuildParticleRig() (*ParticleRig, error) {
	if m.nodeParseError != nil {
		return nil, m.nodeParseError
	}
	if m.particleError != nil {
		return nil, m.particleError
	}
	if len(m.ParticleEmitters2) == 0 {
		return nil, ErrNoParticleEmitters
	}
	if len(m.Nodes) > MaxAnimationNodes || len(m.ParticleEmitters2) > MaxParticleEmitters2 {
		return nil, fmt.Errorf("mdx: 粒子节点/发射器数量超出int32索引表示")
	}
	rig := &ParticleRig{Nodes: m.AnimationNodes()}
	needed := make([]bool, len(m.Nodes))
	budget := animationTrackBudget{globals: m.GlobalSequences}
	for i, e := range m.ParticleEmitters2 {
		if e.NodeIndex < 0 || e.NodeIndex >= len(m.Nodes) {
			return nil, fmt.Errorf("PRE2 %d 节点索引 %d 越界", i, e.NodeIndex)
		}
		if e.TextureID < 0 || int64(e.TextureID) >= int64(len(m.Textures)) {
			return nil, fmt.Errorf("PRE2 %d 贴图索引 %d 越界", i, e.TextureID)
		}
		needed[e.NodeIndex] = true
		rig.EmitterGroups = append(rig.EmitterGroups, []uint32{uint32(e.NodeIndex)})
		for _, track := range e.tracks() {
			if err := budget.check(track); err != nil {
				return nil, fmt.Errorf("PRE2 %d: %w", i, err)
			}
		}
	}
	required, camera, err := m.validateNodeHierarchy(needed)
	if err != nil {
		return nil, err
	}
	rig.CameraDependent = camera
	for _, index := range required {
		n := m.Nodes[index]
		for _, track := range []*Track{n.Translation, n.Rotation, n.Scaling} {
			if err := budget.check(track); err != nil {
				return nil, fmt.Errorf("粒子节点 %d: %w", index, err)
			}
		}
	}
	return rig, nil
}

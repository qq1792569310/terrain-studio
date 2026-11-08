package mdx

import (
	"encoding/binary"
	"fmt"
	"math"
)

// PREM 文件属性与运行时对象分开；路径、单位和轨道保持经典源值。
// 文件布局依据原 1.27 读取器 834630/834910，不从 PRE2 的字段位置推导。
type ParticleEmitter struct {
	NodeIndex         int     `json:"nodeIndex"`
	EmissionRate      float32 `json:"emissionRate"`
	Gravity           float32 `json:"gravity"`
	Longitude         float32 `json:"longitude"`
	Latitude          float32 `json:"latitude"`
	Path              string  `json:"path"`
	LifeSpan          float32 `json:"lifeSpan"`
	Speed             float32 `json:"speed"`
	EmissionRateTrack *Track  `json:"emissionRateTrack,omitempty"`
	GravityTrack      *Track  `json:"gravityTrack,omitempty"`
	LongitudeTrack    *Track  `json:"longitudeTrack,omitempty"`
	LatitudeTrack     *Track  `json:"latitudeTrack,omitempty"`
	LifeSpanTrack     *Track  `json:"lifeSpanTrack,omitempty"`
	SpeedTrack        *Track  `json:"speedTrack,omitempty"`
	VisibilityTrack   *Track  `json:"visibilityTrack,omitempty"`
}

// RIBB 的材质引用是 MTLS 索引，textureSlot/KRTX 是精灵格而非 TEXS 索引。
type RibbonEmitter struct {
	NodeIndex        int        `json:"nodeIndex"`
	HeightAbove      float32    `json:"heightAbove"`
	HeightBelow      float32    `json:"heightBelow"`
	Alpha            float32    `json:"alpha"`
	Color            [3]float32 `json:"color"`
	LifeSpan         float32    `json:"lifeSpan"`
	TextureSlot      uint32     `json:"textureSlot"`
	EmissionRate     uint32     `json:"emissionRate"`
	Rows             uint32     `json:"rows"`
	Columns          uint32     `json:"columns"`
	MaterialID       int32      `json:"materialId"`
	Gravity          float32    `json:"gravity"`
	HeightAboveTrack *Track     `json:"heightAboveTrack,omitempty"`
	HeightBelowTrack *Track     `json:"heightBelowTrack,omitempty"`
	AlphaTrack       *Track     `json:"alphaTrack,omitempty"`
	ColorTrack       *Track     `json:"colorTrack,omitempty"`
	VisibilityTrack  *Track     `json:"visibilityTrack,omitempty"`
	TextureSlotTrack *Track     `json:"textureSlotTrack,omitempty"`
}

// 空路径仍是合法附着点；它是否产生依赖模型由上层资源解析决定。
type Attachment struct {
	NodeIndex       int    `json:"nodeIndex"`
	Path            string `json:"path"`
	AttachmentID    uint32 `json:"attachmentId"`
	VisibilityTrack *Track `json:"visibilityTrack,omitempty"`
}

const MaxLegacyEffectRecords = math.MaxInt32 // 只保节点int32索引表示，不设查看器预算。

func (m *Model) HasLegacyEffects() bool {
	return m != nil && (len(m.ParticleEmitters) > 0 || len(m.RibbonEmitters) > 0 || len(m.Attachments) > 0 || len(m.legacyEffectDeclared) > 0)
}

func (m *Model) LegacyEffectError(tag string) error {
	if m == nil {
		return fmt.Errorf("mdx: 模型为空")
	}
	return m.legacyEffectErrors[tag]
}

func (m *Model) recordLegacyEffectError(tag string, err error) {
	if m.legacyEffectErrors == nil {
		m.legacyEffectErrors = map[string]error{}
	}
	if m.legacyEffectErrors[tag] != nil {
		return
	}
	m.legacyEffectErrors[tag] = err
	m.Warnings = append(m.Warnings, fmt.Sprintf("%s 功能属性不可用，保留独立 GEOS 和其它效果：%v", tag, err))
}

func (e ParticleEmitter) tracks() []*Track {
	return []*Track{e.EmissionRateTrack, e.GravityTrack, e.LongitudeTrack, e.LatitudeTrack, e.LifeSpanTrack, e.SpeedTrack, e.VisibilityTrack}
}
func (e RibbonEmitter) tracks() []*Track {
	return []*Track{e.HeightAboveTrack, e.HeightBelowTrack, e.AlphaTrack, e.ColorTrack, e.VisibilityTrack, e.TextureSlotTrack}
}

const (
	particlePathOffset   = 16
	particleTimingOffset = particlePathOffset + fixedVisualPathSize
	particleStaticSize   = particleTimingOffset + 8
	attachmentStaticSize = fixedVisualPathSize + 4
)

func legacyEffectBounds(body []byte, off, index, staticSize int, tag string) (base, end int, err error) {
	if len(body)-off < 8 {
		return 0, 0, fmt.Errorf("%s %d 尺寸头截断", tag, index)
	}
	size, nodeSize := uint64(binary.LittleEndian.Uint32(body[off:])), uint64(binary.LittleEndian.Uint32(body[off+4:]))
	if size > uint64(len(body)-off) || size < 100 || nodeSize < 96 || nodeSize > size-4 {
		return 0, 0, fmt.Errorf("%s %d 节点或记录边界无效", tag, index)
	}
	end, base = off+int(size), off+4+int(nodeSize)
	if end-base < staticSize {
		return 0, 0, fmt.Errorf("%s %d 固定属性截断：%d 字节，需 %d", tag, index, end-base, staticSize)
	}
	return base, end, nil
}

// 通用节点已先验证；功能解析仍独立检查边界，整块成功后才发布新记录。
func parseLegacyEffectRecords(m *Model, tag string, body []byte, firstNode int, nativeKRTX8 bool) error {
	staticSize := map[string]int{"PREM": particleStaticSize, "RIBB": 52, "ATCH": attachmentStaticSize}[tag]
	allowed := map[string]map[string]int{
		"PREM": {"KPEE": 1, "KPEG": 1, "KPLN": 1, "KPLT": 1, "KPEL": 1, "KPES": 1, "KPEV": 1},
		"RIBB": {"KRHA": 1, "KRHB": 1, "KRAL": 1, "KRCO": 3, "KRVS": 1, "KRTX": 1},
		"ATCH": {"KATV": 1},
	}[tag]
	var particles []ParticleEmitter
	var ribbons []RibbonEmitter
	var attachments []Attachment
	keys := 0
	for off, index := 0, 0; off < len(body); index++ {
		if index+len(m.ParticleEmitters)+len(m.RibbonEmitters)+len(m.Attachments) >= MaxLegacyEffectRecords {
			return fmt.Errorf("%s 功能记录超出int32节点索引表示", tag)
		}
		base, end, err := legacyEffectBounds(body, off, index, staticSize, tag)
		if err != nil {
			return err
		}
		tracks, err := parseTracksWithWire(body[base+staticSize:end], allowed, MaxAnimationKeys-m.legacyEffectKeys-keys, nativeKRTX8 && tag == "RIBB")
		if err != nil {
			return fmt.Errorf("%s %d 轨道：%w", tag, index, err)
		}
		for _, track := range tracks {
			keys += len(track.Keys)
		}
		p := body[base : base+staticSize]
		nodeIndex := firstNode + index
		switch tag {
		case "PREM":
			values, err := floats(p[:particlePathOffset], 1)
			if err != nil {
				return fmt.Errorf("PREM %d 发射参数：%w", index, err)
			}
			timing, err := floats(p[particleTimingOffset:particleStaticSize], 1)
			if err != nil {
				return fmt.Errorf("PREM %d 生命/速度：%w", index, err)
			}
			particles = append(particles, ParticleEmitter{NodeIndex: nodeIndex, EmissionRate: values[0], Gravity: values[1], Longitude: values[2], Latitude: values[3], Path: cString(p[particlePathOffset:particleTimingOffset]), LifeSpan: timing[0], Speed: timing[1], EmissionRateTrack: tracks["KPEE"], GravityTrack: tracks["KPEG"], LongitudeTrack: tracks["KPLN"], LatitudeTrack: tracks["KPLT"], LifeSpanTrack: tracks["KPEL"], SpeedTrack: tracks["KPES"], VisibilityTrack: tracks["KPEV"]})
		case "RIBB":
			values, err := floats(p[:28], 1)
			if err != nil {
				return fmt.Errorf("RIBB %d 高度/颜色/生命：%w", index, err)
			}
			gravity, err := floats(p[48:52], 1)
			if err != nil {
				return fmt.Errorf("RIBB %d 重力：%w", index, err)
			}
			ribbons = append(ribbons, RibbonEmitter{NodeIndex: nodeIndex, HeightAbove: values[0], HeightBelow: values[1], Alpha: values[2], Color: [3]float32{values[3], values[4], values[5]}, LifeSpan: values[6], TextureSlot: binary.LittleEndian.Uint32(p[28:]), EmissionRate: binary.LittleEndian.Uint32(p[32:]), Rows: binary.LittleEndian.Uint32(p[36:]), Columns: binary.LittleEndian.Uint32(p[40:]), MaterialID: int32(binary.LittleEndian.Uint32(p[44:])), Gravity: gravity[0], HeightAboveTrack: tracks["KRHA"], HeightBelowTrack: tracks["KRHB"], AlphaTrack: tracks["KRAL"], ColorTrack: tracks["KRCO"], VisibilityTrack: tracks["KRVS"], TextureSlotTrack: tracks["KRTX"]})
		case "ATCH":
			attachments = append(attachments, Attachment{NodeIndex: nodeIndex, Path: cString(p[:fixedVisualPathSize]), AttachmentID: binary.LittleEndian.Uint32(p[fixedVisualPathSize:]), VisibilityTrack: tracks["KATV"]})
		}
		off = end
	}
	m.ParticleEmitters = append(m.ParticleEmitters, particles...)
	m.RibbonEmitters = append(m.RibbonEmitters, ribbons...)
	m.Attachments = append(m.Attachments, attachments...)
	m.legacyEffectKeys += keys
	return nil
}

func (m *Model) validateLegacyEffectReferences() {
	check := func(tag string, tracks []*Track) {
		for _, track := range tracks {
			if track != nil && (track.GlobalSequence < -1 || int64(track.GlobalSequence) >= int64(len(m.GlobalSequences))) {
				m.recordLegacyEffectError(tag, fmt.Errorf("%s 全局序列 %d 越界", tag, track.GlobalSequence))
				return
			}
		}
	}
	for _, emitter := range m.ParticleEmitters {
		check("PREM", emitter.tracks())
	}
	for index, emitter := range m.RibbonEmitters {
		check("RIBB", emitter.tracks())
		if emitter.MaterialID < 0 || int64(emitter.MaterialID) >= int64(len(m.Materials)) {
			m.recordLegacyEffectError("RIBB", fmt.Errorf("RIBB %d 材质索引 %d 越界", index, emitter.MaterialID))
		}
	}
	for _, attachment := range m.Attachments {
		check("ATCH", []*Track{attachment.VisibilityTrack})
	}
}

// 只验证指定功能的节点祖先；无关效果不能迫使有效网格或其它功能失效。
func (m *Model) BuildLegacyEffectRig(tag string) (*ParticleRig, error) {
	if m.nodeParseError != nil {
		return nil, m.nodeParseError
	}
	if err := m.LegacyEffectError(tag); err != nil {
		return nil, err
	}
	if len(m.Nodes) > MaxAnimationNodes {
		return nil, fmt.Errorf("%s 节点超出int32索引表示", tag)
	}
	needed := make([]bool, len(m.Nodes))
	rig := &ParticleRig{Nodes: m.AnimationNodes()}
	budget := animationTrackBudget{globals: m.GlobalSequences}
	add := func(index int, tracks []*Track) error {
		if index < 0 || index >= len(needed) {
			return fmt.Errorf("%s 节点索引 %d 越界", tag, index)
		}
		needed[index] = true
		rig.EmitterGroups = append(rig.EmitterGroups, []uint32{uint32(index)})
		for _, track := range tracks {
			if err := budget.check(track); err != nil {
				return err
			}
		}
		return nil
	}
	switch tag {
	case "PREM":
		for _, e := range m.ParticleEmitters {
			if err := add(e.NodeIndex, e.tracks()); err != nil {
				return nil, err
			}
		}
	case "RIBB":
		for _, e := range m.RibbonEmitters {
			if err := add(e.NodeIndex, e.tracks()); err != nil {
				return nil, err
			}
		}
	case "ATCH":
		for _, e := range m.Attachments {
			if err := add(e.NodeIndex, []*Track{e.VisibilityTrack}); err != nil {
				return nil, err
			}
		}
	default:
		return nil, fmt.Errorf("未知功能类别 %s", tag)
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
				return nil, err
			}
		}
	}
	return rig, nil
}

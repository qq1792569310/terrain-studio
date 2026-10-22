package mdx

import (
	"encoding/binary"
	"fmt"
)

// Light preserves source defaults (RGB) and raw KLAC/KLBC keys/tangents (BGR).
// SampleLightColor handles publication without rewriting the source arrays.
// NodeIndex addresses the encounter-order table, in Warcraft XYZ coordinates.
type Light struct {
	NodeIndex             int        `json:"nodeIndex"`
	Type                  uint32     `json:"type"`
	AttenuationStart      float32    `json:"attenuationStart"`
	AttenuationEnd        float32    `json:"attenuationEnd"`
	Color                 [3]float32 `json:"color"`
	Intensity             float32    `json:"intensity"`
	AmbientColor          [3]float32 `json:"ambientColor"`
	AmbientIntensity      float32    `json:"ambientIntensity"`
	ColorTrack            *Track     `json:"colorTrack,omitempty"`
	IntensityTrack        *Track     `json:"intensityTrack,omitempty"`
	AmbientColorTrack     *Track     `json:"ambientColorTrack,omitempty"`
	AmbientIntensityTrack *Track     `json:"ambientIntensityTrack,omitempty"`
	VisibilityTrack       *Track     `json:"visibilityTrack,omitempty"`
	AttenuationStartTrack *Track     `json:"attenuationStartTrack,omitempty"`
	AttenuationEndTrack   *Track     `json:"attenuationEndTrack,omitempty"`
}

type LightingModel struct {
	Model  *Model
	Lights []Light
}

// ParseLighting reads the geometry-free classic DNC models. Ordinary Parse
// retains ErrNoGeometry for callers loading drawable models.
func ParseLighting(data []byte) (*LightingModel, error) {
	model, err := ParseSource(data)
	if err != nil {
		return nil, err
	}
	if _, err = model.BuildSceneLightRig(); err != nil {
		return nil, err
	}
	return &LightingModel{Model: model, Lights: model.Lights}, nil
}

func parseLights(body []byte, first int, version uint32) ([]Light, error) {
	var lights []Light
	// parseNodes has already validated both inclusive sizes.
	for off := 0; off < len(body); {
		end := off + int(binary.LittleEndian.Uint32(body[off:]))
		base := off + 4 + int(binary.LittleEndian.Uint32(body[off+4:]))
		fixed := 44
		if version < 700 {
			fixed = 28
		}
		if end-base < fixed {
			return nil, fmt.Errorf("mdx: LITE 固定属性截断")
		}
		v, err := floats(body[base+4:base+fixed], 1)
		if err != nil {
			return nil, fmt.Errorf("mdx: LITE 属性: %w", err)
		}
		if version < 700 {
			// 原830A00构造默认白色ambient、强度0；古版没有这16B静态属性。
			v = append(v, 1, 1, 1, 0)
		}
		tracks, err := parseTracks(body[base+fixed:end], map[string]int{"KLAS": 1, "KLAE": 1, "KLAC": 3, "KLAI": 1, "KLBC": 3, "KLBI": 1, "KLAV": 1})
		if err != nil {
			return nil, err
		}
		light := Light{NodeIndex: first + len(lights), Type: binary.LittleEndian.Uint32(body[base:]), AttenuationStart: v[0], AttenuationEnd: v[1], Color: [3]float32{v[2], v[3], v[4]}, Intensity: v[5], AmbientColor: [3]float32{v[6], v[7], v[8]}, AmbientIntensity: v[9], ColorTrack: tracks["KLAC"], IntensityTrack: tracks["KLAI"], AmbientColorTrack: tracks["KLBC"], AmbientIntensityTrack: tracks["KLBI"], VisibilityTrack: tracks["KLAV"], AttenuationStartTrack: tracks["KLAS"], AttenuationEndTrack: tracks["KLAE"]}
		lights = append(lights, light)
		off = end
	}
	return lights, nil
}

func (l *LightingModel) validate() error {
	m := l.Model
	if len(m.Nodes) > MaxAnimationNodes {
		return fmt.Errorf("mdx: 灯光节点超出int32索引表示")
	}
	keys := 0
	check := func(t *Track) error {
		if t == nil {
			return nil
		}
		if len(t.Keys) > MaxAnimationKeys-keys {
			return fmt.Errorf("mdx: 灯光轨道总字节无法由int安全表示")
		}
		keys += len(t.Keys)
		if t.GlobalSequence >= 0 && int64(t.GlobalSequence) >= int64(len(m.GlobalSequences)) {
			return fmt.Errorf("mdx: 灯光全局序列 %d 越界", t.GlobalSequence)
		}
		return nil
	}
	for _, n := range m.Nodes {
		for _, t := range []*Track{n.Translation, n.Rotation, n.Scaling} {
			if err := check(t); err != nil {
				return err
			}
		}
	}
	for _, light := range l.Lights {
		for _, t := range []*Track{light.ColorTrack, light.IntensityTrack, light.AmbientColorTrack, light.AmbientIntensityTrack, light.VisibilityTrack, light.AttenuationStartTrack, light.AttenuationEndTrack} {
			if err := check(t); err != nil {
				return err
			}
		}
		seen := map[int]bool{}
		for id := light.NodeIndex; id >= 0; {
			if id >= len(m.Nodes) || id >= len(m.Pivots) {
				return fmt.Errorf("mdx: 灯光节点 %d 或 pivot 越界", id)
			}
			if seen[id] {
				return fmt.Errorf("mdx: 灯光节点 %d 父链成环", id)
			}
			seen[id] = true
			n := m.Nodes[id]
			if n.ParentID < -1 {
				return fmt.Errorf("mdx: 灯光节点 %d 父索引非法", id)
			}
			if n.Flags&0xf8 != 0 {
				return fmt.Errorf("mdx: 灯光节点 %d 包含镜头相关 flags %#x", id, n.Flags)
			}
			id = int(n.ParentID)
		}
	}
	return nil
}

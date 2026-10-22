package mdx

import (
	"encoding/binary"
	"fmt"
	"math"
)

// MaxTextureAnimations is this previewer's table budget, not a format limit.
const MaxTextureAnimations = 4096

// TextureAnimation is a classic TXAN record. Tracks have no authored static
// values: absent/unkeyed components use translation 0, rotation identity, scale 1.
// A malformed but bounded record retains its index as an unavailable slot.
type TextureAnimation struct {
	Translation *Track `json:"translation,omitempty"`
	Rotation    *Track `json:"rotation,omitempty"`
	Scaling     *Track `json:"scaling,omitempty"`
	err         error
}

func IdentityUVTransform() [6]float32 { return [6]float32{1, 0, 0, 0, 1, 0} }

func parseTextureAnimations(model *Model, body []byte) error {
	for off := 0; off < len(body); {
		index := len(model.TextureAnimations)
		if index >= MaxTextureAnimations {
			return fmt.Errorf("TXAN 数量超过预览上限 %d", MaxTextureAnimations)
		}
		if len(body)-off < 4 {
			return fmt.Errorf("TXAN %d 的 inclusiveSize 头不完整", index)
		}
		size := uint64(binary.LittleEndian.Uint32(body[off:]))
		if size < 4 || size > uint64(len(body)-off) {
			return fmt.Errorf("TXAN %d 的 inclusiveSize=%d 越界", index, size)
		}
		end := off + int(size)
		tracks, err := parseTracksWithBudget(body[off+4:end], map[string]int{"KTAT": 3, "KTAR": 4, "KTAS": 3}, MaxAnimationKeys-model.textureAnimationKeys)
		animation := TextureAnimation{err: err}
		if err != nil {
			model.Warnings = append(model.Warnings, fmt.Sprintf("TXAN %d 不可用，UV 使用单位变换：%v", index, err))
		} else {
			animation.Translation, animation.Rotation, animation.Scaling = tracks["KTAT"], tracks["KTAR"], tracks["KTAS"]
			for _, track := range tracks {
				model.textureAnimationKeys += len(track.Keys)
			}
		}
		model.TextureAnimations = append(model.TextureAnimations, animation)
		off = end
	}
	return nil
}

func (m *Model) validateTextureAnimationReferences() {
	for index := range m.TextureAnimations {
		animation := &m.TextureAnimations[index]
		if err := animation.validate(m.GlobalSequences); err != nil {
			if animation.err == nil {
				animation.err = err
				m.Warnings = append(m.Warnings, fmt.Sprintf("TXAN %d 不可用，UV 使用单位变换：%v", index, err))
			}
		}
	}
	for materialID, material := range m.Materials {
		for layerID, layer := range material.Layers {
			if _, err := m.TextureAnimationAt(layer.TextureAnimationID); err != nil {
				m.Warnings = append(m.Warnings, fmt.Sprintf("材质 %d 层 %d：%v；UV 使用单位变换", materialID, layerID, err))
			}
		}
	}
}

func (animation *TextureAnimation) validate(globals []uint32) error {
	if animation == nil {
		return nil
	}
	if animation.err != nil {
		return animation.err
	}
	for _, property := range []struct {
		tag   string
		track *Track
	}{{"KTAT", animation.Translation}, {"KTAR", animation.Rotation}, {"KTAS", animation.Scaling}} {
		if track := property.track; track != nil && (track.GlobalSequence < -1 || int64(track.GlobalSequence) >= int64(len(globals))) {
			return fmt.Errorf("%s 的全局序列 %d 越界（GLBS 数量 %d）", property.tag, track.GlobalSequence, len(globals))
		}
	}
	return nil
}

// TextureAnimationAt provides safe access to raw tracks for live export. No
// animation (-1) succeeds with nil; every invalid index or record is explicit.
func (m *Model) TextureAnimationAt(id int32) (*TextureAnimation, error) {
	if id == -1 {
		return nil, nil
	}
	if id < -1 {
		return nil, fmt.Errorf("TXAN 索引 %d 非法，只有 -1 表示无动画", id)
	}
	if m.textureAnimationError != nil {
		return nil, m.textureAnimationError
	}
	if int64(id) >= int64(len(m.TextureAnimations)) {
		return nil, fmt.Errorf("TXAN 索引 %d 越界（数量 %d）", id, len(m.TextureAnimations))
	}
	animation := &m.TextureAnimations[id]
	if err := animation.validate(m.GlobalSequences); err != nil {
		return nil, fmt.Errorf("TXAN %d: %w", id, err)
	}
	return animation, nil
}

// SampleTextureAnimation always returns a usable affine. On error, callers must
// keep the identity fallback visible and report the error rather than hide the
// mesh or send invalid track data to the live renderer.
func (m *Model) SampleTextureAnimation(id int32, pose PreviewPose) ([6]float32, error) {
	animation, err := m.TextureAnimationAt(id)
	if err != nil {
		return IdentityUVTransform(), err
	}
	return animation.UVMatrix(pose, m.GlobalSequences)
}

// UVMatrix uses row-affine [a,b,tx,c,d,ty]: (u',v')=(a*u+b*v+tx,c*u+d*v+ty).
// Compatibility choice: full quaternion R*S+T, pivot (0,0), matching war3-model's
// getTexCoordMatrix/mat4.fromRotationTranslationScale. mdx-m3-viewer instead uses
// a centered, ZW-only rotation and uniform X scaling; these are not equivalent.
// Preserve authored quaternion components, as for classic skeletal transforms.
func (animation *TextureAnimation) UVMatrix(pose PreviewPose, globals []uint32) ([6]float32, error) {
	if err := animation.validate(globals); err != nil {
		return IdentityUVTransform(), err
	}
	if animation == nil {
		return IdentityUVTransform(), nil
	}
	translation, scaling := [3]float32{}, [3]float32{1, 1, 1}
	if animation.Translation != nil {
		translation = animation.Translation.Sample(pose, globals, translation)
	}
	if animation.Scaling != nil {
		scaling = animation.Scaling.Sample(pose, globals, scaling)
	}
	q := animation.Rotation.SampleRotation(pose, globals)
	x, y, z, w := q[0], q[1], q[2], q[3]
	sx, sy := float64(scaling[0]), float64(scaling[1])
	values := [6]float64{
		(1 - 2*y*y - 2*z*z) * sx, (2*x*y - 2*w*z) * sy, float64(translation[0]),
		(2*x*y + 2*w*z) * sx, (1 - 2*x*x - 2*z*z) * sy, float64(translation[1]),
	}
	var matrix [6]float32
	for index, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) || math.Abs(value) > math.MaxFloat32 {
			return IdentityUVTransform(), fmt.Errorf("TXAN 采样结果超出有限 float32 UV 矩阵范围")
		}
		matrix[index] = float32(value)
	}
	return matrix, nil
}

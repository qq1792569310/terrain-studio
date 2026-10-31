package render

import (
	"fmt"
	"math"

	"terrainstudiokaijuv3/internal/war3/mdx"
)

// 统一std140正文供地面、shade和经典模型消费；模型使用独立自有页冻结相机/环境。
const frameUniformBytes = 672

// DNCEnvironment将已冻结的两槽原生灯输入映射到渲染坐标；接纳时再统一归一化。
func DNCEnvironment(base EnvironmentState, snapshots [2]*mdx.DNCSnapshot) (EnvironmentState, error) {
	for i, snapshot := range snapshots {
		if snapshot == nil {
			return base, fmt.Errorf("%w：DNC双槽快照不完整", ErrInvalidInput)
		}
		light := snapshot.Lighting()
		state := LightingState{Ambient: light.Ambient, Directional: make([]DirectionalLight, len(light.Directional))}
		for j, direction := range light.Directional {
			state.Directional[j] = DirectionalLight{
				Direction: [3]float32{direction.Direction[0], direction.Direction[2], direction.Direction[1]},
				Diffuse:   direction.Diffuse,
			}
		}
		if i == 0 {
			base.Terrain = state
		} else {
			base.Unit = state
		}
	}
	return base, nil
}

func ownEnvironment(e EnvironmentState) (EnvironmentState, error) {
	if e.Revision == 0 || !finite(e.TimeOfDayHours) || e.TimeOfDayHours < 0 || e.TimeOfDayHours >= 24 || e.Fog.Mode > FogExp2 || e.Fog.Evaluation > FogEvaluationTable {
		return e, fmt.Errorf("%w：环境身份、固定时刻或雾模式／求值", ErrInvalidInput)
	}
	for _, v := range e.Fog.Color {
		if !finite(v) || v < 0 || v > 1 {
			return e, fmt.Errorf("%w：雾颜色", ErrInvalidInput)
		}
	}
	if !finite(e.Fog.Start) || !finite(e.Fog.End) || !finite(e.Fog.Density) || e.Fog.Density < 0 || e.Fog.Mode == FogLinear && e.Fog.End <= e.Fog.Start {
		return e, fmt.Errorf("%w：雾距离或密度", ErrInvalidInput)
	}
	for _, s := range []*LightingState{&e.Terrain, &e.Unit} {
		if len(s.Directional) > 8 {
			return e, fmt.Errorf("%w：固定DNC方向灯超过8项", ErrUnsupported)
		}
		for _, v := range s.Ambient {
			if !finite(v) || v < 0 {
				return e, fmt.Errorf("%w：DNC环境颜色", ErrInvalidInput)
			}
		}
		s.Directional = append([]DirectionalLight(nil), s.Directional...)
		for i, l := range s.Directional {
			length := float64(0)
			for j, v := range l.Direction {
				if !finite(v) || !finite(l.Diffuse[j]) || l.Diffuse[j] < 0 {
					return e, fmt.Errorf("%w：DNC方向或颜色", ErrInvalidInput)
				}
				length += float64(v) * float64(v)
			}
			if length < 1e-20 {
				return e, fmt.Errorf("%w：DNC零方向", ErrInvalidInput)
			}
			inv := float32(1 / math.Sqrt(length))
			for j := range l.Direction {
				l.Direction[j] *= inv
			}
			s.Directional[i] = l
		}
	}
	return e, nil
}

func (r *Renderer) SetEnvironment(e EnvironmentState) error {
	if err := r.ownerReady(); err != nil {
		return err
	}
	next, err := ownEnvironment(e)
	if err != nil {
		return err
	}
	if r.scene == nil {
		return ErrNotOpen
	}
	if next.Revision <= r.scene.environment.Revision {
		return fmt.Errorf("%w：环境版本必须递增", ErrConflict)
	}
	// ShowBlight只随本不可变环境快照接纳；Prepare另冻draw，旧包保原回执。
	r.scene.environment = next
	r.mu.Lock()
	r.status.EnvironmentRevision = next.Revision
	r.expireCapturesLocked()
	r.mu.Unlock()
	return nil
}

func (r *Renderer) encodeFrameUniform() []byte {
	return r.encodeEnvironmentUniform(r.scene.environment)
}

func (r *Renderer) encodeEnvironmentUniform(e EnvironmentState) []byte {
	b := make([]byte, frameUniformBytes)
	copy(b, encodeMatrix(multiply(r.view.Projection, r.view.View)))
	for i, v := range [4]float32{r.view.View[2], r.view.View[6], r.view.View[10], r.view.View[14]} {
		putFloat(b, 64+i*4, v)
	}
	for slot, s := range []LightingState{e.Terrain, e.Unit} {
		for j, v := range s.Ambient {
			putFloat(b, 80+slot*16+j*4, v)
		}
		base := 112 + slot*256
		for i, l := range s.Directional {
			for j, v := range l.Direction {
				putFloat(b, base+i*16+j*4, v)
			}
			for j, v := range l.Diffuse {
				putFloat(b, base+128+i*16+j*4, v)
			}
		}
	}
	putFloat(b, 624, float32(len(e.Terrain.Directional)))
	putFloat(b, 628, float32(len(e.Unit.Directional)))
	if e.LightingEnabled {
		putFloat(b, 632, 1)
	}
	putFloat(b, 636, float32(e.Fog.Mode))
	for j, v := range e.Fog.Color {
		putFloat(b, 640+j*4, v)
	}
	putFloat(b, 656, e.Fog.Start)
	putFloat(b, 660, e.Fog.End)
	putFloat(b, 664, e.Fog.Density)
	// 同一页冻结投影类别；公共Table在透视取W、仿射取设备Z。
	selector := float32(0)
	if e.Fog.Evaluation == FogEvaluationTable {
		selector = 2
		if r.view.Projection[11] != 0 {
			selector = 1
		}
	}
	putFloat(b, 668, selector)
	return b
}
